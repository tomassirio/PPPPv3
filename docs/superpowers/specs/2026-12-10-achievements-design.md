# Achievements (4e, part 1)

Roadmap 4 "records" split in three: achievements (this), records and leaderboards, Hall of Fame.
Achievements are badges a Pib unlocks for milestones, in three tiers, worth Trainer Score points.

## Decisions (user)

- Reward: Trainer Score points through the existing ledger: bronze 5, silver 15, gold 40.
- Launch: retroactive. A Pib's first check after launch unlocks everything already reached quietly
  (no bubble, no alert, no chat). After that every unlock is announced.
- Announce: the Pib always gets an in-game bubble and an alert; gold also posts one line in public
  chat ("TOMAS unlocked Champion!").

## The list

Ids are stable (rows reference them); names and hints are copy.

| id | Name | Tier | Unlocks when |
|---|---|---|---|
| badge1 | First Badge | bronze | 1 gym badge |
| badge4 | Halfway There | silver | 4 badges |
| badge8 | Eight Badges | gold | 8 badges |
| champion | Champion | gold | entered the Hall of Fame (GameClear) |
| natdex | National Dex | silver | the National Dex flag |
| own50 | Collector | bronze | 50 species owned |
| own100 | Researcher | silver | 100 species owned |
| own200 | Professor | gold | 200 species owned |
| catch100 | Catch 'Em | silver | 100 captures (the game's counter) |
| hatch | First Hatch | bronze | an egg hatched |
| evolve10 | Evolutionist | bronze | 10 evolutions seen |
| shiny | Shiny! | gold | a shiny in the party or PC |
| lv50 | Seasoned | bronze | a Pokémon at Lv 50 |
| lv100 | Lv 100 | gold | a Pokémon at Lv 100 |
| trainers50 | Trainer Slayer | silver | 50 trainers beaten |
| tower21 | Tower Climber | silver | a Battle Tower streak of 21 |
| tower49 | Tower Master | gold | a Battle Tower streak of 49 |
| frontier | Frontier Brain | gold | any Frontier symbol (Emerald) |
| ribbons10 | Star Performer | silver | 10 contest ribbons |
| whiteout10 | Whited Out | bronze | 10 blackouts |
| zone1 | Flag Planted | bronze | first turf zone captured |
| zone5x | High Ground | silver | captured a zone of weight 5 or more |
| zones10 | Conqueror | silver | 10 zone captures |
| season | Season Winner | gold | on the winning side of a season (earned a season prize) |
| grand | Grand Champion | gold | a Grand Champion |
| notes10 | Graffiti | bronze | left 10 notes |
| good10 | Wise Words | silver | one note found good by 10 Pibs |
| streak7 | Regular | silver | a 7-day report streak |
| streak30 | Devoted | gold | a 30-day report streak |

<!-- Not fully retroactive (implementation): evolve10 and hatch count the Points ledger, which began at
4a; whiteout10 counts the current run's blackouts; notes10 starts from the notes on the map at launch
(older ones expired: a notes_left counter from then on) and good10 sees only notes still on the map;
lv50/lv100 read the party's top level, so a Pokémon kept in the PC counts once it is back in the
party. -->

The implementer may add up to two more from data already tracked if a group looks thin, never more.
Counters that are not stored today (evolutions, hatches, blackouts, zone captures, notes left) are
counted from the existing event/ledger tables if they hold them; when one is missing, the cheapest
durable counter is added. Anything that cannot be known retroactively unlocks from launch on, and
the spec's list says so in a comment.

## Shape

- Rules in code: one table of entries (id, name, hint, tier, group, check). A check reads a
  `Progress` value: the latest save snapshot plus counts from Postgres. Progress also gives the
  locked badge's progress number ("63/100") where there is one.
- Checked on every save report (where Trainer Score awards are made) and after the daily tick (turf,
  seasons, streaks). Notes "good" counts are checked when a good is given.
- Postgres: `achievements (pib_id, id, unlocked_at, PRIMARY KEY (pib_id, id))`. Points: ledger rows
  with source `achievement`, paid once per (pib, id) like the other once-only sources.
- Quiet backfill: a Pib with no achievement check recorded yet unlocks silently on their first check.
  Its points are ledger source `achievement_backfill`: in the Pib's Points, not in this week's (no
  launch-day jump on the weekly sort).
- Announce through what exists: the bubble/alert path the gifts and mentions use, and the chat
  system line the server already posts for server firsts (if there is one; otherwise a plain public
  chat line from the system).

## Screens

- Trainer page: an "Achievements" section, a grid grouped (Journey, Collector, Battler, Turf,
  Habits), unlocked in tier colours with the date, locked greyed with the hint and progress.
- Profile/trainer header: the Pib's three rarest unlocked as pills (gold before silver before
  bronze, rarest across the server first).
- `GET /api/v1/achievements?pib=` gives the list with unlocked/at/progress and how many Pibs have each.
