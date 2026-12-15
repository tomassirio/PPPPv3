# Turf borders

Date: 2026-12-15. Status: approved by the user (the ask below is theirs, the rest are defaults recorded here).

The ask, looking at a tinted Route 103: "Around all the places where the user can walk in, like a
border for non-collisionable background, there should be a red or blue line depending the team
conquering that region." The turf tint (`2026-12-15-turf-tint-design.md`) paints a held zone's
palettes; this outlines its walkable ground in the holder's colour.

## Rule

Same "look" as the tint: a town or route (map group 0, maps 0–49) of a zone held by Magma or Aqua and
not contested at the last tick. Contested, unheld, indoors, caves, underwater: no line.

## Approach: a browser layer, not the game

Drawing into BG tiles would fight the game's own tile and palette loads. The browser already has all
it needs to draw over the frame in step with the picture: every video frame carries its camera
(`gen3.Camera`: map, tile, the step still to scroll), and `/play`'s ground layers (prints, stains,
note glows) sit on it through `camOn`/`camShift`. The borders are one more ground layer.

- **What is walkable** (`gen3.ReadWalkable`, from the ROM, not RAM): the map layout behind
  `gMapGroups[group][num]` (pret `struct MapLayout`: width, height, the u16 map grid; each tile's
  collision bits `0x0C00`, its metatile `0x03FF`; the tileset's metatile attributes, at +0x10 on
  Emerald and +0x14 on Ruby/Sapphire, behavior in the low byte). A tile is walkable when its
  collision is 0 and its behavior is not surfable water (pond, deep, ocean, waterfall, Sootopolis
  deep, no-surfacing, seaweed, currents: the walker's elevation mismatch is what stops them there)
  and not a ledge (`MB_JUMP_*`: one-way, so it is drawn as a border).
- **The outline** (`gen3.Edges`, pure): every line between a walkable tile and a blocked one, merged
  into straight runs, each with the side the walkable tile is on. Tiles outside the map count as
  neither: a connection to the next map draws no seam line, and the screen border never gets one.
- **Sent** by `ground.Borders` as the live socket's `ground` part `borders: {look, edges}` (an edge
  is `[x, y, n, side]`, side `u|d|l|r`), from ground's `OnEnter` (a new map, a new socket) and again
  to everyone on a map when the looks change (after a tick). `borders: null` where there is no look.
  Edges are cut once per cartridge and map and kept in memory; a map with no look reads no ROM.
- **Drawn** by `Borders.svelte`, the bottom ground layer: one SVG in map pixels shifted by the
  frame's camera, so it moves with the scroll mid-step. The line is 1 game pixel in the side's
  colour on the walkable side, a 1 px dark edge on the blocked side (the side's ink), 90% opaque, static (reduced
  motion changes nothing). Hidden whenever `camOn` is null: battles, menus, dialogues, scripts,
  warps and their fades (field controls are locked through them), and until "here" names the new map.

## Decisions

- Water is blocked; surfing shows the same land outline (the shore is on it either way; water's own
  edges against rocks are not drawn). The browser does not know the gait, and it is not worth a field.
- Objects are not in the grid: Cut trees, Rock Smash rocks, Strength boulders and NPCs get no line.
- Unreachable walkable pockets (a roof top tile with no collision) are outlined too.
- The newest cartridge of the Pib's game is read (as the ghost sprite sheets do): revisions of one
  game share their layouts.
- Spectators (/team/watch, admin) see no borders: their screens draw no ground layer at all (no
  ghosts, notes or stains either). A later slice can give `WatchScreen` the ground layers.

## Out

Spectators; a gait-aware outline for surfing; per-direction blocks (`MB_IMPASSABLE_*`) and elevation
steps other than water.

## Tests

`TestEdges` (a small grid: runs, sides, the map edge), `TestReadWalkableROMs` (every ROM in
`PPPP_TEST_ROMS`: Route 101's size, a known ledge, tree and grass tile; Petalburg's pond is blocked),
`TestBordersEnter` (ground: a held map gets edges, an unheld one `null`, a look change re-sends),
`borders.test.ts` (the SVG paths: colour on the walkable side, the dark edge outside).
