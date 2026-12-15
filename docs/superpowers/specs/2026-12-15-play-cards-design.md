# Play cards: Here, Your run, Party (game experience)

Date: 2026-12-15. Status: approved slice; the details below are decided here.

The user on /play's three side cards: the Here card "shows a lot of things and nothing at the same
time", Your run "shows nothing either; in PPPPv2 they were more comprehensible", and the party should
wear v2's Power Rating tier frames (M mythicals, S+ box legends, S other legends, A–F by base-stat
total). No new state: no events, no migration, no new endpoint.

## Here card (`HereCard.svelte`)

It answers four questions, one line each, top to bottom:

1. **Where am I:** the zone name (links to its zone page), with a ×N chip when the zone weighs more
   than 1 in the map share (the long "worth N zones when the season closes" moves into its tooltip).
2. **Who holds it:** the holder chip (Magma holds / Aqua holds / Contested / Nobody yet) and the
   Magma/Aqua bar with both percentages.
3. **Is it close:** one verdict line from `verdict()` (turf.ts) in the leader's colour, using the rule
   the tick plays (`turf.holder`: more points holds; a tie keeps the holder): "Aqua takes it at the
   count, ahead by 3.2", "Magma keeps it at the count, ahead by 8", "Tied: Magma keeps it unless
   someone scores", "No points yet: the first catch claims it". The count's countdown sits beside it.
4. **What does my playing here do:** "Catch +1 · Trainer +2" (+ "Badge +10" in a gym town), the home
   bonus as a chip (×1.15 on land / ×1.3 at sea) when it applies, and "You today: 0.1 of Magma's 0.1".

Then one line for the nearest zone at risk (a link to it) and "How turf works" to /turf/rules.
Removed: the season points and their per-source breakdown (the zone page and the rules page have
them), the per-line rule table, the "HERE" eyebrow. The Nuzlocke area line and the off-zone note stay.
The phone strip's Here row keeps its shape: the holder in place of the zone name (the info row above
already names it), "×2" for "×2 map share", and the verdict's short form ("Aqua takes it") for "You 0/0".

## Your run card (`RunCard.svelte`)

v2's GameStatus as the model: everything a glance needs, from data v3 already serves.

- Head: "Your run · Emerald" and the rank (#9, to /scoreboard).
- The Score big, the title and grade, "+N this week"; the bar to the next title and its line.
- The 8 badges as the trainer card's sprites (`Badge`), greyed until earned (`badgeFlags` from
  `GET /api/v1/trainers/{me}`; until it loads, the first N from progress).
- Pokédex: "22 caught · 25 seen" with a bar out of 386 (the National Dex the game counts).
- Time played (H:MM) and the trainer's name.
- "Next": the one part of the Score with the most left and what to do about it (`advice()`).

The phone has no run card (the cards leave /play on phones); its strip is unchanged there.

## Party tiers

- Tiers come with the Pokédex list the page already loads (`GET /api/v1/dex`, `DexEntry.tier`, the
  Score's `score.NewTiers`): no API change. A party member is always a species its Pib has seen, so its
  tier is never hidden. `Party.svelte` takes the Dex entries instead of bare names.
- v2's look moves into app.css: `.tier-card.tier-X` frames (F plain; E green, D blue, C violet edges;
  B silver, A gold metal; S phoenix red-orange-gold with a glow; S+ obsidian-violet with a gold flare
  turning round it; M a pastel holographic rainbow turning) and `.tier-tag` letter badges (in a card's
  corner, or inline). Reduced motion stops the turning.
- Used on /play's Party card, the phone strip's party (the letter inside the slot's corner: the strip
  clips), Team watch and the admin Pib page (Party.svelte), the trainer card's party (the letter at the
  row's end) and the Dex card's tier chip (the inline tag). `tierColour` goes (nothing used it after).
  Prize and gift lists carry no tiers today, so they are left as they are.

## Pokédex (/dex), added at the user's request

- Grid tiles wear the tier frame once a species is seen (`DexEntry.tier`, hidden while nobody saw it):
  caught ones in full; seen-only ones faded (desaturated, the silhouette as before); missing ones stay
  the plain numbered tile. No letter on the tiles (386 letters are noise; the card has it).
- The first catcher's side moves from the left stripe to a ringed dot in the tile's top-left corner:
  the stripe ran along the frame and fought it; a dot sits inside the frame on any tier and reads at a
  glance. The picked tile shows an accent outline outside the frame, so the frame keeps its colours.
- Turning frames (S+, M) stand still in the grid and turn only under the pointer or focus.
- The species card is PPPPv2's DexCard: a Pokédex-red frame and band ("#150 Mewtwo"), in the tier's
  colours once seen (F and unseen keep the red), the tier letter in the band after the name (on the frame,
  never over the picture), "Tier S+ · Titan" and
  the points. S+ and M turn by rotating a conic square behind the card (a compositor transform: ~0% main
  thread in headless Chrome, against ~9% for the @property repaint); S+'s band stays obsidian so the
  flare never passes under the name. On phones the card is the bottom sheet. Reduced motion: still.

## Rounds 2 and 3

- Every S+/M frame (party tiles on /play, the phone strip, the trainer card, Team watch, the admin Pib
  page, Dex tiles) turns by the same rotating layer: `<i class="tier-ring">` in the tile, a conic square
  rotating under the tile's inside. Six turning tiles on /trainer: 6.5% main thread before, 0.1% after.
  M turns like S+, its rainbow with a white flare so the turn reads. Reduced motion: still.
- Tier letters sit on the frame: a party tile's corner, the strip slot's top edge, the card's band.
- `.tier-card` isolates (its tag and ring stack inside it), and the rail (sticky, a stacking context)
  takes z-index 30, so the account menu draws over the page's positioned content.
- Party tiles show the nickname first and the species after ("BIGPSY", "Mewtwo · Lv 5"); with no
  nickname the species once. `gen3.Mon.Nick` was there; the game stores the species' name in capitals
  when none was given, so a nickname is one that differs from it, case aside.
- The ball it was caught in: `gen3.Mon.Ball` (misc substructure originsInfo bits 11-14, item ids 1 Master
  .. 12 Premier), drawn by `Ball.svelte` as our own 12-pixel SVG balls. Not cut from the cartridge: Ruby
  and Sapphire have no item icons, and the ball sprite sheets would need addresses per revision we do
  not carry. The trainer card's party (`score.Mon`) has no nickname or ball yet.

## Out

Party detail sheets (v2's MonDetail: stats, DVs, moves; v3 does not serve them), daily-reward day on the
run card (the report owns it), achievements on the run card, the season bar and the tour (other slices).
