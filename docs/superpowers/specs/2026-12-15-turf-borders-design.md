# Turf borders

Date: 2026-12-15. Status: approved by the user (the ask below is theirs, the rest are defaults recorded here).

The ask, looking at a tinted Route 103: "Around all the places where the user can walk in, like a
border for non-collisionable background, there should be a red or blue line depending the team
conquering that region." The turf tint (`2026-12-15-turf-tint-design.md`) paints a held zone's
palettes; this outlines its walkable ground in the holder's colour.

## Rule

Same "look" as the tint: a town or route (map group 0, maps 0–49) of a zone held by Magma or Aqua and
not contested now (points so far; the holder is the last tick's). Contested, unheld, indoors, caves, underwater: no line.

## Approach: a browser layer, not the game

Drawing into BG tiles would fight the game's own tile and palette loads. The browser already has all
it needs to draw over the frame in step with the picture: every video frame carries its camera
(`gen3.Camera`: map, tile, the step still to scroll), and `/play`'s ground layers (prints, stains,
note glows) sit on it through `camOn`/`camShift`. The borders are one more ground layer.

- **What gets a line** (`gen3.ReadOutline`, from the ROM, not RAM): only trees and the map's closed
  edges. Not buildings, signs, mailboxes, fences, rocks, water or tall grass: after tile-grid
  rectangles round all of it, the user found it read as random boxes and asked for the trees only,
  with the line right next to them. The map layout behind `gMapGroups[group][num]` (pret
  `struct MapLayout`: the u16 map grid, collision `0x0C00`, metatile `0x03FF`) and its tilesets
  (tiles, LZ77 when compressed; palettes; metatiles; attributes: behavior, layer type) are drawn in
  memory, 16 px a tile.
  - A tile is walkable when its collision is 0 and its behavior is not surfable water, or it is a
    ledge (`MB_JUMP_*`, hopped: no line along it).
  - The ground's colours are those of the commonest metatile walked on with nothing drawn over it.
  - A tree is a tile nobody walks on, or one whose top layer is drawn over the player (layer type
    normal or split: a canopy), whose art is mostly clearly green (G at least 24 over R and B, 8-bit)
    apart from the ground. Its solid pixels: on a blocked tile, those not in the ground's colours; on
    a canopy tile, the top layer's (the ground beneath may be tall grass). Grey, brown, red or blue
    art (roofs, signs, fences, rocks) is not a tree. Ash-grey trees (Route 113) get no line.
  - **Map edges**: the map header's connections (+0x0C: `struct MapConnections`, count + 12-byte
    entries: direction, offset, group, num; SOUTH 1, NORTH 2, WEST 3, EAST 4) mark which stretch of
    each side goes on into a neighbour; past the rest (the border blocks) counts as solid.
  - **The line**: the walkable pixels within 2 px (`Thick`, square reach) of a solid pixel. So it
    hugs a round canopy at its edge instead of following the tile grid.
- **Neighbours**: the connected maps are drawn the same way, and the near band of each (`Reach`, 8
  tiles from the seam: the game shows 7 past the camera's centre) is placed by the connection's side
  and offset in the coordinates of the map the Pib stands on (`gen3.Link.At`, `Band`). Each takes its
  own zone's look, so a line carries on across the seam and changes colour exactly at the border
  between zones (Oldale held by Magma, Route 101 by Aqua).
- **Sent** by `ground.Borders` as the live socket's `ground` part `borders: [{group, num, mx, my,
  look, x, y, w, h, png}]` (mx, my: where that map's top left tile falls; an unheld linked map comes
  with no look or picture, only its place): one part per map with a look (the Pib's own at 0, 0; neighbours' bands where they fall), the
  picture a 1-bit PNG (white where the line is), from ground's `OnEnter` (a new map, a new socket) and
  again to everyone on a map when the looks change (after a tick). `borders: null` when no map in view
  has a look. Outlines are drawn once per cartridge and map and kept in memory with their PNG; each
  band is cut once.
- **Drawn** by `Borders.svelte`, the bottom ground layer: one canvas per part, the PNG painted in the
  side's light tint (`--magma-tint` / `--aqua-tint`), scaled pixelated, 85% opaque with a soft glow of
  the same colour (a 1.5 px drop-shadow); all shifted by the frame's camera, so they move with the
  scroll mid-step. Static (reduced motion changes nothing).
- **Crossing a seam** without a blink (the user saw the lines vanish for a moment at each crossing):
  the camera reaches the next map a little before "here" does, and that map's borders a little
  after. `Borders.svelte` keeps the last outline and draws it while the overworld is free, moved by
  the next map's place (`bordersOn`) when the camera is on a linked map; a new outline paints its
  canvases unseen and replaces the old one once all have painted. Each linked map is drawn in full
  (and cached) when its band is sent, so its own borders go out at once. After a warp (a map that
  isn't linked) the old outline is hidden; the fades hide it as before. Hidden whenever `camOn` is null: battles,
  menus, dialogues, scripts, warps and their fades, and until "here" names the new map.

## Decisions

- No line on the shore or round water: trees and closed edges only, whatever the gait.
- Objects are not in the grid: Cut trees, Rock Smash rocks, Strength boulders and NPCs get no line.
- The newest cartridge of the Pib's game is read (as the ghost sprite sheets do): revisions of one
  game share their layouts.
- Spectators (/team/watch, /admin, the admin Pib page) see what the watched Pib's /play draws: the
  same components (`Borders`, `Prints`, `StainMarks`, `NoteGlows`, `Ghosts`) take a `scene` prop
  (`{cam, here, ground}`, `/play`'s own `live` by default) and `WatchScreen` keeps one per screen.
  `/ws/watch/{pib}` carries, beside the binary frames, the Pib's `here` and `ground` parts as text,
  computed for their map and look (`ground.Service.Watch`: their current `here`, then every
  `OnEnter` part again, then every part sent to them, teed to all their spectators). A spy (a target
  from the other side) gets no team notes; admins get everything. The stain replay plays only on
  `/play`.

## Out

Lines round anything but trees (buildings, water, rocks); a neighbour of a neighbour (a corner where
three maps meet shows two).

## Tests

`TestLinkPlace` (a neighbour's place and band), `TestOutlinePNG`, `TestReadOutlineROMs` (every ROM
in `PPPP_TEST_ROMS`: Littleroot lined along its west edge and over its south trees, not across the
seam to Route 101 nor round the lab; no line in Route 101's tall grass or along its and Route 103's
ledges; none round Oldale's house), `TestBordersEnter` (the map's part, a neighbour's band in its own
colour, an unheld one's place, only the neighbour's when only it is held), `ground.test.ts` (`bordersOn`:
the outline moved into a linked map, none after a warp), `TestWatchParts` (ground: spectators
get here first, the parts, ghost updates; a spy no team notes), `TestWatchGround` (fleet: parts as
text frames beside the binary video).
