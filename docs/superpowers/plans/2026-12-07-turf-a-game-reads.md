# Turf A: game reads Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give the turf engine what it needs from the consoles: zones, every catch, every trainer beaten, blackouts, the party's top level, whether the player is at the keys, and a way to toast the player.

**Architecture:** `gen3` (pure Go) learns the Hoenn zones and three new reads (capture counter, trainer flags, top level) and emits `catch_any`, `trainer` and `blackout` events from `Diff`. The worker adds `active` (a key pressed in the last 5 minutes) to its progress report; `fleet.OnProgress` passes it on, and `fleet.Notify` pushes a text toast to a Pib's play sockets. No turf rules here: plan C consumes all of it.

**Tech Stack:** Go 1.26, `github.com/coder/websocket`, existing `gen3`, `worker`, `fleet`, `wire`, `app` packages.

## Global Constraints

- Contracts in `docs/superpowers/plans/2026-12-07-turf-war.md` are binding: `gen3.Zone{ID, Name, Sea}`, `gen3.Zones`, `gen3.ZoneOf(g Game, group, num int8) (string, bool)`, `gen3.BadgeTown(badge int) string`, `Snapshot.Captures uint32`, `Snapshot.TopLevel uint8`, `Snapshot.Trainers []byte`, events `catch_any {"n"}`, `trainer {"trainer"}`, `blackout {}`, `fleet.Fleet.OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)`, `func (f *Fleet) Notify(pib int64, text string)` sending text `{"toast":"<text>"}`.
- 50 zones: 16 towns + Routes 101–134. Sea: Routes 105–109, 122, 124–134 and Pacifidlog, Sootopolis, Mossdeep (20 sea, 30 land).
- Module rules (`backend/internal/arch_test.go`): `gen3` imports nothing of ours; `fleet` may import `platform`, `wire`, `gen3`, `worker`; `worker` may import `platform`, `wire`, `gen3`.
- Lazy first: stdlib only, no interface with one implementation; deliberate shortcuts carry a `ponytail:` comment.
- Only Docker-free tests run locally: `cd backend && go test -count=1 ./internal/gen3 ./internal/worker ./internal/fleet ./internal/wire ./internal`. CI runs the rest.
- Before each commit: `cd backend && gofmt -w internal && gofmt -l . && go vet ./...` prints nothing.

## Facts used (from pret's pokeruby / pokeemerald)

| What | Ruby/Sapphire | Emerald |
| --- | --- | --- |
| `gameStats` in SaveBlock1 | `0x1540`, 50 × u32, plain | `0x159C`, 64 × u32, each XOR SaveBlock2 `encryptionKey` at `0xAC` |
| `GAME_STAT_POKEMON_CAPTURES` | 11 | 11 |
| flags in SaveBlock1 | `0x1220` | `0x1270` |
| first trainer flag | `0x500` (trainer n = flag `0x500 + n`), 693 trainers → 87 bytes | `0x500`, `MAX_TRAINERS_COUNT` 864 → 108 bytes |
| a blackout counter | none | none |

There is no blackout counter in either game, so `Snapshot` gets no `Blackouts` field; `Diff` detects a blackout as "the last able party member fainted" (the moment it happens, so it is attributed to the zone where it happened, not the Pokémon Center the player wakes up in).

Maps come from `data/maps/map_groups.json` in both repos. Indoor groups (Littleroot … Route 124) map whole to their town or route. Group 0 is outdoor towns and routes (+ underwater Routes 105, 124–129, Ruby/Sapphire's `Underwater1–4` = Routes 124, 126, 127, 128). Caves and special areas: see the table in Task 1. Maps that earn nothing (`""`): secret bases, link rooms (colosseums, trade center, record corner, union room), contest halls (the stage, not the lobby), the S.S. Tidal, Battle Tower (R/S) and Battle Frontier with its Pyramid squares, Artisan Cave, Trainer Hill, Southern/Faraway/Birth Island, Navel Rock, Marine and Terra Cave (they move between routes), Altering Cave and the decomp's unused maps.

## File structure

- Create `backend/internal/gen3/zones.go`: `Zone`, `Zones`, `ZoneOf`, `BadgeTown`, the two generated tables.
- Create `backend/internal/gen3/zones_test.go`.
- Modify `backend/internal/gen3/gen3.go`: new constants, `Snapshot` fields, reads.
- Modify `backend/internal/gen3/diff.go`: three events.
- Modify `backend/internal/gen3/gen3_test.go`: fixture and tests.
- Modify `backend/internal/worker/worker.go`, `worker/link.go`, `worker/worker_test.go`: `active`.
- Modify `backend/internal/fleet/brain.go`, `fleet/http.go`, `fleet/http_test.go`: signature, `Notify`.
- Modify `backend/internal/wire/wire.go`: `Toast` kind.
- Modify `backend/internal/app/brain.go`: recorder signature.

---

### Task 1: Zones

**Files:**
- Create: `backend/internal/gen3/zones.go`
- Test: `backend/internal/gen3/zones_test.go`

**Interfaces:**
- Consumes: `gen3.Game` (`Ruby`, `Sapphire`, `Emerald`).
- Produces: `type Zone struct{ ID, Name string; Sea bool }`, `var Zones []Zone`, `func ZoneOf(g Game, group, num int8) (string, bool)`, `func BadgeTown(badge int) string`.

- [ ] **Step 1: Write the failing test**

`backend/internal/gen3/zones_test.go`:

```go
package gen3

import "testing"

func TestZones(t *testing.T) {
	if len(Zones) != 50 {
		t.Fatalf("%d zones", len(Zones))
	}
	sea, ids := 0, map[string]bool{}
	for _, z := range Zones {
		if z.Sea {
			sea++
		}
		ids[z.ID] = true
	}
	if sea != 20 {
		t.Fatalf("%d sea zones, want 20", sea)
	}
	for _, tab := range [][][]string{rsZones, eZones} {
		seen := map[string]bool{}
		for _, row := range tab {
			for _, id := range row {
				if id != "" && !ids[id] {
					t.Fatalf("table names unknown zone %q", id)
				}
				seen[id] = true
			}
		}
		for id := range ids {
			if !seen[id] {
				t.Fatalf("zone %q has no map", id)
			}
		}
	}
}

func TestZoneOf(t *testing.T) {
	for _, c := range []struct {
		g          Game
		group, num int8
		want       string
	}{
		{Ruby, 0, 9, "littleroot"},     // LittlerootTown
		{Emerald, 0, 16, "route-101"},  // Route101
		{Sapphire, 0, 50, "route-124"}, // Underwater1
		{Emerald, 0, 55, "route-105"},  // Underwater_Route105
		{Emerald, 1, 0, "littleroot"},  // a Littleroot house
		{Ruby, 24, 7, "dewford"},       // GraniteCave_1F
		{Emerald, 24, 11, "route-104"}, // PetalburgWoods
		{Emerald, 26, 0, "route-121"},  // SafariZone_Northwest
		{Emerald, 29, 0, "route-110"},  // Trick House
		{Emerald, 25, 0, ""},           // a secret base
	} {
		got, ok := ZoneOf(c.g, c.group, c.num)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%s %d.%d = %q %v, want %q", c.g, c.group, c.num, got, ok, c.want)
		}
	}
	for _, bad := range [][2]int8{{-1, 0}, {0, -1}, {34, 0}, {0, 57}} {
		if _, ok := ZoneOf(Emerald, bad[0], bad[1]); ok {
			t.Errorf("%v has a zone", bad)
		}
	}
}

func TestBadgeTown(t *testing.T) {
	if BadgeTown(1) != "rustboro" || BadgeTown(8) != "sootopolis" || BadgeTown(0) != "" || BadgeTown(9) != "" {
		t.Fatal("badge towns")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/gen3 -run 'Zone|Badge'`
Expected: FAIL to build: `undefined: Zones`, `undefined: ZoneOf`, `undefined: rsZones`.

- [ ] **Step 3: Write the implementation**

`backend/internal/gen3/zones.go` (the two tables are generated from pret's `map_groups.json`; the generator is in this plan's appendix, rerun it only if a table looks wrong):

```go
package gen3

import "strconv"

// Zone is a place the sides fight over: a town or a route.
type Zone struct {
	ID   string // "littleroot", "route-101", ...
	Name string
	Sea  bool // Aqua's home ground (×1.3); the rest is Magma's (×1.15)
}

// Zones are all 50, towns first, then Routes 101–134.
var Zones = func() []Zone {
	z := []Zone{
		{"littleroot", "Littleroot Town", false}, {"oldale", "Oldale Town", false},
		{"petalburg", "Petalburg City", false}, {"rustboro", "Rustboro City", false},
		{"dewford", "Dewford Town", false}, {"slateport", "Slateport City", false},
		{"mauville", "Mauville City", false}, {"verdanturf", "Verdanturf Town", false},
		{"fallarbor", "Fallarbor Town", false}, {"lavaridge", "Lavaridge Town", false},
		{"fortree", "Fortree City", false}, {"lilycove", "Lilycove City", false},
		{"mossdeep", "Mossdeep City", true}, {"sootopolis", "Sootopolis City", true},
		{"pacifidlog", "Pacifidlog Town", true}, {"ever-grande", "Ever Grande City", false},
	}
	for r := 101; r <= 134; r++ {
		sea := r >= 105 && r <= 109 || r == 122 || r >= 124
		z = append(z, Zone{"route-" + strconv.Itoa(r), "Route " + strconv.Itoa(r), sea})
	}
	return z
}()

// ZoneOf is the zone a map belongs to: indoor maps and caves count for the town or route they are
// entered from. ok is false for maps that earn nothing (secret bases, link rooms, Battle Frontier...).
func ZoneOf(g Game, group, num int8) (string, bool) {
	tab := rsZones
	if g == Emerald {
		tab = eZones
	}
	if group < 0 || int(group) >= len(tab) || num < 0 || int(num) >= len(tab[group]) {
		return "", false
	}
	id := tab[group][num]
	return id, id != ""
}

// BadgeTown is the town of badge n's gym (1–8), the same in all three games; "" otherwise.
func BadgeTown(badge int) string {
	towns := []string{"rustboro", "dewford", "mauville", "lavaridge", "petalburg", "fortree", "mossdeep", "sootopolis"}
	if badge < 1 || badge > len(towns) {
		return ""
	}
	return towns[badge-1]
}

// Generated from pret's data/maps/map_groups.json (pokeruby, pokeemerald): [group][num] → zone.
var rsZones = [][]string{
	{"petalburg", "slateport", "mauville", "rustboro", "fortree", "lilycove", "mossdeep", "sootopolis", "ever-grande", "littleroot", "oldale", "dewford", "lavaridge", "fallarbor", "verdanturf", "pacifidlog", "route-101", "route-102", "route-103", "route-104", "route-105", "route-106", "route-107", "route-108", "route-109", "route-110", "route-111", "route-112", "route-113", "route-114", "route-115", "route-116", "route-117", "route-118", "route-119", "route-120", "route-121", "route-122", "route-123", "route-124", "route-125", "route-126", "route-127", "route-128", "route-129", "route-130", "route-131", "route-132", "route-133", "route-134", "route-124", "route-126", "route-127", "route-128"},
	{"littleroot", "littleroot", "littleroot", "littleroot", "littleroot"},
	{"oldale", "oldale", "oldale", "oldale", "oldale"},
	{"dewford", "dewford", "dewford", "dewford", "dewford", "dewford"},
	{"lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge"},
	{"fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor"},
	{"verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf"},
	{"pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog"},
	{"petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg"},
	{"slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport"},
	{"mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville"},
	{"rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro"},
	{"fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree"},
	{"lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove"},
	{"mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep"},
	{"sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis"},
	{"ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande"},
	{"route-104", "route-104"},
	{"route-111", "route-111"},
	{"route-112", "route-112"},
	{"route-114", "route-114", "route-114"},
	{"route-116"},
	{"route-117"},
	{"route-121"},
	{"route-114", "route-114", "route-114", "route-114", "route-116", "sootopolis", "route-111", "dewford", "dewford", "dewford", "dewford", "route-104", "route-112", "route-112", "route-112", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "lilycove", "lilycove", "lilycove", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "ever-grande", "ever-grande", "ever-grande", "route-125", "route-125", "route-125", "route-125", "route-125", "route-125", "route-110", "route-110", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-105", "route-120", "route-134", "route-134", "route-134", "route-134", "route-120", "route-112", "route-112", "route-112", "route-131", "route-131", "route-131", "route-131", "route-131", "route-131", "route-125", "route-131", "route-131"},
	{"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "littleroot", "", "", ""},
	{"route-121", "route-121", "route-121", "route-121", "", "", "", "", "", "", "", "route-121"},
	{"route-104", "route-104"},
	{"route-109"},
	{"route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110"},
	{"route-113"},
	{"route-123"},
	{"route-119", "route-119", "route-119"},
	{"route-124"},
}

var eZones = [][]string{
	{"petalburg", "slateport", "mauville", "rustboro", "fortree", "lilycove", "mossdeep", "sootopolis", "ever-grande", "littleroot", "oldale", "dewford", "lavaridge", "fallarbor", "verdanturf", "pacifidlog", "route-101", "route-102", "route-103", "route-104", "route-105", "route-106", "route-107", "route-108", "route-109", "route-110", "route-111", "route-112", "route-113", "route-114", "route-115", "route-116", "route-117", "route-118", "route-119", "route-120", "route-121", "route-122", "route-123", "route-124", "route-125", "route-126", "route-127", "route-128", "route-129", "route-130", "route-131", "route-132", "route-133", "route-134", "route-124", "route-126", "route-127", "route-128", "route-129", "route-105", "route-125"},
	{"littleroot", "littleroot", "littleroot", "littleroot", "littleroot"},
	{"oldale", "oldale", "oldale", "oldale", "oldale"},
	{"dewford", "dewford", "dewford", "dewford", "dewford", "dewford"},
	{"lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge", "lavaridge"},
	{"fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor", "fallarbor"},
	{"verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf", "verdanturf"},
	{"pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog", "pacifidlog"},
	{"petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg", "petalburg"},
	{"slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport", "slateport"},
	{"mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville", "mauville"},
	{"rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro", "rustboro"},
	{"fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree", "fortree"},
	{"lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove", "lilycove"},
	{"mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep", "mossdeep"},
	{"sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis", "sootopolis"},
	{"ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande", "ever-grande"},
	{"route-104", "route-104"},
	{"route-111", "route-111"},
	{"route-112", "route-112"},
	{"route-114", "route-114", "route-114"},
	{"route-116"},
	{"route-117"},
	{"route-121"},
	{"route-114", "route-114", "route-114", "route-114", "route-116", "sootopolis", "route-111", "dewford", "dewford", "dewford", "dewford", "route-104", "route-112", "route-112", "route-112", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "route-122", "lilycove", "lilycove", "lilycove", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "route-128", "sootopolis", "sootopolis", "", "", "", "sootopolis", "ever-grande", "ever-grande", "ever-grande", "route-125", "route-125", "route-125", "route-125", "route-125", "route-125", "route-110", "route-110", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-108", "route-105", "route-120", "route-134", "route-134", "route-134", "route-134", "route-120", "", "", "", "route-131", "route-131", "route-131", "route-131", "route-131", "route-131", "route-125", "route-131", "route-131", "route-112", "route-112", "route-112", "route-112", "route-112", "route-112", "route-112", "route-112", "route-111", "route-111", "route-111", "route-111", "route-114", "", "", "", "", "", "", "", "", "route-114"},
	{"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "littleroot", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
	{"route-121", "route-121", "route-121", "route-121", "", "", "", "", "", "", "", "route-121", "route-121", "route-121", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
	{"route-104", "route-104"},
	{"route-109"},
	{"route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110", "route-110"},
	{"route-113"},
	{"route-123"},
	{"route-119", "route-119", "route-119"},
	{"route-124"},
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/gen3`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -w internal && gofmt -l . && go vet ./internal/gen3
git add internal/gen3/zones.go internal/gen3/zones_test.go
git commit -m "gen3: Hoenn zones and the map-to-zone tables"
```

---

### Task 2: Captures, trainers and top level

**Files:**
- Modify: `backend/internal/gen3/gen3.go` (constants block, `Snapshot`, `Read`)
- Test: `backend/internal/gen3/gen3_test.go` (`game` fixture, `TestRead`)

**Interfaces:**
- Produces: `Snapshot.Captures uint32`, `Snapshot.TopLevel uint8` (highest level in the party, eggs excluded), `Snapshot.Trainers []byte` (bit n = trainer n beaten; its own copy).

- [ ] **Step 1: Write the failing test**

In `gen3_test.go`, inside `game(g Game)`, after the badge loop (`for _, f := range []int{first, first + 2} {...}`), add:

```go
	stats, key := 0x1540, uint32(0)
	if g == Emerald {
		stats, key = 0x159C, 0xDEADBEEF
		binary.LittleEndian.PutUint32(b2[0xAC:], key)
	}
	binary.LittleEndian.PutUint32(b1[stats+4*11:], 3^key) // 3 captures
	b1[flags+0x500/8] |= 1 << 5                           // trainer 5 beaten
```

In `TestRead`, after the party check, add:

```go
		if s.Captures != 3 || s.TopLevel != 5 || len(s.Trainers) == 0 || s.Trainers[0] != 1<<5 {
			t.Fatalf("%s: captures %d, top level %d, trainers %x", g, s.Captures, s.TopLevel, s.Trainers)
		}
```

(The fixture's egg is level 7: `TopLevel` 5 proves eggs are left out.)

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/gen3 -run TestRead`
Expected: FAIL to build: `s.Captures undefined`.

- [ ] **Step 3: Write the implementation**

In `gen3.go`, add to `Snapshot` after `Party []Mon`:

```go
	Captures uint32 // the game's own counter: every catch, not only new species
	TopLevel uint8  // highest level in the party, eggs excluded
	Trainers []byte // bit n = trainer n beaten (flag 0x500+n)
```

Replace the constants block's last two lines and add the new ones:

```go
	save1Len = 0x16A0 // through Emerald's game stats (0x159C + 64×4); R/S end earlier
	save2Len = 0xB0   // through Emerald's encryption key (0xAC)

	rsStats, eStats = 0x1540, 0x159C // u32 gameStats[]; Emerald XORs each with SaveBlock2's key
	statCaptures    = 11             // GAME_STAT_POKEMON_CAPTURES
	trainerFlags    = 0x500          // TRAINER_FLAGS_START: trainer n is flag 0x500+n
```

In `Read`, change the setup lines to also pick the stats offset and the trainer-flag byte count:

```go
	a1, a2 := uint32(rsSave1), uint32(rsSave2)
	flags, firstBadge, stats, trainers := 0x1220, 0x807, rsStats, 87 // R/S: 693 trainers
	if g == Emerald {
		...
		flags, firstBadge, stats, trainers = 0x1270, 0x867, eStats, 108 // MAX_TRAINERS_COUNT 864
		...
	}
```

(keep the Emerald pointer reads as they are; only the assignment line changes.)

After the badge loop, add:

```go
	var key uint32
	if g == Emerald {
		key = binary.LittleEndian.Uint32(b2[0xAC:])
	}
	s.Captures = binary.LittleEndian.Uint32(b1[stats+4*statCaptures:]) ^ key
	t := flags + trainerFlags/8
	s.Trainers = bytes.Clone(b1[t : t+trainers]) // read may hand back memory it reuses
```

In the party loop, track the top level:

```go
	for i := range int(n) {
		if m, ok := mon(b1[0x238+100*i : 0x238+100*(i+1)]); ok {
			s.Party = append(s.Party, m)
			if !m.Egg && m.Level > s.TopLevel {
				s.TopLevel = m.Level
			}
		}
	}
```

Add `"bytes"` to the imports.

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/gen3`
Expected: `ok` (`TestNotAGame` still passes: the larger reads fall in zeroed fixture memory).

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -w internal && gofmt -l . && go vet ./internal/gen3
git add internal/gen3/gen3.go internal/gen3/gen3_test.go
git commit -m "gen3: read the capture counter, trainer flags and top party level"
```

---

### Task 3: catch_any, trainer and blackout events

**Files:**
- Modify: `backend/internal/gen3/diff.go`
- Test: `backend/internal/gen3/gen3_test.go` (`TestDiff`, new `TestDiffTurf`)

**Interfaces:**
- Consumes: `Snapshot.Captures`, `Snapshot.Trainers`, `Snapshot.Party` from Task 2.
- Produces: events `Event{"catch_any", {"n": uint32}}`, `Event{"trainer", {"trainer": int}}` (one per newly set flag), `Event{"blackout", {}}`. Note: `Event`'s JSON keys stay `kind` and `data` (the contract's "payload" is the `game_events` column name).

- [ ] **Step 1: Write the failing test**

In `TestDiff`, the existing fixture faints the only non-egg mon, which is now also a blackout. Change the count check:

```go
	if len(got) != 6 || got["badge"].(map[string]any)["badge"] != 2 || got["catch"].(map[string]any)["dex"] != 3 {
		t.Fatalf("events = %v", got)
	}
	if _, ok := got["blackout"]; !ok {
		t.Fatalf("no blackout in %v", got)
	}
```

Add:

```go
func TestDiffTurf(t *testing.T) {
	m, _, _ := game(Ruby)
	prev, _ := Read(Ruby, m.read)
	cur := prev
	cur.Captures = prev.Captures + 2
	cur.Trainers = append([]byte{}, prev.Trainers...)
	cur.Trainers[1] |= 1 << 2 // trainer 10
	cur.Trainers[2] |= 1      // trainer 16
	var trainers []int
	n := uint32(0)
	for _, e := range Diff(prev, cur) {
		switch e.Kind {
		case "catch_any":
			n = e.Data["n"].(uint32)
		case "trainer":
			trainers = append(trainers, e.Data["trainer"].(int))
		case "blackout":
			t.Fatal("blackout with a healthy party")
		}
	}
	if n != 2 || len(trainers) != 2 || trainers[0] != 10 || trainers[1] != 16 {
		t.Fatalf("catches %d, trainers %v", n, trainers)
	}

	// Two able mons, one faints: no blackout. The last one faints: a blackout, once.
	two := prev
	two.Party = []Mon{{Personality: 1, Species: 1, Level: 5, HP: 10}, {Personality: 2, Species: 2, Level: 5, HP: 10}}
	one := two
	one.Party = []Mon{two.Party[0], {Personality: 2, Species: 2, Level: 5, HP: 0}}
	none := one
	none.Party = []Mon{{Personality: 1, Species: 1, Level: 5, HP: 0}, one.Party[1]}
	count := func(a, b Snapshot) (k int) {
		for _, e := range Diff(a, b) {
			if e.Kind == "blackout" {
				k++
			}
		}
		return
	}
	if count(two, one) != 0 || count(one, none) != 1 || count(none, none) != 0 {
		t.Fatal("blackout detection")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/gen3 -run Diff`
Expected: FAIL: `events = map[...]` (5 kinds, no blackout) and `catches 0, trainers []`.

- [ ] **Step 3: Write the implementation**

In `diff.go`, update the `Kind` comment to `// badge, catch, catch_any, trainer, blackout, level, faint, map` and add before the `map` check:

```go
	if cur.Captures > prev.Captures {
		ev = append(ev, Event{"catch_any", map[string]any{"n": cur.Captures - prev.Captures}})
	}
	// ponytail: a flag a script clears and sets again (rare) counts as a second win.
	for i := range len(cur.Trainers) * 8 {
		was := i/8 < len(prev.Trainers) && prev.Trainers[i/8]>>(i%8)&1 == 1
		if cur.Trainers[i/8]>>(i%8)&1 == 1 && !was {
			ev = append(ev, Event{"trainer", map[string]any{"trainer": i}})
		}
	}
	if able(prev) && !able(cur) && len(cur.Party) > 0 {
		ev = append(ev, Event{"blackout", map[string]any{}}) // where it happened, not the Center
	}
```

and below `Diff`:

```go
// able is whether a party member that is not an egg can still fight. When the last one faints the
// player blacks out: the games have no counter for it.
func able(s Snapshot) bool {
	for _, m := range s.Party {
		if !m.Egg && m.HP > 0 {
			return true
		}
	}
	return false
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/gen3`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -w internal && gofmt -l . && go vet ./internal/gen3
git add internal/gen3/diff.go internal/gen3/gen3_test.go
git commit -m "gen3: catch_any, trainer and blackout events"
```

---

### Task 4: `active` in the progress report

**Files:**
- Modify: `backend/internal/worker/worker.go` (`Fleet.OnProgress`, `console`, `Viewer.Press`, `watchGame`)
- Modify: `backend/internal/worker/link.go` (`Progress`, `Link`)
- Modify: `backend/internal/fleet/brain.go` (`Fleet.OnProgress`, the `wire.Progress` case)
- Modify: `backend/internal/app/brain.go` (`recorder`)
- Test: `backend/internal/worker/worker_test.go` (`TestPressAndPrune`), `backend/internal/fleet/http_test.go` (`TestPlay`)

**Interfaces:**
- Produces: `worker.Fleet.OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)`; `worker.Progress{Run, Snapshot, Events, Active bool}`; `fleet.Fleet.OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)`; `app.recorder` returns `func(int64, gen3.Snapshot, []gen3.Event, bool)` (ignores `active`; plan C uses it).

- [ ] **Step 1: Write the failing tests**

In `worker_test.go` `TestPressAndPrune`, after the `c.keys` check:

```go
	if !c.active() {
		t.Fatal("a key was just pressed: not active")
	}
	c.mu.Lock()
	c.pressed = time.Now().Add(-activeFor)
	c.mu.Unlock()
	if c.active() {
		t.Fatal("no key for 5 minutes: still active")
	}
```

In `fleet/http_test.go` `TestPlay`, change the hook and the progress message:

```go
	progress := make(chan bool, 1)
	f.OnProgress = func(run int64, _ gen3.Snapshot, _ []gen3.Event, active bool) {
		if run == 7 {
			progress <- active
		}
	}
```

```go
	pr, _ := json.Marshal(map[string]any{"Run": 7, "Active": true})
	send(t, w, wire.Progress, 0, pr)
	select {
	case active := <-progress:
		if !active {
			t.Fatal("active lost on the way")
		}
	case <-ctx(t).Done():
		t.Fatal("no progress")
	}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd backend && go test -count=1 ./internal/worker ./internal/fleet`
Expected: FAIL to build: `c.active undefined`, `cannot use func literal ... as func(int64, gen3.Snapshot, []gen3.Event)`.

- [ ] **Step 3: Write the implementation**

`worker/worker.go`:

```go
	activeFor     = 5 * time.Minute // a player is at the keys if one went down this recently
```

(add to the `const` block that holds `readEvery`.)

`Fleet` field:

```go
	// OnProgress, if set, gets each run's snapshot with what happened since the last one: on every
	// event, and every progressEvery otherwise; active: a key went down in the last activeFor.
	// It must not block for long.
	OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)
```

`console` struct, after `keys uint16`:

```go
	pressed    time.Time // the last key down, for active
```

In `Viewer.Press`, inside the lock:

```go
	if down {
		c.keys |= bit
		c.pressed = time.Now()
	} else {
```

New method next to `dir`:

```go
func (c *console) active() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Since(c.pressed) < activeFor
}
```

In `watchGame`, the report call:

```go
			c.f.OnProgress(c.cart.RunID, s, ev, c.active())
```

`worker/link.go`:

```go
// Progress is what a Progress message carries: the payload of Fleet.OnProgress.
type Progress struct {
	Run      int64
	Snapshot gen3.Snapshot
	Events   []gen3.Event
	Active   bool
}
```

```go
	f.OnProgress = func(run int64, s gen3.Snapshot, ev []gen3.Event, active bool) {
		...
		p, _ := json.Marshal(Progress{run, s, ev, active})
```

`fleet/brain.go`:

```go
	// OnProgress, if set, gets each run's snapshot with what happened since the last one, and
	// whether the player is at the keys (see worker.Fleet.OnProgress). It must not block for long.
	OnProgress func(runID int64, s gen3.Snapshot, events []gen3.Event, active bool)
```

```go
			} else if f.OnProgress != nil {
				f.OnProgress(pr.Run, pr.Snapshot, pr.Events, pr.Active)
			}
```

`app/brain.go` `recorder`: change the signature and the returned closure only:

```go
func recorder(ctx context.Context, s *feed.Service) func(int64, gen3.Snapshot, []gen3.Event, bool) {
	...
	return func(run int64, snap gen3.Snapshot, events []gen3.Event, _ bool) {
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go build ./... && go test -count=1 ./internal/worker ./internal/fleet ./internal`
Expected: `ok` for each.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -w internal && gofmt -l . && go vet ./...
git add internal/worker internal/fleet/brain.go internal/fleet/http_test.go internal/app/brain.go
git commit -m "worker: report whether the player is at the keys"
```

---

### Task 5: `fleet.Notify`

**Files:**
- Modify: `backend/internal/wire/wire.go` (new kind)
- Modify: `backend/internal/fleet/brain.go` (`Notify`)
- Modify: `backend/internal/fleet/http.go` (`Play` writes toasts as text)
- Test: `backend/internal/fleet/http_test.go` (`TestPlay`)

**Interfaces:**
- Produces: `func (f *Fleet) Notify(pib int64, text string)`: every play socket of that Pib gets the text message `{"toast":"<text>"}`; no viewers: nothing happens. `wire.Toast Kind = 't'` (brain-local, never crosses a link).

- [ ] **Step 1: Write the failing test**

In `TestPlay`, right after the restarting check (`{"status":"restarting"}`), add:

```go
	f.Notify(cart.PibID, "+2.3 Route 110")
	if _, b, err := p.Read(ctx(t)); err != nil || string(b) != `{"toast":"+2.3 Route 110"}` {
		t.Fatalf("player got %q %v", b, err)
	}
	f.Notify(99, "nobody") // no console: nothing, no panic
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/fleet -run TestPlay`
Expected: FAIL to build: `f.Notify undefined`.

- [ ] **Step 3: Write the implementation**

`wire/wire.go`, after `Restarting`:

```go
	Toast      Kind = 't' // brain → play socket: {"toast":...} JSON for the player; never on a link
```

`fleet/brain.go`, after `broadcast`:

```go
// Notify shows text to the Pib on every play socket they have open. A viewer too far behind just
// misses it: a toast is not worth dropping a stream for.
func (f *Fleet) Notify(pib int64, text string) {
	p, _ := json.Marshal(map[string]string{"toast": text})
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.consoles[pib]
	if c == nil {
		return
	}
	for v := range c.viewers {
		select {
		case v.ch <- wire.Msg{Kind: wire.Toast, Payload: p}:
		default:
		}
	}
}
```

`fleet/http.go` `Play`: update the doc comment's "Out:" to mention `text {"toast":"..."}`, and the write:

```go
			switch m.Kind {
			case wire.Restarting:
				err = ws.Write(wctx, websocket.MessageText, restarting)
			case wire.Toast:
				err = ws.Write(wctx, websocket.MessageText, m.Payload)
			default:
				err = ws.Write(wctx, websocket.MessageBinary, append([]byte{byte(m.Kind)}, m.Payload...))
			}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/fleet ./internal/wire ./internal`
Expected: `ok` for each.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -w internal && gofmt -l . && go vet ./...
git add internal/wire/wire.go internal/fleet
git commit -m "fleet: Notify toasts a Pib's play sockets"
```

---

### Task 6: Docs and PR

**Files:**
- Modify: `docs/architecture.md` (the `gen3` row: "Pure Gen 3 RAM and save reader, Hoenn zones")

- [ ] **Step 1:** Update the `gen3` row's "Owns" cell in `docs/architecture.md` to `Pure Gen 3 RAM and save reader; Hoenn zones and the map-to-zone tables`.
- [ ] **Step 2:** Full local check: `cd backend && gofmt -w internal && gofmt -l . && go vet ./... && go test -count=1 ./internal/gen3 ./internal/worker ./internal/fleet ./internal/wire ./internal` → all `ok`, nothing printed by gofmt.
- [ ] **Step 3:** Commit `docs: gen3 owns the zones`, push the branch, open the PR "Turf A: game reads" (body: what each task added, link to the plan; end with the 🤖 footer). Do not merge.

---

## Appendix: zone table generator

Run with pret's two `map_groups.json` files (`gh api repos/pret/pokeruby/contents/data/maps/map_groups.json -H "Accept: application/vnd.github.raw"`, same for `pokeemerald`): `python3 -I zones.py rs_groups.json e_groups.json`. It prints both Go tables, and on stderr the maps that earn nothing and a check that every zone has a map.

```python
import json, re, sys
towns = [("littleroot","Littleroot Town","LittlerootTown"),("oldale","Oldale Town","OldaleTown"),
 ("petalburg","Petalburg City","PetalburgCity"),("rustboro","Rustboro City","RustboroCity"),
 ("dewford","Dewford Town","DewfordTown"),("slateport","Slateport City","SlateportCity"),
 ("mauville","Mauville City","MauvilleCity"),("verdanturf","Verdanturf Town","VerdanturfTown"),
 ("fallarbor","Fallarbor Town","FallarborTown"),("lavaridge","Lavaridge Town","LavaridgeTown"),
 ("fortree","Fortree City","FortreeCity"),("lilycove","Lilycove City","LilycoveCity"),
 ("mossdeep","Mossdeep City","MossdeepCity"),("sootopolis","Sootopolis City","SootopolisCity"),
 ("pacifidlog","Pacifidlog Town","PacifidlogTown"),("ever-grande","Ever Grande City","EverGrandeCity")]
town_of = {c: i for i,_,c in towns}
indoor = {("Indoor"+c.replace("City","").replace("Town","")): i for i,_,c in towns}
# dungeons and special maps: name prefix -> zone ("" = earns nothing)
prefix = [
 ("MeteorFalls","route-114"),("RusturfTunnel","route-116"),("Underwater_SootopolisCity","sootopolis"),
 ("DesertRuins","route-111"),("GraniteCave","dewford"),("PetalburgWoods","route-104"),
 ("MtChimney","route-112"),("JaggedPass","route-112"),("FieryPath","route-112"),("MagmaHideout","route-112"),
 ("MtPyre","route-122"),("AquaHideout","lilycove"),("Underwater_SeafloorCavern","route-128"),
 ("SeafloorCavern","route-128"),("CaveOfOrigin","sootopolis"),("VictoryRoad","ever-grande"),
 ("ShoalCave","route-125"),("NewMauville","route-110"),("AbandonedShip","route-108"),
 ("IslandCave","route-105"),("AncientTomb","route-120"),("ScorchedSlab","route-120"),
 ("Underwater_Route134","route-134"),("Underwater_SealedChamber","route-134"),("SealedChamber","route-134"),("SkyPillar","route-131"),
 ("MirageTower","route-111"),("DesertUnderpass","route-114"),("SafariZone","route-121"),
 ("InsideOfTruck","littleroot"),
]
under_rs = {"Underwater1":"route-124","Underwater2":"route-126","Underwater3":"route-127","Underwater4":"route-128"}
def zone(group, name):
    if group == "gMapGroup_TownsAndRoutes":
        if name in town_of: return town_of[name]
        if name in under_rs: return under_rs[name]
        m = re.fullmatch(r"(?:Underwater_)?Route(\d{3})", name)
        assert m, name
        return "route-"+m.group(1)
    g = group[len("gMapGroup_"):]
    if g in indoor: return indoor[g]
    m = re.fullmatch(r"IndoorRoute(\d{3})(?:Prototype)?", g)
    if m: return "route-"+m.group(1)
    assert g in ("Dungeons","IndoorDynamic","SpecialArea"), g
    if "Unused" in name or "Unknown" in name: return ""
    for p, z in prefix:
        if name.startswith(p): return z
    return ""  # secret bases, link rooms, contest halls, ships, Battle Tower/Frontier, islands, dynamic caves
def table(path):
    d = json.load(open(path)); out = []; none = []
    for g in d["group_order"]:
        row = []
        for n in d[g]:
            z = zone(g, n); row.append(z)
            if not z: none.append(n)
        out.append(row)
    return out, none
def go(var, rows):
    s = "var %s = [][]string{\n" % var
    for r in rows:
        line = "\t{" + ", ".join('"%s"' % z for z in r) + "},\n"
        s += line
    return s + "}\n"
rs, rsn = table(sys.argv[1]); e, en = table(sys.argv[2])
print(go("rsZones", rs)); print(go("eZones", e))
print("// none RS:", sorted(set(rsn)), file=sys.stderr); print("// none E:", sorted(set(en)), file=sys.stderr)
ids = {z for r in rs+e for z in r if z}
want = {t[0] for t in towns} | {"route-%d"%n for n in range(101,135)}
print("missing:", want-ids, "extra:", ids-want, file=sys.stderr)
```
