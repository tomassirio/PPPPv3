package ground

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Seen marks zone as walked by side now, for the other side's turf map (an active report: a key in
// the last 5 minutes). "" (a map of no zone) leaves none.
func (s *Marks) Seen(ctx context.Context, side, zone string) error {
	if zone == "" || side == "" {
		return nil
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
