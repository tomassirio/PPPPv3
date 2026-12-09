# UX chunk 4: alerts that act

Spec: `docs/superpowers/specs/2026-12-08-ux-pass-design.md`, "Chunk 4". Boards: SlateNotifyDesk,
SlateNotifyPhone (canvas page 17).

Backend: nothing. `GET /api/v1/alerts?before=<id>` and `GET /api/v1/chat?…&before=<id>` already page
by id (tested in `alerts_test.go`, `read_test.go`); ids only grow, so a page never repeats or skips
when new rows arrive.

## 1. Bubble words and the one stack (`lib/alerts.ts`, tests in `alerts.test.ts`)

- `card(a)`: an alert as a bubble or row: title, one line, one action label, a side for the mark.
  DM "ANA: hi" → "DM from ANA" / "“hi”" / Reply; mention → "CAMI mentioned you in Team" / the
  quote / Reply; flip → the text / "Your side held it until the tick." / Open zone, side of the side
  named; stain → the text, no action.
- `group(at, now)`: Now (under an hour), Today (since local midnight), Earlier.
- `stack`: one list for every bubble on screen, two at most; a points toast only replaces another
  points toast, so earnings never push an alert off.
- `lineHref(l, me)`: a chat edge bubble's Reply link (`/play?chat=…`).

## 2. One bubble, everywhere (`live.svelte.ts`, `AlertBubbles.svelte`, `Bubbles.svelte`, `/play`)

- `live.bubbles` holds every bubble (alerts, titles, server firsts, points toasts, chat edge
  bubbles): two on screen in total. `live.bubble(b)` adds, `live.drop(key)` removes, a `del` drops a
  line's bubble. DMs and mentions on /play are the chat's edge bubbles (as before), filtered at add.
- AlertBubbles: the board's bubble: side mark, title, line, × dismiss, one action, 8 s fuse along the
  bottom (CSS; paused on hover and focus-within; its `animationend` drops it, so no JS timers). Top
  right on desktop; on a handheld, over the top of the game, never the pad.
- Points toasts and edge bubbles keep their place over the game on /play, read from the same list
  (edge bubbles gain a Reply link); leaving /play drops them.

## 3. /alerts and empty states (`routes/alerts`, `lib/Empty.svelte`, team, dex, trainer)

- Rows grouped Now / Today / Earlier: unread dot, side mark, title, line, time, one action link.
  "Load older" pages by the last id (rows deduped by id).
- `Empty.svelte`: icon, title, one line, one button. Alerts (no alerts), Team (no run: Start a run),
  Dex (filter empty: Show all), trainer card (404: Back to Play).

## 4. Chat: scrollback and the line menu (`lib/Chat.svelte`)

- An IntersectionObserver on the "Load older" button at the top of the lines loads the next page
  when it scrolls into view (desktop card and phone sheet alike); the button stays for keyboards.
  One request at a time.
- Delete moves into a menu: a "⋯" button on hover or focus (fine pointer), a long press (500 ms) on
  touch. Escape or a click outside closes it; opening focuses its item.

## Verify

`go test` unchanged backend; `npm run check && npm test`; browser at 1440×900 and 390×844 touch.
