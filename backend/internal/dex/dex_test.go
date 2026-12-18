package dex_test

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type world struct {
	db     *pgxpool.Pool
	s      *dex.Service
	runs   map[string]runs.Run // by name
	firsts []dex.First
}

// newWorld has Pibs a (Sapphire, Magma), b (Ruby, Aqua) and c (Emerald, Magma), one run each, on
// the given ROMs, or on cartridge rows without files when there are none.
func newWorld(t *testing.T, roms ...[]byte) *world {
	t.Helper()
	ctx := context.Background()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, rom := range roms {
		if _, err := cs.Upload(ctx, rom); err != nil {
			t.Fatal(err)
		}
	}
	if len(roms) == 0 {
		for _, g := range []string{"ruby", "sapphire", "emerald"} {
			if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g); err != nil {
				t.Fatal(err)
			}
		}
	}
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	w := &world{db: db, s: dex.New(db, rs, ps, cs), runs: map[string]runs.Run{}}
	w.s.OnFirst = func(f dex.First) { w.firsts = append(w.firsts, f) }
	for _, p := range []struct {
		name string
		side runs.Side
		game carts.Game
	}{{"a", runs.Magma, carts.GameSapphire}, {"b", runs.Aqua, carts.GameRuby}, {"c", runs.Magma, carts.GameEmerald}} {
		pib, err := ps.Ensure(ctx, p.name+"@x.io", p.name)
		if err != nil {
			t.Fatal(err)
		}
		if w.runs[p.name], err = rs.Start(ctx, pib.ID, p.side, p.game); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// set is a Pokédex bitset with these National Dex numbers.
func set(dex ...uint16) (b [52]byte) {
	for _, d := range dex {
		b[(d-1)/8] |= 1 << ((d - 1) % 8)
	}
	return b
}

func (w *world) record(t *testing.T, name string, owned, seen [52]byte) {
	t.Helper()
	if err := w.s.Record(context.Background(), w.runs[name].ID, gen3.Snapshot{Owned: owned, Seen: seen}); err != nil {
		t.Fatal(err)
	}
}

func (w *world) rows(t *testing.T, name string) int {
	t.Helper()
	var n int
	if err := w.db.QueryRow(context.Background(), "SELECT count(*) FROM dex_owners WHERE pib_id = $1", w.runs[name].PibID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRecordAndList(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	now := t0.Add(48 * time.Hour)
	w.s.Now = func() time.Time { return now }
	w.s.Firsts = func(_ context.Context, run int64) (map[uint16]time.Time, map[uint16]time.Time, error) {
		if run == w.runs["a"].ID { // a's game saw Bulbasaur an hour before catching it
			return map[uint16]time.Time{1: t0.Add(-time.Hour)}, map[uint16]time.Time{1: t0}, nil
		}
		return nil, nil, nil
	}
	w.s.Tiers = func(context.Context) (t [387]dex.Tier) {
		t[359], t[150] = dex.Tier{Letter: "B", Points: 45}, dex.Tier{Letter: "S+", Points: 100}
		return t
	}

	// First reports: a caught 1 (its events date it) and 4 (before records) and saw 7; b caught 1
	// and 25. Nobody is toasted for what they had.
	w.record(t, "a", set(1, 4), set(1, 4, 7))
	w.record(t, "b", set(1, 25), set(1, 25))
	if n := w.rows(t, "a"); n != 5 || len(w.firsts) != 0 {
		t.Fatalf("a's rows %d, firsts %v", n, w.firsts)
	}
	// b catches Absol: the server's first. a's, a minute later, is not.
	w.record(t, "b", set(1, 25, 359), set(1, 25, 359))
	absolAt := now
	now = now.Add(time.Minute)
	w.record(t, "a", set(1, 4, 359), set(1, 4, 7, 359))
	w.record(t, "a", set(1, 4, 359), set(1, 4, 7, 359)) // the same report again changes nothing
	if len(w.firsts) != 1 || w.firsts[0] != (dex.First{Pib: w.runs["b"].PibID, Name: "b", Side: runs.Aqua, Species: 359}) {
		t.Fatalf("firsts %+v", w.firsts)
	}
	// The daily report's firsts: Absol in its day; Bulbasaur never (b had one before records).
	if fs, err := w.s.FirstsBetween(ctx, absolAt.Add(-time.Hour), absolAt.Add(time.Hour)); err != nil || len(fs) != 1 || fs[0] != w.firsts[0] {
		t.Fatalf("firsts between = %+v %v", fs, err)
	}
	if fs, err := w.s.FirstsBetween(ctx, t0.Add(-time.Hour), t0.Add(time.Hour)); err != nil || len(fs) != 0 {
		t.Fatalf("firsts around Bulbasaur = %+v %v", fs, err)
	}
	// b's run archived since: still the first, with no side.
	if _, err := w.db.Exec(ctx, "UPDATE runs SET active = false WHERE id = $1", w.runs["b"].ID); err != nil {
		t.Fatal(err)
	}
	if fs, err := w.s.FirstsBetween(ctx, absolAt.Add(-time.Hour), absolAt.Add(time.Hour)); err != nil || len(fs) != 1 || fs[0].Side != "" {
		t.Fatalf("firsts of an archived run = %+v %v", fs, err)
	}
	if _, err := w.db.Exec(ctx, "UPDATE runs SET active = true WHERE id = $1", w.runs["b"].ID); err != nil {
		t.Fatal(err)
	}
	// c's first report, then a torn one: 11 new species at once is dropped.
	w.record(t, "c", set(1), set(1))
	w.record(t, "c", set(1), set(1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14))
	if n := w.rows(t, "c"); n != 2 {
		t.Fatalf("c's rows %d after a torn read", n)
	}

	d, err := w.s.List(ctx, w.runs["a"].PibID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Species) != 386 {
		t.Fatalf("%d species", len(d.Species))
	}
	bulba, ivy, squirtle, absol, treecko := d.Species[0], d.Species[3], d.Species[6], d.Species[358], d.Species[251]
	if bulba.Caught != (dex.Sides{Magma: 2, Aqua: 1}) || bulba.Seen != (dex.Sides{Magma: 2, Aqua: 1}) || bulba.Mine != "caught" ||
		bulba.FirstCaught.Pib != w.runs["a"].PibID || !bulba.FirstCaught.At.Equal(t0) || !bulba.FirstSeen.At.Equal(t0.Add(-time.Hour)) {
		t.Errorf("Bulbasaur %+v", bulba)
	}
	if ivy.FirstCaught == nil || ivy.FirstCaught.At != nil || ivy.FirstCaught.Name != "a" || ivy.FirstCaught.Side != runs.Magma {
		t.Errorf("Charmander (before records) %+v", ivy.FirstCaught)
	}
	if squirtle.Mine != "seen" || squirtle.Caught != (dex.Sides{}) || squirtle.FirstCaught != nil {
		t.Errorf("Squirtle %+v", squirtle)
	}
	if absol.FirstCaught.Pib != w.runs["b"].PibID || !absol.FirstCaught.At.Equal(absolAt) || absol.Tier != "B" || absol.Points != 45 || absol.Hoenn != 152 {
		t.Errorf("Absol %+v", absol)
	}
	if treecko.Hoenn != 1 || bulba.Hoenn != 0 || bulba.Name != "" { // no cartridge read: no names
		t.Errorf("Treecko %+v, Bulbasaur %+v", treecko, bulba)
	}
	// Leaders count firsts with a known time: a's Bulbasaur, b's Absol.
	if len(d.Leaders) != 2 || d.Leaders[0] != (dex.Leader{Pib: w.runs["a"].PibID, Name: "a", Side: runs.Magma, Firsts: 1}) ||
		d.Leaders[1].Name != "b" {
		t.Errorf("leaders %+v", d.Leaders)
	}

	c, err := w.s.Card(ctx, w.runs["b"].PibID, 359)
	if err != nil || len(c.Owners.Magma) != 1 || c.Owners.Magma[0].Name != "a" || len(c.Owners.Aqua) != 1 || c.Mine != "caught" ||
		c.Where == nil || len(c.Where) != 0 { // seen, but no cartridge read: nowhere yet

		t.Fatalf("Absol's card %+v %v", c, err)
	}
	if c, err := w.s.Card(ctx, w.runs["b"].PibID, 150); err != nil || c.Where != nil || c.FirstSeen != nil || c.Tier != "" || c.Points != 0 {
		t.Fatalf("Mewtwo, unseen: %+v %v", c, err)
	}
	if _, err := w.s.Card(ctx, 0, 387); !errors.Is(err, dex.ErrNoSpecies) {
		t.Fatalf("387: %v", err)
	}
	if _, err := w.s.Sprite(ctx, 359); !errors.Is(err, dex.ErrNoSprite) {
		t.Fatalf("sprite without a cartridge: %v", err)
	}
	if _, err := w.s.Sprite(ctx, 150); !errors.Is(err, dex.ErrUnseen) {
		t.Fatalf("an unseen species' sprite: %v", err)
	}
	if _, err := w.s.PublicSprite(ctx, 243); !errors.Is(err, dex.ErrNoSprite) {
		t.Fatalf("unseen broadcast legendary should not return ErrUnseen: %v", err)
	}
	if _, err := w.s.PublicSprite(ctx, 25); !errors.Is(err, dex.ErrUnseen) {
		t.Fatalf("non-broadcast species on PublicSprite: %v", err)
	}

	h := dex.Handlers{S: w.s, PibOf: func(context.Context) int64 { return w.runs["a"].PibID }}
	for _, tc := range []struct {
		f    http.HandlerFunc
		path string
		code int
		has  string
	}{
		{h.List, "", 200, `"n":359`},
		{h.Card, "359", 200, `"owners":{"magma":[{"pib":`},
		{h.Card, "abc", 404, ""},
		{h.Card, "0", 404, ""},
		{h.Sprite, "25.gif", 404, ""},
		{h.Sprite, "25.png", 404, ""},
	} {
		req := httptest.NewRequest("GET", "/", nil)
		req.SetPathValue("n", tc.path)
		req.SetPathValue("file", tc.path)
		rec := httptest.NewRecorder()
		tc.f(rec, req)
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.has) || strings.Contains(rec.Body.String(), "@x.io") {
			t.Errorf("%s: %d %s", tc.path, rec.Code, rec.Body)
		}
	}

	// A prize Mew in c's PC whose Pokédex flags were never set (a gift from before BoxMon set them):
	// holding it is having caught it, so its sprite is no longer hidden.
	if err := w.s.Record(ctx, w.runs["c"].ID, gen3.Snapshot{Owned: set(1), Seen: set(1), Held: set(151)}); err != nil {
		t.Fatal(err)
	}
	if n := w.rows(t, "c"); n != 4 {
		t.Fatalf("c's rows %d with a held Mew", n)
	}
	if _, err := w.s.Sprite(ctx, 151); !errors.Is(err, dex.ErrNoSprite) {
		t.Fatalf("a held species' sprite: %v", err)
	}
	// Trusted (a veterans Pokédex import, ev:game's dex_import): the same jump is recorded whole, once.
	trusted := true
	imported := func() bool { ok := trusted; trusted = false; return ok }
	apply := func(seen [52]byte) {
		t.Helper()
		if err := pgx.BeginFunc(ctx, w.db, func(tx pgx.Tx) error {
			return w.s.Apply(ctx, tx, now, w.runs["c"].ID, gen3.Snapshot{Owned: set(1), Seen: seen}, imported)
		}); err != nil {
			t.Fatal(err)
		}
	}
	apply(set(1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14))
	if n := w.rows(t, "c"); n != 15 {
		t.Fatalf("c's rows %d after a trusted import", n)
	}
	apply(set(1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26))
	if n := w.rows(t, "c"); n != 15 {
		t.Fatalf("c's rows %d: the trust was taken twice", n)
	}
}

// TestCartridgeROMs reads names, sprites, the gym badges and where to find from the three ROMs in $PPPP_TEST_ROMS
// (never committed). Skips without all three.
func TestCartridgeROMs(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	var roms [][]byte
	games := map[gen3.Game]bool{}
	for _, p := range paths {
		rom, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if r, ok := gen3.Identify(rom); ok && !games[r.Game] {
			games[r.Game] = true
			roms = append(roms, rom)
		}
	}
	if len(roms) != 3 {
		t.Skip("PPPP_TEST_ROMS has not Ruby, Sapphire and Emerald")
	}
	ctx := context.Background()
	w := newWorld(t, roms...)
	w.record(t, "a", set(359), set(335, 359))

	d, err := w.s.List(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if d.Species[358].Name != "Absol" || d.Species[334].Name != "Zangoose" || d.Species[149].Name != "" {
		t.Errorf("names: %q %q %q", d.Species[358].Name, d.Species[334].Name, d.Species[149].Name)
	}
	z, err := w.s.Card(ctx, 0, 335) // Zangoose: wild in Ruby alone
	if err != nil || len(z.Where) != 3 || z.Where[0].Game != carts.GameRuby || !z.Where[0].Only || len(z.Where[0].Slots) == 0 ||
		z.Where[1].Only || len(z.Where[1].Slots) != 0 || z.Where[2].Only {
		t.Fatalf("Zangoose %+v %v", z.Where, err)
	}
	a, err := w.s.Card(ctx, 0, 359)
	if err != nil || len(a.Where) != 3 || a.Where[0].Only || a.Where[0].Slots[0].Place != "Route 120" {
		t.Fatalf("Absol %+v %v", a.Where, err)
	}
	b, err := w.s.Sprite(ctx, 359)
	if err != nil {
		t.Fatal(err)
	}
	if img, err := png.Decode(bytes.NewReader(b)); err != nil || img.Bounds().Dx() != 64 {
		t.Fatalf("sprite: %v", err)
	}
	if _, err := w.s.Sprite(ctx, 150); !errors.Is(err, dex.ErrUnseen) { // Mewtwo: nobody has seen it
		t.Fatalf("an unseen species' sprite: %v", err)
	}
	// Shadow: the seen sprite as it is, an unseen one as a one-colour silhouette.
	if sb, err := w.s.Shadow(ctx, 359); err != nil || !bytes.Equal(sb, b) {
		t.Fatalf("seen Absol's shadow should be its sprite: %v", err)
	}
	sh, err := w.s.Shadow(ctx, 150)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(sh))
	if err != nil {
		t.Fatal(err)
	}
	shades, visible := map[uint32]bool{}, 0
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if r, g, bl, al := img.At(x, y).RGBA(); al != 0 {
				visible++
				shades[r<<16^g<<8^bl] = true
			}
		}
	}
	if visible == 0 || len(shades) != 1 {
		t.Fatalf("Mewtwo's silhouette: %d visible pixels in %d colours", visible, len(shades))
	}
	for n := 1; n <= 8; n++ { // the gym badges, 16x16 each
		b, err := w.s.Badge(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		if img, err := png.Decode(bytes.NewReader(b)); err != nil || img.Bounds().Dx() != 16 || img.Bounds().Dy() != 16 {
			t.Fatalf("badge %d: %v", n, err)
		}
	}
	if _, err := w.s.Badge(ctx, 9); !errors.Is(err, dex.ErrNoBadge) {
		t.Fatalf("badge 9: %v", err)
	}
}
