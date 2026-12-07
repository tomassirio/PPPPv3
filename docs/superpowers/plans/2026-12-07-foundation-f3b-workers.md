# Foundation F3b: Workers — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Consoles leave the brain pod. `pppp3 worker` pods (one per node) run them; the brain
places each Pib's console on the least-loaded worker and relays the player's stream.

**Architecture:** F3's console supervisor (process start, socketpair, states, crash restart,
lifecycle, game reader) moves unchanged from `fleet` to a new package `worker`, which adds the
brain link: one WebSocket per worker to the brain's `/internal/worker`, `Authorization: Bearer
$PPPP_WORKER_SECRET`. `fleet` becomes the brain half with the same API (`Watch`, `Viewer.Press`,
`Viewer.Close`, `Stop`, `Collectors`, `OnProgress`): it places, fans out to viewers and forwards
input. The brain never decodes a frame: it reads the link's envelope and copies the payload.

Spec: `docs/superpowers/specs/2026-12-07-foundation-design.md` (Architecture, Brain ⇄ worker,
Errors). Previous: F3 (play), F4 (gen3 reader), F5 (lifecycle).

## Protocol

One binary WebSocket message per `wire` message, wrapped: `[kind][pib u64 LE][payload]`
(`wire.Pack` / `wire.Unpack`). Kinds are `wire`'s, plus:

| Kind | Way | Payload |
| --- | --- | --- |
| `Watch` 'W' | brain → worker | the cart as JSON (ROM included): the brain's first viewer of this Pib |
| `KeyFrame` 'k' | brain → worker | another viewer joined: send a whole frame |
| `Press` 'b' | brain → worker | `[down 0/1][button name]` |
| `Unwatch` 'w' | brain → worker | the brain's last viewer left: lifecycle takes over (pause, park) |
| `Video`, `Audio` | worker → brain | relayed to viewers as they are |
| `Restarting` '!' | worker → brain | the console crashed and comes back |
| `Dropped` 'D' | worker → brain | the worker's viewer was dropped (link too slow, console gave up): the brain drops its viewers |
| `Progress` 'g' | worker → brain | `{run, snapshot, events}` JSON (pib 0) → `fleet.OnProgress` → feed |
| `Admin` 'Z' | brain → worker | `{op, run, stamp}`: list, restart, snapshots, restore (the admin page) |
| `Answer` 'z' | worker → brain | `{err, data}` to the last `Admin` (one at a time per link) |

`Dropped` carries the reason for the player ("Restored to an earlier save by an admin").

On the worker, the brain's interest in a Pib is one local `Viewer`: `Watch` makes it, `Unwatch`
closes it, so F5's lifecycle (pause after 2 min, park after 1 h unwatched) runs unchanged.

## Decisions (the lazy reading of the spec)

- **Placement lives as long as the link.** Least loaded = fewest consoles placed on it; a Pib stays
  on its worker until the link goes. Link lost, on either side: the worker parks every console
  (`Stop`: a state each) before it connects again; the brain forgets the worker's placements and
  drops their viewers, who reconnect and are placed again. So a console is on one worker at a
  time without a shared record: Redis `console:<pib>` is not needed and not written.
  `ponytail:` parked consoles still count as load until the link restarts (every deploy); CPU is
  not a tie-break.
- **Brain restart = every console parks and boots again** (seconds; the newest state is the park's).
- **Local dev:** with `PPPP_WORKER_SECRET` empty the brain makes up a secret and runs a worker in
  its own process over the same link (`PPPP_BRAIN_URL`, default `ws://127.0.0.1:8080`), so
  `go run ./cmd/pppp3 brain` alone still plays.
- **Files:** workers mount the NAS PVC like the brain (`data` values, subPath `data`): saves and
  states stay at `/data/{saves,states}`; ROMs stay brain-only and travel in `Watch`.
- **Admin (F5's console list):** `List` asks every worker; `Restart` the Pib's; `Snapshots` and
  `Restore` place the Pib first if it is not, and ask that worker, so a restore parks the console
  wherever it runs and the next play boots on the same worker from the restored state.
- **Metrics:** workers serve `/healthz` and `/metrics` (consoles by state, crashes, writes, stream
  bytes); the brain keeps `pppp_viewers` and adds `pppp_workers`.
- **Modules:** `worker` may import `platform`, `wire`, `gen3`; `fleet` may also import `worker`
  (the `Cart` type).

## File map

```
backend/internal/wire/wire.go           + link kinds, Pack, Unpack
backend/internal/worker/worker.go       moved from fleet/fleet.go (+ Viewer.KeyFrame; Stop forgets consoles)
backend/internal/worker/metrics.go      moved from fleet/metrics.go (viewers gauge → brain)
backend/internal/worker/link.go         Link: dial, serve the brain, park on loss, reconnect
backend/internal/fleet/brain.go         Fleet: links, placement, viewers, relay
backend/internal/fleet/http.go          Play (Watch can fail: no worker) + Worker (the link)
backend/internal/app/{brain,worker,routes}.go, platform/config, cmd/pppp3/main.go
chart/templates/worker.yaml             StatefulSet (anti-affinity), Service, Secret (lookup + keep)
```

## Tasks

- [x] **1. wire:** link kinds, `Pack`/`Unpack` + test.
- [x] **2. worker:** `git mv` the supervisor and its tests; `Link` + a test against a fake brain
  (real console, skips without `PPPP_TEST_ROMS`): watch → video and audio, press → keys, link closed
  → parked with a state.
- [x] **3. fleet:** brain half + tests against a fake worker (no ROM needed): placement by load,
  watch/keyframe/press/unwatch, relay, progress, bad secret 401, worker lost → viewers dropped,
  no worker → `ErrNoWorker`.
- [x] **4. app, config, main:** `worker` role, in-process worker, routes, arch_test rules.
- [x] **5. chart:** worker StatefulSet, brain back to small resources, values-local 1 worker.
- [x] **6. docs:** architecture.md, CLAUDE.md.
