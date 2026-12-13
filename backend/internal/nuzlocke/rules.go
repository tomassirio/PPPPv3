package nuzlocke

import (
	"fmt"
	"slices"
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

// Mon is a living Pokémon of a report, for the Nuzlocke page: where it is (party, pc, daycare), the
// area it was met in, and whether it is a shiny the player caught (the shiny clause: free).
type Mon struct {
	Key   gen3.Key `json:"key"`
	Nick  string   `json:"nickname"`
	Dex   uint16   `json:"species"`
	Area  uint8    `json:"area"`
	Shiny bool     `json:"shiny,omitempty"`
	Where string   `json:"where"`
}

// World is what the rules need of the run's cartridge: its game, its areas and its species' names by
// internal id.
type World struct {
	Game    gen3.Game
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
	wasLink   bool                // the last report was in a link battle
	linkUntil time.Time           // the link battle's faints are not deaths until then
	spared    map[gen3.Key]bool   // fainted in a battle that is not real (link, invasion, a challenge): not dead until seen with HP again
	pending   map[gen3.Key][]byte // nicknames typed on /play, written until a report shows them
}

// NewState is an empty State.
func NewState() *State {
	return &State{Areas: map[uint8]Area{}, Gone: map[gen3.Key]Grave{}, spared: map[gen3.Key]bool{}, pending: map[gen3.Key][]byte{}}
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
	Mons    []Mon // the living Pokémon; nil on a Held map (rentals: Service.Report keeps the last ones)
}

// linkFor is how long after a link battle a fainted Pokémon is not taken for dead: the game gives
// the party back after a link battle, a few reads after the battle flag is gone. It starts at the
// first report out of the link battle.
const linkFor = 30 * time.Second

// Step applies the rules to one report of the run: deaths, the area's first encounter (dupe and
// shiny clauses), new catches judged (illegal ones released), what to take out of the game, the
// party wipe, game over, and the area status and the Pokémon without a nickname.
//
// Gifts and statics are exempt from the area rule: a new Pokémon counts as a catch only when the
// last wild battle the brain saw was against its species; then eggs, hatched ones (met level 0),
// fateful encounters (met location 0xFF: the season prizes), other trainers' (in-game trades),
// shiny ones, and those from a static battle (legendary, Regi, roamer, Kyogre/Groudon flags) are
// free too (gen3.Battle.Static covers the scripted ones without a flag: Kecleon, the Voltorb and
// Electrode balls, Sudowoodo). Birch's first battle is no wild battle (gen3.Battle.Wild).
//
// Faints in a battle that is not real are never deaths: a link battle (and linkFor after it), an
// invasion or live PvP battle (invaded: the brain's link service has one active for the Pib), and a
// Battle Tent or Frontier challenge (gen3.Held: the game puts the party back). A Pokémon seen at 0 HP
// then is spared until a report shows it with HP again. On a Held map the rules only watch: the
// party is rentals or a copy, so no catch is judged, nothing is removed or named, and no game over.
// The Day Care's Pokémon count as living.
// Pokémon present at the first report after a brain start are known, not judged (a catch made in
// the seconds before a restart goes unjudged).
func Step(st *State, snap gen3.Snapshot, w World, now time.Time, invaded bool) Result {
	var res Result
	areaID, here := w.Areas.Of(snap.MapGroup, snap.MapNum)
	areaName := w.Areas.Name(areaID)
	all := append(append([]gen3.Mon{}, snap.Party...), snap.Boxes...)
	held := gen3.Held(w.Game, snap.MapGroup, snap.MapNum)

	// Deaths: a party Pokémon at 0 HP, unless it fainted in a battle that is not real.
	switch {
	case snap.Battle.Link:
		st.wasLink = true
	case st.wasLink:
		st.wasLink, st.linkUntil = false, now.Add(linkFor)
	}
	notReal := invaded || held || st.wasLink || now.Before(st.linkUntil)
	for _, m := range snap.Party {
		k := m.Key()
		switch {
		case m.Egg || m.MaxHP == 0:
		case m.HP > 0:
			delete(st.spared, k)
		case notReal:
			st.spared[k] = true
		case st.spared[k]:
		default:
			if _, gone := st.Gone[k]; gone {
				continue
			}
			g := Grave{Key: k, Cause: "fainted", Nick: m.Nick, Species: m.Dex, Name: w.name(m.Species), Level: m.Level, Area: areaName, At: now}
			st.Gone[k] = g
			res.Graves = append(res.Graves, g)
			res.Toasts = append(res.Toasts, fmt.Sprintf("%s fainted and is gone", m.Nick))
		}
	}

	// The area's first encounter: the first wild battle there that is not shiny, static or a dupe.
	var foe *gen3.BattleMon
	if snap.Battle.On && snap.Battle.Wild && !held {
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
	if st.known == nil || held {
		if st.known == nil {
			st.known = map[gen3.Key]bool{}
		}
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

	if held {
		res.Status = Status{Area: areaName, Kind: "free"}
		if !here {
			res.Status = Status{}
		}
		return res
	}

	// What the game must lose, the party wipe, game over, the Pokémon without a nickname.
	partyLiving, boxLiving, dead := 0, 0, false
	present := map[gen3.Key]bool{}
	res.Mons = []Mon{}
	for i, m := range all {
		present[m.Key()] = true
		if _, gone := st.Gone[m.Key()]; gone {
			res.Remove = append(res.Remove, m.Key())
			continue
		}
		if m.Egg {
			continue
		}
		where := "pc"
		if i < len(snap.Party) {
			partyLiving++
			where = "party"
		} else {
			boxLiving++
		}
		res.Mons = append(res.Mons, living(m, where, snap.TrainerID))
		if n := w.name(m.Species); n != "" && strings.EqualFold(m.Nick, n) {
			if _, typed := st.pending[m.Key()]; !typed {
				res.Unnamed = append(res.Unnamed, Unnamed{m.Key(), n, m.Level})
			}
		} else {
			delete(st.pending, m.Key()) // the game shows its name now
		}
	}
	for k := range st.pending {
		if !present[k] { // released, traded, deposited at the Day Care: nothing to name
			delete(st.pending, k)
		}
	}
	daycare := 0
	for _, m := range snap.Daycare {
		if _, gone := st.Gone[m.Key()]; !gone && !m.Egg {
			daycare++
			res.Mons = append(res.Mons, living(m, "daycare", snap.TrainerID))
		}
	}
	for _, g := range st.Gone {
		dead = dead || g.Cause == "fainted"
	}
	res.Refill = partyLiving == 0 && boxLiving > 0
	res.Over = dead && partyLiving+boxLiving+daycare == 0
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

// living is m as the Nuzlocke page shows it; a shiny counts as caught by the player with their OT, met
// in the wild (not hatched, not fateful).
func living(m gen3.Mon, where string, trainer uint16) Mon {
	shiny := m.Shiny && uint16(m.OTID) == trainer && m.MetLevel > 0 && m.Met != 0xFF
	return Mon{Key: m.Key(), Nick: m.Nick, Dex: m.Dex, Area: m.Met, Shiny: shiny, Where: where}
}

// AreaRow is an area on the Nuzlocke page: its encounter (Species 0: not met yet), caught or got
// away, the caught one's nickname when known and whether it fainted, and the shinies caught there.
type AreaRow struct {
	gen3.Section
	Species     uint16  `json:"species,omitempty"` // National Dex
	SpeciesName string  `json:"speciesName,omitempty"`
	Caught      bool    `json:"caught,omitempty"`
	Nick        string  `json:"nickname,omitempty"`
	Dead        bool    `json:"dead,omitempty"`
	Shinies     []Shiny `json:"shinies,omitempty"`
}

// Shiny is a shiny the player caught, free under the shiny clause.
type Shiny struct {
	Dex  uint16 `json:"species"`
	Name string `json:"speciesName"`
	Nick string `json:"nickname"`
}

// Map is every area of w with wild Pokémon and what the run did there, by id, then the areas off
// that list the run has an encounter or a shiny in. graves: the fainted; mons: the living (the
// latest report's, nil when unknown).
func Map(w World, areas []Area, graves []Grave, mons []Mon) []AreaRow {
	enc := map[uint8]Area{}
	for _, a := range areas {
		enc[a.ID] = a
	}
	dead, live, shinies := map[gen3.Key]Grave{}, map[gen3.Key]Mon{}, map[uint8][]Shiny{}
	for _, g := range graves {
		dead[g.Key] = g
	}
	for _, m := range mons {
		live[m.Key] = m
		if m.Shiny {
			shinies[m.Area] = append(shinies[m.Area], Shiny{m.Dex, w.dexName(m.Dex), m.Nick})
		}
	}
	rows, on := []AreaRow{}, map[uint8]bool{}
	row := func(s gen3.Section) AreaRow {
		r := AreaRow{Section: s, Shinies: shinies[s.ID]}
		a, ok := enc[s.ID]
		if !ok {
			return r
		}
		r.Species, r.SpeciesName, r.Caught = a.Species, w.dexName(a.Species), a.Caught != nil
		if g, ok := dead[ptr(a.Caught)]; ok && r.Caught {
			r.Nick, r.Dead = g.Nick, true
		} else if m, ok := live[ptr(a.Caught)]; ok && r.Caught {
			r.Nick = m.Nick
		}
		return r
	}
	for _, s := range w.Areas.Wild() {
		on[s.ID] = true
		rows = append(rows, row(s))
	}
	var off []uint8
	for id := range enc {
		off = append(off, id)
	}
	for id := range shinies {
		off = append(off, id)
	}
	slices.Sort(off)
	for _, id := range slices.Compact(off) {
		if !on[id] {
			rows = append(rows, row(gen3.Section{ID: id, Name: w.Areas.Name(id)}))
		}
	}
	return rows
}

func ptr(k *gen3.Key) gen3.Key {
	if k == nil {
		return gen3.Key{}
	}
	return *k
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
