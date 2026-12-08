# PPPPv3 Look (8a): the canvas look on the screens that exist today

Date: 2026-12-07. Status: decisions approved by the user; this spec writes them down.

Roadmap item 8 ("look and polish") split in two: **8a** (this spec) dresses the screens that exist
today in the design canvas's look; later items bring the boards whose features do not exist yet
(chat, alerts, scoreboard, Dex, Club, Live, Settings and its 20 window frames). Source: the design
canvas (artifact `5df90726-a6f9-49b9-a82d-72120d422dcd`), boards Rail, DrawerPhone, SignIn(Phone),
Pick(Phone), PlayDesk, PlayPhone, Turf(Phone), ZoneDesk, ZoneStates, TeamDesk, EmptyStates,
MotionDesk, IconsDesk and AuditDesk. Where the canvas shows data the brain does not serve, the
screen leaves it out: no fake features, no placeholders that look like features.

## Decisions

- **Tokens** (app.css; today's Magma and Aqua are wrong and get fixed): background `#0D0E17`, text
  `#F3F1EA`, muted `#9EA3BF`, secondary `#B9BCD3`, surface `#161827`, rail `#090A12`, border
  `#2A2D45`, rules `#23263D`; Magma `#FF5A36` (tint `#FF8466`, shade `#C8361A`, deep `#2A0E0A`), Aqua
  `#22C7FF` (tint `#5FD6FF`, shade `#1592BD`, deep `#07202B`); contested gold `#F2C94C` (chips and
  frames) and Magma/Aqua stripes (map tiles); nobody `#3A3E5C`; ok `#5BE38A`; alert `#FF4D5E`. The
  Pib's side sets `--accent*` through `[data-side]`; neutral before a run.
- **Fonts** (Google Fonts, in app.html): Bungee for headings and the wordmark, Inter for body text,
  Silkscreen for labels of things the game counts (zone names, states, times), Pixelify Sans for
  game numbers. No uppercase eyebrows over headings.
- **Pixel window** `.win`: Emerald's window frame as a border image (24px, 16px on phones), light
  paper, your own row `#F8E8A8` with a ▶ cursor. AuditDesk rules: one window per screen, no cards in
  cards, no decorative blobs (ink only where it means territory), no slogans, at most one line under
  a heading.
- **Icons:** line icons (24 viewBox, stroke 1.8) for app navigation; 16px pixel art for game-world
  things (the side marks). The "no emoji" rule is dropped by the user's decision, but none are added.
- **Pixel assets** in `frontend/static/ui/`: `frame.png` (window frame), `magma.png`/`aqua.png`
  (32px emblems), `magma-sheet.png`/`aqua-sheet.png` (8-frame emblem sheets), `magma-16.png`/
  `aqua-16.png` (side marks). Sizes in whole multiples only. The Emerald title-screen screenshot is
  Nintendo art and is **not** shipped.
- **Motion:** fast in, slow out (`--in` 150 ms with a small overshoot, `--out` 400 ms ease-in).
  With `prefers-reduced-motion`, nothing moves: emblems stand still, entrances become plain fades.

## Shell

- Desktop: a 72px rail on the rail colour: the P3 tile in the accent, Play, Turf, Team, Admin (for
  admins), then at the bottom Sign out and the initials avatar ringed in the accent. Active item:
  accent tint on a 16% accent background.
- Phone (under 768px): a 56px top bar (menu button, wordmark, team pill) and a drawer (native
  `<dialog>`: Esc and the backdrop close it) with the profile block, the same links, Sign out and
  the version.
- The sign-in and pending pages stand alone, without the shell. The per-page "Home" links go.
- Later items get their slots when they exist (a `ponytail:` comment names them: Scores, Dex, Club,
  Live, Chat, Alerts, Settings); nothing empty is drawn now.

## Screens

- **Sign in (`/` signed out) and `/pending`:** the split Magma/Aqua background, our own console drawn
  in CSS with the two animated emblems on its screen, the wordmark, one line, the Google button
  (light pill) and the dev sign-in form when `devLogin` is on. The 52/48 bar is omitted: `/turf` needs
  a session, so signed out there is no data. Pending says one line and links back.
- **Signed-in `/`** redirects to `/play`, or to `/start` while the Pib has no run. The old hub's
  trainer progress moves into Play's side panel; the status footer goes (the drawer shows the version).
- **Start (`/start`):** two team panels (deep side colour, 128px animated emblem, strength and home
  bonus, Join button for Emerald) around a centre with the heading, one line, the three cartridges
  ("Always Magma", "You pick", "Always Aqua") and Start/Switch. All current rules stay: a closed side
  is greyed and its games disabled with the full text, a 409 reloads the picker (dropping the pick
  only when a side closed), choosing the run you already have is disabled. Success goes to `/play`.
  Phone: heading and cartridges, then the panels stacked, then the button.
- **Play (`/play`):** the screen in a GBA shell in the team colour (desktop draws a d-pad and A/B
  beside it), the side panel (380px; under the shell below 1280px) with the trainer card (badge ring),
  the 8 badge slots, Pokédex caught/seen, play time and the party, all from `progress()`. The phone pad
  becomes the team-colour pad of PlayPhone. Toasts become bubbles: side mark, points in Pixelify, a
  fuse burning down over 8 s, hover holds it. Overlays follow EmptyStates (one title, one line, one
  button). The today counter stays in the screen's corner. The `.screen` box keeps `position:
  relative` and its children's order (canvas, overlay, toasts, today): turf 2b adds a tint layer
  there. Without a run, Play sends the Pib to `/start`. Left out (no data or no feature): zone chip,
  sound, Fast 4x, Reset, Rank, Latest, Next up, chat.
- **Turf map (`/turf`):** "Who owns Hoenn?" with a Silkscreen line (week number from weeks played,
  countdown to the next count), the legend (with the home-ground dots), the 26×16 map with rounded
  tiles, empty cells in `#121427` and town labels (desktop only). Right column: the screen's window
  with Magma's share of claimed land and the bar, contested and untouched counts, weeks won, and
  "Fighting over" with "Magma by N"; then "How turf is won" and the all-zones list (for screen
  readers; the map is decorative).
- **Zone (`/turf/[zone]`):** breadcrumb with the home bonus, Bungee title, state chip (Magma, Aqua,
  gold for contested, plain for nobody); the share block framed in the state colour: percentages,
  points, bar, both sides' lines over the last days with the 45–55% band; "Top this week" bars with
  the captain; the live log in words ("beat a trainer"). A zone nobody touched shows 0% / 0% and
  "The first catch claims it." Left out: ping, defend, siege, forts, forecast.
- **Team (`/team`):** 96px emblem, side name, Pibs and games and strengths; Pixelify stats (share of
  claimed land, weeks won, handicap, next count); "Where Magma needs you" rows with the other side's
  colour bar; the roster in the screen's one window with the ▶ on your row, initials avatars with an
  active dot, strength bars. The weeks history chart is skipped (no endpoint).
- **Admin:** the tokens and the shell only.

## Out of scope

Everything the brain does not serve: live player counts, avatars of other teams, current zone,
Fast/Reset, chat, alerts, scoreboard, weekly history, species names and sprites (party shows `#n`
and the level), which badges (the first N light up). Settings and its frame picker are later.
