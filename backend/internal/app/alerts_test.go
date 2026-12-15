package app

import (
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/alerts"
	"github.com/tomassirio/PPPPv3/backend/internal/chat"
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
	if got := tierText("Magma Gym Leader", "C"); got != "You are now a Gym Leader · C" {
		t.Errorf("tier = %q", got)
	}
	if got := tierText("Aqua Elite Four", "B"); got != "You are now an Elite Four · B" {
		t.Errorf("tier = %q", got)
	}
	for _, c := range []struct {
		kind          string
		ch            chat.Channel
		text          string
		wantKind      alerts.Kind
		want, wantRef string
	}{
		{"dm", chat.DM, "rematch at 9?", alerts.DM, "ANA: rematch at 9?", "dm:7"},
		{"mention", chat.Team, "@JO look", alerts.Mention, "ANA mentioned you in Team: @JO look", "team:42"},
		{"mention", chat.All, "@all hi", alerts.Mention, "ANA mentioned you in Everyone: @all hi", "all:42"},
		{"mention", chat.Say, "@JO here", alerts.Mention, "ANA mentioned you in Nearby: @JO here", "say:42"},
	} {
		l := chat.Line{ID: 42, Ch: c.ch, From: chat.From{Pib: 7, Handle: "ANA"}, Text: c.text}
		if kind, got, ref := mentionAlert(c.kind, l); kind != c.wantKind || got != c.want || ref != c.wantRef {
			t.Errorf("%s: %s %q %q", c.ch, kind, got, ref)
		}
	}
}
