# Social 1: Live Socket, Positions and Ghosts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every Pib on `/play` sees the other Pibs on their map as translucent ghosts (their game's
Brendan or May, cut from the cartridge ROM, with a name tag), fed by one site-wide live socket.

**Architecture:** While a console has a viewer, the worker reads the player's tile, map, overworld
state and gait every 250 ms (`gen3.ReadWhere`) and sends a `Where` link message; `fleet.OnWhere`
hands it to the new `ground` module, which keeps every Pib's position in memory and pushes a `here`
message (who is on your map) to each Pib on that map through the new `platform/live` hub
(`/ws/live`). The brain cuts the player sprite sheets from the uploaded cartridges in memory and
serves them as PNGs; the `/play` page draws the ghosts in an overlay sized in CSS.

**Tech Stack:** Go 1.26 (stdlib `image/png`, `github.com/coder/websocket`, testcontainers via
`internal/testkit`), SvelteKit 3 / Svelte 5 runes (TS, `node --test`), Helm.

Spec: `docs/superpowers/specs/2026-12-08-social-design.md` (plan 1 of its "Plans" section). The
spec's later edits on `docs/social-spec` (5346967: footprints in the game, `gait`) are folded in
where plan 1 carries them: `Where.Gait` and the previous tile in `ground`.

## Global Constraints

- Lazy rules (CLAUDE.md): stdlib before a dependency, no interface with one implementation, no config before it varies; deliberate shortcuts carry a `ponytail:` comment naming the ceiling.
- Module rules: `docs/architecture.md`, enforced by `backend/internal/arch_test.go`. `gen3` and `wire` import nothing from the module; `platform/...` only `platform/...`; `ground` may import `platform`, `gen3`, `runs`, `pibs`, `carts`.
- Never commit ROMs, saves, secrets or ROM-derived art. "The sheet is never written to disk and never committed; tests build it from `PPPP_TEST_ROMS` and skip without."
- ROM addresses taken only from pret's `.sym` files say so in a comment; the ROM tests in this plan check them on real ROMs.
- "The stream. While the console has a viewer, the worker reads ... every 250 ms ... and sends a new link message `Where` `{run, map, x, y, ow, free, gait}` when it changed, and every 10 s anyway. A Pib without a viewer sends nothing and drops off the map after 30 s."
- "The brain keeps the latest `Where` per Pib in memory (one brain; a restart costs 10 s of ghosts) and pushes to every Pib on that map the full list of who is there."
- Maps compare by map key (`MAP_ROUTE101`); "a map whose layout differs between the families gets the key `MAP_X@E` for Emerald"; link rooms (Cable Club colosseums, trade center, record corner, Emerald's Union Room) have no key and no ghosts.
- Sprites: "Frames are uncompressed 4bpp, 16x32 px (2x4 tiles of 8x8, row-major), 256 bytes each; the first 9 are the walking set in both families: face down, up, left, then two walk frames each for down, up, left. Right is left mirrored. The palette is 16 BGR555 colours; colour 0 is transparent."
- "`GET /api/v1/sprites/{game}/{gender}.png` (signed in): a 144x32 PNG (the 9 frames in a row) ... kept in memory per sha1 (six sheets at most). `Cache-Control: private, max-age=86400`. `404` when no cartridge of that game is uploaded."
- Ghost: "16x32, its feet on its 16x16 tile (top = tile top − 16), one frame by `background-position`, `image-rendering: pixelated`, `opacity: 0.75`."
- "Facing and walking come from the tile changes: the last step's direction faces it, a tween of ~200 ms between tiles alternates the two walk frames, still is the standing frame."
- Name tag: "above the head, centred, 9 px tall: the handle in `--font-label` at 7 px, 2 px side padding, background `--magma-deep` / `--aqua-deep` at 0.85, text `--magma-tint` / `--aqua-tint`, 1 px border `--magma` / `--aqua` (the ghost's side)." Shown uppercase.
- "Off screen within 20 tiles: pinned to the edge with a 6 px arrow in the side colour and the tag."
- "Your own overlay hides while `ow` is false (a battle, a menu screen); ghosts of Pibs in a battle stay on the tile they stand on."
- "Motion stops with `prefers-reduced-motion`."
- `/ws/live`: "signed in; out only, text JSON `{"t": ...}`". "It checks the session and Origin like `/ws/play`. One brain: the hub is in memory (`ponytail:` Redis pub/sub when there are two brains)." Restart: "live sockets reconnect (client backoff) and get `hello`; ghosts return within 10 s".
- `here`: "map, you {x, y, ow, free}, pibs [{pib, handle, side, game, gender, x, y}]".
- Settings: "the chart gains a ConfigMap `<release>-brain-config` rendered from `values.yaml` `brain.settings` (a map of `PPPP_*` to values) and loaded with `envFrom: configMapRef` ...; a checksum annotation restarts the brain on a change. Secrets stay in `ppppv3-backend-env`."
- Chart workloads are StatefulSets, never Deployments.
- Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS. The overlay is sized and placed in CSS (percentages, `cqw`), never measured.
- Frontend: every call to the brain is a named function in `src/lib/api.ts`; URLs live in `backend/internal/app/routes.go`.
- Do not build footprints, chat, alerts, notes or stains: later plans. `ground.Move` keeps each Pib's previous tile, map and gait for plan 5.

## Decisions this plan makes (spec gaps)

- **Revision by header, not sha1.** A console's `Cart.SHA1` is the patched ROM's, so the per-revision
  table is keyed by the GBA header (game code at `0xAC`, version byte at `0xBC`): `gen3.Identify(rom)`.
  Patches never touch the header.
- **Gender from `gPlayerAvatar.gender` (offset 7)**, inside the 12 avatar bytes the spec already reads,
  not from SaveBlock2: four peeks a read (five on Emerald, whose SaveBlock1 pointer comes first).
  `Snapshot` gains no `X, Y` in plan 1 (the wave 2 review added `Gender`, read from SaveBlock2, for the emu test): `Where` carries them; plan 5 adds the
  blackout tile to `Snapshot` when it needs it.
- **Map keys split at 15%.** Comparing pret's layouts byte for byte splits 127 maps, the main routes
  among them (a renumbered metatile here and there). The table splits a map when its size differs
  or more than 15% of its metatiles do: 47 maps (the Pokémon Center 2Fs, most Gyms, the Trick House,
  Route 103, Route 109, ...). This settles the spec's open question 1.
- **Name tags before handles.** Handles arrive in plan 2. Until then the tag is the first word of the
  Pib's name, ASCII letters, digits and `_` only, at most 16 (`app.tagOf`); plan 2 swaps the source.
- **`hello` in plan 1** is `{t: "hello", me: {pib, handle, side}}`, followed by the Pib's `here` if
  they stand on a map. Limits, unread alerts, `muted_until` and `dark_until` come with their plans.
- **Who a ghost is** (`handle`, `side`, `game`) is told to `ground` when the play socket opens
  (`fleet.Handlers.CartOf` already loads the run), so `ground` never queries Postgres on the link's
  read path. A `Where` from a Pib ground has not seen is ignored (every watched console was opened
  through `/play`; after a brain restart every console is parked and reopened through it).
- **Settings in the ConfigMap:** plan 1 adds no tunable of its own (250 ms, 10 s and 30 s are the
  spec's constants), so the ConfigMap starts with the two tunables already in the chart,
  `PPPP_TURF_TICK` and `PPPP_TURF_TZ`, moved out of `brain.yaml`'s `env`. The retention and limit keys
  are **not** added: nothing would read them yet (no config before it varies); each plan adds its
  keys with the code that reads them. `PPPP_PUBLIC_URL`, `PPPP_ADMINS` (CI `--set-string`) and
  `PPPP_DEV_LOGIN` stay where they are.
- **Gaits** (spec, "Footprints and going dark"; struct checked in both families, see Task 1): `UNDERWATER`
  → `dive`, `SURFING` → `surf`, Acro Bike with `acroBikeState` bunny hop (3), side jump (5) or turn
  jump (6) → `jump`, Mach Bike with `bikeSpeed` ≥ 3 → `mach`, either bike → `bike`, `DASH` → `run`,
  else `walk`.

## Waves

Tasks in one wave touch disjoint files and can run in parallel; a wave starts when the previous one
is merged into the branch.

| Wave | Tasks | Needs |
| --- | --- | --- |
| 1 | 1 (gen3 ROM table, `Where`, gait), 2 (gen3 map keys), 3 (`platform/live`), 4 (chart settings), 5 (frontend ghost maths), 6 (frontend live socket) | nothing |
| 2 | 7 (gen3 `PlayerSheet`), 8 (wire + worker stream), 9 (emu ROM test), 10 (ground positions), 11 (frontend overlay) | 7, 8: Task 1. 9, 10: Tasks 1, 2. 11: Tasks 5, 6 |
| 3 | 12 (fleet `OnWhere`), 13 (ground sprites route) | 12: Task 8. 13: Tasks 7, 10 |
| 4 | 14 (app wiring, docs) | 3, 10, 12, 13 |
| 5 | 15 (whole check, manual run, PR) | all |

Files per task (no two tasks of a wave share one): 1 `gen3/rom.go`, `gen3/where.go`, `gen3/where_test.go`;
2 `gen3/mapkeys.go`, `gen3/mapkeys_test.go`; 3 `platform/live/*`; 4 `chart/*`; 5 `frontend/src/lib/ghosts*.ts`;
6 `frontend/src/lib/api.ts`, `live.svelte.ts`, `routes/+layout.svelte`; 7 `gen3/sprite*.go`, `gen3/rom_test.go`;
8 `wire/wire.go`, `worker/where*.go`, `worker/worker.go`, `worker/link.go`; 9 `emu/where_test.go`;
10 `ground/ground*.go`, `internal/arch_test.go`; 11 `frontend/src/lib/Ghosts.svelte`, `routes/play/+page.svelte`;
12 `fleet/brain.go`, `fleet/http_test.go`; 13 `ground/sprites.go`, `ground/http*.go`;
14 `app/*`, `docs/architecture.md`.

## File Structure

Backend (`backend/internal/`):

- `gen3/rom.go` (create): `ROM`, `Identify`: the per-revision table (CB2_Overworld, player sprite and palette addresses).
- `gen3/where.go` (create): `Where`, `Gait`, `ReadWhere`, `gaitOf`: the 250 ms position read.
- `gen3/mapkeys.go` (create): `MapKey` and the two generated tables.
- `gen3/sprite.go` (create): `PlayerSheet`: the 9 walking frames as an `*image.Paletted`.
- `gen3/rom_test.go` (create): sprite cut on real ROMs (`PPPP_TEST_ROMS`).
- `wire/wire.go` (modify): kind `Where` (`'X'`).
- `worker/where.go` (create): `watchWhere`, `reportWhere`, `whereState`.
- `worker/worker.go`, `worker/link.go` (modify): `Fleet.OnWhere`, the goroutine, the link message, `worker.Where`.
- `emu/where_test.go` (create): position read on real ROMs with a `.sav`.
- `fleet/brain.go` (modify): `Fleet.OnWhere`, the `Where` case in `serve`.
- `platform/live/live.go` (create): `Hub`, `New`, `Send`, `Handler`.
- `ground/ground.go` (create): `Service`, `Who`, `Here`, `Ghost`, `You`, `New`, `Playing`, `Move`, `Here`, `Loop`.
- `ground/sprites.go`, `ground/http.go` (create): `Sheet`, `ErrNoSheet`, `Handlers.Sprite`.
- `arch_test.go` (modify): the `ground` row.
- `app/brain.go`, `app/routes.go` (modify), `app/live.go` (create): wiring, `/ws/live`, the sprites route, `hello`, `tagOf`.

Frontend (`frontend/src/`):

- `lib/ghosts.ts` (create): `place`, `facingOf`, `frameOf`, screen constants. Pure, tested.
- `lib/live.svelte.ts` (create): the one live socket, reconnecting, holding `hello` and `here`.
- `lib/api.ts` (modify): types `Here`, `Ghost`, `Hello`, `Gender`; `liveSocket`, `spriteSheet`.
- `lib/Ghosts.svelte` (create): the overlay.
- `routes/+layout.svelte` (modify): starts the live socket while signed in.
- `routes/play/+page.svelte` (modify): mounts `<Ghosts />` in `.screen`.

Chart: `chart/templates/brain-config.yaml` (create), `chart/templates/brain.yaml`, `chart/values.yaml` (modify).

Docs: `docs/architecture.md` (modify).

---

### Task 1: gen3 ROM table, the `Where` read and gaits

**Files:**
- Create: `backend/internal/gen3/rom.go`
- Create: `backend/internal/gen3/where.go`
- Test: `backend/internal/gen3/where_test.go`

**Interfaces:**
- Consumes: in package `gen3`: `rsSave1`, `eSave1`, `save1Len`, `inEWRAM`, `Game`, `Ruby`, `Sapphire`, `Emerald`; the test helpers `memory`, `game` from `gen3_test.go`.
- Produces:
  - `type ROM struct { Game Game; overworld, brendanPic, brendanPal, mayPic, mayPal uint32 }`
  - `func Identify(rom []byte) (ROM, bool)`
  - `type Gait string`; `GaitWalk, GaitRun, GaitBike, GaitMach, GaitJump, GaitSurf, GaitDive Gait` (`"walk"`, `"run"`, `"bike"`, `"mach"`, `"jump"`, `"surf"`, `"dive"`)
  - `type Where struct { Group, Num int8; X, Y int16; Gender uint8; OW, Free bool; Gait Gait }` (comparable with `==`)
  - `func ReadWhere(r ROM, read func(addr, n uint32) []byte) (Where, bool)`

Facts (pret, `include/global.fieldmap.h` and `include/bike.h`, master): `struct PlayerAvatar` has the
same layout in pokeruby and pokeemerald for the bytes read: `0x00 flags`, `0x07 gender`,
`0x08 acroBikeState`, `0x0B bikeSpeed`. The only differences are names: byte `0x01` is `unk1` in
pokeruby and `transitionFlags` in pokeemerald, and flag bits 5 and 6 are `PLAYER_AVATAR_FLAG_5/6` in
pokeruby and `CONTROLLABLE`/`FORCED_MOVE` in pokeemerald (neither is read). Flags: `MACH_BIKE 1<<1`,
`ACRO_BIKE 1<<2`, `SURFING 1<<3`, `UNDERWATER 1<<4`, `DASH 1<<7` in both. `ACRO_STATE_*`: `NORMAL 0,
TURNING 1, WHEELIE_STANDING 2, BUNNY_HOP 3, WHEELIE_MOVING 4, SIDE_JUMP 5, TURN_JUMP 6` in both.
The Mach Bike sets `bikeSpeed = bikeFrameCounter + (bikeFrameCounter >> 1)` with the counter at most
2, so its top speed is 3 (`SPEED_FASTER` / `PLAYER_SPEED_FASTER`).

Addresses (pret `.sym` files, symbols branch; `pokeruby_rev1.sym` and `pokeruby_rev2.sym` are the
same file, likewise Sapphire's):

| | Ruby 1.0 | Ruby 1.1, 1.2 | Sapphire 1.0 | Sapphire 1.1, 1.2 | Emerald |
| --- | --- | --- | --- | --- | --- |
| `CB2_Overworld` | `0x080543A4` | `0x080543C4` | `0x080543A8` | `0x080543C8` | `0x08085E5C` |
| `gObjectEventPic_BrendanNormal` | `0x0830FD48` | `0x0830FD60` | `0x0830FCD8` | `0x0830FCF0` | `0x084975F8` |
| Brendan palette | `gObjectEventPalette8` `0x08310F48` | `0x08310F60` | `0x08310ED8` | `0x08310EF0` | `gObjectEventPal_Brendan` `0x084987F8` |
| `gObjectEventPic_MayNormal` | `0x0831A5A8` | `0x0831A5C0` | `0x0831A538` | `0x0831A550` | `0x084A3078` |
| May palette | `gObjectEventPalette17` `0x0831B7A8` | `0x0831B7C0` | `0x0831B738` | `0x0831B750` | `gObjectEventPal_May` `0x084A4278` |
| `gMain` | `0x03001770` | same | same | same | `0x030022C0` |
| `sLockFieldControls` | `0x030006A4` | same | same | same | `0x03000F2C` |
| `gPlayerAvatar` | `0x0202E858` | same | same | same | `0x02037590` |

- [ ] **Step 1: Write the failing test**

`backend/internal/gen3/where_test.go`:

```go
package gen3

import (
	"encoding/binary"
	"testing"
)

// header is a ROM with only a GBA header: game code at 0xAC, version at 0xBC.
func header(code string, version byte) []byte {
	rom := make([]byte, 0xC0)
	copy(rom[0xAC:], code)
	rom[0xBC] = version
	return rom
}

func TestIdentify(t *testing.T) {
	for _, c := range []struct {
		code    string
		version byte
		want    Game
	}{
		{"AXVE", 0, Ruby}, {"AXVE", 2, Ruby}, {"AXPE", 1, Sapphire}, {"BPEE", 0, Emerald},
		{"BPEE", 1, ""}, // no Emerald 1.1
		{"BPRE", 0, ""}, // FireRed
	} {
		r, ok := Identify(header(c.code, c.version))
		if ok != (c.want != "") || r.Game != c.want {
			t.Errorf("%s%d = %q %v, want %q", c.code, c.version, r.Game, ok, c.want)
		}
	}
	if _, ok := Identify([]byte("short")); ok {
		t.Error("a 5-byte ROM identified")
	}
	r1, _ := Identify(header("AXVE", 1))
	r2, _ := Identify(header("AXVE", 2))
	if r1 != r2 || r1.overworld != 0x080543C4 {
		t.Errorf("Ruby 1.1 and 1.2 share pret's rev1 symbols: %+v %+v", r1, r2)
	}
}

func TestReadWhere(t *testing.T) {
	for _, c := range []struct {
		code               string
		g                  Game
		main, lock, avatar uint32
		overworld          uint32
	}{
		{"AXVE", Ruby, rsMain, rsLock, rsAvatar, 0x080543A4},
		{"AXPE", Sapphire, rsMain, rsLock, rsAvatar, 0x080543A8},
		{"BPEE", Emerald, eMain, eLock, eAvatar, 0x08085E5C},
	} {
		r, _ := Identify(header(c.code, 0))
		m, b1, _ := game(c.g) // standing on map 0.9
		binary.LittleEndian.PutUint16(b1, 12)
		binary.LittleEndian.PutUint16(b1[2:], 0xFFFF) // y -1: just across a map seam
		avatar := make([]byte, 12)
		avatar[0], avatar[7] = 1<<7, 1 // running shoes; May
		cb2 := binary.LittleEndian.AppendUint32(nil, c.overworld|1)
		lock := []byte{0}
		m[c.avatar], m[c.main+4], m[c.lock] = avatar, cb2, lock

		w, ok := ReadWhere(r, m.read)
		want := Where{Group: 0, Num: 9, X: 12, Y: -1, Gender: 1, OW: true, Free: true, Gait: GaitRun}
		if !ok || w != want {
			t.Fatalf("%s: %+v %v, want %+v", c.g, w, ok, want)
		}
		lock[0] = 1 // a script or the start menu holds the player
		if w, _ := ReadWhere(r, m.read); !w.OW || w.Free {
			t.Fatalf("%s held: %+v", c.g, w)
		}
		binary.LittleEndian.PutUint32(cb2, 0x08000001) // a battle: another callback
		lock[0] = 0
		if w, _ := ReadWhere(r, m.read); w.OW || w.Free || w.X != 12 {
			t.Fatalf("%s in battle: %+v", c.g, w)
		}
	}
	if _, ok := ReadWhere(ROM{Game: Emerald}, memory{}.read); ok {
		t.Fatal("Emerald with null save pointers read as a game")
	}
}

func TestGait(t *testing.T) {
	const machBike, acroBike, surfing, underwater, dash = 1 << 1, 1 << 2, 1 << 3, 1 << 4, 1 << 7
	for _, c := range []struct {
		name               string
		flags, acro, speed uint8
		want               Gait
	}{
		{"on foot", 1, 0, 0, GaitWalk},
		{"running shoes", 1 | dash, 0, 0, GaitRun},
		{"Mach Bike, getting going", machBike, 0, 1, GaitBike},
		{"Mach Bike, top speed", machBike, 0, 3, GaitMach},
		{"Acro Bike", acroBike, 0, 1, GaitBike},
		{"Acro Bike wheelie, moving", acroBike, 4, 1, GaitBike},
		{"Acro Bike bunny hop", acroBike, 3, 0, GaitJump},
		{"Acro Bike side jump", acroBike, 5, 0, GaitJump},
		{"Acro Bike turn jump", acroBike, 6, 0, GaitJump},
		{"Mach Bike, a stale Acro state", machBike, 3, 1, GaitBike},
		{"surfing", surfing, 0, 0, GaitSurf},
		{"diving", underwater, 0, 0, GaitDive},
		{"diving with the surf bit", surfing | underwater, 0, 0, GaitDive},
	} {
		if got := gaitOf(c.flags, c.acro, c.speed); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/gen3 -run 'Identify|ReadWhere|Gait'`
Expected: FAIL to build: `undefined: Identify`, `undefined: ReadWhere`, `undefined: rsMain`, `undefined: gaitOf`.

- [ ] **Step 3: Write the implementation**

`backend/internal/gen3/rom.go`:

```go
package gen3

import "fmt"

// ROM is what gen3 knows of one cartridge revision. Identify finds it by the GBA header (game code
// at 0xAC, version at 0xBC), so a patched ROM (carts.Patches) is known as its revision.
//
// Addresses from pret's .sym files only (symbols branch: pokeruby.sym, pokeruby_rev1.sym, which is
// also rev2's, pokesapphire.sym, pokesapphire_rev1.sym, likewise, and pokeemerald.sym). Checked on
// real ROMs by the ROM tests: gen3/rom_test.go (sprites), emu/where_test.go (CB2_Overworld).
type ROM struct {
	Game      Game
	overworld uint32 // CB2_Overworld: gMain.callback2 holds it, Thumb bit set, while the overworld runs
	// The player's walking frames (gObjectEventPic_BrendanNormal, gObjectEventPic_MayNormal) and their
	// palettes (R/S gObjectEventPalette8 and 17, Emerald gObjectEventPal_Brendan and _May).
	brendanPic, brendanPal, mayPic, mayPal uint32
}

var roms = map[string]ROM{
	"AXVE0": {Ruby, 0x080543A4, 0x0830FD48, 0x08310F48, 0x0831A5A8, 0x0831B7A8},
	"AXVE1": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0},
	"AXVE2": {Ruby, 0x080543C4, 0x0830FD60, 0x08310F60, 0x0831A5C0, 0x0831B7C0},
	"AXPE0": {Sapphire, 0x080543A8, 0x0830FCD8, 0x08310ED8, 0x0831A538, 0x0831B738},
	"AXPE1": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750},
	"AXPE2": {Sapphire, 0x080543C8, 0x0830FCF0, 0x08310EF0, 0x0831A550, 0x0831B750},
	"BPEE0": {Emerald, 0x08085E5C, 0x084975F8, 0x084987F8, 0x084A3078, 0x084A4278},
}

// Identify tells which revision rom is; ok is false for anything but the US Ruby, Sapphire and
// Emerald revisions carts.Known lists.
func Identify(rom []byte) (ROM, bool) {
	if len(rom) < 0xC0 {
		return ROM{}, false
	}
	r, ok := roms[fmt.Sprintf("%s%d", rom[0xAC:0xB0], rom[0xBC])]
	return r, ok
}
```

`backend/internal/gen3/where.go`:

```go
package gen3

import "encoding/binary"

// RAM the position read needs, from pret's .sym files (every R/S revision agrees).
const (
	rsMain, eMain     = 0x03001770, 0x030022C0 // gMain; callback2 at +4
	rsLock, eLock     = 0x030006A4, 0x03000F2C // sLockFieldControls: a script, a text box or the start menu
	rsAvatar, eAvatar = 0x0202E858, 0x02037590 // gPlayerAvatar (struct PlayerAvatar, same layout in both)
)

// PlayerAvatar flags and states (include/global.fieldmap.h, include/bike.h: the same in both families).
const (
	avatarMachBike   = 1 << 1
	avatarAcroBike   = 1 << 2
	avatarSurfing    = 1 << 3
	avatarUnderwater = 1 << 4
	avatarDash       = 1 << 7

	acroBunnyHop, acroSideJump, acroTurnJump = 3, 5, 6
	machTop                                  = 3 // bikeFrameCounter 2 + (2 >> 1): the Mach Bike's top speed
)

// Gait is how the player moves.
type Gait string

const (
	GaitWalk Gait = "walk"
	GaitRun  Gait = "run"  // running shoes
	GaitBike Gait = "bike" // either bike, normal speed
	GaitMach Gait = "mach" // the Mach Bike at top speed
	GaitJump Gait = "jump" // an Acro Bike hop, side jump or turn jump
	GaitSurf Gait = "surf"
	GaitDive Gait = "dive"
)

// Where is where the player stands and how, read every 250 ms while someone watches.
type Where struct {
	Group, Num int8
	// X, Y: the tile in map coordinates, SaveBlock1.pos. It follows the camera: in a scripted camera
	// pan (a cutscene) it is the camera's, and a ghost drifts for those seconds.
	X, Y   int16
	Gender uint8 // gPlayerAvatar.gender: 0 Brendan, 1 May
	OW     bool  // the overworld runs: not a battle, the bag, the party screen, the PC
	Free   bool  // OW, and no script, text box or start menu holds the player
	Gait   Gait
}

// ReadWhere reads where the player stands through read(addr, n): SaveBlock1's first 8 bytes (pos,
// map group and number; Emerald's through gSaveBlock1Ptr), gPlayerAvatar's first 12,
// gMain.callback2 and sLockFieldControls. ok is false only when Emerald's SaveBlock1 pointer is not
// set yet (boot) or a read comes back short: before the overworld first runs the bytes are garbage,
// so the caller waits for OW once (worker.reportWhere).
func ReadWhere(r ROM, read func(addr, n uint32) []byte) (Where, bool) {
	le := binary.LittleEndian
	save1, main, lock, avatar := uint32(rsSave1), uint32(rsMain), uint32(rsLock), uint32(rsAvatar)
	if r.Game == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return Where{}, false
		}
		save1, main, lock, avatar = le.Uint32(p), eMain, eLock, eAvatar
		if !inEWRAM(save1, save1Len) {
			return Where{}, false
		}
	}
	var w Where
	b := read(save1, 8) // decoded before the next read: read may hand back memory it reuses
	if len(b) != 8 {
		return Where{}, false
	}
	w.X, w.Y = int16(le.Uint16(b)), int16(le.Uint16(b[2:]))
	w.Group, w.Num = int8(b[4]), int8(b[5])
	if b = read(avatar, 12); len(b) != 12 {
		return Where{}, false
	}
	w.Gender = b[7] & 1
	w.Gait = gaitOf(b[0], b[8], b[11])
	if b = read(main+4, 4); len(b) != 4 {
		return Where{}, false
	}
	w.OW = le.Uint32(b)&^1 == r.overworld
	if b = read(lock, 1); len(b) != 1 {
		return Where{}, false
	}
	w.Free = w.OW && b[0] == 0
	return w, true
}

// gaitOf is the gait from gPlayerAvatar's flags, acroBikeState and bikeSpeed.
func gaitOf(flags, acro, speed uint8) Gait {
	switch {
	case flags&avatarUnderwater != 0:
		return GaitDive
	case flags&avatarSurfing != 0:
		return GaitSurf
	case flags&avatarAcroBike != 0 && (acro == acroBunnyHop || acro == acroSideJump || acro == acroTurnJump):
		return GaitJump
	case flags&avatarMachBike != 0 && speed >= machTop:
		return GaitMach
	case flags&(avatarMachBike|avatarAcroBike) != 0:
		return GaitBike
	case flags&avatarDash != 0:
		return GaitRun
	}
	return GaitWalk
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/gen3 && go vet ./internal/gen3 && gofmt -l internal/gen3`
Expected: `ok  	github.com/tomassirio/PPPPv3/backend/internal/gen3`, no vet output, no gofmt output.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3/rom.go backend/internal/gen3/where.go backend/internal/gen3/where_test.go
git commit -m "gen3: revisions by header, the Where read and gaits"
```

---

### Task 2: gen3 map keys

**Files:**
- Create: `backend/internal/gen3/mapkeys.go`
- Test: `backend/internal/gen3/mapkeys_test.go`

**Interfaces:**
- Consumes: `Game`, `Emerald`, `Ruby`, `Sapphire`; `rsZones`, `eZones` (only in the test, for the shape).
- Produces: `func MapKey(g Game, group, num int8) string`

The tables are generated by the appendix script ("Appendix: map key generator") from pret's
`data/maps` and `data/layouts` of pokeruby and pokeemerald. Rerun it only if a table looks wrong.

- [ ] **Step 1: Write the failing test**

`backend/internal/gen3/mapkeys_test.go`:

```go
package gen3

import (
	"strings"
	"testing"
)

func TestMapKey(t *testing.T) {
	for _, c := range []struct {
		g          Game
		group, num int8
		want       string
	}{
		{Ruby, 0, 16, "MAP_ROUTE101"},
		{Emerald, 0, 16, "MAP_ROUTE101"}, // the same map in both families: Pibs meet there
		{Sapphire, 0, 18, "MAP_ROUTE103"},
		{Emerald, 0, 18, "MAP_ROUTE103@E"}, // Emerald's Route 103 is another size
		{Ruby, 1, 0, "MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_1F"},
		{Emerald, 1, 0, "MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_1F"},
		{Ruby, 8, 1, "MAP_PETALBURG_CITY_GYM"},
		{Emerald, 8, 1, "MAP_PETALBURG_CITY_GYM@E"}, // the same size, a fifth of its tiles changed
		{Ruby, 25, 25, ""},                          // Trade Center: a link room
		{Emerald, 25, 60, ""},                       // Union Room
		{Emerald, -1, 0, ""}, {Emerald, 0, -1, ""}, {Emerald, 34, 0, ""}, {Ruby, 0, 99, ""},
	} {
		if got := MapKey(c.g, c.group, c.num); got != c.want {
			t.Errorf("%s %d.%d = %q, want %q", c.g, c.group, c.num, got, c.want)
		}
	}
}

// The tables have the zone tables' shape (both come from map_groups.json), and an Emerald-only key
// is always a split of a key R/S has.
func TestMapKeyTables(t *testing.T) {
	for _, c := range []struct {
		keys, zones [][]string
	}{{rsMapKeys, rsZones}, {eMapKeys, eZones}} {
		if len(c.keys) != len(c.zones) {
			t.Fatalf("%d groups, zones have %d", len(c.keys), len(c.zones))
		}
		for g := range c.keys {
			if len(c.keys[g]) != len(c.zones[g]) {
				t.Fatalf("group %d: %d maps, zones have %d", g, len(c.keys[g]), len(c.zones[g]))
			}
		}
	}
	rs, split, links := map[string]bool{}, 0, 0
	for _, row := range rsMapKeys {
		for _, k := range row {
			rs[k] = true
		}
	}
	for _, row := range eMapKeys {
		for _, k := range row {
			switch {
			case k == "":
				links++
			case strings.HasSuffix(k, "@E"):
				split++
				if !rs[strings.TrimSuffix(k, "@E")] {
					t.Errorf("%s splits a map R/S does not have", k)
				}
			}
		}
	}
	if split != 47 || links != 5 {
		t.Fatalf("%d split maps, %d link rooms; the generator gave 47 and 5", split, links)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/gen3 -run MapKey`
Expected: FAIL to build: `undefined: MapKey`, `undefined: rsMapKeys`, `undefined: eMapKeys`.

- [ ] **Step 3: Write the implementation**

`backend/internal/gen3/mapkeys.go` (the function, then the two tables exactly as the generator prints them):

```go
package gen3

// MapKey is the map's pret constant (MAP_ROUTE101): the same place in all three games, so Pibs of
// different games meet there. "" for link rooms and maps out of range: no ghosts there.
//
// ponytail: an Emerald map splits off ("MAP_X@E") only when its size differs or over 15% of its
// metatiles do (47 maps); on the shared ones a ghost may stand on a tile that is a tree or a ledge in
// your game. Lower the threshold in the generator if it shows.
func MapKey(g Game, group, num int8) string {
	tab := rsMapKeys
	if g == Emerald {
		tab = eMapKeys
	}
	if group < 0 || int(group) >= len(tab) || num < 0 || int(num) >= len(tab[group]) {
		return ""
	}
	return tab[group][num]
}

// Generated from pret's data/maps and data/layouts (pokeruby, pokeemerald): [group][num] → map key.
// See the social plan 1 appendix.
var rsMapKeys = [][]string{
	{"MAP_PETALBURG_CITY", "MAP_SLATEPORT_CITY", "MAP_MAUVILLE_CITY", "MAP_RUSTBORO_CITY", "MAP_FORTREE_CITY", "MAP_LILYCOVE_CITY", "MAP_MOSSDEEP_CITY", "MAP_SOOTOPOLIS_CITY", "MAP_EVER_GRANDE_CITY", "MAP_LITTLEROOT_TOWN", "MAP_OLDALE_TOWN", "MAP_DEWFORD_TOWN", "MAP_LAVARIDGE_TOWN", "MAP_FALLARBOR_TOWN", "MAP_VERDANTURF_TOWN", "MAP_PACIFIDLOG_TOWN", "MAP_ROUTE101", "MAP_ROUTE102", "MAP_ROUTE103", "MAP_ROUTE104", "MAP_ROUTE105", "MAP_ROUTE106", "MAP_ROUTE107", "MAP_ROUTE108", "MAP_ROUTE109", "MAP_ROUTE110", "MAP_ROUTE111", "MAP_ROUTE112", "MAP_ROUTE113", "MAP_ROUTE114", "MAP_ROUTE115", "MAP_ROUTE116", "MAP_ROUTE117", "MAP_ROUTE118", "MAP_ROUTE119", "MAP_ROUTE120", "MAP_ROUTE121", "MAP_ROUTE122", "MAP_ROUTE123", "MAP_ROUTE124", "MAP_ROUTE125", "MAP_ROUTE126", "MAP_ROUTE127", "MAP_ROUTE128", "MAP_ROUTE129", "MAP_ROUTE130", "MAP_ROUTE131", "MAP_ROUTE132", "MAP_ROUTE133", "MAP_ROUTE134", "MAP_UNDERWATER1", "MAP_UNDERWATER2", "MAP_UNDERWATER3", "MAP_UNDERWATER4"},
	{"MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_1F", "MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_2F", "MAP_LITTLEROOT_TOWN_MAYS_HOUSE_1F", "MAP_LITTLEROOT_TOWN_MAYS_HOUSE_2F", "MAP_LITTLEROOT_TOWN_PROFESSOR_BIRCHS_LAB"},
	{"MAP_OLDALE_TOWN_HOUSE1", "MAP_OLDALE_TOWN_HOUSE2", "MAP_OLDALE_TOWN_POKEMON_CENTER_1F", "MAP_OLDALE_TOWN_POKEMON_CENTER_2F", "MAP_OLDALE_TOWN_MART"},
	{"MAP_DEWFORD_TOWN_HOUSE1", "MAP_DEWFORD_TOWN_POKEMON_CENTER_1F", "MAP_DEWFORD_TOWN_POKEMON_CENTER_2F", "MAP_DEWFORD_TOWN_GYM", "MAP_DEWFORD_TOWN_HALL", "MAP_DEWFORD_TOWN_HOUSE2"},
	{"MAP_LAVARIDGE_TOWN_HERB_SHOP", "MAP_LAVARIDGE_TOWN_GYM_1F", "MAP_LAVARIDGE_TOWN_GYM_B1F", "MAP_LAVARIDGE_TOWN_HOUSE", "MAP_LAVARIDGE_TOWN_MART", "MAP_LAVARIDGE_TOWN_POKEMON_CENTER_1F", "MAP_LAVARIDGE_TOWN_POKEMON_CENTER_2F"},
	{"MAP_FALLARBOR_TOWN_MART", "MAP_FALLARBOR_TOWN_CONTEST_LOBBY", "MAP_FALLARBOR_TOWN_CONTEST_HALL", "MAP_FALLARBOR_TOWN_POKEMON_CENTER_1F", "MAP_FALLARBOR_TOWN_POKEMON_CENTER_2F", "MAP_FALLARBOR_TOWN_HOUSE1", "MAP_FALLARBOR_TOWN_HOUSE2"},
	{"MAP_VERDANTURF_TOWN_CONTEST_LOBBY", "MAP_VERDANTURF_TOWN_CONTEST_HALL", "MAP_VERDANTURF_TOWN_MART", "MAP_VERDANTURF_TOWN_POKEMON_CENTER_1F", "MAP_VERDANTURF_TOWN_POKEMON_CENTER_2F", "MAP_VERDANTURF_TOWN_WANDAS_HOUSE", "MAP_VERDANTURF_TOWN_FRIENDSHIP_RATERS_HOUSE", "MAP_VERDANTURF_TOWN_HOUSE"},
	{"MAP_PACIFIDLOG_TOWN_POKEMON_CENTER_1F", "MAP_PACIFIDLOG_TOWN_POKEMON_CENTER_2F", "MAP_PACIFIDLOG_TOWN_HOUSE1", "MAP_PACIFIDLOG_TOWN_HOUSE2", "MAP_PACIFIDLOG_TOWN_HOUSE3", "MAP_PACIFIDLOG_TOWN_HOUSE4", "MAP_PACIFIDLOG_TOWN_HOUSE5"},
	{"MAP_PETALBURG_CITY_WALLYS_HOUSE", "MAP_PETALBURG_CITY_GYM", "MAP_PETALBURG_CITY_HOUSE1", "MAP_PETALBURG_CITY_HOUSE2", "MAP_PETALBURG_CITY_POKEMON_CENTER_1F", "MAP_PETALBURG_CITY_POKEMON_CENTER_2F", "MAP_PETALBURG_CITY_MART"},
	{"MAP_SLATEPORT_CITY_STERNS_SHIPYARD_1F", "MAP_SLATEPORT_CITY_STERNS_SHIPYARD_2F", "MAP_SLATEPORT_CITY_CONTEST_LOBBY", "MAP_SLATEPORT_CITY_CONTEST_HALL", "MAP_SLATEPORT_CITY_HOUSE1", "MAP_SLATEPORT_CITY_POKEMON_FAN_CLUB", "MAP_SLATEPORT_CITY_OCEANIC_MUSEUM_1F", "MAP_SLATEPORT_CITY_OCEANIC_MUSEUM_2F", "MAP_SLATEPORT_CITY_HARBOR", "MAP_SLATEPORT_CITY_HOUSE2", "MAP_SLATEPORT_CITY_POKEMON_CENTER_1F", "MAP_SLATEPORT_CITY_POKEMON_CENTER_2F", "MAP_SLATEPORT_CITY_MART"},
	{"MAP_MAUVILLE_CITY_GYM", "MAP_MAUVILLE_CITY_BIKE_SHOP", "MAP_MAUVILLE_CITY_HOUSE1", "MAP_MAUVILLE_CITY_GAME_CORNER", "MAP_MAUVILLE_CITY_HOUSE2", "MAP_MAUVILLE_CITY_POKEMON_CENTER_1F", "MAP_MAUVILLE_CITY_POKEMON_CENTER_2F", "MAP_MAUVILLE_CITY_MART"},
	{"MAP_RUSTBORO_CITY_DEVON_CORP_1F", "MAP_RUSTBORO_CITY_DEVON_CORP_2F", "MAP_RUSTBORO_CITY_DEVON_CORP_3F", "MAP_RUSTBORO_CITY_GYM", "MAP_RUSTBORO_CITY_POKEMON_SCHOOL", "MAP_RUSTBORO_CITY_POKEMON_CENTER_1F", "MAP_RUSTBORO_CITY_POKEMON_CENTER_2F", "MAP_RUSTBORO_CITY_MART", "MAP_RUSTBORO_CITY_FLAT1_1F", "MAP_RUSTBORO_CITY_FLAT1_2F", "MAP_RUSTBORO_CITY_HOUSE1", "MAP_RUSTBORO_CITY_CUTTERS_HOUSE", "MAP_RUSTBORO_CITY_HOUSE2", "MAP_RUSTBORO_CITY_FLAT2_1F", "MAP_RUSTBORO_CITY_FLAT2_2F", "MAP_RUSTBORO_CITY_FLAT2_3F", "MAP_RUSTBORO_CITY_HOUSE3"},
	{"MAP_FORTREE_CITY_HOUSE1", "MAP_FORTREE_CITY_GYM", "MAP_FORTREE_CITY_POKEMON_CENTER_1F", "MAP_FORTREE_CITY_POKEMON_CENTER_2F", "MAP_FORTREE_CITY_MART", "MAP_FORTREE_CITY_HOUSE2", "MAP_FORTREE_CITY_HOUSE3", "MAP_FORTREE_CITY_HOUSE4", "MAP_FORTREE_CITY_HOUSE5", "MAP_FORTREE_CITY_DECORATION_SHOP"},
	{"MAP_LILYCOVE_CITY_COVE_LILY_MOTEL_1F", "MAP_LILYCOVE_CITY_COVE_LILY_MOTEL_2F", "MAP_LILYCOVE_CITY_LILYCOVE_MUSEUM_1F", "MAP_LILYCOVE_CITY_LILYCOVE_MUSEUM_2F", "MAP_LILYCOVE_CITY_CONTEST_LOBBY", "MAP_LILYCOVE_CITY_CONTEST_HALL", "MAP_LILYCOVE_CITY_POKEMON_CENTER_1F", "MAP_LILYCOVE_CITY_POKEMON_CENTER_2F", "MAP_LILYCOVE_CITY_UNUSED_MART", "MAP_LILYCOVE_CITY_POKEMON_TRAINER_FAN_CLUB", "MAP_LILYCOVE_CITY_HARBOR", "MAP_LILYCOVE_CITY_EMPTY_MAP", "MAP_LILYCOVE_CITY_MOVE_DELETERS_HOUSE", "MAP_LILYCOVE_CITY_HOUSE1", "MAP_LILYCOVE_CITY_HOUSE2", "MAP_LILYCOVE_CITY_HOUSE3", "MAP_LILYCOVE_CITY_HOUSE4", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_1F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_2F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_3F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_4F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_5F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_ROOFTOP", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_ELEVATOR"},
	{"MAP_MOSSDEEP_CITY_GYM", "MAP_MOSSDEEP_CITY_HOUSE1", "MAP_MOSSDEEP_CITY_HOUSE2", "MAP_MOSSDEEP_CITY_POKEMON_CENTER_1F", "MAP_MOSSDEEP_CITY_POKEMON_CENTER_2F", "MAP_MOSSDEEP_CITY_MART", "MAP_MOSSDEEP_CITY_HOUSE3", "MAP_MOSSDEEP_CITY_STEVENS_HOUSE", "MAP_MOSSDEEP_CITY_HOUSE4", "MAP_MOSSDEEP_CITY_SPACE_CENTER_1F", "MAP_MOSSDEEP_CITY_SPACE_CENTER_2F", "MAP_MOSSDEEP_CITY_GAME_CORNER_1F", "MAP_MOSSDEEP_CITY_GAME_CORNER_B1F"},
	{"MAP_SOOTOPOLIS_CITY_GYM_1F", "MAP_SOOTOPOLIS_CITY_GYM_B1F", "MAP_SOOTOPOLIS_CITY_POKEMON_CENTER_1F", "MAP_SOOTOPOLIS_CITY_POKEMON_CENTER_2F", "MAP_SOOTOPOLIS_CITY_MART", "MAP_SOOTOPOLIS_CITY_HOUSE1", "MAP_SOOTOPOLIS_CITY_HOUSE2", "MAP_SOOTOPOLIS_CITY_HOUSE3", "MAP_SOOTOPOLIS_CITY_HOUSE4", "MAP_SOOTOPOLIS_CITY_HOUSE5", "MAP_SOOTOPOLIS_CITY_HOUSE6", "MAP_SOOTOPOLIS_CITY_HOUSE7", "MAP_SOOTOPOLIS_CITY_HOUSE8"},
	{"MAP_EVER_GRANDE_CITY_SIDNEYS_ROOM", "MAP_EVER_GRANDE_CITY_PHOEBES_ROOM", "MAP_EVER_GRANDE_CITY_GLACIAS_ROOM", "MAP_EVER_GRANDE_CITY_DRAKES_ROOM", "MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM", "MAP_EVER_GRANDE_CITY_CORRIDOR1", "MAP_EVER_GRANDE_CITY_CORRIDOR2", "MAP_EVER_GRANDE_CITY_CORRIDOR3", "MAP_EVER_GRANDE_CITY_CORRIDOR4", "MAP_EVER_GRANDE_CITY_CORRIDOR5", "MAP_EVER_GRANDE_CITY_POKEMON_LEAGUE", "MAP_EVER_GRANDE_CITY_HALL_OF_FAME", "MAP_EVER_GRANDE_CITY_POKEMON_CENTER_1F", "MAP_EVER_GRANDE_CITY_POKEMON_CENTER_2F"},
	{"MAP_ROUTE104_MR_BRINEYS_HOUSE", "MAP_ROUTE104_PRETTY_PETAL_FLOWER_SHOP"},
	{"MAP_ROUTE111_WINSTRATE_FAMILYS_HOUSE", "MAP_ROUTE111_OLD_LADYS_REST_STOP"},
	{"MAP_ROUTE112_CABLE_CAR_STATION", "MAP_MT_CHIMNEY_CABLE_CAR_STATION"},
	{"MAP_ROUTE114_FOSSIL_MANIACS_HOUSE", "MAP_ROUTE114_FOSSIL_MANIACS_TUNNEL", "MAP_ROUTE114_LANETTES_HOUSE"},
	{"MAP_ROUTE116_TUNNELERS_REST_HOUSE"},
	{"MAP_ROUTE117_POKEMON_DAY_CARE"},
	{"MAP_ROUTE121_SAFARI_ZONE_ENTRANCE"},
	{"MAP_METEOR_FALLS_1F_1R", "MAP_METEOR_FALLS_1F_2R", "MAP_METEOR_FALLS_B1F_1R", "MAP_METEOR_FALLS_B1F_2R", "MAP_RUSTURF_TUNNEL", "MAP_UNDERWATER_SOOTOPOLIS_CITY", "MAP_DESERT_RUINS", "MAP_GRANITE_CAVE_1F", "MAP_GRANITE_CAVE_B1F", "MAP_GRANITE_CAVE_B2F", "MAP_GRANITE_CAVE_STEVENS_ROOM", "MAP_PETALBURG_WOODS", "MAP_MT_CHIMNEY", "MAP_JAGGED_PASS", "MAP_FIERY_PATH", "MAP_MT_PYRE_1F", "MAP_MT_PYRE_2F", "MAP_MT_PYRE_3F", "MAP_MT_PYRE_4F", "MAP_MT_PYRE_5F", "MAP_MT_PYRE_6F", "MAP_MT_PYRE_EXTERIOR", "MAP_MT_PYRE_SUMMIT", "MAP_AQUA_HIDEOUT_1F", "MAP_AQUA_HIDEOUT_B1F", "MAP_AQUA_HIDEOUT_B2F", "MAP_UNDERWATER_SEAFLOOR_CAVERN", "MAP_SEAFLOOR_CAVERN_ENTRANCE", "MAP_SEAFLOOR_CAVERN_ROOM1", "MAP_SEAFLOOR_CAVERN_ROOM2", "MAP_SEAFLOOR_CAVERN_ROOM3", "MAP_SEAFLOOR_CAVERN_ROOM4", "MAP_SEAFLOOR_CAVERN_ROOM5", "MAP_SEAFLOOR_CAVERN_ROOM6", "MAP_SEAFLOOR_CAVERN_ROOM7", "MAP_SEAFLOOR_CAVERN_ROOM8", "MAP_SEAFLOOR_CAVERN_ROOM9", "MAP_CAVE_OF_ORIGIN_ENTRANCE", "MAP_CAVE_OF_ORIGIN_1F", "MAP_CAVE_OF_ORIGIN_B1F", "MAP_CAVE_OF_ORIGIN_B2F", "MAP_CAVE_OF_ORIGIN_B3F", "MAP_CAVE_OF_ORIGIN_B4F", "MAP_VICTORY_ROAD_1F", "MAP_VICTORY_ROAD_B1F", "MAP_VICTORY_ROAD_B2F", "MAP_SHOAL_CAVE_LOW_TIDE_ENTRANCE_ROOM", "MAP_SHOAL_CAVE_LOW_TIDE_INNER_ROOM", "MAP_SHOAL_CAVE_LOW_TIDE_STAIRS_ROOM", "MAP_SHOAL_CAVE_LOW_TIDE_LOWER_ROOM", "MAP_SHOAL_CAVE_HIGH_TIDE_ENTRANCE_ROOM", "MAP_SHOAL_CAVE_HIGH_TIDE_INNER_ROOM", "MAP_NEW_MAUVILLE_ENTRANCE", "MAP_NEW_MAUVILLE_INSIDE", "MAP_ABANDONED_SHIP_DECK", "MAP_ABANDONED_SHIP_CORRIDORS_1F", "MAP_ABANDONED_SHIP_ROOMS_1F", "MAP_ABANDONED_SHIP_CORRIDORS_B1F", "MAP_ABANDONED_SHIP_ROOMS_B1F", "MAP_ABANDONED_SHIP_ROOMS2_B1F", "MAP_ABANDONED_SHIP_UNDERWATER1", "MAP_ABANDONED_SHIP_ROOM_B1F", "MAP_ABANDONED_SHIP_ROOMS2_1F", "MAP_ABANDONED_SHIP_CAPTAINS_OFFICE", "MAP_ABANDONED_SHIP_UNDERWATER2", "MAP_ABANDONED_SHIP_HIDDEN_FLOOR_CORRIDORS", "MAP_ABANDONED_SHIP_HIDDEN_FLOOR_ROOMS", "MAP_ISLAND_CAVE", "MAP_ANCIENT_TOMB", "MAP_UNDERWATER_ROUTE134", "MAP_UNDERWATER_SEALED_CHAMBER", "MAP_SEALED_CHAMBER_OUTER_ROOM", "MAP_SEALED_CHAMBER_INNER_ROOM", "MAP_SCORCHED_SLAB", "MAP_MAGMA_HIDEOUT_1F", "MAP_MAGMA_HIDEOUT_B1F", "MAP_MAGMA_HIDEOUT_B2F", "MAP_SKY_PILLAR_ENTRANCE", "MAP_SKY_PILLAR_OUTSIDE", "MAP_SKY_PILLAR_1F", "MAP_SKY_PILLAR_2F", "MAP_SKY_PILLAR_3F", "MAP_SKY_PILLAR_4F", "MAP_SHOAL_CAVE_LOW_TIDE_ICE_ROOM", "MAP_SKY_PILLAR_5F", "MAP_SKY_PILLAR_TOP"},
	{"MAP_SECRET_BASE_RED_CAVE1", "MAP_SECRET_BASE_BROWN_CAVE1", "MAP_SECRET_BASE_BLUE_CAVE1", "MAP_SECRET_BASE_YELLOW_CAVE1", "MAP_SECRET_BASE_TREE1", "MAP_SECRET_BASE_SHRUB1", "MAP_SECRET_BASE_RED_CAVE2", "MAP_SECRET_BASE_BROWN_CAVE2", "MAP_SECRET_BASE_BLUE_CAVE2", "MAP_SECRET_BASE_YELLOW_CAVE2", "MAP_SECRET_BASE_TREE2", "MAP_SECRET_BASE_SHRUB2", "MAP_SECRET_BASE_RED_CAVE3", "MAP_SECRET_BASE_BROWN_CAVE3", "MAP_SECRET_BASE_BLUE_CAVE3", "MAP_SECRET_BASE_YELLOW_CAVE3", "MAP_SECRET_BASE_TREE3", "MAP_SECRET_BASE_SHRUB3", "MAP_SECRET_BASE_RED_CAVE4", "MAP_SECRET_BASE_BROWN_CAVE4", "MAP_SECRET_BASE_BLUE_CAVE4", "MAP_SECRET_BASE_YELLOW_CAVE4", "MAP_SECRET_BASE_TREE4", "MAP_SECRET_BASE_SHRUB4", "", "", "", "", "MAP_LINK_CONTEST_ROOM1", "MAP_UNKNOWN_MAP_25_29", "MAP_UNKNOWN_MAP_25_30", "MAP_UNKNOWN_MAP_25_31", "MAP_UNKNOWN_MAP_25_32", "MAP_UNKNOWN_MAP_25_33", "MAP_UNKNOWN_MAP_25_34", "MAP_LINK_CONTEST_ROOM2", "MAP_LINK_CONTEST_ROOM3", "MAP_LINK_CONTEST_ROOM4", "MAP_LINK_CONTEST_ROOM5", "MAP_LINK_CONTEST_ROOM6", "MAP_INSIDE_OF_TRUCK", "MAP_SS_TIDAL_CORRIDOR", "MAP_SS_TIDAL_LOWER_DECK", "MAP_SS_TIDAL_ROOMS"},
	{"MAP_SAFARI_ZONE_NORTHWEST", "MAP_SAFARI_ZONE_NORTHEAST", "MAP_SAFARI_ZONE_SOUTHWEST", "MAP_SAFARI_ZONE_SOUTHEAST", "MAP_BATTLE_TOWER_OUTSIDE", "MAP_BATTLE_TOWER_LOBBY", "MAP_BATTLE_TOWER_ELEVATOR", "MAP_BATTLE_TOWER_CORRIDOR", "MAP_BATTLE_TOWER_BATTLE_ROOM", "MAP_SOUTHERN_ISLAND_EXTERIOR", "MAP_SOUTHERN_ISLAND_INTERIOR", "MAP_SAFARI_ZONE_REST_HOUSE"},
	{"MAP_ROUTE104_PROTOTYPE", "MAP_ROUTE104_PROTOTYPE_PRETTY_PETAL_FLOWER_SHOP"},
	{"MAP_ROUTE109_SEASHORE_HOUSE"},
	{"MAP_ROUTE110_TRICK_HOUSE_ENTRANCE", "MAP_ROUTE110_TRICK_HOUSE_END", "MAP_ROUTE110_TRICK_HOUSE_CORRIDOR", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE1", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE2", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE3", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE4", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE5", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE6", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE7", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE8", "MAP_ROUTE110_SEASIDE_CYCLING_ROAD_SOUTH_ENTRANCE", "MAP_ROUTE110_SEASIDE_CYCLING_ROAD_NORTH_ENTRANCE"},
	{"MAP_ROUTE113_GLASS_WORKSHOP"},
	{"MAP_ROUTE123_BERRY_MASTERS_HOUSE"},
	{"MAP_ROUTE119_WEATHER_INSTITUTE_1F", "MAP_ROUTE119_WEATHER_INSTITUTE_2F", "MAP_ROUTE119_HOUSE"},
	{"MAP_ROUTE124_DIVING_TREASURE_HUNTERS_HOUSE"},
}

var eMapKeys = [][]string{
	{"MAP_PETALBURG_CITY", "MAP_SLATEPORT_CITY", "MAP_MAUVILLE_CITY", "MAP_RUSTBORO_CITY", "MAP_FORTREE_CITY", "MAP_LILYCOVE_CITY", "MAP_MOSSDEEP_CITY", "MAP_SOOTOPOLIS_CITY", "MAP_EVER_GRANDE_CITY", "MAP_LITTLEROOT_TOWN", "MAP_OLDALE_TOWN", "MAP_DEWFORD_TOWN", "MAP_LAVARIDGE_TOWN", "MAP_FALLARBOR_TOWN", "MAP_VERDANTURF_TOWN", "MAP_PACIFIDLOG_TOWN", "MAP_ROUTE101", "MAP_ROUTE102", "MAP_ROUTE103@E", "MAP_ROUTE104", "MAP_ROUTE105", "MAP_ROUTE106", "MAP_ROUTE107", "MAP_ROUTE108", "MAP_ROUTE109@E", "MAP_ROUTE110", "MAP_ROUTE111", "MAP_ROUTE112", "MAP_ROUTE113", "MAP_ROUTE114", "MAP_ROUTE115", "MAP_ROUTE116", "MAP_ROUTE117", "MAP_ROUTE118", "MAP_ROUTE119", "MAP_ROUTE120", "MAP_ROUTE121", "MAP_ROUTE122", "MAP_ROUTE123", "MAP_ROUTE124", "MAP_ROUTE125", "MAP_ROUTE126", "MAP_ROUTE127", "MAP_ROUTE128", "MAP_ROUTE129", "MAP_ROUTE130", "MAP_ROUTE131", "MAP_ROUTE132", "MAP_ROUTE133", "MAP_ROUTE134", "MAP_UNDERWATER_ROUTE124", "MAP_UNDERWATER_ROUTE126", "MAP_UNDERWATER_ROUTE127", "MAP_UNDERWATER_ROUTE128", "MAP_UNDERWATER_ROUTE129", "MAP_UNDERWATER_ROUTE105", "MAP_UNDERWATER_ROUTE125"},
	{"MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_1F", "MAP_LITTLEROOT_TOWN_BRENDANS_HOUSE_2F", "MAP_LITTLEROOT_TOWN_MAYS_HOUSE_1F@E", "MAP_LITTLEROOT_TOWN_MAYS_HOUSE_2F@E", "MAP_LITTLEROOT_TOWN_PROFESSOR_BIRCHS_LAB"},
	{"MAP_OLDALE_TOWN_HOUSE1", "MAP_OLDALE_TOWN_HOUSE2", "MAP_OLDALE_TOWN_POKEMON_CENTER_1F", "MAP_OLDALE_TOWN_POKEMON_CENTER_2F@E", "MAP_OLDALE_TOWN_MART"},
	{"MAP_DEWFORD_TOWN_HOUSE1", "MAP_DEWFORD_TOWN_POKEMON_CENTER_1F", "MAP_DEWFORD_TOWN_POKEMON_CENTER_2F@E", "MAP_DEWFORD_TOWN_GYM@E", "MAP_DEWFORD_TOWN_HALL", "MAP_DEWFORD_TOWN_HOUSE2"},
	{"MAP_LAVARIDGE_TOWN_HERB_SHOP", "MAP_LAVARIDGE_TOWN_GYM_1F@E", "MAP_LAVARIDGE_TOWN_GYM_B1F@E", "MAP_LAVARIDGE_TOWN_HOUSE", "MAP_LAVARIDGE_TOWN_MART", "MAP_LAVARIDGE_TOWN_POKEMON_CENTER_1F", "MAP_LAVARIDGE_TOWN_POKEMON_CENTER_2F@E"},
	{"MAP_FALLARBOR_TOWN_MART", "MAP_FALLARBOR_TOWN_BATTLE_TENT_LOBBY", "MAP_FALLARBOR_TOWN_BATTLE_TENT_CORRIDOR", "MAP_FALLARBOR_TOWN_BATTLE_TENT_BATTLE_ROOM", "MAP_FALLARBOR_TOWN_POKEMON_CENTER_1F", "MAP_FALLARBOR_TOWN_POKEMON_CENTER_2F@E", "MAP_FALLARBOR_TOWN_COZMOS_HOUSE", "MAP_FALLARBOR_TOWN_MOVE_RELEARNERS_HOUSE"},
	{"MAP_VERDANTURF_TOWN_BATTLE_TENT_LOBBY", "MAP_VERDANTURF_TOWN_BATTLE_TENT_CORRIDOR", "MAP_VERDANTURF_TOWN_BATTLE_TENT_BATTLE_ROOM", "MAP_VERDANTURF_TOWN_MART", "MAP_VERDANTURF_TOWN_POKEMON_CENTER_1F", "MAP_VERDANTURF_TOWN_POKEMON_CENTER_2F@E", "MAP_VERDANTURF_TOWN_WANDAS_HOUSE", "MAP_VERDANTURF_TOWN_FRIENDSHIP_RATERS_HOUSE", "MAP_VERDANTURF_TOWN_HOUSE"},
	{"MAP_PACIFIDLOG_TOWN_POKEMON_CENTER_1F", "MAP_PACIFIDLOG_TOWN_POKEMON_CENTER_2F@E", "MAP_PACIFIDLOG_TOWN_HOUSE1", "MAP_PACIFIDLOG_TOWN_HOUSE2", "MAP_PACIFIDLOG_TOWN_HOUSE3", "MAP_PACIFIDLOG_TOWN_HOUSE4", "MAP_PACIFIDLOG_TOWN_HOUSE5"},
	{"MAP_PETALBURG_CITY_WALLYS_HOUSE", "MAP_PETALBURG_CITY_GYM@E", "MAP_PETALBURG_CITY_HOUSE1", "MAP_PETALBURG_CITY_HOUSE2", "MAP_PETALBURG_CITY_POKEMON_CENTER_1F", "MAP_PETALBURG_CITY_POKEMON_CENTER_2F@E", "MAP_PETALBURG_CITY_MART"},
	{"MAP_SLATEPORT_CITY_STERNS_SHIPYARD_1F", "MAP_SLATEPORT_CITY_STERNS_SHIPYARD_2F", "MAP_SLATEPORT_CITY_BATTLE_TENT_LOBBY", "MAP_SLATEPORT_CITY_BATTLE_TENT_CORRIDOR", "MAP_SLATEPORT_CITY_BATTLE_TENT_BATTLE_ROOM", "MAP_SLATEPORT_CITY_NAME_RATERS_HOUSE", "MAP_SLATEPORT_CITY_POKEMON_FAN_CLUB", "MAP_SLATEPORT_CITY_OCEANIC_MUSEUM_1F", "MAP_SLATEPORT_CITY_OCEANIC_MUSEUM_2F", "MAP_SLATEPORT_CITY_HARBOR", "MAP_SLATEPORT_CITY_HOUSE", "MAP_SLATEPORT_CITY_POKEMON_CENTER_1F", "MAP_SLATEPORT_CITY_POKEMON_CENTER_2F@E", "MAP_SLATEPORT_CITY_MART"},
	{"MAP_MAUVILLE_CITY_GYM@E", "MAP_MAUVILLE_CITY_BIKE_SHOP", "MAP_MAUVILLE_CITY_HOUSE1", "MAP_MAUVILLE_CITY_GAME_CORNER", "MAP_MAUVILLE_CITY_HOUSE2", "MAP_MAUVILLE_CITY_POKEMON_CENTER_1F", "MAP_MAUVILLE_CITY_POKEMON_CENTER_2F@E", "MAP_MAUVILLE_CITY_MART"},
	{"MAP_RUSTBORO_CITY_DEVON_CORP_1F", "MAP_RUSTBORO_CITY_DEVON_CORP_2F", "MAP_RUSTBORO_CITY_DEVON_CORP_3F", "MAP_RUSTBORO_CITY_GYM@E", "MAP_RUSTBORO_CITY_POKEMON_SCHOOL", "MAP_RUSTBORO_CITY_POKEMON_CENTER_1F", "MAP_RUSTBORO_CITY_POKEMON_CENTER_2F@E", "MAP_RUSTBORO_CITY_MART", "MAP_RUSTBORO_CITY_FLAT1_1F", "MAP_RUSTBORO_CITY_FLAT1_2F@E", "MAP_RUSTBORO_CITY_HOUSE1", "MAP_RUSTBORO_CITY_CUTTERS_HOUSE", "MAP_RUSTBORO_CITY_HOUSE2", "MAP_RUSTBORO_CITY_FLAT2_1F", "MAP_RUSTBORO_CITY_FLAT2_2F", "MAP_RUSTBORO_CITY_FLAT2_3F", "MAP_RUSTBORO_CITY_HOUSE3"},
	{"MAP_FORTREE_CITY_HOUSE1", "MAP_FORTREE_CITY_GYM@E", "MAP_FORTREE_CITY_POKEMON_CENTER_1F", "MAP_FORTREE_CITY_POKEMON_CENTER_2F@E", "MAP_FORTREE_CITY_MART", "MAP_FORTREE_CITY_HOUSE2", "MAP_FORTREE_CITY_HOUSE3", "MAP_FORTREE_CITY_HOUSE4", "MAP_FORTREE_CITY_HOUSE5", "MAP_FORTREE_CITY_DECORATION_SHOP"},
	{"MAP_LILYCOVE_CITY_COVE_LILY_MOTEL_1F", "MAP_LILYCOVE_CITY_COVE_LILY_MOTEL_2F", "MAP_LILYCOVE_CITY_LILYCOVE_MUSEUM_1F", "MAP_LILYCOVE_CITY_LILYCOVE_MUSEUM_2F", "MAP_LILYCOVE_CITY_CONTEST_LOBBY@E", "MAP_LILYCOVE_CITY_CONTEST_HALL", "MAP_LILYCOVE_CITY_POKEMON_CENTER_1F", "MAP_LILYCOVE_CITY_POKEMON_CENTER_2F@E", "MAP_LILYCOVE_CITY_UNUSED_MART", "MAP_LILYCOVE_CITY_POKEMON_TRAINER_FAN_CLUB", "MAP_LILYCOVE_CITY_HARBOR", "MAP_LILYCOVE_CITY_MOVE_DELETERS_HOUSE", "MAP_LILYCOVE_CITY_HOUSE1", "MAP_LILYCOVE_CITY_HOUSE2", "MAP_LILYCOVE_CITY_HOUSE3", "MAP_LILYCOVE_CITY_HOUSE4", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_1F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_2F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_3F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_4F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_5F", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_ROOFTOP", "MAP_LILYCOVE_CITY_DEPARTMENT_STORE_ELEVATOR@E"},
	{"MAP_MOSSDEEP_CITY_GYM@E", "MAP_MOSSDEEP_CITY_HOUSE1", "MAP_MOSSDEEP_CITY_HOUSE2", "MAP_MOSSDEEP_CITY_POKEMON_CENTER_1F", "MAP_MOSSDEEP_CITY_POKEMON_CENTER_2F@E", "MAP_MOSSDEEP_CITY_MART", "MAP_MOSSDEEP_CITY_HOUSE3", "MAP_MOSSDEEP_CITY_STEVENS_HOUSE", "MAP_MOSSDEEP_CITY_HOUSE4", "MAP_MOSSDEEP_CITY_SPACE_CENTER_1F", "MAP_MOSSDEEP_CITY_SPACE_CENTER_2F", "MAP_MOSSDEEP_CITY_GAME_CORNER_1F@E", "MAP_MOSSDEEP_CITY_GAME_CORNER_B1F"},
	{"MAP_SOOTOPOLIS_CITY_GYM_1F", "MAP_SOOTOPOLIS_CITY_GYM_B1F@E", "MAP_SOOTOPOLIS_CITY_POKEMON_CENTER_1F", "MAP_SOOTOPOLIS_CITY_POKEMON_CENTER_2F@E", "MAP_SOOTOPOLIS_CITY_MART", "MAP_SOOTOPOLIS_CITY_HOUSE1", "MAP_SOOTOPOLIS_CITY_HOUSE2", "MAP_SOOTOPOLIS_CITY_HOUSE3", "MAP_SOOTOPOLIS_CITY_HOUSE4", "MAP_SOOTOPOLIS_CITY_HOUSE5", "MAP_SOOTOPOLIS_CITY_HOUSE6", "MAP_SOOTOPOLIS_CITY_HOUSE7", "MAP_SOOTOPOLIS_CITY_LOTAD_AND_SEEDOT_HOUSE", "MAP_SOOTOPOLIS_CITY_MYSTERY_EVENTS_HOUSE_1F", "MAP_SOOTOPOLIS_CITY_MYSTERY_EVENTS_HOUSE_B1F"},
	{"MAP_EVER_GRANDE_CITY_SIDNEYS_ROOM", "MAP_EVER_GRANDE_CITY_PHOEBES_ROOM", "MAP_EVER_GRANDE_CITY_GLACIAS_ROOM", "MAP_EVER_GRANDE_CITY_DRAKES_ROOM", "MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM", "MAP_EVER_GRANDE_CITY_HALL1", "MAP_EVER_GRANDE_CITY_HALL2", "MAP_EVER_GRANDE_CITY_HALL3", "MAP_EVER_GRANDE_CITY_HALL4", "MAP_EVER_GRANDE_CITY_HALL5", "MAP_EVER_GRANDE_CITY_POKEMON_LEAGUE_1F", "MAP_EVER_GRANDE_CITY_HALL_OF_FAME", "MAP_EVER_GRANDE_CITY_POKEMON_CENTER_1F", "MAP_EVER_GRANDE_CITY_POKEMON_CENTER_2F@E", "MAP_EVER_GRANDE_CITY_POKEMON_LEAGUE_2F"},
	{"MAP_ROUTE104_MR_BRINEYS_HOUSE", "MAP_ROUTE104_PRETTY_PETAL_FLOWER_SHOP"},
	{"MAP_ROUTE111_WINSTRATE_FAMILYS_HOUSE", "MAP_ROUTE111_OLD_LADYS_REST_STOP"},
	{"MAP_ROUTE112_CABLE_CAR_STATION", "MAP_MT_CHIMNEY_CABLE_CAR_STATION"},
	{"MAP_ROUTE114_FOSSIL_MANIACS_HOUSE", "MAP_ROUTE114_FOSSIL_MANIACS_TUNNEL", "MAP_ROUTE114_LANETTES_HOUSE"},
	{"MAP_ROUTE116_TUNNELERS_REST_HOUSE"},
	{"MAP_ROUTE117_POKEMON_DAY_CARE"},
	{"MAP_ROUTE121_SAFARI_ZONE_ENTRANCE"},
	{"MAP_METEOR_FALLS_1F_1R", "MAP_METEOR_FALLS_1F_2R", "MAP_METEOR_FALLS_B1F_1R", "MAP_METEOR_FALLS_B1F_2R", "MAP_RUSTURF_TUNNEL", "MAP_UNDERWATER_SOOTOPOLIS_CITY", "MAP_DESERT_RUINS", "MAP_GRANITE_CAVE_1F", "MAP_GRANITE_CAVE_B1F", "MAP_GRANITE_CAVE_B2F", "MAP_GRANITE_CAVE_STEVENS_ROOM", "MAP_PETALBURG_WOODS", "MAP_MT_CHIMNEY", "MAP_JAGGED_PASS", "MAP_FIERY_PATH", "MAP_MT_PYRE_1F", "MAP_MT_PYRE_2F", "MAP_MT_PYRE_3F", "MAP_MT_PYRE_4F", "MAP_MT_PYRE_5F", "MAP_MT_PYRE_6F", "MAP_MT_PYRE_EXTERIOR", "MAP_MT_PYRE_SUMMIT", "MAP_AQUA_HIDEOUT_1F", "MAP_AQUA_HIDEOUT_B1F", "MAP_AQUA_HIDEOUT_B2F", "MAP_UNDERWATER_SEAFLOOR_CAVERN", "MAP_SEAFLOOR_CAVERN_ENTRANCE", "MAP_SEAFLOOR_CAVERN_ROOM1", "MAP_SEAFLOOR_CAVERN_ROOM2@E", "MAP_SEAFLOOR_CAVERN_ROOM3@E", "MAP_SEAFLOOR_CAVERN_ROOM4", "MAP_SEAFLOOR_CAVERN_ROOM5", "MAP_SEAFLOOR_CAVERN_ROOM6", "MAP_SEAFLOOR_CAVERN_ROOM7", "MAP_SEAFLOOR_CAVERN_ROOM8", "MAP_SEAFLOOR_CAVERN_ROOM9", "MAP_CAVE_OF_ORIGIN_ENTRANCE", "MAP_CAVE_OF_ORIGIN_1F", "MAP_CAVE_OF_ORIGIN_UNUSED_RUBY_SAPPHIRE_MAP1", "MAP_CAVE_OF_ORIGIN_UNUSED_RUBY_SAPPHIRE_MAP2", "MAP_CAVE_OF_ORIGIN_UNUSED_RUBY_SAPPHIRE_MAP3", "MAP_CAVE_OF_ORIGIN_B1F@E", "MAP_VICTORY_ROAD_1F", "MAP_VICTORY_ROAD_B1F", "MAP_VICTORY_ROAD_B2F", "MAP_SHOAL_CAVE_LOW_TIDE_ENTRANCE_ROOM", "MAP_SHOAL_CAVE_LOW_TIDE_INNER_ROOM", "MAP_SHOAL_CAVE_LOW_TIDE_STAIRS_ROOM", "MAP_SHOAL_CAVE_LOW_TIDE_LOWER_ROOM", "MAP_SHOAL_CAVE_HIGH_TIDE_ENTRANCE_ROOM", "MAP_SHOAL_CAVE_HIGH_TIDE_INNER_ROOM", "MAP_NEW_MAUVILLE_ENTRANCE", "MAP_NEW_MAUVILLE_INSIDE", "MAP_ABANDONED_SHIP_DECK", "MAP_ABANDONED_SHIP_CORRIDORS_1F", "MAP_ABANDONED_SHIP_ROOMS_1F", "MAP_ABANDONED_SHIP_CORRIDORS_B1F", "MAP_ABANDONED_SHIP_ROOMS_B1F", "MAP_ABANDONED_SHIP_ROOMS2_B1F", "MAP_ABANDONED_SHIP_UNDERWATER1", "MAP_ABANDONED_SHIP_ROOM_B1F", "MAP_ABANDONED_SHIP_ROOMS2_1F", "MAP_ABANDONED_SHIP_CAPTAINS_OFFICE", "MAP_ABANDONED_SHIP_UNDERWATER2", "MAP_ABANDONED_SHIP_HIDDEN_FLOOR_CORRIDORS", "MAP_ABANDONED_SHIP_HIDDEN_FLOOR_ROOMS", "MAP_ISLAND_CAVE", "MAP_ANCIENT_TOMB", "MAP_UNDERWATER_ROUTE134", "MAP_UNDERWATER_SEALED_CHAMBER", "MAP_SEALED_CHAMBER_OUTER_ROOM", "MAP_SEALED_CHAMBER_INNER_ROOM", "MAP_SCORCHED_SLAB", "MAP_AQUA_HIDEOUT_UNUSED_RUBY_MAP1", "MAP_AQUA_HIDEOUT_UNUSED_RUBY_MAP2", "MAP_AQUA_HIDEOUT_UNUSED_RUBY_MAP3", "MAP_SKY_PILLAR_ENTRANCE", "MAP_SKY_PILLAR_OUTSIDE", "MAP_SKY_PILLAR_1F", "MAP_SKY_PILLAR_2F", "MAP_SKY_PILLAR_3F", "MAP_SKY_PILLAR_4F", "MAP_SHOAL_CAVE_LOW_TIDE_ICE_ROOM", "MAP_SKY_PILLAR_5F", "MAP_SKY_PILLAR_TOP@E", "MAP_MAGMA_HIDEOUT_1F@E", "MAP_MAGMA_HIDEOUT_2F_1R", "MAP_MAGMA_HIDEOUT_2F_2R", "MAP_MAGMA_HIDEOUT_3F_1R", "MAP_MAGMA_HIDEOUT_3F_2R", "MAP_MAGMA_HIDEOUT_4F", "MAP_MAGMA_HIDEOUT_3F_3R", "MAP_MAGMA_HIDEOUT_2F_3R", "MAP_MIRAGE_TOWER_1F", "MAP_MIRAGE_TOWER_2F", "MAP_MIRAGE_TOWER_3F", "MAP_MIRAGE_TOWER_4F", "MAP_DESERT_UNDERPASS", "MAP_ARTISAN_CAVE_B1F", "MAP_ARTISAN_CAVE_1F", "MAP_UNDERWATER_MARINE_CAVE", "MAP_MARINE_CAVE_ENTRANCE", "MAP_MARINE_CAVE_END", "MAP_TERRA_CAVE_ENTRANCE", "MAP_TERRA_CAVE_END", "MAP_ALTERING_CAVE", "MAP_METEOR_FALLS_STEVENS_CAVE"},
	{"MAP_SECRET_BASE_RED_CAVE1", "MAP_SECRET_BASE_BROWN_CAVE1", "MAP_SECRET_BASE_BLUE_CAVE1", "MAP_SECRET_BASE_YELLOW_CAVE1", "MAP_SECRET_BASE_TREE1", "MAP_SECRET_BASE_SHRUB1", "MAP_SECRET_BASE_RED_CAVE2", "MAP_SECRET_BASE_BROWN_CAVE2", "MAP_SECRET_BASE_BLUE_CAVE2", "MAP_SECRET_BASE_YELLOW_CAVE2", "MAP_SECRET_BASE_TREE2", "MAP_SECRET_BASE_SHRUB2", "MAP_SECRET_BASE_RED_CAVE3", "MAP_SECRET_BASE_BROWN_CAVE3", "MAP_SECRET_BASE_BLUE_CAVE3", "MAP_SECRET_BASE_YELLOW_CAVE3", "MAP_SECRET_BASE_TREE3", "MAP_SECRET_BASE_SHRUB3", "MAP_SECRET_BASE_RED_CAVE4", "MAP_SECRET_BASE_BROWN_CAVE4", "MAP_SECRET_BASE_BLUE_CAVE4", "MAP_SECRET_BASE_YELLOW_CAVE4", "MAP_SECRET_BASE_TREE4", "MAP_SECRET_BASE_SHRUB4", "", "", "", "", "MAP_CONTEST_HALL", "MAP_UNUSED_CONTEST_HALL1", "MAP_UNUSED_CONTEST_HALL2", "MAP_UNUSED_CONTEST_HALL3", "MAP_UNUSED_CONTEST_HALL4", "MAP_UNUSED_CONTEST_HALL5", "MAP_UNUSED_CONTEST_HALL6", "MAP_CONTEST_HALL_BEAUTY", "MAP_CONTEST_HALL_TOUGH", "MAP_CONTEST_HALL_COOL", "MAP_CONTEST_HALL_SMART", "MAP_CONTEST_HALL_CUTE", "MAP_INSIDE_OF_TRUCK", "MAP_SS_TIDAL_CORRIDOR", "MAP_SS_TIDAL_LOWER_DECK", "MAP_SS_TIDAL_ROOMS", "MAP_BATTLE_PYRAMID_SQUARE01", "MAP_BATTLE_PYRAMID_SQUARE02", "MAP_BATTLE_PYRAMID_SQUARE03", "MAP_BATTLE_PYRAMID_SQUARE04", "MAP_BATTLE_PYRAMID_SQUARE05", "MAP_BATTLE_PYRAMID_SQUARE06", "MAP_BATTLE_PYRAMID_SQUARE07", "MAP_BATTLE_PYRAMID_SQUARE08", "MAP_BATTLE_PYRAMID_SQUARE09", "MAP_BATTLE_PYRAMID_SQUARE10", "MAP_BATTLE_PYRAMID_SQUARE11", "MAP_BATTLE_PYRAMID_SQUARE12", "MAP_BATTLE_PYRAMID_SQUARE13", "MAP_BATTLE_PYRAMID_SQUARE14", "MAP_BATTLE_PYRAMID_SQUARE15", "MAP_BATTLE_PYRAMID_SQUARE16", ""},
	{"MAP_SAFARI_ZONE_NORTHWEST", "MAP_SAFARI_ZONE_NORTH", "MAP_SAFARI_ZONE_SOUTHWEST", "MAP_SAFARI_ZONE_SOUTH", "MAP_BATTLE_FRONTIER_OUTSIDE_WEST", "MAP_BATTLE_FRONTIER_BATTLE_TOWER_LOBBY", "MAP_BATTLE_FRONTIER_BATTLE_TOWER_ELEVATOR", "MAP_BATTLE_FRONTIER_BATTLE_TOWER_CORRIDOR", "MAP_BATTLE_FRONTIER_BATTLE_TOWER_BATTLE_ROOM", "MAP_SOUTHERN_ISLAND_EXTERIOR", "MAP_SOUTHERN_ISLAND_INTERIOR", "MAP_SAFARI_ZONE_REST_HOUSE", "MAP_SAFARI_ZONE_NORTHEAST@E", "MAP_SAFARI_ZONE_SOUTHEAST@E", "MAP_BATTLE_FRONTIER_OUTSIDE_EAST", "MAP_BATTLE_FRONTIER_BATTLE_TOWER_MULTI_PARTNER_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_TOWER_MULTI_CORRIDOR", "MAP_BATTLE_FRONTIER_BATTLE_TOWER_MULTI_BATTLE_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_DOME_LOBBY", "MAP_BATTLE_FRONTIER_BATTLE_DOME_CORRIDOR", "MAP_BATTLE_FRONTIER_BATTLE_DOME_PRE_BATTLE_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_DOME_BATTLE_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_PALACE_LOBBY", "MAP_BATTLE_FRONTIER_BATTLE_PALACE_CORRIDOR", "MAP_BATTLE_FRONTIER_BATTLE_PALACE_BATTLE_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_PYRAMID_LOBBY", "MAP_BATTLE_FRONTIER_BATTLE_PYRAMID_FLOOR", "MAP_BATTLE_FRONTIER_BATTLE_PYRAMID_TOP", "MAP_BATTLE_FRONTIER_BATTLE_ARENA_LOBBY", "MAP_BATTLE_FRONTIER_BATTLE_ARENA_CORRIDOR", "MAP_BATTLE_FRONTIER_BATTLE_ARENA_BATTLE_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_FACTORY_LOBBY", "MAP_BATTLE_FRONTIER_BATTLE_FACTORY_PRE_BATTLE_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_FACTORY_BATTLE_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_PIKE_LOBBY", "MAP_BATTLE_FRONTIER_BATTLE_PIKE_CORRIDOR", "MAP_BATTLE_FRONTIER_BATTLE_PIKE_THREE_PATH_ROOM", "MAP_BATTLE_FRONTIER_BATTLE_PIKE_ROOM_NORMAL", "MAP_BATTLE_FRONTIER_BATTLE_PIKE_ROOM_FINAL", "MAP_BATTLE_FRONTIER_BATTLE_PIKE_ROOM_WILD_MONS", "MAP_BATTLE_FRONTIER_RANKING_HALL", "MAP_BATTLE_FRONTIER_LOUNGE1", "MAP_BATTLE_FRONTIER_EXCHANGE_SERVICE_CORNER", "MAP_BATTLE_FRONTIER_LOUNGE2", "MAP_BATTLE_FRONTIER_LOUNGE3", "MAP_BATTLE_FRONTIER_LOUNGE4", "MAP_BATTLE_FRONTIER_SCOTTS_HOUSE", "MAP_BATTLE_FRONTIER_LOUNGE5", "MAP_BATTLE_FRONTIER_LOUNGE6", "MAP_BATTLE_FRONTIER_LOUNGE7", "MAP_BATTLE_FRONTIER_RECEPTION_GATE", "MAP_BATTLE_FRONTIER_LOUNGE8", "MAP_BATTLE_FRONTIER_LOUNGE9", "MAP_BATTLE_FRONTIER_POKEMON_CENTER_1F", "MAP_BATTLE_FRONTIER_POKEMON_CENTER_2F", "MAP_BATTLE_FRONTIER_MART", "MAP_FARAWAY_ISLAND_ENTRANCE", "MAP_FARAWAY_ISLAND_INTERIOR", "MAP_BIRTH_ISLAND_EXTERIOR", "MAP_BIRTH_ISLAND_HARBOR", "MAP_TRAINER_HILL_ENTRANCE", "MAP_TRAINER_HILL_1F", "MAP_TRAINER_HILL_2F", "MAP_TRAINER_HILL_3F", "MAP_TRAINER_HILL_4F", "MAP_TRAINER_HILL_ROOF", "MAP_NAVEL_ROCK_EXTERIOR", "MAP_NAVEL_ROCK_HARBOR", "MAP_NAVEL_ROCK_ENTRANCE", "MAP_NAVEL_ROCK_B1F", "MAP_NAVEL_ROCK_FORK", "MAP_NAVEL_ROCK_UP1", "MAP_NAVEL_ROCK_UP2", "MAP_NAVEL_ROCK_UP3", "MAP_NAVEL_ROCK_UP4", "MAP_NAVEL_ROCK_TOP", "MAP_NAVEL_ROCK_DOWN01", "MAP_NAVEL_ROCK_DOWN02", "MAP_NAVEL_ROCK_DOWN03", "MAP_NAVEL_ROCK_DOWN04", "MAP_NAVEL_ROCK_DOWN05", "MAP_NAVEL_ROCK_DOWN06", "MAP_NAVEL_ROCK_DOWN07", "MAP_NAVEL_ROCK_DOWN08", "MAP_NAVEL_ROCK_DOWN09", "MAP_NAVEL_ROCK_DOWN10", "MAP_NAVEL_ROCK_DOWN11", "MAP_NAVEL_ROCK_BOTTOM", "MAP_TRAINER_HILL_ELEVATOR"},
	{"MAP_ROUTE104_PROTOTYPE", "MAP_ROUTE104_PROTOTYPE_PRETTY_PETAL_FLOWER_SHOP"},
	{"MAP_ROUTE109_SEASHORE_HOUSE"},
	{"MAP_ROUTE110_TRICK_HOUSE_ENTRANCE", "MAP_ROUTE110_TRICK_HOUSE_END", "MAP_ROUTE110_TRICK_HOUSE_CORRIDOR", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE1@E", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE2@E", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE3@E", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE4@E", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE5@E", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE6@E", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE7@E", "MAP_ROUTE110_TRICK_HOUSE_PUZZLE8@E", "MAP_ROUTE110_SEASIDE_CYCLING_ROAD_SOUTH_ENTRANCE", "MAP_ROUTE110_SEASIDE_CYCLING_ROAD_NORTH_ENTRANCE"},
	{"MAP_ROUTE113_GLASS_WORKSHOP"},
	{"MAP_ROUTE123_BERRY_MASTERS_HOUSE"},
	{"MAP_ROUTE119_WEATHER_INSTITUTE_1F", "MAP_ROUTE119_WEATHER_INSTITUTE_2F", "MAP_ROUTE119_HOUSE"},
	{"MAP_ROUTE124_DIVING_TREASURE_HUNTERS_HOUSE"},
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 ./internal/gen3 && gofmt -l internal/gen3`
Expected: `ok  	github.com/tomassirio/PPPPv3/backend/internal/gen3`, no gofmt output.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3/mapkeys.go backend/internal/gen3/mapkeys_test.go
git commit -m "gen3: map keys, the same map across the families"
```

---

### Task 3: platform/live, the site-wide socket

**Files:**
- Create: `backend/internal/platform/live/live.go`
- Test: `backend/internal/platform/live/live_test.go`

**Interfaces:**
- Consumes: `github.com/coder/websocket` (already in `go.mod`).
- Produces:
  - `type Hub struct` (zero value not usable), `func New() *Hub`
  - `func (h *Hub) Send(pib int64, v any)`: JSON-encodes `v` once and queues it for every open socket of `pib`; never blocks.
  - `func (h *Hub) Handler(pibOf func(context.Context) int64, hello func(ctx context.Context, pib int64) []any) http.HandlerFunc`: serves `GET /ws/live` behind the signed-in guard; writes each of `hello(...)` first, then whatever `Send` queues, as text frames.

- [ ] **Step 1: Write the failing test**

`backend/internal/platform/live/live_test.go`:

```go
package live

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestHub(t *testing.T) {
	h := New()
	srv := httptest.NewServer(h.Handler(
		func(context.Context) int64 { return 7 },
		func(_ context.Context, pib int64) []any { return []any{map[string]any{"t": "hello", "pib": pib}} },
	))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	read := func() string {
		typ, b, err := ws.Read(ctx)
		if err != nil || typ != websocket.MessageText {
			t.Fatalf("read: %v %v", typ, err)
		}
		return string(b)
	}
	if got := read(); got != `{"pib":7,"t":"hello"}` {
		t.Fatalf("first message %s", got)
	}
	h.Send(8, "not yours")
	h.Send(7, map[string]int{"n": 1})
	if got := read(); got != `{"n":1}` {
		t.Fatalf("got %s", got)
	}

	ws.Close(websocket.StatusNormalClosure, "")
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		h.mu.Lock()
		n := len(h.socks[7])
		h.mu.Unlock()
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("closed socket still registered")
		}
	}
}

// A socket whose queue is full is dropped, not waited for: its client reconnects and gets hello.
func TestSlowSocketDropped(t *testing.T) {
	h := New()
	ch := make(chan []byte, 1)
	h.socks[7] = map[chan []byte]bool{ch: true}
	h.Send(7, 1)
	h.Send(7, 2)
	if b := <-ch; string(b) != "1" {
		t.Fatalf("first %q", b)
	}
	if _, open := <-ch; open {
		t.Fatal("a full socket was not closed")
	}
	if len(h.socks[7]) != 0 {
		t.Fatal("a dropped socket is still registered")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/platform/live`
Expected: FAIL to build: `undefined: New`.

- [ ] **Step 3: Write the implementation**

`backend/internal/platform/live/live.go`:

```go
// Package live is the site-wide socket (/ws/live): every signed-in tab holds one, and the brain
// pushes JSON to all of a Pib's tabs. Out only: sending stays on HTTP (CSRF, status codes), so there
// is no input to parse.
package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	sockBuffer = 64               // messages queued per socket before it counts as stuck
	pingEvery  = 30 * time.Second // under Cloudflare's 100 s idle cut
)

// Hub holds every open socket by Pib.
//
// ponytail: in one brain's memory; Redis pub/sub between brains when there are two.
type Hub struct {
	mu    sync.Mutex
	socks map[int64]map[chan []byte]bool
}

func New() *Hub { return &Hub{socks: map[int64]map[chan []byte]bool{}} }

// Send queues v, as JSON, for every open socket of pib. It never blocks: a socket this far behind is
// closed, and its client reconnects and starts again from hello.
func (h *Hub) Send(pib int64, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error("live: message not encodable", "err", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.socks[pib] {
		select {
		case ch <- b:
		default:
			delete(h.socks[pib], ch)
			close(ch)
		}
	}
}

func (h *Hub) join(pib int64) chan []byte {
	ch := make(chan []byte, sockBuffer)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.socks[pib] == nil {
		h.socks[pib] = map[chan []byte]bool{}
	}
	h.socks[pib][ch] = true
	return ch
}

func (h *Hub) leave(pib int64, ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.socks[pib], ch)
	if len(h.socks[pib]) == 0 {
		delete(h.socks, pib)
	}
}

// Handler serves the socket. pibOf is the signed-in Pib (the route sits behind the signed-in guard);
// hello gives the messages a new socket gets first. Accept checks the Origin: same origin only, as
// /ws/play does.
func (h *Hub) Handler(pibOf func(context.Context) int64, hello func(ctx context.Context, pib int64) []any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		pib := pibOf(r.Context())
		ch := h.join(pib) // before hello: nothing sent meanwhile is lost, it queues behind it
		defer h.leave(pib, ch)
		ctx := ws.CloseRead(r.Context()) // answers pings and the close; it ends ctx when the client goes
		write := func(b []byte) error {
			wctx, done := context.WithTimeout(ctx, 5*time.Second)
			defer done()
			return ws.Write(wctx, websocket.MessageText, b)
		}
		for _, m := range hello(ctx, pib) {
			b, _ := json.Marshal(m)
			if write(b) != nil {
				return
			}
		}
		ping := time.NewTicker(pingEvery)
		defer ping.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case b, ok := <-ch:
				if !ok {
					ws.Close(websocket.StatusTryAgainLater, "fell behind")
					return
				}
				if write(b) != nil {
					return
				}
			case <-ping.C:
				pctx, done := context.WithTimeout(ctx, 10*time.Second)
				err := ws.Ping(pctx)
				done()
				if err != nil {
					return
				}
			}
		}
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test -count=1 -race ./internal/platform/live && go test -count=1 ./internal -run ModuleRules`
Expected: `ok  	github.com/tomassirio/PPPPv3/backend/internal/platform/live` and `ok  	github.com/tomassirio/PPPPv3/backend/internal`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/platform/live
git commit -m "platform/live: the site-wide socket hub"
```

---

### Task 4: Chart settings ConfigMap

**Files:**
- Create: `chart/templates/brain-config.yaml`
- Modify: `chart/templates/brain.yaml` (pod template metadata; `env` entries `PPPP_TURF_TICK`, `PPPP_TURF_TZ`; `envFrom`)
- Modify: `chart/values.yaml` (`brain.turfTick`, `brain.turfTZ` → `brain.settings`)

**Interfaces:**
- Consumes: nothing.
- Produces: ConfigMap `<release>-brain-config`; `values.yaml` `brain.settings` (a map of `PPPP_*` names to values). Later plans add their keys there.

- [ ] **Step 1: Write the failing check**

Run: `helm template ppppv3 chart -n ppppv3 | grep -c 'name: ppppv3-brain-config'`
Expected: `0` (no such ConfigMap yet).

- [ ] **Step 2: Create the ConfigMap template**

`chart/templates/brain-config.yaml`:

```yaml
{{- $name := printf "%s-brain-config" .Release.Name }}
# The brain's tunables, as PPPP_* variables (backend/internal/platform/config), from values.yaml
# brain.settings, loaded whole with envFrom. Secrets stay in brain.secretName.
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ $name }}
data:
  {{- range $key, $value := .Values.brain.settings }}
  {{ $key }}: {{ $value | quote }}
  {{- end }}
```

- [ ] **Step 3: Load it in the brain, restart on a change**

In `chart/templates/brain.yaml`, the pod template's metadata becomes:

```yaml
  template:
    metadata:
      labels: { app: {{ $name }} }
      annotations:
        checksum/config: {{ include (print $.Template.BasePath "/brain-config.yaml") . | sha256sum }}  # new settings restart it
```

Delete these four lines from `env`:

```yaml
            - name: PPPP_TURF_TICK
              value: {{ .Values.brain.turfTick | quote }}
            - name: PPPP_TURF_TZ
              value: {{ .Values.brain.turfTZ | quote }}
```

and `envFrom` becomes:

```yaml
          envFrom:
            - configMapRef: { name: {{ .Release.Name }}-brain-config }  # tunables: values.yaml brain.settings
            # PPPP_GOOGLE_CLIENT_ID/SECRET, from turing-pi-server (sops); absent = Google sign-in off
            - secretRef: { name: {{ .Values.brain.secretName }}, optional: true }
```

- [ ] **Step 4: Move the values**

In `chart/values.yaml`, replace

```yaml
  turfTick: "21:00"                        # the daily turf tick, HH:MM...
  turfTZ: America/Argentina/Buenos_Aires   # ...in this time zone
```

with

```yaml
  # Tunables as PPPP_* variables (backend/internal/platform/config), in the ConfigMap
  # <release>-brain-config; a change restarts the brain. Each feature adds its keys with the code
  # that reads them.
  settings:
    PPPP_TURF_TICK: "21:00"                          # the daily turf tick, HH:MM...
    PPPP_TURF_TZ: America/Argentina/Buenos_Aires     # ...in this time zone
```

- [ ] **Step 5: Run the checks**

Run: `helm lint chart && helm lint chart -f chart/values-local.yaml && helm template ppppv3 chart -n ppppv3 | grep -A6 'name: ppppv3-brain-config$' && helm template ppppv3 chart -n ppppv3 | grep -c 'TURF_T'`
Expected: both lints `1 chart(s) linted, 0 chart(s) failed`; the ConfigMap printed with
`PPPP_TURF_TICK: "21:00"` and `PPPP_TURF_TZ: "America/Argentina/Buenos_Aires"`; the count is `2` (only
the ConfigMap's two keys).

Run: `helm template ppppv3 chart -n ppppv3 | grep -B1 -A1 'configMapRef'`
Expected: `- configMapRef: { name: ppppv3-brain-config }` under the brain's `envFrom`.

- [ ] **Step 6: Commit**

```bash
git add chart/templates/brain-config.yaml chart/templates/brain.yaml chart/values.yaml
git commit -m "chart: the brain's settings in a ConfigMap"
```

---

### Task 5: Frontend ghost maths

**Files:**
- Create: `frontend/src/lib/ghosts.ts`
- Test: `frontend/src/lib/ghosts.test.ts`

**Interfaces:**
- Consumes: nothing.
- Produces (all erasable TypeScript: `node --test` strips the types):
  - `SCREEN_W = 240`, `SCREEN_H = 160`, `TILE = 16`, `ME_X = 112`, `ME_Y = 72`, `RADAR = 20`
  - `type Facing = 'down' | 'up' | 'left' | 'right'`
  - `type Spot = { on: true; x: number; y: number } | { on: false; x: number; y: number; angle: number }`
  - `place(dx: number, dy: number): Spot | null`
  - `facingOf(dx: number, dy: number, prev: Facing): Facing`
  - `frameOf(facing: Facing, walking: boolean, step: number): { frame: number; flip: boolean }`

- [ ] **Step 1: Write the failing test**

`frontend/src/lib/ghosts.test.ts`:

```ts
// node --test (npm test): where a ghost goes on the 240x160 screen and which frame it shows.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { facingOf, frameOf, place } from './ghosts.ts';

test('placement from (dx, dy) tiles', () => {
	assert.deepEqual(place(0, 0), { on: true, x: 112, y: 56 }); // your own tile: feet on it, head a tile up
	assert.deepEqual(place(1, 0), { on: true, x: 128, y: 56 });
	assert.deepEqual(place(-3, 2), { on: true, x: 64, y: 88 });
	assert.deepEqual(place(7, 0), { on: true, x: 224, y: 56 }); // the last column
	assert.deepEqual(place(0, 6), { on: true, x: 112, y: 152 }); // only the head shows
	assert.deepEqual(place(-7, -4), { on: true, x: 0, y: -8 }); // the top-left tile, head cut
});

test('edge pinning off screen, nothing past 20 tiles', () => {
	assert.deepEqual(place(8, 0), { on: false, x: 224, y: 80, angle: 0 });
	assert.deepEqual(place(0, 7), { on: false, x: 120, y: 152, angle: 90 });
	assert.deepEqual(place(-20, 0), { on: false, x: 16, y: 80, angle: 180 });
	assert.equal(place(0, -21), null);
	assert.equal(place(21, 3), null);
});

test('facing from steps', () => {
	assert.equal(facingOf(1, 0, 'down'), 'right');
	assert.equal(facingOf(-1, 0, 'down'), 'left');
	assert.equal(facingOf(0, -1, 'down'), 'up');
	assert.equal(facingOf(0, 1, 'up'), 'down');
	assert.equal(facingOf(0, 0, 'left'), 'left'); // still
	assert.equal(facingOf(3, 0, 'up'), 'up'); // a jump or a warp: no step to face
	assert.equal(facingOf(1, 1, 'up'), 'up');
});

test('frames: standing, walking, right mirrors left', () => {
	assert.deepEqual(frameOf('down', false, 0), { frame: 0, flip: false });
	assert.deepEqual(frameOf('up', false, 5), { frame: 1, flip: false });
	assert.deepEqual(frameOf('left', false, 0), { frame: 2, flip: false });
	assert.deepEqual(frameOf('right', false, 0), { frame: 2, flip: true });
	assert.deepEqual(frameOf('down', true, 1), { frame: 4, flip: false });
	assert.deepEqual(frameOf('down', true, 2), { frame: 3, flip: false }); // steps alternate the two
	assert.deepEqual(frameOf('up', true, 0), { frame: 5, flip: false });
	assert.deepEqual(frameOf('right', true, 1), { frame: 8, flip: true });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend && node --test src/lib/ghosts.test.ts`
Expected: FAIL: `Cannot find module '.../src/lib/ghosts.ts'`.

- [ ] **Step 3: Write the implementation**

`frontend/src/lib/ghosts.ts`:

```ts
// Ghosts on /play: where another Pib's sprite goes on the GBA's 240x160 screen, which way it faces
// and which frame of its sheet shows (social spec, "Ghosts"). Pure, so node --test checks it.

export const SCREEN_W = 240;
export const SCREEN_H = 160;
export const TILE = 16;
/** The top-left of your own tile on the screen: the camera keeps the player there. */
export const ME_X = 112;
// ponytail: calibrated by eye (plan Task 15): Gen 3 shows half a tile at the top and bottom. If
// ghosts float 8 px off, this is 64 or 80.
export const ME_Y = 72;
/** Off-screen ghosts this many tiles away or nearer are pinned to the edge; further ones hide. */
export const RADAR = 20;

export type Facing = 'down' | 'up' | 'left' | 'right';
/** on: the sprite's top-left; off: the pinned tag's centre and the arrow's angle (degrees, 0 = right). */
export type Spot = { on: true; x: number; y: number } | { on: false; x: number; y: number; angle: number };

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

/** Where a ghost dx, dy tiles from you goes, in GBA pixels; null when it is too far to show. */
export function place(dx: number, dy: number): Spot | null {
	const x = ME_X + dx * TILE;
	const y = ME_Y + dy * TILE - TILE; // 16x32: the feet on the tile, the head on the one above
	if (x + TILE > 0 && x < SCREEN_W && y + 2 * TILE > 0 && y < SCREEN_H) return { on: true, x, y };
	if (Math.max(Math.abs(dx), Math.abs(dy)) > RADAR) return null;
	return {
		on: false,
		x: clamp(ME_X + TILE / 2 + dx * TILE, TILE, SCREEN_W - TILE),
		y: clamp(ME_Y + TILE / 2 + dy * TILE, TILE / 2, SCREEN_H - TILE / 2),
		angle: (Math.atan2(dy, dx) * 180) / Math.PI
	};
}

/** The way a ghost faces after moving (dx, dy) tiles: a one-tile step faces it, anything else keeps prev. */
export function facingOf(dx: number, dy: number, prev: Facing): Facing {
	if (Math.abs(dx) + Math.abs(dy) !== 1) return prev;
	return dx > 0 ? 'right' : dx < 0 ? 'left' : dy > 0 ? 'down' : 'up';
}

/** The sheet's frame: 0–2 standing down, up, left; then two walk frames each for down, up, left.
 * Right is left mirrored, as the game does. step alternates the two walk frames. */
export function frameOf(facing: Facing, walking: boolean, step: number): { frame: number; flip: boolean } {
	const d = facing === 'down' ? 0 : facing === 'up' ? 1 : 2;
	return { frame: walking ? 3 + d * 2 + (step % 2) : d, flip: facing === 'right' };
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd frontend && node --test src/lib/ghosts.test.ts && npm test`
Expected: all tests pass (`# fail 0`).

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/ghosts.ts frontend/src/lib/ghosts.test.ts
git commit -m "frontend: ghost placement, facing and frames"
```

---

### Task 6: Frontend live socket

**Files:**
- Modify: `frontend/src/lib/api.ts` (types after `Today`; functions after `playSocket`)
- Create: `frontend/src/lib/live.svelte.ts`
- Modify: `frontend/src/routes/+layout.svelte` (script)

**Interfaces:**
- Consumes: the brain's `/ws/live` (Task 14 wires it; until then the socket closes and retries, harmless).
- Produces:
  - `api.ts`: `type Gender = 'brendan' | 'may'`; `type Ghost = { pib: number; handle: string; side: Side; game: Game; gender: Gender; x: number; y: number }`; `type Here = { t: 'here'; map: string; you: { x: number; y: number; ow: boolean; free: boolean }; pibs: Ghost[] }`; `type Hello = { t: 'hello'; me: { pib: number; handle: string; side: Side | null } }`; `liveSocket(): WebSocket`; `spriteSheet(game: Game, gender: Gender): string`
  - `live.svelte.ts`: `export const live` with reactive `live.hello: Hello | null`, `live.here: Here | null`, `live.start()`, `live.stop()`

- [ ] **Step 1: Add the types and functions to `api.ts`**

After `export type Today = { used: number; cap: number };` add:

```ts
export type Gender = 'brendan' | 'may';
/** Another Pib on your map (/ws/live "here"). */
export type Ghost = { pib: number; handle: string; side: Side; game: Game; gender: Gender; x: number; y: number };
/** Who is on your map: map is "" on a map with no key (a link room), where nobody shows. */
export type Here = { t: 'here'; map: string; you: { x: number; y: number; ow: boolean; free: boolean }; pibs: Ghost[] };
/** The live socket's first message. Later plans add limits, unread alerts, mute and dark ends. */
export type Hello = { t: 'hello'; me: { pib: number; handle: string; side: Side | null } };
```

After `playSocket` add:

```ts
/** The site-wide live socket: out only, text {"t": ...} (hello, here). */
export const liveSocket = () => new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws/live`);
/** A game's player sprite sheet: 9 frames of 16x32 in a row, cut from the cartridge by the brain. */
export const spriteSheet = (game: Game, gender: Gender) => `/api/v1/sprites/${game}/${gender}.png`;
```

- [ ] **Step 2: Write the socket holder**

`frontend/src/lib/live.svelte.ts`:

```ts
// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s) and keeps the last message of each kind the pages read.
import { liveSocket, type Hello, type Here } from './api.ts';

class Live {
	hello = $state<Hello | null>(null);
	here = $state<Here | null>(null);
	#ws: WebSocket | undefined;
	#on = false;
	#wait = 1000;
	#timer: ReturnType<typeof setTimeout> | undefined;

	start() {
		if (this.#on) return;
		this.#on = true;
		this.#open();
	}

	stop() {
		this.#on = false;
		clearTimeout(this.#timer);
		this.#ws?.close();
		this.#ws = undefined;
		this.hello = this.here = null;
	}

	#open() {
		const ws = (this.#ws = liveSocket());
		ws.onopen = () => (this.#wait = 1000);
		ws.onmessage = (e) => {
			let m;
			try {
				m = JSON.parse(e.data);
			} catch {
				return; // not ours: ignore, never break the socket
			}
			if (m?.t === 'hello') this.hello = m;
			else if (m?.t === 'here') this.here = m;
		};
		ws.onclose = () => {
			if (!this.#on || this.#ws !== ws) return;
			this.here = null; // a brain restart: ghosts come back with the next here
			this.#timer = setTimeout(() => this.#open(), this.#wait);
			this.#wait = Math.min(this.#wait * 2, 30_000);
		};
	}
}

export const live = new Live();
```

- [ ] **Step 3: Start it from the layout while signed in**

In `frontend/src/routes/+layout.svelte`, add the import after `import { gameName, initials, sideName } from '#lib/names.ts';`:

```ts
	import { live } from '#lib/live.svelte.ts';
```

and after the `$effect` that redirects signed-out Pibs:

```ts
	// One live socket per tab while signed in (ghosts now; chat and the bell later).
	$effect(() => {
		if (!pib) return;
		live.start();
		return () => live.stop();
	});
```

- [ ] **Step 4: Run the checks**

Run: `cd frontend && npm run check && npm test`
Expected: svelte-check reports 0 errors and 0 warnings; tests `# fail 0`.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/api.ts frontend/src/lib/live.svelte.ts frontend/src/routes/+layout.svelte
git commit -m "frontend: one live socket per tab"
```

---

### Task 7: gen3 player sprite sheet

**Files:**
- Create: `backend/internal/gen3/sprite.go`
- Test: `backend/internal/gen3/sprite_test.go`
- Test: `backend/internal/gen3/rom_test.go` (real ROMs, skipped without `PPPP_TEST_ROMS`)

**Interfaces:**
- Consumes: `ROM` (its `brendanPic`, `brendanPal`, `mayPic`, `mayPal`), `Identify` from Task 1; `header` from `where_test.go` (Task 1).
- Produces: `func PlayerSheet(rom []byte, gender uint8) (*image.Paletted, bool)`: 144x32, the 9 walking frames in a row, palette index 0 transparent; `gender` 0 Brendan, 1 May.

- [ ] **Step 1: Write the failing tests**

`backend/internal/gen3/sprite_test.go`:

```go
package gen3

import (
	"encoding/binary"
	"image/color"
	"testing"
)

// A synthetic Ruby 1.0: a red colour 1 in Brendan's palette, a few pixels set in his frames 0 and 3,
// and one in May's frame 0.
func TestPlayerSheet(t *testing.T) {
	rom := make([]byte, 0x320000) // past Ruby 1.0's May palette (0x0831B7A8)
	copy(rom, header("AXVE", 0))
	r, _ := Identify(rom)
	off := func(a uint32) uint32 { return a - 0x08000000 }
	binary.LittleEndian.PutUint16(rom[off(r.brendanPal)+2:], 0x001F) // colour 1: BGR555 red
	binary.LittleEndian.PutUint16(rom[off(r.brendanPal)+4:], 0x7C00) // colour 2: blue
	rom[off(r.brendanPic)] = 0x10                                    // frame 0, tile 0, row 0: pixel 1 is colour 1
	rom[off(r.brendanPic)+3*256+7*32+31] = 0x02                      // frame 3, tile 7 (bottom right), last row: pixel 6 is colour 2
	rom[off(r.mayPic)] = 0x01                                        // May's frame 0: pixel 0

	img, ok := PlayerSheet(rom, 0)
	if !ok {
		t.Fatal("no sheet")
	}
	if b := img.Bounds(); b.Dx() != 144 || b.Dy() != 32 {
		t.Fatalf("bounds %v", b)
	}
	if img.ColorIndexAt(0, 0) != 0 || img.ColorIndexAt(1, 0) != 1 || img.ColorIndexAt(3*16+8+6, 31) != 2 || img.ColorIndexAt(3*16+8+7, 31) != 0 {
		t.Fatal("pixels not where the tiles put them")
	}
	if img.Palette[1] != (color.NRGBA{255, 0, 0, 255}) || img.Palette[2] != (color.NRGBA{0, 0, 255, 255}) {
		t.Fatalf("palette %v", img.Palette[:3])
	}
	if _, _, _, a := img.Palette[0].RGBA(); a != 0 {
		t.Fatal("colour 0 is not transparent")
	}
	may, _ := PlayerSheet(rom, 1)
	if may.ColorIndexAt(0, 0) != 1 || may.ColorIndexAt(1, 0) != 0 {
		t.Fatal("May's sheet is not May's frames")
	}
	if _, ok := PlayerSheet(header("AXVE", 0), 0); ok {
		t.Fatal("a ROM cut short gave a sheet")
	}
	if _, ok := PlayerSheet(header("BPRE", 0), 0); ok {
		t.Fatal("FireRed gave a sheet")
	}
}
```

`backend/internal/gen3/rom_test.go`:

```go
package gen3

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"testing"
)

// TestPlayerSheetROMs cuts both sheets from every ROM in $PPPP_TEST_ROMS (never committed): the
// .sym addresses must land on real frames. Skips without ROMs.
func TestPlayerSheetROMs(t *testing.T) {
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
		if _, ok := Identify(rom); !ok {
			t.Logf("%s: not a supported revision", filepath.Base(path))
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			var sheets [2]*image.Paletted
			for gender := range uint8(2) {
				img, ok := PlayerSheet(rom, gender)
				if !ok || img.Bounds().Dx() != 144 || img.Bounds().Dy() != 32 {
					t.Fatalf("gender %d: %v", gender, ok)
				}
				for f := range 9 {
					drawn := 0
					for y := range 32 {
						for x := range 16 {
							if img.ColorIndexAt(f*16+x, y) != 0 {
								drawn++
							}
						}
					}
					if drawn < 40 || drawn > 400 { // a trainer fills about 150 of 512
						t.Errorf("gender %d frame %d: %d pixels drawn: not a trainer frame", gender, f, drawn)
					}
				}
				colours := map[any]bool{}
				for _, c := range img.Palette[1:] {
					colours[c] = true
				}
				if len(colours) < 6 {
					t.Errorf("gender %d: %d distinct colours: not a palette", gender, len(colours))
				}
				sheets[gender] = img
			}
			if bytes.Equal(sheets[0].Pix, sheets[1].Pix) {
				t.Error("Brendan and May are the same frames")
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/gen3 -run PlayerSheet`
Expected: FAIL to build: `undefined: PlayerSheet`.

- [ ] **Step 3: Write the implementation**

`backend/internal/gen3/sprite.go`:

```go
package gen3

import (
	"encoding/binary"
	"image"
	"image/color"
)

const (
	romBase    = 0x08000000
	frameBytes = 256 // 16x32 at 4 bits a pixel: 2x4 tiles of 8x8, row-major
	walkFrames = 9   // standing down, up, left; then two walk frames each for down, up, left
)

// PlayerSheet cuts the player's walking frames (gender 0 Brendan, 1 May) out of the ROM: 9 frames
// of 16x32 in a row, in the game's own palette, colour 0 transparent. Right is left mirrored, as the
// game does: the drawer flips it. ok is false for a revision gen3 does not know or a short ROM.
// Built in memory only: ROM-derived art is never written to disk or committed.
func PlayerSheet(rom []byte, gender uint8) (*image.Paletted, bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	pic, pal := r.brendanPic-romBase, r.brendanPal-romBase
	if gender == 1 {
		pic, pal = r.mayPic-romBase, r.mayPal-romBase
	}
	if int(pic)+walkFrames*frameBytes > len(rom) || int(pal)+32 > len(rom) {
		return nil, false
	}
	five := func(c uint16) uint8 { v := uint8(c & 31); return v<<3 | v>>2 }
	p := make(color.Palette, 16)
	p[0] = color.NRGBA{}
	for i := 1; i < 16; i++ {
		c := binary.LittleEndian.Uint16(rom[pal+uint32(2*i):])
		p[i] = color.NRGBA{five(c), five(c >> 5), five(c >> 10), 255}
	}
	img := image.NewPaletted(image.Rect(0, 0, walkFrames*16, 32), p)
	for f := range walkFrames {
		for t := range 8 {
			tile := rom[pic+uint32(f*frameBytes+t*32):]
			x0, y0 := f*16+t%2*8, t/2*8
			for i := range 32 { // 4 bytes a row, the left pixel in the low nibble
				x, y := x0+i%4*2, y0+i/4
				img.SetColorIndex(x, y, tile[i]&0x0F)
				img.SetColorIndex(x+1, y, tile[i]>>4)
			}
		}
	}
	return img, true
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/gen3 && PPPP_TEST_ROMS=~/Downloads go test -count=1 -v ./internal/gen3 -run PlayerSheetROMs`
Expected: `ok`; with ROMs, one `--- PASS` subtest per supported ROM (without ROMs: `--- SKIP: TestPlayerSheetROMs`).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/gen3/sprite.go backend/internal/gen3/sprite_test.go backend/internal/gen3/rom_test.go
git commit -m "gen3: the player's sprite sheet, cut from the ROM"
```

---

### Task 8: The Where stream (wire, worker)

**Files:**
- Modify: `backend/internal/wire/wire.go` (the link-only kinds)
- Create: `backend/internal/worker/where.go`
- Test: `backend/internal/worker/where_test.go`
- Modify: `backend/internal/worker/worker.go` (`Fleet` struct; `supervise`)
- Modify: `backend/internal/worker/link.go` (types; `Link`)

**Interfaces:**
- Consumes: `gen3.ROM`, `gen3.Identify`, `gen3.ReadWhere`, `gen3.Where` (Task 1).
- Produces:
  - `wire.Where Kind = 'X'`
  - `worker.Fleet.OnWhere func(pib, run int64, w gen3.Where)`
  - `type worker.Where struct { Run int64; gen3.Where }` (the link payload, JSON)
  - the link message `wire.Pack(wire.Where, pib, json(worker.Where))`

- [ ] **Step 1: Write the failing test**

`backend/internal/worker/where_test.go`:

```go
package worker

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// TestReportWhere drives reportWhere against a fake Ruby 1.0 console on a pipe that answers Peeks.
func TestReportWhere(t *testing.T) {
	const save1, gMain, lock = 0x02025734, 0x03001770, 0x030006A4 // gen3's rsSave1, rsMain, rsLock
	b1 := []byte{5, 0, 9, 0, 0, 16, 0, 0}                         // (5, 9) on map 0.16, Route 101
	cb2 := binary.LittleEndian.AppendUint32(nil, 0x080543A4|1)    // Ruby 1.0's CB2_Overworld, Thumb bit
	mem := map[uint32][]byte{save1: b1, gMain + 4: cb2, lock: {0}}
	read := func(addr, n uint32) []byte {
		for base, b := range mem {
			if addr >= base && addr+n <= base+uint32(len(b)) {
				return b[addr-base : addr-base+n]
			}
		}
		return make([]byte, n)
	}
	var got []gen3.Where
	f := &Fleet{OnWhere: func(pib, run int64, w gen3.Where) {
		if pib != 3 || run != 7 {
			t.Errorf("pib %d run %d", pib, run)
		}
		got = append(got, w)
	}}
	ours, theirs := net.Pipe()
	defer ours.Close()
	con := &console{f: f, cart: Cart{PibID: 3, RunID: 7}, conn: ours, peeked: make(chan []byte, 1)}
	go func() { // the console: answers Peeks
		for {
			k, p, err := wire.Read(theirs)
			if err != nil {
				return
			}
			if k == wire.Peek {
				con.peeked <- bytes.Clone(read(binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:])))
			}
		}
	}()
	rom := make([]byte, 0xC0)
	copy(rom[0xAC:], "AXVE")
	r, ok := gen3.Identify(rom)
	if !ok {
		t.Fatal("Ruby 1.0 header not identified")
	}

	var st whereState
	con.reportWhere(r, &st) // standing on Route 101: sent
	con.reportWhere(r, &st) // nothing changed: not sent
	b1[0] = 6               // a step east
	con.reportWhere(r, &st)
	st.at = time.Now().Add(-whereBeat)
	con.reportWhere(r, &st) // the same, 10 s on: sent again
	if len(got) != 3 || got[0].X != 5 || got[0].Y != 9 || got[0].Num != 16 || !got[0].Free || got[1].X != 6 || got[2] != got[1] {
		t.Fatalf("reports %+v", got)
	}

	// Before the overworld first runs (boot, title screen) memory holds no player: nothing is sent.
	got, st = nil, whereState{}
	binary.LittleEndian.PutUint32(cb2, 0x08000001)
	con.reportWhere(r, &st)
	if len(got) != 0 {
		t.Fatalf("sent before the overworld: %+v", got)
	}
	// Once it ran, a battle still reports: the ghost stays on its tile, the Pib's own overlay hides.
	binary.LittleEndian.PutUint32(cb2, 0x080543A4|1)
	con.reportWhere(r, &st)
	binary.LittleEndian.PutUint32(cb2, 0x08000001)
	con.reportWhere(r, &st)
	if len(got) != 2 || !got[0].OW || got[1].OW {
		t.Fatalf("reports %+v", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/worker -run ReportWhere`
Expected: FAIL to build: `unknown field OnWhere in struct literal`, `undefined: whereState`.

- [ ] **Step 3: Add the wire kind**

In `backend/internal/wire/wire.go`, in the "Link only" block after `Progress`:

```go
	Where      Kind = 'X' // worker → brain: {Run, Where} JSON (worker.Where), pib: the console's; while watched
```

- [ ] **Step 4: Write the stream**

`backend/internal/worker/where.go`:

```go
package worker

import (
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const (
	whereEvery = 250 * time.Millisecond // a walking step takes ~267 ms: about one read a tile
	whereBeat  = 10 * time.Second       // sent anyway this often: the brain drops a Pib after 30 s of nothing
)

// whereState is what watchWhere keeps between reads.
type whereState struct {
	last gen3.Where
	at   time.Time // when last was sent
	seen bool      // the overworld ran since the console came up: before it, memory holds no player
}

// watchWhere reads where the player stands every whereEvery while someone watches, for the ghosts
// on other Pibs' screens (Fleet.OnWhere). A revision gen3 does not know sends nothing.
//
// ponytail: four or five Peeks every 250 ms per watched console, sharing pmu with watchGame; measure
// on a Pi (plan Task 15) before raising the rate.
func (c *console) watchWhere() {
	r, known := gen3.Identify(c.cart.ROM)
	if !known {
		return
	}
	tick := time.NewTicker(whereEvery)
	defer tick.Stop()
	var st whereState
	for {
		select {
		case <-c.stop:
			return
		case <-tick.C:
		}
		if c.f.OnWhere == nil {
			continue
		}
		c.mu.Lock()
		up, watched := c.conn != nil, len(c.viewers) > 0
		c.mu.Unlock()
		if !up {
			st = whereState{} // a restarted console boots again: wait for its overworld
			continue
		}
		if watched {
			c.reportWhere(r, &st)
		}
	}
}

// reportWhere reads once and reports a change, or the same again after whereBeat.
func (c *console) reportWhere(r gen3.ROM, st *whereState) {
	w, ok := gen3.ReadWhere(r, c.peek)
	if !ok {
		return
	}
	st.seen = st.seen || w.OW
	if !st.seen || (w == st.last && time.Since(st.at) < whereBeat) {
		return
	}
	c.f.OnWhere(c.cart.PibID, c.cart.RunID, w)
	st.last, st.at = w, time.Now()
}
```

- [ ] **Step 5: Hook it into the fleet and the supervisor**

In `backend/internal/worker/worker.go`, in `type Fleet struct`, after the `OnProgress` field:

```go
	// OnWhere, if set, gets where a watched console's player stands: on every change, and every
	// whereBeat otherwise (see watchWhere). It must not block for long.
	OnWhere func(pib, run int64, w gen3.Where)
```

In `supervise`, after `go c.watchGame()`:

```go
	go c.watchWhere()
```

- [ ] **Step 6: Send it over the link**

In `backend/internal/worker/link.go`, after the `Progress` type:

```go
// Where is a Where message's payload: the run's player position (Fleet.OnWhere).
type Where struct {
	Run int64
	gen3.Where
}
```

In `Link`, after the `f.OnProgress = ...` assignment, and update the doc comment to "it sets
OnProgress and OnWhere, so call it before the first Watch":

```go
	f.OnWhere = func(pib, run int64, w gen3.Where) {
		ws := cur.Load()
		if ws == nil {
			return // between links: the next read sends it again
		}
		p, _ := json.Marshal(Where{run, w})
		wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_ = ws.Write(wctx, websocket.MessageBinary, wire.Pack(wire.Where, pib, p))
	}
```

- [ ] **Step 7: Run tests to verify they pass**

Run: `cd backend && go test -count=1 -race ./internal/worker ./internal/wire && go vet ./internal/worker ./internal/wire && gofmt -l internal`
Expected: `ok` for both (the console tests skip without `PPPP_TEST_ROMS`), no vet or gofmt output.

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./internal/worker`
Expected: `ok` (the console tests still pass with the new goroutine running).

- [ ] **Step 8: Commit**

```bash
git add backend/internal/wire/wire.go backend/internal/worker/where.go backend/internal/worker/where_test.go backend/internal/worker/worker.go backend/internal/worker/link.go
git commit -m "worker: the Where stream while a console is watched"
```

---

### Task 9: The position read on real ROMs

**Files:**
- Create: `backend/internal/emu/where_test.go`

**Interfaces:**
- Consumes: `gen3.Identify`, `gen3.ReadWhere`, `gen3.Where`, `gen3.Emerald` (Task 1); `gen3.MapKey` (Task 2, wave 1); `gen3.Read`; `New`, `Core.Peek`, `Core.SetKeys`, `Core.RunFrame`, `KeyStart`, `KeyB`, `KeyA`, `KeyUp`, `KeyDown`, `KeyLeft`, `KeyRight`, and `saveIsEmerald` from `emu/weather_test.go`.
- Produces: `TestWhere` (test only).

- [ ] **Step 1: Write the test**

`backend/internal/emu/where_test.go`:

```go
package emu

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// TestWhere reads the player from a real game: standing free in the overworld on the map gen3.Read
// sees, a step moves pos one tile the way it went, the start menu holds the player. It checks
// CB2_Overworld, sLockFieldControls, gPlayerAvatar and SaveBlock1.pos on real ROMs. Needs
// "<rom>.sav" (a game saved in the overworld) next to a ROM in $PPPP_TEST_ROMS; others are skipped.
func TestWhere(t *testing.T) {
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
		r, ok := gen3.Identify(rom)
		if !ok {
			continue
		}
		ran++
		t.Run(filepath.Base(path), func(t *testing.T) {
			if em, ok := saveIsEmerald(sav); !ok || em != (r.Game == gen3.Emerald) {
				t.Skipf("%s.sav is not a %s save", strings.TrimSuffix(filepath.Base(path), ".gba"), r.Game)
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
			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			where := func() gen3.Where {
				w, ok := gen3.ReadWhere(r, read)
				if !ok {
					t.Fatal("no player in memory")
				}
				return w
			}
			hold := func(keys uint16, n int) {
				k.SetKeys(keys)
				for range n {
					k.RunFrame()
				}
				k.SetKeys(0)
			}
			// A through the intro, the title screen and CONTINUE, until the overworld runs.
			for f := 0; ; f++ {
				if w, ok := gen3.ReadWhere(r, read); ok && w.OW {
					break
				}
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
			hold(0, 300) // the map fades in

			w := where()
			s, _ := gen3.Read(r.Game, read)
			if !w.OW || !w.Free || w.Group != s.MapGroup || w.Num != s.MapNum || w.Gait == "" {
				t.Fatalf("standing: %+v; gen3.Read says map %d.%d", w, s.MapGroup, s.MapNum)
			}
			t.Logf("standing at (%d, %d) on %s, %s, gender %d", w.X, w.Y, gen3.MapKey(r.Game, w.Group, w.Num), w.Gait, w.Gender)

			moved := false
			for _, d := range []struct {
				key    uint16
				dx, dy int16
			}{{KeyDown, 0, 1}, {KeyUp, 0, -1}, {KeyLeft, -1, 0}, {KeyRight, 1, 0}} {
				before := where()
				hold(d.key, 24) // turn, then a step (16 frames walking)
				hold(0, 30)
				after := where()
				if after.Group != before.Group || after.Num != before.Num {
					break // stepped onto a warp: enough
				}
				dx, dy := after.X-before.X, after.Y-before.Y
				if dx == 0 && dy == 0 {
					continue // a wall, or it only turned
				}
				if (dx == 0) != (d.dx == 0) || (dy == 0) != (d.dy == 0) || dx*d.dx < 0 || dy*d.dy < 0 {
					t.Fatalf("held (%d, %d): pos moved (%d, %d)", d.dx, d.dy, dx, dy)
				}
				moved = true
			}
			if !moved {
				t.Fatal("no direction moved the player: saved somewhere walled in?")
			}

			hold(KeyStart, 4)
			hold(0, 60)
			if w := where(); !w.OW || w.Free {
				t.Fatalf("start menu open: %+v", w)
			}
			hold(KeyB, 4)
			hold(0, 30)
		})
	}
	if ran == 0 {
		t.Skipf("no saved game next to a ROM; missing: %s", strings.Join(missing, ", "))
	}
}
```

- [ ] **Step 2: Run it**

Run: `cd backend && go vet ./internal/emu && go test -count=1 ./internal/emu -run TestWhere`
Expected without ROMs: `ok` (skipped). The test cannot fail before Task 1 lands; it exists to check
the `.sym` addresses on hardware-exact memory.

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 -v ./internal/emu -run TestWhere`
Expected with ROMs and saves: `--- PASS` per ROM with a save, each logging its standing tile. A
failure on `standing:` with `OW false` means `CB2_Overworld` is wrong for that revision; `Free false`
means `sLockFieldControls`; a wrong direction means `pos`. Fix the address in `gen3/rom.go` or
`gen3/where.go` from the `.sym` file before going on.

- [ ] **Step 3: Commit**

```bash
git add backend/internal/emu/where_test.go
git commit -m "emu: the Where read on real games"
```

---

### Task 10: ground, positions and ghosts

**Files:**
- Create: `backend/internal/ground/ground.go`
- Test: `backend/internal/ground/ground_test.go`
- Modify: `backend/internal/arch_test.go` (the `rules` table)

**Interfaces:**
- Consumes: `gen3.Where`, `gen3.MapKey`, `gen3.Game` (Tasks 1, 2); `*carts.Service` (only stored here; Task 13 uses it).
- Produces:
  - `type Who struct { Handle, Side string; Game gen3.Game }`
  - `type Ghost struct { Pib int64; Handle, Side string; Game gen3.Game; Gender string; X, Y int16 }` (JSON `pib, handle, side, game, gender, x, y`; gender `"brendan"`/`"may"`)
  - `type You struct { X, Y int16; OW, Free bool }` (JSON `x, y, ow, free`)
  - `type Here struct { T, Map string; You You; Pibs []Ghost }` (JSON `t` = `"here"`, `map`, `you`, `pibs`)
  - `func New(send func(pib int64, v any), c *carts.Service) *Service`
  - `func (s *Service) Playing(pib int64, w Who)`
  - `func (s *Service) Move(pib int64, w gen3.Where)`
  - `func (s *Service) Here(pib int64) (Here, bool)`
  - `func (s *Service) Loop(ctx context.Context)`
  - in-package for Task 13: fields `carts`, `smu`, `sheets map[string][]byte`

- [ ] **Step 1: Write the failing test**

`backend/internal/ground/ground_test.go`:

```go
package ground

import (
	"sync"
	"testing"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// outbox records what ground sends, by Pib.
type outbox struct {
	mu  sync.Mutex
	got map[int64][]Here
}

func newOutbox() *outbox { return &outbox{got: map[int64][]Here{}} }

func (o *outbox) send(pib int64, v any) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.got[pib] = append(o.got[pib], v.(Here))
}

func (o *outbox) last(t *testing.T, pib int64) Here {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.got[pib]) == 0 {
		t.Fatalf("nothing sent to %d", pib)
	}
	return o.got[pib][len(o.got[pib])-1]
}

func (o *outbox) reset() {
	o.mu.Lock()
	defer o.mu.Unlock()
	clear(o.got)
}

var route101 = gen3.Where{Group: 0, Num: 16, X: 5, Y: 7, OW: true, Free: true, Gait: gen3.GaitWalk}

func TestGhosts(t *testing.T) {
	o := newOutbox()
	s := New(o.send, nil)
	now := time.Now()
	s.move(9, route101, now) // never opened /play: ignored
	if len(o.got) != 0 {
		t.Fatalf("sent %v", o.got)
	}
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.Playing(2, Who{"JO", "aqua", gen3.Emerald})
	s.Playing(3, Who{"LU", "aqua", gen3.Sapphire})

	s.move(1, route101, now)
	if h := o.last(t, 1); h.T != "here" || h.Map != "MAP_ROUTE101" || len(h.Pibs) != 0 || h.You != (You{5, 7, true, true}) {
		t.Fatalf("alone: %+v", h)
	}
	jo := route101
	jo.X, jo.Gender = 6, 1
	s.move(2, jo, now) // Emerald's Route 101 is the same map
	if h := o.last(t, 1); len(h.Pibs) != 1 || h.Pibs[0] != (Ghost{2, "JO", "aqua", gen3.Emerald, "may", 6, 7}) {
		t.Fatalf("ANA sees %+v", h.Pibs)
	}
	if h := o.last(t, 2); len(h.Pibs) != 1 || h.Pibs[0] != (Ghost{1, "ANA", "magma", gen3.Ruby, "brendan", 5, 7}) || h.You.X != 6 {
		t.Fatalf("JO gets %+v", h)
	}

	// Route 103 differs between the families: Sapphire's and Emerald's are two maps.
	o.reset()
	s.move(3, gen3.Where{Num: 18, X: 1, Y: 1, OW: true}, now)
	jo.Num = 18
	s.move(2, jo, now)
	if h := o.last(t, 2); h.Map != "MAP_ROUTE103@E" || len(h.Pibs) != 0 {
		t.Fatalf("JO on Emerald's Route 103: %+v", h)
	}
	if h := o.last(t, 3); h.Map != "MAP_ROUTE103" || len(h.Pibs) != 0 {
		t.Fatalf("LU on Sapphire's Route 103: %+v", h)
	}
	if h := o.last(t, 1); len(h.Pibs) != 0 {
		t.Fatalf("JO left Route 101 but ANA still sees %+v", h.Pibs)
	}

	// A link room has no key: nobody there, not even yourself.
	o.reset()
	s.move(3, gen3.Where{Group: 25, Num: 25, OW: true}, now) // Sapphire's Trade Center
	if h := o.last(t, 3); h.Map != "" || len(h.Pibs) != 0 {
		t.Fatalf("link room: %+v", h)
	}

	if h, ok := s.Here(1); !ok || h.Map != "MAP_ROUTE101" || h.You.X != 5 {
		t.Fatalf("Here(1) = %+v %v", h, ok)
	}
	if _, ok := s.Here(99); ok {
		t.Fatal("Here of a Pib with no position")
	}
}

// Move keeps the tile, map and gait before the last change of tile: footprints (plan 5) read it.
func TestPreviousTile(t *testing.T) {
	s := New(newOutbox().send, nil)
	now := time.Now()
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.move(1, route101, now)
	held := route101
	held.Free = false
	s.move(1, held, now) // same tile: not a step
	sp := s.at[1]
	if sp.prevKey != "" || sp.prev != (gen3.Where{}) {
		t.Fatalf("no step yet, prev %q %+v", sp.prevKey, sp.prev)
	}
	ran := route101
	ran.X, ran.Gait = 6, gen3.GaitRun
	s.move(1, ran, now)
	if sp.prevKey != "MAP_ROUTE101" || sp.prev.X != 5 || sp.prev.Gait != gen3.GaitWalk || sp.w.Gait != gen3.GaitRun {
		t.Fatalf("after a step: prev %q %+v, now %+v", sp.prevKey, sp.prev, sp.w)
	}
}

func TestStale(t *testing.T) {
	o := newOutbox()
	s := New(o.send, nil)
	now := time.Now()
	s.Playing(1, Who{"ANA", "magma", gen3.Ruby})
	s.Playing(2, Who{"JO", "aqua", gen3.Ruby})
	s.move(1, route101, now.Add(-stale-time.Second)) // no viewer since: off the map
	s.move(2, route101, now)
	o.reset()
	s.sweep(now)
	if h := o.last(t, 2); len(h.Pibs) != 0 {
		t.Fatalf("JO still sees %+v", h.Pibs)
	}
	if _, ok := s.Here(1); ok {
		t.Fatal("ANA still has a position")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/ground`
Expected: FAIL to build: `undefined: New`, `undefined: Who`, `undefined: stale`.

- [ ] **Step 3: Write the implementation**

`backend/internal/ground/ground.go`:

```go
// Package ground is what Pibs share on the map: where each one stands (their console's Where
// stream), their ghosts on other Pibs' screens, and the sprite sheets ghosts are drawn with, cut
// from the cartridges. Notes, stains and footprints come with later plans.
package ground

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const (
	stale      = 30 * time.Second // a Pib with no Where this long is off the map: the worker sends one every 10 s while watched
	sweepEvery = 5 * time.Second
)

// Who a Pib's ghost is: app tells ground when their play socket opens.
type Who struct {
	Handle string
	Side   string // "magma" or "aqua"
	Game   gen3.Game
}

// Ghost is another Pib on your map.
type Ghost struct {
	Pib    int64     `json:"pib"`
	Handle string    `json:"handle"`
	Side   string    `json:"side"`
	Game   gen3.Game `json:"game"`
	Gender string    `json:"gender"` // "brendan" or "may": the sprite sheet
	X      int16     `json:"x"`
	Y      int16     `json:"y"`
}

// You is where you stand, for your own overlay.
type You struct {
	X    int16 `json:"x"`
	Y    int16 `json:"y"`
	OW   bool  `json:"ow"`
	Free bool  `json:"free"`
}

// Here is the live socket's "here": who is on your map. Map is "" on a map with no key.
type Here struct {
	T    string  `json:"t"`
	Map  string  `json:"map"`
	You  You     `json:"you"`
	Pibs []Ghost `json:"pibs"`
}

// spot is a Pib's latest Where.
type spot struct {
	key  string // gen3.MapKey: "" on a map with no key (a link room)
	w    gen3.Where
	seen time.Time
	// The map, tile and gait before the last change of tile or map ("" and zero before the first):
	// footprints (social plan 5) take a step's direction and its new tile from them.
	prevKey string
	prev    gen3.Where
}

type Service struct {
	send  func(pib int64, v any)
	carts *carts.Service

	mu  sync.Mutex
	who map[int64]Who
	at  map[int64]*spot

	smu    sync.Mutex
	sheets map[string][]byte // PNG by cartridge sha1 and gender (sprites.go)
}

// New sends live messages through send (live.Hub.Send) and cuts sprite sheets from c's cartridges.
func New(send func(pib int64, v any), c *carts.Service) *Service {
	return &Service{send: send, carts: c, who: map[int64]Who{}, at: map[int64]*spot{}, sheets: map[string][]byte{}}
}

// Playing records who pib's ghost is, as their play socket opens (a switch may have changed it).
// A Where from a Pib ground has not seen is ignored: every watched console was opened from /play.
func (s *Service) Playing(pib int64, w Who) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.who[pib] = w
}

// Move takes a Pib's Where (fleet.OnWhere) and shows it to every Pib on the maps involved. It never
// blocks: live sends are queued.
//
// ponytail: the full list to everyone on the map on every move (a map holds a handful of Pibs);
// diff when crowds gather.
func (s *Service) Move(pib int64, w gen3.Where) { s.move(pib, w, time.Now()) }

func (s *Service) move(pib int64, w gen3.Where, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	who, ok := s.who[pib]
	if !ok {
		return
	}
	key := gen3.MapKey(who.Game, w.Group, w.Num)
	sp, had := s.at[pib]
	if !had {
		sp = &spot{}
		s.at[pib] = sp
	}
	old := sp.key
	if had && (old != key || sp.w.X != w.X || sp.w.Y != w.Y) {
		sp.prevKey, sp.prev = old, sp.w
	}
	sp.key, sp.w, sp.seen = key, w, now
	if had && old != key {
		s.push(old)
	}
	s.push(key)
	if key == "" {
		s.send(pib, s.here(pib)) // on no map: their own overlay empties
	}
}

// Here is pib's "here", for a new live socket; ok is false without a position.
func (s *Service) Here(pib int64) (Here, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.at[pib] == nil {
		return Here{}, false
	}
	return s.here(pib), true
}

// Loop drops Pibs whose console stopped reporting, until ctx ends.
func (s *Service) Loop(ctx context.Context) {
	t := time.NewTicker(sweepEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			s.sweep(now)
		}
	}
}

func (s *Service) sweep(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	left := map[string]bool{}
	for pib, sp := range s.at {
		if now.Sub(sp.seen) > stale {
			delete(s.at, pib)
			left[sp.key] = true
		}
	}
	for key := range left {
		s.push(key)
	}
}

// push sends every Pib on key their "here"; s.mu held.
func (s *Service) push(key string) {
	if key == "" {
		return
	}
	for pib, sp := range s.at {
		if sp.key == key {
			s.send(pib, s.here(pib))
		}
	}
}

// here builds pib's "here"; s.mu held, pib has a spot.
func (s *Service) here(pib int64) Here {
	me := s.at[pib]
	h := Here{T: "here", Map: me.key, You: You{me.w.X, me.w.Y, me.w.OW, me.w.Free}, Pibs: []Ghost{}}
	if me.key == "" {
		return h
	}
	for p, sp := range s.at {
		if p == pib || sp.key != me.key {
			continue
		}
		who := s.who[p]
		gender := "brendan"
		if sp.w.Gender == 1 {
			gender = "may"
		}
		h.Pibs = append(h.Pibs, Ghost{p, who.Handle, who.Side, who.Game, gender, sp.w.X, sp.w.Y})
	}
	slices.SortFunc(h.Pibs, func(a, b Ghost) int { return cmp.Compare(a.Pib, b.Pib) })
	return h
}
```

- [ ] **Step 4: Add the module rule**

In `backend/internal/arch_test.go`, after the `internal/turf` row:

```go
	{"internal/ground", []string{"internal/platform/", "internal/gen3", "internal/runs", "internal/pibs", "internal/carts"}},
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `cd backend && go test -count=1 -race ./internal/ground && go test -count=1 ./internal -run ModuleRules && go vet ./internal/ground && gofmt -l internal`
Expected: `ok` twice, no vet or gofmt output.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/ground/ground.go backend/internal/ground/ground_test.go backend/internal/arch_test.go
git commit -m "ground: positions and ghosts per map key"
```

---

### Task 11: The ghost overlay on /play

**Files:**
- Create: `frontend/src/lib/Ghosts.svelte`
- Modify: `frontend/src/routes/play/+page.svelte` (imports; `.screen` markup and its comment)

**Interfaces:**
- Consumes: `live.here` (Task 6), `spriteSheet`, `Ghost` (Task 6), `place`, `facingOf`, `frameOf`, `SCREEN_W`, `SCREEN_H`, `Facing`, `Spot` (Task 5).
- Produces: `<Ghosts />`: no props.

- [ ] **Step 1: Write the component**

`frontend/src/lib/Ghosts.svelte`:

```svelte
<script lang="ts">
	// Other Pibs on your map, over the game in GBA pixels (social spec, "Ghosts"): their game's player
	// sprite, translucent, a name tag above; pinned to the edge with an arrow when off screen. Placed in
	// percentages of the 240x160 screen and sized with cqw: nothing is measured in JS.
	import { onDestroy, untrack } from 'svelte';
	import { live } from '#lib/live.svelte.ts';
	import { spriteSheet, type Ghost } from '#lib/api.ts';
	import { facingOf, frameOf, place, SCREEN_H, SCREEN_W, type Facing, type Spot } from '#lib/ghosts.ts';

	type Walk = { x: number; y: number; facing: Facing; step: number; walking: boolean };
	let walks = $state<Record<number, Walk>>({});
	const timers = new Map<number, ReturnType<typeof setTimeout>>();

	// Each here: a ghost one tile from where it was faces that way and walks for ~200 ms.
	$effect(() => {
		const pibs = live.here?.pibs ?? [];
		untrack(() => {
			for (const key of Object.keys(walks)) if (!pibs.some((g) => g.pib === +key)) delete walks[+key];
			for (const g of pibs) {
				const w = walks[g.pib];
				if (!w) {
					walks[g.pib] = { x: g.x, y: g.y, facing: 'down', step: 0, walking: false };
					continue;
				}
				const dx = g.x - w.x;
				const dy = g.y - w.y;
				if (!dx && !dy) continue;
				w.facing = facingOf(dx, dy, w.facing);
				w.x = g.x;
				w.y = g.y;
				if (Math.abs(dx) + Math.abs(dy) !== 1) continue;
				w.step++;
				w.walking = true;
				clearTimeout(timers.get(g.pib));
				timers.set(g.pib, setTimeout(() => (w.walking = false), 200));
			}
		});
	});
	onDestroy(() => timers.forEach(clearTimeout));

	// Your own overlay hides while the overworld is not running (a battle, a menu screen).
	function shown(): { g: Ghost; spot: Spot; frame: number; flip: boolean }[] {
		const here = live.here;
		if (!here?.you.ow) return [];
		const me = here.you;
		return here.pibs.flatMap((g) => {
			const spot = place(g.x - me.x, g.y - me.y);
			const w = walks[g.pib];
			return spot ? [{ g, spot, ...frameOf(w?.facing ?? 'down', w?.walking ?? false, w?.step ?? 0) }] : [];
		});
	}
	const ghosts = $derived(shown());
	const left = (x: number) => `${(x / SCREEN_W) * 100}%`;
	const top = (y: number) => `${(y / SCREEN_H) * 100}%`;
</script>

<div class="ghosts" aria-hidden="true">
	{#each ghosts as s (s.g.pib)}
		{#if s.spot.on}
			<div class="ghost {s.g.side}" style:left={left(s.spot.x)} style:top={top(s.spot.y)}>
				<span
					class="sprite"
					class:flip={s.flip}
					style:background-image="url({spriteSheet(s.g.game, s.g.gender)})"
					style:background-position="{(s.frame / 8) * 100}% 0"
				></span>
				<span class="tag">{s.g.handle}</span>
			</div>
		{:else}
			<div class="pin {s.g.side}" style:left={left(s.spot.x)} style:top={top(s.spot.y)}>
				<span class="arrow" style:rotate="{s.spot.angle}deg"></span>
				<span class="tag">{s.g.handle}</span>
			</div>
		{/if}
	{/each}
</div>

<style>
	/* The GBA screen: 1 GBA px = 100cqw / 240. */
	.ghosts {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		container-type: size;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	.ghost {
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(32 / 160 * 100%);
		transition:
			left 200ms linear,
			top 200ms linear;
	}
	.sprite {
		position: absolute;
		inset: 0;
		background-size: 900% 100%;
		background-repeat: no-repeat;
		image-rendering: pixelated;
		opacity: 0.75;
	}
	.sprite.flip {
		transform: scaleX(-1);
	}
	.tag {
		position: absolute;
		bottom: 100%;
		left: 50%;
		translate: -50% 0;
		box-sizing: border-box;
		height: calc(9 * var(--px));
		padding: 0 calc(2 * var(--px));
		border: var(--px) solid;
		font-family: var(--font-label);
		font-size: calc(7 * var(--px));
		line-height: calc(7 * var(--px));
		text-transform: uppercase;
		white-space: nowrap;
	}
	.magma .tag {
		background: color-mix(in srgb, var(--magma-deep) 85%, transparent);
		color: var(--magma-tint);
		border-color: var(--magma);
	}
	.aqua .tag {
		background: color-mix(in srgb, var(--aqua-deep) 85%, transparent);
		color: var(--aqua-tint);
		border-color: var(--aqua);
	}
	/* Off screen within 20 tiles: the tag at the edge, an arrow pointing at them. */
	.pin {
		position: absolute;
		translate: -50% -50%;
	}
	.pin .tag {
		position: static;
		display: block;
		translate: none;
	}
	/* A point at the tag's centre, turned toward the ghost; the 6 px triangle rides 12 px out on it.
	   ponytail: a wide tag can cover the arrow's base; offset by the tag's width if it reads badly. */
	.arrow {
		position: absolute;
		left: 50%;
		top: 50%;
		width: 0;
		height: 0;
	}
	.arrow::after {
		content: '';
		position: absolute;
		left: calc(12 * var(--px));
		top: calc(-3 * var(--px));
		width: calc(6 * var(--px));
		height: calc(6 * var(--px));
		clip-path: polygon(0 0, 100% 50%, 0 100%);
	}
	.magma .arrow::after {
		background: var(--magma);
	}
	.aqua .arrow::after {
		background: var(--aqua);
	}
	@media (prefers-reduced-motion: reduce) {
		.ghost {
			transition: none;
		}
	}
</style>
```

- [ ] **Step 2: Mount it on /play**

In `frontend/src/routes/play/+page.svelte`, after `import { gameName, played, sideName } from '#lib/names.ts';`:

```ts
	import Ghosts from '#lib/Ghosts.svelte';
```

Replace the comment and the tint line:

```svelte
				<!-- Stacking inside .screen (canvas, overlay, toasts, today) is shared with the turf tint layer: keep it. -->
				<div class="screen">
					<canvas bind:this={canvas} width={W} height={H}></canvas>
					<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
```

with:

```svelte
				<!-- Stacking inside .screen, bottom up: canvas, turf tint, ghosts, fast badge, overlay, toasts, today. Keep it. -->
				<div class="screen">
					<canvas bind:this={canvas} width={W} height={H}></canvas>
					<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
					<Ghosts />
```

- [ ] **Step 3: Run the checks**

Run: `cd frontend && npm run check && npm test && npm run build`
Expected: svelte-check reports 0 errors and 0 warnings; tests `# fail 0`; the build writes `build/`.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/lib/Ghosts.svelte frontend/src/routes/play/+page.svelte
git commit -m "play: ghosts of the Pibs on your map"
```

---

### Task 12: fleet `OnWhere`

**Files:**
- Modify: `backend/internal/fleet/brain.go` (`Fleet` struct; `serve`'s switch)
- Test: `backend/internal/fleet/http_test.go` (append `TestWhere`)

**Interfaces:**
- Consumes: `wire.Where`, `worker.Where` (Task 8), `gen3.Where` (Task 1).
- Produces: `fleet.Fleet.OnWhere func(pib int64, w gen3.Where)`: called on the link's read loop for a placed console's current run only.

- [ ] **Step 1: Write the failing test**

Append to `backend/internal/fleet/http_test.go`:

```go
// A Where reaches OnWhere only for a console placed on that link and playing that run.
func TestWhere(t *testing.T) {
	f, url, cart := setup(t)
	got := make(chan gen3.Where, 4)
	f.OnWhere = func(pib int64, w gen3.Where) {
		if pib == cart.PibID {
			got <- w
		}
	}
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)
	p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.CloseNow()
	expect(t, w, wire.Watch)

	where := func(run int64, x int16) []byte {
		b, _ := json.Marshal(worker.Where{Run: run, Where: gen3.Where{X: x}})
		return b
	}
	send(t, w, wire.Where, cart.PibID, where(8, 1)) // another run's console: stale after a switch
	send(t, w, wire.Where, 99, where(7, 2))         // no console placed for this Pib
	send(t, w, wire.Where, cart.PibID, where(7, 3))
	select {
	case g := <-got:
		if g.X != 3 {
			t.Fatalf("got x %d, want 3: a stale Where went through", g.X)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no Where")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/fleet -run TestWhere`
Expected: FAIL to build: `f.OnWhere undefined (type *Fleet has no field or method OnWhere)`.

- [ ] **Step 3: Write the implementation**

In `backend/internal/fleet/brain.go`, in `type Fleet struct`, after `OnProgress`:

```go
	// OnWhere, if set, gets where a watched Pib's player stands (worker.Fleet.OnWhere), for the
	// console's current run only. It runs on the link's read loop: it must not block.
	OnWhere func(pib int64, w gen3.Where)
```

In `serve`, after the `case wire.Progress:` block:

```go
		case wire.Where:
			var m worker.Where
			if err := json.Unmarshal(p, &m); err != nil {
				slog.Error("where unreadable", "err", err)
				break
			}
			f.mu.Lock()
			c := f.consoles[pib]
			ours := c != nil && c.l == l && c.run == m.Run // not a console that ran an older run
			f.mu.Unlock()
			if ours && f.OnWhere != nil {
				f.OnWhere(pib, m.Where)
			}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test -count=1 -race ./internal/fleet && go vet ./internal/fleet && gofmt -l internal`
Expected: `ok  	github.com/tomassirio/PPPPv3/backend/internal/fleet`, no other output.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/fleet/brain.go backend/internal/fleet/http_test.go
git commit -m "fleet: OnWhere, a watched Pib's position"
```

---

### Task 13: Sprite sheets route

**Files:**
- Create: `backend/internal/ground/sprites.go`
- Create: `backend/internal/ground/http.go`
- Test: `backend/internal/ground/http_test.go`

**Interfaces:**
- Consumes: `gen3.PlayerSheet` (Task 7); `Service.carts`, `smu`, `sheets` (Task 10); `carts.Service.ForGame`, `carts.Service.Load`, `carts.ErrNotFound`, `carts.Service.Upload`, `carts.ErrUnsupported`, `carts.Game`; `testkit.Postgres`; `web.Error`.
- Produces:
  - `var ErrNoSheet = errors.New("no cartridge of that game yet")`
  - `func (s *Service) Sheet(ctx context.Context, g carts.Game, gender uint8) ([]byte, error)`
  - `type Handlers struct { S *Service }`; `func (h Handlers) Sprite(w http.ResponseWriter, r *http.Request)`: path values `game` and `sheet` (`brendan.png` or `may.png`)

- [ ] **Step 1: Write the failing test**

`backend/internal/ground/http_test.go`:

```go
package ground_test

import (
	"context"
	"errors"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/testkit"
)

func TestSprite(t *testing.T) {
	db := testkit.Postgres(t)
	cs, err := carts.New(db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sprites/{game}/{sheet}", ground.Handlers{S: ground.New(func(int64, any) {}, cs)}.Sprite)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	for _, path := range []string{"/sprites/emerald/may.png", "/sprites/emerald/bob.png", "/sprites/gold/may.png", "/sprites/ruby/brendan"} {
		if rec := get(path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", path, rec.Code)
		}
	}

	// With ROMs: both sheets of every game uploaded, cut in memory.
	dir := os.Getenv("PPPP_TEST_ROMS")
	paths, _ := filepath.Glob(filepath.Join(dir, "*.gba"))
	if dir == "" || len(paths) == 0 {
		t.Skip("PPPP_TEST_ROMS has no .gba files: sheets not checked")
	}
	games := map[carts.Game]bool{}
	for _, p := range paths {
		rom, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		c, err := cs.Upload(context.Background(), rom)
		if errors.Is(err, carts.ErrUnsupported) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		games[c.Game] = true
	}
	for g := range games {
		for _, sheet := range []string{"brendan.png", "may.png"} {
			rec := get("/sprites/" + string(g) + "/" + sheet)
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" || rec.Header().Get("Cache-Control") != "private, max-age=86400" {
				t.Fatalf("%s %s: %d %v", g, sheet, rec.Code, rec.Header())
			}
			img, err := png.Decode(rec.Body)
			if err != nil || img.Bounds().Dx() != 144 || img.Bounds().Dy() != 32 {
				t.Fatalf("%s %s: %v %v", g, sheet, img.Bounds(), err)
			}
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/ground -run TestSprite`
Expected: FAIL to build: `undefined: ground.Handlers`.

- [ ] **Step 3: Write the implementation**

`backend/internal/ground/sprites.go`:

```go
package ground

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"strconv"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// ErrNoSheet is Sheet's answer when no cartridge of that game is uploaded.
var ErrNoSheet = errors.New("no cartridge of that game yet")

// Sheet is the PNG of a game's player (gender 0 Brendan, 1 May): the 9 walking frames, 16x32 each,
// in a row (gen3.PlayerSheet), cut from the game's newest cartridge on first ask and kept in memory
// by cartridge sha1. Never written to disk: ROM-derived art stays out of files and the repo.
//
// ponytail: one lock over every sheet build: only a sheet's first ask loads a ROM.
func (s *Service) Sheet(ctx context.Context, g carts.Game, gender uint8) ([]byte, error) {
	c, err := s.carts.ForGame(ctx, g)
	if errors.Is(err, carts.ErrNotFound) {
		return nil, ErrNoSheet
	}
	if err != nil {
		return nil, err
	}
	key := c.SHA1 + "/" + strconv.Itoa(int(gender))
	s.smu.Lock()
	defer s.smu.Unlock()
	if b, ok := s.sheets[key]; ok {
		return b, nil
	}
	rom, err := s.carts.Load(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	img, ok := gen3.PlayerSheet(rom, gender)
	if !ok {
		return nil, fmt.Errorf("cartridge %d: gen3 has no sprite table for it", c.ID)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	s.sheets[key] = buf.Bytes()
	return buf.Bytes(), nil
}
```

`backend/internal/ground/http.go`:

```go
package ground

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/tomassirio/PPPPv3/backend/internal/carts"
	"github.com/tomassirio/PPPPv3/backend/internal/platform/web"
)

// Handlers serve ground's HTTP side. Their URLs and guards are in app/routes.go.
type Handlers struct{ S *Service }

// Sprite serves a ghost's sheet: path values "game" (ruby, sapphire, emerald) and "sheet"
// (brendan.png or may.png).
func (h Handlers) Sprite(w http.ResponseWriter, r *http.Request) {
	gender, ok := map[string]uint8{"brendan.png": 0, "may.png": 1}[r.PathValue("sheet")]
	if !ok {
		web.Error(w, http.StatusNotFound, "no such sprite")
		return
	}
	b, err := h.S.Sheet(r.Context(), carts.Game(r.PathValue("game")), gender)
	if errors.Is(err, ErrNoSheet) {
		web.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		slog.Error("sprite sheet", "game", r.PathValue("game"), "err", err)
		web.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(b)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/ground && go vet ./internal/ground && gofmt -l internal`
Expected: `ok` (TestSprite's ROM part skips without ROMs), no other output.

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 -v ./internal/ground -run TestSprite`
Expected: `--- PASS: TestSprite`.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/ground/sprites.go backend/internal/ground/http.go backend/internal/ground/http_test.go
git commit -m "ground: ghost sprite sheets from the cartridges"
```

---

### Task 14: Wiring in app, routes and docs

**Files:**
- Create: `backend/internal/app/live.go`
- Test: `backend/internal/app/live_test.go`
- Modify: `backend/internal/app/brain.go` (imports; services after `feedSvc`; `play` and new handlers; `cartOf`)
- Modify: `backend/internal/app/routes.go` (imports; `handlers`; two routes)
- Modify: `docs/architecture.md` (module table and the arch_test sentence)

**Interfaces:**
- Consumes: `live.New`, `(*live.Hub).Send`, `(*live.Hub).Handler` (Task 3); `ground.New`, `Playing`, `Move`, `Here`, `Loop`, `Who`, `Handlers` (Tasks 10, 13); `fleet.Fleet.OnWhere` (Task 12); `runs.Service.Current`, `runs.ErrNoRun`; `auth.Current`.
- Produces: `GET /ws/live` (signed in), `GET /api/v1/sprites/{game}/{sheet}` (signed in); `app.tagOf(name string) string`; `app.hello(...)`.

- [ ] **Step 1: Write the failing test**

`backend/internal/app/live_test.go`:

```go
package app

import "testing"

func TestTagOf(t *testing.T) {
	for name, want := range map[string]string{
		"Ana López":            "Ana",
		"jo_99 the second":     "jo_99",
		"Tomás Sirio":          "Toms", // ASCII only until handles (social plan 2)
		"Maximiliano-Augustus": "MaximilianoAugus",
		"":                     "PIB",
		"  ":                   "PIB",
		"Ñ":                    "PIB",
	} {
		if got := tagOf(name); got != want {
			t.Errorf("tagOf(%q) = %q, want %q", name, got, want)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/app -run TagOf`
Expected: FAIL to build: `undefined: tagOf`.

- [ ] **Step 3: Write `app/live.go`**

`backend/internal/app/live.go`:

```go
package app

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/tomassirio/PPPPv3/backend/internal/auth"
	"github.com/tomassirio/PPPPv3/backend/internal/ground"
	"github.com/tomassirio/PPPPv3/backend/internal/runs"
)

// hello is what a new /ws/live socket gets first: who the Pib is, then their map if they stand on
// one. Later plans add the chat limits, unread alerts and the mute and dark ends.
func hello(rs *runs.Service, g *ground.Service) func(context.Context, int64) []any {
	return func(ctx context.Context, pib int64) []any {
		p, _ := auth.Current(ctx)
		me := map[string]any{"pib": pib, "handle": tagOf(p.Name), "side": nil}
		r, err := rs.Current(ctx, pib)
		if err == nil {
			me["side"] = r.Side
		} else if !errors.Is(err, runs.ErrNoRun) {
			slog.Warn("live hello: run", "pib", pib, "err", err)
		}
		out := []any{map[string]any{"t": "hello", "me": me}}
		if h, ok := g.Here(pib); ok {
			out = append(out, h)
		}
		return out
	}
}

// tagOf is a Pib's name tag until handles exist (social plan 2 replaces it with pibs.handle): the
// first word of their name, ASCII letters, digits and _ only, at most 16; "PIB" if nothing is left.
func tagOf(name string) string {
	f := strings.Fields(name)
	if len(f) == 0 {
		return "PIB"
	}
	var b strings.Builder
	for _, r := range f[0] {
		if b.Len() < 16 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "PIB"
	}
	return b.String()
}
```

- [ ] **Step 4: Wire the brain**

In `backend/internal/app/brain.go`, add the imports `"github.com/tomassirio/PPPPv3/backend/internal/ground"` and `"github.com/tomassirio/PPPPv3/backend/internal/platform/live"`.

After `consoles.OnProgress = recorder(ctx, feedSvc, turfSvc, consoles.Notify)` add:

```go
	hub := live.New()
	groundSvc := ground.New(hub.Send, cartsSvc)
	go groundSvc.Loop(ctx)
	consoles.OnWhere = groundSvc.Move // ghosts: the consoles' positions, pushed on /ws/live
```

Replace the `play:` entry of the `handlers{...}` literal:

```go
		play: fleet.Handlers{F: consoles, CartOf: func(ctx context.Context) (fleet.Cart, error) {
			return cartOf(ctx, runsSvc, cartsSvc, pibOf(ctx))
		}, Secret: secret},
```

with:

```go
		play: fleet.Handlers{F: consoles, CartOf: func(ctx context.Context) (fleet.Cart, error) {
			cart, run, err := cartOf(ctx, runsSvc, cartsSvc, pibOf(ctx))
			if err == nil { // the play socket opens: ground learns who this Pib's ghost is
				me, _ := auth.Current(ctx)
				groundSvc.Playing(me.ID, ground.Who{Handle: tagOf(me.Name), Side: string(run.Side), Game: cart.Game})
			}
			return cart, err
		}, Secret: secret},
		live:   hub.Handler(pibOf, hello(runsSvc, groundSvc)),
		ground: ground.Handlers{S: groundSvc},
```

Replace `cartOf` at the end of the file with:

```go
// cartOf is what the Pib's console boots: their run's cartridge, patched; and the run.
func cartOf(ctx context.Context, rs *runs.Service, cs *carts.Service, pib int64) (fleet.Cart, runs.Run, error) {
	run, err := rs.Current(ctx, pib)
	if errors.Is(err, runs.ErrNoRun) {
		return fleet.Cart{}, run, fleet.ErrNoCart
	}
	if err != nil {
		return fleet.Cart{}, run, err
	}
	rom, err := cs.Load(ctx, run.CartridgeID)
	if err != nil {
		return fleet.Cart{}, run, err
	}
	sum := sha1.Sum(rom)
	return fleet.Cart{RunID: run.ID, PibID: pib, Game: gen3.Game(run.Game), ROM: rom, SHA1: hex.EncodeToString(sum[:])}, run, nil
}
```

- [ ] **Step 5: Add the routes**

In `backend/internal/app/routes.go`, add the import `"github.com/tomassirio/PPPPv3/backend/internal/ground"`. In `type handlers struct`, after `turf   turf.Handlers`:

```go
	ground ground.Handlers
	live   http.HandlerFunc
```

After the `/ws/play` route:

```go
	// The site-wide live socket (out only: hello, here) and the ghosts' sprite sheets
	signedIn("GET /ws/live", h.live)
	signedIn("GET /api/v1/sprites/{game}/{sheet}", h.ground.Sprite) // {sheet}: brendan.png or may.png
```

- [ ] **Step 6: Document the modules**

In `docs/architecture.md`, in the module table after the `turf` row:

```markdown
| `ground` | What Pibs share on the map: positions (the consoles' `Where` stream, in memory), ghosts per map key, the ghosts' sprite sheets cut from the cartridges in memory; later notes, stains, footprints | `platform`, `gen3`, `runs`, `pibs`, `carts` |
```

Change the `platform/...` row's "Owns" cell to: `Infrastructure with no game words: config, http helpers, postgres, redis, metrics, the live socket hub (live: /ws/live, Send(pib, v), out only)`.

Change the `gen3` row's "Owns" cell to: `Pure Gen 3 RAM, save and ROM reader; Hoenn zones, the map-to-zone and map key tables, turf weather, the player's position (Where), the per-revision ROM table (player sprite sheets)`.

Change the `wire` row's "Owns" cell to: `Messages between console, worker and brain (Where: a watched player's position)`.

Change the sentence under the table to: "`backend/internal/arch_test.go` enforces the "may import" column for `platform`, `emu`, `wire`, `fleet`, `worker`, `feed`, `turf`, `ground` and `gen3`, and that only `cmd/` imports `app`."

- [ ] **Step 7: Run the whole backend**

Run: `cd backend && gofmt -l . && go vet ./... && go test -count=1 ./...`
Expected: no gofmt or vet output; every package `ok` (ROM tests skip without `PPPP_TEST_ROMS`; Docker must run for testcontainers).

- [ ] **Step 8: Commit**

```bash
git add backend/internal/app/live.go backend/internal/app/live_test.go backend/internal/app/brain.go backend/internal/app/routes.go docs/architecture.md
git commit -m "app: wire the live socket, positions and ghost sheets"
```

---

### Task 15: Whole check, the screen by eye, PR

**Files:**
- Modify (only if Step 3 calls for it): `frontend/src/lib/ghosts.ts`, `frontend/src/lib/ghosts.test.ts`

**Interfaces:**
- Consumes: everything above.
- Produces: a PR.

- [ ] **Step 1: Every test, with ROMs**

Run:

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test
cd .. && helm lint chart
```

Expected: no gofmt or vet output; every Go package `ok` (with `.sav` files next to the ROMs,
`TestWhere` and `TestTurfWeather` run); svelte-check reports 0 errors; `# fail 0`;
`1 chart(s) linted, 0 chart(s) failed`.

- [ ] **Step 2: Run it locally with two Pibs**

```bash
docker compose up -d
cd backend && set -a && . ../.env && set +a && PPPP_DEV_LOGIN=true go run ./cmd/pppp3 brain
cd frontend && npm run dev -- --host 127.0.0.1 --port 5173
```

Upload a ROM as admin (`/admin`). Sign in as two Pibs in two browser profiles through the dev login
(`http://127.0.0.1:5173/api/v1/auth/dev?email=a@x.io&admin=true`, then `b@x.io`), start a run for
each and open `/play` in both. Walk both onto the same town or route.

Expected: each sees the other as a translucent Brendan or May with an uppercase name tag in the
other's side colour; stepping turns and walks the ghost; walking away pins the tag to the edge with an
arrow; entering a battle hides your own ghosts and keeps you on your tile in the other's view; closing
one `/play` removes that ghost from the other within ~35 s (30 s stale plus the 5 s sweep); DevTools → Network → WS shows one
`/ws/live` per tab with `hello` then `here` frames.

- [ ] **Step 3: Calibrate the feet**

Stand the two Pibs on adjacent tiles, one directly below the other. The ghost's feet must cover its
tile exactly, the same height as your own sprite's feet one tile over. If the ghost is 8 px too high,
set `ME_Y = 80` in `frontend/src/lib/ghosts.ts`; 8 px too low, `ME_Y = 64`; then shift every `y` in
`ghosts.test.ts` by the same 8, run `npm test`, and commit:

```bash
git add frontend/src/lib/ghosts.ts frontend/src/lib/ghosts.test.ts
git commit -m "play: ghost feet on their tile"
```

- [ ] **Step 4: Measure the position cost**

With one console watched, run `top -l 5 -stats pid,command,cpu | grep pppp3` (macOS) for the brain
and the console process, once as is and once with `/play` closed (no Where stream). Note both numbers
in the PR body (the spec's open question 2: "four peeks (five on Emerald) every 250 ms per watched console, plus watchGame's, on a Pi 4 ...
measure in plan 1").

- [ ] **Step 5: Push and open the PR**

```bash
git push -u origin feat/social-live
gh pr create --title "Social 1: live socket, positions and ghosts" --body "$(cat <<'EOF'
Social plan 1 (docs/superpowers/plans/2026-12-08-social-1-live.md):

- gen3: revisions by GBA header (CB2_Overworld, player sprites), the Where read (pos, map, ow, free, gender, gait), map keys (47 Emerald maps split at 15%), PlayerSheet
- worker: the 250 ms Where stream while watched; wire kind Where ('X'); fleet.OnWhere
- platform/live: /ws/live hub; ground: positions, ghosts per map key, the previous tile for footprints, sprite sheets in memory
- /play: the ghost overlay (sprites, tags, edge pins); one live socket per tab
- chart: <release>-brain-config ConfigMap from brain.settings (turf tick and TZ moved there)

ROM tests (skip without PPPP_TEST_ROMS): gen3 TestPlayerSheetROMs, emu TestWhere (needs a .sav), ground TestSprite.
Position cost on this machine: <the numbers from Task 15 Step 4>

🤖 Generated with [Claude Code](https://claude.com/claude-code)
EOF
)"
```

Replace `<the numbers from Task 15 Step 4>` with the measured CPU figures before running it. Do not
merge: the `test` check must go green and the user merges.

---

## Appendix: map key generator

Sparse checkouts of pret's map data (about 30 MB):

```bash
for r in pokeruby pokeemerald; do
  git clone -q --depth 1 --filter=blob:none --sparse https://github.com/pret/$r.git
  (cd $r && git sparse-checkout set data/maps data/layouts)
done
python3 -I mapkeys.py pokeruby pokeemerald > tables.go.txt
```

It prints the two Go tables (`rsMapKeys`, `eMapKeys`) to stdout and, on stderr, the 47 split maps and
the link rooms found. `mapkeys.py`:

```python
# Prints gen3's map key tables from pret's data (pokeruby, pokeemerald checkouts with data/maps and data/layouts).
# python3 -I mapkeys.py <pokeruby> <pokeemerald>
import json, os, sys

LINK = {"MAP_BATTLE_COLOSSEUM_2P", "MAP_BATTLE_COLOSSEUM_4P", "MAP_TRADE_CENTER", "MAP_RECORD_CORNER", "MAP_UNION_ROOM",
        "MAP_SINGLE_BATTLE_COLOSSEUM", "MAP_DOUBLE_BATTLE_COLOSSEUM"} | {"MAP_LINK_CONTEST_ROOM%d" % i for i in range(1, 7)}

# R/S names that pokeemerald renamed: the same place (same size, tilesets and metatiles), checked by hand.
ALIAS = {"MAP_UNDERWATER%d" % (i + 1): "MAP_UNDERWATER_ROUTE%d" % r for i, r in enumerate((124, 126, 127, 128))}
ALIAS.update({"MAP_EVER_GRANDE_CITY_CORRIDOR%d" % i: "MAP_EVER_GRANDE_CITY_HALL%d" % i for i in range(1, 6)})
ALIAS.update({
    "MAP_EVER_GRANDE_CITY_POKEMON_LEAGUE": "MAP_EVER_GRANDE_CITY_POKEMON_LEAGUE_1F",
    "MAP_SLATEPORT_CITY_HOUSE1": "MAP_SLATEPORT_CITY_NAME_RATERS_HOUSE",
    "MAP_SLATEPORT_CITY_HOUSE2": "MAP_SLATEPORT_CITY_HOUSE",
    "MAP_FALLARBOR_TOWN_HOUSE1": "MAP_FALLARBOR_TOWN_COZMOS_HOUSE",
    "MAP_FALLARBOR_TOWN_HOUSE2": "MAP_FALLARBOR_TOWN_MOVE_RELEARNERS_HOUSE",
    "MAP_SOOTOPOLIS_CITY_HOUSE8": "MAP_SOOTOPOLIS_CITY_LOTAD_AND_SEEDOT_HOUSE",
    "MAP_SAFARI_ZONE_NORTHEAST": "MAP_SAFARI_ZONE_NORTH",  # Emerald's NORTHEAST/SOUTHEAST are its new areas
    "MAP_SAFARI_ZONE_SOUTHEAST": "MAP_SAFARI_ZONE_SOUTH",
})
TILESET = {"gTileset_Ship": "gTileset_InsideShip"}  # renamed, the same tiles

def load(root, alias={}):
    groups = json.load(open(os.path.join(root, "data/maps/map_groups.json")))
    layouts = {l["id"]: l for l in json.load(open(os.path.join(root, "data/layouts/layouts.json")))["layouts"] if "id" in l}
    tab = []
    for g in groups["group_order"]:
        row = []
        for name in groups[g]:
            m = json.load(open(os.path.join(root, "data/maps", name, "map.json")))
            l = layouts[m["layout"]]
            blocks = open(os.path.join(root, l["blockdata_filepath"]), "rb").read()
            ts = [TILESET.get(t, t) for t in (l["primary_tileset"], l["secondary_tileset"])]
            row.append((alias.get(m["id"], m["id"]), (l["width"], l["height"], ts[0], ts[1], blocks)))
        tab.append(row)
    return tab

rs, e = load(sys.argv[1], ALIAS), load(sys.argv[2])
rsl = {k: v for row in rs for k, v in row}
el = {k: v for row in e for k, v in row}
def differs(a, b):
    """Same tiles mean the same place: split when the size or tilesets differ or over 15% of the metatiles do."""
    if a[:4] != b[:4]:
        return True
    n = len(a[4]) // 2
    meta = lambda x, i: (x[2 * i] | x[2 * i + 1] << 8) & 0x3FF
    return sum(meta(a[4], i) != meta(b[4], i) for i in range(n)) > 0.15 * n

split = sorted(k for k in el if k in rsl and k not in LINK and differs(rsl[k], el[k]))
links = sorted(k for k in set(rsl) | set(el) if k in LINK)
print("// split (%d): %s" % (len(split), " ".join(split)), file=sys.stderr)
print("// link rooms: %s" % " ".join(links), file=sys.stderr)
missing = [k for k in LINK if k not in rsl and k not in el]
print("// link ids not found: %s" % missing, file=sys.stderr)

def key(k, emerald):
    if k in LINK: return ""
    if emerald and k in split: return k + "@E"
    return k

for name, tab, em in (("rsMapKeys", rs, False), ("eMapKeys", e, True)):
    print("var %s = [][]string{" % name)
    for row in tab:
        print("\t{" + ", ".join('"%s"' % key(k, em) for k, _ in row) + "},")
    print("}")
```
