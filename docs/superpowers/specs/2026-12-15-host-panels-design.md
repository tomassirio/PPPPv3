# Host panels everywhere

The user: "Can you give the same format to the notifications and panels and dialogues as the daily
reports?" The daily report's format is `HostDialogue.svelte`: a dark panel with a host-tinted border
and top glow, a header (label, chips, topic chip, Skip), Cinder (Magma) and Reef (Aqua) as portrait
cards, a speech bubble pointing at the speaker with chip-highlighted kinetic text, Back / Next and the
primary action.

## Inventory

| Surface | Where | Class | What changes |
| --- | --- | --- | --- |
| Bubbles: alerts (flip, help, mentor, achievement, champion, stain, dm, mention) | `AlertBubbles` via `live.bubble` | A | `HostCard` toast |
| Bubbles: new title, server first (dex), points, chat line, gift (report rewards, mentor, Konami) | same | A | `HostCard` toast |
| Record broken | `RecordBroken` | A | the stamp stays; the host says it in a toast (`record` bubble) with Open card |
| Invasion prompt (you were invaded / waiting) | `LinkPanel` `.inv-banner` | A | `HostCard` with Accept / Decline |
| What now? | `WhatNow` | A | `HostCard` inline: the host says the next step |
| Game over page | `routes/gameover` | A | `HostCard` opens it: the host's line with how far the run got |
| Game over moment, invasion VS intro | `GameOver`, `InvasionIntro` | kept | cinematics over the game screen, a few seconds, no text to voice; their own look |
| Confirm | `Confirm` | B | panel chrome |
| Cable Club dialog | `LinkPanel` dialog | B | panel chrome |
| Note composer | `Composer` | B | panel chrome |
| Chat sheet (phone) | `routes/play` | B | panel chrome |
| Species card (phone sheet) | `routes/dex` | kept | the card is its own tier frame (cards slice); a second frame round it would be card-in-card |
| Battle advice | `BattleAdvice` | B | panel chrome (inline) |
| Daily report, welcome, tour, tier-up | `Report`, `HostScene`, `Tour` | out | already the format; tier-up is PR #81 |
| Menu drawer, settings sections, What's new | layout, settings | out | navigation and page sections, not panels that pop up |

## Decisions

- One shared compact variant, `HostCard.svelte`: the report's panel shrunk to one host. A portrait
  card (lit, tilted, the host's colour), the speech bubble pointing at it with the host's name, a
  topic chip, the line typed out as `KineticText` (the report's chips: sides, numbers, `n×` items,
  Lv), an optional small print line, the caller's actions, an optional dismiss ×. Tour's card is the
  same look and stays as it is (out of scope).
- Toasts keep everything they did: two at most, newest on top, the 8 s fuse that hover and focus
  hold, `aria-live="polite"`, `role="status"`, × and the action. The fuse is in the host's colour.
- Who speaks: the viewer's side's host (Cinder for Magma, Reef for Aqua); before a run, a toast's own
  side, else Cinder. The mood follows the news: a lost zone salty, a gift or a record hyped, a chat
  line happy, a call for help shocked.
- Lines in the hosts' voice: `hostline.ts` (pure, tested) builds each toast's line from its card: the
  news itself first (the title, untouched, so nothing is lost), then the host's short tag, one per
  kind per host (Cinder hot-headed, Reef laid back, as in the report). The card's line stays as the
  small print under the bubble.
- Toasts type fast and say nothing: no voice blips (they arrive unasked, and the browser blocks audio
  without a gesture anyway). Reduced motion shows the whole line at once and drops the entrance.
- Record broken: the stamp still plays over the page; the host's toast says it at the same time
  ("NEW RECORD …") with Open card, so the record is readable after the stamp fades.
- B chrome: global classes in `app.css`, `.hp-dialog` (panel, host-tinted border and top glow in the
  viewer's `--accent`, the report's shadow, the blurred backdrop) and `.hp-chip` (the report's topic
  chip). Each dialog keeps its markup, focus and Esc; only its frame and header chip change.
- Phones (390 px): toasts take the width under the top bar as before; the portrait shrinks to 44 px.
- Dialogs mounted outside the shell (Confirm) take the viewer's side from `live.hello` for their
  colour; before a run the frame is gold, as the rest of the app.
- The game over page loses its plain lead line: the host's line says the same and more.
- No backend change, no events, no migration: presentation only.

## Out

- Voicing the cinematics (game over, invasion VS): they are motion, not words.
- The tier-up moment (PR #81), the report, the welcome and the tour.
