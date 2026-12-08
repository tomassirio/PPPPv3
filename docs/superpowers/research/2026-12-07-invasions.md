# Invasions: research

Dark Souls-style invasions for roadmap item 6 (Cable Club, Live 2v2, Wonder Trade): a Pib of one side
drops into a Pib of the other side's game and fights them. Two shapes were researched:

- **A. Live invasion**: a real link battle between the two running games, then both go back to where
  they stood.
- **B. Ghost invasion**: the invader's party is copied into the victim's game as a computer-controlled
  trainer.

Sources are pret's decompilations (`pret/pokeemerald`, `pret/pokeruby`, `master`; addresses from the
`symbols` branch: `pokeemerald.sym`, `pokeruby.sym`) and mGBA 0.10.5, the version
`backend/third_party/mgba.sh` pins. pokeruby still names many functions `sub_XXXXXXX`; those are cited
as they are. Anything marked **verify** was not confirmed from source and belongs in the spike.

## What we have today

- `emu.Core` (`backend/internal/emu/core.go`) wraps libmgba: `RunFrame`, `SetKeys`, `State`/`LoadState`,
  `Peek`. There is **no memory write**; mGBA's `struct mCore` has `busWrite8` and `rawWrite8`
  (`include/mgba/core/core.h`), so a `Poke` is a few lines of cgo plus a `wire` message.
- One console process = one core (`emu.Run`, `backend/internal/emu/console.go`), booted from `wire.Boot`
  (the patched ROM from `carts`), `wire.Path`, `wire.State`.
- `carts/patch.go` already applies IPS and byte patches per ROM sha1; the registry is empty.
- `gen3` reads `gPlayerParty` (100-byte `struct Pokemon` x 6) and decodes species/level/HP only;
  moves (Attacks substructure) and held item (Growth substructure) are in the same decrypted data.
- Turf (`docs/superpowers/specs/2026-12-07-turf-war-design.md`): every source calls `turf.Earn` with its
  own source name and base; the 2v2 pays +15 to the winners in the zone. Daily cap 60 base points.

## A. Live invasion

### How the games start a link battle

Emerald, `src/cable_club.c`:

1. The Colosseum desk script (`data/scripts/cable_club.inc`) saves (`call Common_EventScript_SaveGame`),
   then `special TryBattleLinkup` → `CreateLinkupTask(2, 2)`: `OpenLink` (`src/link.c`), wait for the
   SIO handshake and the exchange of `struct LinkPlayer` blocks (`gLinkPlayers`,
   `gReceivedRemoteLinkPlayers`), confirm.
2. `special HealPlayerParty`, `special SavePlayerParty`, warp both players into
   `MAP_BATTLE_COLOSSEUM_2P`; the room runs in link-overworld mode (`CB1_OverworldLink`, both players'
   keys go over the cable).
3. Stepping on a seat → `ColosseumPlayerSpotTriggered` → `Task_StartWiredCableClubBattle`:
   `SetCloseLinkCallback`, wait, then `SetLinkBattleTypeFlags` (`BATTLE_TYPE_LINK | BATTLE_TYPE_TRAINER`
   for singles), `gTrainerBattleOpponent_A = TRAINER_LINK_OPPONENT` (2048),
   `SetMainCallback2(CB2_InitBattle)`, `gMain.savedCallback = CB2_ReturnFromCableClubBattle`.
4. `CB2_ReturnFromCableClubBattle`: `LoadPlayerParty` (the party is restored: link battles cost
   nothing), `SavePlayerBag`, records, then `CB2_SetUpSaveAfterLinkBattle` →
   `CB2_ReturnToFieldFromMultiplayer` (`src/overworld.c`), which puts the game back into
   `CB1_OverworldLink` in the Colosseum.

Ruby/Sapphire (`pokeruby/src/cable_club.c`) is the same shape with unnamed functions:
`sub_808382C` sets the flags and `CB2_InitBattle`, `sub_8083958` is the return
(`LoadPlayerParty`, `SavePlayerBag`, then `sub_805465C`).

The wire: `src/link.c` runs the GBA's 16-bit **multiplayer SIO** (`REG_SIOCNT = SIO_MULTI_MODE` in
`EnableSerial`), Timer 3 paces transfers, handshake values `MASTER_HANDSHAKE 0x8FFF` /
`SLAVE_HANDSHAKE 0xB9A0` (`include/link.h`), states `LINK_STATE_START0 … LINK_STATE_CONN_ESTABLISHED`.
The battle itself then exchanges blocks every turn (`gLinkBattleSendBuffer`/`RecvBuffer`).

**Cross-game:** supported by the games. Emerald's `FindLinkBattleMaster` (`src/battle_main.c`, "inlined
in Ruby/Sapphire") picks the master across different versions, and the battle start only sends the
recorded-battle RNG seed when both `gLinkPlayers[i].version` are `VERSION_EMERALD`. R/S ↔ E link
battles are an official feature.

### Starting one from the overworld and coming back

The return path is the hard part: the Cable Club's return (`CB2_ReturnToFieldFromMultiplayer`) assumes
the Colosseum's link-overworld and must not be reused. A normal trainer battle, though, already leaves
the field and comes back to the same tile: `CB2_ReturnToField` → `CB2_ReturnToFieldLocal` reloads the
map from `gSaveBlock1Ptr->location` and the saved player position. So an invasion needs a small native
routine **added to the ROM** (free ROM space, via `carts` patches):

```
SavePlayerParty(); OpenLink();                 // then wait: gReceivedRemoteLinkPlayers
gBattleTypeFlags = BATTLE_TYPE_LINK | BATTLE_TYPE_TRAINER;
gTrainerBattleOpponent_A = TRAINER_LINK_OPPONENT;
gMain.savedCallback = InvadeReturn;            // ours: CloseLink(); LoadPlayerParty(); CB2_ReturnToField
SetMainCallback2(CB2_InitBattle);
```

One routine per supported revision (Ruby/Sapphire rev 0/1/2 and Emerald each have their own addresses),
in Thumb, hand-assembled or built with a tiny devkitARM step. The battle code also needs
`gLinkPlayers` filled the way the linkup task fills them (`LinkCB_RequestPlayerDataExchange`); calling
the game's own `OpenLink` and waiting for `gReceivedRemoteLinkPlayers` does that. **Verify:** that
`CB2_InitBattle` with the link flags is happy without the `SetCloseLinkCallback` step and without the
Colosseum's `gLinkType = LINKTYPE_BATTLE`.

Triggering the routine needs no ROM hook: the script engine runs a bytecode pointer from RAM.
`ScriptContext_SetupScript` (`src/script.c`, same name in pokeruby) only initialises
`sGlobalScriptContext` (Emerald `0x03000E40`, Ruby `0x030005B8`), sets `sGlobalScriptContextStatus`
(`0x03000E38` / `0x030005B0`) to running and locks field controls (`sLockFieldControls`). The backend can
do the same with writes, when the context is idle and the game is in the overworld, pointing it at a
3-line RAM script: `lock` / `callnative <ROM routine>` / `end`.

### Linking two server-side cores

mGBA 0.10.5 has GBA multiplayer SIO lockstep: `struct GBASIOLockstep` and `struct GBASIOLockstepNode`
(`include/mgba/internal/gba/sio/lockstep.h`), `GBASIOLockstepInit`, `GBASIOLockstepNodeCreate`,
`GBASIOLockstepAttachNode`, then `GBASIOSetDriver(&gba->sio, &node->d, SIO_MULTI)`. The node keeps the
cores in step by **cycles**, through the callbacks in `struct mLockstep` (`include/mgba/core/lockstep.h`:
`lock`, `unlock`, `signal`, `wait`, `addCycles`, `useCycles`, `unusedCycles`, `unload`). The only user,
the Qt `MultiplayerController`, runs every core **in one process, one thread each**, with a mutex and
`mCoreThreadWaitFromThread`/`mCoreThreadStopWaiting`.

Our consoles are one process each, often on different nodes. Options:

1. **Duel process** (recommended): for the fight, pause both consoles, take both savestates
   (`wire.SaveState`), start one process on one worker that loads both states into two cores attached
   to one `GBASIOLockstep` (two OS-locked threads, `mLockstep` callbacks on a mutex/cond, as Qt does),
   streams each core's video to its own Pib, then hands each final state back to its console.
   Savestates already cross the wire, so this is new process code, not new infrastructure.
2. Cross-process lockstep: implement `mLockstep` over a socket. Every SIO transfer (several per frame)
   becomes a round trip; across nodes that stalls both games. Not worth it.

### What the victim sees

- In the web UI, not in-game: "An Aqua Pib invades Route 110. Fight?" with a 20 s countdown; decline
  or timeout = no fight, no points, the invader is told.
- On accept both games freeze (pause), fade, and the battle runs in the duel process; both Pibs see
  their own side. Afterwards each console resumes from its post-battle state on the same tile.
- Only when the victim is in the overworld with an idle script context (`CB1_Overworld`/`CB2_Overworld`
  in `gMain`, status shut down): never in a battle, menu, cutscene or Gym.

### Cheating, abuse, failure

- Soft reset or closing the tab mid-fight: the server holds both cores, so the only exit is a
  disconnect; treat a lost viewer for 60 s as a forfeit.
- `LoadPlayerParty` in our return routine restores the party: no lasting cost, same as the Cable Club.
- Any failure (link error, duel process crash): both consoles go back to their pre-invasion states,
  which we took anyway. Nothing is written to the battery save until the game saves itself.
- Desync between the two games' battle engines is the games' own problem and was solved by Game Freak
  for real cables; lockstep keeps the cycles exact.

### Feasibility, effort, risks

- **Feasibility:** possible, every piece exists, but it stacks three unknowns: native ROM code per
  revision, a two-core process with lockstep, and the link handshake outside the Colosseum.
- **Effort: XL.** ROM routine x 4+ revisions, `Poke`, duel process and its streaming, state hand-off,
  UI, turf.
- **Risks:** link handshake hangs outside the Cable Club setup; Ruby's unnamed symbols per revision; the
  duel process doubles one worker's CPU for the fight; latency for the two viewers is fine, but a
  worker restart kills the fight.
- **Recommended first spike:** a Go test that loads two Emerald cores **in one process** with
  `GBASIOLockstep`, both started from savestates standing in the Colosseum, and drives keys until both
  reach `CB2_InitBattle`. If the stock Cable Club battle runs in-process, the rest is plumbing; if not,
  stop here.

## B. Ghost invasion

### Which mechanism to reuse: the Secret Base trainer

Secret Base battles are the game's own "another player's party as an AI trainer":

- `PrepSecretBaseBattleFlags` (Emerald `src/secret_base.c`): `gTrainerBattleOpponent_A =
  TRAINER_SECRET_BASE` (1024), `gBattleTypeFlags = BATTLE_TYPE_TRAINER | BATTLE_TYPE_SECRET_BASE`.
- `SecretBase_EventScript_BattleTrainer` (`data/scripts/secret_base.inc`): `special
  PrepSecretBaseBattleFlags`, `setvar VAR_0x8004, SPECIAL_BATTLE_SECRET_BASE`, `special
  DoSpecialTrainerBattle`, then branches on `VAR_RESULT` = `B_OUTCOME_WON` (1) / `LOST` (2) /
  `DREW` (3), then `special HealPlayerParty`.
- `AllocateBattleResources` (`src/battle_util2.c`) sees `BATTLE_TYPE_SECRET_BASE` and calls
  `CreateSecretBaseEnemyParty(&gSaveBlock1Ptr->secretBases[VarGet(VAR_CURRENT_SECRET_BASE)])`
  (`src/pokemon.c`), which fills `gEnemyParty` from `struct SecretBaseParty`: per mon `personality`,
  4 `moves`, `species`, `heldItems`, `levels`, one `EVs` byte (all stats), IVs fixed at 15. The
  trainer's name and class come from the same record.
- `CreateNPCTrainerParty` (`src/battle_main.c`) returns early for `TRAINER_SECRET_BASE`, so nothing else
  touches the party.
- Ruby/Sapphire: same struct (`SecretBaseRecord`) and `CreateSecretBaseEnemyParty`
  (`src/pokemon_2.c`), called from the special `sub_80BCE1C` (`src/secret_base.c`).

Personality carries nature, gender, ability slot and shininess, and `CreateMon` recomputes stats from
species and level, so the ghost is the invader's team in everything but exact IVs/EVs. That also makes
a **level cap** trivial: write a lower level and the game recomputes the stats.

Rejected: Battle Tower/e-Reader trainers (`TRAINER_EREADER`, R/S `battle_tower.c`, Emerald
`frontier_util.c`) need Tower state and separate party structs per game; Trainer Hill is Emerald-only;
filling `gEnemyParty` with raw 100-byte mons is exact but loses the name/pic the record gives for free.

### Getting it into the victim's game (RAM only, no ROM patch)

1. **Party in:** read the invader's `gPlayerParty` (already read) and decode moves and held item too
   (small `gen3` extension), build a `SecretBaseParty` and the record header (invader's name, gender,
   trainer id). Write it into one `gSaveBlock1Ptr->secretBases[i]` slot (Emerald `SaveBlock1 + 0x1A9C`,
   Ruby `gSaveBlock1 + 0x1A08`) after keeping its old bytes; restore them after the fight. Set
   `VAR_CURRENT_SECRET_BASE` to that slot.
2. **Script in:** write a bytecode script into a RAM buffer and start it the way
   `ScriptContext_SetupScript` does (section A: `sGlobalScriptContext`, `sGlobalScriptContextStatus`,
   `sLockFieldControls`). Script: `lock`, `msgbox "A ghost of Aqua CAMI blocks the way!"`,
   the Secret Base battle lines above, `release`, `end`. Specials are called by index into `gSpecials`
   (Emerald `0x081DBA64`, Ruby `0x0814B194`); indices come from `data/specials.inc`.
3. **Sprite (later):** an object event the player can see. `gSaveBlock1Ptr->objectEventTemplates`
   (Emerald `+0xC70`) holds the map's templates; appending one and running `addobject` in the script
   shows a trainer walking up. A message-only ghost is enough for the first version.
4. **Outcome out:** when the script ends, `Peek` `gBattleOutcome` (Emerald `0x0202433A`, Ruby
   `0x02024D26`) or the RAM byte the script copies `VAR_RESULT` into, then restore the secret-base slot.
   The worker already polls the game every 30 s; an invasion polls faster while one runs.

Scripts in RAM: the engine reads any pointer (`SetupBytecodeScript`), and the game itself runs RAM
scripts (`ramScript`, `GetRamScript`/`InitRamScript` in `src/script.c`). **Verify** a buffer that the
game never uses while in the field (candidate: the `ramScript` area itself, after keeping its bytes).

### Differences R/S vs Emerald

Same mechanism, different addresses and struct offsets; Ruby's special names are `sub_*` and its
Secret Base battle script must be read to find the exact sequence (it builds the party in
`sub_80BCE1C`, **verify** the battle start). The party bytes are the same format in all three, so an
Emerald invader into a Ruby game is just a copy.

### Victim, invader, abuse

- Victim: no consent needed (it is the game's normal trainer flow; you can't run). An opt-out per Pib
  for streams/accessibility. Only on routes, overworld, idle script context, not in a Gym town's Gym.
- Invader: picks a zone the other side holds, then a target is chosen by the server (not by name, to
  avoid harassment); notification afterwards: "Your ghost beat MATEO on Route 110 (+5)".
- Soft reset during the fight: the battle never finishes; outcome "fled" = no points either way, and
  the secret-base slot is restored on the next poll or on boot.
- Heal after: the script ends with `HealPlayerParty` like the Secret Base does, so ghosts sting but
  never strand a Pib.

### Feasibility, effort, risks

- **Feasibility:** good. Every step uses code the game already runs; no ROM patch; one console.
- **Effort: M.** `Poke` + wire message, party encoder, script bytes per game, the timing guard, a turf
  source, a notification. Sprite is +S.
- **Risks:** RAM script buffer choice; injecting while the game is in an odd state (guard on
  `gMain.callback1/2` and script status); a missed restore leaves a fake secret base in the save
  (restore on boot too); special indices per revision.
- **Recommended first spike:** an emulator test (`PPPP_TEST_ROMS`) on Emerald: boot a save on Route 110,
  `Poke` a Secret Base record with one Mudkip and the 6-command script into RAM, run frames with A
  pressed until `gBattleOutcome` is set. Then the same on Ruby.

## What both need from turf, and fair play

- **Points:** one new `turf.Earn` source per shape, in the zone where the fight happened. Proposal:
  live win +15 (same as a 2v2), live loss 0; ghost beaten by the victim +3 to the victim's side, ghost
  wins +5 to the invader's side. All under the 60/day cap and the usual multipliers.
- **Cooldowns:** a Pib can be invaded once an hour; an invader gets 3 invasions a day; no invading the
  same Pib twice a day.
- **Level cap:** live: matched only if top levels are within 10; ghost: the ghost's levels are clamped
  to the victim's top level + 3 (free, see above).
- **Consent:** live always asks; ghost has an opt-out.
- **Where:** only zones the invader's side doesn't hold; never inside Gyms, the League, Cable Club,
  Safari Zone or during a story script.

## Recommendation

Ship B first (M): it proves `Poke`, RAM scripts and the turf source with one console and no ROM
patches. Run A's spike (two cores, one process, Cable Club battle) in parallel; build A only if it
passes, reusing B's injection.
