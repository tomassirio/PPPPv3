# In-Game QoL & Companion Cards

Date: 2026-12-18.

Brings PPPPv2's in-game quality-of-life improvements to PPPPv3's Gen 3 cartridges (Ruby, Sapphire,
Emerald), adds two Hoenn-specific convenience patches (Repel reuse and Mach ↔ Acro Bike swap),
ports PPPPv2's live Move Learning card, and upgrades the Battle Foe card with Dex / Nuzlocke badges
and Gen 3 Physical / Special / Status icons.

---

## Scope

### In
1. **Short Nurse** — skip greeting, `"Heal?"` (Yes/No), `"Healing..."`, skip post-heal chatter & goodbye (keeps one-time Pokérus notice).
2. **Short Save** — `"Save?"` (Yes/No), skip `"already a saved file — overwrite?"` confirmation, `"Saving..."`, keep `"<PLAYER> saved the game."` chime.
3. **Short PC** — skip PC bootup & Lanette/Someone's PC greeting boxes, default Pokémon Storage cursor to **Move Pokémon**.
4. **Short Poké Mart** — trimmed prompt straight into Buy / Sell / See ya!, skip `"Is there anything else…?"` and `"Please come again!"` waits.
5. **Short HMs** — 1–2 word prompts (`"Cut?"`, `"Rock Smash?"`, `"Strength?"`, `"Surf?"`, `"Waterfall?"`, `"Dive?"`, `"Surface?"`), skip `"<MON> used X!"` text and waits.
6. **Forgettable HMs** — allow replacing HM moves on level-up, TM/HM teaching, and Move Tutor without visiting Lilycove's Move Deleter.
7. **Short Cable Club Receptionists** — `"Welcome to the PPPPv3 CABLE CLUB."`, skip the redundant `"Must save before opening the link"` Yes/No confirmation, skip `"Please come in!"` wait.
8. **Gen 5-Style Repel Reuse Prompt** — when Repel wears off, prompt `"REPEL wore off. Use <ITEM>?"` (Yes/No) if any Repel is in the Bag; Yes consumes one and resets steps silently with SFX.
9. **Mach ↔ Acro Bike Swap on `R` While Riding** — pressing `R` while riding a bike on normal ground swaps Mach ↔ Acro in-place, updates the Key Item slot and `registeredItem`, and plays the bike bell SFX.
10. **Move Learning Companion Card** — live `/play` card (from PPPPv2) showing the incoming move's stats, category, STAB, and description alongside your 4 known moves with cursor tracking and ▲/▼ comparisons.
11. **`BattleFoe` Dex / Nuzlocke Badges & Move Category Icons** — wild encounter pills (`New`, `New for Team!`, `Dupe`, `Caught`) and Physical / Special / Status icons on moves.

### Explicitly Out
- **No Auto-Run** and **no Run Indoors** (vanilla movement rules kept).
- **No gameplay/economy changes** (no HMs without teaching, no reusable TMs, no overworld poison survival at 1 HP, no trade-evolution removal).
- **No save-file format changes** and **no RAM layout changes**: every ROM patch stays compatible with existing `.sav` files, parked mGBA save states, and cross-pod Link Cable sessions.

---

## ROM Revisions, Patch Pipeline & Memory Map

### Revisions & Application
- Targets the three production cartridges verified in `backend/data/roms/`: **Emerald 1.0 (`BPEE0`)**, **Ruby 1.2 (`AXVE2`)**, and **Sapphire 1.2 (`AXPE2`)** (same set as `PatchRibbons`, `PatchNicknames`, and `PatchCatchBlock`).
- Applied in [brain.go](file:///Users/tomassirio/Workspace/Personal/PPPPv3/backend/internal/app/brain.go) (`cartOf`) on every console boot **after** `sha1.Sum(rom)` so existing save states remain valid.
- Every patch verifies its expected original bytes or CRC-32 before writing, fails loudly on mismatch, and composes cleanly in any order with `PatchSprite`, `PatchTeamOutfit`, `PatchRibbons`, `PatchNicknames`, and `PatchCatchBlock`.
- Unknown revisions log once and stay unpatched (matching `noRibbonPatch`).

### Free ROM Space (`backend/internal/gen3/rom.go`)
Each 16 MB ROM has >1.38 MB of contiguous `0xFF` tail (`AXVE2` from `0x08EAE250`, `AXPE2` from `0x08EAE3F0`, `BPEE0` from `0x08E3CF70`). Allocate a dedicated 16 KB region directly below `freeRibbons`:

```go
const (
    freeQoL        = 0x08FF8000 // ..0x08FFBFFF (16 KB): QoL hooks, scripts & strings (qol*.go)
    freeQoLEnd     = 0x08FFC000
    freeRibbons    = 0x08FFC000 // ..0x08FFEFFF: PatchRibbons
    freeSprites    = 0x08FFF000 // ..0x08FFF7FF: PatchSprite
    freeNuzlocke   = 0x08FFF800 // ..0x08FFFFFF: PatchNicknames + PatchCatchBlock
)
```

Within `freeQoL`, a simple sequential bump cursor (aligned to 4 bytes, verified all `0xFF` before write, bounds-checked against `freeQoLEnd`) places Thumb hooks, event scripts, and strings without hardcoding sub-offsets across patches. `TestFreeSpaceROMs` checks `freeQoL..freeQoLEnd` is `0xFF` in every cartridge.

### Unused EWRAM Scratch (`0x0203FE00..0x0203FE7F`)
Already proven unused by all three games (`CatchBlockRAM` comment in [catchblock.go](file:///Users/tomassirio/Workspace/Personal/PPPPv3/backend/internal/gen3/catchblock.go); Emerald EWRAM ends at `0x0203CF64`, R/S at `0x0203A3D5`):

| Address | Size | Owner | Purpose |
| --- | --- | --- | --- |
| `0x0203FE00` | 36 B | `CatchBlockRAM` (existing) | 32 B area bitmap + 4 B active encounter PID |
| `0x0203FE40` | 2 B | `RepelRAM` | `uint16` item ID of last Repel used (`0` if unset; falls back to Bag search) |
| `0x0203FE50` | 16 B | `MoveLearnRAM` | Move Learning live state struct (magic `"ML"`, state, slot, move ID, cursor, seq) |

Zeroed automatically on cold boot / soft reset; preserved inside mGBA save states; never touches `.sav`.

---

## Part 1 — In-Game Text & Script QoL (`gen3/qol_text.go`)

All strings use Gen 3's existing character encoding (`gen3` encoder, EOS `0xFF`). Where a replacement string is shorter than or equal to the original, it can be written in place or placed in `freeQoL` with pointers updated.

### 1. Short Nurse (`EventScript_PkmnCenterNurse`)
- **Vanilla (`data/scripts/pkmn_center_nurse.inc`):** Greeting → `"Would you like to rest your POKéMON?"` (Yes/No) → `"Okay, I'll take your POKéMON..."` → heal animation + jingle → `"Thank you for waiting. We've restored..."` → `"We hope to see you again!"`.
- **Patched:**
  - Jump past the initial greeting straight to `msgbox "Heal?", MSGBOX_YESNO`.
  - On **Yes**: `message "Healing..."` (no `waitbuttonpress`), run `EventScript_PkmnCenterNurse_HealPkmn` (machine animation, `special HealPlayerParty`, jingle, bow).
  - After healing: preserve the one-time **Pokérus** branch (`FLAG_POKERUS_EXPLAINED`) if triggered; otherwise skip `"Thank you for waiting..."` and `"We hope to see you again!"` directly to `release; end`.
  - On **No**: skip `"We hope to see you again!"` directly to `release; end`.

### 2. Short Save (`src/start_menu.c`)
- **Vanilla:** `"Would you like to save the game?"` (Yes/No) → `"There is already a saved file. Is it okay to overwrite it?"` (Yes/No) → `"SAVING… DON'T TURN OFF THE POWER."` → `"<PLAYER> saved the game."` + chime.
- **Patched:**
  - Replace confirmation prompt string with `"Save?"` (Yes/No kept).
  - Patch `SaveConfirmInputCallback` (or `SaveOverwriteInputCallback` entry) so Yes skips the overwrite confirmation completely and proceeds directly to saving (every Pib owns an isolated save file).
  - Replace saving progress string with `"Saving..."`.
  - Keep `"<PLAYER> saved the game."` + save chime so players have clear confirmation.

### 3. Short PC (`data/scripts/pc.inc` & `src/pokemon_storage_system.c`)
- **Vanilla:** `"<PLAYER> booted up the PC."` → top menu → `"Accessed SOMEONE'S / LANETTE'S PC."` → `"POKéMON Storage System opened."` → Storage menu defaulting to `WITHDRAW POKéMON` (index 0) → exit messages.
- **Patched:**
  - Skip `"<PLAYER> booted up the PC."` (play `SE_PC_ON`, open the top PC selector directly so `<PLAYER>'s PC` for Item Storage / Daily & Mentor Gifts remains one click away).
  - Selecting Pokémon Storage skips `"Accessed ...'s PC."` and `"POKéMON Storage System opened."` straight into the Storage menu.
  - Set the initial Storage menu cursor to **`MOVE POKéMON`** (index 2 in both R/S and Emerald — lets players withdraw, deposit, rearrange, and switch boxes from one screen).
  - Skip `"<PLAYER> logged off."` / `"Exited..."` waitbuttons on exit (keep `SE_PC_OFF`).

### 4. Short Poké Mart (`src/shop.c` & standard Mart clerk scripts)
- **Vanilla:** Clerk `msgbox "Hi there! May I help you?"` → `pokemart` opens Buy/Sell/See ya! → exiting Buy/Sell prints `"Is there anything else I can help you with?"` → See ya! exits to clerk `msgbox "Please come again!"`.
- **Patched (matching Pokémon Center style):**
  - Patch the standard Mart clerk greeting strings (`gText_HowMayIServeYou` / `Common_EventScript_Pokemart` clerks) and skip the pre-mart button wait where a clerk immediately calls `pokemart`, opening Buy/Sell/See ya! with `"Shop?"` as the prompt.
  - Replace `"Is there anything else I can help you with?"` with `"Shop?"` (no extra pause).
  - Skip the post-mart `"Please come again!"` waitbutton so choosing `"See ya!"` or pressing `B` closes the shop immediately.
  - Leave unique/story clerks (e.g. Slateport Energy Guru, Herb Shop, Battle Frontier Exchange) untouched unless they share the standard `pokemart` flow.

### 5. Short HMs (`data/scripts/field_move_scripts.inc`)
- **Patched prompts (Yes/No kept):**
  - Cut → `"Cut?"`
  - Rock Smash → `"Rock Smash?"`
  - Strength → `"Strength?"`
  - Surf → `"Surf?"`
  - Waterfall → `"Waterfall?"`
  - Dive (going under) → `"Dive?"`
  - Dive (surfacing) → `"Surface?"`
- **Patched execution:** Skip `"<MON> used CUT!"`, `"<MON> used ROCK SMASH!"`, `"<MON> used STRENGTH!"`, `"STRENGTH made it possible to move boulders around!"`, `"<MON> used SURF!"`, `"<MON> used WATERFALL!"`, and `"<MON> used DIVE!"` (and their `waitmessage`/`closemessage` waits) so answering Yes executes the field move immediately.
- Keep `"Can't use here"`, missing-badge, and `"no Pokémon knows..."` messages intact.

### 6. Forgettable HMs (`src/pokemon_summary_screen.c` / `IsMoveHm`)
- **Target:** The `IsMoveHm(move)` guard when selecting a move to forget (level-up in/out of battle, TM/HM teaching, Move Tutor, Move Relearner — all go through the summary screen's move-selection confirmation `ShowSelectMovePokemonSummaryScreen` / `SummaryScreen_HandleMoveSelectInput`, plus any direct battle-script check).
- **Patched:** Bypass the `IsMoveHm` rejection branch in move-forgetting so `"HM moves can't be forgotten now."` never triggers and the move is replaced normally.
- Keep `IsMoveHm` intact outside move-forgetting (e.g., release safety checks remain untouched).

### 7. Short Cable Club Receptionists (`data/scripts/cable_club.inc`)
- **Patched:**
  - Brand the 2F Cable Club receptionist greeting: `"Welcome to the PPPPv3 CABLE CLUB."`
  - Skip the `"Before opening the link, you must save the game. Is that okay?"` Yes/No confirmation so selecting a room saves immediately (with `shortSave`, no overwrite prompt either) and enters the link wait.
  - Skip the `"Please come in!"` button wait once all players connect so the player walks straight into Trade Center / Colosseum / Record Corner.

---

## Part 2 — In-Game Mechanic QoL (`gen3/qol_mech.go`)

### 8. Gen 5-Style Repel Reuse Prompt
- **Record last Repel used:**
  - Hook `ItemUseOutOfBattle_Repel` (`src/item_use.c`, called whenever Repel / Super Repel / Max Repel is used from the Bag).
  - Store `gSpecialVar_ItemId` into `RepelRAM` (`0x0203FE40`) before continuing normal execution.
- **When `VAR_REPEL_STEP_COUNT` reaches 0 (`UpdateRepelCounter` / `EventScript_RepelWoreOff`):**
  - Replace `EventScript_RepelWoreOff`'s script pointer (or hook its entry) with a custom script + Thumb `callnative` helper in `freeQoL`:
    1. Read `item = *(uint16*)RepelRAM`. If `item` is valid (`ITEM_REPEL`, `ITEM_SUPER_REPEL`, or `ITEM_MAX_REPEL`) and `CheckBagHasItem(item, 1)` is true, pick `item`.
    2. Otherwise (first use after cold reboot, or that Repel type ran out), scan Bag in order: `ITEM_REPEL`, `ITEM_SUPER_REPEL`, `ITEM_MAX_REPEL` (first found wins).
    3. If **no Repel** is in the Bag: run vanilla `"REPEL's effect wore off…"` (`MSGBOX_SIGN`) and return.
    4. If **one is available**: write `item` to `VAR_0x8004`, call `CopyItemName(gStringVar2, item)`, and run:
       - `msgbox "REPEL wore off.\nUse {STR_VAR_2}?", MSGBOX_YESNO`
       - On **No**: `closemessage; release; end`.
       - On **Yes**: `callnative` removes 1 of `item` (`RemoveBagItem`), sets `VAR_REPEL_STEP_COUNT` to the item's step count (`100` / `200` / `250` from `ItemId_GetHoldEffectParam`), stores `item` back to `RepelRAM`, plays `SE_REPEL`, and closes with zero extra text boxes.

### 9. Mach ↔ Acro Bike Swap on `R` While Riding
- **Trigger:** Inside `ProcessPlayerFieldInput` (`src/field_control_avatar.c`), hook the free overworld input check (after confirming `!ArePlayerFieldControlsLocked()` and `!gPlayerAvatar.preventStep`):
  - Check `JOY_NEW(R_BUTTON)` (`input->pressedR` / `gMain.newKeys & R_BUTTON`).
  - Check `(gPlayerAvatar.flags & (PLAYER_AVATAR_FLAG_MACH_BIKE | PLAYER_AVATAR_FLAG_ACRO_BIKE)) != 0` — only active while **already riding** a bike (so the player must have legitimately obtained a Bike from Rydel first).
- **Safety guards (refuse swap silently if unsafe):**
  - Player is moving (`gPlayerAvatar.runningState != NOT_MOVING` or `tileTransitionState != T_TILE_CENTER`) — require standing still on a tile center so Mach high-speed momentum or Acro bunny-hops cannot corrupt movement state.
  - Current metatile behavior is a **bike-specific tile** (`MetatileBehavior_IsIsolatedVerticalRail`, `IsIsolatedHorizontalRail`, `IsVerticalRail`, `IsHorizontalRail`, `IsBumpySlope`, `IsMuddySlope`, `IsCrackedFloor`, `IsThinIce`, `IsIce`) — prevents getting stuck on an Acro rail with a Mach Bike or vice versa.
- **Swap action (Thumb routine in `freeQoL`):**
  1. Determine `oldItem` / `newItem` (`ITEM_MACH_BIKE` ↔ `ITEM_ACRO_BIKE`) and `newFlag` (`PLAYER_AVATAR_FLAG_ACRO_BIKE` ↔ `PLAYER_AVATAR_FLAG_MACH_BIKE`).
  2. Scan `gSaveBlock1Ptr->bagPocket_KeyItems` for `oldItem` and replace its `itemId` in-place with `newItem` (preserves exact Bag slot order).
  3. If `gSaveBlock1Ptr->registeredItem == oldItem`, set `gSaveBlock1Ptr->registeredItem = newItem` (so `Select` continues mounting/dismounting seamlessly).
  4. Reset bike movement state (`gPlayerAvatar.bikeSpeed = SPEED_STANDING`, clear Acro wheelie/hop state in `gPlayerAvatar.acroBikeState` & `bikeState`) and switch the avatar via `SetPlayerAvatarTransitionFlags(newFlag)` (and refresh sprite/graphics through the game's own bike-transition path).
  5. Play `SE_BIKE_BELL` for immediate audio feedback.
  6. Return `FALSE` (`0`) so `CB2_Overworld` does not call `LockPlayerFieldControls()` (the swap completes in-place with no menu or script).

---

## Part 3 — Companion Live Cards

### 10. Move Learning Card (`MoveLearning`)

#### A. Pure-RAM Detection (`gen3/learn.go` — zero ROM hooks)
Gen 3 already keeps the exact move-learning state in RAM on all three target ROMs (`BPEE0`, `AXVE2`, `AXPE2`), so no ROM hook or EWRAM scratch struct is needed:
1. **Summary Screen move picker (`phase: "choosing"`, `cursor: 0..4`):** covers all 6 move-learning sources (battle level-up, Rare Candy, Evolution, TM/HM, Move Tutor, Move Relearner).
   - **Emerald (`BPEE0`):** `gMain.callback2 == 0x081BFAB5` (`CB2_PokemonSummaryScreen`), `s = *(u32*)0x0203CF1C`, `s[0x40BC] == 3` (`SUMMARY_MODE_SELECT_MOVE`), `slot = s[0x40BE]`, `newMove = *(u16*)(s+0x40C4)`, `cursor = s[0x40C6]`.
   - **Ruby / Sapphire (`AXVE2` / `AXPE2`):** `gMain.callback2 == 0x0809D865`, `s = 0x02018000`, `s[0x08] == 2` (`PSS_MODE_SELECT_MOVE`), `slot = s[0x09]`, `cursor = s[0x79]`, `newMove = *(u16*)(s+0x7C)`.
2. **Battle level-up prompt (`phase: "asking"`, `cursor: -1`):** detects `"Delete an older move?"` (`learnMoveState == 1`) and `"Stop learning?"` (`learnMoveState == 5`), holding the previous card during fade states (`2` / `3`) to prevent flicker into the Summary Screen.
   - **Emerald (`BPEE0`):** `gMain.inBattle & 0x02`, `*(u8*)0x02024493 ∈ {1,5}`, `slot = (*(u32*)0x0202449C)[0x10]`, `newMove = *(u16*)0x020244E2`.
   - **Ruby / Sapphire (`AXVE2` / `AXPE2`):** `gMain.inBattle & 0x02`, `slot = *(u8*)0x02016018`, `*(u8*)0x0201601A ∈ {1,5}`, `newMove = *(u16*)0x02024E82`.
3. **Party slot decode:** reads `gPlayerParty[slot]` (100 bytes), decrypts `growth` (`species`, `ppBonuses`) and `attacks` (`moves[4]`, `pp[4]`), plus `nick` and `level`.

#### B. Move Descriptions & Category in `gen3.Names` (`gen3/battle.go`)
- Add `Category string` helper `gen3.MoveCategory(moveType, power uint8) string`:
  - `power == 0` → `"status"`
  - `moveType < gen3.TypeMystery` (Normal..Steel) → `"physical"`
  - `moveType > gen3.TypeMystery` (Fire..Dark) → `"special"`
- Add `gMoveDescriptionPointers` (354 pointers, indexed by `moveId - 1`) to `gen3/rom.go` / `gen3/battle.go` so `gen3.ReadNames` populates `Move.Description` (newlines folded to spaces, decoded with Gen 3's charset) alongside `Name`, `Type`, `Power`, `Accuracy`, `PP`.

#### C. Worker → Brain → Live Socket Delivery
- **Worker (`backend/internal/worker/where.go`):** Reuse the existing 250 ms `watchWhere` loop (runs only while a viewer is attached). Read `MoveLearnRAM` (16 bytes); when `magic == "ML"` and `state > 0`, also read `gPlayerParty[slot]` (100 bytes) via `gen3.ReadPartySlot` to get species, nickname, level, types, known 4 moves, and PP/PP-bonuses. Report changes via a new callback `OnLearn(pibID, runID int64, l gen3.MoveLearn)` over the existing worker → brain WebSocket (`wire.Learn`).
- **Brain (`backend/internal/guide/learn.go` + `backend/internal/app/learn.go`):**
  - `guide.BuildMoveLearn(l gen3.MoveLearn, n gen3.Names) MoveLearnCard` builds:
    ```json
    {
      "t": "learn",
      "on": true,
      "state": "asking",
      "mon": { "dex": 258, "name": "Mudkip", "nick": "Kip", "level": 16, "types": ["Water"] },
      "move": { "name": "Water Gun", "type": "Water", "category": "special", "power": 40, "accuracy": 100, "pp": 25, "maxPp": 25, "stab": true, "description": "Squirts water to attack the foe." },
      "known": [ ...4 MoveInfo entries with current PP, maxPp, stab, description... ],
      "cursor": 2
    }
    ```
  - `app/learn.go` sends `{"t":"learn", "on":false}` when closed, caches the latest card per Pib for `/ws/live` reconnect `hello` (exact pattern of `battleLive`), and clears on console close/reset.
  - No database migrations, no `ev:*` events — purely live state.

#### D. Frontend (`frontend/src/lib/MoveLearning.svelte` + `live.svelte.ts`)
- `live.learn = $state<LearnCard | null>(null)` updated from `/ws/live` `"learn"` messages.
- **Desktop / tablet (`/play` middle column):** Takes priority over `BattleFoe` and `HereCard` while `live.learn?.on` is true (so mid-battle level-up shows Move Learning cleanly, then snaps right back to `BattleFoe` once chosen!).
- **Phones:** Renders a `chip` in the bezel/strip (`"Mudkip learning Water Gun"`) that taps open into a floating `window` card over the pad with Minimize (matching `BattleFoe`'s `chip` / `window` pattern, auto-opening or highlighting when learning starts).
- **Card layout:**
  - Header: Pokémon sprite, name/nickname, level, type chips, and state label (`"Wants to learn"` / `"Pick a move to forget"`).
  - **New move block** (accented with side color): name, type chip, Phys/Spec/Status icon, `STAB` pill (if matching Pokémon's type), Power / Accuracy / PP, and full in-game description.
  - **Known moves (4 rows / 2×2 grid):** highlights the row under `cursor` (or lets the user hover/tap any move while in `asking` state), showing its description and `▲` / `▼` delta badges on Power and Accuracy relative to the new move.

---

### 11. `BattleFoe` Dex / Nuzlocke Badges & Move Category Icons

#### A. Move Category Icons (`Physical` / `Special` / `Status`)
- Add `Category string` (`"physical" | "special" | "status"`) to `guide.FoeMove` (populated in `guide.Foes` via `gen3.MoveCategory`).
- Render a compact icon/badge next to each move's type chip in [BattleFoe.svelte](file:///Users/tomassirio/Workspace/Personal/PPPPv3/frontend/src/lib/BattleFoe.svelte) and `MoveLearning.svelte`:
  - **Physical**: orange-red burst icon (`Phys`)
  - **Special**: blue-violet rings icon (`Spec`)
  - **Status**: muted grey yin-yang/dot icon (`Stat`)
  - Accessible `title` and `aria-label` on every icon.

#### B. Wild Encounter Badges on `BattleFoe`
- Add to `guide.FoeInfo` (populated only when `card.Wild` is true; omitted on trainer battles):
  - `DexBadge string` (`json:"dexBadge,omitempty"`):
    - `"dupe"` — active, uncleared USOABDNTT (Nuzlocke) run and the Pib already caught any member of `gen3.Family(dex)` (from `snap.Owned` + `nuzlocke` caught history).
    - `"team-new"` — **nobody** on the Pib's side (`run.Side`: Magma or Aqua) has caught `dex` yet (checked via a new `dex.Service.SideCaught(ctx, side, dex)` helper querying `dex_owners` + `runs.Sides`, respecting module import rules in `arch_test.go`).
    - `"new"` — Pib's side has it, but this Pib has not caught `dex` yet (`!owned(snap.Owned, dex)`).
    - `"caught"` — this Pib already caught `dex` (non-Nuzlocke, or non-dupe).
- Wiring in [advice.go](file:///Users/tomassirio/Workspace/Personal/PPPPv3/backend/internal/app/advice.go) (`battleLive`):
  - Pass `sideCaught func(context.Context, runs.Side, uint16) bool` (wired to `dexSvc.SideCaught`) and compute `DexBadge` per wild foe right where `Tier` is already filled.
  - Zero DB migrations, zero new event streams.
- Rendering in [BattleFoe.svelte](file:///Users/tomassirio/Workspace/Personal/PPPPv3/frontend/src/lib/BattleFoe.svelte):
  - In the header beside `"Wild"`, show a crisp pill:
    - `dupe` → amber/muted **"Dupe"**
    - `team-new` → side-accented **"New for Team!"**
    - `new` → green/clean **"New"**
    - `caught` → subtle Poké Ball icon (`Caught`)
  - Also show a compact dot/tag on the mobile `chip` when `team-new` or `dupe`.

---

## Testing & Verification Plan

1. **Unit tests (`backend/internal/gen3/`):**
   - `TestFreeSpaceROMs`: verifies `freeQoL..freeQoLEnd` is all `0xFF` in all 3 cartridges and no QoL patch overlaps `freeRibbons`/`freeSprites`/`freeNuzlocke`.
   - `TestPatchQoL`: verifies every patch applies cleanly to Emerald, Ruby 1.2, and Sapphire 1.2, refuses double-patching, refuses wrong/corrupt bytes, and composes cleanly in any order with `PatchSprite`, `PatchTeamOutfit`, `PatchRibbons`, `PatchNicknames`, and `PatchCatchBlock`.
   - `TestMoveCategoryAndDescriptions`: verifies `MoveCategory` across Physical, Special, Status, and variable-power (`power == 1`) moves, and verifies `ReadNames` reads valid non-empty move descriptions on all 3 ROMs.
2. **Real-ROM mGBA integration tests (`backend/internal/emu/`):**
   - `qol_test.go` running real Emerald, Ruby 1.2, and Sapphire 1.2 ROMs through mGBA:
     - Short Nurse heals party in minimal A-presses without greeting/goodbye text.
     - Short Save saves without overwrite prompt.
     - Short PC skips boot text and lands on `MOVE POKéMON`.
     - Short Mart opens straight to shop and exits without `"Please come again!"`.
     - Short HMs prompt in 1–2 words and execute without `"used X!"`.
     - Forgettable HMs allows replacing an HM move in the summary move selector.
     - Repel Reuse prompts `"Use <ITEM>?"` on step 0, Yes decrements Bag and resets `VAR_REPEL_STEP_COUNT`, No closes cleanly.
     - Bike Swap on `R` while riding swaps Mach ↔ Acro avatar flags, Bag Key Item slot, and `registeredItem`, and refuses swap while moving or on a bike rail.
     - Move Learning hook populates `MoveLearnRAM` across `asking` → `choosing` (with cursor updates) → `closed`.
3. **Guide / App / Arch tests:**
   - `backend/internal/guide/` unit tests for `Foes` (`Category`, `DexBadge`) and `BuildMoveLearn` (STAB, diffs, descriptions).
   - `backend/internal/app/` tests for `battleLive` badge wiring and `learnLive` state/hello lifecycle.
   - `backend/internal/arch_test.go` passes with zero boundary violations.
4. **Frontend tests:**
   - `foe.test.ts` & `learn.test.ts` unit tests for category icons, badge labels, and ▲/▼ move diffs.
   - `npm run check && npm test` green.

---

## Implementation Phases

1. **Phase 1 — `BattleFoe` Badges & Move Category Icons (`#11`) + `gen3.Names` Descriptions**
   - Fastest standalone win, zero ROM patching risk, prepares `Category` + `Description` for Move Learning.
2. **Phase 2 — In-Game Text & Script QoL (`#1`–`#7`: Nurse, Save, PC, Mart, HMs, Forgettable HMs, Cable Club)**
   - Disassemble & verify exact pret addresses on `BPEE0`, `AXVE2`, `AXPE2`, implement `gen3/qol_text.go`, wire into `cartOf`, test on real ROMs with mGBA.
3. **Phase 3 — In-Game Mechanic QoL (`#8` Repel Reuse & `#9` Bike Swap)**
   - Implement Thumb hooks in `gen3/qol_mech.go` using `freeQoL` + `RepelRAM`, verify edge cases in mGBA.
4. **Phase 4 — Move Learning Companion Card (`#10`)**
   - Implement `gen3/qol_learn.go` hook (`MoveLearnRAM`), worker 250 ms reader, `guide.BuildMoveLearn`, `app/learn.go`, and `frontend/src/lib/MoveLearning.svelte`.
