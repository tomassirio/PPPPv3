# War bar moments: the top bar takes sides

The war bar in the top bar is the game's main indicator, and it does not know whose side you are on. A gain
should feel great and a loss bleak, told apart without reading a number: gains are fast, bright and loud, losses
slow, dark and quiet.

Only the main bar changes, and the Turf page's header bar, which is the same number. The zone, team, report and
host bars stay as they are.

## The bar

Two versions came first: the small bar with effects round it (still a small bar), then photo-like lava and sea
(cool, but from another game). This one keeps the size and the physics and draws them in the site's own ink:
WarBar's coral and sky with its stripes, in five flat tones that step into each other through a Game Boy checker,
and the turf map's square pixels and pale borders at the fronts. Land nobody holds is the map's dotted dark; where the inks meet is WarBar's gold spark.

- **Desktop**: one tall rounded bar in the top strip, as wide as the page's cards. Percentages and emblems inside
  its ends, the season and the countdown on dark name tags like the map's. The strip is as tall as it was.
- **Numbers** on every main bar: the site's pixel font, white with a hard dark edge (team tints on the bezel's
  plates), at 24px on desktop and 16px on phones, where the font is sharp.
- **Turf page**: the header's bar, thicker, same ink and moments; your colour washes over the header on a gain and
  its light goes out on a loss. The marks of what is held now stay.
- **Phone upright**: the desktop's bar in small, on every page: 22px tall between the menu and the emblem, the
  percentages inside its ends, the change flying along it, the lens over its middle in fullscreen. A Rookie's bar
  shares the row with the chip and stays small, its numbers beside it.
- **Landscape /play**: the whole bezel round the screen is the bar, the front running behind the game. The game
  keeps its size; what the bezel says stands on dark plates, the percentages either side of the logo.
- Other landscape screens keep the small bar in their top bar, with the same ink.

## When

Points come often and rarely move the bar; a zone changing hands in the live count moves it. So:

- **Points, same percentages**: that side's front laps forward and back, nothing more.
- **The bar moves**: a moment, judged by your side's margin (yours minus theirs, whole percents). Up is a gain,
  down is a loss. So Aqua taking unheld land is a loss for Magma, though Magma's own number stays.
- **The lead**: a gain that takes your margin above 0 from 0 or less, or a loss that takes it below 0 from 0 or
  more, plays the big version.

The first read only remembers. A hidden tab keeps its old numbers and plays one moment for the whole change when
it is seen again. A move during a moment restarts it with the new change. No side yet (or signed out): no moments.
Admin → War preview plays them too, which is how to see them locally.

## Gain (about 1.5 s)

Your ink draws back for 0.2 s, then slams past the mark and settles on a spring. The front flashes white, square sparks fly
at the other side, a band of light runs back through your ink, and the whole strip shakes once. Your number
punches up and `+2` leaps along the bar. Your colour spills under the strip; in landscape it lights the shell round
the bezel (hot gold or ice white, as a Magma shell is Magma orange). Upright phones: a ring bursts from the lens.
Taking the lead: further, brighter, and a second band.

## Loss (about 2.5 s)

The colour drains out of your ink, its stripes stop, and the front crawls back with no overshoot. Your number
sinks and greys, `−2` falls off it, and the light round the bar goes out. The other side gets no show. Losing the
lead also puts the lens out for a moment. Your ink stays half cold, breathing, for 20 seconds or until your next gain.

The number that flies is your own change, on your side. When yours did not change, it is theirs, on their side.

## At rest

The ink flows towards the front, and the leading side's burns brighter.

## Limits

- Nothing covers the game: the wash sits behind the top bar's content, at most 110px deep, takes no clicks and
  stays under the console.
- No sound and no vibration: the game's own sound is playing.
- One small WebGL canvas per bar on screen: 30 frames a second at rest, all of them in a moment, none in a hidden
  tab or a hidden layout. Without WebGL it is the plain `WarBar`.
- Reduced motion: colour only. The number fades in and out in place, a gain brightens your side, a loss dims it.
- Screen readers: nothing new; the link's label already carries the percentages.

## Code

- `motion.ts` `warMoment(before, after, side)`: null, or `{ kind: 'gain' | 'loss', lead, delta, on }`. Pure, with
  tests: gain, loss, unheld land taken by them, lead both ways, from a tie, no change.
- `war.svelte.ts`: the percentages and the moment playing, for the layout and /play alike.
- `WarInk.svelte` and `warInk.ts`: the canvas, its springs and its shader. `WarNum.svelte`: a side's number.
- `+layout.svelte`, `play/+page.svelte` and `turf/+page.svelte` place them. `WarBar.svelte` is untouched.
- No backend change: the push already carries both shares.

Checks: the unit tests, `npm run check`, and screenshots of gain, loss and both lead changes at desktop, phone
upright and phone on its side (924x412 and 667x375), with and without reduced motion.
