# Veterans: rewards for v1 and v2 players

Roadmap 7, rethought. The canvas's Johto box (a Crystal save shown on the site, withdrawals capped by badges and
levels) becomes a reward that opens only once a player has done something in v3, so nothing unbalances the turf
war or the scoreboards while the game is being played. The scoreboards may still jump after a veteran's Hall of
Fame or Battle Tower streak: that chaos is wanted.

## Who is a veteran

- **v2 veteran:** has a v2 save (Gold, Silver or Crystal) on the `ppppv2` data volume (`/data/saves/{email}/*.sav`,
  24 players: 20 Crystal, 2 Gold, 2 Silver), matched to a v3 Pib by email, as the v2 score import already does.
  Whether they beat v2's Elite Four does not matter.
- **v1 player:** pressed buttons in v1's shared Pokémon Red (the player list comes from v1's archived Redis,
  `PPPP/data/v1-archive-20261123/redis-data.tgz`). v1 had one shared game: its trainer AAAA (8 badges, 69 caught,
  140 seen, a party of 6 and about 55 in the PC) is everyone's.

## The rewards

| When | Who | What |
|---|---|---|
| Right away | v2 veterans | A **v2 veteran** tag on the profile and the scoreboard row |
| First Hall of Fame in v3 | v2 veterans | Their whole v2 collection (party and every PC box), to withdraw on the site; each arrives with the **PPPPv2 Ribbon**. Their v2 Pokédex, seen and caught, written into the game |
| 21 Battle Tower wins in a row (either class) | v1 players | v1's Pokédex (AAAA's), seen and caught, written into the game |
| Hoenn Pokédex complete (the game's diploma: 200 Hoenn species caught, Jirachi and Deoxys not needed) | v1 players | AAAA's Pokémon, any they want, each with the **PPPPv1 Ribbon** |

No level cap, no limit on how many: a player withdraws whatever they want, whenever their PC has room. A v1
Pokémon is a copy: every v1 player who completes the Hoenn Pokédex may take the same AAAA Pokémon.

Imported Pokédex entries count in scoring like any others (Trainer Score's Pokédex part, the Group Pokédex, Dex
owners, achievements). The game's own Pokédex rewards (e.g. the diploma) may trigger from them; accepted.

A run that ends (a Nuzlocke game over) keeps nothing of the game: rewards already withdrawn are gone with it, and
the milestones must be reached again in the new run to withdraw again. The tag stays.

## The Veterans page

The canvas's Johto box, reworked: a sidebar entry for veterans only, with a tab per source (v2: "TUVI's Crystal";
v1: "AAAA's Red").

- Locked: the collection is visible, with what unlocks it ("Beat the Elite Four in v3 to bring them over").
- Unlocked: party and boxes as on the canvas; select one, see what it will be in Hoenn (species, level, moves, held
  item, nature, the ribbon), **Withdraw**. Withdrawn ones are dimmed ("in Hoenn"). Eggs stay behind.
- The Pokédex import happens once, at the milestone, with a toast; the page shows "Johto Pokédex 187/251 brought
  over" and the date.

## In the game

- **Withdraw** goes into the PC (first free slot) through the existing live write (worker `give`, free overworld
  hold, `ErrNotNow` retry), like a gift. A full PC: the button says so.
- **Gen 1/Gen 2 to Gen 3**, per Pokémon:
  - species and moves carry over (all 251 species and all Gen 2 moves exist in Gen 3);
  - level and experience as is (experience group per species);
  - DVs to IVs (each 0-15 doubled, +1 when odd keeps parity); stat experience to EVs, scaled into Gen 3's 510 cap;
  - a personality chosen so shininess, gender and Unown's letter match what the old games derived from the DVs;
    nature and ability follow from it;
  - held item mapped to its Gen 3 counterpart, else none; Mail stays behind;
  - OT name and ID from the old save; met location "fateful encounter", met level = level, the old game as origin
    (Gen 3 has no Gen 1/2 origin: the closest allowed value, documented in the code).
- **Ribbons:** the ROM patch at boot (beside the sprite and Nuzlocke patches) renames two event ribbons that no v3
  Pokémon can earn: World Ribbon → **PPPPv2 Ribbon**, Earth Ribbon → **PPPPv1 Ribbon**, new name, a short
  description, and a new badge image (drawn for us, never ROM-derived art). Every v3 console gets the patch, so a
  traded veteran Pokémon shows it anywhere.
- **Pokédex import:** set the seen and caught flags for each species in the old Pokédex (National Dex numbers are
  the same for 1-251), in all the save's copies. Johto species show in Hoenn's Pokédex once the National Pokédex is
  unlocked: check how each of Ruby, Sapphire and Emerald unlocks it; if the player has not got it by the Hall of
  Fame, the import unlocks it.

## Detecting the milestones

- Hall of Fame: already known (`runs.cleared_at`).
- Battle Tower: the save's win streak, singles or doubles, Level 50 or open, for Ruby/Sapphire's tower and
  Emerald's Frontier tower; 21 or more at any report. Find the save fields in pret (pokeruby, pokeemerald).
- Hoenn Pokédex: the game's own Hoenn Pokédex count, or the diploma flag; find it in pret.

## Data

- One-off import commands, like `import-v2`: `import-veterans-v2` reads the v2 saves and Redis players,
  `import-veterans-v1` reads the v1 archive. Raw saves are files (they are saves: never committed); what the site
  shows is parsed into Postgres (veteran, collection, Pokémon rows with their Gen 3 conversion, withdrawals per run).
- A Postgres table of milestones per run (`hall_of_fame`, `tower21`, `hoenn_dex`) and of imports done.

## Testing

- Gen 1 and Gen 2 save readers against real saves (v1's archived Red, v2 saves on the volume) and synthetic ones.
- Conversion: shininess, gender and Unown letter preserved; IV/EV mapping; item mapping; checksum-valid Gen 3
  Pokémon that the game accepts (emulator test: withdraw, open the PC, read it back, see the ribbon).
- Ribbon patch on all three ROMs, original-byte checks; screenshot of the summary's ribbon page.
- Milestone detection from reports; Pokédex import read back from the save.

## Open points to settle while building

- The badge images for the two ribbons (draw them; show the user).
- Exact ribbon descriptions (two short lines each).
- National Pokédex unlock per game.
