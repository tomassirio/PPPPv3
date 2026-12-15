# Season flow: the war bar as a turf meter

The user: "The season bar should be animated like a flow going from one side to the other and should
be updated with an animation each time it gets points. Like Splatoon."

The bar is the pill on top of every page (desktop strip) and the slim bar in the phone top bar:
"SEASON 1 · STARTED DEC 14 · 5 DAYS LEFT | Magma 0% [bar] 0% Aqua | 17H 54M".

## What it showed, and why it never moved

The bar read `GET /api/v1/turf` every 60 s and drew `share`: the zone weight each side holds ÷ 82.
Holders change only at the daily tick, so the bar moved once a day, never when anyone earned points.
Nothing was pushed live.

## Decisions

- **Numbers: the live map share**, "the map if the tick ran now": every zone's points at the last
  tick × decay plus the ledger rows no tick counted yet, the holder rule the tick uses (`holder`,
  an empty zone nobody's, nothing carried over after a tick that emptied the map), weighed ÷ 82.
  It is exactly what the next tick will decide if nothing else is earned, so it is honest and it is
  where the season stands right now (the close tick takes this very number). `Map.live` beside
  `share`; `/turf` keeps showing the held share. The bar's tooltip says "if the tick ran now".
- **Live push, no new state.** The turf reader's live side effects (after the commit, live only, never
  on replay) note the side of each earning (reports and invasion wins) and each tick. The brain
  coalesces them: at most one broadcast per 2 s, `{"t":"turf","live":{magma,aqua},"sides":[...]}` to
  every live socket. One `LiveShare` (two small queries) per broadcast, not per earning. No event, no
  table, no migration: it is a view of state the events already hold.
- **Every earning splashes, the numbers roll when the share moves.** A side in `sides` makes its
  front surge toward the other side with a few droplets, even when the share did not change (most
  points do not flip a zone); a changed share moves the boundary with a fast-in, slow-out spring and
  the percentages roll on the existing `Odometer` (digit columns, as MotionDesk's influence tick).
- **The meter** (`WarBar.svelte`, used by the desktop pill and the phone bar): the track grows from
  6 px to 10 px (8 px on phones) so the liquid reads at a glance. Magma's ink comes in from the left,
  Aqua's from the right, the unclaimed middle stays the neutral track. Each front is a wavy edge
  (an SVG sine as a CSS mask, sliding vertically forever) and each fill carries faint diagonal
  streaks flowing toward the front. Both are `transform` animations on small layers: the compositor
  runs them, no layout or paint per frame. Where the two inks meet, Magma's wave lies over Aqua.
- **Cheap.** CSS only, no canvas, no JS per frame, no library. Paused (`animation-play-state`) while
  the tab is hidden. Measured in Chrome (see the report).
- **Reduced motion**: no waves, streaks, splash or roll; the fill and numbers just change.

## Out

- `/turf`'s own bars and the /play cards (another slice), the tour (another slice).
- A live push of the zone points themselves (the zone pages keep their polls).
