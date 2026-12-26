# UI that lives in Hoenn: one land, one move

Direction approved 2026-12-26 from the canvas https://claude.ai/artifact/VkGP9t6UsxGPzoBuzdNQrZ. Phones first,
the browser too. Frontend only.

The sign-in poster never ends: every screen is a place in Hoenn, not a page of cards.

## The move

- Screens are neighbours, left to right as the tabs lie: Play, Nuzlocke, Turf, Team, Scores, Dex, then Hall,
  Veterans, Alerts, Settings, Trainer. Going right, the next one comes from the right; going back, from the left.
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

## Order

One plan and one PR each; each needs a go on the phone before the next.

1. The move, the tabs, and Team as the first screen (`plans/2026-12-26-hoenn-ui-1-move-and-team.md`).
2. Turf and Scores. 3. Nuzlocke and Dex (an entry slides up over the Dex). 4. Around the gamepad on /play.
5. The menu (More becomes the big slanted list), then Hall, Alerts, Settings, Trainer.
