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
  collision bits `0x0C00`, its metatile `0x03FF`; the tilesets' metatiles at +0x0C and attributes at
  +0x10 in all three games, behavior in the low byte, layer type in bits 12-13). A tile is walkable
  when its collision is 0, its behavior is not surfable water (pond, deep, ocean, waterfall,
  Sootopolis deep, no-surfacing, seaweed, currents: the walker's elevation mismatch is what stops
  them there) and its top layer is not drawn over the player (layer type normal or split with a
  non-empty top tile: a roof's back rows, a tree's canopy). Ledges (`MB_JUMP_*`, 0x38–0x3F) count
  as walkable despite their collision bit: a walker hops them, and a line along each one cluttered
  the routes. Doors stay blocked. So a building or a tree is outlined round all of what it looks
  like, roof and door included, as the user asked after seeing the line cut in round a door and stop
  below a roof.
- **Map edges** (`Walkable.Open`): the map header's connections (+0x0C: `struct MapConnections`,
  count + 12-byte entries: direction, offset, group, num; SOUTH 1, NORTH 2, WEST 3, EAST 4) mark
  which stretch of each side carries on into a neighbour (offset, then the neighbour's width or
  height). Past the edge, a connected stretch counts as walkable (no seam line) and the rest as
  blocked (the border blocks, trees): Littleroot is lined along its west and south edges, not where
  it opens onto Route 101.
- **The outline** (`gen3.Edges`, pure): every line between a walkable tile of the map and a blocked
  one, merged into straight runs, each with the side the walkable tile is on, and a bit per end that
  turns an inner corner (both tiles past that end walkable): the line reaches 1 px further there, so
  the run round the corner meets it with no gap.
- **Sent** by `ground.Borders` as the live socket's `ground` part `borders: {look, edges}` (an edge
  is `[x, y, n, side, ext]`, side `u|d|l|r`, ext the corner bits), from ground's `OnEnter` (a new map, a new socket) and again
  to everyone on a map when the looks change (after a tick). `borders: null` where there is no look.
  Edges are cut once per cartridge and map and kept in memory; a map with no look reads no ROM.
- **Drawn** by `Borders.svelte`, the bottom ground layer: one SVG in map pixels shifted by the
  frame's camera, so it moves with the scroll mid-step. One colour only: a 1 game pixel line on the
  walkable side in the side's light tint (`--magma-tint` / `--aqua-tint`), 85% opaque, with a soft
  glow of the same colour (a 1.5 px drop-shadow; picked over the crisp line without it after
  screenshots of both). One path filled once, so corners where two runs meet are not drawn twice.
  Static (reduced motion changes nothing). Hidden whenever `camOn` is null: battles, menus, dialogues, scripts,
  warps and their fades (field controls are locked through them), and until "here" names the new map.

## Decisions

- Water is blocked; surfing shows the same land outline (the shore is on it either way; water's own
  edges against rocks are not drawn). The browser does not know the gait, and it is not worth a field.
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

A gait-aware outline for surfing; per-direction blocks (`MB_IMPASSABLE_*`) and elevation
steps other than water.

## Tests

`TestEdges` (a small grid: runs, sides, a lined map edge and a connected one, corner bits),
`TestReadWalkableROMs` (every ROM in `PPPP_TEST_ROMS`: Route 101's size, no line along its ledge;
Petalburg's pond is blocked; Oldale's house blocked whole, a straight line over its roof;
Littleroot lined west and south, not north toward Route 101), `TestWatchParts` (ground: spectators
get here first, the parts, ghost updates; a spy no team notes), `TestWatchGround` (fleet: parts as
text frames beside the binary video),
`TestBordersEnter` (ground: a held map gets edges, an unheld one `null`, a look change re-sends),
`borders.test.ts` (the SVG path: on the walkable side, 1 px longer at an inner corner).
