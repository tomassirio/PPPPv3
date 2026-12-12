// Package guide is What now?: the next story step from a save, out of a hand-written list
// (steps.yaml, numbers from the pret decompilations), and how long a Pib has been on it.
package guide

import (
	_ "embed"
	"errors"
	"fmt"
	"math/bits"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

//go:embed steps.yaml
var stepsYAML []byte

// Final is the step after the list: the first Hall of Fame entry is behind the Pib.
const (
	Final     = "hall-of-fame"
	FinalText = "Hoenn is yours: legendaries, the Battle Frontier in Emerald, or help your side's Rookies."
)

// check is one test against a snapshot; exactly one field is set. Per-family maps are keyed rs or e.
type check struct {
	Badges *int              `yaml:"badges"`
	Flag   map[string]int    `yaml:"flag"`
	Var    map[string][2]int `yaml:"var"`
	Map    map[string][2]int `yaml:"map"`
	Party  *bool             `yaml:"party"`
	All    []check           `yaml:"all"`
	Any    []check           `yaml:"any"`
	Not    *check            `yaml:"not"`
}

type step struct {
	ID   string `yaml:"id"`
	Only string `yaml:"only"`
	Done check  `yaml:"done"`
	Say  string `yaml:"say"`
	SayE string `yaml:"say_e"`
}

// Guide holds the parsed steps (and, from New, the stuck timer's Redis and limit).
type Guide struct {
	steps []step
	track
}

// Parse reads and checks a steps list: unique ids, text, one known key per check, families rs or
// e, flags below 0x900, vars in 0x4000-0x40FF, and no {villain} in Emerald text.
func Parse(b []byte) (*Guide, error) {
	var steps []step
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&steps); err != nil {
		return nil, fmt.Errorf("steps: %w", err)
	}
	seen := map[string]bool{}
	for i, s := range steps {
		at := fmt.Sprintf("step %d (%s)", i+1, s.ID)
		if s.ID == "" || s.Say == "" {
			return nil, fmt.Errorf("%s: id and say are required", at)
		}
		if seen[s.ID] || s.ID == Final {
			return nil, fmt.Errorf("%s: id used twice", at)
		}
		seen[s.ID] = true
		if s.Only != "" && s.Only != "rs" && s.Only != "e" {
			return nil, fmt.Errorf("%s: only is rs or e", at)
		}
		if s.Only != "rs" && strings.Contains(emerald(s), "{villain}") {
			return nil, fmt.Errorf("%s: Emerald has both teams: write say_e without {villain}", at)
		}
		fams := []string{"rs", "e"}
		if s.Only != "" {
			fams = []string{s.Only}
		}
		if err := s.Done.valid(fams); err != nil {
			return nil, fmt.Errorf("%s: %w", at, err)
		}
	}
	return &Guide{steps: steps}, nil
}

func emerald(s step) string {
	if s.SayE != "" {
		return s.SayE
	}
	return s.Say
}

// valid checks the keys; fams are the families the step applies to, and each flag, var and map
// leaf must name all of them.
func (c check) valid(fams []string) error {
	n := 0
	for _, set := range []bool{c.Badges != nil, c.Flag != nil, c.Var != nil, c.Map != nil, c.Party != nil, c.All != nil, c.Any != nil, c.Not != nil} {
		if set {
			n++
		}
	}
	if n != 1 {
		return errors.New("a check has exactly one key: badges, flag, var, map, party, all, any or not")
	}
	leaf := func(keys func(func(string))) error {
		have := map[string]bool{}
		var bad error
		keys(func(k string) {
			have[k] = true
			if k != "rs" && k != "e" {
				bad = fmt.Errorf("family %q: want rs or e", k)
			}
		})
		if bad != nil {
			return bad
		}
		for _, f := range fams {
			if !have[f] {
				return fmt.Errorf("no %s entry for a step that applies to %s", f, f)
			}
		}
		return nil
	}
	switch {
	case c.Flag != nil:
		if err := leaf(func(f func(string)) {
			for k := range c.Flag {
				f(k)
			}
		}); err != nil {
			return err
		}
		for _, f := range c.Flag {
			if f < 0 || f >= 0x900 {
				return fmt.Errorf("flag %#x: want below 0x900", f)
			}
		}
	case c.Var != nil:
		if err := leaf(func(f func(string)) {
			for k := range c.Var {
				f(k)
			}
		}); err != nil {
			return err
		}
		for _, v := range c.Var {
			if v[0] < 0x4000 || v[0] > 0x40FF {
				return fmt.Errorf("var %#x: want 0x4000-0x40FF", v[0])
			}
		}
	case c.Map != nil:
		return leaf(func(f func(string)) {
			for k := range c.Map {
				f(k)
			}
		})
	case c.Not != nil:
		return c.Not.valid(fams)
	}
	for _, sub := range append(c.All, c.Any...) {
		if err := sub.valid(fams); err != nil {
			return err
		}
	}
	return nil
}

func family(g gen3.Game) string {
	if g == gen3.Emerald {
		return "e"
	}
	return "rs"
}

func (c check) holds(fam string, s gen3.Snapshot) bool {
	switch {
	case c.Badges != nil:
		return bits.OnesCount8(s.Badges) >= *c.Badges
	case c.Flag != nil:
		n, ok := c.Flag[fam]
		return ok && n/8 < len(s.Flags) && s.Flags[n/8]>>(n%8)&1 == 1
	case c.Var != nil:
		v, ok := c.Var[fam]
		i := v[0] - 0x4000
		return ok && i < len(s.Vars) && int(s.Vars[i]) >= v[1]
	case c.Map != nil:
		m, ok := c.Map[fam]
		return ok && int(s.MapGroup) == m[0] && int(s.MapNum) == m[1]
	case c.Party != nil:
		return (len(s.Party) > 0) == *c.Party
	case c.All != nil:
		for _, sub := range c.All {
			if !sub.holds(fam, s) {
				return false
			}
		}
		return true
	case c.Any != nil:
		for _, sub := range c.Any {
			if sub.holds(fam, s) {
				return true
			}
		}
		return false
	case c.Not != nil:
		return !c.Not.holds(fam, s)
	}
	return false
}

// Step is the Pib's current step: the first in the list (for their game family) not done yet, its
// text with {villain} and {rival} filled in; Final once all are done.
func (g *Guide) Step(game gen3.Game, s gen3.Snapshot) (id, text string) {
	fam := family(game)
	for _, st := range g.steps {
		if st.Only != "" && st.Only != fam {
			continue
		}
		if st.Done.holds(fam, s) {
			continue
		}
		say := st.Say
		if fam == "e" {
			say = emerald(st)
		}
		villain, rival := "Magma", "May"
		if game == gen3.Sapphire {
			villain = "Aqua"
		}
		if s.Gender == 1 {
			rival = "Brendan"
		}
		return st.ID, strings.NewReplacer("{villain}", villain, "{rival}", rival).Replace(say)
	}
	return Final, FinalText
}
