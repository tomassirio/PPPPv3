package ground

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// fillUpTo is the longest straight move between two reads whose tiles between get prints: a Mach
// Bike covers about 4 tiles in 250 ms. Further is a warp: only the tile landed on gets one.
const fillUpTo = 8

// member is a print's sorted-set member in steps:<map>: x,y,side,dir,gait,pib.
func (st Step) member() string {
	return fmt.Sprintf("%d,%d,%s,%s,%s,%d", st.X, st.Y, st.Side, st.Dir, st.Gait, st.Pib)
}

// spotOf is the "x,y,…,pib" member's tile and Pib: one print per Pib and tile.
func spotOf(member string) string {
	f := strings.Split(member, ",")
	if len(f) != 6 {
		return member
	}
	return f[0] + "," + f[1] + "," + f[5]
}

func stepOf(member string, at float64) (Step, bool) {
	f := strings.Split(member, ",")
	if len(f) != 6 {
		return Step{}, false
	}
	x, err1 := strconv.ParseInt(f[0], 10, 16)
	y, err2 := strconv.ParseInt(f[1], 10, 16)
	pib, err3 := strconv.ParseInt(f[5], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return Step{}, false
	}
	return Step{X: int16(x), Y: int16(y), Side: f[2], Dir: f[3], Gait: gen3.Gait(f[4]), Pib: pib, At: int64(at)}, true
}

// trail is the tiles a move from a to b printed, each with the way it went. A straight move up to
// fillUpTo tiles prints every tile after a; a turn between reads or a longer move prints b alone.
//
// ponytail: straight-line fill; a turn between two reads leaves a gap.
func trail(a, b gen3.Where) []Step {
	dx, dy := int(b.X)-int(a.X), int(b.Y)-int(a.Y)
	dir := func(dx, dy int) string {
		switch {
		case abs(dx) >= abs(dy) && dx > 0:
			return "right"
		case abs(dx) >= abs(dy):
			return "left"
		case dy > 0:
			return "down"
		}
		return "up"
	}
	if dx == 0 && dy == 0 {
		return nil
	}
	d := dir(dx, dy)
	n := abs(dx) + abs(dy)
	if (dx != 0 && dy != 0) || n > fillUpTo {
		return []Step{{X: b.X, Y: b.Y, Dir: d}}
	}
	sx, sy := sign(dx), sign(dy)
	out := make([]Step, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, Step{X: a.X + int16(i*sx), Y: a.Y + int16(i*sy), Dir: d})
	}
	return out
}

func abs(v int) int { return max(v, -v) }
func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// stepped queues the prints of pib's move from a to b on map key, for the next flush (ground's Move,
// under its lock: it only appends). Surfing and diving leave none.
func (s *Marks) stepped(pib int64, side, key string, a, b gen3.Where) {
	if key == "" || !b.OW || b.Gait == gen3.GaitSurf || b.Gait == gen3.GaitDive {
		return
	}
	at := s.now().UnixMilli()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range trail(a, b) {
		st.Side, st.Gait, st.Pib, st.At = side, b.Gait, pib, at
		s.pending[key] = append(s.pending[key], st)
	}
}

// flushSteps writes the prints queued since the last flush, but not a dark Pib's, and sends each map
// with new ones its prints again to every Pib there (the whole list: the live "ground" message's
// parts replace).
//
// ponytail: per map with new prints each second, two reads, one write and the whole list (≤ 300) to
// each Pib there; send only the new prints if a crowded map costs.
func (s *Marks) flushSteps(ctx context.Context) {
	s.mu.Lock()
	pending := s.pending
	s.pending = map[string][]Step{}
	s.mu.Unlock()
	if len(pending) == 0 {
		return
	}
	dark := map[int64]bool{}
	for _, steps := range pending {
		for _, st := range steps {
			dark[st.Pib] = false
		}
	}
	for pib := range dark {
		d, err := s.Dark(ctx, pib)
		if err != nil {
			slog.Warn("dark not read: prints dropped", "pib", pib, "err", err)
			d = true
		}
		dark[pib] = d
	}
	for key, steps := range pending {
		var keep []Step
		for _, st := range steps {
			if !dark[st.Pib] {
				keep = append(keep, st)
			}
		}
		if len(keep) == 0 {
			continue
		}
		if err := s.writeSteps(ctx, key, keep); err != nil {
			slog.Warn("prints not written", "map", key, "err", err)
			continue
		}
		all, err := s.Steps(ctx, key, 0)
		if err != nil {
			slog.Warn("prints not pushed", "map", key, "err", err)
			continue
		}
		for pib := range s.g.On(key) {
			theirs := []Step{}
			for _, st := range all {
				if st.Pib != pib {
					theirs = append(theirs, st)
				}
			}
			s.g.send(pib, StepsHere{T: "ground", Map: key, Steps: theirs})
		}
	}
}

// writeSteps adds prints to steps:<map>: a later print of a Pib on a tile replaces theirs, then the map
// keeps the window and its newest StepsPerMap.
func (s *Marks) writeSteps(ctx context.Context, key string, steps []Step) error {
	k := "steps:" + key
	old, err := s.rdb.ZRange(ctx, k, 0, -1).Result()
	if err != nil {
		return err
	}
	last := map[string]Step{} // back and forth within a second: the last print of each tile
	for _, st := range steps {
		last[spotOf(st.member())] = st
	}
	_, err = s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		for _, m := range old {
			if _, ok := last[spotOf(m)]; ok {
				p.ZRem(ctx, k, m)
			}
		}
		for _, st := range last {
			p.ZAdd(ctx, k, redis.Z{Score: float64(st.At), Member: st.member()})
		}
		p.ZRemRangeByScore(ctx, k, "-inf", "("+strconv.FormatInt(s.now().Add(-s.lim.StepsFor).UnixMilli(), 10))
		p.ZRemRangeByRank(ctx, k, 0, int64(-s.lim.StepsPerMap-1))
		p.PExpire(ctx, k, s.lim.StepsFor)
		return nil
	})
	return err
}

// Steps is every print on map key in the window, oldest first, but pib's own.
func (s *Marks) Steps(ctx context.Context, key string, pib int64) ([]Step, error) {
	zs, err := s.rdb.ZRangeByScoreWithScores(ctx, "steps:"+key, &redis.ZRangeBy{
		Min: strconv.FormatInt(s.now().Add(-s.lim.StepsFor).UnixMilli(), 10), Max: "+inf"}).Result()
	out := []Step{}
	for _, z := range zs {
		if st, ok := stepOf(z.Member.(string), z.Score); ok && st.Pib != pib {
			out = append(out, st)
		}
	}
	return out, err
}
