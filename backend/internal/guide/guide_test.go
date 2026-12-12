package guide

import (
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const sample = `
- id: starter
  done: { party: true }
  say: Pick a starter from Birch's bag.
- id: rival
  done: { flag: { rs: 0x10, e: 0x20 } }
  say: Meet {rival} on Route 103.
- id: museum
  only: rs
  done: { var: { rs: [0x4050, 2] } }
  say: Stop Team {villain} at the Oceanic Museum.
- id: weather
  only: e
  done: { not: { map: { e: [0, 9] } } }
  say: Leave town.
- id: two-badges
  done: { all: [ { badges: 2 }, { any: [ { party: true }, { badges: 8 } ] } ] }
  say: Win two badges.
  say_e: Win two badges in Emerald.
`

func snap(f func(*gen3.Snapshot)) gen3.Snapshot {
	s := gen3.Snapshot{Flags: make([]byte, 0x12C), Vars: make([]uint16, 256)}
	f(&s)
	return s
}

func TestStep(t *testing.T) {
	g, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	party := []gen3.Mon{{Species: 277}}
	for _, c := range []struct {
		name     string
		game     gen3.Game
		s        gen3.Snapshot
		id, text string
	}{
		{"new game", gen3.Ruby, snap(func(*gen3.Snapshot) {}), "starter", "Pick a starter from Birch's bag."},
		{"rival is May for Brendan", gen3.Ruby, snap(func(s *gen3.Snapshot) { s.Party = party }), "rival", "Meet May on Route 103."},
		{"rival is Brendan for May", gen3.Emerald, snap(func(s *gen3.Snapshot) { s.Party, s.Gender = party, 1 }), "rival", "Meet Brendan on Route 103."},
		{"flag per family", gen3.Sapphire, snap(func(s *gen3.Snapshot) { s.Party = party; s.Flags[2] = 1 }), "museum", "Stop Team Aqua at the Oceanic Museum."},
		{"rs flag is not e's", gen3.Emerald, snap(func(s *gen3.Snapshot) { s.Party = party; s.Flags[2] = 1 }), "rival", "Meet May on Route 103."},
		{"var at least", gen3.Ruby, snap(func(s *gen3.Snapshot) { s.Party = party; s.Flags[2] = 1; s.Vars[0x50] = 2 }), "two-badges", "Win two badges."},
		{"only e skips in rs, map", gen3.Emerald, snap(func(s *gen3.Snapshot) { s.Party = party; s.Flags[4] = 1; s.MapNum = 9 }), "weather", "Leave town."},
		{"say_e", gen3.Emerald, snap(func(s *gen3.Snapshot) { s.Party = party; s.Flags[4] = 1; s.MapNum = 3 }), "two-badges", "Win two badges in Emerald."},
		{"all done", gen3.Ruby, snap(func(s *gen3.Snapshot) { s.Party = party; s.Flags[2] = 1; s.Vars[0x50] = 9; s.Badges = 0b11 }), Final, FinalText},
	} {
		if id, text := g.Step(c.game, c.s); id != c.id || text != c.text {
			t.Errorf("%s: %q %q, want %q %q", c.name, id, text, c.id, c.text)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	for name, y := range map[string]string{
		"duplicate id":     "- {id: a, done: {party: true}, say: x}\n- {id: a, done: {party: true}, say: y}",
		"two keys":         "- {id: a, done: {party: true, badges: 1}, say: x}",
		"no key":           "- {id: a, done: {}, say: x}",
		"unknown key":      "- {id: a, done: {level: 5}, say: x}",
		"bad only":         "- {id: a, only: ruby, done: {party: true}, say: x}",
		"bad family":       "- {id: a, done: {flag: {ruby: 1}}, say: x}",
		"flag too big":     "- {id: a, done: {flag: {rs: 0x900}}, say: x}",
		"var out of range": "- {id: a, done: {var: {rs: [0x3FFF, 1]}}, say: x}",
		"no say":           "- {id: a, done: {party: true}}",
		"no id":            "- {done: {party: true}, say: x}",
		"villain in e":     "- {id: a, done: {party: true}, say: 'Team {villain}'}",
		"flag lacks e":     "- {id: a, done: {flag: {rs: 1}}, say: x}",
		"var lacks rs":     "- {id: a, only: rs, done: {var: {e: [0x4001, 1]}}, say: x}",
		"map lacks e":      "- {id: a, only: e, done: {map: {rs: [1, 2]}}, say: x}",
		"nested lacks e":   "- {id: a, done: {not: {any: [{flag: {rs: 1}}]}}, say: x}",
		"nested bad":       "- {id: a, done: {not: {all: [{badges: 1, party: true}]}}, say: x}",
	} {
		if _, err := Parse([]byte(y)); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
	if _, err := Parse([]byte("- {id: a, only: e, done: {flag: {e: 1}}, say: x}\n- {id: b, only: rs, done: {flag: {rs: 1}}, say: x}")); err != nil {
		t.Errorf("one-family step refused: %v", err)
	}
	if _, err := Parse([]byte("- {id: a, only: rs, done: {party: true}, say: 'Team {villain}'}\n- {id: b, done: {party: true}, say: 'Team {villain}', say_e: Team Aqua}")); err != nil {
		t.Errorf("villain outside Emerald refused: %v", err)
	}
}

func TestEmbeddedSteps(t *testing.T) {
	g, err := Parse(stepsYAML)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.steps) < 30 || strings.TrimSpace(g.steps[0].Say) == "" {
		t.Fatalf("%d steps", len(g.steps))
	}
	for _, game := range []gen3.Game{gen3.Ruby, gen3.Sapphire, gen3.Emerald} {
		if id, _ := g.Step(game, snap(func(*gen3.Snapshot) {})); id == Final {
			t.Errorf("%s: a new game is already done", game)
		}
	}
}
