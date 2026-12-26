# UI that lives in Hoenn: one land, one move

Direction approved 2026-12-26 from the canvas https://claude.ai/artifact/VkGP9t6UsxGPzoBuzdNQrZ. Phones first,
the browser too. Frontend only.

The sign-in poster never ends: every screen is a place in Hoenn, not a page of cards.

## The move

- Screens are neighbours in menu order: Play, Nuzlocke, Turf, Team, Scores, Hall, Dex, Veterans, Alerts, Settings, Trainer. Going forward slides from the right; going back slides from the left.
- The next place slides in with the war seam (black, cream, the side's colour, black; torn) as its edge. The
  last one drifts the same way behind it, a third as far. Both are seen; nothing covers the screen.
- One time and one curve for all of it: 440 ms, `cubic-bezier(0.32, 0.02, 0.12, 1)`. No other entrance
  animation: a screen arrives whole.
- What belongs to the app stays put: the war bar, the desktop rail, the phone's tabs. The tab's cream marker
  slides in step. /play has no tabs, so they leave and come back in the same move.
- No move inside a place (/turf to a zone, /team to /team/watch), nor on sign-in, /start and admin, nor with
  reduced motion, nor when the phone's own back swipe already moved the page.
- The browser's View Transitions do it. A browser without them just changes screen.
- Rejected: a different effect per screen (ink, lid, grass, fog). It felt like six apps.
- Not now: swiping between screens (it fights the turf map and the gamepad).

## The look

- Poster parts for every screen: Dela Gothic One titles, cream `#fff8ee` with a black `#14090f` outline, tilted
  3 degrees; torn or slanted slabs in black and cream instead of rounded cards; the side's colour as the accent.
- Behind each screen, its place, from the game's own scenes; a host where they have something to react to.
- The phone's gamepad (`Pad.svelte`) stays as it is. No helper text.
- A window frame picked in Settings still works on `.win` and `.framed` panels.

## The shell

- Desktop: no permanent sidebar column; content uses the full width. A compact frosted-glass edge pill with staggered poster bars and a subtle team-accent stripe sits on the left edge at rest (no full-height vertical line). Hovering the left edge (or clicking the pill / opening the avatar menu) slides out the 268 px themed poster sidebar over the page with zero layout shift — matching the game's Dark/Light and Magma/Aqua theme with a two-layer accent torn right edge, slanted Dela Gothic One names paired with crisp icons, and the avatar at the bottom.
- The war bar lies over the rail and the page, edge to edge, on every screen, Turf too.
- Phones: the top bar replaces the hamburger button and brand wordmark with the Team emblem on the left (tapping it opens the torn-black poster menu with your host), the full Hoenn war bar across the middle, and the notification bell on the right — on `/play` too. Swiping left/right walks smoothly across all tabs (including `/play` and opening/closing the poster menu) without interfering with the D-pad, zoomed maps, or horizontal scrollers. On non-`/play` screens, More opens the same poster menu and the bottom tabs stay as they are.
- `ground` in `place.ts` gives each screen its zone. Its scene stands still behind the page. A screen with a
  ground wears the poster's look (`poster.css`); /play, /start and admin have none.
- Dark or Light, the place behind is dark. Slabs are black in Dark and cream in Light.

## Screens

- Team: the zones that need you as a list, the first one cream; on desktop your host stands beside it.
- Turf: "Hoenn", the two shares as its big numbers. The zone's panel is torn cream paper, on phones always
  there under the map (no sheet over the page any more). The heaviest zone that flips at the count says so on
  the map.
- Scores, phones: three podium blocks, then a slab a trainer, yours cream.
- Nuzlocke, phones: the last three fallen as gravestones, the party under them, then where you stand (cream while
  its catch is open), the map, and the map's key as four coloured counts.
- Dex: the caught count as a big number. Caught stands in light grass inside its tier's frame, seen is a shape in
  the dark, missing a question; each has its number, in the colour of the side that caught it first. An entry
  slides up.
- /play: only what lies round the handheld (tool bar, zone strip); the party tray stays, it shows levels and HP. `Pad.svelte` and `Casing.svelte` stay.

## Order

1. The move, the tabs, and Team's first look (`plans/2026-12-26-hoenn-ui-1-move-and-team.md`).
2. Everything else (`plans/2026-12-26-hoenn-ui-2-the-rest.md`).
