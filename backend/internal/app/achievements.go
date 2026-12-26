package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/feed"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

// counts is score.Service.Counts: what achievements read from feed, turf, report and the notes;
// turf's and the seasons' only on a full check.
func counts(rs *runs.Service, f *feed.Service, t *turf.Service, re *report.Service, n *ground.Notes) func(context.Context, int64, bool) (score.Counts, error) {
	return func(ctx context.Context, pib int64, full bool) (c score.Counts, err error) {
		if r, err := rs.Current(ctx, pib); err == nil {
			if c.Blackouts, err = f.Count(ctx, r.ID, "blackout"); err != nil {
				return c, err
			}
		} else if !errors.Is(err, runs.ErrNoRun) {
			return c, err
		}
		if c.Streak, err = re.Streak(ctx, pib); err != nil {
			return c, err
		}
		if c.Notes, c.BestGood, err = n.Feats(ctx, pib); err != nil {
			return c, err
		}
		if !full {
			return c, nil
		}
		if c.Zones, c.Heaviest, err = t.Captures(ctx, pib); err != nil {
			return c, err
		}
		if c.SeasonTurf, err = t.SeasonBest(ctx, pib); err != nil {
			return c, err
		}
		c.Season, c.Grand, err = re.Feats(ctx, pib)
		return c, err
	}
}

// unlockAlert is an unlock's bell text: "Champion unlocked · +40 points".
func unlockAlert(e score.Entry) string {
	return fmt.Sprintf("%s unlocked · +%d points", e.Name, score.TierPoints[e.Tier])
}

// unlocks is score.Service.OnUnlock: each unlock rings the Pib's bell (a bubble on their open tabs,
// over the game too); a gold one also posts "TOMAS unlocked Champion!" on Everyone.
func unlocks(ps *pibs.Service, as *alerts.Service, cs *chat.Service) func(context.Context, int64, []score.Entry) {
	return func(ctx context.Context, pib int64, es []score.Entry) {
		for _, e := range es {
			if _, err := as.Add(ctx, pib, alerts.Achieve, unlockAlert(e), fmt.Sprintf("%d:%s", pib, e.ID)); err != nil {
				slog.Error("achievement alert", "pib", pib, "id", e.ID, "err", err)
			}
			if e.Tier != "gold" {
				continue
			}
			p, err := ps.ByID(ctx, pib)
			if err == nil {
				bang := "!"
				if strings.HasSuffix(e.Name, "!") {
					bang = ""
				}
				err = cs.Announce(ctx, pib, p.Handle+" unlocked "+e.Name+bang)
			}
			if err != nil {
				slog.Error("achievement line", "pib", pib, "id", e.ID, "err", err)
			}
		}
	}
}
