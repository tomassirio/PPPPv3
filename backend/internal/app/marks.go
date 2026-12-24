package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/nuzlocke"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// marks is the recorder's hook for ground: a report's blackouts become stains, and an active report
// (a key in the last 5 minutes) marks the Pib's zone for the other side's turf map. runOf is
// runs.ByID; it is asked only when there is something to mark. wipe says whether a blackout killed a
// USOABDNTT party (wipeOf); the recorder runs the rules before marks, so the report's deaths are in.
func marks(s *ground.Marks, runOf func(context.Context, int64) (runs.Run, error), wipe func(context.Context, runs.Run, gen3.Snapshot) *ground.Wipe) func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool) {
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
			if err := s.Stain(ctx, r.PibID, game, e, wipe(ctx, r, snap)); err != nil {
				slog.Error("stain not left", "pib", r.PibID, "err", err)
			}
		}
		if active {
			zone, _ := gen3.ZoneOf(game, snap.MapGroup, snap.MapNum)
			if err := s.Seen(ctx, string(r.Side), zone); err != nil {
				slog.Error("footprint not left", "pib", r.PibID, "err", err)
			}
		}
	}
}

// wipeOf is marks' wipe: a blackout is a Nuzlocke wipe when every Pokémon of the blackout report's
// party (eggs aside) is in the run's Graveyard, joined on their keys (personality, OT id): exactly the
// party that fell, with no time window, and nothing for a blackout the rules did not judge (rules
// off, cleared, a spared faint, a failed write). Over when the rules ended the run (game over).
// graveyard is nuzlocke.Service.Graveyard.
func wipeOf(graveyard func(context.Context, int64) ([]nuzlocke.Grave, error)) func(context.Context, runs.Run, gen3.Snapshot) *ground.Wipe {
	return func(ctx context.Context, r runs.Run, snap gen3.Snapshot) *ground.Wipe {
		graves, err := graveyard(ctx, r.ID)
		if err != nil {
			slog.Error("stain: graveyard", "run", r.ID, "err", err)
			return nil
		}
		if len(graves) == 0 {
			return nil
		}
		dead := map[gen3.Key]nuzlocke.Grave{}
		for _, g := range graves {
			dead[g.Key] = g
		}
		w := &ground.Wipe{Over: r.EndReason == "nuzlocke"}
		for _, m := range snap.Party {
			if m.Egg || gen3.IsHMDitto(m) {
				continue
			}
			g, ok := dead[m.Key()]
			if !ok {
				return nil
			}
			w.Fallen = append(w.Fallen, ground.Fallen{Nick: g.Nick, Species: g.Species, Level: g.Level})
		}
		if len(w.Fallen) == 0 {
			return nil
		}
		return w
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
