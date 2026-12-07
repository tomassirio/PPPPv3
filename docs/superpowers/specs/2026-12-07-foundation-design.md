# PPPPv3 Foundation — design

Date: 2026-12-07. Status: approved in brainstorming, awaiting spec review.

PPPPv3 is "Magma vs Aqua": every Pib plays a private Ruby, Sapphire or Emerald on a server-side
mGBA console, and the two sides fight a turf war over Hoenn. The full feature set lives in the
design canvas (https://claude.ai/artifact/Cc3PR8sQZWcbLYVzpLdGFN, page "Feature list").
This spec covers only the **Foundation**, the first of eight sub-projects.

## Roadmap (one spec → plan → build cycle each)

1. **Foundation** — this document.
2. Sides and turf war: zones, influence, nightly settle, decay, sieges, weather.
3. Social: team chat, DMs, mentions, alerts bell and bubbles.
4. Personal play: Trainer Score, records, daily rewards, group Pokédex, season end.
5. Helping novices: What now?, battle advice, buddy system, Help me.
6. Link: Cable Club, Live 2v2 with bets, Wonder Trade.
7. v2 veterans: Johto box, Rookie/Normal modes.
8. Gags, full admin, look and motion polish.

## Foundation scope

In: Google allowlist login and access requests; pick side (Magma/Aqua) with the balance guard;
pick game (Ruby/Sapphire/Emerald); one private mGBA console per Pib with video, audio and input
on desktop and phone; park/resume; snapshots; crash restart; brain + workers; Gen 3 RAM/save
reader producing game events; ROM patch pipeline; Prometheus metrics and a Grafana dashboard;
minimal admin; deploy to the `ppppv3` namespace on turing-pi-server.

Out: everything in roadmap items 2–8.

## Stack

| Part | Choice | Why |
| --- | --- | --- |
| Backend | Go, one binary | Low RAM on Pi 4, cgo to libmgba, goroutine per stream |
| Emulator | libmgba (C), statically linked via cgo | Gen 3; per the canvas |
| Isolation | One OS process per console | A segfault loses one console, not all (v2 2026-11-30 crash) |
| Durable state | Postgres 16 | Relational turf, season and record data later |
| Ephemeral state | Redis 7 | Sessions, presence, pub/sub, locks; loss costs a reconnect only |
| Files | NAS PVC `/data` | ROMs, `.sav`, `.state` |
| Frontend | SvelteKit (Svelte 5 runes, TS, Vite), static SPA on nginx | Proven in v1/v2 |
| SQL | `golang-migrate` (embedded SQL) + `sqlc` | No ORM |
| Auth | `coreos/go-oidc` (Google) | Same allowlist model as v2 |
| Deploy | Helm on k3s, arm64 images on ghcr, GitHub Actions | v2 pattern |

## Architecture

```
browser ──wss──> nginx (SPA) ──> brain (1 pod)
                                   │ auth, API, websockets, game rules, events, metrics
                                   │ Postgres ⇄ Redis pub/sub
                                   ▼
                         worker pods (1 per node, 3 at start)
                           supervisor ──unix socket──> console process (libmgba)
                                                       one per Pib, restarted on crash
```

One binary, three subcommands: `pppp3 brain`, `pppp3 worker`, `pppp3 console`. The worker
starts consoles by re-executing its own binary with `console`, so one image carries everything.

### Console process

- Runs the GBA frame loop at 59.73 fps.
- Over its unix socket: sends frames and audio; receives input (button down/up), `peek`
  (copy named RAM regions between frames), `save` (write `.sav`), `state` (write `.state`),
  `pause`, `resume`, `quit`.
- Exits on socket close. The supervisor treats any unexpected exit as a crash: it reports it,
  starts a new process from the newest state, and the player sees "restarting…".

### Brain ⇄ worker

- Each worker holds one WebSocket to the brain at `/internal/worker`, authenticated by a shared
  secret from the env var `PPPP_WORKER_SECRET`.
- The brain places a new console on the least-loaded worker (by console count, then CPU) and
  records the placement in Redis `console:<pib>`.
- Player streams are reverse-proxied by the brain to the owning worker; the brain never decodes
  frames.
- Worker lost: the brain marks its consoles parked; the next play request places them again.

### Streams

- **Video:** 240×160 BGR555. Each frame is diffed against the previous one, deflated (Go
  `compress/flate`), and sent as one binary WebSocket message. The client inflates, applies it
  and draws via `ImageData` on a canvas. Unchanged frames are not sent. Target: ~1 ms CPU per
  frame on a Pi 4, 50–300 KB/s per viewer.
- **Audio:** s16 mono PCM at ~32 kHz, played through an AudioWorklet with a small jitter buffer.
- **Input:** button down/up messages, so held keys stay held (v2 lesson).

### Lifecycle (from v2)

- Paused after 2 minutes with no viewer.
- Parked (state written, process stopped) after 1 hour idle.
- Snapshot every 5 minutes; 36 kept per run (3 hours).

## Data

### Postgres

```
pibs            id, email UNIQUE, name, role (admin|pib), created_at, last_seen_at
access_requests email, note, status, created_at
cartridges      id, game (ruby|sapphire|emerald), sha1 UNIQUE, file, patches text[]
runs            id, pib_id UNIQUE, cartridge_id, side (magma|aqua), started_at
snapshots       run_id, taken_at, file, reason (auto|park|admin)
game_events     id, run_id, kind, payload jsonb, at
progress        run_id PK, badges, dex_seen, dex_caught, map_group, map_num, play_time, updated_at
```

- Side lives on `runs`, so a later season switch changes the run, not the Pib.
- **Side guard:** picking a side takes a transaction-scoped advisory lock, counts active Pibs per
  side, and rejects the pick if that side would then be ahead by 2 or more Pibs, or by more than
  15% of all active Pibs (canvas rule). Feature 2
  replaces head counts with days played; the guard is one function so that swap is local.
- `game_events` is append-only; later features read it instead of touching consoles.
- Nightly `pg_dump` CronJob to the NAS, as in `postgres-arr`.

### Redis

All keys carry a TTL or are pub/sub channels: `sess:*` (30 days, revocable per Pib),
`presence:*`, `console:<pib>` (worker, state), channel `events` (live fan-out).

### Files

```
/data/roms/<sha1>.gba                 admin upload; never served to browsers
/data/saves/<pib>/<run>.sav
/data/states/<pib>/<run>/<unix-ts>.state
```

Every write goes to a temporary file and is renamed into place. A `.state` file starts with a
small header holding the cartridge sha1 (after patches); loading a state whose sha1 does not
match the cartridge is refused (v2 `loadStateIfCurrent` lesson).

## Gen 3 reader

### Supported cartridges

One address table per supported revision, identified by ROM sha1. Uploading any other ROM is
refused with "unsupported revision, sha1 …". Address tables come from the pret symbol maps
(`pokeruby` for Ruby/Sapphire, `pokeemerald`) and live as Go constants, one file per revision.
The first revisions are the ones the admin owns; adding one is a new constants file.

### Package `gen3`

Pure Go over byte slices, no emulator dependency:

- `SaveBlocks(ram)`: R/S use fixed EWRAM save block addresses; Emerald follows
  `gSaveBlock1Ptr`/`gSaveBlock2Ptr`. Callers never see the difference.
- `Party(ram)`: decrypts each mon's substructures (key PID ^ OTID, order PID % 24) and verifies
  the checksum; a mon that fails is skipped, not misread.
- `Badges`, `Location` (mapGroup/mapNum and a zone name), `DexSeen`, `DexCaught`,
  `GameStats` (Emerald decrypts with the security key), `PlayTime`.
- `Diff(prev, cur) []Event`: badge, catch, level, faint, map change.

### Where it runs

The worker issues `peek` for the needed regions about once a second, runs `Diff` locally and
sends only events to the brain, which writes `game_events` and updates `progress`.

## ROM patch pipeline

- Patches apply in memory when a cartridge loads; the stored ROM never changes.
- Two forms: IPS files, and Go `[]BytePatch{Offset, Old, New}`. `Old` is checked before
  writing, so a patch for the wrong revision fails loudly.
- Patches are keyed by game and source sha1; the applied set is stored on `cartridges.patches`.
- The Foundation ships the pipeline and one trivial test patch. Content patches come later.

## Auth and security

- Google OIDC. A Pib signs in only if their email is in `pibs`; otherwise an access request is
  recorded. `PPPP_ADMINS` seeds admins.
- Session cookie: HttpOnly, Secure, SameSite=Lax. Mutating requests need the CSRF token.
- WebSocket upgrades check the session and the Origin header.
- `PPPP_DEV_LOGIN` enables a dev login; unset in production.
- A Pib's streams and inputs are accepted only for their own console (admins excepted).

## Frontend (Foundation screens)

- Sign-in, access request pending, pick side, pick game.
- Play: canvas, on-screen pad on phones, keyboard and gamepad (Gamepad API) on desktop.
- Admin: approve requests, upload cartridge, list consoles with Restart and Restore snapshot.
- Viewport rule from day one: layout height `100dvh` with an `svh` fallback; no JavaScript
  viewport measuring (v1 needed ten fixes for this).
- Canvas tokens (Bungee, side colours, window frame 13) as CSS variables; full look later.

## Errors

| Failure | Behaviour |
| --- | --- |
| Console crash | "restarting…" to the player, resume from newest state, `pppp_console_crashes_total` |
| Worker lost | Its consoles marked parked; placed again on next play |
| Save/state write fails | Console keeps running, retry with backoff, admin page alert, `pppp_write_failures_total` |
| State sha1 mismatch | Refuse load, fall back to the previous snapshot, admin alert |
| Unsupported ROM | Upload refused with the sha1 |

## Metrics

Brain and workers expose `/metrics` (Prometheus): consoles by state, per-console CPU seconds and
frame time, stream bytes, crashes, write failures, active websockets. turing-pi-server gains a
scrape job and a starter Grafana dashboard.

## Deploy

- Repo layout: `backend/` (Go), `frontend/` (SvelteKit), `chart/` (one Helm chart: brain,
  worker StatefulSet, frontend, Redis, Postgres, backup CronJob), `.github/workflows/deploy.yml`.
- CI: tests on PRs. On main: semver tag, buildx `linux/arm64` images
  `ghcr.io/tomassirio/ppppv3-backend` and `ppppv3-frontend`, `prod` environment approval,
  `helm upgrade --install` in namespace `ppppv3`.
- Postgres data on local disk pinned to turing-03's SSD (not NFS); nightly dump to the NAS.
- Workers: one per node via anti-affinity, 3 replicas at start.
- turing-pi-server PR, branched from origin/main: namespace and PV/PVC on NAS
  `/volume1/PPPPv3`; `apps.ppppv3.ppppv3-backend-env` in sops; `config/github/PPPPv3.yaml`;
  Prometheus scrape job; Grafana dashboard.
- Manual: create the NAS folder; Cloudflare Tunnel route `pppp-v3.tomassir.io` →
  `ppppv3-frontend.ppppv3:80`.

## Testing

- `gen3` unit tests against committed RAM/save dumps (no ROMs in the repo).
- Integration tests with testcontainers-go (Postgres, Redis): side guard, auth, placement.
- Console smoke test: boot each available ROM for 600 frames, assert a non-blank frame; skipped
  when ROMs are absent.
- vitest for the frame decoder.
- Before launch: capacity check of 10 consoles across 3 workers on the Pis, CPU per console logged.

## Docs rule

`CLAUDE.md` stays a short guide (how to build, run, test, conventions). Decisions go in
`docs/superpowers/specs/`. No "Done:" changelog in `CLAUDE.md`; git history is the changelog.
