# Trainer Score (4a) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every Pib has one run for good, a Trainer Score (0–1000, never drops, with a title) and
uncapped Points, ranked on `/scoreboard` and shown on a trainer card at `/trainer/[pib]`; a side's
strength becomes its Pibs' Scores weighted by the turf it holds.

**Architecture:** `gen3` learns to read what the Score needs (flags, key items, HMs, Battle Tower
streaks, berry trees, the secret base, the PC boxes) and `Diff` turns it into new events. A new
module `score` owns two tables: `scores` (one row per active run: every part at its best, the title,
what the board shows) and `trainer_points` (one row per award, unique per Pib, server firsts unique
on the server). The brain's recorder (the progress hook) calls `score.Record` after `turf.Earn`.
Migration 0010 collapses every Pib to one run (the most progressed) and the brain moves the other
runs' files to `<data>/archive`. `turf`'s strength reads the Scores through a func app wires.

**Tech Stack:** Go 1.26 (stdlib; pgx v5, testcontainers via `internal/testkit`), SvelteKit 3 /
Svelte 5 runes (TS, `node --test`), Helm.

Spec: `docs/superpowers/specs/2026-12-08-trainer-score-design.md`. Base: `main` at `a2b8e5f`; branch
`feat/trainer-score`. Every code block below was built and tested in a scratch worktree off that
base (backend with `PPPP_TEST_ROMS=~/Downloads`, frontend check, test and build, `helm lint`); the
diffs are that code exactly.

## Global Constraints

- Lazy rules (CLAUDE.md): "stdlib before a dependency, no interface with one implementation, no config before it varies. Deliberate shortcuts carry a `ponytail:` comment naming the ceiling."
- Module rules: `docs/architecture.md`, enforced by `backend/internal/arch_test.go`. `gen3` imports nothing from the module; the new `score` may import `platform`, `gen3`, `runs`, `pibs` and reads no other module's tables.
- Storage: "lose it and it hurts → Postgres. Rebuildable → Redis. Saves, states, ROMs → files." Scores and Points are Postgres; archived saves and states stay files (`<PPPP_DATA_DIR>/archive/`). Nothing is deleted.
- Never commit ROMs, saves or secrets. ROM and RAM addresses cite pret (headers or `.sym`) in a comment; tests on real ROMs read `PPPP_TEST_ROMS` and skip without it.
- "**One run per Pib.** `/run/switch` and its UI go. The game is picked once, when joining. A Pib with several runs keeps the one with the most progress": "badges, then Pokédex caught, then play time, then the active run, then the newest. A run with no `progress` row counts zero."
- Species tiers: "S+ Titan 100, M Mythical 100, S Legendary 85, A 70 (base-stat total ≥ 525), B 45 (480–524), C 30 (420–479), D 20 (340–419), E 10 (300–339), F 5 (under 300)"; hand map: Slaking down to B, Azumarill and Medicham up to B, Shedinja up to C. "An unknown species is F."
- Score parts: Story 200, Pokédex 400, Team 150, Key items 100, Side 100, Rarities 50; "Every part keeps its best value ever"; "All maths in integers, each part rounded down".
- Titles: 0 Youngster F, 100 Bug Catcher E, 200 Ace Trainer D, 300 Gym Leader C, 450 Elite Four B, 600 Champion A (Hall of Fame), 800 Sky Pillar Legend S (Hall of Fame), 920 Pokémon Master S+ (Hall of Fame and the Hoenn Dex). "Titles are shown with the side: 'Magma Ace Trainer'."
- "**Ranking:** `score × 10,000 + points`; ties go to whoever reached their Score first."
- Points: "unique on `(pib, source, ref)`: each award pays once"; "**Daily caps** (`catch_any`; `plant` + `pick`) reset at the turf tick"; "Emerald's Tower and Frontier rows together are capped at the same 280 per Pib"; server firsts by "a partial unique index"; "**No backfill.**"
- "strength(side) = Σ over the side's active Pibs of max(v3 Score, v2 imported score) × (0.5 + the side's share of the 50 zones held at the last tick)"; "the handicap clamp (0.8–1.25) and the 15% guard stay".
- "**Title toasts are private.**" `{"t": "title", "title": "Magma Ace Trainer", "grade": "D"}` to the Pib alone.
- Frontend: every call to the brain is a named function in `src/lib/api.ts`; URLs live in `backend/internal/app/routes.go`. Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS.
- Out of scope (spec): achievements, 4b–4e, link history, rank arrows, medals, "days at #1", Turf MVP, the canvas profile's Overview, Achievements and Link tabs, nature and ability, "Watch live".

## Decisions this plan makes (spec gaps)

- **The run collapse, exactly.** `DISTINCT ON (pib_id)` over `runs LEFT JOIN progress`, ordered by
  `badges DESC, dex_owned DESC, play_seconds DESC, active DESC, started_at DESC, id DESC` (missing
  `progress` counts 0). The kept run is set active, every other run inactive; `runs_pib_game_key`
  is dropped; `turf_pibs` is pointed at the kept run with its side and game. Every other table keeps
  its rows on the run they name (`game_events`, `progress`, `turf_points`: history). The partial
  unique index `runs_one_active` plus `Start`'s `ErrHasRun` keep it one run from then on. The
  migration test (`TestOneRunPerPib`) re-runs the SQL from `migrations.FS` on three Pibs.
- **The archive** runs at every brain start: `runs.Archived` (every inactive run) then
  `app.archive`, which moves `saves/<pib>/<run>.sav` and `states/<pib>/<run>/*` to the same paths
  under `<data>/archive/` and removes the emptied states folder. A failure is logged and the next
  start tries again; a move that finds nothing does nothing. `ponytail:` a worker parking an old
  console during the rollout may write one last state after the move; the next start moves it.
- **No switch anywhere:** `runs.Switch`, its errors, `SwitchEvery`, `Handlers.OnSwitch`, the route,
  `pibs.MarkDefected` and the `/start` switch UI go; `/start` sends a Pib with a run to `/play`;
  `sides.ts` loses the "current side" exception. `pibs.defected_at` and the team page's Defector tag
  stay (history). `fleet.Fleet.End` and the worker's `end` op are no longer called by the brain;
  they stay (the worker's stale-run guard in `Watch` still ends a console of an archived run).
  `runs.Service` keeps its unused `pibs` field (deleting it changes `runs.New`'s callers for nothing).
- **Unreadable from RAM, and what replaces it.** `GAME_STAT_PLANTED_BERRIES` is never incremented
  by the games (pret: no `IncrementGameStat` for it) and nothing counts harvests. Plant and pick are
  read from the berry trees' stages (`0 → 1` plant, `5 → 0` pick, tree stage low 7 bits); the
  Score's "a berry ever planted" is a `plant` row in the ledger. `ponytail:` a tree dying of old age
  reads as a pick (1 point, capped daily).
- **pret sources.** SaveBlock offsets and flag numbers from `include/global.h`,
  `include/constants/flags.h`, `include/pokemon.h`, `include/pokemon_storage_system.h` (pokeruby and
  pokeemerald); RAM and ROM addresses from the symbols branch's `.sym` files (`gPokemonStorage`
  `0x020300A0` in every R/S revision; Emerald's `gPokemonStoragePtr` `0x03005D94`; `gBaseStats`
  per R/S revision, Emerald's `gSpeciesInfo` `0x083203CC`). The species → national table is
  generated from pokeemerald's `sSpeciesToNationalPokedexNum` and checked against each ROM's own
  (`TestDexROMs`); the Hoenn Dex is `sHoennToNationalOrder`'s first 202; key items are checked to be
  in each ROM's key pocket (item `+0x1A` = 5).
- **Key items** (spec list): R/S 259–288 (Mach Bike to Devon Scope) without 267 (no item), 275
  (Eon Ticket), 276 (Red Orb), 277 (Blue Orb): 26. Emerald: those plus 372 (Powder Jar) and 375
  (Magma Emblem): 28. The Mystic and Aurora Tickets, the Old Sea Map and the FireRed imports are
  past 288 and not listed.
- **The PC is read every second** (14 × 30 × 80 B ≈ 33.6 KB) and reduced in `gen3` to `Held`,
  `Shinies` and `Contest`: the raw boxes never travel. Emerald's storage pointer must point into
  EWRAM, else `Read` is not ok (a torn or loading read). The worker's weather hold re-reads the
  snapshot while paused, so it peeks once more (Task 5's test).
- **A legendary's first catch** pays tier × 2 instead of tier (spec "a legendary pays tier × 2");
  the server-first bonus stays tier.
- **Ref encodings:** `level` personality × 1000 + level; `evolve` personality × 1000 + dex;
  `ribbon` personality × 100 + category × 10 + rank; `tower` mode × 1000 + streak; `plant`/`pick`
  day × 1000 + tree (day = the tick's day start ÷ 86400); `catch_any` the game's capture count
  reached, counting down for several in one report.
- **Torn reports.** Score drops a report with more than 10 events of one kind or a `catch_any` of
  more than 10 (turf's own threshold), logged. Inactive runs' reports are ignored.
- **Caps** are clipped, not refused: the row that would cross a cap pays what is left. All of a
  report's rows go in one transaction under `pg_advisory_xact_lock(5, pib)` (turf's `Earn` uses 3).
- **Server firsts:** the partial unique index is `(source, ref) WHERE source IN ('first_catch',
  'first_badge', 'first_champion')` (explicit, so later sources named `first_*` do not join it by
  accident); `INSERT ... ON CONFLICT DO NOTHING`.
- **`scores` names:** the Side part is `side_quests` and the run's side `team_side` (one column
  can't be both `side`s). `badges` is the bitmask; the row also keeps `game` for the card. Score
  copies the run's side at each report so the board never reads `runs`.
- **Tiers before a cartridge:** base totals are read once from the newest cartridge of any game
  (`BaseTotals`, memoised once it answers); until then every species but the named legends is F,
  logged once.
- **Strength's "zones held"** are the last tick's holders (`zone_days` of the latest tick), divided
  by the 50 zones. Strength is now 0 for a Pib with neither a Score nor a v2 score; the side floor
  of 1 stays.
- **Turf totals** for the board are every turf point a Pib earned except `blackout` rows (those ink
  the other side).
- **Species names** are not in 4a: party cards show "No. 25". `ponytail:` the ROM's species name
  table comes with 4b's Pokédex. Badges show numbered, without leaders.
- **The title toast** is a bubble, not an alert: `alerts.ts` gains `Bubble` (with `href`), the
  stack becomes generic; no alert row, no unread count. Ids are negative (`-Date.now()`) so they
  never meet an alert's.
- **Sort `time`** (play time) replaces the spec draft's `play`; a bad `side` or `sort` is `400`.

## Seams

None: 4a is one branch. Later items (4b–4e, achievements, link) add their own `trainer_points`
sources and labels in `score.ts`'s `labels`; an unknown source shows as is.

## Shared files

| File | 4a's rows |
| --- | --- |
| `backend/internal/app/brain.go` | Task 2: the archive at start, `runs.Handlers` without `OnSwitch`. Task 10: `scoreSvc` and its fields, `turfSvc.Scores`, `scoreSvc.TurfOf`, the recorder's `sc`, `baseTotals`, `score.Handlers` |
| `backend/internal/app/routes.go` | Task 2: the switch route goes. Task 10: the `score` handlers field, two routes |
| `backend/internal/arch_test.go` | Task 9: the `score` row |
| `docs/architecture.md` | Task 10: the `runs`, `turf`, `score`, `gen3` rows; the enforced list |
| `frontend/src/lib/api.ts` | Task 4: types and two calls; `switchRun` goes |

## Waves

Tasks in one wave touch disjoint files and can run in parallel; a wave starts when the previous one
is merged into the branch.

| Wave | Tasks | Needs |
| --- | --- | --- |
| 1 | 1 (gen3 tables), 2 (runs one per Pib), 3 (turf strength), 4 (frontend lib, API, `/start`) | the base |
| 2 | 5 (gen3 reads), 6 (frontend pages) | 5: 1. 6: 4 |
| 3 | 7 (gen3 events) | 5 |
| 4 | 8 (score pure) | 1, 5, 7 |
| 5 | 9 (score service, migration 0011, HTTP) | 2, 8 |
| 6 | 10 (app wiring, docs) | 2, 3, 9 |
| 7 | 11 (whole check, manual run, PR) | all |

Files per task (no two tasks of a wave share one): 1 `gen3/dex*.go`, `gen3/rom.go`; 2
`migrations/0010_*`, `runs/*`, `pibs/pibs*.go`, `app/archive*.go`, `app/brain.go`, `app/routes.go`;
3 `turf/strength.go`, `turf/turf.go`, `turf/turf_test.go`; 4 `frontend/src/lib/{api,score,score.test,sides,sides.test,alerts,live.svelte,icons}.ts`,
`AlertBubbles.svelte`, `routes/start/+page.svelte`; 5 `gen3/gen3*.go`, `gen3/party.go`,
`emu/where_test.go`, `worker/weather_test.go`; 6 `routes/scoreboard/`, `routes/trainer/`,
`routes/+layout.svelte`; 7 `gen3/diff*.go`; 8 `score/parts*.go`, `score/awards.go`; 9
`migrations/0011_*`, `score/{score,board,http,score_test}.go`, `arch_test.go`; 10 `app/brain.go`,
`app/routes.go`, `docs/architecture.md`.

## File Structure

Backend (`backend/`):

- `internal/gen3/dex.go` (create): `HoennDex`, `NationalDex`, `KeyItems`, `BaseTotals`; `rom.go`: `ROM.baseStats`.
- `internal/gen3/gen3.go`, `party.go` (modify): the new snapshot fields, the `family` offsets table, the PC boxes, `box`, `Mon.Dex/Shiny/Ribbons/Rank`.
- `internal/gen3/diff.go` (modify): the new events.
- `migrations/0010_runs_one_per_pib.sql` (create): the collapse.
- `internal/runs/runs.go`, `http.go` (modify): no switch; `Archived`. `internal/pibs/pibs.go`: no `MarkDefected`.
- `internal/app/archive.go` (create): the file move. `brain.go`, `routes.go` (modify).
- `internal/score/` (create): `parts.go` (tiers, parts, titles), `awards.go` (events to Points), `score.go` (`Service`, `Record`, `Totals`), `board.go` (`Board`, `Card`), `http.go`.
- `migrations/0011_score_points.sql` (create): `scores`, `trainer_points`.
- `internal/turf/strength.go`, `turf.go` (modify): strength from Scores; `Totals`; `Service.Scores`.

Frontend (`frontend/src/`):

- `lib/score.ts` (create): tier colours, sorts, the bar, the where line, source labels, badges. Pure, tested.
- `lib/api.ts`, `alerts.ts`, `live.svelte.ts`, `AlertBubbles.svelte`, `sides.ts`, `icons.ts` (modify).
- `routes/scoreboard/+page.svelte`, `routes/trainer/[pib]/+page.svelte` (create); `routes/start/+page.svelte`, `routes/+layout.svelte` (modify).

Docs: `docs/architecture.md`.

---

### Task 1: gen3, the Dex tables, key items and base stats

**Files:**
- Create: `backend/internal/gen3/dex.go`
- Modify: `backend/internal/gen3/rom.go` (`ROM.baseStats` and its value per revision)
- Test: `backend/internal/gen3/dex_test.go`

**Interfaces:**
- Consumes: `gen3.Game`, `gen3.ROM` and the revision table `roms` in `rom.go` (`Identify(rom []byte) (ROM, bool)`, `romBase`).
- Produces:
  - `var HoennDex [202]uint16` (national numbers in Hoenn Dex order)
  - `func NationalDex(species uint16) uint16` (internal species to national; 0 for none)
  - `func KeyItems(g Game) []uint16` (the key items a Pib can own in g: R/S 26, Emerald 28)
  - `func BaseTotals(rom []byte) (t [387]int, ok bool)` (by national number; ok false for an unknown ROM)

- [ ] **Step 1: Write the failing test**

Create `backend/internal/gen3/dex_test.go`:

````go
package gen3

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNationalDex(t *testing.T) {
	for sp, want := range map[uint16]uint16{0: 0, 1: 1, 251: 251, 252: 0, 276: 0, 277: 252, 280: 255, 286: 261, 411: 358, 412: 0} {
		if got := NationalDex(sp); got != want {
			t.Errorf("NationalDex(%d) = %d, want %d", sp, got, want)
		}
	}
	got := map[uint16]bool{}
	for sp := uint16(277); sp <= 411; sp++ {
		got[NationalDex(sp)] = true
	}
	for n := uint16(252); n <= 386; n++ {
		if !got[n] {
			t.Fatalf("no internal species is #%d", n)
		}
	}
	if HoennDex[0] != 252 || HoennDex[25] != 277 || HoennDex[200] != 385 || HoennDex[201] != 386 {
		t.Fatalf("HoennDex = %v", HoennDex)
	}
	if len(KeyItems(Ruby)) != 26 || len(KeyItems(Emerald)) != 28 || !slices.Contains(KeyItems(Emerald), 375) {
		t.Fatalf("key items: R %v, E %v", KeyItems(Ruby), KeyItems(Emerald))
	}
}

// TestDexROMs checks the static tables and the base stats against every ROM in $PPPP_TEST_ROMS
// (never committed): the ROM's species-to-National table, each key item in the ROM's key pocket
// (struct Item, 44 bytes, pocket at 0x1A, POCKET_KEY_ITEMS = 5), and known base-stat totals.
func TestDexROMs(t *testing.T) {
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
			for sp := uint16(1); sp < speciesCount; sp++ {
				own := binary.LittleEndian.Uint16(rom[r.dexNums-romBase+2*uint32(sp-1):])
				if own > dexCount {
					own = 0 // the unused slots
				}
				if NationalDex(sp) != own {
					t.Errorf("species %d: ours #%d, the ROM's #%d", sp, NationalDex(sp), own)
				}
			}
			for _, id := range KeyItems(r.Game) {
				if pocket := rom[r.items-romBase+uint32(id)*itemSize+0x1A]; pocket != 5 {
					t.Errorf("item %d: pocket %d, not key items", id, pocket)
				}
			}
			bst, ok := BaseTotals(rom)
			if !ok {
				t.Fatal("no base totals")
			}
			for dex, want := range map[int]int{1: 318, 150: 680, 289: 670, 292: 236, 384: 680, 386: 600} {
				if bst[dex] != want {
					t.Errorf("#%d: total %d, want %d", dex, bst[dex], want)
				}
			}
			for dex := 1; dex <= 386; dex++ {
				if bst[dex] < 150 || bst[dex] > 720 {
					t.Errorf("#%d: total %d", dex, bst[dex])
				}
			}
		})
	}
	if _, ok := BaseTotals(header("BPEE", 0)); ok {
		t.Error("a ROM cut short gave base totals")
	}
}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./internal/gen3 -run "TestNationalDex|TestDexROMs"`

Expected: FAIL, build failed: `undefined: NationalDex` (and `HoennDex`, `KeyItems`, `BaseTotals`).

- [ ] **Step 3: Implement**

Create `backend/internal/gen3/dex.go`:

````go
package gen3

// hoennSpecies is the National Dex number of each Hoenn species in the games' internal order
// (internal 277 Treecko to 411 Chimecho). Generated from pokeemerald's src/pokemon.c
// sSpeciesToNationalPokedexNum (the same in pokeruby); TestNationalDexROMs checks it against each
// ROM's own table. Internal 1–251 are their own National number; 252–276 are unused slots.
var hoennSpecies = [135]uint16{
	252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271,
	272, 273, 274, 275, 290, 291, 292, 276, 277, 285, 286, 327, 278, 279, 283, 284, 320, 321, 300, 301,
	352, 343, 344, 299, 324, 302, 339, 340, 370, 341, 342, 349, 350, 318, 319, 328, 329, 330, 296, 297,
	309, 310, 322, 323, 363, 364, 365, 331, 332, 361, 362, 337, 338, 298, 325, 326, 311, 312, 303, 307,
	308, 333, 334, 360, 355, 356, 315, 287, 288, 289, 316, 317, 357, 293, 294, 295, 366, 367, 368, 359,
	353, 354, 336, 335, 369, 304, 305, 306, 351, 313, 314, 345, 346, 347, 348, 280, 281, 282, 371, 372,
	373, 374, 375, 376, 377, 378, 379, 382, 383, 384, 380, 381, 385, 386, 358,
}

// HoennDex is the 202 Hoenn Pokédex entries as National numbers, in Hoenn order: pokeemerald's
// sHoennToNationalOrder, first 202 (Jirachi and Deoxys last).
var HoennDex = [202]uint16{
	252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271,
	272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 288, 289, 63, 64,
	65, 290, 291, 292, 293, 294, 295, 296, 297, 118, 119, 129, 130, 298, 183, 184, 74, 75, 76, 299,
	300, 301, 41, 42, 169, 72, 73, 302, 303, 304, 305, 306, 66, 67, 68, 307, 308, 309, 310, 311,
	312, 81, 82, 100, 101, 313, 314, 43, 44, 45, 182, 84, 85, 315, 316, 317, 318, 319, 320, 321,
	322, 323, 218, 219, 324, 88, 89, 109, 110, 325, 326, 27, 28, 327, 227, 328, 329, 330, 331, 332,
	333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 348, 174, 39, 40, 349,
	350, 351, 120, 121, 352, 353, 354, 355, 356, 357, 358, 359, 37, 38, 172, 25, 26, 54, 55, 360,
	202, 177, 178, 203, 231, 232, 127, 214, 111, 112, 361, 362, 363, 364, 365, 366, 367, 368, 369, 222,
	170, 171, 370, 116, 117, 230, 371, 372, 373, 374, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384,
	385, 386,
}

// NationalDex is internal species' National Dex number; 0 for none or an unused slot.
func NationalDex(species uint16) uint16 {
	switch {
	case species >= 1 && species <= 251:
		return species
	case species >= 277 && species <= 411:
		return hoennSpecies[species-277]
	}
	return 0
}

// keyItems is the key items a player of each family can get without an event or another game: the
// item table's key pocket (pret src/data/items.h, pokeruby src/data/items_en.h) minus the Eon,
// Mystic and Aurora Tickets, the Old Sea Map, the Red and Blue Orbs (never handed to the player)
// and Emerald's FireRed imports. TestDexROMs checks each is in the ROM's key pocket.
var keyItems = func() map[Game][]uint16 {
	var rs []uint16
	for id := uint16(259); id <= 288; id++ { // Mach Bike .. Devon Scope
		if id != 267 && (id < 275 || id > 277) { // 267 is no key item; Eon Ticket, Red and Blue Orb
			rs = append(rs, id)
		}
	}
	e := append(append([]uint16{}, rs...), 372, 375) // Powder Jar, Magma Emblem
	return map[Game][]uint16{Ruby: rs, Sapphire: rs, Emerald: e}
}()

// KeyItems is the key items a player of g can hold (ids), the Score's list.
func KeyItems(g Game) []uint16 { return keyItems[g] }

// BaseTotals is each National Dex species' base-stat total (index = dex number, 0 unused), read
// from the ROM's base stats (R/S gBaseStats, Emerald gSpeciesInfo: 28 bytes per internal species,
// the six stats first). ok is false for a revision gen3 does not know or a short ROM.
func BaseTotals(rom []byte) (t [387]int, ok bool) {
	r, ok := Identify(rom)
	if !ok {
		return t, false
	}
	at := int(r.baseStats - romBase)
	if at+28*speciesCount > len(rom) {
		return t, false
	}
	for sp := uint16(1); sp < speciesCount; sp++ {
		if n := NationalDex(sp); n != 0 {
			b := rom[at+28*int(sp):]
			t[n] = int(b[0]) + int(b[1]) + int(b[2]) + int(b[3]) + int(b[4]) + int(b[5])
		}
	}
	return t, true
}
````

Modify `backend/internal/gen3/rom.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/gen3/rom.go b/backend/internal/gen3/rom.go
index e937cd8..3b3530b 100644
--- a/backend/internal/gen3/rom.go
+++ b/backend/internal/gen3/rom.go
@@ -8,7 +8,7 @@ import "fmt"
 // Addresses from pret's .sym files only (symbols branch: pokeruby.sym, pokeruby_rev1.sym, which is
 // also rev2's, pokesapphire.sym, pokesapphire_rev1.sym, likewise, and pokeemerald.sym). Checked on
 // real ROMs by the ROM tests: gen3/rom_test.go (sprites), gen3/words_test.go (note words),
-// emu/where_test.go (CB2_Overworld).
+// emu/where_test.go (CB2_Overworld), gen3/dex_test.go (base stats).
 type ROM struct {
 	Game      Game
 	overworld uint32 // CB2_Overworld: gMain.callback2 holds it, Thumb bit set, while the overworld runs
@@ -18,28 +18,30 @@ type ROM struct {
 	// Note words (words.go): gSpeciesNames, gMoveNames, gItems and the species-to-National-Dex table
 	// (Emerald sSpeciesToNationalPokedexNum, R/S gSpeciesToNationalPokedexNum).
 	speciesNames, moveNames, items, dexNums uint32
+	// Base stats, 28 bytes per internal species (R/S gBaseStats, Emerald gSpeciesInfo): dex.go.
+	baseStats uint32
 }
 
 // The note-word columns are checked on Emerald and on Ruby and Sapphire 1.2 (gen3/words_test.go);
 // the 1.0 and 1.1 rows only against pret's .sym.
 var roms = map[string]ROM{
 	"AXVE0": {Ruby, 0x080543A4, 0x0830FD48, 0x08310F48, 0x0831A5A8, 0x0831B7A8,
-		0x081F716C, 0x081F8320, 0x083C5564, 0x081FC516},
+		0x081F716C, 0x081F8320, 0x083C5564, 0x081FC516, 0x081FEC18},
 	"AXVE1": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0,
-		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E},
+		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E, 0x081FEC30},
 	// ponytail: the rev2 rows (AXVE2, AXPE2) reuse pret's rev1 symbols. The sprite cut passes on
 	// Ruby and Sapphire 1.2 (TestPlayerSheetROMs); the overworld callback is unverified until the emu
 	// Where test runs on a 1.2 save.
 	"AXVE2": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0,
-		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E},
+		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E, 0x081FEC30},
 	"AXPE0": {Sapphire, 0x080543A8, 0x0830FCD8, 0x08310ED8, 0x0831A538, 0x0831B738,
-		0x081F70FC, 0x081F82B0, 0x083C55BC, 0x081FC4A6},
+		0x081F70FC, 0x081F82B0, 0x083C55BC, 0x081FC4A6, 0x081FEBA8},
 	"AXPE1": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750,
-		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE},
+		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE, 0x081FEBC0},
 	"AXPE2": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750,
-		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE},
+		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE, 0x081FEBC0},
 	"BPEE0": {Emerald, 0x08085E5C, 0x084975F8, 0x084987F8, 0x084A3078, 0x084A4278,
-		0x083185C8, 0x0831977C, 0x085839A0, 0x0831DC82},
+		0x083185C8, 0x0831977C, 0x085839A0, 0x0831DC82, 0x083203CC},
 }
 
 // Identify tells which revision rom is; ok is false for anything but the US Ruby, Sapphire and
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 -v ./internal/gen3 -run "TestNationalDex|TestDexROMs"`

Expected: `ok`; with the ROMs in `~/Downloads`, `TestDexROMs` runs a subtest per ROM (no SKIP).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3/dex.go backend/internal/gen3/dex_test.go backend/internal/gen3/rom.go
git commit -m "gen3: national and Hoenn dex, key items, base totals"
```

---

### Task 2: runs, one run per Pib (migration 0010, the archive, no switch)

**Files:**
- Create: `backend/migrations/0010_runs_one_per_pib.sql`, `backend/internal/app/archive.go`
- Modify: `backend/internal/runs/runs.go`, `backend/internal/runs/http.go`, `backend/internal/pibs/pibs.go`, `backend/internal/app/brain.go`, `backend/internal/app/routes.go`
- Test: `backend/internal/runs/runs_test.go`, `backend/internal/runs/http_test.go`, `backend/internal/pibs/pibs_test.go`, `backend/internal/app/archive_test.go`

**Interfaces:**
- Consumes: `migrations.FS` (embedded SQL), `runs.Run`, `testkit.Postgres`.
- Produces:
  - `func (s *runs.Service) Archived(ctx context.Context) ([]runs.Run, error)` (every inactive run, by id)
  - `func archive(dataDir string, old []runs.Run) error` in `app` (moves their saves and states under `<dataDir>/archive/`)
  - removed: `runs.Service.Switch`, `runs.ErrSameRun`, `ErrTooSoon`, `ErrNotWeaker`, `SwitchEvery`, `runs.Handlers.Switch`, `Handlers.OnSwitch`, `pibs.Service.MarkDefected`, the route `POST /api/v1/run/switch`

- [ ] **Step 1: Write the failing test**

Modify `backend/internal/runs/runs_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/runs/runs_test.go b/backend/internal/runs/runs_test.go
index 851b4d3..6b43d67 100644
--- a/backend/internal/runs/runs_test.go
+++ b/backend/internal/runs/runs_test.go
@@ -3,14 +3,18 @@ package runs_test
 import (
 	"context"
 	"errors"
+	"io/fs"
+	"slices"
 	"testing"
 
+	"github.com/jackc/pgx/v5"
 	"github.com/jackc/pgx/v5/pgxpool"
 
 	"github.com/tomassirio/PPPPv3/backend/internal/carts"
 	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
 	"github.com/tomassirio/PPPPv3/backend/internal/runs"
 	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
+	"github.com/tomassirio/PPPPv3/backend/migrations"
 )
 
 // newService has a cartridge row for each game (no file needed to start a run).
@@ -123,79 +127,10 @@ func TestStrengthWithoutTurf(t *testing.T) {
 	}
 }
 
-func TestSwitch(t *testing.T) {
-	ctx := context.Background()
-	s, ps, db := newService(t, "ruby", "sapphire", "emerald")
-	strength := fixed(s, 100, 100)
-	a, _ := ps.Ensure(ctx, "a@x.io", "a")
-	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, ""); !errors.Is(err, runs.ErrNoRun) {
-		t.Fatalf("switch without a run: %v", err)
-	}
-	ruby, _ := s.Start(ctx, a.ID, "", carts.GameRuby)
-	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, ""); !errors.Is(err, runs.ErrSameRun) {
-		t.Fatalf("same run: %v", err)
-	}
-	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, runs.Aqua); !errors.Is(err, runs.ErrBadChoice) {
-		t.Fatalf("ruby as aqua: %v", err)
-	}
-
-	// Another game on the same side is free: no Defector tag.
-	em, err := s.Switch(ctx, a.ID, carts.GameEmerald, runs.Magma)
-	if err != nil || em.Side != runs.Magma || !em.Active || em.ID == ruby.ID {
-		t.Fatalf("to emerald: %+v %v", em, err)
-	}
-	if p, _ := ps.ByID(ctx, a.ID); p.DefectedAt != nil {
-		t.Fatal("same-side switch made a defector")
-	}
-
-	// Changing side: only to the weaker one.
-	if _, err := s.Switch(ctx, a.ID, carts.GameSapphire, ""); !errors.Is(err, runs.ErrNotWeaker) {
-		t.Fatalf("to an equal side: %v", err)
-	}
-	strength[runs.Aqua] = 90
-	sap, err := s.Switch(ctx, a.ID, carts.GameSapphire, "")
-	if err != nil || sap.Side != runs.Aqua || sap.Game != carts.GameSapphire {
-		t.Fatalf("to sapphire: %+v %v", sap, err)
-	}
-	if p, _ := ps.ByID(ctx, a.ID); p.DefectedAt == nil {
-		t.Fatal("not a defector after changing side")
-	}
-	if cur, _ := s.Current(ctx, a.ID); cur.ID != sap.ID {
-		t.Fatalf("current = %+v", cur)
-	}
-	if old, _ := s.ByID(ctx, ruby.ID); old.Active || old.Side != runs.Magma {
-		t.Fatalf("old run = %+v, want kept and inactive", old)
-	}
-
-	// Back within 4 weeks: refused, even toward the weaker side.
-	strength[runs.Magma] = 80
-	if _, err := s.Switch(ctx, a.ID, carts.GameRuby, ""); !errors.Is(err, runs.ErrTooSoon) {
-		t.Fatalf("too soon: %v", err)
-	}
-	ago := func() {
-		if _, err := db.Exec(ctx, "UPDATE pibs SET defected_at = now() - interval '29 days'"); err != nil {
-			t.Fatal(err)
-		}
-	}
-	ago()
-	back, err := s.Switch(ctx, a.ID, carts.GameRuby, "")
-	if err != nil || back.ID != ruby.ID || !back.Active {
-		t.Fatalf("back to ruby: %+v %v, want run %d again", back, err, ruby.ID)
-	}
-
-	// Emerald changes its run's side.
-	ago()
-	strength[runs.Aqua] = 70
-	em2, err := s.Switch(ctx, a.ID, carts.GameEmerald, runs.Aqua)
-	if err != nil || em2.ID != em.ID || em2.Side != runs.Aqua {
-		t.Fatalf("emerald as aqua: %+v %v", em2, err)
-	}
-}
-
 func TestOnSide(t *testing.T) {
 	ctx := context.Background()
-	s, ps, _ := newService(t, "ruby", "sapphire", "emerald")
-	strength := fixed(s, 100, 100)
+	s, ps, db := newService(t, "ruby", "sapphire", "emerald")
+	fixed(s, 100, 100)
 	a, _ := ps.Ensure(ctx, "a@x.io", "a")
 	b, _ := ps.Ensure(ctx, "b@x.io", "b")
 	c, _ := ps.Ensure(ctx, "c@x.io", "c")
@@ -211,15 +146,102 @@ func TestOnSide(t *testing.T) {
 	if got, err := s.OnSide(ctx, runs.Magma); err != nil || len(got) != 2 || got[0] != a.ID || got[1] != c.ID {
 		t.Fatalf("magma = %v %v", got, err)
 	}
-	// Only the active run counts: a switches to Sapphire (Aqua is weaker) and fights for Aqua now.
-	strength[runs.Aqua] = 90
-	if _, err := s.Switch(ctx, a.ID, carts.GameSapphire, ""); err != nil {
+	// Only the active run counts: an archived Sapphire run of a's is not Aqua's.
+	if _, err := db.Exec(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side, active)
+		SELECT $1, id, 'sapphire', 'aqua', false FROM cartridges WHERE game = 'sapphire'`, a.ID); err != nil {
 		t.Fatal(err)
 	}
-	if got, _ := s.OnSide(ctx, runs.Magma); len(got) != 1 || got[0] != c.ID {
-		t.Fatalf("magma after the switch = %v", got)
-	}
-	if got, _ := s.OnSide(ctx, runs.Aqua); len(got) != 2 || got[0] != a.ID || got[1] != b.ID {
+	if got, _ := s.OnSide(ctx, runs.Aqua); len(got) != 1 || got[0] != b.ID {
 		t.Fatalf("aqua = %v", got)
 	}
+	if old, err := s.Archived(ctx); err != nil || len(old) != 1 || old[0].PibID != a.ID || old[0].Active {
+		t.Fatalf("archived = %+v %v", old, err)
+	}
+}
+
+// TestOneRunPerPib runs migration 0010 again over Pibs with several runs: each keeps the run with
+// the most progress, the rest are inactive and keep their rows, turf_pibs follows.
+func TestOneRunPerPib(t *testing.T) {
+	ctx := context.Background()
+	s, ps, db := newService(t, "ruby", "sapphire", "emerald")
+	cart := map[string]int64{}
+	for _, g := range []string{"ruby", "sapphire", "emerald"} {
+		var id int64
+		if err := db.QueryRow(ctx, "SELECT id FROM cartridges WHERE game = $1", g).Scan(&id); err != nil {
+			t.Fatal(err)
+		}
+		cart[g] = id
+	}
+	run := func(pib int64, game, side string, active bool, badges, dex, secs int) int64 {
+		var id int64
+		if err := db.QueryRow(ctx, "INSERT INTO runs (pib_id, cartridge_id, game, side, active) VALUES ($1, $2, $3, $4, $5) RETURNING id",
+			pib, cart[game], game, side, active).Scan(&id); err != nil {
+			t.Fatal(err)
+		}
+		if badges+dex+secs > 0 {
+			if _, err := db.Exec(ctx, `INSERT INTO progress (run_id, trainer, badges, dex_seen, dex_owned, map_group, map_num, play_seconds, party)
+				VALUES ($1, 'X', $2, $3, $3, 0, 0, $4, '[]')`, id, badges, dex, secs); err != nil {
+				t.Fatal(err)
+			}
+		}
+		return id
+	}
+	a, _ := ps.Ensure(ctx, "a@x.io", "a")
+	b, _ := ps.Ensure(ctx, "b@x.io", "b")
+	c, _ := ps.Ensure(ctx, "c@x.io", "c")
+	// a: active Emerald with 1 badge; an old Ruby with 3 badges wins.
+	aE := run(a.ID, "emerald", "aqua", true, 1, 50, 9000)
+	aR := run(a.ID, "ruby", "magma", false, 3, 10, 100)
+	aS := run(a.ID, "sapphire", "aqua", false, 0, 0, 0)
+	// b: badges tie, Pokédex decides.
+	bR := run(b.ID, "ruby", "magma", true, 2, 5, 100)
+	bS := run(b.ID, "sapphire", "aqua", false, 2, 9, 50)
+	// c: no progress anywhere: the active run stays.
+	cE := run(c.ID, "emerald", "magma", true, 0, 0, 0)
+	cS := run(c.ID, "sapphire", "aqua", false, 0, 0, 0)
+	if _, err := db.Exec(ctx, "INSERT INTO turf_pibs (pib_id, run_id, side, game, badges, top_level) VALUES ($1, $2, 'aqua', 'emerald', 1, 20)", a.ID, aE); err != nil {
+		t.Fatal(err)
+	}
+	if _, err := db.Exec(ctx, `INSERT INTO turf_points (pib_id, run_id, side, zone, source, base, multiplier, points)
+		VALUES ($1, $2, 'aqua', 'route-101', 'test', 1, 1, 1)`, a.ID, aE); err != nil {
+		t.Fatal(err)
+	}
+	sql, err := fs.ReadFile(migrations.FS, "0010_runs_one_per_pib.sql")
+	if err != nil {
+		t.Fatal(err)
+	}
+	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, string(sql)); return err }); err != nil {
+		t.Fatal(err)
+	}
+	for pib, want := range map[int64]int64{a.ID: aR, b.ID: bS, c.ID: cE} {
+		if r, err := s.Current(ctx, pib); err != nil || r.ID != want {
+			t.Errorf("pib %d keeps run %d, want %d (%v)", pib, r.ID, want, err)
+		}
+	}
+	old, err := s.Archived(ctx)
+	if err != nil {
+		t.Fatal(err)
+	}
+	var ids []int64
+	for _, r := range old {
+		ids = append(ids, r.ID)
+	}
+	if !slices.Equal(ids, []int64{aE, aS, bR, cS}) {
+		t.Fatalf("archived %v, want %v", ids, []int64{aE, aS, bR, cS})
+	}
+	var tp struct {
+		run        int64
+		side, game string
+	}
+	if err := db.QueryRow(ctx, "SELECT run_id, side, game FROM turf_pibs WHERE pib_id = $1", a.ID).Scan(&tp.run, &tp.side, &tp.game); err != nil ||
+		tp.run != aR || tp.side != "magma" || tp.game != "ruby" {
+		t.Fatalf("turf_pibs = %+v %v", tp, err)
+	}
+	var n int
+	if err := db.QueryRow(ctx, "SELECT count(*) FROM turf_points WHERE run_id = $1", aE).Scan(&n); err != nil || n != 1 {
+		t.Fatalf("the archived run's turf points: %d %v", n, err)
+	}
+	if _, err := s.Start(ctx, a.ID, runs.Aqua, carts.GameEmerald); !errors.Is(err, runs.ErrHasRun) {
+		t.Fatalf("a second run: %v", err)
+	}
 }
````

Modify `backend/internal/runs/http_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/runs/http_test.go b/backend/internal/runs/http_test.go
index 80d4dcb..a8c2f62 100644
--- a/backend/internal/runs/http_test.go
+++ b/backend/internal/runs/http_test.go
@@ -58,22 +58,4 @@ func TestHandlers(t *testing.T) {
 	if w := do(h.Sides, ""); !strings.Contains(w.Body.String(), `"magma":{"strength":100,"open":true}`) {
 		t.Fatalf("sides = %s", w.Body)
 	}
-	var switched []int64
-	h.OnSwitch = func(pib int64) { switched = append(switched, pib) }
-	if w := do(h.Switch, `{"game":"emerald","side":"magma"}`); w.Code != http.StatusConflict {
-		t.Fatalf("same run = %d %s", w.Code, w.Body)
-	}
-	if w := do(h.Switch, `{"game":"sapphire"}`); w.Code != http.StatusConflict ||
-		!strings.Contains(w.Body.String(), "weaker") {
-		t.Fatalf("to an equal side = %d %s", w.Code, w.Body)
-	}
-	s.Strength = func(context.Context) (map[runs.Side]float64, error) {
-		return map[runs.Side]float64{runs.Magma: 100, runs.Aqua: 90}, nil
-	}
-	if w := do(h.Switch, `{"game":"sapphire"}`); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"side":"aqua"`) {
-		t.Fatalf("switch = %d %s", w.Code, w.Body)
-	}
-	if len(switched) != 1 || switched[0] != p.ID {
-		t.Fatalf("OnSwitch calls = %v", switched)
-	}
 }
````

Modify `backend/internal/pibs/pibs_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/pibs/pibs_test.go b/backend/internal/pibs/pibs_test.go
index 519059f..d6cd216 100644
--- a/backend/internal/pibs/pibs_test.go
+++ b/backend/internal/pibs/pibs_test.go
@@ -8,8 +8,6 @@ import (
 	"testing"
 	"time"
 
-	"github.com/jackc/pgx/v5"
-
 	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
 	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
 )
@@ -88,21 +86,6 @@ func TestImportV2(t *testing.T) {
 	}
 }
 
-func TestMarkDefected(t *testing.T) {
-	ctx := context.Background()
-	db := testkit.Postgres(t)
-	s := pibs.New(db)
-	a, _ := s.Ensure(ctx, "a@x.io", "a")
-	if a.DefectedAt != nil {
-		t.Fatal("new Pib is a defector")
-	}
-	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return pibs.MarkDefected(ctx, tx, a.ID) }); err != nil {
-		t.Fatal(err)
-	}
-	if p, _ := s.ByID(ctx, a.ID); p.DefectedAt == nil {
-		t.Fatal("not marked")
-	}
-}
 func TestHandles(t *testing.T) {
 	ctx := context.Background()
 	s := pibs.New(testkit.Postgres(t))
````

Create `backend/internal/app/archive_test.go`:

````go
package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

func TestArchive(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(rel), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("saves/7/3.sav")                                  // archived run 3 of Pib 7
	write("states/7/3/100.state")                           //
	write("states/7/3/200.state")                           //
	write("saves/7/9.sav")                                  // the kept run
	write("states/7/9/300.state")                           //
	write("archive/states/7/3/50.state")                    // moved at an earlier start
	old := []runs.Run{{ID: 3, PibID: 7}, {ID: 4, PibID: 7}} // run 4 has no files
	for range 2 {                                           // again: nothing left to move, no error
		if err := archive(dir, old); err != nil {
			t.Fatal(err)
		}
	}
	for at, was := range map[string]string{ // where each file is now: what it was written as
		"archive/saves/7/3.sav": "saves/7/3.sav", "archive/states/7/3/100.state": "states/7/3/100.state",
		"archive/states/7/3/200.state": "states/7/3/200.state", "archive/states/7/3/50.state": "archive/states/7/3/50.state",
		"saves/7/9.sav": "saves/7/9.sav", "states/7/9/300.state": "states/7/9/300.state",
	} {
		if b, err := os.ReadFile(filepath.Join(dir, at)); err != nil || string(b) != was {
			t.Errorf("%s: %q %v", at, b, err)
		}
	}
	for _, rel := range []string{"saves/7/3.sav", "states/7/3"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); !os.IsNotExist(err) {
			t.Errorf("%s still there: %v", rel, err)
		}
	}
}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 ./internal/runs ./internal/pibs ./internal/app`

Expected: FAIL, build failed: `s.Archived undefined`, `undefined: archive`.

- [ ] **Step 3: Implement**

Create `backend/migrations/0010_runs_one_per_pib.sql`:

````sql
-- One run per Pib (Trainer Score, 4a): no more switching. A Pib with several runs keeps the one with
-- the most progress: badges, then Pokédex caught, then play time, then the active one, then the
-- newest. The others become inactive rows, the archive: their game_events, progress and
-- turf_points keep pointing at them (history; turf points stay with the side that earned them).
-- turf_pibs follows the kept run (badges and top level: the next report). runs_one_active keeps
-- one active run per Pib and runs.Start makes no second run. The brain moves the archived runs'
-- saves and states to <data>/archive/ (app/archive.go). Re-runnable: runs_test.go runs it again.
ALTER TABLE runs DROP CONSTRAINT IF EXISTS runs_pib_game_key;

CREATE TEMP TABLE kept ON COMMIT DROP AS
    SELECT DISTINCT ON (r.pib_id) r.id, r.pib_id, r.side, r.game
    FROM runs r LEFT JOIN progress p ON p.run_id = r.id
    ORDER BY r.pib_id, coalesce(p.badges, 0) DESC, coalesce(p.dex_owned, 0) DESC,
        coalesce(p.play_seconds, 0) DESC, r.active DESC, r.started_at DESC, r.id DESC;

-- Two statements: runs_one_active is checked row by row.
UPDATE runs SET active = false WHERE active AND id NOT IN (SELECT id FROM kept);
UPDATE runs SET active = true WHERE NOT active AND id IN (SELECT id FROM kept);
UPDATE turf_pibs t SET run_id = k.id, side = k.side, game = k.game, updated_at = now()
    FROM kept k WHERE t.pib_id = k.pib_id AND t.run_id <> k.id;
````

Modify `backend/internal/runs/runs.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/runs/runs.go b/backend/internal/runs/runs.go
index 7472fc0..c6e4c45 100644
--- a/backend/internal/runs/runs.go
+++ b/backend/internal/runs/runs.go
@@ -1,6 +1,7 @@
-// Package runs owns each Pib's runs: one per game they have played. The active one is the cartridge
-// their console boots and the side they fight for; the cartridge decides the side (Ruby is Magma,
-// Sapphire is Aqua, Emerald chooses).
+// Package runs owns each Pib's run: one per Pib, its game picked once when joining. The run is the
+// cartridge their console boots and the side they fight for; the cartridge decides the side (Ruby is
+// Magma, Sapphire is Aqua, Emerald chooses). Runs from before one run per Pib (migration 0010) are
+// inactive rows: the archive.
 package runs
 
 import (
@@ -51,14 +52,8 @@ var (
 	ErrSideClosed  = errors.New("side is full for now")
 	ErrNoCartridge = errors.New("no cartridge for that game yet")
 	ErrBadChoice   = errors.New("Ruby fights for Magma, Sapphire for Aqua; Emerald picks magma or aqua")
-	ErrSameRun     = errors.New("that is the game you are playing")
-	ErrTooSoon     = errors.New("you switched sides less than 4 weeks ago")
-	ErrNotWeaker   = errors.New("you can only switch to the weaker side")
 )
 
-// SwitchEvery is how long a Pib waits between side switches.
-const SwitchEvery = 28 * 24 * time.Hour
-
 // Closed says whether a side of strength mine, against theirs, takes no new Pibs: it is 15% or more
 // stronger. Strengths are at least 1 (see Service.Strength).
 func Closed(mine, theirs float64) bool { return mine >= theirs*1.15 }
@@ -184,58 +179,11 @@ func (s *Service) Start(ctx context.Context, pibID int64, side Side, game carts.
 	return r, err
 }
 
-// Switch makes the Pib's run of game active, with the side SideOf gives, starting it on the newest
-// cartridge if they have none. Changing side is allowed once every SwitchEvery, only to the weaker
-// side, and marks the Pib a defector; another game on the same side is free. The run left keeps its
-// save and states; points it earned stay with its side.
-func (s *Service) Switch(ctx context.Context, pibID int64, game carts.Game, side Side) (Run, error) {
-	if side = SideOf(game, side); side == "" {
-		return Run{}, ErrBadChoice
-	}
-	cur, err := s.Current(ctx, pibID)
+// Archived is every inactive run: the runs Pibs left when one run per Pib came (migration 0010).
+func (s *Service) Archived(ctx context.Context) ([]Run, error) {
+	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM runs WHERE NOT active ORDER BY id")
 	if err != nil {
-		return Run{}, err
+		return nil, err
 	}
-	if cur.Game == game && cur.Side == side {
-		return Run{}, ErrSameRun
-	}
-	defect := side != cur.Side
-	if defect {
-		p, err := s.pibs.ByID(ctx, pibID)
-		if err != nil {
-			return Run{}, err
-		}
-		if p.DefectedAt != nil && time.Since(*p.DefectedAt) < SwitchEvery {
-			return Run{}, ErrTooSoon
-		}
-		st, err := s.strength(ctx)
-		if err != nil {
-			return Run{}, err
-		}
-		if st[side] >= st[cur.Side] {
-			return Run{}, ErrNotWeaker
-		}
-	}
-	c, err := s.cartFor(ctx, game) // used only when the Pib has no run of game yet
-	if err != nil {
-		return Run{}, err
-	}
-	var r Run
-	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
-		if _, err := tx.Exec(ctx, "UPDATE runs SET active = false WHERE pib_id = $1 AND active", pibID); err != nil {
-			return err
-		}
-		var err error
-		r, err = scan(tx.QueryRow(ctx, `INSERT INTO runs (pib_id, cartridge_id, game, side) VALUES ($1, $2, $3, $4)
-			ON CONFLICT (pib_id, game) DO UPDATE SET active = true, side = EXCLUDED.side
-			RETURNING `+cols, pibID, c.ID, game, side))
-		if err != nil || !defect {
-			return err
-		}
-		return pibs.MarkDefected(ctx, tx, pibID)
-	})
-	if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
-		return Run{}, ErrSameRun // a concurrent double-click got there first
-	}
-	return r, err
+	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Run, error) { return scan(row) })
 }
````

Modify `backend/internal/runs/http.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/runs/http.go b/backend/internal/runs/http.go
index e1ce8c2..a9c8fc9 100644
--- a/backend/internal/runs/http.go
+++ b/backend/internal/runs/http.go
@@ -15,8 +15,6 @@ import (
 type Handlers struct {
 	S     *Service
 	PibOf func(context.Context) int64
-	// OnSwitch, if set, is told the Pib whose active run changed (app ends their console).
-	OnSwitch func(pib int64)
 }
 
 func (h Handlers) Current(w http.ResponseWriter, r *http.Request) {
@@ -59,35 +57,13 @@ func (h Handlers) Start(w http.ResponseWriter, r *http.Request) {
 	web.JSON(w, http.StatusCreated, run)
 }
 
-// Switch takes {"game": "sapphire", "side": ""}: side is needed only for Emerald.
-func (h Handlers) Switch(w http.ResponseWriter, r *http.Request) {
-	var in struct {
-		Side Side       `json:"side"`
-		Game carts.Game `json:"game"`
-	}
-	if err := web.Decode(r, &in); err != nil {
-		web.Error(w, http.StatusBadRequest, ErrBadChoice.Error())
-		return
-	}
-	pib := h.PibOf(r.Context())
-	run, err := h.S.Switch(r.Context(), pib, in.Game, in.Side)
-	if err != nil {
-		fail(w, err)
-		return
-	}
-	if h.OnSwitch != nil {
-		h.OnSwitch(pib)
-	}
-	web.JSON(w, http.StatusOK, run)
-}
-
 func fail(w http.ResponseWriter, err error) {
 	switch {
 	case errors.Is(err, ErrNoRun):
 		web.Error(w, http.StatusNotFound, err.Error())
 	case errors.Is(err, ErrBadChoice):
 		web.Error(w, http.StatusBadRequest, err.Error())
-	case errors.Is(err, ErrHasRun), errors.Is(err, ErrSameRun), errors.Is(err, ErrTooSoon), errors.Is(err, ErrNotWeaker):
+	case errors.Is(err, ErrHasRun):
 		web.Error(w, http.StatusConflict, err.Error())
 	case errors.Is(err, ErrNoCartridge):
 		web.Error(w, http.StatusUnprocessableEntity, err.Error())
````

Modify `backend/internal/pibs/pibs.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/pibs/pibs.go b/backend/internal/pibs/pibs.go
index 96dae99..bbc2b44 100644
--- a/backend/internal/pibs/pibs.go
+++ b/backend/internal/pibs/pibs.go
@@ -209,13 +209,6 @@ func (s *Service) Mailable(ctx context.Context) (map[int64]string, error) {
 	return out, err
 }
 
-// MarkDefected stamps the Pib as having switched sides now, inside the caller's transaction
-// (runs.Switch), so the switch and the stamp land together.
-func MarkDefected(ctx context.Context, tx pgx.Tx, id int64) error {
-	_, err := tx.Exec(ctx, "UPDATE pibs SET defected_at = now() WHERE id = $1", id)
-	return err
-}
-
 // V2Scores gives each Pib's PPPPv2 Trainer Score, for those who had one.
 func (s *Service) V2Scores(ctx context.Context) (map[int64]int, error) {
 	rows, err := s.db.Query(ctx, "SELECT id, v2_trainer_score FROM pibs WHERE v2_trainer_score IS NOT NULL")
````

Create `backend/internal/app/archive.go`:

````go
package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// archive moves every inactive run's save and states (the worker's saves/<pib>/<run>.sav and
// states/<pib>/<run>/) under dataDir/archive/, at the same paths: one run per Pib keeps one run's
// files in play and deletes nothing. The brain runs it at every start; a move that finds nothing
// does nothing. ponytail: a worker parking an old console during the rollout may write one last
// state after this; the next start moves it.
func archive(dataDir string, old []runs.Run) error {
	for _, r := range old {
		pib, run := strconv.FormatInt(r.PibID, 10), strconv.FormatInt(r.ID, 10)
		files := []string{filepath.Join("saves", pib, run+".sav")}
		states, _ := filepath.Glob(filepath.Join(dataDir, "states", pib, run, "*"))
		for _, p := range states {
			rel, err := filepath.Rel(dataDir, p)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		for _, rel := range files {
			from, to := filepath.Join(dataDir, rel), filepath.Join(dataDir, "archive", rel)
			if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return err
			}
			if err := os.Rename(from, to); err != nil {
				return err
			}
		}
		_ = os.Remove(filepath.Join(dataDir, "states", pib, run)) // empty now, or never there
	}
	return nil
}
````

Modify `backend/internal/app/brain.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/app/brain.go b/backend/internal/app/brain.go
index 58dfb1f..1b742be 100644
--- a/backend/internal/app/brain.go
+++ b/backend/internal/app/brain.go
@@ -56,6 +56,11 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 		return err
 	}
 	runsSvc := runs.New(db, cartsSvc, pibsSvc)
+	if old, err := runsSvc.Archived(ctx); err != nil { // one run per Pib: the others' files to <data>/archive
+		return fmt.Errorf("archived runs: %w", err)
+	} else if err := archive(cfg.DataDir, old); err != nil {
+		slog.Error("archived runs' files not moved", "err", err) // the next start tries again
+	}
 	if err := turf.SetTick(cfg.TurfTick, cfg.TurfTZ); err != nil {
 		return err
 	}
@@ -133,11 +138,7 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 		signIn: auth.Handlers{Auth: a, Pibs: pibsSvc, Google: google, DevLogin: cfg.DevLogin},
 		pibs:   pibs.AdminHandlers{S: pibsSvc},
 		carts:  carts.Handlers{S: cartsSvc},
-		runs: runs.Handlers{S: runsSvc, PibOf: pibOf, OnSwitch: func(pib int64) {
-			if err := consoles.End(pib); err != nil { // if it fails, the next Play ends the old run's console itself
-				slog.Warn("console not ended after a switch", "pib", pib, "err", err)
-			}
-		}},
+		runs:   runs.Handlers{S: runsSvc, PibOf: pibOf},
 		feed: feed.Handlers{S: feedSvc, RunOf: func(ctx context.Context) (int64, bool) {
 			r, err := runsSvc.Current(ctx, pibOf(ctx))
 			return r.ID, err == nil
````

Modify `backend/internal/app/routes.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/app/routes.go b/backend/internal/app/routes.go
index 80a4273..e9b02e0 100644
--- a/backend/internal/app/routes.go
+++ b/backend/internal/app/routes.go
@@ -73,8 +73,7 @@ func routes(h handlers) *http.ServeMux {
 	signedIn("GET /api/v1/sides", h.runs.Sides)
 	signedIn("GET /api/v1/games", h.carts.Games)
 	signedIn("GET /api/v1/run", h.runs.Current)
-	signedIn("POST /api/v1/run", h.runs.Start)         // {"side": "magma", "game": "emerald"}
-	signedIn("POST /api/v1/run/switch", h.runs.Switch) // {"game": "sapphire", "side": ""}: side only for Emerald
+	signedIn("POST /api/v1/run", h.runs.Start) // {"side": "magma", "game": "emerald"}: once, when joining
 	signedIn("GET /api/v1/progress", h.feed.Mine)
 
 	// Turf war
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go vet ./... && go test -count=1 ./internal/runs ./internal/pibs ./internal/app`

Expected: every package `ok`. `TestOneRunPerPib` shows the collapse: a keeps aR, b bS, c cE; archived [aE aS bR cS].

- [ ] **Step 5: Commit**

```bash
git add backend/migrations/0010_runs_one_per_pib.sql backend/internal/runs backend/internal/pibs backend/internal/app
git commit -m "runs: one run per Pib"
```

---

### Task 3: turf, strength from the Trainer Score and the zones held; turf totals

**Files:**
- Modify: `backend/internal/turf/strength.go`, `backend/internal/turf/turf.go`
- Test: `backend/internal/turf/turf_test.go`

**Interfaces:**
- Consumes: `pibs.Service.V2Scores`, turf's own `zonesNow(ctx, false)` and `view` (the last tick's holders), `gen3.Zones`.
- Produces:
  - `turf.Service.Scores func(ctx context.Context) (map[int64]int, error)` (a field: each Pib's Trainer Score; nil: v2 only). Task 10 sets it to `score.Service.Totals`.
  - `func (s *turf.Service) Totals(ctx context.Context) (map[int64]float64, error)` (each Pib's turf points, all time, blackouts left out). Task 10 hands it to `score.Service.TurfOf`.

- [ ] **Step 1: Write the failing test**

Modify `backend/internal/turf/turf_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/turf/turf_test.go b/backend/internal/turf/turf_test.go
index 465cef0..293a802 100644
--- a/backend/internal/turf/turf_test.go
+++ b/backend/internal/turf/turf_test.go
@@ -223,11 +223,12 @@ func TestStrength(t *testing.T) {
 			t.Fatal(err)
 		}
 	}
-	// Reports: Cami 8 badges, top level 60; Tuvi no badges, level 5.
-	if _, err := s.Earn(ctx, rm, gen3.Snapshot{Badges: 0xFF, TopLevel: 60}, nil, false); err != nil {
+	// Cami's Trainer Score 300 beats her v2 100; Tuvi has v2 50 only. No tick yet: no zones held.
+	s.Scores = func(context.Context) (map[int64]int, error) { return map[int64]int{pm: 300}, nil }
+	if _, err := s.Earn(ctx, rm, gen3.Snapshot{}, nil, false); err != nil {
 		t.Fatal(err)
 	}
-	if _, err := s.Earn(ctx, ra, gen3.Snapshot{TopLevel: 5}, nil, false); err != nil {
+	if _, err := s.Earn(ctx, ra, gen3.Snapshot{}, nil, false); err != nil {
 		t.Fatal(err)
 	}
 	// Cami played 3 of the last 7 days, Tuvi 2: Tuvi is not active.
@@ -238,12 +239,12 @@ func TestStrength(t *testing.T) {
 		add(t, db, pa, ra, runs.Aqua, "route-101", 1, now.AddDate(0, 0, -d))
 	}
 	st, err := s.Strength(ctx)
-	if err != nil || st[runs.Magma] != 190 || st[runs.Aqua] != 1 { // 8×10 + 60 + 50 × 100/100; Aqua floored at 1
+	if err != nil || st[runs.Magma] != 150 || st[runs.Aqua] != 1 { // 300 × 0.5; Aqua floored at 1
 		t.Fatalf("strength = %v %v", st, err)
 	}
-	// A third day makes Tuvi active: 0 + 5 + 50 × 50/100.
+	// A third day makes Tuvi active: 50 × 0.5.
 	add(t, db, pa, ra, runs.Aqua, "route-101", 1, now.Add(-time.Hour))
-	if st, err = s.Strength(ctx); err != nil || st[runs.Aqua] != 30 {
+	if st, err = s.Strength(ctx); err != nil || st[runs.Aqua] != 25 {
 		t.Fatalf("strength = %v %v", st, err)
 	}
 	if err := s.Refresh(ctx); err != nil {
@@ -252,7 +253,25 @@ func TestStrength(t *testing.T) {
 	if h := s.Handicaps(); h[runs.Magma] != 0.8 || h[runs.Aqua] != 1.25 {
 		t.Fatalf("handicaps = %v", h)
 	}
+	// Magma holds 25 of the 50 zones at the last tick: Cami's strength × (0.5 + 0.5).
+	if _, err := db.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1)", now.Add(-2*time.Hour)); err != nil {
+		t.Fatal(err)
+	}
+	for _, z := range gen3.Zones[:25] {
+		if _, err := db.Exec(ctx, "INSERT INTO zone_days (tick, zone, magma, aqua, holder) VALUES ($1, $2, 10, 0, 'magma')",
+			now.Add(-2*time.Hour), z.ID); err != nil {
+			t.Fatal(err)
+		}
+	}
+	if st, err = s.Strength(ctx); err != nil || st[runs.Magma] != 300 || st[runs.Aqua] != 25 {
+		t.Fatalf("strength with turf = %v %v", st, err)
+	}
+	tot, err := s.Totals(ctx)
+	if err != nil || tot[pm] != 3 || tot[pa] != 3 {
+		t.Fatalf("totals = %v %v", tot, err)
+	}
 }
+
 func TestTick(t *testing.T) {
 	ctx := context.Background()
 	s, db := setup(t)
@@ -364,7 +383,7 @@ func TestHandlers(t *testing.T) {
 			`"days":[{"tick":"2026-12-08T00:00:00Z","share":1,"holder":"magma"}]`, `"source":"test"`}},
 		{"no zone", h.Zone, "nowhere", 404, []string{`"error"`}},
 		{"team", h.Team, "", 200, []string{`"side":"magma"`,
-			fmt.Sprintf(`"roster":[{"pib":%d,"name":"cami","game":"emerald","strength":5,"active":false,"defector":false}]`, pib),
+			fmt.Sprintf(`"roster":[{"pib":%d,"name":"cami","game":"emerald","strength":0,"active":false,"defector":false}]`, pib),
 			`"closed":{"aqua":false,"magma":false}`, `"needYou":[]`}},
 		{"today", h.Today, "", 200, []string{`{"cap":60,"used":2}`}},
 	} {
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 ./internal/turf -run "TestStrength|TestHandlers"`

Expected: FAIL, build failed: `s.Scores undefined`, `s.Totals undefined`.

- [ ] **Step 3: Implement**

Modify `backend/internal/turf/turf.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/turf/turf.go b/backend/internal/turf/turf.go
index 93d5755..614043e 100644
--- a/backend/internal/turf/turf.go
+++ b/backend/internal/turf/turf.go
@@ -39,6 +39,8 @@ type Service struct {
 	// OnFlip, if set, is called after a tick commits, once for every zone a side held before it and
 	// does not now: to is the other side, or "" for nobody. Missed ticks run (and flip) in order.
 	OnFlip func(ctx context.Context, z gen3.Zone, from, to runs.Side)
+	// Scores gives each Pib's Trainer Score (score.Totals) for their strength. Nil: v2's only.
+	Scores func(ctx context.Context) (map[int64]int, error)
 
 	mu       sync.Mutex
 	handicap map[runs.Side]float64
````

Modify `backend/internal/turf/strength.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/turf/strength.go b/backend/internal/turf/strength.go
index 117602d..5ce4795 100644
--- a/backend/internal/turf/strength.go
+++ b/backend/internal/turf/strength.go
@@ -20,19 +20,34 @@ type member struct {
 	Active   bool
 }
 
-// members is every Pib who has reported, with their strength (badges × 10 + top party level +
-// 50 × v2 Trainer Score ÷ the best one) and whether they are active: they earned points on 3 or
-// more of the last 7 days (in the tick's zone).
+// members is every Pib who has reported, with their strength (their Trainer Score, or their v2 one
+// if higher, × (0.5 + the share of Hoenn's zones their side held at the last tick)) and whether
+// they are active: they earned points on 3 or more of the last 7 days (in the tick's zone).
 func (s *Service) members(ctx context.Context) ([]member, error) {
-	v2, err := s.pibs.V2Scores(ctx)
+	score, err := s.pibs.V2Scores(ctx)
 	if err != nil {
 		return nil, err
 	}
-	best := 0
-	for _, v := range v2 {
-		best = max(best, v)
+	if s.Scores != nil {
+		v3, err := s.Scores(ctx)
+		if err != nil {
+			return nil, err
+		}
+		for pib, v := range v3 {
+			score[pib] = max(score[pib], v)
+		}
 	}
-	rows, err := s.db.Query(ctx, `SELECT p.pib_id, p.side, p.game, p.badges, p.top_level,
+	z, err := s.zonesNow(ctx, false)
+	if err != nil {
+		return nil, err
+	}
+	held := map[runs.Side]float64{}
+	for _, zone := range gen3.Zones {
+		if h := view(zone, z[zone.ID]).Holder; h != nil {
+			held[runs.Side(*h)]++
+		}
+	}
+	rows, err := s.db.Query(ctx, `SELECT p.pib_id, p.side, p.game,
 			(SELECT count(DISTINCT (t.at AT TIME ZONE $2)::date) FROM turf_points t
 			 WHERE t.pib_id = p.pib_id AND t.at > $1) >= 3
 		FROM turf_pibs p ORDER BY p.pib_id`, s.Now().Add(-7*24*time.Hour), Zone())
@@ -41,16 +56,26 @@ func (s *Service) members(ctx context.Context) ([]member, error) {
 	}
 	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (member, error) {
 		var m member
-		var badges, top int
-		err := row.Scan(&m.Pib, &m.Side, &m.Game, &badges, &top, &m.Active)
-		m.Strength = float64(badges*10 + top)
-		if best > 0 {
-			m.Strength += 50 * float64(v2[m.Pib]) / float64(best)
-		}
+		err := row.Scan(&m.Pib, &m.Side, &m.Game, &m.Active)
+		m.Strength = float64(score[m.Pib]) * (0.5 + held[m.Side]/float64(len(gen3.Zones)))
 		return m, err
 	})
 }
 
+// Totals is each Pib's turf points, all time: what they inked for their side (a blackout inks for
+// the other side, so it is not theirs).
+func (s *Service) Totals(ctx context.Context) (map[int64]float64, error) {
+	rows, err := s.db.Query(ctx, "SELECT pib_id, sum(points) FROM turf_points WHERE source <> 'blackout' GROUP BY pib_id")
+	if err != nil {
+		return nil, fmt.Errorf("turf totals: %w", err)
+	}
+	out := map[int64]float64{}
+	var pib int64
+	var pts float64
+	_, err = pgx.ForEachRow(rows, []any{&pib, &pts}, func() error { out[pib] = pts; return nil })
+	return out, err
+}
+
 // sum is each side's strength: its active Pibs' strength added up, at least 1 (so an empty side
 // is not "15% stronger" than another empty one, and the handicap never divides by 0).
 func sum(ms []member) map[runs.Side]float64 {
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go test -count=1 ./internal/turf`

Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/turf
git commit -m "turf: strength from the Trainer Score and turf held"
```

---

### Task 4: frontend, the API, the score maths, one run and the title bubble

**Files:**
- Create: `frontend/src/lib/score.ts`
- Modify: `frontend/src/lib/api.ts`, `frontend/src/lib/sides.ts`, `frontend/src/lib/alerts.ts`, `frontend/src/lib/live.svelte.ts`, `frontend/src/lib/AlertBubbles.svelte`, `frontend/src/lib/icons.ts`, `frontend/src/routes/start/+page.svelte`
- Test: `frontend/src/lib/score.test.ts`, `frontend/src/lib/sides.test.ts`

**Interfaces:**
- Consumes: `ago` (`alerts.ts`), the live socket's `hello.me.pib`, the brain's `GET /api/v1/scoreboard`, `GET /api/v1/trainers/{pib}` and `{"t":"title","title","grade"}` (Tasks 9 and 10).
- Produces:
  - `api.ts`: types `Tier`, `ScoreSort`, `ScoreRow`, `Parts`, `TrainerCard`; `scoreboard(side?: Side | '', sort?: ScoreSort)`, `trainer(pib: number)`; `switchRun` removed
  - `score.ts`: `tierColour`, `sorts`, `bars(p: Parts)`, `whereLine(w, now)`, `sourceLabel(source)`, `badgeList(flags)`
  - `alerts.ts`: `type Bubble = { id; kind: Alert['kind'] | 'title'; text; href }`, `stack` generic
  - `sides.ts`: `gameOpen(game, sides)` (the `current` parameter and `sideAllowed` gone)
  - `icons.scores` (a cup)

The brain still serves `POST /api/v1/run/switch` until Task 2 lands; nothing calls it after this task.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/score.test.ts`:

````ts
// node --test (npm test): the scoreboard's and trainer card's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { badgeList, bars, sourceLabel, tierColour, whereLine } from './score.ts';

test('bars: each part as its share of 1000, clamped to its maximum', () => {
	const b = bars({ story: 200, pokedex: 100, team: 0, keyItems: 50, side: 999, rarities: 25 });
	assert.deepEqual(
		b.map((x) => [x.key, x.width]),
		[['story', 20], ['pokedex', 10], ['team', 0], ['keyItems', 5], ['side', 10], ['rarities', 2.5]]
	);
	assert.equal(b.reduce((n, x) => n + x.max, 0), 1000);
});

test('whereLine: playing, just now, or how long ago', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(whereLine({ zone: 'Route 110', online: true, at: '2026-12-08T10:00:00Z' }, now), 'Route 110 · playing');
	assert.equal(whereLine({ zone: 'Route 110', online: false, at: '2026-12-08T10:00:00Z' }, now), 'Route 110 · 2h ago');
	assert.equal(whereLine({ online: false, at: '2026-12-08T12:00:00Z' }, now), 'Off the map · just now');
});

test('labels, colours and badges', () => {
	assert.equal(sourceLabel('first_badge'), 'First on the server to a badge');
	assert.equal(sourceLabel('club_win'), 'club_win');
	assert.equal(tierColour.A, '#F2C94C');
	assert.deepEqual(badgeList(0b101), [true, false, true, false, false, false, false, false]);
});
````

Modify `frontend/src/lib/sides.test.ts` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/lib/sides.test.ts b/frontend/src/lib/sides.test.ts
index e3dbb95..f1933f1 100644
--- a/frontend/src/lib/sides.test.ts
+++ b/frontend/src/lib/sides.test.ts
@@ -1,7 +1,7 @@
 // node --test (npm test): which side a game fights for, and when the picker greys it out.
 import { test } from 'node:test';
 import assert from 'node:assert/strict';
-import { fullText, gameOpen, sideAllowed, sideOf } from './sides.ts';
+import { fullText, gameOpen, sideOf } from './sides.ts';
 
 test('the cartridge decides the side; Emerald takes the choice', () => {
 	assert.equal(sideOf('ruby'), 'magma');
@@ -19,13 +19,9 @@ test('a game is open when its side is; Emerald when either is', () => {
 	assert.equal(fullText('magma'), 'Magma is full: play Sapphire, or Emerald as Aqua');
 });
 
-test('closed sides: Aqua text, Emerald shut for new Pibs, current side stays allowed', () => {
+test('closed sides: Aqua text, Emerald shut', () => {
 	const closed = { magma: { strength: 1, open: false }, aqua: { strength: 1, open: false } };
 	assert.equal(fullText('aqua'), 'Aqua is full: play Ruby, or Emerald as Magma');
 	assert.equal(gameOpen('emerald', closed), false);
-	assert.equal(gameOpen('ruby', closed, 'magma'), true);
-	assert.equal(gameOpen('emerald', closed, 'magma'), true);
-	assert.equal(gameOpen('sapphire', closed, 'magma'), false);
-	assert.equal(sideAllowed('magma', closed, 'magma'), true);
-	assert.equal(sideAllowed('aqua', closed, 'magma'), false);
+	assert.equal(gameOpen('ruby', closed), false);
 });
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd frontend && node --test src/lib/score.test.ts src/lib/sides.test.ts`

Expected: FAIL: `Cannot find module './score.ts'`.

- [ ] **Step 3: Implement**

Create `frontend/src/lib/score.ts`:

````ts
// The scoreboard's and trainer card's pure logic: tier colours, the Score's parts as a bar, where
// a Pib is, and what each Points source is called.
import type { Parts, ScoreRow, ScoreSort, Tier } from './api.ts';
import { ago } from './alerts.ts';

/** A species tier's colour (the canvas's ProfileDesk; S+, M, S and E added in its scale). */
export const tierColour: Record<Tier, string> = {
	'S+': '#FF7AC6',
	M: '#B48CFF',
	S: '#FF9F43',
	A: '#F2C94C',
	B: '#C9CED8',
	C: '#7FD18B',
	D: '#7FB5E6',
	E: '#A3A6B4',
	F: '#8A8D9C'
};

export const sorts: { key: ScoreSort; label: string }[] = [
	{ key: 'score', label: 'Score' },
	{ key: 'points', label: 'Points' },
	{ key: 'badges', label: 'Badges' },
	{ key: 'dex', label: 'Dex' },
	{ key: 'turf', label: 'Turf' },
	{ key: 'time', label: 'Play time' }
];

const parts: { key: keyof Parts; label: string; max: number }[] = [
	{ key: 'story', label: 'Story', max: 200 },
	{ key: 'pokedex', label: 'Pokédex', max: 400 },
	{ key: 'team', label: 'Team', max: 150 },
	{ key: 'keyItems', label: 'Key items', max: 100 },
	{ key: 'side', label: 'Side', max: 100 },
	{ key: 'rarities', label: 'Rarities', max: 50 }
];

/** The Score's parts in order, each with its share of the 1000 as a width (%) for the bar. */
export const bars = (p: Parts) =>
	parts.map(({ key, label, max }) => ({ key, label, value: p[key], max, width: Math.min(p[key], max) / 10 }));

/** Where a Pib is: "Route 110 · playing", or "Route 110 · 2h ago" while away. */
export function whereLine(w: ScoreRow['where'], now: number): string {
	const at = w.zone || 'Off the map';
	if (w.online) return `${at} · playing`;
	const a = ago(w.at, now);
	return a === 'now' ? `${at} · just now` : `${at} · ${a} ago`;
}

const labels: Record<string, string> = {
	seen: 'Seen a species',
	catch: 'Caught a species',
	first_catch: 'First on the server to catch',
	catch_any: 'Caught',
	badge: 'Badge',
	first_badge: 'First on the server to a badge',
	e4: 'Beat an Elite Four member',
	champion: 'Became Champion',
	first_champion: 'First Champion on the server',
	trainer: 'Beat a trainer',
	level: 'Level milestone',
	evolve: 'Evolved',
	hatch: 'Hatched an egg',
	shiny: 'Shiny',
	ribbon: 'Contest ribbon',
	tower: 'Battle Tower streak',
	frontier: 'Frontier symbol',
	base: 'Set up a secret base',
	plant: 'Planted a berry',
	pick: 'Picked berries'
};

/** What a Points source is called on the card; an unknown one (a later item's) shows as is. */
export const sourceLabel = (source: string) => labels[source] ?? source;

/** The 8 badges as booleans from the bitmask (bit n-1 = badge n). */
export const badgeList = (flags: number) => Array.from({ length: 8 }, (_, i) => (flags & (1 << i)) !== 0);
````

Modify `frontend/src/lib/api.ts` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/lib/api.ts b/frontend/src/lib/api.ts
index ddd3031..e3fa180 100644
--- a/frontend/src/lib/api.ts
+++ b/frontend/src/lib/api.ts
@@ -76,6 +76,34 @@ export type Team = {
 	needYou: { id: string; name: string; share: number }[];
 };
 export type Today = { used: number; cap: number };
+export type Tier = 'S+' | 'M' | 'S' | 'A' | 'B' | 'C' | 'D' | 'E' | 'F';
+export type ScoreSort = 'score' | 'points' | 'badges' | 'dex' | 'turf' | 'time';
+/** A scoreboard row. title has the side ("Magma Ace Trainer"); where.zone is empty off the turf. */
+export type ScoreRow = {
+	rank: number;
+	pib: number;
+	name: string;
+	handle: string;
+	side: Side;
+	title: string;
+	grade: string;
+	score: number;
+	points: number;
+	badges: number;
+	dex: number;
+	turf: number;
+	playSeconds: number;
+	party: { dex: number; level: number; tier: Tier }[];
+	where: { zone?: string; online: boolean; at: string };
+};
+export type Parts = { story: number; pokedex: number; team: number; keyItems: number; side: number; rarities: number };
+export type TrainerCard = ScoreRow & {
+	game: Game;
+	parts: Parts;
+	hallOfFame: boolean;
+	badgeFlags: number;
+	recent: { source: string; ref: number; points: number; at: string }[];
+};
 export type Gender = 'brendan' | 'may';
 /** Another Pib on your map (/ws/live "here"). */
 export type Ghost = { pib: number; handle: string; side: Side; game: Game; gender: Gender; x: number; y: number };
@@ -207,12 +235,14 @@ export const run = () => api<Run | null>('GET', '/api/v1/run', undefined, [401,
 /** The Pib's game as last read, or null before the first read. */
 export const progress = () => api<Progress | null>('GET', '/api/v1/progress', undefined, [401, 404]);
 export const startRun = (side: Side | undefined, game: Game) => api<Run>('POST', '/api/v1/run', { side: side ?? '', game });
-/** Makes the Pib's run of game active (side only for Emerald); 409 explains a refused side change. */
-export const switchRun = (game: Game, side?: Side) => api<Run>('POST', '/api/v1/run/switch', { game, side: side ?? '' });
 
 export const turf = () => api<Turf>('GET', '/api/v1/turf');
 export const zone = (id: string) => api<ZoneDetail>('GET', `/api/v1/turf/zones/${encodeURIComponent(id)}`);
 export const team = () => api<Team>('GET', '/api/v1/team');
+export const scoreboard = (side: Side | '' = '', sort: ScoreSort = 'score') =>
+	api<ScoreRow[]>('GET', `/api/v1/scoreboard?side=${side}&sort=${sort}`);
+/** A Pib's trainer card; 404 before their first report. */
+export const trainer = (pib: number) => api<TrainerCard>('GET', `/api/v1/trainers/${pib}`);
 /** Points the Pib earned since the last daily tick, against the daily cap. */
 export const today = () => api<Today>('GET', '/api/v1/turf/today');
 /** 50 lines of a channel before line id before (0: the newest), newest first; with: the other Pib of a DM. */
````

Modify `frontend/src/lib/sides.ts` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/lib/sides.ts b/frontend/src/lib/sides.ts
index 1bcf79c..99cccce 100644
--- a/frontend/src/lib/sides.ts
+++ b/frontend/src/lib/sides.ts
@@ -4,16 +4,12 @@ import type { Game, Side, SideState } from './api.ts';
 export const sideOf = (game: Game, chosen?: Side): Side | undefined =>
 	game === 'ruby' ? 'magma' : game === 'sapphire' ? 'aqua' : chosen;
 
-/** Whether game can be picked: its side is allowed (Emerald: any side is, or the current one). */
-export const gameOpen = (game: Game, sides: Record<Side, SideState>, current?: Side): boolean => {
+/** Whether game can be picked: its side is open (Emerald: either side is). */
+export const gameOpen = (game: Game, sides: Record<Side, SideState>): boolean => {
 	const s = sideOf(game);
-	return s ? sideAllowed(s, sides, current) : !!current || sides.magma.open || sides.aqua.open;
+	return s ? sides[s].open : sides.magma.open || sides.aqua.open;
 };
 
-/** Joining side s is allowed when it is open, or it is the side the Pib already fights for. */
-export const sideAllowed = (s: Side, sides: Record<Side, SideState>, current?: Side): boolean =>
-	s === current || sides[s].open;
-
 /** What a closed side's game says instead (same text as the brain's 409). */
 export const fullText = (s: Side) =>
 	s === 'magma' ? 'Magma is full: play Sapphire, or Emerald as Aqua' : 'Aqua is full: play Ruby, or Emerald as Magma';
````

Modify `frontend/src/lib/alerts.ts` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/lib/alerts.ts b/frontend/src/lib/alerts.ts
index 0be7f1d..2b468fa 100644
--- a/frontend/src/lib/alerts.ts
+++ b/frontend/src/lib/alerts.ts
@@ -4,11 +4,14 @@ import type { Alert } from './api.ts';
 /** The bell's badge: nothing at 0, the count up to 9, then 9+. */
 export const badge = (n: number) => (n <= 0 ? '' : n > 9 ? '9+' : String(n));
 
-/** The bubble stack with a new alert: newest on top, at most max. */
-export const stack = (bubbles: Alert[], a: Alert, max = 2) => [a, ...bubbles].slice(0, max);
+/** A bubble: an alert (to the bell) or a new title (to the Pib's trainer card). */
+export type Bubble = { id: number; kind: Alert['kind'] | 'title'; text: string; href: string };
+
+/** The bubble stack with a new bubble: newest on top, at most max. */
+export const stack = <T>(bubbles: T[], a: T, max = 2) => [a, ...bubbles].slice(0, max);
 
 /** Whether an alert bubbles on this page: on /play, DMs and mentions are the chat's edge bubbles. */
-export const bubblesOn = (a: Pick<Alert, 'kind'>, path: string) => !(path === '/play' && (a.kind === 'dm' || a.kind === 'mention'));
+export const bubblesOn = (a: Pick<Bubble, 'kind'>, path: string) => !(path === '/play' && (a.kind === 'dm' || a.kind === 'mention'));
 
 /** How long ago at was: now, 5m, 2h, 3d. */
 export function ago(at: string, now: number): string {
````

Modify `frontend/src/lib/live.svelte.ts` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/lib/live.svelte.ts b/frontend/src/lib/live.svelte.ts
index ed55a9b..dd4ab04 100644
--- a/frontend/src/lib/live.svelte.ts
+++ b/frontend/src/lib/live.svelte.ts
@@ -2,7 +2,7 @@
 // (1 s doubling to 30 s), keeps the last hello and here, what lies on your map, the bell's unread
 // count and its bubbles, and hands every chat line and delete to whoever listens (the chat panel, the bubbles).
 import { alerts, liveSocket, type Alert, type Del, type Ground, type Hello, type Here, type Line } from './api.ts';
-import { stack } from './alerts.ts';
+import { stack, type Bubble } from './alerts.ts';
 import { mergeGround } from './ground.ts';
 
 class Live {
@@ -12,7 +12,7 @@ class Live {
 	ground = $state<Ground>({ map: '' });
 	#listeners = new Set<(m: Line | Del) => void>();
 	unread = $state(0);
-	bubbles = $state<Alert[]>([]); // newest on top, two at most, 8 s each
+	bubbles = $state<Bubble[]>([]); // newest on top, two at most, 8 s each
 	#ws: WebSocket | undefined;
 	#on = false;
 	#wait = 1000;
@@ -42,6 +42,11 @@ class Live {
 		this.bubbles = [];
 	}
 
+	#bubble(b: Bubble) {
+		this.bubbles = stack(this.bubbles, b);
+		setTimeout(() => (this.bubbles = this.bubbles.filter((x) => x.id !== b.id)), 8000);
+	}
+
 	#open() {
 		const ws = (this.#ws = liveSocket());
 		ws.onmessage = (e) => {
@@ -62,11 +67,12 @@ class Live {
 			} else if (m?.t === 'ground') this.ground = mergeGround(this.ground, this.here, m);
 			else if (m?.t === 'line' || m?.t === 'del') for (const fn of this.#listeners) fn(m);
 			else if (m?.t === 'alert') {
-				const { t: _, ...a } = m;
+				const a: Alert = m;
 				this.unread++;
-				this.bubbles = stack(this.bubbles, a);
-				setTimeout(() => (this.bubbles = this.bubbles.filter((b) => b.id !== a.id)), 8000);
-			}
+				this.#bubble({ id: a.id, kind: a.kind, text: a.text, href: '/alerts' });
+			} else if (m?.t === 'title' && this.hello)
+				// a new title: no alert row, a bubble to your trainer card. Negative ids never meet an alert's.
+				this.#bubble({ id: -Date.now(), kind: 'title', text: `You are now ${m.title} (${m.grade})`, href: `/trainer/${this.hello.me.pib}` });
 		};
 		ws.onclose = () => {
 			if (!this.#on || this.#ws !== ws) return;
````

Modify `frontend/src/lib/AlertBubbles.svelte` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/lib/AlertBubbles.svelte b/frontend/src/lib/AlertBubbles.svelte
index 0b07d8c..025f039 100644
--- a/frontend/src/lib/AlertBubbles.svelte
+++ b/frontend/src/lib/AlertBubbles.svelte
@@ -1,5 +1,6 @@
 <script lang="ts">
-	// New alerts as a two-bubble stack, top right, on every page (canvas NotifyDesk). A tap opens the bell.
+	// New alerts (and titles) as a two-bubble stack, top right, on every page (canvas NotifyDesk). A tap
+	// opens the bell (a title: your trainer card).
 	import { page } from '$app/state';
 	import { live } from './live.svelte.ts';
 	import { bubblesOn } from './alerts.ts';
@@ -9,7 +10,7 @@
 
 <div class="bubbles" aria-live="polite">
 	{#each shown as a (a.id)}
-		<a class="bubble {a.kind}" href="/alerts">{a.text}</a>
+		<a class="bubble {a.kind}" href={a.href}>{a.text}</a>
 	{/each}
 </div>
 
@@ -40,6 +41,9 @@
 	.bubble.flip {
 		border-color: var(--alert);
 	}
+	.bubble.title {
+		border-color: var(--accent);
+	}
 	@keyframes pop {
 		from {
 			opacity: 0;
````

Modify `frontend/src/lib/icons.ts` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/lib/icons.ts b/frontend/src/lib/icons.ts
index 8a3132a..2028b6d 100644
--- a/frontend/src/lib/icons.ts
+++ b/frontend/src/lib/icons.ts
@@ -4,6 +4,7 @@ export const icons = {
 	play: 'M6 12h4M8 10v4M15 11h.01M18 13h.01M7 6h10a5 5 0 0 1 5 5v2a5 5 0 0 1-5 5H7a5 5 0 0 1-5-5v-2a5 5 0 0 1 5-5z',
 	turf: 'M9 4L3 6v14l6-2 6 2 6-2V4l-6 2-6-2zM9 4v14M15 6v14',
 	team: 'M9 11a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM3 20a6 6 0 0 1 12 0M16 5.2a3 3 0 0 1 0 5.6M21 20a6 6 0 0 0-4-5.7',
+	scores: 'M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0V4zM7 6H4v1a3 3 0 0 0 3 3M17 6h3v1a3 3 0 0 1-3 3',
 	bell: 'M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9M10.3 21a1.94 1.94 0 0 0 3.4 0',
 	settings: 'M4 6h9M17 6h3M4 12h3M11 12h9M4 18h11M19 18h1M15 4v4M9 10v4M17 16v4',
 	admin: 'M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6l8-3z',
````

Modify `frontend/src/routes/start/+page.svelte` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/routes/start/+page.svelte b/frontend/src/routes/start/+page.svelte
index 33ebed8..7bbd315 100644
--- a/frontend/src/routes/start/+page.svelte
+++ b/frontend/src/routes/start/+page.svelte
@@ -3,26 +3,28 @@
 	import * as brain from '#lib/api.ts';
 	import type { Game, Side } from '#lib/api.ts';
 	import { gameName, sideName } from '#lib/names.ts';
-	import { fullText, gameOpen, sideAllowed, sideOf } from '#lib/sides.ts';
+	import { fullText, gameOpen, sideOf } from '#lib/sides.ts';
 
-	const load = () => Promise.all([brain.sides(), brain.games(), brain.run()]);
+	// One run per Pib, for good: a Pib who has one plays it.
+	const load = () =>
+		Promise.all([brain.sides(), brain.games(), brain.run()]).then(async ([sides, games, run]) => {
+			if (run) await goto('/play');
+			return [sides, games] as const;
+		});
 	let choices = $state(load());
 	let game = $state<Game>();
 	let chosen = $state<Side>();
 	let error = $state('');
 	const side = $derived(game ? sideOf(game, chosen) : undefined);
-	// the Pib's own run: choosing it again changes nothing
-	const same = (run: brain.Run | null | undefined, g: Game, s?: Side) =>
-		!!run && run.game === g && (g !== 'emerald' || run.side === s);
 	const always: Record<Game, string> = { ruby: 'Always Magma', emerald: 'You pick', sapphire: 'Always Aqua' };
 	const home: Record<Side, string> = { magma: '×1.15 on land', aqua: '×1.3 at sea' };
 	const short: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
 
-	async function go(switching: boolean) {
+	async function go() {
 		if (!game || !side) return;
 		error = '';
 		try {
-			await (switching ? brain.switchRun(game, side) : brain.startRun(side, game));
+			await brain.startRun(side, game);
 			await goto('/play');
 		} catch (e) {
 			error = (e as Error).message;
@@ -35,40 +37,36 @@
 	}
 </script>
 
-{#snippet panel(s: Side, sides: Record<Side, brain.SideState>, run: brain.Run | null)}
-	{@const open = sideAllowed(s, sides, run?.side)}
+{#snippet panel(s: Side, sides: Record<Side, brain.SideState>)}
+	{@const open = sides[s].open}
 	<section class="team" style:grid-area={s} data-side={s} class:picked={side === s} class:closed={!open}>
 		<span class="emb {s}"></span>
 		<h2>{sideName[s]}</h2>
 		<p>Strength <b class="num">{Math.round(sides[s].strength)}</b> · {home[s]}</p>
 		{#if !open}<p>Full for now</p>{/if}
-		<button class="primary pill" aria-pressed={side === s} disabled={game !== 'emerald' || !open || same(run, 'emerald', s)} onclick={() => (chosen = s)}>
+		<button class="primary pill" aria-pressed={side === s} disabled={game !== 'emerald' || !open} onclick={() => (chosen = s)}>
 			{side === s ? 'Your side' : `Join ${short[s]}`}
 		</button>
 	</section>
 {/snippet}
 
 <main>
-	{#await choices then [sides, games, run]}
+	{#await choices then [sides, games]}
 		<div class="pick">
 			<div class="mid">
-				<h1>{run ? 'Switch game or side' : 'Choose your side'}</h1>
-				{#if run}
-					<p class="muted">
-						You play {gameName[run.game]} for {sideName[run.side]}. Another game on your side is free; changing side is allowed
-						once every 4 weeks, only to the weaker side, and makes you a Defector.
-					</p>
-				{:else}
-					<p class="muted">Your cartridge decides: Ruby fights for Magma, Sapphire for Aqua. Emerald lets you choose.</p>
-				{/if}
+				<h1>Choose your side</h1>
+				<p class="muted">
+					Your cartridge decides: Ruby fights for Magma, Sapphire for Aqua. Emerald lets you choose. It is for good: one game,
+					one side.
+				</p>
 				{#if games.length === 0}
 					<p class="muted">No cartridges yet: ask an admin.</p>
 				{:else}
 					<div class="carts">
 						{#each games as g (g)}
 							{@const s = sideOf(g)}
-							{@const open = gameOpen(g, sides, run?.side)}
-							<button class="cart {g}" class:picked={game === g} aria-pressed={game === g} disabled={!open || (g !== 'emerald' && same(run, g, s))} onclick={() => (game = g)}>
+							{@const open = gameOpen(g, sides)}
+							<button class="cart {g}" class:picked={game === g} aria-pressed={game === g} disabled={!open} onclick={() => (game = g)}>
 								<span class="body"><span class="sticker">{gameName[g]}</span></span>
 								<small>{s && !open ? fullText(s) : always[g]}</small>
 							</button>
@@ -76,10 +74,10 @@
 					</div>
 				{/if}
 			</div>
-			{@render panel('magma', sides, run)}
-			{@render panel('aqua', sides, run)}
+			{@render panel('magma', sides)}
+			{@render panel('aqua', sides)}
 			<div class="go" data-side={side}>
-				<button class="primary pill" disabled={!side || same(run, game!, side)} onclick={() => go(!!run)}>{run ? 'Switch' : 'Start'}</button>
+				<button class="primary pill" disabled={!side} onclick={go}>Start</button>
 				{#if error}<p class="down" role="alert">{error}</p>{/if}
 			</div>
 		</div>
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd frontend && npm run check && npm test`

Expected: `0 ERRORS 0 WARNINGS`; every node test passes.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib frontend/src/routes/start
git commit -m "frontend: score API and maths, one run, the title bubble"
```

---

### Task 5: gen3, the Score's reads (flags, items, trees, Tower, PC boxes)

**Files:**
- Modify: `backend/internal/gen3/gen3.go`, `backend/internal/gen3/party.go`
- Test: `backend/internal/gen3/gen3_test.go`, `backend/internal/emu/where_test.go`, `backend/internal/worker/weather_test.go`

**Interfaces:**
- Consumes: Task 1's `NationalDex`, `KeyItems`.
- Produces (`gen3.Mon` and `gen3.Snapshot` fields, JSON names in the diff):
  - `Mon.Dex uint16`, `Mon.Shiny bool`, `Mon.Ribbons uint16` (5 × 3 bits: Cool, Beauty, Cute, Smart, Tough), `func (m Mon) Rank(c int) int`
  - `Snapshot.Seen [52]byte`, `GameClear`, `NationalDex bool`, `EliteFour uint8` (bit n-1 = member n), `Symbols uint16` (bit = Frontier flag), `KeyItems []uint16`, `HMs uint8`, `Tower [2]uint16` (best streak per level mode), `SecretBase bool`, `Berries []byte` (128 tree stages), `Held [52]byte` (national species held, party and PC, eggs out), `Shinies []uint32` (personalities), `Contest int` (ribbon count, party and PC)
  - `Read` returns `ok == false` for Emerald when `gPokemonStoragePtr` is not in EWRAM

`weather_test.go`: the weather hold re-reads the snapshot while the console is paused, so its fake memory grows to the new block sizes and one more Peek (the PC boxes) is expected.

- [ ] **Step 1: Write the failing test**

Modify `backend/internal/gen3/gen3_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/gen3/gen3_test.go b/backend/internal/gen3/gen3_test.go
index a9241dd..4870c86 100644
--- a/backend/internal/gen3/gen3_test.go
+++ b/backend/internal/gen3/gen3_test.go
@@ -3,25 +3,41 @@ package gen3
 import (
 	"encoding/binary"
 	"encoding/json"
+	"slices"
 	"testing"
 )
 
-// memory is a fake GBA bus: a few byte slices at addresses.
+// memory is a fake GBA bus: a few byte slices at addresses. Where two overlap (R/S SaveBlock2 as
+// Read takes it runs into SaveBlock1, as in the real RAM), the one starting later wins.
 type memory map[uint32][]byte
 
 func (m memory) read(addr, n uint32) []byte {
+	var out []byte
+	at := uint32(0)
 	for base, b := range m {
-		if addr >= base && addr+n <= base+uint32(len(b)) {
-			return b[addr-base : addr-base+n]
+		if addr >= base && addr+n <= base+uint32(len(b)) && (out == nil || base > at) {
+			out, at = b[addr-base:addr-base+n], base
 		}
 	}
-	return make([]byte, n) // unmapped: zeros
+	if out == nil {
+		return make([]byte, n) // unmapped: zeros
+	}
+	return out
 }
 
 // encode builds a party entry the way the games store it.
 func encode(pid, otid uint32, species uint16, level uint8, hp uint16, egg bool) []byte {
+	b := append(encodeBox(pid, otid, species, egg, 0), make([]byte, 20)...)
+	b[0x54] = level
+	binary.LittleEndian.PutUint16(b[0x56:], hp)
+	binary.LittleEndian.PutUint16(b[0x58:], 20)
+	return b
+}
+
+// encodeBox builds a BoxPokemon (a PC slot; a party entry's first 80 bytes) with contest ribbons.
+func encodeBox(pid, otid uint32, species uint16, egg bool, ribbons uint32) []byte {
 	le := binary.LittleEndian
-	b := make([]byte, 100)
+	b := make([]byte, boxMonLen)
 	le.PutUint32(b, pid)
 	le.PutUint32(b[4:], otid)
 	var data [48]byte
@@ -30,6 +46,7 @@ func encode(pid, otid uint32, species uint16, level uint8, hp uint16, egg bool)
 	if egg {
 		le.PutUint32(data[12*o[3]+4:], 1<<30)
 	}
+	le.PutUint32(data[12*o[3]+8:], ribbons)
 	sum := uint16(0)
 	for i := 0; i < 48; i += 2 {
 		sum += le.Uint16(data[i:])
@@ -38,13 +55,11 @@ func encode(pid, otid uint32, species uint16, level uint8, hp uint16, egg bool)
 	for i := 0; i < 48; i += 4 {
 		le.PutUint32(b[0x20+i:], le.Uint32(data[i:])^pid^otid)
 	}
-	b[0x54] = level
-	le.PutUint16(b[0x56:], hp)
-	le.PutUint16(b[0x58:], 20)
 	return b
 }
 
-// game lays out save blocks for g with a trainer "MAY", badges 1 and 3, a 2-mon party.
+// game lays out save blocks for g with a trainer "MAY", badges 1 and 3, a 2-mon party, and in
+// the PC a shiny Treecko with contest ribbons, an egg and a Mewtwo.
 func game(g Game) (memory, []byte, []byte) {
 	b1, b2 := make([]byte, save1Len), make([]byte, save2Len)
 	copy(b2, []byte{0xC7, 0xBB, 0xD3, 0xFF}) // "MAY"
@@ -70,6 +85,31 @@ func game(g Game) (memory, []byte, []byte) {
 	}
 	binary.LittleEndian.PutUint32(b1[stats+4*11:], 3^key) // 3 captures
 	b1[flags+0x500/8] |= 1 << 5                           // trainer 5 beaten
+	f := rsFamily
+	if g == Emerald {
+		f = eFamily
+	}
+	for _, n := range []int{f.gameClear, f.nationalDex, f.e4 + 1, symbolFlags + 1} { // + Elite Four 2, Tower gold
+		b1[flags+n/8] |= 1 << (n % 8)
+	}
+	binary.LittleEndian.PutUint16(b1[f.keyItems:], 259)   // Mach Bike
+	binary.LittleEndian.PutUint16(b1[f.keyItems+4:], 266) // Contest Pass
+	binary.LittleEndian.PutUint16(b1[f.tmhm+12:], 341)    // HM03
+	binary.LittleEndian.PutUint16(b1[f.tmhm+16:], 300)    // TM (not an HM)
+	b1[f.trees+8*5+1] = 0x83                              // tree 5: stage 3, sparkling
+	b1[f.ownBase] = 0x12
+	if g == Emerald {
+		binary.LittleEndian.PutUint16(b2[f.tower+4*2:], 21) // doubles, level 50
+		binary.LittleEndian.PutUint16(b2[f.tower+2:], 7)    // singles, open level
+		binary.LittleEndian.PutUint16(b2[f.tower+4+2:], 3)  // doubles, open level
+	} else {
+		binary.LittleEndian.PutUint16(b2[f.tower:], 21)
+		binary.LittleEndian.PutUint16(b2[f.tower+2:], 7)
+	}
+	boxes := make([]byte, 4+boxesLen)
+	copy(boxes[4:], encodeBox(0x00010001, 0, 277, false, 2|1<<12))       // shiny Treecko: Cool Super, Tough Normal
+	copy(boxes[4+31*boxMonLen:], encodeBox(0x00010001, 0, 280, true, 0)) // a shiny egg: not held
+	copy(boxes[4+50*boxMonLen:], encodeBox(0x55, 0x99, 150, false, 0))   // Mewtwo
 	// The live party: gPlayerPartyCount, then gPlayerParty. SaveBlock1's copy is left empty, as
 	// it is until the player saves.
 	at, skip := uint32(rsParty), rsPartySkip
@@ -84,9 +124,11 @@ func game(g Game) (memory, []byte, []byte) {
 		ptrs := make([]byte, 8)
 		binary.LittleEndian.PutUint32(ptrs, 0x02010000)
 		binary.LittleEndian.PutUint32(ptrs[4:], 0x02020000)
-		return memory{eSave1: ptrs, 0x02010000: b1, 0x02020000: b2, at: live}, b1, b2
+		storage := make([]byte, 4)
+		binary.LittleEndian.PutUint32(storage, 0x02030000)
+		return memory{eSave1: ptrs, 0x02010000: b1, 0x02020000: b2, at: live, eFamily.storage: storage, 0x02030000: boxes}, b1, b2
 	}
-	return memory{rsSave1: b1, rsSave2: b2, at: live}, b1, b2
+	return memory{rsSave1: b1, rsSave2: b2, at: live, rsFamily.storage: boxes}, b1, b2
 }
 
 func TestRead(t *testing.T) {
@@ -111,6 +153,20 @@ func TestRead(t *testing.T) {
 		if s.Captures != 3 || s.TopLevel != 5 || len(s.Trainers) != trainers || s.Trainers[0] != 1<<5 {
 			t.Fatalf("%s: captures %d, top level %d, trainers %x", g, s.Captures, s.TopLevel, s.Trainers)
 		}
+		symbols := uint16(0)
+		if g == Emerald {
+			symbols = 0b10 // Tower gold; R/S has no Frontier
+		}
+		if s.Seen[0] != 0b111 || !s.GameClear || !s.NationalDex || s.EliteFour != 0b10 || s.Symbols != symbols ||
+			!slices.Equal(s.KeyItems, []uint16{259, 266}) || s.HMs != 0b100 || s.Tower != [2]uint16{21, 7} ||
+			!s.SecretBase || len(s.Berries) != 128 || s.Berries[5] != 3 || s.Berries[4] != 0 {
+			t.Fatalf("%s: %+v", g, s)
+		}
+		// Held: the party's Treecko (#252; its egg is not), the boxed Treecko and Mewtwo.
+		if s.Party[0].Dex != 252 || s.Party[0].Shiny || count(s.Held[:]) != 2 || s.Held[(252-1)/8]>>((252-1)%8)&1 != 1 ||
+			s.Held[(150-1)/8]>>((150-1)%8)&1 != 1 || !slices.Equal(s.Shinies, []uint32{0x00010001}) || s.Contest != 3 {
+			t.Fatalf("%s: held %v, shinies %x, contest %d", g, s.Held, s.Shinies, s.Contest)
+		}
 	}
 }
 
@@ -143,6 +199,11 @@ func TestNotAGame(t *testing.T) {
 	if _, ok := Read(Ruby, memory{}.read); ok {
 		t.Fatal("empty RAM read as a game")
 	}
+	m, _, _ = game(Emerald)
+	delete(m, eFamily.storage)
+	if _, ok := Read(Emerald, m.read); ok {
+		t.Fatal("no PC storage read as a game")
+	}
 }
 
 func TestDiff(t *testing.T) {
````

Modify `backend/internal/emu/where_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/emu/where_test.go b/backend/internal/emu/where_test.go
index cc24889..685cf2c 100644
--- a/backend/internal/emu/where_test.go
+++ b/backend/internal/emu/where_test.go
@@ -1,8 +1,10 @@
 package emu
 
 import (
+	"bytes"
 	"os"
 	"path/filepath"
+	"slices"
 	"strings"
 	"testing"
 
@@ -79,7 +81,29 @@ func TestWhere(t *testing.T) {
 			hold(0, 300) // the map fades in
 
 			w := where()
-			s, _ := gen3.Read(r.Game, read)
+			s, ok := gen3.Read(r.Game, read)
+			if !ok {
+				t.Fatal("gen3.Read: not a game (the PC boxes' address?)")
+			}
+			// The Score's reads on a real game: every held Pokémon has a National number, the party's
+			// species are held, the key items are key items.
+			for _, m := range s.Party {
+				if m.Dex == 0 || !m.Egg && s.Held[(m.Dex-1)/8]>>((m.Dex-1)%8)&1 != 1 {
+					t.Fatalf("party %+v not held: %v", m, s.Held)
+				}
+			}
+			for i, st := range s.Berries { // a wrong berryTrees offset reads stages past BERRY_STAGE_BERRIES
+				if st > 5 && st != 0x7F {
+					t.Fatalf("berry tree %d: stage %d", i, st)
+				}
+			}
+			for _, id := range s.KeyItems {
+				if !slices.Contains(gen3.KeyItems(r.Game), id) {
+					t.Errorf("key item %d is not on the game's list", id)
+				}
+			}
+			t.Logf("party %d, dex %d seen %d caught, key items %v, HMs %08b, berries planted %d, base %v, tower %v, shinies %d, contest %d, clear %v",
+				len(s.Party), s.DexSeen, s.DexOwned, s.KeyItems, s.HMs, len(s.Berries)-bytes.Count(s.Berries, []byte{0}), s.SecretBase, s.Tower, len(s.Shinies), s.Contest, s.GameClear)
 			// gPlayerAvatar's gender against SaveBlock2's: a wrong avatar address fails here.
 			if !w.OW || !w.Free || w.Group != s.MapGroup || w.Num != s.MapNum || w.Gender != s.Gender {
 				t.Fatalf("standing: %+v; gen3.Read says map %d.%d, gender %d", w, s.MapGroup, s.MapNum, s.Gender)
````

Modify `backend/internal/worker/weather_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/worker/weather_test.go b/backend/internal/worker/weather_test.go
index d1c716a..b780b0e 100644
--- a/backend/internal/worker/weather_test.go
+++ b/backend/internal/worker/weather_test.go
@@ -52,17 +52,21 @@ func TestTurfWeatherHold(t *testing.T) {
 		pausedBefore, pauseDuring bool
 		want                      []wire.Kind
 	}{
-		{"watched", false, false, []wire.Kind{wire.Pause, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Poke, wire.Resume}},
-		{"lifecycle paused it meanwhile", false, true, []wire.Kind{wire.Pause, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Poke}},
+		{"watched", false, false, []wire.Kind{wire.Pause, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Poke, wire.Resume}},
+		{"lifecycle paused it meanwhile", false, true, []wire.Kind{wire.Pause, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Peek, wire.Poke}},
 		{"paused already", true, false, nil},
 	} {
-		b1, b2 := make([]byte, 0x16A0), make([]byte, 0xB0)
+		// gen3's save1Len and save2Len: SaveBlock2's read overlaps SaveBlock1, so read tries SaveBlock1 first.
+		b1, b2 := make([]byte, 0x1AA0), make([]byte, 0xD00)
 		b1[5], b1[0x2E] = 19, gen3.WeatherSunny  // Route 104, its own weather
 		copy(b2, []byte{0xC7, 0xBB, 0xD3, 0xFF}) // "MAY"
 		read := func(addr, n uint32) []byte {
-			for base, b := range map[uint32][]byte{save1: b1, save2: b2} {
-				if addr >= base && addr+n <= base+uint32(len(b)) {
-					return b[addr-base : addr-base+n]
+			for _, m := range []struct {
+				base uint32
+				b    []byte
+			}{{save1, b1}, {save2, b2}} {
+				if addr >= m.base && addr+n <= m.base+uint32(len(m.b)) {
+					return m.b[addr-m.base : addr-m.base+n]
 				}
 			}
 			return make([]byte, n)
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 ./internal/gen3 ./internal/worker -run "TestRead|TestNotAGame|TestTurfWeatherHold"`

Expected: FAIL, build failed: `unknown field Dex in struct literal`, `s.Seen undefined`, ...

- [ ] **Step 3: Implement**

Modify `backend/internal/gen3/party.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/gen3/party.go b/backend/internal/gen3/party.go
index 8ccb887..b027960 100644
--- a/backend/internal/gen3/party.go
+++ b/backend/internal/gen3/party.go
@@ -15,8 +15,12 @@ var orders = func() (o [24][4]int) {
 	return
 }()
 
-// mon decodes one 100-byte party entry; ok is false for an empty slot or a failed checksum.
-func mon(b []byte) (Mon, bool) {
+// boxMonLen is a BoxPokemon: a party entry's first 80 bytes, the whole of a PC box slot.
+const boxMonLen = 80
+
+// box decodes a BoxPokemon (pret include/pokemon.h); ok is false for an empty slot or a failed
+// checksum. Level, HP and max HP live after it, in a party entry only.
+func box(b []byte) (Mon, bool) {
 	le := binary.LittleEndian
 	pid, otid := le.Uint32(b), le.Uint32(b[4:])
 	key := pid ^ otid
@@ -36,13 +40,25 @@ func mon(b []byte) (Mon, bool) {
 	m := Mon{
 		Personality: pid,
 		Species:     le.Uint16(growth),
-		Level:       b[0x54],
-		HP:          le.Uint16(b[0x56:]),
-		MaxHP:       le.Uint16(b[0x58:]),
 		Egg:         le.Uint32(misc[4:])>>30&1 == 1,
+		// The shiny rule: trainer id and secret id against the personality's halves.
+		Shiny:   uint16(otid>>16)^uint16(otid)^uint16(pid>>16)^uint16(pid) < 8,
+		Ribbons: uint16(le.Uint32(misc[8:]) & 0x7FFF), // the five contest ranks, the misc substructure's ribbons
 	}
 	if m.Species == 0 {
 		return Mon{}, false
 	}
+	m.Dex = NationalDex(m.Species)
+	return m, true
+}
+
+// mon decodes one 100-byte party entry; ok is false for an empty slot or a failed checksum.
+func mon(b []byte) (Mon, bool) {
+	m, ok := box(b[:boxMonLen])
+	if !ok {
+		return Mon{}, false
+	}
+	le := binary.LittleEndian
+	m.Level, m.HP, m.MaxHP = b[0x54], le.Uint16(b[0x56:]), le.Uint16(b[0x58:])
 	return m, true
 }
````

Modify `backend/internal/gen3/gen3.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/gen3/gen3.go b/backend/internal/gen3/gen3.go
index 063b728..f0c116b 100644
--- a/backend/internal/gen3/gen3.go
+++ b/backend/internal/gen3/gen3.go
@@ -7,6 +7,7 @@ import (
 	"bytes"
 	"encoding/binary"
 	"math/bits"
+	"slices"
 	"strings"
 )
 
@@ -21,12 +22,19 @@ const (
 type Mon struct {
 	Personality uint32 `json:"personality"`
 	Species     uint16 `json:"species"` // internal index, not the national dex number
+	Dex         uint16 `json:"dex"`     // National Dex number (NationalDex(Species)); 0 for none
 	Level       uint8  `json:"level"`
 	HP          uint16 `json:"hp"`
 	MaxHP       uint16 `json:"maxHp"`
 	Egg         bool   `json:"egg"`
+	Shiny       bool   `json:"shiny,omitempty"`
+	Ribbons     uint16 `json:"ribbons,omitempty"` // contest ranks, 3 bits each: Cool, Beauty, Cute, Smart, Tough
 }
 
+// Rank is the Pokémon's contest rank in category c (0 Cool .. 4 Tough): 0 none, 1 Normal .. 4
+// Master. A rank of n is n ribbons.
+func (m Mon) Rank(c int) int { return int(m.Ribbons >> (3 * c) & 7) }
+
 type Snapshot struct {
 	Name        string
 	Gender      uint8 // SaveBlock2.playerGender: 0 Brendan, 1 May
@@ -38,6 +46,7 @@ type Snapshot struct {
 	DexSeen     int
 	DexOwned    int
 	Owned       [52]byte // bit n-1 = national dex n
+	Seen        [52]byte // bit n-1 = national dex n
 	PlayHours   uint16
 	PlayMinutes uint8
 	PlaySeconds uint8
@@ -46,6 +55,19 @@ type Snapshot struct {
 	TopLevel    uint8  // highest level in the party, eggs excluded
 	Trainers    []byte // bit n = trainer n beaten (flag 0x500+n)
 	Weather     uint8  // SaveBlock1's weather: the map's own, or turf weather once written
+
+	GameClear   bool      // FLAG_SYS_GAME_CLEAR: entered the Hall of Fame
+	NationalDex bool      // FLAG_SYS_NATIONAL_DEX
+	EliteFour   uint8     // bit n: Elite Four member n+1 beaten (Sidney, Phoebe, Glacia, Drake) since the last reset
+	Symbols     uint16    // Emerald: bit 2i silver, 2i+1 gold of facility i (Tower, Dome, Palace, Arena, Factory, Pike, Pyramid)
+	KeyItems    []uint16  // item ids in the bag's key items pocket
+	HMs         uint8     // bit n: HM0(n+1) in the TM case
+	Tower       [2]uint16 // record Battle Tower streaks: level 50, open level (Emerald: the best of its battle modes)
+	SecretBase  bool      // the player has a secret base
+	Berries     []byte    // each of the 128 berry trees' stage (0 none, 1 planted .. 5 berries)
+	Held        [52]byte  // bit n-1 = national dex n is in the party or a PC box (eggs excluded)
+	Shinies     []uint32  // personalities of the shiny Pokémon in the party and PC boxes (eggs excluded)
+	Contest     int       // contest ribbons over the party and PC boxes
 }
 
 const (
@@ -63,26 +85,51 @@ const (
 	ewram    = 0x02000000
 	ewramEnd = 0x02040000
 
-	save1Len = 0x16A0 // through Emerald's game stats (0x159C + 64×4); R/S end earlier
-	save2Len = 0xB0   // through Emerald's encryption key (0xAC)
+	save1Len = 0x1AA0 // through the player's own secret base (Emerald 0x1A9C)
+	save2Len = 0xD00  // through Emerald's Battle Tower record streaks (0xCF0 + 16); R/S end earlier
 
-	rsStats, eStats = 0x1540, 0x159C // u32 gameStats[]; Emerald XORs each with SaveBlock2's key
-	statCaptures    = 11             // GAME_STAT_POKEMON_CAPTURES
-	trainerFlags    = 0x500          // TRAINER_FLAGS_START: trainer n is flag 0x500+n
+	statCaptures = 11                  // GAME_STAT_POKEMON_CAPTURES
+	trainerFlags = 0x500               // TRAINER_FLAGS_START: trainer n is flag 0x500+n
+	symbolFlags  = 0x8C4               // Emerald FLAG_SYS_TOWER_SILVER; gold next, then the other six facilities
+	hm01         = 339                 // ITEM_HM01: the eight HMs in a row
+	treeLen      = 8                   // struct BerryTree: stage is the low 7 bits of byte 1
+	boxesLen     = 14 * 30 * boxMonLen // PokemonStorage.boxes, at +4 (after currentBox)
+)
+
+// family is where a game family keeps what Read takes: SaveBlock1 and SaveBlock2 offsets and flag
+// numbers (pret include/global.h, include/constants/flags.h of pokeruby and pokeemerald), and the
+// PC boxes (pokeruby.sym gPokemonStorage, every R/S revision; pokeemerald.sym gPokemonStoragePtr,
+// a pointer: the block moves).
+type family struct {
+	flags, stats, trainers                 int // SaveBlock1 flags and gameStats; trainer flag bytes
+	firstBadge, gameClear, nationalDex, e4 int // FLAG_BADGE01_GET, FLAG_SYS_GAME_CLEAR, FLAG_SYS_NATIONAL_DEX, FLAG_DEFEATED_ELITE_4_SIDNEY
+	keyItems, keySlots, tmhm, trees        int // SaveBlock1 bagPocket_KeyItems and its slots, bagPocket_TMHM, berryTrees
+	ownBase, tower                         int // SaveBlock1 secretBases[0].secretBaseId; SaveBlock2 record streaks
+	storage                                uint32
+}
+
+var (
+	rsFamily = family{flags: 0x1220, stats: 0x1540, trainers: 87, // 693 trainers
+		firstBadge: 0x807, gameClear: 0x804, nationalDex: 0x836, e4: 0x4DD,
+		keyItems: 0x5B0, keySlots: 20, tmhm: 0x640, trees: 0x1608,
+		ownBase: 0x1A08, tower: 0x560, storage: 0x020300A0} // battleTower (0xA8) + recordWinStreaks (0x4B8)
+	eFamily = family{flags: 0x1270, stats: 0x159C, trainers: 108, // MAX_TRAINERS_COUNT 864
+		firstBadge: 0x867, gameClear: 0x864, nationalDex: 0x896, e4: 0x4FB,
+		keyItems: 0x5D8, keySlots: 30, tmhm: 0x690, trees: 0x169C,
+		ownBase: 0x1A9C, tower: 0xCF0, storage: 0x03005D94} // frontier.towerRecordWinStreaks[4][2]
 )
 
 // Read takes a snapshot through read(addr, n). ok is false when memory does not hold a game in
 // progress (boot, title screen, intro), so callers never diff garbage.
 func Read(g Game, read func(addr, n uint32) []byte) (s Snapshot, ok bool) {
-	a1, a2 := uint32(rsSave1), uint32(rsSave2)
-	flags, firstBadge, stats, trainers := 0x1220, 0x807, rsStats, 87 // R/S: 693 trainers
+	le := binary.LittleEndian
+	f, a1, a2 := rsFamily, uint32(rsSave1), uint32(rsSave2)
 	if g == Emerald {
 		p := read(eSave1, 8)
 		if len(p) != 8 {
 			return s, false
 		}
-		a1, a2 = binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:])
-		flags, firstBadge, stats, trainers = 0x1270, 0x867, eStats, 108 // MAX_TRAINERS_COUNT 864
+		f, a1, a2 = eFamily, le.Uint32(p), le.Uint32(p[4:])
 		if !inEWRAM(a1, save1Len) || !inEWRAM(a2, save2Len) {
 			return s, false
 		}
@@ -91,31 +138,68 @@ func Read(g Game, read func(addr, n uint32) []byte) (s Snapshot, ok bool) {
 	if len(b1) != save1Len || len(b2) != save2Len {
 		return s, false
 	}
+	flag := func(n int) bool { return b1[f.flags+n/8]>>(n%8)&1 == 1 }
 
 	s.Name = strings.TrimSpace(text(b2[:7]))
 	s.Gender = b2[8]
-	s.TrainerID = binary.LittleEndian.Uint16(b2[0x0A:])
-	s.PlayHours = binary.LittleEndian.Uint16(b2[0x0E:])
+	s.TrainerID = le.Uint16(b2[0x0A:])
+	s.PlayHours = le.Uint16(b2[0x0E:])
 	s.PlayMinutes, s.PlaySeconds = b2[0x10], b2[0x11]
 	copy(s.Owned[:], b2[0x28:])
-	s.DexOwned = count(b2[0x28 : 0x28+52])
-	s.DexSeen = count(b2[0x5C : 0x5C+52])
-	s.X, s.Y = int16(binary.LittleEndian.Uint16(b1)), int16(binary.LittleEndian.Uint16(b1[2:]))
+	copy(s.Seen[:], b2[0x5C:])
+	s.DexOwned = count(s.Owned[:])
+	s.DexSeen = count(s.Seen[:])
+	s.X, s.Y = int16(le.Uint16(b1)), int16(le.Uint16(b1[2:]))
 	s.MapGroup, s.MapNum = int8(b1[4]), int8(b1[5])
 	s.Weather = b1[savedWeather]
 	for i := range 8 {
-		f := firstBadge + i
-		if b1[flags+f/8]>>(f%8)&1 == 1 {
+		if flag(f.firstBadge + i) {
 			s.Badges |= 1 << i
 		}
 	}
 	var key uint32
 	if g == Emerald {
-		key = binary.LittleEndian.Uint32(b2[0xAC:])
+		key = le.Uint32(b2[0xAC:])
 	}
-	s.Captures = binary.LittleEndian.Uint32(b1[stats+4*statCaptures:]) ^ key
-	t := flags + trainerFlags/8
-	s.Trainers = bytes.Clone(b1[t : t+trainers]) // read may hand back memory it reuses
+	s.Captures = le.Uint32(b1[f.stats+4*statCaptures:]) ^ key
+	t := f.flags + trainerFlags/8
+	s.Trainers = bytes.Clone(b1[t : t+f.trainers]) // read may hand back memory it reuses
+	s.GameClear, s.NationalDex = flag(f.gameClear), flag(f.nationalDex)
+	for i := range 4 {
+		if flag(f.e4 + i) {
+			s.EliteFour |= 1 << i
+		}
+	}
+	for i := range f.keySlots {
+		if id := le.Uint16(b1[f.keyItems+4*i:]); id != 0 {
+			s.KeyItems = append(s.KeyItems, id)
+		}
+	}
+	for i := range 64 {
+		if id := le.Uint16(b1[f.tmhm+4*i:]); id >= hm01 && id < hm01+8 {
+			s.HMs |= 1 << (id - hm01)
+		}
+	}
+	s.Berries = make([]byte, 128)
+	for i := range s.Berries {
+		s.Berries[i] = b1[f.trees+treeLen*i+1] & 0x7F
+	}
+	s.SecretBase = b1[f.ownBase] != 0
+	if g == Emerald {
+		for i := range 14 {
+			if flag(symbolFlags + i) {
+				s.Symbols |= 1 << i
+			}
+		}
+		for battle := range 4 { // towerRecordWinStreaks[battle mode][level mode]
+			for lvl := range 2 {
+				s.Tower[lvl] = max(s.Tower[lvl], le.Uint16(b2[f.tower+4*battle+2*lvl:]))
+			}
+		}
+	} else {
+		s.Tower = [2]uint16{le.Uint16(b2[f.tower:]), le.Uint16(b2[f.tower+2:])}
+	}
+
 	at, skip := uint32(rsParty), uint32(rsPartySkip)
 	if g == Emerald {
 		at, skip = eParty, ePartySkip
@@ -136,6 +220,39 @@ func Read(g Game, read func(addr, n uint32) []byte) (s Snapshot, ok bool) {
 			}
 		}
 	}
+
+	storage := f.storage
+	if g == Emerald {
+		ptr := read(storage, 4)
+		if len(ptr) != 4 {
+			return Snapshot{}, false
+		}
+		if storage = le.Uint32(ptr); !inEWRAM(storage, 4+boxesLen) {
+			return Snapshot{}, false
+		}
+	}
+	boxes := read(storage+4, boxesLen)
+	if len(boxes) != boxesLen {
+		return Snapshot{}, false
+	}
+	held := slices.Clone(s.Party)
+	for i := 0; i < boxesLen; i += boxMonLen {
+		if m, ok := box(boxes[i : i+boxMonLen]); ok {
+			held = append(held, m)
+		}
+	}
+	for _, m := range held {
+		if m.Egg || m.Dex == 0 {
+			continue
+		}
+		s.Held[(m.Dex-1)/8] |= 1 << ((m.Dex - 1) % 8)
+		if m.Shiny {
+			s.Shinies = append(s.Shinies, m.Personality)
+		}
+		for c := range 5 {
+			s.Contest += m.Rank(c)
+		}
+	}
 	return s, true
 }
 
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./internal/gen3 ./internal/emu ./internal/worker`

Expected: every package `ok`; `TestWhere -v` logs each save's summary (party, held, trees, key items).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3 backend/internal/emu/where_test.go backend/internal/worker/weather_test.go
git commit -m "gen3: the Score's reads"
```

---

### Task 6: frontend, /scoreboard, /trainer/[pib] and the nav entry

**Files:**
- Create: `frontend/src/routes/scoreboard/+page.svelte`, `frontend/src/routes/trainer/[pib]/+page.svelte`
- Modify: `frontend/src/routes/+layout.svelte`
- Test: `npm run check` (the pages' logic is Task 4's, tested there)

**Interfaces:**
- Consumes: Task 4's `scoreboard`, `trainer`, `ScoreRow`, `TrainerCard`, `sorts`, `tierColour`, `whereLine`, `bars`, `badgeList`, `sourceLabel`, `icons.scores`; `initials`, `played`, `gameName`, `sideName` (`names.ts`); `ago` (`alerts.ts`).
- Produces: the routes `/scoreboard` and `/trainer/<pib>`; "Scores" in the nav after Team.

- [ ] **Step 1: Write the failing test**

No new test file: the pages only lay out what `score.ts` computes. Step 2 checks the types against Task 4's API.

- [ ] **Step 2: Run it to see it fail**

Run: `cd frontend && npm run check`

Expected: before Step 3, nothing to fail: go on.

- [ ] **Step 3: Implement**

Create `frontend/src/routes/scoreboard/+page.svelte`:

````svelte
<script lang="ts">
	// The scoreboard (canvas ScoreDesk, ScorePhone): a podium, then everyone. Ranked by Score, then
	// Points; the chips sort by one thing, the tabs show one side.
	import * as brain from '#lib/api.ts';
	import type { ScoreSort, Side } from '#lib/api.ts';
	import { initials, played } from '#lib/names.ts';
	import { sorts, tierColour, whereLine } from '#lib/score.ts';

	let side = $state<Side | ''>('');
	let sort = $state<ScoreSort>('score');
	const data = $derived(Promise.all([brain.scoreboard(side, sort), brain.me()]));
	const now = Date.now();
	const tabs: { key: Side | ''; label: string }[] = [
		{ key: '', label: 'Everyone' },
		{ key: 'magma', label: 'Magma' },
		{ key: 'aqua', label: 'Aqua' }
	];
	const value = (r: brain.ScoreRow) =>
		sort === 'points'
			? `${r.points}`
			: sort === 'badges'
				? `${r.badges}`
				: sort === 'dex'
					? `${r.dex}`
					: sort === 'turf'
						? r.turf.toFixed(0)
						: sort === 'time'
							? played(r.playSeconds)
							: `${r.score}`;
</script>

<main>
	<header>
		<h1>Scores</h1>
		<div class="tabs" role="tablist">
			{#each tabs as t (t.key)}
				<button role="tab" class="pill" aria-selected={side === t.key} onclick={() => (side = t.key)}>{t.label}</button>
			{/each}
		</div>
		<div class="chips">
			{#each sorts as s (s.key)}
				<button class="chip" aria-pressed={sort === s.key} onclick={() => (sort = s.key)}>{s.label}</button>
			{/each}
		</div>
	</header>

	{#await data then [rows, me]}
		{#if rows.length === 0}
			<p class="muted">No scores yet: they appear with each trainer's first report from the game.</p>
		{:else}
			<ol class="podium">
				{#each rows.slice(0, 3) as r (r.pib)}
					<li data-side={r.side} class:you={r.pib === me?.id}>
						<a href="/trainer/{r.pib}">
							<span class="num rank">#{r.rank}</span>
							<span class="avatar">{initials(r.name)}</span>
							<b>{r.name}</b>
							<small>{r.title} · {r.grade}</small>
							<span class="num big">{value(r)}</span>
						</a>
					</li>
				{/each}
			</ol>

			<table>
				<thead>
					<tr><th>#</th><th>Pib</th><th class="wide">Where</th><th class="wide">Party</th><th>Badges</th><th>Dex</th><th>Turf</th><th>Score</th></tr>
				</thead>
				<tbody>
					{#each rows as r (r.pib)}
						<tr data-side={r.side} class:you={r.pib === me?.id} class:away={!r.where.online}>
							<td class="num">{r.rank}</td>
							<td>
								<a href="/trainer/{r.pib}"><i class="side"></i><b>{r.name}</b></a>
								<small>{r.title}</small>
							</td>
							<td class="wide"><small>{whereLine(r.where, now)}</small></td>
							<td class="wide">
								{#each r.party as m, i (i)}<i class="dot" style:background={tierColour[m.tier]} title="No. {m.dex} · Lv {m.level} · {m.tier}"></i>{/each}
							</td>
							<td class="num">{r.badges}</td>
							<td class="num">{r.dex}</td>
							<td class="num">{r.turf.toFixed(0)}</td>
							<td class="num score">{sort === 'score' ? r.score : value(r)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
	{:catch e}
		<p class="down" role="alert">{e.message}</p>
	{/await}
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1rem;
	}
	header h1 {
		margin: 0 auto 0 0;
	}
	.tabs,
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.tabs button[aria-selected='true'],
	.chip[aria-pressed='true'] {
		background: var(--text);
		color: var(--bg);
	}
	.chip {
		border: 0;
		cursor: pointer;
		min-height: 0;
	}
	.podium {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1rem;
	}
	.podium a {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.4rem;
		padding: 1.25rem 1rem;
		border-radius: 18px;
		background: var(--accent-deep);
		color: var(--text);
		text-decoration: none;
		text-align: center;
	}
	.podium li.you a {
		box-shadow: inset 0 0 0 2px var(--accent);
	}
	.podium small {
		color: var(--accent-tint);
	}
	.rank {
		color: var(--accent);
	}
	.big {
		font-size: 1.75rem;
	}
	.avatar {
		width: 48px;
		height: 48px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th {
		text-align: left;
		font-family: var(--font-label);
		font-size: 0.75rem;
		font-weight: 400;
		color: var(--muted);
		padding: 0.5rem;
	}
	td {
		padding: 0.6rem 0.5rem;
		border-top: 1px solid var(--rule);
		vertical-align: middle;
	}
	td small {
		display: block;
		color: var(--muted);
	}
	td a {
		color: var(--text);
		text-decoration: none;
	}
	tr.away {
		opacity: 0.6;
	}
	tr.you {
		background: var(--accent-deep);
	}
	.side {
		display: inline-block;
		width: 4px;
		height: 1em;
		margin-right: 0.5rem;
		vertical-align: middle;
		background: var(--accent);
	}
	.dot {
		display: inline-block;
		width: 10px;
		height: 10px;
		margin-right: 3px;
		border-radius: 50%;
	}
	.score {
		color: var(--accent);
		font-size: 1.1rem;
	}
	@media (max-width: 767px) {
		.podium {
			grid-template-columns: minmax(0, 1fr);
		}
		.wide,
		th:nth-child(5),
		th:nth-child(6),
		th:nth-child(7),
		td:nth-child(5),
		td:nth-child(6),
		td:nth-child(7) {
			display: none;
		}
	}
</style>
````

Create `frontend/src/routes/trainer/[pib]/+page.svelte`:

````svelte
<script lang="ts">
	// A trainer card (canvas ProfileDesk, ProfilePhone): who, where, the Score and its parts, the
	// party and badges, and the latest Points.
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { ago } from '#lib/alerts.ts';
	import { gameName, initials, played, sideName } from '#lib/names.ts';
	import { badgeList, bars, sourceLabel, tierColour, whereLine } from '#lib/score.ts';

	const card = $derived(brain.trainer(Number(page.params.pib)));
	let tab = $state<'party' | 'badges'>('party');
	const now = Date.now();
</script>

<main>
	{#await card then c}
		<div class="card" data-side={c.side}>
			<header>
				<span class="avatar">{initials(c.name)}</span>
				<div class="name">
					<h1>{c.name}</h1>
					<p>{sideName[c.side]} · {gameName[c.game]} · #{c.rank}</p>
					<p><b>{c.title}</b> · grade {c.grade}</p>
					<small class="muted">{whereLine(c.where, now)}</small>
				</div>
				<div class="total"><span class="num">{c.score}</span><small>of 1000</small></div>
			</header>

			<div class="tiles">
				<div><span class="num">{c.points}</span><small>Points</small></div>
				<div><span class="num">{c.badges}</span><small>Badges</small></div>
				<div><span class="num">{c.dex}</span><small>Dex</small></div>
				<div><span class="num">{c.turf.toFixed(0)}</span><small>Turf</small></div>
				<div><span class="num">{played(c.playSeconds)}</span><small>Play time</small></div>
			</div>

			<section>
				<div class="parts" aria-label="The Score's parts">
					{#each bars(c.parts) as b (b.key)}<span class={b.key} style:width="{b.width}%" title="{b.label} {b.value} of {b.max}"></span>{/each}
				</div>
				<ul class="legend">
					{#each bars(c.parts) as b (b.key)}<li><i class={b.key}></i>{b.label} <span class="num">{b.value}</span>/{b.max}</li>{/each}
				</ul>
			</section>

			<div class="cols">
				<section>
					<div class="tabs" role="tablist">
						<button role="tab" class="pill" aria-selected={tab === 'party'} onclick={() => (tab = 'party')}>Party</button>
						<button role="tab" class="pill" aria-selected={tab === 'badges'} onclick={() => (tab = 'badges')}>Badges</button>
					</div>
					{#if tab === 'party'}
						<div class="party">
							{#each c.party as m, i (i)}
								<div class="mon">
									<span class="tier" style:background={tierColour[m.tier]}>{m.tier}</span>
									<b class="num">No. {m.dex}</b>
									<small>Lv {m.level}</small>
								</div>
							{:else}
								<p class="muted">No Pokémon yet.</p>
							{/each}
						</div>
					{:else}
						<div class="badges">
							{#each badgeList(c.badgeFlags) as got, i (i)}<span class="badge" class:got>{i + 1}</span>{/each}
						</div>
						{#if c.hallOfFame}<p>In the Hall of Fame.</p>{/if}
					{/if}
				</section>

				<section>
					<h2>Recent points</h2>
					<ul class="recent">
						{#each c.recent as p, i (i)}
							<li><span>{sourceLabel(p.source)}</span><span class="num">+{p.points}</span><small class="muted">{ago(p.at, now)}</small></li>
						{:else}
							<li class="muted">None yet.</li>
						{/each}
					</ul>
				</section>
			</div>
		</div>
	{:catch e}
		{#if e instanceof brain.ApiError && e.status === 404}
			<p class="muted">No trainer card yet: it appears with the first report from the game.</p>
		{:else}
			<p class="down" role="alert">{e.message}</p>
		{/if}
	{/await}
</main>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	p {
		margin: 0;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1.5rem;
	}
	.avatar {
		width: 88px;
		height: 88px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 2rem;
		font-weight: 700;
	}
	.name {
		flex: 1;
		min-width: 14rem;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.name h1 {
		margin: 0;
	}
	.name p {
		color: var(--accent-tint);
	}
	.total {
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	.total .num {
		font-size: 3rem;
		color: var(--accent);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(7rem, 1fr));
		gap: 0.75rem;
	}
	.tiles div {
		padding: 0.9rem;
		border-radius: 14px;
		background: var(--surface);
		display: flex;
		flex-direction: column;
	}
	.tiles .num {
		font-size: 1.5rem;
	}
	.tiles small {
		color: var(--muted);
	}
	.parts {
		display: flex;
		height: 14px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--surface);
	}
	.story {
		background: var(--accent);
	}
	.pokedex {
		background: #7fd18b;
	}
	.team {
		background: #f2c94c;
	}
	.keyItems {
		background: #7fb5e6;
	}
	.side {
		background: #b48cff;
	}
	.rarities {
		background: #ff7ac6;
	}
	.legend {
		list-style: none;
		margin: 0.75rem 0 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.25rem;
		font-size: 0.85rem;
	}
	.legend i {
		display: inline-block;
		width: 10px;
		height: 10px;
		margin-right: 6px;
		border-radius: 50%;
	}
	.cols {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		gap: 1.5rem;
	}
	.tabs {
		display: flex;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
	.tabs button[aria-selected='true'] {
		background: var(--text);
		color: var(--bg);
	}
	.party {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.mon {
		padding: 0.75rem;
		border-radius: 14px;
		background: var(--surface);
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.tier {
		align-self: flex-start;
		padding: 0 0.5rem;
		border-radius: 6px;
		color: var(--bg);
		font-weight: 700;
		font-size: 0.8rem;
	}
	.badges {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
	.badge {
		width: 40px;
		height: 40px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--surface);
		color: var(--muted);
	}
	.badge.got {
		background: var(--accent);
		color: var(--accent-ink);
	}
	.recent {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.recent li {
		display: grid;
		grid-template-columns: 1fr auto 3rem;
		gap: 0.75rem;
		padding: 0.5rem 0;
		border-top: 1px solid var(--rule);
	}
	.recent small {
		text-align: right;
	}
	@media (max-width: 767px) {
		.cols {
			grid-template-columns: minmax(0, 1fr);
		}
		.party {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
````

Modify `frontend/src/routes/+layout.svelte` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/frontend/src/routes/+layout.svelte b/frontend/src/routes/+layout.svelte
index 62e4e43..cc73dae 100644
--- a/frontend/src/routes/+layout.svelte
+++ b/frontend/src/routes/+layout.svelte
@@ -38,6 +38,7 @@
 		{ href: '/play', label: 'Play', d: icons.play },
 		{ href: '/turf', label: 'Turf', d: icons.turf },
 		{ href: '/team', label: 'Team', d: icons.team },
+		{ href: '/scoreboard', label: 'Scores', d: icons.scores },
 		{ href: '/alerts', label: 'Alerts', d: icons.bell },
 		{ href: '/settings', label: 'Settings', d: icons.settings },
 		...(pib?.role === 'admin' ? [{ href: '/admin', label: 'Admin', d: icons.admin }] : [])
@@ -61,7 +62,7 @@
 			>{@render icon(it.d)}<span>{it.label}</span>{#if it.href === '/alerts' && live.unread}<b class="badge">{badge(live.unread)}</b>{/if}</a
 		>
 	{/each}
-	<!-- ponytail: Scores, Dex, Club and Live get their slots with their items; no empty buttons until then. Chat lives on /play. -->
+	<!-- ponytail: Dex, Club and Live get their slots with their items; no empty buttons until then. Chat lives on /play. -->
 {/snippet}
 
 {#snippet wordmark()}
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd frontend && npm run check && npm test && npm run build`

Expected: `0 ERRORS 0 WARNINGS`; tests pass; `Wrote site to "build"`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/routes
git commit -m "frontend: scoreboard and trainer card"
```

---

### Task 7: gen3, the Score's events

**Files:**
- Modify: `backend/internal/gen3/diff.go`
- Test: `backend/internal/gen3/diff_test.go` (create)

**Interfaces:**
- Consumes: Task 5's snapshot fields.
- Produces: `Diff` events (data keys exact; numbers become float64 after JSON):
  - `seen {dex}`, `hatch {personality, dex}`, `evolve {personality, dex}`, `ribbon {personality, category, rank}` (one per rank gained), `shiny {personality}`, `e4 {member}`, `champion {}`, `tower {mode, from, to}`, `frontier {symbol}`, `base {}`, `berry {tree, action: "plant" | "pick"}`
  - `level` gains `from` and `personality`

- [ ] **Step 1: Write the failing test**

Create `backend/internal/gen3/diff_test.go`:

````go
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
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 ./internal/gen3 -run TestDiffScore`

Expected: FAIL: `TestDiffScore` lists the missing events (`seen`, `hatch`, ...).

- [ ] **Step 3: Implement**

Modify `backend/internal/gen3/diff.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/gen3/diff.go b/backend/internal/gen3/diff.go
index ea638b1..09c0962 100644
--- a/backend/internal/gen3/diff.go
+++ b/backend/internal/gen3/diff.go
@@ -1,7 +1,11 @@
 package gen3
 
+import "slices"
+
 type Event struct {
-	Kind string         `json:"kind"` // badge, catch, catch_any, trainer, blackout, level, faint, map
+	// badge, catch, catch_any, trainer, blackout, level, faint, map; for the Score: seen, evolve,
+	// hatch, shiny, e4, champion, ribbon, tower, frontier, base, berry
+	Kind string         `json:"kind"`
 	Data map[string]any `json:"data"`
 }
 
@@ -18,6 +22,11 @@ func Diff(prev, cur Snapshot) []Event {
 			ev = append(ev, Event{"catch", map[string]any{"dex": i + 1}})
 		}
 	}
+	for i := range len(cur.Seen) * 8 {
+		if cur.Seen[i/8]>>(i%8)&1 == 1 && prev.Seen[i/8]>>(i%8)&1 == 0 {
+			ev = append(ev, Event{"seen", map[string]any{"dex": i + 1}})
+		}
+	}
 	before := map[uint32]Mon{}
 	for _, m := range prev.Party {
 		before[m.Personality] = m
@@ -27,13 +36,60 @@ func Diff(prev, cur Snapshot) []Event {
 		if !ok || m.Egg {
 			continue
 		}
+		if p.Egg {
+			ev = append(ev, Event{"hatch", map[string]any{"personality": m.Personality, "dex": m.Dex}})
+			continue
+		}
 		if m.Level > p.Level {
-			ev = append(ev, Event{"level", map[string]any{"species": m.Species, "level": m.Level}})
+			ev = append(ev, Event{"level", map[string]any{"species": m.Species, "level": m.Level, "from": p.Level, "personality": m.Personality}})
+		}
+		if m.Species != p.Species {
+			ev = append(ev, Event{"evolve", map[string]any{"personality": m.Personality, "dex": m.Dex}})
+		}
+		for c := range 5 {
+			for r := p.Rank(c) + 1; r <= m.Rank(c); r++ {
+				ev = append(ev, Event{"ribbon", map[string]any{"personality": m.Personality, "category": c, "rank": r}})
+			}
 		}
 		if m.HP == 0 && p.HP > 0 {
 			ev = append(ev, Event{"faint", map[string]any{"species": m.Species}})
 		}
 	}
+	for _, pid := range cur.Shinies {
+		if !slices.Contains(prev.Shinies, pid) {
+			ev = append(ev, Event{"shiny", map[string]any{"personality": pid}})
+		}
+	}
+	for i := range 4 {
+		if cur.EliteFour&^prev.EliteFour&(1<<i) != 0 {
+			ev = append(ev, Event{"e4", map[string]any{"member": i + 1}})
+		}
+	}
+	if cur.GameClear && !prev.GameClear {
+		ev = append(ev, Event{"champion", map[string]any{}})
+	}
+	for mode, to := range cur.Tower {
+		if to > prev.Tower[mode] {
+			ev = append(ev, Event{"tower", map[string]any{"mode": mode, "from": prev.Tower[mode], "to": to}})
+		}
+	}
+	for i := range 14 {
+		if cur.Symbols&^prev.Symbols&(1<<i) != 0 {
+			ev = append(ev, Event{"frontier", map[string]any{"symbol": i}})
+		}
+	}
+	if cur.SecretBase && !prev.SecretBase {
+		ev = append(ev, Event{"base", map[string]any{}})
+	}
+	// ponytail: an unpicked tree that dies of old age (berries to nothing) reads as a pick.
+	for i := range min(len(prev.Berries), len(cur.Berries)) {
+		switch {
+		case prev.Berries[i] == 0 && cur.Berries[i] == 1:
+			ev = append(ev, Event{"berry", map[string]any{"tree": i, "action": "plant"}})
+		case prev.Berries[i] == 5 && cur.Berries[i] == 0:
+			ev = append(ev, Event{"berry", map[string]any{"tree": i, "action": "pick"}})
+		}
+	}
 	if cur.Captures > prev.Captures {
 		ev = append(ev, Event{"catch_any", map[string]any{"n": cur.Captures - prev.Captures}})
 	}
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go test -count=1 ./internal/gen3`

Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3
git commit -m "gen3: the Score's events"
```

---

### Task 8: score, tiers, parts, titles and awards (pure)

**Files:**
- Create: `backend/internal/score/parts.go`, `backend/internal/score/awards.go`
- Test: `backend/internal/score/parts_test.go`

**Interfaces:**
- Consumes: Tasks 1, 5, 7 (`HoennDex`, `KeyItems`, the snapshot fields, the event data).
- Produces:
  - `type Tier struct{ Letter string; Pts int }`, `type Tiers [387]Tier`, `func NewTiers(bst [387]int) Tiers`, `func (t *Tiers) Of(dex uint16) Tier`, `func (t *Tiers) Legendary(dex uint16) bool`
  - `type Parts struct{ Story, Pokedex, Team, KeyItems, Side, Rarities int }`, `Total() int`, `Best(q Parts) Parts`
  - `func Of(s gen3.Snapshot, g gen3.Game, t *Tiers, planted bool) Parts`, `func FullDex(s gen3.Snapshot) bool`, `func Title(total int, hof, fullDex bool) (name, grade string)`
  - `type Award struct{ Source string; Ref int64; Points int }`, `func Awards(cur gen3.Snapshot, events []gen3.Event, t *Tiers, day int64) []Award`, `num(v any) int64`

- [ ] **Step 1: Write the failing test**

Create `backend/internal/score/parts_test.go`:

````go
package score

import (
	"fmt"
	"slices"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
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
		ev("catch_any", "n", uint32(2)), ev("badge", "badge", 3), ev("e4", "member", 2), ev("champion"),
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
		"catch_any 40 1", "catch_any 39 1", "badge 3 50", "first_badge 3 100", "e4 2 25", "champion 0 200",
		"first_champion 0 300", "trainer 77 2", "level 9025 5", "level 9050 10", "evolve 9254 14", "hatch 5 10",
		"shiny 5 100", "ribbon 914 40", "tower 1007 10", "tower 1021 30", "frontier 3 100", "frontier 4 50",
		"base 0 10", "plant 20000007 1", "pick 20000008 1",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("awards:\n%v\nwant:\n%v", got, want)
	}
}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 ./internal/score`

Expected: FAIL, build failed: `undefined: score.NewTiers` ...

- [ ] **Step 3: Implement**

Create `backend/internal/score/parts.go`:

````go
package score

import (
	"math/bits"
	"slices"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Tier is a species' rank and what it is worth: v2's Power Rating (PowerRating.java), over the 386.
type Tier struct {
	Letter string `json:"tier"`
	Pts    int    `json:"-"`
}

var tierPts = map[string]int{"S+": 100, "M": 100, "S": 85, "A": 70, "B": 45, "C": 30, "D": 20, "E": 10, "F": 5}

var (
	titans    = []uint16{150, 249, 250, 382, 383, 384}                          // S+: Mewtwo, Lugia, Ho-Oh, Kyogre, Groudon, Rayquaza
	mythicals = []uint16{151, 251, 385, 386}                                    // M: Mew, Celebi, Jirachi, Deoxys
	legends   = []uint16{144, 145, 146, 243, 244, 245, 377, 378, 379, 380, 381} // S: the birds, the beasts, the Regis, Latias, Latios
)

// adjusted moves the few species whose base-stat total misjudges them in play.
var adjusted = map[uint16]string{
	289: "B", // Slaking: 670, but Truant has it act every other turn
	184: "B", // Azumarill: 420, but Huge Power doubles its Attack
	308: "B", // Medicham: 410, but Pure Power doubles its Attack
	292: "C", // Shedinja: 236, but Wonder Guard walls whatever cannot hit it super effectively
}

// Tiers is each National Dex species' tier, by dex number (0 unused).
type Tiers [387]Tier

// NewTiers ranks species by their base-stat totals (gen3.BaseTotals, index = dex). A total of 0 (no
// cartridge read yet) counts F; the legends are theirs whatever the totals.
func NewTiers(bst [387]int) Tiers {
	var t Tiers
	for dex := uint16(1); dex <= 386; dex++ {
		b := bst[dex]
		l := "F"
		switch {
		case slices.Contains(titans, dex):
			l = "S+"
		case slices.Contains(mythicals, dex):
			l = "M"
		case slices.Contains(legends, dex):
			l = "S"
		case adjusted[dex] != "":
			l = adjusted[dex]
		case b >= 525:
			l = "A"
		case b >= 480:
			l = "B"
		case b >= 420:
			l = "C"
		case b >= 340:
			l = "D"
		case b >= 300:
			l = "E"
		}
		t[dex] = Tier{l, tierPts[l]}
	}
	return t
}

// Of is dex's tier; an unknown species is F.
func (t *Tiers) Of(dex uint16) Tier {
	if dex == 0 || dex > 386 {
		return Tier{"F", 5}
	}
	return t[dex]
}

// Legendary is S+, M or S.
func (t *Tiers) Legendary(dex uint16) bool {
	l := t.Of(dex).Letter
	return l == "S+" || l == "M" || l == "S"
}

// Parts is a Trainer Score, part by part (spec "Trainer Score"); each is kept at its best.
type Parts struct {
	Story    int `json:"story"`    // 200
	Pokedex  int `json:"pokedex"`  // 400
	Team     int `json:"team"`     // 150
	KeyItems int `json:"keyItems"` // 100
	Side     int `json:"side"`     // 100
	Rarities int `json:"rarities"` // 50
}

func (p Parts) Total() int { return p.Story + p.Pokedex + p.Team + p.KeyItems + p.Side + p.Rarities }

// Best is each part at the better of p and q.
func (p Parts) Best(q Parts) Parts {
	return Parts{max(p.Story, q.Story), max(p.Pokedex, q.Pokedex), max(p.Team, q.Team),
		max(p.KeyItems, q.KeyItems), max(p.Side, q.Side), max(p.Rarities, q.Rarities)}
}

func has(set [52]byte, dex uint16) bool { return dex >= 1 && set[(dex-1)/8]>>((dex-1)%8)&1 == 1 }

// Of is the Score's parts as one read of a game of g shows them; planted: the Pib ever planted a
// berry (the ledger knows, the game does not). Integer maths, each part rounded down (v2).
func Of(s gen3.Snapshot, g gen3.Game, t *Tiers, planted bool) Parts {
	var p Parts
	p.Story = 15 * bits.OnesCount8(s.Badges)
	if s.GameClear {
		p.Story += 50
	}
	if s.NationalDex {
		p.Story += 30
	}

	// Pokédex: each Hoenn species weighs its tier; caught counts 9, seen (caught included) 1.
	num, den := 0, 0
	for _, d := range gen3.HoennDex {
		pts := t.Of(d).Pts
		if t.Of(d).Letter != "M" {
			den += 10 * pts
		}
		if has(s.Owned, d) {
			num += 9 * pts
		}
		if has(s.Seen, d) || has(s.Owned, d) {
			num += pts
		}
	}
	p.Pokedex = min(400, 400*num/den)

	// Team: the party's best six by tier × level, against six level-100 Titans.
	var team []int
	for _, m := range s.Party {
		if !m.Egg {
			team = append(team, t.Of(m.Dex).Pts*int(m.Level))
		}
	}
	slices.SortFunc(team, func(a, b int) int { return b - a })
	sum := 0
	for _, v := range team[:min(6, len(team))] {
		sum += v
	}
	p.Team = min(150, sum*150/60_000)

	list := gen3.KeyItems(g)
	held := map[uint16]bool{}
	for _, id := range s.KeyItems {
		if slices.Contains(list, id) {
			held[id] = true
		}
	}
	p.KeyItems = 6 * bits.OnesCount8(s.HMs)
	if len(list) > 0 {
		p.KeyItems += 52 * len(held) / len(list)
	}

	tower := 0
	switch best := max(s.Tower[0], s.Tower[1]); {
	case best >= 49:
		tower = 30
	case best >= 21:
		tower = 20
	case best >= 7:
		tower = 10
	}
	if g == gen3.Emerald { // the Frontier counts through the same slot
		tower = max(tower, min(30, 10*bits.OnesCount16(s.Symbols)))
	}
	p.Side = min(50, 2*s.Contest) + tower
	if s.SecretBase {
		p.Side += 10
	}
	if planted {
		p.Side += 10
	}

	legendary := 0
	for d := uint16(1); d <= 386; d++ {
		if has(s.Held, d) && t.Legendary(d) {
			legendary++
		}
	}
	p.Rarities = min(30, 10*len(s.Shinies)) + min(20, 2*legendary)
	return p
}

// FullDex is the Hoenn Dex caught as the game's diploma counts it: its 200 species, Jirachi and
// Deoxys not needed.
func FullDex(s gen3.Snapshot) bool {
	for _, d := range gen3.HoennDex[:200] {
		if !has(s.Owned, d) {
			return false
		}
	}
	return true
}

var titles = []struct {
	floor        int
	name, grade  string
	hof, fullDex bool
}{
	{920, "Pokémon Master", "S+", true, true},
	{800, "Sky Pillar Legend", "S", true, false},
	{600, "Champion", "A", true, false},
	{450, "Elite Four", "B", false, false},
	{300, "Gym Leader", "C", false, false},
	{200, "Ace Trainer", "D", false, false},
	{100, "Bug Catcher", "E", false, false},
	{0, "Youngster", "F", false, false},
}

// Title is the highest title a total reaches whose requirements are met: Champion and above need
// the Hall of Fame, Pokémon Master the Hoenn Dex too.
func Title(total int, hof, fullDex bool) (name, grade string) {
	for _, t := range titles {
		if total >= t.floor && (hof || !t.hof) && (fullDex || !t.fullDex) {
			return t.name, t.grade
		}
	}
	return "Youngster", "F"
}
````

Create `backend/internal/score/awards.go`:

````go
package score

import (
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Award is a Points row an event earns, before the ledger's caps. (source, ref) is paid once per
// Pib; a first_* source once on the whole server.
type Award struct {
	Source string `json:"source"`
	Ref    int64  `json:"ref"`
	Points int    `json:"points"`
}

var (
	levelPts  = []struct{ at, pts int64 }{{25, 5}, {50, 10}, {75, 25}, {100, 50}}
	ribbonPts = []int{5, 10, 20, 40} // Normal, Super, Hyper, Master
	towerPts  = []struct{ at, pts int64 }{{7, 10}, {21, 30}, {49, 100}}
)

// Awards is what a report's events earn (spec "Points"). cur is the report's snapshot (a repeat
// catch's ref is the capture count it reached); day numbers the turf day (a berry tree pays once a
// day).
func Awards(cur gen3.Snapshot, events []gen3.Event, t *Tiers, day int64) []Award {
	var out []Award
	add := func(source string, ref, pts int64) { out = append(out, Award{source, ref, int(pts)}) }
	for _, e := range events {
		d := func(k string) int64 { return num(e.Data[k]) }
		switch e.Kind {
		case "seen":
			add("seen", d("dex"), int64(t.Of(uint16(d("dex"))).Pts/5))
		case "catch":
			dex := uint16(d("dex"))
			pts := int64(t.Of(dex).Pts)
			if t.Legendary(dex) {
				add("catch", int64(dex), 2*pts)
			} else {
				add("catch", int64(dex), pts)
			}
			add("first_catch", int64(dex), pts)
		case "catch_any":
			for i := range d("n") {
				add("catch_any", int64(cur.Captures)-i, 1)
			}
		case "badge":
			add("badge", d("badge"), 50)
			add("first_badge", d("badge"), 100)
		case "e4":
			add("e4", d("member"), 25)
		case "champion":
			add("champion", 0, 200)
			add("first_champion", 0, 300)
		case "trainer":
			add("trainer", d("trainer"), 2)
		case "level":
			for _, l := range levelPts {
				if d("from") < l.at && d("level") >= l.at {
					add("level", d("personality")*1000+l.at, l.pts)
				}
			}
		case "evolve":
			add("evolve", d("personality")*1000+d("dex"), int64(t.Of(uint16(d("dex"))).Pts/5))
		case "hatch":
			add("hatch", d("personality"), 10)
		case "shiny":
			add("shiny", d("personality"), 100)
		case "ribbon":
			if r := d("rank"); r >= 1 && r <= 4 {
				add("ribbon", d("personality")*100+d("category")*10+r, int64(ribbonPts[r-1]))
			}
		case "tower":
			for _, s := range towerPts {
				if d("from") < s.at && d("to") >= s.at {
					add("tower", d("mode")*1000+s.at, s.pts)
				}
			}
		case "frontier":
			pts := int64(50) // silver
			if d("symbol")%2 == 1 {
				pts = 100 // gold
			}
			add("frontier", d("symbol"), pts)
		case "base":
			add("base", 0, 10)
		case "berry":
			if a, _ := e.Data["action"].(string); a == "plant" || a == "pick" {
				add(a, day*1000+d("tree"), 1)
			}
		}
	}
	return out
}

// num reads a number from an event's data as Diff wrote it or as JSON brought it back (float64).
func num(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int8:
		return int64(n)
	case int16:
		return int64(n)
	case int32:
		return int64(n)
	case int64:
		return n
	case uint8:
		return int64(n)
	case uint16:
		return int64(n)
	case uint32:
		return int64(n)
	case uint64:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go test -count=1 ./internal/score`

Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/score
git commit -m "score: tiers, parts, titles, awards"
```

---

### Task 9: score, the service, migration 0011 and the HTTP side

**Files:**
- Create: `backend/migrations/0011_score_points.sql`, `backend/internal/score/score.go`, `backend/internal/score/board.go`, `backend/internal/score/http.go`
- Modify: `backend/internal/arch_test.go` (the `score` row)
- Test: `backend/internal/score/score_test.go`

**Interfaces:**
- Consumes: Task 8; `runs.Service.ByID`, `runs.Run`, `runs.Side`; `pibs.Service.All`; `gen3.ZoneOf`, `gen3.Zones`; `web.JSON`, `web.Error`.
- Produces:
  - `func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service`; fields `Now`, `DayStart func(time.Time) time.Time`, `BaseTotals func(ctx) ([387]int, bool)`, `TurfOf func(ctx) (map[int64]float64, error)`, `Online func(pib int64) bool`, `OnTitle func(pib int64, title, grade string)`
  - `func (s *Service) Record(ctx, runID int64, snap gen3.Snapshot, events []gen3.Event) error`
  - `func (s *Service) Totals(ctx) (map[int64]int, error)`, `Board(ctx, side runs.Side, sort string) ([]Row, error)`, `Card(ctx, pib int64) (Card, error)`; `ErrNoScore`, `ErrBadSort`, `ErrBadSide`, `Sorts`, `Titled(side, title)`
  - `type Handlers struct{ S *Service }` with `Board` and `Card` (`r.PathValue("pib")`)

- [ ] **Step 1: Write the failing test**

Create `backend/internal/score/score_test.go`:

````go
package score_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type world struct {
	db   *pgxpool.Pool
	s    *score.Service
	ps   *pibs.Service
	rs   *runs.Service
	runs map[string]runs.Run // by name
}

// newWorld has Pibs a (Ruby, Magma), b (Sapphire, Aqua) and c (Emerald, Magma), one run each.
func newWorld(t *testing.T) world {
	t.Helper()
	ctx := context.Background()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"ruby", "sapphire", "emerald"} {
		if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ($1, '1.0', $1)", g); err != nil {
			t.Fatal(err)
		}
	}
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	rs.Strength = func(context.Context) (map[runs.Side]float64, error) {
		return map[runs.Side]float64{runs.Magma: 1, runs.Aqua: 1}, nil
	}
	w := world{db: db, s: score.New(db, rs, ps), ps: ps, rs: rs, runs: map[string]runs.Run{}}
	for _, p := range []struct {
		name string
		side runs.Side
		game carts.Game
	}{{"a", runs.Magma, carts.GameRuby}, {"b", runs.Aqua, carts.GameSapphire}, {"c", runs.Magma, carts.GameEmerald}} {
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

func ev(kind string, data map[string]any) gen3.Event { return gen3.Event{Kind: kind, Data: data} }

func (w world) record(t *testing.T, name string, snap gen3.Snapshot, events ...gen3.Event) {
	t.Helper()
	if err := w.s.Record(context.Background(), w.runs[name].ID, snap, events); err != nil {
		t.Fatal(err)
	}
}

func (w world) points(t *testing.T, name string) int {
	t.Helper()
	var n int
	if err := w.db.QueryRow(context.Background(), "SELECT coalesce(sum(points), 0) FROM trainer_points WHERE pib_id = $1",
		w.runs[name].PibID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRecordPoints(t *testing.T) {
	w := newWorld(t)
	// Badge 1: 50, and 100 for the server's first. b's Badge 1 is no first.
	w.record(t, "a", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0}))
	w.record(t, "a", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0})) // paid once
	w.record(t, "b", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0}))
	if a, b := w.points(t, "a"), w.points(t, "b"); a != 150 || b != 50 {
		t.Errorf("badge points a %d b %d, want 150 50", a, b)
	}

	// Repeat catches: 20 a day.
	for i := 1; i <= 3; i++ {
		w.record(t, "b", gen3.Snapshot{Captures: uint32(8 * i)}, ev("catch_any", map[string]any{"n": 8.0}))
	}
	if b := w.points(t, "b"); b != 50+20 {
		t.Errorf("b has %d points, want 70: catch_any caps at 20 a day", b)
	}
	w.s.Now = func() time.Time { return time.Now().Add(24 * time.Hour) } // the next day
	w.record(t, "b", gen3.Snapshot{Captures: 30}, ev("catch_any", map[string]any{"n": 6.0}))
	if b := w.points(t, "b"); b != 76 {
		t.Errorf("b has %d points the next day, want 76", b)
	}
	w.s.Now = time.Now

	// Emerald's Tower and Frontier: 280 ever. Ruby's Tower: no cap.
	for m := range 3 {
		w.record(t, "c", gen3.Snapshot{}, ev("tower", map[string]any{"mode": float64(m), "from": 0.0, "to": 50.0}))
	}
	if c := w.points(t, "c"); c != 280 {
		t.Errorf("c has %d points, want 280", c)
	}
	w.record(t, "a", gen3.Snapshot{}, ev("tower", map[string]any{"mode": 0.0, "from": 0.0, "to": 50.0}),
		ev("tower", map[string]any{"mode": 1.0, "from": 0.0, "to": 50.0}), ev("tower", map[string]any{"mode": 2.0, "from": 0.0, "to": 50.0}))
	if a := w.points(t, "a"); a != 150+3*140 {
		t.Errorf("a has %d points, want 570", a)
	}

	// A torn report (11 of a kind) pays nothing.
	var torn []gen3.Event
	for i := range 11 {
		torn = append(torn, ev("trainer", map[string]any{"trainer": float64(i)}))
	}
	w.record(t, "b", gen3.Snapshot{}, torn...)
	if b := w.points(t, "b"); b != 76 {
		t.Errorf("a torn report paid: b has %d", b)
	}
}

func TestRecordScore(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	var told []string
	w.s.OnTitle = func(pib int64, title, grade string) { told = append(told, title+" "+grade) }

	w.record(t, "a", gen3.Snapshot{})
	if len(told) != 0 {
		t.Errorf("the first report told %v", told)
	}
	// Every badge and the Hall of Fame: Story 170, a new title.
	w.record(t, "a", gen3.Snapshot{Badges: 0xFF, GameClear: true, PlayHours: 2})
	// A worse report later keeps the best.
	w.record(t, "a", gen3.Snapshot{PlayHours: 3})
	board, err := w.s.Board(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(board) != 1 || board[0].Score != 170 || board[0].Badges != 0 || board[0].PlaySeconds != 3*3600 {
		t.Fatalf("board = %+v", board)
	}
	name, grade := score.Title(board[0].Score, true, false)
	if want := "Magma " + name + " " + grade; len(told) != 1 || told[0] != want {
		t.Errorf("told %v, want [%s]", told, want)
	}
	if board[0].Title != "Magma "+name {
		t.Errorf("title %q", board[0].Title)
	}

	// An archived run's reports change nothing.
	if _, err := w.db.Exec(ctx, "UPDATE runs SET active = false WHERE id = $1", w.runs["b"].ID); err != nil {
		t.Fatal(err)
	}
	w.record(t, "b", gen3.Snapshot{Badges: 1}, ev("badge", map[string]any{"badge": 1.0}))
	if b := w.points(t, "b"); b != 0 {
		t.Errorf("an archived run earned %d", b)
	}
}

func TestBoard(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.s.Online = func(pib int64) bool { return pib == w.runs["c"].PibID }
	w.s.TurfOf = func(context.Context) (map[int64]float64, error) {
		return map[int64]float64{w.runs["a"].PibID: 9}, nil
	}
	// a: Score 30 (two badges), no Points. b: the same Score, Points 50, so b is first. c: Score 0.
	w.record(t, "a", gen3.Snapshot{Badges: 3, MapGroup: 0, MapNum: 9})
	w.record(t, "b", gen3.Snapshot{Badges: 3, Party: []gen3.Mon{{Species: 1, Dex: 1, Level: 5}, {Egg: true}}},
		ev("trainer", map[string]any{"trainer": 1.0}))
	w.record(t, "c", gen3.Snapshot{PlayHours: 9})

	rank := func(side runs.Side, sort string) []string {
		t.Helper()
		rows, err := w.s.Board(ctx, side, sort)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rows {
			out = append(out, r.Name)
		}
		return out
	}
	for _, c := range []struct {
		side runs.Side
		sort string
		want string
	}{
		{"", "score", "[b a c]"}, {"", "time", "[c a b]"}, {"", "turf", "[a b c]"},
		{runs.Magma, "", "[a c]"}, {runs.Aqua, "badges", "[b]"},
	} {
		if got := rank(c.side, c.sort); fmtList(got) != c.want {
			t.Errorf("Board(%q, %q) = %v, want %s", c.side, c.sort, got, c.want)
		}
	}
	if _, err := w.s.Board(ctx, "rocket", ""); !errors.Is(err, score.ErrBadSide) {
		t.Errorf("bad side: %v", err)
	}
	if _, err := w.s.Board(ctx, "", "luck"); !errors.Is(err, score.ErrBadSort) {
		t.Errorf("bad sort: %v", err)
	}

	card, err := w.s.Card(ctx, w.runs["b"].PibID)
	if err != nil {
		t.Fatal(err)
	}
	if card.Rank != 1 || card.Points != 2 || card.Game != "sapphire" || card.BadgeFlags != 3 || card.Parts.Story != 30 ||
		len(card.Party) != 1 || card.Party[0].Tier == "" || len(card.Recent) != 1 || card.Recent[0].Source != "trainer" {
		t.Errorf("card = %+v", card)
	}
	if card.Where.Online {
		t.Error("b is not online")
	}
	a, _ := w.s.Card(ctx, w.runs["a"].PibID)
	if a.Where.Zone != "Littleroot Town" {
		t.Errorf("a is at %q", a.Where.Zone)
	}
	if _, err := w.s.Card(ctx, 999); !errors.Is(err, score.ErrNoScore) {
		t.Errorf("no card: %v", err)
	}
}

func fmtList(s []string) string {
	out := "["
	for i, x := range s {
		if i > 0 {
			out += " "
		}
		out += x
	}
	return out + "]"
}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 ./internal/score -run "TestRecord|TestBoard"`

Expected: FAIL, build failed: `undefined: score.New`.

- [ ] **Step 3: Implement**

Create `backend/migrations/0011_score_points.sql`:

````sql
-- Trainer Score (4a). One row per run (only active runs get one): every part at its best ever, the
-- total and the title it gives, the title's requirements once met, when the total last rose (the
-- ranking's tie-break), and what the scoreboard shows from the latest report.
CREATE TABLE scores (
    run_id       bigint PRIMARY KEY REFERENCES runs (id),
    pib_id       bigint NOT NULL REFERENCES pibs (id),
    team_side    text NOT NULL, -- the run's side: magma or aqua
    story        int NOT NULL,
    pokedex      int NOT NULL,
    team         int NOT NULL,
    key_items    int NOT NULL,
    side_quests  int NOT NULL, -- the Side part
    rarities     int NOT NULL,
    total        int NOT NULL,
    title        text NOT NULL,
    grade        text NOT NULL,
    hall_of_fame boolean NOT NULL,
    full_dex     boolean NOT NULL,
    reached_at   timestamptz NOT NULL,
    game         text NOT NULL,
    badges       int NOT NULL, -- bit n-1 = badge n
    dex_owned    int NOT NULL,
    play_seconds int NOT NULL,
    party        jsonb NOT NULL, -- [{dex, level}]
    map_group    int NOT NULL,
    map_num      int NOT NULL,
    updated_at   timestamptz NOT NULL
);
CREATE INDEX scores_pib ON scores (pib_id);

-- Points: one row per award, each paid once per Pib (pib_id, source, ref); a server first once on
-- the whole server. Later items (4b-4e, achievements, link) add their own sources.
CREATE TABLE trainer_points (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id bigint NOT NULL REFERENCES pibs (id),
    run_id bigint NOT NULL REFERENCES runs (id),
    source text NOT NULL,
    ref    bigint NOT NULL,
    points int NOT NULL,
    at     timestamptz NOT NULL,
    UNIQUE (pib_id, source, ref)
);
CREATE UNIQUE INDEX trainer_points_first ON trainer_points (source, ref)
    WHERE source IN ('first_catch', 'first_badge', 'first_champion');
CREATE INDEX trainer_points_pib ON trainer_points (pib_id, at);
````

Create `backend/internal/score/score.go`:

````go
// Package score owns the Trainer Score (0–1000, each part at its best ever) and Points (one row
// per award, each paid once, uncapped): the scoreboard and the trainer card. The brain's recorder
// hands it every report (Record).
package score

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

const (
	dailyCatches = 20  // repeat catches paid a day
	dailyBerries = 20  // plants and picks paid a day, together
	frontierCap  = 280 // Emerald's Tower and Frontier together: what R/S's Tower pays, 2 × (10 + 30 + 100)
	tornAt       = 10  // more of one event kind in one report is a torn memory read (turf's rule)
)

type Service struct {
	db   *pgxpool.Pool
	runs *runs.Service
	pibs *pibs.Service

	Now func() time.Time // tests set a fixed clock
	// DayStart is when the day of t began: daily caps reset then. app: turf.LastTick (the tick).
	DayStart func(t time.Time) time.Time
	// BaseTotals reads base-stat totals from a cartridge (gen3.BaseTotals); ok false while there is
	// none. Nil, or until it answers: every species F but the legends.
	BaseTotals func(ctx context.Context) ([387]int, bool)
	// TurfOf gives each Pib's turf points for their side, all time (turf.Totals). Nil: 0.
	TurfOf func(ctx context.Context) (map[int64]float64, error)
	// Online says whether a Pib has the site open (the live socket). Nil: nobody.
	Online func(pib int64) bool
	// OnTitle, if set, is told a Pib's new title ("Magma Ace Trainer") when it changes.
	OnTitle func(pib int64, title, grade string)

	mu     sync.Mutex
	tiers  *Tiers // once BaseTotals answers
	warned bool
}

func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service {
	return &Service{db: db, runs: r, pibs: p, Now: time.Now,
		DayStart: func(t time.Time) time.Time { return t.Truncate(24 * time.Hour) }}
}

// Titled is a title as Pibs see it, with the side: "Magma Ace Trainer".
func Titled(side runs.Side, title string) string {
	if side == runs.Aqua {
		return "Aqua " + title
	}
	return "Magma " + title
}

// tiersNow is the tiers from the first cartridge BaseTotals reads; until then, tiers without totals.
func (s *Service) tiersNow(ctx context.Context) *Tiers {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tiers != nil {
		return s.tiers
	}
	if s.BaseTotals != nil {
		if bst, ok := s.BaseTotals(ctx); ok {
			t := NewTiers(bst)
			s.tiers = &t
			return s.tiers
		}
	}
	if !s.warned {
		s.warned = true
		slog.Warn("score: no cartridge to read base stats from: every species counts F but the legends")
	}
	var none [387]int
	t := NewTiers(none)
	return &t
}

// torn says whether a report looks like a torn memory read: too many of one kind of event.
func torn(events []gen3.Event) bool {
	n := map[string]int{}
	for _, e := range events {
		if n[e.Kind]++; n[e.Kind] > tornAt || e.Kind == "catch_any" && num(e.Data["n"]) > tornAt {
			return true
		}
	}
	return false
}

type dot struct {
	Dex   uint16 `json:"dex"`
	Level uint8  `json:"level"`
}

// Record updates a run's Score from a report and pays its events' Points. Reports of one run must
// not be recorded concurrently (the brain's recorder is one goroutine). A report of an inactive run
// (an old console during the one-run rollout) or a torn one changes nothing.
func (s *Service) Record(ctx context.Context, runID int64, snap gen3.Snapshot, events []gen3.Event) error {
	r, err := s.runs.ByID(ctx, runID)
	if err != nil {
		return fmt.Errorf("score: %w", err)
	}
	if !r.Active {
		return nil
	}
	if torn(events) {
		slog.Warn("score: report dropped as a torn read", "run", runID, "events", len(events))
		return nil
	}
	t := s.tiersNow(ctx)
	now := s.Now()
	day := s.DayStart(now)
	game := gen3.Game(r.Game)
	awards := Awards(snap, events, t, day.Unix()/86400)
	party := []dot{}
	for _, m := range snap.Party {
		if !m.Egg {
			party = append(party, dot{m.Dex, m.Level})
		}
	}
	pj, err := json.Marshal(party)
	if err != nil {
		return err
	}
	var was, title, grade string
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// One Pib at a time: caps are read and paid under it. Namespace 5 (turf's Earn is 3).
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(5, $1)", int32(r.PibID)); err != nil {
			return err
		}
		if err := pay(ctx, tx, r, awards, day, now); err != nil {
			return err
		}
		var planted bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM trainer_points WHERE pib_id = $1 AND source = 'plant')",
			r.PibID).Scan(&planted); err != nil {
			return err
		}
		var old Parts
		var hof, full bool
		err := tx.QueryRow(ctx, `SELECT story, pokedex, team, key_items, side_quests, rarities, title, hall_of_fame, full_dex
			FROM scores WHERE run_id = $1`, r.ID).Scan(&old.Story, &old.Pokedex, &old.Team, &old.KeyItems, &old.Side,
			&old.Rarities, &was, &hof, &full)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		best := old.Best(Of(snap, game, t, planted))
		hof, full = hof || snap.GameClear, full || FullDex(snap)
		title, grade = Title(best.Total(), hof, full)
		_, err = tx.Exec(ctx, `INSERT INTO scores (run_id, pib_id, team_side, story, pokedex, team, key_items, side_quests, rarities, total,
				title, grade, hall_of_fame, full_dex, reached_at, game, badges, dex_owned, play_seconds, party, map_group, map_num, updated_at)
			VALUES ($1, $2, $22, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $14)
			ON CONFLICT (run_id) DO UPDATE SET story = EXCLUDED.story, pokedex = EXCLUDED.pokedex, team = EXCLUDED.team,
				key_items = EXCLUDED.key_items, side_quests = EXCLUDED.side_quests, team_side = EXCLUDED.team_side, rarities = EXCLUDED.rarities, total = EXCLUDED.total,
				title = EXCLUDED.title, grade = EXCLUDED.grade, hall_of_fame = EXCLUDED.hall_of_fame, full_dex = EXCLUDED.full_dex,
				reached_at = CASE WHEN EXCLUDED.total > scores.total THEN EXCLUDED.reached_at ELSE scores.reached_at END,
				game = EXCLUDED.game, badges = EXCLUDED.badges, dex_owned = EXCLUDED.dex_owned, play_seconds = EXCLUDED.play_seconds,
				party = EXCLUDED.party, map_group = EXCLUDED.map_group, map_num = EXCLUDED.map_num, updated_at = EXCLUDED.updated_at`,
			r.ID, r.PibID, best.Story, best.Pokedex, best.Team, best.KeyItems, best.Side, best.Rarities, best.Total(),
			title, grade, hof, full, now, string(game), int(snap.Badges), snap.DexOwned,
			int(snap.PlayHours)*3600+int(snap.PlayMinutes)*60+int(snap.PlaySeconds), pj, int(snap.MapGroup), int(snap.MapNum), string(r.Side))
		return err
	})
	if err != nil {
		return fmt.Errorf("score: %w", err)
	}
	if was != "" && was != title && s.OnTitle != nil {
		s.OnTitle(r.PibID, Titled(r.Side, title), grade)
	}
	return nil
}

// pay inserts a report's awards: each (pib, source, ref) once, a server first once on the server,
// the capped sources clipped to what is left (today's repeat catches and berries; Emerald's Tower
// and Frontier ever).
func pay(ctx context.Context, tx pgx.Tx, r runs.Run, awards []Award, day, now time.Time) error {
	var catches, berries, frontier int
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(points) FILTER (WHERE source = 'catch_any' AND at >= $2), 0),
			coalesce(sum(points) FILTER (WHERE source IN ('plant', 'pick') AND at >= $2), 0),
			coalesce(sum(points) FILTER (WHERE source IN ('tower', 'frontier')), 0)
		FROM trainer_points WHERE pib_id = $1`, r.PibID, day).Scan(&catches, &berries, &frontier); err != nil {
		return err
	}
	for _, a := range awards {
		var used *int
		limit := 0
		switch {
		case a.Source == "catch_any":
			used, limit = &catches, dailyCatches
		case a.Source == "plant" || a.Source == "pick":
			used, limit = &berries, dailyBerries
		case r.Game == "emerald" && (a.Source == "tower" || a.Source == "frontier"):
			used, limit = &frontier, frontierCap
		}
		pts := a.Points
		if used != nil {
			if pts = min(pts, limit-*used); pts <= 0 {
				continue
			}
		}
		tag, err := tx.Exec(ctx, `INSERT INTO trainer_points (pib_id, run_id, source, ref, points, at)
			VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`, r.PibID, r.ID, a.Source, a.Ref, pts, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 && used != nil {
			*used += pts
		}
	}
	return nil
}

// Totals is each Pib's Trainer Score, for those with one (turf's strength).
func (s *Service) Totals(ctx context.Context) (map[int64]int, error) {
	rows, err := s.db.Query(ctx, "SELECT pib_id, total FROM scores")
	if err != nil {
		return nil, fmt.Errorf("score totals: %w", err)
	}
	out := map[int64]int{}
	var pib int64
	var total int
	_, err = pgx.ForEachRow(rows, []any{&pib, &total}, func() error { out[pib] = max(out[pib], total); return nil })
	return out, err
}
````

Create `backend/internal/score/board.go`:

````go
package score

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var (
	ErrNoScore = errors.New("no trainer score yet")
	ErrBadSort = errors.New("sort by score, points, badges, dex, turf or time")
	ErrBadSide = errors.New("side is magma or aqua")
)

// Sorts are the scoreboard's sort chips. "score" ranks by Score × 10000 + Points.
var Sorts = []string{"score", "points", "badges", "dex", "turf", "time"}

type Mon struct {
	Dex   uint16 `json:"dex"`
	Level uint8  `json:"level"`
	Tier  string `json:"tier"`
}

type Where struct {
	Zone   string    `json:"zone,omitempty"` // "Route 110"; empty inside maps that earn nothing
	Online bool      `json:"online"`
	At     time.Time `json:"at"` // the latest report
}

type Row struct {
	Rank        int       `json:"rank"`
	Pib         int64     `json:"pib"`
	Name        string    `json:"name"`
	Handle      string    `json:"handle"`
	Side        runs.Side `json:"side"`
	Title       string    `json:"title"` // with the side: "Magma Ace Trainer"
	Grade       string    `json:"grade"`
	Score       int       `json:"score"`
	Points      int       `json:"points"`
	Badges      int       `json:"badges"`
	Dex         int       `json:"dex"`
	Turf        float64   `json:"turf"`
	PlaySeconds int       `json:"playSeconds"`
	Party       []Mon     `json:"party"`
	Where       Where     `json:"where"`

	reached time.Time
}

type Recent struct {
	Source string    `json:"source"`
	Ref    int64     `json:"ref"`
	Points int       `json:"points"`
	At     time.Time `json:"at"`
}

type Card struct {
	Row
	Game       string   `json:"game"`
	Parts      Parts    `json:"parts"`
	HallOfFame bool     `json:"hallOfFame"`
	BadgeFlags int      `json:"badgeFlags"` // bit n-1 = badge n
	Recent     []Recent `json:"recent"`     // the latest 20 awards
}

// rows reads every Pib's score row, unranked, with what the scoreboard shows beside it.
func (s *Service) rows(ctx context.Context, pib int64) ([]Row, map[int64]Card, error) {
	q := `SELECT s.pib_id, s.team_side, s.total, s.title, s.grade, s.reached_at, s.badges, s.dex_owned, s.play_seconds,
			s.party, s.game, s.map_group, s.map_num, s.updated_at, s.story, s.pokedex, s.team, s.key_items, s.side_quests,
			s.rarities, s.hall_of_fame, coalesce((SELECT sum(points) FROM trainer_points p WHERE p.pib_id = s.pib_id), 0)
		FROM scores s WHERE $1 = 0 OR s.pib_id = $1`
	all, err := s.pibs.All(ctx)
	if err != nil {
		return nil, nil, err
	}
	names := map[int64][2]string{}
	for _, p := range all {
		names[p.ID] = [2]string{p.Name, p.Handle}
	}
	turf := map[int64]float64{}
	if s.TurfOf != nil {
		if turf, err = s.TurfOf(ctx); err != nil {
			return nil, nil, err
		}
	}
	t := s.tiersNow(ctx)
	rows, err := s.db.Query(ctx, q, pib)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var out []Row
	cards := map[int64]Card{}
	for rows.Next() {
		var r Row
		var c Card
		var party []dot
		var group, num int
		var badges int
		if err := rows.Scan(&r.Pib, &r.Side, &r.Score, &r.Title, &r.Grade, &r.reached, &badges, &r.Dex, &r.PlaySeconds,
			&party, &c.Game, &group, &num, &r.Where.At, &c.Parts.Story, &c.Parts.Pokedex, &c.Parts.Team, &c.Parts.KeyItems,
			&c.Parts.Side, &c.Parts.Rarities, &c.HallOfFame, &r.Points); err != nil {
			return nil, nil, err
		}
		r.Name, r.Handle = names[r.Pib][0], names[r.Pib][1]
		r.Title = Titled(r.Side, r.Title)
		r.Turf = turf[r.Pib]
		r.Party = []Mon{}
		for _, d := range party {
			r.Party = append(r.Party, Mon{d.Dex, d.Level, t.Of(d.Dex).Letter})
		}
		for b := badges; b != 0; b &= b - 1 {
			r.Badges++
		}
		if id, ok := gen3.ZoneOf(gen3.Game(c.Game), int8(group), int8(num)); ok {
			for _, z := range gen3.Zones {
				if z.ID == id {
					r.Where.Zone = z.Name
				}
			}
		}
		r.Where.Online = s.Online != nil && s.Online(r.Pib)
		c.BadgeFlags = badges
		out = append(out, r)
		cards[r.Pib] = c
	}
	return out, cards, rows.Err()
}

// Board is the scoreboard: every Pib with a score, or one side's, sorted and ranked. Ties go to who
// got there first (Score), then the Pib's id.
func (s *Service) Board(ctx context.Context, side runs.Side, sort string) ([]Row, error) {
	if side != "" && side != runs.Magma && side != runs.Aqua {
		return nil, ErrBadSide
	}
	if sort == "" {
		sort = "score"
	}
	if !slices.Contains(Sorts, sort) {
		return nil, ErrBadSort
	}
	rows, _, err := s.rows(ctx, 0)
	if err != nil {
		return nil, fmt.Errorf("scoreboard: %w", err)
	}
	rows = slices.DeleteFunc(rows, func(r Row) bool { return side != "" && r.Side != side })
	key := func(r Row) float64 {
		switch sort {
		case "points":
			return float64(r.Points)
		case "badges":
			return float64(r.Badges)
		case "dex":
			return float64(r.Dex)
		case "turf":
			return r.Turf
		case "time":
			return float64(r.PlaySeconds)
		}
		return float64(r.Score)*10000 + float64(r.Points)
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return cmp.Or(cmp.Compare(key(b), key(a)), a.reached.Compare(b.reached), cmp.Compare(a.Pib, b.Pib))
	})
	for i := range rows {
		rows[i].Rank = i + 1
	}
	return rows, nil
}

// Card is a Pib's trainer card: their scoreboard row (ranked by Score among everyone), the parts,
// and their latest awards.
func (s *Service) Card(ctx context.Context, pib int64) (Card, error) {
	_, cards, err := s.rows(ctx, pib)
	if err != nil {
		return Card{}, fmt.Errorf("trainer card: %w", err)
	}
	c, ok := cards[pib]
	if !ok {
		return Card{}, ErrNoScore
	}
	board, err := s.Board(ctx, "", "score")
	if err != nil {
		return Card{}, err
	}
	for _, r := range board {
		if r.Pib == pib {
			c.Row = r
		}
	}
	rows, err := s.db.Query(ctx, `SELECT source, ref, points, at FROM trainer_points WHERE pib_id = $1
		ORDER BY at DESC, id DESC LIMIT 20`, pib)
	if err != nil {
		return Card{}, fmt.Errorf("trainer card: %w", err)
	}
	c.Recent, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Recent])
	if err != nil {
		return Card{}, fmt.Errorf("trainer card: %w", err)
	}
	return c, nil
}
````

Create `backend/internal/score/http.go`:

````go
package score

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Handlers serve the scoreboard and trainer cards. Their URLs and guards are in app/routes.go.
type Handlers struct{ S *Service }

// Board serves ?side=magma|aqua (none: everyone) and ?sort= one of Sorts (none: score).
func (h Handlers) Board(w http.ResponseWriter, r *http.Request) {
	rows, err := h.S.Board(r.Context(), runs.Side(r.URL.Query().Get("side")), r.URL.Query().Get("sort"))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rows)
}

// Card serves /…/trainers/{pib}.
func (h Handlers) Card(w http.ResponseWriter, r *http.Request) {
	pib, err := strconv.ParseInt(r.PathValue("pib"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusNotFound, ErrNoScore.Error())
		return
	}
	c, err := h.S.Card(r.Context(), pib)
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, c)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadSide), errors.Is(err, ErrBadSort):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNoScore):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("score", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
````

Modify `backend/internal/arch_test.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/arch_test.go b/backend/internal/arch_test.go
index b9b958b..79a6e0c 100644
--- a/backend/internal/arch_test.go
+++ b/backend/internal/arch_test.go
@@ -24,6 +24,7 @@ var rules = []struct {
 	{"internal/fleet", []string{"internal/platform/", "internal/wire", "internal/gen3", "internal/worker"}},
 	{"internal/feed", []string{"internal/platform/", "internal/gen3"}},
 	{"internal/turf", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs"}},
+	{"internal/score", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs"}},
 	{"internal/ground", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs", "internal/carts"}},
 	{"internal/chat", []string{"internal/platform/", "internal/pibs", "internal/runs"}},
 	{"internal/alerts", []string{"internal/platform/", "internal/pibs"}},
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go vet ./... && go test -count=1 ./internal/score ./internal`

Expected: both `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/migrations/0011_score_points.sql backend/internal/score backend/internal/arch_test.go
git commit -m "score: service, migration, HTTP"
```

---

### Task 10: app, the wiring, routes and docs

**Files:**
- Modify: `backend/internal/app/brain.go`, `backend/internal/app/routes.go`, `docs/architecture.md`
- Test: `backend/internal/app` (builds the brain's routes), the whole backend

**Interfaces:**
- Consumes: Tasks 2, 3, 9: `score.New`, its fields and handlers; `turf.LastTick`, `turfSvc.Strength`, `turfSvc.Totals`, `turfSvc.Scores`; `hub.Online`, `hub.Send`; `carts.Service.ForGame`, `Load`; `gen3.BaseTotals`.
- Produces: the recorder calls `score.Record` after `turf.Earn`; `GET /api/v1/scoreboard`, `GET /api/v1/trainers/{pib}` (signed in); the live `{"t":"title","title","grade"}` to the Pib alone.

- [ ] **Step 1: Write the failing test**

No new test: `routes_test.go` builds the table with every handler; Step 4 runs everything.

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go build ./...`

Expected: before Step 3, it builds: go on.

- [ ] **Step 3: Implement**

Modify `backend/internal/app/brain.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/app/brain.go b/backend/internal/app/brain.go
index 1b742be..80c3c8d 100644
--- a/backend/internal/app/brain.go
+++ b/backend/internal/app/brain.go
@@ -30,6 +30,7 @@ import (
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/live"
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
 	"github.com/tomassirio/PPPPv3/backend/internal/runs"
+	"github.com/tomassirio/PPPPv3/backend/internal/score"
 	"github.com/tomassirio/PPPPv3/backend/internal/turf"
 	"github.com/tomassirio/PPPPv3/backend/migrations"
 )
@@ -71,8 +72,14 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 	alertsSvc := alerts.New(db, pibsSvc, hub.Send)
 	alertsSvc.Send, alertsSvc.Link, alertsSvc.Every, alertsSvc.Retention = mailer.Send, cfg.PublicURL, cfg.MailEvery, cfg.AlertsRetention
 	go alertsSvc.Loop(ctx)
+	scoreSvc := score.New(db, runsSvc, pibsSvc)
+	scoreSvc.DayStart, scoreSvc.Online = turf.LastTick, hub.Online // daily caps reset at the tick
+	scoreSvc.BaseTotals = baseTotals(cartsSvc)
+	scoreSvc.OnTitle = func(pib int64, title, grade string) { // a toast on the Pib's open tabs
+		hub.Send(pib, map[string]string{"t": "title", "title": title, "grade": grade})
+	}
 	turfSvc := turf.New(db, runsSvc, pibsSvc)
-	runsSvc.Strength = turfSvc.Strength
+	runsSvc.Strength, turfSvc.Scores, scoreSvc.TurfOf = turfSvc.Strength, scoreSvc.Totals, turfSvc.Totals
 	turfSvc.OnFlip = flipAlerts(runsSvc, alertsSvc) // "Aqua took Route 104" to the side that held it
 	consoles := fleet.New()
 	prometheus.MustRegister(consoles.Collectors()...)
@@ -95,7 +102,7 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 			slog.Error("stain alert not added", "pib", pib, "err", err)
 		}
 	}
-	consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, consoles.Notify, marks(marksSvc, runsSvc.ByID))
+	consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, scoreSvc, consoles.Notify, marks(marksSvc, runsSvc.ByID))
 	go groundSvc.Loop(ctx)
 	consoles.OnWhere = groundSvc.Move // ghosts and prints: the consoles' positions, pushed on /ws/live
 	chatSvc := chat.New(db, rdb, pibsSvc, runsSvc, chat.Limits{MaxLen: cfg.ChatMaxLen, Every: cfg.ChatEvery,
@@ -143,7 +150,8 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 			r, err := runsSvc.Current(ctx, pibOf(ctx))
 			return r.ID, err == nil
 		}},
-		turf: turf.Handlers{S: turfSvc, PibOf: pibOf},
+		turf:  turf.Handlers{S: turfSvc, PibOf: pibOf},
+		score: score.Handlers{S: scoreSvc},
 		play: fleet.Handlers{F: consoles, CartOf: func(ctx context.Context) (fleet.Cart, error) {
 			cart, run, err := cartOf(ctx, runsSvc, cartsSvc, pibOf(ctx))
 			if err == nil { // the play socket opens: ground learns who this Pib's ghost is
@@ -209,7 +217,7 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 // Postgres. A full queue drops the update (the next one, at most 30 s later, carries the snapshot;
 // its events are lost). Earnings are toasted to the Pib's play sockets; then marks has the report
 // (stains, footprints).
-func recorder(ctx context.Context, f *feed.Service, t *turf.Service, notify func(pib int64, text string),
+func recorder(ctx context.Context, f *feed.Service, t *turf.Service, sc *score.Service, notify func(pib int64, text string),
 	marks func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool)) func(int64, gen3.Snapshot, []gen3.Event, bool) {
 	type update struct {
 		run    int64
@@ -235,6 +243,9 @@ func recorder(ctx context.Context, f *feed.Service, t *turf.Service, notify func
 				for _, e := range earned {
 					notify(e.Pib, fmt.Sprintf("+%.1f %s", e.Points, e.ZoneName))
 				}
+				if err := sc.Record(wctx, u.run, u.snap, u.events); err != nil {
+					slog.Error("score not recorded", "run", u.run, "events", len(u.events), "err", err) // the bests stay
+				}
 				marks(wctx, u.run, u.snap, u.events, u.active)
 				cancel()
 			}
@@ -249,6 +260,28 @@ func recorder(ctx context.Context, f *feed.Service, t *turf.Service, notify func
 	}
 }
 
+// baseTotals reads base-stat totals from the newest cartridge of any game (every revision has the
+// same stats); ok false while none is uploaded.
+func baseTotals(cs *carts.Service) func(context.Context) ([387]int, bool) {
+	return func(ctx context.Context) ([387]int, bool) {
+		for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
+			c, err := cs.ForGame(ctx, g)
+			if err != nil {
+				continue
+			}
+			rom, err := cs.Load(ctx, c.ID)
+			if err != nil {
+				slog.Error("cartridge not loaded for base stats", "cartridge", c.ID, "err", err)
+				continue
+			}
+			if t, ok := gen3.BaseTotals(rom); ok {
+				return t, true
+			}
+		}
+		return [387]int{}, false
+	}
+}
+
 // pibOf is the signed-in Pib's id; only used behind auth.Required, where there always is one.
 func pibOf(ctx context.Context) int64 {
 	p, _ := auth.Current(ctx)
````

Modify `backend/internal/app/routes.go` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/backend/internal/app/routes.go b/backend/internal/app/routes.go
index e9b02e0..4f7b968 100644
--- a/backend/internal/app/routes.go
+++ b/backend/internal/app/routes.go
@@ -16,6 +16,7 @@ import (
 	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
 	"github.com/tomassirio/PPPPv3/backend/internal/runs"
+	"github.com/tomassirio/PPPPv3/backend/internal/score"
 	"github.com/tomassirio/PPPPv3/backend/internal/turf"
 )
 
@@ -36,6 +37,7 @@ type handlers struct {
 	fleet  fleet.AdminHandlers
 	feed   feed.Handlers
 	turf   turf.Handlers
+	score  score.Handlers
 	ground ground.Handlers
 	live   http.HandlerFunc
 	chat   chat.Handlers
@@ -81,6 +83,8 @@ func routes(h handlers) *http.ServeMux {
 	signedIn("GET /api/v1/turf/today", h.turf.Today) // {"used": 41.0, "cap": 60}
 	signedIn("GET /api/v1/turf/zones/{id}", h.turf.Zone)
 	signedIn("GET /api/v1/team", h.turf.Team)
+	signedIn("GET /api/v1/scoreboard", h.score.Board)    // ?side=magma|aqua&sort=score|points|badges|dex|turf|time
+	signedIn("GET /api/v1/trainers/{pib}", h.score.Card) // a trainer card
 
 	// Playing: the Pib's own console (video, audio, input) over a WebSocket
 	signedIn("GET /ws/play", h.play.Play)
````

Modify `docs/architecture.md` (apply as shown; `git apply` takes the block as is):

````diff
diff --git a/docs/architecture.md b/docs/architecture.md
index 9689ae2..2871329 100644
--- a/docs/architecture.md
+++ b/docs/architecture.md
@@ -26,21 +26,22 @@ the map below is where things go, not a list of empty folders to create.
 | `platform/...` | Infrastructure with no game words: config, http helpers, postgres, redis, metrics, the live socket hub (live: /ws/live, Send(pib, v), Online(pib), out only) | `platform/...` |
 | `auth` | Google OIDC, sessions, CSRF, the current Pib | `platform`, `pibs` |
 | `pibs` | Pibs, allowlist, access requests, handles (made in the database at insert, changed in Settings), admin mutes | `platform` |
-| `runs` | A Pib's runs (one per game, one active): side from the cartridge, strength guard, switching | `platform`, `pibs`, `carts` |
+| `runs` | A Pib's run (one, for good: no switching; older runs archived, their files in `<data>/archive`): side from the cartridge, strength guard | `platform`, `pibs`, `carts` |
 | `carts` | ROM store, supported revisions, patch pipeline | `platform` |
 | `fleet` | Brain side of the consoles: placement on workers, viewers, input, the play and worker sockets, zone looks to workers and play sockets, console admin over the link, ending a console after a switch | `platform`, `wire`, `gen3`, `worker` |
 | `worker` | Worker side: console supervisor (crash restart, states, lifecycle, the game reader, turf weather writes, the replay ask on a blackout, admin list/restart/restore), brain link | `platform`, `wire`, `gen3` |
 | `feed` | `game_events`, each run's progress (live fan-out later) | `platform`, `gen3` |
-| `turf` | Zones' points ledger, the daily tick (21:00 Buenos Aires by default; `PPPP_TURF_TICK`, `PPPP_TURF_TZ`) (decay, holders, the week), each zone's look at the tick, each side's strength and handicap, the turf and team APIs, `OnFlip` after a tick (each zone a side lost) | `platform`, `gen3`, `runs`, `pibs` |
+| `turf` | Zones' points ledger, the daily tick (21:00 Buenos Aires by default; `PPPP_TURF_TICK`, `PPPP_TURF_TZ`) (decay, holders, the week), each zone's look at the tick, each side's strength (Trainer Score × turf held) and handicap, each Pib's turf total, the turf and team APIs, `OnFlip` after a tick (each zone a side lost) | `platform`, `gen3`, `runs`, `pibs` |
+| `score` | The Trainer Score (0–1000, each part at its best, the title) and Points (the ledger, paid once, daily caps at the tick, server firsts), species tiers from the cartridges' base stats, the scoreboard and trainer card APIs, `OnTitle` | `platform`, `gen3`, `runs`, `pibs` |
 | `ground` | What Pibs share on the map: positions (the consoles' `Where` stream, in memory), ghosts per map key, the ghosts' sprite sheets cut from the cartridges in memory, dev ghosts (`PPPP_DEV_TOOLS`), notes on tiles (Postgres) and their word lists from the cartridges; bloodstains (Redis), their replay GIFs (files) and reactions, prints in the game and footprints on the turf map, going dark (Redis); `OnEnter` hooks send each layer's part of the live `ground` message | `platform`, `gen3`, `runs`, `pibs`, `carts` |
 | `chat` | The four channels (team, all, dm, say): lines, who they reach, mentions and the pings they make (`OnPing`), rate limits, mute checks, delete, history and its retention, the people list | `platform`, `pibs`, `runs` |
 | `alerts` | The bell: alerts (DMs, mentions, zones a side lost, stain reactions) in Postgres with a read mark, pushed on the live socket; the Brevo mailer, its start check and the email digest | `platform`, `pibs` |
 | `emu` | cgo libmgba wrapper and the console process loop: frames out, the replay ring (the last 5 s) and its GIF | `wire` |
 | `wire` | Messages between console, worker and brain (Where: a watched player's position; Replay: a blackout's last 5 s as a GIF) | nothing |
-| `gen3` | Pure Gen 3 RAM, save and ROM reader; Hoenn zones, the map-to-zone and map key tables, turf weather, the player's position (Where), the per-revision ROM table (player sprite sheets, note words) | nothing |
+| `gen3` | Pure Gen 3 RAM, save and ROM reader (the party and PC boxes, the Score's flags and counters); national and Hoenn Dex, key items, base-stat totals; Hoenn zones, the map-to-zone and map key tables, turf weather, the player's position (Where), the per-revision ROM table (player sprite sheets, note words) | nothing |
 
 `backend/internal/arch_test.go` enforces the "may import" column for `platform`, `emu`, `wire`,
-`fleet`, `worker`, `feed`, `turf`, `ground`, `chat`, `alerts` and `gen3`, and that only `cmd/` imports `app`. Add a row there when a new rule matters.
+`fleet`, `worker`, `feed`, `turf`, `score`, `ground`, `chat`, `alerts` and `gen3`, and that only `cmd/` imports `app`. Add a row there when a new rule matters.
 
 ## Conventions
 
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./internal/app ./internal`

Expected: no gofmt output; both `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/app docs/architecture.md
git commit -m "app: wire the score; docs"
```

---

### Task 11: whole check, manual run, PR

**Files:** none new.

- [ ] **Step 1: Everything green**

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test && npm run build
cd .. && helm lint chart
```

Expected: no gofmt output; every package `ok`; `0 ERRORS 0 WARNINGS`; all node tests pass;
`Wrote site to "build"`; `1 chart(s) linted, 0 chart(s) failed`.

- [ ] **Step 2: Manual run (CLAUDE.md "Run locally", on a copy of the dev database or a fresh one)**

1. Before starting the new brain, give one Pib two runs (`INSERT INTO runs ...` with a second
   cartridge's game, `active = false`) and a save file for each under `data/saves/<pib>/`. Start the
   brain: the run with more badges stays active; `data/archive/saves/<pib>/<run>.sav` holds the
   other's save; the brain logs nothing about the archive on its second start.
2. `/start` with a run sends you to `/play`; a new Pib sees "Choose your side", no Switch.
3. Play: within 30 s `/scoreboard` lists you (Youngster, F, your party dots, "Route 101 · playing").
   Beat a trainer: Recent points on your card shows "Beat a trainer +2".
4. Earn a badge with a save near one: `badge +50` and `First on the server to a badge +100`; the
   Story bar grows by 15; once the total crosses 100, the bubble "You are now Magma Bug Catcher (E)"
   opens your card.
5. Team page: your strength is your Score × (0.5 + your side's share of zones at the last tick).

- [ ] **Step 3: Push and open the PR**

```bash
git push -u origin feat/trainer-score
gh pr create --base main --title "Trainer Score (4a): Score, Points, scoreboard, trainer card" --body "$(cat <<'BODY'
Spec: docs/superpowers/specs/2026-12-08-trainer-score-design.md. Plan: docs/superpowers/plans/2026-12-08-trainer-score.md.

- One run per Pib: migration 0010 keeps the most progressed run; the others are archived (rows kept, files moved to data/archive). No switching.
- gen3 reads the Pokédex seen, game-clear and National Dex flags, Elite Four, Frontier symbols, key items, HMs, Battle Tower streaks, berry trees, the secret base and the PC boxes; new Diff events.
- score: the Trainer Score (0-1000, bests kept, titles), Points (ledger, daily caps at the tick, server firsts), /scoreboard and /trainer/[pib], the title toast.
- turf: strength = Score (or v2's) x (0.5 + share of zones held).

🤖 Generated with [Claude Code](https://claude.com/claude-code)
BODY
)"
```
