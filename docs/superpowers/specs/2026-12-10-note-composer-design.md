# Note composer, take two

Replaces "The composer" in `2026-12-08-social-design.md`. The user's verdict on the first one: it
looks bad, it is awkward on a phone and a gamepad, and it takes too many steps (up to eight screens,
one list each).

## What stays

- The note itself: a phrase with a word, optionally a conjunction and a second phrase with a word,
  public or team. `NoteDraft`, `POST /notes`, `GET /notes/words` and `render()` do not change. No
  backend change.
- The game gets no input while the composer is open.

## One panel, three bands

1. **Sentence.** The note as slots: `[Beware of ▾] [Zubat ▾]`, and with a second part
   `[and then ▾] [Try ▾] [Potion ▾]`. One slot is open (highlighted in the side's accent). An empty
   word slot reads `___`. Below the slots, while there is one part: `+ and then…` adds the second
   part. Rendered with the same text `render()` gives, line break included.
2. **Picker.** Big buttons in a grid, for the open slot:
   - a phrase slot: the phrases;
   - a word slot: category tabs (Pokémon, Items, Moves, Things), a search field, the words;
   - the conjunction slot: the conjunctions, and "Remove second part".
3. **Footer.** Public | Team toggle, **Leave** (disabled until every slot is filled). Errors
   (tile taken, moved away) show here.

## Flow

- Opens with a random phrase prefilled and its word slot open: the shortest note is one pick and
  Leave.
- Picking fills the slot and opens the next empty slot; with none empty, focus goes to Leave.
- Tapping (or choosing) any slot reopens its picker; the pick replaces only that slot.
- `+ and then…` adds the second part with the conjunction slot open; picking a conjunction moves to
  the second phrase, then its word.
- A word keeps its category: reopening a word slot shows its category tab with the word selected.

## Input

- Touch / mouse: tap a slot, tap a button.
- Gamepad and on-screen pad: D-pad moves in the grid (wrapping by row); A picks; L/R move between
  slots, except in a word grid where they switch category tabs; B goes up a level (grid → slots →
  close); Start leaves when the note is complete. Select toggles Public/Team.
- Keyboard: arrows, Enter/Z pick, Esc/X back, PgUp/PgDn page, Tab/Shift-Tab between slots; in a word
  grid letters go straight to the search field (Z and X type there, Enter and Esc still work).

## Look

A GBA-style dialog, so it feels part of the game: white panel, thick dark rounded border, the
sentence in the pixel font (`--font-num`), the open slot and the selected button in the Pib's side
accent. Over the game on desktop; on phones a bottom sheet over the lower half of the screen area,
the game still visible above. Buttons at least 44 px high. Height from CSS (`dvh`/`svh`), never JS.

## Code

- `frontend/src/lib/notes.ts`: the pure state machine, rewritten around slots (state: the parts, the
  open slot, the cursor, the filter, the tab, the scope). `render()`, `filterWords()` and `draft()`
  keep their contracts. node --test covers: prefill, pick-and-advance, reopening a slot, adding and
  removing the second part, L/R between slots and tabs, B levels, Leave only when complete, the draft.
- `frontend/src/lib/Composer.svelte`: rebuilt on it. Same props (`onclose`, `onleft`) and the same
  `button(b)` export, so `/play` changes not at all or barely.
