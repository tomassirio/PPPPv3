# Foundation F4: Gen 3 reader — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** While a Pib plays, the brain reads their game's RAM about once a second and turns
changes into game events (badge, catch, level, faint, map), stored in `game_events`, with the
latest snapshot in `progress`. The home page shows badges, Pokédex and play time.

**Architecture:** `emu` gains `Peek` (copy bus memory in one cgo call); `wire` gains `Peek`/`Peeked`.
`gen3` is pure Go: given the game and a `read(addr, n)` function it returns a `Snapshot`, and
`Diff(prev, cur)` returns events. `fleet` runs the reader per console (it holds the socket) and hands
snapshots and events to a callback; `feed` stores them. ponytail: the spec runs the reader on the
worker; it runs in the brain until workers exist.

**Tech Stack:** Go stdlib only.

Spec: `docs/superpowers/specs/2026-12-07-foundation-design.md` (Gen 3 reader, Data). Previous: F3.

## Global Constraints

- `gen3` imports nothing internal; no emulator in its tests (synthetic RAM).
- A party mon whose checksum fails is skipped, never misread.
- A snapshot that does not look like a game in progress (title screen, intro: bad pointers, party
  count over 6, no trainer name) is `ok == false`; `Diff` needs two good snapshots, so no events
  come from boot, a restart or a state load (the first good snapshot is the baseline).
- Addresses (pret symbol maps, US revisions):
  - Ruby/Sapphire (all revisions): `gSaveBlock1` = `0x02025734`, `gSaveBlock2` = `0x02024EA4`.
  - Emerald: pointers `gSaveBlock1Ptr` = `0x03005D8C`, `gSaveBlock2Ptr` = `0x03005D90`, re-read
    each time (the blocks move on map loads); a pointer outside EWRAM `0x02000000–0x0203FFFF` = not ok.
- Offsets: SaveBlock2: name `+0x00` (7 chars, 0xFF ends), trainer id `+0x0A` (u16 public),
  play time `+0x0E` (u16 h, u8 m, u8 s), Pokédex owned `+0x28` and seen `+0x5C` (52 bytes, bit n-1 =
  national n). SaveBlock1: map group `+0x04`, map num `+0x05` (s8), party count `+0x234` (u32), party
  `+0x238` (6 × 100 bytes), flags `+0x1220` (R/S) / `+0x1270` (E); badge flags `0x807–0x80E` (R/S),
  `0x867–0x86E` (E).
- Party mon (100 bytes): personality `+0`, OT id `+4`, checksum `+0x1C`, 48 encrypted bytes `+0x20`
  (u32 XOR with personality ^ OT id; four 12-byte substructures in order `personality % 24` of
  GAEM), level `+0x54`, HP `+0x56`, max HP `+0x58`. Growth `+0` species (internal index); Misc
  `+4` IVs word, bit 30 = egg. Checksum = sum of the 24 decrypted u16.

## File map

```
backend/internal/emu/core.go          + Peek(addr, n) []byte (busRead8 loop in C)
backend/internal/wire/wire.go         + Peek (addr u32, n u32) / Peeked
backend/internal/emu/console.go       answers Peek
backend/internal/gen3/gen3.go         Game, Snapshot, Mon, Read(game, read) (Snapshot, bool)
backend/internal/gen3/party.go        decrypt + checksum
backend/internal/gen3/diff.go         Event, Diff
backend/internal/gen3/*_test.go       synthetic save blocks
backend/internal/fleet/fleet.go       Cart.Game; reader loop every second; Fleet.OnProgress callback
backend/migrations/0004_feed.sql      game_events, progress
backend/internal/feed/feed.go         Record(ctx, runID, snap, events), Progress(ctx, runID)
backend/internal/feed/http.go         Handlers.Mine (GET /api/v1/progress)
backend/internal/app/brain.go, routes.go
frontend/src/lib/api.ts, routes/+page.svelte   progress on the home page
```

---

### Task 1: Peek through the console
- [ ] Failing test in `emu`: boot a ROM 300 frames, `Peek(0x08000000+0xA0, 12)` equals the ROM's
  game title bytes (`rom[0xA0:0xAC]`); over `Run`: a `Peek` message gets a `Peeked` with the same bytes.
- [ ] Implement (`pppp_peek(core, addr, n, out)` loops `busRead8`; `wire.Peek` payload: two LE u32).
- [ ] commit `feat(emu): peek`.

### Task 2: `gen3`
- [ ] Failing tests: an encryption helper in the test builds a party mon (species 277, level 5, HP
  20/20) for each of the 24 orders → `Read` decodes it; a flipped byte → mon skipped; badges flags 1
  and 3 set → `Badges == 0b101`; dex owned bits 1, 252 → `DexOwned == 2`; play time; Emerald pointer
  outside EWRAM → not ok; party count 7 → not ok. `Diff`: badge, catch (dex number), level, faint,
  map; `Diff` against a not-ok snapshot → nil.
- [ ] Implement `gen3.go`, `party.go`, `diff.go`. commit `feat(gen3): save block reader and events`.

```go
type Game string // "ruby" | "sapphire" | "emerald"
type Mon struct { Personality uint32; Species uint16; Level uint8; HP, MaxHP uint16; Egg bool }
type Snapshot struct {
	Name string; TrainerID uint16; Badges uint8; MapGroup, MapNum int8
	DexSeen, DexOwned int; Owned [52]byte; PlayHours uint16; PlayMinutes, PlaySeconds uint8
	Party []Mon
}
func Read(g Game, read func(addr, n uint32) []byte) (Snapshot, bool)
type Event struct { Kind string; Data map[string]any } // badge{n} catch{dex} level{species,level} faint{species} map{group,num}
func Diff(prev, cur Snapshot) []Event
```

### Task 3: fleet reads, feed stores
- [ ] `fleet`: `Cart.Game`; `Fleet.OnProgress func(runID int64, s gen3.Snapshot, ev []gen3.Event)`
  (fleet may import `gen3`: arch rule updated); a reader goroutine per running console: every second
  `read` = Peek round trip (2 s timeout), `gen3.Read`, `Diff` with the last good one, callback.
- [ ] `feed`: migration `0004_feed.sql`:
  `game_events(id identity PK, run_id → runs, kind text, payload jsonb, at timestamptz default now())`,
  `progress(run_id PK → runs, badges int, dex_seen int, dex_owned int, map_group int, map_num int,
  play_seconds int, party jsonb, updated_at)`. `Record` upserts progress and inserts events in one
  transaction; `Progress(runID)`. Tests with testkit.
- [ ] `GET /api/v1/progress` (signed in, own run; 404 before the first snapshot). App wires
  `OnProgress` to `feed.Record` (errors logged, the game never waits on Postgres: a buffered channel,
  drop + log when full).
- [ ] commit `feat: game events and progress`.

### Task 4: home page
- [ ] Home, with a run: "Badges 3 · Pokédex 12 seen / 5 caught · 4:21 played", refreshed every 30 s.
- [ ] Local check: play Emerald to the first route; progress matches the game's trainer card.
- [ ] commit; PR.
