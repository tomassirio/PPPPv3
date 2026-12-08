package app

import (
	"context"
	"log/slog"
	"strconv"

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
func mentionText(kind, from, ch, text string) (alerts.Kind, string) {
	if kind == "dm" {
		return alerts.DM, from + ": " + text
	}
	return alerts.Mention, from + " mentioned you in " + chWord[ch]
}

// mentionAlerts feeds chat.Service.OnPing (social plan 2): pib gets a dm or mention alert for line id.
// Plain types so app needs no chat import yet; once chat merges, with ping := mentionAlerts(alertsSvc):
//
//	chatSvc.OnPing = func(ctx context.Context, pib int64, kind string, l chat.Line) { ping(ctx, pib, kind, l.From.Handle, string(l.Ch), l.Text, l.ID) }
func mentionAlerts(as *alerts.Service) func(ctx context.Context, pib int64, kind, from, ch, text string, id int64) {
	return func(ctx context.Context, pib int64, kind, from, ch, text string, id int64) {
		k, t := mentionText(kind, from, ch, text)
		if _, err := as.Add(ctx, pib, k, t, strconv.FormatInt(id, 10)); err != nil {
			slog.Error("mention alert", "pib", pib, "err", err)
		}
	}
}
