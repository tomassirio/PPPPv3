package app

import (
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestAlertTexts(t *testing.T) {
	z := gen3.Zone{ID: "route-104", Name: "Route 104"}
	if got := flipText(z, runs.Magma, runs.Aqua); got != "Aqua took Route 104" {
		t.Errorf("flip = %q", got)
	}
	if got := flipText(z, runs.Aqua, ""); got != "Aqua lost Route 104" {
		t.Errorf("lost = %q", got)
	}
	for _, c := range []struct {
		ch, text string
		kind     alerts.Kind
		want     string
	}{
		{"dm", "rematch at 9?", alerts.DM, "ANA: rematch at 9?"},
		{"team", "@JO look", alerts.Mention, "ANA mentioned you in Team"},
		{"all", "@all hi", alerts.Mention, "ANA mentioned you in Everyone"},
		{"say", "@JO here", alerts.Mention, "ANA mentioned you in Nearby"},
	} {
		if kind, got := mentionText("ANA", c.ch, c.text); kind != c.kind || got != c.want {
			t.Errorf("%s: %s %q", c.ch, kind, got)
		}
	}
}
