package app

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var sideWord = map[runs.Side]string{runs.Magma: "Magma", runs.Aqua: "Aqua"}

// flipText is a flip alert: "Aqua took Route 104", or "Magma lost Route 104" when nobody holds it now.
func flipText(z gen3.Zone, from, to runs.Side) string {
	if to == "" {
		return sideWord[from] + " lost " + z.Name
	}
	return sideWord[to] + " took " + z.Name
}

// flipAlerts is turf.OnFlip: every Pib whose active run is on the side that held the zone gets a
// flip alert.
func flipAlerts(rs *runs.Service, as *alerts.Service) func(context.Context, gen3.Zone, runs.Side, runs.Side) {
	return func(ctx context.Context, z gen3.Zone, from, to runs.Side) {
		pibs, err := rs.OnSide(ctx, from)
		if err != nil {
			slog.Error("flip alerts", "zone", z.ID, "err", err)
			return
		}
		text := flipText(z, from, to)
		for _, p := range pibs {
			if _, err := as.Add(ctx, p, alerts.Flip, text, z.ID); err != nil {
				slog.Error("flip alert", "pib", p, "zone", z.ID, "err", err)
			}
		}
	}
}

// chWord names a chat channel in a mention alert.
var chWord = map[string]string{"team": "Team", "all": "Everyone", "say": "Nearby"}

// mentionText is a DM or mention alert: "ANA: rematch at 9?" or "CAMI mentioned you in Team".
func mentionText(from, ch, text string) (alerts.Kind, string) {
	if ch == "dm" {
		return alerts.DM, from + ": " + text
	}
	return alerts.Mention, from + " mentioned you in " + chWord[ch]
}

// mentionAlerts is chat.Service.OnMention (social plan 2): to gets a dm or mention alert for line id.
func mentionAlerts(as *alerts.Service) func(to int64, from, ch, text string, id int64) {
	return func(to int64, from, ch, text string, id int64) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		kind, t := mentionText(from, ch, text)
		if _, err := as.Add(ctx, to, kind, t, strconv.FormatInt(id, 10)); err != nil {
			slog.Error("mention alert", "pib", to, "err", err)
		}
	}
}
