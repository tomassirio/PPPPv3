# PPPPv3 Motion (8d): the war's moments on data already served

Date: 2026-12-14. Status: slice approved by the user; decisions below are the agent's defaults.

Source: the design canvas (artifact `5df90726-a6f9-49b9-a82d-72120d422dcd`), board MotionDesk ("Fast in,
slow out. Whole pixels. Never over the game for long."), FeaturesDesk "Reactions" and "Alerts and
motion". Gap rows: `_scratch/roadmap8-gaps.md`, "Look & motion".

## Decisions

Front end only: no API field, no event, no migration (0044 stays unused). Plain CSS keyframes and
Svelte, no animation library. Pure logic in `lib/motion.ts` with node tests. Every moment honours
`prefers-reduced-motion`: nothing moves, each becomes a plain fade (canvas: "every one becomes a plain
fade"). What the browser remembers to know "since you last looked" sits in localStorage: pure UI.

- **Zone flip** (`/turf`). The brain counts the map at the tick, so a flip is seen between two reads
  of `/api/v1/turf`: the page keeps each zone's state (Magma, Aqua, contested, nobody) in
  localStorage (`pppp.turf.seen`) and, on each read (load, the 60 s poll, and at once when a `flip`
  alert arrives), every zone now held by a side that was in another state last time flips. So a flip
  that happened overnight plays when you next open the map; the first visit only remembers.
  The zone's cells flash white and land in the winner's colour, rippling out from the zone's centre
  cell (`centreOf`, the closest thing to "the deciding action" the brain serves), then the winner's
  emblem (`/ui/<side>.png`) lands on the centre and the news types out letter by letter in a window
  line over the map, "Aqua took Littleroot Town!", with the ▼ cursor (several at once: the first and
  "and N more"). The line stays until closed or the next flip. Reduced motion: cells and emblem fade,
  the line shows whole.
- **Influence tick** (`lib/Odometer.svelte`). A number that rolls like an odometer when it changes:
  each digit is a 0–9 strip that slides to its digit (digit by digit, units keyed from the right),
  and a gain floats off once ("+3"). Gains that come while one still floats are bunched into it.
  Used where a side's influence is shown and refreshes: the zone page's "MAGMA x · AQUA y" (30 s
  poll) and /play's Here card, "Your share today: you of side" (reloads with every earning).
  No roll on the first value. Reduced motion: no slide, the gain fades in place.
- **Record broken** (`lib/RecordBroken.svelte`, in the shell). Records are personal bests that grow
  all the time (catches, Pokédex), so "broken" means: you just took #1 of a record. The shell reads
  your trainer card at start and every 5 minutes and compares each record's rank with what the browser
  saw last (`pppp.records.seen`); a record now at rank 1 that was not plays the moment, once: the
  stopwatch rattles, gold rays turn behind it, "NEW RECORD <value>" stamps down with the record's
  name, 3.4 s, over the page and never taking clicks. The first look only remembers.
  ponytail: a 5-minute poll, not a push; a live `record` message (and others' bubble, canvas "others
  get a bubble") when the brain says when a #1 changes hands.
- **Alerts bell** (shell, rail and phone top bar). The badge pops (150 ms, small overshoot) each time a
  live alert raises the count, not on the count read at connect. The bell swings only for a team
  alert that bubbles (`flip`: a zone your side lost; `help`: a teammate asks), never more than once a
  minute (`swings` in `lib/motion.ts`). There is no "team tab" yet, so the canvas's orange dot is left
  out.
- **Reaction float** (stain box, `lib/StainEntry.svelte`). When a face's count goes up (yours by tap,
  others' via the live ground), that face floats off its button: lands squashed, stretches, drifts up
  with a sway and fades, 2.6 s. Your own rides on your side's starter (Torchic for Magma, Mudkip for
  Aqua, the cartridge sprite the brain draws: `dexSprite(255|258)`); others' float bare, since the
  stain view does not say their side. The six faces stay v2's art: the Torchic/Mudkip face set of
  IconsDesk is ROM-derived art, not shipped.

## Out

- Rank change roll (needs rank history) and siege VS clash (sieges do not exist).
- Others' "record broken" bubble and an instant record moment (need a live push).
- Reactions on chat lines and notes (social spec Out), the Torchic/Mudkip face set.
- The bell's team tab and its dot.
