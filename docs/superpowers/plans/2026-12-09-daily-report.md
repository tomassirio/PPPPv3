# Daily Report and Rewards (4c) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** After every turf tick, the first page a Pib opens plays a short news show: Cinder (Magma)
and Marlin (Aqua) read last night's war, the Pib's day, the crowd and today's forecast, then hand
over the day's reward from a fixed calendar. The reward is queued and written into the Pib's
in-game PC the next time their console stands on the overworld.

**Architecture:** A new module `report` owns two tables (`daily_claims`, paid once per tick, and
`gifts`, the queue into the PC), the calendar (a Go table drawn once from a fixed seed) and the
report API. It gets its facts from `turf` (`Night`), `dex` (`FirstsBetween`) and `score` (`Card`)
through func fields that `app` wires, so it imports only `platform`, `runs` and `pibs`. Delivery
reuses turf weather's "hold" (pause, peek, poke, resume, no frame in between): `gen3.PCItems`
builds the write, the worker's `gift` op checks `ReadWhere(...).Free` and reads the write back, and
the brain's recorder tries a run's pending gifts after each progress report. The frontend turns
the facts into host lines (`report.ts`, pure and tested) and plays them in a `<dialog>` overlay.

**Tech Stack:** Go 1.26 (stdlib; pgx v5, testcontainers via `internal/testkit`), SvelteKit 3 /
Svelte 5 runes (TS, `node --test`).

Spec: `docs/superpowers/specs/2026-12-09-daily-report-design.md`. Base: `feat/daily-report` at
`b91dc66`. Every code block below was built and tested in a scratch worktree off that base
(backend `gofmt`, `go vet`, `go test` with `PPPP_TEST_ROMS=~/Downloads`; frontend check, test and
build) and clicked through in muted headless Chrome on a phone and a desktop viewport. The diffs are
that code exactly: `git apply` takes each block as is.

## Global Constraints

- Lazy rules (CLAUDE.md): "stdlib before a dependency, no interface with one implementation, no config before it varies. Deliberate shortcuts carry a `ponytail:` comment naming the ceiling."
- Module rules: `docs/architecture.md`, enforced by `backend/internal/arch_test.go`. The new `report` may import `platform`, `runs`, `pibs`; facts from `turf`, `score`, `dex` come through funcs `app` wires.
- Storage: "lose it and it hurts → Postgres." Claims and the gifts queue are Postgres. "The calendar is a Go table (`plan(weeks, seed)`), not a database table."
- Never commit ROMs, saves or secrets. RAM offsets cite pret in a comment; ROM tests read `PPPP_TEST_ROMS` and skip without it.
- Never use ports 8080 or 5173 for agent runs (the user's own brain and Vite live there). An isolated brain sets `PPPP_BRAIN_URL` to its own address. Test browsers run with `--mute-audio`.
- "**The day is the turf day**": the latest tick is the report's day (`turf.LastTick`/the newest `ticks` row).
- "Skip is always there; the menu's 'Today's report' replays it." "tap, click, Space or Enter advances." "The host whose side lost the night is salty."
- "Segments, in order (about 6–8 lines in all; a segment with no data is skipped)": the war, your day, the crowd, today's forecast, the reward.
- "The calendar counts **days claimed**, so a missed day costs nothing." "days 1–5 of each week small things, day 6 better, day 7 the week's big one"; "One plan for everyone, drawn once with a fixed seed: 30 weeks, then weeks 5–12 again." Event Pokémon are out.
- "every 7th consecutive tick claimed adds a bonus item (e.g. a Nugget). A missed tick resets the streak, never `day_n`."
- "Away several days: one report (the latest tick) and one reward. Missed days are not paid back."
- Claims: primary key `(pib, tick)`, "a claim is paid once, even from two tabs"; the second gets `409`. "The claim writes its gift(s) in the same transaction."
- PC: "50 slots of `{id u16, qty u16}`, not encrypted"; "Tops up an existing stack to at most 999, else fills the first empty slot"; written only on the overworld, with no frame between read and write.
- Dev: `DELETE /api/v1/dev/report` and `?day=N&streak=S` only with `PPPP_DEV_TOOLS=true` (404 / ignored otherwise); "Reset (dev)" only under `import.meta.env.DEV`.
- Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS. Every call to the brain is a named function in `src/lib/api.ts`; URLs live in `backend/internal/app/routes.go`.
- Out (spec): event Pokémon, an archive of past reports, paying back missed days, voice or sound.

## Decisions this plan makes (spec gaps and deviations)

- **`PCItems` returns `([]Write, error)`, not `([]Write, bool)`**: `ErrPCFull` and `ErrNoGame`, so
  the brain can tell "PC full, make room" (keep queued, tell the Pib once) from "not now". The
  overworld check is the worker's, not `PCItems`'s: `gen3.ReadWhere(...).Free` (callback2 is the
  overworld and no script lock), which also refuses while the PC menu or a dialogue is open.
- **pret, verified on a real state.** `pcItems` is `SaveBlock1+0x498` in pokeruby and pokeemerald
  (`include/global.h`), 50 slots (`PC_ITEMS_COUNT`), quantities plain (pokeemerald
  `GetPCItemQuantity` reads `*quantity` with no key), cap 999 (`MAX_PC_ITEM_CAPACITY`; pokeruby's
  `AddPCItem` caps at 999 too). A local Emerald state showed Potion ×1 in slot 0; after
  `PCItems(Great Ball, 3)` and 600 frames, Great Ball ×3 was in slot 1. Item ids are identical in
  R/S/E. The ROM test (`emu.TestPCItems`) needs a `<rom>.sav` next to each ROM and skips otherwise.
- **The hold is shared.** `worker.console.hold(fn)` is turf weather's pause/resume, moved out of
  `turfWeather` and guarded by a new `hmu` (one hold at a time). A hold is refused while the console
  is paused (nobody watching) or down: the gift waits for the next report.
- **Delivery trigger: every progress report** (≤ 30 s while playing), not claim time: the recorder
  calls `go give(run)`; `give` skips a Pib already being delivered to. The worker reads its write
  back before answering. `ponytail:` an answer lost on the link after the write leaves the gift
  pending and pays it twice; two queries per report for a Pib with nothing pending.
- **Schema:** columns are `pib_id` (repo convention). `daily_claims` adds `rank` and `title` so
  "rank change" and "a new title" are measured since the Pib's last claim (`rankDelta = last.rank −
  rank`; the title is shown only when it changed). `gifts` adds `tick`, so the dev reset removes
  only that tick's undelivered gifts. No foreign key to `ticks` (seeded or rebuilt ticks stay free).
- **`day_n` = the previous claim's `day_n` + 1** (equal to "claims so far + 1" in production) so a
  previewed day sticks after a dev claim. Streak = previous streak + 1 when the previous claim is
  the previous tick, else 1.
- **The calendar** (`report/calendar.go`): Gen 3 items only (Gold Berry is Gen 2: Sitrus Berry
  instead). v2's week-7/9/13 Pokémon become PP Up ×2, Nugget ×3, PP Max ×1, Rare Candy ×5; stones are
  drawn at plan time. Week 1 day 1 is a welcome Poké Ball ×5; day 6 is Great Ball ×5 in week 1, Ultra
  Ball ×5 in week 2, then a rare pick that is never day 5's item. Past 210 days, days cycle weeks 5–12.
  The streak bonus is Nugget ×1.
- **The week leader** is the side with more turf points in the 7 days up to the tick (not the
  `weeks` table's tally); **weather** is a count of held, uncontested zones under sun and rain
  (`turf`'s own `weather()`); at risk and need you are the 3 closest held and contested zones.
- **Dark Pibs:** the report never names a Pib's place, so going dark changes nothing; MVP and "you"
  points exclude blackouts (`turf_points.blackout`). Firsts are caught species only (names from
  `dex`), so unseen species never show.
- **Words:** quantities read "3× Great Ball" (the Go table's names; no plurals). The bubble reads
  "3× Great Ball in your PC" / "on its way" / "PC full, make room".
- **Tests:** frontend tests are `node --test` (the repo has no vitest). The fleet passthrough
  (`fleet.Fleet.Gift`) has no test of its own: the worker's `TestGift` and app's `TestGifts` cover
  both sides of it.

## Seams

None: 4c is one branch.

## Shared files

| File | 4c's rows |
| --- | --- |
| `backend/internal/arch_test.go` | Task 6: the `report` row |
| `backend/internal/app/brain.go`, `routes.go` | Task 7 only |
| `docs/architecture.md` | Task 7: the `report` row; `fleet`, `worker`, `turf`, `dex`, `gen3` rows; the enforced list |
| `frontend/src/lib/api.ts` | Task 8: types and three calls |
| `frontend/src/routes/+layout.svelte` | Task 9 only |

## Waves

Tasks in one wave touch disjoint files and can run in parallel; a wave starts when the previous one
is merged into the branch.

| Wave | Tasks | Needs |
| --- | --- | --- |
| 1 | 1 (gen3 PCItems), 3 (calendar), 4 (turf Night), 5 (dex firsts, runs joined), 8 (frontend lib) | the base |
| 2 | 2 (worker hold, gift, fleet), 6 (report service, migration, HTTP) | 2: 1. 6: 3 |
| 3 | 7 (app wiring, routes, docs), 9 (overlay, layout) | 7: 2, 4, 5, 6. 9: 8 |
| 4 | 10 (whole check, browser check, PR) | all |

Files per task: 1 `gen3/items*.go`, `emu/items_test.go`; 2 `worker/{weather,worker,link,gift,gift_test}.go`,
`wire/wire.go`, `fleet/admin.go`; 3 `report/calendar*.go`; 4 `turf/night.go`, `turf/turf_test.go`;
5 `dex/dex*.go`, `runs/runs*.go`; 6 `migrations/0013_*`, `report/{report,http,report_test}.go`,
`arch_test.go`; 7 `app/{report,report_test,brain,routes,routes_test}.go`, `docs/architecture.md`;
8 `frontend/src/lib/{api,report,report.test,alerts,alerts.test,live.svelte,icons}.ts`,
`AlertBubbles.svelte`; 9 `lib/Report.svelte`, `routes/+layout.svelte`.

## File Structure

Backend (`backend/`):

- `internal/gen3/items.go` (create): `PCItems`, `ErrPCFull`, `ErrNoGame`.
- `internal/worker/gift.go` (create): `Fleet.Gift`, `console.gift`; `weather.go` (modify): `hold`, `poke` out of `turfWeather`; `worker.go`: `hmu`; `link.go`: the `gift` op. `internal/wire/wire.go`: comment. `internal/fleet/admin.go`: `Fleet.Gift`, error aliases.
- `internal/report/` (create): `calendar.go` (items, pools, `plan`, `rewardOf`), `report.go` (`Service`, `Report`, `Claim`, `Reset`, `Pending`, `Delivered`), `http.go`.
- `migrations/0013_report_claims.sql` (create): `daily_claims`, `gifts`.
- `internal/turf/night.go` (create): `Latest`, `Night`. `internal/dex/dex.go`: `FirstsBetween`. `internal/runs/runs.go`: `Joined`.
- `internal/app/report.go` (create): the adapters and `gifts`; `brain.go`, `routes.go` (modify).

Frontend (`frontend/src/`):

- `lib/report.ts` (create): facts to host lines. Pure, tested.
- `lib/Report.svelte` (create): the overlay.
- `lib/api.ts`, `alerts.ts`, `live.svelte.ts`, `icons.ts`, `AlertBubbles.svelte`, `routes/+layout.svelte` (modify).

Docs: `docs/architecture.md`.

---

### Task 1: gen3, gifts into the PC's item storage

**Files:**
- Create: `backend/internal/gen3/items.go`
- Test: `backend/internal/gen3/items_test.go`, `backend/internal/emu/items_test.go` (ROM test, skips without `<rom>.sav`)

**Interfaces:**
- Consumes: `gen3.Game`, `gen3.Write{Addr uint32; Data []byte}`, `rsSave1`, `eSave1`, `save1Len`, `inEWRAM` (the SaveBlock1 address per game, as `SetWeather` uses).
- Produces:
  - `func PCItems(g Game, read func(addr, n uint32) []byte, item, qty uint16) ([]Write, error)` (one `Write` over the 200-byte array; `ErrPCFull` when no stack or empty slot takes the rest, and then nothing is written; `ErrNoGame` when Emerald's pointer is not in EWRAM)
  - `var ErrPCFull = errors.New("PC full, make room")`, `var ErrNoGame = errors.New("memory holds no game")`

- [ ] **Step 1: Write the failing tests**

Create `backend/internal/gen3/items_test.go`:

````go
package gen3

import (
	"encoding/binary"
	"errors"
	"testing"
)

func TestPCItems(t *testing.T) {
	le := binary.LittleEndian
	slot := func(b1 []byte, i int) (id, qty uint16) {
		return le.Uint16(b1[pcItems+4*i:]), le.Uint16(b1[pcItems+4*i+2:])
	}
	for _, g := range []Game{Ruby, Emerald} {
		m, b1, _ := game(g)
		put := func(i int, id, qty uint16) {
			le.PutUint16(b1[pcItems+4*i:], id)
			le.PutUint16(b1[pcItems+4*i+2:], qty)
		}
		apply := func(item, qty uint16) error {
			ws, err := PCItems(g, m.read, item, qty)
			for _, w := range ws {
				copy(m.read(w.Addr, uint32(len(w.Data))), w.Data)
			}
			return err
		}
		put(0, 13, 1) // a Potion, as a new game leaves it

		// A new item takes the first empty slot.
		if err := apply(3, 3); err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		if id, n := slot(b1, 1); id != 3 || n != 3 {
			t.Fatalf("%s: new slot = %d ×%d", g, id, n)
		}
		// The same item tops its stack up.
		if err := apply(3, 2); err != nil {
			t.Fatal(err)
		}
		if id, n := slot(b1, 1); id != 3 || n != 5 {
			t.Fatalf("%s: top-up = %d ×%d", g, id, n)
		}
		if id, _ := slot(b1, 2); id != 0 {
			t.Fatalf("%s: a top-up took a new slot", g)
		}
		// A stack stops at 999; the rest goes into a new slot.
		put(1, 3, 995)
		if err := apply(3, 10); err != nil {
			t.Fatal(err)
		}
		if _, n := slot(b1, 1); n != 999 {
			t.Fatalf("%s: capped stack = %d", g, n)
		}
		if id, n := slot(b1, 2); id != 3 || n != 6 {
			t.Fatalf("%s: overflow = %d ×%d", g, id, n)
		}
		// A full PC takes nothing: not even the top-up.
		for i := range pcSlots {
			put(i, uint16(100+i), 998)
		}
		if err := apply(100, 5); !errors.Is(err, ErrPCFull) {
			t.Fatalf("%s: full PC = %v", g, err)
		}
		if _, n := slot(b1, 0); n != 998 {
			t.Fatalf("%s: a full PC was written: %d", g, n)
		}
		// ...unless the top-up alone fits.
		if err := apply(100, 1); err != nil {
			t.Fatalf("%s: top-up in a full PC = %v", g, err)
		}
		if _, n := slot(b1, 0); n != 999 {
			t.Fatalf("%s: top-up in a full PC = %d", g, n)
		}
	}

	// Emerald before its SaveBlock1 pointer is set: no game.
	if _, err := PCItems(Emerald, memory{}.read, 3, 1); !errors.Is(err, ErrNoGame) {
		t.Fatalf("no pointer = %v", err)
	}
}
````

Create `backend/internal/emu/items_test.go`:

````go
package emu

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestPCItems puts 3 Great Balls (item 3) into the PC of a game saved in the overworld, lets the game
// run, and reads the PC's item storage back from SaveBlock1 (pret include/global.h: pcItems at 0x498;
// R/S gSaveBlock1 0x02025734, Emerald's through gSaveBlock1Ptr 0x03005D8C): the stack grew by 3 or a
// new slot holds 3, and every slot still looks like an item (id under 377, 1–999 of it). Needs
// "<rom>.sav" next to a ROM in $PPPP_TEST_ROMS; ROMs without one are skipped.
func TestPCItems(t *testing.T) {
	le := binary.LittleEndian
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	var missing []string
	for _, path := range paths {
		sav, err := os.ReadFile(strings.TrimSuffix(path, ".gba") + ".sav")
		if err != nil {
			missing = append(missing, strings.TrimSuffix(path, ".gba")+".sav")
			continue
		}
		rom, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code := string(rom[0xAC:0xB0])
		g, cb2 := gameOf[code], overworldCB2[fmt.Sprintf("%s%d", code, rom[0xBC])]
		if g == "" || cb2 == 0 {
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			if em, ok := saveIsEmerald(sav); !ok || em != (g == gen3.Emerald) {
				t.Skipf("%s.sav is not a %s save", strings.TrimSuffix(filepath.Base(path), ".gba"), g)
			}
			save := filepath.Join(t.TempDir(), "game.sav") // a copy: the original is never written
			if err := os.WriteFile(save, sav, 0o644); err != nil {
				t.Fatal(err)
			}
			k, err := New(rom, save)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			// A through the intro, the title screen and CONTINUE, until the overworld runs.
			for f := 0; le.Uint32(k.Peek(mainAt[g]+4, 4))&^1 != cb2; f++ {
				if f == 5000 {
					t.Fatal("no overworld after 5000 frames")
				}
				if f%30 < 3 {
					k.SetKeys(KeyA)
				} else {
					k.SetKeys(0)
				}
				k.RunFrame()
			}
			k.SetKeys(0)
			for range 300 {
				k.RunFrame()
			}
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			pc := func() []byte {
				save1 := uint32(0x02025734)
				if g == gen3.Emerald {
					save1 = le.Uint32(k.Peek(0x03005D8C, 4))
				}
				return k.Peek(save1+0x498, 200)
			}
			had := map[uint16]int{}
			for i := 0; i < 200; i += 4 {
				had[le.Uint16(pc()[i:])] += int(le.Uint16(pc()[i+2:]))
			}
			ws, err := gen3.PCItems(g, read, 3, 3)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range ws {
				k.Poke(w.Addr, w.Data)
			}
			for range 120 { // the game runs on, and saves nothing over it
				k.RunFrame()
			}
			now := map[uint16]int{}
			b := pc()
			for i := 0; i < 200; i += 4 {
				id, n := le.Uint16(b[i:]), le.Uint16(b[i+2:])
				if id != 0 && (id >= 377 || n == 0 || n > 999) {
					t.Fatalf("slot %d holds item %d ×%d: not the PC's items", i/4, id, n)
				}
				now[id] += int(n)
			}
			if now[3] != had[3]+3 {
				t.Fatalf("Great Balls in the PC: %d, want %d", now[3], had[3]+3)
			}
		})
	}
	if ran == 0 {
		t.Skipf("no saved game next to a ROM; missing: %s", strings.Join(missing, ", "))
	}
}
````

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test ./internal/gen3/ -run TestPCItems`

Expected: FAIL, `undefined: PCItems`.

- [ ] **Step 3: Implement**

Create `backend/internal/gen3/items.go`:

````go
package gen3

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// The PC's item storage: SaveBlock1.pcItems, 50 slots of {u16 itemId, u16 quantity} at 0x498 in both
// families (pret include/global.h, pokeruby and pokeemerald; PC_ITEMS_COUNT 50). The quantities are
// plain in all three games: pokeemerald's GetPCItemQuantity returns them as stored, unlike the bag's,
// which are XORed with the encryption key.
const (
	pcItems   = 0x498
	pcSlots   = 50
	pcItemMax = 999 // MAX_PC_ITEM_CAPACITY (pokeemerald); pokeruby's AddPCItem writes the same 999
)

var (
	ErrPCFull = errors.New("PC full, make room")
	ErrNoGame = errors.New("memory holds no game")
)

// PCItems is the write that adds qty of item to the PC's item storage the way the game's own
// AddPCItem does: every stack of item is topped up to 999, and what is left goes into the first
// empty slot. ErrPCFull when that slot is missing (nothing is written, as the game does), ErrNoGame
// when Emerald's SaveBlock1 pointer is not in EWRAM or a read comes back short. Apply it between two
// frames: Emerald moves SaveBlock1 at map loads and battle starts.
func PCItems(g Game, read func(addr, n uint32) []byte, item, qty uint16) ([]Write, error) {
	le := binary.LittleEndian
	save1 := uint32(rsSave1)
	if g == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return nil, ErrNoGame
		}
		if save1 = le.Uint32(p); !inEWRAM(save1, save1Len) {
			return nil, ErrNoGame
		}
	}
	b := read(save1+pcItems, 4*pcSlots)
	if len(b) != 4*pcSlots {
		return nil, ErrNoGame
	}
	slots := bytes.Clone(b) // read may hand back memory it reuses
	left := uint32(qty)
	for i := 0; i < pcSlots && left > 0; i++ {
		if le.Uint16(slots[4*i:]) != item {
			continue
		}
		have := uint32(le.Uint16(slots[4*i+2:]))
		add := min(left, pcItemMax-min(have, pcItemMax))
		le.PutUint16(slots[4*i+2:], uint16(have+add))
		left -= add
	}
	if left > 0 {
		i := 0
		for i < pcSlots && le.Uint16(slots[4*i:]) != 0 {
			i++
		}
		if i == pcSlots {
			return nil, ErrPCFull
		}
		le.PutUint16(slots[4*i:], item)
		le.PutUint16(slots[4*i+2:], uint16(left))
	}
	return []Write{{save1 + pcItems, slots}}, nil
}
````

- [ ] **Step 4: Run them to see them pass**

Run: `cd backend && go test ./internal/gen3/ -run TestPCItems -v && PPPP_TEST_ROMS=~/Downloads go test ./internal/emu/ -run TestPCItems -v`

Expected: `ok` for gen3 (new slot, top-up, cap and overflow, full PC, Emerald with no pointer); emu `PASS` or `SKIP` per ROM with no `.sav`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3/items.go backend/internal/gen3/items_test.go backend/internal/emu/items_test.go
git commit -m "gen3: PCItems, gifts into the PC's item storage"
```

### Task 2: worker, the shared hold and the gift op; fleet passthrough

**Files:**
- Create: `backend/internal/worker/gift.go`
- Modify: `backend/internal/worker/weather.go` (`hold`, `poke`, `unhold` out of `turfWeather`), `backend/internal/worker/worker.go` (`hmu`), `backend/internal/worker/link.go` (`AdminAsk.Item/Qty`, the `gift` op), `backend/internal/wire/wire.go` (comment), `backend/internal/fleet/admin.go`
- Test: `backend/internal/worker/gift_test.go`; the existing weather tests guard the refactor

**Interfaces:**
- Consumes: Task 1's `gen3.PCItems`, `gen3.ErrPCFull`; `gen3.ReadWhere(g, peek) (Where, bool)` and `Where.Free`; the worker's `console.peek`, `send`, `unhold`, `paused`, `holding`, `conn`; fleet's `link.ask`.
- Produces:
  - `func (f *worker.Fleet) Gift(pib int64, item, qty uint16) error` (`ErrNotRunning`, `ErrNotNow`, `ErrPCFull`)
  - `worker.ErrNotNow = errors.New("not now: the player is not free on the overworld")`, `worker.ErrPCFull = gen3.ErrPCFull`
  - `worker.AdminAsk{Op: "gift", Item, Qty uint16}`
  - `func (f *fleet.Fleet) Gift(pib int64, item, qty uint16) error`; `fleet.ErrNotNow`, `fleet.ErrPCFull` (mapped back from the answer's text)
  - `func (c *console) hold(fn func()) bool`, `func (c *console) poke(ws []gen3.Write)`

- [ ] **Step 1: Write the failing test**

Create `backend/internal/worker/gift_test.go`:

````go
package worker

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// TestGift puts 3 Great Balls into a Ruby 1.0 PC through a fake console on a pipe: written only while
// the player stands free on the overworld, inside one hold (Pause first, Resume last), read back.
func TestGift(t *testing.T) {
	const save1, main, lock = 0x02025734, 0x03001770, 0x030006A4 // gen3's rsSave1, rsMain, rsLock
	rom := make([]byte, 0xC0)
	copy(rom[0xAC:], "AXVE") // Ruby 1.0: CB2_Overworld 0x080543A4
	for _, c := range []struct {
		name   string
		cb2    uint32
		lock   byte
		full   bool
		paused bool
		want   error
	}{
		{"free on the overworld", 0x080543A4 | 1, 0, false, false, nil},
		{"in a battle", 0x08000001, 0, false, false, ErrNotNow},
		{"in a script (the PC)", 0x080543A4 | 1, 1, false, false, ErrNotNow},
		{"a full PC", 0x080543A4 | 1, 0, true, false, ErrPCFull},
		{"nobody watches", 0x080543A4 | 1, 0, false, true, ErrNotNow},
	} {
		b1 := make([]byte, 0x1AA0)
		if c.full {
			for i := range 50 {
				binary.LittleEndian.PutUint16(b1[0x498+4*i:], uint16(100+i))
				binary.LittleEndian.PutUint16(b1[0x498+4*i+2:], 1)
			}
		}
		regions := []struct {
			base uint32
			b    []byte
		}{{save1, b1}, {main + 4, binary.LittleEndian.AppendUint32(nil, c.cb2)}, {lock, []byte{c.lock}}}
		read := func(addr, n uint32) []byte {
			for _, m := range regions {
				if addr >= m.base && addr+n <= m.base+uint32(len(m.b)) {
					return m.b[addr-m.base : addr-m.base+n]
				}
			}
			return make([]byte, n)
		}
		ours, theirs := net.Pipe()
		con := &console{cart: Cart{Game: gen3.Ruby, ROM: rom}, conn: ours, paused: c.paused, peeked: make(chan []byte, 1)}
		got := make(chan []wire.Kind)
		go func() { // the console: records kinds, answers Peeks, applies Pokes
			var ks []wire.Kind
			for {
				k, p, err := wire.Read(theirs)
				if err != nil {
					got <- ks
					return
				}
				ks = append(ks, k)
				switch k {
				case wire.Peek:
					con.peeked <- append(bytes.Clone(p), read(binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:]))...)
				case wire.Poke:
					for ; len(p) >= 8; p = p[8+binary.LittleEndian.Uint32(p[4:]):] {
						n := binary.LittleEndian.Uint32(p[4:])
						copy(read(binary.LittleEndian.Uint32(p), n), p[8:8+n])
					}
				}
			}
		}()
		err := con.gift(3, 3)
		ours.Close()
		ks := <-got
		if !errors.Is(err, c.want) || (c.want == nil) != (err == nil) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
		pokes := 0
		for _, k := range ks {
			if k == wire.Poke {
				pokes++
			}
		}
		if wrote := c.want == nil; pokes != map[bool]int{true: 1}[wrote] ||
			wrote != (binary.LittleEndian.Uint16(b1[0x498:]) == 3 && binary.LittleEndian.Uint16(b1[0x49A:]) == 3) {
			t.Errorf("%s: %d pokes, first slot %x", c.name, pokes, b1[0x498:0x49C])
		}
		if !c.paused && (len(ks) < 2 || ks[0] != wire.Pause || ks[len(ks)-1] != wire.Resume) {
			t.Errorf("%s: sent %q, want a hold (Pause first, Resume last)", c.name, ks)
		}
		if c.paused && len(ks) != 0 {
			t.Errorf("%s: sent %q to a paused console", c.name, ks)
		}
	}
}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test ./internal/worker/ -run TestGift`

Expected: FAIL, `f.Gift undefined`.

- [ ] **Step 3: Implement**

Modify `backend/internal/worker/weather.go` and `worker.go`:

````diff
diff --git a/backend/internal/worker/weather.go b/backend/internal/worker/weather.go
index 79635b0..460c0db 100644
--- a/backend/internal/worker/weather.go
+++ b/backend/internal/worker/weather.go
@@ -48,38 +48,56 @@ func (c *console) turfWeather(s gen3.Snapshot, looks map[string]string, mine wro
 	if _, due := turfWant(g, s, looks, mine); !due {
 		return mine
 	}
+	c.hold(func() { // paused (nobody watches): the first read after Watch writes it
+		s, ok := gen3.Read(g, c.peek)
+		if !ok {
+			return
+		}
+		w, due := turfWant(g, s, looks, mine)
+		if !due {
+			return
+		}
+		ws, ok := gen3.SetWeather(g, c.peek, w)
+		if !ok {
+			return // the game is changing weather itself: the next read tries again
+		}
+		c.poke(ws) // not answered: a lost one shows at the next read and is written again
+		mine = wrote{s.MapGroup, s.MapNum, w}
+	})
+	return mine
+}
+
+// hold runs fn with the console paused, so fn's reads and writes see no frame in between, then
+// resumes it; false, fn not run, while the console is paused (nobody watches) or down. One hold at
+// a time (hmu): turf weather and gifts.
+func (c *console) hold(fn func()) bool {
+	c.hmu.Lock()
+	defer c.hmu.Unlock()
 	c.mu.Lock()
-	if c.paused { // nobody watches: the first read after Watch writes it
+	if c.paused || c.conn == nil {
 		c.mu.Unlock()
-		return mine
+		return false
 	}
 	c.holding = true
 	c.mu.Unlock()
 	c.send(wire.Pause, nil) // the console answers Peeks in order, after it, with no frame run
 	defer c.unhold()
-	s, ok := gen3.Read(g, c.peek)
-	if !ok {
-		return mine
-	}
-	w, due := turfWant(g, s, looks, mine)
-	if !due {
-		return mine
-	}
-	ws, ok := gen3.SetWeather(g, c.peek, w)
-	if !ok {
-		return mine // the game is changing weather itself: the next read tries again
-	}
+	fn()
+	return true
+}
+
+// poke sends writes as one Poke: the console applies them together, between two frames.
+func (c *console) poke(ws []gen3.Write) {
 	var p []byte
 	for _, x := range ws {
 		p = binary.LittleEndian.AppendUint32(p, x.Addr)
 		p = binary.LittleEndian.AppendUint32(p, uint32(len(x.Data)))
 		p = append(p, x.Data...)
 	}
-	c.send(wire.Poke, p) // not answered: a lost one shows at the next read and is written again
-	return wrote{s.MapGroup, s.MapNum, w}
+	c.send(wire.Poke, p)
 }
 
-// unhold ends turfWeather's pause: Resume, unless the lifecycle paused the console meanwhile. Sent
+// unhold ends a hold's pause: Resume, unless the lifecycle paused the console meanwhile. Sent
 // under c.mu so a lifecycle Pause cannot land before it; the console runs no frame while paused, so
 // it sends nothing that could block this write.
 func (c *console) unhold() {
diff --git a/backend/internal/worker/worker.go b/backend/internal/worker/worker.go
index f0453d6..6a4fdd5 100644
--- a/backend/internal/worker/worker.go
+++ b/backend/internal/worker/worker.go
@@ -120,7 +120,7 @@ func (f *Fleet) Watch(cart Cart) *Viewer {
 	v := &Viewer{C: ch, ch: ch, c: c}
 	c.mu.Lock()
 	c.viewers[v] = true
-	if c.paused && !c.holding { // a turfWeather hold resumes it when done
+	if c.paused && !c.holding { // a hold resumes it when done
 		c.sendLocked(wire.Resume, nil) // under c.mu: a hold's Pause cannot slip in before it
 	}
 	c.paused = false
@@ -200,7 +200,7 @@ type console struct {
 	viewers    map[*Viewer]bool
 	alone      time.Time // since when it has had no viewer
 	paused     bool
-	holding    bool // turfWeather paused it for a write (see unhold)
+	holding    bool // a hold paused it for a write (see hold, unhold)
 	keys       uint16
 	pressed    time.Time // the last key down, for active
 	conn       net.Conn  // nil while (re)starting
@@ -209,6 +209,7 @@ type console struct {
 	crashes    []time.Time // the supervisor's, in the last minute when written
 	restarting bool        // an admin killed the process: not a crash
 
+	hmu    sync.Mutex // one hold at a time; taken before c.mu, never under it
 	wmu    sync.Mutex // one writer at a time on conn
 	states chan []byte
 	pmu    sync.Mutex // one Peek at a time; taken before c.mu, never under it
````

Create `backend/internal/worker/gift.go`:

````go
package worker

import (
	"bytes"
	"errors"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

var (
	// ErrNotNow: the console is paused (nobody watches) or its player is not free on the overworld
	// (a battle, a menu, a script, the PC itself): the gift waits for a later report.
	ErrNotNow = errors.New("not now: the player is not free on the overworld")
	ErrPCFull = gen3.ErrPCFull
)

// Gift puts qty of item into the PC of the Pib's running console (gen3.PCItems), while the player
// stands free on the overworld; ErrNotRunning, ErrNotNow or ErrPCFull otherwise. The item lives in
// RAM until the game saves; the console's states keep it meanwhile.
func (f *Fleet) Gift(pib int64, item, qty uint16) error {
	f.mu.Lock()
	c := f.consoles[pib]
	f.mu.Unlock()
	if c == nil {
		return ErrNotRunning
	}
	return c.gift(item, qty)
}

// gift reads, writes and reads the write back in one hold: Emerald moves SaveBlock1 at map loads and
// battle starts, and a Poke is not answered, so the read back is the proof it landed.
func (c *console) gift(item, qty uint16) error {
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return ErrNotNow
	}
	err := ErrNotNow
	c.hold(func() {
		if w, ok := gen3.ReadWhere(r, c.peek); !ok || !w.Free {
			return
		}
		ws, werr := gen3.PCItems(r.Game, c.peek, item, qty)
		if werr != nil {
			if errors.Is(werr, ErrPCFull) {
				err = ErrPCFull
			}
			return
		}
		c.poke(ws)
		for _, w := range ws {
			if !bytes.Equal(c.peek(w.Addr, uint32(len(w.Data))), w.Data) {
				return // lost on the way (a console restarting): the next report tries again
			}
		}
		err = nil
	})
	return err
}
````

Modify `backend/internal/worker/link.go`, `backend/internal/wire/wire.go` and `backend/internal/fleet/admin.go`:

````diff
diff --git a/backend/internal/fleet/admin.go b/backend/internal/fleet/admin.go
index 9b7a5b6..b053f58 100644
--- a/backend/internal/fleet/admin.go
+++ b/backend/internal/fleet/admin.go
@@ -21,6 +21,8 @@ type (
 var (
 	ErrNotRunning = worker.ErrNotRunning
 	ErrNoSnapshot = worker.ErrNoSnapshot
+	ErrNotNow     = worker.ErrNotNow
+	ErrPCFull     = worker.ErrPCFull
 )
 
 // List is every console on every worker, by Pib, with the brain's viewers.
@@ -123,6 +125,10 @@ func (l *link) ask(pib int64, a worker.AdminAsk, out any) error {
 		return ErrNotRunning
 	case ErrNoSnapshot.Error():
 		return ErrNoSnapshot
+	case ErrNotNow.Error():
+		return ErrNotNow
+	case ErrPCFull.Error():
+		return ErrPCFull
 	default:
 		return errors.New(ans.Err)
 	}
@@ -143,3 +149,16 @@ func (f *Fleet) End(pib int64) error {
 	}
 	return c.l.ask(pib, worker.AdminAsk{Op: "end"}, nil)
 }
+
+// Gift puts qty of item into the PC of the Pib's console on its worker (worker.Fleet.Gift):
+// ErrNotRunning when it is not placed, ErrNotNow or ErrPCFull from the worker. It waits for the
+// worker's answer: never call it on a link's read loop.
+func (f *Fleet) Gift(pib int64, item, qty uint16) error {
+	f.mu.Lock()
+	c := f.consoles[pib]
+	f.mu.Unlock()
+	if c == nil {
+		return ErrNotRunning
+	}
+	return c.l.ask(pib, worker.AdminAsk{Op: "gift", Item: item, Qty: qty}, nil)
+}
diff --git a/backend/internal/wire/wire.go b/backend/internal/wire/wire.go
index 1ee016c..767e733 100644
--- a/backend/internal/wire/wire.go
+++ b/backend/internal/wire/wire.go
@@ -38,7 +38,7 @@ const (
 	Dropped    Kind = 'D' // worker → brain: the worker stopped watching; payload: why, for the player (may be empty)
 	Progress   Kind = 'g' // worker → brain: {run, snapshot, events} JSON, pib 0
 	Where      Kind = 'X' // worker → brain: {Run, Where} JSON (worker.Where), pib: the console's; while watched
-	Admin      Kind = 'Z' // brain → worker: {op, run, stamp} JSON (op: list, restart, snapshots, restore, end)
+	Admin      Kind = 'Z' // brain → worker: {op, run, stamp, item, qty} JSON (op: list, restart, snapshots, restore, end, gift)
 	Answer     Kind = 'z' // worker → brain: {err, data} JSON, to the last Admin
 )
 
diff --git a/backend/internal/worker/link.go b/backend/internal/worker/link.go
index d775c2d..1423fce 100644
--- a/backend/internal/worker/link.go
+++ b/backend/internal/worker/link.go
@@ -32,8 +32,9 @@ type Where struct {
 
 // AdminAsk is an Admin message's payload, AdminAnswer an Answer's (Err: the error's text).
 type AdminAsk struct {
-	Op         string // list, restart, snapshots, restore, end
+	Op         string // list, restart, snapshots, restore, end, gift
 	Run, Stamp int64
+	Item, Qty  uint16 // gift
 }
 type AdminAnswer struct {
 	Err  string
@@ -54,6 +55,8 @@ func (f *Fleet) admin(pib int64, a AdminAsk) AdminAnswer {
 		err = f.Restore(pib, a.Run, a.Stamp)
 	case "end":
 		f.End(pib, "You switched cartridge")
+	case "gift":
+		err = f.Gift(pib, a.Item, a.Qty)
 	default:
 		err = fmt.Errorf("unknown admin op %q", a.Op)
 	}
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go vet ./internal/worker/ ./internal/fleet/ && go test -count=1 ./internal/worker/ ./internal/fleet/`

Expected: `ok` twice (`TestGift` and the existing turf weather tests).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/worker backend/internal/wire/wire.go backend/internal/fleet/admin.go
git commit -m "worker: one hold at a time, the gift op; fleet.Gift"
```

### Task 3: report, the calendar

**Files:**
- Create: `backend/internal/report/calendar.go`
- Test: `backend/internal/report/calendar_test.go`

**Interfaces:**
- Consumes: nothing (stdlib `math/rand/v2`).
- Produces:
  - `type Grant struct { Item uint16 \`json:"item"\`; Name string \`json:"name"\`; Qty int \`json:"qty"\` }`
  - `func ItemName(id uint16) string`; `var Bonus Grant` (Nugget ×1)
  - `func plan(weeks int, seed uint64) []Grant` (7 per week); `var calendar = plan(30, 2026)`
  - `func rewardOf(day, streak int) (Grant, *Grant)` (day from 1; the bonus when `streak%7 == 0`)

- [ ] **Step 1: Write the failing test**

Create `backend/internal/report/calendar_test.go`:

````go
package report

import (
	"slices"
	"testing"
)

func TestPlan(t *testing.T) {
	if p := plan(planWeeks, planSeed); !slices.Equal(p, calendar) || len(p) != 210 {
		t.Fatal("the plan is not the same twice")
	}
	if slices.Equal(plan(planWeeks, 7), calendar) {
		t.Fatal("the seed changes nothing")
	}
	in := func(g Grant, pool []Grant) bool {
		return slices.ContainsFunc(pool, func(p Grant) bool {
			return p.Qty == g.Qty && (p.Item == g.Item || p.Item == stone && slices.Contains(stones, g.Item))
		})
	}
	if calendar[0] != grant(pokeBall, 5) {
		t.Errorf("day 1 = %+v, want the welcome's 5 Poké Balls", calendar[0])
	}
	for w := 1; w <= planWeeks; w++ {
		days := calendar[(w-1)*7 : w*7]
		for i, g := range days[:5] {
			if !in(g, common[phase(w, 3, 8)]) || slices.Contains(days[:i], g) {
				t.Errorf("week %d day %d = %+v: not a new one from its common pool", w, i+1, g)
			}
		}
		if w >= 3 && (!in(days[5], rare[phase(w, 8, 1<<30)]) || days[5].Item == days[4].Item) {
			t.Errorf("week %d day 6 = %+v", w, days[5])
		}
		i := w - 1
		if w > len(weekly) {
			i = 4 + (w-len(weekly)-1)%8
		}
		if !in(days[6], weekly[i:i+1]) {
			t.Errorf("week %d day 7 = %+v, want %+v", w, days[6], weekly[i])
		}
		for _, g := range days {
			if g.Name == "" || g.Qty < 1 {
				t.Errorf("week %d: %+v has no name", w, g)
			}
		}
	}
	if calendar[5] != grant(greatBall, 5) || calendar[12] != grant(ultraBall, 5) {
		t.Errorf("day 6 of weeks 1 and 2 = %+v, %+v", calendar[5], calendar[12])
	}
}

func TestRewardOf(t *testing.T) {
	if g, b := rewardOf(1, 1); g != calendar[0] || b != nil {
		t.Errorf("day 1 = %+v %+v", g, b)
	}
	if _, b := rewardOf(9, 7); b == nil || *b != Bonus {
		t.Errorf("a 7-tick streak: no bonus")
	}
	if _, b := rewardOf(14, 6); b != nil {
		t.Errorf("day 14 on a 6-tick streak: bonus %+v", b)
	}
	// Past the plan: weeks 5–12 again.
	if g, _ := rewardOf(211, 1); g != calendar[28] {
		t.Errorf("day 211 = %+v, want week 5's day 1 %+v", g, calendar[28])
	}
	if g, _ := rewardOf(211+56, 1); g != calendar[28] {
		t.Errorf("day 267 = %+v, want week 5's day 1 again", g)
	}
}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test ./internal/report/`

Expected: FAIL, `undefined: plan`.

- [ ] **Step 3: Implement**

Create `backend/internal/report/calendar.go`:

````go
package report

import "math/rand/v2"

// Item ids from pret's include/constants/items.h: the same numbers in Ruby, Sapphire and Emerald.
const (
	ultraBall    = 2
	greatBall    = 3
	pokeBall     = 4
	fullRestore  = 19
	hyperPotion  = 21
	superPotion  = 22
	revive       = 24
	maxRevive    = 25
	moomooMilk   = 29
	rareCandy    = 68
	ppUp         = 69
	ppMax        = 71
	maxRepel     = 84
	sunStone     = 93
	moonStone    = 94
	fireStone    = 95
	thunderStone = 96
	waterStone   = 97
	leafStone    = 98
	nugget       = 110
	sitrusBerry  = 142 // v2's Gold Berry: Gen 3 has none, the Sitrus Berry heals the same 30 HP
	amuletCoin   = 189
)

// ItemName is an item of the calendar by name ("Great Ball"); "" for any other id.
func ItemName(id uint16) string { return itemNames[id] }

var itemNames = map[uint16]string{ultraBall: "Ultra Ball", greatBall: "Great Ball", pokeBall: "Poké Ball",
	fullRestore: "Full Restore", hyperPotion: "Hyper Potion", superPotion: "Super Potion", revive: "Revive",
	maxRevive: "Max Revive", moomooMilk: "Moomoo Milk", rareCandy: "Rare Candy", ppUp: "PP Up", ppMax: "PP Max",
	maxRepel: "Max Repel", sunStone: "Sun Stone", moonStone: "Moon Stone", fireStone: "Fire Stone",
	thunderStone: "Thunderstone", waterStone: "Water Stone", leafStone: "Leaf Stone", nugget: "Nugget",
	sitrusBerry: "Sitrus Berry", amuletCoin: "Amulet Coin"}

// Grant is an item and how many of it.
type Grant struct {
	Item uint16 `json:"item"`
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

func grant(item uint16, qty int) Grant { return Grant{item, itemNames[item], qty} }

// stone stands for one of the six evolution stones in a pool: the plan draws which.
const stone = 0

var stones = []uint16{fireStone, waterStone, thunderStone, leafStone, moonStone, sunStone}

// The pools (v2's DailyRewards, its Pokémon left out): days 1–5 draw from common by phase (weeks
// 1–3, 4–8, 9 on), day 6 from rare by phase (weeks 3–8, 9 on) after Great Balls in week 1 and Ultra
// Balls in week 2, day 7 is weekly's entry for the week (13 of them; then weeks 5–12 again).
var (
	common = [][]Grant{
		{grant(superPotion, 3), grant(greatBall, 3), grant(maxRepel, 2), grant(revive, 1), grant(moomooMilk, 3), grant(pokeBall, 5)},
		{grant(greatBall, 5), grant(hyperPotion, 2), grant(revive, 2), grant(maxRepel, 3), grant(moomooMilk, 4), grant(ultraBall, 2), grant(sitrusBerry, 2)},
		{grant(ultraBall, 3), grant(hyperPotion, 3), grant(maxRevive, 1), grant(fullRestore, 1), grant(revive, 3), grant(maxRepel, 4), grant(sitrusBerry, 3)},
	}
	rare = [][]Grant{
		{grant(ultraBall, 5), grant(maxRevive, 2), grant(fullRestore, 2), grant(ppUp, 1), grant(rareCandy, 1), grant(nugget, 1)},
		{grant(ultraBall, 8), grant(maxRevive, 3), grant(fullRestore, 3), grant(ppUp, 2), grant(rareCandy, 2), grant(nugget, 2)},
	}
	weekly = []Grant{grant(rareCandy, 2), grant(stone, 1), grant(amuletCoin, 1), grant(ppUp, 2), grant(rareCandy, 3),
		grant(stone, 1), grant(nugget, 3), grant(ppUp, 3), grant(ppMax, 1), grant(stone, 1), grant(rareCandy, 3),
		grant(ppUp, 3), grant(rareCandy, 5)}
)

// Bonus is the streak bonus: every 7th tick claimed in a row.
var Bonus = grant(nugget, 1)

const (
	planWeeks = 30
	planSeed  = 2026
)

// calendar is the plan everyone shares: drawn once, with a fixed seed.
var calendar = plan(planWeeks, planSeed)

// plan draws weeks of rewards, one a day. Days 1–5 of a week are five different things from its
// common pool (day 1 of week 1 always 5 Poké Balls, the welcome); day 6 is the week's better one,
// never what day 5 was; day 7 the week's big one, a stone drawn here.
func plan(weeks int, seed uint64) []Grant {
	r := rand.New(rand.NewPCG(seed, seed))
	pick := func(g Grant) Grant {
		if g.Item == stone {
			return grant(stones[r.IntN(len(stones))], g.Qty)
		}
		return g
	}
	var out []Grant
	for w := 1; w <= weeks; w++ {
		bag := append([]Grant(nil), common[phase(w, 3, 8)]...)
		r.Shuffle(len(bag), func(i, j int) { bag[i], bag[j] = bag[j], bag[i] })
		if w == 1 { // the welcome: 5 Poké Balls first, then the rest of the pool
			for i, g := range bag {
				if g.Item == pokeBall {
					bag[0], bag[i] = bag[i], bag[0]
				}
			}
		}
		out = append(out, bag[:5]...)
		var six Grant
		switch w {
		case 1:
			six = grant(greatBall, 5)
		case 2:
			six = grant(ultraBall, 5)
		default:
			pool := rare[phase(w, 8, 1<<30)]
			six = pool[r.IntN(len(pool))]
			for six.Item == bag[4].Item {
				six = pool[r.IntN(len(pool))]
			}
		}
		out = append(out, six)
		i := w - 1
		if w > len(weekly) {
			i = 4 + (w-len(weekly)-1)%8
		}
		out = append(out, pick(weekly[i]))
	}
	return out
}

// phase is 0 up to week a, 1 up to week b, 2 after.
func phase(week, a, b int) int {
	switch {
	case week <= a:
		return 0
	case week <= b:
		return 1
	}
	return 2
}

// rewardOf is calendar day day's grant (from 1; past the plan, its weeks 5–12 again), and the streak
// bonus when streak, the ticks claimed in a row this one included, is a multiple of 7.
func rewardOf(day, streak int) (Grant, *Grant) {
	if n := len(calendar); day > n {
		day = 4*7 + (day-n-1)%(8*7) + 1
	}
	g := calendar[max(day, 1)-1]
	if streak > 0 && streak%7 == 0 {
		b := Bonus
		return g, &b
	}
	return g, nil
}
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go test -count=1 ./internal/report/ -run 'TestPlan|TestRewardOf' -v`

Expected: `--- PASS: TestPlan`, `--- PASS: TestRewardOf`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/report/calendar.go backend/internal/report/calendar_test.go
git commit -m "report: the reward calendar"
```

### Task 4: turf, the latest tick and its night

**Files:**
- Create: `backend/internal/turf/night.go`
- Test: `backend/internal/turf/turf_test.go` (`TestNight`)

**Interfaces:**
- Consumes: `ticks`, `zone_days`, `turf_points` (with `blackout`), `turf.Service.namer`, `weather()`, `gen3.Zones`, `runs.Side`, `turf.Top`.
- Produces:
  - `var turf.ErrNoTick`; `func (s *Service) Latest(ctx) (time.Time, error)` (the newest tick, `ErrNoTick` before the first)
  - `type Spot struct{ ID, Name string; Share float64 }` (Magma's share), `type Flip struct{ Zone, Name string; From, To runs.Side }`
  - `type Night struct{ Tick, Prev time.Time; Held map[runs.Side]int; Flips []Flip; Closest *Spot; WeekLeader runs.Side; Points float64; Tipped []string; MVP map[runs.Side]*Top; Weather map[string]int; AtRisk, NeedYou []Spot }`
  - `func (s *Service) Night(ctx, pib int64, side runs.Side) (Night, error)`

- [ ] **Step 1: Write the failing test**

Modify `backend/internal/turf/turf_test.go`:

````diff
diff --git a/backend/internal/turf/turf_test.go b/backend/internal/turf/turf_test.go
index d0a843b..2738407 100644
--- a/backend/internal/turf/turf_test.go
+++ b/backend/internal/turf/turf_test.go
@@ -2,6 +2,7 @@ package turf_test
 
 import (
 	"context"
+	"errors"
 	"fmt"
 	"maps"
 	"net/http"
@@ -587,3 +588,62 @@ func TestFeedAndWeek(t *testing.T) {
 		t.Errorf("aqua's feed starts %+v", aqua[0])
 	}
 }
+
+func TestNight(t *testing.T) {
+	ctx := context.Background()
+	s, db := setup(t)
+	if _, err := s.Night(ctx, 1, runs.Magma); !errors.Is(err, turf.ErrNoTick) {
+		t.Fatalf("before any tick: %v", err)
+	}
+	cami, cr := player(t, db, "cami", runs.Magma)
+	jo, jr := player(t, db, "jo", runs.Aqua)
+	// Monday's tick, as if it ran: Magma held Route 101 and 103, Aqua Route 102.
+	mon, tue := ams(2026, 11, 30, 21, 0), ams(2026, 12, 1, 21, 0)
+	if _, err := db.Exec(ctx, "INSERT INTO ticks (at) VALUES ($1)", mon); err != nil {
+		t.Fatal(err)
+	}
+	if _, err := db.Exec(ctx, `INSERT INTO zone_days (zone, tick, magma, aqua, holder) VALUES
+		('route-101', $1, 10, 0, 'magma'), ('route-102', $1, 0, 5, 'aqua'), ('route-103', $1, 6, 4, 'magma')`, mon); err != nil {
+		t.Fatal(err)
+	}
+	add(t, db, cami, cr, runs.Magma, "route-102", 20, tue.Add(-time.Hour)) // Cami tips Route 102
+	add(t, db, jo, jr, runs.Aqua, "route-101", 30, tue.Add(-time.Hour))    // Jo takes Route 101
+	add(t, db, cami, cr, runs.Aqua, "route-101", 1, tue.Add(-time.Hour))   // Cami's blackout: Aqua's ink, not her night
+	s.Now = func() time.Time { return tue.Add(time.Minute) }
+	if err := s.RunDue(ctx); err != nil {
+		t.Fatal(err)
+	}
+
+	n, err := s.Night(ctx, cami, runs.Magma)
+	if err != nil {
+		t.Fatal(err)
+	}
+	// After decay: Route 101 8.5/31 Aqua's, Route 102 20/4.25 Magma's, Route 103 5.1/3.4 Magma's.
+	spots := func(ss []turf.Spot) (ids []string) {
+		for _, s := range ss {
+			ids = append(ids, s.ID)
+		}
+		return
+	}
+	for _, c := range []struct{ name, got, want string }{
+		{"tick", fmt.Sprint(n.Tick.Equal(tue), n.Prev.Equal(mon)), "true true"},
+		{"held", fmt.Sprint(n.Held), "map[aqua:1 magma:2]"},
+		{"flips", fmt.Sprint(n.Flips), "[{route-101 Route 101 magma aqua} {route-102 Route 102 aqua magma}]"},
+		{"closest", n.Closest.ID, "route-103"},
+		{"week", string(n.WeekLeader), "aqua"},
+		{"points", fmt.Sprint(n.Points, n.Tipped), "20 [Route 102]"},
+		{"mvp", fmt.Sprintf("%s %v %s %v", n.MVP[runs.Magma].Name, n.MVP[runs.Magma].Points, n.MVP[runs.Aqua].Name, n.MVP[runs.Aqua].Points), "cami 20 jo 30"},
+		{"weather", fmt.Sprint(n.Weather), "map[rain:1 sun:2]"},
+		{"at risk", fmt.Sprint(spots(n.AtRisk)), "[route-103 route-102]"},
+		{"need you", fmt.Sprint(spots(n.NeedYou)), "[route-101]"},
+	} {
+		if c.got != c.want {
+			t.Errorf("%s = %s, want %s", c.name, c.got, c.want)
+		}
+	}
+	// Jo's night, Aqua's view: she tipped Route 101; Magma's two zones are hers to take.
+	n, err = s.Night(ctx, jo, runs.Aqua)
+	if err != nil || n.Points != 30 || fmt.Sprint(n.Tipped) != "[Route 101]" || fmt.Sprint(spots(n.NeedYou)) != "[route-103 route-102]" {
+		t.Fatalf("jo's night = %+v %v", n, err)
+	}
+}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test ./internal/turf/ -run TestNight`

Expected: FAIL, `s.Night undefined`.

- [ ] **Step 3: Implement**

Create `backend/internal/turf/night.go`:

````go
package turf

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var ErrNoTick = errors.New("no tick has run yet")

// Spot is a zone in the daily report: its id, name and Magma's share (0–1) at the tick.
type Spot struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
}

// Flip is a zone that changed hands at a tick ("" is nobody).
type Flip struct {
	Zone string    `json:"zone"`
	Name string    `json:"name"`
	From runs.Side `json:"from"`
	To   runs.Side `json:"to"`
}

// Night is the latest tick as one Pib on one side reads it in the daily report.
type Night struct {
	Tick, Prev time.Time         // the latest tick and the one before (the first tick: a day before it)
	Held       map[runs.Side]int // zones each side holds after it: the war's score
	Flips      []Flip            // zones that changed hands at it
	Closest    *Spot             // the zone both sides inked closest to 50/50; nil if none
	WeekLeader runs.Side         // more points counted in the 7 days up to it; "" a draw
	Points     float64           // the Pib's points counted at it (blackouts are the other side's)
	Tipped     []string          // zone names that flipped to the Pib's side with their points in
	MVP        map[runs.Side]*Top
	Weather    map[string]int // zones under each turf weather from it: "sun", "rain"
	AtRisk     []Spot         // the side's zones the other is closest to taking, 3 at most
	NeedYou    []Spot         // the other side's zones the side is closest to taking, 3 at most
}

// Latest is when the latest tick ran for; ErrNoTick before the first.
func (s *Service) Latest(ctx context.Context) (time.Time, error) {
	var at *time.Time
	if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks").Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("latest tick: %w", err)
	}
	if at == nil {
		return time.Time{}, ErrNoTick
	}
	return *at, nil
}

// margin is how far from 50/50 a share is: 0 is a dead heat.
func margin(share float64) float64 { return math.Abs(share - 0.5) }

// Night is the latest tick for pib on side: the war, their part in it, each side's MVP and the
// forecast. No Pib's zone is in it but the Pib's own tipped zones: a dark Pib stays hidden.
func (s *Service) Night(ctx context.Context, pib int64, side runs.Side) (Night, error) {
	n := Night{Held: map[runs.Side]int{runs.Magma: 0, runs.Aqua: 0}, Flips: []Flip{}, Tipped: []string{},
		MVP: map[runs.Side]*Top{}, Weather: map[string]int{"sun": 0, "rain": 0}, AtRisk: []Spot{}, NeedYou: []Spot{}}
	var err error
	if n.Tick, err = s.Latest(ctx); err != nil {
		return n, err
	}
	fail := func(err error) (Night, error) { return n, fmt.Errorf("night: %w", err) }
	var prev *time.Time
	if err := s.db.QueryRow(ctx, "SELECT max(at) FROM ticks WHERE at < $1", n.Tick).Scan(&prev); err != nil {
		return fail(err)
	}
	n.Prev = n.Tick.AddDate(0, 0, -1)
	if prev != nil {
		n.Prev = *prev
	}

	now, was := map[string]*tally{}, map[string]runs.Side{}
	var id string
	var m, a float64
	var h, w runs.Side
	rows, err := s.db.Query(ctx, `SELECT d.zone, d.magma, d.aqua, coalesce(d.holder, ''), coalesce(p.holder, '')
		FROM zone_days d LEFT JOIN zone_days p ON p.zone = d.zone AND p.tick = $2 WHERE d.tick = $1`, n.Tick, n.Prev)
	if err != nil {
		return fail(err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &m, &a, &h, &w}, func() error {
		now[id], was[id] = &tally{m, a, h}, w
		return nil
	}); err != nil {
		return fail(err)
	}
	other := other(side)
	for _, z := range gen3.Zones {
		t := now[z.ID]
		if t == nil {
			continue
		}
		v := view(z, t)
		spot := Spot{z.ID, z.Name, v.Share}
		if t.holder != "" {
			n.Held[t.holder]++
		}
		if t.holder != was[z.ID] {
			n.Flips = append(n.Flips, Flip{z.ID, z.Name, was[z.ID], t.holder})
		}
		if t.magma > 0 && t.aqua > 0 && (n.Closest == nil || margin(v.Share) < margin(n.Closest.Share)) {
			n.Closest = &spot
		}
		if t.holder != "" && !v.Contested {
			if wx := weather(z.ID, string(t.holder)); wx != "" {
				n.Weather[wx]++
			}
		}
		mine, theirs := t.magma, t.aqua
		if side == runs.Aqua {
			mine, theirs = theirs, mine
		}
		switch {
		case t.holder == side && theirs > 0:
			n.AtRisk = append(n.AtRisk, spot)
		case t.holder == other && mine > 0:
			n.NeedYou = append(n.NeedYou, spot)
		}
	}
	byClose := func(a, b Spot) int {
		return cmp.Or(cmp.Compare(margin(a.Share), margin(b.Share)), cmp.Compare(a.ID, b.ID))
	}
	slices.SortFunc(n.AtRisk, byClose)
	slices.SortFunc(n.NeedYou, byClose)
	n.AtRisk, n.NeedYou = n.AtRisk[:min(3, len(n.AtRisk))], n.NeedYou[:min(3, len(n.NeedYou))]

	week := map[runs.Side]float64{}
	var pts float64
	rows, err = s.db.Query(ctx, "SELECT side, sum(points) FROM turf_points WHERE tick > $1 AND tick <= $2 GROUP BY side",
		n.Tick.AddDate(0, 0, -7), n.Tick)
	if err != nil {
		return fail(err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&h, &pts}, func() error { week[h] = pts; return nil }); err != nil {
		return fail(err)
	}
	switch {
	case week[runs.Magma] > week[runs.Aqua]:
		n.WeekLeader = runs.Magma
	case week[runs.Aqua] > week[runs.Magma]:
		n.WeekLeader = runs.Aqua
	}

	mine := map[string]bool{}
	rows, err = s.db.Query(ctx, `SELECT zone, sum(points) FROM turf_points
		WHERE pib_id = $1 AND side = $2 AND tick = $3 AND source <> 'blackout' GROUP BY zone`, pib, side, n.Tick)
	if err != nil {
		return fail(err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&id, &pts}, func() error { mine[id], n.Points = true, n.Points+pts; return nil }); err != nil {
		return fail(err)
	}
	n.Points = round1(n.Points)
	for _, f := range n.Flips {
		if f.To == side && mine[f.Zone] {
			n.Tipped = append(n.Tipped, f.Name)
		}
	}

	names := s.namer(ctx)
	var who int64
	rows, err = s.db.Query(ctx, `SELECT DISTINCT ON (side) side, pib_id, sum(points) FROM turf_points
		WHERE tick = $1 AND source <> 'blackout' GROUP BY side, pib_id ORDER BY side, sum(points) DESC, pib_id`, n.Tick)
	if err != nil {
		return fail(err)
	}
	if _, err := pgx.ForEachRow(rows, []any{&h, &who, &pts}, func() error {
		n.MVP[h] = &Top{Pib: who, Name: names(who), Side: h, Points: round1(pts)}
		return nil
	}); err != nil {
		return fail(err)
	}
	return n, nil
}
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go test -count=1 ./internal/turf/`

Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/turf/night.go backend/internal/turf/turf_test.go
git commit -m "turf: Latest and Night, the facts of a tick"
```

### Task 5: dex, a day's server firsts; runs, who joined

**Files:**
- Modify: `backend/internal/dex/dex.go`, `backend/internal/runs/runs.go`
- Test: `backend/internal/dex/dex_test.go` (in `TestRecordAndList`), `backend/internal/runs/runs_test.go` (in `TestOnSide`)

**Interfaces:**
- Consumes: `dex_owners`, `dex.First`, `runs.Run`.
- Produces:
  - `func (s *dex.Service) FirstsBetween(ctx, from, to time.Time) ([]First, error)` (server-first catches whose `at` is in `[from, to)`, with name, side and species name)
  - `func (s *runs.Service) Joined(ctx, from, to time.Time) ([]Run, error)` (active runs started in `[from, to)`)

- [ ] **Step 1: Write the failing tests**

````diff
diff --git a/backend/internal/dex/dex_test.go b/backend/internal/dex/dex_test.go
index 350ea57..7f24265 100644
--- a/backend/internal/dex/dex_test.go
+++ b/backend/internal/dex/dex_test.go
@@ -132,6 +132,13 @@ func TestRecordAndList(t *testing.T) {
 	if len(w.firsts) != 1 || w.firsts[0] != (dex.First{Pib: w.runs["b"].PibID, Name: "b", Side: runs.Aqua, Species: 359}) {
 		t.Fatalf("firsts %+v", w.firsts)
 	}
+	// The daily report's firsts: Absol in its day; Bulbasaur never (b had one before records).
+	if fs, err := w.s.FirstsBetween(ctx, absolAt.Add(-time.Hour), absolAt.Add(time.Hour)); err != nil || len(fs) != 1 || fs[0] != w.firsts[0] {
+		t.Fatalf("firsts between = %+v %v", fs, err)
+	}
+	if fs, err := w.s.FirstsBetween(ctx, t0.Add(-time.Hour), t0.Add(time.Hour)); err != nil || len(fs) != 0 {
+		t.Fatalf("firsts around Bulbasaur = %+v %v", fs, err)
+	}
 	// c's first report, then a torn one: 11 new species at once is dropped.
 	w.record(t, "c", set(1), set(1))
 	w.record(t, "c", set(1), set(1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14))
diff --git a/backend/internal/runs/runs_test.go b/backend/internal/runs/runs_test.go
index 6b43d67..cb76666 100644
--- a/backend/internal/runs/runs_test.go
+++ b/backend/internal/runs/runs_test.go
@@ -6,6 +6,7 @@ import (
 	"io/fs"
 	"slices"
 	"testing"
+	"time"
 
 	"github.com/jackc/pgx/v5"
 	"github.com/jackc/pgx/v5/pgxpool"
@@ -157,6 +158,14 @@ func TestOnSide(t *testing.T) {
 	if old, err := s.Archived(ctx); err != nil || len(old) != 1 || old[0].PibID != a.ID || old[0].Active {
 		t.Fatalf("archived = %+v %v", old, err)
 	}
+	// Joined: active runs by when they started; a's archived run is not a newcomer.
+	if _, err := db.Exec(ctx, "UPDATE runs SET started_at = '2026-12-01T12:00:00Z' WHERE pib_id = $1", c.ID); err != nil {
+		t.Fatal(err)
+	}
+	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
+	if got, err := s.Joined(ctx, from, from.Add(24*time.Hour)); err != nil || len(got) != 1 || got[0].PibID != c.ID || got[0].Side != runs.Magma {
+		t.Fatalf("joined = %+v %v", got, err)
+	}
 }
 
 // TestOneRunPerPib runs migration 0010 again over Pibs with several runs: each keeps the run with
````

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test ./internal/dex/ ./internal/runs/`

Expected: FAIL, `s.FirstsBetween undefined`, `s.Joined undefined`.

- [ ] **Step 3: Implement**

````diff
diff --git a/backend/internal/dex/dex.go b/backend/internal/dex/dex.go
index 8ab5191..50c4348 100644
--- a/backend/internal/dex/dex.go
+++ b/backend/internal/dex/dex.go
@@ -295,3 +295,38 @@ func (s *Service) Record(ctx context.Context, runID int64, snap gen3.Snapshot) e
 	}
 	return nil
 }
+
+// FirstsBetween is the server-first catches in [from, to), oldest first: species whose first caught
+// row has a time in it. A species someone caught before records has no first.
+func (s *Service) FirstsBetween(ctx context.Context, from, to time.Time) ([]First, error) {
+	rows, err := s.db.Query(ctx, `SELECT species, pib_id FROM (SELECT DISTINCT ON (species) species, pib_id, at
+			FROM dex_owners WHERE kind = 'caught' ORDER BY species, at NULLS FIRST, pib_id) f
+		WHERE at >= $1 AND at < $2 ORDER BY at, species`, from, to)
+	if err != nil {
+		return nil, fmt.Errorf("firsts: %w", err)
+	}
+	out := []First{}
+	var f First
+	if _, err := pgx.ForEachRow(rows, []any{&f.Species, &f.Pib}, func() error { out = append(out, f); return nil }); err != nil {
+		return nil, fmt.Errorf("firsts: %w", err)
+	}
+	if len(out) == 0 {
+		return out, nil
+	}
+	n := names(s.read(ctx))
+	for i := range out {
+		p, err := s.pibs.ByID(ctx, out[i].Pib)
+		if err != nil {
+			return nil, fmt.Errorf("firsts: %w", err)
+		}
+		r, err := s.runs.Current(ctx, out[i].Pib)
+		if err != nil {
+			return nil, fmt.Errorf("firsts: %w", err)
+		}
+		out[i].Name, out[i].Side = p.Name, r.Side
+		if n != nil {
+			out[i].SpeciesName = n[out[i].Species-1]
+		}
+	}
+	return out, nil
+}
diff --git a/backend/internal/runs/runs.go b/backend/internal/runs/runs.go
index c6e4c45..569dfb3 100644
--- a/backend/internal/runs/runs.go
+++ b/backend/internal/runs/runs.go
@@ -187,3 +187,12 @@ func (s *Service) Archived(ctx context.Context) ([]Run, error) {
 	}
 	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Run, error) { return scan(row) })
 }
+
+// Joined is the active runs started in [from, to), oldest first: the Pibs who joined a side then.
+func (s *Service) Joined(ctx context.Context, from, to time.Time) ([]Run, error) {
+	rows, err := s.db.Query(ctx, "SELECT "+cols+" FROM runs WHERE active AND started_at >= $1 AND started_at < $2 ORDER BY started_at, id", from, to)
+	if err != nil {
+		return nil, err
+	}
+	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Run, error) { return scan(r) })
+}
````

- [ ] **Step 4: Run them to see them pass**

Run: `cd backend && go test -count=1 ./internal/dex/ ./internal/runs/`

Expected: `ok` twice.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/dex backend/internal/runs
git commit -m "dex: FirstsBetween; runs: Joined"
```

### Task 6: report, the service, migration 0013 and the HTTP side

**Files:**
- Create: `backend/migrations/0013_report_claims.sql`, `backend/internal/report/report.go`, `backend/internal/report/http.go`
- Modify: `backend/internal/arch_test.go` (the `report` row)
- Test: `backend/internal/report/report_test.go`

**Interfaces:**
- Consumes: Task 3's `rewardOf`, `Grant`; `runs.Service.Current`, `runs.Service.Joined` (Task 5), `runs.ErrNoRun`; `pibs.Service.ByID`; `platform/web` (`web.JSON`, `web.Error`, as the other handlers use); `testkit.Postgres`.
- Produces:
  - `var ErrNoTick, ErrClaimed`
  - `type Zone{ID, Name string; Share float64}`, `Flip{Zone, Name string; From, To runs.Side}`, `Who{Pib int64; Name string; Side runs.Side; Points float64 omitempty}`, `First{Pib int64; Name string; Side runs.Side; Species int; SpeciesName string}`, `War`, `You`, `Crowd`, `Forecast`
  - `type Night` (the field-for-field mirror of `turf.Night` with report's types: `Tick, Prev time.Time; War War; Points float64; Tipped []string; MVP map[runs.Side]*Who; Forecast Forecast`)
  - `type Reward{Day int; Grant (embedded); Bonus *Grant; Streak int; Claimed bool}`, `type Report{Tick; Side; War; You *You; Crowd; Forecast; Reward}`, `type Preview{Day, Streak int}`, `type Gift{ID, Pib int64; Item, Qty uint16}`
  - `type Service struct{ Tick func(ctx) (time.Time, error); NextTick func(time.Time) time.Time; Night func(ctx, int64, runs.Side) (Night, error); Firsts func(ctx, from, to time.Time) ([]First, error); Standing func(ctx, int64) (rank int, title string, ok bool) }`, `func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service`
  - `func (s *Service) Report(ctx, pib int64, pv *Preview) (Report, error)`, `Claim(ctx, pib, pv) (Reward, error)`, `Reset(ctx, pib) error`, `Pending(ctx, pib) ([]Gift, error)`, `Delivered(ctx, id int64) error`
  - `type Handlers struct{ S *Service; PibOf func(*http.Request) (int64, bool); Dev bool }` with `Report`, `Claim`, `Reset` (`409` on `ErrClaimed`, `404` on `ErrNoTick` and `runs.ErrNoRun`; `?day&streak` only when `Dev`)

- [ ] **Step 1: Write the failing test**

Create `backend/internal/report/report_test.go`:

````go
package report_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

var day0 = time.Date(2026, 12, 1, 19, 0, 0, 0, time.UTC) // a tick

// world is a report service whose latest tick is *tick (ticks a day apart), with Pibs who have runs.
type world struct {
	s    *report.Service
	db   *pgxpool.Pool
	tick *time.Time
	pib  map[string]int64
	rank int // Standing's answer
}

func newWorld(t *testing.T, names ...string) *world {
	t.Helper()
	ctx := context.Background()
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO cartridges (game, revision, sha1) VALUES ('ruby', '1.0', 'r')"); err != nil {
		t.Fatal(err)
	}
	ps := pibs.New(db)
	rs := runs.New(db, cs, ps)
	tick := day0
	w := &world{s: report.New(db, rs, ps), db: db, tick: &tick, pib: map[string]int64{}, rank: 5}
	w.s.Tick = func(context.Context) (time.Time, error) { return *w.tick, nil }
	w.s.NextTick = func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }
	w.s.Standing = func(context.Context, int64) (int, string, bool) { return w.rank, "Magma Youngster", true }
	w.s.Night = func(_ context.Context, pib int64, side runs.Side) (report.Night, error) {
		n := report.Night{Tick: *w.tick, Prev: w.tick.AddDate(0, 0, -1), Tipped: []string{}}
		if pib == w.pib["ana"] {
			n.Points, n.Tipped = 12.5, []string{"Route 104"}
		}
		return n, nil
	}
	for _, n := range names {
		p, err := ps.Ensure(ctx, n+"@x.io", n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := rs.Start(ctx, p.ID, "", carts.GameRuby); err != nil {
			t.Fatal(err)
		}
		w.pib[n] = p.ID
	}
	return w
}

func (w *world) gifts(t *testing.T, pib int64) (n int) {
	t.Helper()
	gs, err := w.s.Pending(context.Background(), pib)
	if err != nil {
		t.Fatal(err)
	}
	return len(gs)
}

// TestClaim: the calendar counts claims, the streak counts ticks in a row and pays a bonus on its
// 7th; a missed tick resets the streak, never the day; a tick pays once.
func TestClaim(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana")
	ana := w.pib["ana"]
	claim := func() report.Reward {
		t.Helper()
		r, err := w.s.Claim(ctx, ana, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	for i := 1; i <= 7; i++ {
		r := claim()
		if r.Day != i || r.Streak != i || !r.Claimed || r.Qty < 1 || r.Name == "" || (r.Bonus != nil) != (i == 7) {
			t.Fatalf("claim %d = %+v", i, r)
		}
		*w.tick = w.tick.AddDate(0, 0, 1)
	}
	if n := w.gifts(t, ana); n != 8 { // 7 days and the bonus
		t.Fatalf("%d gifts, want 8", n)
	}
	*w.tick = w.tick.AddDate(0, 0, 1) // a tick missed
	if r := claim(); r.Day != 8 || r.Streak != 1 || r.Bonus != nil {
		t.Fatalf("after a missed tick = %+v", r)
	}
	if _, err := w.s.Claim(ctx, ana, nil); !errors.Is(err, report.ErrClaimed) {
		t.Fatalf("the same tick again: %v", err)
	}

	// Two tabs at once: one claim pays.
	*w.tick = w.tick.AddDate(0, 0, 1)
	before := w.gifts(t, ana)
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Go(func() {
			_, err := w.s.Claim(ctx, ana, nil)
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	paid := 0
	for err := range errs {
		switch {
		case err == nil:
			paid++
		case !errors.Is(err, report.ErrClaimed):
			t.Fatal(err)
		}
	}
	if paid != 1 || w.gifts(t, ana)-before != 1 {
		t.Fatalf("%d claims paid, %d gifts", paid, w.gifts(t, ana)-before)
	}

	// A Pib without a run claims nothing.
	if _, err := w.s.Claim(ctx, 999, nil); !errors.Is(err, runs.ErrNoRun) {
		t.Fatalf("no run: %v", err)
	}
}

// TestReport: the reward before and after the claim, your day against your last claim, newcomers.
func TestReport(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana", "bo")
	ana, bo := w.pib["ana"], w.pib["bo"]
	if _, err := w.db.Exec(ctx, "UPDATE runs SET started_at = $1 WHERE pib_id = $2", day0.Add(-time.Hour), bo); err != nil {
		t.Fatal(err)
	}
	w.s.Firsts = func(_ context.Context, from, to time.Time) ([]report.First, error) {
		return []report.First{{Pib: bo, Name: "bo", Side: runs.Magma, Species: 359, SpeciesName: "ABSOL"}}, nil
	}

	r, err := w.s.Report(ctx, ana, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Reward.Claimed || r.Reward.Day != 1 || r.You == nil || r.You.Points != 12.5 || r.You.Rank != 5 || r.You.RankDelta != 0 ||
		r.You.Title != "" || len(r.Crowd.Newcomers) != 1 || r.Crowd.Newcomers[0].Name != "bo" || len(r.Crowd.Firsts) != 1 {
		t.Fatalf("report = %+v you %+v", r, r.You)
	}
	if r, _ := w.s.Report(ctx, bo, nil); r.You != nil {
		t.Fatalf("bo did not play: you = %+v", r.You)
	}
	paid, err := w.s.Claim(ctx, ana, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r, _ := w.s.Report(ctx, ana, nil); !r.Reward.Claimed || r.Reward.Grant != paid.Grant {
		t.Fatalf("after the claim: %+v, paid %+v", r.Reward, paid)
	}

	// The next tick: up two places since the claim, and a new title.
	*w.tick = w.tick.AddDate(0, 0, 1)
	w.rank = 3
	w.s.Standing = func(context.Context, int64) (int, string, bool) { return w.rank, "Magma Bug Catcher", true }
	r, err = w.s.Report(ctx, ana, nil)
	if err != nil || r.You.RankDelta != 2 || r.You.Title != "Magma Bug Catcher" || r.Reward.Day != 2 || r.Reward.Streak != 2 ||
		len(r.Crowd.Newcomers) != 0 {
		t.Fatalf("day 2 = %+v you %+v %v", r, r.You, err)
	}
	// A preview (dev tools) shows another day, and claiming it pays that day.
	if r, _ := w.s.Report(ctx, ana, &report.Preview{Day: 7, Streak: 7}); r.Reward.Day != 7 || r.Reward.Bonus == nil {
		t.Fatalf("preview = %+v", r.Reward)
	}
	if rw, err := w.s.Claim(ctx, ana, &report.Preview{Day: 7, Streak: 7}); err != nil || rw.Day != 7 || rw.Bonus == nil {
		t.Fatalf("claimed preview = %+v %v", rw, err)
	}
}

// TestHandlers: the codes, the dev preview only with dev tools, and Reset letting the tick pay again.
func TestHandlers(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, "ana")
	ana := w.pib["ana"]
	do := func(h report.Handlers, f func(report.Handlers) http.HandlerFunc, pib int64, query string) (int, string) {
		h.S, h.PibOf = w.s, func(context.Context) int64 { return pib }
		rec := httptest.NewRecorder()
		f(h)(rec, httptest.NewRequest("GET", "/"+query, nil))
		return rec.Code, rec.Body.String()
	}
	get := func(h report.Handlers) http.HandlerFunc { return h.Report }
	claim := func(h report.Handlers) http.HandlerFunc { return h.Claim }
	reset := func(h report.Handlers) http.HandlerFunc { return h.Reset }
	prod, dev := report.Handlers{}, report.Handlers{Dev: true}

	if code, _ := do(prod, get, 999, ""); code != 404 {
		t.Errorf("no run: %d", code)
	}
	if _, body := do(prod, get, ana, "?day=7&streak=7"); !strings.Contains(body, `"day":1,`) || !strings.Contains(body, `"bonus":null`) {
		t.Errorf("a preview without dev tools: %s", body)
	}
	if _, body := do(dev, get, ana, "?day=7&streak=7"); !strings.Contains(body, `"day":7,`) || strings.Contains(body, `"bonus":null`) {
		t.Errorf("a dev preview: %s", body)
	}
	if code, body := do(prod, claim, ana, ""); code != 200 || !strings.Contains(body, `"claimed":true`) {
		t.Errorf("claim = %d %s", code, body)
	}
	if code, _ := do(prod, claim, ana, ""); code != 409 {
		t.Errorf("claim again = %d", code)
	}
	// One gift landed, then a reset: the claim and the undelivered gifts go, the delivered stay.
	gs, _ := w.s.Pending(ctx, ana)
	if err := w.s.Delivered(ctx, gs[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(ctx, "INSERT INTO gifts (pib_id, tick, item, qty) VALUES ($1, $2, 4, 1)", ana, *w.tick); err != nil {
		t.Fatal(err)
	}
	if code, _ := do(dev, reset, ana, ""); code != 204 || w.gifts(t, ana) != 0 {
		t.Fatalf("reset = %d, %d gifts pending", code, w.gifts(t, ana))
	}
	var delivered int
	if err := w.db.QueryRow(ctx, "SELECT count(*) FROM gifts WHERE delivered_at IS NOT NULL").Scan(&delivered); err != nil || delivered != 1 {
		t.Fatalf("delivered gifts after a reset: %d %v", delivered, err)
	}
	if code, body := do(prod, claim, ana, ""); code != 200 || !strings.Contains(body, fmt.Sprintf(`"day":%d,`, 1)) {
		t.Errorf("claim after a reset = %d %s", code, body)
	}
	// Before the first tick: 404.
	w.s.Night = func(context.Context, int64, runs.Side) (report.Night, error) { return report.Night{}, report.ErrNoTick }
	if code, _ := do(prod, get, ana, ""); code != 404 {
		t.Errorf("no tick: %d", code)
	}
}
````

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test ./internal/report/`

Expected: FAIL, `undefined: report.New`.

- [ ] **Step 3: Implement**

Create `backend/migrations/0013_report_claims.sql`:

````sql
-- The daily report's reward (4c). One claim per Pib per tick, paid once (the primary key). day_n is
-- the calendar day (the Pib's claims so far + 1), streak the ticks claimed in a row with this one;
-- rank and title are the Pib's when they claimed, so the next report can say what changed.
CREATE TABLE daily_claims (
    pib_id     bigint NOT NULL REFERENCES pibs (id),
    tick       timestamptz NOT NULL,
    day_n      int NOT NULL,
    streak     int NOT NULL,
    item       int NOT NULL,
    qty        int NOT NULL,
    bonus_item int,
    bonus_qty  int,
    rank       int, -- NULL: no Trainer Score yet
    title      text NOT NULL DEFAULT '',
    claimed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (pib_id, tick)
);

-- Items on their way into a Pib's PC: a claim writes its gifts, the brain's delivery sets
-- delivered_at once the worker wrote them into the running game.
CREATE TABLE gifts (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id       bigint NOT NULL REFERENCES pibs (id),
    tick         timestamptz NOT NULL, -- the claim that paid it
    item         int NOT NULL,
    qty          int NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    delivered_at timestamptz
);
CREATE INDEX gifts_pending ON gifts (pib_id) WHERE delivered_at IS NULL;
````

Create `backend/internal/report/report.go`:

````go
// Package report owns the daily report (4c): last night's facts for one Pib, the reward calendar,
// the claims (daily_claims) and the gifts on their way into a Pib's PC (gifts). The facts come from
// other modules through funcs app wires; the gifts go into the games through app too.
package report

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

var (
	ErrNoTick  = errors.New("no tick has run yet")
	ErrClaimed = errors.New("today's reward is claimed already")
)

// Zone is a zone in the report: its id, name and Magma's share (0–1) at the tick.
type Zone struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Share float64 `json:"share"`
}

// Flip is a zone that changed hands at the tick ("" is nobody).
type Flip struct {
	Zone string    `json:"zone"`
	Name string    `json:"name"`
	From runs.Side `json:"from"`
	To   runs.Side `json:"to"`
}

// Who is a Pib in the report: never their email, never where they are.
type Who struct {
	Pib    int64     `json:"pib"`
	Name   string    `json:"name"`
	Side   runs.Side `json:"side"`
	Points float64   `json:"points,omitempty"`
}

// First is a server-first catch on the tick's day.
type First struct {
	Pib         int64     `json:"pib"`
	Name        string    `json:"name"`
	Side        runs.Side `json:"side"`
	Species     uint16    `json:"species"`
	SpeciesName string    `json:"speciesName"`
}

type War struct {
	Score      map[runs.Side]int `json:"score"` // zones held after the tick
	Flips      []Flip            `json:"flips"`
	Closest    *Zone             `json:"closest"`
	WeekLeader runs.Side         `json:"weekLeader"` // "" a draw
}

// You is the Pib's own day; nil in the report when they earned nothing at the tick.
type You struct {
	Points    float64  `json:"points"`
	Tipped    []string `json:"tipped"`    // zone names
	Rank      int      `json:"rank"`      // on the scoreboard now; 0 without a Score
	RankDelta int      `json:"rankDelta"` // places up since the last claim (down is negative)
	Title     string   `json:"title"`     // a title new since the last claim; "" none
}

type Crowd struct {
	MVP       map[runs.Side]*Who `json:"mvp"`
	Firsts    []First            `json:"firsts"`
	Newcomers []Who              `json:"newcomers"`
}

type Forecast struct {
	Weather map[string]int `json:"weather"` // zones under each turf weather: "sun", "rain"
	AtRisk  []Zone         `json:"atRisk"`
	NeedYou []Zone         `json:"needYou"`
}

// Night is what turf knows of the latest tick for one Pib (app wires turf.Night to it).
type Night struct {
	Tick, Prev time.Time
	War        War
	Points     float64
	Tipped     []string
	MVP        map[runs.Side]*Who
	Forecast   Forecast
}

// Reward is a calendar day's reward: its grant, the streak bonus, and whether it is claimed.
type Reward struct {
	Day     int    `json:"day"`
	Grant          // item, name, qty
	Bonus   *Grant `json:"bonus"`
	Streak  int    `json:"streak"`
	Claimed bool   `json:"claimed"`
}

// Report is the latest tick's report for one Pib.
type Report struct {
	Tick     time.Time `json:"tick"`
	Side     runs.Side `json:"side"`
	War      War       `json:"war"`
	You      *You      `json:"you"`
	Crowd    Crowd     `json:"crowd"`
	Forecast Forecast  `json:"forecast"`
	Reward   Reward    `json:"reward"`
}

// Preview is a dev tools reward: as if it were calendar day Day with streak Streak.
type Preview struct{ Day, Streak int }

// Gift is an item on its way into a Pib's PC.
type Gift struct {
	ID   int64
	Pib  int64
	Item uint16
	Qty  uint16
}

type Service struct {
	db   *pgxpool.Pool
	runs *runs.Service
	pibs *pibs.Service

	// Tick is the latest tick (turf.Latest); ErrNoTick before the first.
	Tick func(ctx context.Context) (time.Time, error)
	// NextTick is the tick after t (turf.NextTick): a claim keeps the streak when the Pib's last
	// claim was the tick before.
	NextTick func(t time.Time) time.Time
	// Night is the latest tick's facts for pib on side (turf.Night); ErrNoTick before the first.
	Night func(ctx context.Context, pib int64, side runs.Side) (Night, error)
	// Firsts is the server-first catches in [from, to) (dex.FirstsBetween). Nil: none.
	Firsts func(ctx context.Context, from, to time.Time) ([]First, error)
	// Standing is the Pib's scoreboard rank and title, with the side (score.Card); ok false without
	// a Score. Nil: none.
	Standing func(ctx context.Context, pib int64) (rank int, title string, ok bool)
}

func New(db *pgxpool.Pool, r *runs.Service, p *pibs.Service) *Service {
	return &Service{db: db, runs: r, pibs: p}
}

// claim is a daily_claims row.
type claim struct {
	tick        time.Time
	day, streak int
	item, qty   int
	bonus, bqty *int
	rank        *int
	title       string
	ok          bool // the row exists
}

func (c claim) reward() Reward {
	r := Reward{Day: c.day, Grant: grant(uint16(c.item), c.qty), Streak: c.streak, Claimed: true}
	if c.bonus != nil {
		b := grant(uint16(*c.bonus), *c.bqty)
		r.Bonus = &b
	}
	return r
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// claimOf is the Pib's claim of tick (at true), or their latest before it.
func claimOf(ctx context.Context, q querier, pib int64, tick time.Time, at bool) (claim, error) {
	op := "<"
	if at {
		op = "="
	}
	var c claim
	err := q.QueryRow(ctx, `SELECT tick, day_n, streak, item, qty, bonus_item, bonus_qty, rank, title FROM daily_claims
		WHERE pib_id = $1 AND tick `+op+` $2 ORDER BY tick DESC LIMIT 1`, pib, tick).
		Scan(&c.tick, &c.day, &c.streak, &c.item, &c.qty, &c.bonus, &c.bqty, &c.rank, &c.title)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	c.ok = err == nil
	return c, err
}

// next is the reward the Pib's claim of tick pays, after their last claim before it (last): the
// next calendar day; the streak goes on if last was the tick before, else starts again. A preview
// sets both.
func (s *Service) next(last claim, tick time.Time, pv *Preview) Reward {
	r := Reward{Day: 1, Streak: 1}
	if last.ok {
		r.Day = last.day + 1
		if s.NextTick(last.tick).Equal(tick) {
			r.Streak = last.streak + 1
		}
	}
	if pv != nil {
		r.Day, r.Streak = max(pv.Day, 1), max(pv.Streak, 1)
	}
	r.Grant, r.Bonus = rewardOf(r.Day, r.Streak)
	return r
}

// Report is the latest tick's report for pib: runs.ErrNoRun without a run, ErrNoTick before the
// first tick. pv (dev tools) previews an unclaimed reward.
func (s *Service) Report(ctx context.Context, pib int64, pv *Preview) (Report, error) {
	run, err := s.runs.Current(ctx, pib)
	if err != nil {
		return Report{}, err
	}
	n, err := s.Night(ctx, pib, run.Side)
	if err != nil {
		return Report{}, err
	}
	fail := func(err error) (Report, error) { return Report{}, fmt.Errorf("report: %w", err) }
	r := Report{Tick: n.Tick.UTC(), Side: run.Side, War: n.War, Forecast: n.Forecast,
		Crowd: Crowd{MVP: n.MVP, Firsts: []First{}, Newcomers: []Who{}}}
	this, err := claimOf(ctx, s.db, pib, n.Tick, true)
	if err != nil {
		return fail(err)
	}
	last, err := claimOf(ctx, s.db, pib, n.Tick, false)
	if err != nil {
		return fail(err)
	}
	if r.Reward = s.next(last, n.Tick, pv); this.ok {
		r.Reward = this.reward()
	}
	if n.Points > 0 {
		r.You = &You{Points: n.Points, Tipped: n.Tipped}
		if s.Standing != nil {
			if rank, title, ok := s.Standing(ctx, pib); ok {
				r.You.Rank = rank
				if last.ok && last.rank != nil {
					r.You.RankDelta = *last.rank - rank
				}
				if last.ok && last.title != "" && last.title != title {
					r.You.Title = title
				}
			}
		}
	}
	if s.Firsts != nil {
		if r.Crowd.Firsts, err = s.Firsts(ctx, n.Prev, n.Tick); err != nil {
			return fail(err)
		}
	}
	joined, err := s.runs.Joined(ctx, n.Prev, n.Tick)
	if err != nil {
		return fail(err)
	}
	for _, j := range joined {
		p, err := s.pibs.ByID(ctx, j.PibID)
		if err != nil {
			return fail(err)
		}
		r.Crowd.Newcomers = append(r.Crowd.Newcomers, Who{Pib: p.ID, Name: p.Name, Side: j.Side})
	}
	return r, nil
}

// Claim pays pib's reward for the latest tick: the claim and its gifts in one transaction, once
// (ErrClaimed after). runs.ErrNoRun without a run, ErrNoTick before the first tick. pv (dev tools)
// pays a previewed day.
func (s *Service) Claim(ctx context.Context, pib int64, pv *Preview) (Reward, error) {
	if _, err := s.runs.Current(ctx, pib); err != nil {
		return Reward{}, err
	}
	tick, err := s.Tick(ctx)
	if err != nil {
		return Reward{}, err
	}
	var rank *int
	var title string
	if s.Standing != nil {
		if n, t, ok := s.Standing(ctx, pib); ok {
			rank, title = &n, t
		}
	}
	var r Reward
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		last, err := claimOf(ctx, tx, pib, tick, false)
		if err != nil {
			return err
		}
		r = s.next(last, tick, pv)
		var bonus, bqty *int
		gifts := []Grant{r.Grant}
		if r.Bonus != nil {
			b := int(r.Bonus.Item)
			bonus, bqty = &b, &r.Bonus.Qty
			gifts = append(gifts, *r.Bonus)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO daily_claims (pib_id, tick, day_n, streak, item, qty, bonus_item, bonus_qty, rank, title)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT DO NOTHING`,
			pib, tick, r.Day, r.Streak, r.Item, r.Qty, bonus, bqty, rank, title)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrClaimed
		}
		for _, g := range gifts {
			if _, err := tx.Exec(ctx, "INSERT INTO gifts (pib_id, tick, item, qty) VALUES ($1, $2, $3, $4)", pib, tick, g.Item, g.Qty); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, ErrClaimed) {
		return Reward{}, ErrClaimed
	}
	if err != nil {
		return Reward{}, fmt.Errorf("claim: %w", err)
	}
	r.Claimed = true
	return r, nil
}

// Reset (dev tools) forgets pib's claim of the latest tick and its gifts not delivered yet, so the
// report plays again and Claim pays again.
func (s *Service) Reset(ctx context.Context, pib int64) error {
	tick, err := s.Tick(ctx)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM daily_claims WHERE pib_id = $1 AND tick = $2", pib, tick); err != nil {
			return fmt.Errorf("reset: %w", err)
		}
		if _, err := tx.Exec(ctx, "DELETE FROM gifts WHERE pib_id = $1 AND tick = $2 AND delivered_at IS NULL", pib, tick); err != nil {
			return fmt.Errorf("reset: %w", err)
		}
		return nil
	})
}

// Pending is pib's gifts not delivered yet, oldest first.
func (s *Service) Pending(ctx context.Context, pib int64) ([]Gift, error) {
	rows, err := s.db.Query(ctx, "SELECT id, pib_id, item, qty FROM gifts WHERE pib_id = $1 AND delivered_at IS NULL ORDER BY id", pib)
	if err != nil {
		return nil, fmt.Errorf("pending gifts: %w", err)
	}
	gs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Gift])
	if err != nil {
		return nil, fmt.Errorf("pending gifts: %w", err)
	}
	return gs, nil
}

// Delivered marks gift id as in its Pib's PC.
func (s *Service) Delivered(ctx context.Context, id int64) error {
	if _, err := s.db.Exec(ctx, "UPDATE gifts SET delivered_at = now() WHERE id = $1", id); err != nil {
		return fmt.Errorf("gift delivered: %w", err)
	}
	return nil
}
````

Create `backend/internal/report/http.go`:

````go
package report

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// Handlers serve the daily report. Their URLs and guards are in app/routes.go; PibOf gives the id
// of the Pib making the request; Dev (PPPP_DEV_TOOLS) lets ?day=N&streak=S preview a reward.
type Handlers struct {
	S     *Service
	PibOf func(context.Context) int64
	Dev   bool
}

// preview is ?day=N&streak=S under dev tools; nil otherwise, or without day.
func (h Handlers) preview(r *http.Request) *Preview {
	day, err := strconv.Atoi(r.URL.Query().Get("day"))
	if !h.Dev || err != nil {
		return nil
	}
	streak, _ := strconv.Atoi(r.URL.Query().Get("streak"))
	return &Preview{Day: day, Streak: streak}
}

// Report serves the latest tick's report for the Pib; 404 before the first tick or without a run.
func (h Handlers) Report(w http.ResponseWriter, r *http.Request) {
	rep, err := h.S.Report(r.Context(), h.PibOf(r.Context()), h.preview(r))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rep)
}

// Claim pays the latest tick's reward into the Pib's gifts: the Reward; 409 once claimed.
func (h Handlers) Claim(w http.ResponseWriter, r *http.Request) {
	rw, err := h.S.Claim(r.Context(), h.PibOf(r.Context()), h.preview(r))
	if err != nil {
		fail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, rw)
}

// Reset (dev tools) forgets the Pib's claim of the latest tick: the report plays again.
func (h Handlers) Reset(w http.ResponseWriter, r *http.Request) {
	if err := h.S.Reset(r.Context(), h.PibOf(r.Context())); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrClaimed):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNoTick), errors.Is(err, runs.ErrNoRun):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("report", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
````

Modify `backend/internal/arch_test.go`:

````diff
diff --git a/backend/internal/arch_test.go b/backend/internal/arch_test.go
index e23aa3f..82e46b4 100644
--- a/backend/internal/arch_test.go
+++ b/backend/internal/arch_test.go
@@ -29,6 +29,7 @@ var rules = []struct {
 	{"internal/ground", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs", "internal/carts"}},
 	{"internal/chat", []string{"internal/platform/", "internal/pibs", "internal/runs"}},
 	{"internal/alerts", []string{"internal/platform/", "internal/pibs"}},
+	{"internal/report", []string{"internal/platform/", "internal/runs", "internal/pibs"}},
 }
 
 // Go's test cache does not see `go list`'s input: run with -count=1 locally after moving imports (CI always does).
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd backend && go vet ./internal/report/ && go test -count=1 ./internal/report/ ./internal/`

Expected: `ok` for `report` (`TestClaim`, `TestReport`, `TestHandlers`, the calendar) and for `internal` (the arch test).

- [ ] **Step 5: Commit**

```bash
git add backend/migrations/0013_report_claims.sql backend/internal/report backend/internal/arch_test.go
git commit -m "report: claims, gifts queue and the report API"
```

### Task 7: app, the wiring, routes, gift delivery and docs

**Files:**
- Create: `backend/internal/app/report.go`
- Modify: `backend/internal/app/brain.go`, `backend/internal/app/routes.go`, `docs/architecture.md`
- Test: `backend/internal/app/report_test.go` (`TestGifts`), `backend/internal/app/routes_test.go` (`TestDevRoutes`)

**Interfaces:**
- Consumes: Task 2's `fleet.Fleet.Gift`, `fleet.ErrPCFull`; Task 4's `turf.Service.Latest`, `Night`, `turf.NextTick`; Task 5's `dex.Service.FirstsBetween`; `score.Service.Card` and `score.ErrNoScore`; Task 6's `report.New`, its fields, `Pending`, `Delivered`, `report.Handlers`; `hub.Send`; `runsSvc.ByID`.
- Produces:
  - `GET /api/v1/report`, `POST /api/v1/report/claim` (signed in); `DELETE /api/v1/dev/report` (dev tools only)
  - the live message `{"t":"gift","item":"Great Ball","qty":3}` when a gift lands, `{"t":"gift",...,"full":true}` once while the PC is full
  - `func gifts(runOf func(context.Context, int64) (runs.Run, error), re *report.Service, gift func(pib int64, item, qty uint16) error, send func(pib int64, v any)) func(run int64)`; `recorder(..., give func(run int64))`

- [ ] **Step 1: Write the failing tests**

Create `backend/internal/app/report_test.go`:

````go
package app

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// TestGifts: pending gifts land in order and each is toasted; a full PC stops the queue and is told
// once; "not now" waits quietly; delivered gifts are not written again.
func TestGifts(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var pib int64
	if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ('ana@x.io', 'Ana') RETURNING id").Scan(&pib); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO gifts (pib_id, tick, item, qty) VALUES ($1, now(), 3, 3), ($1, now(), 110, 1)", pib); err != nil {
		t.Fatal(err)
	}
	re := report.New(db, nil, nil)
	var answer error
	var wrote []uint16
	var sent []string
	give := gifts(func(_ context.Context, run int64) (runs.Run, error) { return runs.Run{ID: run, PibID: pib}, nil }, re,
		func(p int64, item, qty uint16) error {
			if p != pib {
				t.Fatalf("gift for pib %d", p)
			}
			if answer == nil {
				wrote = append(wrote, item)
			}
			return answer
		},
		func(_ int64, v any) {
			b, _ := json.Marshal(v)
			sent = append(sent, string(b))
		})

	answer = fleet.ErrNotNow // in a battle: nothing, quietly
	give(7)
	if len(sent) != 0 || len(wrote) != 0 {
		t.Fatalf("not now: sent %q", sent)
	}
	answer = fleet.ErrPCFull // told once, however many reports
	give(7)
	give(7)
	if len(sent) != 1 || sent[0] != `{"full":true,"item":"Great Ball","qty":3,"t":"gift"}` {
		t.Fatalf("full: sent %q", sent)
	}
	answer = nil // room made: both land, in order
	give(7)
	if len(wrote) != 2 || wrote[0] != 3 || wrote[1] != 110 || len(sent) != 3 || sent[2] != `{"item":"Nugget","qty":1,"t":"gift"}` {
		t.Fatalf("wrote %v, sent %q", wrote, sent)
	}
	give(7) // nothing left
	if gs, _ := re.Pending(ctx, pib); len(wrote) != 2 || len(gs) != 0 {
		t.Fatalf("again: wrote %v, %d pending", wrote, len(gs))
	}
}
````

Modify `backend/internal/app/routes_test.go`:

````diff
diff --git a/backend/internal/app/routes_test.go b/backend/internal/app/routes_test.go
index 7ecde60..2cea732 100644
--- a/backend/internal/app/routes_test.go
+++ b/backend/internal/app/routes_test.go
@@ -9,10 +9,13 @@ import (
 // The dev routes exist only with PPPP_DEV_TOOLS: 404 without, the sign-in guard with.
 func TestDevRoutes(t *testing.T) {
 	for on, want := range map[bool]int{false: http.StatusNotFound, true: http.StatusUnauthorized} {
-		rec := httptest.NewRecorder()
-		routes(handlers{devTools: on}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/dev/ghosts", nil))
-		if rec.Code != want {
-			t.Errorf("dev tools %v: %d, want %d", on, rec.Code, want)
+		for _, r := range []*http.Request{httptest.NewRequest(http.MethodPost, "/api/v1/dev/ghosts", nil),
+			httptest.NewRequest(http.MethodDelete, "/api/v1/dev/report", nil)} {
+			rec := httptest.NewRecorder()
+			routes(handlers{devTools: on}).ServeHTTP(rec, r)
+			if rec.Code != want {
+				t.Errorf("dev tools %v: %s %s %d, want %d", on, r.Method, r.URL.Path, rec.Code, want)
+			}
 		}
 	}
 }
````

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test ./internal/app/ -run 'TestGifts|TestDevRoutes'`

Expected: FAIL, `undefined: gifts`.

- [ ] **Step 3: Implement**

Create `backend/internal/app/report.go`:

````go
package app

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/dex"
	"github.com/tomassirio/PPPPv3/backend/internal/fleet"
	"github.com/tomassirio/PPPPv3/backend/internal/report"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/score"
	"github.com/tomassirio/PPPPv3/backend/internal/turf"
)

// night is report.Service.Night: turf's night in the report's words.
func night(t *turf.Service) func(context.Context, int64, runs.Side) (report.Night, error) {
	return func(ctx context.Context, pib int64, side runs.Side) (report.Night, error) {
		n, err := t.Night(ctx, pib, side)
		if errors.Is(err, turf.ErrNoTick) {
			return report.Night{}, report.ErrNoTick
		}
		if err != nil {
			return report.Night{}, err
		}
		zones := func(ss []turf.Spot) []report.Zone {
			out := []report.Zone{}
			for _, s := range ss {
				out = append(out, report.Zone(s))
			}
			return out
		}
		r := report.Night{Tick: n.Tick, Prev: n.Prev, Points: n.Points, Tipped: n.Tipped,
			War:      report.War{Score: n.Held, Flips: []report.Flip{}, WeekLeader: n.WeekLeader},
			MVP:      map[runs.Side]*report.Who{},
			Forecast: report.Forecast{Weather: n.Weather, AtRisk: zones(n.AtRisk), NeedYou: zones(n.NeedYou)}}
		for _, f := range n.Flips {
			r.War.Flips = append(r.War.Flips, report.Flip(f))
		}
		if n.Closest != nil {
			c := report.Zone(*n.Closest)
			r.War.Closest = &c
		}
		for side, m := range n.MVP {
			w := report.Who(*m)
			r.MVP[side] = &w
		}
		return r, nil
	}
}

// firsts is report.Service.Firsts: the Pokédex's server-first catches.
func firsts(d *dex.Service) func(context.Context, time.Time, time.Time) ([]report.First, error) {
	return func(ctx context.Context, from, to time.Time) ([]report.First, error) {
		fs, err := d.FirstsBetween(ctx, from, to)
		out := make([]report.First, 0, len(fs))
		for _, f := range fs {
			out = append(out, report.First(f))
		}
		return out, err
	}
}

// standing is report.Service.Standing: the trainer card's rank and title.
func standing(sc *score.Service) func(context.Context, int64) (int, string, bool) {
	return func(ctx context.Context, pib int64) (int, string, bool) {
		c, err := sc.Card(ctx, pib)
		if err != nil {
			if !errors.Is(err, score.ErrNoScore) {
				slog.Error("report: standing", "pib", pib, "err", err)
			}
			return 0, "", false
		}
		return c.Rank, c.Title, true
	}
}

// gifts delivers a run's Pib's pending gifts into their running game, oldest first, and tells the
// Pib on the live socket: {"t": "gift", "item": "Great Ball", "qty": 3}, or once with "full": true
// while the PC is full. The recorder calls it (in its own goroutine) with every report's run, so a
// gift waiting for a free overworld is tried again at the next report. One delivery per Pib at a
// time: two writes of the same gift would pay it twice.
//
// ponytail: a write the worker made whose answer is lost (the link drops right then) stays pending
// and is written again: the Pib gets it twice. Rare; an id in the game's memory would stop it.
// ponytail: two queries per report per running console; an in-memory set of Pibs with gifts when
// it shows.
func gifts(runOf func(context.Context, int64) (runs.Run, error), re *report.Service, gift func(pib int64, item, qty uint16) error, send func(pib int64, v any)) func(run int64) {
	var mu sync.Mutex
	busy, full := map[int64]bool{}, map[int64]bool{} // full: told already, until a gift lands
	return func(run int64) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		r, err := runOf(ctx, run)
		if err != nil {
			slog.Error("gifts: run", "run", run, "err", err)
			return
		}
		gs, err := re.Pending(ctx, r.PibID)
		if err != nil || len(gs) == 0 {
			if err != nil {
				slog.Error("gifts", "pib", r.PibID, "err", err)
			}
			return
		}
		mu.Lock()
		if busy[r.PibID] {
			mu.Unlock()
			return
		}
		busy[r.PibID] = true
		mu.Unlock()
		defer func() {
			mu.Lock()
			delete(busy, r.PibID)
			mu.Unlock()
		}()
		for _, g := range gs {
			msg := map[string]any{"t": "gift", "item": report.ItemName(g.Item), "qty": g.Qty}
			err := gift(r.PibID, g.Item, g.Qty)
			switch {
			case err == nil:
				if err := re.Delivered(ctx, g.ID); err != nil {
					slog.Error("gift delivered but not marked: it lands again", "gift", g.ID, "err", err)
					return
				}
				mu.Lock()
				delete(full, r.PibID)
				mu.Unlock()
				send(r.PibID, msg)
			case errors.Is(err, fleet.ErrPCFull):
				mu.Lock()
				told := full[r.PibID]
				full[r.PibID] = true
				mu.Unlock()
				if !told {
					msg["full"] = true
					send(r.PibID, msg)
				}
				return
			default: // not running, not on the overworld, no worker: the next report tries again
				return
			}
		}
	}
}
````

Modify `backend/internal/app/brain.go` and `routes.go`:

````diff
diff --git a/backend/internal/app/brain.go b/backend/internal/app/brain.go
index c9a8160..eca4cfe 100644
--- a/backend/internal/app/brain.go
+++ b/backend/internal/app/brain.go
@@ -33,6 +33,7 @@ import (
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/config"
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/live"
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/postgres"
+	"github.com/tomassirio/PPPPv3/backend/internal/report"
 	"github.com/tomassirio/PPPPv3/backend/internal/runs"
 	"github.com/tomassirio/PPPPv3/backend/internal/score"
 	"github.com/tomassirio/PPPPv3/backend/internal/turf"
@@ -123,7 +124,11 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 		return err != nil || dark // unknown: hidden
 	}
 	turfSvc.Dark = scoreSvc.Dark // and so does the team's feed
-	consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, scoreSvc, dexSvc, consoles.Notify, marks(marksSvc, runsSvc.ByID))
+	reportSvc := report.New(db, runsSvc, pibsSvc)
+	reportSvc.Tick, reportSvc.NextTick, reportSvc.Night = turfSvc.Latest, turf.NextTick, night(turfSvc)
+	reportSvc.Firsts, reportSvc.Standing = firsts(dexSvc), standing(scoreSvc)
+	give := gifts(runsSvc.ByID, reportSvc, consoles.Gift, hub.Send) // claimed rewards into the PCs
+	consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, scoreSvc, dexSvc, consoles.Notify, marks(marksSvc, runsSvc.ByID), give)
 	go groundSvc.Loop(ctx)
 	consoles.OnWhere = groundSvc.Move // ghosts and prints: the consoles' positions, pushed on /ws/live
 	chatSvc := chat.New(db, rdb, pibsSvc, runsSvc, chat.Limits{MaxLen: cfg.ChatMaxLen, Every: cfg.ChatEvery,
@@ -192,6 +197,7 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 			},
 		},
 		alerts: alerts.Handlers{S: alertsSvc, PibOf: pibOf},
+		report: report.Handlers{S: reportSvc, PibOf: pibOf, Dev: cfg.DevTools},
 		fleet: fleet.AdminHandlers{F: consoles,
 			RunOf: func(ctx context.Context, pib int64) (int64, error) {
 				r, err := runsSvc.Current(ctx, pib)
@@ -235,9 +241,10 @@ func RunBrain(ctx context.Context, cfg config.Config, version string) error {
 // recorder stores progress and pays turf points off the consoles' path: a game never waits on
 // Postgres. A full queue drops the update (the next one, at most 30 s later, carries the snapshot;
 // its events are lost). Earnings are toasted to the Pib's play sockets; the Score and the Pokédex
-// take it; then marks has the report (stains, footprints).
+// take it; then marks has the report (stains, footprints), and give, in its own goroutine (it waits
+// on the worker), delivers the run's Pib's claimed gifts.
 func recorder(ctx context.Context, f *feed.Service, t *turf.Service, sc *score.Service, dx *dex.Service, notify func(pib int64, text string),
-	marks func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool)) func(int64, gen3.Snapshot, []gen3.Event, bool) {
+	marks func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool), give func(run int64)) func(int64, gen3.Snapshot, []gen3.Event, bool) {
 	type update struct {
 		run    int64
 		snap   gen3.Snapshot
@@ -270,6 +277,7 @@ func recorder(ctx context.Context, f *feed.Service, t *turf.Service, sc *score.S
 				}
 				marks(wctx, u.run, u.snap, u.events, u.active)
 				cancel()
+				go give(u.run)
 			}
 		}
 	}()
diff --git a/backend/internal/app/routes.go b/backend/internal/app/routes.go
index cae1648..4851879 100644
--- a/backend/internal/app/routes.go
+++ b/backend/internal/app/routes.go
@@ -16,6 +16,7 @@ import (
 	"github.com/tomassirio/PPPPv3/backend/internal/ground"
 	"github.com/tomassirio/PPPPv3/backend/internal/pibs"
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
+	"github.com/tomassirio/PPPPv3/backend/internal/report"
 	"github.com/tomassirio/PPPPv3/backend/internal/runs"
 	"github.com/tomassirio/PPPPv3/backend/internal/score"
 	"github.com/tomassirio/PPPPv3/backend/internal/turf"
@@ -45,6 +46,7 @@ type handlers struct {
 	chat   chat.Handlers
 	me     pibs.Handlers
 	alerts alerts.Handlers
+	report report.Handlers
 	system system
 
 	devTools bool // PPPP_DEV_TOOLS: the /api/v1/dev routes exist (404 otherwise)
@@ -94,6 +96,10 @@ func routes(h handlers) *http.ServeMux {
 	signedIn("GET /api/v1/trainers/{pib}", h.score.Card)          // a trainer card
 	signedIn("GET /api/v1/trainers/{pib}/points", h.score.Points) // ?before=<award id>: 20 older Recent points
 
+	// The daily report (?day=N&streak=S previews a reward with PPPP_DEV_TOOLS)
+	signedIn("GET /api/v1/report", h.report.Report)       // the latest tick's facts and reward; 404 before the first tick
+	signedIn("POST /api/v1/report/claim", h.report.Claim) // the reward into the PC's queue; 409 once claimed
+
 	// The Pibs' Pokédex
 	signedIn("GET /api/v1/dex", h.dex.List)                 // every species, the firsts, the top first catchers
 	signedIn("GET /api/v1/dex/{n}", h.dex.Card)             // one species by National Dex number
@@ -129,6 +135,7 @@ func routes(h handlers) *http.ServeMux {
 	if h.devTools {
 		signedIn("POST /api/v1/dev/ghosts", h.ground.AddBot) // {game, gender, side, group, num, x, y, gait, walk}
 		signedIn("DELETE /api/v1/dev/ghosts", h.ground.ClearBots)
+		signedIn("DELETE /api/v1/dev/report", h.report.Reset) // the latest tick's claim forgotten: the report plays again
 	}
 
 	// Chat (sending is HTTP; lines arrive on /ws/live)
````

Modify `docs/architecture.md`:

````diff
diff --git a/docs/architecture.md b/docs/architecture.md
index dc75d3b..22eafc9 100644
--- a/docs/architecture.md
+++ b/docs/architecture.md
@@ -28,21 +28,22 @@ the map below is where things go, not a list of empty folders to create.
 | `pibs` | Pibs, allowlist, access requests, handles (made in the database at insert, changed in Settings), admin mutes | `platform` |
 | `runs` | A Pib's run (one, for good: no switching; older runs archived, their files in `<data>/archive`): side from the cartridge, strength guard | `platform`, `pibs`, `carts` |
 | `carts` | ROM store, supported revisions, patch pipeline | `platform` |
-| `fleet` | Brain side of the consoles: placement on workers, viewers, input, the play and worker sockets, zone looks to workers and play sockets, console admin over the link, ending a console after a switch | `platform`, `wire`, `gen3`, `worker` |
-| `worker` | Worker side: console supervisor (crash restart, states, lifecycle, the game reader, turf weather writes, the replay ask on a blackout, admin list/restart/restore), brain link | `platform`, `wire`, `gen3` |
+| `fleet` | Brain side of the consoles: placement on workers, viewers, input, the play and worker sockets, zone looks to workers and play sockets, console admin over the link, ending a console after a switch, gifts into a console's PC | `platform`, `wire`, `gen3`, `worker` |
+| `worker` | Worker side: console supervisor (crash restart, states, lifecycle, the game reader, turf weather writes and gifts into the PC (one hold at a time), the replay ask on a blackout, admin list/restart/restore), brain link | `platform`, `wire`, `gen3` |
 | `feed` | `game_events` (and each species' first seen and catch per run), each run's progress (live fan-out later) | `platform`, `gen3` |
-| `turf` | Zones' points ledger, the daily tick (21:00 Buenos Aires by default; `PPPP_TURF_TICK`, `PPPP_TURF_TZ`) (decay, holders, the week), each zone's look at the tick, each side's strength (Trainer Score × turf held) and handicap, each Pib's turf total, the turf and team APIs (and the region map picture, drawn by `app` from a cartridge), `OnFlip` after a tick (each zone a side lost) | `platform`, `gen3`, `runs`, `pibs` |
+| `turf` | Zones' points ledger, the daily tick (21:00 Buenos Aires by default; `PPPP_TURF_TICK`, `PPPP_TURF_TZ`) (decay, holders, the week), each zone's look at the tick, each side's strength (Trainer Score × turf held) and handicap, each Pib's turf total, the turf and team APIs (and the region map picture, drawn by `app` from a cartridge), `OnFlip` after a tick (each zone a side lost), the latest tick's night for the daily report (`Night`) | `platform`, `gen3`, `runs`, `pibs` |
 | `score` | The Trainer Score (0–1000, each part at its best, the title) and Points (the ledger, paid once, daily caps at the tick, server firsts), species tiers from the cartridges' base stats, the scoreboard and trainer card APIs, `OnTitle` | `platform`, `gen3`, `runs`, `pibs` |
-| `dex` | The Pibs' Pokédex: who saw and caught each species (`dex_owners`, from every report's Pokédex flags) and who was first, by side; species names, front sprites (PNG, in memory) and where each lives wild per game, from the cartridges; the Pokédex APIs, `OnFirst` (a server-first catch) | `platform`, `gen3`, `runs`, `pibs`, `carts` |
+| `dex` | The Pibs' Pokédex: who saw and caught each species (`dex_owners`, from every report's Pokédex flags) and who was first, by side; species names, front sprites (PNG, in memory) and where each lives wild per game, from the cartridges; the Pokédex APIs, `OnFirst` (a server-first catch), a day's server firsts for the daily report | `platform`, `gen3`, `runs`, `pibs`, `carts` |
 | `ground` | What Pibs share on the map: positions (the consoles' `Where` stream, in memory), ghosts per map key, the ghosts' sprite sheets cut from the cartridges in memory, dev ghosts (`PPPP_DEV_TOOLS`), notes on tiles (Postgres) and their word lists from the cartridges; bloodstains (Redis), their replay GIFs (files) and reactions, prints in the game and footprints on the turf map, going dark (Redis); `OnEnter` hooks send each layer's part of the live `ground` message | `platform`, `gen3`, `runs`, `pibs`, `carts` |
 | `chat` | The four channels (team, all, dm, say): lines, who they reach, mentions and the pings they make (`OnPing`), rate limits, mute checks, delete, history and its retention, the people list | `platform`, `pibs`, `runs` |
 | `alerts` | The bell: alerts (DMs, mentions, zones a side lost, stain reactions) in Postgres with a read mark, pushed on the live socket; the Brevo mailer, its start check and the email digest | `platform`, `pibs` |
+| `report` | The daily report (4c): the latest tick's facts for one Pib (from `turf`, `score`, `dex` through funcs `app` wires), the reward calendar (a Go table), claims (`daily_claims`, paid once per tick) and the gifts queue into the PC (`gifts`, delivered by `app` through `fleet`), the report APIs and the dev reset | `platform`, `runs`, `pibs` |
 | `emu` | cgo libmgba wrapper and the console process loop: frames out, the replay ring (the last 5 s) and its GIF | `wire` |
 | `wire` | Messages between console, worker and brain (Where: a watched player's position; Replay: a blackout's last 5 s as a GIF) | nothing |
-| `gen3` | Pure Gen 3 RAM, save and ROM reader (the party and PC boxes, the Score's flags and counters); national and Hoenn Dex, key items, base-stat totals, front sprites and wild slots; Hoenn zones, the map-to-zone and map key tables, turf weather, the player's position (Where), the per-revision ROM table (player sprite sheets, note words, the region map) | nothing |
+| `gen3` | Pure Gen 3 RAM, save and ROM reader (the party and PC boxes, the Score's flags and counters); national and Hoenn Dex, key items, base-stat totals, front sprites and wild slots; Hoenn zones, the map-to-zone and map key tables, turf weather, the PC's item storage (gifts), the player's position (Where), the per-revision ROM table (player sprite sheets, note words, the region map) | nothing |
 
 `backend/internal/arch_test.go` enforces the "may import" column for `platform`, `emu`, `wire`,
-`fleet`, `worker`, `feed`, `turf`, `score`, `dex`, `ground`, `chat`, `alerts` and `gen3`, and that only `cmd/` imports `app`. Add a row there when a new rule matters.
+`fleet`, `worker`, `feed`, `turf`, `score`, `dex`, `ground`, `chat`, `alerts`, `report` and `gen3`, and that only `cmd/` imports `app`. Add a row there when a new rule matters.
 
 ## Conventions
 
````

- [ ] **Step 4: Run them to see them pass**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./internal/app/ ./internal/`

Expected: no gofmt output; `ok` twice.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/app docs/architecture.md
git commit -m "app: wire the daily report and deliver gifts after each report"
```

### Task 8: frontend, the API, the host lines and the gift bubble

**Files:**
- Create: `frontend/src/lib/report.ts`
- Modify: `frontend/src/lib/api.ts`, `alerts.ts`, `live.svelte.ts`, `icons.ts`, `AlertBubbles.svelte`
- Test: `frontend/src/lib/report.test.ts`, `frontend/src/lib/alerts.test.ts`

**Interfaces:**
- Consumes: the JSON of Tasks 6 and 7 (`GET /api/v1/report`, `POST /api/v1/report/claim`, `DELETE /api/v1/dev/report`, the live `gift` message); `api()` with its `ok` statuses list; `Side`; `live.bubble`, `Card`, `Bubble`.
- Produces:
  - `api.ts`: types `ReportZone`, `ReportWho`, `Grant`, `Reward`, `Report`, `GiftNews`; `report(preview = '')` (`null` on 404), `claimReward(preview = '')`, `resetReport()`
  - `report.ts`: `type Host = 'cinder' | 'marlin'`, `Segment`, `Said{host, segment, text, salty, href?}`, `hostOf`, `hostName`, `hash(s)`, `loser(r)`, `list(names)`, `grantText(g)`, `rewardText(w)`, `lines(r): Said[]`
  - `alerts.ts`: `Bubble.kind` gains `'gift'`; `giftCard(g: {item, qty, full?}, landed: boolean): Card`
  - `icons.gift`, `icons.report`

- [ ] **Step 1: Write the failing tests**

Create `frontend/src/lib/report.test.ts`:

````ts
// node --test (npm test): the daily report's lines.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { hash, lines, list, loser, rewardText } from './report.ts';
import type { Report } from './api.ts';

const report = (over: Partial<Report> = {}): Report => ({
	tick: '2026-12-08T19:00:00Z',
	side: 'magma',
	war: {
		score: { magma: 20, aqua: 23 },
		flips: [{ zone: 'route-104', name: 'Route 104', from: 'magma', to: 'aqua' }],
		closest: { id: 'route-110', name: 'Route 110', share: 0.52 },
		weekLeader: 'aqua'
	},
	you: { points: 41.5, tipped: [], rank: 7, rankDelta: 2, title: '' },
	crowd: { mvp: { magma: { pib: 1, name: 'Ana', side: 'magma', points: 60 } }, firsts: [], newcomers: [] },
	forecast: { weather: { sun: 18, rain: 21 }, atRisk: [{ id: 'route-110', name: 'Route 110', share: 0.52 }], needYou: [] },
	reward: { day: 12, item: 3, name: 'Great Ball', qty: 3, bonus: null, streak: 4, claimed: false },
	...over
});

test('the loser is the side holding fewer zones; a tie has none', () => {
	assert.equal(loser(report()), 'magma');
	assert.equal(loser(report({ war: { ...report().war, score: { magma: 5, aqua: 5 } } })), null);
});

test("the losing side's host is salty, the winner opens", () => {
	const ls = lines(report());
	assert.equal(ls[0].host, 'marlin'); // Aqua won the night
	assert.equal(ls[0].salty, false);
	const war = ls.filter((l) => l.segment === 'war');
	assert.equal(war[1].host, 'cinder');
	assert.equal(war[1].salty, true);
	assert.match(war[1].text, /Route 104/);
	assert.match(war[1].text, /Route 110, 52–48/);
});

test('segments with no data are skipped', () => {
	const quiet = report({
		you: null,
		crowd: { mvp: {}, firsts: [], newcomers: [] },
		forecast: { weather: { sun: 0, rain: 0 }, atRisk: [], needYou: [] }
	});
	assert.deepEqual([...new Set(lines(quiet).map((l) => l.segment))], ['war', 'reward']);
	const full = lines(report({ crowd: { mvp: {}, firsts: [{ pib: 2, name: 'Bo', side: 'aqua', species: 359, speciesName: 'ABSOL' }], newcomers: [] } }));
	assert.deepEqual([...new Set(full.map((l) => l.segment))], ['war', 'you', 'crowd', 'forecast', 'reward']);
	assert.ok(full.length >= 6 && full.length <= 8, `${full.length} lines`);
});

test('your day, the forecast link and the reward', () => {
	const ls = lines(report({ forecast: { weather: { sun: 1, rain: 2 }, atRisk: [], needYou: [{ id: 'route-111', name: 'Route 111', share: 0.3 }] } }));
	const you = ls.find((l) => l.segment === 'you');
	assert.equal(you?.host, 'cinder');
	assert.match(you!.text, /41\.5 points.*Up 2 to #7/);
	const fc = ls.find((l) => l.segment === 'forecast');
	assert.equal(fc?.href, '/turf/route-111');
	assert.equal(ls.at(-1)?.text, 'Day 12 of your calendar: 3× Great Ball.');
	assert.equal(
		rewardText({ day: 7, item: 68, name: 'Rare Candy', qty: 2, bonus: { item: 110, name: 'Nugget', qty: 1 }, streak: 7, claimed: false }),
		'Day 7 of your calendar: 2× Rare Candy, plus a 7-tick streak bonus: 1× Nugget.'
	);
});

test('a tick always reads the same; ticks differ', () => {
	assert.deepEqual(lines(report()), lines(report()));
	assert.equal(hash('a'), hash('a'));
	const texts = new Set(['07', '08', '09', '10', '11'].map((d) => lines(report({ tick: `2026-12-${d}T19:00:00Z` }))[0].text));
	assert.ok(texts.size > 1, 'every tick read the same opener');
});

test('list', () => {
	assert.equal(list(['A']), 'A');
	assert.equal(list(['A', 'B']), 'A and B');
	assert.equal(list(['A', 'B', 'C']), 'A, B and C');
	assert.equal(list(['A', 'B', 'C', 'D']), 'A, B and 2 more');
});
````

Modify `frontend/src/lib/alerts.test.ts`:

````diff
diff --git a/frontend/src/lib/alerts.test.ts b/frontend/src/lib/alerts.test.ts
index adcf959..77ba91d 100644
--- a/frontend/src/lib/alerts.test.ts
+++ b/frontend/src/lib/alerts.test.ts
@@ -1,7 +1,7 @@
 // node --test (npm test): the bell's pure logic.
 import { test } from 'node:test';
 import assert from 'node:assert/strict';
-import { badge, stack, bubblesOn, ago, alertHref, card, group } from './alerts.ts';
+import { badge, stack, bubblesOn, ago, alertHref, card, giftCard, group } from './alerts.ts';
 import type { Alert } from './api.ts';
 
 const alert = (id: number, kind: Alert['kind'] = 'flip'): Alert => ({ id, kind, text: `a${id}`, ref: '', at: '2026-12-08T12:00:00Z', read: false });
@@ -85,3 +85,10 @@ test('alertHref', () => {
 	assert.equal(href('dm', 'team:42'), null);
 	assert.equal(href('stain', '9'), null);
 });
+
+test('giftCard: on its way, landed, PC full', () => {
+	const g = { item: 'Great Ball', qty: 3 };
+	assert.equal(giftCard(g, false).title, '3× Great Ball on its way');
+	assert.equal(giftCard(g, true).title, '3× Great Ball in your PC');
+	assert.equal(giftCard({ ...g, full: true }, false).title, 'PC full, make room');
+});
````

- [ ] **Step 2: Run them to see them fail**

Run: `cd frontend && node --test src/lib/report.test.ts src/lib/alerts.test.ts`

Expected: FAIL, `Cannot find module './report.ts'` and `giftCard` not exported.

- [ ] **Step 3: Implement**

Modify `frontend/src/lib/api.ts`:

````diff
diff --git a/frontend/src/lib/api.ts b/frontend/src/lib/api.ts
index 34fb4a0..fb17ee6 100644
--- a/frontend/src/lib/api.ts
+++ b/frontend/src/lib/api.ts
@@ -180,6 +180,33 @@ export class WaitError extends Error {
 /** A bell alert: a DM, a mention, a zone your side lost, a reaction to your stain. Also pushed live as {t: 'alert', ...}. */
 export type Alert = { id: number; kind: 'dm' | 'mention' | 'flip' | 'stain'; text: string; ref: string; at: string; read: boolean };
 export type Alerts = { alerts: Alert[]; unread: number };
+/** The daily report (4c): the latest tick as you read it. A zone's share is Magma's (0–1). */
+export type ReportZone = { id: string; name: string; share: number };
+export type ReportWho = { pib: number; name: string; side: Side; points?: number };
+export type Grant = { item: number; name: string; qty: number };
+/** A calendar day's reward: its grant, the streak bonus (every 7th tick claimed in a row). */
+export type Reward = Grant & { day: number; bonus: Grant | null; streak: number; claimed: boolean };
+export type Report = {
+	tick: string;
+	side: Side;
+	war: {
+		score: Record<Side, number>;
+		flips: { zone: string; name: string; from: Side | ''; to: Side | '' }[];
+		closest: ReportZone | null;
+		weekLeader: Side | '';
+	};
+	/** null: you earned nothing at the tick. rankDelta: places up since your last claim; title: new since then. */
+	you: { points: number; tipped: string[]; rank: number; rankDelta: number; title: string } | null;
+	crowd: {
+		mvp: Partial<Record<Side, ReportWho>>;
+		firsts: (ReportWho & { species: number; speciesName: string })[];
+		newcomers: ReportWho[];
+	};
+	forecast: { weather: { sun: number; rain: number }; atRisk: ReportZone[]; needYou: ReportZone[] };
+	reward: Reward;
+};
+/** /ws/live "gift": a claimed reward landed in your PC, or (full) waits for room there. */
+export type GiftNews = { t: 'gift'; item: string; qty: number; full?: boolean };
 /** A note on a tile, as you read it. text is one or two lines, split by "\n". */
 export type NoteView = {
 	id: number;
@@ -297,6 +324,13 @@ export const dexSprite = (n: number) => `/api/v1/dex/sprite/${n}.png`;
 export const regionMap = '/api/v1/turf/region.png';
 /** Points the Pib earned since the last daily tick, against the daily cap. */
 export const today = () => api<Today>('GET', '/api/v1/turf/today');
+/** The latest tick's report, or null before the first tick (or a run). preview (dev tools only):
+ * "?day=7&streak=7", the reward as if it were that calendar day. */
+export const report = (preview = '') => api<Report | null>('GET', `/api/v1/report${preview}`, undefined, [404]);
+/** Claims the report's reward into your PC's queue; 409 once claimed. */
+export const claimReward = (preview = '') => api<Reward>('POST', `/api/v1/report/claim${preview}`);
+/** Dev tools: forgets your claim of the latest tick, so the report plays again. */
+export const resetReport = () => api<void>('DELETE', '/api/v1/dev/report');
 /** 50 lines of a channel before line id before (0: the newest), newest first; with: the other Pib of a DM. */
 export const chatHistory = (ch: 'team' | 'all' | 'dm', before = 0, withPib = 0) =>
 	api<Line[]>('GET', `/api/v1/chat?ch=${ch}&before=${before}${ch === 'dm' ? `&with=${withPib}` : ''}`);
````

Create `frontend/src/lib/report.ts`:

````ts
// The daily report's pure logic (4c): the facts read aloud by two hosts, Cinder (Magma) and Marlin
// (Aqua), as speech bubbles. Templates per segment; the variant is picked by the tick's hash, so a
// tick always reads the same and each day differs. A segment with no data says nothing. The host
// whose side held fewer zones after the tick is salty.
import type { Grant, Report, Reward, Side } from './api.ts';

export type Host = 'cinder' | 'marlin';
export type Segment = 'war' | 'you' | 'crowd' | 'forecast' | 'reward';
/** One bubble: who says it, whether they are salty, and where its link goes (none: no link). */
export type Said = { host: Host; segment: Segment; text: string; salty: boolean; href?: string };

export const hostOf: Record<Side, Host> = { magma: 'cinder', aqua: 'marlin' };
export const hostName: Record<Host, string> = { cinder: 'Cinder', marlin: 'Marlin' };
const sideWord: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');

/** FNV-1a of s: the same tick, the same number. */
export function hash(s: string): number {
	let h = 0x811c9dc5;
	for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 0x01000193) >>> 0;
	return h;
}

/** The side that lost the night: fewer zones held after the tick; null on a tie. */
export function loser(r: Pick<Report, 'war'>): Side | null {
	const { magma, aqua } = r.war.score;
	return magma === aqua ? null : magma < aqua ? 'magma' : 'aqua';
}

/** "Route 101", "Route 101 and Route 102", "Route 101, Route 102 and 3 more". */
export function list(names: string[]): string {
	if (names.length <= 1) return names[0] ?? '';
	if (names.length > 3) return `${names.slice(0, 2).join(', ')} and ${names.length - 2} more`;
	return `${names.slice(0, -1).join(', ')} and ${names.at(-1)}`;
}

/** "3× Great Ball". */
export const grantText = (g: Grant) => `${g.qty}× ${g.name}`;

/** The reward's line: the calendar day, the bonus when due. */
export function rewardText(w: Reward): string {
	const bonus = w.bonus ? `, plus a ${w.streak}-tick streak bonus: ${grantText(w.bonus)}` : '';
	return `Day ${w.day} of your calendar: ${grantText(w)}${bonus}.`;
}

const pct = (share: number, side: Side) => Math.round((side === 'magma' ? share : 1 - share) * 100);

/** The report as bubbles, in order: the war, your day, the crowd, the forecast, the reward. */
export function lines(r: Report): Said[] {
	const h = hash(r.tick);
	const pick = <T>(xs: T[], salt: number) => xs[(h + salt) % xs.length];
	const lost = loser(r);
	const out: Said[] = [];
	const say = (side: Side, segment: Segment, text: string, href?: string) =>
		out.push({ host: hostOf[side], segment, text, salty: side === lost, ...(href ? { href } : {}) });
	const { magma, aqua } = r.war.score;
	const lead: Side = lost ? other(lost) : 'magma';

	// 1. The war: the leader's host reads the count, the other answers with the flips.
	const week = r.war.weekLeader ? ` ${sideWord[r.war.weekLeader]} leads the week.` : '';
	say(lead, 'war', pick([
		`Last night's count: Magma ${magma}, Aqua ${aqua}.${week}`,
		`The tick is in! Magma holds ${magma} zones, Aqua ${aqua}.${week}`,
		`Hoenn tonight: ${magma} zones Magma, ${aqua} Aqua.${week}`
	], 1));
	const theirs = other(lead);
	const lostZones = r.war.flips.filter((f) => f.from === theirs).map((f) => f.name);
	const gained = r.war.flips.filter((f) => f.to === theirs).map((f) => f.name);
	const c = r.war.closest;
	const closest = c ? ` Closest call: ${c.name}, ${pct(c.share, 'magma')}–${pct(c.share, 'aqua')}.` : '';
	if (lost === theirs && lostZones.length)
		say(theirs, 'war', pick([`Hmph. We lost ${list(lostZones)}. Enjoy it while it lasts.`, `${list(lostZones)}… gone. Don't get used to it.`], 2) + closest);
	else if (gained.length) say(theirs, 'war', pick([`And we took ${list(gained)}!`, `${list(gained)} flies our colours now.`], 2) + closest);
	else if (r.war.flips.length) say(theirs, 'war', `${list(r.war.flips.map((f) => f.name))} changed hands.${closest}`);
	else if (c) say(theirs, 'war', `No zone changed hands.${closest}`);

	// 2. Your day, read by your side's host.
	const y = r.you;
	if (y) {
		const tipped = y.tipped.length ? ` and helped tip ${list(y.tipped)}` : '';
		const rank = y.rankDelta > 0 ? ` Up ${y.rankDelta} to #${y.rank}.` : y.rankDelta < 0 ? ` Down ${-y.rankDelta} to #${y.rank}.` : '';
		const title = y.title ? ` And look at you: ${y.title}!` : '';
		say(r.side, 'you', pick([`You put in ${y.points} points${tipped}.`, `Your day: ${y.points} points${tipped}.`], 3) + rank + title);
	}

	// 3. The crowd: the MVPs, then server firsts and newcomers.
	const mvp = (['magma', 'aqua'] as Side[]).flatMap((s) => {
		const m = r.crowd.mvp[s];
		return m ? [`${m.name} for ${sideWord[s]} (${m.points})`] : [];
	});
	if (mvp.length) say(pick(['magma', 'aqua'] as Side[], 4), 'crowd', pick([`MVPs of the night: ${list(mvp)}.`, `Tip of the hat to ${list(mvp)}.`], 5));
	const news = [
		...r.crowd.firsts.map((f) => `${f.name} caught the server's first ${f.speciesName || `No. ${f.species}`}`),
		...(r.crowd.newcomers.length ? [`welcome ${list(r.crowd.newcomers.map((n) => `${n.name} (${sideWord[n.side]})`))}`] : [])
	];
	if (news.length) {
		const s = list(news);
		say(pick(['aqua', 'magma'] as Side[], 4), 'crowd', s[0].toUpperCase() + s.slice(1) + '.');
	}

	// 4. The forecast, for your side.
	const { sun, rain } = r.forecast.weather;
	const risk = r.forecast.atRisk[0];
	const need = r.forecast.needYou[0];
	const sky = sun || rain ? `Today: drought over ${sun} zones, rain over ${rain}.` : '';
	const ask = need ? ` ${need.name} needs you.` : risk ? ` Hold ${risk.name}: it's close.` : '';
	if (sky || ask) say(r.side, 'forecast', (sky + ask).trim(), need ? `/turf/${need.id}` : risk ? `/turf/${risk.id}` : undefined);

	// 5. The reward.
	say(r.side, 'reward', rewardText(r.reward));
	return out;
}
````

Modify `alerts.ts`, `live.svelte.ts`, `icons.ts`, `AlertBubbles.svelte`:

````diff
diff --git a/frontend/src/lib/AlertBubbles.svelte b/frontend/src/lib/AlertBubbles.svelte
index 86b2f6f..5382e92 100644
--- a/frontend/src/lib/AlertBubbles.svelte
+++ b/frontend/src/lib/AlertBubbles.svelte
@@ -16,7 +16,8 @@
 		points: icons.turf,
 		stain: icons.bell,
 		title: icons.scores,
-		dex: icons.dex
+		dex: icons.dex,
+		gift: icons.gift
 	};
 </script>
 
diff --git a/frontend/src/lib/alerts.ts b/frontend/src/lib/alerts.ts
index f9ba128..a96e97a 100644
--- a/frontend/src/lib/alerts.ts
+++ b/frontend/src/lib/alerts.ts
@@ -10,10 +10,18 @@ export const badge = (n: number) => (n <= 0 ? '' : n > 9 ? '9+' : String(n));
 export type Card = { title: string; line: string; action: string; href: string | null; side?: Side };
 
 /** A bubble on screen (canvas SlateNotifyDesk): an alert, a new title (to the trainer card), a
- * server-first catch (to the Pokédex), an earnings toast (points, over the game) or a chat line
- * that pinged you (line, over the game). key: unique in the tab; lineId: a chat line's, so a delete
- * drops it. */
-export type Bubble = Card & { key: number; kind: Alert['kind'] | 'title' | 'dex' | 'points' | 'line'; lineId?: number };
+ * server-first catch (to the Pokédex), an earnings toast (points, over the game), a chat line
+ * that pinged you (line, over the game) or a daily reward on its way to or in your PC (gift). key:
+ * unique in the tab; lineId: a chat line's, so a delete drops it. */
+export type Bubble = Card & { key: number; kind: Alert['kind'] | 'title' | 'dex' | 'points' | 'line' | 'gift'; lineId?: number };
+
+/** A gift's bubble: claimed (on its way), landed in the PC, or waiting for room there. */
+export function giftCard(g: { item: string; qty: number; full?: boolean }, landed: boolean): Card {
+	const what = `${g.qty}× ${g.item}`;
+	if (g.full) return { title: 'PC full, make room', line: `${what} waits for a free slot in your PC.`, action: '', href: null };
+	if (landed) return { title: `${what} in your PC`, line: 'Withdraw it from any PC. Save the game to keep it.', action: '', href: null };
+	return { title: `${what} on its way`, line: 'It lands in your PC the next time you walk the overworld.', action: '', href: null };
+}
 
 /** Every bubble on screen with a new one: newest on top, at most max in total. A points toast only
  * replaces another points toast, so earnings never push an alert off the screen. */
diff --git a/frontend/src/lib/icons.ts b/frontend/src/lib/icons.ts
index 64b4255..15e7b1c 100644
--- a/frontend/src/lib/icons.ts
+++ b/frontend/src/lib/icons.ts
@@ -12,6 +12,8 @@ export const icons = {
 	signOut: 'M15 4h4v16h-4M10 8l-4 4 4 4M6 12h10',
 	menu: 'M4 7h16M4 12h16M4 17h16',
 	close: 'M6 6l12 12M18 6L6 18',
+	gift: 'M4 11h16v9H4zM3 7h18v4H3zM12 7v13M12 7c-2-4-6-4-6-1.5S9 7 12 7zM12 7c2-4 6-4 6-1.5S15 7 12 7z',
+	report: 'M4 5h13v14H6a2 2 0 0 1-2-2V5zM17 9h3v8a2 2 0 0 1-2 2M8 9h5M8 13h5',
 	chat: 'M21 12a8 8 0 0 1-11.6 7.1L4 20l1-4.6A8 8 0 1 1 21 12z',
 	fast: 'M4 6l7 6-7 6zM13 6l7 6-7 6z',
 	sound: 'M4 9v6h4l5 4V5L8 9H4zM16.5 8.5a5 5 0 0 1 0 7M19 6a8.5 8.5 0 0 1 0 12',
diff --git a/frontend/src/lib/live.svelte.ts b/frontend/src/lib/live.svelte.ts
index 1e7cae6..72f5d40 100644
--- a/frontend/src/lib/live.svelte.ts
+++ b/frontend/src/lib/live.svelte.ts
@@ -1,8 +1,8 @@
 // The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
 // (1 s doubling to 30 s), keeps the last hello and here, what lies on your map, the bell's unread
 // count and its bubbles, and hands every chat line and delete to whoever listens (the chat panel, the bubbles).
-import { alerts, liveSocket, type Alert, type Del, type DexFirst, type Ground, type Hello, type Here, type Line } from './api.ts';
-import { bubblesOn, card, stack, type Bubble } from './alerts.ts';
+import { alerts, liveSocket, type Alert, type Del, type DexFirst, type GiftNews, type Ground, type Hello, type Here, type Line } from './api.ts';
+import { bubblesOn, card, giftCard, stack, type Bubble } from './alerts.ts';
 import { firstLine } from './dex.ts';
 import { mergeGround } from './ground.ts';
 
@@ -90,6 +90,9 @@ class Live {
 				const f: DexFirst = m; // everyone hears it; no alert row
 				this.dexFirsts++;
 				this.bubble({ kind: 'dex', title: firstLine(f), line: '', action: 'Open Dex', href: `/dex?n=${f.species}`, side: f.side });
+			} else if (m?.t === 'gift') {
+				const g: GiftNews = m; // a claimed reward landed in your PC, or waits for room
+				this.bubble({ kind: 'gift', ...giftCard(g, !g.full) });
 			}
 		};
 		ws.onclose = () => {
````

- [ ] **Step 4: Run them to see them pass**

Run: `cd frontend && npm run check && npm test`

Expected: `0 ERRORS 0 WARNINGS`; every test passes (`report.test.ts` 6, `alerts.test.ts` 9).

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib
git commit -m "frontend: report API, host lines and the gift bubble"
```

### Task 9: frontend, the overlay and the menu

**Files:**
- Create: `frontend/src/lib/Report.svelte`
- Modify: `frontend/src/routes/+layout.svelte`
- Test: `npm run check`; the browser check in Task 10

**Interfaces:**
- Consumes: Task 8's `report`, `claimReward`, `resetReport`, `lines`, `hostName`, `Host`, `giftCard`, `icons.report`; `live.bubble`; the layout's `pib`, `menu`, `meMenu`, `icon` snippet, `page`.
- Produces: `<Report report={Report} preview={string} onclose={() => void} />` (a modal `<dialog>`: the game's key handler already ignores keys whose target is in a dialog); "Today's report" in the drawer and the desktop me-menu; "Reset report (dev)" under `import.meta.env.DEV`; the dev preview from the page URL (`?day=7&streak=7`).

- [ ] **Step 1: Write the failing check**

No unit test (the overlay is markup over Task 8's tested lines). Step 4's check plus Task 10's
browser check cover it.

- [ ] **Step 2: Run it**

Run: `cd frontend && npm run check`

Expected: `0 ERRORS` before the change: go on.

- [ ] **Step 3: Implement**

Create `frontend/src/lib/Report.svelte`:

````svelte
<script lang="ts">
	// The daily report (4c): a full-screen overlay where Cinder (Magma) and Marlin (Aqua) read last
	// night's tick, then hand over the day's reward. The bubble is a button: a tap, a click, Space or
	// Enter advances (a native dialog: the game's keys ignore it). Skip is always there; Claim on the
	// last line. Height from CSS dvh, never JS.
	import { claimReward, type Report } from './api.ts';
	import { hostName, lines, type Host } from './report.ts';
	import { giftCard } from './alerts.ts';
	import { live } from './live.svelte.ts';

	let { report, preview = '', onclose }: { report: Report; preview?: string; onclose: () => void } = $props();

	const said = $derived(lines(report));
	let i = $state(0);
	let claiming = $state(false);
	let dialog: HTMLDialogElement | undefined = $state();
	const line = $derived(said[i]);
	const last = $derived(i === said.length - 1);

	$effect(() => {
		dialog?.showModal();
	});

	function close() {
		dialog?.close();
	}

	async function claim() {
		claiming = true;
		try {
			const w = await claimReward(preview);
			live.bubble({ kind: 'gift', ...giftCard({ item: w.name, qty: w.qty }, false) });
			if (w.bonus) live.bubble({ kind: 'gift', ...giftCard({ item: w.bonus.name, qty: w.bonus.qty }, false) });
		} catch {
			// 409: claimed already (another tab): nothing to pay twice
		}
		close();
	}

	// 10 × 10 pixel portraits, drawn here (no Nintendo art). A row per string; the salty face swaps
	// the mouth row for a frown.
	const colours: Record<string, string> = {
		R: '#e85d3f', r: '#9e3119', B: '#38b6ff', b: '#156e9e', S: '#f2c79b', k: '#1b1b1b', m: '#b5523b', w: '#edebe3'
	};
	const faces: Record<Host, string[]> = {
		cinder: ['..RRRRRR..', '.RRRRRRRR.', 'RRrrrrrrRR', 'RrSSSSSSrR', '.SSkSSkSS.', '.SSSSSSSS.', '.SSmmmmSS.', '..SSSSSS..', '.rRRSSRRr.', 'RRRRRRRRRR'],
		marlin: ['..........', '.bBBBBBBb.', 'bBwBBBBBBb', '.BSSSSSSB.', '.SSkSSkSS.', '.SSSSSSSS.', '.SSmmmmSS.', '..SSSSSS..', '.bwBSSBwb.', 'BBwBBBBwBB']
	};
	const frown = '.SmSSSSmS.';
	const pixels = (host: Host, salty: boolean) =>
		faces[host].flatMap((row, y) =>
			[...(salty && y === 6 ? frown : row)].flatMap((c, x) => (colours[c] ? [{ x, y, fill: colours[c] }] : []))
		);
</script>

{#snippet portrait(host: Host)}
	<svg class="face" class:on={line.host === host} viewBox="0 0 10 10" shape-rendering="crispEdges" role="img" aria-label={hostName[host]}>
		{#each pixels(host, line.host === host && line.salty) as p (`${p.x},${p.y}`)}<rect x={p.x} y={p.y} width="1" height="1" fill={p.fill} />{/each}
	</svg>
{/snippet}

<dialog class="report" bind:this={dialog} aria-label="Today's report" onclose={onclose}>
	<div class="stage">
		<header>
			<span class="label">Hoenn tonight</span>
			<button type="button" class="skip" onclick={close}>Skip</button>
		</header>
		<div class="hosts">
			{@render portrait('cinder')}
			{@render portrait('marlin')}
		</div>
		<!-- svelte-ignore a11y_autofocus -->
		<button type="button" class="say" data-host={line.host} autofocus disabled={last} onclick={() => (i = Math.min(i + 1, said.length - 1))}>
			<b>{hostName[line.host]}</b>
			<span>{line.text}</span>
			{#if !last}<small aria-hidden="true">▼</small>{/if}
		</button>
		<footer>
			{#if line.href}<a class="button" href={line.href} onclick={close}>Open the map</a>{/if}
			{#if last}
				{#if report.reward.claimed}
					<button type="button" class="button" onclick={close}>Claimed. See you tomorrow</button>
				{:else}
					<!-- svelte-ignore a11y_autofocus -->
					<button type="button" class="button primary" autofocus disabled={claiming} onclick={claim}>Claim</button>
				{/if}
			{/if}
			<span class="dots" aria-hidden="true">{i + 1} / {said.length}</span>
		</footer>
	</div>
</dialog>

<style>
	.report {
		margin: 0;
		padding: 0;
		width: 100vw;
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		border: 0;
		background: transparent;
		color: var(--text);
	}
	.report::backdrop {
		background: rgb(8 11 13 / 0.94);
	}
	.stage {
		box-sizing: border-box;
		height: 100%;
		max-width: 640px;
		margin: 0 auto;
		padding: 16px 16px max(16px, env(safe-area-inset-bottom));
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: 16px;
	}
	header,
	footer {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	header {
		margin-bottom: auto;
		justify-content: space-between;
	}
	.skip {
		min-height: 40px;
		padding: 0 14px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
	}
	.hosts {
		display: flex;
		justify-content: space-between;
		align-items: flex-end;
	}
	.face {
		width: clamp(96px, 28vw, 160px);
		height: auto;
		opacity: 0.45;
		transform: translateY(6px);
		transition: opacity var(--in), transform var(--in);
	}
	.face.on {
		opacity: 1;
		transform: none;
	}
	.say {
		position: relative;
		min-height: 120px;
		padding: 16px 18px 22px;
		border-radius: 16px;
		border: 2px solid var(--magma);
		background: var(--raised);
		color: var(--text);
		text-align: left;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: flex-start;
		gap: 6px;
		font-size: 1.05rem;
		line-height: 1.45;
		cursor: pointer;
	}
	.say[data-host='marlin'] {
		border-color: var(--aqua);
	}
	.say:disabled {
		cursor: default;
		opacity: 1;
	}
	.say b {
		font-family: var(--font-label);
		font-size: 12px;
		color: var(--magma-tint);
	}
	.say[data-host='marlin'] b {
		color: var(--aqua-tint);
	}
	.say small {
		position: absolute;
		right: 14px;
		bottom: 8px;
		color: var(--muted);
		animation: nudge 900ms ease-in-out infinite alternate;
	}
	@keyframes nudge {
		to {
			transform: translateY(3px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.say small {
			animation: none;
		}
	}
	footer {
		justify-content: flex-end;
		min-height: 44px;
	}
	.dots {
		margin-right: auto;
		order: -1;
		font-size: 12px;
		color: var(--muted);
	}
</style>
````

Modify `frontend/src/routes/+layout.svelte`:

````diff
diff --git a/frontend/src/routes/+layout.svelte b/frontend/src/routes/+layout.svelte
index f3e033f..7e18231 100644
--- a/frontend/src/routes/+layout.svelte
+++ b/frontend/src/routes/+layout.svelte
@@ -1,5 +1,6 @@
 <script lang="ts">
 	import '../app.css';
+	import { untrack } from 'svelte';
 	import { page } from '$app/state';
 	import { afterNavigate, goto } from '$app/navigation';
 	import * as brain from '#lib/api.ts';
@@ -9,6 +10,7 @@
 	import { badge } from '#lib/alerts.ts';
 	import { claimed, countdown } from '#lib/turf.ts';
 	import AlertBubbles from '#lib/AlertBubbles.svelte';
+	import Report from '#lib/Report.svelte';
 	import { handheld } from '#lib/handheld.svelte.ts';
 
 	let { children } = $props();
@@ -47,6 +49,37 @@
 			clearInterval(tick);
 		};
 	});
+	// The daily report: once per tab, the first time the latest tick is unclaimed it plays by itself;
+	// the menu's "Today's report" replays it. In a dev build, ?day=7&streak=7 on the page previews a
+	// calendar day (the brain honours it only with PPPP_DEV_TOOLS).
+	let daily = $state<brain.Report | null>(null);
+	let showReport = $state(false);
+	let reportChecked = false;
+	const preview = $derived(
+		import.meta.env.DEV && page.url.searchParams.has('day')
+			? `?day=${page.url.searchParams.get('day')}&streak=${page.url.searchParams.get('streak') ?? 1}`
+			: ''
+	);
+	function loadReport(auto: boolean) {
+		menu?.close();
+		if (meMenu) meMenu.open = false;
+		brain.report(preview).then(
+			(r) => {
+				daily = r;
+				showReport = !!r && (!auto || !r.reward.claimed);
+			},
+			() => {}
+		);
+	}
+	async function resetReport() {
+		await brain.resetReport().catch(() => {});
+		loadReport(false);
+	}
+	$effect(() => {
+		if (!pib || reportChecked) return;
+		reportChecked = true;
+		untrack(() => loadReport(true));
+	});
 	const magmaShare = $derived(turf ? (claimed(turf.held) ?? 50) : 50);
 	const mainNav = [
 		{ href: '/play', label: 'Play', d: icons.play },
@@ -117,6 +150,8 @@
 						</div>
 						<a href="/trainer/{pib.id}">{@render icon(icons.scores)}Trainer card</a>
 						<a href="/settings">{@render icon(icons.settings)}Settings</a>
+						<button onclick={() => loadReport(false)}>{@render icon(icons.report)}Today's report</button>
+						{#if import.meta.env.DEV}<button onclick={resetReport}>{@render icon(icons.report)}Reset report (dev)</button>{/if}
 						<hr />
 						<button onclick={signOut}>{@render icon(icons.signOut)}Sign out</button>
 					</div>
@@ -160,6 +195,10 @@
 				<nav class="rows" aria-label="Main">
 					{@render railLinks([...mainNav, ...utilNav])}
 				</nav>
+				<div class="rows">
+					<button onclick={() => loadReport(false)}>{@render icon(icons.report)}Today's report</button>
+					{#if import.meta.env.DEV}<button onclick={resetReport}>{@render icon(icons.report)}Reset report (dev)</button>{/if}
+				</div>
 				{#if handheld.play}
 					{@const p = handheld.play}
 					<div class="rows">
@@ -195,6 +234,7 @@
 			{@render children()}
 		</div>
 		<AlertBubbles />
+		{#if showReport && daily}<Report report={daily} {preview} onclose={() => (showReport = false)} />{/if}
 	</div>
 {/if}
 
````

- [ ] **Step 4: Run it to see it pass**

Run: `cd frontend && npm run check && npm test && npm run build`

Expected: `0 ERRORS 0 WARNINGS`; tests pass; `Wrote site to "build"`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/Report.svelte frontend/src/routes/+layout.svelte
git commit -m "frontend: the daily report overlay and its menu entries"
```

### Task 10: whole check, browser check, PR

**Files:** none new.

- [ ] **Step 1: Everything green**

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test && npm run build
cd .. && helm lint chart
```

Expected: no gofmt output; every package `ok`; `0 ERRORS 0 WARNINGS`; all node tests pass;
`Wrote site to "build"`; `1 chart(s) linted, 0 chart(s) failed`.

- [ ] **Step 2: Browser check on an isolated stack (never 8080 or 5173)**

```bash
docker run -d --name pppp4c-pg -e POSTGRES_USER=pppp3 -e POSTGRES_PASSWORD=pppp3 -e POSTGRES_DB=pppp3 -p 55433:5432 postgres:17-alpine
docker run -d --name pppp4c-redis -p 56391:6379 redis:7-alpine
cd backend && go build -o /tmp/pppp4c ./cmd/pppp3
export PPPP_ADDR=127.0.0.1:18089 PPPP_BRAIN_URL=ws://127.0.0.1:18089 PPPP_PUBLIC_URL=http://127.0.0.1:15180 \
  PPPP_DATABASE_URL='postgres://pppp3:pppp3@127.0.0.1:55433/pppp3?sslmode=disable' PPPP_REDIS_ADDR=127.0.0.1:56391 \
  PPPP_DEV_LOGIN=true PPPP_DEV_TOOLS=true PPPP_DATA_DIR=/tmp/pppp4c-data PPPP_ADMINS=me@test.invalid
/tmp/pppp4c brain &
# sign in at /api/v1/auth/dev?email=me@test.invalid&admin=true, upload the three ROMs from ~/Downloads
# (POST /api/v1/admin/cartridges), then seed a week of turf, dex and newcomers:
/tmp/pppp4c dev-seed
cd ../frontend && PPPP_BACKEND=http://127.0.0.1:18089 npm run dev -- --host 127.0.0.1 --port 15180 --strictPort
```

Then join a side (`/start`) and drive headless Chrome with `--mute-audio` (CDP on a free port):

1. Desktop 1280×800, `/turf`: the overlay opens by itself; the first line is the winning side's
   host with tonight's score and the week's leader; Enter and Space advance (the counter reads
   `3 / N`); the loser's host frowns on its salty line.
2. Phone 390×844 (touch), `/play`: the overlay fills the screen (height from `dvh`); tapping the
   bubble advances; the last line reads "Day 1 of your calendar: 5× Poké Ball." with **Claim**.
   Claim: a "5× Poké Ball on its way" bubble; `daily_claims` has the row; `gifts` has it pending.
3. With a state on the overworld in `data/states/<pib>/<run>/` and the console running, within one
   progress report `gifts.delivered_at` is set and "5× Poké Ball in your PC" bubbles; the game's
   PC (Withdraw item) shows it.
4. Reload: the overlay does not open again. Menu → "Today's report": it replays and ends on
   "Claimed. See you tomorrow". Menu → "Reset report (dev)": it plays with **Claim** again.
5. `/turf?day=7&streak=7` then "Today's report": the reward line names the week-1 day-7 item and
   "a 7-tick streak bonus: 1× Nugget".

Stop the brain, Vite and Chrome; `docker rm -f pppp4c-pg pppp4c-redis`.

- [ ] **Step 3: Push and open the PR**

```bash
git push -u origin feat/daily-report
gh pr create --base main --title "Daily report and rewards (4c)" --body "$(cat <<'BODY'
Spec: docs/superpowers/specs/2026-12-09-daily-report-design.md. Plan: docs/superpowers/plans/2026-12-09-daily-report.md.

- report: the latest tick's news for each Pib (war, your day, crowd, forecast) and a daily reward from a fixed calendar; claims paid once per tick (409 after), streak bonus every 7th tick in a row.
- Gifts land in the in-game PC: gen3.PCItems, the worker's gift op under the shared hold (paused, overworld only, read back), delivered after each progress report.
- turf.Night, dex.FirstsBetween, runs.Joined feed it; migration 0013 (daily_claims, gifts).
- Frontend: Cinder and Marlin's overlay (phone and desktop), "Today's report" in the menu, the gift bubble; dev reset and ?day&streak preview with PPPP_DEV_TOOLS.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
BODY
)"
```
