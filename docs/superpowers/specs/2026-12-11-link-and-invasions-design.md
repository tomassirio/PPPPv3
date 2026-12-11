# Part 6: Link Cable (2–4 Players) & Map Invasions — design

Date: 2026-12-11.

Roadmap item 6 from `docs/superpowers/specs/2026-12-07-foundation-design.md`:
1. **Cross-Pod GBA Link Cable (2–4 players)** for Cable Club trading, 1v1 battles, 2v2 Multi Battles,
   and Mixing Records — guaranteed to work across Kubernetes worker pods.
2. **Fast Dark Souls-Style Map Invasions** — trigger a battle against another Pib directly from
   seeing their ghost on the overworld map, only when neither player is in a dialogue, menu, battle,
   or other compromising state.

---

## Lessons from PPPPv2

In PPPPv2 (Game Boy / SameBoy), we built a custom **Network Cable** (`sameboy_jni.c`) rather than
relying on SameBoy's in-process lockstep:
- Each console ran on its own worker pod; the brain relayed 10-byte serial messages (`MSG_TRANSFER`,
  `MSG_REPLY`, `MSG_TIME`) over the existing brain ↔ worker WebSocket.
- `LinkService` managed a lobby, 1-on-1 challenges, active sessions, wrong-room warnings, and
  auto-unplug on leaving the Cable Club.
- Why this mattered: in Kubernetes with 3+ worker pods, two players' consoles routinely land on
  different nodes. Requiring same-pod placement or migrating savestates between pods is brittle.

---

## 1. Cross-Pod 2–4 Player GBA Link Cable

### Why GBA `SIO_MULTI` is cleaner than Game Boy serial

Game Boy serial was 2-player, 8-bit, and either side could initiate transfers on its own clock.
GBA Multiplayer SIO (`SIO_MULTI`, used by Ruby, Sapphire, and Emerald in `src/link.c`) is strictly
**Master-driven** and natively supports **2, 3, or 4 players**:
- **Slot 0 (Master)** is the only console that starts a transfer (by writing `SIOCNT.Busy = 1`).
- **Slots 1..N-1 (Slaves)** never start transfers; they write their 16-bit outgoing word to
  `REG_SIOMLT_SEND` and wait for `GBA_IRQ_SIO`.
- Every transfer is one atomic 4 × 16-bit exchange (`SIOMULTI0..3`; unconnected slots read `0xFFFF`).
- Gen 3's `src/link.c` paces transfers with Timer 3 (~12,608 cycles ≈ 0.75 ms, ~22 transfers/frame).

### Custom `GBASIODriver` (`backend/internal/emu/cable.go`)

Each console process attaches a custom `struct GBASIODriver` to `&gba->sio` for `SIO_MULTI`:
- On `REG_SIOCNT` writes in `SIO_MULTI` mode, sets `ID = slot`, `Ready = 1`, `Slave = (slot != 0)`.
- When **Master (slot 0)** sets `SIOCNT.Busy = 1`:
  - Captures `REG_SIOMLT_SEND`, marks `stalled = true`, and sets `gba->earlyExit = true` so
    `core->runLoop` returns immediately on that exact cycle.
- While linked, consoles run in **cycle slices** (`DefaultSliceCycles = 4096` cycles, `< 12,608`)
  via an `mTimingEvent`, so Slaves always finish `SerialIntr` and prepare their next `REG_SIOMLT_SEND`
  between consecutive Master transfers.
- Fast-forward (`fastBit`) is ignored while linked so all 2–4 consoles run at synchronized 1×.

### Wire & Hub Protocol (Cross-Pod over Brain ↔ Worker WebSocket)

Zero new ports, zero pod-to-pod networking, zero savestate migration:
- `wire.LinkPlug` (`'C'`): brain → worker → console: `[sessionID u64][slot u8][players u8]` (10 B).
- `wire.LinkUnplug` (`'c'`): brain → worker → console: detach cable, unblock any stall with `0xFFFF`.
- `wire.LinkMsg` (`'N'`): fixed 21-byte binary frame `[op u8][sessionID u64][seq u32][words 8 B]`:
  1. `LinkMasterStart (1)`: Master → Brain (`words[0] = masterSend`).
  2. `LinkSlaveReq (2)`: Brain → Slaves `1..N-1`.
  3. `LinkSlaveReply (3)`: each Slave → Brain (`words[slot] = slaveSend`, or `0xFFFF` if not in `SIO_MULTI`).
  4. `LinkDone (4)`: Brain → ALL `0..N-1` (`words[0..3]`). Each console writes `SIOMULTI0..3`,
     clears `SIOCNT.Busy`, and raises `GBA_IRQ_SIO` if `SIOCNT.Irq` is set.

On LAN/k3s (< 0.5 ms RTT), 22 transfers/frame fit inside the 16.7 ms frame budget. If any participant
disconnects, crashes, or times out (2 s transfer timeout), the Brain's `fleet` Link Hub sends
`LinkUnplug` to all remaining peers so no console ever hangs.

### Cable Club Rooms (2–4 Players)

`backend/internal/link` replaces v2's 2-player-only lobby with **rooms**:
- `kind`: `trade` (2 players), `battle` (2 players), `multi` (4 players, 2v2 Multi Battle),
  `mix` (2–4 players, Mix Records).
- Host creates a room; up to `maxPlayers` join; host starts (or auto-starts when full).
- Host gets slot 0 (Master); joiners get slots 1..N-1 (Slaves).
- Direct 1-on-1 `challenge` / `accept` / `decline` is also supported as a 2-player room shortcut.
- Any participant can `unplug` at any time.

---

## 2. Fast Dark Souls-Style Map Invasions

### How we know a player is safe to invade

PPPPv3's `ground` package already polls every watched console every 250 ms (`gen3.ReadWhere`) and
maintains `ground.Standing(pib)`:
- `OW == true`: `gMain.callback2 == CB2_Overworld` (not in a battle, bag, party screen, PC, or fade).
- `Free == true`: `sLockFieldControls == 0` (not in a dialogue, text box, start menu, or cutscene).
- `Map != ""`: on a known Hoenn overworld map.

We add a safe-zone check (never invade inside Pokémon Centers, Gyms, the League, Cable Club, or
Safari Zone) and per-Pib cooldowns + opt-out preference.

### Two Invasion Modes

1. **Instant Ghost Invasion (Secret Base Trainer — RAM `Poke` only, zero ROM patches, ships first)**
   - Triggered directly by clicking a rival's ghost on the map (`Ghosts.svelte`) when both Pibs are
     `Standing` on the same map.
   - Server reads the invader's `gPlayerParty` (including moves & held items from `gen3`), clamps
     levels to `victimTopLevel + 3`, builds a `SecretBaseRecord` (`gen3.BuildSecretBase`), and
     injects it + a small RAM bytecode script (`PrepSecretBaseBattleFlags` → `DoSpecialTrainerBattle`
     → `HealPlayerParty`) into the victim's console via `wire.Poke`.
   - Works cross-game (Ruby ↔ Sapphire ↔ Emerald) because `SecretBaseRecord` is identical across Gen 3.
   - Zero consent lag (true Dark Souls invasion); `HealPlayerParty` at the end ensures the victim is
     never stranded; original secret-base slot bytes are restored after the fight.

2. **Live Map Duel (Real-Time PvP from the Overworld — Phase 2)**
   - Uses our **Cross-Pod GBA Network Link Cable** directly — no separate duel process or savestate
     migration needed (unlike the earlier `2026-12-07-invasions.md` research, which assumed in-process
     `GBASIOLockstep`).
   - Victim receives a 20 s Dark Souls banner ("Aqua CAMI invades Route 110 — Fight live?").
   - On accept: Brain plugs both consoles into `fleet.LinkHub` (slots 0 & 1) and invokes a small
     per-revision Thumb routine patched into free ROM space (`carts/patch.go`):
     `SavePlayerParty()` → `OpenLink()` → wait `gReceivedRemoteLinkPlayers` → `CB2_InitBattle` →
     on return: `CloseLink()` → `LoadPlayerParty()` → `CB2_ReturnToField`.
   - Both players fight live and return to their exact tile on the overworld.
