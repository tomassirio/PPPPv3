# /turf as a living map

Date: 2026-12-15. Status: approved direction (A · Living map, mock-up artifact EA37NQnboVdqUxKTsEmoE2);
details decided here.

The user found /turf "dead and convoluted": the zone table and chip cloud were hard to read, and
nothing moved until the nightly count. The map becomes the screen.

## Decisions

- **Ink is the count, not the live split.** A zone fills with the split the count would give if it ran
  now: the last count's points decayed (×0.85) plus everything earned since. That is what decides the
  holder, so "flips at the count" can't disagree with the ink. Day 1 (no holder anywhere) is alive
  from the first point. Magma fills from the zone's west edge, Aqua from its east, over the zone's
  cells (one fill per zone, clipped to its cells).
- **Outline = holder at the last count.** Magma/Aqua solid, contested (both scored, the count's share
  in the rules' band) dashed gold with a shimmer, nobody's a faint line. A held zone whose count goes
  to someone else (or nobody) gets a gold "!" with a pulse. An unheld zone being taken gets no "!":
  on day 1 the whole map would pulse.
- **Not colour alone:** Magma hatched, Aqua lined, no points dotted; the same patterns in every bar.
  Reduced motion stops the shimmer, pulse and flip (the flip fades, as 8d did).
- **API (projection read, no events):** `GET /api/v1/turf` zones gain `count {magma, aqua, holder}`
  (`turf.atCount`, the tick's own rule) and `nights` (ticks in a row the holder has held it, from the
  last 60 ticks' `zone_days`, `turf.streak`). Nothing else changes.
- **The sheet** (selected zone; first the closest fight): name, weight (gold ×10 tag on this season's
  jackpot zone), land/sea and nights held, the count's split with the 45–55% band, one plain sentence
  (`status`), what one catch / trainer beaten / AI ghost beaten would add for your side and whether it
  takes, saves (stops a flip) or still falls short (`oneMore`: base × home ground × handicap × your
  mode's rate, as the brain pays; catches and trainers stop at today's cap from `/turf/today`, a ghost
  is uncapped; a take or save also says how much map share it swings: the zone's weight ÷ map weight,
  so ×10 zones show what they are worth), whether it is painted in everyone's game (the turf tint:
  held and not contested), the last six counts as tiny bars, teammates there and the other side's
  footprints, a link to the zone page. Desktop: right column. Phones: under the map as a bottom sheet
  (in the flow, not a modal: no scroll trap), the page scrolls to it on a pick.
- **Turf weather is gone from /turf** (the user turned it off; feat/turf-tint stops sending it). The
  sheet says "Painted Magma" / "Unpainted (contested)" instead.
- **Jackpot zones** (`jackpot`, `weight: 10`, `baseWeight` from feat/turf-tint; absent until then):
  a gold ×10 tag on the map, the town label, Closest fights and the sheet.
- **`oneMore` is a small copy** of the rules page's sum (PR #77's `earn` is not on main yet); a
  `ponytail:` comment says to share it once that lands.
- **Closest fights:** the five scored zones nearest an even split at the count, heavier first among
  equals. Desktop a list with bars; phones chips scrolling sideways.
- **Header:** title, "Season n · Night k of 7" (from the season start and the next tick), the map
  share held at the last count (solid, hatched/lined) with "if counted now" as dashed ghosts, and the
  real countdown to `nextTick` with the tick time and zone from `/turf/rules`.
- **Teammates on the map** (pins, you ringed gold), not the chip cloud; they are pictures, not
  buttons: the sheet lists who is there with links.
- **Every zone is a button** (Tab in reading order, Enter/Space opens its sheet, an aria-label with
  holder, count and status). "All zones as a list" (a `<details>`) keeps a plain list for anyone who
  prefers one. The "All zones" table, filters, chip cloud and "Close right now" chips are gone.
- **Your week** is one line under the map; past seasons a line beside it; "How turf is won →".
- Polling every 30 s and at once on a live alert. ponytail: a pushed ink update when the brain sends
  one (season-flow, #73, computes the same projection for the war bar).

## Out

Sieges, forts, revenge windows, weather marks, a separate legend for footprints on the map (they show
in the sheet), roving arrow-key focus across zones.
