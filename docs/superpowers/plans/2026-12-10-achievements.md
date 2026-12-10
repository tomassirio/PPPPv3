# Achievements (4e part 1): plan

Spec: `docs/superpowers/specs/2026-12-10-achievements-design.md`.

## Where it lives

Achievements are Points, so they live in `score` (it owns the ledger): one Go table of entries, the
check, the list API. Counts from other modules come in through one func `app` wires (`score.Counts`),
the way `TurfOf` and `Dark` already do. No new package, no interface.

| File | What |
|---|---|
| `backend/migrations/0016_score_achievements.sql` | `achievements` (pib, id, unlocked_at) and `achievement_checks` (pib, the snapshot's values, at) |
| `backend/migrations/0017_ground_notes_left.sql` | `notes_left` (pib, n): notes expire and are capped per Pib, so "left 10" needs a counter; backfilled from the notes there now |
| `backend/migrations/0018_chat_system.sql` | `messages.system`: a line the server posts (gold unlocks) |
| `backend/internal/score/achievements.go` (+ test) | the table, `Achieve` (check, pay, unlock once), `Achievements` (the list) |
| `backend/internal/score/http.go` | `GET /api/v1/achievements?pib=` |
| `backend/internal/turf/…` | `Captures(pib)`: zones that flipped to the Pib's side at a tick with their points in (the report's "tipped"), and the heaviest one's weight; `OnTick` after ticks ran |
| `backend/internal/report/…` | `Streak(pib)`: best claim streak; `Feats(pib)`: a season prize (Pokémon) earned, a Grand Champion pack earned (full checks only: the tick's, a good's, the first) |
| `backend/internal/ground/notes.go` | `Feats(pib)`: notes left, most goods on one note; `OnGood(author)` |
| `backend/internal/feed/feed.go` | `Count(run, kind)`: blackouts |
| `backend/internal/chat/…` | `Announce(pib, text)`: a system line on Everyone |
| `backend/internal/alerts/alerts.go` | kind `achievement` |
| `backend/internal/app/…` | wiring: counts, after each report (in `score.Record`), after the tick, on a good; `OnUnlock` → alert + gold chat line |
| `frontend/src/lib/api.ts`, `src/lib/achievements.ts` (+ test), `routes/trainer/[pib]/+page.svelte` | the section, the header pills, the alert card, the chat system line |

## Counters

| Achievement | From | Backfilled? |
|---|---|---|
| badge1/4/8, champion, natdex, own50/100/200, catch100, shiny, lv50/100, trainers50, tower21/49, frontier, ribbons10 | the report's snapshot (stored in `achievement_checks` for checks without one) | yes: the next report |
| evolve10, hatch | `trainer_points` sources `evolve`, `hatch` (score's own ledger, deduped, torn reads dropped) | since 4a only (the ledger started then) |
| whiteout10 | `game_events` kind `blackout`, the current run (feed) | yes, the current run's |
| zone1, zone5x, zones10 | `turf_points` × `zone_days` (turf) | yes |
| season, grand | turf's seasons + `Earned` (report's prize rules) | yes |
| streak7, streak30 | `daily_claims.streak` (report) | yes |
| notes10 | `notes_left` (new) | only notes still on the map at launch |
| good10 | goods on the Pib's notes still on the map | only notes still on the map |
| lv50/lv100 | `TopLevel` is the party's: a Pokémon in the PC counts once it is back in the party | — |

## Tasks

1. Migrations + `score/achievements.go`: table, check (quiet first check), pay, list. Tests.
2. Counters in turf, report, ground, feed. Tests.
3. Chat `Announce`, alerts kind; app wiring (report, tick, good). Tests.
4. API + frontend: section, pills, alert card, chat system line. `npm run check && npm test`.
5. Isolated stack, screenshots, PR.
