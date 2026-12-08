# PPPPv3 Turf war (2a) — design

Date: 2026-12-07. Status: approved in brainstorming, awaiting spec review.

Roadmap item 2, "Sides and turf war", split in two: **2a, core turf** (this spec) and **2b,
weather** (its own spec, a ROM patch). The canvas (https://claude.ai/artifact/Cc3PR8sQZWcbLYVzpLdGFN,
page "4 · Turf & teams") is the source; where it contradicts itself, the decisions below win.

## Decisions that differ from the canvas

- **Zones are settled by points**, never by a siege. The 2v2 arrives with item 6 as one more way
  to earn points in a zone (+15 to the winners), not as the tiebreaker.
- **No seasons.** The war runs on; nightly decay keeps the map about recent play. Weeks won are a
  running tally. Season rewards are dropped.
- **Balance by strength**, not days played or heads. The canvas's separate underdog +50% is dropped:
  the handicap covers it.
- **The cartridge decides the side**: Ruby is Magma, Sapphire is Aqua, Emerald chooses. A Ruby or
  Sapphire player changes side only by changing cartridge.
- **One unit, points.** "Tiles" is only how the map is drawn.
- **One daily tick at 20:00 Europe/Amsterdam**: decay, recount, flips. The week closes at Sunday's tick.

## Scope

In: zones and the map-to-zone table; points from catches, trainers, badges, blackouts and presence;
daily cap; home-ground and handicap multipliers; daily tick; weekly winner; strength and the side
guard; one run per cartridge with switching; v2 Trainer Score import; turf map, zone page, team
page, play-page toasts and today's cap.

Out: weather (2b); sieges and link wins (6); forts, berries and Secret Bases (need new save reads;
with item 4); revenge window, intruder alerts, flip news in game, rival-named grunts, legend
takeover, war report, awards (3, 4, 8); styling (8).

## Zones

One zone per town (16) and per route (101–134, 34): 50 zones. Each is `land` or `sea`; sea zones
are the mostly-water routes (105–109, 122, 124–134) and the three water towns (Pacifidlog,
Sootopolis, Mossdeep): 20 sea, 30 land, the 60/40 the canvas tuned ×1.3 against ×1.15 for. Indoor maps, gyms and caves belong to
the town or route they are entered from (Granite Cave → Dewford Town, Meteor Falls → Route 114, Mt.
Chimney → Route 112 ...). The table from game map (group, number) to zone is static data in `gen3`,
one per game family (Ruby/Sapphire, Emerald), built from the decompilation projects' map lists. A
map missing from the table earns nothing and is logged once per map.

Each zone also carries its cells on the map grid (the canvas's 26×16 Hoenn pixel map), used only
for drawing.

## Points

| Source | Base | Zone | Read from |
| --- | --- | --- | --- |
| Catch | +1 | where caught | the game's own capture counter (every catch, not only new species) |
| Trainer beaten | +2 | where fought | the trainer's "defeated" flag (each trainer pays once; Gym Leaders included) |
| Badge | +10 | that gym's town | badge flags (already read) |
| Blackout | +1 to the **other** side | where it happened | whole party fainted, then a warp to a Pokémon Center |
| Presence | 0.5 × top party level ÷ 25 per 5 active minutes | where you are | the worker's 30 s report: `active` = a key pressed in the last 5 minutes |

- **Cap:** 60 base points a day per Pib; presence alone at most 30 of them. The day runs tick to
  tick (20:00 to 20:00 Amsterdam). Points past the cap are dropped, not deferred.
- **Multipliers:** home ground (Magma ×1.15 on land, Aqua ×1.3 on sea) × handicap.
  `points = base × home × handicap`, rounded to 0.1.
- **Later sources** (side quests, records, link wins, 2v2) call the same `turf.Earn` with their own
  source name and base; each later spec says what pays.

## Strength and balance

```
strength(Pib) = badges × 10 + top party level + 50 × (v2 Trainer Score ÷ best v2 Trainer Score)
team strength = sum over the side's active Pibs (played on 3+ of the last 7 days)
handicap(side) = clamp(other team strength ÷ this team strength, 0.8, 1.25)
```

A side with no active Pibs counts strength 1 (no division by zero). The handicap is recomputed at
each tick and holds until the next one.

**Side guard:** a side whose strength is 15% or more above the other is closed: new Pibs cannot
start a run on it, Emerald players cannot switch to it, and its cartridge-bound game (Ruby for
Magma, Sapphire for Aqua) is greyed out in the picker ("Magma is full: play Sapphire or Emerald as
Aqua"). Otherwise the choice is free. This replaces the Foundation's head-count guard.

**Switching:** at most once every 4 weeks, only toward the weaker side, and the Pib wears the
Defector tag. An Emerald player switches their run's side; a Ruby or Sapphire player switches by
making their run on the other cartridge active (starting it if new). Points already earned stay
with the old side.

**v2 import:** `pppp3 import-v2 <file.csv>` reads `email,trainer_score` lines (exported once from
v2's database) into `pibs.v2_trainer_score`, matching by email. Missing: 0.

## Daily tick (20:00 Europe/Amsterdam)

> 2026-12-08: the tick moved to 21:00 America/Argentina/Buenos_Aires (most players are in Argentina) and
> is configurable: `PPPP_TURF_TICK` / `PPPP_TURF_TZ` in the chart's `brain.settings` (the ConfigMap). The
> rest of this spec still says 20:00 Amsterdam; read it as "the tick".

1. Each zone's points per side × 0.85.
2. Add the day's ledger points (those earned since the last tick).
3. Share = ours ÷ (ours + theirs). A side with ≥ 55% holds the zone. Between 45% and 55% the side
   with more points holds it; an exact tie keeps the current holder. A zone with no points belongs
   to nobody.
4. Write one `zone_days` row per zone.
5. Recompute strength and handicaps.
6. On Sunday: the side holding more zones wins the week (equal: a draw); write it to `weeks`.

The brain checks every minute for a due tick; `ticks` holds one row per tick that ran, inserted in
the same transaction as its results, so a restart or a late start runs a missed tick once and never
twice. Missed ticks run in order.

## Data (migration 0005)

| Table | What |
| --- | --- |
| `zones` | id, name, kind (`land`/`sea`), cells (jsonb); seeded by the migration |
| `turf_points` | ledger: pib, run, side, zone, source, base, multiplier, points, at |
| `zone_days` | zone, tick, magma, aqua, share, holder |
| `ticks` | tick time (primary key), ran_at |
| `weeks` | tick of the Sunday, magma zones, aqua zones, winner |
| `pibs.v2_trainer_score` | int, nullable |
| `pibs.defected_at` | timestamptz, nullable (the Defector tag and the 4-week rule) |

`runs` changes from one per Pib to one per Pib per cartridge, with an `active` flag (one active per
Pib, a partial unique index).

## Changes by module

- **gen3:** read the capture counter, trainer flags and top party level; emit `catch_any`,
  `trainer` (with trainer id) and `blackout`; the map-to-zone tables.
- **worker:** the 30 s report carries `active`.
- **runs:** one run per cartridge, active run, strength-based guard, switching rules.
- **pibs:** `v2_trainer_score`, `defected_at`; `import-v2` command (in `app`).
- **turf (new):** `Earn`, the tick, strength and handicap, HTTP: `GET /api/turf` (zones, holders,
  totals, weeks won, next tick), `GET /api/turf/zones/{id}` (points, 14-day shares, top Pibs this
  week, last 50 ledger rows), `GET /api/team` (roster with strength, both team strengths,
  handicaps, contested zones where we are behind). May import `platform`, `gen3`, `runs`, `pibs`.
- **fleet:** `OnProgress` also passes `active`; a new `Notify(pib, text)` pushes a toast to that
  Pib's play socket. fleet does not import turf: `app`'s recorder (which already calls
  `feed.Record`) calls `turf.Earn` and then `fleet.Notify`.
- **frontend:** `/turf`, `/turf/[zone]`, `/team`; on `/play` the toast and "41 of 60 today".

## Screens

- **Turf map `/turf`:** Hoenn as zone blocks on the pixel grid (Magma, Aqua, nobody; contested
  striped). Each zone marks its home-ground bonus (Aqua ×1.3 at sea, Magma ×1.15 on land),
  also in the legend and on the zone page. Zones held per side, weeks won, countdown to 20:00. "Fighting over": the five closest
  zones.
- **Zone page `/turf/[zone]`:** points per side, share, 14-day share chart, top Pibs this week
  (captain first), live feed ("CAMI beat a trainer +2.3").
- **Team page `/team`:** your side's roster with strength, both strengths, the handicap, "Where we
  need you" (contested zones where your side is behind).
- **Play page:** toast per earning ("+2.3 Route 110"), today's points out of 60.

## Errors

- Brain down at 20:00: the tick runs on start, once.
- Reports arriving during a tick count toward the next day.
- Worker link lost: no presence while down; events are read from RAM/save when the console resumes,
  so catches and trainers are not lost.
- Unknown map: no points, logged once per map.
- Side closed between page load and start: `409`, the picker reloads.

## Testing

- **gen3:** capture counter, trainer flags, top level and the new events against real saves
  (`PPPP_TEST_ROMS`); map-to-zone tables cover every outdoor map of both families.
- **turf** (Postgres via testcontainers, fixed clock): cap and presence cap, multipliers, ledger
  rows; the tick (decay, 55%, the 45–55% band, ties, nobody, Sunday winner); a tick run twice
  changes nothing; missed ticks run in order.
- **runs:** strength, the 15% guard, switching (direction, 4 weeks, Defector), one active run.
- **frontend:** zone-grid drawing data and share formatting with `node --test`.
