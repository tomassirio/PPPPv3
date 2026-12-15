# Battle tint: a held zone's battle backdrop in the holder's colour

Date: 2026-12-15. Follows the turf tint (2026-12-15-turf-tint-design.md).

The user, in a wild battle on Route 101 (held by Aqua): "Maybe the background in battles can change
colour to the team's holding the zone."

## Rules

- A battle that starts on a town or route (map group 0, maps 0–49) of a held, uncontested zone, the
  overworld tint's rule: the map the player stood on (gSaveBlock1's location keeps it through the
  battle). Contested, unheld, indoors, caves: the game's colours.
- Never in link battles, the Battle Tower and the Battle Frontier, recorded battles, the Trainer
  Hill or secret bases (gBattleTypeFlags: LINK, BATTLE_TOWER, DOME..PYRAMID, TOWER_LINK_MULTI,
  RECORDED, RECORDED_LINK, TRAINER_HILL, SECRET_BASE; R/S's flags are a u16). Contests are no
  battle.
- 25% toward the tint's colours (the overworld's is 20%; the backdrop is plainer).
- No state of its own: the looks the consoles already get (`wire.Looks`). No events; replay untouched.

## Where the backdrop's colours are (pret)

`src/battle_bg.c` (pokeemerald `DrawMainBattleBackground` / `LoadBattleTerrainGfx`, pokeruby the same
calls): every environment's palette (grass, long grass, sand, water, cave, building, the stadiums…)
goes in with `LoadCompressedPalette(…, BG_PLTT_ID(2), 3 * PLTT_SIZE_4BPP)` (pokeruby `0x20, 0x60`):
BG palettes 2–4 hold the backdrop and the platforms under the Pokémon. The text box is BG 0–1
(`gBattleTextboxPalette`), the window text BG 5; the HP boxes, Pokémon and trainers are sprites
(OBJ palettes). Only 2–4 change.

The battle scene: gMain.callback2 is `BattleMainCB2` (pret .sym: every R/S revision `0x0800F808`,
Emerald `0x08038420`); the transition (`CB2_InitBattle`) is left alone.

## Approach

`gen3.BattleTinter`, run in the console process after every frame next to `Tinter`, with Tinter's
mechanism (now `paint`, shared): per palette the game's colours (base) and ours (out); a palette that
no longer holds ours was loaded again by the game and becomes the base; Faded written only with no
fade at work (Faded equal to Unfaded), so move animations that blend the backdrop start from the
tinted colours. Out of the battle scene, a palette still holding ours gets its base back; the
overworld loads its own over them anyway, and Tinter takes those as its base (it does nothing while
callback2 is not CB2_Overworld).

## Tests

- `gen3.TestBattleTinterGuards` (fake Ruby memory): not in the battle scene, link and Battle Tower
  flags, a battle begun indoors: nothing; Route 101 with Magma's look: palettes 2–4 in both buffers
  and nothing else; the base back after.
- `emu.TestBattleTint` (real ROM + `.sav` on a town or route): walks at random until a wild battle
  on a town or route, then contested unchanged; Aqua and Magma move BG 2–4 toward blue / red in
  Unfaded, Faded and on screen, every other palette (text box, sprites) untouched; runs from the
  battle and the overworld gets no battle tint writes. Passed on an Emerald save (Oldale: a Wurmple
  on Route 101); the other (Littleroot) found no battle within the walk and skips.
  `PPPP_BATTLE_SHOTS` writes the screens.
