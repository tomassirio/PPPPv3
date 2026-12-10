# Team watch and the daily spy: plan

Spec: `docs/superpowers/specs/2026-12-10-team-watch-design.md`.

## Shape

- Watchers live in the brain's `fleet`, next to the player's viewers but never counted with them:
  `Spectate` only joins a console whose player has it open (no placement, no Watch, no Resume),
  forwards Video only (from the next key frame), and every watcher is dropped when the last player
  viewer goes. The worker never hears of watchers except a KeyFrame ask, so pause/park is untouched.
  One stream per console crosses the link; the brain fans frames out (encoded once, in the console).
- The offline frame: when a console loses its last viewer the worker asks the console for a PNG of
  the screen (`wire.Still`), which goes up the link to the brain and into Redis with the time.
- New module `watch`: `spy_targets`, the daily pick (after the tick, `PPPP_SPY`), the access rule
  (`May`), the wall, the stills (Redis), and the HTTP handlers. Intel (party, zone, today) is
  composed in `app` from `feed` and `turf`, like the report's facts.
- `chat.AnnounceTeam`: a system line on one side's team channel.
- Frontend: `/watch` (grid + chat on desktop, one screen + strip + chat on phones), the party list
  moved out of /play into `Party.svelte`, `zoneCenter` in hoenn.ts for the mini map marker.

## Tasks

1. wire `Still`; emu answers it with a PNG (`stillPNG`, tested); worker asks on the last viewer
   leaving and forwards it (`OnStill`, link); fleet hands it to `OnStill`.
2. fleet watchers: `Spectate`, `Playing`, `EndSpies`, `Handlers.Watch` (403 via `MayWatch`), tests.
3. Migration `0021_watch_spy_targets.sql`; `watch` module: Pick, Target, May, Wall, stills, handlers,
   tests (testcontainers). `chat.AnnounceTeam` + test. `feed.Played`, `feed.Since`.
4. app wiring: routes, the tick hook (pick, then end spy streams), `PPPP_SPY` config + chart,
   architecture.md and arch_test rows.
5. Frontend: api.ts, `Party.svelte`, `/watch` page, rail and drawer entry, tests for the pure bits.
6. Verify on an isolated stack in headless Chrome, desktop and 390x844.
