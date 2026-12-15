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
