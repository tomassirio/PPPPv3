package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
)

func TestSortAdminPlayersDefaultOnlineThenScorePoints(t *testing.T) {
	t1 := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	ps := []adminPlayer{
		{Pib: 1, Handle: "Zoe", Online: false, Score: 500, Points: 900, LastSeenAt: &t2, Origin: pibs.OriginSeed},
		{Pib: 2, Handle: "Ana", Online: true, Score: 100, Points: 200, LastSeenAt: &t1, Origin: pibs.OriginGoogle},
		{Pib: 3, Handle: "Ben", Online: true, Score: 300, Points: 50, LastSeenAt: &t1, Origin: pibs.OriginDev},
		{Pib: 4, Handle: "Cal", Online: false, Score: 500, Points: 1200, LastSeenAt: &t1, Origin: pibs.OriginGoogle},
	}

	sortAdminPlayers(ps, "default", "")
	want := []string{"Ben", "Ana", "Cal", "Zoe"}
	for i, w := range want {
		if ps[i].Handle != w {
			t.Fatalf("default sort pos %d = %s, want %s (full=%v)", i, ps[i].Handle, w, ps)
		}
	}

	sortAdminPlayers(ps, "handle", "asc")
	wantHandle := []string{"Ana", "Ben", "Cal", "Zoe"}
	for i, w := range wantHandle {
		if ps[i].Handle != w {
			t.Fatalf("handle sort pos %d = %s, want %s", i, ps[i].Handle, w)
		}
	}
}

func TestHistoryHeartbeatAndCategory(t *testing.T) {
	hbData, _ := json.Marshal(gameReport{Full: false})
	hb := events.Event{Kind: "report", Data: hbData}
	if !isHeartbeat(evGame, hb) {
		t.Fatal("empty report should be classified as heartbeat")
	}
	if cat := categoryOf(evGame, hb); cat != "heartbeat" {
		t.Fatalf("cat = %q, want heartbeat", cat)
	}

	fullNoEvents, _ := json.Marshal(gameReport{Full: true})
	if !isHeartbeat(evGame, events.Event{Kind: "report", Data: fullNoEvents}) {
		t.Fatal("full snapshot with no game events should be classified as heartbeat")
	}

	mapOnlyData, _ := json.Marshal(map[string]any{
		"events": []map[string]any{{"kind": "map", "data": map[string]any{"group": 0, "num": 9}}},
	})
	if !isHeartbeat(evGame, events.Event{Kind: "report", Data: mapOnlyData}) {
		t.Fatal("map-only transition report should be classified as low-level heartbeat/movement")
	}

	badgeData, _ := json.Marshal(map[string]any{
		"events": []map[string]any{{"kind": "badge", "data": map[string]any{"badge": 3}}},
	})
	badgeEv := events.Event{Kind: "report", Data: badgeData}
	if isHeartbeat(evGame, badgeEv) {
		t.Fatal("report with badge event should not be heartbeat")
	}
	if cat := categoryOf(evGame, badgeEv); cat != "milestones" {
		t.Fatalf("cat = %q, want milestones", cat)
	}
	if s := summary(badgeEv); s != "Earned Badge #3" {
		t.Fatalf("summary = %q, want 'Earned Badge #3'", s)
	}
}
