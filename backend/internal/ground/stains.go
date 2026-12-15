package ground

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Faces are the six reactions to a stain (v2's), with the emoji alerts show them as.
var Faces = map[string]string{"like": "👍", "love": "❤️", "haha": "😆", "wow": "😮", "sad": "😢", "angry": "😠"}

var (
	ErrNoStain      = errors.New("no such stain")
	ErrNotYourStain = errors.New("only an admin removes a stain")
	ErrOwnStain     = errors.New("not on your own stain")
	ErrFace         = errors.New("no such face")
)

// replayFor is how long a stain waits for its replay, and a replay for its stain.
const replayFor = 30 * time.Second

// stain is what Redis keeps of one: stain:<id>, JSON, expiring with the retention. stains:<map> and
// stains:pib:<pib> (sorted sets of ids by time) find them; stain:react:<id> (pib → face) and
// stain:fans:<id> (every Pib who ever reacted: one alert each) go with it.
type stain struct {
	ID     string `json:"id"`
	Pib    int64  `json:"pib"`
	Handle string `json:"handle"`
	Map    string `json:"map"`
	X      int16  `json:"x"`
	Y      int16  `json:"y"`
	At     int64  `json:"at"` // unix ms
	Replay bool   `json:"replay"`
	Wipe   *Wipe  `json:"wipe,omitempty"`
}

// Wipe is a USOABDNTT blackout: every Pokémon in the party died under the Nuzlocke rules (the
// Graveyard's rows for them), and Over when it ended the run (game over).
type Wipe struct {
	Over   bool     `json:"over,omitempty"`
	Fallen []Fallen `json:"fallen"`
}

// Fallen is one of a wipe's dead: nickname, species (National Dex) and level at death.
type Fallen struct {
	Nick    string `json:"nickname"`
	Species uint16 `json:"species"`
	Level   uint8  `json:"level"`
}

// StainView is a stain as one Pib sees it (the live socket's "ground").
type StainView struct {
	ID        string         `json:"id"`
	X         int16          `json:"x"`
	Y         int16          `json:"y"`
	Handle    string         `json:"handle"`
	At        time.Time      `json:"at"`
	Replay    bool           `json:"replay"`
	Reactions map[string]int `json:"reactions"`
	MineFace  string         `json:"mine_face"` // "" when you have not reacted
	Mine      bool           `json:"mine"`
	Wipe      *Wipe          `json:"wipe,omitempty"` // a USOABDNTT party wipe; nil for a plain blackout
}

// StainsHere is the stains' part of the live "ground" message (notes send theirs): always the
// map's whole list.
type StainsHere struct {
	T      string      `json:"t"`
	Map    string      `json:"map"`
	Stains []StainView `json:"stains"`
}

// mapStains is a map's stains with their reactions, read once and shown to each Pib there.
type mapStains struct {
	list  []stain
	faces []map[string]string // pib → face, by list index
}

func (m mapStains) msg(key string, pib int64) StainsHere {
	out := StainsHere{T: "ground", Map: key, Stains: []StainView{}}
	me := strconv.FormatInt(pib, 10)
	for i, st := range m.list {
		v := StainView{ID: st.ID, X: st.X, Y: st.Y, Handle: st.Handle, At: time.UnixMilli(st.At), Replay: st.Replay, Wipe: st.Wipe,
			Reactions: map[string]int{}, Mine: st.Pib == pib, MineFace: m.faces[i][me]}
		for _, f := range m.faces[i] {
			v.Reactions[f]++
		}
		out.Stains = append(out.Stains, v)
	}
	return out
}

func stainKey(id string) string     { return "stain:" + id }
func reactKey(id string) string     { return "stain:react:" + id }
func fansKey(id string) string      { return "stain:fans:" + id }
func stainsKey(key string) string   { return "stains:" + key }
func pibStainsKey(pib int64) string { return "stains:pib:" + strconv.FormatInt(pib, 10) }
func (s *Marks) gifPath(id string) string {
	return filepath.Join(s.replays, id+".gif")
}

// Stain marks where pib blacked out (a gen3 "blackout" event, which carries the map and tile) and
// shows it to everyone on that map; wipe, when not nil, is the USOABDNTT party it killed. A map
// with no key (a link room) gets none. The Pib's oldest stains past the limit go.
func (s *Marks) Stain(ctx context.Context, pib int64, game gen3.Game, e gen3.Event, wipe *Wipe) error {
	group, num, x, y, ok := e.Tile()
	key := gen3.MapKey(game, group, num)
	if !ok || key == "" {
		return nil
	}
	who, _ := s.g.WhoIs(pib)
	handle := who.Handle
	if handle == "" {
		handle = "PIB"
	}
	now := s.now()
	st := stain{ID: rand.Text(), Pib: pib, Handle: handle, Map: key, X: x, Y: y, Wipe: wipe}
	s.rmu.Lock()
	defer s.rmu.Unlock()
	st.At = s.tick()
	if w, ok := s.gifs[pib]; ok && now.Sub(w.at) < replayFor {
		delete(s.gifs, pib)
		if err := s.writeGIF(st.ID, w.gif); err != nil {
			slog.Warn("replay not written", "pib", pib, "err", err)
		} else {
			st.Replay = true
		}
	}
	b, _ := json.Marshal(st)
	ttl := s.lim.StainsFor
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, stainKey(st.ID), b, ttl)
		p.ZAdd(ctx, stainsKey(key), redis.Z{Score: float64(st.At), Member: st.ID})
		p.ZRemRangeByScore(ctx, stainsKey(key), "-inf", strconv.FormatInt(now.Add(-ttl).UnixMilli(), 10))
		p.Expire(ctx, stainsKey(key), ttl)
		p.ZAdd(ctx, pibStainsKey(pib), redis.Z{Score: float64(st.At), Member: st.ID})
		p.Expire(ctx, pibStainsKey(pib), ttl)
		return nil
	}); err != nil {
		return fmt.Errorf("stain: %w", err)
	}
	old, err := s.rdb.ZRevRange(ctx, pibStainsKey(pib), int64(s.lim.StainsPerPib), -1).Result()
	if err != nil {
		return fmt.Errorf("stain: %w", err)
	}
	maps := map[string]bool{key: true}
	for _, id := range old {
		gone, err := s.drop(ctx, id)
		if err != nil {
			return err
		}
		maps[gone.Map] = true
	}
	for m := range maps {
		s.pushStains(ctx, m)
	}
	return nil
}

// Replay attaches a blackout's GIF to pib's newest stain from the last 30 s, or keeps it 30 s for a
// stain still on its way (the recorder and the replay race).
func (s *Marks) Replay(ctx context.Context, pib int64, gif []byte) error {
	now := s.now()
	s.rmu.Lock()
	defer s.rmu.Unlock()
	ids, err := s.rdb.ZRevRangeByScore(ctx, pibStainsKey(pib), &redis.ZRangeBy{
		Min: strconv.FormatInt(now.Add(-replayFor).UnixMilli(), 10), Max: "+inf", Count: 1}).Result()
	if err != nil {
		return fmt.Errorf("replay: %w", err)
	}
	if len(ids) == 0 {
		for p, w := range s.gifs { // forget the ones nobody claimed
			if now.Sub(w.at) >= replayFor {
				delete(s.gifs, p)
			}
		}
		s.gifs[pib] = waitingGIF{gif, now}
		return nil
	}
	st, err := s.get(ctx, ids[0])
	if err != nil {
		return err
	}
	if err := s.writeGIF(st.ID, gif); err != nil {
		return fmt.Errorf("replay: %w", err)
	}
	st.Replay = true
	b, _ := json.Marshal(st)
	if err := s.rdb.SetArgs(ctx, stainKey(st.ID), b, redis.SetArgs{KeepTTL: true, Mode: "XX"}).Err(); err != nil && !errors.Is(err, redis.Nil) {
		return fmt.Errorf("replay: %w", err)
	}
	s.pushStains(ctx, st.Map)
	return nil
}

// writeGIF writes a stain's replay whole or not at all.
func (s *Marks) writeGIF(id string, gif []byte) error {
	tmp, err := os.CreateTemp(s.replays, ".gif-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(gif)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.gifPath(id))
}

// ReplayFile is the path of a stain's GIF; ErrNoStain when the stain or its replay is gone.
func (s *Marks) ReplayFile(ctx context.Context, id string) (string, error) {
	st, err := s.get(ctx, id)
	if err != nil {
		return "", err
	}
	if !st.Replay {
		return "", ErrNoStain
	}
	return s.gifPath(st.ID), nil
}

// Remove deletes a stain; only an admin may (a Pib's own blackouts stay where they fell).
func (s *Marks) Remove(ctx context.Context, id string, pib int64, admin bool) error {
	st, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if !admin {
		return ErrNotYourStain
	}
	if _, err := s.drop(ctx, id); err != nil {
		return err
	}
	s.record("stain_removed", pib, st, nil)
	s.pushStains(ctx, st.Map)
	return nil
}

// record keeps what pib did to st (Record).
func (s *Marks) record(kind string, pib int64, st stain, d map[string]any) {
	if s.Record == nil {
		return
	}
	if d == nil {
		d = map[string]any{}
	}
	d["stain"], d["pibs"] = st.ID, []int64{pib, st.Pib}
	s.Record(kind, pib, d)
}

// React sets pib's face on a stain (not their own); the owner gets one alert per Pib, at their first.
func (s *Marks) React(ctx context.Context, id string, pib int64, face string) error {
	emoji, ok := Faces[face]
	if !ok {
		return ErrFace
	}
	st, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if st.Pib == pib {
		return ErrOwnStain
	}
	until := time.UnixMilli(st.At).Add(s.lim.StainsFor)
	me := strconv.FormatInt(pib, 10)
	var first *redis.IntCmd
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HSet(ctx, reactKey(id), me, face)
		p.ExpireAt(ctx, reactKey(id), until)
		first = p.SAdd(ctx, fansKey(id), me)
		p.ExpireAt(ctx, fansKey(id), until)
		return nil
	}); err != nil {
		return fmt.Errorf("react: %w", err)
	}
	if first.Val() == 1 && s.OnAlert != nil {
		who, _ := s.g.WhoIs(pib)
		handle := who.Handle
		if handle == "" {
			handle = "Someone"
		}
		s.OnAlert(ctx, st.Pib, "stain", fmt.Sprintf("%s reacted %s where you blacked out", handle, emoji), st.ID)
	}
	s.record("reacted", pib, st, map[string]any{"face": face})
	s.pushStains(ctx, st.Map)
	return nil
}

// Unreact takes pib's face back.
func (s *Marks) Unreact(ctx context.Context, id string, pib int64) error {
	st, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.rdb.HDel(ctx, reactKey(id), strconv.FormatInt(pib, 10)).Err(); err != nil {
		return fmt.Errorf("unreact: %w", err)
	}
	s.record("unreacted", pib, st, nil)
	s.pushStains(ctx, st.Map)
	return nil
}

func (s *Marks) get(ctx context.Context, id string) (stain, error) {
	var st stain
	b, err := s.rdb.Get(ctx, stainKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return st, ErrNoStain
	}
	if err != nil {
		return st, fmt.Errorf("stain %s: %w", id, err)
	}
	return st, json.Unmarshal(b, &st)
}

// drop deletes a stain, its reactions and its GIF; a stain already gone is no error.
func (s *Marks) drop(ctx context.Context, id string) (stain, error) {
	st, err := s.get(ctx, id)
	if err != nil && !errors.Is(err, ErrNoStain) {
		return st, err
	}
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Del(ctx, stainKey(id), reactKey(id), fansKey(id))
		if st.Map != "" {
			p.ZRem(ctx, stainsKey(st.Map), id)
		}
		if st.Pib != 0 {
			p.ZRem(ctx, pibStainsKey(st.Pib), id)
		}
		return nil
	}); err != nil {
		return st, fmt.Errorf("drop stain: %w", err)
	}
	if err := os.Remove(s.gifPath(id)); err != nil && !os.IsNotExist(err) {
		slog.Warn("replay not deleted", "stain", id, "err", err)
	}
	return st, nil
}

// stainsOn reads a map's stains within the retention, oldest first, with their reactions.
func (s *Marks) stainsOn(ctx context.Context, key string) (mapStains, error) {
	var m mapStains
	ids, err := s.rdb.ZRangeByScore(ctx, stainsKey(key), &redis.ZRangeBy{
		Min: strconv.FormatInt(s.now().Add(-s.lim.StainsFor).UnixMilli(), 10), Max: "+inf"}).Result()
	if err != nil || len(ids) == 0 {
		return m, err
	}
	gets := make([]*redis.StringCmd, len(ids))
	faces := make([]*redis.MapStringStringCmd, len(ids))
	_, err = s.rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		for i, id := range ids {
			gets[i] = p.Get(ctx, stainKey(id))
			faces[i] = p.HGetAll(ctx, reactKey(id))
		}
		return nil
	})
	if err != nil && !errors.Is(err, redis.Nil) {
		return m, err
	}
	for i := range ids {
		var st stain
		b, err := gets[i].Bytes()
		if err != nil || json.Unmarshal(b, &st) != nil {
			continue // expired meanwhile
		}
		m.list = append(m.list, st)
		m.faces = append(m.faces, faces[i].Val())
	}
	return m, nil
}

// pushStains shows a map's stains to every Pib on it, each with their own face and stains marked.
func (s *Marks) pushStains(ctx context.Context, key string) {
	m, err := s.stainsOn(ctx, key)
	if err != nil {
		slog.Warn("stains not pushed", "map", key, "err", err)
		return
	}
	for pib := range s.g.On(key) {
		s.g.send(pib, m.msg(key, pib))
	}
}

// sweepGIFs deletes replay GIFs older than the stain retention: their stains are gone from Redis.
func (s *Marks) sweepGIFs() {
	paths, _ := filepath.Glob(filepath.Join(s.replays, "*.gif"))
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && s.now().Sub(fi.ModTime()) > s.lim.StainsFor {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				slog.Warn("old replay not deleted", "path", p, "err", err)
			}
		}
	}
}
