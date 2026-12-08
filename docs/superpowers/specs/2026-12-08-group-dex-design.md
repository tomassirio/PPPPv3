# PPPPv3 group Pokédex (4b) — design

Date: 2026-12-08. Status: the user's design approved; the gaps it left are decided below.

Roadmap item 4, "Personal play": 4a Score is in; this is **4b, the group Pokédex**. v2's
`GroupDex.java` and its `/dex` page are the precedent: one Pokédex for the server, filled by every
Pib's game, with who saw and who caught each species first. v3 adds the sides (Magma and Aqua counts
per species, the first catcher's colour, a race), the cartridges' own names, sprites and wild tables,
and a live toast for a server-first catch.

## Decisions

- **One Pokédex for the server**, with side marks: per species, how many Magma and Aqua Pibs saw and
  caught it, the first seer and the first catcher (Pib, side, when). "First" is the earliest known
  time; rows from before records (NULL) sort after every known time, ties by Pib id.
- **Filled from the games' own Pokédex flags** (each report's owned and seen bitsets), not from
  events: insert-or-nothing per (Pib, species, kind); caught implies seen.
- **A Pib's first report after 4b is the backfill**: they have no rows yet, so every species their
  game shows is inserted at once, timed by their run's old `game_events` (`catch` rows, and `seen`
  rows, which 4a added; a seen time is the earlier of the two) where present, else NULL ("before
  records"). It toasts nothing. A brand-new Pib's first report is a backfill too (it has no rows
  yet): its first catch is timed by its own event and not toasted.
- **Later rows are timed now.** A caught row that is the server's first caught row of its species
  is a **server first**: the brain broadcasts `dex_first` to everyone online. The recorder is one
  goroutine, so the check-then-insert cannot race.
- **Torn reads:** a later report that adds more than 10 species at once (score's threshold) is
  dropped and logged.
- **Dark Pibs are recorded.** The Pokédex shows no Pib's location, so going dark hides nothing here.
- **No spoilers:** a species no Pib has seen comes without its name, and its card without where to
  find it ("No Pib has seen it yet"). Search finds it only by number.
- **Most first catches** counts first catches with a known time only: a "before records" first
  depends on Pib ids, not on who got there.
- **Where to find** comes from each game's own cartridge: one block per game with an uploaded
  cartridge (Ruby, Sapphire, Emerald), each slot "Route 119 · Grass · Lv 12–14 · 12%". Slots are
  merged by place (the map section's name) and method: levels min–max over the merged maps, the
  chance is the best single map's (a species' slots summed within that method there). A game where
  the species has no wild slot says "Evolve / trade / event". **Exclusives** ("Ruby only") are
  marked only once all three cartridges are read: a species wild in exactly one game.
- **Names and sprites** come from the first cartridge read (Emerald, then Ruby, then Sapphire). All
  386 sprites are drawn and PNG-encoded at that first read and kept in memory; nothing ROM-derived
  is written to disk. A game's tables are read once per brain start (`ponytail:` a newer cartridge of
  a game is read after a restart; every revision has the same species).

## Scope

In: migration 0012 and the `dex` module; the gen3 ROM reads (front sprites, wild slots, map section
names); the three APIs; the live `dex_first` toast; `/dex`; the Dex nav entry; species names and
sprites on the trainer card's Party tab.

Out: Points for the Pokédex (4a's `seen`, `catch` and `first_catch` already pay); shiny or
alternate-form sprites (Unown is A, Castform normal, Deoxys normal); static encounters, eggs, gifts
and trades as places (they read "Evolve / trade / event"); swarms; the Battle Pike and Pyramid
tables; `/play`'s party strip (it keeps its numbers and its `ponytail:`); Pokédex achievements.

## Data (migration 0012)

`0012_dex_owners.sql`:

| Table | What |
| --- | --- |
| `dex_owners` | `pib_id` (→ pibs), `species` (National Dex number, 1–386), `kind` (`seen` or `caught`), `at` (timestamptz, NULL: before records); PK `(pib_id, species, kind)`; index `(species, kind, at)` |

`dex` reads no other module's tables: times for the backfill come from `feed.Firsts` (a func app
wires), sides from `runs.OnSide`, names from `pibs.All`, tiers from `score.Tiers` (a func app
wires).

## Reading the game (gen3)

All from pret: the structs in `include/wild_encounter.h`, `include/global.fieldmap.h`,
`include/region_map.h`, `include/constants/map_types.h`; the slot chances in
`src/data/wild_encounters.json` ("fields"); Feebas in `src/wild_encounter.c`; the front pic and
palette tables in `src/data/pokemon_graphics/` (pokeruby and pokeemerald). Addresses from the
symbols branch's `.sym` files; Ruby and Sapphire 1.2 reuse 1.1's (the existing `ponytail:`; the ROM
tests run on 1.2 and Emerald).

| Symbol | Ruby 1.0 | Ruby 1.1/1.2 | Sapphire 1.0 | Sapphire 1.1/1.2 | Emerald |
| --- | --- | --- | --- | --- | --- |
| `gMonFrontPicTable` | `0x081E8354` | `0x081E836C` | `0x081E82E4` | `0x081E82FC` | `0x0830A18C` |
| `gMonPaletteTable` | `0x081EA5B4` | `0x081EA5CC` | `0x081EA544` | `0x081EA55C` | `0x08303678` |
| `gWildMonHeaders` | `0x0839D454` | `0x0839D46C` | `0x0839D29C` | `0x0839D2B4` | `0x08552D48` |
| `gMapGroups` | `0x08308588` | `0x083085A0` | `0x08308518` | `0x08308530` | `0x08486578` |
| `gRegionMapEntries` | `0x083E73C4` | `0x083E73E0` | `0x083E741C` | `0x083E743C` | `0x085A147C` |

- **Species names:** 4a's `gen3.Words` (`gSpeciesNames`, the Gen 3 charset, title-cased) already
  gives the 386 in National order.
- **Front sprites:** `gMonFrontPicTable[species]` and `gMonPaletteTable[species]` (8 bytes each,
  an LZ77 pointer first) by internal species; both LZ77 (BIOS type `0x10`). The pic is 64×64 at 4
  bits a pixel, 8×8 tiles row-major (Emerald's are two frames tall: the first is the still one);
  the palette 16 BGR555 colours, colour 0 transparent. Served as PNG (stdlib `image/png`).
- **Wild slots:** `gWildMonHeaders` (20 bytes: map group, map number, then land, water, rock smash
  and fishing `WildPokemonInfo` pointers; ended by map group `0xFF`); each `WildPokemon` is min
  level, max level, species. Chances: land 20, 20, 10, 10, 10, 10, 5, 5, 4, 4, 1, 1; water and rock
  smash 60, 30, 5, 4, 1; fishing 70, 30 (Old Rod), 60, 20, 20 (Good Rod), 40, 40, 15, 4, 1 (Super
  Rod). Emerald's Altering Cave keeps its first set (the others come from a Mystery Event).
- **Places:** the map's header (`gMapGroups[group][num]`) holds its region map section at `+0x14`
  and its map type at `+0x17`; the section's name is `gRegionMapEntries[section]` (8 bytes, the name
  pointer at `+4`; 88 sections in R/S, 213 in Emerald), title-cased ("Cave of Origin"). R/S names
  break their line with a `0xFC` control code and its argument: read as a space.
- **Methods:** land is Grass, Cave (`MAP_TYPE_UNDERGROUND`) or Inside (`MAP_TYPE_INDOOR`); water is
  Surf, Dive on `MAP_TYPE_UNDERWATER`; Rock Smash; Old Rod, Good Rod, Super Rod.
- **Feebas** is in no table: the games roll it on six hidden Route 119 tiles (`sWildFeebas`: Lv
  20–25, half the bites there). A hand slot: "Route 119 · Feebas tiles · Lv 20–25 · 50%".

## Modules

- **gen3:** `FrontSprite(rom, dex) (*image.Paletted, bool)`, `Wild(rom) ([]Slot, bool)`, `Slot`;
  `ROM` gains the five addresses; `name` reads `0xFC` as a space.
- **dex (new):** owns `dex_owners`. `Record(ctx, run, snap)` (after `score.Record` in the recorder),
  `List`, `Card`, `Sprite`, three handlers, `OnFirst`. May import `platform`, `gen3`, `runs`, `pibs`,
  `carts` (it reads the cartridges itself, as `ground` does). `arch_test.go` gets its row.
- **feed:** `Firsts(ctx, run) (seen, caught map[uint16]time.Time, err)`: the earliest `seen` and
  `catch` event per species of a run.
- **score:** `Tiers(ctx)`: every species' tier, for the Pokédex.
- **platform/live:** `Hub.Broadcast(v)`: every open socket.
- **app:** wires `dex` (Firsts, Tiers, OnFirst → `Broadcast`), the recorder, three routes.
- **frontend:** `lib/dex.ts` (pure, tested), `api.ts`, the bubble, `/dex`, the nav entry, the trainer
  card's Party tab.

## HTTP

All signed in. Never an email; no Pib's location.

- `GET /api/v1/dex`: `{species: [...386 in National order], leaders: [...]}`. Each species: `n`
  (National), `hoenn` (Hoenn number, 0 outside), `name` ("" until a Pib has seen it), `tier` and
  `points` ("" and 0 until a Pib has seen it), `seen` and `caught` (`{magma, aqua}`: Pibs), `firstSeen` and `firstCaught` (`{pib,
  name, side, at}`, `at` null before records; null when nobody), `mine` (`caught`, `seen` or "").
  `leaders`: the top 5 by first catches with a known time (`pib`, `name`, `side`, `firsts`).
- `GET /api/v1/dex/{n}`: the species as above plus `owners` (`{magma: [...], aqua: [...]}`: who
  caught it, earliest first, `{pib, name, side, at}`) and `where` (null while no Pib has seen it;
  else `[{game, only, slots: [{place, method, min, max, rate}]}]` per game with a cartridge, Ruby,
  Sapphire, Emerald). `404` for anything but 1–386.
- `GET /api/v1/dex/sprite/{n}.png`: the front sprite, `Cache-Control: private, max-age=86400`;
  `404` until a Pib has seen the species (no spoilers).
  `404` before any cartridge is read, or for a bad number.
- Live socket, to everyone online: `{"t": "dex_first", "pib": 7, "name": "Ana", "side": "magma",
  "species": 359, "speciesName": "Absol"}` (`speciesName` "" before a cartridge is read).

## Screens

- **Nav:** "Dex" after Scores, in the rail and the phone drawer, with a Poké Ball line icon.
- **`/dex`:** "Pibs' Pokédex"; the tab's totals ("Seen 171 · Caught 140 / 202"); the side race: two
  bars, species caught by at least one Magma Pib and by at least one Aqua Pib, out of the tab's
  count. Side colours come from a `data-side` attribute (the page's `--accent`), never `.magma` or
  `.aqua` classes.
- **Tabs** Hoenn (202, Hoenn order and numbers, default) and National (386): real `role="tab"` with
  one `tabpanel`, arrow keys switch. **Chips:** All, Caught (by anyone), Seen only, Missing, Mine
  missing (caught by some Pib, not by me). **Search:** a name (case-blind, part of it) or the tab's number ("359",
  "No. 359").
- **Tiles** (slate panels): caught: the colour sprite and a thin stripe in the first catcher's
  side; seen only: the sprite as a silhouette (CSS `brightness(0)`), still named; missing: "???" and
  a dim ball, no name. The tier letter in the corner for seen species; a small check on my own
  catches. Each tile is a button labelled "No. 359 Absol, caught" ("seen only", "missing", ", yours").
- **The card:** a sticky right panel on desktop; a bottom sheet (`<dialog>`, height from `dvh` in
  CSS) on phones, opened when a card loads on a narrow screen; closing it drops `?n`. Sprite (the
  silhouette's alt says so), number (and Hoenn number), name, tier and points; first seen and first
  caught with the Pib in their side's colour, "2h ago" or "before records", linking `/trainer/[pib]`;
  "Seen, never caught" when nobody has; owners "Magma n" and "Aqua n" with name links; where to find
  per game with "Ruby only" chips. A missing species: "No Pib has seen it yet", nothing else.
- **Most first catches** (top 5, side colour) under the card.
- **Deep link** `/dex?n=359` opens that card (the toast and the trainer card use it).
- **Live:** `dex_first` makes a bubble everywhere (also on `/play`): "Magma Ana caught the first
  Absol", bordered in the catcher's side, linking `/dex?n=359`; it is not an alert (no row, no
  unread count). An open `/dex` reads the list and the card again.
- **Trainer card, Party tab:** each Pokémon's sprite and name (the Pokédex's names), linking to its
  card, instead of "No. 25".

## Errors

- No cartridge yet: names are "", sprites 404, `where` is `[]`; the brain retries at each ask.
- A cartridge gen3 cannot read: logged, that game is skipped.
- A report of an inactive run: ignored. A torn report: dropped, logged.
- Storing fails: logged; the next report adds the same rows (they are recomputed from the flags).

## Testing

- **gen3:** LZ77 on a hand-made stream and bad ones; the species index round trip; ROM tests
  (`PPPP_TEST_ROMS`, skip without): Bulbasaur, Pikachu and Deoxys sprites are 64×64 with a real
  palette and differ; Route 101 has Wurmple (Grass, Lv 2–3, 45%); Feebas; Zangoose wild only in
  Ruby, Seviper in Sapphire and Emerald; every slot's rate, levels and place are sane; R/S names
  with `0xFC`.
- **dex** (Postgres): the backfill times (events and NULL), no toast for it; one server first,
  not twice; a torn report; counts by side, firsts, mine, Hoenn numbers, leaders; the card's owners,
  no `where` for an unseen species, 404s; the handlers (no email in any answer). With the three ROMs:
  names, Zangoose "Ruby only", Absol on Route 120, a PNG sprite.
- **feed:** `Firsts` is the earliest. **live:** `Broadcast` reaches every Pib.
- **frontend** (`node --test`): state, tabs, chips and search, totals and the race, labels, times,
  slot lines, the toast text.
