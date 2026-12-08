package ground

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// TooSoon is GoDark's answer within PPPP_DARK_EVERY of the last time: Until is when it may again.
type TooSoon struct{ Until time.Time }

func (e TooSoon) Error() string {
	left := time.Until(e.Until)
	if left >= time.Hour {
		return fmt.Sprintf("you went dark recently: again in %d h", int(left.Hours()+0.5))
	}
	return fmt.Sprintf("you went dark recently: again in %d min", int(left.Minutes()+0.5))
}

func darkKey(pib int64) string { return "dark:" + strconv.FormatInt(pib, 10) }
func coolKey(pib int64) string { return "dark:cool:" + strconv.FormatInt(pib, 10) }

// Seen marks zone as walked by side now, for the other side's turf map (an active report: a key in
// the last 5 minutes). A dark Pib leaves no mark; "" (a map of no zone) neither.
func (s *Marks) Seen(ctx context.Context, pib int64, side, zone string) error {
	if zone == "" || side == "" {
		return nil
	}
	if dark, err := s.Dark(ctx, pib); err != nil || dark {
		return err
	}
	k := "foot:" + side
	now := s.now()
	_, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.ZAdd(ctx, k, redis.Z{Score: float64(now.UnixMilli()), Member: zone})
		p.ZRemRangeByScore(ctx, k, "-inf", "("+strconv.FormatInt(now.Add(-s.lim.FootprintsFor).UnixMilli(), 10))
		p.PExpire(ctx, k, s.lim.FootprintsFor) // nobody walking for a window: the key goes too
		return nil
	})
	if err != nil {
		return fmt.Errorf("seen: %w", err)
	}
	return nil
}

// Footprints is where the side other than mine walked within the window: zone → last seen.
func (s *Marks) Footprints(ctx context.Context, mine string) (map[string]time.Time, error) {
	other := map[string]string{"magma": "aqua", "aqua": "magma"}[mine]
	out := map[string]time.Time{}
	if other == "" {
		return out, nil
	}
	zs, err := s.rdb.ZRangeByScoreWithScores(ctx, "foot:"+other, &redis.ZRangeBy{
		Min: strconv.FormatInt(s.now().Add(-s.lim.FootprintsFor).UnixMilli(), 10), Max: "+inf"}).Result()
	if err != nil {
		return nil, fmt.Errorf("footprints: %w", err)
	}
	for _, z := range zs {
		out[z.Member.(string)] = time.UnixMilli(int64(z.Score))
	}
	return out, nil
}

// GoDark hides pib from footprints (in the game and on the turf map) for PPPP_DARK_FOR, at most once
// per PPPP_DARK_EVERY; TooSoon otherwise. Ghosts, say and points are unaffected.
func (s *Marks) GoDark(ctx context.Context, pib int64) (time.Time, error) {
	now := s.now()
	ok, err := s.rdb.SetNX(ctx, coolKey(pib), 1, s.lim.DarkEvery).Result()
	if err != nil {
		return time.Time{}, fmt.Errorf("go dark: %w", err)
	}
	if !ok {
		left, err := s.rdb.PTTL(ctx, coolKey(pib)).Result()
		if err != nil {
			return time.Time{}, fmt.Errorf("go dark: %w", err)
		}
		return time.Time{}, TooSoon{now.Add(left).Truncate(time.Second)}
	}
	if err := s.rdb.Set(ctx, darkKey(pib), 1, s.lim.DarkFor).Err(); err != nil {
		return time.Time{}, fmt.Errorf("go dark: %w", err)
	}
	return now.Add(s.lim.DarkFor), nil
}

// DarkUntil is when pib's dark hour ends; nil when they are not dark.
func (s *Marks) DarkUntil(ctx context.Context, pib int64) (*time.Time, error) {
	left, err := s.rdb.PTTL(ctx, darkKey(pib)).Result()
	if err != nil {
		return nil, fmt.Errorf("dark: %w", err)
	}
	if left <= 0 {
		return nil, nil
	}
	t := s.now().Add(left)
	return &t, nil
}

// Dark is whether pib is dark now.
func (s *Marks) Dark(ctx context.Context, pib int64) (bool, error) {
	n, err := s.rdb.Exists(ctx, darkKey(pib)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return false, fmt.Errorf("dark: %w", err)
	}
	return n == 1, nil
}
