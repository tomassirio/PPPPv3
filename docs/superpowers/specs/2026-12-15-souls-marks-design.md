# Souls marks: notes and bloodstains that feel like Dark Souls

The user's ask (2026-12-15): notes on the ground are small flat yellow rectangles, bloodstains small red
splats, and standing on one opens a flat dark card that, on a bloodstain, covers the bottom of the
death replay. Make them feel like Dark Souls / Bloodborne, with our own art and CSS (no FromSoftware
assets, fonts, logos or text).

Frontend only: no events, no migrations, no new data. Replaces the look of the box in the social
spec ("The box": `.win` style); its input and contents stay.

## Ground marks (`NoteGlows`, `StainMarks`)

- **Note:** a rune lying on the ground: a foreshortened ellipse (the tile seen from above at an
  angle) with a few strokes of made-up script inside, pixel art in the 16x16 tile, crisp edges.
  Warm orange-gold (`--rune` #f0a640, a hot core #ffe2a8) for public notes, the side's colour for
  team notes as before. A soft radial glow under it pulses (2.4 s); three embers (1 GBA px) rise
  from it, staggered. Same layer and order as before (over stains, under ghosts).
- **Bloodstain:** a dark red pool (irregular edge, darker middle, one wet highlight) with a thin
  ring rippling out of it every 3.6 s, and a faint pale-red figure standing in it that flickers into
  view for a moment now and then (a hint, at most 35% opacity, each stain on its own beat from its
  tile so they don't blink together). A USOABDNTT wipe keeps its larger pool with the skull, plus the
  ripple.
- Reduced motion: glow and pool static, no embers, ripple or figure.

## The caption (`GroundBox`, `NoteEntry`, `StainEntry`)

- No card: a band across the bottom of the screen, a dark gradient rising from the bottom edge
  (no border, no radius, no blur), its text centred. It fades in (250 ms, a 3 px rise).
- A thin ornamental rule above the text: a hairline fading out at both ends with a small diamond in
  the middle; warm gold, brighter while the box has focus.
- Message text in a serif: the system's (`Iowan Old Style`, `Palatino`, `Book Antiqua`, `Georgia`,
  serif). The app loads only Inter and Silkscreen, and another web font for one line is not
  worth its weight. Warm off-white (#efe6d2) with a soft shadow.
- Under it one line in small caps, muted warm grey: author · age · rating (`MARA · 3 min ago · 2
  good`, `team` for team notes), then the actions in the same line.
- Actions are text buttons: no border or fill, small caps; hover and the keyboard cursor turn them
  gold with a ◆ before. Remove goes red on hover. "R: choose" / "B: back to game" stay, small, at
  the band's right.
- Stain: "<name> blacked out here" (or "You blacked out here") as the serif line, age beneath;
  the six faces small and quiet (14 px, dim until hovered or yours, a count only when above 0),
  Replay and Remove as text buttons. A wipe says "<name>'s party was wiped out here" / "run ended
  here" in red, the skull and the fallen kept, smaller.
- The stain view carries no foe, so there is no "to <foe> Lv n" line (no fake data).

## The replay comes first

While a replay plays the caption is hidden (`replaying()` from `StainMarks`), and it fades in when
the replay ends. Chosen over shrinking the replay above the caption: on a phone the screen is about
370x247 CSS px and a shrunk replay is too small to read, and over putting the caption under the
screen: the box is part of the screen (keys, fullscreen). It is also the Souls order: touch the
stain, watch the death, then read. Pressing Replay hides the caption again for the replay's length;
the box keeps its focus and cursor meanwhile. The replay itself gets more visible (opacity 0.85,
a lighter red tint, a dark vignette behind it) now that nothing covers it.

## The composer (`Composer`, `notes.ts`)

The user (2026-12-15, take two): holding A (Z) opened the composer with the keys in the word search,
so the still-held Z typed "zzz"; and the menu should read like a souls message: the phrase first,
then what fills it, with sprites.

- **Keys:** it opens with focus on the dialog and the cursor on the first phrase. Typing reaches only
  the search field, and only once the Pib goes there: Up off the top row of a word grid, "/", or a
  click/tap. Down, Enter or Esc leave it. A held key repeats only the moves (arrows, PgUp/PgDn), so
  the A that opened the composer does nothing; key-ups are never read. The A/B/L/R/Start/Select keys
  are the Pib's own key map (`codeToButton(prefs.keymap)`), plus Enter (choose) and Esc (back). A
  gamepad never enters the search (it cannot type).
- **Steps,** shown as a numbered row at the top (the one you are on gold, done ones dim, each
  clickable once reachable): 1 Phrase (the 17 phrases as rows), 2 Word (Pokémon / Items / Moves /
  Things, L/R or the tabs to switch, search beside them), then the review. From the review "Add a
  second part…" adds 3 Join (the conjunctions), 4 Phrase, 5 Word, then the review again. A pick
  goes to the next empty step, else the review. B goes back one step and closes from the first; B
  from an unpicked Join drops the second part.
- **The message so far** reads at the top in the caption's serif, centred, under it the gold rule
  with its diamond and the step's question in small caps; the blank being chosen glows gold, and
  every part is a button back to its step. On the review the message grows and the three rows are
  Leave the message / Add (or Remove) the second part / Read by Everyone · My team (left/right or
  Select). Start leaves from any step once complete.
- **Pictures:** Pokémon tiles show the Dex sprite, or its silhouette while nobody has seen the species
  (`GET /api/v1/dex/shadow/{n}.png`, `dex.Shadow`: every visible pixel one dark slate; no spoiler, no
  gap in the grid), items their bag
  icon at 2x, moves a type chip, Things plain text (no art exists for them).
- **New brain data:** `GET /api/v1/notes/item/{name}.png`, the item word's bag icon from Emerald's
  gItemIconTable (pret pokeemerald.sym 0x08614410: per item an LZ77 4bpp 24x24 icon and an LZ77
  palette; `gen3.ItemIcon`), drawn once per cartridge with the word lists and kept in memory. Ruby
  and Sapphire draw no item icons, so off Emerald it is 404. `GET /notes/words` adds `moveTypes`
  (gBattleMoves' type byte per move). Not state: no events, no migrations. POST /notes is unchanged.
- **Look:** a warm black window with a gold hairline edge, matching the caption rather than an
  Emerald frame (it sits on the game screen as the caption does); rows with a gold diamond cursor,
  sprite tiles with a gold frame. Phones: a bottom sheet (58dvh), 40px rows, no key hints.
  Reduced motion: no rise.

## Kept

Keyboard and gamepad flow (R in, arrows, A, B/R out), the labels and roles for screen readers, the
reaction floats. Watch screens: the ground layers take the same art wherever they are
drawn (PR #83 adds a `scene` prop to them; names and props are unchanged here so the two merge).

## Out

A foe on the stain caption (the brain does not send it), a bundled serif font, sound, item icons
for Ruby/Sapphire-only servers (the games have none), pictures for Things.
