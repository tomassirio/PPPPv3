# Battle advice: RAM and ROM facts for Ruby/Sapphire/Emerald (US)

Sources (all fetched 2026-12-12):
- R/S syms: https://raw.githubusercontent.com/pret/pokeruby/symbols/{pokeruby,pokeruby_rev1,pokesapphire,pokesapphire_rev1}.sym
  (rom.go: rev1 .sym is also rev2's)
- E sym: https://raw.githubusercontent.com/pret/pokeemerald/symbols/pokeemerald.sym
- Headers/src: https://raw.githubusercontent.com/pret/{pokeruby,pokeemerald}/master/ + include/main.h,
  include/pokemon.h, include/battle.h, include/battle_main.h (E), include/constants/battle.h,
  include/constants/pokemon.h, src/battle_main.c, src/battle_controllers.c, src/battle_script_commands.c
- ROM checks: ~/Downloads Emerald (USA, Europe), Ruby Rev 2, Sapphire Rev 2 (script: scratchpad/scripts/tt.py)

## 1. R/S share one RAM address set: CONFIRMED

Diffed every EWRAM/IWRAM symbol (0x0202xxxx, 0x0203xxxx, 0x0300xxxx; 723 symbols) across
pokeruby.sym, pokeruby_rev1.sym, pokeruby_rev2.sym, pokesapphire.sym, pokesapphire_rev1.sym,
pokesapphire_rev2.sym: 0 differ. One `rs*` RAM set is valid for all R/S revisions.
ROM addresses DO differ by game/revision (see 6).

Note: pokeruby .sym entries for these battle vars carry size 00000000 (asm-defined); sizes below come
from the C headers or the Emerald .sym.

## 2. RAM addresses

| Symbol | R/S (all revs) | Emerald | Type / size |
|---|---|---|---|
| gMain | 0x03001770 | 0x030022C0 | struct Main (R/S 0x440, E 0x43C) |
| gMain.inBattle byte | 0x03001BAD (+0x43D) | 0x030026F9 (+0x439) | bit 1 (mask 0x02) |
| gBattleTypeFlags | 0x020239F8 | 0x02022FEC | u32 (u16 meaningful in R/S) |
| gBattlersCount | 0x02024A68 | 0x0202406C | u8 |
| gBattlerPartyIndexes | 0x02024A6A | 0x0202406E | u16[4] |
| gBattlerPositions | 0x02024A72 | 0x02024076 | u8[4] |
| gBattleMons | 0x02024A80 | 0x02024084 | struct BattlePokemon[4], 4*0x58 = 0x160 |
| gAbsentBattlerFlags | 0x02024C0C | 0x02024210 | u8, bit n = battler n absent |
| gBattleCommunication | 0x02024D1E | 0x02024332 | u8[8] |
| gBattleOutcome | 0x02024D26 | 0x0202433A | u8 (already in where.go) |
| gBattleControllerExecFlags | 0x02024A64 | 0x02024068 | u32 |
| gBattleMainFunc | 0x030042D4 | 0x03005D04 | fn ptr (Thumb bit set) |
| gPlayerParty / gEnemyParty | 0x03004360 / 0x030045C0 | 0x020244EC / 0x02024744 | |

gBattleTypeFlags matches the existing `rsBattleTypeFlags`/`eBattleTypeFlags` in invasion.go; gMain
matches where.go.

Side of battler i: `gBattlerPositions[i] & 1` (BIT_SIDE=1; 0 = B_SIDE_PLAYER, 1 = B_SIDE_OPPONENT).
`& 2` is BIT_FLANK (left/right). Positions: 0 PLAYER_LEFT, 1 OPPONENT_LEFT, 2 PLAYER_RIGHT,
3 OPPONENT_RIGHT (both games, include/constants/battle.h; E include/battle.h GET_BATTLER_SIDE2).
In non-link battles positions == battler ids (battle_controllers.c SetUpBattleVars: positions[i]=i).
Link battles may swap (pokeruby battle_controllers.c:190-192 sets positions[1]=0, [0]=1): always go via
gBattlerPositions. gBattlerPositions reset to 0xFF per entry (pokeruby battle_controllers.c:91).

## 3. struct BattlePokemon (identical layout both games, size 0x58)

Source: include/pokemon.h in both repos; size confirmed by gBattleMons size 0x160 in pokeemerald.sym
and `MEMSET_ALT(..., 0x58, ...)` in pokeruby battle_main.c sub_8011384.

| Off | Field |
|---|---|
| 0x00 | u16 species |
| 0x02..0x0A | u16 attack, defense, speed, spAttack, spDefense |
| 0x0C | u16 moves[4] |
| 0x14 | u32 IV bitfield (5 bits each hp,atk,def,spe,spa,spd), isEgg bit 30, abilityNum/altAbility bit 31 |
| 0x18 | s8 statStages[8] (6 = neutral) |
| 0x20 | u8 ability |
| 0x21 | u8 type1 (E: types[0]) |
| 0x22 | u8 type2 (E: types[1]) |
| 0x23 | u8 unknown |
| 0x24 | u8 pp[4] |
| 0x28 | u16 hp |
| 0x2A | u8 level |
| 0x2B | u8 friendship |
| 0x2C | u16 maxHP |
| 0x2E | u16 item |
| 0x30 | u8 nickname[11] |
| 0x3B | u8 ppBonuses |
| 0x3C | u8 otName[8] |
| 0x44 | u32 experience |
| 0x48 | u32 personality |
| 0x4C | u32 status1 |
| 0x50 | u32 status2 (STATUS2_FORESIGHT lives here) |
| 0x54 | u32 otId |

Read types from gBattleMons, not base stats: the battle sets them from gBaseStats/gSpeciesInfo on entry
but Conversion/Color Change change them mid-battle.

## 4. BATTLE_TYPE_* bits (include/constants/battle.h)

| Bit | R/S name | E name |
|---|---|---|
| 0x0001 | DOUBLE | DOUBLE |
| 0x0002 | LINK | LINK |
| 0x0004 | WILD | IS_MASTER ("in not-link battles, it's always set") |
| 0x0008 | TRAINER | TRAINER |
| 0x0010 | FIRST_BATTLE | FIRST_BATTLE |
| 0x0020 | BATTLE_TYPE_20 | LINK_IN_BATTLE |
| 0x0040 | MULTI | MULTI |
| 0x0080 | SAFARI | SAFARI |
| 0x0100 | BATTLE_TOWER | BATTLE_TOWER |
| 0x0200 | WALLY_TUTORIAL | WALLY_TUTORIAL |
| 0x0400 | ROAMER | ROAMER |
| 0x0800 | EREADER_TRAINER | EREADER_TRAINER |
| 0x1000 | KYOGRE_GROUDON | KYOGRE_GROUDON |
| 0x2000 | LEGENDARY | LEGENDARY |
| 0x4000 | REGI | REGI |
| 1<<15.. | — | TWO_OPPONENTS(15), DOME 16, PALACE 17, ARENA 18, FACTORY 19, PIKE 20, PYRAMID 21, INGAME_PARTNER 22, ..., RECORDED 24, SECRET_BASE 27, ... |

Special battles treated as no advice (Battle off): 0x200 Wally tutorial in R/S and E (same bit, checked
2026-12-12 against pret/pokeruby and pret/pokeemerald include/constants/battle.h); Palace 1<<17,
Pyramid 1<<21, in-game partner 1<<22, recorded 1<<24 in Emerald only. pokeruby's list ends at 0x4000
(gBattleTypeFlags is u16 there), so those four bits are not applied to R/S.

Wild vs trainer: `flags & 0x08` (TRAINER). Do NOT use 0x04 as "wild": in Emerald it is IS_MASTER, set in
every non-link battle. Double: `flags & 0x01`; gBattlersCount is then 4 (else 2).
Safari: player's battler gBattleMons is zeroed (both games, battle_main.c intro fill) — species 0.

## 5. When is the data valid

Lifecycle (both games, src/battle_main.c):
1. CB2_InitBattleInternal sets `gMain.inBattle = TRUE` (E line 703, R/S line 299) — early, during the
   transition. gBattleMons still holds the PREVIOUS battle's data at this point: BattleStartClearSetData
   does not clear gBattleMons.
2. SetUpBattleVars (battle_controllers.c) sets gBattlersCount and gBattlerPositions.
3. gBattleMainFunc = BeginBattleIntro -> BattleIntroGetMonsData -> PrepareBackgroundSlide ->
   BattleIntroDrawTrainersOrMonsSprites, which copies 0x58 bytes per battler into gBattleMons and sets
   types from base stats. Only from here is gBattleMons current.
4. ... -> HandleTurnActionSelectionState (the player picks Fight/Bag/Pokemon/Run): best gate for advice.
5. Exit: FreeRestoreBattleData (E line 1885) / ReturnFromBattleToOverworld (R/S line 5135) set
   inBattle = FALSE.

gBattleMainFunc ROM addresses (compare with the IWRAM pointer, `| 1` for Thumb):

| Function | R/S all revs (pret name) | Emerald |
|---|---|---|
| BeginBattleIntro | 0x08010800 (sub_8010800) | 0x08039ECC |
| BattleIntroGetMonsData | 0x080112C0 (bc_8012FAC) | 0x0803ABC0 |
| BattleIntroPrepareBackgroundSlide | 0x08011334 (BattlePrepIntroSlide) | 0x0803AC34 |
| BattleIntroDrawTrainersOrMonsSprites (fills gBattleMons) | 0x08011384 (sub_8011384) | 0x0803AC84 |
| TryDoEventsBeforeFirstTurn | 0x08011B00 (BattleBeginFirstTurn) | 0x0803B628 |
| HandleTurnActionSelectionState | 0x08012324 (sub_8012324) | 0x0803BE74 |
| ReturnFromBattleToOverworld | 0x08013EB0 | 0x0803DF70 |
| BattleMainCB2 (gMain.callback2) | 0x0800F808 | 0x08038420 |
| CB2_InitBattle | 0x0800E7C4 | 0x08036760 |

These battle function addresses are identical across all six R/S .sym files (checked).
Lazy, robust gate: `inBattle && gBattleMainFunc == HandleTurnActionSelectionState|1` (advice only while
choosing). Alternative without ROM pointers: inBattle && callback2 == BattleMainCB2 && every battler
i<gBattlersCount has species 1..411 — still has a few-frame stale window (step 3), so the
gBattleMainFunc gate is better. UNVERIFIED on live RAM: none of the battle-state RAM above has been
read from a running mGBA yet; addresses come from .sym only.
Skip battlers with `gAbsentBattlerFlags & (1<<i)` or hp == 0 (fainted, not replaced in doubles).

## 6. ROM tables: names, moves, types

Already in rom.go per revision: speciesNames (gSpeciesNames), moveNames (gMoveNames), battleMoves
(gBattleMoves); words.go decodes them with `name()` (fuller charset than `text()`: handles ' . - ♂ ♀)
and `title()`.
- gSpeciesNames: 11 bytes/entry (POKEMON_NAME_LENGTH 10 + 0xFF), 412 entries (internal species id,
  0 = none), size 0x11B4. Index = gBattleMons.species directly (internal id, not National Dex).
- gMoveNames: 13 bytes/entry (MOVE_NAME_LENGTH 12 + 1), 355 entries, size 0x1207.
- gBattleMoves: 12 bytes/entry (struct BattleMove: effect, power, type @+2, accuracy, pp @+4,
  secondaryEffectChance, target, priority, flags, 3 pad), size 0x10A4 = 355*12. boxmon.go reads pp @+4.
  Note Hidden Power is TYPE_NORMAL in the table (real type from IVs), as is Weather Ball's base.
- gTypeNames: 7 bytes/entry (6 + 0xFF), 18 entries: NORMAL FIGHT FLYING POISON GROUND ROCK BUG GHOST
  STEEL ??? FIRE WATER GRASS ELECTR PSYCHC ICE DRAGON DARK (read from all three ROMs).
- Encoding: Gen 3 charset, 0xFF terminator; A-Z 0xBB-0xD4, a-z 0xD5-0xEE, 0-9 0xA1-0xAA, space 0x00
  (gen3.go text(), words.go nameChars).

ROM checks on real ROMs (E, Ruby Rev 2, Sapphire Rev 2): move 1/33/85/354 = POUND/TACKLE/THUNDERBOLT/
PSYCHO BOOST; species 1/25/122/411 = BULBASAUR/PIKACHU/MR. MIME/CHIMECHO; Tackle battle move bytes
[0,35,0,95,35,...], Thunderbolt [6,95,13,...] (type 13 = ELECTRIC).

| Table | Ruby 1.0 | Ruby 1.1/1.2 | Sapphire 1.0 | Sapphire 1.1/1.2 | Emerald |
|---|---|---|---|---|---|
| gTypeEffectiveness | 0x081F9720 | 0x081F9738 | 0x081F96B0 | 0x081F96C8 | 0x0831ACE8 |
| gTypeNames | 0x081F9870 | 0x081F9888 | 0x081F9800 | 0x081F9818 | 0x0831AE38 |
| gSpeciesNames | 0x081F716C | 0x081F7184 | 0x081F70FC | 0x081F7114 | 0x083185C8 |
| gMoveNames | 0x081F8320 | 0x081F8338 | 0x081F82B0 | 0x081F82C8 | 0x0831977C |
| gBattleMoves | 0x081FB12C | 0x081FB144 | 0x081FB0BC | 0x081FB0D4 | 0x0831C898 |
(1.0 rows: .sym only, UNVERIFIED on a ROM.)

### Type ids (include/constants/pokemon.h, both games)
NORMAL 0, FIGHTING 1, FLYING 2, POISON 3, GROUND 4, ROCK 5, BUG 6, GHOST 7, STEEL 8, MYSTERY 9
("???", Curse), FIRE 10, WATER 11, GRASS 12, ELECTRIC 13, PSYCHIC 14, ICE 15, DRAGON 16, DARK 17.
(E also TYPE_NONE 255.)

### gTypeEffectiveness format
Flat u8 triples {attackType, defendType, multiplier}; size 0x150 = 336 bytes = 112 triples.
Multiplier: 0 = TYPE_MUL_NO_EFFECT, 5 = NOT_EFFECTIVE, 10 = NORMAL (never appears in table),
20 = SUPER_EFFECTIVE (E include/battle_main.h, R/S include/battle.h). Unlisted pair = x1.
- Triples 0..107: the chart (108 entries).
- Triple 108: {0xFE, 0xFE, 0} TYPE_FORESIGHT separator.
- Triples 109, 110: {NORMAL, GHOST, 0}, {FIGHTING, GHOST, 0} — skipped when target has
  STATUS2_FORESIGHT (the loop `break`s at 0xFE).
- Triple 111: {0xFF, 0xFF, 0} TYPE_ENDTABLE.
Dual types: multiplier applied for type1, and for type2 only if type2 != type1 (mono-types store the
same type twice) — battle_script_commands.c Cmd_typecalc ~line 1396.
Not in the table: Levitate (Ground immunity), Wonder Guard, Flash Fire, Volt/Water Absorb, STAB.

Verified: the 336 bytes are byte-identical in Emerald, Ruby Rev 2 and Sapphire Rev 2 ROMs.

Hardcode vs read: hardcoding is easier. The table is the same in every cartridge, and reading it means
a new ROM column for 5 revisions. A Go [18][18] chart (or the 111 triples from
pret/pokeemerald src/battle_main.c gTypeEffectiveness / pret/pokeruby data/type_effectiveness.inc) needs
no ROM read. Move/species names already come from the ROM
via words.go. Move types need gBattleMoves (+2), already a rom.go column.
