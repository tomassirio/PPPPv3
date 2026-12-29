# One map language: the turf and the Nuzlocke maps

2026-12-29. The user: both maps in one style, and why a zone is marked as it is must be plain from the map
alone. Two tries were turned down: flat colours and stripes ("terribly bland"), then our own drawn pixel
country ("goes against the entire theme from the game ... I use a lot of in game sprites. Please use them").

## The land is the game's

- Both maps lie on the cartridge's own region map (`turf/region.png`), whole and in full colour, a zone on its own
  squares (`hoenn.ts`, 28 units a cell). A stitched picture of every real town and route was tried and dropped: two
  art styles at once.
- Also off the cartridge, in memory only: `turf/stone.png`, a gravestone of Mt. Pyre's, and `dex/icon/{n}.png`, the
  party menu's two-frame icons. Characters are the walking sheets `/play` draws ghosts with.
- Both maps' screens stand in Mossdeep.

## The language

A zone nothing marks looks as the game has it. A colour over it is what became of it; it lies
flat, with the region map's own light and shade over it, so a colour is the same on land and at sea. A gold edge: act here. Who stands on it says why.

| | Turf | Nuzlocke |
|---|---|---|
| as the game has it | | not met yet |
| cream | nobody holds it (the sea's own blue would pass for Aqua's) | |
| a colour | the holder's | caught (lime), fallen (night), got away (dust) |
| who stands there | the holder's grunt, on its side of the front | the catch, a gravestone, a shadow |
| gold dashed edge | too close to call: two grunts face to face over the front | |
| gold edge | changes hands at the count: Maxie or Archie, with the games' "!" | you are here and can catch |

- The main colour of a turf zone is who holds it. The rival's share at the count is the rival's colour, from the
  rival's end, up to the war seam's torn edge.
- Players stand on the map as their own character, their side's colour under their feet; you are pointed at.
- Dark towns and routes on the Nuzlocke map have no wild Pokémon.

## What moves

Grunts walk their zone's long way there and back without a stop, at the games' stride (a frame every 8 pixels; all
transforms, so feet and body stay together on a busy page), icons bob, close fights go at each other, Wingull, Pelipper, Swablu and Taillow fly between the zones and a
Wailord swims. The war seam's teeth run along it. A zone's colour spreads from its middle when the map opens and when it changes; a flip also lands
the winner's emblem. All CSS; still under reduced motion, Calm and Low. A whole map on a phone leaves out the
names, the grunts and the wildlife; zoomed in it has them.
