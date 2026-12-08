package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// marks is the recorder's hook for ground: a report's blackouts become stains, and an active report
// (a key in the last 5 minutes) marks the Pib's zone for the other side's turf map. runOf is
// runs.ByID; it is asked only when there is something to mark.
func marks(s *ground.Marks, runOf func(context.Context, int64) (runs.Run, error)) func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool) {
	return func(ctx context.Context, run int64, snap gen3.Snapshot, events []gen3.Event, active bool) {
		var blackouts []gen3.Event
		for _, e := range events {
			if e.Kind == "blackout" {
				blackouts = append(blackouts, e)
			}
		}
		if len(blackouts) == 0 && !active {
			return
		}
		r, err := runOf(ctx, run)
		if err != nil {
			slog.Error("marks: run", "run", run, "err", err)
			return
		}
		game := gen3.Game(r.Game)
		for _, e := range blackouts {
			if err := s.Stain(ctx, r.PibID, game, e); err != nil {
				slog.Error("stain not left", "pib", r.PibID, "err", err)
			}
		}
		if active {
			zone, _ := gen3.ZoneOf(game, snap.MapGroup, snap.MapNum)
			if err := s.Seen(ctx, r.PibID, string(r.Side), zone); err != nil {
				slog.Error("footprint not left", "pib", r.PibID, "err", err)
			}
		}
	}
}

// replays hands each blackout's GIF to ground off the link's read loop (fleet.OnReplay must not block).
func replays(s *ground.Marks) func(pib int64, gif []byte) {
	return func(pib int64, gif []byte) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := s.Replay(ctx, pib, gif); err != nil {
				slog.Error("replay not kept", "pib", pib, "err", err)
			}
		}()
	}
}
