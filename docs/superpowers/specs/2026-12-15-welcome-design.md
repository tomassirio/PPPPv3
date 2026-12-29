# Welcome by the hosts (game experience slice "welcome")

The user: "The first time tutorial looks horrendous. I would like Reef and Magma to give the user a
welcome to the service, ask them if they want to see a tutorial (or skip it) and feed them with the
first season welcome after." Replaces the first day tour's entry from 8c
(`2026-12-14-onboarding-8c-design.md`); the tour stays, redone.

Why it looked horrendous: the card's Emerald frame pointed at `/ui/frame.png`, removed in #71 (the
frames are cut from the cartridge now), so the card had no paper and no frame: text floating on the
dimmed page. Nine stops, a list of all nine in every card, the card always bottom left whatever it
talked about, and a 74% dim that made the page unreadable.

## One show (user, 2026-12-28; replaces steps 1, 2 and 4 of the flow below)

"The first welcome should concentrate the welcome, the season and the day overview. Don't make it too dense."

- One `HostScene`, at most eight short lines (`welcomeLines`): hello, the other host with the cartridge, the mode,
  the season, who is ahead on the map, the first step, today's reward, and last the tour question. No season
  briefing after it, and no first daily report: either answer claims the reward shown (`folds`). Skip leaves it in
  Today's report.
- A season that just closed is told in it, once (user, 2026-12-29: "It should be included, not presented twice"): the
  report's own lines (who won, your prize; not the MVPs), with the finale's songs and curtain, then the season that
  is on and the map as they stand (a new Pib gets the last season's end days into the next). No report follows. A
  pack to pick waits in Today's report.
- The tour keeps the show's song (`music.holdShow`); the game's comes back when the tour ends.

## Flow

Once per Pib, on /play with a run and a mode, before the daily report (again after an admin's Start over or a world reset):

1. **Welcome** (`HostScene`, a native dialog): Cinder (Magma) and Reef (Aqua) full body either side
   of the stage (`HostFullBody`, the season finale's), PPPPv3's wordmark and the Pib's side's
   animated emblem between them, the line typed out in an Emerald window under them with their voice
   blips (`voice.ts`). The Pib's side's host leads; the other teases. Six short lines
   (`welcome.ts` `welcomeLines`): hello by handle, who each host is, "your Ruby runs on a real Game
   Boy in our server and pushes Magma across Hoenn", a tease, then the question.
2. **The question**: "Show me around" (primary) or "Skip the tour", in the window like the game's
   YES/NO. Either answer counts as seen: the existing `toured` ev:player event (no new event, no
   migration; per Pib, replay-safe, appended only while not toured, so Show again never adds one).
   Skip and Esc on the welcome end everything (also seen).
3. **Tour** (if asked for): six stops, narrated by the side's host (small `HostPortrait` in the
   card, line typed with the voice): Your Game Boy (the screen), What now? (its panel, opened; a
   Rookie hears about Help me), Chat (the dock's tabs / the phone's chat button), Alerts (the bell),
   the turf map (the map), Your team (the team header; it names Scores, Hall and Dex as "in the menu").
   /play's four first, so the tour leaves /play only twice. Scores, Hall and Dex lost their own stops.
4. **Season briefing** (`HostScene` again, then "Let's play"): told from the brain's numbers
   (`seasonLines`, from `GET /turf`, `/team`, `/turf/rules` and the live What now? step; each one that
   fails is left out): which season and until when ("5 days left", counted as the season banner
   counts), when the nightly count is ("midnight, Buenos Aires time") and that the last count takes
   the season (seasons off: Sunday's count wins the week), where the sides stand (nobody holds a zone /
   who holds how many and what share, the side ahead's host gloats), how many Pibs play for the side
   and the handicap when the side is the smaller one, what to do first (the What now? step, else
   "play! What now? always knows"), what a catch and a trainer are worth, a Rookie's Help me, the
   duet sign-off. Between the hosts: "Season N", the days left, the map share bar and zones held.

**Show the tour again** (Settings) replays it all: a shorter hello for someone who has met them, the
question, the tour, and the season briefing (kept: it is today's numbers, a useful recap).

## Look

- One Emerald window per moment (the frame picked in Settings, else the cartridge's frame 1 from
  `/api/v1/frames/1`, else a plain thick border), paper and dark ink, as `.win` with a frame.
- The tour card sits beside what it talks about (`tour.ts` `place`): right of it on a desktop, else
  left, below, above, else the bottom right corner; on a phone full width, below a spot in the top
  half, above one in the bottom half. A paper pointer comes out of the frame toward the spot. The
  untyped rest of the line keeps its room so the card never jumps. Dim 62% (page still legible),
  the spot ringed in gold with a soft glow. No step list; six small bars.
- The scene's backdrop is the sign-in's split: Magma's warmth from the left, Aqua's from the right.
  The host not talking is dimmed; the talking one bounces (the portraits' own animation).
- Phones (390px): the stage at the bottom (the window under the thumbs), hosts side by side above
  it, Sound and Skip pinned top right. Heights from `dvh`.
- Reduced motion: lines appear whole (no typing, no blips), nothing slides, the spotlight jumps.
- Sound: off when the app is muted (`prefs.muted`, read when a scene opens); the scene's own "Sound
  on/off" toggles it for the scene only (as the daily report).

## Round 2: talking hosts, mode and cartridge (user, 2026-12-15)

- The hosts talk as in the daily report: the speaker's mouth and bounce run while the line types (at
  the report's `moodCadence`), the words move in the speaker's mood (`KineticText`), and the other host
  reacts with a face and a one-off move (`Line.react`; smug lean, salty huff, shocked startle). The tour
  card is a two-host exchange: the side's host says the stop, then the other chips in (`Step.aside`).
  Reduced motion: still poses, whole lines.
- Lines follow the mode (`welcomeLines(side, game, mode, ...)`, `steps(side, game, mode)`): only a
  Rookie hears about Help me, battle advice and mentors; Experienced hears that What now? waits in
  the menu and that they can mentor; Never Taxi hears the enforced Nuzlocke rules (first wild
  encounter per area, nicknames, fainted is gone, none left ends the run, ×1.6) and gets a seventh
  stop, the Nuzlocke page.
- Lines follow the cartridge (`cartridge` in welcome.ts): the box legendary (Groudon, Kyogre,
  Rayquaza), the story's villain (Magma in Ruby, Aqua in Sapphire, both in Emerald; when it is the
  Pib's side: "Out here, we're the heroes"), Emerald's Battle Frontier vs the Battle Tower, the home
  ground bonus from the brain's rules.

## Round 3: the daily report's panel (user, 2026-12-15)

- The welcome, the tour question and the season briefing use the daily report's panel, shared as
  `HostDialogue.svelte` (the report renders through it too, unchanged: its finale stage, mystery
  spotlight, packs, badge and confetti are snippets): header "Welcome to Hoenn" with the season and
  game · mode chips and a topic per part (Welcome / The tour / Season N), progress pips, the portrait
  cards, the speech bubble with chips (`formatWelcome`: the report's sides and numbers plus cartridges,
  legendaries, modes, places, rates), the two-colour pixel sign-off (a `duet` line) and Let's play.
- The tour stop card is the same panel, compact: "The tour" and the stop as a chip, pips, each host's
  portrait with a bubble, Back / Next.
- `KineticText` renders the report's kinetic, chip-highlighted text for both.

## Out

- No new event, table or migration (0048 stays unused): `toured` already says "seen the welcome".
- The canvas's "your buddy" stop: mentors are a Rookie-only feature and already in What now?'s
  Rookie text; no fake buddy.
- Existing Pibs who toured under 8c do not see the welcome again by themselves; Settings replays it.

## After the tour, and the hosts before the game (2026-12-29)

- The tour's Done opens one more show (`byeLines`): a wish from each host, then a catchphrase in two voices. Skip and
  Esc end the tour with nothing after it.
- Sign-in, `/start` and `/mode`: pointing at a host gives them the song (`hover.svelte.ts`, `music.solo`). Signed out
  nobody else sings: that host alone has the tune, in their own register. Signed in both sing, the one pointed at in
  front. A tap does it on touch; `/mode` has no hosts upright.
- `/start`: a new side makes its host shout, and starting the game is that host's half of a catchphrase
  (`VoiceSynth.shout`).
- Side menus: a pick has its own sound and an ink splash (`splat.ts`), in place of the page change's sound.
- Haptics (`haptics.ts`): never a pulse under 18 ms. iOS has no vibration API; a hidden switch ticks there up to 26.4.
