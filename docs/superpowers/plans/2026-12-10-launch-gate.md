# Launch gate and world reset: plan

Spec: `docs/superpowers/specs/2026-12-10-launch-gate-design.md`.

1. **Config.** `PPPP_COMING_SOON`, `PPPP_LAUNCH_AT` (parsed in `PPPP_TURF_TZ`) in `platform/config`;
   chart `brain.settings` documents both. Test: parsing and a bad value.
2. **Gate in the brain.** `app/gate.go`: `gate{on, at}.closed(now)`, `GET /api/v1/gate`, and a guard
   on every signed-in route in `routes.go` (403 `{"error":"coming soon","launch_at"}` for
   non-admins, sockets included). Open routes (auth, status, gate, probes, worker link) stay open.
   `auth.Handlers.Closed`: Google and dev sign-in start no session for a non-admin while closed.
   Tests: routes table with the gate closed/open, admin passes; auth handlers refuse/allow.
3. **reset-world.** `app/reset.go`, `pppp3 reset-world --yes`: refuses without `--yes` or with the
   gate open; truncates every public table not on the keep list (RESTART IDENTITY, no CASCADE so a
   kept table pointing at a wiped one fails loudly), deletes `saves/ states/ archive/ replays/` under
   the data dir, deletes every Redis key but sessions; prints what went. Test on testcontainers
   Postgres/Redis seeded in kept and wiped tables.
4. **Frontend.** `api.gate()`, `ComingSoon.svelte` (Splash, countdown via `turf.countdown`, reload
   at zero, "Admin sign in" revealing the sign-in buttons from a shared `SignIn.svelte`); the layout
   shows it on every route while closed for non-admins.
5. **Verify** on an isolated stack, screenshots desktop and 390x844, PR with keep list and runbook.
