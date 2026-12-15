# Events as the source of truth

Today each module writes its Postgres tables directly, and a lost or wrong write is lost for good.
This moves PPPPv3 to Redis Streams as the record of what happened, with the Postgres tables as
projections: each one can be wiped and rebuilt from the events, the same way every time.

## Decisions (user, 2026-12-14)

- **Topics.** Each topic is one Redis Stream with one writer and many readers. Every event carries
  `at` (its own time), `pib`, `run` where it applies, a `kind`, and its data.
- **Offsets.** Each reader (a projection) stores the last event id it applied in Postgres, in the same
  transaction as its table changes. Applying an event twice is impossible, and a crash at any point
  loses nothing.
- **Determinism.** Replays follow stream ids. A reader of several topics merges them by id, with ties
  broken by a fixed topic order. Handlers never read the clock (time comes from the event) and never
  read another module's tables. Who was first on the server is decided by stream order.
- **Topics and writers:**

  | Topic | Writer | What |
  | --- | --- | --- |
  | `ev:game` | the brain, from the consoles' reports | each report: what happened, the snapshot fields that changed, a full snapshot every 5 min per run; a power cycle |
  | `ev:player` | site actions | approval, side/mode pick, run start/restart/end, sprite/handle, claims, pack picks, withdrawals, mentor pick/drop, help requests, settings |
  | `ev:delivery` | writes into games | gift, prize, veteran Pokémon, Pokédex import, Nuzlocke writes, catch block: asked, then delivered or PC full |
  | `ev:world` | the brain's clock | turf tick, season open/close, daily cap reset, spy target, weekly mentor allowance |
  | `ev:link` | link sessions | cable club trades, battle results, invasions |
  | `ev:social` | the social modules | chat lines, deletes, notes on tiles, reactions, prayers |
  | `ev:admin` | admins | mutes, god messages, restores, admin gifts, ending consoles, world reset, imports |

  Readers of `ev:game`: feed, score, dex, turf, nuzlocke, veterans, guide.
- **Not events** (ephemeral): sessions, presence, map positions and ghosts, frames, live socket
  pushes, rate limit counters. Alerts and toasts are side effects of applying an event live; a
  replay makes none.
- **Durability.** Redis with AOF, `appendfsync everysec`, on the NAS data claim (as PPPPv2 did): the
  Redis StatefulSet gets a volume (`subPath: redis` on `data.existingClaim`). Events are kept forever:
  a monthly archive moves events older than N months out of Redis into compressed files on the NAS;
  a replay reads the files, then Redis. The nightly checkpoint is the existing pg_dump: the readers'
  offsets are in it, so restoring a dump and starting the brain replays from there by itself. A full
  rebuild replays from the beginning.
- **Per-player help** (done, phase 5): Admin → Player History lists one Pib's events across topics
  in order, filtered by topic, kind and time, and rebuilds their rows at a time or event.
- **Phases**, each its own PR, the game working at every commit:
  1. Infrastructure: the events package (`Append`, a `Reader` that runs a projection's handler over
     one or more topics with its offsets stored in its transaction; live tail, and replay with side
     effects off), Redis persistence in the chart, the offsets table, `pppp3 replay`.
  2. `ev:game`: the report path appends to `ev:game`; feed, score, dex and turf become its
     projections instead of being called by the recorder, deterministic (event time, no clock,
     firsts by stream order).
  3. `ev:world` ticks (done, 2026-12-14: see `ev:world` below).
  4. `ev:player` and `ev:delivery` (done, 2026-12-14: see `ev:player and ev:delivery` below).
  5. `ev:link`, `ev:social`, `ev:admin` (done, 2026-12-14: see "Phase 5" below).
  6. Prove it (done, automated): `TestPlayerReplayIsDeterministic` truncates every projection table
     and replays every reader on testcontainers, comparing each table.

## Open points, decided (2026-12-14)

### One Redis

One Redis, made persistent. A second one only for events would be one more StatefulSet, Service and
address for no gain: AOF `everysec` costs little, and the ephemeral keys (sessions, presence, stains,
pub/sub) survive a restart harmlessly; they all have TTLs or are rebuilt. `reset-world` already
deletes every key but sessions, so it deletes the streams too, consistent with it truncating the
projections. Redis runs `--maxmemory` under its container limit with `noeviction`: full, it refuses
writes (loud) instead of evicting events (silent) or being OOM-killed into a crash loop.

### Existing data: a genesis copy, not baseline events

Prod has data now, and `ev:game` starts empty. A replay that started from empty tables would drop
everything from before go-live. Baseline events (one per run, built from the current tables) would
need an encoder and a handler per table to reproduce ledger rows, NULL "before records" Pokédex
times, achievement times and ids exactly, for one use.

Instead, the migration that brings a topic in copies its projections' tables as they are into
`genesis_<table>` (`CREATE TABLE genesis_x AS TABLE x`), once, before the first event of that topic
exists. A reader's reset is: delete its rows, copy the genesis rows back (ids kept), then apply every
event. Exact, a few lines of SQL, and part of every pg_dump. The genesis tables live in the public
schema, so `reset-world` empties them with everything else. Each later phase copies the tables it
brings in, in its own migration.

### Stream size and archive

A report comes on every game event (a map, a level, a battle turn) and at least every 30 s, roughly
every 5 s while someone plays. A full snapshot is 5-20 KB of JSON (most of it the PC boxes; a full
PC is ~70 KB); a report's changed fields are a few hundred bytes (play time, position, the party in a
battle). The battle on screen (`Battle`) is left out of the event: it changes every turn and only
battle advice, a live side effect, reads it.

Per console-hour: ~700 deltas × ~0.6 KB + 12 fulls × ~15 KB ≈ 0.6 MB. At 10-30 console-hours a day
that is 6-18 MB a day, 0.2-0.6 GB a month in Redis memory. So: Redis gets a 1 GiB limit
(`maxmemory 768mb`), and the archive (`pppp3 archive`, see Hardening) keeps 15 days in Redis.
Watch `pppp_redis_memory_used_bytes` the first week; if it grows faster, compress the full
snapshots inside the event or lower their rate.

## How it works

### Package `internal/platform/events`

No game words. An `Event` is `{ID, At, Kind, Pib, Run, Data json.RawMessage}`; `Append(ctx, rdb,
topic, e)` is one `XADD topic * at … kind … pib … run … data …` and returns the id.

A `Reader` is a name, its topics in their fixed order, and three functions:

- `Apply(ctx, tx, topic, e)`: the projection; it changes its tables in `tx` only.
- `Reset(ctx, tx)`: back to genesis (for a replay).
- `Settle(ctx, tx)`, optional: after a replay's last event, in its transaction.

`event_offsets (reader, topic, id)` holds where each reader is. `Run` (live) loops: read a batch
after its offsets from every topic, merge it by id, and apply each event in its own transaction that
first locks the reader's offset rows (`FOR UPDATE`), skips an event at or below the stored offset,
applies it and stores its id. An event whose handler fails is retried three times, then logged and
skipped (its offset stored), so one bad event never stops a projection. With nothing new it blocks
on `XREAD` (5 s).

`Replay` runs in one transaction: lock the offsets, `Reset`, apply every event of the topics from the
start (each in a savepoint: a failing one is logged and skipped), `Settle`, store the offsets, and
commit (or roll back: `--dry-run`). The live reader in the brain waits on the offset lock meanwhile;
then it finds the offsets ahead and skips what the replay applied. Readers of the site see the old
tables until the commit.

Merging several topics: a batch of up to 256 from each, cut at the smallest last id among the topics
that returned a full batch (beyond it a topic may hold earlier events not fetched yet), sorted by id,
ties by topic order.

### `pppp3 replay READER… [--dry-run]`

Readers: every reader (`pibs`, `runs`, `feed`, `turf`, `score`, `dex`, `veterans`, `watch`, `report`,
`mentor`, `nuzlocke`, `chat`, `notes`), or `all`. Prints each table's rows
before and after. Safe with the brain running. In the cluster it runs as a Job made from the
suspended CronJob `<release>-replay` (CLAUDE.md), never in the brain's pod. Side effects are off because the command never wires
them (no toasts, bells, chat lines or broadcasts). The tick's achievement checks are `ev:world`
events (phase 3): a replay makes them again where they were; a good note counts through the
author's Who in their next report or tick (phase 5).

### `ev:game`

The recorder (one goroutine, as before) appends each report of an active run, stamped with the
brain's clock (`at`), the run and its Pib; a report of an inactive run is dropped there (it changed
nothing in score and dex before). It keeps the last snapshot it appended per run: a run's first
report since the brain started, or 5 min after its last full one, is `full`; otherwise only the
top-level fields whose JSON changed. A power cycle (the play page's reset) is a `reset` event and
forces the next report full. The live side effects stay on the recorder after the append: the
Nuzlocke rules, marks, What now?, battle advice, gifts.

```
kind report  data {"full": true, "snap": {…}, "events": [gen3.Event…], "active": true}
kind reset   data {}
kind dex_import  data {}   (veterans: a whole Pokédex is being written into the game)
```

Each projection keeps the last snapshot per run it rebuilt. A delta for a run it has none for (it
started mid-stream) walks the stream back to that run's last full report and folds the deltas since.

Readers, one per module, each its own offset (a replay rebuilds one module):

| Reader | Applies | Its tables (reset to genesis) |
| --- | --- | --- |
| `feed` | `feed.Apply` (events and progress, at `at`); `reset` clears the party | `game_events`, `progress` |
| `turf` | `turf.Apply` (points, presence, `turf_pibs`); toasts earnings live | `turf_points` (not `invasion` rows), `turf_pibs` |
| `score` | `score.Apply` (Score, Points, the report's achievement check, records) | `scores`, `trainer_points`, `achievements`, `achievement_checks`, `records` |
| `dex` | `dex.Apply` (owners, server firsts by stream order) | `dex_owners` |
| `veterans` | progress toward the milestones, milestones at the report's time once the run is in the Hall of Fame; sends and toasts them live | `vet_progress`, `vet_milestones` (imports and deliveries stay) |

Veterans (added 2026-12-14, after #61): writing a whole old Pokédex into a game makes the next
report jump by 200+ species, which dex and score drop as a torn read. The delivery appends
`dex_import` to `ev:game` before the write; the dex and score readers take the next torn-looking
report of that run whole, in stream order, live and on replay alike (it was a flag in process memory).
Since the hardening the recorder decides it before appending; since phase 4 a restart in between
no longer drops it (the write's `ev:delivery` outcome stands in for the lost flag). The milestones' Hall of Fame is the
report's game clear, a clear the run had by the report's time, or one stored before (it stays). The
deliveries themselves (withdrawals, Pokédexes written) stay live side effects until `ev:delivery`.

Made deterministic:

- Every `now()` and `Now()` on these paths is the event's `at`.
- Turf's handicap was in memory, recomputed from the strength at each tick and at start. It is now
  also written to `turf_handicaps (at, magma, aqua)` by `Refresh`, and a report pays with the one in
  force at its `at`. Since phase 3 the handicap is `ev:world`'s (`ticked`) and the table is reset
  by a replay like the others.
- A turf row's `tick` (the tick that counted it) is set by the tick, not the report: since phase 3
  the `tick` event, in the same merge, counts every row applied before it (see `ev:world`).
- The Pokédex's first report for a Pib took its times from feed's `game_events` (another module's
  table, and maybe not applied yet). It now takes them from the report's own `seen` and `catch`
  events, which is where a new Pib's are; anything else stays "before records" as before.
- Score's and the Pokédex's "inactive run" check moved to the recorder (above), and the report's
  achievement check uses the report's run, not the Pib's current one: a replay of a run that has
  ended since pays into the same run.

Since phase 5 nothing is read live while applying: the report carries its Who (see "Phase 5").
Turf presence is a table (`turf_presence`) since the hardening. The Nuzlocke rules are a reader of
`ev:game` since phase 5; invasion turf points are `ev:link`'s.

### `ev:world` (phase 3)

One writer, the brain's clock (`app/world.go`). It wakes at each tick's time (to the millisecond),
when turf's reader has applied a tick, and every minute:

```
kind tick          at T (the tick)   data {"tick": T}
kind ticked        at its own time   data {"tick": T, "handicap": {"magma": h, "aqua": h}, "turf": {pib: {"zones", "heaviest", "seasonTurf"}}}
kind spy           at its own time   data {"tick": T, "spy": {"magma": pib, "aqua": pib}}   (PPPP_SPY)
kind season_reset  (dev tools)       data {}
```

| Reader | Applies | Its tables (reset to genesis) |
| --- | --- | --- |
| `turf` (`ev:game` + `ev:world`) | `tick`: `ApplyTick` (decay, every uncounted row, holders, week, season close, map share, soft reset, Grand Champion); `ticked`: the handicap from its `at`; `season_reset` | `ticks`, `zone_days`, `weeks`, `seasons`, `turf_handicaps` (with ev:game's) |
| `score` (`ev:game` + `ev:world`) | `ticked`: the tick's achievement check (`Ticked`) at its `at`, with each Pib's turf from the event | (ev:game's) |
| `watch` (`ev:world`) | `spy`: the day's targets | `spy_targets` |

Decisions (2026-12-14):

- **The tick event decides.** `ApplyTick` counts every ledger row no tick has counted yet, so a
  report appended before the tick is that tick's and one appended after is the next one's, whatever
  its `at` (a report stamped 23:59:59.9 that waited in the recorder's queue). Live and replay merge
  the topics the same way, so they agree. Ids of two streams tie within a millisecond: then `ev:game`
  goes first, so a report appended in the tick's own millisecond is that tick's. `Settle` (phase 2's recomputed clock) is gone. Daily caps
  (turf's and the Points') still reset by the report's own `at` (`LastTick(at)`): with the tick
  appended at its time to the millisecond, the two disagree only for reports in those milliseconds.
- **What the clock decides goes in the event.** The handicap reads Trainer Scores (score's tables)
  and v2's, the spy pick is random, the tick's achievement check reads turf: each is computed by the
  clock once turf has applied the tick and carried in `ticked` and `spy`, so a replay applies the
  same values. Season open and close, the week and the Grand Champion are pure functions of the
  tick's time and `PPPP_SEASON_*` (set once at launch): they are not repeated in the event.
- **Exactly once.** Before each append the clock looks back in `ev:world` (a few events a day): a
  `tick` for T or later, or a `ticked`/`spy` for T, since the last `season_reset`, means done. A
  brain that restarts around the tick appends nothing twice; one that was down appends every missed
  tick in order, then one `ticked` and `spy` after the latest (as RunDue did). ponytail: a mutex in
  the one brain; a Redis lock if two ever run.
- **Side effects after the commit, live only.** `events.Reader.After` runs once an event's
  transaction has committed, in `Run` only: the zones a side lost (bells), the zones' looks, the spy
  announcement in team chat and the end of the spies' streams. A replay wires none.
- **Dev tools** (`/admin/tick`, `/admin/season/reset`) append the same events (`season_reset`, then
  Season 1's opening `tick`) and wait for turf's reader to apply them (`events.Wait`). The claims and
  pack picks the reset clears are report's and still deleted directly (ev:player, phase 4).
- **Not clock events**, nothing changes in Postgres at a time: the mentor's weekly allowance and the
  daily report's facts and claims window are read from the gifts' and the ticks' times. Retention
  sweeps (alerts, chat, notes) delete old rows of tables no topic feeds yet; chat and notes get theirs
  with `ev:social` (phase 5).
- **Genesis.** Migration `0035_events_world` copies `ticks`, `zone_days`, `weeks`, `seasons`,
  `turf_handicaps` and `spy_targets`. ponytail: if phase 2 runs in production before phase 3, the
  reports in between are `ev:game` events whose ticks are in the genesis copy; `ApplyTick` gives such
  a row the genesis tick after it (still in `ticks`), not itself. Deploying 2 and 3 together leaves
  that path unused.
- **The handicap is no longer in memory:** `Handicaps` and invasions read the one in force from
  `turf_handicaps`. A start no longer recomputes it; it changes at the tick only.

### `ev:player` and `ev:delivery` (phase 4)

`ev:player`'s writer is the brain's site actions: the module's service validates (reading anything,
live), appends the decided event and waits for its reader (`events.Wait`), so the API answers with
the applied state. `events.Do` is that path; with no writer wired (tests, tools) it applies at once.
`ev:delivery`'s writer is the delivery loops (`app`): what they wrote into a game and how it went.

```
ev:player   access_asked {email, name, picture}   access_approved {email}   access_denied {email}
            joined {email, name, admin}            (the dev login, PPPP_ADMINS at start)
            handle {handle}   sprite {sprite}   mode {mode}
            run_started {run, cartridge, game, side}   (the first run and each Again)
            claimed {tick, day, streak, item, qty, bonus…, rank, title, gifts: [{id, item, qty | species, level}]}
            pack_picked {season, pack, tick, gifts}   claim_forgotten {tick}   (dev tools)
            mentor_picked {pupil, mentorRun, pupilRun, live}   mentor_dropped {mentor}
            mentor_gift {id, pupil, gift, item, qty, week}   withdrawn {mon}
ev:game     cleared {mode}   game_over {reason}   (the recorder's hook: game-derived)
ev:delivery delivered | full | failed {what, id, error}   what: gift, mentor_gift, vet_mon, vet_dex
            asked, delivered | failed {what: tidy | catch_block, …}   (the Nuzlocke writes: no reader)
```

| Reader | Applies | Its tables (reset to genesis) |
| --- | --- | --- |
| `pibs` (`ev:game` + `ev:player`) | access requests, Pibs joining, handles, sprites, modes; `cleared` (a Rookie becomes Experienced), `game_over` (mode cleared) | `pibs` (handle, sprite, mode), `access_requests` |
| `runs` (`ev:game` + `ev:player`) | `run_started`, `cleared`, `game_over` | `runs` |
| `report` (`ev:world` + `ev:player` + `ev:delivery`) | claims, pack picks, the dev tools' forgotten claim, gifts delivered, `season_reset` (claims and picks go) | `daily_claims`, `pack_picks`, `gifts` |
| `mentor` (`ev:player` + `ev:delivery`) | picks, drops, gifts sent, delivered or full | `mentors`, `mentor_gifts` |
| `veterans` (`ev:game` + `ev:player` + `ev:delivery`) | as before, plus `cleared` (the Hall of Fame), withdrawals, Pokémon and Pokédexes written | adds `vet_withdrawals`, `vet_dex_imports` |

Decisions (2026-12-14):

- **Who owns the game clear and the game over:** `ev:game`. Both are decided from reports by the
  recorder's live hook (the Nuzlocke rules need a live input, an invasion on, and keep state in
  memory), and the recorder is `ev:game`'s writer: it appends `cleared` (with the Pib's mode then)
  and `game_over` and waits for the runs reader. The runs, pibs and veterans readers apply them.
  `veterans` no longer reads the runs table: its Hall of Fame is the report's or `cleared`.
- **Settings that are game state:** handle, sprite, mode (events). Battle advice and email alerts
  are UI preferences: written directly. Not events either: help requests (Redis, 15 min),
  sign-in's picture and last seen, going dark; mutes, v2 scores and imports are `ev:admin` (phase 5).
- **Ids other events name are reserved by the handler** (`nextval`) and carried in the event: runs
  (ev:game names them), gifts and mentors' gifts (ev:delivery names them). Apply inserts them
  `OVERRIDING SYSTEM VALUE`; a reset never moves their sequences back (`Restore(…, "false")`), so a
  replay with the brain up cannot hand an id out twice.
- **Pibs and runs are never deleted** (every table points at them; alerts cascade). Their reset
  puts the columns their reader writes back from `genesis_pibs`/`genesis_runs`; a row made since
  waits as a placeholder (a Pib: handle `__<id>`, reserved, and defaults; a run: inactive, no tone)
  until its own event makes it again, so handles and tones are taken in the same order as live.
  Every path that makes a Pib is an event (approval, `joined`). ponytail: `pppp3 dev-seed` writes
  rows directly; a pibs or runs replay leaves its Pibs with placeholder handles and its runs inactive.
- **Rules checked twice:** the handler checks (for the error the API gives), the reader checks
  again with only its own tables and the event's data (a second click, two mentors at once): a
  claim, a pick past 2 mentors or a switch inside 7 days, a gift past the allowance, a run start
  with an active run, a taken handle change nothing. The handler then reads what was applied.
- **Deliveries:** the loops read pending rows from the projections and append the outcome (and wait,
  so the next report does not write the same gift again): `delivered`; `full` once while the PC
  stays full; `failed` once per gift per brain when the write reached the game and failed. Not
  running, no worker or not free on the overworld: no event, the next report tries again. A
  gift's "asked" is the `ev:player` event that queued it; a Pokédex's is its milestone. The
  Nuzlocke writes have no table (the rules' last result is their pending state): `asked` and the
  outcome are the record. The veterans Pokédex import still appends `dex_import` to `ev:game` first. The recorder's
  trust in the torn-looking report after it no longer dies with a restart: with no trust in
  memory, a `delivered vet_dex` of that run on `ev:delivery` in the 10 minutes before lets one such
  report through.
- **Side effects live only:** console writes, toasts, live sends, bells (a mentor's gift that
  landed) and the tone broadcast happen in the handler or delivery loop after the wait: a replay
  never runs those.
- **`Reader.Skip`:** the pibs and runs readers take two kinds of the busy `ev:game`, report one of
  `ev:world`: the rest costs no transaction (the offset moves with the next applied event or once
  a batch). A first start through `ev:game`'s past is then XRANGEs only; `PPPP_ADMINS` are seeded
  in the background, again every 5 s until the pibs reader applied it.
- **reset-world** keeps `pibs` and `access_requests`: it copies them as their new genesis (the
  streams go with the other keys).
- **Genesis.** Migration `0037_events_player` copies `pibs`, `access_requests`, `runs`,
  `daily_claims`, `pack_picks`, `gifts`, `mentors`, `mentor_gifts`, `vet_withdrawals`,
  `vet_dex_imports`.

Score's and turf's mode, side and cleared mode and the mentors come in the report's Who since
phase 5.

## Phase 5: `ev:link`, `ev:social`, `ev:admin`, the rest deterministic (2026-12-14)

- **`ev:link`** (`link.Deps.Record`, appended without waiting: the Cable Club must not stall on Redis):
  `link_started` {session, kind, pibs}, `link_ended` {session, kind, by, pibs, trades, results},
  `invasion` {invasion, mode, map}, `invasion_declined`, `invasion_settled` {invasion, winner,
  outcome}. Trades are what left one member's party (as the session started) for another's (at its
  end), from feed's parties. ponytail: a trade the game had not reported yet when the session ended
  is missed. `invasion_won` {who, game, group, num, mode} is `app`'s: turf's reader pays it with the
  winner's run and mode as they were then (a turf reset no longer keeps invasion rows: they are
  events, the ones before are genesis).
- **`ev:social`**: chat `line` {id reserved, ch, side, to, map, text, system, mentions},
  `line_deleted`, `lines_pruned` {before} (the retention, hourly) through the `chat` reader; `note`
  {id reserved, …, before, perPib} (expired and the author's oldest go in the same apply),
  `note_good`, `note_removed` through the `notes` reader (a tile taken meanwhile: not left, the
  handler says so). Pings, bells and live sends stay in the handlers after the wait. Stains are
  Redis's: `reacted`, `unreacted`, `stain_removed` are the record only. No prayers exist.
  A good note's achievement now comes with the author's next report or tick (their counts are in
  the Who), not at once.
- **`ev:admin`**: `muted` {until, by} and `v2_scores` {scores, pibs} (pibs reader: its Reset restores
  `muted_until` and `v2_trainer_score` from genesis), `vet_collection` {ids reserved, the whole save}
  and `vet_v1_players` {emails} (veterans reader; one event per save: a full Gold/Silver/Crystal PC
  is a few hundred kB, under Redis's limits, no chunking). Record only: `console_restarted`,
  `snapshot_restored` {stamp}, `cooldown_reset`, `world_reset` (appended after the wipe: the new
  history's first event; reset-world copies the kept imports' genesis again). The imports' CLIs
  append and wait for the running brain's readers. No god messages exist; admin gifts, mode overrides and
  clearing system lines came with 8b (`2026-12-14-admin-8b-design.md`): `mystery_gift` (report), `mode` (pibs),
  `system_cleared` (chat), and the record `console_saved`, `console_closed`.
- **Nuzlocke** is a `Late` reader of `ev:game`: on its first start its offsets and genesis are the
  topic's head (migration 0038 copied its tables then), and a replay starts there. The rules'
  memory (known Pokémon, the last foe, the link window, the spared) is `nuzlocke_memory`, so a
  restart or a replay no longer forgets it. Reports of Never Taxi runs keep the battle (the rules
  need it) and carry `invaded`. Live, the recorder's hook takes the reader's result for its report
  (by event id, 3 s at most) and does the writes, toasts and game over as before.
- **Alerts** stay live side effects (bells after the commit), not a projection.
- **No live reads while applying**: reports carry `_who` (score.Who: the run, its Pib's mode,
  mentors and counts) as a snapshot field, sent when it changed; `ticked` carries every Pib's Who
  (full counts). Events from before fall back to reading them live. Toasts, titles, unlocks and dex
  firsts wait for the commit (`After`). Dex still maps a run to its Pib (immutable).
- **Ids and uuids**: every Pib has a permanent `uuid` (`pibs.uuid`, made at sign-up by the handler).
  `joined`/`access_approved` carry the reserved id and the uuid, and every event about a Pib carries
  the uuid beside the numeric id (`events.PibUUID` stamps it at `Append`); readers apply an event to
  the Pib with that uuid (`events.PibOf`), the numeric id staying the internal key. Phase 4's
  `joined` events have neither: migration 0038 keeps every Pib's email, id and uuid
  (`genesis_pib_ids`, never written again) and the pibs reader gives such an event those. Pibs and
  runs bring back missing genesis rows (`events.Missing`): a replay into emptied tables gives every
  row its id. Data fields naming other Pibs (pibs, to, mentions) keep numeric ids.
- **State at a time** (`GET /api/v1/admin/pibs/{pib}/state?at=|id=`): every reader rebuilds into
  temporary tables shadowing the real ones (pg_temp comes first) in a transaction always rolled back,
  up to the time or event id; the Pib's rows (by `pib_id`, `run_id`, `id`) come back. ponytail: a
  whole replay per request; a snapshot to start from when it gets slow. The event list reads every
  topic whole (archive too) and keeps the latest 1000.

## Deploy notes (first rollout)

- Redis gets a volume. The StatefulSet's pod is replaced: everything in Redis now is lost once
  (sessions: everyone signs in again; presence, stains, footprints, chat rate limits). From then on
  Redis keeps its data across restarts. Locally (`values-local.yaml`, no claim) it is an `emptyDir`.
  The NAS folder `redis/` on the data claim must be writable by Redis: it runs as uid 999 (`redis:7-alpine`'s
  user), never root, whose entrypoint would chown `/data` and exit on the NAS (tested 2026-12-14: the
  share maps every uid to 1000 and kubelet creates `redis/` 777, so 999 writes it).
- Migration `0034_events` (after veterans' 0032-0033) creates `event_offsets`, `turf_handicaps` and the genesis copies of the
  `ev:game` projections at the brain's first start. No seeding step: the genesis copy is the baseline.
  It must run with no `ev:game` events yet, which holds on a first deploy (the streams are new).
- Check after the rollout: `kubectl -n ppppv3 exec ppppv3-redis-0 -- redis-cli XLEN ev:game` grows while
  someone plays; `SELECT * FROM event_offsets` follows it.
- Phase 5: migration `0038_events_rest` adds `event_offsets.genesis`, `nuzlocke_memory` and the
  genesis copies (Nuzlocke, chat, notes, the veterans' imports; mutes and v2 scores into
  `genesis_pibs`; invasion rows into `genesis_turf_points`). The Nuzlocke reader's genesis is set at
  that start, before the recorder runs. New streams `ev:link`, `ev:social`, `ev:admin`. A Never Taxi
  run's memory starts empty (as after any restart before). Check: `redis-cli XLEN ev:social` grows
  with chat; `SELECT reader, topic, id, genesis FROM event_offsets WHERE reader IN ('nuzlocke','chat','notes')`;
  then a dry-run replay Job of `all`.
- Phase 4: migration `0037_events_player` copies the player tables at the brain's first start, with
  no `ev:player`/`ev:delivery` events yet (new streams). The pibs and runs readers start at `0-0` on
  `ev:game` and skip its past without transactions. Check: `redis-cli XRANGE ev:player - +` shows
  the admins' `joined` (only those not admins yet: none on prod) and every site action after;
  `SELECT * FROM event_offsets WHERE reader IN ('pibs','runs','report','mentor')`. Optional: a
  replay Job (CLAUDE.md) with `--dry-run` for `pibs`, `runs`, `report`, `mentor`, `veterans`.
- Phase 3: migration `0035_events_world` copies the tick's tables at the brain's first start. At
  that start the clock appends `ticked` and `spy` for the latest tick (no `ev:world` yet): the
  handicap is recomputed (as every start did before), the tick's achievement check runs once more
  (as after any tick) and a side's spy target already picked stays. Check: `redis-cli XRANGE
  ev:world - +` shows them, and after the next tick a `tick`, `ticked` and `spy`, each once.

## Hardening (2026-12-14, before the first deploy)

From the test report of #63 (Docker Desktop and the NAS):

- **Turf presence is projection state.** It was in the brain's memory: a restart dropped up to 5
  minutes per active run, which a replay from the start paid. `turf_presence (run_id, last, secs)`
  (migration `0036_turf_presence`) is written in the turf reader's transaction; a turf reset empties
  it (it is new: nothing before the first event). The determinism test restarts the readers mid-run.
- **One torn rule, at append time.** Score dropped a torn report, but feed and turf stored it (80
  berries, 2 turf points), and a replay repeated it. The recorder now drops a report whose events
  look torn (`gen3.Torn`, score's rule: more than 10 of one kind, or more than 10 catches at once)
  before `ev:game`, for every reader alike. A `dex_import` lets the run's next torn-looking report
  through (in the recorder's memory; after a restart, the write's `delivered vet_dex` on `ev:delivery`),
  and dex and score take it whole as before. Dex keeps its own rule (species), score and turf apply
  `gen3.Torn` to what they are handed outside `ev:game` (tests, tools).
- **No heartbeats.** A report where no snapshot field changed and nothing happened is not appended
  (a paused game sent one every 30 s for up to an hour, and a full snapshot every 5 minutes). Turf
  presence counts the time between a run's reports, at most a minute each: a pause earns at most
  that minute when play resumes, live and on replay alike (before, a paused game earned presence for
  up to the 5 minutes `active` stays on).
- **The readers' own Redis client**, a connection each for the blocking `XREAD` plus headroom, apart
  from the brain's pool (sessions, rate limits, presence).
- **`pppp3 replay` runs in a Job**, from the suspended CronJob `<release>-replay` (brain's image,
  settings, secrets and `/data`: the ROMs for base stats, the archive), not exec'd in the brain: a
  replay there took the brain's CPU and its readiness probe timed out.
- **The archive.** `pppp3 archive`, a daily CronJob (`<release>-archive`, after the backup), moves
  each topic's (every `ev:*` stream) whole UTC days older than `PPPP_EVENTS_KEEP` (360h: past the 14
  nightly dumps, so a restored dump's offsets are still in Redis; a few hundred MB at most) to
  `<data>/events/<topic>/<yyyy-mm-dd>.jsonl.gz` (topic with `-` for `:`): JSON lines, written to a
  temporary file, fsynced, renamed, the folder fsynced, read back and compared, and only then
  `XTRIM MINID` the day's end. A day some reader has not applied whole stays. A file already there
  (a run that stopped before its trim) must hold exactly the day. Days, not months: a month file
  would keep up to a month plus the keep in Redis. A reader (live or replay) whose offset is before
  Redis's first event reads the files first, a day at a time, then Redis, in the same id order.
  `reset-world` wipes `<data>/events`. A CronJob, not the brain's clock: its own CPU, and a failed
  run is visible as a failed Job.
- **Metrics** on the brain's `/metrics`: `pppp_redis_memory_used_bytes`, `pppp_redis_memory_max_bytes`,
  `pppp_events_stream_length{topic}`, `pppp_events_stream_oldest_age_seconds{topic}` (the archive
  is not running when it passes the keep by more than a day), `pppp_events_reader_lag_seconds{reader,topic}`.
  Alert rules live in turing-pi-server's Prometheus.
