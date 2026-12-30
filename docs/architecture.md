# Architecture

One Go binary (`backend/cmd/pppp3`) with a role per process, a SvelteKit SPA (`frontend/`) and one
Helm chart (`chart/`). Design decisions: `docs/superpowers/specs/`.

## Roles

| Role | Runs | Where |
| --- | --- | --- |
| `pppp3 brain` | web, API, websockets, game rules, events, placement | 1 pod |
| `pppp3 worker` | supervises console processes, links to the brain | 1 pod per node |
| `pppp3 console` | one mGBA, one Pib, `wire` messages on fd 3 | child process of a worker |

A worker holds one WebSocket to the brain (`/internal/worker`, `PPPP_WORKER_SECRET`) carrying `wire`
messages wrapped with a Pib. Without `PPPP_WORKER_SECRET` the brain runs a worker in its own process.

## Modules

Packages live under `backend/internal/`. A module is one package that owns one part of the game end
to end: its HTTP handlers, its SQL, its rules and its tests. Packages appear when their code does;
the map below is where things go, not a list of empty folders to create.

| Package | Owns | May import (from this module) |
| --- | --- | --- |
| `app` | Composition root: builds each role, and `routes.go`, the table of every URL | everything |
| `platform/...` | Infrastructure with no game words: config, http helpers, postgres, redis, metrics, the live socket hub (live: /ws/live, Send(pib, v), Broadcast(v), Online(pib), out only), the event streams (events: `Append`, a `Reader` per projection with its offsets in its own transaction, `Run` live with `After` hooks for live-only side effects, `Replay`, `Restore` a table to its genesis copy, `Wait` for a reader to reach an id, `Archive` whole days to files that readers read before Redis, `Collector` for /metrics, `Do`: a module's write through its topic, or at once without one) | `platform/...` |
| `auth` | Google OIDC, sessions, CSRF, the current Pib | `platform`, `pibs` |
| `pibs` | Pibs, allowlist, access requests (the reader of `ev:player`'s and `ev:game`'s mode changes: `Apply`, `Reset`), handles (made in the database at insert, changed in Settings), the welcome and first day tour seen (`Toured`), the picture (Google's photo or a Pokémon, one per Pib: `avatar.go`) and the alert kinds turned off (`Quiet`), admin mutes, the PPPPv2 Trainer Scores imported and their tier (`V2Tier`: v2's title and grade) | `platform` |
| `runs` | A Pib's run (one, for good: no switching once a mode is picked (`CanRepick`: before that, `Start` again changes the same run); older runs archived, their files in `<data>/archive`): side from the cartridge, strength guard, the name tone (lowest free per side, kept for the run), `GET /api/v1/tones`; a run's end (a USOABDNTT game over, or `reset` by an admin: they pick a cartridge again) and the next run on the same side (`Again`), the game clear and the mode it was cleared in (`Clear`); the `runs` reader (`Apply`: `ev:player`'s runs started, `ev:game`'s cleared and game over) | `platform`, `pibs`, `carts` |
| `carts` | ROM store, supported revisions, patch pipeline | `platform` |
| `fleet` | Brain side of the consoles: placement on workers, viewers, input, the play and worker sockets, zone looks to workers and play sockets, console admin over the link, ending a console after a switch, a sprite change into the running console (`Recart`), gifts into a console's PC (items, and prize Pokémon into its boxes), read-only watchers (`Spectate`, /ws/watch: frames only, never counted for keep-alive, gone with the player) | `platform`, `wire`, `gen3`, `worker` |
| `worker` | Worker side: console supervisor (crash restart, states, lifecycle, the game reader, the zone looks passed on to each console (the tint), turf weather writes (`PPPP_TURF_WEATHER`, off by default) and gifts into the PC, items and Pokémon (one hold at a time), the replay ask on a blackout, the Nuzlocke writes (one hold each) and catch block (poked at every read), the screen as a PNG when the last viewer leaves (`Still`), admin list/restart/restore/save/close, the `.sav` download, the worker's name, cores and load, a sprite change into the running console's ROM in place (`Recart`)), brain link | `platform`, `wire`, `gen3` |
| `feed` | `game_events`, each run's progress: a projection of `ev:game` (`Apply`, `Clear`, `Reset`) | `platform`, `gen3` |
| `turf` | Zones' points ledger, the daily tick (00:00 Buenos Aires; `PPPP_TURF_TICK`, `PPPP_TURF_TZ`; `Due`, applied from `ev:world` by `ApplyTick`) (decay, holders, the week or, with `PPPP_SEASONS`, the season: its close, map share by zone weight (each season's ×10 zones, `PPPP_SEASON_JACKPOTS`, picked by the clock into the opening tick's event and kept on `ticks.jackpots`), the soft reset, the Grand Champion; `seasons`), each zone's look at the tick, each season's podium and a Pib's best season, each side's strength (Trainer Score × turf held) and handicap (`Handicap`, stored from `ev:world`'s ticked by `ApplyHandicap`), each Pib's turf total, presence (`turf_presence`, ev:game's), the turf and team APIs, the rules page's numbers and worked example (`Rules`, from the constants the game uses) (and the region map picture, drawn by `app` from a cartridge), `OnFlip` after a tick (each zone a side lost), the latest tick's night for the daily report (`Night`) | `platform`, `gen3`, `runs`, `pibs` |
| `score` | The Trainer Score (0–1000, each part at its best, the title) and Points (the ledger, paid once, daily caps by the report's time from the tick, server firsts), species tiers from the cartridges' base stats, the scoreboard and trainer card APIs, `OnTitle`; achievements (4e: the Go table, the checks after each report, the tick (`Ticked`, with each Pib's turf from `ev:world`) and a good note, paid into the ledger once; counts from the other modules through `Counts`, `OnUnlock`) and their API; records (personal bests, `records`, set by the same checks only when beaten), their boards, server firsts and record holders for the Hall | `platform`, `gen3`, `runs`, `pibs` |
| `dex` | The Pibs' Pokédex: who saw and caught each species (`dex_owners`, from every report's Pokédex flags and the Pokémon it holds) and who was first, by side; species names, front sprites (PNG, in memory) and where each lives wild per game, from the cartridges; the Pokédex APIs, `OnFirst` (a server-first catch), a day's server firsts for the daily report | `platform`, `gen3`, `runs`, `pibs`, `carts` |
| `ground` | What Pibs share on the map: positions (the consoles' `Where` stream, in memory), ghosts per map key, the ghosts' sprite sheets cut from the cartridges in memory, dev ghosts (`PPPP_DEV_TOOLS`), notes on tiles (Postgres) and their word lists from the cartridges; bloodstains (Redis), their replay GIFs (files) and reactions, prints in the game and footprints on the turf map (Redis); the turf borders (`Borders`: the outline of the Pib's map and its connected maps' near bands, each in its own zone's colour, drawn from the cartridge per map, re-sent when the looks change); spectators' parts (`Watch`: the watched Pib's here and ground parts for `/ws/watch`, team notes kept from spies); `OnEnter` hooks send each layer's part of the live `ground` message | `platform`, `gen3`, `runs`, `pibs`, `carts` |
| `chat` | The four channels (team, all, dm, say): lines, who they reach, system lines the server posts on Everyone (`Announce`) and on one side's team (`AnnounceTeam`), mentions and the pings they make (`OnPing`), rate limits, mute checks, delete, history and its retention, the people list | `platform`, `pibs`, `runs` |
| `alerts` | The bell: alerts (DMs, mentions, zones a side lost, stain reactions, achievements, a teammate's call for help, a mentor's gift that landed, beating the Champion) in Postgres with a read mark, pushed on the live socket; the kinds a Pib turned off are never stored (`Toggles`); the Brevo mailer, its start check and the email digest; the same alerts pushed to the installed PWA (`push.go`: Web Push on the stdlib, `push_subs`, a VAPID key made once into `push_key`, known push hosts only) | `platform`, `pibs` |
| `report` | The daily report (4c): the latest tick's facts for one Pib (from `turf`, `score`, `dex` through funcs `app` wires), the reward calendar (a Go table), the season finale and its prizes and Grand Champion packs (Go tables, `pack_picks`; seasons from `turf`), the Konami code's gift (`konami`, once per Pib), claims (`daily_claims`, paid once per tick, a season's prize with them; the `report` reader of `ev:player`, `ev:delivery`, `ev:world`'s season reset and `ev:admin`'s Mystery Gifts) and the gifts queue into the PC (`gifts`, an admin's Mystery Gifts too, delivered by `app` through `fleet`), the report APIs and the dev reset; the Hall of Fame (seasons with prize and podium, Grand Champions' picks; firsts and holders from `score`) | `platform`, `runs`, `pibs` |
| `watch` | Team watch and the daily spy: who may watch whom (your side, your side's target of the day; admins anyone), the wall, `spy_targets` (chosen after the tick by `Choose`, `PPPP_SPY`, stored from `ev:world` by `Apply`, announced in team chat by `Tell` through a func `app` wires), each console's last frame (Redis); the watch APIs. Intel (party, zone, today) comes from `feed` and `turf` through a func `app` wires | `platform`, `runs`, `pibs`, `carts` |
| `help` | Help me: a Rookie's request for help (Redis, 15 min, one per 5 min), the side's alert ("Your pupil …" to the Rookie's mentors) and live message (through funcs `app` wires), teammates' taps and lines on the Rookie's screen (pictures only, never input; 30 per helper per 10 s); its APIs | `platform`, `pibs`, `runs` |
| `mentor` | Mentors and gifts for Rookies: an Experienced or USOABDNTT Pib's one pupil (a Rookie of their side, 2 mentors at most, one switch per 7 days, the Rookie drops any time; the pair ends with either run), `Mentors` for score's mentor bonus and Help me's words, the gift list (a Go table: the client sends a gift id) and the weekly allowance (Monday 00:00 in `PPPP_TURF_TZ`: counted from the gifts' times, no clock event), `mentor_gifts` on their way into the pupil's PC (the `mentor` reader of `ev:player` and `ev:delivery`) (delivered by `app` through `fleet`, with the report's gifts) and the alerts both ways; its APIs | `platform`, `pibs`, `runs` |
| `nuzlocke` | USOABDNTT's rules: `Step` (deaths, each area's first encounter with the dupe and shiny clauses, illegal catches, the party wipe, game over, the area status, the living Pokémon), `nuzlocke_areas`, `nuzlocke_dead` (the Graveyard) and `nuzlocke_balls` (encounters count once the run has had a Poké Ball), `nuzlocke_trainer` (a new game in the cartridge starts the run's Nuzlocke over), `nuzlocke_memory` (the rules' memory of the reports), the areas on the map (`Map`); the Nuzlocke page and Graveyard APIs. Its reader of `ev:game` runs the rules on every report of a USOABDNTT run not cleared; `app`'s hook does what they say through `fleet` | `platform`, `gen3`, `runs` |
| `veterans` | Rewards for v1 and v2 players: the collections read from the old saves (`vet_collections`, `vet_mons`) and v1's players (`vet_v1_players`), imports kept by reset-world; each run's progress toward the milestones (`vet_progress`, for the page's locks) and its milestones at or after its Hall of Fame (`vet_milestones`: the Hall of Fame, a 21 Battle Tower streak, the Hoenn Pokédex), withdrawals into the PC (`vet_withdrawals`, `ev:player`) and Pokédexes written into the game (`vet_dex_imports`, `ev:delivery`), both delivered by `app` through `fleet`; the Veterans page APIs (the tab only for v1 players and v2 veterans: `Who`) and `Veterans` (the tag's emails) | `platform`, `gen3`, `gen12` |
| `gen4` | Pure: the Pokémon that walk behind you, cut from HeartGold and SoulSilver's sprite archive (`carts` keeps it) | |
| `gen12` | Pure Gen 1 and Gen 2 save readers (Red; Gold, Silver, Crystal) and their Pokémon converted to Gen 3 (`gen3.Foreign`) | `gen3` |
| `link` | 2–4 player GBA Cable Club rooms (trade, 1v1 battle, 2v2 multi battle, mix records) across worker pods via `fleet`'s link hub, and Dark Souls-style overworld map invasions gated on `ground.Standing` (overworld, free, not in a safe zone) | `platform`, `gen3` |
| `guide` | What now?: the next story step from steps.yaml, and the stuck timer; battle advice (a battle read to move matchups and the catch line) | `platform`, `gen3` |
| `emu` | cgo libmgba wrapper and the console process loop: frames out, the turf tint, the zone sign and the battle tint after every frame (`gen3.Tinter`, `gen3.Signer`, `gen3.BattleTinter`, from the looks `wire.Looks` brings), the replay ring (the last 5 s) and its GIF, the screen as a PNG (Still) | `wire` |
| `wire` | Messages between console, worker and brain (Where: a watched player's position; Replay: a blackout's last 5 s as a GIF; Still: the screen as a PNG) | nothing |
| `gen3` | Pure Gen 3 RAM, save and ROM reader (the party and PC boxes, the Score's flags and counters); national and Hoenn Dex, key items, base-stat totals, front sprites, party icons and wild slots; Hoenn zones, the map-to-zone and map key tables, turf weather, the turf tint (`Tinter`: BG tileset palettes blended toward the holder's colour; `LookAt`), the battle tint (`BattleTinter`: a battle begun in a held zone, its backdrop palettes BG 2–4), the zone sign (`Signer`: the map name popup's panel stained toward the holder's colour, its letters untouched), the turf borders (`ReadOutline`: a map's line round its trees and closed edges, drawn from its layout and tile art, and its connections), the PC's item storage (gifts), new Pokémon into the PC boxes (`BoxMon`: prizes), the Nuzlocke writes (`Tidy`: Pokémon out of the party and boxes, the party refilled from the boxes), region map sections (`ReadAreas`, the ones with wild Pokémon and their boxes on the map: `Wild`), veterans' Pokémon and Pokédexes into a game (`VetMon`, `DexImport`) and the PPPPv1 and PPPPv2 Ribbons (`PatchRibbons`), the Nuzlocke nickname patch (`PatchNicknames`) and catch block (`PatchCatchBlock`, its RAM bitmap `CatchBlockWrite`), evolution families (`Family`), the player's position (Where), the battle on screen and the type chart (battle advice), the party menu's cursor (`ReadHover`) and a Pokémon sent out from the site (`Switcher`: presses the game's own buttons, looking before each one, never writes), the per-revision ROM table (player sprite sheets, note words, the region map), the 20 window frames (`Frames`, found by the table's shape) | nothing |

`backend/internal/arch_test.go` enforces the "may import" column for `platform`, `emu`, `wire`,
`fleet`, `worker`, `feed`, `turf`, `score`, `dex`, `ground`, `chat`, `alerts`, `report`, `watch`, `help`, `mentor`, `nuzlocke`, `link`, `veterans`, `carts`, `gen4`, `gen12` and `gen3`, and that only `cmd/` imports `app`. Add a row there when a new rule matters.

## Conventions

- **A module's surface** is its exported functions and types. Other modules call those; they never
  query its tables. A module that needs another's data asks for it in Go.
- **URLs live in one place.** `backend/internal/app/routes.go` is the table of every route the brain
  serves, with its guard (open, signed in, admin). Modules export plain `http.HandlerFunc`s and never
  write a URL. In the frontend, every call to the brain is a named function in `src/lib/api.ts`.
- **Files in a module**: `<module>.go` (the exported API), `http.go` (its handlers),
  `*_test.go` next to what they test.
- **No interfaces with one implementation.** An interface appears where a second implementation
  does, usually a fake in a test, and is declared by the package that uses it.
- **Migrations** live in `backend/migrations/NNNN_<module>_<what>.sql`, embedded and run by the brain
  on start.
- **Errors** are wrapped with context (`fmt.Errorf("pick side: %w", err)`) and turned into HTTP
  status codes in one place per module's `http.go`.
- **Config** is flat `PPPP_*` environment variables read once in `platform/config`; the chart sets
  them. No feature flag before a feature needs one.
- **Storage rule**: what happens is an event in a Redis Stream (AOF on the NAS, kept forever, days
  older than `PPPP_EVENTS_KEEP` archived to files); the Postgres tables a topic feeds are projections, rebuilt from their
  genesis copy and the events by `pppp3 replay`. A table no topic feeds yet: if losing it would
  hurt, it is in Postgres. The rest of Redis is what can be rebuilt or may be lost (sessions,
  presence, pub/sub, locks, stains, footprints). Saves, states and replay GIFs (`<data>/replays`,
  the brain's) are files on the NAS.

## Events

Spec: `docs/superpowers/specs/2026-12-14-events-design.md`. Each topic is a stream with one writer;
every event has `at`, `kind`, `pib`, `run` and JSON data. A projection's handler changes its tables
in the transaction that stores its offset, takes time from the event, never the clock, and reads no
other module's tables. Side effects (toasts, bells, broadcasts) are the brain's wiring only: a
replay makes none.

| Topic | Writer | Readers |
| --- | --- | --- |
| `ev:game` | `app`'s recorder: each report of an active run (`kind report`: the snapshot whole every 5 min per run, else the fields that changed, and the events) power cycles (`reset`), a veterans Pokédex about to be written into a game (`dex_import`: the next report that looks torn is taken whole), and what its hook decides from them: the game clear (`cleared`) and a USOABDNTT game over (`game_over`), and an admin starting a Pib over (`progress_reset`, `app/startover.go`: the run ends as `reset`, everything personal goes, turf stays) | `feed`, `turf`, `score`, `dex`, `veterans`, `nuzlocke` (one reader each, `app/game.go`); `runs`, `pibs` (cleared, game over, `progress_reset`); `report`, `mentor` (`progress_reset`) |
| `ev:player` | the site's actions, through each module's service (`events.Do`: append, then wait for its reader): access requests, Pibs joining, handles, sprites, modes, the welcome and first day tour (`toured`), runs started, claims, pack picks, the mentors' picks, drops and gifts, veterans withdrawals, avatars, alert kinds off, the Konami gift | `pibs`, `runs`, `report`, `mentor`, `veterans` (`app/player.go`) |
| `ev:delivery` | `app`'s delivery loops: each write into a game and how it went (gifts, mentors' gifts, veterans' Pokémon and Pokédexes: delivered, full, failed; the Nuzlocke tidy and catch block: asked and the outcome) | `report`, `mentor`, `veterans` |
| `ev:link` | `link` (`Record`, kept without waiting): Cable Club sessions started and ended (who, the trades, the battle results), invasions, declines and outcomes; `app`'s `invasion_won` (the winner's run and mode then) | `turf` (invasion points) |
| `ev:social` | `chat` (lines, deletes, the retention) and `ground` (notes, goods, removals) through `events.Do`; stain reactions and removals (kept) | `chat`, `notes` (`app/rest.go`) |
| `ev:admin` | mutes, mode overrides and v2's Trainer Scores (`pibs`), the veterans' imports (`veterans`), Mystery Gifts (`report`), system lines cleared (`chat`), and the record of console restarts, saves, closes, snapshot restores, cooldown resets and world resets | `pibs`, `veterans`, `report`, `chat` |
| `ev:world` | `app`'s clock (`app/world.go`): each daily tick at its time (`tick`; the one that opens a season carries its ×10 zones), then, once turf applied it, the handicap and each Pib's turf for the tick's achievements (`ticked`) and the spy targets (`spy`); the dev tools' forced tick and `season_reset`. Each once: the clock looks back in the stream before it appends | `turf` and `score` (merged with `ev:game` by id), `watch` (spy targets) |

Events older than `PPPP_EVENTS_KEEP` move to `<data>/events/<topic>/<yyyy-mm-dd>.jsonl.gz` (`pppp3
archive`, a daily CronJob); readers read those files, then Redis. `pppp3 replay` runs as a Job from
the suspended CronJob `<release>-replay`. `/metrics` has Redis's memory, each topic's length and oldest
event and each reader's lag.

A reader of several topics applies them in one order by stream id, so a report appended before a
tick is that tick's, live and on replay alike. A reader skips the kinds it has nothing to do with
(`Reader.Skip`) without a transaction. Each report carries its `Who` (the run, its Pib's mode,
mentors and counts, as the recorder read them) and each `ticked` the Who of every Pib: no reader
reads another module while applying. Every event about a Pib carries the Pib's permanent `uuid` beside its numeric id, and readers apply
it to the Pib with that uuid (`events.PibUUID`, `events.PibOf`, set by `app`). A reader that came
after its topic had events (`Reader.Late`:
`nuzlocke`) starts, and replays, from the topic's head when it first ran. Admin → Player History
lists one Pib's events across topics (archive too) and rebuilds their rows at a time in temporary
tables (`app/history.go`).
