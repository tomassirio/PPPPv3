# Zone sign: the map name popup in the holder's colour

Date: 2026-12-15. Follows the turf tint (2026-12-15-turf-tint-design.md).

## What the user asked

"The name of the town or route should also be the color of the team with that zone. It should
also say Held by Magma or Held by Aqua in their respective colours." Two places:

1. In the game: the map name popup (the wooden "ROUTE 101" sign that slides in on a new map).
2. On /play: the location strip above the game (pin + "OLDALE TOWN").

## Revision (user feedback on the first build)

The first build drew the name in the holder's colour and added "HELD BY MAGMA/AQUA" under it in a
hand-drawn font. The user: "It's ugly. Change the letters back to white, to the original. Just
colour the panel. Remove the held by... the colour should be enough." So the letters are the game's
own, the second line and its font are gone, and the panel is stained instead.

## Rules

- Only on a town or route (map group 0, maps 0–49, the tint's rule) of a zone with a look: held and
  uncontested. Contested, unheld, indoors, caves, battles, menus: the sign as the game draws it.
- The panel (Emerald's wooden, marble, brick… sign with its frame; the R/S window and frame) blended
  45% toward the site's colours: --magma #e85d3f, --aqua #38b6ff (RGB(29, 11, 7) / (7, 22, 31) in
  5 bits). The wood's grain stays (every shade moves the same way); the letters (colours 2 and 3)
  and colour 0 are never touched.
- No state of its own: it follows the looks the consoles already get (`wire.Looks`), so nothing new
  goes through events. Replay is untouched.

## How the popup works (pret)

`src/map_name_popup.c`. A task runs the popup, state in `data[0]`:

| | R/S (`Task_MapNamePopup`) | Emerald (`Task_MapNamePopUpWindow`) |
| --- | --- | --- |
| task fn (.sym) | 1.0 `0x080A2FF4`, 1.1/1.2 `0x080A3014` (Ruby and Sapphire alike) | `0x080D487C` |
| gTasks | `0x03004B20` | `0x03005E00` |
| printed in states | 0 slide in, 1 wait, 2 slide out (drawn at creation) | 0, 1, 2 (6 waits before printing, 4 erases) |
| window | `Menu_DrawStdWindowFrame(0, 0, 13, 3)`: 12×2 tiles inside | `AddMapNamePopUpWindow`: BG0 (1,1), 10×3 tiles, its frame around |
| palette | frame 14, text 15 | 14 (the theme's: `LoadMapNamePopUpWindowBg`) |

The name's pixels are colours 2 and 3 of the window's palette (the font's foreground and shadow;
`TEXT_COLOR_TRANSPARENT` behind, so the panel shows through). Emerald's wood uses colours 8–14.

## Approach

Like the tint: a per-console `gen3.Signer`, run in the console process after every frame next to
`Tinter`. Palette writes only: no VRAM.

1. Find the popup task in gTasks (its fn for the revision, keyed by CB2_Overworld as the ROM table
   tells revisions apart) in a printed state, in the overworld on a town or route with a look.
2. Read BG0's tilemap (BG0CNT's screen base). The interior must be one distinct, non-blank tile per
   cell in one palette, else it is not the popup (window not put yet, or erased).
3. The palettes to stain: the frame's (all but colour 0) and the interior's (all but 0, 2 and 3;
   on Emerald the same palette, so the letters' colours are kept). If any tile of BG0 outside the
   popup's rectangle uses one of them (a dialogue box, the start menu), nothing is stained.
4. Blend them in gPlttBufferUnfaded, and in Faded when no fade runs (Faded's palette equals
   Unfaded's), so it shows the next VBlank. The game's colours are kept per palette and go back once
   the popup is gone (or another window takes the palette), if the slot still holds ours; a new
   popup that loads its palette again is taken as the new base.

R/S is covered by a fake-memory test only: no R/S save on a town exists locally and a scripted walk
through the new-game intro (truck, clock, Mom) never reached a popup.

## Page

`/play`'s location strip (desktop `loc-bar`, phones `info-row`): the zone's name in the holder's
colour, then "Held by Magma" / "Held by Aqua" in it, "Contested" muted, nothing for an unheld zone
(`heldBy` in lib/turf.ts). The phones' holder square is replaced by the text.

The strip lagged: its name came from the scoreboard's `where` (polled every 30 s and on a toast),
so it said "OLDALE TOWN" while the game showed the ROUTE 101 sign. It now takes the name from the
play socket's look message (`{"zone","name","look"}`), sent within a second of a map change (the
worker's read, a `map` event reports at once); the scoreboard's `where` only when the Pib stands on
no zone. The holder comes from the turf map the page already loads.

## Tests

- `gen3.TestSignerRuby`: the R/S window on fake memory: frame palette stained but colour 0, text
  palette but 0, 2, 3, in both buffers; nothing contested, nothing on a blank window, the game's
  colours back while another window shares the palette and after the popup.
- `emu.TestZoneSign` (real ROM + `.sav` on a town or route; continuing shows the popup): contested
  unchanged; Aqua and Magma move the window palettes toward blue / red with colours 0, 2, 3 kept,
  the sign's pixels change on screen, the sign writes nothing but BG 13–15; the game's colours
  back after the popup. Run on two Emerald saves (Oldale, Littleroot); `PPPP_SIGN_SHOTS` writes
  `v2-*` screens.
- `turf.test.ts`: `heldBy`.

## Plan (as built)

1. `gen3/sign.go` (`Signer`, `popupTask`, `stain`) + `sign_test.go`.
2. `emu/console.go` runs `Signer.Step` after `Tinter.Step`.
3. `emu/sign_test.go`.
4. `lib/turf.ts` `heldBy`; `/play` strip and the zone name from the look message.
5. Docs: architecture rows, CLAUDE.md test note.
