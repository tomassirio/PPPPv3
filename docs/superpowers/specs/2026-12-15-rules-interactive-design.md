# Rules, learn by doing (game experience slice "rules")

Date: 2026-12-15. The user: "The turf rules are just too much text. Make them more interactive please."

## Decisions

- /turf/rules keeps its two sources: every number from `GET /api/v1/turf/rules` (turf/explain.go),
  zones (land/sea, weight, holder) from `GET /api/v1/turf`. No backend change, no copies of constants.
- Five windows, each a one-line headline, a toy, one short sentence:
  1. **What a move is worth** (full width, replaces the worked example): action (catch, trainer,
     badge, invasion won, ghost beaten, playing + top level), where (zones by land/sea with their
     weight; a badge lists only gym towns), side, mode + "Beat the Champion". The sum lands as
     chips (base × home ground × handicap × mode); a ×1 chip shows dashed; the total rolls on the
     Odometer. Home ground has no window of its own: the chip teaches it.
  2. **More points holds the zone**: Magma and Aqua sliders pull a rope; the 45–55% band drawn in
     gold; "held before" picks the holder so a tie shows it is kept; the verdict at the tick time.
  3. **Points fade every night**: 7 night bars; Next night ×decay, Play here +10, Start over.
  4. **The smaller side counts more**: two strength sliders tip a balance; each side's handicap
     (and what a trainer pays with it), "at the limit" at 0.8/1.25, "No new Pibs" at 15% stronger.
  5. **The bigger share of the map wins**: Hoenn's grid (hoenn.ts) with today's holders; tap a zone
     to flip it (nobody → Magma → Aqua), weights as pills, the share bar and the winner. "Map now"
     / "Empty map". With seasons off: one sentence for the weekly count.
- Pure logic in `lib/rules.ts` (`earn`, `hold`, `decayed`, `fair`, `season`), each mirroring the
  brain's code it names, tested in `rules.test.ts`.
- Accessibility: native range inputs, selects, checkbox, `aria-pressed` segmented buttons; results
  in `aria-live`; map cells are buttons with labels, one tab stop per zone. Reduced motion: no chip
  landing, no transitions.

## Out

- Region picture behind the mini map (the turf page has it; plain cells are enough here).
- Real side strengths as the slider start (Team serves them; the toy starts even).

## Round 2 (the user: "I still don't understand this calculator")

- A six-step walk-through on top (`lib/RulesStory.svelte`, Back/Next and dots, one picture and
  one sentence each), ending in "Try it" down to the calculator. Pictures: the region map
  (`/api/v1/turf/region.png`) with zones tinted by holder; Brendan vs a Youngster
  (`/api/v1/sprites/{game}/…`), the Stone Badge (`/api/v1/badge/1.png`), Zigzagoon
  (`/api/v1/dex/sprite/263.png`, hidden until some Pib has seen one), Groudon vs Kyogre
  (`/api/v1/report/sprite/383|382.png`): all cut from a cartridge at runtime; the side emblem
  from `static/ui`; Poké Ball (and, from round 4, the town scene) are pixel SVGs drawn in the component. No new endpoint.
- The calculator reads its sum out as sentences (`earn(...).reading`), each chip has a caption
  (what / home ground / fairness / mode) and a tap (hover with a mouse) explanation, and says
  where the points go, linking to the holding panel. Mode names come from `modes.ts`.
- Odometer: tabular digits, so "+1.5" no longer shows a gap round the 1.

## Round 3 ("include invasions and ghosts; more emphasis on the explanation; calculator in a tab")

- Tabs: How it works (default) | Calculator | Details (holding, fade, fairness, season map), real
  tablist (arrow keys), the tab in the URL (`?tab=calculator`, `?tab=details`; none = How it works).
- The walk-through is eight steps with a bold headline, "n / 8", a large picture (zoomed whole, so
  pixel art stays crisp) and the sentence in big type; ←/→ and a swipe move it. Steps: Zones,
  Points, The nightly count, Your colours (Weather until round 4), Fade, Invasions, Ghosts, The season; the last button is
  "Try the calculator →".
- Invasions and ghosts as the game plays them (link.Invade, turf.ApplyInvasion): walk up next to
  an opposing Pib you see on your map and press A; a live battle won pays +10, a ghost (their
  team played by the game when they are busy or away) +5, both outside the daily cap. Pictures:
  Magma vs Aqua grunt sprites, a faded Aqua grunt with three of our Poké Balls
  (`/api/v1/sprites/{game}/…`).

## Round 4 (turf weather off, held zones tinted instead; ×10 jackpot zones)

- Step 4 is "Your colours": the side holding a zone paints its buildings and ground red or blue in
  everyone's game; contested or unheld zones look normal. Picture: our own pixel town drawn three
  ways (unheld, Magma, Aqua; `tint` in rules.ts blends the ground palette), the Pib on it untouched.
- ×10 zones (built in feat/turf-tint): `Zone.jackpot?` (or weight 10) from `GET /api/v1/turf`.
  Zones and The season steps and the Details map say "This season, X and Y are worth ×10: fight
  for them" once the brain marks them, the rule ("one or two zones each season") until then; gold
  ×10 marks on the walk-through map and the Details map.
- No weather wording left on the page (Details: contested "still held, but stays unpainted"). The
  rules API sends no weather text.
