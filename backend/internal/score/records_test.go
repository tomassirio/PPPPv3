package score_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
)

func TestRecords(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	counts := score.Counts{}
	w.s.Counts = func(context.Context, int64, bool) (score.Counts, error) { return counts, nil }
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	w.s.Now = func() time.Time { return at }
	a, b := w.runs["a"].PibID, w.runs["b"].PibID
	rec := func(pib int64) map[string]score.Record {
		t.Helper()
		rs, err := w.s.Records(ctx, pib)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]score.Record{}
		for _, r := range rs {
			out[r.ID] = r
		}
		return out
	}

	// A report sets what it shows; the speed records wait for their milestone.
	w.record(t, "a", gen3.Snapshot{DexOwned: 40, Captures: 55, TopLevel: 30, Badges: 0x7F, PlayHours: 10, Shinies: []uint32{7}})
	r := rec(a)
	if r["owned"].Value != 40 || r["catches"].Value != 55 || r["shinies"].Value != 1 || r["toplevel"].Value != 30 || r["playtime"].Value != 36000 {
		t.Errorf("after a report %+v", r)
	}
	if r["badges8"].At != nil || r["tower"].At != nil || r["owned"].Rank != 1 {
		t.Errorf("unset records %+v %+v, owned rank %d", r["badges8"], r["tower"], r["owned"].Rank)
	}

	// Only a beaten record moves: a lower owned count keeps the old one and its time.
	at = at.Add(time.Hour)
	w.record(t, "a", gen3.Snapshot{DexOwned: 30, Captures: 60, TopLevel: 30, Badges: 0xFF, PlayHours: 12})
	w.record(t, "a", gen3.Snapshot{DexOwned: 30, Captures: 60, TopLevel: 30, Badges: 0xFF, PlayHours: 13, GameClear: true})
	r = rec(a)
	if r["owned"].Value != 40 || !r["owned"].At.Equal(at.Add(-time.Hour)) || r["catches"].Value != 60 {
		t.Errorf("owned %+v catches %+v: want 40 from the first report, 60", r["owned"], r["catches"])
	}
	// Speed: the clock when the milestone first showed, never a later (higher) one.
	if r["badges8"].Value != 12*3600 || r["champion"].Value != 13*3600 {
		t.Errorf("badges8 %v champion %v, want 12 h and 13 h", r["badges8"].Value, r["champion"].Value)
	}

	// b is faster to 8 badges: #1 on an ascending board; a stays #1 on owned.
	w.record(t, "b", gen3.Snapshot{DexOwned: 20, Badges: 0xFF, PlayHours: 9})
	if r := rec(b); r["badges8"].Rank != 1 || r["owned"].Rank != 2 {
		t.Errorf("b badges8 rank %d owned rank %d, want 1 and 2", r["badges8"].Rank, r["owned"].Rank)
	}
	board, err := w.s.RecordBoard(ctx, "badges8", "", a)
	if err != nil || len(board.Rows) != 2 || board.Rows[0].Pib != b || board.Me != nil || !board.Record.Low {
		t.Errorf("badges8 board %+v %v", board, err)
	}
	if board, err = w.s.RecordBoard(ctx, "owned", runs.Aqua, a); err != nil || len(board.Rows) != 1 || board.Rows[0].Rank != 1 || board.Rows[0].Side != runs.Aqua {
		t.Errorf("aqua owned board %+v %v", board, err)
	}
	if _, err := w.s.RecordBoard(ctx, "nope", "", a); err == nil {
		t.Error("an unknown record has a board")
	}

	// The tick's check sets turf and streak.
	counts.Streak, counts.SeasonTurf = 4, 120.5
	if err := w.s.AchieveAll(ctx); err != nil {
		t.Fatal(err)
	}
	if r := rec(a); r["turf"].Value != 120.5 || r["streak"].Value != 4 {
		t.Errorf("turf %v streak %v, want 120.5 and 4", r["turf"].Value, r["streak"].Value)
	}

	// The card carries them; the Hall's holders are each record's #1.
	if c, err := w.s.Card(ctx, a); err != nil || len(c.Records) != len(score.RecordKinds) {
		t.Errorf("card records %d %v", len(c.Records), err)
	}
	hs, err := w.s.Holders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hs {
		if h.ID == "badges8" && h.Pib != b || h.ID == "owned" && h.Pib != a {
			t.Errorf("holder %+v", h)
		}
	}
}

func TestRecordBoardPinsMe(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	// 51 Pibs ahead of c on catches.
	for i := range score.BoardTop + 1 {
		p, err := w.ps.Ensure(ctx, strings.Repeat("x", i+1)+"@x.io", "x")
		if err != nil {
			t.Fatal(err)
		}
		r, err := w.rs.Start(ctx, p.ID, runs.Magma, "ruby")
		if err != nil {
			t.Fatal(err)
		}
		if err := w.s.Record(ctx, r.ID, gen3.Snapshot{Captures: 100}, nil); err != nil {
			t.Fatal(err)
		}
	}
	w.record(t, "c", gen3.Snapshot{Captures: 5})
	c := w.runs["c"].PibID
	b, err := w.s.RecordBoard(ctx, "catches", "", c)
	if err != nil || len(b.Rows) != score.BoardTop || b.Me == nil || b.Me.Rank != score.BoardTop+2 {
		t.Fatalf("board %d rows, me %+v, %v", len(b.Rows), b.Me, err)
	}
	h := score.Handlers{S: w.s, PibOf: func(context.Context) int64 { return c }}
	for q, want := range map[string]int{"id=catches&side=aqua": 200, "id=x": 400, "id=catches&side=x": 400} {
		rec := httptest.NewRecorder()
		h.RecordBoard(rec, httptest.NewRequest("GET", "/api/v1/records/board?"+q, nil))
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", q, rec.Code, want)
		}
	}
}

func TestFirsts(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.record(t, "a", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1}))
	w.record(t, "b", gen3.Snapshot{Badges: 1, Shinies: []uint32{1}}, ev("badge", map[string]any{"badge": 1}))
	w.record(t, "c", gen3.Snapshot{Shinies: []uint32{2}})
	fs, err := w.s.Firsts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, f := range fs {
		got[f.What] = f.Pib
	}
	if len(fs) != 2 || got["First badge"] != w.runs["a"].PibID || got["Shiny!"] != w.runs["b"].PibID {
		t.Errorf("firsts %+v", fs)
	}
}
