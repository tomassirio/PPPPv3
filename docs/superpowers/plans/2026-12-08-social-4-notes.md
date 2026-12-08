# Social 4: Notes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Pibs leave Dark Souls style notes on the tile they stand on (a phrase and a word from fixed
lists, optionally two parts joined by a conjunction; public or team-only), others see the glow, read
them in a box on the tile and mark them Good; the word lists are read from the cartridge ROM.

**Architecture:** `gen3.Words` reads the 386 Pokémon, the items and the 354 moves out of the ROM by
per-revision addresses (pret `.sym`); `ground.Notes` keeps notes in Postgres, takes the tile from the
brain's own record of where the Pib stands free (`ground.Service.Standing`), and pushes each map's
notes as the notes part of the live `ground` message, both on a change and when a Pib is shown a map
(`ground.Service.OnEnter`, a hook plan 5's stains reuse). On `/play`, a glow layer sits under the
ghosts, a box opens over the bottom of the screen on a tile with a note (R focuses it), and holding A
~0.7 s while free opens the composer, a step machine over the lists.

**Tech Stack:** Go 1.26 (pgx v5, testcontainers via `internal/testkit`), SvelteKit 3 / Svelte 5 runes
(TS, `node --test`), Helm.

Spec: `docs/superpowers/specs/2026-12-08-social-design.md`, plan 4 of its "Plans" section ("ROM word
lists (`gen3.Words`), the Things and phrase lists, `notes`, Good, the composer, the note box").
Plan 1 (`docs/superpowers/plans/2026-12-08-social-1-live.md`) is built on this branch: `/ws/live`,
`ground` positions with map keys and tiles, the ghosts overlay on `/play`.

## Global Constraints

- Lazy rules (CLAUDE.md): stdlib before a dependency, no interface with one implementation, no config before it varies; deliberate shortcuts carry a `ponytail:` comment naming the ceiling.
- Module rules: `docs/architecture.md`, enforced by `backend/internal/arch_test.go`. `gen3` imports nothing from the module; `ground` may import `platform`, `gen3`, `runs`, `pibs`, `carts`. Notes live in `ground` ("`ground` (new) | positions and ghosts, sprite sheets, notes and word lists, stains, ...").
- Never commit ROMs, saves, secrets or ROM-derived data. Word lists are read from the cart ROM at runtime, kept in memory, never written to disk; ROM tests read `PPPP_TEST_ROMS` and skip without it.
- ROM addresses taken only from pret's `.sym` files say so in a comment; the ROM test checks them on real ROMs.
- "Notes have no free text." "A phrase with one word, as in v2 and Dark Souls; optionally a second phrase and word joined by a conjunction. No free text: nothing to moderate. `____` is the word."
- Phrases (17), verbatim: `____ ahead`, `No ____ ahead`, `Beware of ____`, `Try ____`, `Need ____`, `Could this be ____?`, `If only I had ____...`, `Visions of ____...`, `Praise ____!`, `Time for ____`, `Weakness: ____`, `Didn't expect ____...`, `Trust ____`, `Don't trust ____`, `Hold out for ____`, `For ____!`, `____ was here`.
- Conjunctions (9), verbatim: `and then`, `but`, `therefore`, `or`, `in short`, `by the way`, `so to speak`, `all the more`, `,`.
- Words: "**Pokémon:** the 386 species names from the ROM (`gSpeciesNames`, 11 bytes each), in National Dex order (the species-to-dex table, `sSpeciesToNationalPokedexNum` in Emerald, `gSpeciesToNationalPokedexNum` in Ruby; the 25 `?` slots skipped). **Items:** every item name from the ROM (`gItems`, 44-byte entries, name first, 14 bytes), the `????????` placeholders skipped. **Moves:** the 354 move names from the ROM (`gMoveNames`, 13 bytes each)." Things (45), verbatim, in the spec's order: `Team Magma`, `Team Aqua`, `the turf`, `a held zone`, `a contested zone`, `the daily tick`, `the weaker side`, `the enemy`, `an ally`, `a defector`, `a spy`, `an ambush`, `a trap`, `a lie`, `the truth`, `a hidden item`, `a shortcut`, `a dead end`, `tall grass`, `a cave`, `the sea`, `surfing`, `diving`, `rain`, `harsh sun`, `a sandstorm`, `falling ash`, `fog`, `a Secret Base`, `Berries`, `a Contest`, `the Gym Leader`, `the Elite Four`, `the rival`, `a strong foe`, `a shiny`, `a legend`, `treasure`, `healing`, `running away`, `revenge`, `victory`, `despair`, `good luck`, `AAAA`.
- "ROM names are decoded with `gen3`'s charmap and title-cased (`BULBASAUR` → `Bulbasaur`, `POKé BALL` → `Poké Ball`; a word with a digit stays as is: `TM01`). The lists come from one cartridge, Emerald's when uploaded (its items are a superset), cached in memory ... No cartridge yet: the composer says "no words yet" and the brain asks again next time."
- Rendering: "One line: the phrase with the word. Two parts: the first line, then the conjunction and the second phrase, whose own first letter is lowercased unless it starts with the word ("Beware of Team Aqua / but praise rain!", "Team Magma ahead / therefore try diving"). The `,` conjunction ends the first line with a comma and starts the second as written. The server renders the text once and stores it."
- Leaving: "`POST /api/v1/notes {phrase, cat, word, conj?, phrase2?, cat2?, word2?, scope}` checks every index and word against the lists and leaves the note on the tile the brain last saw you on, free (...never a client position, so no remote notes). `scope` is `public` (both sides) or `team` (your side, at the time of writing). One public note per tile, one team note per side per tile (`409` otherwise); a Pib's `PPPP_NOTES_PER_PIB` newest (30) are kept, older ones go; `PPPP_NOTES_RETENTION` (60 d). The author or an admin removes. Others mark one "Good" once, not their own." Allowed anywhere you stand free, gyms and the League included.
- Errors: a phrase or word not in the lists `400`; Good on your own, deleting someone else's note `403`; "Note while not free or with no recent position (not playing, a map with no key, a link room) | `409 "stand somewhere first"`"; "Note on a taken tile | `409`".
- HTTP: `GET /api/v1/notes/words` → `{phrases, conjunctions, words: {Pokémon, Items, Moves, Things}}`; `POST /api/v1/notes` → 201; `DELETE /api/v1/notes/{id}` author or admin; `POST /api/v1/notes/{id}/good` not your own, once. URLs live in `backend/internal/app/routes.go`; every frontend call is a named function in `src/lib/api.ts`.
- Live: `ground` | map, notes [{id, x, y, scope, handle, text, goods, good, mine}], stains [...] ; "Notes and stains for your map arrive on the live socket when you enter it and when one is added, removed, rated or reacted to there." Sending stays on HTTP.
- Data: `notes` | id, pib, map, x, y, scope (`public`/`team`), side, text (rendered), at; unique (map, x, y) where public, (map, x, y, side) where team. `note_goods` | note, pib, primary key both. "One migration per plan, numbers at merge."
- Settings: `PPPP_NOTES_PER_PIB`, `PPPP_NOTES_RETENTION` | 30, 1440h | ConfigMap (`values.yaml` `brain.settings`), read once in `platform/config`; durations by `time.ParseDuration`.
- On the screen: "All in GBA pixels on the 240x160 overlay; everything sits on 16x16 tiles. Layers, bottom up: stains, notes, ghosts, tags and bubbles, the box. Motion stops with `prefers-reduced-motion`." Note glow: "16x16 on its tile | radial gradient, a 6 px core fading out to the tile edge; public notes `--contested`, team notes `--magma` / `--aqua`; pulses opacity 0.5 ↔ 0.9 over 2 s".
- The box: "Standing free on a tile with a note or stain opens a box over the bottom 48 px of the screen, in the app's window style (`.win`), one entry per thing on the tile (public note, team note, stain; three at most)". Note entry: "the text on its one or two lines; "— JO · 2 h ago · 12 found it good"; **Good** (not your own, once; then "You found it good"), **Remove** (author or admin)." Input: "the game keeps its keys while the box shows. `R` (keyboard S, gamepad RB; R does nothing in Hoenn's overworld) moves focus into the box: arrows pick, A presses, B or R gives the keys back to the game. Mouse and touch tap the buttons directly. The box shows "R: choose". Walking off the tile closes it."
- The composer: "Holding A ~0.7 s while `free` and standing still (no direction held) opens the composer, as in v2. The A press still reaches the game; if it talked to someone, `free` goes false and nothing opens. On open the client releases A to the game and stops sending game keys until it closes." Flow: 1 Phrase, 2 Category (Pokémon, Items, Moves, Things), 3 Word with a type-ahead field (substring, case- and accent-blind), 4 More? (`Done` first, then the 9 conjunctions; `Done` goes to 8), 5–7 second phrase, category, word, 8 Preview (the scope, **Public** by default or **Team**, then **Leave** or **Back**); a preview line always on top. "Leaving shows "Note left" and the glow appears under you. A `409` ... shows its message on the preview."
- Composer keys (spec table): Move: arrows / d-pad, left stick / scroll. Choose: Enter or Z / A / tap. Back (closes at step 1): Esc or X / B / the back arrow, top left. Page: PgUp / PgDn / L / R (8 lines) / scroll. Type-ahead: letters go to the field on word steps (so Z and X type there; Enter and Esc still work) / L / R jump to the next initial letter / the field, with the phone's keyboard. Scope (step 8): left / right / left / right / tap. Close: Esc at step 1 / B at step 1, or Start / the X.
- Keyboard map today (`frontend/src/lib/input.ts`): Z = A, X = B, Enter = Start, Backspace = Select, A/S = L/R, arrows; Space toggles fast mode in the page. Keep them.
- Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS. The overlay is placed in percentages and `cqw`, never measured.
- Chart workloads are StatefulSets, never Deployments (this plan adds none).
- Stay inside plan 4: no chat, alerts, mute, stains or footprints. Plans 2, 3 and 5 run in parallel; in shared files (`app/routes.go`, `app/brain.go`, `app/live.go`, `platform/config/config.go`, `chart/values.yaml`, `frontend/src/routes/play/+page.svelte`, `api.ts`, `live.svelte.ts`, `docs/architecture.md`) add only this plan's rows.

## Decisions this plan makes (spec gaps)

- **"The tile the brain last saw you on, free" is the latest `Where`, not "the last 5 s".** The worker
  sends a `Where` on every change (250 ms reads) and a heartbeat every 10 s; a Pib standing still to
  compose sends nothing new for 10 s, so a 5 s window would refuse most notes. `ground.Standing` takes
  the latest position, which the sweep already drops after 30 s of silence, and requires `ow`, `free`
  and a map key. Still never a client position.
- **The author's tag is stored on the note** (`notes.handle`). Handles arrive with plan 2 in
  parallel; until then the tag is plan 1's `tagOf`. A note keeps the tag it was written with
  (`ponytail:`-free: notes are short-lived, 60 d).
- **The live `ground` message comes in parts.** Notes send `{"t":"ground","map":K,"notes":[...]}`,
  plan 5's stains send `{"t":"ground","map":K,"stains":[...]}`; the client merges parts per map
  (`mergeGround`). So the two plans never share a Go struct or a query. Each note view also carries
  `side` (the glow and box colour of a team note) and `at` (the box's "2 h ago"), which the spec's
  field list leaves out.
- **Map entry is a hook.** `ground.Service.OnEnter(f)` runs `f(pib, key)` in a goroutine when a Pib is
  shown a map: a first position, a new map, a new side (`Playing`), a new live socket (app's `hello`
  calls `Entered`). Notes register one; plan 5's stains register theirs.
- **Good is idempotent:** a second Good answers 204 and changes nothing (the spec says "once", the
  errors table has no row for it). A team note of the other side is `404` to Good (you cannot read it).
- **Retention without a job:** expired notes are left out of every read and deleted at the next
  `Leave` (which frees their tiles for the unique indexes); the per-Pib cap is applied at `Leave` too.
  No hourly job, no goroutine.
- **Mute is not checked here.** `pibs.muted_until` comes with plan 2 in parallel. Whichever of plans
  2 and 4 merges second adds one check in `app` (wrap `h.ground.LeaveNote` with plan 2's mute guard
  in `routes.go`), answering `403 muted until …`.
- **Words by name, phrases by index.** The draft sends `phrase`, `conj`, `phrase2` as indexes and
  `cat`, `word`, `cat2`, `word2` as strings; the brain checks each word is in its category's list.
- **Which cartridge names the words:** the newest Emerald, else Ruby, else Sapphire, cut once per
  cartridge sha1 and kept in memory (as `Sheet` does). Things are always there; without a cartridge
  the ROM categories are empty and the composer says "No words yet" on them.
- **Title-casing, as the ROMs need it:** per word; the initialisms HP, PP, TM, HM, TV, VS keep their
  capitals (`PP Up`, `TM01`, `HM08`, `Teachy TV`); other words with a digit are title-cased
  (`PORYGON2` → `Porygon2`, `CONVERSION 2` → `Conversion 2`). The curly apostrophe reads as `'`
  (`Farfetch'd`, `King's Rock`). Items are de-duplicated: Emerald gives 308, Ruby and Sapphire 280.
- **Item counts:** `ITEMS_COUNT` is 349 in Ruby/Sapphire and 377 in Emerald (the `.sym` sizes of
  `gItems`, 0x3BFC and 0x40CC, over 44 bytes).
- **The box** lists public note, then team note (then plan 5's stain), hides while the composer is
  open (one `.win` at a time), and never takes DOM focus (mouse-down is prevented) so the game keeps
  the keyboard. Its cursor is a class on a button, walked in page order.
- **The composer** reads the keyboard itself (window `keydown`) while open; the page stops passing
  keyboard keys to the game or to it, and passes gamepad and on-screen pad buttons to its `button()`.
  On word steps, Left/Right move the caret in the field; scope Left/Right is step 8 only.
- **Admin on `/play`** comes from `GET /api/v1/me` (`role`), to show Remove on others' notes.
- **Migration number:** `0007_ground_notes.sql` is the next free number today. If another social
  plan's migration merged first, rename this file to the next free number at merge; nothing refers to
  the name.
- **ROM addresses** (pret `.sym`, symbols branch): the ROM test passed on Emerald 1.0 and on Ruby and
  Sapphire 1.2 (rev2 rows use pret's rev1 symbols, as plan 1's do). The Ruby and Sapphire 1.0 and 1.1
  rows are checked only against the `.sym` files.

| Revision | `gSpeciesNames` | `gMoveNames` | `gItems` | dex table |
| --- | --- | --- | --- | --- |
| Ruby 1.0 (`AXVE0`) | `0x081F716C` | `0x081F8320` | `0x083C5564` | `0x081FC516` |
| Ruby 1.1, 1.2 (`AXVE1`, `AXVE2`) | `0x081F7184` | `0x081F8338` | `0x083C5580` | `0x081FC52E` |
| Sapphire 1.0 (`AXPE0`) | `0x081F70FC` | `0x081F82B0` | `0x083C55BC` | `0x081FC4A6` |
| Sapphire 1.1, 1.2 (`AXPE1`, `AXPE2`) | `0x081F7114` | `0x081F82C8` | `0x083C55DC` | `0x081FC4BE` |
| Emerald (`BPEE0`) | `0x083185C8` | `0x0831977C` | `0x085839A0` | `0x0831DC82` |

## Interfaces for plan 5 (stains)

Plan 5 adds a "stain" layer, a stain box entry and its own live part without editing this plan's
internals. Everything below lands in this plan's wave 1 (Tasks 2 and 3) and wave 2 (Task 7); plan 5
builds on them.

**Backend, package `ground` (`backend/internal/ground/ground.go`, Task 2):**

```go
// Runs f(pib, key) in its own goroutine when pib is shown map key: a first position, a new map, a
// new side (Playing), or a new live socket (app's hello calls Entered). Register while wiring.
func (s *Service) OnEnter(f func(pib int64, key string))
func (s *Service) Entered(pib int64, key string) // runs the hooks; nothing for key ""
func (s *Service) On(key string) map[int64]Who    // who stands on map key now
func (s *Service) WhoIs(pib int64) (Who, bool)    // who pib's ghost is, once /play opened
func (s *Service) Standing(pib int64) (Spot, bool) // latest Where: ow, free, keyed map
type Spot struct {
	Map  string
	X, Y int16
	Who  Who
}
```

Inside the package, `s.send(pib, v)` is the live sender (`live.Hub.Send`). Plan 5's stains send
`{"t": "ground", "map": key, "stains": [...]}` (always the whole list for that map, `[]` when none;
never `notes`) to each Pib from its own `OnEnter` hook and after each change, to `s.On(key)`.
`ground.Handlers` gains `PibOf func(context.Context) int64` and `Admin func(context.Context) bool`
here (Task 8; app passes `pibOf` and `isAdmin`); plan 5 reuses them and adds its own service field
next to `S` and `N`.

**Frontend:**

- `src/lib/api.ts` (Task 3): `export type Ground = { map: string; notes?: NoteView[] };` Plan 5 adds
  `stains?: StainView[]` to it. `live.ground` (`src/lib/live.svelte.ts`) merges every `ground` part
  by map through `mergeGround` (`src/lib/ground.ts`): a part replaces only its own key, a new map
  starts empty, a part for a map you left is dropped. Plan 5 does not edit `live.svelte.ts`.
- `src/lib/ground.ts` (Task 3): `tileAt(dx: number, dy: number): { x: number; y: number } | null`
  (a 16x16 tile's top-left in GBA pixels, null off screen), `onTile<T extends { x: number; y: number }>(list: T[] | undefined, you: { x: number; y: number }): T[]`,
  `ago(at: string, now?: number): string` ("just now", "5 min ago", "2 h ago", "3 d ago").
- **Layers** in `.screen` of `src/routes/play/+page.svelte`, bottom up: canvas, turf tint,
  `<StainMarks />` (plan 5: one line right before `<NoteGlows />`), `<NoteGlows />`, `<Ghosts />`,
  the box, the composer, fast badge, overlay, toasts, today. A layer is a component whose root is
  `position: absolute; inset: 0; overflow: hidden; border-radius: 4px; pointer-events: none`, with
  each mark at `left: x / 240 * 100%`, `top: y / 160 * 100%`, `width: calc(16 / 240 * 100%)`,
  `height: calc(16 / 160 * 100%)` from `tileAt(t.x - you.x, t.y - you.y)`, and nothing drawn while
  `!live.here?.you.ow` (see `NoteGlows.svelte`). No z-index: DOM order is the stacking.
- **The box** (`src/lib/GroundBox.svelte`, Task 7): `<GroundBox bind:this={box} bind:focused={boxFocus}>`
  with the entries as children. Props: `focused` (bindable boolean), `children` (snippet). Export:
  `button(b: Button): void` (the page routes game buttons to it while focused: up/left and
  down/right walk every enabled `<button>` inside in page order, `a` clicks it, `b` or `r` unfocus).
  An entry is any component whose root is `<article class="entry">` with its actions as plain
  `<button>`s; the box styles `:global(button)`, marks the cursor with `.cursor`, and draws a divider
  between `.entry` siblings. Entries hold no state of their own beyond an error line: a change
  arrives through `live.ground`.
- **In the page** (plan 5's rows): `const stainsHere = $derived(you ? onTile(live.ground.stains, you) : []);`,
  `+ stainsHere.length` added inside `boxOpen` (`notesHere.length + stainsHere.length > 0`), and
  `{#each stainsHere as s (s.id)}<StainEntry stain={s} {admin} />{/each}` right after the notes'
  `{#each}` inside `<GroundBox>`. `admin` and `you` already exist in the page.

## Waves

Tasks in one wave touch disjoint files and can run in parallel; a wave starts when the previous one
is merged into the branch.

| Wave | Tasks | Needs |
| --- | --- | --- |
| 1 | 1 (gen3 note words), 2 (ground map-entry hooks and positions), 3 (frontend ground state), 4 (hold-A timer) | nothing |
| 2 | 5 (notes service), 6 (composer step machine), 7 (glows, box, note entry) | 5: Tasks 1, 2. 6: Task 3. 7: Task 3 |
| 3 | 8 (notes HTTP), 9 (composer panel) | 8: Task 5. 9: Tasks 3, 6 |
| 4 | 10 (app wiring, settings, docs), 11 (the /play page) | 10: Task 8. 11: Tasks 4, 7, 9 |
| 5 | 12 (whole check, the screen by eye, PR) | all |

Files per task (no two tasks of a wave share one): 1 `gen3/rom.go`, `gen3/words.go`, `gen3/words_test.go`;
2 `ground/ground.go`, `ground/ground_test.go`; 3 `frontend/src/lib/api.ts`, `ground.ts`, `ground.test.ts`,
`live.svelte.ts`; 4 `frontend/src/lib/hold.ts`, `hold.test.ts`; 5 `migrations/0007_ground_notes.sql`,
`ground/notes.go`, `ground/notes_test.go`; 6 `frontend/src/lib/notes.ts`, `notes.test.ts`;
7 `frontend/src/lib/NoteGlows.svelte`, `GroundBox.svelte`, `NoteEntry.svelte`; 8 `ground/http.go`,
`ground/notes_http_test.go`; 9 `frontend/src/lib/Composer.svelte`; 10 `app/brain.go`, `app/routes.go`,
`app/live.go`, `platform/config/config.go`, `chart/values.yaml`, `docs/architecture.md`;
11 `frontend/src/routes/play/+page.svelte`.

## File Structure

Backend (`backend/`):

- `internal/gen3/rom.go` (modify): four word-table addresses per revision.
- `internal/gen3/words.go` (create): `WordLists`, `Words(rom)`, the name decoder and title-casing.
- `internal/gen3/words_test.go` (create): title-casing, decoding, and the ROM test (`PPPP_TEST_ROMS`).
- `internal/ground/ground.go` (modify): `OnEnter`, `Entered`, `On`, `WhoIs`, `Spot`, `Standing`.
- `internal/ground/notes.go` (create): the lists, `Words`, `Draft`, `Note`, `NotesHere`, `Notes`, `NewNotes`, `Render`, `Leave`, `Good`, `Remove`, `Enter`.
- `internal/ground/http.go` (modify): `Handlers.N`, `PibOf`, `Admin`; `NoteWords`, `LeaveNote`, `GoodNote`, `RemoveNote`.
- `migrations/0007_ground_notes.sql` (create): `notes`, `note_goods`.
- `internal/platform/config/config.go` (modify): `NotesPerPib`, `NotesRetention`.
- `internal/app/brain.go`, `routes.go`, `live.go` (modify): wiring, four routes, `Entered` after `here`.

Frontend (`frontend/src/`):

- `lib/api.ts` (modify): `NoteView`, `Ground`, `NoteWords`, `NoteDraft`; `noteWords`, `leaveNote`, `goodNote`, `removeNote`.
- `lib/ground.ts` (create): `tileAt`, `onTile`, `ago`, `mergeGround`. Pure, tested.
- `lib/live.svelte.ts` (modify): `live.ground`.
- `lib/hold.ts` (create): `HoldA`, `HOLD_MS`. Tested with mock timers.
- `lib/notes.ts` (create): the composer's step machine. Pure, tested.
- `lib/NoteGlows.svelte`, `lib/GroundBox.svelte`, `lib/NoteEntry.svelte`, `lib/Composer.svelte` (create).
- `routes/play/+page.svelte` (modify): layers, the box, the composer, key routing.

Chart: `chart/values.yaml` (modify). Docs: `docs/architecture.md` (modify).

---

### Task 1: gen3 note words from the ROM

**Files:**
- Modify: `backend/internal/gen3/rom.go` (the `ROM` struct and the `roms` table)
- Create: `backend/internal/gen3/words.go`
- Test: `backend/internal/gen3/words_test.go`

**Interfaces:**
- Consumes: `gen3.Identify(rom []byte) (ROM, bool)`, `romBase` (`sprite.go`), `text(b []byte) string` (`gen3.go`), `Emerald`.
- Produces: `type WordLists struct { Pokemon, Items, Moves []string }`; `func Words(rom []byte) (WordLists, bool)` (386 Pokémon in National Dex order, items de-duplicated without placeholders, 354 moves; title-cased; ok false for an unknown revision or a short ROM).

- [ ] **Step 1: Write the failing test**

Create `backend/internal/gen3/words_test.go`:

```go
package gen3

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{
		"BULBASAUR": "Bulbasaur", "POKé BALL": "Poké Ball", "DOUBLE-EDGE": "Double-Edge", "HO-OH": "Ho-Oh",
		"MR. MIME": "Mr. Mime", "S.S. TICKET": "S.S. Ticket", "KING'S ROCK": "King's Rock", "PP UP": "PP Up",
		"TM01": "TM01", "HM08": "HM08", "PORYGON2": "Porygon2", "TEACHY TV": "Teachy TV",
	} {
		if got := title(in); got != want {
			t.Errorf("title(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestName(t *testing.T) {
	// "POKé BALL" then the 0xFF end and padding; "FARFETCH’D" with the curly apostrophe.
	if got := name([]byte{0xCA, 0xC9, 0xC5, 0x1B, 0x00, 0xBC, 0xBB, 0xC6, 0xC6, 0xFF, 0x00, 0x00}); got != "POKé BALL" {
		t.Errorf("got %q", got)
	}
	if got := name([]byte{0xC0, 0xBB, 0xCC, 0xC0, 0xBF, 0xCE, 0xBD, 0xC2, 0xB4, 0xBE, 0xFF}); got != "FARFETCH'D" {
		t.Errorf("got %q", got)
	}
}

// TestWordsROMs reads the note words from every ROM in $PPPP_TEST_ROMS (never committed): the .sym
// addresses must land on the real tables. Skips without ROMs.
func TestWordsROMs(t *testing.T) {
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
			w, ok := Words(rom)
			if !ok {
				t.Fatal("no words")
			}
			if len(w.Pokemon) != 386 || w.Pokemon[0] != "Bulbasaur" || w.Pokemon[24] != "Pikachu" || w.Pokemon[385] != "Deoxys" {
				t.Errorf("Pokémon: %d, %q", len(w.Pokemon), w.Pokemon)
			}
			if len(w.Moves) != 354 || w.Moves[0] != "Pound" || w.Moves[353] != "Psycho Boost" {
				t.Errorf("moves: %d, %q", len(w.Moves), w.Moves)
			}
			if len(w.Items) < 250 || w.Items[0] != "Master Ball" || !slices.Contains(w.Items, "Poké Ball") || !slices.Contains(w.Items, "TM01") {
				t.Errorf("items: %d, %q", len(w.Items), w.Items)
			}
			if r.Game == Emerald && !slices.Contains(w.Items, "Magma Emblem") {
				t.Error("Emerald without its own key items")
			}
			for _, l := range [][]string{w.Pokemon, w.Items, w.Moves} {
				for _, s := range l {
					if s == "" || slices.ContainsFunc([]rune(s), func(c rune) bool { return c == '?' }) {
						t.Errorf("word %q", s)
					}
				}
			}
		})
	}
	if _, ok := Words(header("AXVE", 0)); ok {
		t.Error("a ROM cut short gave words")
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 -run 'TestTitle|TestName|TestWordsROMs' ./internal/gen3/`
Expected: FAIL to build: `undefined: title`, `undefined: name`, `undefined: Words`.

- [ ] **Step 3: Add the word tables to the ROM table**

In `backend/internal/gen3/rom.go`, replace everything from `// ROM is what gen3 knows` down to (not
including) `// Identify tells` with:

```go
// ROM is what gen3 knows of one cartridge revision. Identify finds it by the GBA header (game code
// at 0xAC, version at 0xBC), so a patched ROM (carts.Patches) is known as its revision.
//
// Addresses from pret's .sym files only (symbols branch: pokeruby.sym, pokeruby_rev1.sym, which is
// also rev2's, pokesapphire.sym, pokesapphire_rev1.sym, likewise, and pokeemerald.sym). Checked on
// real ROMs by the ROM tests: gen3/rom_test.go (sprites), gen3/words_test.go (note words),
// emu/where_test.go (CB2_Overworld).
type ROM struct {
	Game      Game
	overworld uint32 // CB2_Overworld: gMain.callback2 holds it, Thumb bit set, while the overworld runs
	// The player's walking frames (gObjectEventPic_BrendanNormal, gObjectEventPic_MayNormal) and their
	// palettes (R/S gObjectEventPalette8 and 17, Emerald gObjectEventPal_Brendan and _May).
	brendanPic, brendanPal, mayPic, mayPal uint32
	// Note words (words.go): gSpeciesNames, gMoveNames, gItems and the species-to-National-Dex table
	// (Emerald sSpeciesToNationalPokedexNum, R/S gSpeciesToNationalPokedexNum).
	speciesNames, moveNames, items, dexNums uint32
}

// The note-word columns are checked on Emerald and on Ruby and Sapphire 1.2 (gen3/words_test.go);
// the 1.0 and 1.1 rows only against pret's .sym.
var roms = map[string]ROM{
	"AXVE0": {Ruby, 0x080543A4, 0x0830FD48, 0x08310F48, 0x0831A5A8, 0x0831B7A8,
		0x081F716C, 0x081F8320, 0x083C5564, 0x081FC516},
	"AXVE1": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0,
		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E},
	// ponytail: the rev2 rows (AXVE2, AXPE2) reuse pret's rev1 symbols. The sprite cut passes on
	// Ruby and Sapphire 1.2 (TestPlayerSheetROMs); the overworld callback is unverified until the emu
	// Where test runs on a 1.2 save.
	"AXVE2": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0,
		0x081F7184, 0x081F8338, 0x083C5580, 0x081FC52E},
	"AXPE0": {Sapphire, 0x080543A8, 0x0830FCD8, 0x08310ED8, 0x0831A538, 0x0831B738,
		0x081F70FC, 0x081F82B0, 0x083C55BC, 0x081FC4A6},
	"AXPE1": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750,
		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE},
	"AXPE2": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750,
		0x081F7114, 0x081F82C8, 0x083C55DC, 0x081FC4BE},
	"BPEE0": {Emerald, 0x08085E5C, 0x084975F8, 0x084987F8, 0x084A3078, 0x084A4278,
		0x083185C8, 0x0831977C, 0x085839A0, 0x0831DC82},
}
```

- [ ] **Step 4: Write `words.go`**

Create `backend/internal/gen3/words.go`:

```go
package gen3

import (
	"encoding/binary"
	"strings"
	"unicode"
)

// WordLists are the words a cartridge names, for notes: the 386 Pokémon in National Dex order, the
// items (placeholders skipped) and the 354 moves, title-cased. Read from the ROM at runtime: never
// written to disk or committed.
type WordLists struct {
	Pokemon, Items, Moves []string
}

const (
	speciesCount = 412 // NUM_SPECIES: gSpeciesNames rows, SPECIES_NONE first, the 25 unused slots inside
	dexCount     = 386
	speciesLen   = 11
	moveCount    = 355 // MOVES_COUNT, MOVE_NONE first
	moveLen      = 13
	itemSize     = 44 // struct Item, the name first
	itemLen      = 14
)

// Words reads the note words out of rom. ok is false for a revision gen3 does not know or a short ROM.
func Words(rom []byte) (WordLists, bool) {
	r, ok := Identify(rom)
	if !ok {
		return WordLists{}, false
	}
	items := 349 // ITEMS_COUNT: Emerald adds FireRed's key items
	if r.Game == Emerald {
		items = 377
	}
	names, moves, table, dex := r.speciesNames-romBase, r.moveNames-romBase, r.items-romBase, r.dexNums-romBase
	if int(names)+speciesCount*speciesLen > len(rom) || int(moves)+moveCount*moveLen > len(rom) ||
		int(table)+items*itemSize > len(rom) || int(dex)+2*(speciesCount-1) > len(rom) {
		return WordLists{}, false
	}
	var w WordLists
	byDex := make([]string, dexCount+1)
	for sp := uint32(1); sp < speciesCount; sp++ {
		n := binary.LittleEndian.Uint16(rom[dex+2*(sp-1):])
		if n >= 1 && n <= dexCount { // the unused slots map past 386
			byDex[n] = title(name(rom[names+sp*speciesLen:][:speciesLen]))
		}
	}
	w.Pokemon = byDex[1:]
	seen := map[string]bool{}
	for i := uint32(1); i < uint32(items); i++ {
		n := title(name(rom[table+i*itemSize:][:itemLen]))
		if n != "" && !strings.Contains(n, "?") && !seen[n] {
			seen[n] = true
			w.Items = append(w.Items, n)
		}
	}
	for i := uint32(1); i < moveCount; i++ {
		w.Moves = append(w.Moves, title(name(rom[moves+i*moveLen:][:moveLen])))
	}
	return w, true
}

// More of the games' character set than text needs, for item and move names (pret charmap.txt).
var nameChars = map[byte]string{
	0x1B: "é", 0xAB: "!", 0xAC: "?", 0xAD: ".", 0xAE: "-", 0xB0: "…", 0xB1: `"`, 0xB2: `"`,
	0xB3: "'", 0xB4: "'", 0xB5: "♂", 0xB6: "♀", 0xB8: ",", 0xBA: "/", 0xF0: ":",
}

// name decodes a fixed-length name field up to its 0xFF end.
func name(b []byte) string {
	var out strings.Builder
	for _, c := range b {
		if c == 0xFF {
			break
		}
		if s, ok := nameChars[c]; ok {
			out.WriteString(s)
		} else {
			out.WriteString(text([]byte{c}))
		}
	}
	return strings.TrimSpace(out.String())
}

// title turns the games' capitals into words: BULBASAUR → Bulbasaur, POKé BALL → Poké Ball,
// DOUBLE-EDGE → Double-Edge, PORYGON2 → Porygon2. Initialisms stay: PP UP → PP Up, TM01, Teachy TV.
func title(s string) string {
	words := strings.Split(s, " ")
	for i, w := range words {
		if keepCaps[strings.TrimRight(w, "0123456789")] {
			continue
		}
		r := []rune(strings.ToLower(w))
		for j := range r {
			if j == 0 || strings.ContainsRune("-.", r[j-1]) {
				r[j] = unicode.ToUpper(r[j])
			}
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

var keepCaps = map[string]bool{"HP": true, "PP": true, "TM": true, "HM": true, "TV": true, "VS": true}
```

- [ ] **Step 5: Run the tests**

Run: `cd backend && gofmt -l ./internal/gen3 && go vet ./internal/gen3 && PPPP_TEST_ROMS=~/Downloads go test -count=1 -run 'TestTitle|TestName|TestWordsROMs|TestIdentify|TestPlayerSheet' -v ./internal/gen3/`
Expected: PASS; `TestWordsROMs` runs one subtest per supported ROM (with `~/Downloads` holding
Emerald, Ruby 1.2 and Sapphire 1.2: three subtests). Without `PPPP_TEST_ROMS` it reports SKIP.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/gen3/rom.go backend/internal/gen3/words.go backend/internal/gen3/words_test.go
git commit -m "gen3: note words (Pokémon, items, moves) read from the ROM"
```

### Task 2: ground map-entry hooks and positions

**Files:**
- Modify: `backend/internal/ground/ground.go`
- Test: `backend/internal/ground/ground_test.go` (append)

**Interfaces:**
- Consumes: plan 1's `Service`, `Who`, `spot`, `s.mu`, `s.who`, `s.at`, `move`, `Playing`, `route101` (test var in `ground_test.go`).
- Produces: `func (s *Service) OnEnter(f func(pib int64, key string))`; `func (s *Service) Entered(pib int64, key string)`; `func (s *Service) On(key string) map[int64]Who`; `func (s *Service) WhoIs(pib int64) (Who, bool)`; `type Spot struct { Map string; X, Y int16; Who Who }`; `func (s *Service) Standing(pib int64) (Spot, bool)`. Task 5 and plan 5 use them.

- [ ] **Step 1: Write the failing tests**

Append to `backend/internal/ground/ground_test.go`:

```go
func TestOnEnter(t *testing.T) {
	s := New(func(int64, any) {}, nil)
	got := make(chan string, 8)
	s.OnEnter(func(pib int64, key string) { got <- key })
	next := func() string {
		select {
		case k := <-got:
			return k
		case <-time.After(200 * time.Millisecond):
			return "nothing"
		}
	}
	now := time.Now()
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.move(1, route101, now)
	if k := next(); k != "MAP_ROUTE101" {
		t.Fatalf("first position: %s", k)
	}
	step := route101
	step.X++
	s.move(1, step, now)
	if k := next(); k != "nothing" {
		t.Fatalf("a step on the same map: %s", k)
	}
	s.Playing(1, Who{"ANA", "aqua", gen3.Ruby})
	if k := next(); k != "MAP_ROUTE101" {
		t.Fatalf("a new side: %s", k)
	}
	s.move(1, gen3.Where{Num: 17, OW: true}, now) // Route 102
	if k := next(); k != "MAP_ROUTE102" {
		t.Fatalf("a new map: %s", k)
	}
	s.Entered(1, "")
	if k := next(); k != "nothing" {
		t.Fatalf("a map with no key: %s", k)
	}
}

func TestStanding(t *testing.T) {
	s := New(func(int64, any) {}, nil)
	now := time.Now()
	if _, ok := s.Standing(1); ok {
		t.Fatal("standing before any position")
	}
	ana := Who{"ANA", "magma", gen3.Ruby}
	s.Playing(1, ana)
	s.move(1, route101, now)
	if sp, ok := s.Standing(1); !ok || sp != (Spot{"MAP_ROUTE101", 5, 7, ana}) {
		t.Fatalf("free on Route 101: %+v %v", sp, ok)
	}
	if w, ok := s.WhoIs(1); !ok || w != ana {
		t.Fatalf("who: %+v", w)
	}
	if on := s.On("MAP_ROUTE101"); len(on) != 1 || on[1] != ana {
		t.Fatalf("on Route 101: %v", on)
	}
	for _, w := range []gen3.Where{
		{Num: 16, X: 5, Y: 7, OW: true},               // a text box: not free
		{Num: 16, X: 5, Y: 7, Free: true},             // a battle: not the overworld
		{Group: 99, X: 5, Y: 7, OW: true, Free: true}, // a map with no key
	} {
		s.move(1, w, now)
		if _, ok := s.Standing(1); ok {
			t.Errorf("standing at %+v", w)
		}
	}
	if on := s.On(""); len(on) != 0 {
		t.Fatalf("on no map: %v", on)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `cd backend && go test -count=1 -run 'TestOnEnter|TestStanding' ./internal/ground/`
Expected: FAIL to build: `s.OnEnter undefined`, `s.Standing undefined`.

- [ ] **Step 3: Implement**

In `backend/internal/ground/ground.go`:

Replace the package comment's last two lines

```go
// stream), their ghosts on other Pibs' screens, and the sprite sheets ghosts are drawn with, cut
// from the cartridges. Notes, stains and footprints come with later plans.
```

with

```go
// stream), their ghosts on other Pibs' screens, the sprite sheets ghosts are drawn with, cut from
// the cartridges, and the notes left on tiles (notes.go). Stains and footprints come with plan 5.
```

Add a field at the end of `type Service struct`, after `sheets`:

```go
	smu    sync.Mutex
	sheets map[string][]byte // PNG by cartridge sha1 and gender (sprites.go)

	enter []func(pib int64, key string) // OnEnter: set while wiring, read only after
}
```

In `Playing`, after `s.push(sp.key)` inside the `if`:

```go
	if sp, on := s.at[pib]; had && on && old != w { // a new side or handle shows without waiting for a step
		s.push(sp.key)
		s.Entered(pib, sp.key) // a new side reads other team notes
	}
```

In `move`, right after `s.push(key)`:

```go
	s.push(key)
	if !had || old != key {
		s.Entered(pib, key)
	}
```

Append at the end of the file:

```go
// OnEnter adds f to what runs, each call in its own goroutine, when pib is shown map key: their
// first position, a new map, a new side, or a new live socket (Entered). Things on the ground (notes;
// stains in social plan 5) send their part of the live "ground" message from it. Call it while
// wiring, before the brain serves.
func (s *Service) OnEnter(f func(pib int64, key string)) { s.enter = append(s.enter, f) }

// Entered runs the OnEnter hooks for pib on key; nothing on a map with no key. It never blocks.
func (s *Service) Entered(pib int64, key string) {
	if key == "" {
		return
	}
	for _, f := range s.enter {
		go f(pib, key)
	}
}

// On is who stands on map key now, for pushing what changed there.
func (s *Service) On(key string) map[int64]Who {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64]Who{}
	for pib, sp := range s.at {
		if key != "" && sp.key == key {
			out[pib] = s.who[pib]
		}
	}
	return out
}

// WhoIs is who pib's ghost is, once their play socket opened.
func (s *Service) WhoIs(pib int64) (Who, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w, ok := s.who[pib]
	return w, ok
}

// Spot is a tile a Pib stands on, free in the overworld, on a map with a key.
type Spot struct {
	Map  string
	X, Y int16
	Who  Who
}

// Standing is where pib stands free right now: their latest Where (the worker sends each change
// within 250 ms; the sweep drops a Pib silent for 30 s) is in the overworld, free, on a keyed map.
// The brain's own record, never the client's: nothing is left from afar.
func (s *Service) Standing(pib int64) (Spot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sp := s.at[pib]
	if sp == nil || sp.key == "" || !sp.w.OW || !sp.w.Free {
		return Spot{}, false
	}
	return Spot{sp.key, sp.w.X, sp.w.Y, s.who[pib]}, true
}
```

- [ ] **Step 4: Run the tests**

Run: `cd backend && gofmt -l ./internal/ground && go vet ./internal/ground && go test -count=1 ./internal/ground/`
Expected: PASS (TestGhosts, TestHeartbeat and the sprite tests unchanged).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/ground/ground.go backend/internal/ground/ground_test.go
git commit -m "ground: map-entry hooks, who is on a map, where a Pib stands free"
```

### Task 3: Frontend ground state (types, tiles, live merge)

**Files:**
- Modify: `frontend/src/lib/api.ts`
- Create: `frontend/src/lib/ground.ts`
- Test: `frontend/src/lib/ground.test.ts`
- Modify: `frontend/src/lib/live.svelte.ts`

**Interfaces:**
- Consumes: `ME_X`, `ME_Y`, `SCREEN_W`, `SCREEN_H`, `TILE` (`ghosts.ts`), `Here` (`api.ts`).
- Produces: types `NoteView`, `Ground`, `NoteWords`, `NoteDraft`; calls `noteWords()`, `leaveNote(d)`, `goodNote(id)`, `removeNote(id)` (`api.ts`); `tileAt`, `onTile`, `ago`, `mergeGround` (`ground.ts`); `live.ground: Ground`.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/ground.test.ts`:

```ts
// node --test (npm test): tiles on the screen, your own tile, "ago", and the live ground state.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ago, mergeGround, onTile, tileAt } from './ground.ts';
import { ME_X, ME_Y } from './ghosts.ts';
import type { Here, NoteView } from './api.ts';

test('tile placement', () => {
	assert.deepEqual(tileAt(0, 0), { x: ME_X, y: ME_Y });
	assert.deepEqual(tileAt(-7, -4), { x: 0, y: ME_Y - 64 });
	assert.deepEqual(tileAt(7, 5), { x: 224, y: ME_Y + 80 });
	assert.equal(tileAt(8, 0), null);
	assert.equal(tileAt(0, -6), null);
});

test('on your tile', () => {
	const l = [{ x: 1, y: 2, id: 1 }, { x: 2, y: 2, id: 2 }, { x: 1, y: 2, id: 3 }];
	assert.deepEqual(onTile(l, { x: 1, y: 2 }).map((t) => t.id), [1, 3]);
	assert.deepEqual(onTile(undefined, { x: 1, y: 2 }), []);
});

test('ago', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(ago('2026-12-08T11:59:30Z', now), 'just now');
	assert.equal(ago('2026-12-08T11:55:00Z', now), '5 min ago');
	assert.equal(ago('2026-12-08T10:00:00Z', now), '2 h ago');
	assert.equal(ago('2026-12-05T11:00:00Z', now), '3 d ago');
});

test('ground parts merge per map', () => {
	const here = (map: string) => ({ t: 'here', map, you: { x: 0, y: 0, ow: true, free: true }, pibs: [] }) as Here;
	const note = { id: 1 } as NoteView;
	let g = mergeGround({ map: '' }, here('MAP_A'), { t: 'ground', map: 'MAP_A', notes: [note] } as never);
	assert.deepEqual(g, { map: 'MAP_A', notes: [note] });
	const withStains = mergeGround(g, here('MAP_A'), { map: 'MAP_A', stains: [] } as never);
	assert.deepEqual(withStains, { map: 'MAP_A', notes: [note], stains: [] }); // another layer's part keeps the notes
	assert.equal(mergeGround(g, here('MAP_B'), { map: 'MAP_A', notes: [] }), g); // a map you left
	g = mergeGround(withStains, here('MAP_B'), { map: 'MAP_B', notes: [] });
	assert.deepEqual(g, { map: 'MAP_B', notes: [] }); // a new map starts from nothing
});
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd frontend && node --test src/lib/ground.test.ts`
Expected: FAIL: `Cannot find module '.../src/lib/ground.ts'`.

- [ ] **Step 3: Add the types and calls to `api.ts`**

In `frontend/src/lib/api.ts`, right after the `Hello` type, add:

```ts
/** A note on a tile, as you read it. text is one or two lines, split by "\n". */
export type NoteView = {
	id: number;
	x: number;
	y: number;
	scope: 'public' | 'team';
	side: Side;
	handle: string;
	text: string;
	at: string;
	goods: number;
	good: boolean; // you found it good
	mine: boolean;
};
/** What lies on your map (/ws/live "ground"): each layer sends its own part under the same map; a
 * part missing from a message is unchanged. Social plan 5 adds stains. */
export type Ground = { map: string; notes?: NoteView[] };
/** The composer's lists (the ROM's are empty until a cartridge is uploaded). */
export type NoteWords = { phrases: string[]; conjunctions: string[]; words: Record<string, string[]> };
/** A note to leave: indexes into phrases and conjunctions, words by name. */
export type NoteDraft = {
	phrase: number;
	cat: string;
	word: string;
	conj?: number;
	phrase2?: number;
	cat2?: string;
	word2?: string;
	scope: 'public' | 'team';
};
```

Right before the `spriteSheet` line (`/** A game's player sprite sheet ...`), add:

```ts
export const noteWords = () => api<NoteWords>('GET', '/api/v1/notes/words');
/** Leaves a note where the brain last saw you stand free: 409 "stand somewhere first" or a taken tile. */
export const leaveNote = (d: NoteDraft) => api<NoteView>('POST', '/api/v1/notes', d);
export const goodNote = (id: number) => api<void>('POST', `/api/v1/notes/${id}/good`);
export const removeNote = (id: number) => api<void>('DELETE', `/api/v1/notes/${id}`);
```

And change the `liveSocket` comment to `/** The site-wide live socket: out only, text {"t": ...} (hello, here, ground). */`.

- [ ] **Step 4: Write `ground.ts`**

Create `frontend/src/lib/ground.ts`:

```ts
// Things on tiles on /play (social spec, "On the screen"): where a 16x16 tile sits on the GBA's
// 240x160 screen, what lies on your own tile, how long ago. Shared by every layer on the ground
// (notes here, stains in social plan 5). Pure, so node --test checks it.
import { ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from './ghosts.ts';
import type { Ground, Here } from './api.ts';

/** The top-left of the tile dx, dy tiles from yours, in GBA pixels; null when off screen. */
export function tileAt(dx: number, dy: number): { x: number; y: number } | null {
	const x = ME_X + dx * TILE;
	const y = ME_Y + dy * TILE;
	return x + TILE > 0 && x < SCREEN_W && y + TILE > 0 && y < SCREEN_H ? { x, y } : null;
}

/** What of list lies on the tile you stand on. */
export const onTile = <T extends { x: number; y: number }>(list: T[] | undefined, you: { x: number; y: number }) =>
	(list ?? []).filter((t) => t.x === you.x && t.y === you.y);

/** "just now", "5 min ago", "2 h ago", "3 d ago". */
export function ago(at: string, now = Date.now()): string {
	const min = Math.floor((now - Date.parse(at)) / 60_000);
	if (min < 1) return 'just now';
	if (min < 60) return `${min} min ago`;
	if (min < 24 * 60) return `${Math.floor(min / 60)} h ago`;
	return `${Math.floor(min / (24 * 60))} d ago`;
}

/** The live "ground" state after message m: each layer's part replaces that part only; a part for a
 * new map starts from nothing; one for a map you already left (here moved on) is dropped. */
export function mergeGround(cur: Ground, here: Here | null, m: Ground): Ground {
	if (m.map !== here?.map) return cur;
	const { t: _, ...part } = m as Ground & { t?: string };
	return m.map === cur.map ? { ...cur, ...part } : part;
}
```

- [ ] **Step 5: Keep `ground` in the live store**

In `frontend/src/lib/live.svelte.ts`:

```ts
import { liveSocket, type Ground, type Hello, type Here } from './api.ts';
import { mergeGround } from './ground.ts';
```

replaces the `api.ts` import; after `here = $state<Here | null>(null);` add

```ts
	/** What lies on your map (notes; stains with plan 5), merged from "ground" parts. */
	ground = $state<Ground>({ map: '' });
```

in `stop()`, after `this.hello = this.here = null;`, add `this.ground = { map: '' };`; replace
`} else if (m?.t === 'here') this.here = m;` with

```ts
			} else if (m?.t === 'here') {
				this.here = m;
				if (m.map !== this.ground.map) this.ground = { map: m.map }; // left the map: its things go
			} else if (m?.t === 'ground') this.ground = mergeGround(this.ground, this.here, m);
```

and in `ws.onclose`, after `this.here = null; // a brain restart: ...`, add `this.ground = { map: '' };`.

- [ ] **Step 6: Run the tests and the type check**

Run: `cd frontend && npm test && npm run check`
Expected: every test passes (the four new ones included); `svelte-check` reports 0 errors and 0 warnings.

- [ ] **Step 7: Commit**

```bash
git add frontend/src/lib/api.ts frontend/src/lib/ground.ts frontend/src/lib/ground.test.ts frontend/src/lib/live.svelte.ts
git commit -m "frontend: note types and calls, tiles on the screen, the live ground state"
```

### Task 4: The hold-A timer

**Files:**
- Create: `frontend/src/lib/hold.ts`
- Test: `frontend/src/lib/hold.test.ts`

**Interfaces:**
- Consumes: `type Button` (`input.ts`).
- Produces: `export const HOLD_MS = 700`; `export class HoldA { constructor(free: () => boolean, open: () => void); press(b: Button, down: boolean): void; cancel(): void }`. Task 11 feeds it every game button.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/hold.test.ts`:

```ts
// node --test (npm test): the hold-A timer that opens the note composer.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { HoldA, HOLD_MS } from './hold.ts';

test('hold A while free and still opens, once', (t) => {
	t.mock.timers.enable({ apis: ['setTimeout'] });
	let free = true;
	let opened = 0;
	const h = new HoldA(() => free, () => opened++);

	h.press('a', true);
	t.mock.timers.tick(HOLD_MS - 1);
	assert.equal(opened, 0);
	t.mock.timers.tick(1);
	assert.equal(opened, 1);
	h.press('a', false);

	h.press('a', true); // a tap
	t.mock.timers.tick(300);
	h.press('a', false);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);

	h.press('a', true); // A talked to someone: free went false mid-hold
	free = false;
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);
	h.press('a', false);

	h.press('a', true); // not free when pressed
	free = true;
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);
	h.press('a', false);
});

test('a direction held or pressed stops it', (t) => {
	t.mock.timers.enable({ apis: ['setTimeout'] });
	let opened = 0;
	const h = new HoldA(() => true, () => opened++);
	h.press('left', true);
	h.press('a', true);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 0);
	h.press('a', false);
	h.press('left', false);

	h.press('a', true);
	t.mock.timers.tick(200);
	h.press('down', true);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 0);
	h.press('down', false);
	h.press('b', true); // other buttons change nothing
	h.press('a', false);
	h.press('a', true);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);
});
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd frontend && node --test src/lib/hold.test.ts`
Expected: FAIL: `Cannot find module '.../src/lib/hold.ts'`.

- [ ] **Step 3: Write `hold.ts`**

Create `frontend/src/lib/hold.ts` (no TypeScript parameter properties: `node --test` strips types only):

```ts
// Holding A ~0.7 s while free and standing still opens the note composer (social spec, "The
// composer"). The press still reaches the game: if it talked to someone, free goes false and nothing
// opens.
import type { Button } from './input.ts';

export const HOLD_MS = 700;
const DIRS: Button[] = ['up', 'down', 'left', 'right'];

export class HoldA {
	#timer: ReturnType<typeof setTimeout> | undefined;
	#dirs = new Set<Button>();
	#free: () => boolean;
	#open: () => void;

	/** free: whether the Pib stands free in the overworld now; open: what a full hold does. */
	constructor(free: () => boolean, open: () => void) {
		this.#free = free;
		this.#open = open;
	}

	/** Every game button change, as the page sends it. */
	press(b: Button, down: boolean) {
		if (DIRS.includes(b)) {
			if (down) {
				this.#dirs.add(b);
				this.cancel(); // walking, not standing
			} else this.#dirs.delete(b);
			return;
		}
		if (b !== 'a') return;
		this.cancel();
		if (!down || this.#dirs.size || !this.#free()) return;
		this.#timer = setTimeout(() => {
			this.#timer = undefined;
			if (this.#free() && !this.#dirs.size) this.#open();
		}, HOLD_MS);
	}

	cancel() {
		clearTimeout(this.#timer);
		this.#timer = undefined;
	}
}
```

- [ ] **Step 4: Run the tests**

Run: `cd frontend && npm test && npm run check`
Expected: all pass; 0 errors, 0 warnings.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/hold.ts frontend/src/lib/hold.test.ts
git commit -m "frontend: holding A while free opens the note composer"
```

### Task 5: The notes service

**Files:**
- Create: `backend/migrations/0007_ground_notes.sql` (the next free number today; rename at merge if another plan took it)
- Create: `backend/internal/ground/notes.go`
- Test: `backend/internal/ground/notes_test.go`

**Interfaces:**
- Consumes: `gen3.Words`, `gen3.WordLists` (Task 1); `Service.Standing`, `On`, `WhoIs`, `Spot` (Task 2); `s.send`; `carts.Service.ForGame`, `Load`, `carts.ErrNotFound`, `carts.GameEmerald/GameRuby/GameSapphire`; `testkit.Postgres`.
- Produces: `var Phrases, Conjunctions, Things []string`; `const CatPokemon = "Pokémon", CatItems = "Items", CatMoves = "Moves", CatThings = "Things"`; `type Words struct { Phrases, Conjunctions []string; Words map[string][]string }` (JSON `phrases`, `conjunctions`, `words`); `type Draft struct { Phrase int; Cat, Word string; Conj, Phrase2 *int; Cat2, Word2, Scope string }` (JSON `phrase`, `cat`, `word`, `conj`, `phrase2`, `cat2`, `word2`, `scope`); `type Note struct { ID int64; X, Y int16; Scope, Side, Handle, Text string; At time.Time; Goods int; Good, Mine bool }` (JSON lower camel: `id`, `x`, `y`, `scope`, `side`, `handle`, `text`, `at`, `goods`, `good`, `mine`); `type NotesHere struct { T, Map string; Notes []Note }` (`t`, `map`, `notes`); errors `ErrBadNote`, `ErrNotStanding` ("stand somewhere first"), `ErrTaken`, `ErrNoNote`, `ErrOwnNote`, `ErrNotYours`; `func NewNotes(db *pgxpool.Pool, g *Service, c *carts.Service, perPib int, keep time.Duration) *Notes`; methods `Words(ctx) (Words, error)`, `Leave(ctx, pib int64, d Draft) (Note, error)`, `Good(ctx, pib, id int64) error`, `Remove(ctx, pib int64, admin bool, id int64) error`, `Enter(pib int64, key string)`; `func Render(phrase int, word string, conj *int, phrase2 int, word2 string) string`.

- [ ] **Step 1: Write the failing test**

Create `backend/internal/ground/notes_test.go`:

```go
package ground

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestRender(t *testing.T) {
	two := func(c int) *int { return &c }
	for _, c := range []struct {
		phrase  int
		word    string
		conj    *int
		phrase2 int
		word2   string
		want    string
	}{
		{0, "Team Magma", nil, 0, "", "Team Magma ahead"},
		{2, "Team Aqua", two(1), 8, "rain", "Beware of Team Aqua\nbut praise rain!"},
		{0, "Team Magma", two(2), 3, "diving", "Team Magma ahead\ntherefore try diving"},
		{3, "Surf", two(0), 0, "Kyogre", "Try Surf\nand then Kyogre ahead"},                // starts with the word: as written
		{2, "a trap", two(8), 13, "the rival", "Beware of a trap,\nDon't trust the rival"}, // "," keeps the capital
		{6, "Potion", two(3), 6, "Elixir", "If only I had Potion...\nor if only I had Elixir..."},
	} {
		if got := Render(c.phrase, c.word, c.conj, c.phrase2, c.word2); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

// inbox records every live message, by Pib.
type inbox struct {
	mu  sync.Mutex
	got map[int64][]any
}

func (i *inbox) send(pib int64, v any) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.got[pib] = append(i.got[pib], v)
}

// notes is the last "ground" notes message pib got.
func (i *inbox) notes(t *testing.T, pib int64) NotesHere {
	t.Helper()
	i.mu.Lock()
	defer i.mu.Unlock()
	for j := len(i.got[pib]) - 1; j >= 0; j-- {
		if m, ok := i.got[pib][j].(NotesHere); ok {
			return m
		}
	}
	t.Fatalf("no notes sent to %d", pib)
	return NotesHere{}
}

func TestNotes(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	pib := func(name string) int64 {
		var id int64
		if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES ($1, $1) RETURNING id", name+"@x.io").Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ana, jo, lu := pib("ana"), pib("jo"), pib("lu")
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	in := &inbox{got: map[int64][]any{}}
	s := New(in.send, cs)
	n := NewNotes(db, s, cs, 2, time.Hour)

	w, err := n.Words(ctx)
	if err != nil || len(w.Phrases) != 17 || len(w.Conjunctions) != 9 || len(w.Words[CatThings]) != 45 || len(w.Words[CatPokemon]) != 0 {
		t.Fatalf("words without a cartridge: %v %+v", err, w)
	}

	aqua := Draft{Phrase: 0, Cat: CatThings, Word: "Team Aqua", Scope: "public"}
	if _, err := n.Leave(ctx, ana, aqua); !errors.Is(err, ErrNotStanding) {
		t.Fatalf("no position: %v", err)
	}
	now := time.Now()
	s.Playing(ana, Who{"ANA", "magma", gen3.Ruby})
	s.Playing(jo, Who{"JO", "aqua", gen3.Emerald})
	s.Playing(lu, Who{"LU", "magma", gen3.Sapphire})
	s.move(ana, route101, now)
	s.move(jo, route101, now) // Emerald's Route 101 is the same map, the same tile
	s.move(lu, route101, now)

	for _, bad := range []Draft{
		{Phrase: 0, Cat: CatPokemon, Word: "Bulbasaur", Scope: "public"}, // no cartridge: no Pokémon yet
		{Phrase: 17, Cat: CatThings, Word: "rain", Scope: "public"},
		{Phrase: 0, Cat: CatThings, Word: "rain", Scope: "everyone"},
		{Phrase: 0, Cat: CatThings, Word: "rain", Scope: "public", Cat2: CatThings, Word2: "fog"}, // a second part without a conjunction
		{Phrase: 0, Cat: CatThings, Word: "rain", Scope: "public", Conj: new(int)},                // a conjunction without a second part
	} {
		if _, err := n.Leave(ctx, ana, bad); !errors.Is(err, ErrBadNote) {
			t.Errorf("%+v: %v", bad, err)
		}
	}

	note, err := n.Leave(ctx, ana, aqua)
	if err != nil || note.Text != "Team Aqua ahead" || note.X != 5 || note.Y != 7 || !note.Mine || note.Side != "magma" {
		t.Fatalf("leave: %v %+v", err, note)
	}
	if m := in.notes(t, jo); m.Map != "MAP_ROUTE101" || len(m.Notes) != 1 || m.Notes[0].Mine || m.Notes[0].Handle != "ANA" {
		t.Fatalf("JO sees %+v", m)
	}
	if _, err := n.Leave(ctx, jo, aqua); !errors.Is(err, ErrTaken) {
		t.Fatalf("a second public note on the tile: %v", err)
	}
	team := Draft{Phrase: 2, Cat: CatThings, Word: "a trap", Scope: "team"}
	if _, err := n.Leave(ctx, jo, team); err != nil {
		t.Fatalf("Aqua's team note: %v", err)
	}
	if _, err := n.Leave(ctx, lu, team); err != nil {
		t.Fatalf("Magma's team note on the same tile: %v", err)
	}
	if m := in.notes(t, ana); len(m.Notes) != 2 || m.Notes[1].Handle != "LU" {
		t.Fatalf("ANA reads Magma's notes only: %+v", m.Notes)
	}
	if m := in.notes(t, jo); len(m.Notes) != 2 || m.Notes[1].Handle != "JO" || m.Notes[1].Scope != "team" {
		t.Fatalf("JO reads Aqua's notes only: %+v", m.Notes)
	}

	// Good: not your own, once, never a team note you cannot read.
	if err := n.Good(ctx, ana, note.ID); !errors.Is(err, ErrOwnNote) {
		t.Fatalf("own note: %v", err)
	}
	for range 2 {
		if err := n.Good(ctx, jo, note.ID); err != nil {
			t.Fatal(err)
		}
	}
	if m := in.notes(t, jo); m.Notes[0].Goods != 1 || !m.Notes[0].Good {
		t.Fatalf("JO found it good once: %+v", m.Notes[0])
	}
	if m := in.notes(t, ana); m.Notes[0].Goods != 1 || m.Notes[0].Good {
		t.Fatalf("ANA sees the count: %+v", m.Notes[0])
	}
	joTeam := in.notes(t, jo).Notes[1].ID
	if err := n.Good(ctx, ana, joTeam); !errors.Is(err, ErrNoNote) {
		t.Fatalf("the other side's team note: %v", err)
	}

	// Not free (a text box, a menu): no note.
	busy := route101
	busy.X, busy.Free = 6, false
	s.move(ana, busy, now)
	if _, err := n.Leave(ctx, ana, aqua); !errors.Is(err, ErrNotStanding) {
		t.Fatalf("not free: %v", err)
	}

	// Remove: the author or an admin.
	if err := n.Remove(ctx, jo, false, note.ID); !errors.Is(err, ErrNotYours) {
		t.Fatalf("someone else's: %v", err)
	}
	if err := n.Remove(ctx, lu, true, note.ID); err != nil {
		t.Fatalf("admin: %v", err)
	}
	if m := in.notes(t, ana); len(m.Notes) != 1 {
		t.Fatalf("after the remove ANA reads %+v", m.Notes)
	}

	// The cap: ANA keeps her 2 newest.
	var ids []int64
	for x := int16(10); x < 13; x++ {
		at := route101
		at.X = x
		s.move(ana, at, now)
		nt, err := n.Leave(ctx, ana, aqua)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, nt.ID)
	}
	var kept []int64
	rows, _ := db.Query(ctx, "SELECT id FROM notes WHERE pib_id = $1 ORDER BY id", ana)
	for rows.Next() {
		var id int64
		_ = rows.Scan(&id)
		kept = append(kept, id)
	}
	if len(kept) != 2 || kept[0] != ids[1] || kept[1] != ids[2] {
		t.Fatalf("kept %v of %v", kept, ids)
	}

	// Expired: unread, and its tile is free again.
	if _, err := db.Exec(ctx, "UPDATE notes SET at = now() - interval '2 hours' WHERE id = $1", ids[2]); err != nil {
		t.Fatal(err)
	}
	n.Enter(jo, "MAP_ROUTE101")
	for _, v := range in.notes(t, jo).Notes {
		if v.ID == ids[2] {
			t.Fatal("an expired note is sent")
		}
	}
	at := route101
	at.X = 12
	s.move(jo, at, now)
	if _, err := n.Leave(ctx, jo, aqua); err != nil {
		t.Fatalf("on an expired note's tile: %v", err)
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 -run 'TestRender|TestNotes' ./internal/ground/`
Expected: FAIL to build: `undefined: Render`, `undefined: NewNotes`, `undefined: Draft`.

- [ ] **Step 3: Write the migration**

Create `backend/migrations/0007_ground_notes.sql`:

```sql
-- Notes left on tiles (social plan 4): a phrase and a word from the lists, rendered once. One public
-- note per tile, one team note per side per tile. handle: the author's tag when they wrote it.
CREATE TABLE notes (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pib_id bigint NOT NULL REFERENCES pibs (id),
    handle text NOT NULL,
    map    text NOT NULL,
    x      smallint NOT NULL,
    y      smallint NOT NULL,
    scope  text NOT NULL CHECK (scope IN ('public', 'team')),
    side   text NOT NULL CHECK (side IN ('magma', 'aqua')),
    text   text NOT NULL,
    at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX notes_public_tile ON notes (map, x, y) WHERE scope = 'public';
CREATE UNIQUE INDEX notes_team_tile ON notes (map, x, y, side) WHERE scope = 'team';
CREATE INDEX notes_map ON notes (map);
CREATE INDEX notes_pib ON notes (pib_id, id);
CREATE INDEX notes_at ON notes (at);

-- "Good": once per Pib per note, gone with the note.
CREATE TABLE note_goods (
    note_id bigint NOT NULL REFERENCES notes (id) ON DELETE CASCADE,
    pib_id  bigint NOT NULL REFERENCES pibs (id),
    PRIMARY KEY (note_id, pib_id)
);
```

- [ ] **Step 4: Write `notes.go`**

Create `backend/internal/ground/notes.go`:

```go
package ground

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// Phrases are what a note says; "____" is the word (social spec, "Notes").
var Phrases = []string{
	"____ ahead", "No ____ ahead", "Beware of ____", "Try ____", "Need ____", "Could this be ____?",
	"If only I had ____...", "Visions of ____...", "Praise ____!", "Time for ____", "Weakness: ____",
	"Didn't expect ____...", "Trust ____", "Don't trust ____", "Hold out for ____", "For ____!",
	"____ was here",
}

// Conjunctions join a note's two parts.
var Conjunctions = []string{"and then", "but", "therefore", "or", "in short", "by the way", "so to speak", "all the more", ","}

// Things are the words no cartridge names.
var Things = []string{
	"Team Magma", "Team Aqua", "the turf", "a held zone", "a contested zone",
	"the daily tick", "the weaker side", "the enemy", "an ally", "a defector",
	"a spy", "an ambush", "a trap", "a lie", "the truth",
	"a hidden item", "a shortcut", "a dead end", "tall grass", "a cave",
	"the sea", "surfing", "diving", "rain", "harsh sun",
	"a sandstorm", "falling ash", "fog", "a Secret Base", "Berries",
	"a Contest", "the Gym Leader", "the Elite Four", "the rival", "a strong foe",
	"a shiny", "a legend", "treasure", "healing", "running away",
	"revenge", "victory", "despair", "good luck", "AAAA",
}

// The word categories, in the composer's order.
const (
	CatPokemon = "Pokémon"
	CatItems   = "Items"
	CatMoves   = "Moves"
	CatThings  = "Things"
)

// Words is GET /notes/words: everything the composer picks from. The ROM lists are empty until a
// cartridge is uploaded.
type Words struct {
	Phrases      []string            `json:"phrases"`
	Conjunctions []string            `json:"conjunctions"`
	Words        map[string][]string `json:"words"`
}

// Draft is a note as the composer sends it: indexes into Phrases and Conjunctions, words by name.
// Conj, Phrase2, Cat2 and Word2 come together or not at all.
type Draft struct {
	Phrase  int    `json:"phrase"`
	Cat     string `json:"cat"`
	Word    string `json:"word"`
	Conj    *int   `json:"conj,omitempty"`
	Phrase2 *int   `json:"phrase2,omitempty"`
	Cat2    string `json:"cat2,omitempty"`
	Word2   string `json:"word2,omitempty"`
	Scope   string `json:"scope"` // "public" or "team"
}

// Note is one note as one Pib sees it.
type Note struct {
	ID     int64     `json:"id"`
	X      int16     `json:"x"`
	Y      int16     `json:"y"`
	Scope  string    `json:"scope"`
	Side   string    `json:"side"`
	Handle string    `json:"handle"`
	Text   string    `json:"text"` // one or two lines, split by "\n"
	At     time.Time `json:"at"`
	Goods  int       `json:"goods"`
	Good   bool      `json:"good"` // you found it good
	Mine   bool      `json:"mine"`
}

// NotesHere is the notes part of the live "ground" message: every note on map that the Pib reads.
// Other layers (plan 5's stains) send their own part under the same "t" and "map".
type NotesHere struct {
	T     string `json:"t"`
	Map   string `json:"map"`
	Notes []Note `json:"notes"`
}

var (
	ErrBadNote     = errors.New("that note is not made from the lists")
	ErrNotStanding = errors.New("stand somewhere first")
	ErrTaken       = errors.New("someone left a note on this spot already")
	ErrNoNote      = errors.New("no such note")
	ErrOwnNote     = errors.New("that is your own note")
	ErrNotYours    = errors.New("not your note")
)

// Notes are the notes Pibs leave on tiles: Postgres, pushed live to the Pibs on that map.
type Notes struct {
	db     *pgxpool.Pool
	g      *Service
	carts  *carts.Service
	perPib int
	keep   time.Duration

	wmu      sync.Mutex
	wordsSHA string // the cartridge the cached lists came from
	words    gen3.WordLists
}

// NewNotes keeps each Pib's perPib newest notes, each for keep. It sends through g's live sender and
// reads positions from g.
func NewNotes(db *pgxpool.Pool, g *Service, c *carts.Service, perPib int, keep time.Duration) *Notes {
	return &Notes{db: db, g: g, carts: c, perPib: perPib, keep: keep}
}

// Words gives the composer's lists. The ROM's come from one cartridge, Emerald's when there is one
// (its items are a superset), cut once per cartridge and kept in memory; none uploaded yet: empty
// lists, and the next ask looks again.
func (n *Notes) Words(ctx context.Context) (Words, error) {
	w := Words{Phrases: Phrases, Conjunctions: Conjunctions, Words: map[string][]string{
		CatPokemon: {}, CatItems: {}, CatMoves: {}, CatThings: Things,
	}}
	var c carts.Cartridge
	var err error
	for _, g := range []carts.Game{carts.GameEmerald, carts.GameRuby, carts.GameSapphire} {
		if c, err = n.carts.ForGame(ctx, g); !errors.Is(err, carts.ErrNotFound) {
			break
		}
	}
	if errors.Is(err, carts.ErrNotFound) {
		return w, nil
	}
	if err != nil {
		return w, err
	}
	n.wmu.Lock()
	defer n.wmu.Unlock()
	if n.wordsSHA != c.SHA1 {
		rom, err := n.carts.Load(ctx, c.ID)
		if err != nil {
			return w, err
		}
		l, ok := gen3.Words(rom)
		if !ok {
			return w, fmt.Errorf("cartridge %d: gen3 has no word table for it", c.ID)
		}
		n.wordsSHA, n.words = c.SHA1, l
	}
	w.Words[CatPokemon], w.Words[CatItems], w.Words[CatMoves] = n.words.Pokemon, n.words.Items, n.words.Moves
	return w, nil
}

// Render is a note's text: the phrase with its word; with a conjunction, a second line of it and
// the second phrase, lowercased unless it starts with the word. The "," conjunction ends the first
// line with a comma and starts the second as written. Indexes must be in range.
func Render(phrase int, word string, conj *int, phrase2 int, word2 string) string {
	first := strings.Replace(Phrases[phrase], "____", word, 1)
	if conj == nil {
		return first
	}
	second := strings.Replace(Phrases[phrase2], "____", word2, 1)
	if Conjunctions[*conj] == "," {
		return first + ",\n" + second
	}
	if !strings.HasPrefix(Phrases[phrase2], "____") {
		r, size := utf8.DecodeRuneInString(second)
		second = string(unicode.ToLower(r)) + second[size:]
	}
	return first + "\n" + Conjunctions[*conj] + " " + second
}

// check renders d after checking every index and word against the lists.
func (n *Notes) check(ctx context.Context, d Draft) (string, error) {
	w, err := n.Words(ctx)
	if err != nil {
		return "", err
	}
	ok := func(p int, cat, word string) bool {
		return p >= 0 && p < len(Phrases) && slices.Contains(w.Words[cat], word)
	}
	if !ok(d.Phrase, d.Cat, d.Word) || d.Scope != "public" && d.Scope != "team" {
		return "", ErrBadNote
	}
	if d.Conj == nil {
		if d.Phrase2 != nil || d.Cat2 != "" || d.Word2 != "" {
			return "", ErrBadNote
		}
		return Render(d.Phrase, d.Word, nil, 0, ""), nil
	}
	if *d.Conj < 0 || *d.Conj >= len(Conjunctions) || d.Phrase2 == nil || !ok(*d.Phrase2, d.Cat2, d.Word2) {
		return "", ErrBadNote
	}
	return Render(d.Phrase, d.Word, d.Conj, *d.Phrase2, d.Word2), nil
}

// Leave puts pib's note on the tile the brain last saw them stand free on. Expired notes go first
// (so they free their tiles), then the Pib's oldest past perPib.
func (n *Notes) Leave(ctx context.Context, pib int64, d Draft) (Note, error) {
	text, err := n.check(ctx, d)
	if err != nil {
		return Note{}, err
	}
	spot, ok := n.g.Standing(pib)
	if !ok || spot.Who.Side == "" {
		return Note{}, ErrNotStanding
	}
	maps := map[string]bool{spot.Map: true}
	note := Note{X: spot.X, Y: spot.Y, Scope: d.Scope, Side: spot.Who.Side, Handle: spot.Who.Handle, Text: text, Mine: true}
	err = pgx.BeginFunc(ctx, n.db, func(tx pgx.Tx) error {
		if err := gone(ctx, tx, maps, "DELETE FROM notes WHERE at < $1 RETURNING map", time.Now().Add(-n.keep)); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `INSERT INTO notes (pib_id, handle, map, x, y, scope, side, text) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, at`, pib, note.Handle, spot.Map, note.X, note.Y, note.Scope, note.Side, text).Scan(&note.ID, &note.At)
		if pgErr := (*pgconn.PgError)(nil); errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrTaken
		}
		if err != nil {
			return err
		}
		return gone(ctx, tx, maps, `DELETE FROM notes WHERE pib_id = $1 AND id NOT IN
			(SELECT id FROM notes WHERE pib_id = $1 ORDER BY id DESC LIMIT $2) RETURNING map`, pib, n.perPib)
	})
	if err != nil {
		return Note{}, err
	}
	for m := range maps {
		n.push(m)
	}
	return note, nil
}

// gone runs a DELETE … RETURNING map and adds the maps it touched.
func gone(ctx context.Context, tx pgx.Tx, maps map[string]bool, sql string, args ...any) error {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	ms, err := pgx.CollectRows(rows, pgx.RowTo[string])
	for _, m := range ms {
		maps[m] = true
	}
	return err
}

// Good marks someone else's note good, once (again changes nothing). A team note of the other side
// is not there for you.
func (n *Notes) Good(ctx context.Context, pib, id int64) error {
	var author int64
	var scope, side, key string
	err := n.db.QueryRow(ctx, "SELECT pib_id, scope, side, map FROM notes WHERE id = $1 AND at >= $2", id, time.Now().Add(-n.keep)).
		Scan(&author, &scope, &side, &key)
	who, _ := n.g.WhoIs(pib)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && scope == "team" && side != who.Side {
		return ErrNoNote
	}
	if err != nil {
		return err
	}
	if author == pib {
		return ErrOwnNote
	}
	if _, err := n.db.Exec(ctx, "INSERT INTO note_goods (note_id, pib_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", id, pib); err != nil {
		return err
	}
	n.push(key)
	return nil
}

// Remove deletes a note: its author's, or any by an admin.
func (n *Notes) Remove(ctx context.Context, pib int64, admin bool, id int64) error {
	var author int64
	var key string
	err := n.db.QueryRow(ctx, "SELECT pib_id, map FROM notes WHERE id = $1", id).Scan(&author, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoNote
	}
	if err != nil {
		return err
	}
	if author != pib && !admin {
		return ErrNotYours
	}
	if _, err := n.db.Exec(ctx, "DELETE FROM notes WHERE id = $1", id); err != nil {
		return err
	}
	n.push(key)
	return nil
}

// Enter sends pib the notes on key (ground's OnEnter hook).
func (n *Notes) Enter(pib int64, key string) {
	if who, ok := n.g.WhoIs(pib); ok {
		n.send(key, map[int64]Who{pib: who})
	}
}

// push sends every Pib on key its notes there.
func (n *Notes) push(key string) { n.send(key, n.g.On(key)) }

// send gives each of to the notes on key that they read. Errors are logged: the next change or map
// entry sends them again.
func (n *Notes) send(key string, to map[int64]Who) {
	if len(to) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type row struct {
		Note
		pib   int64
		goods []int64
	}
	rows, err := n.db.Query(ctx, `SELECT n.id, n.pib_id, n.x, n.y, n.scope, n.side, n.handle, n.text, n.at,
			coalesce(array_agg(g.pib_id) FILTER (WHERE g.pib_id IS NOT NULL), '{}')
		FROM notes n LEFT JOIN note_goods g ON g.note_id = n.id
		WHERE n.map = $1 AND n.at >= $2 GROUP BY n.id ORDER BY n.id`, key, time.Now().Add(-n.keep))
	if err != nil {
		slog.Error("notes not sent", "map", key, "err", err)
		return
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		err := r.Scan(&x.ID, &x.pib, &x.X, &x.Y, &x.Scope, &x.Side, &x.Handle, &x.Text, &x.At, &x.goods)
		return x, err
	})
	if err != nil {
		slog.Error("notes not sent", "map", key, "err", err)
		return
	}
	for pib, who := range to {
		msg := NotesHere{T: "ground", Map: key, Notes: []Note{}}
		for _, r := range all {
			if r.Scope == "team" && r.Side != who.Side {
				continue
			}
			v := r.Note
			v.Goods, v.Good, v.Mine = len(r.goods), slices.Contains(r.goods, pib), r.pib == pib
			msg.Notes = append(msg.Notes, v)
		}
		n.g.send(pib, msg)
	}
}
```

- [ ] **Step 5: Run the tests**

Run: `cd backend && gofmt -l ./internal/ground && go vet ./internal/ground && go test -count=1 ./internal/ground/`
Expected: PASS (Docker running: the test starts Postgres in a container).

- [ ] **Step 6: Commit**

```bash
git add backend/migrations/0007_ground_notes.sql backend/internal/ground/notes.go backend/internal/ground/notes_test.go
git commit -m "ground: notes on tiles, Good, remove, pushed to the map"
```

### Task 6: The composer's step machine

**Files:**
- Create: `frontend/src/lib/notes.ts`
- Test: `frontend/src/lib/notes.test.ts`

**Interfaces:**
- Consumes: `type NoteDraft`, `type NoteWords` (`api.ts`, Task 3).
- Produces: `CATS`, `type Cat`, `type Step`, `PAGE = 8`, `type Composer`, `type Action = 'up' | 'down' | 'left' | 'right' | 'pageUp' | 'pageDown' | 'l' | 'r' | 'choose' | 'back' | 'close'`; `start(): Composer`; `isWordStep(c)`; `filterWords(list, q)`; `options(c, w): string[]`; `render(w, phrase, word, conj, phrase2, word2): string` (mirrors `ground.Render`); `preview(c, w): string`; `draft(c): NoteDraft`; `choose(c, w)`; `back(c, w)`; `jump(list, cursor, dir)`; `act(c, w, a): Composer | 'leave' | null`. Task 9 uses `act`, `draft`, `isWordStep`, `options`, `preview`, `start`.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/notes.test.ts`:

```ts
// node --test (npm test): the composer's step machine, its preview and type-ahead.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { act, draft, filterWords, jump, preview, render, start, type Composer } from './notes.ts';
import type { NoteWords } from './api.ts';

const w: NoteWords = {
	phrases: ['____ ahead', 'No ____ ahead', 'Beware of ____', 'Try ____', 'Praise ____!'],
	conjunctions: ['and then', 'but', ','],
	words: { Pokémon: ['Bulbasaur', 'Ivysaur', 'Kyogre'], Items: ['Poké Ball', 'Potion', 'PP Up', 'Rare Candy'], Moves: [], Things: ['rain', 'Team Aqua', 'Team Magma'] }
};

/** Runs actions from c, failing on a close or a leave. */
function run(c: Composer, ...as: Parameters<typeof act>[2][]): Composer {
	for (const a of as) {
		const next = act(c, w, a);
		assert.ok(next && next !== 'leave', `${a} at ${c.step} ended the composer`);
		c = next;
	}
	return c;
}

test('render matches the brain', () => {
	assert.equal(render(w, 0, 'Team Magma', null, 0, ''), 'Team Magma ahead');
	assert.equal(render(w, 2, 'Team Aqua', 1, 4, 'rain'), 'Beware of Team Aqua\nbut praise rain!');
	assert.equal(render(w, 3, 'Surf', 0, 0, 'Kyogre'), 'Try Surf\nand then Kyogre ahead'); // starts with the word
	assert.equal(render(w, 2, 'a trap', 2, 1, 'rain'), 'Beware of a trap,\nNo rain ahead'); // "," keeps the capital
});

test('one part: phrase, category, word, Done, preview, Leave', () => {
	let c = run(start(), 'down', 'down', 'choose'); // Beware of ____
	assert.equal(c.step, 'cat');
	assert.equal(preview(c, w), 'Beware of …');
	c = run(c, 'down', 'down', 'down', 'choose'); // Things
	assert.equal(c.step, 'word');
	c = run(c, 'down');
	assert.equal(preview(c, w), 'Beware of Team Aqua'); // the highlighted word shows
	c = run(c, 'choose');
	assert.equal(c.step, 'more');
	c = run(c, 'choose'); // Done
	assert.equal(c.step, 'preview');
	c = run(c, 'right');
	assert.equal(c.scope, 'team');
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Things', word: 'Team Aqua', scope: 'team' });
	assert.equal(act(c, w, 'choose'), 'leave');
});

test('two parts, and back through every step', () => {
	let c = run(start(), 'choose', 'down', 'choose', 'pageDown', 'choose'); // ____ ahead, Items, Rare Candy (the last)
	assert.equal(c.word, 'Rare Candy');
	c = run(c, 'down', 'down', 'choose'); // but
	assert.equal(c.step, 'phrase2');
	assert.equal(preview(c, w), 'Rare Candy ahead\nbut … ahead'); // the highlighted phrase shows
	c = run(c, 'pageDown', 'choose', 'pageDown', 'choose', 'choose'); // Praise ____!, Things, rain
	assert.equal(c.step, 'preview');
	assert.equal(preview(c, w), 'Rare Candy ahead\nbut praise rain!');
	assert.deepEqual(draft(c), { phrase: 0, cat: 'Items', word: 'Rare Candy', conj: 1, phrase2: 4, cat2: 'Things', word2: 'rain', scope: 'public' });
	const steps = [];
	for (;;) {
		const b = act(c, w, 'back');
		if (b === null) break;
		c = b as Composer;
		steps.push(`${c.step}@${c.cursor}`);
	}
	// Each step back lands on what was picked there.
	assert.deepEqual(steps, ['word2@0', 'cat2@3', 'phrase2@4', 'more@2', 'word@3', 'cat@1', 'phrase@0']);
});

test('preview Back and an empty list', () => {
	let c = run(start(), 'choose', 'down', 'down', 'choose'); // Moves: no words yet
	assert.equal(c.step, 'word');
	assert.equal(act(c, w, 'choose'), c); // nothing to pick
	c = run(start(), 'choose', 'pageDown', 'choose', 'choose', 'choose', 'down'); // Things, rain, Done, then Back
	assert.equal(run(c, 'choose').step, 'more');
});

test('type-ahead: substring, case and accents blind; L and R jump by initial', () => {
	assert.deepEqual(filterWords(w.words.Items, 'poke'), ['Poké Ball']);
	assert.deepEqual(filterWords(w.words.Items, ' P '), ['Poké Ball', 'Potion', 'PP Up']);
	assert.deepEqual(filterWords(w.words.Items, ''), w.words.Items);
	const list = ['Abra', 'Aron', 'Bagon', 'Beldum', 'Cacnea'];
	assert.equal(jump(list, 0, 1), 2);
	assert.equal(jump(list, 2, 1), 4);
	assert.equal(jump(list, 4, 1), 4); // the last letter
	assert.equal(jump(list, 4, -1), 2); // the start of the B's
	assert.equal(jump(list, 3, -1), 0);
	let c = run(start(), 'choose', 'choose'); // ____ ahead, Pokémon
	c = run({ ...c, filter: 'saur' }, 'down');
	assert.equal(preview(c, w), 'Ivysaur ahead');
	c = run({ ...c, filter: '', cursor: 0 }, 'r');
	assert.equal(c.cursor, 1); // B to I
	assert.equal(run(start(), 'r').cursor, 4); // off the word steps R pages (8 lines, clamped)
});

test('close', () => {
	assert.equal(act(start(), w, 'back'), null); // back at the first step
	assert.equal(act(run(start(), 'choose'), w, 'close'), null);
});
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd frontend && node --test src/lib/notes.test.ts`
Expected: FAIL: `Cannot find module '.../src/lib/notes.ts'`.

- [ ] **Step 3: Write `notes.ts`**

Create `frontend/src/lib/notes.ts`:

```ts
// The note composer's step machine (social spec, "The composer"): one list at a time, a preview line
// on top. Pure, so node --test checks it; Composer.svelte draws it and feeds it keys.
import type { NoteDraft, NoteWords } from './api.ts';

export const CATS = ['Pokémon', 'Items', 'Moves', 'Things'] as const;
export type Cat = (typeof CATS)[number];
export type Step = 'phrase' | 'cat' | 'word' | 'more' | 'phrase2' | 'cat2' | 'word2' | 'preview';
const ORDER: Step[] = ['phrase', 'cat', 'word', 'more', 'phrase2', 'cat2', 'word2', 'preview'];
/** Lines a page moves (PgUp/PgDn, L/R off the word steps). */
export const PAGE = 8;

export type Composer = {
	step: Step;
	cursor: number; // in the step's list
	filter: string; // type-ahead, on the word steps
	phrase: number;
	cat: Cat;
	word: string;
	conj: number | null; // null: one part
	phrase2: number;
	cat2: Cat;
	word2: string;
	scope: 'public' | 'team';
};

export type Action = 'up' | 'down' | 'left' | 'right' | 'pageUp' | 'pageDown' | 'l' | 'r' | 'choose' | 'back' | 'close';

export const start = (): Composer => ({
	step: 'phrase',
	cursor: 0,
	filter: '',
	phrase: 0,
	cat: 'Pokémon',
	word: '',
	conj: null,
	phrase2: 0,
	cat2: 'Pokémon',
	word2: '',
	scope: 'public'
});

export const isWordStep = (c: Composer) => c.step === 'word' || c.step === 'word2';
const past = (c: Composer, s: Step) => ORDER.indexOf(c.step) > ORDER.indexOf(s);

/** Case- and accent-blind: "poke" finds "Poké Ball". */
const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
export const filterWords = (list: string[], q: string) => (q.trim() ? list.filter((w) => fold(w).includes(fold(q.trim()))) : list);

/** What the step lists. */
export function options(c: Composer, w: NoteWords): string[] {
	switch (c.step) {
		case 'phrase':
		case 'phrase2':
			return w.phrases;
		case 'cat':
		case 'cat2':
			return [...CATS];
		case 'word':
			return filterWords(w.words[c.cat] ?? [], c.filter);
		case 'word2':
			return filterWords(w.words[c.cat2] ?? [], c.filter);
		case 'more':
			return ['Done', ...w.conjunctions];
		case 'preview':
			return ['Leave', 'Back'];
	}
}

/** The note's text, as the brain renders it (ground.Render): a second part goes on its own line after
 * the conjunction, lowercased unless it starts with the word; "," ends the first line instead. */
export function render(w: NoteWords, phrase: number, word: string, conj: number | null, phrase2: number, word2: string): string {
	const first = w.phrases[phrase].replace('____', word);
	if (conj === null) return first;
	const second = w.phrases[phrase2].replace('____', word2);
	if (w.conjunctions[conj] === ',') return `${first},\n${second}`;
	const lower = w.phrases[phrase2].startsWith('____') ? second : second.charAt(0).toLowerCase() + second.slice(1);
	return `${first}\n${w.conjunctions[conj]} ${lower}`;
}

/** The preview line: what is chosen so far, the highlighted entry of the current list, "…" for a word
 * still to pick. */
export function preview(c: Composer, w: NoteWords): string {
	const lit = options(c, w)[c.cursor];
	const phrase = c.step === 'phrase' ? c.cursor : c.phrase;
	const word = past(c, 'word') ? c.word : c.step === 'word' && lit ? lit : '…';
	const conj = past(c, 'more') ? c.conj : c.step === 'more' && c.cursor > 0 ? c.cursor - 1 : null;
	const phrase2 = c.step === 'phrase2' ? c.cursor : c.phrase2;
	const word2 = past(c, 'word2') ? c.word2 : c.step === 'word2' && lit ? lit : '…';
	return render(w, phrase, word, conj, phrase2, word2);
}

/** The note to send. */
export function draft(c: Composer): NoteDraft {
	const d: NoteDraft = { phrase: c.phrase, cat: c.cat, word: c.word, scope: c.scope };
	if (c.conj !== null) Object.assign(d, { conj: c.conj, phrase2: c.phrase2, cat2: c.cat2, word2: c.word2 });
	return d;
}

const to = (c: Composer, step: Step, cursor = 0): Composer => ({ ...c, step, cursor: Math.max(0, cursor), filter: '' });

/** Picks the highlighted entry; 'leave' on Leave. */
export function choose(c: Composer, w: NoteWords): Composer | 'leave' {
	const lit = options(c, w)[c.cursor];
	if (lit === undefined) return c; // an empty list: nothing to pick
	switch (c.step) {
		case 'phrase':
			return to({ ...c, phrase: c.cursor }, 'cat', CATS.indexOf(c.cat));
		case 'cat':
			return to({ ...c, cat: CATS[c.cursor] }, 'word');
		case 'word':
			return to({ ...c, word: lit }, 'more');
		case 'more':
			return c.cursor === 0 ? to({ ...c, conj: null }, 'preview') : to({ ...c, conj: c.cursor - 1 }, 'phrase2', c.phrase2);
		case 'phrase2':
			return to({ ...c, phrase2: c.cursor }, 'cat2', CATS.indexOf(c.cat2));
		case 'cat2':
			return to({ ...c, cat2: CATS[c.cursor] }, 'word2');
		case 'word2':
			return to({ ...c, word2: lit }, 'preview');
		case 'preview':
			return c.cursor === 0 ? 'leave' : back(c, w)!;
	}
}

/** One step back, the cursor on what was picked there; null closes (back at the first step). */
export function back(c: Composer, w: NoteWords): Composer | null {
	switch (c.step) {
		case 'phrase':
			return null;
		case 'cat':
			return to(c, 'phrase', c.phrase);
		case 'word':
			return to(c, 'cat', CATS.indexOf(c.cat));
		case 'more':
			return to(c, 'word', (w.words[c.cat] ?? []).indexOf(c.word));
		case 'phrase2':
			return to(c, 'more', (c.conj ?? -1) + 1);
		case 'cat2':
			return to(c, 'phrase2', c.phrase2);
		case 'word2':
			return to(c, 'cat2', CATS.indexOf(c.cat2));
		case 'preview':
			return c.conj === null ? to(c, 'more') : to(c, 'word2', (w.words[c.cat2] ?? []).indexOf(c.word2));
	}
}

/** The next (dir 1) or previous (-1) entry whose initial letter differs from the highlighted one. */
export function jump(list: string[], cursor: number, dir: 1 | -1): number {
	const initial = (i: number) => fold(list[i] ?? '').charAt(0);
	const here = initial(cursor);
	let i = cursor;
	while (i + dir >= 0 && i + dir < list.length) {
		i += dir;
		if (initial(i) !== here) {
			if (dir < 0) while (i > 0 && initial(i - 1) === initial(i)) i--; // the start of that letter
			return i;
		}
	}
	return cursor;
}

/** One key or button. null closes; 'leave' sends the note. */
export function act(c: Composer, w: NoteWords, a: Action): Composer | 'leave' | null {
	const n = options(c, w).length;
	const at = (i: number) => ({ ...c, cursor: Math.min(Math.max(0, n - 1), Math.max(0, i)) });
	switch (a) {
		case 'up':
			return at(c.cursor - 1);
		case 'down':
			return at(c.cursor + 1);
		case 'pageUp':
			return at(c.cursor - PAGE);
		case 'pageDown':
			return at(c.cursor + PAGE);
		case 'l':
		case 'r':
			if (isWordStep(c)) return at(jump(options(c, w), c.cursor, a === 'r' ? 1 : -1));
			return at(c.cursor + (a === 'r' ? PAGE : -PAGE));
		case 'left':
		case 'right':
			return c.step === 'preview' ? { ...c, scope: a === 'left' ? 'public' : 'team' } : c;
		case 'choose':
			return choose(c, w);
		case 'back':
			return back(c, w);
		case 'close':
			return null;
	}
}
```

- [ ] **Step 4: Run the tests**

Run: `cd frontend && npm test && npm run check`
Expected: all pass; 0 errors, 0 warnings.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/notes.ts frontend/src/lib/notes.test.ts
git commit -m "frontend: the note composer's step machine"
```

### Task 7: Note glows, the box and the note entry

**Files:**
- Create: `frontend/src/lib/NoteGlows.svelte`
- Create: `frontend/src/lib/GroundBox.svelte`
- Create: `frontend/src/lib/NoteEntry.svelte`

**Interfaces:**
- Consumes: `live.here`, `live.ground` (Task 3); `tileAt`, `ago` (Task 3); `goodNote`, `removeNote`, `NoteView` (Task 3); `SCREEN_W`, `SCREEN_H` (`ghosts.ts`); `type Button` (`input.ts`); the `.win` class (`app.css`).
- Produces: `<NoteGlows />` (no props); `<GroundBox bind:focused children>` with `export function button(b: Button)`; `<NoteEntry note={NoteView} admin={boolean} />`. The box contract for plan 5 is in "Interfaces for plan 5" above. Its text sizes come from `cqw` of `.screen`, which Task 11 makes a container.

These are drawn, not computed: the check is `svelte-check`; Task 12 looks at them on the screen.

- [ ] **Step 1: Write `NoteGlows.svelte`**

Create `frontend/src/lib/NoteGlows.svelte`:

```svelte
<script lang="ts">
	// Notes on the ground, under the ghosts (social spec, "On the screen"): a glow on each note's tile,
	// public notes in --contested, team notes in their side's colour, pulsing. Hidden with your own
	// overlay while the overworld is not running.
	import { live } from '#lib/live.svelte.ts';
	import { tileAt } from '#lib/ground.ts';
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const glows = $derived.by(() => {
		const you = live.here?.you;
		if (!you?.ow) return [];
		return (live.ground.notes ?? []).flatMap((n) => {
			const t = tileAt(n.x - you.x, n.y - you.y);
			return t ? [{ id: n.id, ...t, colour: n.scope === 'team' ? n.side : 'public' }] : [];
		});
	});
</script>

<div class="layer" aria-hidden="true">
	{#each glows as g (g.id)}
		<span class="glow {g.colour}" style:left="{(g.x / SCREEN_W) * 100}%" style:top="{(g.y / SCREEN_H) * 100}%"></span>
	{/each}
</div>

<style>
	.layer {
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	/* 16x16 on its tile: a 6 px core fading out to the tile edge. */
	.glow {
		--c: var(--contested);
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
		background: radial-gradient(closest-side, var(--c) 37.5%, transparent 100%);
		animation: pulse 2s ease-in-out infinite alternate;
	}
	.glow.magma {
		--c: var(--magma);
	}
	.glow.aqua {
		--c: var(--aqua);
	}
	@keyframes pulse {
		from {
			opacity: 0.5;
		}
		to {
			opacity: 0.9;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.glow {
			animation: none;
			opacity: 0.9;
		}
	}
</style>
```

- [ ] **Step 2: Write `GroundBox.svelte`**

Create `frontend/src/lib/GroundBox.svelte`:

```svelte
<script lang="ts">
	// The box over the bottom 48 px of the screen while you stand free on a tile with something on it
	// (social spec, "The box"): one entry per thing, each its own component passed as children (notes;
	// stains in social plan 5). The game keeps its keys until R moves focus in: then the d-pad walks
	// every enabled button inside, in page order, A presses it, B or R give the keys back. Mouse and
	// touch press the buttons directly, without taking focus from the game.
	import type { Snippet } from 'svelte';
	import type { Button } from '#lib/input.ts';

	let { focused = $bindable(false), children }: { focused: boolean; children: Snippet } = $props();
	let box: HTMLElement;
	let at = $state(0);

	const buttons = () => [...box.querySelectorAll<HTMLButtonElement>('button:not(:disabled)')];

	/** A game button while focused (the page routes them here). */
	export function button(b: Button) {
		const bs = buttons();
		if (b === 'up' || b === 'left') at = Math.max(0, at - 1);
		else if (b === 'down' || b === 'right') at = Math.min(bs.length - 1, at + 1);
		else if (b === 'a') bs[at]?.click();
		else if (b === 'b' || b === 'r') focused = false;
	}

	// The cursor: a class on the chosen button, set again whenever focus or the choice moves.
	$effect(() => {
		const bs = buttons();
		if (at >= bs.length) at = Math.max(0, bs.length - 1);
		bs.forEach((el, i) => el.classList.toggle('cursor', focused && i === at));
	});
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<section class="box win" class:focused bind:this={box} aria-label="On this spot" onmousedown={(e) => e.preventDefault()}>
	{@render children()}
	<p class="hint">{focused ? 'B: back to the game' : 'R: choose'}</p>
</section>

<style>
	.box {
		--px: calc(100cqw / 240);
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		height: calc(48 / 160 * 100%);
		box-sizing: border-box;
		overflow-y: auto;
		border-width: 8px;
		border-image-width: 8px;
		background: #f8f8f8;
		font-size: max(11px, calc(7 * var(--px)));
		line-height: 1.3;
	}
	.box :global(.entry + .entry) {
		margin-top: 4px;
		padding-top: 4px;
		border-top: 1px solid #d0d0d0;
	}
	.box :global(button) {
		padding: 0 6px;
		border: 1px solid #303030;
		border-radius: 4px;
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}
	.box :global(button.cursor) {
		background: #f8e8a8;
		outline: 2px solid #303030;
	}
	.hint {
		margin: 2px 0 0;
		font-family: var(--font-label);
		font-size: 0.8em;
		text-align: right;
		opacity: 0.7;
	}
</style>
```

- [ ] **Step 3: Write `NoteEntry.svelte`**

Create `frontend/src/lib/NoteEntry.svelte`:

```svelte
<script lang="ts">
	// A note in the box (social spec, "The box"): its lines, who and when, Good and Remove.
	import { goodNote, removeNote, type NoteView } from '#lib/api.ts';
	import { ago } from '#lib/ground.ts';

	let { note, admin }: { note: NoteView; admin: boolean } = $props();
	let error = $state('');

	// The live socket brings the change; only a refusal shows here.
	const run = (f: () => Promise<void>) => () => {
		error = '';
		f().catch((e) => (error = e.message));
	};
</script>

<article class="entry {note.scope} {note.side}">
	<p class="text">{note.text}</p>
	<p class="by">
		— <span class="handle">{note.handle}</span> · {ago(note.at)}{#if note.scope === 'team'} · team{/if} · {note.goods} found it good
	</p>
	<p class="acts">
		{#if !note.mine}
			{#if note.good}<span>You found it good</span>{:else}<button onclick={run(() => goodNote(note.id))}>Good</button>{/if}
		{/if}
		{#if note.mine || admin}<button onclick={run(() => removeNote(note.id))}>Remove</button>{/if}
		{#if error}<span class="error" role="alert">{error}</span>{/if}
	</p>
</article>

<style>
	p {
		margin: 0;
	}
	.text {
		white-space: pre-line;
		font-family: var(--font-num);
		font-size: 1.15em;
	}
	.by {
		font-size: 0.85em;
		opacity: 0.8;
	}
	.handle {
		text-transform: uppercase;
	}
	.acts {
		display: flex;
		gap: 6px;
		align-items: center;
		margin-top: 2px;
	}
	.team.magma .text {
		color: var(--magma-shade);
	}
	.team.aqua .text {
		color: var(--aqua-shade);
	}
	.error {
		color: var(--alert);
	}
</style>
```

- [ ] **Step 4: Type-check**

Run: `cd frontend && npm run check && npm test`
Expected: 0 errors, 0 warnings; tests pass.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/NoteGlows.svelte frontend/src/lib/GroundBox.svelte frontend/src/lib/NoteEntry.svelte
git commit -m "frontend: note glows on tiles, the box on your tile, a note entry"
```

### Task 8: Notes over HTTP

**Files:**
- Modify: `backend/internal/ground/http.go`
- Test: `backend/internal/ground/notes_http_test.go`

**Interfaces:**
- Consumes: `Notes` and its methods, the errors, `Draft`, `Words`, `Note` (Task 5); `web.JSON`, `web.Error`, `web.Decode`; `Service.Playing`, `Move` (plan 1).
- Produces: `type Handlers struct { S *Service; N *Notes; PibOf func(context.Context) int64; Admin func(context.Context) bool }`; handlers `NoteWords`, `LeaveNote` (201 + `Note`), `GoodNote` (204), `RemoveNote` (204). Status mapping: `ErrBadNote` and a bad body 400; `ErrNotStanding`, `ErrTaken` 409; `ErrOwnNote`, `ErrNotYours` 403; `ErrNoNote` and a non-numeric id 404; anything else 500 "something went wrong" (logged).

- [ ] **Step 1: Write the failing test**

Create `backend/internal/ground/notes_http_test.go`:

```go
package ground_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

type pibKey struct{}

func TestNoteRoutes(t *testing.T) {
	ctx := context.Background()
	db := testkit.Postgres(t)
	var ana, jo int64
	for _, p := range []*int64{&ana, &jo} {
		if err := db.QueryRow(ctx, "INSERT INTO pibs (email, name) VALUES (gen_random_uuid() || '@x.io', 'x') RETURNING id").Scan(p); err != nil {
			t.Fatal(err)
		}
	}
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	g := ground.New(func(int64, any) {}, cs)
	h := ground.Handlers{S: g, N: ground.NewNotes(db, g, cs, 30, time.Hour),
		PibOf: func(ctx context.Context) int64 { return ctx.Value(pibKey{}).(int64) },
		Admin: func(context.Context) bool { return false }}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes/words", h.NoteWords)
	mux.HandleFunc("POST /notes", h.LeaveNote)
	mux.HandleFunc("DELETE /notes/{id}", h.RemoveNote)
	mux.HandleFunc("POST /notes/{id}/good", h.GoodNote)
	do := func(pib int64, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), pibKey{}, pib)))
		return rec
	}

	rec := do(ana, "GET", "/notes/words", "")
	var w ground.Words
	if rec.Code != http.StatusOK || json.NewDecoder(rec.Body).Decode(&w) != nil || len(w.Words["Things"]) != 45 {
		t.Fatalf("words: %d %+v", rec.Code, w)
	}
	note := `{"phrase": 8, "cat": "Things", "word": "rain", "scope": "public"}`
	for _, c := range []struct {
		pib    int64
		method string
		path   string
		body   string
		want   int
	}{
		{ana, "POST", "/notes", note, http.StatusConflict},                            // not standing anywhere
		{ana, "POST", "/notes", `{"phrase": 8, "words": "x"}`, http.StatusBadRequest}, // unknown field
		{ana, "POST", "/notes", `{"phrase": 8, "cat": "Things", "word": "lava", "scope": "public"}`, http.StatusBadRequest},
		{ana, "POST", "/notes/x/good", "", http.StatusNotFound},
		{ana, "DELETE", "/notes/99", "", http.StatusNotFound},
	} {
		if rec := do(c.pib, c.method, c.path, c.body); rec.Code != c.want {
			t.Errorf("%s %s %s: %d, want %d (%s)", c.method, c.path, c.body, rec.Code, c.want, rec.Body)
		}
	}

	g.Playing(ana, ground.Who{Handle: "ANA", Side: "magma", Game: gen3.Ruby})
	g.Move(ana, gen3.Where{Num: 16, X: 3, Y: 4, OW: true, Free: true})
	rec = do(ana, "POST", "/notes", note)
	var left ground.Note
	if rec.Code != http.StatusCreated || json.NewDecoder(rec.Body).Decode(&left) != nil || left.Text != "Praise rain!" {
		t.Fatalf("leave: %d %+v", rec.Code, left)
	}
	id := "/notes/" + strconv.FormatInt(left.ID, 10)
	for _, c := range []struct {
		pib    int64
		method string
		path   string
		want   int
	}{
		{ana, "POST", id + "/good", http.StatusForbidden}, // your own
		{jo, "POST", id + "/good", http.StatusNoContent},
		{jo, "DELETE", id, http.StatusForbidden}, // not yours, not an admin
		{ana, "DELETE", id, http.StatusNoContent},
	} {
		if rec := do(c.pib, c.method, c.path, ""); rec.Code != c.want {
			t.Errorf("%s %s: %d, want %d (%s)", c.method, c.path, rec.Code, c.want, rec.Body)
		}
	}
	if rec := do(ana, "POST", "/notes", note); rec.Code != http.StatusCreated {
		t.Fatalf("again after the remove: %d", rec.Code)
	}
	if rec := do(ana, "POST", "/notes", note); rec.Code != http.StatusConflict {
		t.Fatalf("a taken tile: %d", rec.Code)
	}

	// With ROMs: the lists come from the cartridges, Emerald's when there is one.
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	if len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files: ROM words not checked")
	}
	emerald := false
	for _, p := range paths {
		rom, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		c, err := cs.Upload(ctx, rom)
		if errors.Is(err, carts.ErrUnsupported) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		emerald = emerald || c.Game == carts.GameEmerald
	}
	rec = do(ana, "GET", "/notes/words", "")
	w = ground.Words{}
	if rec.Code != http.StatusOK || json.NewDecoder(rec.Body).Decode(&w) != nil || len(w.Words["Pokémon"]) != 386 || len(w.Words["Moves"]) != 354 {
		t.Fatalf("ROM words: %d", rec.Code)
	}
	if emerald != slices.Contains(w.Words["Items"], "Magma Emblem") {
		t.Fatalf("Emerald uploaded %v, its items %v", emerald, w.Words["Items"])
	}
	if rec := do(ana, "POST", "/notes", `{"phrase": 0, "cat": "Pokémon", "word": "Kyogre", "conj": 8, "phrase2": 3, "cat2": "Moves", "word2": "Surf", "scope": "team"}`); rec.Code != http.StatusCreated ||
		!strings.Contains(rec.Body.String(), `"Kyogre ahead,\nTry Surf"`) {
		t.Fatalf("a ROM-word note: %d %s", rec.Code, rec.Body)
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `cd backend && go test -count=1 -run TestNoteRoutes ./internal/ground/`
Expected: FAIL to build: `unknown field N in struct literal of type ground.Handlers`, `h.NoteWords undefined`.

- [ ] **Step 3: Implement**

In `backend/internal/ground/http.go`, add `"context"` and `"strconv"` to the imports and replace

```go
// Handlers serve ground's HTTP side. Their URLs and guards are in app/routes.go.
type Handlers struct{ S *Service }
```

with

```go
// Handlers serve ground's HTTP side. Their URLs and guards are in app/routes.go. PibOf is the
// requesting Pib, Admin whether they are an admin.
type Handlers struct {
	S     *Service
	N     *Notes
	PibOf func(context.Context) int64
	Admin func(context.Context) bool
}
```

Append at the end of the file:

```go
// NoteWords serves the composer's lists.
func (h Handlers) NoteWords(w http.ResponseWriter, r *http.Request) {
	words, err := h.N.Words(r.Context())
	if err != nil {
		noteFail(w, err)
		return
	}
	web.JSON(w, http.StatusOK, words)
}

// LeaveNote takes a Draft and answers 201 with the note.
func (h Handlers) LeaveNote(w http.ResponseWriter, r *http.Request) {
	var d Draft
	if err := web.Decode(r, &d); err != nil {
		web.Error(w, http.StatusBadRequest, "bad note")
		return
	}
	n, err := h.N.Leave(r.Context(), h.PibOf(r.Context()), d)
	if err != nil {
		noteFail(w, err)
		return
	}
	web.JSON(w, http.StatusCreated, n)
}

// GoodNote serves …/notes/{id}/good.
func (h Handlers) GoodNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusNotFound, ErrNoNote.Error())
		return
	}
	if err := h.N.Good(r.Context(), h.PibOf(r.Context()), id); err != nil {
		noteFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RemoveNote serves DELETE …/notes/{id}.
func (h Handlers) RemoveNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusNotFound, ErrNoNote.Error())
		return
	}
	if err := h.N.Remove(r.Context(), h.PibOf(r.Context()), h.Admin(r.Context()), id); err != nil {
		noteFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func noteFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadNote):
		web.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotStanding), errors.Is(err, ErrTaken):
		web.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrOwnNote), errors.Is(err, ErrNotYours):
		web.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNoNote):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("notes", "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}
```

- [ ] **Step 4: Run the tests**

Run: `cd backend && gofmt -l ./internal/ground && go vet ./internal/ground && PPPP_TEST_ROMS=~/Downloads go test -count=1 -v -run 'TestNoteRoutes|TestSprite' ./internal/ground/ && go test -count=1 ./internal/ground/`
Expected: PASS both times; with ROMs `TestNoteRoutes` also checks the ROM words (386 Pokémon,
354 moves, `Magma Emblem` with Emerald) and a two-part note `"Kyogre ahead,\nTry Surf"`; without, it
reports SKIP after the route checks.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/ground/http.go backend/internal/ground/notes_http_test.go
git commit -m "ground: notes over HTTP"
```

### Task 9: The composer panel

**Files:**
- Create: `frontend/src/lib/Composer.svelte`

**Interfaces:**
- Consumes: `act`, `draft`, `isWordStep`, `options`, `preview`, `start`, `Action`, `Composer` (Task 6); `leaveNote`, `noteWords`, `NoteWords` (Task 3); `type Button` (`input.ts`).
- Produces: `<Composer onclose={() => void} onleft={() => void} />` with `export function button(b: Button)` (gamepad and pad buttons, pressed only: up/down/left/right, `a` choose, `b` back, `l`/`r` page or jump by initial, `start` close). It listens to the window's `keydown` while mounted (arrows, Enter/Z choose, Esc/X back, PgUp/PgDn; on word steps letters, Z and X go to the field; a held Z or Enter picks once). Mouse-down outside the field never takes focus.

- [ ] **Step 1: Write `Composer.svelte`**

Create `frontend/src/lib/Composer.svelte`:

```svelte
<script lang="ts">
	// The note composer (social spec, "The composer"): a panel over the game, one list at a time, the
	// note's preview on top. Keys come from the window (keyboard) and from the page (gamepad, through
	// button); the game gets none while it is open.
	import { onMount, tick } from 'svelte';
	import { leaveNote, noteWords, type NoteWords } from '#lib/api.ts';
	import type { Button } from '#lib/input.ts';
	import { act, draft, isWordStep, options, preview, start, type Action, type Composer } from '#lib/notes.ts';

	let { onclose, onleft }: { onclose: () => void; onleft: () => void } = $props();
	let words = $state<NoteWords | null>(null);
	let c = $state<Composer>(start());
	let error = $state('');
	let sending = $state(false);
	let list: HTMLOListElement | undefined = $state();
	let field: HTMLInputElement | undefined = $state();

	const opts = $derived(words ? options(c, words) : []);
	const titles: Record<Composer['step'], string> = {
		phrase: 'Phrase',
		cat: 'Category',
		word: 'Word',
		more: 'More?',
		phrase2: 'Second phrase',
		cat2: 'Category',
		word2: 'Word',
		preview: 'Leave it here?'
	};

	onMount(() => {
		noteWords().then((w) => (words = w), () => (error = 'Could not load the words'));
		addEventListener('keydown', key);
		return () => removeEventListener('keydown', key);
	});

	async function apply(a: Action) {
		if (!words || sending) return;
		const next = act(c, words, a);
		if (next === null) return onclose();
		if (next !== 'leave') {
			c = next;
			error = '';
			return;
		}
		sending = true;
		try {
			await leaveNote(draft(c));
			onleft();
		} catch (e) {
			error = (e as Error).message; // 409: the tile is taken, or you moved away
		} finally {
			sending = false;
		}
	}

	/** A gamepad or on-screen pad button (pressed, not released). */
	export function button(b: Button) {
		const a = ({ up: 'up', down: 'down', left: 'left', right: 'right', a: 'choose', b: 'back', l: 'l', r: 'r', start: 'close' } as const)[b as string];
		if (a) apply(a);
	}

	// Keyboard: arrows, Enter or Z, Esc or X, PgUp/PgDn. On the word steps letters go to the field, so
	// Z and X type there; Enter and Esc still work.
	function key(e: KeyboardEvent) {
		if (e.metaKey || e.ctrlKey || e.altKey) return;
		const typing = words !== null && isWordStep(c);
		const a = (
			{
				ArrowUp: 'up',
				ArrowDown: 'down',
				ArrowLeft: typing ? undefined : 'left',
				ArrowRight: typing ? undefined : 'right',
				PageUp: 'pageUp',
				PageDown: 'pageDown',
				Enter: 'choose',
				Escape: 'back',
				KeyZ: typing ? undefined : 'choose',
				KeyX: typing ? undefined : 'back'
			} as Record<string, Action | undefined>
		)[e.code];
		if (!a) return;
		e.preventDefault();
		if (e.repeat && (a === 'choose' || a === 'back')) return; // a held Z or Enter picks once
		apply(a);
	}

	// The highlighted line stays in view; the field takes the letters on the word steps.
	$effect(() => {
		list?.children[c.cursor]?.scrollIntoView({ block: 'nearest' });
	});
	$effect(() => {
		if (isWordStep(c)) tick().then(() => field?.focus());
	});
	const tap = (i: number) => {
		c = { ...c, cursor: i };
		apply('choose');
	};
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	class="composer win"
	role="dialog"
	aria-label="Leave a note"
	tabindex="-1"
	onmousedown={(e) => (e.target as Element).closest('input') || e.preventDefault()}
>
	<header>
		<button class="icon" aria-label="Back" onclick={() => apply('back')}>←</button>
		<p class="preview" aria-live="polite">{words ? preview(c, words) : '…'}</p>
		<button class="icon" aria-label="Close" onclick={onclose}>✕</button>
	</header>
	<h2>{titles[c.step]}</h2>
	{#if words && isWordStep(c)}
		<input
			bind:this={field}
			type="search"
			placeholder="Type to find"
			aria-label="Find a word"
			value={c.filter}
			oninput={(e) => (c = { ...c, filter: e.currentTarget.value, cursor: 0 })}
		/>
	{/if}
	{#if c.step === 'preview'}
		<div class="scope" role="radiogroup" aria-label="Who reads it">
			<button role="radio" aria-checked={c.scope === 'public'} onclick={() => (c = { ...c, scope: 'public' })}>Public</button>
			<button role="radio" aria-checked={c.scope === 'team'} onclick={() => (c = { ...c, scope: 'team' })}>Team</button>
		</div>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<ol bind:this={list}>
		{#each opts as o, i (i)}
			<li><button class:cursor={i === c.cursor} onclick={() => tap(i)}>{o.replace('____', '___')}</button></li>
		{:else}
			<li class="empty">{words ? (c.filter ? `Nothing matches “${c.filter}”` : 'No words yet') : 'Loading…'}</li>
		{/each}
	</ol>
</div>

<style>
	.composer {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
		border-width: 8px;
		border-image-width: 8px;
		background: #f8f8f8;
		font-size: max(12px, calc(100cqw / 240 * 7));
	}
	header {
		display: flex;
		align-items: flex-start;
		gap: 6px;
	}
	.preview {
		flex: 1;
		margin: 0;
		min-height: 2.6em;
		white-space: pre-line;
		text-align: center;
		font-family: var(--font-num);
		font-size: 1.2em;
	}
	h2 {
		margin: 0;
		font-family: var(--font-label);
		font-size: 0.85em;
	}
	button {
		padding: 2px 6px;
		border: 1px solid transparent;
		border-radius: 4px;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.icon {
		min-width: 32px;
		min-height: 32px;
		text-align: center;
	}
	input {
		font: inherit;
		padding: 2px 6px;
	}
	.scope {
		display: flex;
		gap: 6px;
	}
	.scope [aria-checked='true'],
	.cursor {
		background: #f8e8a8;
		border-color: #303030;
	}
	ol {
		flex: 1;
		min-height: 0;
		margin: 0;
		padding: 0;
		overflow-y: auto;
		list-style: none;
	}
	ol button {
		width: 100%;
	}
	.empty,
	.error {
		margin: 0;
		padding: 2px 6px;
		opacity: 0.8;
	}
	.error {
		color: var(--alert);
		opacity: 1;
	}
</style>
```

- [ ] **Step 2: Type-check**

Run: `cd frontend && npm run check && npm test`
Expected: 0 errors, 0 warnings; tests pass.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/lib/Composer.svelte
git commit -m "frontend: the note composer panel"
```

### Task 10: Wiring in app, settings and docs

**Files:**
- Modify: `backend/internal/platform/config/config.go`
- Modify: `backend/internal/app/brain.go`, `backend/internal/app/routes.go`, `backend/internal/app/live.go`
- Modify: `chart/values.yaml`
- Modify: `docs/architecture.md`

**Interfaces:**
- Consumes: `ground.NewNotes`, `Notes.Enter`, `Service.OnEnter`, `Service.Entered`, `Handlers{S, N, PibOf, Admin}` and the four handlers (Tasks 2, 5, 8); `auth.Current`, `pibs.RoleAdmin`.
- Produces: `config.Config.NotesPerPib int`, `config.Config.NotesRetention time.Duration`; `app.isAdmin(ctx) bool`; the routes `GET /api/v1/notes/words`, `POST /api/v1/notes`, `DELETE /api/v1/notes/{id}`, `POST /api/v1/notes/{id}/good` (signed in).

- [ ] **Step 1: Settings in config**

In `backend/internal/platform/config/config.go`, add `"fmt"`, `"strconv"` and `"time"` to the imports,
add two fields at the end of `Config` (gofmt realigns the block's comments; another plan adding
fields there conflicts trivially):

```go
	NotesPerPib        int           // PPPP_NOTES_PER_PIB: a Pib's newest notes kept, older ones go
	NotesRetention     time.Duration // PPPP_NOTES_RETENTION: a note goes after this long
```

and in `FromEnv`, right before `if c.DatabaseURL == "" || c.RedisAddr == "" {` (each block scopes its
own `err`, so other plans' blocks never clash with it):

```go
	if n, err := strconv.Atoi(env("PPPP_NOTES_PER_PIB", "30")); err != nil || n < 1 {
		return c, fmt.Errorf("PPPP_NOTES_PER_PIB: want a whole number above 0, got %q", os.Getenv("PPPP_NOTES_PER_PIB"))
	} else {
		c.NotesPerPib = n
	}
	if d, err := time.ParseDuration(env("PPPP_NOTES_RETENTION", "1440h")); err != nil || d <= 0 {
		return c, fmt.Errorf("PPPP_NOTES_RETENTION: want a duration above 0 (1440h), got %q", os.Getenv("PPPP_NOTES_RETENTION"))
	} else {
		c.NotesRetention = d
	}
```

- [ ] **Step 2: Wire the service**

In `backend/internal/app/brain.go`, after `groundSvc := ground.New(hub.Send, cartsSvc)`:

```go
	notesSvc := ground.NewNotes(db, groundSvc, cartsSvc, cfg.NotesPerPib, cfg.NotesRetention)
	groundSvc.OnEnter(notesSvc.Enter) // a Pib shown a map gets its notes
```

replace `ground: ground.Handlers{S: groundSvc},` with

```go
		ground: ground.Handlers{S: groundSvc, N: notesSvc, PibOf: pibOf, Admin: isAdmin},
```

and append at the end of the file (if another plan already added an `isAdmin` with this body, keep
one):

```go
func isAdmin(ctx context.Context) bool {
	p, _ := auth.Current(ctx)
	return p.Role == pibs.RoleAdmin
}
```

- [ ] **Step 3: The routes**

In `backend/internal/app/routes.go`, after the sprites route:

```go
	// Notes on the ground (the live socket's "ground" brings them)
	signedIn("GET /api/v1/notes/words", h.ground.NoteWords)
	signedIn("POST /api/v1/notes", h.ground.LeaveNote)          // {phrase, cat, word, conj?, phrase2?, cat2?, word2?, scope}
	signedIn("DELETE /api/v1/notes/{id}", h.ground.RemoveNote)  // the author or an admin
	signedIn("POST /api/v1/notes/{id}/good", h.ground.GoodNote) // not your own; again changes nothing
```

- [ ] **Step 4: A new live socket gets the notes after its `here`**

In `backend/internal/app/live.go`, change the `hello` comment's second line to
`// one, and what lies on it. Later plans add the chat limits, unread alerts and the mute and dark ends.`
and inside `if h, ok := g.Here(pib); ok {`, after `out = append(out, h)`:

```go
			g.Entered(pib, h.Map) // what lies on the map (notes) follows the hello, from ground's OnEnter hooks
```

(The hub joins the socket before `hello` runs, so what the hooks send queues behind the hello.)

- [ ] **Step 5: Chart settings**

In `chart/values.yaml`, under `brain.settings`, after `PPPP_TURF_TZ`:

```yaml
    PPPP_NOTES_PER_PIB: "30"                         # a Pib's newest notes kept
    PPPP_NOTES_RETENTION: 1440h                      # a note goes after 60 days
```

- [ ] **Step 6: Docs**

In `docs/architecture.md`, the `ground` row's "Owns" becomes:

```
What Pibs share on the map: positions (the consoles' `Where` stream, in memory), ghosts per map key, the ghosts' sprite sheets cut from the cartridges in memory, notes on tiles (Postgres) and their word lists from the cartridges; `OnEnter` hooks send each layer's part of the live `ground` message; later stains, footprints
```

and the `gen3` row's `the per-revision ROM table (player sprite sheets)` becomes
`the per-revision ROM table (player sprite sheets, note words)`. `arch_test.go` needs no row: `ground`
imports nothing new from the module.

- [ ] **Step 7: Check**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./internal/ ./internal/app/ ./internal/ground/ ./internal/gen3/ && cd .. && helm lint chart && helm template x chart | grep -A6 'name: x-brain-config'`
Expected: gofmt prints nothing; vet clean; tests PASS (the module rules included); the ConfigMap shows
`PPPP_NOTES_PER_PIB: "30"` and `PPPP_NOTES_RETENTION: "1440h"`.

- [ ] **Step 8: Commit**

```bash
git add backend/internal/platform/config/config.go backend/internal/app/brain.go backend/internal/app/routes.go backend/internal/app/live.go chart/values.yaml docs/architecture.md
git commit -m "app: wire notes, their routes and settings"
```

### Task 11: Notes on /play

**Files:**
- Modify: `frontend/src/routes/play/+page.svelte`

**Interfaces:**
- Consumes: `HoldA` (Task 4); `NoteGlows`, `GroundBox`, `NoteEntry` (Task 7); `Composer` (Task 9); `live`, `onTile` (Task 3); `brain.me()`.
- Produces: the key routing on `/play`: composer open → every gamepad/pad button (pressed) to `composer.button`, keyboard to the composer's own listener, nothing to the game; box focused → buttons to `box.button`; `R` while the box shows → focus the box (not sent); otherwise `holdA.press` then the game. `send(b, down)` is the raw game send; fast mode uses it directly.

- [ ] **Step 1: Imports**

After `import Ghosts from '#lib/Ghosts.svelte';` add:

```ts
	import { live } from '#lib/live.svelte.ts';
	import { onTile } from '#lib/ground.ts';
	import { HoldA } from '#lib/hold.ts';
	import NoteGlows from '#lib/NoteGlows.svelte';
	import GroundBox from '#lib/GroundBox.svelte';
	import NoteEntry from '#lib/NoteEntry.svelte';
	import Composer from '#lib/Composer.svelte';
```

- [ ] **Step 2: Route the buttons**

Replace the `press` function and `setFast` (from `function press(b: Button, down: boolean) {` through
the end of `setFast`) with:

```ts
	function send(b: Button, down: boolean) {
		if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ b, d: down }));
	}

	// Notes (social spec, "The box", "The composer"): what lies on your tile shows in the box, which R
	// focuses; holding A while free opens the composer, which takes every key until it closes.
	let composing = $state(false);
	let composer: Composer | undefined = $state();
	let box: GroundBox | undefined = $state();
	let boxFocus = $state(false);
	let admin = $state(false);
	const you = $derived(live.here?.you);
	const notesHere = $derived(you ? onTile(live.ground.notes, you).toSorted((a, b) => +(a.scope === 'team') - +(b.scope === 'team')) : []);
	const boxOpen = $derived(!!you?.ow && !!you.free && !composing && notesHere.length > 0);
	$effect(() => {
		if (!boxOpen) boxFocus = false; // walking off the tile closes it
	});
	const holdA = new HoldA(
		() => !!(live.here?.you.ow && live.here.you.free),
		() => {
			send('a', false); // the game sees A let go and gets no keys until the composer closes
			composing = true;
		}
	);
	function noteLeft() {
		composing = false;
		toast('Note left');
	}

	function press(b: Button, down: boolean) {
		speaker.start(); // sound may start only from a gesture
		if (composing) return void (down && composer?.button(b));
		if (boxFocus) return void (down && box?.button(b));
		if (b === 'r' && boxOpen) return void (down && (boxFocus = true)); // R does nothing in Hoenn's overworld
		holdA.press(b, down);
		send(b, down);
	}

	// Space toggles fast mode (the console runs 4 frames a tick); it is always off on a fresh socket.
	let fast = $state(false);
	function setFast(on: boolean) {
		fast = on;
		speaker.start();
		send('fast', on);
	}
```

- [ ] **Step 3: Admin, keyboard and Space**

In `onMount`, after `loadProgress();` add

```ts
		brain.me().then((p) => (admin = p?.role === 'admin'), () => {});
```

replace `const offKeys = listenKeyboard(press);` with

```ts
		const offKeys = listenKeyboard((b, down) => composing || press(b, down)); // the composer reads the keyboard itself
```

and in the `space` handler's guard, after `e.code !== 'Space' ||`, add `composing ||`:

```ts
			if (e.code !== 'Space' || composing || e.metaKey || e.ctrlKey || e.altKey || (e.target as Element).closest?.('a, input, dialog, button:not(.pad button)')) return;
```

- [ ] **Step 4: The layers**

Replace the stacking comment and the first three children of `.screen`:

```svelte
				<!-- Stacking inside .screen bottom up: canvas, turf tint, ghosts, fast badge, overlay, toasts, today. Keep it. -->
				<div class="screen">
					<canvas bind:this={canvas} width={W} height={H}></canvas>
					<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
					<Ghosts />
```

with

```svelte
				<!-- Stacking inside .screen bottom up: canvas, turf tint, the ground (stains, then note glows), ghosts, the box,
				     the composer, fast badge, overlay, toasts, today. Keep it. -->
				<div class="screen">
					<canvas bind:this={canvas} width={W} height={H}></canvas>
					<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
					<NoteGlows />
					<Ghosts />
					{#if boxOpen}
						<GroundBox bind:this={box} bind:focused={boxFocus}>
							{#each notesHere as n (n.id)}<NoteEntry note={n} {admin} />{/each}
						</GroundBox>
					{/if}
					{#if composing}<Composer bind:this={composer} onclose={() => (composing = false)} onleft={noteLeft} />{/if}
```

- [ ] **Step 5: Help line and the screen as a container**

The help line becomes:

```svelte
		<p class="help muted">Arrows · Z = A · X = B · Enter = Start · Backspace = Select · A/S = L/R · Space = fast · hold Z = leave a note · S = pick in a note box · or a gamepad</p>
```

In the `.screen` rule, after `position: relative;`, add:

```css
		container-type: inline-size; /* the box and the composer size their text from it (cqw) */
```

(`.screen`'s width is set explicitly, so inline-size containment changes nothing else; its own
`100cqi` still reads `.stage`.)

- [ ] **Step 6: Check, test, build**

Run: `cd frontend && npm run check && npm test && npm run build`
Expected: 0 errors, 0 warnings; all tests pass; `✔ done`.

- [ ] **Step 7: Commit**

```bash
git add frontend/src/routes/play/+page.svelte
git commit -m "play: note glows, the note box and the composer"
```

### Task 12: Whole check, the screen by eye, PR

**Files:** none new (fixes go where they belong).

- [ ] **Step 1: Everything green**

Run:

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test && npm run build
cd .. && helm lint chart
```

Expected: gofmt prints nothing; every package `ok` (Docker running; `gen3` and `ground` ROM tests
run with the ROMs in `~/Downloads`); 0 errors; tests pass; the chart lints.

- [ ] **Step 2: Run it locally (CLAUDE.md "Run locally")**

Upload an Emerald cartridge as an admin, start a run, open `/play` at `http://127.0.0.1:5173`, walk
onto Route 101 and check, with a second Pib (another browser profile) on the other side:

- Holding Z (or the pad's A, or a gamepad's A) for ~0.7 s while standing still in the overworld opens
  the composer; a tap does not; holding A at an NPC talks and opens nothing.
- The composer walks Phrase → Category → Word (type "poke": Poké Ball shows) → More? → Preview; Esc
  or X steps back, Esc at Phrase closes; PgUp/PgDn page; on the word step Z and X type in the field.
- Leave: "Note left" toasts, the glow appears under you, the box opens over the bottom of the screen.
  S focuses it ("B: back to the game"), arrows pick, Z presses. Walking off closes it.
- The other Pib sees the public note's glow (yellow) but not your team note's (side colour), can mark
  Good once ("You found it good", the count rises live on both screens), cannot Remove it; an admin can.
- A second public note on the same tile answers "someone left a note on this spot already" on the
  preview.
- With `prefers-reduced-motion` on, the glows stop pulsing.

Fix anything off in the task that owns the file, with its own test where one applies.

- [ ] **Step 3: PR**

```bash
git push -u origin feat/social-notes
gh pr create --title "Social 4: notes" --body "Notes on tiles (spec docs/superpowers/specs/2026-12-08-social-design.md, plan docs/superpowers/plans/2026-12-08-social-4-notes.md): ROM word lists, the notes service, the composer and the note box.

🤖 Generated with [Claude Code](https://claude.com/claude-code)"
```

Base: `main` once social plan 1 is merged, else `feat/social-live`. Before merging, rename the
migration to the next free number if another plan took `0007`.
