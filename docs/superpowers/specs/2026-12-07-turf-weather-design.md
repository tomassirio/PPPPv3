# Turf war 2b: tint and weather

Date: 2026-12-07. Status: approved in brainstorming.

Follow-on to `2026-12-07-turf-war-design.md` (2a). The canvas page "Turf weather"
(`project/WeatherDesk.dc.html`) is the source; the decisions below win where they differ.

## Decisions that differ from the canvas

- **A tint as well as weather.** The play screen is tinted with the holder's colour: Magma red,
  Aqua blue, none for a contested zone or one nobody holds. Weather alone reads like the game's own.
- **No hourly rain/sun swap on contested zones.** Contested looks neutral: no tint, the game's own
  weather.
- **The turf map shows weather as a small icon** on held tiles; the holder colour already says who.

## Rules

| Zone state | Tint | Weather on its outdoor maps |
| --- | --- | --- |
| Magma holds it | red | drought sun |
| Aqua holds it | blue | rain |
| Contested, or nobody | none | the game's own |

- **Contested** is 2a's rule: 0.45 ≤ share ≤ 0.55 with points on both sides. The holder of a
  contested zone (2a keeps one) is ignored here.
- **The tint covers the whole zone**: its outdoor maps, buildings, caves and battles. It is a
  look, not a game change.
- **Weather is cosmetic.** It changes what the overworld draws and plays (rain sound included),
  never battles, wild Pokémon, abilities, Castform or the save. No thunderstorms.
- **Story weather wins.** Zones whose maps have their own weather keep it: Routes 119, 120 and 123,
  Sootopolis, and every map whose weather is ash, sandstorm, fog, or the game's own rain. The tint
  still applies there.
- **Indoor maps** keep their weather (none); the tint still applies.
- **When it changes:** on entering a map of another zone, and when the 20:00 tick flips the zone the
  Pib is standing in. Nothing else (no timers).

## How

### The play socket learns the zone (backend)

The brain sends a text message on the play socket when the Pib's zone or its look changes:

```
{"zone":"route-104","name":"Route 104","look":"magma"|"aqua"|null}
```

`look` is null for contested or unheld. Sent on the first progress after a play socket connects,
on a zone change, and after each tick for every Pib with a play socket. Same channel and wire kind
as toasts (`wire.Toast`, text), so the frontend handles one JSON shape per key.

The zone comes from the 1 s game read the fleet already does; a map change becomes a report
trigger, so the look follows within about a second. Holders come from turf (2a), cached in memory
and refreshed at each tick.

### The tint (frontend)

A layer over the game canvas on `/play`, blended with CSS (`mix-blend-mode`, about 15–20%), fading
over about 1 s. One CSS custom property sets the strength. Honours `prefers-reduced-motion` (no
fade). Toasts and the today counter sit above it.

### Weather (inside the game)

Gen 3 keeps the weather twice: the saved weather (`gSaveBlock1Ptr->weather`, which battles read
through `GetCurrentWeather()` to start rain or sun in battle) and the drawing state (`gWeatherPtr`:
current and next weather, which the overworld draws and sounds). Turf weather writes **only the
drawing state's next weather**, so the game transitions to it as it does for its own weather
changes, and battles still read the saved weather.

- The console gains a memory write (`wire.Poke`, the twin of `Peek`).
- The worker writes the weather after a map change into an outdoor map of a held, non-story zone,
  and again after a tick flips it. It needs the zone looks: the brain sends them to each worker with
  `Watch` and after every tick.
- Addresses per game (R/S and Emerald) come from the decompilations and are checked by ROM tests.
- The game redraws its own weather on every map load; turf weather is re-applied each time.

**Fallback.** If writing only the drawing state proves unreliable on hardware-accurate emulation
(the game resets it under us, or the rain sound does not follow), write the saved weather too and
accept rain and sun in battle, with a `ponytail:` comment. The plan decides after the ROM test.

**Decided in the plan (from pret's source).** Battles read the drawing state, not the saved weather
(`GetCurrentWeather()` returns `gWeatherPtr->currWeather`; `battle_util.c` starts rain or sun from
it), and the game redraws the drawing state from the saved weather after every battle and menu
(`ResumeMap` → `ResumePausedWeather`). So the fallback is the design: turf weather writes the saved
weather and the drawing state's next weather, and battles on a held zone's towns and routes open in
rain or harsh sun (`ponytail:` in `worker/weather.go`). Story-weather zones, generated from the maps:
Routes 111, 113, 119, 120, 123 and Sootopolis.

### The turf map

Each held, non-contested tile gets a small sun or rain icon. Story-weather zones show no icon.

## Errors

- A failed weather write is logged and skipped; the next map change tries again. A Pib never waits
  on it.
- An unknown map or zone: no look (no tint, game weather).
- A brain restart: holders reload from Postgres at start (2a's tables); looks resume on the next
  progress report.

## Testing

- **ROM tests** (`PPPP_TEST_ROMS`): on R/S and Emerald, write the weather on a held outdoor map,
  step frames, read back that the drawing state is rain/sun while the saved weather is unchanged;
  start a battle from a save state and check battle weather is none.
- **Backend:** when the look message is sent (connect, zone change, tick flip, contested, unheld);
  the story-weather list.
- **Frontend:** tint state from the message; the turf map icon.

## Out of scope

Thunderstorms; contested swaps; weather in 2v2 battles (item 6); a server-side tint for spectators.
