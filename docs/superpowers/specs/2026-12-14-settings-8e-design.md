# Settings and look (8e) and small gags (8f)

Date: 2026-12-14. Status: approved slice (roadmap 8); details decided here. Canvas boards: SettingsDesk,
SlateSettingsPhone ("4 · Alerts"), FeaturesDesk "More" (gags).

## Decisions

- **Where each setting lives.** A setting that suits a screen or a controller lives in the browser
  (`prefs.ts`, localStorage, no event): window frame, theme, keys, gamepad buttons, shell, sound. A
  setting other people see or the brain acts on is the Pib's, an `ev:player` event applied by the
  `pibs` reader: the avatar (`avatar`) and the alert kinds turned off (`alerts_off`). Migration 0046
  adds both columns to `pibs` and to `genesis_pibs` (default: nobody had them before the first event),
  and `pibs.Reset` restores them from genesis like the other columns.
- **Window frames come from the cartridge.** `frontend/static/ui/frame.png` was Emerald's frame 13
  (the canvas blob, cut from the game: Nintendo art in git) and nothing used it any more (the `.win`
  card lost its frame after 8a). It is deleted. `gen3.Frames` finds the frames' table in any revision
  by its shape (20 `{tiles, palette}` pointer pairs at a fixed step: Emerald `sWindowFrames`, R/S
  `gUnknown_083761F0`) and draws each as a 24x24 picture (3x3 4bpp tiles); the brain serves
  `GET /api/v1/frames/{n}` as a PNG from the newest cartridge (Emerald first), cached in memory, never
  on disk (`app.cartArt`, which the region map now uses too). 404 without a cartridge: Settings then
  says the frames appear once one is uploaded. `TestFramesROMs` checks all three games.
- **Frame default is None** (today's plain card). A picked frame dresses every `.win` (`data-frame` on
  `<html>`, `--frame`): the frame at 3x (2x on phones) with its paper middle as the fill, so dark ink
  inside. Without the picture a plain thick border stands in.
- **Theme: Auto, Light, Dark; default Dark** (the look everyone has now; Auto follows the system).
  Light is the same token set on paper (`:root[data-theme='light']` in app.css). `app.html` sets the
  theme before the first paint; `Look.svelte` (in the layout) applies theme and frame at load, on a
  system change (Auto) and when another tab saves.
  ponytail: components with hard-coded dark colours keep them in Light; move them to tokens as they show.
- **What's new**: `frontend/src/lib/whatsnew.ts`, a dated list of player-visible changes, newest
  first, edited in the PR that ships something a player notices. Settings shows the running version
  (`/api/v1/status`), the newest entry with a New pill until seen in this browser, older ones behind
  "Earlier". Dates, not versions: the version tag is made by CI after merge.
- **Alert toggles per kind**: zones lost, mentions, DMs, a pupil's call for help, mentor gifts,
  achievements, stain reactions (Champion is once a run: always on). `alerts.Add` is the one place
  every alert goes through: a kind the Pib turned off is neither stored, pushed nor mailed.
  `PUT /api/v1/me/alerts {"off": [...]}`. The email digest toggle stays as it was.
- **Pad rebinding**: `prefs.padmap`, a Standard Gamepad button per GBA button (default: the fixed
  mapping before); pick a row and press a pad button; buttons swap like keys. The left stick always
  moves.
- **Traitor title**: a Pib with the Defector tag (`defected_at`) wears "Traitor" before their title on
  the scoreboard and the trainer card (`score.Row.Traitor`). Derived, no state.
- **Konami code**: ↑↑↓↓←→←→ B A anywhere while signed in (B and A: the letters or the Pib's B/A keys)
  posts `POST /api/v1/konami`: one Rare Candy into the PC through the gifts queue, once per Pib ever.
  An `ev:player` `konami` event applied by the `report` reader into `konami` (migration 0045, with its
  genesis copy) and `gifts`; a second one 409s ("Nice try"), no run 404s. reset-world empties it.
- **Spinda avatar**: the avatar `spinda` makes the Pib's `picture` (in `pibs` cols, so every page that
  shows a picture) `/api/v1/spinda/<8 hex>.svg`, the hex from md5 of the Pib's permanent uuid. The SVG
  is our own drawing; like the game, its four spots move by the personality's nibbles. Sign-in no
  longer overwrites the picture of a Pib with a Spinda.
- The whole-system replay test covers `avatar`, `alerts_off` and `konami`.

## Settings layout

Each 8e section is a component the page only places (merges with 8c's "Show the tour again"):
`LookPanel`, `PadPanel`, `AlertKinds` (inside Alerts), `AvatarPick` (inside You), `WhatsNew`. Desktop:
keyboard, controller, sound, look left; you, go dark, mode, alerts, shell, what's new right. Phones:
shell, sound and look, you, alerts, controller, what's new.

## Out

Trainer colour, prayer chime, turf paint toggle, terminal sign-in, quick-chat keys (no feature
behind them); rebinding Fast on a pad; contest roasts, declassified chat (8f's larger gags).
