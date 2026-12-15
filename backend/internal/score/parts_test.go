package score

import (
	"fmt"
	"slices"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// bst gives every species a total of 400 (D), Treecko's line 530 (A) and Slaking 670.
func bst() [387]int {
	var b [387]int
	for d := range b {
		b[d] = 400
	}
	b[252], b[253], b[254] = 530, 530, 530
	b[289] = 670
	return b
}

func set(dex ...uint16) (s [52]byte) {
	for _, d := range dex {
		s[(d-1)/8] |= 1 << ((d - 1) % 8)
	}
	return
}

func TestTiers(t *testing.T) {
	tiers := NewTiers(bst())
	for dex, want := range map[uint16]string{0: "F", 387: "F", 1: "D", 252: "A", 289: "B", 184: "B", 292: "C",
		384: "S+", 150: "S+", 385: "M", 151: "M", 380: "S", 145: "S"} {
		if got := tiers.Of(dex).Letter; got != want {
			t.Errorf("#%d: %s, want %s", dex, got, want)
		}
	}
	var none [387]int
	zero := NewTiers(none) // no cartridge yet: F but the legends
	if zero.Of(1).Letter != "F" || zero.Of(1).Pts != 5 || zero.Of(384).Letter != "S+" || !zero.Legendary(244) || zero.Legendary(1) {
		t.Fatal("tiers without totals")
	}
	for b, want := range map[int]string{525: "A", 524: "B", 480: "B", 479: "C", 420: "C", 340: "D", 339: "E", 300: "E", 299: "F"} {
		var totals [387]int
		totals[10] = b
		ts := NewTiers(totals)
		if got := ts.Of(10).Letter; got != want {
			t.Errorf("total %d: %s, want %s", b, got, want)
		}
	}
}

func TestParts(t *testing.T) {
	tiers := NewTiers(bst())
	if p := Of(gen3.Snapshot{}, gen3.Ruby, &tiers, false); p != (Parts{}) {
		t.Fatalf("a new game: %+v", p)
	}
	all := set(gen3.HoennDex[:]...)
	party := []gen3.Mon{}
	for range 6 {
		party = append(party, gen3.Mon{Dex: 384, Level: 100})
	}
	maxed := gen3.Snapshot{Badges: 0xFF, GameClear: true, NationalDex: true, Owned: all, Seen: all, Party: party,
		HMs: 0xFF, KeyItems: gen3.KeyItems(gen3.Emerald), Tower: [2]uint16{3, 50}, SecretBase: true, Contest: 40,
		Shinies: []uint32{1, 2, 3, 4}, Held: set(144, 145, 146, 243, 244, 245, 377, 378, 379, 380, 381, 1)}
	if p := Of(maxed, gen3.Emerald, &tiers, true); p != (Parts{200, 400, 150, 100, 100, 50}) || p.Total() != 1000 || !FullDex(maxed) {
		t.Fatalf("everything: %+v", p)
	}

	// Mid-game: 3 badges, the Hoenn Dex half seen and a quarter caught, a level-20 Treecko line.
	mid := gen3.Snapshot{Badges: 0b111, Party: []gen3.Mon{{Dex: 253, Level: 20}, {Dex: 261, Level: 15}, {Dex: 1, Egg: true}},
		KeyItems: []uint16{259, 262, 999}, HMs: 0b11, Tower: [2]uint16{8, 0}, Contest: 3, Shinies: []uint32{9},
		Held: set(253, 261, 380)}
	for i, d := range gen3.HoennDex {
		if i%2 == 0 {
			mid.Seen = set(append(dexes(mid.Seen), d)...)
		}
		if i%4 == 0 {
			mid.Owned = set(append(dexes(mid.Owned), d)...)
		}
	}
	got := Of(mid, gen3.Ruby, &tiers, false)
	// Pokédex: num/den over the weights, by hand below; team (70×20 + 20×15) × 150 / 60000 = 4;
	// key items 2 HMs × 6 + 52 × 2/26 = 16; side 3 × 2 + 10 (streak 8) = 16; rarities 10 + 2.
	num, den := 0, 0
	for i, d := range gen3.HoennDex {
		pts := tiers.Of(d).Pts
		if tiers.Of(d).Letter != "M" {
			den += 10 * pts
		}
		if i%4 == 0 {
			num += 9 * pts
		}
		if i%2 == 0 {
			num += pts
		}
	}
	if want := (Parts{45, 400 * num / den, 4, 16, 16, 12}); got != want || FullDex(mid) {
		t.Fatalf("mid-game %+v, want %+v", got, want)
	}

	// Emerald's Frontier fills the Tower slot, never past it; R/S has no symbols to count.
	e := gen3.Snapshot{Symbols: 0b1111111}
	if p := Of(e, gen3.Emerald, &tiers, false); p.Side != 30 {
		t.Fatalf("seven symbols: %+v", p)
	}
	if p := Of(e, gen3.Sapphire, &tiers, false); p.Side != 0 {
		t.Fatalf("symbols in Sapphire: %+v", p)
	}
	if b := (Parts{1, 9, 3, 0, 0, 0}).Best(Parts{2, 5, 3, 1, 0, 0}); b != (Parts{2, 9, 3, 1, 0, 0}) {
		t.Fatalf("best: %+v", b)
	}
}

func dexes(s [52]byte) (out []uint16) {
	for i := range 52 * 8 {
		if s[i/8]>>(i%8)&1 == 1 {
			out = append(out, uint16(i+1))
		}
	}
	return
}

func TestTitle(t *testing.T) {
	for _, c := range []struct {
		total     int
		hof, full bool
		want      string
	}{
		{0, false, false, "Youngster F"}, {99, false, false, "Youngster F"}, {100, false, false, "Bug Catcher E"},
		{200, false, false, "Ace Trainer D"}, {300, false, false, "Gym Leader C"}, {450, false, false, "Elite Four B"},
		{600, false, false, "Elite Four B"}, {600, true, false, "Champion A"}, {800, true, false, "Sky Pillar Legend S"},
		{1000, true, false, "Sky Pillar Legend S"}, {920, true, true, "Pokémon Master S+"}, {919, true, true, "Sky Pillar Legend S"},
		{950, false, true, "Elite Four B"},
	} {
		n, g := Title(c.total, c.hof, c.full)
		if n+" "+g != c.want {
			t.Errorf("Title(%d, %v, %v) = %s %s, want %s", c.total, c.hof, c.full, n, g, c.want)
		}
	}
	// runs.Grades (the tier-up's order) is this table's, lowest first.
	var grades []string
	for _, t := range slices.Backward(titles) {
		grades = append(grades, t.grade)
	}
	if !slices.Equal(grades, runs.Grades) {
		t.Errorf("runs.Grades %v, titles %v", runs.Grades, grades)
	}
}

func TestAwards(t *testing.T) {
	tiers := NewTiers(bst())
	ev := func(kind string, kv ...any) gen3.Event {
		d := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			d[kv[i].(string)] = kv[i+1]
		}
		return gen3.Event{Kind: kind, Data: d}
	}
	events := []gen3.Event{
		ev("seen", "dex", 252), ev("catch", "dex", 252), ev("catch", "dex", float64(380)), // JSON numbers too
		ev("catch", "dex", 254), ev("catch", "dex", 1), // owned by the evolve and the hatch below: no catch
		ev("catch_any", "n", uint32(3)), ev("badge", "badge", 3), ev("e4", "member", 2), ev("champion"),
		ev("trainer", "trainer", 77), ev("level", "species", uint16(281), "level", uint8(51), "from", uint8(24), "personality", uint32(9)),
		ev("evolve", "personality", uint32(9), "dex", uint16(254)), ev("hatch", "personality", uint32(5), "dex", uint16(1)),
		ev("shiny", "personality", uint32(5)), ev("ribbon", "personality", uint32(9), "category", 1, "rank", 4),
		ev("tower", "mode", 1, "from", uint16(5), "to", uint16(21)), ev("frontier", "symbol", 3), ev("frontier", "symbol", 4),
		ev("base"), ev("berry", "tree", 7, "action", "plant"), ev("berry", "tree", 8, "action", "pick"),
		ev("map", "group", 0, "num", 1), ev("faint", "species", 1),
	}
	var got []string
	for _, a := range Awards(gen3.Snapshot{Captures: 40}, events, &tiers, 20000) {
		got = append(got, fmt.Sprintf("%s %d %d", a.Source, a.Ref, a.Points))
	}
	want := []string{
		"seen 252 14", "catch 252 70", "first_catch 252 70", "catch 380 170", "first_catch 380 85",
		"catch_any 40 1", "badge 3 50", "first_badge 3 100", "e4 2 25", "champion 0 200",
		"first_champion 0 300", "trainer 77 2", "level 9025 5", "level 9050 10", "evolve 9254 14", "hatch 5 10",
		"shiny 5 100", "ribbon 914 40", "tower 1007 10", "tower 1021 30", "frontier 3 100", "frontier 4 50",
		"base 0 10", "plant 20000007 1", "pick 20000008 1",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("awards:\n%v\nwant:\n%v", got, want)
	}
}
