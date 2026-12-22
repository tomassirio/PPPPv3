# Turf screens: the map, a zone, the rules

Approved 2026-12-22. Three pages and one figure on /play. No change to the turf war itself.

## /turf

- One screen on a desktop (1151px up): the map as big as the space allows, a column on its right; only the
  list scrolls. The layout's war pill hides here: the page has its own bar.
- One score bar: map share at tonight's count. A thin mark shows what a side holds now, only when the count
  would change it; the text says the change, or "no change".
- People in a zone are one stack (you, your side, others; three faces, then a number). A town's name moves out
  from under them. A route says its name on hover, focus or when picked.
- The picked zone's card reads the ink of the next count (`ink`, `atCount`), so map, card and list agree.
  Its tiles say what one more catch, trainer or ghost does: "Takes it", "Saves it", "No change" (`ZoneActs`).
- One list: Closest, Flipping, Unheld, All. Contested went: the closest fights are those.
- Your week and past seasons sit in the header from 1501px; below that they are not shown.
- Phones: map, key, list; the zone's card comes up from the bottom on a tap, closes on its handle, a swipe
  down or Escape.

## /turf/<zone>

- The place itself: a screen of its map, tinted for its holder, with its spot on Hoenn in the corner.
- Tonight's count, then every count before it as a column in both inks with its taker's emblem.
- What one more does, the badge and home bonus, your part of your side's points, activity, top of the week.

## Zone pictures

`GET /api/v1/turf/scenes/{zone}?look=magma|aqua` (signed in; no `look`: the game's own colours; 404 for an unknown zone or
look, or with no cartridge). `gen3.Scenes` draws one GBA screen (240x160) of each zone from the newest
cartridge: map layout, metatiles and tiles as the borders read them (`readTiles`), the tint by the same
`blend` the consoles use. The screen is the one with the most different metatiles: houses, not trees. All 150
are drawn once, on the first request, and kept in memory (about 1 MB): ROM art is never on disk or committed.

## /turf/rules

- Cinder and Reef tell it on a stage in the page: eight chapters, each a button. `rulestalk.ts` holds the lines;
  every number is the brain's (`GET /api/v1/turf/rules`), the ×10 zones the live map's. Typed and voiced as in
  the daily report, with its mute. Pictures move with each line; "Your colours" is Verdanturf off the cartridge.
- Your own side's host has the last word; then the map or the calculator.
- Calculator and Details stay as tabs. The side's host comments on the calculator's result.

## /play

The zone card's "Today: you 9, team 9" became two figures and a bar of your part, beside the zone's name.
