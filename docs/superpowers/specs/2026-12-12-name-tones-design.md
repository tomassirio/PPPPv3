# Name tones

Every player's name gets its own tone of their side's colour: reds for Magma, blues for Aqua. No two
players on a side share one, and a player keeps theirs for the whole playthrough. Decided with the
user 2026-12-12 (screenshots: the scoreboard and team chat, where every Magma name was the same red).

## Assignment

- Migration `0025_run_tone.sql`: `ALTER TABLE runs ADD COLUMN IF NOT EXISTS tone smallint;`, a
  backfill giving every active run the next free number per side in `started_at, id` order, then
  `CREATE UNIQUE INDEX IF NOT EXISTS runs_side_tone ON runs (side, tone) WHERE active;`.
- `runs.Start` sets the tone in the same INSERT: the lowest number from 0 not used by an active run
  of that side (`SELECT min(n) FROM generate_series(0, 1000) n WHERE NOT EXISTS (...)`). Two Pibs
  picking a side at once: the unique index refuses one; `Start` retries once.
- The tone stays with the run, so it lasts the playthrough. A world reset deletes runs: everyone gets
  a new tone when they pick a side again.
- `runs.Run.Tone int` (JSON `tone`).

## Palette

`frontend/src/lib/tones.ts` `tone(side, n): string`, an `oklch()` colour:

- Magma hues from about 15 (crimson) to 45 (red-orange), Aqua from about 195 (cyan) to 255 (deep
  blue); n walks the range by the golden ratio so neighbours differ, with lightness stepping between
  0.70 and 0.82 and chroma about 0.15, all readable on the dark background.
- A unit test: the first 24 tones per side are pairwise different strings, and every hue stays in its
  side's range.

## Delivery

- `GET /api/v1/tones` (signed in): `[{pib, handle, name, side, tone}]` for every active run.
- The live socket broadcasts `{"t":"tone", pib, handle, name, side, tone}` when a run starts.
- `frontend/src/lib/tones.svelte.ts`: loads the list once after sign-in, applies `tone` messages, and
  `inkOf({pib?, handle?, name?, side})` returns the colour (by pib, else handle, else name), or
  nothing, so the element keeps today's side colour.
- Every place a player's name is coloured by side today (`.ink[data-side]` on a name, the scoreboard
  rows, chat, activity, team, watch, turf zone pages, dex and hall lists, the link panel) sets
  `style:color={inkOf(...)}`. Side words ("Magma", "Aqua") and holders keep the side colour.
- Your own name uses your tone too.
