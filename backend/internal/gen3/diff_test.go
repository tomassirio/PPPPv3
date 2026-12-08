package gen3

import (
	"fmt"
	"slices"
	"testing"
)

// TestDiffScore: the Score's events, each once, and nothing between two equal reads.
func TestDiffScore(t *testing.T) {
	m, _, _ := game(Emerald)
	prev, ok := Read(Emerald, m.read)
	if !ok {
		t.Fatal("no game")
	}
	prev.Party = []Mon{
		{Personality: 1, Species: 280, Dex: 280, Level: 24, HP: 9},                  // Ralts
		{Personality: 2, Species: 1, Dex: 1, Level: 1, Egg: true},                   // an egg
		{Personality: 3, Species: 286, Dex: 261, Level: 30, HP: 9, Ribbons: 1 << 3}, // Poochyena, Beauty Normal
	}
	if ev := Diff(prev, prev); len(ev) != 0 {
		t.Fatalf("no change gave %v", ev)
	}
	cur := prev
	cur.Seen[0] |= 0b1000 // #4
	cur.Party = []Mon{
		{Personality: 1, Species: 281, Dex: 281, Level: 26, HP: 9},                    // Kirlia at 26
		{Personality: 2, Species: 1, Dex: 1, Level: 1, HP: 9},                         // hatched
		{Personality: 3, Species: 286, Dex: 261, Level: 30, HP: 9, Ribbons: 3<<3 | 1}, // Beauty Hyper, Cool Normal
	}
	cur.Shinies = append(slices.Clone(prev.Shinies), 77)
	cur.EliteFour = prev.EliteFour | 0b1101
	cur.GameClear, prev.GameClear = true, false
	cur.Tower = [2]uint16{prev.Tower[0], prev.Tower[1] + 14}
	cur.Symbols = prev.Symbols | 1<<4
	cur.SecretBase, prev.SecretBase = true, false
	cur.Berries = slices.Clone(prev.Berries)
	prev.Berries[3], cur.Berries[3] = 0, 1 // planted
	prev.Berries[9], cur.Berries[9] = 5, 0 // picked
	prev.Berries[7], cur.Berries[7] = 1, 2 // grew: nothing
	var got []string
	for _, e := range Diff(prev, cur) {
		got = append(got, fmt.Sprintf("%s %v", e.Kind, e.Data))
	}
	want := []string{
		"seen map[dex:4]",
		"level map[from:24 level:26 personality:1 species:281]",
		"evolve map[dex:281 personality:1]",
		"hatch map[dex:1 personality:2]",
		"ribbon map[category:0 personality:3 rank:1]",
		"ribbon map[category:1 personality:3 rank:2]",
		"ribbon map[category:1 personality:3 rank:3]",
		"shiny map[personality:77]",
		"e4 map[member:1]",
		"e4 map[member:3]",
		"e4 map[member:4]",
		"champion map[]",
		"tower map[from:7 mode:1 to:21]",
		"frontier map[symbol:4]",
		"base map[]",
		"berry map[action:plant tree:3]",
		"berry map[action:pick tree:9]",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("events:\n%v\nwant:\n%v", got, want)
	}
}
