# Trainer tiers: cut gems and the tier-up moment

The Trainer Score's grade (F..S+, `score.Title`) shows today as a letter after the title ("Aqua Ace
Trainer · D"). This slice makes the grade a cut gem everywhere and plays a moment when a Pib's own
grade goes up. Mockup the user approved: https://claude.ai/artifact/4MnD9gKDU8rQdW56T3ZmDa (its CSS,
SVG and keyframes are the source; copied to `_scratch/gx/tiers/mock/`).

## Decisions

- **Since 2026-12-28** the gems are stickers in the look of the hosts' show: an outline of its own per grade, ink line,
  flat stone colour, poster letter; the tier-up is a full-screen show (`HostShow`), S+ on a ground of its own. The
  points on the octagon and on the panel below are how it was.
- **Gems** (`frontend/src/lib/TierGem.svelte`, `grade`, `size` 16-96): the mockup's octagon brilliant,
  eight facets lit from the top left, a table, the letter. F quartz, E emerald, D sapphire, C amethyst,
  B diamond, A topaz, S ruby, S+ the "a · Brilliant" option: white-ice diamond in a thick gold bezel,
  dark slate S with a small raised +, prismatic fire flashing facet to facet. No medals.
- **Small sizes**: under 24 px the gem drops the inner table line, the twinkle and the embossed shadow
  letter and draws a bigger letter, so a 16 px gem still reads.
- **Idle motion** only on S (a twinkle) and S+ (the fire), only at 24 px and up, and only while on
  screen (IntersectionObserver). Both are HTML layers over the SVG animating `opacity`/`transform` only
  (compositor work, no paint); the glow is a static radial gradient behind, never a `filter` around an
  animated child (that repaints the filter each frame). Reduced motion: still.
- **Where gems replace the letter**: the /play Your run card, the /play Scoreboard tab rows (new: they
  had no grade), /scoreboard (podium, table, phone list), the trainer card header, the team roster,
  the admin Pib page, the top bar's account line. v2 veteran tags keep v2's text grade (that is v2's
  scale, not this one).
- **Tier-up** (`frontend/src/lib/TierUp.svelte`), animation B of the mockup: a stage over a scrim
  (your run: gem, score, title, bar), the Emerald window rising with "You are now a …!" typed, and
  Cinder and Reef (`HostFullBody`, `hyped`, the player's side's host talking) cheering. Short for
  F→E…C→B (~3 s); B→A ~3.5 s (cracks, gold light, rays, shockwave); A→S ~4.5 s (flame orbit,
  embers, ruby forms, camera bump, sparks); S→S+ ~6 s full screen (near-black, the ruby spins up, 202
  lights in both sides' colours gather, white flash, the brilliant, gold rings, POKÉMON MASTER letter
  by letter, confetti in both sides' colours). Click, Esc or the window's A ▸ closes it. Reduced
  motion: a calm fade to the last frame. Keyframes, timings and colours are the mockup's.
- **Several tiers at once** (away for a while, or a big report): the highest transition plays (the
  grade below the current one → the current), with a chain note "D → C → B" under the window's line.
- **Small moments** on the Your run card, browser only: a score that rises within the same tier rolls
  (`Odometer`, its +N float) and the bar grows (`transform: scaleX`); at a floor that needs the Hall of
  Fame (B with 600+) or the Hoenn Dex (S with 920+) a padlock wiggles once beside "Champion needs the
  Hall of Fame" / "Pokémon Master needs the Hoenn Dex".
- **Seen is server state** so it plays once across devices: `runs.tier_seen`, the grade a run's
  tier-up was last shown for, from a new `ev:player` event `tier_seen {grade}` (run set) applied by
  the `runs` reader. Only raises (a stale tab cannot lower it). Per run: a Never Taxi run's next run
  starts at F again and celebrates again. `POST /api/v1/run/tier-seen {grade}` appends it (nothing when
  not higher); `GET /api/v1/run` carries `tierSeen`. /play marks it when the moment starts, so a reload
  mid-way never replays it.
- **When it plays**: /play compares the scoreboard row's grade with `run.tierSeen` (empty = F) on
  load, on every scoreboard read and when the live `title` message comes (which then re-reads the
  board; on /play its bubble is dropped, the moment replaces it). Off /play the bubble stays and the
  moment waits for the next /play visit.
- **Genesis**: migration 0055 adds `runs.tier_seen` and `genesis_tiers (run_id, grade)`: every run's
  grade when this shipped, celebrated already (no one gets a replay of tiers reached before). The
  runs reader starts each run's `tier_seen` from it (Reset, and `run_started` on a replay), so a
  truncate-and-replay gives the same column. `genesis_runs` gets the column only to keep the table's shape.
- **Preview**: the admin page's Broadcast Preview Studio gets "Tier-up preview": a button per
  transition (F→E … S→S+) and the two small moments; it plays the real component with sample numbers,
  changes nothing.

## Out

- Medals or a title badge (dropped by the user). Records, podium and other existing medals stay.
- Sound for the moment.
- A tier-down moment (grades never drop within a run).

## Round 2: the hosts' panel, replays, the bell

- The tier-up plays in the daily report's panel (HostDialogue): "Tier up" with the climb and the side as
  chips, the Pib's side's host announces (title, stone, grade, score as chips), the other gives an aside,
  both sign off in two colours ("YOU ARE NOW A GYM LEADER!"), Nice! closes. The gem's moment plays between
  the portraits, centred, with room on every side (on phones on its own row above them). S → S+'s
  page-wide showpiece centres on that gem, then dissolves into the panel. Lines: `tierLines` in tiers.ts.
- When each tier was reached: the score reader writes `tier_ups` (run, grade, at = the report's time) on
  the report that raised the grade (a first report: F up to its grade). Genesis: `genesis_tier_ups`
  starts empty, so tiers from before show "Before go-live". The trainer card carries `tiers` {grade: at}.
- Your tiers: the Your run gem (and the ladder on your own trainer card) opens the ladder with dates and
  Replay on every tier reached; a replay writes nothing.
- The bell: OnTitle (live only, after the commit) adds a `tier` alert, "You are now a Gym Leader · C",
  ref the grade, always on; its action, Replay, is `/play?tier=C`. On /play it never bubbles (the moment
  plays there); the old title bubble is gone.
