# UX chunk 2: the phone handheld

Spec: `docs/superpowers/specs/2026-12-08-ux-pass-design.md`, "Chunk 2". Boards: SlatePlayPhone,
SlatePlayLand, SlateChatPhone, SlateNotifyPhone (canvas page 17).

"Handheld" is one CSS condition: a coarse pointer and either under 768px wide (portrait) or under
501px tall (landscape). Desktop and tablets keep today's /play.

## Tasks

1. **Shared bits** (`src/lib/handheld.svelte.ts`): the media query string, and what /play lends the
   layout's menu (open it; sound and fullscreen while /play is mounted).
2. **Layout** (`src/routes/+layout.svelte`): on /play, handheld: a mini war bar in the slim top bar
   (menu, wordmark, war bar, side pill), no war strip, no bell; landscape: no rail, no top bar. The
   drawer shows Sound and Fullscreen when /play lent them. Alert bubbles sit over the top of the
   game, never over the pad columns.
3. **/play** (`src/routes/play/+page.svelte`): handheld is one `100dvh` screen: the game sized by
   container units (no JS), one info row (place + holder mark, nearby avatars and count, "Turf today
   N/M", the stream badge when there is one), the pad, then Chat (unread count) and FAST. The Here,
   Run and dock cards, the location bar, the monitor bar and the today counter on the game hide.
   Landscape: a three-column grid (d-pad column, game + info line, A/B column) with
   `env(safe-area-inset-*)`. Chat opens in a bottom-sheet `<dialog>` (like the Dex card); an alert's
   `?chat=` link opens it too.
4. **Bubbles**: toasts use the tested `stack()` (two at most, newest on top); chat edge bubbles and
   alert bubbles already cap at two.

## Tests

- No new pure logic beyond `stack()` (already tested): `npm run check && npm test`.
- Browser: 390×844 and 844×390 with touch emulation, plus 1440×900 desktop, screenshots under the
  session scratchpad.
