package chat_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/chat"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestHistory(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, chat.Limits{MaxLen: 300})
	ana, jo, cami, lu := w.pib("ana", runs.Magma), w.pib("jo", runs.Magma), w.pib("cami", runs.Aqua), w.pib("lu", "")
	texts := func(ls []chat.Line) (out []string) {
		for _, l := range ls {
			out = append(out, l.Text)
		}
		return out
	}
	w.post(ana, chat.Team, "", "magma 1")
	w.post(cami, chat.Team, "", "aqua 1")
	w.post(jo, chat.Team, "", "magma 2")
	w.post(lu, chat.All, "", "all 1")
	dm, _ := w.post(ana, chat.DM, "cami", "dm ana-cami")
	w.post(jo, chat.DM, "cami", "dm jo-cami")
	w.post(cami, chat.DM, "ana", "dm cami-ana")
	w.maps[ana.ID] = "MAP_ROUTE101"
	w.post(ana, chat.Say, "", "said")

	got, err := w.s.History(ctx, jo.ID, chat.Team, 0, 0)
	if err != nil || len(got) != 2 || got[0].Text != "magma 2" || got[1].Text != "magma 1" || got[0].From.Handle != "jo" {
		t.Fatalf("magma team: %v %v", texts(got), err)
	}
	if got, _ := w.s.History(ctx, cami.ID, chat.Team, 0, 0); len(got) != 1 || got[0].Text != "aqua 1" {
		t.Fatalf("aqua team: %v", texts(got))
	}
	if _, err := w.s.History(ctx, lu.ID, chat.Team, 0, 0); !errors.Is(err, chat.ErrNoSide) {
		t.Fatalf("team without a side: %v", err)
	}
	if got, _ := w.s.History(ctx, lu.ID, chat.All, 0, 0); len(got) != 1 || got[0].Text != "all 1" {
		t.Fatalf("all: %v", texts(got))
	}
	got, _ = w.s.History(ctx, cami.ID, chat.DM, ana.ID, 0)
	if len(got) != 2 || got[0].Text != "dm cami-ana" || got[1].ID != dm.ID || got[1].To.Handle != "cami" {
		t.Fatalf("dm cami-ana: %+v", got)
	}
	if got, _ := w.s.History(ctx, cami.ID, chat.DM, ana.ID, got[0].ID); len(got) != 1 || got[0].ID != dm.ID {
		t.Fatalf("dm before: %v", texts(got))
	}
	if _, err := w.s.History(ctx, cami.ID, chat.DM, cami.ID, 0); !errors.Is(err, chat.ErrNoTarget) {
		t.Fatalf("dm with yourself: %v", err)
	}
	// The log: one's team, everyone and one's own DMs, never the other side's team or others' DMs.
	for _, c := range []struct {
		pib  int64
		want []string
	}{
		{ana.ID, []string{"dm cami-ana", "dm ana-cami", "all 1", "magma 2", "magma 1"}},
		{cami.ID, []string{"dm cami-ana", "dm jo-cami", "dm ana-cami", "all 1", "aqua 1"}},
		{lu.ID, []string{"all 1"}},
	} {
		if got, err := w.s.History(ctx, c.pib, chat.Log, 0, 0); err != nil || !slices.Equal(texts(got), c.want) {
			t.Fatalf("log of %d: %v %v, want %v", c.pib, texts(got), err, c.want)
		}
	}
	if got, _ := w.s.History(ctx, ana.ID, chat.Log, 0, dm.ID); !slices.Equal(texts(got), []string{"all 1", "magma 2", "magma 1"}) {
		t.Fatalf("log before: %v", texts(got))
	}
	if _, err := w.s.History(ctx, ana.ID, chat.Say, 0, 0); !errors.Is(err, chat.ErrBadChan) {
		t.Fatalf("say is never read back: %v", err)
	}
	if err := w.s.Delete(ctx, lu, mustFirst(t, w, lu.ID).ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.s.History(ctx, lu.ID, chat.All, 0, 0); len(got) != 0 {
		t.Fatalf("deleted line still read: %v", texts(got))
	}

	convs, err := w.s.DMs(ctx, cami.ID)
	if err != nil || len(convs) != 2 || convs[0].With.Handle != "ana" || convs[0].Last.Text != "dm cami-ana" || convs[1].With.Handle != "jo" {
		t.Fatalf("cami's dms: %+v %v", convs, err)
	}
	if convs[0].With.Online != (ana.ID%2 == 1) { // the world's Online: odd ids
		t.Fatalf("online in dms: %+v", convs[0].With)
	}
	people, err := w.s.People(ctx)
	if err != nil || len(people) != 4 || people[0].Handle != "ana" || people[0].Side != runs.Magma || people[3].Handle != "lu" || people[3].Side != "" {
		t.Fatalf("people: %+v %v", people, err)
	}
	if people[0].Online != (ana.ID%2 == 1) {
		t.Fatalf("online: %+v", people[0])
	}
}

// mustFirst is pib's newest line in all.
func mustFirst(t *testing.T, w *world, pib int64) chat.Line {
	got, err := w.s.History(context.Background(), pib, chat.All, 0, 0)
	if err != nil || len(got) == 0 {
		t.Fatalf("no line: %v", err)
	}
	return got[0]
}
