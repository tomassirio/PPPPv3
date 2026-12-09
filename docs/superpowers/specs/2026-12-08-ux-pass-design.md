# UX pass: fix, handheld, one number, alerts that act

Source: the as-built review of 2026-12-08 (canvas page "16 · As built — 2026-12-08") and the slate
boards on canvas page "17 · Slate specs — 2026-12-08" (https://claude.ai/artifact/Cc3PR8sQZWcbLYVzpLdGFN).
Four shippable chunks, built and merged in order.

## Decisions

- **The build owns the look** (#30 slate tokens, Inter, Silkscreen labels at 12px or more). **The
  canvas owns the phone flows**: the slate boards on page 17 are the spec for chunks 2–4.
- **One number.** Trainer Score (0–1000, title, grade) is the rank and the big number everywhere
  (the /play dock, the scoreboard's default sort, the trainer card). Points show small beside it as
  "+N this week" and break ties, as the ranking already does.
- Side colour only through `data-side` and `--accent`. The global `.magma`/`.aqua` classes go.
- Paging: "Load older" (cursor) on Alerts, the trainer card's Recent points, the zone Live feed and
  chat scrollback. The Scoreboard uses "Jump to me" instead; the Dex uses dense tiles and jump links.
  Admin people and consoles get search, then paging past 30 rows.

## Chunk 1: fix what is broken (S)

- GroundBox (the note on the game): readable (paper `#f8f8f8`, ink `#202020`, border `#404858`),
  height capped at a quarter of the game screen.
- The ten class-based side uses (`+layout.svelte` chip, `play` tint and rows, `turf`, `turf/[zone]`,
  `Ghosts.svelte`) move to `data-side`; delete `.magma`, `.aqua`, `.chip.magma`, `.chip.aqua` from
  `app.css`. Grade chips take the row's side, not the viewer's.
- Mention alerts carry the message text and link to the line; DM alerts link to the conversation.
- Admin consoles and people tables scroll horizontally on phones; Restart reachable.
- Phone Settings order: Shell, Sound, You (handle, email, go dark), Alerts; the keyboard section only
  with a fine pointer (`@media (pointer: fine)`), the controller line inside it.
- Dex: "Seen" counts seen or caught (seen includes caught); the card header on one line,
  "#252 · H001"; the side race is labelled "caught, by side".
- LIVE shows only when the stream is reconnecting or stale.

## Chunk 2: the phone handheld (M)

Board specs: SlatePlayPhone, SlatePlayLand, SlateChatPhone, SlateNotifyPhone.

- On a coarse pointer under 768px wide, /play is one screen (`100dvh`, never JS): slim top bar
  (menu, wordmark, mini war bar, side pill; replaces the separate war strip and location bar), the
  game, one info row (place, nearby, "Turf today 39/60"), the pad. The Turf, Run and Scoreboard
  cards leave /play on phones.
- On the pad: Chat with the unread count (opens chat in a bottom-sheet `<dialog>`, like the Dex
  card) and FAST. Sound and Fullscreen move to the menu.
- Landscape on touch: game in the middle, d-pad column left, A/B column right, no rail, no war
  strip; `env(safe-area-inset-*)` on both columns.
- Bubbles over the top of the game, never over the pad; at most two at once.

## Chunk 3: one number and better pages (M–L)

- **/play desktop**: the left column under the key bar holds the party (six Pokémon: sprite, name,
  level, HP); the empty party boxes in the middle column go. The Turf card becomes "Here": the zone
  you stand in (holder, split, your share today, what earns points here) plus the nearest zone at
  risk, with a link to the map. The run card: Score big with title, "+N this week" small, and the
  next title target ("Bug Catcher at 100 · 100 to go"). The war score shows only in the top strip.
  "39 of 60 today" leaves the game screen for the info row. The key legend shows for the first five
  sessions, then behind `?`.
- **Scoreboard**: default sort Score; Score big, "+N this week" small; podium half as tall on desktop;
  on phones the compact list (SlateScorePhone) with a sticky "You: #12 · 19 to #11" row; Party column
  shows six small sprites; "Where" folds under the name; the "Play time" sort goes.
- **Trainer card**: Score big with "+N this week" beside it; four stat tiles (Badges, Dex, Turf,
  Week); under the score bar the next title and the two parts with the most left to win, each with
  one concrete hint; Party and Badges side by side on desktop (tabs only on phones); Recent points
  grouped by day with "Load older".
- **Dex**: sprite-only tiles (about 13 columns on desktop, 6 on phones), number on hover or focus,
  name in the card; one label rule (caught: sprite; seen: silhouette; unknown: number); jump links by
  range (001–050, 051–100, …).
- **Team**: "Where Aqua needs you" never empty (contested against us, else the three zones closest
  to flipping, else the nearest unclaimed); a team activity feed and a short team-chat preview fill
  the left; this week's MVP; roster rows show points this week in the side colour, an online dot
  and the zone (hidden for dark Pibs). "×1.00 your points count" shows only when it is not 1.00.
- **Turf**: under the map "Your week" (what you added, zones you tipped, a sparkline); "All zones" a
  real table (zone, holder, split, trend, contested first; filter land / sea / near me); the legend
  only Magma / Aqua / Contested / Nobody, the multipliers and weather move into "How turf is won".
- **Zone**: "Your share here this week", "Earns here" (catch +1, trainer +2, badge +10), the Live
  feed gets "Load older".
- **Settings desktop**: left column keyboard (with the controller line) and sound; right column
  handle, email, go dark; the shell picker collapsed on desktop.
- **Rail**: Sign out moves into the avatar menu.

## Chunk 4: alerts that act (S–M)

Board specs: SlateNotifyDesk, SlateNotifyPhone.

- Bubble: side mark, title, one line, one action, 8 s fuse that holds on hover or focus, at most
  two on screen.
- /alerts grouped Now / Today / Earlier; every row links to its thing; "Load older" paging.
- Empty states (Team, Alerts, Dex filters, trainer card): title, one line, one button.
- Chat scrollback loads older lines on scroll up.
- Admin delete on chat lines behind a hover or long-press menu, not a × on every line.

## Out

Club and Live (reserved rail slots), and the later roadmap boards. No backend change beyond what
paging, mention text and "Here"/"Your week" need.
