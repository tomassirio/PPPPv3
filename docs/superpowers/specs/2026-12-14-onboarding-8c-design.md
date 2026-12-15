# Onboarding (Roadmap 8c)

Canvas: TourDesk, TourPhone ("14 · First day"), RulesDesk, RulesPhone ("10 · Season end & rules"),
SettingsDesk ("Show the tour again"). FeaturesDesk: "Five-step tour: your side, the turf map, the
Alerts bell, What now?, your buddy."

## First day tour

- **When**: once per Pib, on /play, the first time they land there with a run and a mode (after
  /start and /mode). Not while the daily report is playing (it shows after it closes). Existing Pibs
  see it once too, on their next /play: it is new to them as well, and skippable.
- **What**: the real screens, in the rail's order: your side (Play), Turf, Team, Scores, Hall, Dex,
  Alerts, Chat, What now?. Each step goes to the screen (`goto`) and spotlights its own control: the
  rail item on a desktop, the top bar's bell or side chip on a phone (the first of a step's selectors
  that is on screen; none, no spotlight, the page itself is the thing shown). The card (the canvas's
  window frame: title, "3 / 9", the text, Skip tour · Back · Next) sits beside the rail at the bottom
  on a desktop and across the bottom on a phone (dots for the steps, TourPhone). Esc skips. A Rookie's
  last step adds Help me and their mentors (the canvas's "your buddy": mentors are the buddy that
  exists; no fake buddy for the others). Ends back on /play.
- **Seen**: per Pib, so it survives devices: an `ev:player` event `toured` (no data), applied by the
  `pibs` reader to `pibs.toured_at` (the event's time, the first only). `GET /api/v1/me` carries
  `toured`. Done or skipped both count (`PUT /api/v1/me/tour`). The service appends only while not
  toured, so Show again never adds events. reset-world keeps it (Pibs are kept).
- **Show the tour again**: one button in Settings (beside "What's new" on the canvas; 8e owns the
  rest of Settings). It starts the tour from step 1, from /play.
- Reduced motion: the spotlight does not animate.

## Rules page (/turf/rules)

RulesDesk's six cards and its worked example, numbers from the brain: `GET /api/v1/turf/rules`
(turf's `Rules`), built from the constants the game uses (now named in `turf/rules.go`: points per
action, presence, the daily cap, decay, contested band, home ground, handicap clamp, active Pibs, a
side closing (`runs.ClosedAt`), mode rates through `pibs.Rate`, zone weights, the tick's time and
zone, the season's length and cycle). The worked example is computed by the brain with the real
functions for the asking Pib: a trainer beaten (+2) in a home zone of their side (Route 110 for
Magma, Route 124 for Aqua) × home ground × their side's handicap now × their mode's rate = the points
(`round1`). "Today: X of 60 used" is the existing `GET /api/v1/turf/today`.

Cards (what the game really does, not the canvas's draft numbers):
1. Earning influence: catch +1, trainer +2 (once each), badge +10 in its town, a blackout +1 to the
   other side, an invasion +10 (a ghost +5), playing 0.5 × top level ÷ 25 every 5 active minutes
   (at most 30 a day). At most 60 base a day per Pib (invasions uncapped).
2. Holding a zone: share = ours ÷ (ours + theirs); the side with more points holds it at the tick
   (HH:MM zone); 45–55% is contested: held, but no weather and not counted in strength.
3. Decay: each tick every zone × 0.85.
4. Home ground: Magma × 1.15 on land, Aqua × 1.3 at sea; the holder sets the weather.
5. Keeping it fair: handicap = their strength ÷ ours, clamped 0.8–1.25 (now: Magma ×a, Aqua ×b);
   strength counts active Pibs (points on 3 of the last 7 days); a side 15% stronger takes no new
   Pibs; modes: Rookie ×0.75, Never Taxi ×1.6, Champions by the mode they cleared in.
6. Seasons: N ticks; the last count's map share (zone weight: towns and landmarks ×2 to ×5, of W)
   wins; the map starts empty; a cycle of C seasons ends in a Grand Champion. Seasons off: Sunday's
   count wins the week.

/turf's "How turf is won" (hard-coded numbers, "55% holds" wrong) becomes a link to the page. Phone:
the cards stack (RulesPhone's accordion is skipped: six short cards fit a scroll).

## Out

- What's new (8e). Saturday siege, forts, berries, underdog bonus, the side switch: not built, not
  shown (the canvas's rules mention them).
- "Last changed 7 Dec · cap 70 → 60": no rules history exists.

Migration: 0042 only (`pibs.toured_at` and its genesis column).
