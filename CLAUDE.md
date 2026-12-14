# PPPPv3

Magma vs Aqua: every Pib plays a private Ruby, Sapphire or Emerald on a server-side mGBA, and the two
sides fight a turf war over Hoenn. Design canvas: https://claude.ai/artifact/Cc3PR8sQZWcbLYVzpLdGFN

This file is a guide, not a changelog: git history is the changelog, decisions go in
`docs/superpowers/specs/`. Keep it short.

## Layout

- `backend/` Go: one binary `pppp3`, a role per process. Module map and rules: `docs/architecture.md`.
- `frontend/` SvelteKit 3 SPA (Svelte 5 runes, TS), static on nginx.
- `chart/` one Helm chart: brain, workers (one per node, run the consoles), frontend, Postgres, Redis
  (append-only file on the NAS claim: the event streams live there).
- `.github/workflows/ci.yml` tests PRs; main releases and deploys to k3s namespace `ppppv3`.

## Run locally (macOS)

Open it as `http://127.0.0.1:5173`, not `localhost`: Google's redirect URI and the cookie are for
that host.

```
cp .env.example .env                      # once: Google client, your email in PPPP_ADMINS
backend/third_party/mgba.sh               # once: libmgba into backend/.mgba (needs cmake)
docker compose up -d                      # Postgres :5432, Redis :6380
cd backend && set -a && . ../.env && set +a && go run ./cmd/pppp3 brain   # :8080, consoles in-process
cd frontend && npm run dev -- --host 127.0.0.1 --port 5173                # proxies /api and /ws to :8080
```

## Deploy locally (Docker Desktop Kubernetes)

The real chart on the Mac. Always name the context: the default one may be the Pis (`turing`).

```
docker build -t ppppv3-backend:local --build-arg PPPP_VERSION=local backend
docker build -t ppppv3-frontend:local frontend
helm --kube-context docker-desktop upgrade --install ppppv3 ./chart -n ppppv3 --create-namespace -f chart/values-local.yaml --wait
kubectl --context docker-desktop -n ppppv3 rollout restart sts/ppppv3-brain sts/ppppv3-frontend   # after rebuilding `local`
kubectl --context docker-desktop -n ppppv3 port-forward svc/ppppv3-frontend 8083:80                      # http://127.0.0.1:8083
```

A port-forward dies with the pod it points at: start it again after a rollout. Locally there is no
Google: the home page shows a dev sign-in form (any email, tick Admin to be one), because
`values-local.yaml` turns on `devLogin` and no Google secret exists in Docker Desktop.

## Test

Backend tests start Postgres and Redis containers (testcontainers): Docker must be running.
Emulator tests boot the `.gba` files in `PPPP_TEST_ROMS` and skip without it.
The weather ROM test also needs `<rom name>.sav` next to a ROM, saved on a town or route.

```
cd backend && gofmt -l . && go vet ./... && PPPP_TEST_ROMS=~/Downloads go test -count=1 ./...
cd frontend && npm run check && npm test
helm lint chart
```

## Rules

- `main` is protected: every change goes through a PR with the `test` check green.
- Follow the module rules in `docs/architecture.md`; `backend/internal/arch_test.go` enforces them.
- Lazy first: stdlib before a dependency, no interface with one implementation, no config before it
  varies. Deliberate shortcuts carry a `ponytail:` comment naming the ceiling.
- Storage: what happens → an event in a Redis Stream (`ev:*`); the tables it feeds are projections
  (`docs/architecture.md` "Events"). Not an event yet and it hurts to lose → Postgres. Rebuildable →
  Redis. Saves, states, ROMs → files.
- Never commit ROMs, saves or secrets. Secrets live in turing-pi-server (sops).
- Chart workloads are StatefulSets, never Deployments.
- Phones: page height from `100dvh`/`100svh` in CSS, never measured in JS.

## Deploy

Push to main → version tag → arm64 images `ghcr.io/tomassirio/ppppv3-{backend,frontend}` → approve
the `prod` environment → `helm upgrade --install ppppv3 ./chart -n ppppv3`. turing-pi-server owns the
namespace and the CI secrets (`config/github/PPPPv3.yaml`). Public URL: Cloudflare Tunnel route to
`ppppv3-frontend.ppppv3:80`.

Rebuild from events (every projection table back to its genesis copy, then every event: one
transaction, safe with the brain up) in a Job of its own, never exec'd in the brain (it would take
the brain's CPU): `kubectl --context turing -n ppppv3 create job --from=cronjob/ppppv3-replay
replay-$(date +%s)` replays `all`; then `kubectl … logs job/replay-…` (each table's rows before and
after). Dry run first (rolls back): `kubectl … create job --from=cronjob/ppppv3-replay replay-dry
--dry-run=client -o json | jq '.spec.template.spec.containers[0].args=["replay","all","--dry-run"]' |
kubectl … create -f -`. One reader: `pibs|runs|feed|turf|score|dex|veterans|watch|report|mentor|nuzlocke|chat|notes`.
Rows the log shows changing on a dry run are what the live tables lost; `TestPlayerReplayIsDeterministic`
proves a truncate-and-replay of every table on testcontainers. One Pib's events and their rows at a
time: Admin → Player History.
The `ppppv3-archive` CronJob moves events older than `PPPP_EVENTS_KEEP` to `<data>/events` daily.

v2 Trainer Scores (team strength), once: export `email,score` from v2's Redis (`pibs:trainer:<email>`
hashes, field `score`) and pipe it in: `kubectl --context turing -n ppppv3 exec -i ppppv3-brain-0 -- /pppp3 import-v2 - < scores.csv`.
The imports are `ev:admin` events the running brain applies: run them in the brain's pod.

Veterans (rewards from v1 and v2), once each, read-only on the old data. v2's saves stream as a tar
straight from v2's pod; v1's from its archive on the Mac:
`kubectl --context turing -n ppppv2 exec ppppv2-backend-0 -- tar -C /data/saves -cf - . | kubectl --context turing -n ppppv3 exec -i ppppv3-brain-0 -- /pppp3 import-veterans-v2 -`
`kubectl --context turing -n ppppv3 exec -i ppppv3-brain-0 -- /pppp3 import-veterans-v1 - < ~/Workspace/Personal/PPPP/data/v1-archive-20261123/backend-data.tgz`
v1's players (only they get the Veterans tab's v1 rewards) are its Redis allowlist's keys: load the archived
Redis in a throwaway container, export, import (the file holds emails: delete it after, never commit it):
`mkdir /tmp/v1r && tar -xzf ~/Workspace/Personal/PPPP/data/v1-archive-20261123/redis-data.tgz -C /tmp/v1r && docker run -d --rm --name v1redis -v /tmp/v1r:/data redis:7 redis-server --appendonly yes`
`sleep 2; docker exec v1redis redis-cli --raw hkeys allowlist > /tmp/v1-players.txt; docker stop v1redis`
`kubectl --context turing -n ppppv3 exec -i ppppv3-brain-0 -- /pppp3 import-veterans-v1 players - < /tmp/v1-players.txt && rm -r /tmp/v1-players.txt /tmp/v1r`
Running any again replaces what it stored; reset-world keeps them. The v2 Trainer Scores above give the v2
tag its tier.

Launch: `PPPP_COMING_SOON: "true"` (and `PPPP_LAUNCH_AT`) in `chart/values.yaml` shows Coming soon to all
but admins. With the gate closed, wipe the world once (keeps Pibs, requests, cartridges, ROMs, sessions;
everyone picks a side again). It refuses while a worker is linked:
`kubectl --context turing -n ppppv3 scale sts/ppppv3-worker --replicas=0`, then
`kubectl --context turing -n ppppv3 exec -it ppppv3-brain-0 -- /pppp3 reset-world --yes`, then
`kubectl --context turing -n ppppv3 rollout restart sts/ppppv3-brain` and scale the workers back to 3.
