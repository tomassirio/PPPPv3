package app

import (
	"context"
	"log/slog"
	"strconv"
	"strings"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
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

// tierText is a tier alert: "You are now a Gym Leader · C" from the sided title "Magma Gym Leader".
func tierText(sided, grade string) string {
	_, name, _ := strings.Cut(sided, " ")
	a := "a "
	if strings.ContainsRune("AEIOU", rune(name[0])) {
		a = "an "
	}
	return "You are now " + a + name + " · " + grade
}

// chWord names a chat channel in a mention alert.
var chWord = map[string]string{"team": "Team", "all": "Everyone", "say": "Nearby"}

// mentionAlert is a DM or mention alert for line l. Text: "ANA: rematch at 9?" or "CAMI mentioned you in
// Team: @jo look". Ref: where it links, "dm:<sender's pib>" (the conversation) or "<channel>:<line id>".
func mentionAlert(kind string, l chat.Line) (k alerts.Kind, text, ref string) {
	if kind == "dm" {
		return alerts.DM, l.From.Handle + ": " + l.Text, "dm:" + strconv.FormatInt(l.From.Pib, 10)
	}
	return alerts.Mention, l.From.Handle + " mentioned you in " + chWord[string(l.Ch)] + ": " + l.Text,
		string(l.Ch) + ":" + strconv.FormatInt(l.ID, 10)
}

// mentionAlerts is chat.Service.OnPing (social plan 2): pib gets a dm or mention alert for line l.
// brain.go wires it.
func mentionAlerts(as *alerts.Service) func(ctx context.Context, pib int64, kind string, l chat.Line) {
	return func(ctx context.Context, pib int64, kind string, l chat.Line) {
		k, t, ref := mentionAlert(kind, l)
		if _, err := as.Add(ctx, pib, k, t, ref); err != nil {
			slog.Error("mention alert", "pib", pib, "err", err)
		}
	}
}
