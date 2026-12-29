package nuzlocke

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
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

// Status is what /play shows beside the screen about the area the player is in. Here is that
// section, wild Pokémon or not (nil off the table): the Nuzlocke page's pin.
type Status struct {
	Here    *gen3.Section `json:"here,omitempty"`
	Kind    string        `json:"kind"`              // free, encounter (this battle is it), used, shiny, static, dupe, noballs (no Poké Ball yet: it does not count); "" for no area
	Species string        `json:"species,omitempty"` // used: the area's encounter; dupe: the foe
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
	Areas   map[uint8]Area
	Gone    map[gen3.Key]Grave
	Balls   bool              // the run has had a Poké Ball: its wild battles use areas from then on, for good
	Ditto   bool              // the run's Lv. 1 Shiny HM Ditto has been seen (delivered once per run/new game)
	Trainer uint32            // the game's trainer (gen3.Snapshot.OTID), stored; 0 before the first report with one
	known   map[gen3.Key]bool // every Pokémon seen in the run since this State was made; nil until the first report
	foe     struct {
		dex  uint16
		free bool // shiny or static: catching it uses nothing
	}
	wasLink   bool              // the last report was in a link battle
	linkUntil time.Time         // the link battle's faints are not deaths until then
	spared    map[gen3.Key]bool // fainted in a battle that is not real (link, invasion, a challenge): not dead until seen with HP again
	allow     uint32            // the personality of the latest area encounter's wild Pokémon: the catch block lets it through
}

// memoJSON is a State's memory of the reports as nuzlocke_memory stores it: its sets sorted, so a
// replay stores the same.
type memoJSON struct {
	Known     []gen3.Key `json:"known"` // null: no report yet (known nil)
	FoeDex    uint16     `json:"foeDex,omitempty"`
	FoeFree   bool       `json:"foeFree,omitempty"`
	WasLink   bool       `json:"wasLink,omitempty"`
	LinkUntil time.Time  `json:"linkUntil,omitzero"`
	Spared    []gen3.Key `json:"spared,omitempty"`
	Allow     uint32     `json:"allow,omitempty"`
	Ditto     bool       `json:"ditto,omitempty"`
}

func sortedKeys(m map[gen3.Key]bool) []gen3.Key {
	if m == nil {
		return nil
	}
	out := []gen3.Key{}
	for k, ok := range m {
		if ok {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, func(a, b gen3.Key) int { return cmp.Or(cmp.Compare(a.PID, b.PID), cmp.Compare(a.OTID, b.OTID)) })
	return out
}

func keySet(ks []gen3.Key) map[gen3.Key]bool {
	if ks == nil {
		return nil
	}
	m := make(map[gen3.Key]bool, len(ks))
	for _, k := range ks {
		m[k] = true
	}
	return m
}

// memo is st's memory as JSON.
func (st *State) memo() ([]byte, error) {
	return json.Marshal(memoJSON{Known: sortedKeys(st.known), FoeDex: st.foe.dex, FoeFree: st.foe.free, WasLink: st.wasLink,
		LinkUntil: st.linkUntil.UTC(), Spared: sortedKeys(st.spared), Allow: st.allow, Ditto: st.Ditto})
}

// recall puts memo m into st.
func (st *State) recall(m []byte) error {
	var j memoJSON
	if err := json.Unmarshal(m, &j); err != nil {
		return err
	}
	st.known, st.foe.dex, st.foe.free, st.wasLink, st.linkUntil, st.allow, st.Ditto = keySet(j.Known), j.FoeDex, j.FoeFree, j.WasLink, j.LinkUntil, j.Allow, j.Ditto
	if st.spared = keySet(j.Spared); st.spared == nil {
		st.spared = map[gen3.Key]bool{}
	}
	return nil
}

// NewState is an empty State.
func NewState() *State {
	return &State{Areas: map[uint8]Area{}, Gone: map[gen3.Key]Grave{}, spared: map[gen3.Key]bool{}}
}

// Result is what one report changed and what the game needs done.
type Result struct {
	Areas     []Area     // new or changed rows
	Graves    []Grave    // new rows
	Toasts    []string   // for the player
	Remove    []gen3.Key // gone Pokémon still in the party or the boxes
	Refill    bool       // no living Pokémon in the party, some in the boxes
	Over      bool       // no living Pokémon left, after at least one death
	Balls     bool       // the run's first Poké Ball: to store
	GiveDitto bool       // deliver the run's Lv. 1 Shiny HM Ditto into PC Box 1
	NewGame   bool       // a new game in the cartridge: the run's Nuzlocke started over (Service.Report)
	Status    Status
	Mons      []Mon // the living Pokémon, the HM Ditto left out; nil on a Held map (rentals: Service.Report keeps the last ones)
	// The catch block in the patched game (gen3.CatchBlockWrite): the areas whose encounter is used,
	// and the personality of the wild Pokémon that is an area's encounter (its ball is still thrown).
	Used  []uint8
	Allow uint32
}

// linkFor is how long after a link battle a fainted Pokémon is not taken for dead: the game gives
// the party back after a link battle, a few reads after the battle flag is gone. It starts at the
// first report out of the link battle.
const linkFor = 30 * time.Second

// Step applies the rules to one report of the run: deaths, the area's first encounter (dupe and
// shiny clauses; only once the run has had a Poké Ball), new catches judged (illegal ones released), what to take out of the game, the
// party wipe, game over, the area status and the living Pokémon.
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
//
// A report with no party is no game to rule yet: before the starter, or a saved game's title screen
// (the save is loaded, its party only at Continue; the game never runs on an empty party after the
// starter). Nothing is judged from it: no death, catch, party wipe or game over.
func Step(st *State, snap gen3.Snapshot, w World, now time.Time, invaded bool) Result {
	if len(snap.Party) == 0 {
		res := Result{Used: slices.Sorted(maps.Keys(st.Areas)), Allow: st.allow}
		if snap.OTID != 0 { // named: the map is real (in the intro it reads Petalburg)
			res.Status.Here = Here(w, snap.MapGroup, snap.MapNum)
			for _, m := range snap.Boxes {
				if gen3.IsHMDitto(m) {
					st.Ditto = true
				}
			}
			res.GiveDitto = !st.Ditto
		}
		return res
	}
	var res Result
	areaID, here := w.Areas.Of(snap.MapGroup, snap.MapNum)
	areaName := w.Areas.Name(areaID)
	sec := Here(w, snap.MapGroup, snap.MapNum)
	all := append(append([]gen3.Mon{}, snap.Party...), snap.Boxes...)
	held := gen3.Held(w.Game, snap.MapGroup, snap.MapNum)
	if snap.Balls > 0 && !st.Balls {
		st.Balls, res.Balls = true, true
	}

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
		case m.Egg || m.MaxHP == 0 || gen3.IsHMDitto(m):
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
		if _, used := st.Areas[areaID]; here && !used && !st.foe.free && !dupe && st.Balls {
			a := Area{ID: areaID, Species: dex, At: now}
			st.Areas[areaID] = a
			res.Areas = append(res.Areas, a)
		}
		if a, used := st.Areas[areaID]; here && used && a.Caught == nil && a.Species == dex && !st.foe.free {
			st.allow = foe.PID // this battle is the area's encounter (or the same species again, which the rules allow)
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

	res.Used, res.Allow = slices.Sorted(maps.Keys(st.Areas)), st.allow

	if held {
		res.Status = Status{Here: sec, Kind: "free"}
		if !here {
			res.Status = Status{}
		}
		return res
	}

	// What the game must lose, the party wipe, game over, the living Pokémon.
	partyLiving, boxLiving, realLiving, dead := 0, 0, 0, false
	res.Mons = []Mon{}
	for i, m := range all {
		if gen3.IsHMDitto(m) {
			st.Ditto = true
		}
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
		if !gen3.IsHMDitto(m) {
			realLiving++
			res.Mons = append(res.Mons, living(m, where, snap.TrainerID))
		}
	}
	for _, m := range snap.Daycare {
		if gen3.IsHMDitto(m) {
			st.Ditto = true
		}
		if _, gone := st.Gone[m.Key()]; !gone && !m.Egg {
			if !gen3.IsHMDitto(m) {
				realLiving++
				res.Mons = append(res.Mons, living(m, "daycare", snap.TrainerID))
			}
		}
	}
	for _, g := range st.Gone {
		dead = dead || g.Cause == "fainted"
	}
	res.Refill = partyLiving == 0 && boxLiving > 0
	res.Over = dead && realLiving == 0
	res.GiveDitto = !st.Ditto && !res.Over

	if here {
		res.Status.Here = sec
		a, used := st.Areas[areaID]
		switch {
		case foe != nil && !st.Balls:
			res.Status.Kind = "noballs"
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

// Here is the section of map group.num, for the pin on the Nuzlocke page; nil for a map off the table.
func Here(w World, group, num int8) *gen3.Section {
	id, ok := w.Areas.Of(group, num)
	if !ok {
		return nil
	}
	s, ok := w.Areas.Section(id)
	if !ok {
		return nil
	}
	return &s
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
