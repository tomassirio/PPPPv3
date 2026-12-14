package veterans_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
	"github.com/tomassirio/PPPPv3/backend/internal/veterans"
)

// run makes a Pib with email and an Emerald run; its id.
func run(t *testing.T, db *pgxpool.Pool, email string) int64 {
	var id int64
	if err := db.QueryRow(context.Background(), `WITH p AS (INSERT INTO pibs (email, name, handle) VALUES ($1, $1, split_part($1, '@', 1)) RETURNING id),
		c AS (INSERT INTO cartridges (game, revision, sha1) VALUES ('emerald', '1.0', gen_random_uuid()::text) RETURNING id)
		INSERT INTO runs (pib_id, cartridge_id, game, side) SELECT p.id, c.id, 'emerald', 'magma' FROM p, c RETURNING id`, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestVeterans(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	s := veterans.New(db)
	dex := func(ns ...int) []byte {
		b := make([]byte, 32)
		for _, n := range ns {
			b[(n-1)/8] |= 1 << ((n - 1) % 8)
		}
		return b
	}
	pika := gen3.Foreign{Dex: 25, Name: "SPARKY", Level: 30, PID: 12, Moves: [4]uint16{84}, Ribbon: gen3.RibbonV1}
	if err := s.Import(ctx, veterans.Collection{Source: "v1", Game: "red", Trainer: "AAAA", Seen: dex(1, 25), Caught: dex(25),
		Mons: []veterans.Mon{{Box: 0, Slot: 0, Foreign: pika}, {Box: 2, Slot: 3, Foreign: gen3.Foreign{Dex: 1, Level: 5}}}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Import(ctx, veterans.Collection{Source: "v2", Email: " Vet@X.io", Game: "crystal", Trainer: "TUVI", Seen: dex(152), Caught: dex(152),
		Mons: []veterans.Mon{{Box: 0, Slot: 0, Foreign: gen3.Foreign{Dex: 152, Name: "CHIKO", Level: 50, Ribbon: gen3.RibbonV2}}, {Box: 0, Slot: 1, Egg: true, Foreign: gen3.Foreign{Dex: 175}}}}); err != nil {
		t.Fatal(err)
	}
	vet, other, stranger := run(t, db, "vet@x.io"), run(t, db, "nobody@x.io"), run(t, db, "stranger@x.io")
	reach := func(run int64, kind string) (fresh bool, err error) { // as ev:game's reader does, in its transaction
		err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) (err error) { fresh, err = s.Reach(ctx, tx, time.Now(), run, kind); return err })
		return fresh, err
	}
	if n, err := s.ImportV1Players(ctx, []string{" Vet@X.io", "nobody@x.io", "", "not an email", "nobody@x.io"}); n != 2 || err != nil {
		t.Fatalf("v1 players %d, %v", n, err)
	}
	if v1, v2, _ := s.Veterans(ctx); !v2["vet@x.io"] || len(v2) != 1 || !v1["vet@x.io"] || !v1["nobody@x.io"] || len(v1) != 2 {
		t.Fatalf("veterans %v %v", v1, v2)
	}
	if v1, v2, _ := s.Who(ctx, "Nobody@x.io"); !v1 || v2 {
		t.Fatalf("who: %v %v", v1, v2)
	}

	v, err := s.View(ctx, vet, "vet@x.io", veterans.Names{Species: make([]string, 251)})
	if err != nil || !v.V1 || !v.V2 || v.Progress != nil || len(v.Sources) != 2 || v.Sources[0].Source != "v2" || v.Sources[0].Mons.Open ||
		v.Sources[0].Mons.Need != veterans.HallOfFame || v.Sources[1].Dex.Need != veterans.Tower21 || v.Sources[1].Mons.Need != veterans.HoennDex {
		t.Fatalf("view %+v %v", v, err)
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		_, err := s.SetProgress(ctx, tx, vet, veterans.Progress{Badges: 5, Tower: 3, Hoenn: 120})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.View(ctx, vet, "vet@x.io", veterans.Names{}); p.Progress == nil || p.Progress.Badges != 5 || p.Progress.Hoenn != 120 {
		t.Fatalf("progress %+v", p.Progress)
	}
	v1 := v.Sources[1]
	if v1.Trainer != "AAAA" || v1.Seen != 2 || v1.Caught != 1 || len(v1.Party) != 1 || len(v1.Boxes) != 2 || len(v1.Boxes[1]) != 1 ||
		v1.Party[0].Ribbon != "PPPPv1 Ribbon" || v1.Party[0].Moves[0] != "Move 84" || v1.Mons.How == "" {
		t.Fatalf("v1 source %+v", v1)
	}
	if o, _ := s.View(ctx, other, "nobody@x.io", veterans.Names{}); !o.V1 || o.V2 || len(o.Sources) != 1 {
		t.Fatalf("a v1 player sees v1 only: %+v", o)
	}
	if o, _ := s.View(ctx, stranger, "stranger@x.io", veterans.Names{}); o.V1 || len(o.Sources) != 0 {
		t.Fatalf("someone who played neither sees nothing: %+v", o)
	}
	reach(stranger, veterans.HoennDex)
	if err := s.Withdraw(ctx, stranger, "stranger@x.io", v1.Party[0].ID); !errors.Is(err, veterans.ErrNoMon) {
		t.Fatalf("v1's Pokémon for one who never played v1: %v", err)
	}

	chiko, egg := v.Sources[0].Party[0].ID, v.Sources[0].Party[1].ID
	if err := s.Withdraw(ctx, vet, "vet@x.io", chiko); !errors.Is(err, veterans.ErrLocked) {
		t.Fatalf("before the Hall of Fame: %v", err)
	}
	if err := s.Withdraw(ctx, other, "nobody@x.io", chiko); !errors.Is(err, veterans.ErrNoMon) {
		t.Fatalf("someone else's: %v", err)
	}
	if fresh, err := reach(vet, veterans.HallOfFame); !fresh || err != nil {
		t.Fatal(fresh, err)
	}
	if fresh, _ := reach(vet, veterans.HallOfFame); fresh {
		t.Fatal("reached twice")
	}
	if err := s.Withdraw(ctx, vet, "vet@x.io", egg); !errors.Is(err, veterans.ErrEgg) {
		t.Fatalf("egg: %v", err)
	}
	if err := s.Withdraw(ctx, vet, "vet@x.io", chiko); err != nil {
		t.Fatal(err)
	}
	if err := s.Withdraw(ctx, vet, "vet@x.io", chiko); !errors.Is(err, veterans.ErrTaken) {
		t.Fatalf("twice: %v", err)
	}
	if err := s.Withdraw(ctx, vet, "vet@x.io", v1.Party[0].ID); !errors.Is(err, veterans.ErrLocked) {
		t.Fatalf("v1 before the Hoenn Pokédex: %v", err)
	}
	mons, dexes, err := s.Pending(ctx, vet, "vet@x.io")
	if err != nil || len(mons) != 1 || mons[0].Name != "CHIKO" || len(dexes) != 1 || dexes[0].Source != "v2" || dexes[0].N != 1 {
		t.Fatalf("pending %+v %+v %v", mons, dexes, err)
	}
	if err := s.Full(ctx, vet, chiko); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.View(ctx, vet, "vet@x.io", veterans.Names{}); v.Sources[0].Party[0].State != "full" {
		t.Fatalf("full: %+v", v.Sources[0].Party[0])
	}
	if err := s.Delivered(ctx, vet, chiko); err != nil {
		t.Fatal(err)
	}
	if err := s.DexWritten(ctx, vet, dexes[0].Collection); err != nil {
		t.Fatal(err)
	}
	if mons, dexes, _ := s.Pending(ctx, vet, "vet@x.io"); len(mons) != 0 || len(dexes) != 0 {
		t.Fatalf("after delivery %+v %+v", mons, dexes)
	}
	v, _ = s.View(ctx, vet, "vet@x.io", veterans.Names{})
	if v.Sources[0].Party[0].State != "hoenn" || v.Sources[0].DexAt == nil || !v.Sources[0].Mons.Open {
		t.Fatalf("delivered: %+v", v.Sources[0])
	}

	// v1: the Pokédex at 21 in a row, the Pokémon at the Hoenn Pokédex; copies, for every v1 player.
	if _, err := reach(other, veterans.Tower21); err != nil {
		t.Fatal(err)
	}
	if _, dexes, _ := s.Pending(ctx, other, "nobody@x.io"); len(dexes) != 1 || dexes[0].Source != "v1" {
		t.Fatalf("tower21: %+v", dexes)
	}
	reach(other, veterans.HoennDex)
	reach(vet, veterans.HoennDex)
	for r, email := range map[int64]string{other: "nobody@x.io", vet: "vet@x.io"} {
		if err := s.Withdraw(ctx, r, email, v1.Party[0].ID); err != nil {
			t.Fatalf("run %d takes its copy: %v", r, err)
		}
	}

	// Importing again replaces by box and slot: withdrawals stay.
	pika.Level = 31
	if err := s.Import(ctx, veterans.Collection{Source: "v1", Game: "red", Trainer: "AAAA", Seen: dex(1, 25), Caught: dex(25),
		Mons: []veterans.Mon{{Box: 0, Slot: 0, Foreign: pika}}}); err != nil {
		t.Fatal(err)
	}
	if mons, _, _ := s.Pending(ctx, other, ""); len(mons) != 1 || mons[0].Level != 31 {
		t.Fatalf("re-import: %+v", mons)
	}
	var gone int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM vet_mons m WHERE box = 2 AND slot = 3
		AND NOT EXISTS (SELECT 1 FROM vet_withdrawals w WHERE w.mon = m.id)`).Scan(&gone); err != nil || gone != 0 {
		t.Fatalf("a Pokémon gone from the save stays listed: %d %v", gone, err)
	}
}
