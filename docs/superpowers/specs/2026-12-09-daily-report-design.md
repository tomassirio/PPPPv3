# PPPPv3 Daily report and rewards (4c): design

Date: 2026-12-09. Status: the user's decisions folded in, approved.

Roadmap item 4c. A Splatoon-style daily news show: two rival hosts read last night's results, then
hand over the day's reward, which lands in the Pib's in-game PC. v2's `DailyRewards.java` is the
precedent for the calendar.

## Decisions

- **The day is the turf day**: from one 20:00 Europe/Amsterdam tick to the next, the same day as the
  Points caps and "Turf today N/60". The tick is what makes the news.
- **The report**: the first time a Pib opens the app after a tick, the report plays as a full-screen
  overlay (over /play or any page). Skip is always there; the menu's "Today's report" replays it.
- **Hosts**: two original anchors, **Cinder** (Magma) and **Marlin** (Aqua), drawn by us as small
  inline SVG pixel portraits (no Nintendo art). They take turns in speech bubbles; tap, click, Space or
  Enter advances. The host whose side lost the night is salty.
- **Segments, in order** (about 6–8 lines in all; a segment with no data is skipped):
  1. **The war**: last night's war score, zones that flipped, the closest contested zone, who leads
     the week.
  2. **Your day**: Points earned, rank change, zones you tipped, a new title. Skipped if you did not
     play.
  3. **The crowd**: yesterday's MVP for each side, server-first catches (group Pokédex), newcomers.
  4. **Today's forecast**: today's weather, zones at risk for your side, where your side needs you
     (link to the map).
  5. **The reward**: "Day 12 of your calendar: 3 Great Balls", the streak bonus when due, and
     **Claim**.
- **Reward: items into the PC** (event Pokémon are out). The calendar counts **days claimed**, so a
  missed day costs nothing. v2's shape: days 1–5 of each week small things, day 6 better, day 7 the
  week's big one (Rare Candy, a stone, Amulet Coin, PP Up); the pools improve with the weeks. One
  plan for everyone, drawn once with a fixed seed: 30 weeks, then weeks 5–12 again.
- **Streak bonus**: every 7th consecutive tick claimed adds a bonus item (e.g. a Nugget). A missed
  tick resets the streak, never `day_n`.
- **Away several days**: one report (the latest tick) and one reward. Missed days are not paid back.
- **Console not running**: the gift waits in a queue and lands the next time the Pib's console runs
  and stands on the overworld.

## Data

One migration:

- `daily_claims (pib, tick, day_n, streak, item, qty, bonus_item, bonus_qty, claimed_at)`, primary
  key `(pib, tick)`: a claim is paid once, even from two tabs. `day_n` = the Pib's claims so far + 1;
  `streak` = consecutive ticks claimed, this one included. The row's existence is "seen and claimed".
- `gifts (id, pib, item, qty, created_at, delivered_at)`: the queue into the PC. The claim writes its
  gift(s) in the same transaction.
- The calendar is a Go table (`plan(weeks, seed)`), not a database table.

## API

- `GET /api/v1/report`: the latest tick's facts for the signed-in Pib:
  `{tick, war{score, flips[], closest, weekLeader}, you{points, rankDelta, tipped[], title}|null,
  crowd{mvp{magma, aqua}, firsts[], newcomers[]}, forecast{weather, atRisk[], needYou[]},
  reward{day, item, qty, bonus?, streak, claimed}}`. Built from the existing tables (`ticks`,
  `zone_days`, `turf_points`, `trainer_points`, `scores`, `dex_owners`, `pibs`); dark Pibs' zones stay
  hidden, unseen species never leak.
- `POST /api/v1/report/claim`: writes the claim and its gifts, returns the reward; `409` if this
  tick is already claimed.

### Dev trigger (`PPPP_DEV_TOOLS=true` only, 404 otherwise)

Under the existing `if h.devTools` block in `routes.go`:

- `DELETE /api/v1/dev/report`: deletes the signed-in Pib's claim for the latest tick and its
  undelivered gifts, so the report plays again on the next page load and Claim works again.
- `GET /api/v1/report?day=N&streak=S` (dev tools only; ignored otherwise): computes the reward as if
  it were calendar day N with streak S, to preview day 7s and the streak bonus without waiting weeks.
  Claiming a previewed day pays the previewed reward.
- Frontend: under `import.meta.env.DEV` (Vite dev server) the menu's "Today's report" gets a
  "Reset (dev)" action that calls the `DELETE` and replays; a production build never shows it.

## Delivery into the PC

- `gen3.PCItems(g Game, read func(addr, n uint32) []byte, item, qty uint16) ([]Write, bool)`: the
  writes that add `qty` of `item` to SaveBlock1's PC item storage (50 slots of `{id u16, qty u16}`,
  not encrypted in any of the three games; item ids shared by R/S/E). Tops up an existing stack to at
  most 999, else fills the first empty slot; `ok` is false when the PC is full or memory holds no game.
- Same pattern as turf weather: the worker pauses the console, reads, writes, and only then lets the
  next frame run (Emerald moves SaveBlock1 at map loads and battle starts). It writes only on the
  overworld: `gMain.callback2` is the overworld callback, never in battle or a menu.
- The brain sends a Pib's pending gifts to the worker running that Pib's console; the worker writes
  and acks; the brain sets `delivered_at` and the Pib gets a bubble ("3 Great Balls are in your PC").
  PC full: the gift stays queued and the bubble says "PC full, make room".
- The write lives in RAM until the game saves; console snapshots keep it meanwhile, an in-game save
  makes it permanent. `ponytail:` a Pib who never saves and loses the snapshot loses the item.

## Frontend

- `lib/report.ts`: facts to host lines. Templates per segment, the variant picked by `hash(tick)`, so
  the same tick always reads the same and each day differs. Segments with no data are skipped.
- `Report.svelte`: the overlay (portraits, bubbles, advance, Skip, Claim), phone and desktop. Page
  height from CSS `dvh`, never JS. Shown when `GET /report` says the latest tick is unclaimed.
- Menu: "Today's report". After a claim, the chunk 4 bubble.

## Tests

- gen3: top-up, new slot, full PC, the 999 cap, on synthetic RAM; a ROM test per game (writes, reads
  the item back), skipped without `PPPP_TEST_ROMS`.
- Calendar: deterministic plan, week shapes (day 6, day 7), the streak bonus on the 7th consecutive
  tick, a missed tick resets the streak but not `day_n`.
- Claim: concurrent claims pay once; the second gets `409`.
- Report facts on seeded data, dark Pibs hidden; the dev routes 404 without dev tools, and the
  `DELETE` lets the same tick be claimed again.
- Frontend: vitest on `report.ts` (skipped segments, the salty loser line, deterministic variants).
- Browser check: the overlay on phone and desktop, muted Chrome.

## Out

Event Pokémon; an archive of past reports; paying back missed days; voice or sound for the hosts.
