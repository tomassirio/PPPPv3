# Records, leaderboards and the Hall of Fame (4e parts 2 and 3): plan

Spec: `docs/superpowers/specs/2026-12-10-records-hall-design.md`.

## Where it lives

Records are the Score's memory, so they live in `score` next to achievements, and are written by
the same check (`Achieve`): it already holds the snapshot's values (`SnapHave`) and, at the tick, the
other modules' (`Counts`). The Hall is the seasons' memory, so it lives in `report` (seasons, prizes,
packs), with turf's podium and score's firsts and holders through funcs `app` wires. No new package.

| File | What |
|---|---|
| `backend/migrations/0020_score_records.sql` | `records (pib_id, id, value, at)` |
| `backend/internal/score/records.go` (+ test) | the table, `best` (one upsert that writes only a beaten record), `RecordBoard`, the card's records with ranks, `Firsts`, `Holders` |
| `backend/internal/score/achievements.go` | `Achieve` calls `best` with what it already read; `Counts.SeasonTurf` |
| `backend/internal/turf/seasons.go` | `SeasonBest(pib)`: the most turf points in one season; `Podium(from, to, n)`: each side's top n (MVPs is its top 1) |
| `backend/internal/report/hall.go` (+ test) | `Hall`: seasons with prize and podium, Grand Champions with their picks, firsts, holders |
| `backend/internal/app/…` | wiring, routes `GET /api/v1/records/board`, `GET /api/v1/hall` |
| `frontend/src/lib/api.ts`, `src/lib/score.ts` (+ test) | types, calls, `recordValue` formatting |
| `frontend/src/routes/trainer/[pib]`, `scoreboard`, `hall` | the Records section, the Records view, the Hall page; Hall in the rail after Scores |

## Records

| id | Stored? | Written |
|---|---|---|
| playtime | no: `scores.play_seconds` (the run's clock), the read unions it in | never: it would be beaten every report |
| owned, catches, shinies, toplevel, tower, trainers, ribbons | yes | a report's check, when beaten |
| badges8, champion | yes, lower is better | a report showing 8 badges / GameClear: the play clock then (the minimum is the first sighting) |
| turf | yes | the tick's check: `turf.SeasonBest` |
| streak | yes | every check (`Counts.Streak` is already read) |

Cost per report: one `INSERT … ON CONFLICT DO UPDATE … WHERE beaten` beside achievements' queries;
no row is written unless a record falls.

## Tasks

1. Migration, `records.go`: kinds table, `best`, read path with ranks (test: beaten only, lower is
   better, ranks, ties to the earlier).
2. Wire into `Achieve`; turf `SeasonBest`; `Counts.SeasonTurf` (test: a report and a tick set them).
3. `RecordBoard` + handler + route (test: side filter, my row pinned, ascending speed records).
4. Card gains `records` (test).
5. Turf `Podium`; score `Firsts`, `Holders`; report `Hall` + handler + route (test).
6. Frontend: api, formatting (test), trainer Records section, scoreboard Records view, `/hall`, rail.
7. Devseed: records, seasons, a pick, firsts. Screenshots on an isolated stack.
