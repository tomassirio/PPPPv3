# Launch gate and world reset

Before everyone may play, the world is wiped and the site shows "Coming soon". Admins
(`PPPP_ADMINS`) play and test behind it.

## Gate

- Config (ConfigMap, `chart/values.yaml`, documented beside the other flags):
  - `PPPP_COMING_SOON` ("true"/"false", default "false"): the gate is on.
  - `PPPP_LAUNCH_AT` (optional, `2006-01-02T15:04` in `PPPP_TURF_TZ`): the gate opens by itself at
    that moment. Empty: only the flag decides.
  - Closed = `PPPP_COMING_SOON` and (no `PPPP_LAUNCH_AT` or now before it).
- Enforced in the brain, not only in the page: while closed, a non-admin gets 403
  `{"error":"coming soon","launch_at":…}` on every `/api/v1` route except what signing in and the
  gate page need (auth/login/callback/logout, the public gate status), and the play and live sockets
  refuse them. A non-admin who signs in is signed straight out again (no session kept) and lands on
  the page. Admins are unaffected.
- `GET /api/v1/gate` (no auth): `{closed, launch_at}`.
- Frontend: while closed and you are not an admin, every route shows the Coming soon page: the
  PPPP logo, Magma vs Aqua, a live countdown to `launch_at` when set ("Soon" without), and a small
  "Admin sign in" link. When the countdown ends the page reloads and the gate is asked again.
- The dev login (`PPPP_DEV_LOGIN`) obeys the same rule for non-admin accounts.

## World reset

`pppp3 reset-world --yes`, run once by hand (`kubectl --context turing -n ppppv3 exec -it
ppppv3-brain-0 -- /pppp3 reset-world --yes`).

- Refuses without `--yes`, and refuses while the gate is open (closed = the same rule as above).
- Wipes game progress: every Postgres table except a keep list (Pibs and their sides/handles,
  admins, the allowlist and access requests, cartridges/ROM metadata, v2 Trainer Scores, migration
  bookkeeping). A keep list, not a delete list, so tables added later are wiped too; the
  implementer confirms the exact keep list against the schema and lists it in the PR. Sequences
  restart.
- Deletes the saves and save states under `PPPP_DATA_DIR` (never ROMs) and flushes the Redis keys of
  game state (positions, consoles, presence, caches); sessions may stay.
- Prints what it wiped (tables, row counts, files) and asks nothing else.
- Consoles: the command expects the workers idle; it says so and the runbook line says to scale
  workers to 0 first (or the command parks every console itself if that is simpler).
- After a reset everyone starts a new game on their next /play, like a first sign-in.
