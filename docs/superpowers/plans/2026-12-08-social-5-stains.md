# Social 5: Stains and Footprints Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Pib who blacks out leaves a bloodstain on that tile, with a GIF of their last 5 s that
others can replay and react to with six faces; every Pib leaves footprints in their side's colour on
the tiles they walk (fading over an hour) and on the enemy's turf map (zones, 6 h), unless they went
dark.

**Architecture:** Each console process keeps every 4th frame of the last 5 s in a ring (RGB555, one
5.8 MB buffer) and answers a new wire message `Replay` with a GIF. The worker asks for it when its
1 s game read sees a blackout and forwards it to the brain, where `fleet.OnReplay` hands it to
`ground`. The blackout event now carries its map and tile (`Snapshot.X, Y`); the brain's recorder
turns it into a stain in Redis and its active reports into turf-map footprints. Stains, prints,
footprints and going dark are one service in `ground`, `ground.Marks` (as plan 4's `ground.Notes`):
`ground.Move` (plan 1) queues a print for every tile a Pib steps on, a 1 s loop writes them to Redis
and pushes them, and plan 4's `OnEnter` hook sends a map's prints and stains as two parts of plan 4's
live `ground` message. On `/play`, a prints layer and a stains layer (with the replay) sit under plan
4's note glows, and each stain on your tile is an entry in plan 4's box; `/turf` draws the enemy's
footprints and a Go dark button.

**Tech Stack:** Go 1.26 (stdlib `image/gif`, `image/color/palette`, `crypto/rand`;
`github.com/redis/go-redis/v9`, testcontainers via `internal/testkit`), cgo libmgba (`emu`),
SvelteKit 3 / Svelte 5 runes (TS, `node --test`), Helm.

Spec: `docs/superpowers/specs/2026-12-08-social-design.md`, plan 5 of its "Plans" section.

**Base: `feat/social-notes`** (plan 4, built on plan 1; every plan 4 task through its Task 11 is
committed there). Before Task 1: `git merge feat/social-notes` into `feat/social-stains`. Plan 5 uses
plan 4's "Interfaces for plan 5 (stains)" as committed: `ground.Service.OnEnter`, `Entered`, `On`,
`WhoIs`, `send`; `ground.Handlers{PibOf, Admin}`; `Ground` in `api.ts` and `live.ground` with
`mergeGround`; `tileAt`, `onTile`, `ago` in `ground.ts`; `GroundBox` and the page's `admin`, `you`,
`notesHere`, `boxOpen`. Nothing of plan 4 is stubbed. Plans 2 and 3 are built in parallel: see "Seams".

## Global Constraints

- Lazy rules (CLAUDE.md): "stdlib before a dependency, no interface with one implementation, no config before it varies. Deliberate shortcuts carry a `ponytail:` comment naming the ceiling."
- Module rules: `docs/architecture.md`, enforced by `backend/internal/arch_test.go`. `gen3` and `wire` import nothing from the module; `emu` only `wire`; `ground` may import `platform`, `gen3`, `runs`, `pibs`, `carts`.
- Storage: "lose it and it hurts → Postgres. Rebuildable → Redis. Saves, states, ROMs → files." The spec: "Storage rule as always: lose it and it hurts → Postgres; rebuildable → Redis; files for GIFs."
- Never commit ROMs, saves, secrets or ROM-derived art. Replays are written under `<PPPP_DATA_DIR>/replays/`, never in the repo; tests write them to `t.TempDir()`.
- ROM and RAM addresses taken only from pret's `.sym` files say so in a comment; tests on real ROMs read `PPPP_TEST_ROMS` and skip without it.
- "**The mark.** `gen3.Diff`'s `blackout` event gains `x`, `y` and the map (from the same read, so where the battle was). The recorder hands it to `ground`, which stores the stain in Redis: `stains:<map>` (sorted set by time ...), trimmed to `PPPP_STAINS_RETENTION` (7 d) and `PPPP_STAINS_PER_PIB` (10). Losing Redis loses them; the `game_events` row keeps the record (rebuilding is not built). Everyone sees every stain."
- "**The replay** (v2's `Replays`, simpler): the console process keeps its last 5 s of frames at 15 fps (every 4th frame) in a ring, RGB555 (75 x 76.8 KB ≈ 5.8 MB per console; `ponytail:` memory per console, drop to 3 s or 10 fps if a node runs out). On a blackout the worker sends the console `Replay`; the console answers `Replay` with a GIF (`image/gif`, 240x160, frames drawn onto `palette.Plan9`, played once) and the worker forwards it to the brain (the link wraps the Pib). `ground` attaches it to that Pib's newest stain from the last 30 s and writes `<PPPP_DATA_DIR>/replays/<stain id>.gif`; the hourly job deletes GIFs older than the stain retention, and removing a stain deletes its GIF. No GIF (no viewer, a crash): the stain has no Replay."
- "**Reactions:** v2's six faces (`like`, `love`, `haha`, `wow`, `sad`, `angry`; v2's PNGs from `frontend/src/lib/assets/reactions/`, not ROM art). Others pick one per stain, again takes it back, never on your own. Redis hash `stain:react:<id>` (pib → face), gone with the stain. The owner sees the counts and gets a `stain` alert for each Pib's first reaction." Alert text: "LU reacted 😢 where you blacked out". "The owner or an admin removes a stain."
- "Notes and stains for your map arrive on the live socket when you enter it and when one is added, removed, rated or reacted to there." `ground`: "map, notes [...], stains [{id, x, y, handle, at, replay, reactions, mine_face, mine}]".
- Layers, bottom up: "stains, notes, ghosts, tags and bubbles, the box. Motion stops with `prefers-reduced-motion`." Footprints are "under stains; no motion".
- "Stain mark | 16x16 on its tile, centred 12x8 splat | `--alert` at 0.8, a 1 px `--magma-shade` rim; no motion".
- "Footprints | 16x16 on its tile, turned the way the Pib moved; the mark depends on the gait | the walker's side colour (`--magma` / `--aqua`), opacity from 0.6 when fresh to 0.1 at the end of the window (1 h)".
- Prints by gait: "`walk` two 4x6 shoe prints side by side; `run` two shoe prints, staggered and 2 px longer, with a 1 px dust dash behind each; `bike` one 2 px tyre line through the tile; `mach` a tyre line plus two thin speed streaks, the track 1 px wider; `jump` a 6x6 ring where the wheels landed, no line into the tile; `surf`, `dive` no print". "In the game, prints sit on tiles; your own are not drawn."
- "On `/turf`, footprints are zones: the turf map draws two small prints (12x12 CSS px) at the zone in the other side's colour (`--magma` / `--aqua`), opacity from 1.0 when just seen to 0.2 at the end of the window, with "seen 2 h ago"."
- The box: "Standing free on a tile with a note or stain opens a box over the bottom 48 px of the screen, in the app's window style (`.win`) ... **Stain:** "JO blacked out here · 2 h ago"; the six faces with counts (yours lit), **Replay** (when it has a GIF), **Remove** (owner or admin). Stepping on a stain plays the replay once by itself: centred, red-tinted in CSS, rising out of and dissolving into a red haze (v2)." "Walking off the tile closes it."
- Footprints: "The recorder already gets each active report (`active`: a key in the last 5 minutes, every 30 s). For each, unless the Pib is dark, `ground` marks the zone (`gen3.ZoneOf`) for the Pib's side: Redis sorted set `foot:<side>`, member zone, score last seen." "`GET /api/v1/footprints` (the turf map) gives the **other** side's zones seen within `PPPP_FOOTPRINTS_WINDOW` (6 h) with "last seen"."
- "**Prints in the game.** `ground.Move` ... records a print each time a Pib who is not dark steps onto a new tile in the overworld: Redis sorted set `steps:<MapKey>`, member `x,y,side,dir,gait,pib`, score the time; one per Pib and tile (a later step replaces it), trimmed to `PPPP_STEPS_WINDOW` (1 h) and to the newest `PPPP_FOOTPRINTS_PER_MAP` (300). ... when the new tile is further than one step away in a straight line, the tiles between get the same gait (`ponytail:` straight-line fill, a turn between reads leaves a gap). `here` and every map change send the map's prints in the window, minus the viewer's own; new prints on your map arrive on `/ws/live` as `{"t":"step",...}`, batched once a second. Both sides' prints are drawn, each in its own side's colour."
- "`POST /api/v1/me/dark` hides you from footprints only, for `PPPP_DARK_FOR` (1 h): Redis `dark:<pib>` with that TTL; at most once per `PPPP_DARK_EVERY` (24 h), `429` with when. Points, ghosts and `say` are unaffected."
- Settings: `PPPP_STAINS_RETENTION` 168h, `PPPP_STAINS_PER_PIB` 10, `PPPP_FOOTPRINTS_WINDOW` 6h, `PPPP_STEPS_WINDOW` 1h, `PPPP_FOOTPRINTS_PER_MAP` 300, `PPPP_DARK_FOR` 1h, `PPPP_DARK_EVERY` 24h, all in the ConfigMap (`values.yaml` `brain.settings`), read once in `platform/config`. "Durations use Go's `time.ParseDuration`."
- HTTP: `PUT /api/v1/stains/{id}/reaction {face}; DELETE takes it back`, `DELETE /api/v1/stains/{id}` (owner or admin), `GET /api/v1/stains/{id}/replay.gif`, `GET /api/v1/footprints` (`{zone: lastSeen}` of the other side), `POST /api/v1/me/dark` (`→ {until}`). `hello` carries `dark_until`.
- Errors: "Good or a face on your own → `403`"; "deleting someone else's ... stain → `403`"; "no replay → `404`"; "going dark again too soon → `429` with when".
- Chart workloads are StatefulSets, never Deployments. Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS; the overlay is sized and placed in CSS (percentages, `cqw`), never measured.
- Frontend: every call to the brain is a named function in `src/lib/api.ts`; URLs live in `backend/internal/app/routes.go`.
- Stay in plan 5's scope: no chat, alerts module, notes, note box or bell. Plan 3 owns `alerts`; plan 4 owns the box and the notes layer.

## Decisions this plan makes (spec gaps)

- **No migration, no `arch_test.go` row.** Every store in plan 5 is Redis or a file (spec, Data), and
  `ground`'s row already allows what it imports (`go-redis` is third party, free).
- **One service, `ground.Marks`**, built by `ground.NewMarks(g, rdb, dataDir, Limits)` next to plan 4's
  `NewNotes`. It sets itself on `g` (one field, `marks`, read by `move` to queue prints) and
  registers its own `OnEnter` hook. `ground.Handlers` gains `M *Marks` and `SideOf` (the active run's
  side, for footprints) and reuses plan 4's `PibOf` and `Admin`.
- **Stain keys.** The spec's `stains:<map>` holds stain ids (not the JSON) by time; the JSON lives in
  `stain:<id>` (with the map, so a stain is found by id for reactions, removal and its GIF), with
  `stains:pib:<pib>` (ids by time: the per-Pib cap runs across maps) and `stain:fans:<id>` (every Pib
  who ever reacted: one alert per Pib, a take-back and a new face alert nobody). All expire with the
  retention.
- **Stain ids** are `crypto/rand.Text()` (26 base32 characters): never reused after Redis is lost, so
  an old GIF never meets a new stain.
- **The blackout's tile** is the read that saw the last faint (`cur`): still in the battle, so where
  the battle was. `Snapshot` gains `X, Y` (SaveBlock1.pos, offset `0x00` of the block `gen3.Read`
  copies, pret `include/global.h` in both families); `Event.Tile()` reads the map and tile as `Diff`
  writes them or as JSON brings them back (float64). No new ROM or RAM address: the emu test checks
  `Snapshot.X, Y` against `ReadWhere` (plan 1's, checked on real ROMs), with a `.sav` next to a ROM.
- **When the replay is asked:** at the worker's next 1 s game read after the last faint, and only
  while watched (the spec's "no viewer, no GIF"). The GIF holds about 4 s before the faint and 1 s
  after.
- **The GIF:** every frame after the first is only the rectangle that changed (`DisposalNone`); a
  frame with no change lengthens the previous one (v2: still pictures cost nothing). Delay 7/100 s a
  kept frame (15 fps is 6.67): 5.25 s. A lookup table maps RGB555 to `palette.Plan9` once (32768
  entries) instead of a 256-colour search per pixel. Over 4 MB (`maxReplay`) the console answers an
  empty `Replay` (no GIF); the brain's link read limit goes from 1 MB to 8 MB for it.
- **The console builds the GIF off its frame loop**, in a goroutine; the ring is frozen (not copied)
  while it does, so memory stays the ring plus one GIF build, and no frame waits.
- **Measured** (Task 2, Apple M-series): the ring is 5.77 MB per console; a GIF build allocates up to
  8.7 MB for a moment (worst case: every frame whole); the three real games' opening 5 s make
  270–341 KB GIFs in 13–16 ms. The chart's worker comment moves from ~40 MB to ~46 MB a console.
- **The replay and its stain race** (the recorder queue and the GIF arrive in any order): whichever
  comes second attaches within 30 s; a lone GIF waits in memory 30 s.
- **The recorder resolves the run.** It gets runs, not Pibs: one `runs.ByID` per report that has a
  blackout or is active (turf's `Earn` does the same). Stains take the handle ground already holds
  (`WhoIs`, from the play socket), so plan 2's handles reach stains through the same field as ghosts.
- **Prints never touch Redis on the link's read loop.** `Move` queues them in memory; `Marks.Loop`
  writes them once a second (that is the spec's batching), checks `dark:<pib>` then, and pushes. One
  print per Pib and tile: the flush reads the map's set (≤ 300) and removes that Pib's older print on
  the tile before adding.
- **Prints ride plan 4's live `ground` message** as their own part, `{"t": "ground", "map", "steps": [...]}`,
  instead of the spec's `steps`/`step` messages: on entering a map (the `OnEnter` hook) and each
  second the map gets new prints, every Pib there gets the map's whole list in the window minus their
  own. Plan 4's `mergeGround` then keeps parts per map and drops a map you left, and `live.svelte.ts`
  stays plan 4's. `ponytail:` the whole list (≤ 300) per second per Pib on a busy map; send only the
  new prints if a crowded map costs. `Step` JSON carries `pib` (one print per Pib and tile).
- **Stains are plan 4's other part**, `{"t": "ground", "map", "stains": [...]}`: always the map's whole
  list, from the `OnEnter` hook and after each stain, replay, removal or reaction there, to `g.On(key)`.
- **Fill:** a straight move of up to 8 tiles between two reads prints every tile (a Mach Bike covers
  ~4 in 250 ms); a longer one is a warp and prints only where it landed; a turn prints the new tile.
  The first tile after a map change gets no print (`ponytail:`, the seam crossing).
- **`hello.me`** gains `dark_until` (null when not dark). The box's Remove for admins uses plan 4's
  page `admin` (from `GET /api/v1/me`).
- **The box** shows every stain on your tile after the notes (plan 4's `onTile`; oldest first, rarely
  more than one); stepping onto a tile plays its newest stain's replay.
- **Going dark lives on `/turf`** (`GoDark.svelte`, next to the footprints it hides) until plan 2's
  `/settings` merges; Task 17 moves it into a `<section class="win">` there. The `429` body is
  `{error, until}`, which plan 2's `WaitError` reads as is; its message says "again in N h".
- **`ErrNotYourStain`**, not `ErrNotYours`: plan 4's notes own that name in `ground`.
- **The browser's fade windows** are the defaults (1 h prints, 6 h turf footprints); `ponytail:` send
  them in `hello` if the chart ever changes them.
- **Faces** are v2's six PNGs in `frontend/static/faces/` (served as `/faces/<face>.png`).

## Seams

- **Plan 3 (alerts):** `ground.Marks.OnAlert func(ctx context.Context, pib int64, kind, text, ref string)`
  (a field, nil-safe: nil, a reaction still counts and no alert is made). `Marks.React` calls it once
  per Pib's first reaction to a stain, on the stain's owner, with `kind` `"stain"`, `text`
  `"LU reacted 😢 where you blacked out"`, `ref` the stain id. Task 16, after plan 3 merges, sets it in
  `app/brain.go` to an adapter over plan 3's `alertsSvc.Add(ctx, pib, alerts.Kind(kind), text, ref)`.
- **Plan 4 (notes, the box), committed on the base:** plan 5 registers `marksSvc.Enter` through
  `groundSvc.OnEnter` (inside `NewMarks`), pushes its parts with `g.send` to `g.On(key)`, reads
  handles with `g.WhoIs`, uses `Handlers.PibOf`/`Admin`, adds `stains?` and `steps?` to `Ground`,
  draws with `tileAt`/`onTile`/`ago`, and adds the page rows plan 4 named: `<StainMarks />` right before
  `<NoteGlows />` (with `<Prints />` right before it: footprints are under stains), `stainsHere`,
  `+ stainsHere.length` in `boxOpen`, and `{#each stainsHere as s (s.id)}<StainEntry stain={s} {admin} />{/each}`
  after the notes in `<GroundBox>`. `StainEntry`'s root is `<article class="entry">`, its actions
  plain `<button>`s. One line in `ground.go`'s `move` (the prints) and one field are plan 5's own.
- **Plan 2 (chat, settings):** Task 17, after plan 2 merges, moves `<GoDark />` from `/turf` into a
  `<section class="win">` on plan 2's `routes/settings/+page.svelte`; a `429` from `goDark()` then
  throws plan 2's `WaitError` with the same message.

## Shared files (only these rows)

| File | Plan 5's rows |
| --- | --- |
| `backend/internal/app/routes.go` | a "Bloodstains, footprints, going dark" block of 6 routes after plan 4's notes routes |
| `backend/internal/app/brain.go` | `ground.NewMarks(...)`, the `OnAlert` comment, the recorder moved below it with its `marks` argument, `go marksSvc.Loop(ctx)`, `consoles.OnReplay`, `hello(..., marksSvc)`, `Handlers{M, SideOf}` |
| `backend/internal/app/live.go` | `hello`'s `m *ground.Marks` parameter and `me.dark_until` |
| `backend/internal/platform/config/config.go` | 7 fields, 7 lines before the end of `FromEnv`, the `duration` and `number` helpers |
| `chart/values.yaml` | 7 keys under `brain.settings` after plan 4's; the worker comment's memory |
| migration, `arch_test.go` | none |
| `frontend/src/routes/play/+page.svelte` | 3 imports, `stainsHere`, `boxOpen`'s sum, `<Prints />` and `<StainMarks />` before `<NoteGlows />`, the `StainEntry` `{#each}`, the stacking comment's "prints, stains" |
| `frontend/src/routes/turf/+page.svelte` | the footprints, `<GoDark />` (until Task 17) |
| `frontend/src/lib/api.ts` | `Hello.me.dark_until`, `Face`, `StainView`, `Step`, `Ground`'s `stains?` and `steps?`, 6 functions |
| `frontend/src/lib/live.svelte.ts` | none |
| `backend/internal/ground/ground.go`, `http.go` | the package comment, the `marks` field, 3 lines in `move`; `Handlers.M`, `Handlers.SideOf`, the handlers |
| `backend/internal/worker/worker.go`, `emu/console.go`, `wire/wire.go`, `fleet/brain.go` | the replay ring and `Replay` |
| `docs/architecture.md` | the `worker`, `ground`, `emu` and `wire` rows; the storage rule's Redis and files |

## Waves

Tasks in one wave touch disjoint files and can run in parallel; a wave starts when the previous one
is merged into the branch (after `git merge feat/social-notes`).

| Wave | Tasks | Needs |
| --- | --- | --- |
| 1 | 1 (gen3 blackout tile), 2 (emu ring and GIF), 3 (settings), 4 (frontend maths, API), 5 (ground `Marks`, turf footprints, dark) | the base |
| 2 | 6 (wire `Replay`, console), 7 (ground stains), 8 (frontend prints, stains and the stain entry on /play), 9 (frontend `/turf`, Go dark) | 6: 2. 7: 1, 5. 8, 9: 4 |
| 3 | 10 (worker replay), 11 (fleet `OnReplay`), 12 (ground prints in the game, the map-entry hook) | 10, 11: 6. 12: 5, 7 |
| 4 | 13 (ground HTTP) | 7, 12 |
| 5 | 14 (app wiring, docs) | 1, 3, 10, 11, 13 |
| 6 | 15 (whole check, manual run, PR) | all |
| after plan 3 merges | 16 (the stain alert) | 14, plan 3 |
| after plan 2 merges | 17 (Go dark in Settings) | 9, plan 2 |

Files per task (no two tasks of a wave share one): 1 `gen3/gen3.go`, `gen3/diff.go`, `gen3/gen3_test.go`,
`emu/where_test.go`; 2 `emu/replay*.go`; 3 `platform/config/*`, `chart/values.yaml`; 4 `frontend/src/lib/marks*.ts`,
`api.ts`, `frontend/static/faces/`; 5 `ground/marks.go`, `ground/ground.go`, `ground/foot*.go`,
`ground/marks_test.go`; 6 `wire/wire.go`, `emu/console*.go`; 7 `ground/stains*.go`; 8 `Prints.svelte`,
`StainMarks.svelte`, `StainEntry.svelte`, `routes/play/+page.svelte`; 9 `GoDark.svelte`, `routes/turf/+page.svelte`;
10 `worker/replay*.go`, `worker/worker.go`, `worker/link.go`; 11 `fleet/brain.go`, `fleet/http_test.go`;
12 `ground/steps*.go`, `ground/ground.go`, `ground/marks.go`; 13 `ground/http.go`, `ground/marks_http_test.go`;
14 `app/*`, `docs/architecture.md`.

## File Structure

Backend (`backend/internal/`):

- `gen3/gen3.go`, `gen3/diff.go` (modify): `Snapshot.X, Y`; the blackout's `group, num, x, y`; `Event.Tile`.
- `emu/replay.go` (create): `Ring`, `NewRing`, `Add`, `GIF`, `ReplayFrames`, `ReplayEvery`, `maxReplay`.
- `emu/console.go` (modify): the ring in the frame loop; `Replay` answered off the loop.
- `wire/wire.go` (modify): kind `Replay` (`'Y'`).
- `worker/replay.go` (create): `blackedOut`, `console.replay`. `worker/worker.go`, `worker/link.go` (modify): `Fleet.OnReplay`, the console's `replays`, the ask on a blackout, the link message.
- `fleet/brain.go` (modify): `Fleet.OnReplay`, the `Replay` case, the 8 MB read limit.
- `ground/marks.go` (create): `Limits`, `Marks`, `NewMarks`, `Step`, `StepsHere`; then (Task 12) `Loop`, `Enter`.
- `ground/foot.go` (create): `Seen`, `Footprints`, `GoDark`, `DarkUntil`, `Dark`, `TooSoon`.
- `ground/stains.go` (create): `Faces`, errors, `StainView`, `StainsHere`, `Stain`, `Replay`, `ReplayFile`, `Remove`, `React`, `Unreact`, `sweepGIFs`.
- `ground/steps.go` (create): `trail`, `stepped`, `flushSteps`, `writeSteps`, `Steps`.
- `ground/ground.go`, `ground/http.go` (modify): the `marks` field and the prints in `move`; `Handlers.M`, `SideOf` and six handlers.
- `platform/config/config.go` (modify): the 7 settings.
- `app/marks.go` (create): `marks` (the recorder's hook), `replays`. `app/brain.go`, `app/live.go`, `app/routes.go` (modify).

Frontend (`frontend/src/`):

- `lib/marks.ts` (create): `STEPS_WINDOW`, `printOpacity`, `turfOpacity`, `turn`, `centreOf`. Pure, tested.
- `lib/api.ts` (modify): types and calls; `Ground`'s `stains?`, `steps?`.
- `lib/Prints.svelte`, `lib/StainMarks.svelte` (create): the two layers; `playReplay`.
- `lib/StainEntry.svelte` (create): a stain in plan 4's box.
- `lib/GoDark.svelte` (create); `routes/turf/+page.svelte`, `routes/play/+page.svelte` (modify).
- `static/faces/*.png` (copy from v2).

Chart: `chart/values.yaml`. Docs: `docs/architecture.md`.

---

### Task 1: gen3, the blackout's tile

**Files:**
- Modify: `backend/internal/gen3/gen3.go`, `backend/internal/gen3/diff.go`
- Test: `backend/internal/gen3/gen3_test.go`, `backend/internal/emu/where_test.go`

**Interfaces:**
- Consumes: `gen3.Read`, `gen3.Diff`, `gen3.Event`; the test helpers `game`, `memory` in `gen3_test.go`.
- Produces:
  - `Snapshot.X, Snapshot.Y int16` (SaveBlock1.pos)
  - a `blackout` event's `Data`: `{"group": int8, "num": int8, "x": int16, "y": int16}` (float64 after JSON)
  - `func (e Event) Tile() (group, num int8, x, y int16, ok bool)`

No new address: `pos` is the first 4 bytes of the SaveBlock1 copy `Read` already makes (pret
`include/global.h`: `struct SaveBlock1 { /*0x00*/ struct Coords16 pos; /*0x04*/ struct WarpData location; ...}`
in pokeruby and pokeemerald).

- [ ] **Step 1: Write the failing tests**

In `backend/internal/gen3/gen3_test.go`, give the fake game a tile, check it in `TestRead`, and check
the blackout's tile in `TestDiff`, through JSON too:

```diff
--- a/backend/internal/gen3/gen3_test.go
+++ b/backend/internal/gen3/gen3_test.go
@@ -2,6 +2,7 @@
 
 import (
 	"encoding/binary"
+	"encoding/json"
 	"testing"
 )
 
@@ -52,6 +53,8 @@
 	b2[0x28] = 0b1       // owned #1
 	b2[0x28+31] = 0b1000 // owned #252
 	b2[0x5C] = 0b111
+	b1[0], b1[2] = 12, 0xFE // pos (12, -2): a tile on the map's edge row above, as seams allow
+	b1[3] = 0xFF
 	b1[4], b1[5] = 0, 9
 	flags, first := 0x1220, 0x807
 	if g == Emerald {
@@ -94,7 +97,7 @@
 		if !ok {
 			t.Fatalf("%s: not ok", g)
 		}
-		if s.Name != "MAY" || s.Gender != 1 || s.Badges != 0b101 || s.DexOwned != 2 || s.DexSeen != 3 || s.MapNum != 9 ||
+		if s.Name != "MAY" || s.Gender != 1 || s.Badges != 0b101 || s.DexOwned != 2 || s.DexSeen != 3 || s.MapNum != 9 || s.X != 12 || s.Y != -2 ||
 			s.PlayHours != 4 || s.PlayMinutes != 21 || s.PlaySeconds != 7 {
 			t.Fatalf("%s: %+v", g, s)
 		}
@@ -161,6 +164,25 @@
 	}
 	if _, ok := got["blackout"]; !ok {
 		t.Fatalf("no blackout in %v", got)
+	}
+	// The blackout carries where the read that saw it stood, through JSON too (the link's way).
+	for _, e := range Diff(prev, cur) {
+		if e.Kind != "blackout" {
+			if _, _, _, _, ok := e.Tile(); ok {
+				t.Fatalf("%s has a tile", e.Kind)
+			}
+			continue
+		}
+		var back Event
+		b, _ := json.Marshal(e)
+		if err := json.Unmarshal(b, &back); err != nil {
+			t.Fatal(err)
+		}
+		for _, e := range []Event{e, back} {
+			if g, n, x, y, ok := e.Tile(); !ok || g != 0 || n != 10 || x != 12 || y != -2 {
+				t.Fatalf("blackout tile %d.%d (%d, %d) %v from %v", g, n, x, y, ok, e.Data)
+			}
+		}
 	}
 	if ev := Diff(prev, prev); len(ev) != 0 {
 		t.Fatalf("no change gave %v", ev)
```

In `backend/internal/emu/where_test.go` (runs only with a `.sav` next to a ROM in `PPPP_TEST_ROMS`),
compare the snapshot's tile with the position read's:

```diff
--- a/backend/internal/emu/where_test.go
+++ b/backend/internal/emu/where_test.go
@@ -84,6 +84,10 @@
 			if !w.OW || !w.Free || w.Group != s.MapGroup || w.Num != s.MapNum || w.Gender != s.Gender {
 				t.Fatalf("standing: %+v; gen3.Read says map %d.%d, gender %d", w, s.MapGroup, s.MapNum, s.Gender)
 			}
+			// The blackout's tile (Snapshot.X, Y) is the same SaveBlock1.pos the position read takes.
+			if s.X != w.X || s.Y != w.Y {
+				t.Fatalf("gen3.Read's tile (%d, %d), ReadWhere's (%d, %d)", s.X, s.Y, w.X, w.Y)
+			}
 			t.Logf("standing at (%d, %d) on %s, %s, gender %d", w.X, w.Y, gen3.MapKey(r.Game, w.Group, w.Num), w.Gait, w.Gender)
 
 			moved := false
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `cd backend && go test -count=1 ./internal/gen3/`
Expected: FAIL to build: `s.X undefined (type Snapshot has no field or method X)` and `e.Tile undefined`.

- [ ] **Step 3: Implement**

```diff
--- a/backend/internal/gen3/gen3.go
+++ b/backend/internal/gen3/gen3.go
@@ -34,6 +34,7 @@
 	Badges      uint8 // bit n-1 = badge n
 	MapGroup    int8
 	MapNum      int8
+	X, Y        int16 // SaveBlock1.pos: the player's tile (a battle leaves it where the battle was)
 	DexSeen     int
 	DexOwned    int
 	Owned       [52]byte // bit n-1 = national dex n
@@ -99,6 +100,7 @@
 	copy(s.Owned[:], b2[0x28:])
 	s.DexOwned = count(b2[0x28 : 0x28+52])
 	s.DexSeen = count(b2[0x5C : 0x5C+52])
+	s.X, s.Y = int16(binary.LittleEndian.Uint16(b1)), int16(binary.LittleEndian.Uint16(b1[2:]))
 	s.MapGroup, s.MapNum = int8(b1[4]), int8(b1[5])
 	s.Weather = b1[savedWeather]
 	for i := range 8 {
```

```diff
--- a/backend/internal/gen3/diff.go
+++ b/backend/internal/gen3/diff.go
@@ -45,7 +45,8 @@
 		}
 	}
 	if able(prev) && !able(cur) && len(cur.Party) > 0 {
-		ev = append(ev, Event{"blackout", map[string]any{}}) // where it happened, not the Center
+		// Where it happened, not the Center: the read that saw the last faint is still in the battle.
+		ev = append(ev, Event{"blackout", map[string]any{"group": cur.MapGroup, "num": cur.MapNum, "x": cur.X, "y": cur.Y}})
 	}
 	if cur.MapGroup != prev.MapGroup || cur.MapNum != prev.MapNum {
 		ev = append(ev, Event{"map", map[string]any{"group": cur.MapGroup, "num": cur.MapNum}})
@@ -63,3 +64,25 @@
 	}
 	return false
 }
+
+// Tile is where a blackout happened: the map and the tile Diff put in it, as Diff wrote them or as
+// JSON brought them back (float64). ok is false for other events and for a blackout without them.
+func (e Event) Tile() (group, num int8, x, y int16, ok bool) {
+	if e.Kind != "blackout" {
+		return 0, 0, 0, 0, false
+	}
+	var v [4]int64
+	for i, k := range []string{"group", "num", "x", "y"} {
+		switch n := e.Data[k].(type) {
+		case int8:
+			v[i] = int64(n)
+		case int16:
+			v[i] = int64(n)
+		case float64:
+			v[i] = int64(n)
+		default:
+			return 0, 0, 0, 0, false
+		}
+	}
+	return int8(v[0]), int8(v[1]), int16(v[2]), int16(v[3]), true
+}
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/gen3/ ./internal/turf/ && PPPP_TEST_ROMS=~/Downloads go test -count=1 -run TestWhere ./internal/emu/`
Expected: `ok` for gen3 and turf (turf's blackout rule ignores the new data); `TestWhere` passes or
skips with "no saved game next to a ROM".

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3 backend/internal/emu/where_test.go
git commit -m "gen3: the blackout carries its map and tile"
```

---

### Task 2: emu, the replay ring and its GIF

**Files:**
- Create: `backend/internal/emu/replay.go`
- Test: `backend/internal/emu/replay_test.go`

**Interfaces:**
- Consumes: `emu.Width`, `emu.Height` (encode.go), `testROMs` (core_test.go), `New`, `RunFrame`, `Pixels`.
- Produces:
  - `const ReplayFrames = 75`, `const ReplayEvery = 4`, `const maxReplay = 4 << 20`
  - `type Ring`; `func NewRing() *Ring`; `func (r *Ring) Add(px []uint32)`; `func (r *Ring) GIF() ([]byte, error)` (nil, nil when empty)

- [ ] **Step 1: Write the failing test**

`TestRingMemory` is the measurement the spec asks for: it fails if the ring is not one 5.76 MB buffer,
if `Add` allocates, or if a GIF build allocates over 12 MB; `-v` logs the numbers.

`backend/internal/emu/replay_test.go`:

```go
package emu

import (
	"bytes"
	"image/gif"
	"runtime"
	"testing"
	"time"
)

// solid is a frame of one XBGR8888 colour with a 16x16 square of another at (x, 8).
func solid(bg, fg uint32, x int) []uint32 {
	px := make([]uint32, Width*Height)
	for i := range px {
		px[i] = bg
	}
	for y := 8; y < 24; y++ {
		for i := x; i < x+16; i++ {
			px[y*Width+i] = fg
		}
	}
	return px
}

func TestRing(t *testing.T) {
	r := NewRing()
	if b, err := r.GIF(); b != nil || err != nil {
		t.Fatalf("empty ring: %d bytes, %v", len(b), err)
	}
	// 100 frames: the square walks right 2 px a frame; frames 40-49 stand still.
	for i := range 100 {
		x := min(i, 40) + max(i-49, 0)
		r.Add(solid(0x00ff0000, 0x000000ff, 2*x)) // blue background, a red square
	}
	if r.n != ReplayFrames {
		t.Fatalf("holds %d frames", r.n)
	}
	// The oldest held is frame 25: the square at 2*25.
	if got := r.frame(0)[2*(8*Width+50):][:2]; !bytes.Equal(got, []byte{31, 0}) {
		t.Fatalf("oldest frame's square: %v", got)
	}
	b, err := r.GIF()
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if g.Config.Width != Width || g.Config.Height != Height || g.LoopCount != -1 {
		t.Fatalf("gif %dx%d loop %d", g.Config.Width, g.Config.Height, g.LoopCount)
	}
	total := 0
	for _, d := range g.Delay {
		total += d
	}
	// Frames 25-99: 75 held; frames 41-49 repeat 40, so 66 are drawn and the time is all there.
	if len(g.Image) != 66 || total != ReplayFrames*gifDelay {
		t.Fatalf("%d frames over %d cs", len(g.Image), total)
	}
	if g.Image[0].Bounds() != g.Image[0].Rect || g.Image[0].Bounds().Dx() != Width || g.Image[1].Bounds().Dy() != 16 {
		t.Fatalf("first frame %v, second %v", g.Image[0].Bounds(), g.Image[1].Bounds())
	}
}

// TestRingMemory measures what a console pays for replays: the ring, always; a GIF, at a blackout.
func TestRingMemory(t *testing.T) {
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	r := NewRing()
	runtime.ReadMemStats(&b)
	ring := b.TotalAlloc - a.TotalAlloc
	frames := make([][]uint32, 8)
	for i := range frames {
		frames[i] = solid(uint32(i)*0x00102030, 0x00ffffff, 8*i)
	}
	if n := testing.AllocsPerRun(10, func() { r.Add(frames[0]) }); n != 0 {
		t.Fatalf("Add allocates %v times", n)
	}
	for i := range ReplayFrames {
		r.Add(frames[i%len(frames)])
	}
	plan9() // built once per process: 32 KB
	runtime.GC()
	runtime.ReadMemStats(&a)
	start := time.Now()
	out, err := r.GIF()
	took := time.Since(start)
	runtime.ReadMemStats(&b)
	if err != nil {
		t.Fatal(err)
	}
	enc := b.TotalAlloc - a.TotalAlloc
	t.Logf("ring %.2f MB; one GIF: %.2f MB allocated, %d KB out, %v (worst case: every frame whole)", float64(ring)/1e6, float64(enc)/1e6, len(out)/1000, took)
	if ring < ReplayFrames*frameBytes || ring > ReplayFrames*frameBytes+64<<10 {
		t.Fatalf("ring allocated %d bytes, want %d", ring, ReplayFrames*frameBytes)
	}
	if enc > 12<<20 {
		t.Fatalf("a GIF allocates %d bytes", enc)
	}
}

// TestReplayGIF records a real game's opening (title, intro) as a blackout would, and checks the GIF:
// size and time on this machine are logged for the Pi budget.
func TestReplayGIF(t *testing.T) {
	for name, rom := range testROMs(t) {
		t.Run(name, func(t *testing.T) {
			k, err := New(rom, "")
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			r := NewRing()
			for f := range 1200 {
				k.RunFrame()
				if f%ReplayEvery == 0 {
					r.Add(k.Pixels())
				}
			}
			start := time.Now()
			b, err := r.GIF()
			if err != nil {
				t.Fatal(err)
			}
			took := time.Since(start)
			g, err := gif.DecodeAll(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			if g.Config.Width != Width || g.Config.Height != Height || len(g.Image) == 0 {
				t.Fatalf("gif %dx%d, %d frames", g.Config.Width, g.Config.Height, len(g.Image))
			}
			t.Logf("%d frames drawn, %d KB, encoded in %v", len(g.Image), len(b)/1000, took)
			if len(b) > maxReplay {
				t.Fatalf("GIF of %d bytes: over the %d a Replay may carry", len(b), maxReplay)
			}
		})
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run 'TestRing|TestReplayGIF' ./internal/emu/`
Expected: FAIL to build: `undefined: NewRing`.

- [ ] **Step 3: Implement**

`backend/internal/emu/replay.go`:

```go
package emu

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"sync"
)

const (
	ReplayFrames = 75 // 5 s at 15 fps
	ReplayEvery  = 4  // keep every 4th frame of the GBA's ~60 a second
	frameBytes   = Width * Height * 2
	gifDelay     = 7 // 1/100 s per kept frame: 15 fps is 6.67, so 5.25 s for 75
)

// Ring is the last ReplayFrames kept frames, RGB555 little-endian (as the Encoder's), in one buffer
// allocated once: ReplayFrames × 76.8 KB ≈ 5.8 MB per console.
//
// ponytail: 5.8 MB per console, always; drop to 3 s or 10 fps if a node runs out.
type Ring struct {
	buf  []byte
	next int // where the next frame goes
	n    int // frames held, up to ReplayFrames
}

func NewRing() *Ring { return &Ring{buf: make([]byte, ReplayFrames*frameBytes)} }

// Add keeps px (mGBA's XBGR8888) as the newest frame, over the oldest once full.
func (r *Ring) Add(px []uint32) {
	f := r.buf[r.next*frameBytes : (r.next+1)*frameBytes]
	for i, p := range px[:Width*Height] {
		binary.LittleEndian.PutUint16(f[2*i:], uint16(p&0xff>>3|(p>>8&0xff>>3)<<5|(p>>16&0xff>>3)<<10))
	}
	r.next = (r.next + 1) % ReplayFrames
	r.n = min(r.n+1, ReplayFrames)
}

// frame is the i-th held frame, oldest first.
func (r *Ring) frame(i int) []byte {
	j := (r.next - r.n + i + ReplayFrames) % ReplayFrames
	return r.buf[j*frameBytes : (j+1)*frameBytes]
}

var (
	lutOnce sync.Once
	lut     []uint8 // RGB555 → index in palette.Plan9
)

// plan9 maps every RGB555 colour to its nearest Plan 9 colour once (32768 lookups), so a frame costs
// one table read a pixel instead of a 256-colour search.
func plan9() []uint8 {
	lutOnce.Do(func() {
		lut = make([]uint8, 1<<15)
		for c := range lut {
			r, g, b := uint8(c&31)<<3, uint8(c>>5&31)<<3, uint8(c>>10&31)<<3
			lut[c] = uint8(color.Palette(palette.Plan9).Index(color.RGBA{r | r>>5, g | g>>5, b | b>>5, 255}))
		}
	})
	return lut
}

// GIF is the held frames as a GIF played once, 240x160 on the Plan 9 palette. After the first, each
// frame is only the rectangle that changed, drawn over the one before; a frame with no change
// lengthens the one before it. nil when no frame is held.
func (r *Ring) GIF() ([]byte, error) {
	if r.n == 0 {
		return nil, nil
	}
	lut := plan9()
	g := &gif.GIF{LoopCount: -1, Config: image.Config{ColorModel: color.Palette(palette.Plan9), Width: Width, Height: Height}}
	var prev []byte
	for i := range r.n {
		f := r.frame(i)
		box := image.Rect(0, 0, Width, Height)
		if prev != nil {
			box = changed(prev, f)
			if box.Empty() {
				g.Delay[len(g.Delay)-1] += gifDelay
				continue
			}
		}
		img := image.NewPaletted(box, palette.Plan9)
		for y := box.Min.Y; y < box.Max.Y; y++ {
			row := img.Pix[(y-box.Min.Y)*img.Stride:]
			for x := box.Min.X; x < box.Max.X; x++ {
				row[x-box.Min.X] = lut[binary.LittleEndian.Uint16(f[2*(y*Width+x):])&0x7fff]
			}
		}
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, gifDelay)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
		prev = f
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// changed is the smallest rectangle holding every pixel that differs between two frames.
func changed(a, b []byte) image.Rectangle {
	var box image.Rectangle
	for y := range Height {
		row := y * Width * 2
		if bytes.Equal(a[row:row+Width*2], b[row:row+Width*2]) {
			continue
		}
		x0, x1 := 0, Width
		for x0 < Width && a[row+2*x0] == b[row+2*x0] && a[row+2*x0+1] == b[row+2*x0+1] {
			x0++
		}
		for x1 > x0 && a[row+2*x1-2] == b[row+2*x1-2] && a[row+2*x1-1] == b[row+2*x1-1] {
			x1--
		}
		box = box.Union(image.Rect(x0, y, x1, y+1))
	}
	return box
}

// maxReplay bounds a GIF: a bigger one is not sent (the stain gets no replay). The brain's link reads
// messages up to fleet's limit, above this.
const maxReplay = 4 << 20
```

- [ ] **Step 4: Run it to verify it passes, and read the numbers**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 -v -run 'TestRing|TestReplayGIF' ./internal/emu/`
Expected: PASS, with lines like
`ring 5.77 MB; one GIF: 8.71 MB allocated, 30 KB out, 17ms (worst case: every frame whole)` and, per ROM,
`70 frames drawn, 341 KB, encoded in 16ms`. Note the numbers in the PR (the spec's open question 2).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/emu/replay.go backend/internal/emu/replay_test.go
git commit -m "emu: the replay ring and its GIF"
```

---

### Task 3: settings for stains and footprints

**Files:**
- Modify: `backend/internal/platform/config/config.go`, `chart/values.yaml`
- Test: `backend/internal/platform/config/config_test.go`

**Interfaces:**
- Produces: `config.Config` fields `StainsFor`, `FootprintsFor`, `StepsFor`, `DarkFor`, `DarkEvery time.Duration`; `StainsPerPib`, `StepsPerMap int`. `FromEnv` returns an error naming every bad value.

- [ ] **Step 1: Write the failing test**

`backend/internal/platform/config/config_test.go`:

```go
package config

import (
	"strings"
	"testing"
	"time"
)

func TestMarkSettings(t *testing.T) {
	c, err := FromEnv()
	if err != nil || c.StainsFor != 168*time.Hour || c.StainsPerPib != 10 || c.FootprintsFor != 6*time.Hour ||
		c.StepsFor != time.Hour || c.StepsPerMap != 300 || c.DarkFor != time.Hour || c.DarkEvery != 24*time.Hour {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("PPPP_STEPS_WINDOW", "90m")
	t.Setenv("PPPP_FOOTPRINTS_PER_MAP", "50")
	if c, err := FromEnv(); err != nil || c.StepsFor != 90*time.Minute || c.StepsPerMap != 50 {
		t.Fatalf("set: %v %d %v", c.StepsFor, c.StepsPerMap, err)
	}
	t.Setenv("PPPP_DARK_FOR", "an hour")
	t.Setenv("PPPP_STAINS_PER_PIB", "0")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "PPPP_DARK_FOR") || !strings.Contains(err.Error(), "PPPP_STAINS_PER_PIB") {
		t.Fatalf("bad values: %v", err)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 ./internal/platform/config/`
Expected: FAIL to build: `c.StainsFor undefined`.

- [ ] **Step 3: Implement**

```diff
--- a/backend/internal/platform/config/config.go
+++ b/backend/internal/platform/config/config.go
@@ -28,6 +28,15 @@
 	BrainURL           string        // PPPP_BRAIN_URL, where workers reach the brain (ws://host:port)
 	NotesPerPib        int           // PPPP_NOTES_PER_PIB: a Pib's newest notes kept, older ones go
 	NotesRetention     time.Duration // PPPP_NOTES_RETENTION: a note goes after this long
+
+	// Stains and footprints (social plan 5). Durations as time.ParseDuration reads them.
+	StainsFor     time.Duration // PPPP_STAINS_RETENTION, a bloodstain's life (168h)
+	StainsPerPib  int           // PPPP_STAINS_PER_PIB, a Pib's newest kept (10)
+	FootprintsFor time.Duration // PPPP_FOOTPRINTS_WINDOW, the turf map's enemy footprints (6h)
+	StepsFor      time.Duration // PPPP_STEPS_WINDOW, prints in the game, fading over it (1h)
+	StepsPerMap   int           // PPPP_FOOTPRINTS_PER_MAP, a map's newest prints kept (300)
+	DarkFor       time.Duration // PPPP_DARK_FOR, how long going dark hides a Pib (1h)
+	DarkEvery     time.Duration // PPPP_DARK_EVERY, how often a Pib may go dark (24h)
 }
 
 func FromEnv() (Config, error) {
@@ -60,7 +69,41 @@
 	if c.DatabaseURL == "" || c.RedisAddr == "" {
 		return c, errors.New("PPPP_DATABASE_URL and PPPP_REDIS_ADDR must not be empty")
 	}
-	return c, nil
+	var bad []error
+	c.StainsFor = duration("PPPP_STAINS_RETENTION", 168*time.Hour, &bad)
+	c.StainsPerPib = number("PPPP_STAINS_PER_PIB", 10, &bad)
+	c.FootprintsFor = duration("PPPP_FOOTPRINTS_WINDOW", 6*time.Hour, &bad)
+	c.StepsFor = duration("PPPP_STEPS_WINDOW", time.Hour, &bad)
+	c.StepsPerMap = number("PPPP_FOOTPRINTS_PER_MAP", 300, &bad)
+	c.DarkFor = duration("PPPP_DARK_FOR", time.Hour, &bad)
+	c.DarkEvery = duration("PPPP_DARK_EVERY", 24*time.Hour, &bad)
+	return c, errors.Join(bad...)
+}
+
+// duration reads a positive time.ParseDuration value; a bad one is added to bad.
+func duration(key string, fallback time.Duration, bad *[]error) time.Duration {
+	v, ok := os.LookupEnv(key)
+	if !ok {
+		return fallback
+	}
+	d, err := time.ParseDuration(v)
+	if err != nil || d <= 0 {
+		*bad = append(*bad, fmt.Errorf("%s=%q: want a positive duration like 1h", key, v))
+	}
+	return d
+}
+
+// number reads a positive integer; a bad one is added to bad.
+func number(key string, fallback int, bad *[]error) int {
+	v, ok := os.LookupEnv(key)
+	if !ok {
+		return fallback
+	}
+	n, err := strconv.Atoi(v)
+	if err != nil || n <= 0 {
+		*bad = append(*bad, fmt.Errorf("%s=%q: want a positive whole number", key, v))
+	}
+	return n
 }
 
 func env(key, fallback string) string {
```

```diff
--- a/chart/values.yaml
+++ b/chart/values.yaml
@@ -16,13 +16,21 @@
     PPPP_TURF_TZ: America/Argentina/Buenos_Aires     # ...in this time zone
     PPPP_NOTES_PER_PIB: "30"                         # a Pib's newest notes kept
     PPPP_NOTES_RETENTION: 1440h                      # a note goes after 60 days
+    PPPP_STAINS_RETENTION: 168h                      # a bloodstain, its reactions and its replay GIF
+    PPPP_STAINS_PER_PIB: "10"                        # a Pib's newest stains kept
+    PPPP_FOOTPRINTS_WINDOW: 6h                       # the enemy's footprints on the turf map
+    PPPP_STEPS_WINDOW: 1h                            # prints in the game, fading over it
+    PPPP_FOOTPRINTS_PER_MAP: "300"                   # a map's newest prints kept
+    PPPP_DARK_FOR: 1h                                # going dark hides a Pib's footprints this long...
+    PPPP_DARK_EVERY: 24h                             # ...at most once this often
   secretName: ppppv3-backend-env
   resources:
     requests: { cpu: 100m, memory: 128Mi }
     limits: { cpu: "1", memory: 512Mi }
 
 # Consoles: one worker pod per node (anti-affinity), with the brain's image. Each console is a child
-# process of its worker: ~0.3 CPU and ~40 MB.
+# process of its worker: ~0.3 CPU and ~46 MB (5.8 MB of it the replay ring; a blackout's GIF briefly
+# takes up to ~9 MB more).
 worker:
   replicas: 3
   resources:
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && go test -count=1 ./internal/platform/config/ && cd .. && helm lint chart && helm template chart | grep PPPP_STEPS_WINDOW`
Expected: `ok`; `1 chart(s) linted, 0 chart(s) failed`; `  PPPP_STEPS_WINDOW: "1h"`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/platform/config chart/values.yaml
git commit -m "config: stain, footprint and dark settings"
```

---

### Task 4: frontend, the footprint maths and the API

**Files:**
- Create: `frontend/src/lib/marks.ts`, `frontend/static/faces/{like,love,haha,wow,sad,angry}.png`
- Modify: `frontend/src/lib/api.ts`
- Test: `frontend/src/lib/marks.test.ts`

**Interfaces:**
- Consumes: `grid` (`hoenn.ts`); plan 4's `Ground` (`api.ts`). Where a tile sits on the screen, what lies on your tile and "2 h ago" are plan 4's `tileAt`, `onTile`, `ago` (`ground.ts`).
- Produces:
  - `api.ts`: `type Face`, `type StainView`, `type Step`; `Ground` gains `stains?: StainView[]` and `steps?: Step[]` (plan 4's `live.ground` merges them as they come); `Hello.me.dark_until: string | null`; `react(stain, face)`, `unreact(stain)`, `removeStain(stain)`, `replayGif(stain, n?)` (a URL), `footprints()`, `goDark()`
  - `marks.ts`: `STEPS_WINDOW`, `printOpacity(ageMs, windowMs)`, `turfOpacity(ageMs, windowMs)`, `turn`, `centreOf(zone)`

- [ ] **Step 1: Write the failing test**

`frontend/src/lib/marks.test.ts`:

```ts
// node --test (npm test): footprints in the game and on the turf map.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { centreOf, printOpacity, turfOpacity } from './marks.ts';

test('prints fade over the window, turf footprints keep 0.2', () => {
	const h = 3_600_000;
	assert.equal(printOpacity(0, h), 0.6);
	assert.equal(printOpacity(h / 2, h), 0.35);
	assert.equal(printOpacity(h, h), 0);
	assert.equal(turfOpacity(0, 6 * h), 1);
	assert.ok(Math.abs(turfOpacity(3 * h, 6 * h) - 0.6) < 1e-9);
	assert.equal(turfOpacity(7 * h, 6 * h), 0.2);
});

test('a zone’s footprints sit on one of its cells', () => {
	assert.deepEqual(centreOf('littleroot'), { x: 7, y: 12 });
	assert.deepEqual(centreOf('route-101'), { x: 7, y: 11 });
	assert.equal(centreOf('nowhere'), undefined);
});
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd frontend && node --test src/lib/marks.test.ts`
Expected: FAIL: `Cannot find module '.../src/lib/marks.ts'`.

- [ ] **Step 3: Implement**

`frontend/src/lib/marks.ts`:

```ts
// Footprints (social spec, "Footprints and going dark"): how faded a print is, which way it turns,
// where a zone's footprints go on the turf map. Where a tile sits on the screen is ground.ts's. Pure,
// so node --test checks it.
import type { Step } from './api.ts';
import { grid } from './hoenn.ts';

/** How long prints stay (PPPP_STEPS_WINDOW's default): they fade over it. ponytail: the default, not
 * the chart's value; send it in hello if the chart ever changes it. */
export const STEPS_WINDOW = 3_600_000;

/** A print's opacity: 0.6 fresh, down to 0.1 at the end of the window; 0 past it. */
export function printOpacity(ageMs: number, windowMs: number): number {
	if (ageMs >= windowMs) return 0;
	return 0.6 - 0.5 * (Math.max(0, ageMs) / windowMs);
}

/** A turf-map footprint's opacity: 1.0 just seen, down to 0.2 at the end of the window. */
export function turfOpacity(ageMs: number, windowMs: number): number {
	return Math.max(0.2, 1 - 0.8 * (Math.max(0, ageMs) / windowMs));
}

/** The CSS rotation of a print drawn pointing up, for the way the Pib went. */
export const turn: Record<Step['dir'], number> = { up: 0, right: 90, down: 180, left: 270 };

/** Where a zone's footprints go on the turf map: its cell nearest the zone's middle (cells of the
 * 26x16 grid); undefined for a zone not on it. */
export function centreOf(zone: string): { x: number; y: number } | undefined {
	const cells: { x: number; y: number }[] = [];
	grid.forEach((row, y) => row.forEach((id, x) => id === zone && cells.push({ x, y })));
	if (!cells.length) return undefined;
	const mx = cells.reduce((a, c) => a + c.x, 0) / cells.length;
	const my = cells.reduce((a, c) => a + c.y, 0) / cells.length;
	return cells.reduce((a, c) => ((c.x - mx) ** 2 + (c.y - my) ** 2 < (a.x - mx) ** 2 + (a.y - my) ** 2 ? c : a));
}
```

```diff
--- a/frontend/src/lib/api.ts
+++ b/frontend/src/lib/api.ts
@@ -71,7 +71,7 @@
 /** Who is on your map: map is "" on a map with no key (a link room), where nobody shows. */
 export type Here = { t: 'here'; map: string; you: { x: number; y: number; ow: boolean; free: boolean }; pibs: Ghost[] };
 /** The live socket's first message. Later plans add limits, unread alerts, mute and dark ends. */
-export type Hello = { t: 'hello'; me: { pib: number; handle: string; side: Side | null } };
+export type Hello = { t: 'hello'; me: { pib: number; handle: string; side: Side | null; dark_until: string | null } };
 /** A note on a tile, as you read it. text is one or two lines, split by "\n". */
 export type NoteView = {
 	id: number;
@@ -86,9 +86,24 @@
 	good: boolean; // you found it good
 	mine: boolean;
 };
+export type Face = 'like' | 'love' | 'haha' | 'wow' | 'sad' | 'angry';
+/** A bloodstain on your map: mine_face is your face ('' if none), mine: you blacked out there. */
+export type StainView = {
+	id: string;
+	x: number;
+	y: number;
+	handle: string;
+	at: string;
+	replay: boolean;
+	reactions: Partial<Record<Face, number>>;
+	mine_face: Face | '';
+	mine: boolean;
+};
+/** A print in the game: a Pib of side passed (x, y) going dir by gait, at (unix ms). Never your own. */
+export type Step = { x: number; y: number; side: Side; dir: 'up' | 'down' | 'left' | 'right'; gait: 'walk' | 'run' | 'bike' | 'mach' | 'jump'; pib: number; at: number };
 /** What lies on your map (/ws/live "ground"): each layer sends its own part under the same map; a
- * part missing from a message is unchanged. Social plan 5 adds stains. */
-export type Ground = { map: string; notes?: NoteView[] };
+ * part missing from a message is unchanged. */
+export type Ground = { map: string; notes?: NoteView[]; stains?: StainView[]; steps?: Step[] };
 /** The composer's lists (the ROM's are empty until a cartridge is uploaded). */
 export type NoteWords = { phrases: string[]; conjunctions: string[]; words: Record<string, string[]> };
 /** A note to leave: indexes into phrases and conjunctions, words by name. */
@@ -175,3 +190,13 @@
 export const removeNote = (id: number) => api<void>('DELETE', `/api/v1/notes/${id}`);
 /** A game's player sprite sheet: 9 frames of 16x32 in a row, cut from the cartridge by the brain. */
 export const spriteSheet = (game: Game, gender: Gender) => `/api/v1/sprites/${game}/${gender}.png`;
+
+export const react = (stain: string, face: Face) => api<void>('PUT', `/api/v1/stains/${encodeURIComponent(stain)}/reaction`, { face });
+export const unreact = (stain: string) => api<void>('DELETE', `/api/v1/stains/${encodeURIComponent(stain)}/reaction`);
+export const removeStain = (stain: string) => api<void>('DELETE', `/api/v1/stains/${encodeURIComponent(stain)}`);
+/** A stain's replay GIF; n makes a new URL so it plays again from the start. */
+export const replayGif = (stain: string, n = 0) => `/api/v1/stains/${encodeURIComponent(stain)}/replay.gif?n=${n}`;
+/** The other side's zones seen in the footprints window: zone id → when. */
+export const footprints = () => api<Record<string, string>>('GET', '/api/v1/footprints');
+/** Hides you from footprints for an hour; once a day (a 429 says when again). */
+export const goDark = () => api<{ until: string }>('POST', '/api/v1/me/dark');
```

The faces (v2's, not ROM art):

```bash
mkdir -p frontend/static/faces
cp ../../Workspace/Personal/PPPPv2/frontend/src/lib/assets/reactions/{like,love,haha,wow,sad,angry}.png frontend/static/faces/
```

(Adjust the source path to where PPPPv2 is checked out: `/Users/tomassirio/Workspace/Personal/PPPPv2`.)

- [ ] **Step 4: Run the checks**

Run: `cd frontend && npm test && npm run check`
Expected: every test passes (`marks.test.ts` adds 2); `svelte-check` reports 0 errors.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/marks.ts frontend/src/lib/marks.test.ts frontend/src/lib/api.ts frontend/static/faces
git commit -m "frontend: footprint maths, stain and footprint API"
```

---

### Task 5: ground, `Marks`, turf footprints and going dark

**Files:**
- Create: `backend/internal/ground/marks.go`, `backend/internal/ground/foot.go`
- Modify: `backend/internal/ground/ground.go`
- Test: `backend/internal/ground/marks_test.go` (helpers), `backend/internal/ground/foot_test.go`

**Interfaces:**
- Consumes: `ground.New`, `Service.Playing`, `Service.move` (plan 1); `route101` (ground_test.go); plan 4's `inbox` (notes_test.go); `testkit.Redis`.
- Produces:
  - `type Limits struct{ StainsFor time.Duration; StainsPerPib int; FootprintsFor, StepsFor time.Duration; StepsPerMap int; DarkFor, DarkEvery time.Duration }`
  - `type Marks struct{ OnAlert func(ctx context.Context, pib int64, kind, text, ref string); ... }`; `func NewMarks(g *Service, rdb *redis.Client, dataDir string, l Limits) (*Marks, error)` (sets `g.marks`; Task 12 adds its `OnEnter`)
  - `type Step struct{ X, Y int16; Side, Dir string; Gait gen3.Gait; Pib int64; At int64 }` (JSON `x y side dir gait pib at`); `type StepsHere struct{ T, Map string; Steps []Step }` (`{"t":"ground","map","steps"}`)
  - `func (s *Marks) Seen(ctx, pib int64, side, zone string) error`; `Footprints(ctx, mine string) (map[string]time.Time, error)`; `GoDark(ctx, pib) (time.Time, error)`; `DarkUntil(ctx, pib) (*time.Time, error)`; `Dark(ctx, pib) (bool, error)`; `type TooSoon struct{ Until time.Time }`
  - `Service.marks *Marks` (unused until Task 12)
  - unexported, for later tasks: `s.g`, `s.rdb`, `s.replays`, `s.lim`, `s.now`, `s.mu`, `s.pending`, `s.rmu`, `s.gifs`, `waitingGIF`
  - test helpers: `lastOf[T]`, `testLimits`, `marked(t) (*Marks, *inbox)` (ANA 1 Magma Ruby, JO 2 Aqua Emerald, both on Route 101, placed before the marks exist)

- [ ] **Step 1: Write the failing tests**

`backend/internal/ground/marks_test.go`:

```go
package ground

import (
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

// lastOf is the newest message of type T sent to pib (inbox: notes_test.go).
func lastOf[T any](t *testing.T, b *inbox, pib int64) T {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := len(b.got[pib]) - 1; i >= 0; i-- {
		if m, ok := b.got[pib][i].(T); ok {
			return m
		}
	}
	var zero T
	t.Fatalf("no %T sent to %d: %v", zero, pib, b.got[pib])
	return zero
}

var testLimits = Limits{StainsFor: 168 * time.Hour, StainsPerPib: 2, FootprintsFor: 6 * time.Hour,
	StepsFor: time.Hour, StepsPerMap: 5, DarkFor: time.Hour, DarkEvery: 24 * time.Hour}

// marked is marks on a ground Service (Redis from testkit, a temp data dir) where ANA (1, Magma,
// Ruby) and JO (2, Aqua, Emerald) stand on Route 101, placed before the marks' OnEnter hook so no
// hook message comes late.
func marked(t *testing.T) (*Marks, *inbox) {
	b := &inbox{got: map[int64][]any{}}
	g := New(b.send, nil)
	g.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	g.Playing(2, Who{"JO", "aqua", gen3.Emerald})
	g.move(1, route101, time.Now())
	g.move(2, route101, time.Now())
	s, err := NewMarks(g, testkit.Redis(t), t.TempDir(), testLimits)
	if err != nil {
		t.Fatal(err)
	}
	return s, b
}
```

`backend/internal/ground/foot_test.go`:

```go
package ground

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFootprintsAndDark(t *testing.T) {
	s, _ := marked(t)
	ctx := context.Background()
	at := time.Now()
	s.now = func() time.Time { return at }
	for _, c := range []struct {
		pib        int64
		side, zone string
	}{{1, "magma", "route-101"}, {1, "magma", "oldale"}, {2, "aqua", "route-104"}, {1, "magma", ""}} {
		if err := s.Seen(ctx, c.pib, c.side, c.zone); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Footprints(ctx, "aqua") // Aqua sees Magma's
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !got["route-101"].Equal(time.UnixMilli(at.UnixMilli())) {
		t.Fatalf("Aqua sees %v", got)
	}
	if got, _ := s.Footprints(ctx, "magma"); len(got) != 1 || got["route-104"].IsZero() {
		t.Fatalf("Magma sees %v", got)
	}
	s.now = func() time.Time { return at.Add(testLimits.FootprintsFor + time.Second) }
	if got, _ := s.Footprints(ctx, "aqua"); len(got) != 0 {
		t.Fatalf("past the window: %v", got)
	}

	// Dark: no marks for an hour, once a day.
	s.now = func() time.Time { return at }
	if u, _ := s.DarkUntil(ctx, 2); u != nil {
		t.Fatalf("dark before going dark: %v", u)
	}
	until, err := s.GoDark(ctx, 2)
	if err != nil || !until.Equal(at.Add(time.Hour)) {
		t.Fatalf("go dark: %v %v", until, err)
	}
	if u, _ := s.DarkUntil(ctx, 2); u == nil || u.Sub(until).Abs() > time.Second {
		t.Fatalf("dark until %v, want %v", u, until)
	}
	if err := s.Seen(ctx, 2, "aqua", "route-110"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Footprints(ctx, "magma"); !got["route-110"].IsZero() {
		t.Fatal("a dark Pib left a footprint")
	}
	var soon TooSoon
	if _, err := s.GoDark(ctx, 2); !errors.As(err, &soon) || soon.Until.Sub(at.Add(24*time.Hour)).Abs() > 2*time.Second {
		t.Fatalf("again: %v", err)
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

Run: `cd backend && go test -count=1 ./internal/ground/`
Expected: FAIL to build: `undefined: Marks`.

- [ ] **Step 3: Implement**

`backend/internal/ground/marks.go`:

```go
package ground

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Limits are the chart's settings for stains and footprints (social spec, Settings).
type Limits struct {
	StainsFor     time.Duration // PPPP_STAINS_RETENTION: a stain, its reactions and its GIF
	StainsPerPib  int           // PPPP_STAINS_PER_PIB: a Pib's newest kept
	FootprintsFor time.Duration // PPPP_FOOTPRINTS_WINDOW: zones on the turf map
	StepsFor      time.Duration // PPPP_STEPS_WINDOW: prints in the game, fading over it
	StepsPerMap   int           // PPPP_FOOTPRINTS_PER_MAP: a map's newest prints kept
	DarkFor       time.Duration // PPPP_DARK_FOR
	DarkEvery     time.Duration // PPPP_DARK_EVERY
}

// Marks are what Pibs leave behind without meaning to: bloodstains with their replays and reactions
// (stains.go), prints in the game (steps.go), footprints on the turf map and going dark (foot.go).
// All in Redis, the GIFs in files.
type Marks struct {
	g       *Service
	rdb     *redis.Client
	replays string // <data dir>/replays: one GIF per stain, never in the repo
	lim     Limits
	now     func() time.Time // tests set a fixed clock

	// OnAlert, if set, alerts a Pib: kind "stain", the text, ref the stain id. app sets it to the
	// alerts module's Add (social plan 3); nil, a reaction still counts and no alert is made.
	OnAlert func(ctx context.Context, pib int64, kind, text, ref string)

	mu      sync.Mutex
	pending map[string][]Step // new prints by map key, until the next flush

	rmu  sync.Mutex           // a stain and a replay of the same blackout meet under it
	gifs map[int64]waitingGIF // a replay that came before its stain
}

// NewMarks keeps marks in rdb and the replay GIFs in dataDir/replays, and sets itself on g. Call it
// while wiring, before g's first Move.
func NewMarks(g *Service, rdb *redis.Client, dataDir string, l Limits) (*Marks, error) {
	dir := filepath.Join(dataDir, "replays")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	m := &Marks{g: g, rdb: rdb, replays: dir, lim: l, now: time.Now,
		pending: map[string][]Step{}, gifs: map[int64]waitingGIF{}}
	g.marks = m
	return m, nil
}

// Step is a print in the game: a Pib of side passed tile (x, y) going dir, by gait, at (unix ms).
type Step struct {
	X    int16     `json:"x"`
	Y    int16     `json:"y"`
	Side string    `json:"side"`
	Dir  string    `json:"dir"` // up, down, left, right
	Gait gen3.Gait `json:"gait"`
	Pib  int64     `json:"pib"`
	At   int64     `json:"at"`
}

// StepsHere is the prints' part of the live "ground" message: every print on the map in the window
// but your own, on entering it and each second it gets new ones.
type StepsHere struct {
	T     string `json:"t"`
	Map   string `json:"map"`
	Steps []Step `json:"steps"`
}

// waitingGIF is a replay that came before its stain (Replay, Stain).
type waitingGIF struct {
	gif []byte
	at  time.Time
}
```

`backend/internal/ground/foot.go`:

```go
package ground

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// TooSoon is GoDark's answer within PPPP_DARK_EVERY of the last time: Until is when it may again.
type TooSoon struct{ Until time.Time }

func (e TooSoon) Error() string {
	left := time.Until(e.Until)
	if left >= time.Hour {
		return fmt.Sprintf("you went dark recently: again in %d h", int(left.Hours()+0.5))
	}
	return fmt.Sprintf("you went dark recently: again in %d min", int(left.Minutes()+0.5))
}

func darkKey(pib int64) string { return "dark:" + strconv.FormatInt(pib, 10) }
func coolKey(pib int64) string { return "dark:cool:" + strconv.FormatInt(pib, 10) }

// Seen marks zone as walked by side now, for the other side's turf map (an active report: a key in
// the last 5 minutes). A dark Pib leaves no mark; "" (a map of no zone) neither.
func (s *Marks) Seen(ctx context.Context, pib int64, side, zone string) error {
	if zone == "" || side == "" {
		return nil
	}
	if dark, err := s.Dark(ctx, pib); err != nil || dark {
		return err
	}
	k := "foot:" + side
	now := s.now()
	_, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.ZAdd(ctx, k, redis.Z{Score: float64(now.UnixMilli()), Member: zone})
		p.ZRemRangeByScore(ctx, k, "-inf", "("+strconv.FormatInt(now.Add(-s.lim.FootprintsFor).UnixMilli(), 10))
		return nil
	})
	if err != nil {
		return fmt.Errorf("seen: %w", err)
	}
	return nil
}

// Footprints is where the side other than mine walked within the window: zone → last seen.
func (s *Marks) Footprints(ctx context.Context, mine string) (map[string]time.Time, error) {
	other := map[string]string{"magma": "aqua", "aqua": "magma"}[mine]
	out := map[string]time.Time{}
	if other == "" {
		return out, nil
	}
	zs, err := s.rdb.ZRangeByScoreWithScores(ctx, "foot:"+other, &redis.ZRangeBy{
		Min: strconv.FormatInt(s.now().Add(-s.lim.FootprintsFor).UnixMilli(), 10), Max: "+inf"}).Result()
	if err != nil {
		return nil, fmt.Errorf("footprints: %w", err)
	}
	for _, z := range zs {
		out[z.Member.(string)] = time.UnixMilli(int64(z.Score))
	}
	return out, nil
}

// GoDark hides pib from footprints (in the game and on the turf map) for PPPP_DARK_FOR, at most once
// per PPPP_DARK_EVERY; TooSoon otherwise. Ghosts, say and points are unaffected.
func (s *Marks) GoDark(ctx context.Context, pib int64) (time.Time, error) {
	now := s.now()
	ok, err := s.rdb.SetNX(ctx, coolKey(pib), 1, s.lim.DarkEvery).Result()
	if err != nil {
		return time.Time{}, fmt.Errorf("go dark: %w", err)
	}
	if !ok {
		left, err := s.rdb.PTTL(ctx, coolKey(pib)).Result()
		if err != nil {
			return time.Time{}, fmt.Errorf("go dark: %w", err)
		}
		return time.Time{}, TooSoon{now.Add(left).Truncate(time.Second)}
	}
	if err := s.rdb.Set(ctx, darkKey(pib), 1, s.lim.DarkFor).Err(); err != nil {
		return time.Time{}, fmt.Errorf("go dark: %w", err)
	}
	return now.Add(s.lim.DarkFor), nil
}

// DarkUntil is when pib's dark hour ends; nil when they are not dark.
func (s *Marks) DarkUntil(ctx context.Context, pib int64) (*time.Time, error) {
	left, err := s.rdb.PTTL(ctx, darkKey(pib)).Result()
	if err != nil {
		return nil, fmt.Errorf("dark: %w", err)
	}
	if left <= 0 {
		return nil, nil
	}
	t := s.now().Add(left)
	return &t, nil
}

// Dark is whether pib is dark now.
func (s *Marks) Dark(ctx context.Context, pib int64) (bool, error) {
	n, err := s.rdb.Exists(ctx, darkKey(pib)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return false, fmt.Errorf("dark: %w", err)
	}
	return n == 1, nil
}
```

```diff
--- a/backend/internal/ground/ground.go
+++ b/backend/internal/ground/ground.go
@@ -1,6 +1,7 @@
 // Package ground is what Pibs share on the map: where each one stands (their console's Where
 // stream), their ghosts on other Pibs' screens, the sprite sheets ghosts are drawn with, cut from
-// the cartridges, and the notes left on tiles (notes.go). Stains and footprints come with plan 5.
+// the cartridges, the notes left on tiles (notes.go), and the marks Pibs leave behind: bloodstains,
+// prints and footprints (marks.go).
 package ground
 
 import (
@@ -79,6 +80,7 @@
 	sheets map[string][]byte // PNG by cartridge sha1 and gender (sprites.go)
 
 	enter []func(pib int64, key string) // OnEnter: set while wiring, read only after
+	marks *Marks                        // NewMarks: set while wiring; nil, Move leaves no prints
 }
 
 // New sends live messages through send (live.Hub.Send) and cuts sprite sheets from c's cartridges.
```

- [ ] **Step 4: Run them to verify they pass**

Run: `cd backend && go test -count=1 -race ./internal/ground/`
Expected: `ok` (Docker running: testcontainers starts Redis).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/ground
git commit -m "ground: Marks, turf footprints and going dark"
```

---

### Task 6: wire `Replay` and the console's answer

**Files:**
- Modify: `backend/internal/wire/wire.go`, `backend/internal/emu/console.go`
- Test: `backend/internal/emu/console_test.go`

**Interfaces:**
- Consumes: `emu.NewRing`, `Ring.Add`, `Ring.GIF`, `ReplayEvery`, `maxReplay` (Task 2).
- Produces: `wire.Replay Kind = 'Y'`: worker → console, empty (answer with the GIF); console → worker → brain, the GIF (empty: none).

- [ ] **Step 1: Write the failing test**

```diff
--- a/backend/internal/emu/console_test.go
+++ b/backend/internal/emu/console_test.go
@@ -1,6 +1,8 @@
 package emu
 
 import (
+	"bytes"
+	"image/gif"
 	"net"
 	"testing"
 	"time"
@@ -86,6 +88,25 @@
 			break
 		}
 	}
+	// The last frames as a GIF: 120 frames ran, so 30 are held.
+	_ = wire.Write(brain, wire.Replay, nil)
+	for {
+		k, p, err := wire.Read(brain)
+		if err != nil {
+			t.Fatal(err)
+		}
+		if k != wire.Replay {
+			continue
+		}
+		g, err := gif.DecodeAll(bytes.NewReader(p))
+		if err != nil {
+			t.Fatalf("replay: %v", err)
+		}
+		if g.Config.Width != Width || g.Config.Height != Height || len(g.Image) == 0 || len(g.Image) > ReplayFrames {
+			t.Fatalf("replay %dx%d, %d frames", g.Config.Width, g.Config.Height, len(g.Image))
+		}
+		break
+	}
 	brain.Close()
 	select {
 	case err := <-done:
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 -run TestConsole ./internal/emu/`
Expected: FAIL to build: `undefined: wire.Replay`.

- [ ] **Step 3: Implement**

```diff
--- a/backend/internal/wire/wire.go
+++ b/backend/internal/wire/wire.go
@@ -26,6 +26,7 @@
 	Ready     Kind = 'R' // console → brain: booted, frames follow
 	Video     Kind = 'V' // console → brain: an encoded frame
 	Audio     Kind = 'A' // console → brain: s16le mono samples
+	Replay    Kind = 'Y' // worker → console: answer with the last 5 s as a GIF; console → worker → brain: that GIF (empty: none)
 
 	// Link only (brain ⇄ worker), next to KeyFrame, Video and Audio:
 	Watch      Kind = 'W' // brain → worker: the cart (JSON, ROM included); the brain has a viewer
```

```diff
--- a/backend/internal/emu/console.go
+++ b/backend/internal/emu/console.go
@@ -23,7 +23,8 @@
 func split(keys uint16) (gba uint16, fast bool) { return keys &^ fastBit, keys&fastBit != 0 }
 
 // Run is the console process: it boots from Boot, Path and State (empty = fresh), answers Ready,
-// then plays one frame per FramePeriod, sending Video and Audio, until conn closes.
+// then plays one frame per FramePeriod, sending Video and Audio, until conn closes. It keeps every
+// ReplayEvery-th frame in a Ring and answers Replay with their GIF.
 func Run(conn io.ReadWriteCloser) error {
 	defer conn.Close()
 	r := bufio.NewReader(conn)
@@ -70,6 +71,9 @@
 	audio := make([]int16, 2048)
 	pcm := make([]byte, 0, 4096)
 	key, paused, fast := true, false, false
+	ring, frames := NewRing(), 0
+	gifs := make(chan []byte, 1) // a Replay's GIF, built off the loop
+	building := false            // the ring is frozen while a GIF is built from it
 	tick := time.NewTicker(FramePeriod)
 	defer tick.Stop()
 	for {
@@ -117,6 +121,26 @@
 				if err := w.Flush(); err != nil {
 					return err
 				}
+			case wire.Replay:
+				if !building { // a second ask meanwhile gets the same answer
+					building = true
+					go func() {
+						b, err := ring.GIF()
+						if err != nil || len(b) > maxReplay {
+							b = nil // no replay rather than a broken or oversized one
+						}
+						gifs <- b
+					}()
+				}
+			}
+			continue
+		case b := <-gifs:
+			building = false
+			if err := wire.Write(w, wire.Replay, b); err != nil {
+				return err
+			}
+			if err := w.Flush(); err != nil {
+				return err
 			}
 			continue
 		case <-tick.C:
@@ -132,6 +156,9 @@
 		// ponytail: fast-forward audio is the last frame only (choppy); resample it if players mind.
 		for i := 0; i < n; i++ {
 			core.RunFrame()
+			if frames++; frames%ReplayEvery == 0 && !building {
+				ring.Add(core.Pixels())
+			}
 			pcm = pcm[:0]
 			for _, s := range core.Audio(audio) {
 				pcm = binary.LittleEndian.AppendUint16(pcm, uint16(s))
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 -race -run TestConsole ./internal/emu/ && go test -count=1 ./internal/wire/`
Expected: `ok` twice (TestConsole skips without ROMs).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/wire/wire.go backend/internal/emu/console.go backend/internal/emu/console_test.go
git commit -m "emu: keep the last 5 s and answer Replay with a GIF"
```

---

### Task 7: ground, stains, replays and reactions

**Files:**
- Create: `backend/internal/ground/stains.go`
- Test: `backend/internal/ground/stains_test.go`

**Interfaces:**
- Consumes: Task 5 (`Marks`, `waitingGIF`, test helpers); `gen3.Event.Tile`, `gen3.MapKey` (Task 1, plan 1); plan 4's `Service.On`, `WhoIs`, `send`.
- Produces:
  - `var Faces map[string]string`; `ErrNoStain`, `ErrNotYourStain`, `ErrOwnStain`, `ErrFace`
  - `type StainView struct{ ID string; X, Y int16; Handle string; At time.Time; Replay bool; Reactions map[string]int; MineFace string; Mine bool }` (JSON `id x y handle at replay reactions mine_face mine`)
  - `type StainsHere struct{ T, Map string; Stains []StainView }` (`{"t":"ground","map","stains"}`: plan 4's part, the map's whole list)
  - `func (s *Marks) Stain(ctx, pib int64, game gen3.Game, e gen3.Event) error`
  - `func (s *Marks) Replay(ctx, pib int64, gif []byte) error`
  - `func (s *Marks) ReplayFile(ctx, id string) (string, error)`
  - `func (s *Marks) Remove(ctx, id string, pib int64, admin bool) error`
  - `func (s *Marks) React(ctx, id string, pib int64, face string) error`; `Unreact(ctx, id string, pib int64) error`
  - unexported: `s.stainsOn(ctx, key) (mapStains, error)`, `mapStains.msg(key, pib) StainsHere`, `s.pushStains(ctx, key)`, `s.sweepGIFs()`, `s.gifPath(id)`; test helper `blackout(x, y) gen3.Event`

- [ ] **Step 1: Write the failing test**

`backend/internal/ground/stains_test.go`:

```go
package ground

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// blackout is a blackout at (x, y) on Route 101 (group 0, num 16), as the link brings it (float64).
func blackout(x, y int16) gen3.Event {
	return gen3.Event{Kind: "blackout", Data: map[string]any{"group": 0.0, "num": 16.0, "x": float64(x), "y": float64(y)}}
}

func TestStains(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(5, 7)); err != nil {
		t.Fatal(err)
	}
	g := lastOf[StainsHere](t, b, 2)
	if g.Map != "MAP_ROUTE101" || len(g.Stains) != 1 || g.Stains[0].Handle != "ANA" || g.Stains[0].X != 5 || g.Stains[0].Mine || g.Stains[0].Replay {
		t.Fatalf("JO sees %+v", g)
	}
	id := g.Stains[0].ID
	if mine := lastOf[StainsHere](t, b, 1); !mine.Stains[0].Mine {
		t.Fatalf("ANA sees %+v", mine)
	}
	// A link room has no key: no stain.
	if err := s.Stain(ctx, 1, gen3.Ruby, gen3.Event{Kind: "blackout", Data: map[string]any{"group": 25.0, "num": 25.0, "x": 1.0, "y": 1.0}}); err != nil {
		t.Fatal(err)
	}

	// Reactions: not your own; JO's face counts, again takes it back; one alert per Pib.
	var alerts []string
	s.OnAlert = func(_ context.Context, pib int64, kind, text, ref string) {
		if pib != 1 || kind != "stain" || ref != id {
			t.Errorf("alert to %d %s %s", pib, kind, ref)
		}
		alerts = append(alerts, text)
	}
	if err := s.React(ctx, id, 1, "sad"); !errors.Is(err, ErrOwnStain) {
		t.Fatalf("own stain: %v", err)
	}
	if err := s.React(ctx, id, 2, "meh"); !errors.Is(err, ErrFace) {
		t.Fatalf("bad face: %v", err)
	}
	if err := s.React(ctx, id, 2, "sad"); err != nil {
		t.Fatal(err)
	}
	if g := lastOf[StainsHere](t, b, 2); g.Stains[0].MineFace != "sad" || g.Stains[0].Reactions["sad"] != 1 {
		t.Fatalf("after JO's face: %+v", g.Stains[0])
	}
	if err := s.Unreact(ctx, id, 2); err != nil {
		t.Fatal(err)
	}
	if err := s.React(ctx, id, 2, "wow"); err != nil {
		t.Fatal(err)
	}
	if g := lastOf[StainsHere](t, b, 1); g.Stains[0].MineFace != "" || g.Stains[0].Reactions["wow"] != 1 || g.Stains[0].Reactions["sad"] != 0 {
		t.Fatalf("ANA sees %+v", g.Stains[0])
	}
	if len(alerts) != 1 || alerts[0] != "JO reacted 😢 where you blacked out" {
		t.Fatalf("alerts %q", alerts)
	}

	// Only the owner or an admin removes; the GIF goes with it.
	if err := s.Remove(ctx, id, 2, false); !errors.Is(err, ErrNotYourStain) {
		t.Fatalf("JO removes ANA's: %v", err)
	}
	if err := s.Replay(ctx, 1, []byte("GIF89a")); err != nil {
		t.Fatal(err)
	}
	path, err := s.ReplayFile(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(ctx, id, 2, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("GIF left behind: %v", err)
	}
	if g := lastOf[StainsHere](t, b, 2); len(g.Stains) != 0 {
		t.Fatalf("removed, JO sees %+v", g.Stains)
	}
	if _, err := s.ReplayFile(ctx, id); !errors.Is(err, ErrNoStain) {
		t.Fatalf("replay of a removed stain: %v", err)
	}
}

// A Pib keeps their newest StainsPerPib stains; older ones go, GIFs included.
func TestStainTrim(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	at := time.Now()
	for i := range 3 {
		s.now = func() time.Time { return at.Add(time.Duration(i) * time.Minute) }
		if err := s.Stain(ctx, 1, gen3.Ruby, blackout(int16(i), 0)); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if err := s.Replay(ctx, 1, []byte("GIF89a")); err != nil {
				t.Fatal(err)
			}
		}
	}
	g := lastOf[StainsHere](t, b, 2)
	if len(g.Stains) != 2 || g.Stains[0].X != 1 || g.Stains[1].X != 2 {
		t.Fatalf("kept %+v", g.Stains)
	}
	if left, _ := os.ReadDir(s.replays); len(left) != 0 {
		t.Fatalf("the dropped stain's GIF is still there: %v", left)
	}
}

// The replay and the stain race: either may come first, within 30 s.
func TestReplayAttach(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	at := time.Now()
	s.now = func() time.Time { return at }
	if err := s.Replay(ctx, 1, []byte("GIF89a-early")); err != nil { // before its stain
		t.Fatal(err)
	}
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(5, 7)); err != nil {
		t.Fatal(err)
	}
	g := lastOf[StainsHere](t, b, 2)
	if len(g.Stains) != 1 || !g.Stains[0].Replay {
		t.Fatalf("early replay not attached: %+v", g.Stains)
	}
	if p, err := s.ReplayFile(ctx, g.Stains[0].ID); err != nil {
		t.Fatal(err)
	} else if got, _ := os.ReadFile(p); string(got) != "GIF89a-early" {
		t.Fatalf("GIF %q", got)
	}

	// A replay 31 s after the newest stain belongs to none; a stain 31 s after a lone replay gets none.
	s.now = func() time.Time { return at.Add(31 * time.Second) }
	if err := s.Replay(ctx, 1, []byte("GIF89a-late")); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return at.Add(62 * time.Second) }
	if err := s.Stain(ctx, 1, gen3.Ruby, blackout(6, 7)); err != nil {
		t.Fatal(err)
	}
	if g := lastOf[StainsHere](t, b, 2); len(g.Stains) != 2 || g.Stains[1].Replay {
		t.Fatalf("late replay attached: %+v", g.Stains)
	}

	// The hourly sweep deletes GIFs older than the retention.
	old := at.Add(-testLimits.StainsFor - time.Hour)
	if err := os.Chtimes(s.gifPath(g.Stains[0].ID), old, old); err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return at }
	s.sweepGIFs()
	if left, _ := os.ReadDir(s.replays); len(left) != 0 {
		t.Fatalf("old GIF kept: %v", left)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run 'TestStain|TestReplayAttach' ./internal/ground/`
Expected: FAIL to build: `undefined: StainsHere`.

- [ ] **Step 3: Implement**

`backend/internal/ground/stains.go`:

```go
package ground

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Faces are the six reactions to a stain (v2's), with the emoji alerts show them as.
var Faces = map[string]string{"like": "👍", "love": "❤️", "haha": "😆", "wow": "😮", "sad": "😢", "angry": "😠"}

var (
	ErrNoStain      = errors.New("no such stain")
	ErrNotYourStain = errors.New("that stain is not yours")
	ErrOwnStain     = errors.New("not on your own stain")
	ErrFace         = errors.New("no such face")
)

// replayFor is how long a stain waits for its replay, and a replay for its stain.
const replayFor = 30 * time.Second

// stain is what Redis keeps of one: stain:<id>, JSON, expiring with the retention. stains:<map> and
// stains:pib:<pib> (sorted sets of ids by time) find them; stain:react:<id> (pib → face) and
// stain:fans:<id> (every Pib who ever reacted: one alert each) go with it.
type stain struct {
	ID     string `json:"id"`
	Pib    int64  `json:"pib"`
	Handle string `json:"handle"`
	Map    string `json:"map"`
	X      int16  `json:"x"`
	Y      int16  `json:"y"`
	At     int64  `json:"at"` // unix ms
	Replay bool   `json:"replay"`
}

// StainView is a stain as one Pib sees it (the live socket's "ground").
type StainView struct {
	ID        string         `json:"id"`
	X         int16          `json:"x"`
	Y         int16          `json:"y"`
	Handle    string         `json:"handle"`
	At        time.Time      `json:"at"`
	Replay    bool           `json:"replay"`
	Reactions map[string]int `json:"reactions"`
	MineFace  string         `json:"mine_face"` // "" when you have not reacted
	Mine      bool           `json:"mine"`
}

// StainsHere is the stains' part of the live "ground" message (notes send theirs): always the
// map's whole list.
type StainsHere struct {
	T      string      `json:"t"`
	Map    string      `json:"map"`
	Stains []StainView `json:"stains"`
}

// mapStains is a map's stains with their reactions, read once and shown to each Pib there.
type mapStains struct {
	list  []stain
	faces []map[string]string // pib → face, by list index
}

func (m mapStains) msg(key string, pib int64) StainsHere {
	out := StainsHere{T: "ground", Map: key, Stains: []StainView{}}
	me := strconv.FormatInt(pib, 10)
	for i, st := range m.list {
		v := StainView{ID: st.ID, X: st.X, Y: st.Y, Handle: st.Handle, At: time.UnixMilli(st.At), Replay: st.Replay,
			Reactions: map[string]int{}, Mine: st.Pib == pib, MineFace: m.faces[i][me]}
		for _, f := range m.faces[i] {
			v.Reactions[f]++
		}
		out.Stains = append(out.Stains, v)
	}
	return out
}

func stainKey(id string) string     { return "stain:" + id }
func reactKey(id string) string     { return "stain:react:" + id }
func fansKey(id string) string      { return "stain:fans:" + id }
func stainsKey(key string) string   { return "stains:" + key }
func pibStainsKey(pib int64) string { return "stains:pib:" + strconv.FormatInt(pib, 10) }
func (s *Marks) gifPath(id string) string {
	return filepath.Join(s.replays, id+".gif")
}

// Stain marks where pib blacked out (a gen3 "blackout" event, which carries the map and tile) and
// shows it to everyone on that map. A map with no key (a link room) gets none. The Pib's oldest
// stains past the limit go.
func (s *Marks) Stain(ctx context.Context, pib int64, game gen3.Game, e gen3.Event) error {
	group, num, x, y, ok := e.Tile()
	key := gen3.MapKey(game, group, num)
	if !ok || key == "" {
		return nil
	}
	who, _ := s.g.WhoIs(pib)
	handle := who.Handle
	if handle == "" {
		handle = "PIB"
	}
	now := s.now()
	st := stain{ID: rand.Text(), Pib: pib, Handle: handle, Map: key, X: x, Y: y, At: now.UnixMilli()}
	s.rmu.Lock()
	defer s.rmu.Unlock()
	if w, ok := s.gifs[pib]; ok && now.Sub(w.at) < replayFor {
		delete(s.gifs, pib)
		if err := s.writeGIF(st.ID, w.gif); err != nil {
			slog.Warn("replay not written", "pib", pib, "err", err)
		} else {
			st.Replay = true
		}
	}
	b, _ := json.Marshal(st)
	ttl := s.lim.StainsFor
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, stainKey(st.ID), b, ttl)
		p.ZAdd(ctx, stainsKey(key), redis.Z{Score: float64(st.At), Member: st.ID})
		p.ZRemRangeByScore(ctx, stainsKey(key), "-inf", strconv.FormatInt(now.Add(-ttl).UnixMilli(), 10))
		p.Expire(ctx, stainsKey(key), ttl)
		p.ZAdd(ctx, pibStainsKey(pib), redis.Z{Score: float64(st.At), Member: st.ID})
		p.Expire(ctx, pibStainsKey(pib), ttl)
		return nil
	}); err != nil {
		return fmt.Errorf("stain: %w", err)
	}
	old, err := s.rdb.ZRevRange(ctx, pibStainsKey(pib), int64(s.lim.StainsPerPib), -1).Result()
	if err != nil {
		return fmt.Errorf("stain: %w", err)
	}
	maps := map[string]bool{key: true}
	for _, id := range old {
		gone, err := s.drop(ctx, id)
		if err != nil {
			return err
		}
		maps[gone.Map] = true
	}
	for m := range maps {
		s.pushStains(ctx, m)
	}
	return nil
}

// Replay attaches a blackout's GIF to pib's newest stain from the last 30 s, or keeps it 30 s for a
// stain still on its way (the recorder and the replay race).
func (s *Marks) Replay(ctx context.Context, pib int64, gif []byte) error {
	now := s.now()
	s.rmu.Lock()
	defer s.rmu.Unlock()
	ids, err := s.rdb.ZRevRangeByScore(ctx, pibStainsKey(pib), &redis.ZRangeBy{
		Min: strconv.FormatInt(now.Add(-replayFor).UnixMilli(), 10), Max: "+inf", Count: 1}).Result()
	if err != nil {
		return fmt.Errorf("replay: %w", err)
	}
	if len(ids) == 0 {
		for p, w := range s.gifs { // forget the ones nobody claimed
			if now.Sub(w.at) >= replayFor {
				delete(s.gifs, p)
			}
		}
		s.gifs[pib] = waitingGIF{gif, now}
		return nil
	}
	st, err := s.get(ctx, ids[0])
	if err != nil {
		return err
	}
	if err := s.writeGIF(st.ID, gif); err != nil {
		return fmt.Errorf("replay: %w", err)
	}
	st.Replay = true
	b, _ := json.Marshal(st)
	if err := s.rdb.SetArgs(ctx, stainKey(st.ID), b, redis.SetArgs{KeepTTL: true, Mode: "XX"}).Err(); err != nil && !errors.Is(err, redis.Nil) {
		return fmt.Errorf("replay: %w", err)
	}
	s.pushStains(ctx, st.Map)
	return nil
}

// writeGIF writes a stain's replay whole or not at all.
func (s *Marks) writeGIF(id string, gif []byte) error {
	tmp, err := os.CreateTemp(s.replays, ".gif-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(gif)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.gifPath(id))
}

// ReplayFile is the path of a stain's GIF; ErrNoStain when the stain or its replay is gone.
func (s *Marks) ReplayFile(ctx context.Context, id string) (string, error) {
	st, err := s.get(ctx, id)
	if err != nil {
		return "", err
	}
	if !st.Replay {
		return "", ErrNoStain
	}
	return s.gifPath(st.ID), nil
}

// Remove deletes a stain: its owner's, or any by an admin.
func (s *Marks) Remove(ctx context.Context, id string, pib int64, admin bool) error {
	st, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if st.Pib != pib && !admin {
		return ErrNotYourStain
	}
	if _, err := s.drop(ctx, id); err != nil {
		return err
	}
	s.pushStains(ctx, st.Map)
	return nil
}

// React sets pib's face on a stain (not their own); the owner gets one alert per Pib, at their first.
func (s *Marks) React(ctx context.Context, id string, pib int64, face string) error {
	emoji, ok := Faces[face]
	if !ok {
		return ErrFace
	}
	st, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if st.Pib == pib {
		return ErrOwnStain
	}
	until := time.UnixMilli(st.At).Add(s.lim.StainsFor)
	me := strconv.FormatInt(pib, 10)
	var first *redis.IntCmd
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HSet(ctx, reactKey(id), me, face)
		p.ExpireAt(ctx, reactKey(id), until)
		first = p.SAdd(ctx, fansKey(id), me)
		p.ExpireAt(ctx, fansKey(id), until)
		return nil
	}); err != nil {
		return fmt.Errorf("react: %w", err)
	}
	if first.Val() == 1 && s.OnAlert != nil {
		who, _ := s.g.WhoIs(pib)
		handle := who.Handle
		if handle == "" {
			handle = "Someone"
		}
		s.OnAlert(ctx, st.Pib, "stain", fmt.Sprintf("%s reacted %s where you blacked out", handle, emoji), st.ID)
	}
	s.pushStains(ctx, st.Map)
	return nil
}

// Unreact takes pib's face back.
func (s *Marks) Unreact(ctx context.Context, id string, pib int64) error {
	st, err := s.get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.rdb.HDel(ctx, reactKey(id), strconv.FormatInt(pib, 10)).Err(); err != nil {
		return fmt.Errorf("unreact: %w", err)
	}
	s.pushStains(ctx, st.Map)
	return nil
}

func (s *Marks) get(ctx context.Context, id string) (stain, error) {
	var st stain
	b, err := s.rdb.Get(ctx, stainKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return st, ErrNoStain
	}
	if err != nil {
		return st, fmt.Errorf("stain %s: %w", id, err)
	}
	return st, json.Unmarshal(b, &st)
}

// drop deletes a stain, its reactions and its GIF; a stain already gone is no error.
func (s *Marks) drop(ctx context.Context, id string) (stain, error) {
	st, err := s.get(ctx, id)
	if err != nil && !errors.Is(err, ErrNoStain) {
		return st, err
	}
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Del(ctx, stainKey(id), reactKey(id), fansKey(id))
		if st.Map != "" {
			p.ZRem(ctx, stainsKey(st.Map), id)
		}
		if st.Pib != 0 {
			p.ZRem(ctx, pibStainsKey(st.Pib), id)
		}
		return nil
	}); err != nil {
		return st, fmt.Errorf("drop stain: %w", err)
	}
	if err := os.Remove(s.gifPath(id)); err != nil && !os.IsNotExist(err) {
		slog.Warn("replay not deleted", "stain", id, "err", err)
	}
	return st, nil
}

// stainsOn reads a map's stains within the retention, oldest first, with their reactions.
func (s *Marks) stainsOn(ctx context.Context, key string) (mapStains, error) {
	var m mapStains
	ids, err := s.rdb.ZRangeByScore(ctx, stainsKey(key), &redis.ZRangeBy{
		Min: strconv.FormatInt(s.now().Add(-s.lim.StainsFor).UnixMilli(), 10), Max: "+inf"}).Result()
	if err != nil || len(ids) == 0 {
		return m, err
	}
	gets := make([]*redis.StringCmd, len(ids))
	faces := make([]*redis.MapStringStringCmd, len(ids))
	_, err = s.rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		for i, id := range ids {
			gets[i] = p.Get(ctx, stainKey(id))
			faces[i] = p.HGetAll(ctx, reactKey(id))
		}
		return nil
	})
	if err != nil && !errors.Is(err, redis.Nil) {
		return m, err
	}
	for i := range ids {
		var st stain
		b, err := gets[i].Bytes()
		if err != nil || json.Unmarshal(b, &st) != nil {
			continue // expired meanwhile
		}
		m.list = append(m.list, st)
		m.faces = append(m.faces, faces[i].Val())
	}
	return m, nil
}

// pushStains shows a map's stains to every Pib on it, each with their own face and stains marked.
func (s *Marks) pushStains(ctx context.Context, key string) {
	m, err := s.stainsOn(ctx, key)
	if err != nil {
		slog.Warn("stains not pushed", "map", key, "err", err)
		return
	}
	for pib := range s.g.On(key) {
		s.g.send(pib, m.msg(key, pib))
	}
}

// sweepGIFs deletes replay GIFs older than the stain retention: their stains are gone from Redis.
func (s *Marks) sweepGIFs() {
	paths, _ := filepath.Glob(filepath.Join(s.replays, "*.gif"))
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && s.now().Sub(fi.ModTime()) > s.lim.StainsFor {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				slog.Warn("old replay not deleted", "path", p, "err", err)
			}
		}
	}
}
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && go test -count=1 -race ./internal/ground/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/ground/stains.go backend/internal/ground/stains_test.go
git commit -m "ground: bloodstains, their replays and reactions"
```

---

### Task 8: frontend, the prints and stains layers and the stain entry on /play

**Files:**
- Create: `frontend/src/lib/Prints.svelte`, `frontend/src/lib/StainMarks.svelte`, `frontend/src/lib/StainEntry.svelte`
- Modify: `frontend/src/routes/play/+page.svelte`

**Interfaces:**
- Consumes: Task 4 (`StainView`, `Face`, `react`, `unreact`, `removeStain`, `replayGif`, `STEPS_WINDOW`, `printOpacity`, `turn`); plan 4's `live.ground` (`stains`, `steps`), `tileAt`, `onTile`, `ago`, `GroundBox`, and the page's `you`, `admin`, `notesHere`, `boxOpen`.
- Produces: `StainMarks.svelte` exports (module) `playReplay(id: string)`: plays a stain's replay once over the game. `StainEntry.svelte` props `{ stain: StainView; admin: boolean }`, root `<article class="entry">` (plan 4's box entry).

The layers follow plan 4's layer rules (root `position: absolute; inset: 0; overflow: hidden;
border-radius: 4px; pointer-events: none`, marks placed from `tileAt`, nothing while `!you.ow`);
1 GBA px is `100cqw / 240`, `.screen` being plan 4's container. They are drawing only: their maths is
tested in Task 4 and plan 4's `ground.test.ts`; Task 15 checks them by eye.

- [ ] **Step 1: Write the layers**

`frontend/src/lib/Prints.svelte`:

```svelte
<script lang="ts">
	// Footprints in the game (social spec, "Prints by gait"): the tiles other Pibs walked in the last
	// hour, in their side's colour, turned the way they went, fading from 0.6 to 0.1. Under the stains,
	// no motion. Drawn as small CSS shapes in GBA pixels on the 240x160 screen; nothing is measured in JS.
	import { live } from '#lib/live.svelte.ts';
	import { tileAt } from '#lib/ground.ts';
	import { printOpacity, STEPS_WINDOW, turn } from '#lib/marks.ts';
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	let now = $state(Date.now());
	$effect(() => {
		const t = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(t);
	});
	const prints = $derived.by(() => {
		const you = live.here?.you;
		if (!you?.ow) return [];
		return (live.ground.steps ?? []).flatMap((s) => {
			const at = tileAt(s.x - you.x, s.y - you.y);
			const o = printOpacity(now - s.at, STEPS_WINDOW);
			return at && o > 0 ? [{ s, at, o }] : [];
		});
	});
	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
</script>

<div class="prints" aria-hidden="true">
	{#each prints as p (`${p.s.x},${p.s.y},${p.s.pib}`)}
		<div class="print {p.s.side} {p.s.gait}" style:left={left(p.at.x)} style:top={top(p.at.y)} style:opacity={p.o} style:rotate="{turn[p.s.dir]}deg">
			<i></i><i></i>
		</div>
	{/each}
</div>

<style>
	/* 1 GBA px = 100cqw / 240 (.screen is the container). Each print is its 16x16 tile, drawn pointing up. */
	.prints {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	.print {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
		--c: var(--magma);
	}
	.print.aqua {
		--c: var(--aqua);
	}
	i {
		position: absolute;
		background: var(--c);
	}
	/* walk: two 4x6 shoe prints side by side */
	.walk i {
		top: calc(5 * var(--px));
		width: calc(4 * var(--px));
		height: calc(6 * var(--px));
		border-radius: calc(2 * var(--px)) calc(2 * var(--px)) var(--px) var(--px);
	}
	.walk i:first-child {
		left: calc(3 * var(--px));
	}
	.walk i:last-child {
		left: calc(9 * var(--px));
	}
	/* run: staggered and 2 px longer, a 1 px dust dash behind each */
	.run i {
		width: calc(4 * var(--px));
		height: calc(8 * var(--px));
		border-radius: calc(2 * var(--px)) calc(2 * var(--px)) var(--px) var(--px);
		box-shadow: 0 calc(2 * var(--px)) 0 calc(-1 * var(--px)) var(--c);
	}
	.run i:first-child {
		left: calc(3 * var(--px));
		top: calc(1 * var(--px));
	}
	.run i:last-child {
		left: calc(9 * var(--px));
		top: calc(5 * var(--px));
	}
	/* bike: one 2 px tyre line through the tile */
	.bike i:first-child {
		left: calc(7 * var(--px));
		width: calc(2 * var(--px));
		height: 100%;
	}
	/* mach: the line 1 px wider, plus two thin speed streaks */
	.mach i:first-child {
		left: calc(6.5 * var(--px));
		width: calc(3 * var(--px));
		height: 100%;
	}
	.mach i:last-child {
		left: calc(3 * var(--px));
		top: calc(4 * var(--px));
		width: var(--px);
		height: calc(8 * var(--px));
		box-shadow: calc(9 * var(--px)) 0 0 var(--c);
	}
	/* jump: a 6x6 ring where the wheels landed, no line into the tile */
	.jump i:first-child {
		left: calc(5 * var(--px));
		top: calc(5 * var(--px));
		width: calc(6 * var(--px));
		height: calc(6 * var(--px));
		box-sizing: border-box;
		border: var(--px) solid var(--c);
		border-radius: 50%;
		background: none;
	}
	.bike i:last-child,
	.jump i:last-child {
		display: none;
	}
</style>
```

`frontend/src/lib/StainMarks.svelte`:

```svelte
<script lang="ts" module>
	// The replay on screen: one at a time; n makes each showing a new URL, so the GIF starts over.
	let showing = $state<{ id: string; n: number } | null>(null);
	let shown = 0;
	/** Plays a stain's replay once over the game (the stain box's Replay). */
	export function playReplay(id: string) {
		showing = { id, n: ++shown };
	}
</script>

<script lang="ts">
	// Bloodstains on your map (social spec, "Bloodstains", "On the screen"): a red splat on each tile
	// where a Pib blacked out, above the prints and under the note glows. Stepping onto one with a replay plays
	// it once by itself: centred, red-tinted, rising out of and dissolving into a red haze (v2). In GBA
	// pixels on the 240x160 screen, sized in CSS.
	import { prefersReducedMotion } from 'svelte/motion';
	import { live } from '#lib/live.svelte.ts';
	import { replayGif } from '#lib/api.ts';
	import { onTile, tileAt } from '#lib/ground.ts';
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const marks = $derived.by(() => {
		const you = live.here?.you;
		if (!you?.ow) return [];
		return (live.ground.stains ?? []).flatMap((s) => {
			const at = tileAt(s.x - you.x, s.y - you.y);
			return at ? [{ s, at }] : [];
		});
	});

	// Stepping onto a stain's tile (not standing there already) plays its newest replay, motion allowed.
	let stoodOn = '';
	$effect(() => {
		const here = live.here;
		const tile = here && live.ground.map === here.map ? `${here.map}:${here.you.x},${here.you.y}` : '';
		if (tile === stoodOn) return;
		stoodOn = tile;
		const s = here && tile ? onTile(live.ground.stains, here.you).at(-1) : undefined;
		if (s?.replay && here?.you.free && !prefersReducedMotion.current) playReplay(s.id);
	});

	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
</script>

<div class="stains" aria-hidden="true">
	{#each marks as m (m.s.id)}
		<span class="mark" style:left={left(m.at.x)} style:top={top(m.at.y)}><i></i></span>
	{/each}
</div>
{#if showing}
	{#key showing.n}
		<div class="replay" class:still={prefersReducedMotion.current} onanimationend={() => (showing = null)} role="img" aria-label="Replay of a blackout">
			<img src={replayGif(showing.id, showing.n)} alt="" />
		</div>
	{/key}
{/if}

<style>
	.stains {
		--px: calc(100cqw / 240); /* .screen is the container */
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	/* 16x16 on its tile, a centred 12x8 splat: --alert at 0.8, a 1 px --magma-shade rim; no motion. */
	.mark {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
	}
	.mark i {
		position: absolute;
		left: calc(2 * var(--px));
		top: calc(4 * var(--px));
		width: calc(12 * var(--px));
		height: calc(8 * var(--px));
		box-sizing: border-box;
		border: var(--px) solid var(--magma-shade);
		border-radius: 55% 45% 60% 40% / 50% 60% 40% 50%;
		background: color-mix(in srgb, var(--alert) 80%, transparent);
	}
	/* The replay: centred, red-tinted, rising out of a red haze and dissolving back into it. */
	.replay {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		pointer-events: none;
		background: radial-gradient(closest-side, rgb(255 77 94 / 0.35), transparent);
		animation: haze 6s ease-in-out both;
	}
	.replay img {
		width: 70%;
		image-rendering: pixelated;
		filter: sepia(1) saturate(4) hue-rotate(-30deg) brightness(0.9);
		mix-blend-mode: screen;
		animation: rise 6s ease-in-out both;
	}
	@keyframes haze {
		0%,
		100% {
			opacity: 0;
		}
		12%,
		85% {
			opacity: 1;
		}
	}
	@keyframes rise {
		0% {
			opacity: 0;
			transform: translateY(12%) scale(0.9);
			filter: sepia(1) saturate(4) hue-rotate(-30deg) blur(6px);
		}
		15%,
		85% {
			opacity: 1;
			transform: none;
		}
		100% {
			opacity: 0;
			transform: translateY(-8%) scale(1.05);
			filter: sepia(1) saturate(4) hue-rotate(-30deg) blur(8px);
		}
	}
	/* Reduced motion: no rise, no haze; it shows for the replay's length and goes. */
	.replay.still,
	.replay.still img {
		animation: still 5.5s step-end both;
	}
	@keyframes still {
		to {
			opacity: 0;
		}
	}
</style>
```

- [ ] **Step 2: Write the entry**

`frontend/src/lib/StainEntry.svelte` (as plan 4's `NoteEntry`: no state beyond an error line, the change
arrives through `live.ground`; the box's cursor is an outline, so a lit face is a red border):

```svelte
<script lang="ts">
	// A stain in the box (social spec, "The box"): who blacked out here and when, the six faces with
	// their counts (yours lit; again takes it back; never on your own), Replay when it has one, Remove
	// for its owner or an admin.
	import { react, unreact, removeStain, type Face, type StainView } from '#lib/api.ts';
	import { ago } from '#lib/ground.ts';
	import { playReplay } from '#lib/StainMarks.svelte';

	let { stain, admin }: { stain: StainView; admin: boolean } = $props();
	const faces: Face[] = ['like', 'love', 'haha', 'wow', 'sad', 'angry'];
	let error = $state('');

	// The live socket brings the change; only a refusal shows here.
	const run = (f: () => Promise<void>) => () => {
		error = '';
		f().catch((e) => (error = e.message));
	};
	const pick = (face: Face) => run(() => (stain.mine_face === face ? unreact(stain.id) : react(stain.id, face)));
</script>

<article class="entry">
	<p><span class="handle">{stain.mine ? 'You' : stain.handle}</span> blacked out here · {ago(stain.at)}</p>
	<p class="acts">
		{#each faces as face (face)}
			<button class="face" class:lit={stain.mine_face === face} disabled={stain.mine} aria-pressed={stain.mine_face === face} aria-label={face} onclick={pick(face)}>
				<img src="/faces/{face}.png" alt="" />{stain.reactions[face] ?? 0}
			</button>
		{/each}
		{#if stain.replay}<button onclick={() => playReplay(stain.id)}>Replay</button>{/if}
		{#if stain.mine || admin}<button onclick={run(() => removeStain(stain.id))}>Remove</button>{/if}
		{#if error}<span class="error" role="alert">{error}</span>{/if}
	</p>
</article>

<style>
	p {
		margin: 0;
	}
	.handle {
		text-transform: uppercase;
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		align-items: center;
		margin-top: 2px;
	}
	.face {
		display: inline-flex;
		align-items: center;
		gap: 2px;
		opacity: 0.6;
	}
	.face.lit {
		opacity: 1;
		border: 2px solid var(--alert); /* the box's cursor is the outline */
	}
	.face img {
		width: 1.2em;
		height: 1.2em;
	}
	.error {
		color: var(--alert);
	}
</style>
```

- [ ] **Step 3: Mount them (plan 4's rows for plan 5)**

```diff
--- a/frontend/src/routes/play/+page.svelte
+++ b/frontend/src/routes/play/+page.svelte
@@ -13,6 +13,9 @@
 	import { onTile } from '#lib/ground.ts';
 	import { HoldA } from '#lib/hold.ts';
 	import NoteGlows from '#lib/NoteGlows.svelte';
+	import Prints from '#lib/Prints.svelte';
+	import StainMarks from '#lib/StainMarks.svelte';
+	import StainEntry from '#lib/StainEntry.svelte';
 	import GroundBox from '#lib/GroundBox.svelte';
 	import NoteEntry from '#lib/NoteEntry.svelte';
 	import Composer from '#lib/Composer.svelte';
@@ -54,7 +57,8 @@
 	let admin = $state(false);
 	const you = $derived(live.here?.you);
 	const notesHere = $derived(you ? onTile(live.ground.notes, you).toSorted((a, b) => +(a.scope === 'team') - +(b.scope === 'team')) : []);
-	const boxOpen = $derived(!!you?.ow && !!you.free && !composing && notesHere.length > 0);
+	const stainsHere = $derived(you ? onTile(live.ground.stains, you) : []);
+	const boxOpen = $derived(!!you?.ow && !!you.free && !composing && notesHere.length + stainsHere.length > 0);
 	$effect(() => {
 		if (!boxOpen) boxFocus = false; // walking off the tile closes it
 	});
@@ -202,16 +206,19 @@
 		<div class="gba">
 			<span class="deco deco-dpad" aria-hidden="true"></span>
 			<div class="bezel">
-				<!-- Stacking inside .screen bottom up: canvas, turf tint, the ground (stains, then note glows), ghosts, the box,
+				<!-- Stacking inside .screen bottom up: canvas, turf tint, the ground (prints, stains, note glows), ghosts, the box,
 				     the composer, fast badge, overlay, toasts, today. Keep it. -->
 				<div class="screen">
 					<canvas bind:this={canvas} width={W} height={H}></canvas>
 					<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
+					<Prints />
+					<StainMarks />
 					<NoteGlows />
 					<Ghosts />
 					{#if boxOpen}
 						<GroundBox bind:this={box} bind:focused={boxFocus}>
 							{#each notesHere as n (n.id)}<NoteEntry note={n} {admin} />{/each}
+							{#each stainsHere as s (s.id)}<StainEntry stain={s} {admin} />{/each}
 						</GroundBox>
 					{/if}
 					{#if composing}<Composer bind:this={composer} onclose={() => (composing = false)} onleft={noteLeft} />{/if}
```

- [ ] **Step 4: Check**

Run: `cd frontend && npm run check && npm test && npm run build`
Expected: 0 errors, 0 warnings; tests pass; `✔ done`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/Prints.svelte frontend/src/lib/StainMarks.svelte frontend/src/lib/StainEntry.svelte frontend/src/routes/play/+page.svelte
git commit -m "frontend: footprints and bloodstains on /play, a stain in the box"
```

---

### Task 9: frontend, the enemy's footprints on /turf and Go dark

**Files:**
- Create: `frontend/src/lib/GoDark.svelte`
- Modify: `frontend/src/routes/turf/+page.svelte`

**Interfaces:**
- Consumes: Task 4 (`footprints`, `goDark`, `centreOf`, `turfOpacity`, `Hello.me.dark_until`); plan 4's `ago`; `live.hello.me.side`.
- Produces: `GoDark.svelte` (no props): the button and when you are dark until; Task 17 moves it to plan 2's Settings.

- [ ] **Step 1: Write Go dark**

`frontend/src/lib/GoDark.svelte`:

```svelte
<script lang="ts">
	// Going dark (social spec, "Footprints and going dark"): an hour with no footprints, in the game or
	// on the turf map, once a day. Ghosts, chat and points are unaffected. Settings takes it when it exists.
	import { goDark } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';

	let until = $state<string | null>(null);
	let error = $state('');
	let now = $state(Date.now());
	$effect(() => {
		const t = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(t);
	});
	const end = $derived(until ?? live.hello?.me.dark_until ?? null);
	const dark = $derived(end !== null && Date.parse(end) > now);
	const clock = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

	async function go() {
		error = '';
		try {
			until = (await goDark()).until;
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<section class="dark">
	<h2>Go dark</h2>
	<p class="muted">An hour with no footprints, in the game or on this map. Once a day.</p>
	{#if dark && end}
		<p>You are dark until {clock(end)}.</p>
	{:else}
		<button class="pill" onclick={go}>Go dark for an hour</button>
	{/if}
	{#if error}<p class="down" role="alert">{error}</p>{/if}
</section>

<style>
	.dark {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.5rem;
	}
	.dark p,
	.dark h2 {
		margin: 0;
	}
</style>
```

- [ ] **Step 2: Footprints on the map, in the zone list, and Go dark in the column**

```diff
--- a/frontend/src/routes/turf/+page.svelte
+++ b/frontend/src/routes/turf/+page.svelte
@@ -3,12 +3,22 @@
 	import { grid, townCells, W, H } from '#lib/hoenn.ts';
 	import { fightingOver, countdown, lead, claimed, weatherMark } from '#lib/turf.ts';
 	import { sideName } from '#lib/names.ts';
+	import { centreOf, turfOpacity } from '#lib/marks.ts';
+	import { ago } from '#lib/ground.ts';
+	import { live } from '#lib/live.svelte.ts';
+	import GoDark from '#lib/GoDark.svelte';
+
+	const FOOTPRINTS_WINDOW = 6 * 3_600_000; // PPPP_FOOTPRINTS_WINDOW's default: the brain sends only these
 
 	let turf = $state<brain.Turf | null>(null);
+	let seen = $state<Record<string, string>>({}); // the other side's footprints: zone → last seen
 	let error = $state('');
 	let now = $state(Date.now());
 	$effect(() => {
-		const load = () => brain.turf().then((t) => ((turf = t), (error = '')), (e) => (error = e.message));
+		const load = () => {
+			brain.turf().then((t) => ((turf = t), (error = '')), (e) => (error = e.message));
+			brain.footprints().then((f) => (seen = f), () => {});
+		};
 		load();
 		const refresh = setInterval(load, 60_000);
 		const tick = setInterval(() => (now = Date.now()), 1000);
@@ -26,6 +36,14 @@
 		return `cell ${z?.holder ?? 'nobody'}${home}`;
 	};
 	const share = $derived(turf ? claimed(turf.held) : null);
+	// Footprints are the enemy's: drawn in their colour.
+	const enemy = $derived(live.hello?.me.side === 'magma' ? 'aqua' : live.hello?.me.side === 'aqua' ? 'magma' : null);
+	const prints = $derived(
+		Object.entries(seen).flatMap(([zone, at]) => {
+			const c = centreOf(zone);
+			return c ? [{ zone, at, c, o: turfOpacity(now - Date.parse(at), FOOTPRINTS_WINDOW) }] : [];
+		})
+	);
 	const contested = $derived(turf?.zones.filter((z) => z.contested).length ?? 0);
 	const untouched = $derived(turf?.zones.filter((z) => z.magma + z.aqua === 0).length ?? 0);
 	const week = $derived(turf ? turf.weeks.magma + turf.weeks.aqua + turf.weeks.draw + 1 : 0);
@@ -75,6 +93,11 @@
 						{/each}
 					{/each}
 				</div>
+				{#if enemy}
+					{#each prints as p (p.zone)}
+						<span class="foot {enemy}" style:left="{((p.c.x + 0.5) / W) * 100}%" style:top="{((p.c.y + 0.5) / H) * 100}%" style:opacity={p.o} title="seen {ago(p.at, now)}"><i></i><i></i></span>
+					{/each}
+				{/if}
 				{#each townCells as t (t.id)}
 					{@const l = townLabel(t.id)}
 					<span class="town" style:left="{(t.x / W) * 100}%" style:top="{(t.y / H) * 100}%"><i></i><span class={l.tone}>{l.name}</span></span>
@@ -115,6 +138,8 @@
 					<p class="muted">The map is recounted every night. Sunday's count wins the week.</p>
 				</section>
 
+				<GoDark />
+
 				<details>
 					<summary>All zones</summary>
 					<ul class="all">
@@ -125,6 +150,7 @@
 								{:else if z.holder}<span class={z.holder}>{sideName[z.holder]}</span>
 								{:else}<span class="muted">nobody</span>{/if}
 								{#if z.weather}<span class="muted">{z.weather === 'sun' ? 'drought' : 'rain'}</span>{/if}
+								{#if enemy && seen[z.id]}<span class="muted">{sideName[enemy]} seen {ago(seen[z.id], now)}</span>{/if}
 							</li>
 						{/each}
 					</ul>
@@ -236,6 +262,35 @@
 	.legend .wx {
 		font-style: normal;
 	}
+	/* The enemy's footprints: two small prints at the zone, fading over the window. */
+	.foot {
+		position: absolute;
+		width: 12px;
+		height: 12px;
+		translate: -50% -50%;
+		pointer-events: none;
+	}
+	.foot i {
+		position: absolute;
+		width: 4px;
+		height: 7px;
+		border-radius: 2px 2px 1px 1px;
+		background: var(--c);
+	}
+	.foot i:first-child {
+		left: 1px;
+		top: 0;
+	}
+	.foot i:last-child {
+		right: 1px;
+		bottom: 0;
+	}
+	.foot.magma {
+		--c: var(--magma);
+	}
+	.foot.aqua {
+		--c: var(--aqua);
+	}
 	.town {
 		position: absolute;
 		display: flex;
```

- [ ] **Step 3: Check**

Run: `cd frontend && npm run check && npm test`
Expected: 0 errors; tests pass.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/lib/GoDark.svelte frontend/src/routes/turf/+page.svelte
git commit -m "frontend: the enemy's footprints on the turf map, Go dark"
```

---

### Task 10: worker, ask for the replay on a blackout

**Files:**
- Create: `backend/internal/worker/replay.go`
- Modify: `backend/internal/worker/worker.go`, `backend/internal/worker/link.go`
- Test: `backend/internal/worker/replay_test.go`

**Interfaces:**
- Consumes: `wire.Replay` (Task 6); `console.send`, `console.mu`, `console.viewers`, `console.stop`.
- Produces:
  - `worker.Fleet.OnReplay func(pib int64, gif []byte)` (set by `Link`: a `Replay` link message wrapped with the Pib)
  - `console.replays chan []byte`, `console.rmu`; `func (c *console) replay()`; `func blackedOut(ev []gen3.Event) bool`

- [ ] **Step 1: Write the failing test**

`backend/internal/worker/replay_test.go`:

```go
package worker

import (
	"bytes"
	"net"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// replay asks a watched console on a pipe for its GIF and hands it on with the Pib.
func TestReplay(t *testing.T) {
	ours, theirs := net.Pipe()
	defer ours.Close()
	var got [][]byte
	f := &Fleet{OnReplay: func(pib int64, gif []byte) {
		if pib != 3 {
			t.Errorf("pib %d", pib)
		}
		got = append(got, gif)
	}}
	con := &console{f: f, cart: Cart{PibID: 3, RunID: 7}, conn: ours, replays: make(chan []byte, 1),
		viewers: map[*Viewer]bool{}, stop: make(chan struct{})}
	asks := 0
	go func() {
		for {
			k, _, err := wire.Read(theirs)
			if err != nil {
				return
			}
			if k == wire.Replay {
				asks++
				if asks == 1 {
					con.replays <- []byte("GIF89a")
				} else {
					con.replays <- nil // the console had none to give
				}
			}
		}
	}()
	con.replay() // nobody watches: not asked
	con.viewers[&Viewer{}] = true
	con.replay()
	con.replay()
	if asks != 2 || len(got) != 1 || !bytes.Equal(got[0], []byte("GIF89a")) {
		t.Fatalf("asked %d times, got %q", asks, got)
	}
	if !blackedOut([]gen3.Event{{Kind: "map"}, {Kind: "blackout"}}) || blackedOut([]gen3.Event{{Kind: "faint"}}) {
		t.Fatal("blackedOut")
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run TestReplay ./internal/worker/`
Expected: FAIL to build: `unknown field OnReplay in struct literal`.

- [ ] **Step 3: Implement**

`backend/internal/worker/replay.go`:

```go
package worker

import (
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// replayWait is how long a console has to build a GIF (a few hundred ms on a Pi).
const replayWait = 10 * time.Second

// blackedOut is whether a report's events hold a blackout.
func blackedOut(ev []gen3.Event) bool {
	for _, e := range ev {
		if e.Kind == "blackout" {
			return true
		}
	}
	return false
}

// replay asks the console for its last 5 s as a GIF and hands it to Fleet.OnReplay. Only while
// watched (spec: no viewer, no GIF); nothing on a timeout or an empty answer. One at a time.
func (c *console) replay() {
	c.mu.Lock()
	watched := len(c.viewers) > 0
	c.mu.Unlock()
	if c.f.OnReplay == nil || !watched {
		return
	}
	c.rmu.Lock()
	defer c.rmu.Unlock()
	select { // a late answer to an earlier ask is stale
	case <-c.replays:
	default:
	}
	c.send(wire.Replay, nil)
	select {
	case b := <-c.replays:
		if len(b) > 0 {
			c.f.OnReplay(c.cart.PibID, b)
		}
	case <-time.After(replayWait):
	case <-c.stop:
	}
}
```

```diff
--- a/backend/internal/worker/worker.go
+++ b/backend/internal/worker/worker.go
@@ -57,6 +57,8 @@
 	// OnWhere, if set, gets where a watched console's player stands: on every change, and every
 	// whereBeat otherwise (see watchWhere). It must not block for long.
 	OnWhere func(pib, run int64, w gen3.Where)
+	// OnReplay, if set, gets a watched console's last 5 s as a GIF after a blackout (see replay).
+	OnReplay func(pib int64, gif []byte)
 
 	dataDir, self string
 	mu            sync.Mutex
@@ -109,7 +111,7 @@
 		c = nil
 	}
 	if c == nil {
-		c = &console{f: f, cart: cart, alone: time.Now(), viewers: map[*Viewer]bool{}, states: make(chan []byte, 1), peeked: make(chan []byte, 1), stop: make(chan struct{})}
+		c = &console{f: f, cart: cart, alone: time.Now(), viewers: map[*Viewer]bool{}, states: make(chan []byte, 1), peeked: make(chan []byte, 1), replays: make(chan []byte, 1), stop: make(chan struct{})}
 		f.consoles[cart.PibID] = c
 		f.wg.Add(1)
 		go c.supervise()
@@ -212,6 +214,9 @@
 	pmu    sync.Mutex // one Peek at a time; taken before c.mu, never under it
 	peeked chan []byte
 	smu    sync.Mutex // held while a state is written: none is written once halted
+
+	rmu     sync.Mutex // one Replay at a time
+	replays chan []byte
 }
 
 func (c *console) active() bool {
@@ -434,6 +439,11 @@
 			case c.peeked <- p:
 			default:
 			}
+		case wire.Replay:
+			select {
+			case c.replays <- p:
+			default:
+			}
 		}
 	}
 }
@@ -555,6 +565,9 @@
 		if have {
 			ev = gen3.Diff(last, s)
 		}
+		if blackedOut(ev) {
+			go c.replay() // the ring holds the battle's last seconds: ask before it rolls on
+		}
 		last, have = s, true
 		mine = c.turfWeather(s, c.f.looksNow(), mine)
 		if len(ev) > 0 || time.Since(reported) >= progressEvery {
```

```diff
--- a/backend/internal/worker/link.go
+++ b/backend/internal/worker/link.go
@@ -66,7 +66,7 @@
 }
 
 // Link connects to the brain's worker socket at url and serves it until ctx ends; it sets
-// OnProgress and OnWhere, so call it before the first Watch. When the link goes, every console is parked (a
+// OnProgress, OnWhere and OnReplay, so call it before the first Watch. When the link goes, every console is parked (a
 // state each) before it connects again: the brain places those Pibs anew, so none runs twice.
 func (f *Fleet) Link(ctx context.Context, url, secret string) {
 	var cur atomic.Pointer[websocket.Conn]
@@ -89,6 +89,15 @@
 		wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
 		defer cancel()
 		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Where, pib, p))
+	}
+	f.OnReplay = func(pib int64, gif []byte) {
+		ws := cur.Load()
+		if ws == nil {
+			return // between links: that replay is lost, the stain shows without one
+		}
+		wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
+		defer cancel()
+		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Replay, pib, gif))
 	}
 	for {
 		err := f.serve(ctx, url, secret, &cur)
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && go test -count=1 -race -run 'TestReplay|TestReportWhere|TestWatchWhere|TestPeek' ./internal/worker/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/worker
git commit -m "worker: ask the console for a replay on a blackout"
```

---

### Task 11: fleet, `OnReplay`

**Files:**
- Modify: `backend/internal/fleet/brain.go`
- Test: `backend/internal/fleet/http_test.go`

**Interfaces:**
- Consumes: `wire.Replay` (Task 6).
- Produces: `fleet.Fleet.OnReplay func(pib int64, gif []byte)`: a Replay from the worker the Pib's console is placed on; runs on the link's read loop, must not block.

- [ ] **Step 1: Write the failing test**

```diff
--- a/backend/internal/fleet/http_test.go
+++ b/backend/internal/fleet/http_test.go
@@ -464,3 +464,34 @@
 		t.Fatal("no Where")
 	}
 }
+
+// A Replay reaches OnReplay only for a console placed on that link, GIFs over the old 1 MB limit too.
+func TestReplay(t *testing.T) {
+	f, url, cart := setup(t)
+	got := make(chan []byte, 2)
+	f.OnReplay = func(pib int64, gif []byte) {
+		if pib == cart.PibID {
+			got <- gif
+		}
+	}
+	w := linkWorker(t, f, url, 1)
+	w.SetReadLimit(1 << 20)
+	p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer p.CloseNow()
+	expect(t, w, wire.Watch)
+	send(t, w, wire.Replay, 99, []byte("GIF89a")) // no console placed for this Pib
+	big := make([]byte, 3<<20)
+	copy(big, "GIF89a")
+	send(t, w, wire.Replay, cart.PibID, big)
+	select {
+	case g := <-got:
+		if len(g) != len(big) {
+			t.Fatalf("got %d bytes", len(g))
+		}
+	case <-time.After(5 * time.Second):
+		t.Fatal("no Replay")
+	}
+}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run TestReplay ./internal/fleet/`
Expected: FAIL to build: `f.OnReplay undefined`.

- [ ] **Step 3: Implement**

```diff
--- a/backend/internal/fleet/brain.go
+++ b/backend/internal/fleet/brain.go
@@ -32,6 +32,9 @@
 	// OnWhere, if set, gets where a watched Pib's player stands (worker.Fleet.OnWhere), for the
 	// console's current run only. It runs on the link's read loop: it must not block.
 	OnWhere func(pib int64, w gen3.Where)
+	// OnReplay, if set, gets a Pib's replay GIF after a blackout (worker.Fleet.OnReplay), from the
+	// worker their console is placed on. It runs on the link's read loop: it must not block.
+	OnReplay func(pib int64, gif []byte)
 
 	mu       sync.Mutex
 	links    map[*link]bool
@@ -228,7 +231,7 @@
 		}
 	}()
 
-	ws.SetReadLimit(1 << 20)
+	ws.SetReadLimit(8 << 20) // a Replay's GIF: the console sends none over 4 MB (emu.maxReplay)
 	for {
 		_, b, err := ws.Read(ctx)
 		if err != nil {
@@ -278,6 +281,14 @@
 			if ours && f.OnWhere != nil {
 				f.OnWhere(pib, m.Where)
 			}
+		case wire.Replay:
+			f.mu.Lock()
+			c := f.consoles[pib]
+			ours := c != nil && c.l == l
+			f.mu.Unlock()
+			if ours && f.OnReplay != nil {
+				f.OnReplay(pib, p)
+			}
 		}
 	}
 }
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && go test -count=1 -race ./internal/fleet/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/fleet
git commit -m "fleet: hand replays to OnReplay; read GIF-sized link messages"
```

---

### Task 12: ground, prints in the game and the map-entry hook

**Files:**
- Create: `backend/internal/ground/steps.go`
- Modify: `backend/internal/ground/ground.go`, `backend/internal/ground/marks.go`
- Test: `backend/internal/ground/steps_test.go`

**Interfaces:**
- Consumes: Task 5 (`Marks`, `Step`, `StepsHere`, `Dark`, `pending`, `g.marks`), Task 7 (`stainsOn`, `mapStains.msg`, `sweepGIFs`, `blackout`), plan 1's `spot.prev`, plan 4's `OnEnter`, `On`, `send`.
- Produces:
  - `func (s *Marks) Loop(ctx context.Context)`: flushes prints every second, sweeps GIFs every hour
  - `func (s *Marks) Enter(pib int64, key string)`: ground's `OnEnter` hook (registered by `NewMarks`): the map's `StepsHere` (minus pib's own) and `StainsHere`
  - `func (s *Marks) Steps(ctx, key string, pib int64) ([]Step, error)`: the map's prints in the window, oldest first, not pib's
  - `func trail(a, b gen3.Where) []Step`; `s.stepped` (called by `move` under ground's lock), `s.flushSteps(ctx)`

- [ ] **Step 1: Write the failing test**

`backend/internal/ground/steps_test.go`:

```go
package ground

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestTrail(t *testing.T) {
	at := func(x, y int16) gen3.Where { return gen3.Where{X: x, Y: y} }
	tiles := func(steps []Step) (out [][3]any) {
		for _, s := range steps {
			out = append(out, [3]any{s.X, s.Y, s.Dir})
		}
		return
	}
	for _, c := range []struct {
		a, b gen3.Where
		want [][3]any
	}{
		{at(5, 5), at(5, 5), nil},
		{at(5, 5), at(6, 5), [][3]any{{int16(6), int16(5), "right"}}},
		{at(5, 5), at(5, 2), [][3]any{{int16(5), int16(4), "up"}, {int16(5), int16(3), "up"}, {int16(5), int16(2), "up"}}}, // a bike between reads
		{at(5, 5), at(3, 5), [][3]any{{int16(4), int16(5), "left"}, {int16(3), int16(5), "left"}}},
		{at(5, 5), at(7, 6), [][3]any{{int16(7), int16(6), "right"}}},  // a turn between reads: the gap stays
		{at(5, 5), at(5, 15), [][3]any{{int16(5), int16(15), "down"}}}, // a warp: where it landed
	} {
		if got := tiles(trail(c.a, c.b)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v → %v: %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestSteps(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	now := time.Now()
	walk := func(pib int64, x, y int16, gait gen3.Gait) {
		w := route101
		w.X, w.Y, w.Gait = x, y, gait
		s.g.move(pib, w, now)
	}
	walk(1, 6, 7, gen3.GaitWalk) // ANA from (5, 7)
	walk(1, 8, 7, gen3.GaitRun)  // two tiles in one read: both printed
	walk(1, 8, 8, gen3.GaitSurf) // surfing: no print
	walk(2, 6, 8, gen3.GaitBike) // JO from (5, 7): a turn, only (6, 8)
	s.flushSteps(ctx)

	got := lastOf[StepsHere](t, b, 2) // the map's prints, but JO's own
	if got.T != "ground" || got.Map != "MAP_ROUTE101" || len(got.Steps) != 3 {
		t.Fatalf("JO gets %+v", got)
	}
	if st := got.Steps[1]; st.X != 7 || st.Side != "magma" || st.Dir != "right" || st.Gait != gen3.GaitRun {
		t.Fatalf("JO sees %+v", st)
	}
	if mine := lastOf[StepsHere](t, b, 1); len(mine.Steps) != 1 || mine.Steps[0].Side != "aqua" || mine.Steps[0].Gait != gen3.GaitBike {
		t.Fatalf("ANA gets %+v", mine) // never her own
	}

	// Back over a tile: one print per Pib and tile, the newest. The map keeps its newest 5.
	walk(1, 7, 7, gen3.GaitWalk)
	s.flushSteps(ctx)
	all, err := s.Steps(ctx, "MAP_ROUTE101", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 || all[3].X != 7 || all[3].Dir != "left" || all[3].Gait != gen3.GaitWalk {
		t.Fatalf("prints %+v", all)
	}
	for x := int16(9); x < 12; x++ {
		walk(1, x, 7, gen3.GaitMach)
		s.flushSteps(ctx)
	}
	if all, _ := s.Steps(ctx, "MAP_ROUTE101", 0); len(all) != testLimits.StepsPerMap {
		t.Fatalf("%d prints kept, want %d", len(all), testLimits.StepsPerMap)
	}

	// An hour on they are gone; a dark Pib leaves none.
	s.now = func() time.Time { return now.Add(testLimits.StepsFor + time.Second) }
	if all, _ := s.Steps(ctx, "MAP_ROUTE101", 0); len(all) != 0 {
		t.Fatalf("old prints read: %+v", all)
	}
	s.now = time.Now
	if _, err := s.GoDark(ctx, 2); err != nil {
		t.Fatal(err)
	}
	walk(2, 6, 9, gen3.GaitWalk)
	s.flushSteps(ctx)
	if all, _ := s.Steps(ctx, "MAP_ROUTE101", 1); len(all) != 0 {
		t.Fatalf("a dark Pib printed %+v", all)
	}
}

// Stepping onto a map sends its prints and stains (the OnEnter hook), never your own prints.
func TestEnter(t *testing.T) {
	s, b := marked(t)
	ctx := context.Background()
	if err := s.Stain(ctx, 2, gen3.Emerald, blackout(3, 3)); err != nil {
		t.Fatal(err)
	}
	s.pending["MAP_ROUTE101"] = []Step{{X: 4, Y: 4, Side: "aqua", Dir: "up", Gait: gen3.GaitWalk, Pib: 2, At: time.Now().UnixMilli()}}
	s.flushSteps(ctx)
	s.g.Playing(3, Who{"LU", "aqua", gen3.Sapphire})
	s.g.move(3, route101, time.Now())
	deadline := time.Now().Add(5 * time.Second)
	for {
		b.mu.Lock()
		n := len(b.got[3])
		b.mu.Unlock()
		if n >= 3 { // here, then the hook's prints and stains
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("LU got %v", b.got[3])
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st := lastOf[StepsHere](t, b, 3); st.T != "ground" || len(st.Steps) != 1 || st.Steps[0].X != 4 {
		t.Fatalf("LU's prints %+v", st)
	}
	if g := lastOf[StainsHere](t, b, 3); len(g.Stains) != 1 || g.Stains[0].Handle != "JO" {
		t.Fatalf("LU's stains %+v", g)
	}
	s.Enter(2, "MAP_ROUTE101")
	if st := lastOf[StepsHere](t, b, 2); len(st.Steps) != 0 {
		t.Fatalf("JO is sent his own prints: %+v", st)
	}
	if g := lastOf[StainsHere](t, b, 2); !g.Stains[0].Mine {
		t.Fatalf("JO's stains %+v", g)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run 'TestTrail|TestSteps|TestEnter' ./internal/ground/`
Expected: FAIL to build: `undefined: trail`.

- [ ] **Step 3: Implement**

`backend/internal/ground/steps.go`:

```go
package ground

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// fillUpTo is the longest straight move between two reads whose tiles between get prints: a Mach
// Bike covers about 4 tiles in 250 ms. Further is a warp: only the tile landed on gets one.
const fillUpTo = 8

// member is a print's sorted-set member in steps:<map>: x,y,side,dir,gait,pib.
func (st Step) member() string {
	return fmt.Sprintf("%d,%d,%s,%s,%s,%d", st.X, st.Y, st.Side, st.Dir, st.Gait, st.Pib)
}

// spotOf is the "x,y,…,pib" member's tile and Pib: one print per Pib and tile.
func spotOf(member string) string {
	f := strings.Split(member, ",")
	if len(f) != 6 {
		return member
	}
	return f[0] + "," + f[1] + "," + f[5]
}

func stepOf(member string, at float64) (Step, bool) {
	f := strings.Split(member, ",")
	if len(f) != 6 {
		return Step{}, false
	}
	x, err1 := strconv.ParseInt(f[0], 10, 16)
	y, err2 := strconv.ParseInt(f[1], 10, 16)
	pib, err3 := strconv.ParseInt(f[5], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return Step{}, false
	}
	return Step{X: int16(x), Y: int16(y), Side: f[2], Dir: f[3], Gait: gen3.Gait(f[4]), Pib: pib, At: int64(at)}, true
}

// trail is the tiles a move from a to b printed, each with the way it went. A straight move up to
// fillUpTo tiles prints every tile after a; a turn between reads or a longer move prints b alone.
//
// ponytail: straight-line fill; a turn between two reads leaves a gap.
func trail(a, b gen3.Where) []Step {
	dx, dy := int(b.X)-int(a.X), int(b.Y)-int(a.Y)
	dir := func(dx, dy int) string {
		switch {
		case abs(dx) >= abs(dy) && dx > 0:
			return "right"
		case abs(dx) >= abs(dy):
			return "left"
		case dy > 0:
			return "down"
		}
		return "up"
	}
	if dx == 0 && dy == 0 {
		return nil
	}
	d := dir(dx, dy)
	n := abs(dx) + abs(dy)
	if (dx != 0 && dy != 0) || n > fillUpTo {
		return []Step{{X: b.X, Y: b.Y, Dir: d}}
	}
	sx, sy := sign(dx), sign(dy)
	out := make([]Step, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, Step{X: a.X + int16(i*sx), Y: a.Y + int16(i*sy), Dir: d})
	}
	return out
}

func abs(v int) int { return max(v, -v) }
func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// stepped queues the prints of pib's move from a to b on map key, for the next flush (ground's Move,
// under its lock: it only appends). Surfing and diving leave none.
func (s *Marks) stepped(pib int64, side, key string, a, b gen3.Where) {
	if key == "" || !b.OW || b.Gait == gen3.GaitSurf || b.Gait == gen3.GaitDive {
		return
	}
	at := s.now().UnixMilli()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range trail(a, b) {
		st.Side, st.Gait, st.Pib, st.At = side, b.Gait, pib, at
		s.pending[key] = append(s.pending[key], st)
	}
}

// flushSteps writes the prints queued since the last flush, but not a dark Pib's, and sends each map
// with new ones its prints again to every Pib there (the whole list: the live "ground" message's
// parts replace).
//
// ponytail: per map with new prints each second, two reads, one write and the whole list (≤ 300) to
// each Pib there; send only the new prints if a crowded map costs.
func (s *Marks) flushSteps(ctx context.Context) {
	s.mu.Lock()
	pending := s.pending
	s.pending = map[string][]Step{}
	s.mu.Unlock()
	if len(pending) == 0 {
		return
	}
	dark := map[int64]bool{}
	for _, steps := range pending {
		for _, st := range steps {
			dark[st.Pib] = false
		}
	}
	for pib := range dark {
		d, err := s.Dark(ctx, pib)
		if err != nil {
			slog.Warn("dark not read: prints dropped", "pib", pib, "err", err)
			d = true
		}
		dark[pib] = d
	}
	for key, steps := range pending {
		var keep []Step
		for _, st := range steps {
			if !dark[st.Pib] {
				keep = append(keep, st)
			}
		}
		if len(keep) == 0 {
			continue
		}
		if err := s.writeSteps(ctx, key, keep); err != nil {
			slog.Warn("prints not written", "map", key, "err", err)
			continue
		}
		all, err := s.Steps(ctx, key, 0)
		if err != nil {
			slog.Warn("prints not pushed", "map", key, "err", err)
			continue
		}
		for pib := range s.g.On(key) {
			theirs := []Step{}
			for _, st := range all {
				if st.Pib != pib {
					theirs = append(theirs, st)
				}
			}
			s.g.send(pib, StepsHere{T: "ground", Map: key, Steps: theirs})
		}
	}
}

// writeSteps adds prints to steps:<map>: a later print of a Pib on a tile replaces theirs, then the map
// keeps the window and its newest StepsPerMap.
func (s *Marks) writeSteps(ctx context.Context, key string, steps []Step) error {
	k := "steps:" + key
	old, err := s.rdb.ZRange(ctx, k, 0, -1).Result()
	if err != nil {
		return err
	}
	last := map[string]Step{} // back and forth within a second: the last print of each tile
	for _, st := range steps {
		last[spotOf(st.member())] = st
	}
	_, err = s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		for _, m := range old {
			if _, ok := last[spotOf(m)]; ok {
				p.ZRem(ctx, k, m)
			}
		}
		for _, st := range last {
			p.ZAdd(ctx, k, redis.Z{Score: float64(st.At), Member: st.member()})
		}
		p.ZRemRangeByScore(ctx, k, "-inf", "("+strconv.FormatInt(s.now().Add(-s.lim.StepsFor).UnixMilli(), 10))
		p.ZRemRangeByRank(ctx, k, 0, int64(-s.lim.StepsPerMap-1))
		p.PExpire(ctx, k, s.lim.StepsFor)
		return nil
	})
	return err
}

// Steps is every print on map key in the window, oldest first, but pib's own.
func (s *Marks) Steps(ctx context.Context, key string, pib int64) ([]Step, error) {
	zs, err := s.rdb.ZRangeByScoreWithScores(ctx, "steps:"+key, &redis.ZRangeBy{
		Min: strconv.FormatInt(s.now().Add(-s.lim.StepsFor).UnixMilli(), 10), Max: "+inf"}).Result()
	out := []Step{}
	for _, z := range zs {
		if st, ok := stepOf(z.Member.(string), z.Score); ok && st.Pib != pib {
			out = append(out, st)
		}
	}
	return out, err
}
```

The loop and the map-entry hook, in `marks.go` (`NewMarks` registers `Enter`):

```diff
--- a/backend/internal/ground/marks.go
+++ b/backend/internal/ground/marks.go
@@ -2,6 +2,7 @@
 
 import (
 	"context"
+	"log/slog"
 	"os"
 	"path/filepath"
 	"sync"
@@ -44,8 +45,9 @@
 	gifs map[int64]waitingGIF // a replay that came before its stain
 }
 
-// NewMarks keeps marks in rdb and the replay GIFs in dataDir/replays, and sets itself on g. Call it
-// while wiring, before g's first Move.
+// NewMarks keeps marks in rdb and the replay GIFs in dataDir/replays, and sets itself on g: g's Move
+// queues the prints of each step, and a Pib shown a map gets its prints and stains (OnEnter). Call
+// it while wiring, before g's first Move.
 func NewMarks(g *Service, rdb *redis.Client, dataDir string, l Limits) (*Marks, error) {
 	dir := filepath.Join(dataDir, "replays")
 	if err := os.MkdirAll(dir, 0o755); err != nil {
@@ -54,6 +56,7 @@
 	m := &Marks{g: g, rdb: rdb, replays: dir, lim: l, now: time.Now,
 		pending: map[string][]Step{}, gifs: map[int64]waitingGIF{}}
 	g.marks = m
+	g.OnEnter(m.Enter)
 	return m, nil
 }
 
@@ -81,3 +84,45 @@
 	gif []byte
 	at  time.Time
 }
+
+const (
+	flushEvery    = time.Second // new prints are written and pushed this often
+	gifSweepEvery = time.Hour   // replay GIFs older than the stain retention are deleted this often
+)
+
+// Loop writes and pushes new prints every second and deletes old replay GIFs every hour, until ctx
+// ends.
+func (s *Marks) Loop(ctx context.Context) {
+	flush := time.NewTicker(flushEvery)
+	defer flush.Stop()
+	sweep := time.NewTicker(gifSweepEvery)
+	defer sweep.Stop()
+	for {
+		select {
+		case <-ctx.Done():
+			return
+		case <-flush.C:
+			s.flushSteps(ctx)
+		case <-sweep.C:
+			s.sweepGIFs()
+		}
+	}
+}
+
+// Enter sends pib the prints and stains on key (ground's OnEnter hook).
+func (s *Marks) Enter(pib int64, key string) {
+	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
+	defer cancel()
+	steps, err := s.Steps(ctx, key, pib)
+	if err != nil {
+		slog.Warn("prints not sent", "map", key, "err", err)
+	} else {
+		s.g.send(pib, StepsHere{T: "ground", Map: key, Steps: steps})
+	}
+	stains, err := s.stainsOn(ctx, key)
+	if err != nil {
+		slog.Warn("stains not sent", "map", key, "err", err)
+		return
+	}
+	s.g.send(pib, stains.msg(key, pib))
+}
```

`move` queues a step's prints (a new map's prints and stains come from the hook):

```diff
--- a/backend/internal/ground/ground.go
+++ b/backend/internal/ground/ground.go
@@ -128,6 +128,9 @@
 	old := sp.key
 	if had && (old != key || sp.w.X != w.X || sp.w.Y != w.Y) {
 		sp.prevKey, sp.prev = old, sp.w
+		if old == key && s.marks != nil {
+			s.marks.stepped(pib, who.Side, key, sp.prev, w)
+		}
 	}
 	sp.key, sp.w, sp.seen = key, w, now
 	if had && old != key {
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && go test -count=1 -race ./internal/ground/`
Expected: `ok` (plan 1's and plan 4's tests still pass: without `NewMarks`, `move` queues nothing).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/ground
git commit -m "ground: footprints in the game, pushed once a second; marks on entering a map"
```

---

### Task 13: ground, the HTTP side

**Files:**
- Modify: `backend/internal/ground/http.go`
- Test: `backend/internal/ground/marks_http_test.go`

**Interfaces:**
- Consumes: Tasks 5, 7, 12; plan 4's `Handlers.PibOf`, `Handlers.Admin`.
- Produces: `ground.Handlers` fields `M *Marks`, `SideOf func(ctx context.Context, pib int64) string`; handlers `React`, `Unreact`, `RemoveStain`, `ReplayGIF`, `Footprints`, `GoDark` (path value `id`); `markFail(w, err)` maps `ErrNoStain` 404, `ErrNotYourStain`/`ErrOwnStain` 403, `ErrFace` 400, `TooSoon` 429 `{error, until}`.

- [ ] **Step 1: Write the failing test**

`backend/internal/ground/marks_http_test.go`:

```go
package ground_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestMarksHTTP(t *testing.T) {
	var shown ground.StainsHere
	g := ground.New(func(_ int64, v any) {
		if m, ok := v.(ground.StainsHere); ok {
			shown = m
		}
	}, nil)
	s, err := ground.NewMarks(g, testkit.Redis(t), t.TempDir(), ground.Limits{StainsFor: time.Hour, StainsPerPib: 10,
		FootprintsFor: time.Hour, StepsFor: time.Hour, StepsPerMap: 300, DarkFor: time.Hour, DarkEvery: 24 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	h := ground.Handlers{S: g, M: s,
		PibOf:  func(ctx context.Context) int64 { return ctx.Value(pibKey{}).(int64) },
		Admin:  func(ctx context.Context) bool { return ctx.Value(pibKey{}).(int64) == 9 },
		SideOf: func(_ context.Context, pib int64) string { return map[int64]string{1: "magma", 2: "aqua"}[pib] },
	}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /stains/{id}/reaction", h.React)
	mux.HandleFunc("DELETE /stains/{id}/reaction", h.Unreact)
	mux.HandleFunc("DELETE /stains/{id}", h.RemoveStain)
	mux.HandleFunc("GET /stains/{id}/replay.gif", h.ReplayGIF)
	mux.HandleFunc("GET /footprints", h.Footprints)
	mux.HandleFunc("POST /me/dark", h.GoDark)
	do := func(pib int64, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r = r.WithContext(context.WithValue(r.Context(), pibKey{}, pib))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec
	}
	ctx := context.Background()
	g.Playing(1, ground.Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	if err := s.Stain(ctx, 1, gen3.Ruby, gen3.Event{Kind: "blackout", Data: map[string]any{"group": 0.0, "num": 16.0, "x": 5.0, "y": 7.0}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Replay(ctx, 1, []byte("GIF89a")); err != nil {
		t.Fatal(err)
	}
	s.Enter(1, "MAP_ROUTE101") // what a Pib shown Route 101 gets
	id := shown.Stains[0].ID

	for _, c := range []struct {
		pib          int64
		method, path string
		body         string
		want         int
	}{
		{2, "PUT", "/stains/" + id + "/reaction", `{"face":"nope"}`, 400},
		{1, "PUT", "/stains/" + id + "/reaction", `{"face":"sad"}`, 403},
		{2, "PUT", "/stains/" + id + "/reaction", `{"face":"sad"}`, 204},
		{2, "DELETE", "/stains/" + id + "/reaction", ``, 204},
		{2, "PUT", "/stains/nope/reaction", `{"face":"sad"}`, 404},
		{2, "GET", "/stains/" + id + "/replay.gif", ``, 200},
		{2, "DELETE", "/stains/" + id, ``, 403},
		{9, "DELETE", "/stains/" + id, ``, 204},
		{2, "GET", "/stains/" + id + "/replay.gif", ``, 404},
		{2, "POST", "/me/dark", ``, 200},
		{2, "POST", "/me/dark", ``, 429},
	} {
		if rec := do(c.pib, c.method, c.path, c.body); rec.Code != c.want {
			t.Errorf("%d %s %s: %d %s, want %d", c.pib, c.method, c.path, rec.Code, rec.Body, c.want)
		} else if c.path == "/stains/"+id+"/replay.gif" && c.want == 200 && (rec.Header().Get("Content-Type") != "image/gif" || rec.Body.String() != "GIF89a") {
			t.Errorf("replay: %v %q", rec.Header(), rec.Body)
		}
	}

	if err := s.Seen(ctx, 1, "magma", "route-101"); err != nil {
		t.Fatal(err)
	}
	for pib, want := range map[int64]int{1: 0, 2: 1, 5: 0} { // Magma sees Aqua's; no run, nothing
		var got map[string]time.Time
		rec := do(pib, "GET", "/footprints", "")
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got) != want {
			t.Errorf("Pib %d footprints: %s (%v), want %d", pib, rec.Body, err, want)
		}
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run TestMarksHTTP ./internal/ground/`
Expected: FAIL to build: `unknown field M in struct literal of type ground.Handlers`.

- [ ] **Step 3: Implement**

```diff
--- a/backend/internal/ground/http.go
+++ b/backend/internal/ground/http.go
@@ -6,6 +6,7 @@
 	"log/slog"
 	"net/http"
 	"strconv"
+	"time"
 
 	"github.com/tomassirio/PPPPv3/backend/internal/carts"
 	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
@@ -16,8 +17,11 @@
 type Handlers struct {
 	S     *Service
 	N     *Notes
+	M     *Marks
 	PibOf func(context.Context) int64
 	Admin func(context.Context) bool
+	// SideOf is the side of pib's active run, "" without one (footprints: the other side's).
+	SideOf func(ctx context.Context, pib int64) string
 }
 
 // Sprite serves a ghost's sheet: path values "game" (ruby, sapphire, emerald) and "sheet"
@@ -111,3 +115,91 @@
 		web.Error(w, http.StatusInternalServerError, "something went wrong")
 	}
 }
+
+// markFail turns the marks' errors into answers.
+func markFail(w http.ResponseWriter, err error) {
+	var soon TooSoon
+	switch {
+	case errors.Is(err, ErrNoStain):
+		web.Error(w, http.StatusNotFound, err.Error())
+	case errors.Is(err, ErrNotYourStain), errors.Is(err, ErrOwnStain):
+		web.Error(w, http.StatusForbidden, err.Error())
+	case errors.Is(err, ErrFace):
+		web.Error(w, http.StatusBadRequest, err.Error())
+	case errors.As(err, &soon):
+		web.JSON(w, http.StatusTooManyRequests, map[string]any{"error": err.Error(), "until": soon.Until})
+	default:
+		slog.Error("marks", "err", err)
+		web.Error(w, http.StatusInternalServerError, "something went wrong")
+	}
+}
+
+// React sets the caller's face on stain {id}: {"face": "like"|"love"|"haha"|"wow"|"sad"|"angry"}.
+func (h Handlers) React(w http.ResponseWriter, r *http.Request) {
+	var body struct {
+		Face string `json:"face"`
+	}
+	if err := web.Decode(r, &body); err != nil {
+		web.Error(w, http.StatusBadRequest, "a face, please")
+		return
+	}
+	pib := h.PibOf(r.Context())
+	if err := h.M.React(r.Context(), r.PathValue("id"), pib, body.Face); err != nil {
+		markFail(w, err)
+		return
+	}
+	w.WriteHeader(http.StatusNoContent)
+}
+
+// Unreact takes the caller's face back from stain {id}.
+func (h Handlers) Unreact(w http.ResponseWriter, r *http.Request) {
+	pib := h.PibOf(r.Context())
+	if err := h.M.Unreact(r.Context(), r.PathValue("id"), pib); err != nil {
+		markFail(w, err)
+		return
+	}
+	w.WriteHeader(http.StatusNoContent)
+}
+
+// RemoveStain deletes stain {id}: the owner's, or any by an admin.
+func (h Handlers) RemoveStain(w http.ResponseWriter, r *http.Request) {
+	if err := h.M.Remove(r.Context(), r.PathValue("id"), h.PibOf(r.Context()), h.Admin(r.Context())); err != nil {
+		markFail(w, err)
+		return
+	}
+	w.WriteHeader(http.StatusNoContent)
+}
+
+// ReplayGIF serves stain {id}'s replay; 404 without one.
+func (h Handlers) ReplayGIF(w http.ResponseWriter, r *http.Request) {
+	path, err := h.M.ReplayFile(r.Context(), r.PathValue("id"))
+	if err != nil {
+		markFail(w, err)
+		return
+	}
+	w.Header().Set("Content-Type", "image/gif")
+	w.Header().Set("Cache-Control", "private, max-age=86400") // a stain's replay never changes
+	http.ServeFile(w, r, path)
+}
+
+// Footprints is {zone: lastSeen} of the side the caller is not on; {} without a run.
+func (h Handlers) Footprints(w http.ResponseWriter, r *http.Request) {
+	pib := h.PibOf(r.Context())
+	got, err := h.M.Footprints(r.Context(), h.SideOf(r.Context(), pib))
+	if err != nil {
+		markFail(w, err)
+		return
+	}
+	web.JSON(w, http.StatusOK, got)
+}
+
+// GoDark hides the caller from footprints for an hour: {"until"}; 429 {"error", "until"} too soon.
+func (h Handlers) GoDark(w http.ResponseWriter, r *http.Request) {
+	pib := h.PibOf(r.Context())
+	until, err := h.M.GoDark(r.Context(), pib)
+	if err != nil {
+		markFail(w, err)
+		return
+	}
+	web.JSON(w, http.StatusOK, map[string]time.Time{"until": until})
+}
```

- [ ] **Step 4: Run it to verify it passes**

Run: `cd backend && go test -count=1 -race ./internal/ground/`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/ground/http.go backend/internal/ground/marks_http_test.go
git commit -m "ground: reactions, removal, replays, footprints and going dark over HTTP"
```

---

### Task 14: app, wiring, hello and routes; docs

**Files:**
- Create: `backend/internal/app/marks.go`
- Modify: `backend/internal/app/brain.go`, `backend/internal/app/live.go`, `backend/internal/app/routes.go`, `docs/architecture.md`
- Test: `backend/internal/app/marks_test.go`

**Interfaces:**
- Consumes: everything above; `runs.Service.ByID`, `runs.Service.Current`, `cfg` (Task 3); plan 4's `notesSvc` lines, `pibOf`, `isAdmin`, and `hello`'s `g.Entered` (a new live socket's prints and stains come from it).
- Produces: `marks(s, runOf)` (the recorder's hook), `replays(s)` (`fleet.OnReplay`); `recorder(..., marks)`; `hello(rs, g, m)` with `me.dark_until`; the 6 routes.

- [ ] **Step 1: Write the failing test**

`backend/internal/app/marks_test.go`:

```go
package app

import (
	"context"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestMarks(t *testing.T) {
	var stains []ground.StainView
	g := ground.New(func(_ int64, v any) {
		if m, ok := v.(ground.StainsHere); ok {
			stains = m.Stains
		}
	}, nil)
	s, err := ground.NewMarks(g, testkit.Redis(t), t.TempDir(), ground.Limits{StainsFor: time.Hour, StainsPerPib: 10,
		FootprintsFor: time.Hour, StepsFor: time.Hour, StepsPerMap: 300, DarkFor: time.Hour, DarkEvery: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	hook := marks(s, func(_ context.Context, run int64) (runs.Run, error) {
		asked++
		return runs.Run{ID: run, PibID: 4, Game: carts.Game(gen3.Ruby), Side: runs.Aqua}, nil
	})
	ctx := context.Background()
	snap := gen3.Snapshot{MapGroup: 0, MapNum: 16} // Route 101
	hook(ctx, 7, snap, []gen3.Event{{Kind: "catch"}}, false)
	if asked != 0 {
		t.Fatal("asked for the run with nothing to mark")
	}
	blackout := gen3.Event{Kind: "blackout", Data: map[string]any{"group": 0.0, "num": 16.0, "x": 3.0, "y": 4.0}}
	hook(ctx, 7, snap, []gen3.Event{blackout}, true)
	s.Enter(4, "MAP_ROUTE101")
	if len(stains) != 1 || stains[0].X != 3 || stains[0].Y != 4 || !stains[0].Mine {
		t.Fatalf("stains %+v", stains)
	}
	if seen, err := s.Footprints(ctx, "magma"); err != nil || seen["route-101"].IsZero() {
		t.Fatalf("Magma sees %v %v", seen, err)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `cd backend && go test -count=1 -run TestMarks ./internal/app/`
Expected: FAIL to build: `undefined: marks`.

- [ ] **Step 3: Implement**

`backend/internal/app/marks.go`:

```go
package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// marks is the recorder's hook for ground: a report's blackouts become stains, and an active report
// (a key in the last 5 minutes) marks the Pib's zone for the other side's turf map. runOf is
// runs.ByID; it is asked only when there is something to mark.
func marks(s *ground.Marks, runOf func(context.Context, int64) (runs.Run, error)) func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool) {
	return func(ctx context.Context, run int64, snap gen3.Snapshot, events []gen3.Event, active bool) {
		var blackouts []gen3.Event
		for _, e := range events {
			if e.Kind == "blackout" {
				blackouts = append(blackouts, e)
			}
		}
		if len(blackouts) == 0 && !active {
			return
		}
		r, err := runOf(ctx, run)
		if err != nil {
			slog.Error("marks: run", "run", run, "err", err)
			return
		}
		game := gen3.Game(r.Game)
		for _, e := range blackouts {
			if err := s.Stain(ctx, r.PibID, game, e); err != nil {
				slog.Error("stain not left", "pib", r.PibID, "err", err)
			}
		}
		if active {
			zone, _ := gen3.ZoneOf(game, snap.MapGroup, snap.MapNum)
			if err := s.Seen(ctx, r.PibID, string(r.Side), zone); err != nil {
				slog.Error("footprint not left", "pib", r.PibID, "err", err)
			}
		}
	}
}

// replays hands each blackout's GIF to ground off the link's read loop (fleet.OnReplay must not block).
func replays(s *ground.Marks) func(pib int64, gif []byte) {
	return func(pib int64, gif []byte) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := s.Replay(ctx, pib, gif); err != nil {
				slog.Error("replay not kept", "pib", pib, "err", err)
			}
		}()
	}
}
```

```diff
--- a/backend/internal/app/brain.go
+++ b/backend/internal/app/brain.go
@@ -67,13 +67,21 @@
 	}
 	go turfSvc.Loop(ctx)
 	feedSvc := feed.New(db)
-	consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, consoles.Notify)
 	hub := live.New()
 	groundSvc := ground.New(hub.Send, cartsSvc)
 	notesSvc := ground.NewNotes(db, groundSvc, cartsSvc, cfg.NotesPerPib, cfg.NotesRetention)
 	groundSvc.OnEnter(notesSvc.Enter) // a Pib shown a map gets its notes
+	marksSvc, err := ground.NewMarks(groundSvc, rdb, cfg.DataDir, ground.Limits{StainsFor: cfg.StainsFor, StainsPerPib: cfg.StainsPerPib,
+		FootprintsFor: cfg.FootprintsFor, StepsFor: cfg.StepsFor, StepsPerMap: cfg.StepsPerMap, DarkFor: cfg.DarkFor, DarkEvery: cfg.DarkEvery})
+	if err != nil {
+		return fmt.Errorf("marks: %w", err)
+	}
+	// marksSvc.OnAlert (a reaction to your stain): social plan 3's alerts, wired when it merges.
+	consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, consoles.Notify, marks(marksSvc, runsSvc.ByID))
 	go groundSvc.Loop(ctx)
-	consoles.OnWhere = groundSvc.Move // ghosts: the consoles' positions, pushed on /ws/live
+	go marksSvc.Loop(ctx)
+	consoles.OnWhere = groundSvc.Move     // ghosts and prints: the consoles' positions, pushed on /ws/live
+	consoles.OnReplay = replays(marksSvc) // a blackout's last 5 s, on its stain
 	secret, local := cfg.WorkerSecret, make(chan error, 1)
 	if secret == "" { // local dev: one worker in this process, over the same link
 		secret = rand.Text()
@@ -122,8 +130,16 @@
 			}
 			return cart, err
 		}, Secret: secret},
-		live:   hub.Handler(pibOf, hello(runsSvc, groundSvc)),
-		ground: ground.Handlers{S: groundSvc, N: notesSvc, PibOf: pibOf, Admin: isAdmin},
+		live: hub.Handler(pibOf, hello(runsSvc, groundSvc, marksSvc)),
+		ground: ground.Handlers{S: groundSvc, N: notesSvc, M: marksSvc, PibOf: pibOf, Admin: isAdmin,
+			SideOf: func(ctx context.Context, pib int64) string {
+				r, err := runsSvc.Current(ctx, pib)
+				if err != nil {
+					return "" // no run (or a failed read): no footprints shown
+				}
+				return string(r.Side)
+			},
+		},
 		fleet: fleet.AdminHandlers{F: consoles,
 			RunOf: func(ctx context.Context, pib int64) (int64, error) {
 				r, err := runsSvc.Current(ctx, pib)
@@ -166,8 +182,10 @@
 
 // recorder stores progress and pays turf points off the consoles' path: a game never waits on
 // Postgres. A full queue drops the update (the next one, at most 30 s later, carries the snapshot;
-// its events are lost). Earnings are toasted to the Pib's play sockets.
-func recorder(ctx context.Context, f *feed.Service, t *turf.Service, notify func(pib int64, text string)) func(int64, gen3.Snapshot, []gen3.Event, bool) {
+// its events are lost). Earnings are toasted to the Pib's play sockets; then marks has the report
+// (stains, footprints).
+func recorder(ctx context.Context, f *feed.Service, t *turf.Service, notify func(pib int64, text string),
+	marks func(context.Context, int64, gen3.Snapshot, []gen3.Event, bool)) func(int64, gen3.Snapshot, []gen3.Event, bool) {
 	type update struct {
 		run    int64
 		snap   gen3.Snapshot
@@ -192,6 +210,7 @@
 				for _, e := range earned {
 					notify(e.Pib, fmt.Sprintf("+%.1f %s", e.Points, e.ZoneName))
 				}
+				marks(wctx, u.run, u.snap, u.events, u.active)
 				cancel()
 			}
 		}
```

```diff
--- a/backend/internal/app/live.go
+++ b/backend/internal/app/live.go
@@ -11,12 +11,18 @@
 	"github.com/tomassirio/PPPPv3/backend/internal/runs"
 )
 
-// hello is what a new /ws/live socket gets first: who the Pib is, then their map if they stand on
-// one, and what lies on it. Later plans add the chat limits, unread alerts and the mute and dark ends.
-func hello(rs *runs.Service, g *ground.Service) func(context.Context, int64) []any {
+// hello is what a new /ws/live socket gets first: who the Pib is (and when their dark hour ends,
+// null when not dark), then their map if they stand on one, and what lies on it. Later plans add the
+// chat limits, unread alerts and the mute end.
+func hello(rs *runs.Service, g *ground.Service, m *ground.Marks) func(context.Context, int64) []any {
 	return func(ctx context.Context, pib int64) []any {
 		p, _ := auth.Current(ctx)
-		me := map[string]any{"pib": pib, "handle": tagOf(p.Name), "side": nil}
+		me := map[string]any{"pib": pib, "handle": tagOf(p.Name), "side": nil, "dark_until": nil}
+		if until, err := m.DarkUntil(ctx, pib); err != nil {
+			slog.Warn("live hello: dark", "pib", pib, "err", err)
+		} else if until != nil {
+			me["dark_until"] = until
+		}
 		r, err := rs.Current(ctx, pib)
 		if err == nil {
 			me["side"] = r.Side
```

```diff
--- a/backend/internal/app/routes.go
+++ b/backend/internal/app/routes.go
@@ -89,6 +89,14 @@
 	signedIn("DELETE /api/v1/notes/{id}", h.ground.RemoveNote)  // the author or an admin
 	signedIn("POST /api/v1/notes/{id}/good", h.ground.GoodNote) // not your own; again changes nothing
 
+	// Bloodstains, footprints, going dark (the live socket's "ground" brings stains and prints)
+	signedIn("PUT /api/v1/stains/{id}/reaction", h.ground.React) // {"face": "like"}; not on your own
+	signedIn("DELETE /api/v1/stains/{id}/reaction", h.ground.Unreact)
+	signedIn("DELETE /api/v1/stains/{id}", h.ground.RemoveStain) // owner or admin
+	signedIn("GET /api/v1/stains/{id}/replay.gif", h.ground.ReplayGIF)
+	signedIn("GET /api/v1/footprints", h.ground.Footprints) // {zone: lastSeen} of the other side
+	signedIn("POST /api/v1/me/dark", h.ground.GoDark)       // {until}; 429 {until} within 24 h
+
 	// Dev tools (PPPP_DEV_TOOLS=true only)
 	if h.devTools {
 		signedIn("POST /api/v1/dev/ghosts", h.ground.AddBot) // {game, gender, side, group, num, x, y, gait, walk}
```

```diff
--- a/docs/architecture.md
+++ b/docs/architecture.md
@@ -29,12 +29,12 @@
 | `runs` | A Pib's runs (one per game, one active): side from the cartridge, strength guard, switching | `platform`, `pibs`, `carts` |
 | `carts` | ROM store, supported revisions, patch pipeline | `platform` |
 | `fleet` | Brain side of the consoles: placement on workers, viewers, input, the play and worker sockets, zone looks to workers and play sockets, console admin over the link, ending a console after a switch | `platform`, `wire`, `gen3`, `worker` |
-| `worker` | Worker side: console supervisor (crash restart, states, lifecycle, the game reader, turf weather writes, admin list/restart/restore), brain link | `platform`, `wire`, `gen3` |
+| `worker` | Worker side: console supervisor (crash restart, states, lifecycle, the game reader, turf weather writes, the replay ask on a blackout, admin list/restart/restore), brain link | `platform`, `wire`, `gen3` |
 | `feed` | `game_events`, each run's progress (live fan-out later) | `platform`, `gen3` |
 | `turf` | Zones' points ledger, the daily tick (21:00 Buenos Aires by default; `PPPP_TURF_TICK`, `PPPP_TURF_TZ`) (decay, holders, the week), each zone's look at the tick, each side's strength and handicap, the turf and team APIs | `platform`, `gen3`, `runs`, `pibs` |
-| `ground` | What Pibs share on the map: positions (the consoles' `Where` stream, in memory), ghosts per map key, the ghosts' sprite sheets cut from the cartridges in memory, dev ghosts (`PPPP_DEV_TOOLS`), notes on tiles (Postgres) and their word lists from the cartridges; `OnEnter` hooks send each layer's part of the live `ground` message; later stains, footprints | `platform`, `gen3`, `runs`, `pibs`, `carts` |
-| `emu` | cgo libmgba wrapper and the console process loop | `wire` |
-| `wire` | Messages between console, worker and brain (Where: a watched player's position) | nothing |
+| `ground` | What Pibs share on the map: positions (the consoles' `Where` stream, in memory), ghosts per map key, the ghosts' sprite sheets cut from the cartridges in memory, dev ghosts (`PPPP_DEV_TOOLS`), notes on tiles (Postgres) and their word lists from the cartridges; bloodstains (Redis), their replay GIFs (files) and reactions, prints in the game and footprints on the turf map, going dark (Redis); `OnEnter` hooks send each layer's part of the live `ground` message | `platform`, `gen3`, `runs`, `pibs`, `carts` |
+| `emu` | cgo libmgba wrapper and the console process loop: frames out, the replay ring (the last 5 s) and its GIF | `wire` |
+| `wire` | Messages between console, worker and brain (Where: a watched player's position; Replay: a blackout's last 5 s as a GIF) | nothing |
 | `gen3` | Pure Gen 3 RAM, save and ROM reader; Hoenn zones, the map-to-zone and map key tables, turf weather, the player's position (Where), the per-revision ROM table (player sprite sheets, note words) | nothing |
 
 `backend/internal/arch_test.go` enforces the "may import" column for `platform`, `emu`, `wire`,
@@ -58,4 +58,5 @@
 - **Config** is flat `PPPP_*` environment variables read once in `platform/config`; the chart sets
   them. No feature flag before a feature needs one.
 - **Storage rule**: if losing it would hurt, it is in Postgres. Redis holds only what can be rebuilt
-  (sessions, presence, pub/sub, locks). Saves and states are files on the NAS.
+  or may be lost (sessions, presence, pub/sub, locks, stains, footprints). Saves, states and replay
+  GIFs (`<data>/replays`, the brain's) are files on the NAS.
```

- [ ] **Step 4: Run the backend**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./internal/app/ ./internal/...`
Expected: no gofmt output; vet clean; every package `ok` (the route table builds when `app`'s tests
run `routes`; a pattern conflict panics there).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/app docs/architecture.md
git commit -m "app: wire stains, replays and footprints; hello's dark end"
```

---

### Task 15: whole check, manual run, PR

**Files:** none new.

- [ ] **Step 1: Everything green**

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test
cd .. && helm lint chart
```

Expected: no gofmt output; every package `ok`; 0 svelte-check errors; all node tests pass;
`1 chart(s) linted, 0 chart(s) failed`. Copy `TestRingMemory`'s and `TestReplayGIF`'s `-v` lines into
the PR.

- [ ] **Step 2: Manual run (CLAUDE.md "Run locally")**

Two browsers on `http://127.0.0.1:5173` (one private window), two Pibs on opposite sides, both on
Route 101 (or any shared map):

1. Walk with one: the other sees prints in the walker's colour within ~1 s, turned the way they went;
   run (B held) and ride a bike: the marks change. Your own are never drawn. Surf: none.
2. Lose a battle with one (a wild Pokémon at low level): within a few seconds a red splat on the
   battle's tile for both; `ls data/replays/` has `<id>.gif` (the brain's data dir); open
   `/api/v1/stains/<id>/replay.gif` in the browser: 240x160, plays once, ~5 s.
3. The other Pib walks onto the splat: the replay rises in a red haze, once; plan 4's box shows
   "NAME blacked out here · just now", the faces, Replay. Pick 😢: count 1, lit; pick it again: gone.
   `S` (R) focuses the box: the arrows walk the faces, Replay and Remove, A presses. The owner's box
   shows the counts and Remove; the faces are not pressable for them. A note and a stain on one tile:
   one box, the note first.
4. `/turf` for the other side: two small prints at the zone, "seen just now" in All zones. Go dark:
   "You are dark until HH:MM"; walk: no new prints in the game for the other Pib, no new zone on their
   turf map. Go dark again (reload first): "you went dark recently: again in 24 h".
5. Reduced motion on (macOS: Accessibility, Display): stepping onto the stain plays nothing; Replay
   shows the GIF without the haze.

- [ ] **Step 3: Push and open the PR**

```bash
git push -u origin feat/social-stains
gh pr create --base main --title "Social 5: bloodstains and footprints" --body "$(cat <<'BODY'
Plan: docs/superpowers/plans/2026-12-08-social-5-stains.md (social spec, plan 5).

- Blackouts leave a stain on the battle's tile (Redis), with a GIF of the last 5 s from the console's replay ring; six faces, Remove for the owner or an admin.
- Prints in the game in the walker's side colour, by gait, fading over 1 h; the enemy's zones on /turf for 6 h; Go dark for an hour, once a day.
- Built on plan 4 (feat/social-notes): ground's OnEnter hook, the live "ground" parts (stains, steps), the box (StainEntry).
- Seams: ground.Marks.OnAlert (plan 3 wires the stain alert); Go dark moves to plan 2's Settings.
- Measured: <paste TestRingMemory and TestReplayGIF lines>

🤖 Generated with [Claude Code](https://claude.com/claude-code)
BODY
)"
```

---

### Task 16 (after plan 3 merges): the stain alert

**Files:**
- Modify: `backend/internal/app/brain.go`

**Interfaces:**
- Consumes: `ground.Marks.OnAlert func(ctx context.Context, pib int64, kind, text, ref string)` (Task 5); plan 3's `func (s *alerts.Service) Add(ctx context.Context, pib int64, kind alerts.Kind, text, ref string) (alerts.Alert, error)` (stores the alert and pushes it live; `alerts.Stain` is `"stain"`).

- [ ] **Step 1: Wire it**

In `RunBrain`, replace the comment line
`// marksSvc.OnAlert (a reaction to your stain): social plan 3's alerts, wired when it merges.` with:

```go
	marksSvc.OnAlert = func(ctx context.Context, pib int64, kind, text, ref string) { // a reaction to your stain
		if _, err := alertsSvc.Add(ctx, pib, alerts.Kind(kind), text, ref); err != nil {
			slog.Error("stain alert not added", "pib", pib, "err", err)
		}
	}
```

(it must come after plan 3's `alertsSvc := alerts.New(...)` line: if that line is below `NewMarks`,
put the block right after it instead.)

- [ ] **Step 2: Check**

Run: `cd backend && go vet ./... && go test -count=1 ./internal/app/ ./internal/ground/ ./internal/alerts/`
Expected: `ok`. Manually (Task 15's run): a first reaction rings the owner's bell with
"NAME reacted 😢 where you blacked out"; taking it back and picking another face rings nothing.

- [ ] **Step 3: Commit**

```bash
git add backend/internal/app/brain.go
git commit -m "app: a stain reaction alerts its owner"
```

---

### Task 17 (after plan 2 merges): Go dark in Settings

**Files:**
- Modify: `frontend/src/routes/settings/+page.svelte` (plan 2's), `frontend/src/routes/turf/+page.svelte`, `frontend/src/lib/GoDark.svelte`

**Interfaces:**
- Consumes: `GoDark.svelte` (Task 9); plan 2's `/settings` (one `<section class="win">` per setting) and `WaitError` (thrown by `api()` for any answer carrying `until`, the dark `429` included; its message is the brain's).

- [ ] **Step 1: Move it**

In `frontend/src/routes/settings/+page.svelte`, add `import GoDark from '#lib/GoDark.svelte';` to the
imports and, after the last `<section class="win">`:

```svelte
	<section class="win"><GoDark /></section>
```

In `frontend/src/routes/turf/+page.svelte`, remove `import GoDark from '#lib/GoDark.svelte';` and the
`<GoDark />` line (and the blank line after it). In `frontend/src/lib/GoDark.svelte`, the root becomes a
`<div class="dark">` (it sits in Settings' section now), the closing `</section>` a `</div>`, "on this
map" becomes "on the turf map", and the header comment's last sentence ("Settings takes it when it
exists.") goes.

- [ ] **Step 2: Check**

Run: `cd frontend && npm run check && npm test && npm run build`
Expected: 0 errors; tests pass. By eye: `/settings` shows Go dark; going dark twice shows "you went
dark recently: again in 24 h"; `/turf` keeps the footprints, without the button.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/routes/settings/+page.svelte frontend/src/routes/turf/+page.svelte frontend/src/lib/GoDark.svelte
git commit -m "settings: Go dark"
```
