package app

import (
	"archive/tar"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/events"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// TestReadVeteransV1 reads v1's archive as the user runs it (skipped without it).
func TestReadVeteransV1(t *testing.T) {
	home, _ := os.UserHomeDir()
	f, err := os.Open(filepath.Join(home, "Workspace/Personal/PPPP/data/v1-archive-20261123/backend-data.tgz"))
	if err != nil {
		t.Skip("no v1 archive")
	}
	defer f.Close()
	cs, _, err := readVeterans("v1", f)
	if err != nil || len(cs) != 1 {
		t.Fatalf("%d collections, %v", len(cs), err)
	}
	c := cs[0]
	if c.Source != "v1" || c.Email != "" || c.Game != "red" || len(c.Mons) < 60 {
		t.Fatalf("v1: %s %s, %d Pokémon", c.Source, c.Game, len(c.Mons))
	}
	for _, m := range c.Mons {
		if m.Ribbon != gen3.RibbonV1 || m.Dex < 1 || m.Dex > 151 {
			t.Fatalf("v1 Pokémon %d/%d: dex %d ribbon %x", m.Box, m.Slot, m.Dex, m.Ribbon)
		}
	}
}

// TestReadVeteransV2 tars the local v2 test saves the way the cluster's would come ({email}/...,
// history/ inside) and reads them (skipped without them).
func TestReadVeteransV2(t *testing.T) {
	home, _ := os.UserHomeDir()
	root := filepath.Join(home, "Workspace/Personal/PPPPv2/data/saves")
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	files := 0
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Ext(p) != ".sav" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		tw.WriteHeader(&tar.Header{Name: "./" + filepath.ToSlash(rel), Mode: 0o644, Size: int64(len(b)), ModTime: info.ModTime(), Typeflag: tar.TypeReg})
		tw.Write(b)
		files++
		return nil
	})
	tw.Close()
	if files == 0 {
		t.Skip("no v2 test saves")
	}
	cs, skipped, err := readVeterans("v2", &buf)
	if err != nil || len(cs) == 0 {
		t.Fatalf("%d collections, %d skipped, %v", len(cs), skipped, err)
	}
	for _, c := range cs {
		if c.Source != "v2" || c.Email == "" || c.Game == "red" {
			t.Fatalf("v2 collection %s %s", c.Source, c.Game)
		}
		for _, m := range c.Mons {
			if !m.Egg && m.Ribbon != gen3.RibbonV2 {
				t.Fatal("a v2 Pokémon without the PPPPv2 Ribbon")
			}
		}
	}
	t.Logf("%d files, %d veterans, %d unreadable", files, len(cs), skipped)
}

func TestHoennCaught(t *testing.T) {
	var owned [52]byte
	for _, n := range gen3.HoennDex[:200] {
		owned[(n-1)/8] |= 1 << ((n - 1) % 8)
	}
	if n := hoennCaught(owned); n != 200 {
		t.Fatalf("200 Hoenn species, no Jirachi or Deoxys: %d", n)
	}
	n := gen3.HoennDex[150]
	owned[(n-1)/8] &^= 1 << ((n - 1) % 8)
	if n := hoennCaught(owned); n != 199 {
		t.Fatalf("one gone: %d", n)
	}
}

// TestSerial: a call while one runs is not lost: it runs once more after (two asks, one rerun).
func TestSerial(t *testing.T) {
	var runs atomic.Int32
	in, out := make(chan bool), make(chan bool)
	f := serial(func(pib, run int64) {
		if runs.Add(1) == 1 {
			in <- true
			<-out
		}
	})
	done := make(chan bool)
	go func() { f(1, 1); done <- true }()
	<-in
	f(1, 1)
	f(1, 1)
	out <- true
	<-done
	if n := runs.Load(); n != 2 {
		t.Fatalf("%d runs, want 2", n)
	}
}

// TestVetApply: ev:game's veterans reader. No milestone before the Hall of Fame; after it, the Hall
// of Fame and a 21 streak, at the report's time, sent and toasted once; nothing sent without effects.
func TestVetApply(t *testing.T) {
	db := testkit.Postgres(t)
	ctx := context.Background()
	var pib, run int64
	if err := db.QueryRow(ctx, `WITH p AS (INSERT INTO pibs (email, name, handle) VALUES ('a@x.io', 'ash', 'ash') RETURNING id),
		c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', 'x') RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'emerald', 'magma' FROM p, c RETURNING pib_id, id`).Scan(&pib, &run); err != nil {
		t.Fatal(err)
	}
	cleared := (*time.Time)(nil)
	var toasts, sent int
	svc := veterans.New(db)
	runOf := func(context.Context, int64) (runs.Run, error) {
		return runs.Run{ID: run, PibID: pib, Active: true, ClearedAt: cleared}, nil
	}
	apply := func(fx effects, at time.Time, snap gen3.Snapshot) {
		t.Helper()
		e := events.Event{At: at, Kind: "report", Pib: pib, Run: run}
		if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return vetApply(svc, runOf, fx)(ctx, tx, e, snap, gameReport{}) }); err != nil {
			t.Fatal(err)
		}
	}
	fx := effects{toast: func(int64, string) { toasts++ }, send: func(int64, any) { sent++ }}
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	snap := gen3.Snapshot{Tower: [2]uint16{3, 21}}
	apply(fx, t0, snap)
	if sent != 0 {
		t.Fatal("a milestone before the Hall of Fame")
	}
	if v, err := svc.View(ctx, run, "a@x.io", veterans.Names{}); err != nil || v.Progress == nil || v.Progress.Tower != 21 || v.Progress.HallOfFame {
		t.Fatalf("progress %+v, %v", v.Progress, err)
	}
	// A clear stamped after the report (a replay of an older one) is not its Hall of Fame.
	later := t0.Add(time.Hour)
	cleared = &later
	apply(fx, t0.Add(time.Minute), snap)
	if sent != 0 {
		t.Fatal("a milestone from a clear that came later")
	}
	apply(fx, t0.Add(2*time.Hour), snap)
	apply(fx, t0.Add(3*time.Hour), snap)
	if sent != 2 || toasts != 1 { // the Hall of Fame and tower21, once each; tower21 toasts
		t.Fatalf("sent %d, toasts %d", sent, toasts)
	}
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM vet_milestones WHERE run_id = $1 AND at = $2", run, t0.Add(2*time.Hour)).Scan(&n); err != nil || n != 2 {
		t.Fatalf("milestones at the report's time: %d %v", n, err)
	}
	// Once in the Hall of Fame, it stays (a new game in the cartridge), and a replay sends nothing.
	cleared, sent = nil, 0
	apply(effects{}, t0.Add(4*time.Hour), gen3.Snapshot{Tower: [2]uint16{0, 0}})
	if v, _ := svc.View(ctx, run, "a@x.io", veterans.Names{}); v.Progress == nil || !v.Progress.HallOfFame {
		t.Fatalf("progress after a new game %+v", v.Progress)
	}
}
