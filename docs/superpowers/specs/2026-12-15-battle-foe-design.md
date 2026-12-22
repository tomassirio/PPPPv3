# Battle foe card

The user: "The route panel, on every fight, should be replaced like it is in PPPPv2 with the opponent
Pokémon's stats." During a wild or trainer battle (never a link battle) /play's Here card (zone, holder,
war bar, Playing here, You today, At risk nearby) gives way to a card about the Pokémon the player is
fighting; it comes back when the battle ends. References: PPPPv2's `BattleFoe.java` +
`components/BattleFoe.svelte`; canvas boards `PlayBattle` (desktop) and `PlayPhoneBattle` (phone).

## What the card shows

Front sprite in a frame of its species' tier (the party cards' `.tier-card`, tier from the Pokédex
list's base-stat-total Power Rating), "Wild" / "Trainer's" (and the held item), "Poochyena ♂ Lv 3",
shiny ★, type chips, the tier letter; the HP bar with "12/12" and a status (PSN, BRN, …); nature
(with its +/− stats), ability, Hidden Power (type + power); the six stats (HP, Attack, Defense,
Speed, Sp. Atk, Sp. Def), each with its IV as a bar and number; "IVs 112/186 ★★☆" (stars at 35, 55,
75 % of 186, PPPPv2's cut); a 2×2 move grid: name, type chip, power ("Status" / "?" for variable),
accuracy ("—" never misses), PP left/max (PP Ups counted).
Doubles: the first foe, and a two-button switcher naming both.

## Reading (gen3)

`ReadBattle` already reads gBattleMons (`struct BattlePokemon`, 0x58 bytes, same layout in pokeruby
and pokeemerald `include/pokemon.h`; addresses in `2026-12-12-battle-ram-notes.md`). For foes it
now also fills `BattleMon.Moves` and `BattleMon.Info`: attack..spDefense +0x02..+0x0A, the IV word
+0x14 (5 bits each: HP, Atk, Def, Spe, SpA, SpD), ability +0x20, pp +0x24, hp +0x28, level +0x2A,
maxHP +0x2C, item +0x2E, ppBonuses +0x3B, status1 +0x4C (personality +0x48 was read already).
The player's battlers stay as they were (moves only).

`Names` (from the cartridge, cached per cartridge) adds each move's accuracy and PP (gBattleMoves
+3, +4), item names (`ItemNames`), ability names (gAbilityNames, 78 × 13 bytes; pret .sym:
pokeruby 0x081FA248, pokeruby_rev1/rev2 0x081FA260, pokesapphire 0x081FA1D8, pokesapphire_rev1/rev2
0x081FA1F0, pokeemerald 0x0831B6DB; checked on the Emerald, Ruby and Sapphire Rev 2 ROMs) and each
species' gender ratio (base stats +16).

The foe's details change every turn (HP, PP), so a battle now differs between choosing points. The
recorder stores the battle only for Nuzlocke runs; it stores `Battle.Bare()` (the details and foe
moves left out), so ev:game is exactly what it was. No new events, no migration: the card is live only.

## Delivery

`guide.Foes(b, n)` builds `{"t":"foe", on, wild, foes:[…]}`. The battle advice hook in `app`
(`battleAdvice`, now `battleLive`) sends it to the Pib's tabs on every battle change of an active
run, for every mode, and `{"t":"foe","on":false}` when the battle ends; Rookies with advice on also
get the advice as before. A mode or advice change mid-battle now takes a sent advice panel down at
the next change. A tab opened mid-battle gets what is up in the live hello (the hook keeps the
last card and advice sent per Pib). Watchers (/ws/watch) carry frames only: no card there (out).

## Look and layout

- Desktop/tablet: the card takes the Here card's place in the middle column; Rookie battle advice
  stays under it, without its "vs Geodude" lines (the card says it). The card is a `.win`, so it
  wears the Emerald window frame picked in Settings; its accents (IV bars, the edge) take the
  player's side colour.
- Phones: the strip (where advice shows on phones) gets a chip "Geodude Lv 12 · 46%" with the
  sprite; a tap opens the full card as a window over the pad, the game screen left in sight (no scrim),
  Minimize closes it (canvas PlayPhoneBattle).

## Out

Battle Frontier special battles (Palace, Pyramid, partner, recorded) and Wally's tutorial (ReadBattle
reports none), watchers, move descriptions, "weak to" lines
(advice has matchups).

## Your own (2026-12-22)

A tap on a Pokémon in /play's party (desktop row, phone tray, landscape bar) opens the same card for
it, in a dialog with the party's sprites on top to switch. `GET /api/v1/party` reads the running
console's party when asked (worker op `details`, `gen3.ReadPartyDetails`, `guide.Own`): nothing is
stored, only your own is served, and eggs are left out. The page asks again when the party changes.
