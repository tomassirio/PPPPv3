# Turf war 2b: tint and weather Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A held zone looks held: the play screen is tinted with the holder's colour, the game draws Magma's drought sun or Aqua's rain on the zone's towns and routes, and the turf map shows a sun or rain mark on those zones.

**Architecture:** `turf` caches each zone's look (holder, not contested, at the last tick) and hands it to `fleet` through an `OnLooks` hook at start and after every tick. `fleet` forwards the looks to every worker (`wire.Looks`) and sends each play socket a `{"zone","name","look"}` text message when the Pib's zone or its look changes. The worker, on its 1 s game read, writes the turf weather into the game's memory (`wire.Poke`, new) when the player stands on a town or route whose weather is not the wanted one. `gen3` holds the facts (addresses, weather ids, story-weather zones) and the pure decisions. The frontend adds a CSS tint layer on `/play` and a mark on `/turf`.

**Tech Stack:** Go 1.26, cgo libmgba (`emu`), `github.com/coder/websocket`, pgx v5 (testcontainers), SvelteKit 3 / Svelte 5 runes, `node --test`.

## Read this first: the spec is wrong about battles

The spec says battles read the saved weather through `GetCurrentWeather()`, so writing only the
drawing state would keep battles clean. **pret's source says otherwise**, in all three games:

- `GetCurrentWeather()` returns `gWeatherPtr->currWeather`, the drawing state (pokeemerald and
  pokeruby `src/field_weather.c`).
- Battles start their weather from it: `ABILITYEFFECT_SWITCH_IN_WEATHER` does
  `switch (GetCurrentWeather())`: any rain → rain, `WEATHER_SANDSTORM` → sandstorm,
  `WEATHER_DROUGHT` → sun (pokeemerald `src/battle_util.c` ~l.2479, pokeruby `src/battle_util.c` ~l.1795).
- And the game redraws the drawing state from the **saved** weather every time it returns to the
  field: `ResumeMap` → `StartWeather` + `ResumePausedWeather` (Emerald) / `sub_8080750` (R/S) →
  `SetCurrentAndNextWeather(GetSavedWeather())` (`src/overworld.c`). That runs after every battle and
  every menu screen (bag, party, Pokédex). A drawing-only write would vanish after the first battle.

So the spec's **fallback** applies, decided from the source (the ROM test in Task 3 confirms the
mechanism): turf weather writes the drawing state's next weather **and the saved weather**, and
**battles on a held zone's towns and routes start in rain (Aqua) or harsh sun (Magma)**. This is
marked with a `ponytail:` comment in `worker/weather.go` naming the upgrade path (put `currWeather`
back to the map's own while `gMain.inBattle`). The saved weather byte reaches the `.sav` only if the
player saves on that map, and the game overwrites it from the map header at the next map load.

## Global Constraints

- Looks: Magma holds → tint red, weather drought sun; Aqua holds → tint blue, weather rain; contested (2a's rule: 0.45 ≤ share ≤ 0.55 with points on both sides) or nobody → no tint, the game's own weather. The holder of a contested zone is ignored.
- The tint covers the whole zone (outdoor maps, buildings, caves, battles). Weather only on the zone's outdoor maps (map group 0, maps 0–49: the towns and routes), never indoors, in caves or underwater.
- Story weather wins: zones whose own town/route map changes weather for the story keep the game's weather (no write, no map mark); the tint still applies. Generated list: Routes 111, 113, 119, 120, 123 and Sootopolis (see Facts).
- No thunderstorms, no contested swaps, no timers: weather changes on entering a map of another zone and when the 20:00 tick flips a zone.
- Play socket text message, same channel and wire kind as toasts (`wire.Toast`): `{"zone":"route-104","name":"Route 104","look":"magma"|"aqua"|null}`; unknown map: `{"zone":"","name":"","look":null}`.
- Tint: a layer over the canvas, `mix-blend-mode`, strength from one CSS custom property (0.18), 1 s fade, no fade under `prefers-reduced-motion`; toasts and the today counter above it. Page height from CSS only.
- Module rules (`backend/internal/arch_test.go`): `gen3` imports nothing of ours; `emu` only `wire`; `worker` `platform`, `wire`, `gen3`; `fleet` `platform`, `wire`, `gen3`, `worker`; `turf` `platform`, `gen3`, `runs`, `pibs`. URLs only in `app/routes.go` and `frontend/src/lib/api.ts` (this plan adds none).
- Lazy first: stdlib only, no interface with one implementation; deliberate shortcuts carry a `ponytail:` comment naming the ceiling.
- Before each backend commit: `cd backend && gofmt -l . && go vet ./...` prints nothing. Postgres tests (`turf`) need Docker. ROM tests need `PPPP_TEST_ROMS=~/Downloads` and skip without it.
- Commits end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Facts used (from pret's pokeruby / pokeemerald)

Sources: `gh api repos/pret/<repo>/contents/<path> -H "Accept: application/vnd.github.raw"` on
`master`, and the `symbols` branch's `.sym` files (the same files 2a took the party addresses from).
Map data from pokeemerald `6794a61d` (2026-12-07) and pokeruby `5784633c` (2026-09-28).

| What | Ruby/Sapphire (US, all revisions) | Emerald (US) | Source |
| --- | --- | --- | --- |
| `gWeather` (EWRAM, fixed) | `0x0202F7E8`, size `0x750` | `0x02038454`, size `0x750` | `pokeruby.sym`, `pokeruby_rev1/2.sym`, `pokesapphire*.sym`; `pokeemerald.sym` |
| `gWeatherPtr` | const pointer in ROM to `gWeather` | same | `include/field_weather.h`: `extern struct Weather *const gWeatherPtr` |
| `struct Weather` | `+0x6CE` u16 `finishStep`, `+0x6D0` u8 `currWeather`, `+0x6D1` u8 `nextWeather`, `+0x6D2` `weatherGfxLoaded`, `+0x6D3` `weatherChangeComplete` | same layout | R/S `include/field_weather.h` names the bytes around it by offset (`unknown_6CA`, `unknown_6CB`, `unknown_6D6`, `/*0x6DE*/ cloudSpritesCreated`); Emerald's struct has the same field types in the same order (sprites union `0x200` + two `19×32` colour maps → `0x6C0`, …), and the computed end, `0x750`, matches the `.sym` size |
| Saved weather | `SaveBlock1 + 0x2E` (`gSaveBlock1` fixed at `0x02025734`) | `SaveBlock1 + 0x2E` (`gSaveBlock1Ptr` at `0x03005D8C`) | `include/global.h`: `/*0x2E*/ u8 weather;` |
| Weather ids | `NONE 0`, `CLOUDS 1`, `SUNNY 2`, `RAIN_LIGHT 3`, `RAIN_MED 5`, `ASH 7`, `SANDSTORM 8`, `SHADE 11`, `DROUGHT 12`, `RAIN_HEAVY 13`, `BUBBLES 14` | `NONE 0`, `SUNNY_CLOUDS 1`, `SUNNY 2`, `RAIN 3`, `RAIN_THUNDERSTORM 5`, `VOLCANIC_ASH 7`, `SANDSTORM 8`, `SHADE 11`, `DROUGHT 12`, `DOWNPOUR 13`, `UNDERWATER_BUBBLES 14`, `ABNORMAL 15` | `include/constants/weather.h` |
| Turf weather ids | rain `3`, drought `12`, the maps' own `2` | same numbers | as above |
| `SetNextWeather(w)` (R/S: `ChangeWeather`) | plays the rain-stop sound if `w` is not rain; if `nextWeather != w && currWeather == w` calls `initVars(w)`; sets `weatherChangeComplete = FALSE`, `nextWeather = w`, `finishStep = 0` | same | `src/field_weather.c` |
| The weather task | `Task_WeatherMain`: while `currWeather != nextWeather` it runs the current weather's `finish()` (multi-frame for rain: `Rain_Finish` walks `finishStep`), then `initVars()` of the next, `currWeather = nextWeather`, `weatherChangeComplete = TRUE`; else `main()` | same | `src/field_weather.c` |
| Map load | `LoadMapFromCameraTransition` / `LoadMapFromWarp` → `SetSavedWeatherFromCurrMapHeader()` (R/S `SetSav1WeatherFromCurrMapHeader`), then `DoCurrentWeather()` → `SetNextWeather(saved)` | same | `src/overworld.c`, `src/field_weather_effect.c` (R/S `field_weather_effects.c`) |
| Return to the field | `ResumeMap` → `StartWeather()` (sets `currWeather = 0` when the task is gone) + `ResumePausedWeather()` / `sub_8080750()` → `SetCurrentAndNextWeather(saved)` | same | `src/overworld.c`, `src/field_weather_effect.c` |
| Battle weather | `GetCurrentWeather()` = `gWeatherPtr->currWeather`; switch-in: rain ids → rain, sandstorm → sandstorm, `DROUGHT` → sun. `SUNNY` does nothing | same | `src/field_weather.c`, `src/battle_util.c` |
| Rain sound | `Rain_InitVars` → `SetRainStrengthFromSoundEffect(SE_RAIN)` → `PlaySE`; stopped only by `PlayRainStoppingSoundEffect` (inside `SetNextWeather` / `SetCurrentAndNextWeather`) | same | `src/field_weather.c`, `src/field_weather_effect.c` |
| Outdoor maps | `gMapGroup_TownsAndRoutes` maps 0–49 are the 16 towns and Routes 101–134, all `"weather": "WEATHER_SUNNY"`; 50+ are underwater (`BUBBLES`) | same (50–56 underwater) | `data/maps/map_groups.json`, `data/maps/*/map.json` |
| Story weather on outdoor maps | coord weather events or `setweather` in `scripts.inc`: Route111 sandstorm; Route113 ash; Route119 cycle; Route120 rain; Route123 cycle; Sootopolis (Emerald: downpour, abnormal) | same set | `data/maps/<Map>/map.json` `coord_events`, `data/maps/<Map>/scripts.inc` |
| Other own weather (map level, left alone by "outdoor maps only") | fog: Rusturf Tunnel, Lavaridge Gym, Mt. Pyre summit, Cave of Origin, Seafloor Cavern; ash: Mt. Chimney, Jagged Pass; shade: Petalburg Woods, Abandoned Ship; bubbles: underwater | same, plus Emerald's post-game abnormal weather on Routes 105/125/127/129 (downpour) and 114/115/116/118 (drought), set by `data/scripts/abnormal_weather.inc` from those routes' scripts: the worker leaves any non-sunny weather it did not write alone | `data/maps/*/map.json`, `data/scripts/abnormal_weather.inc` |
| Test-only: in the overworld | `gMain.callback2` (`gMain + 4`) == `CB2_Overworld`; `gMain` `0x03001770`; `CB2_Overworld` Ruby `0x080543A4` / rev1–2 `0x080543C4`, Sapphire `0x080543A8` / rev1–2 `0x080543C8` | `gMain` `0x030022C0`; `CB2_Overworld` `0x08085E5C` | `include/main.h`, the `.sym` files |
| Test-only: free EWRAM | nothing above `0x0203A3D5` | nothing above `0x0203CF64` | the `.sym` files: `0x0203FF00` is safe scratch |
| Title and CONTINUE | `A` or `START` leaves the title screen | same | `src/title_screen.c` |

What turf weather writes, in one `Poke` applied between two frames (so the game never sees half of
it): saved weather = w, `finishStep` = 0, `nextWeather` = w, and only while `currWeather ==
nextWeather` (the game is not mid-change). That is `SetNextWeather` without three things:

- `weatherChangeComplete = FALSE` is skipped: if a write were lost, a script's `waitweather` would
  wait forever; leaving it TRUE only means `waitweather` does not wait for a change it never asked for.
- `initVars(w)` when `currWeather == w` cannot happen: we write only when `currWeather == nextWeather != w`.
- The rain-stop sound cannot be played from memory. Map changes play it themselves (the game's own
  `SetNextWeather` on every map load); a tick that flips the zone the Pib stands in away from rain
  may leave the rain loop playing until the next map change (`ponytail:` in `worker/weather.go`).

Story-weather list, generated by the appendix script: `route-111` (SANDSTORM), `route-113` (ASH,
VOLCANIC_ASH), `route-119` (ROUTE119_CYCLE), `route-120` (RAIN, RAIN_LIGHT), `route-123`
(ROUTE123_CYCLE), `sootopolis` (ABNORMAL, DOWNPOUR). The spec named 119, 120, 123 and Sootopolis
and "every map whose weather is ash, sandstorm, fog, or the game's own rain": Routes 111 and 113 are
the outdoor maps with sandstorm and ash; the cave, gym and summit maps with fog or ash are not
outdoor maps, so they keep their weather without being on the list.

## Decisions made in this plan

- **Looks are the last tick's**, computed from `zone_days` only (not the day's points), cached by `turf.Refresh` (brain start and after every tick). The turf map's `weather` mark comes from the same cache, so map and game agree all day; the map's `contested` flag stays live as in 2a.
- **Looks reach workers on link start and after every tick** (`wire.Looks`, pib 0), not inside each `Watch`: one copy per worker instead of one per console, same effect.
- **A new play socket gets the look at once** if the zone is already known (spec: on the first progress after connecting, which can be 30 s away).
- **The worker writes when the map's saved weather is not the wanted one**, checked on every 1 s read (free: it is in the snapshot), so a write lost in a warp's map load is redone a second later. It leaves alone any non-sunny weather it did not write on that map (scripts, Emerald's abnormal weather).
- **A failed write is retried, not logged**: `poke` is fire-and-forget like `Keys`; the next read sees the saved weather still wrong and writes again.
- **Between two routes of the same look** the game puts sunny back on entry and turf weather returns about a second later (the spec's "re-applied each time").
- **The ROM test needs a save**: `<rom name>.sav` next to the ROM in `PPPP_TEST_ROMS`, saved on a town or route without story weather. Without one it skips.
- **No battle ROM test**: the source shows battles read the drawing state, which turf weather writes; there is nothing clean to assert (see "Read this first").

## Files

| File | Change |
| --- | --- |
| `backend/internal/gen3/weather.go` | Create: weather ids, `Write`, `TurfWeather`, `StoryWeather`, `SetWeather`, addresses |
| `backend/internal/gen3/weather_test.go` | Create |
| `backend/internal/gen3/gen3.go` | `Snapshot.Weather` (saved weather) |
| `backend/internal/wire/wire.go` | `Poke`, `Looks` kinds; `Toast` comment |
| `backend/internal/emu/core.go`, `console.go` | `Core.Poke`; the console applies `Poke` |
| `backend/internal/emu/core_test.go`, `console_test.go` | Poke checks (ROM-gated) |
| `backend/internal/emu/weather_test.go` | Create: the ROM test (needs a `.sav`) |
| `backend/internal/worker/weather.go`, `weather_test.go` | Create: `turfWeather`, `console.poke` |
| `backend/internal/worker/worker.go`, `link.go`, `link_test.go` | looks, `watchGame` calls `turfWeather`, `wire.Looks` |
| `backend/internal/turf/strength.go`, `views.go`, `rules.go`, `turf.go`, `turf_test.go` | looks cache, `OnLooks`, `ZoneView.Weather` |
| `backend/internal/fleet/brain.go`, `http.go`, `http_test.go` | `SetLooks`, look messages, Looks to links |
| `backend/internal/app/brain.go` | wiring |
| `frontend/src/lib/tint.ts`, `tint.test.ts` | Create: `tintOf` |
| `frontend/src/routes/play/+page.svelte` | tint layer |
| `frontend/src/lib/api.ts`, `turf.ts`, `turf.test.ts`, `src/routes/turf/+page.svelte` | `Zone.weather`, `weatherMark`, map mark |
| `docs/architecture.md`, `CLAUDE.md`, the spec | docs |

## Order and parallel groups

| Wave | Tasks (parallel within a wave: disjoint files) | Needs |
| --- | --- | --- |
| 1 | Task 1 (gen3), Task 2 (wire + emu), Task 8 (tint), Task 9 (map mark) | nothing |
| 2 | Task 3 (ROM test), Task 4 (worker), Task 5 (turf), Task 6 (fleet) | 3, 4: Tasks 1 and 2. 5: Task 1. 6: Task 2 |
| 3 | Task 7 (app wiring), then Task 10 (docs, PR) | 7: Tasks 5 and 6 |

Task 3 is the gate: if the game does not take the write (it fails, not skips), stop and report before wave 3.

---

### Task 1: gen3 turf weather facts

**Files:**
- Create: `backend/internal/gen3/weather.go`
- Create: `backend/internal/gen3/weather_test.go`
- Modify: `backend/internal/gen3/gen3.go` (`Snapshot`, `Read`)

**Interfaces:**
- Consumes: `gen3.Game`, `ZoneOf`, `Zones`, `Read`'s constants `rsSave1`, `eSave1`, `save1Len`, `inEWRAM` (all existing).
- Produces:
  - `const WeatherSunny, WeatherRain, WeatherDrought uint8 = 2, 3, 12`
  - `type Write struct { Addr uint32; Data []byte }`
  - `func TurfWeather(g Game, group, num int8, looks map[string]string) (w uint8, ok bool)`: `looks` is zone id → `"magma"`/`"aqua"`; ok false where turf weather never writes.
  - `func StoryWeather(zone string) bool`
  - `func SetWeather(g Game, read func(addr, n uint32) []byte, w uint8) ([]Write, bool)`
  - `Snapshot.Weather uint8` (SaveBlock1's weather).

- [ ] **Step 1: Write the failing test**

`backend/internal/gen3/weather_test.go`:

```go
package gen3

import "testing"

func TestTurfWeather(t *testing.T) {
	looks := map[string]string{"route-104": "magma", "route-103": "aqua", "route-119": "aqua", "littleroot": "magma"}
	for _, c := range []struct {
		g          Game
		group, num int8
		want       uint8
		ok         bool
	}{
		{Emerald, 0, 19, WeatherDrought, true}, // Route104
		{Ruby, 0, 18, WeatherRain, true},       // Route103
		{Emerald, 0, 16, WeatherSunny, true},   // Route101: nobody's, the map's own
		{Sapphire, 0, 34, 0, false},            // Route119: story weather
		{Emerald, 1, 0, 0, false},              // a Littleroot house: indoor
		{Emerald, 0, 55, 0, false},             // Underwater_Route105
		{Emerald, 24, 11, 0, false},            // PetalburgWoods: Route 104's, not outdoor
		{Emerald, 25, 0, 0, false},             // a secret base: no zone
		{Emerald, -1, 0, 0, false},
	} {
		w, ok := TurfWeather(c.g, c.group, c.num, looks)
		if w != c.want || ok != c.ok {
			t.Errorf("%s %d.%d = %d %v, want %d %v", c.g, c.group, c.num, w, ok, c.want, c.ok)
		}
	}
}

func TestStoryWeather(t *testing.T) {
	ids := map[string]bool{}
	for _, z := range Zones {
		ids[z.ID] = true
	}
	for id := range storyWeather {
		if !ids[id] {
			t.Errorf("story weather names unknown zone %q", id)
		}
	}
	if !StoryWeather("sootopolis") || !StoryWeather("route-113") || StoryWeather("route-104") || len(storyWeather) != 6 {
		t.Fatal("story weather list")
	}
}

func TestSetWeather(t *testing.T) {
	for _, g := range []Game{Ruby, Emerald} {
		m, b1, _ := game(g)
		at := uint32(rsWeather)
		if g == Emerald {
			at = eWeather
		}
		drawing := []byte{7, 0, WeatherSunny, WeatherSunny} // finishStep left over, curr, next
		m[at+weatherSteps] = drawing
		b1[savedWeather] = WeatherSunny

		ws, ok := SetWeather(g, m.read, WeatherRain)
		if !ok {
			t.Fatalf("%s: not ok", g)
		}
		for _, w := range ws {
			copy(m.read(w.Addr, uint32(len(w.Data))), w.Data) // mapped memory: writes through
		}
		if want := []byte{0, 0, WeatherSunny, WeatherRain}; string(drawing) != string(want) {
			t.Fatalf("%s: drawing state %v, want %v", g, drawing, want)
		}
		if s, _ := Read(g, m.read); s.Weather != WeatherRain {
			t.Fatalf("%s: saved weather %d", g, s.Weather)
		}

		drawing[2], drawing[3] = WeatherSunny, WeatherRain // the game is changing weather itself
		if _, ok := SetWeather(g, m.read, WeatherDrought); ok {
			t.Fatalf("%s: wrote while the game changes weather", g)
		}
	}
	if _, ok := SetWeather(Emerald, memory{}.read, WeatherRain); ok {
		t.Fatal("wrote with no SaveBlock1 pointer")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/gen3 -run 'Weather'`
Expected: FAIL to build: `undefined: TurfWeather`, `undefined: WeatherDrought`, `undefined: rsWeather`.

- [ ] **Step 3: Write the implementation**

`backend/internal/gen3/weather.go`:

```go
package gen3

import "encoding/binary"

// Weather ids, the same numbers in all three games (include/constants/weather.h).
const (
	WeatherSunny   uint8 = 2  // WEATHER_SUNNY: every town and route's own (data/maps/*/map.json)
	WeatherRain    uint8 = 3  // WEATHER_RAIN (Emerald), WEATHER_RAIN_LIGHT (R/S)
	WeatherDrought uint8 = 12 // WEATHER_DROUGHT: the harsh sun of Groudon's drought
)

const (
	rsWeather    = 0x0202F7E8 // gWeather: pokeruby*.sym and pokesapphire*.sym, every revision
	eWeather     = 0x02038454 // gWeather: pokeemerald.sym
	weatherSteps = 0x6CE      // struct Weather: u16 finishStep, u8 currWeather, u8 nextWeather
	savedWeather = 0x2E       // SaveBlock1.weather: the map's own, set at every map load
	outdoorMaps  = 50         // map group 0: towns and routes are maps 0–49 in all three games; 50+ underwater
)

// Write is bytes to put into the GBA's memory at Addr.
type Write struct {
	Addr uint32
	Data []byte
}

// TurfWeather is the weather a zone's look draws on map (group, num): Magma's drought, Aqua's rain,
// else the map's own (sunny). looks is zone id → "magma" or "aqua". ok is false where the game's own
// weather always stays: indoors, caves, underwater, maps of no zone, and story-weather zones.
func TurfWeather(g Game, group, num int8, looks map[string]string) (uint8, bool) {
	if group != 0 || num < 0 || num >= outdoorMaps {
		return 0, false
	}
	zone, ok := ZoneOf(g, group, num)
	if !ok || StoryWeather(zone) {
		return 0, false
	}
	switch looks[zone] {
	case "magma":
		return WeatherDrought, true
	case "aqua":
		return WeatherRain, true
	}
	return WeatherSunny, true
}

// StoryWeather is whether a zone's own town or route map changes its weather for the story (ash,
// sandstorm, rain, cycles): turf weather leaves those alone.
func StoryWeather(zone string) bool { return storyWeather[zone] }

// Generated from pret's data/maps (pokeruby, pokeemerald): see the turf weather plan's appendix.
var storyWeather = map[string]bool{"route-111": true, "route-113": true, "route-119": true, "route-120": true, "route-123": true, "sootopolis": true}

// SetWeather is the writes that make the game change its weather to w the way its own SetNextWeather
// does (nextWeather = w, finishStep = 0; the weather task does the rest), plus the saved weather,
// which the game redraws from after every battle and menu. Apply them together, between two frames.
// ok is false while the game is changing weather itself (currWeather != nextWeather: SetNextWeather
// would restart a weather half torn down, a write cannot) or when memory holds no game.
func SetWeather(g Game, read func(addr, n uint32) []byte, w uint8) ([]Write, bool) {
	save1, at := uint32(rsSave1), uint32(rsWeather)
	if g == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return nil, false
		}
		save1, at = binary.LittleEndian.Uint32(p), eWeather
		if !inEWRAM(save1, save1Len) {
			return nil, false
		}
	}
	d := read(at+weatherSteps, 4)
	if len(d) != 4 || d[2] != d[3] {
		return nil, false
	}
	return []Write{
		{save1 + savedWeather, []byte{w}},
		{at + weatherSteps, []byte{0, 0}},    // finishStep
		{at + weatherSteps + 3, []byte{w}}, // nextWeather
	}, true
}
```

In `gen3.go`, add to `Snapshot` after `Trainers`:

```go
	Weather  uint8  // SaveBlock1's weather: the map's own, or turf weather once written
```

and in `Read`, right after `s.MapGroup, s.MapNum = int8(b1[4]), int8(b1[5])`:

```go
	s.Weather = b1[savedWeather]
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/gen3`
Expected: `ok`.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -w internal/gen3 && gofmt -l . && go vet ./internal/gen3
git add internal/gen3/weather.go internal/gen3/weather_test.go internal/gen3/gen3.go
git commit -m "gen3: turf weather: ids, addresses, story-weather zones, the writes

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 2: `wire.Poke` and the console's memory write

**Files:**
- Modify: `backend/internal/wire/wire.go`
- Modify: `backend/internal/emu/core.go` (C preamble, `Poke`)
- Modify: `backend/internal/emu/console.go` (the command switch)
- Test: `backend/internal/emu/core_test.go`, `backend/internal/emu/console_test.go` (both ROM-gated)

**Interfaces:**
- Produces:
  - `wire.Poke Kind = 'M'`: worker → console, payload one or more `[addr u32 LE][len u32 LE][len bytes]`, applied in order between two frames, no answer.
  - `wire.Looks Kind = 'L'`: brain → worker, pib 0, JSON `{"<zone id>":"magma"|"aqua",...}` (used by Tasks 4 and 6).
  - `func (k *emu.Core) Poke(addr uint32, b []byte)`.

- [ ] **Step 1: Write the failing tests**

In `core_test.go` `TestBootEveryROM`, after the `peek ROM title` check:

```go
			k.Poke(0x0203FF00, []byte{1, 2, 3}) // EWRAM no game uses (pret .sym files)
			if got := k.Peek(0x0203FF00, 3); string(got) != "\x01\x02\x03" {
				t.Fatalf("poke then peek = %v", got)
			}
```

In `console_test.go`, replace the Peek block (from `_ = wire.Write(brain, wire.Peek, ...)` to its closing `}` of the loop) with:

```go
	// Two writes in one Poke, then a Peek over both.
	poke := []byte{0x00, 0xFF, 0x03, 0x02, 2, 0, 0, 0, 7, 8, 0x10, 0xFF, 0x03, 0x02, 1, 0, 0, 0, 9}
	_ = wire.Write(brain, wire.Poke, poke)
	_ = wire.Write(brain, wire.Peek, []byte{0x00, 0xFF, 0x03, 0x02, 17, 0, 0, 0})
	_ = wire.Write(brain, wire.Peek, []byte{0xA0, 0, 0, 0x08, 12, 0, 0, 0})
	for peeks := 0; peeks < 2; {
		k, p, err := wire.Read(brain)
		if err != nil {
			t.Fatal(err)
		}
		if k != wire.Peeked {
			continue
		}
		peeks++
		if peeks == 1 && (len(p) != 17 || p[0] != 7 || p[1] != 8 || p[16] != 9) {
			t.Fatalf("poked then peeked %v", p)
		}
		if peeks == 2 && string(p) != string(rom[0xA0:0xAC]) {
			t.Fatalf("peeked %q", p)
		}
	}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./internal/emu`
Expected: FAIL to build: `k.Poke undefined`, `undefined: wire.Poke`.

- [ ] **Step 3: Write the implementation**

`wire/wire.go`, in the first block after `Peeked`:

```go
	Poke      Kind = 'M' // worker → console: write memory: [address u32 LE][length u32 LE][bytes], repeated; applied between two frames, no answer
```

In the link-only block, after `Press`:

```go
	Looks      Kind = 'L' // brain → worker: {"<zone>":"magma"|"aqua"} JSON, pib 0: held, not contested at the last tick
```

and change the `Toast` comment to:

```go
	Toast      Kind = 't' // brain → play socket: {"toast":...} or {"zone","name","look"} JSON for the player; never on a link
```

`emu/core.go`, in the C preamble after `pppp_peek`:

```c
static void pppp_poke(struct mCore* c, uint32_t addr, uint32_t n, const uint8_t* in) {
	for (uint32_t i = 0; i < n; i++) c->busWrite8(c, addr + i, in[i]);
}
```

and after `Peek`:

```go
// Poke writes b into the GBA's memory map at addr, as the CPU would. Meant for RAM.
func (k *Core) Poke(addr uint32, b []byte) {
	if len(b) > 0 {
		C.pppp_poke(k.c, C.uint32_t(addr), C.uint32_t(len(b)), (*C.uint8_t)(unsafe.Pointer(&b[0])))
	}
}
```

`emu/console.go`, in the command switch after the `wire.Peek` case:

```go
			case wire.Poke:
				for p := m.Payload; len(p) >= 8; {
					addr, n := binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:])
					if uint32(len(p)-8) < n {
						break // a broken message: the writes before it stand
					}
					core.Poke(addr, p[8:8+n])
					p = p[8+n:]
				}
```

(Commands are handled between frames and one message is one case, so the writes of one `Poke` land together.)

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go build ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./internal/emu ./internal/wire`
Expected: `ok` for both.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/emu ./internal/wire
git add internal/wire/wire.go internal/emu/core.go internal/emu/console.go internal/emu/core_test.go internal/emu/console_test.go
git commit -m "emu: Poke writes memory between frames; wire: Poke and Looks kinds

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 3: ROM test: the game takes turf weather

**Files:**
- Create: `backend/internal/emu/weather_test.go`

**Interfaces:**
- Consumes: `emu.New`, `Core.Peek`, `Core.Poke`, `Core.RunFrame`, `Core.SetKeys`, `KeyA` (Task 2); `gen3.Read`, `gen3.ZoneOf`, `gen3.TurfWeather`, `gen3.SetWeather`, `gen3.Weather*` (Task 1). A test file may import `gen3`: `arch_test.go` checks only non-test imports.

Setup for whoever runs it: in `~/Downloads` (`PPPP_TEST_ROMS`), next to `Pokemon - Emerald Version (USA, Europe).gba`, put `Pokemon - Emerald Version (USA, Europe).sav`: an Emerald save made standing on a town or route that is not Route 111, 113, 119, 120, 123 or Sootopolis (play a new game to Littleroot or Oldale and save there; mGBA writes the `.sav`). The same for Ruby and Sapphire if wanted. ROMs without a `.sav` are skipped.

- [ ] **Step 1: Write the test**

`backend/internal/emu/weather_test.go`:

```go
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

// Test-only facts (pret's .sym files): CB2_Overworld per game code and revision, gMain (callback2
// at +4) and gWeather (currWeather at +0x6D0, nextWeather after it). gen3 has its own copy of
// gWeather; this one checks it from the outside.
var (
	overworldCB2 = map[string]uint32{
		"AXVE0": 0x080543A4, "AXVE1": 0x080543C4, "AXVE2": 0x080543C4, // Ruby
		"AXPE0": 0x080543A8, "AXPE1": 0x080543C8, "AXPE2": 0x080543C8, // Sapphire
		"BPEE0": 0x08085E5C, // Emerald
	}
	gameOf    = map[string]gen3.Game{"AXVE": gen3.Ruby, "AXPE": gen3.Sapphire, "BPEE": gen3.Emerald}
	mainAt    = map[gen3.Game]uint32{gen3.Ruby: 0x03001770, gen3.Sapphire: 0x03001770, gen3.Emerald: 0x030022C0}
	weatherAt = map[gen3.Game]uint32{gen3.Ruby: 0x0202F7E8, gen3.Sapphire: 0x0202F7E8, gen3.Emerald: 0x02038454}
)

// TestTurfWeather writes turf weather into a game saved on a town or route and checks that the
// game's own weather task takes it: drawing state and saved weather become rain, then drought, then
// sunny again. Needs "<rom>.sav" next to a ROM in $PPPP_TEST_ROMS; ROMs without one are skipped.
func TestTurfWeather(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join(os.Getenv("PPPP_TEST_ROMS"), "*.gba"))
	ran := 0
	for _, path := range paths {
		sav, err := os.ReadFile(strings.TrimSuffix(path, ".gba") + ".sav")
		if err != nil {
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
			save := filepath.Join(t.TempDir(), "game.sav") // a copy: the original is never written
			if err := os.WriteFile(save, sav, 0o644); err != nil {
				t.Fatal(err)
			}
			k, err := New(rom, save)
			if err != nil {
				t.Fatal(err)
			}
			defer k.Close()
			frames := func(n int) {
				for range n {
					k.RunFrame()
				}
			}
			// A through the intro, the title screen and CONTINUE, until the overworld runs.
			for f := 0; binary.LittleEndian.Uint32(k.Peek(mainAt[g]+4, 4))&^1 != cb2; f++ {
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
			frames(300) // the map fades in and its weather starts

			read := func(addr, n uint32) []byte { return k.Peek(addr, n) }
			s, ok := gen3.Read(g, read)
			zone, _ := gen3.ZoneOf(g, s.MapGroup, s.MapNum)
			if _, outdoor := gen3.TurfWeather(g, s.MapGroup, s.MapNum, nil); !ok || !outdoor || s.Weather != gen3.WeatherSunny {
				t.Skipf("saved on map %d.%d (%q), weather %d: needs a town or route without story weather", s.MapGroup, s.MapNum, zone, s.Weather)
			}
			for _, look := range []string{"aqua", "magma", ""} {
				w, _ := gen3.TurfWeather(g, s.MapGroup, s.MapNum, map[string]string{zone: look})
				writes, ok := gen3.SetWeather(g, read, w)
				if !ok {
					t.Fatalf("%q: the game is changing weather on its own", look)
				}
				for _, x := range writes {
					k.Poke(x.Addr, x.Data)
				}
				frames(600) // rain's drops take a while to leave
				d := k.Peek(weatherAt[g]+0x6D0, 2)
				now, _ := gen3.Read(g, read)
				if d[0] != w || d[1] != w || now.Weather != w {
					t.Fatalf("%q: currWeather %d, nextWeather %d, saved %d; want %d", look, d[0], d[1], now.Weather, w)
				}
			}
		})
	}
	if ran == 0 {
		t.Skip("no ROM in PPPP_TEST_ROMS has a .sav next to it")
	}
}
```

- [ ] **Step 2: Run it**

Run: `cd backend && PPPP_TEST_ROMS=~/Downloads go test -count=1 -run TestTurfWeather -v ./internal/emu`
Expected: `PASS` with one subtest per ROM that has a `.sav` (or `SKIP` naming why). A `FAIL` means the game did not take the write: stop here and report the output (the addresses or the fallback are wrong) before Tasks 4 to 7 build on it.

- [ ] **Step 3: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/emu
git add internal/emu/weather_test.go
git commit -m "emu: ROM test: the games take turf weather

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 4: the worker writes turf weather

**Files:**
- Create: `backend/internal/worker/weather.go`
- Create: `backend/internal/worker/weather_test.go`
- Modify: `backend/internal/worker/worker.go` (`Fleet.looks`, `SetLooks`, `looksNow`, `watchGame`)
- Modify: `backend/internal/worker/link.go` (`wire.Looks` case)
- Test: `backend/internal/worker/link_test.go` (ROM-gated)

**Interfaces:**
- Consumes: `gen3.TurfWeather`, `gen3.SetWeather`, `gen3.Write`, `gen3.WeatherSunny`, `Snapshot.Weather` (Task 1); `wire.Poke`, `wire.Looks` (Task 2).
- Produces: `func (f *worker.Fleet) SetLooks(looks map[string]string)`; the worker answers `wire.Looks` from the brain.

- [ ] **Step 1: Write the failing test**

`backend/internal/worker/weather_test.go`:

```go
package worker

import (
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

func TestTurfWeather(t *testing.T) {
	var poked [][]gen3.Write
	poke := func(w []gen3.Write) { poked = append(poked, w) }
	settled := func(addr, n uint32) []byte { return make([]byte, n) } // currWeather == nextWeather
	changing := func(addr, n uint32) []byte {
		b := make([]byte, n)
		if n == 4 {
			b[2] = gen3.WeatherSunny // currWeather != nextWeather
		}
		return b
	}
	route104 := gen3.Snapshot{MapGroup: 0, MapNum: 19, Weather: gen3.WeatherSunny} // Ruby's Route104
	magma := map[string]string{"route-104": "magma"}

	// Held, the map's own sunny: written, and ours.
	if !turfWeather(gen3.Ruby, route104, magma, false, settled, poke) || len(poked) != 1 {
		t.Fatalf("not written: %v", poked)
	}
	if last := poked[0][len(poked[0])-1]; last.Addr != 0x0202FEB9 || last.Data[0] != gen3.WeatherDrought {
		t.Fatalf("nextWeather write %+v", last)
	}
	// Written already: nothing more.
	dry := route104
	dry.Weather = gen3.WeatherDrought
	if !turfWeather(gen3.Ruby, dry, magma, true, settled, poke) || len(poked) != 1 {
		t.Fatal("written twice")
	}
	// The game is changing weather itself: wait for the next read.
	if turfWeather(gen3.Ruby, route104, magma, false, changing, poke) || len(poked) != 1 {
		t.Fatal("written mid-change")
	}
	// A weather the game set itself (not sunny, not ours) wins.
	downpour := route104
	downpour.Weather = 13
	if turfWeather(gen3.Ruby, downpour, magma, false, settled, poke) || len(poked) != 1 {
		t.Fatal("wrote over the game's own weather")
	}
	// Ours, then the tick makes the zone nobody's: the map's own sunny comes back.
	if !turfWeather(gen3.Ruby, dry, map[string]string{}, true, settled, poke) || len(poked) != 2 ||
		poked[1][len(poked[1])-1].Data[0] != gen3.WeatherSunny {
		t.Fatalf("not restored: %v", poked)
	}
	// Ours on this map, but a warp's map load put sunny back: written again.
	if !turfWeather(gen3.Ruby, route104, magma, true, settled, poke) || len(poked) != 3 {
		t.Fatal("lost write not redone")
	}
	// A story-weather zone and an indoor map: never.
	turfWeather(gen3.Ruby, gen3.Snapshot{MapGroup: 0, MapNum: 34, Weather: gen3.WeatherSunny}, map[string]string{"route-119": "aqua"}, false, settled, poke)
	turfWeather(gen3.Ruby, gen3.Snapshot{MapGroup: 1, MapNum: 0}, map[string]string{"littleroot": "aqua"}, false, settled, poke)
	if len(poked) != 3 {
		t.Fatal("wrote on a story or indoor map")
	}
}
```

In `link_test.go` `TestLink`, right after `eventually(t, "start held", ...)`:

```go
	send(wire.Looks, []byte(`{"route-104":"magma"}`))
	// Not eventually(): it holds con.mu, and looksNow takes f.mu (Watch and park lock the other way round).
	for deadline := time.Now().Add(5 * time.Second); f.looksNow()["route-104"] != "magma"; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("looks not taken")
		}
	}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 ./internal/worker -run TestTurfWeather`
Expected: FAIL to build: `undefined: turfWeather`.

- [ ] **Step 3: Write the implementation**

`backend/internal/worker/weather.go`:

```go
package worker

import (
	"encoding/binary"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
	"github.com/tomassirio/PPPPv3/backend/internal/wire"
)

// turfWeather keeps turf weather (gen3.TurfWeather) on the town or route the player stands on and
// says whether the weather there is ours now. It writes whenever the map's saved weather is not the
// wanted one: after a map change, after a tick, and after a warp whose map load put the map's own
// back over our write. A weather the game set itself on this map (not sunny, not ours: a script,
// Emerald's abnormal weather) is left alone.
//
// ponytail: battles start from the drawing state we write (GetCurrentWeather), so a held zone's
// battles open in rain or harsh sun. Put currWeather back to the map's own while gMain.inBattle if
// that must stop.
// ponytail: a write cannot play SetNextWeather's rain-stop sound: a tick that flips the zone the
// Pib stands in away from rain may leave the rain loop playing until the next map change.
func turfWeather(g gen3.Game, s gen3.Snapshot, looks map[string]string, ours bool,
	peek func(addr, n uint32) []byte, poke func([]gen3.Write)) bool {
	w, ok := gen3.TurfWeather(g, s.MapGroup, s.MapNum, looks)
	if !ok || s.Weather == w || !ours && s.Weather != gen3.WeatherSunny {
		return ours
	}
	writes, ok := gen3.SetWeather(g, peek, w)
	if !ok {
		return ours // the game is changing weather itself: the next read tries again
	}
	poke(writes)
	return true
}

// poke writes memory in the console, all in one message, so between two frames. Like Keys it is
// not answered: a lost one shows at the next read and is written again.
func (c *console) poke(ws []gen3.Write) {
	var p []byte
	for _, w := range ws {
		p = binary.LittleEndian.AppendUint32(p, w.Addr)
		p = binary.LittleEndian.AppendUint32(p, uint32(len(w.Data)))
		p = append(p, w.Data...)
	}
	c.send(wire.Poke, p)
}
```

`worker/worker.go`, `Fleet` struct, after `consoles map[int64]*console // by Pib`:

```go
	looks         map[string]string // zone → "magma"/"aqua", from the brain (SetLooks)
```

New methods after `New`:

```go
// SetLooks takes the zones' looks from the brain (zone id → "magma" or "aqua": held, not contested
// at the last tick). Every console draws turf weather from them at its next read.
func (f *Fleet) SetLooks(looks map[string]string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.looks = looks
}

func (f *Fleet) looksNow() map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.looks // replaced whole, never changed: safe to read after the lock
}
```

`watchGame`: add `var ours bool // the weather on the current map is turf weather we wrote` next to `var have bool`, and replace the lines from `var ev []gen3.Event` to `last, have = s, true` with:

```go
		var ev []gen3.Event
		if have {
			ev = gen3.Diff(last, s)
		}
		if !have || s.MapGroup != last.MapGroup || s.MapNum != last.MapNum {
			ours = false // a new map (or a restarted console): its weather is the game's
		}
		ours = turfWeather(c.cart.Game, s, c.f.looksNow(), ours, c.peek, c.poke)
		last, have = s, true
```

and update `watchGame`'s doc comment to: `// watchGame reads the game every readEvery, keeps turf weather on it and reports progress (see Fleet.OnProgress).`

`worker/link.go` `serve`, in the message switch after the `wire.Press` case:

```go
		case wire.Looks:
			var looks map[string]string
			if err := json.Unmarshal(p, &looks); err != nil {
				mu.Unlock()
				return fmt.Errorf("looks: %w", err)
			}
			f.SetLooks(looks)
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go build ./... && go test -count=1 -run TestTurfWeather ./internal/worker && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./internal/worker`
Expected: `ok` for both.

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/worker
git add internal/worker
git commit -m "worker: write turf weather on held towns and routes

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 5: turf: looks at each tick, weather on the map

**Files:**
- Modify: `backend/internal/turf/turf.go` (`Service` fields)
- Modify: `backend/internal/turf/strength.go` (`Refresh`)
- Modify: `backend/internal/turf/views.go` (`ZoneView.Weather`, `zonesNow`, `Map`, `Zone`)
- Modify: `backend/internal/turf/rules.go` (`weather`)
- Test: `backend/internal/turf/turf_test.go` (`TestLooks`, `TestHandlers`) — needs Docker

**Interfaces:**
- Consumes: `gen3.StoryWeather` (Task 1).
- Produces: `turf.Service.OnLooks func(looks map[string]string)`: called by `Refresh` (brain start, after every tick) with zone id → `"magma"`/`"aqua"` for every zone held and not contested at the last tick (a fresh map each call; must not block for long). `ZoneView.Weather string` JSON `"weather"` (omitted when empty): `"sun"` or `"rain"`.

- [ ] **Step 1: Write the failing test**

Append to `turf_test.go` (add `"maps"` to its imports):

```go
func TestLooks(t *testing.T) {
	ctx := context.Background()
	s, db := setup(t)
	pm, rm := player(t, db, "cami", runs.Magma)
	pa, ra := player(t, db, "tuvi", runs.Aqua)
	var got map[string]string
	s.OnLooks = func(l map[string]string) { got = l }
	tue := ams(2026, 12, 1, 20, 0)
	for _, p := range []struct {
		zone        string
		magma, aqua float64
	}{
		{"route-101", 40, 0},  // Magma's
		{"route-102", 0, 30},  // Aqua's
		{"route-103", 10, 10}, // a tie: nobody's
		{"route-104", 11, 10}, // Magma's, but contested
		{"route-119", 40, 0},  // Magma's, story weather: a tint, no weather
	} {
		if p.magma > 0 {
			add(t, db, pm, rm, runs.Magma, p.zone, p.magma, tue.Add(-time.Hour))
		}
		if p.aqua > 0 {
			add(t, db, pa, ra, runs.Aqua, p.zone, p.aqua, tue.Add(-time.Hour))
		}
	}
	s.Now = func() time.Time { return tue.Add(time.Minute) }
	if err := s.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"route-101": "magma", "route-102": "aqua", "route-119": "magma"}; !maps.Equal(got, want) {
		t.Fatalf("looks %v, want %v", got, want)
	}

	// Points since the tick move nothing: looks change only at ticks.
	add(t, db, pa, ra, runs.Aqua, "route-101", 100, tue.Add(2*time.Minute))
	m, err := s.Map(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"route-101": "sun", "route-102": "rain", "route-103": "", "route-104": "", "route-119": ""}
	for _, z := range m.Zones {
		if w, ok := want[z.ID]; ok && z.Weather != w {
			t.Errorf("%s weather %q, want %q", z.ID, z.Weather, w)
		}
	}
}
```

In `TestHandlers`, the map case's first expected string becomes:

```go
			`{"id":"route-101","name":"Route 101","sea":false,"magma":12,"aqua":0,"share":1,"holder":"magma","contested":false,"weather":"sun"}`,
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 -run 'TestLooks|TestHandlers' ./internal/turf`
Expected: FAIL to build: `s.OnLooks undefined`, `z.Weather undefined`.

- [ ] **Step 3: Write the implementation**

`turf.go`, `Service` struct: after the `ZoneOf` field add

```go
	// OnLooks, if set, gets every zone's look after Refresh: zone id → "magma" or "aqua" for each
	// zone held and not contested at the last tick. It must not block for long.
	OnLooks func(looks map[string]string)
```

and after `handicap map[runs.Side]float64` add

```go
	looks    map[string]string // OnLooks' last map
```

`rules.go`, after `other`:

```go
// weather is the turf map's mark for a zone's look: Magma's drought sun, Aqua's rain; none where
// the game's own story weather stays.
func weather(zone, look string) string {
	switch {
	case gen3.StoryWeather(zone):
		return ""
	case look == string(runs.Magma):
		return "sun"
	case look == string(runs.Aqua):
		return "rain"
	}
	return ""
}
```

`views.go`:

`ZoneView`, after `Contested`:

```go
	Weather   string  `json:"weather,omitempty"` // "sun" or "rain": turf weather in the games (the last tick's look)
```

`zonesNow` gets a `live` parameter; after the first `pgx.ForEachRow` (the `zone_days` read) and its error check, add:

```go
	if !live {
		return z, nil
	}
```

and change its doc comment to: `// zonesNow is every zone as the last tick left it, plus (live) what was earned since (not decayed yet). Holders change only at ticks.` Its signature: `func (s *Service) zonesNow(ctx context.Context, live bool) (map[string]*tally, error)`. Callers `Map` and `Zone` pass `true`.

In `Map`, replace the zone loop with:

```go
	looks := s.looksNow()
	for _, zone := range gen3.Zones {
		t := z[zone.ID]
		v := view(zone, t)
		v.Weather = weather(zone.ID, looks[zone.ID])
		out.Zones = append(out.Zones, v)
		if t.holder != "" {
			out.Held[t.holder]++
		}
	}
```

`strength.go`: replace `Refresh` and add `looksNow`:

```go
// Refresh recomputes the handicap from the sides' strength now and each zone's look from the last
// tick, and passes the looks to OnLooks. The tick calls it, and the brain on start.
// ponytail: the handicap is held in memory, so a restart recomputes it from now rather than the last tick.
func (s *Service) Refresh(ctx context.Context) error {
	st, err := s.Strength(ctx)
	if err != nil {
		return err
	}
	z, err := s.zonesNow(ctx, false)
	if err != nil {
		return fmt.Errorf("looks: %w", err)
	}
	looks := map[string]string{}
	for _, zone := range gen3.Zones {
		if v := view(zone, z[zone.ID]); v.Holder != nil && !v.Contested {
			looks[zone.ID] = *v.Holder
		}
	}
	s.mu.Lock()
	s.handicap = map[runs.Side]float64{
		runs.Magma: handicap(st[runs.Magma], st[runs.Aqua]),
		runs.Aqua:  handicap(st[runs.Aqua], st[runs.Magma]),
	}
	s.looks = looks
	s.mu.Unlock()
	if s.OnLooks != nil {
		s.OnLooks(maps.Clone(looks))
	}
	return nil
}

func (s *Service) looksNow() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.looks // replaced whole, never changed: safe to read after the lock
}
```

(add `"github.com/tomassirio/PPPPv3/backend/internal/gen3"` to `strength.go`'s imports; `maps` and `fmt` are there already.)

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/turf ./internal`
Expected: `ok` for both (Docker running).

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/turf
git add internal/turf
git commit -m "turf: zone looks at each tick, weather marks on the map

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 6: fleet: looks to workers, look messages to play sockets

**Files:**
- Modify: `backend/internal/fleet/brain.go` (`Fleet`, `console`, `Viewer`, `Watch`, `serve`, new `SetLooks`, `progress`, `showLook`, `lookMsg`)
- Modify: `backend/internal/fleet/http.go` (`Play` doc comment)
- Test: `backend/internal/fleet/http_test.go` (`TestLooks`; `TestPlay`: a new viewer of a console whose zone is known now gets its look first)

**Interfaces:**
- Consumes: `wire.Looks`, `wire.Toast` (Task 2); `gen3.ZoneOf`, `gen3.Zones`; `worker.Progress`.
- Produces: `func (f *fleet.Fleet) SetLooks(looks map[string]string)` (Task 7 sets it as `turf.Service.OnLooks`). Play sockets get text `{"zone":"route-104","name":"Route 104","look":"magma"|"aqua"|null}`.

- [ ] **Step 1: Write the failing test**

Append to `http_test.go`:

```go
func TestLooks(t *testing.T) {
	f, url, _ := setup(t)
	f.SetLooks(map[string]string{"route-104": "magma"}) // before any worker: kept for the next one
	w := linkWorker(t, f, url, 1)
	w.SetReadLimit(1 << 20)
	if _, p := expect(t, w, wire.Looks); string(p) != `{"route-104":"magma"}` {
		t.Fatalf("looks %s", p)
	}
	play := func() *websocket.Conn {
		p, _, err := websocket.Dial(ctx(t), url+"/play", nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { p.CloseNow() })
		return p
	}
	read := func(p *websocket.Conn, want string) {
		t.Helper()
		if _, b, err := p.Read(ctx(t)); err != nil || string(b) != want {
			t.Fatalf("player got %q %v, want %s", b, err, want)
		}
	}
	progress := func(group, num int8) {
		pr, _ := json.Marshal(worker.Progress{Run: 7, Snapshot: gen3.Snapshot{MapGroup: group, MapNum: num}})
		send(t, w, wire.Progress, 0, pr)
	}
	p := play()
	expect(t, w, wire.Watch)

	progress(0, 19) // Emerald's Route104
	read(p, `{"zone":"route-104","name":"Route 104","look":"magma"}`)
	progress(0, 19) // the same: nothing (the next message proves it)
	progress(0, 20) // Route105: nobody's
	read(p, `{"zone":"route-105","name":"Route 105","look":null}`)

	f.SetLooks(map[string]string{"route-105": "aqua"}) // a tick flips it
	if _, l := expect(t, w, wire.Looks); string(l) != `{"route-105":"aqua"}` {
		t.Fatalf("looks %s", l)
	}
	read(p, `{"zone":"route-105","name":"Route 105","look":"aqua"}`)

	p2 := play() // a second play socket: the look at once
	expect(t, w, wire.KeyFrame)
	read(p2, `{"zone":"route-105","name":"Route 105","look":"aqua"}`)

	progress(34, 0) // no such map: no zone, no look
	read(p, `{"zone":"","name":"","look":null}`)
}
```

In `TestPlay`, after **each** of the two `v, _ = f.Watch(cart)` lines that follow the `wire.Progress`
send (the one before `send(t, w, wire.Dropped, ...)` and the one before `w.CloseNow()`), add the line
below. The progress put the console on map 0.0 (Petalburg), so a new viewer now gets that look first,
and the later `<-v.C` checks must see the channel close, not the look:

```go
	if m := <-v.C; m.Kind != wire.Toast {
		t.Fatalf("got %c, want the look of the zone the last progress was in", m.Kind)
	}
```

(`TestEndToEnd` and `TestEnd` drain `v.C` with `for range`, so they need nothing.)

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test -count=1 -run TestLooks ./internal/fleet`
Expected: FAIL to build: `f.SetLooks undefined`.

- [ ] **Step 3: Write the implementation**

`fleet/brain.go`:

`Fleet` struct, after `consoles`:

```go
	looks    map[string]string // zone → "magma"/"aqua" (SetLooks)
	looksMsg []byte            // looks as a Looks message carries them; nil until SetLooks
```

`console` struct, after `viewers`:

```go
	run  int64     // the run it plays, from the last Watch
	game gen3.Game // that run's game
	zone string    // where the Pib stands, from the last progress ("" = a map of no zone)
	seen bool      // a progress came since it was placed
```

`Viewer` struct, after `reason`:

```go
	look   string // the last look message it was sent
```

In `Watch`, right after the `if c == nil { return nil, ErrNoWorker }` check:

```go
	c.run, c.game = cart.RunID, cart.Game
```

and replace `c.viewers[v] = true` with:

```go
	c.viewers[v] = true
	if c.seen {
		f.showLook(c) // the zone is known: no wait for the next progress
	}
```

In `serve`, replace

```go
	f.mu.Lock()
	f.links[l] = true
	f.mu.Unlock()
```

with

```go
	f.mu.Lock()
	f.links[l] = true
	if f.looksMsg != nil {
		l.send(wire.Looks, 0, f.looksMsg)
	}
	f.mu.Unlock()
```

and the `wire.Progress` case with:

```go
		case wire.Progress:
			var pr worker.Progress
			if err := json.Unmarshal(p, &pr); err != nil {
				slog.Error("progress unreadable", "err", err)
				break
			}
			if f.OnProgress != nil {
				f.OnProgress(pr.Run, pr.Snapshot, pr.Events, pr.Active)
			}
			f.progress(l, pr.Run, pr.Snapshot)
```

After `Notify`, add:

```go
// SetLooks takes every zone's look (zone id → "magma" or "aqua": held, not contested at the last
// tick), passes them to every worker for turf weather and shows play sockets what changed. Workers
// that link later get them as they link.
func (f *Fleet) SetLooks(looks map[string]string) {
	p, _ := json.Marshal(looks)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.looks, f.looksMsg = looks, p
	for l := range f.links {
		l.send(wire.Looks, 0, p)
	}
	for _, c := range f.consoles {
		if c.seen {
			f.showLook(c)
		}
	}
}

// progress notes where a run's Pib stands and shows their play sockets the look if it changed.
//
// ponytail: a scan of the consoles per report; a map by run when there are hundreds.
func (f *Fleet) progress(l *link, run int64, s gen3.Snapshot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.consoles {
		if c.l == l && c.run == run {
			c.zone, _ = gen3.ZoneOf(c.game, s.MapGroup, s.MapNum)
			c.seen = true
			f.showLook(c)
			return
		}
	}
}

// showLook sends the console's look message to each viewer that has not had it; f.mu held. A viewer
// too far behind misses it and gets it at the next progress.
func (f *Fleet) showLook(c *console) {
	msg := lookMsg(c.zone, f.looks[c.zone])
	for v := range c.viewers {
		if v.look == string(msg) {
			continue
		}
		select {
		case v.ch <- wire.Msg{Kind: wire.Toast, Payload: msg}:
			v.look = string(msg)
		default:
		}
	}
}

// lookMsg is the play socket's look message: the zone the Pib stands in and who colours it.
func lookMsg(zone, look string) []byte {
	m := struct {
		Zone string  `json:"zone"`
		Name string  `json:"name"`
		Look *string `json:"look"`
	}{Zone: zone}
	for _, z := range gen3.Zones {
		if z.ID == zone {
			m.Name = z.Name
		}
	}
	if look != "" {
		m.Look = &look
	}
	b, _ := json.Marshal(m)
	return b
}
```

`fleet/http.go`, `Play`'s doc comment "Out:" sentence becomes:

```go
// Play is the Pib's own console over a WebSocket. Out: binary [kind byte][payload] for Video ('V')
// and Audio ('A'), text {"status":"restarting"}, {"toast":"..."} and {"zone","name","look"} (the
// zone the Pib stands in and its holder, null for nobody or contested). In: text {"b":"start","d":true} per button change.
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd backend && go test -count=1 ./internal/fleet ./internal`
Expected: `ok` for both (`TestPlay` and the others still pass: no Looks goes to a link before `SetLooks`).

- [ ] **Step 5: Commit**

```bash
cd backend && gofmt -l . && go vet ./internal/fleet
git add internal/fleet
git commit -m "fleet: zone looks to workers and play sockets

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 7: brain wiring

**Files:**
- Modify: `backend/internal/app/brain.go` (`RunBrain`)

**Interfaces:**
- Consumes: `turf.Service.OnLooks` (Task 5), `fleet.Fleet.SetLooks` (Task 6).

- [ ] **Step 1: Wire it**

In `RunBrain`, replace the block from `turfSvc := turf.New(db, runsSvc, pibsSvc)` to `prometheus.MustRegister(consoles.Collectors()...)` with:

```go
	turfSvc := turf.New(db, runsSvc, pibsSvc)
	runsSvc.Strength = turfSvc.Strength
	consoles := fleet.New()
	prometheus.MustRegister(consoles.Collectors()...)
	turfSvc.OnLooks = consoles.SetLooks // zone looks: turf weather in the games, the tint on /play
	if err := turfSvc.Refresh(ctx); err != nil {
		return fmt.Errorf("turf: %w", err)
	}
	go turfSvc.Loop(ctx)
```

(`consoles := fleet.New()` and its `MustRegister` move up from below `go turfSvc.Loop(ctx)`; delete them there.)

- [ ] **Step 2: Build and check**

Run: `cd backend && go build ./... && gofmt -l . && go vet ./... && go test -count=1 ./internal`
Expected: builds, nothing printed, `ok`.

- [ ] **Step 3: Try it locally** (Docker Desktop k8s per `CLAUDE.md`, or `go run ./cmd/pppp3 brain` + Vite): sign in, play a Pib standing on a town or route; in `psql` make that zone held at the last tick (`UPDATE zone_days SET magma = 50, aqua = 0, holder = 'magma' WHERE zone = '<id>' AND tick = (SELECT max(at) FROM ticks);`), restart the brain (looks load at start), walk into the next map and back: the screen turns red and the drought sun comes; `/turf` shows the sun mark on that zone.

- [ ] **Step 4: Commit**

```bash
cd backend && git add internal/app/brain.go
git commit -m "app: turf looks feed the fleet

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 8: the tint on /play

**Files:**
- Create: `frontend/src/lib/tint.ts`
- Create: `frontend/src/lib/tint.test.ts`
- Modify: `frontend/src/routes/play/+page.svelte`

**Interfaces:**
- Consumes: the play socket text message `{"zone","name","look"}` (Task 6's contract), `Side` from `api.ts`.
- Produces: `tintOf(m: unknown): Side | null | undefined`.

- [ ] **Step 1: Write the failing test**

`frontend/src/lib/tint.test.ts`:

```ts
// node --test (npm test): the play screen's tint.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { tintOf } from './tint.ts';

test('tint from a play socket message', () => {
	assert.equal(tintOf({ zone: 'route-104', name: 'Route 104', look: 'magma' }), 'magma');
	assert.equal(tintOf({ zone: 'route-103', name: 'Route 103', look: 'aqua' }), 'aqua');
	assert.equal(tintOf({ zone: 'route-101', name: 'Route 101', look: null }), null);
	assert.equal(tintOf({ zone: '', name: '', look: 'purple' }), null);
	assert.equal(tintOf({ toast: '+2.3 Route 110' }), undefined);
	assert.equal(tintOf({ status: 'restarting' }), undefined);
	assert.equal(tintOf(null), undefined);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend && npm test`
Expected: FAIL: `Cannot find module './tint.ts'`.

- [ ] **Step 3: Write the implementation**

`frontend/src/lib/tint.ts`:

```ts
// The play screen's tint: the holder's colour over the game, from the play socket's look message.
import type { Side } from './api.ts';

/** The tint a parsed play-socket text message asks for: a side, null for none, or undefined when it
 * is not a look message ({"zone","name","look"}). */
export function tintOf(m: unknown): Side | null | undefined {
	if (typeof m !== 'object' || m === null || !('look' in m)) return undefined;
	const look = (m as { look: unknown }).look;
	return look === 'magma' || look === 'aqua' ? look : null;
}
```

`frontend/src/routes/play/+page.svelte`:

Imports: add

```ts
	import { tintOf } from '#lib/tint.ts';
	import type { Side } from '#lib/api.ts';
```

State, after `let toastId = 0;`:

```ts
	let tint = $state<Side | null>(null);
	let tintColour = $state<Side>('magma'); // the last one: a fade-out keeps its colour
```

In `ws.onmessage`, after `if (m.toast) toast(m.toast);`:

```ts
				const t = tintOf(m);
				if (t !== undefined) {
					tint = t;
					if (t) tintColour = t;
				}
```

Markup: right after `<canvas ...></canvas>`:

```svelte
		<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
```

Styles: add `--tint-strength: 0.18; /* how strongly the holder's colour washes over the game */` as the first line inside `.screen { ... }`, and after the `canvas { ... }` rule:

```css
	/* The holder's colour over the game (turf war): under the overlay, toasts and today counter. */
	.tint {
		position: absolute;
		inset: 0;
		border-radius: 4px;
		pointer-events: none;
		mix-blend-mode: color;
		opacity: 0;
		transition: opacity 1s;
	}
	.tint.magma {
		background: var(--magma);
	}
	.tint.aqua {
		background: var(--aqua);
	}
	.tint.on {
		opacity: var(--tint-strength);
	}
	@media (prefers-reduced-motion: reduce) {
		.tint {
			transition: none;
		}
	}
```

- [ ] **Step 4: Run checks**

Run: `cd frontend && npm run check && npm test`
Expected: `svelte-check found 0 errors`, all tests pass.

- [ ] **Step 5: Commit**

```bash
cd frontend && git add src/lib/tint.ts src/lib/tint.test.ts src/routes/play/+page.svelte
git commit -m "play: tint the screen with the zone holder's colour

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 9: the weather mark on /turf

**Files:**
- Modify: `frontend/src/lib/api.ts` (`Zone`)
- Modify: `frontend/src/lib/turf.ts` (`weatherMark`)
- Modify: `frontend/src/lib/turf.test.ts`
- Modify: `frontend/src/routes/turf/+page.svelte`

**Interfaces:**
- Consumes: `GET /api/v1/turf` zones' `"weather": "sun" | "rain"` (omitted otherwise; Task 5's contract).
- Produces: `Zone.weather?: 'sun' | 'rain'`; `weatherMark(z: Zone | undefined): string`.

- [ ] **Step 1: Write the failing test**

In `turf.test.ts`, import `weatherMark` next to the others and append:

```ts
test('weather mark: sun for Magma, rain for Aqua, none otherwise', () => {
	assert.equal(weatherMark({ ...zone('a', 1, 0), weather: 'sun' }), '☀︎');
	assert.equal(weatherMark({ ...zone('b', 0, 1), weather: 'rain' }), '☂︎');
	assert.equal(weatherMark(zone('c', 1, 1)), '');
	assert.equal(weatherMark(undefined), '');
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend && npm test`
Expected: FAIL: `weatherMark` is not exported.

- [ ] **Step 3: Write the implementation**

`api.ts`, `Zone`, after `contested: boolean;`:

```ts
	/** Turf weather in the games: Magma's drought sun or Aqua's rain (held at the last tick, no story weather). */
	weather?: 'sun' | 'rain';
```

`turf.ts`, append:

```ts
/** The turf map's weather mark for a zone ('' for none); U+FE0E keeps it a text glyph, not an emoji. */
export function weatherMark(z: Zone | undefined): string {
	return z?.weather === 'sun' ? '☀︎' : z?.weather === 'rain' ? '☂︎' : '';
}
```

`src/routes/turf/+page.svelte`:

Import: `import { fightingOver, countdown, weatherMark } from '#lib/turf.ts';`

In the map, replace the `<a class={cellClass(id)} ...></a>` line with:

```svelte
						{@const mark = weatherMark(byId.get(id))}
						<a class={cellClass(id)} href="/turf/{id}" title={byId.get(id)?.name ?? id} tabindex="-1">
							{#if mark}<span class="wx">{mark}</span>{/if}
						</a>
```

(`{@const}` must be the first thing inside the `{#if id}` block.)

Legend: before `</p>` of `.legend`, add:

```svelte
			<br />
			<span class="wx-key">☀︎</span> Magma's drought · <span class="wx-key">☂︎</span> Aqua's rain, in the games on the zone's towns and routes
```

All-zones list: after the holder/contested/nobody `{/if}` in each `<li>`, add:

```svelte
						{#if z.weather}<span class="muted">· {z.weather === 'sun' ? 'drought' : 'rain'}</span>{/if}
```

Styles: change `.cell { aspect-ratio: 1; }` to

```css
	.cell {
		position: relative;
		aspect-ratio: 1;
	}
	/* Turf weather: bottom-right, so the home-ground dot (top-left) stays clear. */
	.wx {
		position: absolute;
		right: 6%;
		bottom: 0;
		font-size: 0.7rem;
		line-height: 1;
		color: #fff;
		text-shadow: 0 0 2px #000;
	}
```

- [ ] **Step 4: Run checks**

Run: `cd frontend && npm run check && npm test`
Expected: 0 errors, all tests pass.

- [ ] **Step 5: Commit**

```bash
cd frontend && git add src/lib/api.ts src/lib/turf.ts src/lib/turf.test.ts src/routes/turf/+page.svelte
git commit -m "turf: sun and rain marks on held zones

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>"
```

---

### Task 10: docs, full check and PR

**Files:**
- Modify: `docs/architecture.md` (the `gen3` row)
- Modify: `CLAUDE.md` (Test section)
- Modify: `docs/superpowers/specs/2026-12-07-turf-weather-design.md` (Weather section)

- [ ] **Step 1:** `docs/architecture.md`: the `gen3` row's "Owns" cell becomes `Pure Gen 3 RAM and save reader; Hoenn zones, the map-to-zone tables and turf weather (addresses, story-weather zones)`.
- [ ] **Step 2:** `CLAUDE.md`, Test section: after "Emulator tests boot the `.gba` files in `PPPP_TEST_ROMS` and skip without it." add: "The weather ROM test also needs `<rom name>.sav` next to a ROM, saved on a town or route."
- [ ] **Step 3:** In the spec's "Weather (inside the game)" section, after the **Fallback** paragraph, add:

```markdown
**Decided in the plan (from pret's source).** Battles read the drawing state, not the saved weather
(`GetCurrentWeather()` returns `gWeatherPtr->currWeather`; `battle_util.c` starts rain or sun from
it), and the game redraws the drawing state from the saved weather after every battle and menu
(`ResumeMap` → `ResumePausedWeather`). So the fallback is the design: turf weather writes the saved
weather and the drawing state's next weather, and battles on a held zone's towns and routes open in
rain or harsh sun (`ponytail:` in `worker/weather.go`). Story-weather zones, generated from the maps:
Routes 111, 113, 119, 120, 123 and Sootopolis.
```

- [ ] **Step 4:** Full local check:

```bash
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd ../frontend && npm run check && npm test
cd .. && helm lint chart
```

Expected: gofmt prints nothing; every package `ok` (Docker running); 0 svelte-check errors; tests pass; helm lint 0 failures.

- [ ] **Step 5:** Commit `docs: turf weather`, push `feat/turf-weather`, open the PR "Turf war 2b: tint and weather" (body: what each task added, the battle-weather finding from "Read this first", the ROM test's `.sav` requirement, link to this plan; end with the `🤖 Generated with [Claude Code](https://claude.com/claude-code)` line). Do not merge.

---

## Appendix: story-weather generator

Fetch pret's maps (data only, no code runs from them):

```bash
mkdir -p /tmp/pret && cd /tmp/pret
for r in pokeruby pokeemerald; do
  git clone -q --depth 1 --filter=blob:none --sparse https://github.com/pret/$r.git
  (cd $r && git sparse-checkout set data/maps)
done
```

Run `python3 -I story.py /tmp/pret/pokeruby /tmp/pret/pokeemerald` (the script kept outside that
directory). It prints the Go map for `gen3/weather.go`, and on stderr each zone with the weathers
that put it there.

```python
# Story-weather zones: a town or route whose outdoor map (gMapGroup_TownsAndRoutes) changes its own
# weather, by a coord weather event (map.json) or a setweather in its scripts.inc, to anything but
# sunny, clouds or none. Usage: python3 -I story.py <pokeruby> <pokeemerald>
import json, os, re, sys
plain = {"SUNNY", "SUNNY_CLOUDS", "CLOUDS", "NONE"}
def zone(name):
    m = re.fullmatch(r"Route(\d{3})", name)
    if m: return "route-" + m.group(1)
    t = re.fullmatch(r"([A-Za-z]+?)(City|Town)", name)
    return re.sub(r"(?<!^)([A-Z])", r"-\1", t.group(1)).lower() if t else None
story = {}
for repo in sys.argv[1:]:
    maps = os.path.join(repo, "data", "maps")
    groups = json.load(open(os.path.join(maps, "map_groups.json")))
    for name in groups["gMapGroup_TownsAndRoutes"]:
        z = zone(name)
        if not z: continue  # underwater maps
        why = set()
        d = json.load(open(os.path.join(maps, name, "map.json")))
        for e in d.get("coord_events") or []:
            if e.get("type") == "weather":
                w = e["weather"].removeprefix("COORD_EVENT_WEATHER_")
                if w not in plain: why.add(w)
        s = os.path.join(maps, name, "scripts.inc")
        if os.path.exists(s):
            for w in re.findall(r"setweather\s+WEATHER_(\w+)", open(s).read()):
                if w not in plain: why.add(w)
        if why: story.setdefault(z, set()).update(why)
for z in sorted(story): print(z, sorted(story[z]), file=sys.stderr)
print("var storyWeather = map[string]bool{" + ", ".join('"%s": true' % z for z in sorted(story)) + "}")
```

Output at the commits above:

```
route-111 ['SANDSTORM']
route-113 ['ASH', 'VOLCANIC_ASH']
route-119 ['ROUTE119_CYCLE']
route-120 ['RAIN', 'RAIN_LIGHT']
route-123 ['ROUTE123_CYCLE']
sootopolis ['ABNORMAL', 'DOWNPOUR']
var storyWeather = map[string]bool{"route-111": true, "route-113": true, "route-119": true, "route-120": true, "route-123": true, "sootopolis": true}
```
