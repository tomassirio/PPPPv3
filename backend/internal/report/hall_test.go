package report_test

import (
	"context"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestHall(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana", "bo")
	ana := w.pib["ana"]
	to := *w.tick
	w.s.Seasons = func(context.Context) ([]report.Season, error) {
		return []report.Season{
			{N: 3, Cycle: 2, Pos: 1, From: to.AddDate(0, 0, -7), To: to, Winner: "", Prized: false},
			{N: 2, Cycle: 1, Pos: 2, From: to.AddDate(0, 0, -14), To: to.AddDate(0, 0, -7), Winner: "", Grand: "magma", Prized: true},
			{N: 1, Cycle: 1, Pos: 1, From: to.AddDate(0, 0, -21), To: to.AddDate(0, 0, -14), Winner: runs.Magma, Prized: true},
		}, nil
	}
	var asked int
	w.s.Podium = func(_ context.Context, _, _ time.Time, n int) (map[runs.Side][]report.Who, error) {
		asked++
		return map[runs.Side][]report.Who{runs.Magma: {{Pib: ana, Name: "ana", Side: runs.Magma, Points: 30}}, runs.Aqua: {{Pib: w.pib["bo"]}}}, nil
	}
	w.s.Holders = func(context.Context) ([]report.Holder, error) { return []report.Holder{{ID: "owned", Pib: ana}}, nil }
	if _, err := w.db.Exec(ctx, "INSERT INTO pack_picks (pib_id, season_n, pack) VALUES ($1, 2, 'towers')", ana); err != nil {
		t.Fatal(err)
	}
	h, err := w.s.Hall(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Seasons) != 3 || h.Seasons[0].Prize != "" || h.Seasons[1].Prize != "Master Ball" || h.Seasons[2].Prize != "Mew" {
		t.Fatalf("seasons %+v", h.Seasons)
	}
	// Only a won season has a podium, the winner's.
	if asked != 1 || len(h.Seasons[2].Podium) != 1 || h.Seasons[2].Podium[0].Pib != ana || len(h.Seasons[1].Podium) != 0 {
		t.Fatalf("podiums %+v, asked %d", h.Seasons, asked)
	}
	if len(h.Grands) != 1 || h.Grands[0].Season != 2 || len(h.Grands[0].Picks) != 1 || h.Grands[0].Picks[0].Pack != "Lugia + Ho-Oh" ||
		h.Grands[0].Picks[0].Name != "ana" || h.Grands[0].Picks[0].Side == "" {
		t.Fatalf("grands %+v", h.Grands)
	}
	if len(h.Holders) != 1 || h.Firsts == nil {
		t.Fatalf("holders %+v firsts %+v", h.Holders, h.Firsts)
	}
}
