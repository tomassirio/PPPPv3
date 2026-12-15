# Zone sign: the map name popup in the holder's colour

Date: 2026-12-15. Follows the turf tint (2026-12-15-turf-tint-design.md).

## What the user asked

"The name of the town or route should also be the color of the team with that zone. It should
also say Held by Magma or Held by Aqua in their respective colours." Two places:

1. In the game: the map name popup (the wooden "ROUTE 101" sign that slides in on a new map).
2. On /play: the location strip above the game (pin + "OLDALE TOWN").

## Rules

- Only on a town or route (map group 0, maps 0–49, the tint's rule) of a zone with a look: held and
  uncontested. Contested, unheld, indoors, caves, battles, menus: the sign as the game draws it.
- Magma red RGB(31, 7, 4), Aqua blue RGB(6, 16, 31) (BGR555), brighter than the tint's colours so
  they read on wood and on a white window.
- No state of its own: it follows the looks the consoles already get (`wire.Looks`), so nothing new
  goes through events. Replay is untouched.

## How the popup works (pret)

`src/map_name_popup.c`. A task runs the popup, state in `data[0]`:

| | R/S (`Task_MapNamePopup`) | Emerald (`Task_MapNamePopUpWindow`) |
| --- | --- | --- |
| task fn (.sym) | 1.0 `0x080A2FF4`, 1.1/1.2 `0x080A3014` (Ruby and Sapphire alike) | `0x080D487C` |
| gTasks | `0x03004B20` | `0x03005E00` |
| printed in states | 0 slide in, 1 wait, 2 slide out (drawn at creation) | 0, 1, 2 (6 waits before printing, 4 erases) |
| window | `Menu_DrawStdWindowFrame(0, 0, 13, 3)`: 12×2 tiles inside, one 16 px line | `AddMapNamePopUpWindow`: BG0 (1,1), 10×3 tiles, 80×24 px; the name in FONT_NARROW at y 3 (rows 6–15) |
| palette | frame 14, text 15 | 14 (the theme's: wood, marble, …) |

The name's pixels are colour 2 of the window's palette (the font's foreground; 3 is its shadow,
`TEXT_COLOR_TRANSPARENT` behind so the wood shows through).

## Approach

Like the tint: a per-console `gen3.Signer`, run in the console process after every frame next to
`Tinter`, writing through `Core.Poke`.

1. Find the popup task in gTasks (its fn for the revision, keyed by CB2_Overworld as the ROM table
   tells revisions apart) in a printed state, in the overworld on a town or route with a look.
2. Read BG0CNT (char and screen base) and the window's tilemap: interior (1,1)..(w,h) plus the
   frame. The interior must be one distinct, non-blank tile per cell in one palette, else it is not
   the popup (window not put yet, erased, another window over it). BG0's blank tile is shared with
   the rest of the layer: painting it once turned the whole map into the sign's letters (caught on
   the local stack walking Oldale to Route 101; `TestSignerRuby` keeps it out).
3. Pick a colour index no pixel of the window or its frame (same palette) uses, highest first; keep
   it while the popup lasts. Move every colour-2 pixel of the interior to it.
4. Emerald only: under the name (rows 17–21, shadow to 22, of 24) "HELD BY MAGMA" / "HELD BY AQUA"
   in a 5-pixel-high pixel font (3 wide, M 5 wide), centred, foreground the new index, shadow 3
   (the theme's dark).
5. Set that index to the look's colour in gPlttBufferUnfaded, and in Faded when no fade runs
   (Faded's palette equals Unfaded's), so it shows the next VBlank. Once the popup is gone, the
   game's colour goes back if the slot still holds ours.

Each frame checks again: the game copies the window to VRAM a frame after printing, and a new popup
prints anew. Only differing tiles are written.

`Core.Poke` now also takes BG VRAM (0x06000000..+64 KiB), with halfword writes at even addresses:
VRAM does not take byte writes as RAM does.

### R/S: no second line

The R/S popup is one 16 px line in a 12×2-tile window: no room under the name, and the frame's
tiles are the standard window frame every window shares, so nothing can go on it. R/S gets the name
in the holder's colour only. Not run on a real R/S game: no R/S save on a town exists locally and
the new-game intro (truck, clock, Mom) was not reached by a scripted walk; a fake-memory test
(`TestSignerRuby`) lays the window out as pret's code does.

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

- `gen3.TestSignerRuby`: the R/S window on fake memory: name pixels moved, palette colour set in
  both buffers, nothing contested, nothing on a blank window, colour back after the popup.
- `emu.TestZoneSign` (real ROM + `.sav` on a town or route; continuing shows the popup): contested
  unchanged; Aqua and Magma put ≥100 pixels of the colour in the sign's area on screen (Emerald;
  ≥40 elsewhere) and none of the other; after the popup, no coloured pixels and the window
  palettes back. Run on two Emerald saves (Oldale, Littleroot); `PPPP_SIGN_SHOTS` writes screens.
- `turf.test.ts`: `heldBy`.

## Plan (as built)

1. `gen3/sign.go` (`Signer`, `popupTask`, the small font) + `sign_test.go`.
2. `emu/core.go` Poke to VRAM, halfwords; `emu/console.go` runs `Signer.Step` after `Tinter.Step`.
3. `emu/sign_test.go`.
4. `lib/turf.ts` `heldBy`; `/play` strip and the zone name from the look message.
5. Docs: architecture rows, CLAUDE.md test note.
