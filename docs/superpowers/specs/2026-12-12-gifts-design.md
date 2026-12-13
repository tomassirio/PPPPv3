# Mentors and gifts for Rookies (roadmap 6)

Experienced and Never Taxi players train Rookies: each picks one Rookie on their side as their
pupil, earns a bonus on the pupil's Points, and sends the pupil strong gifts from a weekly
allowance. Builds on play modes (`2026-12-11-rookie-mode-design.md`) and Help me
(`2026-12-12-help-me-design.md`).

## Decisions (user, 2026-12-12)

- Gifts come from a weekly allowance; nothing leaves the giver's game.
- Items are strong: mentors should want to train Rookies, because it pays on the turf war.
- Pairing: a mentor picks one pupil; the mentor earns a share of every Point the pupil earns, as a
  bonus that costs the Rookie nothing.
- Strong list (below). Delivery into the in-game PC's item storage (the bag write is riskier),
  collected at any Pokémon Center PC.

Defaults chosen (the user asked to build without further questions):

- A Rookie has at most 2 mentors. Only Experienced and Never Taxi Pibs with an active run on the
  Rookie's side can mentor. A mentor has one pupil; switching to another pupil at most once per 7
  days. The Rookie may drop a mentor at any time (the mentor can pick again after the 7 days).
- Mentor bonus: 25% of the Points the pupil earns while paired, rounded down per payment, as a
  Points award to the mentor (source `mentor`, shown as "Mentor bonus", and "Mentor bonus · NAME" in
  the history, NAME the pupil). Turf is not shared.
  The bonus is not itself shared again (no chains). Pairing ends when either side's run ends or a
  side changes.
- Allowance: 3 gifts per mentor per week, the week starting Monday 00:00 in `PPPP_TURF_TZ`.
- Gift list (Gen 3 item ids from pret, same in R/S/E; checked against pokeemerald's
  `include/constants/items.h`):
  - Rare Candy ×3 (68), Ultra Ball ×5 (2), Full Restore ×2 (19), Max Revive ×2 (25), PP Up ×1 (69)
  - one evolution stone of the mentor's choice ×1: Fire (95), Water (97), Thunder (96), Leaf (98),
    Moon (94)
  - Exp. Share ×1 (182) and Lucky Egg ×1 (197): once per pupil (per mentor–pupil pair).
- Help me: the alert to the Rookie's mentors reads "Your pupil NAME needs help in ZONE".

## Delivery

Built (2026-12-12): a `mentor` module with its own table, `mentor_gifts`, not the report's `gifts`
queue. The report's rows belong to a claim (`tick`, its dev Reset deletes by tick) and the mentor
rules need the sender, the pupil, the week and the once-only check in one transaction; a unique
index (`mentor_gifts_once`) holds Exp. Share and Lucky Egg to once per pair. Delivery is the same
call: `app`'s delivery loop (`gifts`, run after every report) takes the report's pending gifts, then
the mentors', and writes each through `fleet.Gift` → `worker` → `gen3.PCItems`:

- `ErrNotNow` (menu, script, PC): stays pending, the next report tries again.
- `ErrPCFull`: `full_at` set (the mentor sees "NAME's PC is full"), tried again after the next report. Full boxes (`ErrBoxesFull`, a Pokémon) hold back only that
  parcel: the items behind it are still tried.
- Written: `delivered_at` set, the pupil gets the live gift toast "Gift from Dante: 3× Rare Candy"
  (`from` on the `gift` message) and a `mentor` alert "Dante sent you 3 Rare Candies. Pick them up at
  any Pokémon Center PC." (ref `gift:<mentor>`, on the bell only: the toast says it), the mentor an
  alert "Your gift reached NAME" (ref `reached:<pupil>`). Alert kind `mentor`: migration 0028.

A gift sent before a pairing ended is still delivered.

## Page

- /team, Members: on each Rookie of your side in the roster, for an Experienced or Never Taxi
  player, "Be their mentor" (a confirm, then the panel shows them), disabled with its reason
  underneath: "Has 2 mentors", "Next pick on Wed 16 Dec". Your pupil is marked "YOUR PUPIL". A
  Rookie sees no such buttons (not "disabled: you are a Rookie" on every row: clutter).
- The Mentor panel (/team, top, for Experienced and Never Taxi): "YOUR PUPIL" with the name in their
  tone, Rookie · location · badges (the scoreboard's row); "Gifts this week: 2 of 3"; the gift list
  as cards (item ×count, the why, "Once per pupil"; the five stones are one "Evolution stone" card
  with a pick; a once-only item already sent is greyed "Sent already"); Send → "Send to NAME" /
  Cancel → the list again with the count; "SENT THIS WEEK" with each gift's state (Waiting for NAME
  to play / NAME's PC is full / In NAME's PC); "Mentor bonus earned: N points". With no pupil: how
  to pick one and what it pays, and still "Gifts this week" and "SENT THIS WEEK". Gift cards: 4 a row,
  2 on phones. Picking a Rookie with no run: 409 "they have no run yet".
- A Rookie: "Your mentors" on /team (right column, top) and in Settings: names in their tone, Drop
  (a confirm).
- /play: no "gifts in your PC" line (we cannot see when they withdraw); the gift toast on delivery
  only.

API: `GET /api/v1/mentor` (the panel, or a Rookie's mentors), `POST /api/v1/mentor/pupil {pib}`,
`POST /api/v1/mentor/gifts {gift}` (an id of the list: never an item id or a count),
`DELETE /api/v1/mentor/mentors/{pib}` (a Rookie drops a mentor).

Bonus: `score` pays it in the same transaction as the pupil's row (awards and achievements), as a
`mentor` row with the pupil's row id as ref (so once), a quarter rounded down (rows under 4 pay
nothing); `score.Mentors` asks `mentor.Mentors` (live pairs only: both runs still the active ones,
the mentor not a Rookie). A mentor row never pays a bonus itself.

## Testing

- mentor rules: who can mentor, max 2, one pupil, 7-day switch, drop, run end.
- allowance: 3 per week, week boundary in the turf TZ, once-only items per pair, item/qty from the
  list only (the client sends a gift id, never an item id).
- bonus: a pupil's Points payment pays the mentor 25% (floor) with source `mentor`; not chained.
- delivery: pending → delivered on a free overworld; ErrNotNow keeps it pending; alerts both ways.
- Frontend: `npm run check`, unit test for any pure helper.
