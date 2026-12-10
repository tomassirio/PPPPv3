# Records, leaderboards and the Hall of Fame (4e, parts 2 and 3)

Part 1 was achievements (`2026-12-10-achievements-design.md`). This adds the server's memory: what
each Pib has done best, how they rank, and who won what.

## Records (personal bests)

Per Pib, all time (across runs since the world reset), never going down once set:

| id | Record | From |
|---|---|---|
| playtime | Playtime | the save's play clock, current run |
| owned | Pokédex owned | snapshot DexOwned |
| catches | Catches | the game's capture counter |
| shinies | Shinies held | snapshot Shinies |
| toplevel | Highest level | snapshot TopLevel |
| tower | Best Battle Tower streak | snapshot Tower (max of both) |
| trainers | Trainers beaten | snapshot Trainers bit count |
| ribbons | Contest ribbons | snapshot Contest |
| badges8 | Fastest to 8 badges | play-clock time when the 8th badge first showed (lower is better) |
| champion | Fastest Champion | play-clock time when GameClear first showed (lower is better) |
| turf | Turf points, best season | turf points earned in one season |
| streak | Longest report streak | daily claims |

- Stored in Postgres: `records (pib_id, id, value, at)`; updated on save reports (and at the tick
  for turf/streak) only when beaten. Reuse whatever achievements already compute (`Progress`,
  stored values) rather than reading the same thing twice.
- Speed records need the play clock at the moment a milestone first appears; record it then. Ones
  that cannot be known for the past start counting from the reset (the world is wiped before launch).

## Leaderboards

- The existing scoreboard (`/scoreboard`, sorts score/week/badges/dex/turf) gains a "Records" view:
  pick a record, see the top Pibs, with All / Magma / Aqua chips. Speed records rank ascending.
- Your own row is always shown (pinned at the bottom when outside the top).
- `GET /api/v1/records/board?id=&side=` and the trainer page's `GET` gains the Pib's records with
  their server rank.

## Trainer page

A "Records" section: each record, its value, when set, and the server rank ("#3"). Above
Achievements.

## Hall of Fame

A `/hall` page (in the rail, after Scores), newest first:

- **Seasons:** each closed season: number, dates, winning side (or draw), the map share, the prize,
  the top three turf earners of the winning side.
- **Grand Champions:** each cycle's Grand Champion(s) and the pack each picked.
- **Server firsts:** first badge, first Champion, first shiny, first Lv 100, first to 8 badges… the
  `first_*` events the Trainer Score already pays, plus the first holder of each gold achievement.
  Each with Pib, side and date.
- **Record holders:** the current #1 of every record.

Everything from data already stored (seasons, weeks, pack picks, trainer points' `first_*` rows,
achievements, records); add a table only if something cannot be derived. `GET /api/v1/hall`.

## Look

Matches the site. The Hall leans ceremonial: side colours, the pixel font for headings, gold for
firsts. Phones: one column, heights from CSS (`dvh`/`svh`) only.
