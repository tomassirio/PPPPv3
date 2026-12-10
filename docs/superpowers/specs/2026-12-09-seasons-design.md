# PPPPv3 Seasons (4d): design

Date: 2026-12-09. Status: the user's decisions folded in, approved.

Roadmap 4d, "season end". It overturns the turf-war spec's "No seasons" decision
(`2026-12-07-turf-war-design.md`): the war now runs in one-week seasons with a soft reset, mythical
prizes, and a Grand Champion every five seasons. It builds on 4c (`2026-12-09-daily-report-design.md`):
the daily report, the claim, and the gift queue into the PC.

## Decisions

### The clock

- The daily turf tick moves to **00:00 Argentina**: `PPPP_TURF_TICK: "00:00"`,
  `PPPP_TURF_TZ: America/Argentina/Buenos_Aires`. When this ships, one day is 3 h longer (accepted).
- A **season is 7 ticks** (`PPPP_SEASON_TICKS`). It closes at the Monday 00:00 tick, the end of Sunday.
  Season 1 opens at the tick named by `PPPP_SEASON_START` (a date: the tick at 00:00 that day).
- The closing tick does everything a tick does (decay, recount, flips) and then closes the season. The
  old weekly close (the `weeks` table, "weeks won") is replaced by seasons while `PPPP_SEASONS` is on.

### Map share and zone weights

- Each zone has a fixed weight; a side's **map share** is the weight it holds ÷ the total (82).
  Weights apply to map share only, never to points earned.

  | Weight | Zones |
  |---|---|
  | ×5 | ever-grande, sootopolis |
  | ×3 | rustboro, dewford, mauville, lavaridge, petalburg, fortree, mossdeep |
  | ×2 | littleroot, oldale, slateport, verdanturf, fallarbor, lilycove, pacifidlog, route-112 (Mt. Chimney), route-121 (Safari Zone), route-131 (Sky Pillar) |
  | ×1 | the other 31 routes |

- The **war bar** shows map share ("Magma 46% · Aqua 41%"; the rest is Nobody), not zone counts.
- **Weight on the map, very visible**: every zone of ×2 and up gets a bold pill (`×3`) in the holder's
  side colour (`data-side`), ×5 the biggest; ×1 has none. The zone page, the Here card and the phone
  live strip say "×3 map share"; the All zones table sorts by weight. "Where we need you" ranks by
  weight × closeness to flipping.

### Closing a season

- **Winner**: the side with the higher map share at the close. Equal shares: a **draw**.
- **Participants**: Pibs on a side who earned at least 1 turf point that season.
- **Prizes** (cycle position 1–5): **Mew, Celebi, Jirachi, Deoxys, Mewtwo**, each at **level 5**, into
  a PC box, for every participant of the winning side. Fateful-encounter flag set (Mew and Deoxys
  obey), the player's own OT ID and name, Poké Ball, origin game = the player's game.
- **Draw**: every participant of both sides gets a **Master Ball** (item) instead.
- **Soft reset**: every zone to Nobody; influence counts only from the new season's first tick; the
  handicap is recomputed; "this season" Points restart. Runs, saves, Score, titles, Points ever,
  the Pokédex, the daily calendar and streak all stay.

### Grand Champion (the close of cycle position 5)

- The side that won the most of the cycle's 5 seasons is Grand Champion (equal: both sides).
- Every Pib on that side who earned turf in any season of the cycle picks **one pack**, once, in the
  report: **Gen 1 birds** (Articuno, Zapdos, Moltres), **Lugia + Ho-Oh**, **the dogs** (Raikou, Entei,
  Suicune), or **Latios + Latias**. All level 5, same rules as the prizes. An unpicked pack waits in
  the menu's "Today's report".
- After the Grand Champion: `PPPP_SEASON_NEW_CYCLE=false` (default) keeps weekly seasons going (close,
  soft reset, banner, map share) **without prizes**; `true` starts a new cycle at Mew.

### The merged report

The first report after a season-closing tick opens with a **finale** before the usual segments: final
map shares, each side's season MVP (most turf points that season), the hosts crown the winner (the
loser's host salty; a draw gets its own lines), "your prize: Mew Lv 5" (or the Master Ball), and closes
with "Season N+1 starts now: the map is empty". **Claim** pays the daily reward and the prize
together. On a Grand Champion report the four pack buttons come before Claim.

### Visible elsewhere

- A season banner with a countdown ("Season 3 · 4 days left") where the war bar is.
- Past champions (season, winner, shares; Grand Champions marked) on the Turf page.

## Config (`chart/values.yaml`, brain ConfigMap)

```
PPPP_TURF_TICK: "00:00"
PPPP_TURF_TZ: America/Argentina/Buenos_Aires
PPPP_SEASONS: "true"              # off: the old endless weekly war
PPPP_SEASON_START: "2026-12-14"   # the 00:00 tick that opens Season 1
PPPP_SEASON_TICKS: "7"            # season length in ticks
PPPP_SEASON_CYCLE: "5"            # seasons per cycle: prizes, then the Grand Champion
PPPP_SEASON_NEW_CYCLE: "false"    # after the Grand Champion: start over at Mew?
```

Prizes, packs and weights are Gen 3 data, in code.

## Data

- `seasons (n, cycle, pos, first_tick, last_tick, magma_share, aqua_share, winner, grand, closed_at)`,
  `n` unique: the close writes it once even if the tick runs twice.
- `pack_picks (pib_id, season_n, pack, picked_at)`: rows for eligible Pibs, `pack` null until picked.
- The 4c `gifts` table gets `kind` (`item` | `pokemon`) and `species`/`level` for Pokémon; the
  queue, delivery and the "in your PC" bubble work as in 4c.

## Writing a Pokémon into the PC

- `gen3.BoxMon(g Game, read func(addr, n uint32) []byte, species uint16, level uint8, ot OT) ([]Write, error)`:
  the writes that put a new Pokémon into the first free slot of the PC boxes; an error says "boxes
  full" or "not now".
- It builds the game's 80-byte box Pokémon: a random personality value, the player's OT ID and name
  (read from SaveBlock2), the four substructures (growth, attacks, EVs/condition, misc) in the order
  `personality % 24` dictates, encrypted with `personality XOR otID`, and the checksum. Species uses
  Gen 3's **internal** species index (Jirachi, Deoxys, Latios, Latias differ from their Dex numbers).
  Moves are the last four the species learns at or below the level, from the ROM's level-up learnset.
  Experience is the growth rate's value at the level, from the ROM's base stats. Fateful-encounter
  flag set; met level = level; Poké Ball; origin game = the player's game.
- The PC storage pointer for each of the 7 supported ROM revisions. Same write discipline as 4c:
  overworld only, one console pause, read back.

## Tests

- `BoxMon` on synthetic RAM: checksum, all 24 substructure orders round-trip, full boxes.
- ROM test per game (new game, as 4c's `TestPCItems`): write Mew, read it back by decrypting it the
  game's way, check species, level and checksum; skipped without `PPPP_TEST_ROMS`.
- Season maths: numbering from `PPPP_SEASON_START`, cycle positions, the Grand Champion, the new-cycle
  flag off and on, `PPPP_SEASONS` off keeps the old weekly close.
- Close idempotency (a tick run twice closes once); map share with weights; a draw pays Master Balls;
  prizes only to participants.
- Frontend: weight pills, share in the war bar, finale and draw lines, the pack picker.
- Browser check of the finale report and the map pills on phone and desktop, muted Chrome.

## Out

Trading prizes, shiny prizes, admin tools to re-run or edit a season.
