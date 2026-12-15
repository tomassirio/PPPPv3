package gen3

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{
		"BULBASAUR": "Bulbasaur", "POKé BALL": "Poké Ball", "DOUBLE-EDGE": "Double-Edge", "HO-OH": "Ho-Oh",
		"MR. MIME": "Mr. Mime", "S.S. TICKET": "S.S. Ticket", "KING'S ROCK": "King's Rock", "PP UP": "PP Up",
		"TM01": "TM01", "HM08": "HM08", "PORYGON2": "Porygon2", "TEACHY TV": "Teachy TV",
	} {
		if got := title(in); got != want {
			t.Errorf("title(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestName(t *testing.T) {
	// "POKé BALL" then the 0xFF end and padding; "FARFETCH’D" with the curly apostrophe.
	if got := name([]byte{0xCA, 0xC9, 0xC5, 0x1B, 0x00, 0xBC, 0xBB, 0xC6, 0xC6, 0xFF, 0x00, 0x00}); got != "POKé BALL" {
		t.Errorf("got %q", got)
	}
	if got := name([]byte{0xC0, 0xBB, 0xCC, 0xC0, 0xBF, 0xCE, 0xBD, 0xC2, 0xB4, 0xBE, 0xFF}); got != "FARFETCH'D" {
		t.Errorf("got %q", got)
	}
	// R/S map section names: "SOOTOPOLIS", a 0xFC control code and its argument, a space, "CITY".
	if got := name([]byte{0xCD, 0xC9, 0xC9, 0xFC, 0x00, 0x00, 0xBD, 0xC3, 0xCE, 0xD3, 0xFF}); got != "SOO CITY" {
		t.Errorf("got %q", got)
	}
}

// TestWordsROMs reads the note words from every ROM in $PPPP_TEST_ROMS (never committed): the .sym
// addresses must land on the real tables. Skips without ROMs.
func TestWordsROMs(t *testing.T) {
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files")
	}
	for _, path := range paths {
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		r, ok := Identify(rom)
		if !ok {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			w, ok := Words(rom)
			if !ok {
				t.Fatal("no words")
			}
			if len(w.Pokemon) != 386 || w.Pokemon[0] != "Bulbasaur" || w.Pokemon[24] != "Pikachu" || w.Pokemon[385] != "Deoxys" {
				t.Errorf("Pokémon: %d, %q", len(w.Pokemon), w.Pokemon)
			}
			if len(w.Moves) != 354 || w.Moves[0] != "Pound" || w.Moves[353] != "Psycho Boost" {
				t.Errorf("moves: %d, %q", len(w.Moves), w.Moves)
			}
			if len(w.MoveTypes) != len(w.Moves) || w.MoveTypes[0] != "Normal" || w.MoveTypes[52] != "Fire" || w.MoveTypes[353] != "Psychic" {
				t.Errorf("move types: %d, %q", len(w.MoveTypes), w.MoveTypes) // Pound, Flamethrower (53), Psycho Boost
			}
			if len(w.Items) < 250 || w.Items[0] != "Master Ball" || !slices.Contains(w.Items, "Poké Ball") || !slices.Contains(w.Items, "TM01") {
				t.Errorf("items: %d, %q", len(w.Items), w.Items)
			}
			if r.Game == Emerald && !slices.Contains(w.Items, "Magma Emblem") {
				t.Error("Emerald without its own key items")
			}
			for _, l := range [][]string{w.Pokemon, w.Items, w.Moves} {
				for _, s := range l {
					if s == "" || slices.ContainsFunc([]rune(s), func(c rune) bool { return c == '?' }) {
						t.Errorf("word %q", s)
					}
				}
			}
		})
	}
	if _, ok := Words(header("AXVE", 0)); ok {
		t.Error("a ROM cut short gave words")
	}
}
