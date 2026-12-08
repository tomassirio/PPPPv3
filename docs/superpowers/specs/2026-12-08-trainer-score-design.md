# PPPPv3 Trainer Score (4a) — design

Date: 2026-12-08. Status: the user's decisions folded in, approved.

Roadmap item 4, "Personal play", is split: **4a Score** (this spec), then 4b group Pokédex, 4c daily
rewards, 4d season end, 4e records. Achievements get a later spec of their own. The design canvas
(boards ScoreDesk, ScorePhone, ProfileDesk, ProfilePhone) is the look; where it disagrees, the
decisions below win. v2's `TrainerScoring.java` and `PowerRating.java` are the precedent: the Score
is their port to Gen 3.

## Decisions

- **Two numbers per Pib.** The **Trainer Score** (0–1000) says how far a run has got and never
  drops. **Points** are uncapped and competitive: one row per award, each award paid once. Points
  are not turf points: turf points fight over zones, Points rank Pibs.
- **One run per Pib.** `/run/switch` and its UI go. The game is picked once, when joining. A Pib
  with several runs keeps the one with the most progress (below).
- **Species tiers**, from v2's Power Rating, over the national 386:

  | Tier | Name | Points | Who |
  | --- | --- | --- | --- |
  | S+ | Titan | 100 | Groudon, Kyogre, Rayquaza, Mewtwo, Lugia, Ho-Oh |
  | M | Mythical | 100 | Jirachi, Deoxys, Mew, Celebi |
  | S | Legendary | 85 | Regirock, Regice, Registeel, Latias, Latios, the birds, the beasts |
  | A | | 70 | base-stat total ≥ 525 |
  | B | | 45 | 480–524 |
  | C | | 30 | 420–479 |
  | D | | 20 | 340–419 |
  | E | | 10 | 300–339 |
  | F | | 5 | under 300 |

  Base-stat totals are read from the ROM (`gBaseStats`; Emerald's is named `gSpeciesInfo`). A small
  hand-adjust map in Go moves the obvious few: Slaking down to B (Truant: it acts every other turn),
  Azumarill and Medicham up to B (Huge Power, Pure Power double their Attack), Shedinja up to C
  (Wonder Guard). An unknown species is F; before a cartridge is uploaded every species but the
  named legends is F.
  "Legendary" below means S+, M or S.
- **Ranking:** `score × 10,000 + points`; ties go to whoever reached their Score first.
- **Strength** is the Score now (below); the handicap and the 15% guard keep their rules.
- **Title toasts are private.** A Pib whose title changes gets a toast on the live socket; nobody
  else is told.
- **No backfill.** Existing runs get their Score at their first read after 4a; no Points for
  anything done before 4a. Server firsts start at 4a.

## Scope

In: one run per Pib (migration, archive, no switch); the new game reads; the Score and its title;
Points and server firsts; the strength change; `/scoreboard` and `/trainer/[pib]`; the title toast.

Out: achievements (their own spec); 4b–4e; link history; rank-change arrows (▲2), medals and "days
at #1" (they need rank history); "Turf MVP"; the canvas profile's Overview, Achievements and Link
tabs, nature and ability on party cards, "Watch live"; "You: 25 points to #4". Later items (4b–4e,
achievements, link) pay into the same Points with their own sources.

## One run per Pib

Migration `0010_runs_one_per_pib.sql`:

- **Which run stays:** per Pib, the run with the most progress, by its `progress` row: badges, then
  Pokédex caught, then play time, then the active run, then the newest. A run with no `progress` row
  counts zero.
- The kept run is `active`; every other run is set `active = false` and **is the archive**: its row
  stays, so everything that points at it keeps its history. `runs_pib_game_key` (one run per game)
  is dropped. One run per Pib is enforced by the existing partial unique index `runs_one_active`
  (one active run per Pib) plus `runs.Start` refusing a Pib who has any run; no code path makes an
  inactive run any more.
- **Rows that reference a dropped run:** `game_events` and `progress` stay on it (history, read by
  run id). `turf_points` stay on it: points stay with the side that earned them, as after a switch.
  `turf_pibs` (one row per Pib, the latest report) is pointed at the kept run, with its side and
  game; badges and top level are corrected by the next report. No newer table references runs
  (`alerts`, `chat_lines`, `notes`, `note_goods` hold Pibs). The new `scores` and `trainer_points`
  only ever see kept runs.
- **Files:** the brain, on every start, moves each inactive run's `saves/<pib>/<run>.sav` and
  `states/<pib>/<run>/` to `archive/saves/…` and `archive/states/…` under `PPPP_DATA_DIR` (the NAS
  share every worker mounts). Nothing is deleted; a move that finds nothing does nothing.
  `ponytail:` a worker parking an old console during the same rollout may write one last state
  after the move; the next brain start moves it.
- **No switch:** `POST /api/v1/run/switch`, `runs.Switch`, `pibs.MarkDefected` and the switch UI on
  `/start` are removed; `/start` sends a Pib with a run to `/play`. `pibs.defected_at` stays (the
  Defector tag on the team page is history).

## Reading the game (gen3)

All addresses and offsets from pret: `include/global.h`, `include/constants/flags.h`,
`include/pokemon.h`, `include/pokemon_storage_system.h` of pokeruby and pokeemerald, and their `.sym`
files (symbols branch: `pokeruby.sym`, `pokeruby_rev1.sym`, `pokeruby_rev2.sym`,
`pokesapphire*.sym`, `pokeemerald.sym`). RAM addresses agree across the R/S revisions.

| What | Ruby / Sapphire | Emerald |
| --- | --- | --- |
| Pokédex seen (SaveBlock2 `pokedex.seen`) | `0x5C` | `0x5C` |
| Hall of Fame (`FLAG_SYS_GAME_CLEAR`) | flag `0x804` | flag `0x864` |
| National Dex (`FLAG_SYS_NATIONAL_DEX`) | flag `0x836` | flag `0x896` |
| Elite Four (`FLAG_DEFEATED_ELITE_4_*`) | flags `0x4DD`–`0x4E0` | flags `0x4FB`–`0x4FE` |
| Frontier symbols (`FLAG_SYS_TOWER_SILVER` … `PYRAMID_GOLD`) | — | flags `0x8C4`–`0x8D1` |
| Key items pocket (SaveBlock1, `ItemSlot`s: id, quantity) | `0x5B0`, 20 | `0x5D8`, 30 |
| TM case (HM01–08 are items 339–346) | `0x640`, 64 | `0x690`, 64 |
| Berry trees (SaveBlock1 `berryTrees[128]`, 8 bytes, stage at +1, low 7 bits) | `0x1608` | `0x169C` |
| Own secret base (`secretBases[0].secretBaseId` ≠ 0) | `0x1A08` | `0x1A9C` |
| Battle Tower record streaks (SaveBlock2) | `battleTower.recordWinStreaks[2]` at `0x560` (Lv. 50, Lv. 100) | `frontier.towerRecordWinStreaks[4][2]` at `0xCF0` (best of the 4 battle modes per level mode) |
| PC boxes (`PokemonStorage.boxes[14][30]`, 80-byte `BoxPokemon` from `+4`) | `gPokemonStorage` `0x020300A0` | `*gPokemonStoragePtr` (`0x03005D94`) |
| Base stats (ROM, 28 bytes per internal species, the first 6 the stats) | `gBaseStats`: Ruby `0x081FEC18`, 1.1/1.2 `0x081FEC30`; Sapphire `0x081FEBA8`, 1.1/1.2 `0x081FEBC0` | `gSpeciesInfo` `0x083203CC` |

- **Every Pokémon held:** party and PC boxes are decoded with the party's decryption (the 80-byte
  head is the same); eggs are skipped. From them: the species held (national), the **shinies**
  (`(otId_hi ^ otId_lo ^ pid_hi ^ pid_lo) < 8`) by personality, and the **contest ribbons** (misc
  substructure `+8`, five 3-bit ranks: Cool, Beauty, Cute, Smart, Tough; rank n = n ribbons).
- **Species → National Dex** for the Hoenn species (internal 277–411) is a static table generated
  from pokeemerald's `sSpeciesToNationalPokedexNum` and checked against each ROM's own table. The
  202 Hoenn Dex entries are `sHoennToNationalOrder`'s first 202.
- **Key items:** the game's own list is the item table's key pocket (pret `src/data/items.h`,
  `items_en.h`) minus what a player cannot get without an event or another game: the Eon, Mystic and
  Aurora Tickets, the Old Sea Map, the Red and Blue Orbs (never handed over) and Emerald's FireRed
  imports (349–374 but the Powder Jar). Ruby/Sapphire: 26 items (259–288 but 267, 275–277).
  Emerald: those 26 plus the Powder Jar and the Magma Emblem: 28. A ROM test checks each is in the
  ROM's key pocket.
- **Not readable, and what replaces it:** `GAME_STAT_PLANTED_BERRIES` exists but the games never
  increment it, and nothing counts harvests. Planting and picking are read from the berry trees: a
  tree going from no berry (stage 0) to planted (1) is a plant; from berries (5) to no berry is a
  pick. `ponytail:` an unpicked tree that dies of old age reads as a pick (1 point, capped daily).
  The Score's "berries planted" comes from the Points ledger (a `plant` row exists), not the
  snapshot.

**New Diff events** (between two reads of one console session, as today):

| Event | When | Data |
| --- | --- | --- |
| `seen` | a Pokédex seen bit sets | `dex` |
| `evolve` | a party Pokémon (same personality) changes species | `personality`, `dex` |
| `hatch` | a party egg (same personality) is no longer an egg | `personality`, `dex` |
| `shiny` | a shiny personality is held (party or PC) that was not | `personality` |
| `e4` | an Elite Four flag sets | `member` 1–4 |
| `champion` | the game-clear flag sets | — |
| `ribbon` | a party Pokémon's contest rank rises | `personality`, `category` 0–4, `rank` 1–4 (one event per rank gained) |
| `tower` | a record streak rises | `mode` 0–1, `from`, `to` |
| `frontier` | a symbol flag sets | `symbol` 0–13 (facility × 2 + gold) |
| `base` | the own secret base appears | — |
| `berry` | a tree is planted or picked | `tree`, `action` `plant` / `pick` |

The `level` event gains `personality` and `from` (the level before).

## Trainer Score (0–1000)

Every part keeps its best value ever, as v2's `best`: the score never drops; depositing, trading or
losing a Pokémon never takes anything back. The total is the sum of the parts' bests.

| Part | Max | Rule |
| --- | --- | --- |
| Story | 200 | 15 per badge (120), Hall of Fame 50, National Dex 30 |
| Pokédex | 400 | `400 × Σ(pts × (9·caught + seen)) ÷ (10 × Σpts)` over the 202 Hoenn species (seen includes caught); Jirachi and Deoxys are left out of the denominator, so they are a bonus; capped at 400 |
| Team | 150 | the party's best six by tier pts × level, summed, `× 150 ÷ 60,000` (eggs excluded) |
| Key items | 100 | 6 per HM in the TM case (48) + `52 × key items held ÷ the game's list` |
| Side | 100 | contest ribbons over party and PC 2 each (max 50); best record streak: ≥ 7 → 10, ≥ 21 → 20, ≥ 49 → 30 (Emerald: or 10 per Frontier symbol, whichever is more, still max 30); own secret base 10; a berry ever planted 10 |
| Rarities | 50 | 10 per shiny held (max 30), 2 per legendary species held (max 20) |

All maths in integers, each part rounded down (v2).

**Titles:**

| Score | Title | Grade | Also needs |
| --- | --- | --- | --- |
| 0 | Youngster | F | |
| 100 | Bug Catcher | E | |
| 200 | Ace Trainer | D | |
| 300 | Gym Leader | C | |
| 450 | Elite Four | B | |
| 600 | Champion | A | Hall of Fame |
| 800 | Sky Pillar Legend | S | Hall of Fame |
| 920 | Pokémon Master | S+ | Hall of Fame and the Hoenn Dex caught: its 200 species without Jirachi and Deoxys (the game's own diploma rule) |

A Pib short of a requirement gets the highest title it meets. Titles are shown with the side:
"Magma Ace Trainer".

**When:** the brain's recorder (the progress hook) updates the Score from every report. A report
whose parts are lower than the bests changes nothing. Storing fails: logged, the bests stay.

## Points

One row per award in `trainer_points` (pib, run, source, ref, points, at), unique on
`(pib, source, ref)`: each award pays once, so a soft reset or a restored state replaying an event
pays nothing.

| Event | Source | Ref | Points |
| --- | --- | --- | --- |
| First seen of a species | `seen` | dex | tier ÷ 5 |
| First catch of a species | `catch` | dex | tier; a legendary pays tier × 2 |
| Repeat catch (`catch_any`) | `catch_any` | the game's capture count | 1, max 20 a day |
| Badge | `badge` | badge | 50 |
| Each Elite Four member | `e4` | member | 25 |
| Champion, first Hall of Fame | `champion` | 0 | 200 |
| Trainer beaten | `trainer` | trainer id | 2 |
| A Pokémon reaching level 25 / 50 / 75 / 100 | `level` | personality × 1000 + level | 5 / 10 / 25 / 50 (each step crossed) |
| Evolution | `evolve` | personality × 1000 + dex | evolved form's tier ÷ 5 |
| Egg hatched | `hatch` | personality | 10 |
| Shiny caught or hatched | `shiny` | personality | 100 |
| Contest ribbon Normal / Super / Hyper / Master | `ribbon` | personality × 100 + category × 10 + rank | 5 / 10 / 20 / 40 |
| Battle Tower streak 7 / 21 / 49 | `tower` | mode × 1000 + streak | 10 / 30 / 100, per level mode |
| Emerald Frontier symbol silver / gold | `frontier` | symbol | 50 / 100 |
| Secret base | `base` | 0 | 10 |
| Berry planted / picked | `plant` / `pick` | day × 1000 + tree | 1 each, max 20 a day together |
| Server first: species caught | `first_catch` | dex | tier, a bonus |
| Server first: badge | `first_badge` | badge | 100 |
| Server first: Champion | `first_champion` | 0 | 300 |

- **Emerald stays within Ruby/Sapphire.** Ruby and Sapphire pay the Tower once per level mode, at
  most 280. Emerald's Tower and Frontier rows together are capped at the same 280 per Pib (a row
  that would pass it pays what is left). Contests pay the same everywhere.
- **Daily caps** (`catch_any`; `plant` + `pick`) reset at the turf tick, the same day as "41 of 60
  today".
- **Server firsts** are rows whose `(source, ref)` is unique across all Pibs (a partial unique
  index), inserted in the same transaction as the event's own row: the database decides who was
  first, never twice.
- A report's rows are inserted under the Pib's advisory lock (as turf's `Earn`), so caps hold.

## Strength

```
strength(side) = Σ over the side's active Pibs of max(v3 Score, v2 imported score)
                 × (0.5 + the side's share of the 50 zones held at the last tick)
```

It replaces `badges × 10 + top level + 50 × v2 ÷ best v2` in the balance guard, the handicap and the
team roster. A side with no active Pibs counts 1; the handicap clamp (0.8–1.25) and the 15% guard
stay. Active is as before (points on 3 of the last 7 days).

## Data (migration 0011)

| Table | What |
| --- | --- |
| `scores` | `run_id` PK, `pib_id`, `team_side` (the run's side); the bests `story`, `pokedex`, `team`, `key_items`, `side_quests` (the Side part), `rarities`; `total`; `title`, `grade`; `hall_of_fame`, `full_dex` (the title requirements, once true stay true); `reached_at` (when the total last rose); what the board shows from the latest report: `badges` (bitmask), `dex_owned`, `play_seconds`, `party` (jsonb: dex, level), `map_group`, `map_num`, `game`, `updated_at` |
| `trainer_points` | `id`, `pib_id`, `run_id`, `source`, `ref` (bigint), `points` (int), `at`; unique `(pib_id, source, ref)`; partial unique `(source, ref) WHERE source IN ('first_catch', 'first_badge', 'first_champion')`; index `(pib_id, at)` |

File `0011_score_points.sql`. `score` reads no other module's tables: the run's side is copied into
`team_side` at each report, names come from `pibs.All`, turf points from `turf.Totals`.

## Modules

- **gen3:** the reads and events above; `Mon` gains `Dex`, `Shiny`, `Ribbons`; `NationalDex`,
  `HoennDex`, `KeyItems(g)`, `BaseTotals(rom)` (ROM, per revision).
- **score (new):** owns `scores` and `trainer_points`. Pure `Of(snap, game, tiers, planted) Parts`
  and `Awards(snap, events, tiers, day)`; `Service.Record(ctx, run, snap, events)` (the progress hook);
  `Totals` (each Pib's Score, for strength); the two handlers. May import `platform`, `gen3`, `runs`,
  `pibs`; app gives it the tiers' base totals (from a cartridge), each Pib's turf points, who is
  online, the day start (turf's tick) and the title toast.
- **turf:** strength from `Scores` (a func app wires to `score.Totals`) and the zone share;
  `Totals` (each Pib's turf points earned for their side, all time: blackout rows, ink for the other
  side, are left out).
- **runs:** `Switch` goes; `Archived` lists inactive runs (for the file move).
- **app:** the recorder calls `score.Record` after `turf.Earn`; the archive move at start; routes.
- **frontend:** `/scoreboard`, `/trainer/[pib]`, a Scores nav entry, the title toast, `/start`
  without switching.

## HTTP

- `GET /api/v1/scoreboard?side=magma|aqua&sort=score|points|badges|dex|turf|time` (signed in): every
  Pib with a Score, sorted (score sorts by the ranking above; the others by their value; ties go to
  whoever reached their Score first), with `rank` (place in this list), `pib`, `handle`, `name`,
  `side`, `title`, `grade`, `score`, `points`, `badges`, `dex`, `turf`, `playSeconds`, `party`
  ([{dex, level, tier}]), `where` ({`zone` name, empty off the turf; `online`; `at`: the last
  report}). A Pib appears with their first report after 4a. `400` for another side or sort.
- `GET /api/v1/trainers/{pib}` (signed in): the card: the row (its `rank` on the whole board by
  Score) plus `game`, `parts` (the six bests), `hallOfFame`, `badgeFlags` (bitmask) and `recent` (the
  last 20 Points rows: source, ref, points, at). `404` for a Pib with no Score yet.
- Live socket: `{"t": "title", "title": "Magma Ace Trainer", "grade": "D"}` to the Pib alone.

## Screens

- **`/scoreboard`** (ScoreDesk, ScorePhone): Everyone / Magma / Aqua; sort chips Score (default),
  Points, Badges, Dex, Turf, Play time; a podium of the top 3 (rank, initials, name, title, the
  sorted value); the table: #, Pib (side bar, name, title), Where ("Route 110 · playing", "Route 110
  · 2h ago"), Party (dots coloured by tier), Badges, Dex, Turf, Score (or the sorted value);
  offline rows greyed (muted text, the side bar and dots faded: AA contrast); your row highlighted. Phone: #, the Pib and their title, the score.
  A name opens the trainer card. Nav: "Scores" after Team.
- **`/trainer/[pib]`** (ProfileDesk, ProfilePhone): header in the side's colours (initials, name,
  "Team Magma · Emerald · #3", "Magma Ace Trainer · grade D", the where line), the Score (n of
  1000); stat tiles (Points, Badges, Dex, Turf, Play time); a score bar split by part with each
  part's best of its max; tabs **Party** (cards: tier badge in its colour, "No. 25", Lv) and
  **Badges** (the eight, lit or not; "In the Hall of Fame"); "Recent points" (the last 20: what, +n,
  when). `ponytail:` species show as their National Dex number; names (the ROM's species name table)
  come with 4b's Pokédex.
- **Title toast:** a bubble in the alert stack ("You are now Magma Ace Trainer (D)"), linking to
  your card. It is not an alert: no row, no unread count.

## Errors

- No cartridge uploaded: tiers are all F until one is (the brain retries at each report).
- A report from an inactive run (an old console during the rollout): ignored by score.
- A torn read (more than 10 events of one kind in a report, or a `catch_any` of more than 10, turf's
  rule): the report is dropped by score, logged.
- Storing a Score or Points fails: logged, nothing else changes; the next report tries again
  (awards in a failed report are lost, as turf's are).

## Testing

- **gen3** (fake memory): every new field and event; the Hoenn and national tables; ROM tests
  (`PPPP_TEST_ROMS`, skip without): base totals (Bulbasaur 318, Slaking 670, Shedinja 236,
  Rayquaza 680), the national table against the ROM's, every key-item id in the ROM's key pocket;
  the emu test reads a real save's snapshot (`.sav` next to a ROM) without errors.
- **score** (pure): each part at zero, mid and max; tiers and the hand map; titles and their
  requirements; awards per event. (Postgres via testcontainers): best never drops, `reached_at`,
  each award once, daily caps at the tick, the Emerald 280 cap, server firsts once under concurrent
  Pibs, the board's sorts and filters, the card, a 404.
- **runs:** the 0010 migration on a Pib with three runs keeps the most progressed; `Start` refuses a
  second run.
- **turf:** strength from Scores and the zone share; turf totals without blackouts.
- **frontend** (`node --test`): tier colours, the score bar's widths, the where line, the Points
  source labels, the badge list.
