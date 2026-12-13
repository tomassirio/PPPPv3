# Rookie mode

Roadmap 5 (helping novices) needs to know who is a novice. Rookie mode is that switch: a Pib is a
Rookie, Experienced or Ultra Super Omega Archi Big-D Never Taxi Trainer (Nuzlocke). What now? and
battle advice (later specs) read it; this spec only stores it and lets the Pib choose. Canvas: `ModePickDesk` ("Right after the side pick").

## Behaviour

- **Mode:** `rookie`, `experienced` or `nuzlocke`, or not chosen yet.
- **Pick screen** `/mode`, right after the side pick: "How do you want to start?", two cards, nothing
  three cards, nothing preselected, button "Pick one" (disabled) becoming "Start as a Rookie" /
  "Start as Experienced" / "Start as a Never Taxi Trainer". Copy lives in `#lib/modes.ts`.
  Footer: "Later you can step down in Settings (Never Taxi to Experienced to Rookie), never up."
  Saving goes to `/play`.
  - Rookie: "What now? shows up when you are stuck, and battle advice beside the screen."
  - Experienced: "Just the game. What now? and advice are in the menu if you want them."
  - Ultra Super Omega Archi Big-D Never Taxi Trainer: "Nuzlocke: one catch per route, and a Pokémon
    that faints is gone for good. Fly, legendaries and mythicals are fine. The rules arrive soon;
    until then it plays like Experienced."
- **Who sees it:** any signed-in Pib with no mode, on any page but `/`, `/pending`, `/start` and
  `/mode`, is sent to `/mode`. A Pib on `/mode` without a run is sent to `/start` first. Existing
  Pibs therefore pick once on their next visit; new Pibs pick right after their side.
- **Down only:** the first pick is free; after it a Pib only steps down, Nuzlocke to Experienced to
  Rookie (skipping one is fine), never up. Someone with a full bag can't start a Nuzlocke.
- **Settings:** a "Play mode" section, the three modes as radios (higher ones disabled), saved on change.
- **Header:** a "Rookie" chip beside the side chip for Rookies. The other modes show nothing.
- **For now** the mode changes nothing else. No buddy offer, no suggestion from v2 data: how the
  pick is suggested is decided later and slots into `/mode`.

## Rates (decided 2026-12-12)

Each mode multiplies what a Pib earns, at the moment it is earned (a later step down does not
rewrite old rows). Rookies earn the same Points as Experienced Pibs; the difference is their weight
in the turf war (changed 2026-12-12):

| Mode | Turf | Points |
|---|---|---|
| Rookie | ×0.75 | ×1.0 |
| Experienced, and no mode yet | ×1.0 | ×1.0 |
| Nuzlocke (Never Taxi) | ×1.6 | ×1.6 |

After the game clear the rates follow the mode the game was cleared in (2026-12-13, see
`2026-12-13-nuzlocke-design.md`): Never Taxi ×1.6 turf, ×1 Points; Experienced ×1.2, ×1; a Rookie
becomes Experienced at ×1, ×1.

- **Turf points** (`pibs.Rate`): the rate joins the existing multiplier (home ground × side
  handicap) on every `turf_points` row, so it shows in the stored `multiplier`. Caps stay on
  `base`, unchanged.
- **Points** (`trainer_points`, `pibs.PointsRate`): stored `points = round(base × rate)`, at least
  1. Caps (repeat catches, berries, Emerald's Tower and Frontier) count the unscaled value, a new
  `base` column, so a rate never changes how many awards a cap allows. ponytail: 1-point awards
  round to 2 for Never Taxi; fine while awards are mostly 5 and up.
- **Trainer Score:** never. It measures the run (0–1000, capped); a Rookie Champion reads as one.
- **Shown:** on each `/mode` card as two tiles (Turf weight, Points; below ×1 muted, above in the side colour), in Settings as "Turf ×0.75 · Points ×1".
- On phones the `/mode` cards are one full-width panel each, swiped sideways one at a time (CSS scroll snap), dots below.

## Backend

- Migration `0023_pib_mode.sql`: `ALTER TABLE pibs ADD COLUMN IF NOT EXISTS mode text CHECK (mode IN ('rookie', 'experienced', 'nuzlocke'));`
  (NULL = not chosen).
- `pibs.Pib.Mode string` (`json:"mode"`, `""` when NULL, read with `coalesce(mode, '')`), in `cols`.
- `pibs.Service.SetMode(ctx, id, mode string) error`: `ErrBadMode` unless one of the three,
  `ErrNotFound` for no row.
- `PUT /api/v1/me/mode` `{"mode": "rookie"}`: 200 with the Pib; 400 for a bad mode; 409
  (`ErrModeUp`) for a step up; signed in.
  Handler in `pibs.Handlers` (beside the handle).
- `reset-world` keeps the mode (it is the Pib's, not the world's).

## Frontend

- `api.ts`: `Pib.mode: '' | Mode`, `Mode = 'rookie' | 'experienced' | 'nuzlocke'`, `setMode(mode)`.
- `routes/mode/+page.svelte`: the pick screen.
- `+layout.svelte`: the redirect to `/mode`, the Rookie chip.
- `routes/+page.svelte`: home goes to `/start` (no run), `/mode` (no mode), else `/play`.
- `routes/start/+page.svelte`: after the side, `goto('/mode')`.
- `routes/settings/+page.svelte`: the Play mode section.

## Tests

- `pibs_test.go`: new Pib has `Mode == ""`; `SetMode` to each of the three; bad mode is `ErrBadMode`;
  unknown id is `ErrNotFound`.
- Handler test: 200 for `rookie`, 400 for `"pro"` and for `{}`.
- Frontend: `npm run check`; the flow checked in a browser (sign in, pick side, pick mode, Settings
  flip, chip).

## Later (own specs)

- **Nuzlocke rules:** how the game enforces them: one catch per area, fainted is gone. Fly is
  allowed, and legendaries and mythicals may always be caught.
- **Gifts to Rookies:** teammates give their side's Rookies gifts that make them stronger, so a
  side gains from strong Rookies who keep playing. Built as mentors: `2026-12-12-gifts-design.md`.
