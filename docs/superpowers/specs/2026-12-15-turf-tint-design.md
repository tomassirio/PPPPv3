# Turf tint and ×10 zones

Date: 2026-12-15. Status: approved by the user (decisions below are theirs or defaults recorded here).

Replaces the turf weather of `2026-12-07-turf-weather-design.md` with a tint inside the game, and adds
one or two ×10 zones per season.

## 1. Turf weather off, kept

- `PPPP_TURF_WEATHER` (config, default `false`; chart `brain.settings`, passed to the workers too).
- Off: the worker writes no weather (`worker.Fleet.Weather`), the turf API sends no `weather` mark
  (`turf.Service.Weather`). The code and its tests stay; the tests set the flag on.
- The daily report's forecast no longer counts weather: it counts the zones each side tints.

## 2. The tint

While a console stands on an outdoor map (map group 0, maps 0–49: towns and routes) of a zone held by
Magma or Aqua and not contested (the zone's look; since 2026-12-28 contested goes by the points so far,
as the map says it, not the last tick's), the map's background
palettes are blended 20% toward red (Magma) or blue (Aqua). Contested and unheld zones look normal.

**Where:** the game's own palette buffers, the BG tileset slots only: palettes 0–11 on Ruby/Sapphire
(`NUM_PALS_TOTAL` 12), 0–12 on Emerald (13), colour 0 of each skipped (transparent; palette 0's is the
black backdrop). Sprite palettes (OBJ, 16–31) and BG 13–15 (the dialogue frame and text windows) are
never touched. `gPlttBufferUnfaded` and `gPlttBufferFaded` from pret's `.sym` files:

| | Unfaded | Faded |
| --- | --- | --- |
| Ruby, Sapphire 1.0, 1.1, 1.2 (`pokeruby*.sym`, `pokesapphire*.sym`, rev2 files included) | `0x0202EAC8` | `0x0202EEC8` |
| Emerald (`pokeemerald.sym`) | `0x02037714` | `0x02037B14` |

**When (decision: in the console, every frame, not the worker's 1 s read).** A 1 s read would show the
map's own colours for up to a second after every warp, battle and menu, then snap. The console process
already reads gen3 RAM every frame (the camera); it now also runs `gen3.Tinter.Step` after each frame:

- Only while `gMain.callback2` is `CB2_Overworld` (battles, the bag, the party screen and every other
  full-screen menu load their own palettes into these slots: never tinted).
- Per palette: if the Unfaded slot still holds what we wrote, it is ours (kept, re-blended if the look
  changed, put back if the look ended); anything else is the game's own colours just loaded (a warp, a
  connection with another tileset, the return from a battle or menu): remembered as the base and
  blended. Faded is written too only where it equals the Unfaded slot we replaced (no fade or weather
  colour map running); otherwise the game's fade or weather builds Faded from the tinted Unfaded, so
  fades and weather work from the tinted colours.
- Walking out to a map with no look over the same tilesets (palettes not reloaded): our colours are
  put back. Indoors, caves and underwater load their own palettes: nothing to undo.
- The worker forwards the brain's zone looks to each console (`wire.Looks`, the same JSON) when they
  change and when a console boots.

Story-weather zones are tinted too. Not tinted: indoors, caves, underwater, battles, maps of no zone,
linked consoles (Cable Club rooms are indoors anyway).

Colours: Magma `RGB(31, 4, 2)`, Aqua `RGB(2, 10, 31)` (BGR555 channels 0–31), 20%: `c + (t − c)/5`.

## 3. ×10 zones

- `PPPP_SEASON_JACKPOTS` (default 2, 0 turns it off, at most 5): zones per season whose weight in the
  map share becomes 10 (whatever their base 1/2/3/5).
- **Picked by the brain's clock** when it appends the `tick` that opens a season (`turf.SeasonAt(at).Day
  == 1`), and **recorded in that event** (`ev:world` tick data `jackpots: [zone ids]`). The turf reader
  stores them on the tick's row (`ticks.jackpots`, migration 0051, genesis copy too); replay never
  recomputes them.
- Rule: among the zones at least half of the active Pibs (points on 3 of the last 7 days) have reached
  (earned any turf point in, ever), a seeded shuffle (`math/rand/v2` PCG seeded with the season number)
  picks them. Fewer such zones than the count (Season 1, no Pibs yet): the pool is every zone outside
  the story-weather ones (Routes 111, 113, 119, 120, 123, Sootopolis).
- A season that already started keeps no ×10 zone (no retroactive change); dev tools' forced ticks and
  season resets go through the same clock and get picks.
- Uses: the season's close (map share, winner), the live map share, the zone views (`weight` 10,
  `baseWeight`, `jackpot: true`), the rules API (`jackpot` 10, `jackpots` count), the report's season
  facts (`season.jackpots`: names). `Captures`' heaviest zone keeps the base weight.
- UI: a gold ×10 pill on the turf map and in its list; the season kickoff in the daily report names
  them; the rules page says each season has N ×10 zones.

## Copy

Every player-facing mention of turf weather goes or becomes the tint (turf.ts, /turf, the report's
forecast, api.ts). The rules page and its walk-through are reworked in PR #77: here only its two
weather sentences change and one line about ×10 zones is added. /turf keeps its changes minimal
(PR "turf living map" rebuilds it).

## Out

A tint for spectators beyond the game picture (they watch the same frames, so they see it); tinting
OBJ palettes (flowers and grass are BG tiles, so tinted; field effects are sprites, not tinted);
rotating ×10 zones within a season.

## Plan (as built)

1. Config `PPPP_TURF_WEATHER`, `PPPP_SEASON_JACKPOTS`; chart values and the worker's env.
2. `gen3.Tinter` + console wiring (`wire.Looks` to consoles) + worker forwarding; weather behind the flag.
3. Migration 0051; turf weights per season, `PickJackpots`, `TickJackpots`, `ApplyTick(…, jackpots)`;
   the clock puts them in the tick event (`step` and the dev tools' `force`).
4. Views, rules (`mapWeight` the season's total), night (tint counts, ×10 names), report season facts.
5. Frontend: ×10 pills, legend, report copy, rules lines; the old CSS overlay tint on /play removed.
6. Tests: `TestTinterGuards` (fake bus), `TestPaletteBuffers` (every ROM, no save), `TestTurfTint`
   (a town save), `TestJackpots`, `TestPickJackpots`, `TestMapShare`, the ev:world replay test with a
   season-opening tick, `TestSetLooksReachesConsoles`.
