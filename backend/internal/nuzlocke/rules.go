package nuzlocke

import (
	"fmt"
	"strings"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Area is an area's first encounter: the species (National Dex) and the Pokémon caught for it.
type Area struct {
	ID      uint8     `json:"id"`
	Species uint16    `json:"species"`
	Caught  *gen3.Key `json:"caught,omitempty"`
	At      time.Time `json:"at"`
}

// Grave is a Pokémon gone for good: fainted (the Graveyard) or released (an illegal catch).
type Grave struct {
	Key     gen3.Key  `json:"key"`
	Cause   string    `json:"cause"` // fainted, released
	Nick    string    `json:"nickname"`
	Species uint16    `json:"species"` // National Dex
	Name    string    `json:"speciesName"`
	Level   uint8     `json:"level"`
	Area    string    `json:"area"`
	At      time.Time `json:"at"`
}

// Status is what /play shows beside the screen about the area the player is in.
type Status struct {
	Area    string `json:"area,omitempty"`
	Kind    string `json:"kind"`              // free, encounter (this battle is it), used, shiny, static, dupe; "" for no area
	Species string `json:"species,omitempty"` // used: the area's encounter; dupe: the foe
}

// Unnamed is a Pokémon still wearing its species' name: the nickname box asks for one.
type Unnamed struct {
	Key     gen3.Key `json:"key"`
	Species string   `json:"species"`
	Level   uint8    `json:"level"`
}

// World is what the rules need of the run's cartridge: its areas and its species' names by internal id.
type World struct {
	Areas   gen3.Areas
	Species []string
}

func (w World) name(species uint16) string {
	if int(species) < len(w.Species) {
		return w.Species[species]
	}
	return ""
}

func (w World) dexName(dex uint16) string { return w.name(gen3.SpeciesOf(dex)) }

// State is a run's rules memory. Areas and Gone are the stored rows; the rest lives in memory only.
type State struct {
	Areas map[uint8]Area
	Gone  map[gen3.Key]Grave
	known map[gen3.Key]bool // every Pokémon seen in the run since this State was made; nil until the first report
	foe   struct {
		dex  uint16
		free bool // shiny or static: catching it uses nothing
	}
	linkUntil time.Time
	pending   map[gen3.Key][]byte // nicknames typed on /play, written until a report shows them
}

// NewState is an empty State.
func NewState() *State {
	return &State{Areas: map[uint8]Area{}, Gone: map[gen3.Key]Grave{}, pending: map[gen3.Key][]byte{}}
}

// Result is what one report changed and what the game needs done.
type Result struct {
	Areas   []Area     // new or changed rows
	Graves  []Grave    // new rows
	Toasts  []string   // for the player
	Remove  []gen3.Key // gone Pokémon still in the party or the boxes
	Refill  bool       // no living Pokémon in the party, some in the boxes
	Names   map[gen3.Key][]byte
	Over    bool // no living Pokémon left, after at least one death
	Status  Status
	Unnamed []Unnamed
}

// linkFor is how long after a link battle a fainted Pokémon is not taken for dead: the game gives
// the party back after a link battle, a few reads after the battle flag is gone.
const linkFor = 30 * time.Second

// Step applies the rules to one report of the run: deaths, the area's first encounter (dupe and
// shiny clauses), new catches judged (illegal ones released), what to take out of the game, the
// party wipe, game over, and the area status and the Pokémon without a nickname.
//
// Gifts and statics are exempt from the area rule: a new Pokémon counts as a catch only when the
// last wild battle the brain saw was against its species; then eggs, hatched ones (met level 0),
// fateful encounters (met location 0xFF: the season prizes), other trainers' (in-game trades),
// shiny ones, and those from a static battle (legendary, Regi, roamer, Kyogre/Groudon flags) are
// free too. ponytail: scripted statics without a battle flag (Kecleon, Voltorb and Electrode
// balls, Sudowoodo) count as the area's wild encounter; a list when someone trips on one.
// Pokémon present at the first report after a brain start are known, not judged (a catch made in
// the seconds before a restart goes unjudged).
func Step(st *State, snap gen3.Snapshot, w World, now time.Time) Result {
	var res Result
	areaID, here := w.Areas.Of(snap.MapGroup, snap.MapNum)
	areaName := w.Areas.Name(areaID)
	all := append(append([]gen3.Mon{}, snap.Party...), snap.Boxes...)

	// Deaths: a party Pokémon at 0 HP. Not in or just after a link battle.
	if snap.Battle.Link {
		st.linkUntil = now.Add(linkFor)
	}
	if now.After(st.linkUntil) {
		for _, m := range snap.Party {
			if m.Egg || m.HP > 0 || m.MaxHP == 0 {
				continue
			}
			if _, gone := st.Gone[m.Key()]; gone {
				continue
			}
			g := Grave{Key: m.Key(), Cause: "fainted", Nick: m.Nick, Species: m.Dex, Name: w.name(m.Species), Level: m.Level, Area: areaName, At: now}
			st.Gone[g.Key] = g
			res.Graves = append(res.Graves, g)
			res.Toasts = append(res.Toasts, fmt.Sprintf("%s fainted and is gone", m.Nick))
		}
	}

	// The area's first encounter: the first wild battle there that is not shiny, static or a dupe.
	var foe *gen3.BattleMon
	if snap.Battle.On && snap.Battle.Wild {
		for i, m := range snap.Battle.Mons {
			if m.Foe {
				foe = &snap.Battle.Mons[i]
				break
			}
		}
	}
	dupe := false
	if foe != nil {
		dex := gen3.NationalDex(foe.Species)
		st.foe.dex, st.foe.free = dex, foe.Shiny || snap.Battle.Static
		dupe = owned(snap.Owned, gen3.Family(dex))
		if _, used := st.Areas[areaID]; here && !used && !st.foe.free && !dupe {
			a := Area{ID: areaID, Species: dex, At: now}
			st.Areas[areaID] = a
			res.Areas = append(res.Areas, a)
		}
	}

	// New catches.
	if st.known == nil {
		st.known = map[gen3.Key]bool{}
		for _, m := range all {
			st.known[m.Key()] = true
		}
	}
	for _, m := range all {
		k := m.Key()
		if st.known[k] {
			continue
		}
		st.known[k] = true
		if m.Egg || m.MetLevel == 0 || m.Met == 0xFF || uint16(m.OTID) != snap.TrainerID || m.Shiny || st.foe.free || st.foe.dex != m.Dex {
			continue
		}
		a, has := st.Areas[m.Met]
		switch {
		case !has: // the battle was missed: this catch is the area's encounter
			a = Area{ID: m.Met, Species: m.Dex, Caught: &k, At: now}
		case a.Caught == nil && a.Species == m.Dex:
			a.Caught = &k
		case a.Caught != nil && *a.Caught == k:
			continue
		default:
			g := Grave{Key: k, Cause: "released", Nick: m.Nick, Species: m.Dex, Name: w.name(m.Species), Level: m.Level, Area: w.Areas.Name(m.Met), At: now}
			st.Gone[k] = g
			res.Graves = append(res.Graves, g)
			res.Toasts = append(res.Toasts, fmt.Sprintf("You already had your %s encounter (%s). %s was released.", g.Area, w.dexName(a.Species), m.Nick))
			continue
		}
		st.Areas[a.ID] = a
		res.Areas = append(res.Areas, a)
	}

	// What the game must lose, the party wipe, game over, the Pokémon without a nickname.
	partyLiving, boxLiving, dead := 0, 0, false
	for i, m := range all {
		if _, gone := st.Gone[m.Key()]; gone {
			res.Remove = append(res.Remove, m.Key())
			continue
		}
		if m.Egg {
			continue
		}
		if i < len(snap.Party) {
			partyLiving++
		} else {
			boxLiving++
		}
		if n := w.name(m.Species); n != "" && strings.EqualFold(m.Nick, n) {
			if _, typed := st.pending[m.Key()]; !typed {
				res.Unnamed = append(res.Unnamed, Unnamed{m.Key(), n, m.Level})
			}
		} else {
			delete(st.pending, m.Key()) // the game shows its name now
		}
	}
	for _, g := range st.Gone {
		dead = dead || g.Cause == "fainted"
	}
	res.Refill = partyLiving == 0 && boxLiving > 0
	res.Over = dead && partyLiving+boxLiving == 0
	if len(st.pending) > 0 {
		res.Names = map[gen3.Key][]byte{}
		for k, b := range st.pending {
			res.Names[k] = b
		}
	}

	if here {
		res.Status.Area = areaName
		a, used := st.Areas[areaID]
		switch {
		case foe != nil && foe.Shiny:
			res.Status.Kind = "shiny"
		case foe != nil && snap.Battle.Static:
			res.Status.Kind = "static"
		case used && foe != nil && a.Caught == nil && a.Species == gen3.NationalDex(foe.Species):
			res.Status.Kind, res.Status.Species = "encounter", w.dexName(a.Species)
		case used:
			res.Status.Kind, res.Status.Species = "used", w.dexName(a.Species)
		case foe != nil && dupe:
			res.Status.Kind, res.Status.Species = "dupe", w.name(foe.Species)
		default:
			res.Status.Kind = "free"
		}
	}
	return res
}

// owned says whether any species of family (its first stage) is caught in the Pokédex flags.
func owned(flags [52]byte, family uint16) bool {
	if family == 0 {
		return false
	}
	for d := uint16(1); d <= 386; d++ {
		if gen3.Family(d) == family && flags[(d-1)/8]>>((d-1)%8)&1 == 1 {
			return true
		}
	}
	return false
}
