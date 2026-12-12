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
  Points award to the mentor (source `mentor`, shown as "Mentor bonus"). Turf is not shared.
  The bonus is not itself shared again (no chains). Pairing ends when either side's run ends or a
  side changes.
- Allowance: 3 gifts per mentor per week, the week starting Monday 00:00 in `PPPP_TURF_TZ`.
- Gift list (Gen 3 item ids from pret, same in R/S/E):
  - Rare Candy ×3 (68), Ultra Ball ×5 (2), Full Restore ×2 (19), Max Revive ×2 (25), PP Up ×1 (69)
  - one evolution stone of the mentor's choice ×1: Fire (95), Water (97), Thunder (96), Leaf (98),
    Moon (94)
  - Exp. Share ×1 (182) and Lucky Egg ×1 (197): once per pupil (per mentor–pupil pair).
- Help me: the alert to the Rookie's mentors reads "Your pupil NAME needs help in ZONE".

## Delivery

Reuse the existing gift path (`report` gift queue and `fleet.Gift` → `worker` `gen3.PCItems`):
a gift is stored in Postgres as pending (lose it and it hurts), delivered when the pupil's console
runs with the player free on the overworld, retried on later reports while `ErrNotNow`, held with a
"PC full" state on `ErrPCFull` (retried after the next report anyway). Delivered: the pupil gets a
toast and an alert "Dante sent you 3 Rare Candy. Pick it up at any Pokémon Center PC.", the mentor
an alert "Your gift reached NAME". If the existing queue fits, use it; otherwise a `mentor` module
with its own table and the same delivery call.

## Page

- /team (or the team member card): on a Rookie of your side, if you can mentor, "Be their mentor"
  (disabled with the reason: already 2 mentors, switched this week, you are a Rookie). Your pupil is
  marked "Your pupil".
- A "Mentor" panel (on /team, top, for a mentor): your pupil's name in their tone, mode, location,
  badges; "Gifts this week 2 of 3", the gift list as cards (item name, count, a short "why":
  "Levels up any Pokémon by one" …; once-only items greyed when used); send → confirm → sent, with
  the delivery state (waiting for NAME to play / delivered / PC full); "Mentor bonus earned: N".
- Rookie side: a "Your mentors" box on /team and in Settings: names, "Drop".
- /play for a Rookie with gifts not yet picked up: a small line under the bar "2 gifts in your PC:
  visit a Pokémon Center" — skip if it needs more than the delivered state (we cannot see when they
  withdraw); show "Gift from Dante: 3 Rare Candy (in your PC)" as a toast on delivery only.

## Testing

- mentor rules: who can mentor, max 2, one pupil, 7-day switch, drop, run end.
- allowance: 3 per week, week boundary in the turf TZ, once-only items per pair, item/qty from the
  list only (the client sends a gift id, never an item id).
- bonus: a pupil's Points payment pays the mentor 25% (floor) with source `mentor`; not chained.
- delivery: pending → delivered on a free overworld; ErrNotNow keeps it pending; alerts both ways.
- Frontend: `npm run check`, unit test for any pure helper.
