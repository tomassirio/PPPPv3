# Rookie mode

Roadmap 5 (helping novices) needs to know who is a novice. Rookie mode is that switch: a Pib is a
Rookie or Normal. What now? and battle advice (later specs) read it; this spec only stores it and
lets the Pib choose. Canvas: `ModePickDesk` ("Right after the side pick").

## Behaviour

- **Mode:** `rookie` or `normal`, or not chosen yet.
- **Pick screen** `/mode`, right after the side pick: "How do you want to start?", two cards, nothing
  preselected, button "Pick one" (disabled) becoming "Start as a Rookie" / "Start as Normal".
  Footer: "Change any time in Settings". Saving goes to `/play`.
  - Rookie: "What now? shows up when you are stuck, and battle advice beside the screen."
  - Normal: "Just the game. What now? and advice are in the menu if you want them."
- **Who sees it:** any signed-in Pib with no mode, on any page but `/`, `/pending`, `/start` and
  `/mode`, is sent to `/mode`. A Pib on `/mode` without a run is sent to `/start` first. Existing
  Pibs therefore pick once on their next visit; new Pibs pick right after their side.
- **Settings:** a "Play mode" section, the same two options as radios, saved on change.
- **Header:** a "Rookie" chip beside the side chip for Rookies. Normal shows nothing.
- **For now** the mode changes nothing else. No buddy offer, no suggestion from v2 data: how the
  pick is suggested is decided later and slots into `/mode`.

## Backend

- Migration `0023_pib_mode.sql`: `ALTER TABLE pibs ADD COLUMN IF NOT EXISTS mode text CHECK (mode IN ('rookie', 'normal'));`
  (NULL = not chosen).
- `pibs.Pib.Mode string` (`json:"mode"`, `""` when NULL, read with `coalesce(mode, '')`), in `cols`.
- `pibs.Service.SetMode(ctx, id, mode string) error`: `ErrBadMode` unless `rookie`/`normal`,
  `ErrNotFound` for no row.
- `PUT /api/v1/me/mode` `{"mode": "rookie"}`: 200 with the Pib; 400 for a bad mode; signed in.
  Handler in `pibs.Handlers` (beside the handle).
- `reset-world` keeps the mode (it is the Pib's, not the world's).

## Frontend

- `api.ts`: `Pib.mode: '' | 'rookie' | 'normal'`, `setMode(mode)`.
- `routes/mode/+page.svelte`: the pick screen.
- `+layout.svelte`: the redirect to `/mode`, the Rookie chip.
- `routes/+page.svelte`: home goes to `/start` (no run), `/mode` (no mode), else `/play`.
- `routes/start/+page.svelte`: after the side, `goto('/mode')`.
- `routes/settings/+page.svelte`: the Play mode section.

## Tests

- `pibs_test.go`: new Pib has `Mode == ""`; `SetMode` rookie then normal; bad mode is `ErrBadMode`;
  unknown id is `ErrNotFound`.
- Handler test: 200 for `rookie`, 400 for `"pro"` and for `{}`.
- Frontend: `npm run check`; the flow checked in a browser (sign in, pick side, pick mode, Settings
  flip, chip).
