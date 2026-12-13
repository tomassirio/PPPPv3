package gen3

import (
	"encoding/binary"
	"strings"
)

// SecretBaseRecordLen is sizeof(struct SecretBase) in pret/pokeemerald & pret/pokeruby (0xA0 bytes).
const SecretBaseRecordLen = 0xA0

// SecretBaseRecordOffsets in SaveBlock1 (pret pokeemerald/pokeruby include/global.h).
const (
	EmeraldSecretBasesOffset = 0x1A9C
	RSSecretBasesOffset      = 0x1A08
	invasionSecretBaseSlot   = 19   // last of secretBases[20]
	invasionScriptInRecord   = 0x12 // decorations[16] + decorationPositions[16] (32 unused bytes in battle)
)

// Script engine IWRAM addresses (verified from pret pokeemerald.sym & pokeruby.sym).
const (
	eScriptStatus  = 0x03000E38
	eScriptCtx     = 0x03000E40
	rsScriptStatus = 0x030005B0
	rsScriptCtx    = 0x030005B8

	scriptContextShutdown = 2 // CONTEXT_SHUTDOWN
	scriptContextRunning  = 0 // CONTEXT_RUNNING
	scriptModeBytecode    = 1 // SCRIPT_MODE_BYTECODE

	eSpecialDoSpecialBattle = 239 // 0x00EF in pokeemerald data/specials.inc
	rsSpecialStartBattle    = 236 // 0x00EC in pokeruby data/specials.inc
	specialPrepSecretBase   = 16  // 0x0010 in both Emerald and R/S
	specialHealPlayerParty  = 0   // 0x0000 in both Emerald and R/S
	varCurrentSecretBase    = 0x4054
	var0x8004               = 0x8004
	var0x8005               = 0x8005
	specialBattleSecretBase = 1
)

// PvP Link Battle RAM & ROM addresses (verified from pret pokeemerald.sym, pokeruby.sym, pokesapphire.sym).
const (
	linkTypeBattle      = 0x2211 // LINKTYPE_BATTLE
	battleTypeLinkPvP   = 0x000A // BATTLE_TYPE_LINK (1<<1) | BATTLE_TYPE_TRAINER (1<<3)
	trainerLinkOpponent = 0x0800 // TRAINER_LINK_OPPONENT (2048)

	// Emerald (USA)
	eLinkType             = 0x020229C6
	eLocalLinkPlayerID    = 0x020229E4 // gLocalLinkPlayer (0x020229CC) + 0x18 (u16 id)
	eSavedLinkPlayers     = 0x02022A74 // struct LinkPlayer[4], 0x1C bytes each (+0x04 trainerId, +0x08 name[8])
	eLinkPlayerLen        = 0x1C
	eBattleTypeFlags      = 0x02022FEC
	eTrainerOppA          = 0x02038BCA
	eIntrTableSerial      = 0x03002714 // gIntrTable[1..2]: SerialIntr, Timer3Intr
	eWirelessCommType     = 0x030030FC
	eSavedLinkPlayerCount = 0x03003100
	eRecvLinkPlayers      = 0x03003124
	ePreBattleCB1         = 0x03005D00
	eSerialIntr           = 0x08000878 | 1
	eTimer3Intr           = 0x0800BA28 | 1
	eCB2InitBattle        = 0x08036760 | 1
	eCB2ReturnField       = 0x080860C8 | 1
	eCB1Overworld         = 0x08085E04 | 1

	// Ruby & Sapphire (USA v1.0)
	rsBattleTypeFlags = 0x020239F8
	rsTrainerOpp      = 0x0202FF5E
	rsLinkType        = 0x03002B74
	rsRecvLinkPlayers = 0x03002FA4
	rsPreBattleCB1    = 0x030042D0
	rsCB2InitBattle   = 0x0800E7C4 | 1
	rCB2ReturnField   = 0x080545E4 | 1
	rCB1Overworld     = 0x08054350 | 1
	sCB2ReturnField   = 0x080545E8 | 1
	sCB1Overworld     = 0x08054354 | 1

	mainCallback2Off     = 0x004
	mainSavedCallbackOff = 0x008
	mainStateOff         = 0x438
)

// LinkPlayerIdentity is a player's 4-byte full TrainerID and 8-byte Gen 3 encoded name from
// SaveBlock2. Emerald's Task_WaitForLinkPlayerConnection verifies sSavedLinkPlayers against the
// LinkPlayerBlocks exchanged over the cable, so PvP battles started outside the Cable Club lobby
// must populate it for every connected slot.
type LinkPlayerIdentity struct {
	TrainerID uint32  `json:"trainerId"`
	Name      [8]byte `json:"name"`
}

// ReadLinkPlayerIdentity reads playerName[8] and the 4-byte playerTrainerId from SaveBlock2.
func ReadLinkPlayerIdentity(g Game, read func(addr, n uint32) []byte) (LinkPlayerIdentity, bool) {
	var sb2 uint32
	switch g {
	case Emerald:
		p := read(eSave2, 4)
		if len(p) != 4 {
			return LinkPlayerIdentity{}, false
		}
		sb2 = binary.LittleEndian.Uint32(p)
		if sb2 < ewram || sb2+0x0E > ewramEnd {
			return LinkPlayerIdentity{}, false
		}
	case Ruby, Sapphire:
		sb2 = rsSave2
	default:
		return LinkPlayerIdentity{}, false
	}
	b := read(sb2, 0x0E)
	if len(b) != 0x0E {
		return LinkPlayerIdentity{}, false
	}
	var out LinkPlayerIdentity
	copy(out.Name[:], b[0:8])
	out.TrainerID = binary.LittleEndian.Uint32(b[0x0A:0x0E])
	return out, true
}

// PvPBattleWrites returns the atomic RAM writes that transition an idle overworld console directly
// into CB2_InitBattle with BATTLE_TYPE_LINK | BATTLE_TYPE_TRAINER over an active SIO_MULTI cable,
// returning cleanly to CB2_ReturnToField when the PvP battle ends. localSlot is this console's
// link slot (0 for invader/master, 1 for target/slave).
func PvPBattleWrites(g Game, read func(addr, n uint32) []byte, localSlot uint16, players ...LinkPlayerIdentity) ([]Write, bool) {
	le := binary.LittleEndian
	var (
		statusAddr, lockAddr                   uint32
		linkTypeAddr, battleFlagsAddr, oppAddr uint32
		mainAddr, recvAddr, preCB1Addr         uint32
		cb2Init, cb2Return, cb1Overworld       uint32
		battleFlagsLen                         int
	)
	switch g {
	case Emerald:
		statusAddr, lockAddr = eScriptStatus, eLock
		linkTypeAddr, battleFlagsAddr, oppAddr = eLinkType, eBattleTypeFlags, eTrainerOppA
		mainAddr, recvAddr, preCB1Addr = eMain, eRecvLinkPlayers, ePreBattleCB1
		cb2Init, cb2Return, cb1Overworld = eCB2InitBattle, eCB2ReturnField, eCB1Overworld
		battleFlagsLen = 4
	case Ruby:
		statusAddr, lockAddr = rsScriptStatus, rsLock
		linkTypeAddr, battleFlagsAddr, oppAddr = rsLinkType, rsBattleTypeFlags, rsTrainerOpp
		mainAddr, recvAddr, preCB1Addr = rsMain, rsRecvLinkPlayers, rsPreBattleCB1
		cb2Init, cb2Return, cb1Overworld = rsCB2InitBattle, rCB2ReturnField, rCB1Overworld
		battleFlagsLen = 2
	case Sapphire:
		statusAddr, lockAddr = rsScriptStatus, rsLock
		linkTypeAddr, battleFlagsAddr, oppAddr = rsLinkType, rsBattleTypeFlags, rsTrainerOpp
		mainAddr, recvAddr, preCB1Addr = rsMain, rsRecvLinkPlayers, rsPreBattleCB1
		cb2Init, cb2Return, cb1Overworld = rsCB2InitBattle, sCB2ReturnField, sCB1Overworld
		battleFlagsLen = 2
	default:
		return nil, false
	}

	// Only launch when no script/dialogue is running and field controls are unlocked.
	st := read(statusAddr, 1)
	lk := read(lockAddr, 1)
	if len(st) != 1 || st[0] != scriptContextShutdown || len(lk) != 1 || lk[0] != 0 {
		return nil, false
	}

	linkTypeBytes := make([]byte, 2)
	le.PutUint16(linkTypeBytes, linkTypeBattle)

	flagsBytes := make([]byte, battleFlagsLen)
	if battleFlagsLen == 4 {
		le.PutUint32(flagsBytes, battleTypeLinkPvP)
	} else {
		le.PutUint16(flagsBytes, battleTypeLinkPvP)
	}

	oppBytes := make([]byte, 2)
	le.PutUint16(oppBytes, trainerLinkOpponent)

	preCB1Bytes := make([]byte, 4)
	le.PutUint32(preCB1Bytes, cb1Overworld)

	// Write gMain.callback2 (+0x04) and gMain.savedCallback (+0x08) together in 8 bytes.
	cbsBytes := make([]byte, 8)
	le.PutUint32(cbsBytes[0:4], cb2Init)
	le.PutUint32(cbsBytes[4:8], cb2Return)

	ws := []Write{
		{Addr: recvAddr, Data: []byte{0}},
		{Addr: linkTypeAddr, Data: linkTypeBytes},
		{Addr: battleFlagsAddr, Data: flagsBytes},
		{Addr: oppAddr, Data: oppBytes},
		{Addr: preCB1Addr, Data: preCB1Bytes},
	}
	if g == Emerald {
		intrBytes := make([]byte, 8)
		le.PutUint32(intrBytes[0:4], eSerialIntr)
		le.PutUint32(intrBytes[4:8], eTimer3Intr)
		slotBytes := make([]byte, 2)
		le.PutUint16(slotBytes, localSlot)
		ws = append(ws,
			Write{Addr: eWirelessCommType, Data: []byte{0}},
			Write{Addr: eIntrTableSerial, Data: intrBytes},
			Write{Addr: eLocalLinkPlayerID, Data: slotBytes},
		)
	}
	if g == Emerald && len(players) > 0 {
		n := len(players)
		if n > 4 {
			n = 4
		}
		ws = append(ws, Write{Addr: eSavedLinkPlayerCount, Data: []byte{byte(n)}})
		for i := 0; i < n; i++ {
			base := uint32(eSavedLinkPlayers) + uint32(i)*eLinkPlayerLen
			buf := make([]byte, 12) // trainerId (4) + name (8) at +0x04..+0x0F
			le.PutUint32(buf[0:4], players[i].TrainerID)
			copy(buf[4:12], players[i].Name[:])
			ws = append(ws, Write{Addr: base + 0x04, Data: buf})
		}
	}
	ws = append(ws,
		Write{Addr: mainAddr + mainStateOff, Data: []byte{0}},
		Write{Addr: mainAddr + mainCallback2Off, Data: cbsBytes},
	)
	return ws, true
}

// ReadLiveParty reads the player's current 1..6 party Pokémon directly from RAM.
func ReadLiveParty(g Game, read func(addr, n uint32) []byte) ([]Mon, bool) {
	at, skip := uint32(rsParty), uint32(rsPartySkip)
	if g == Emerald {
		at, skip = eParty, ePartySkip
	}
	b := read(at, skip+6*100)
	if len(b) < int(skip+6*100) {
		return nil, false
	}
	n := int(b[0])
	if n == 0 || n > 6 {
		return nil, false
	}
	party := make([]Mon, 0, n)
	for i := 0; i < n; i++ {
		if m, ok := mon(b[int(skip)+i*100 : int(skip)+(i+1)*100]); ok {
			party = append(party, m)
		}
	}
	if len(party) == 0 {
		return nil, false
	}
	return party, true
}

// InvasionBattleWrites returns the atomic RAM writes that immediately trigger a Secret Base
// trainer battle against foeParty in the overworld (works on Emerald, Ruby, and Sapphire without
// any ROM patch). Returns ok=false if the game is not idle in the overworld or foeParty has no
// non-egg Pokémon.
func InvasionBattleWrites(g Game, read func(addr, n uint32) []byte, foeName string, foeGender uint8, foeTrainerID uint16, foeParty []Mon) ([]Write, bool) {
	hasMon := false
	for _, m := range foeParty {
		if !m.Egg && m.Species != 0 {
			hasMon = true
			break
		}
	}
	if !hasMon {
		return nil, false
	}
	battleSpecial := uint16(rsSpecialStartBattle)
	if g == Emerald {
		battleSpecial = eSpecialDoSpecialBattle
	}
	recAddr, start, ok := scriptStart(g, read)
	if !ok {
		return nil, false
	}

	rec := BuildSecretBaseRecord(foeName, foeGender, foeTrainerID, foeParty, 0)
	rec[0x0D] = 2 // LANGUAGE_ENGLISH

	// Embed the 28-byte invasion bytecode script in rec[0x12..0x2D] (decorations/decorationPositions,
	// 32 bytes that CreateSecretBaseEnemyParty never reads).
	copy(rec[invasionScriptInRecord:], buildInvasionScript(invasionSecretBaseSlot, battleSpecial))
	return append([]Write{{Addr: recAddr, Data: rec[:]}}, start...), true
}

// HealWrites runs `special HealPlayerParty; release; end` on the overworld, as the AI invasion's
// script ends: a live PvP battle returns through CB2_ReturnToField, which gives no party back, so
// the worker heals after it to leave every party as an invasion does. ok false when the game is
// not idle on the overworld.
func HealWrites(g Game, read func(addr, n uint32) []byte) ([]Write, bool) {
	recAddr, start, ok := scriptStart(g, read)
	if !ok {
		return nil, false
	}
	script := []byte{0x25, specialHealPlayerParty, 0, 0x6C, 0x02}
	return append([]Write{{Addr: recAddr + invasionScriptInRecord, Data: script}}, start...), true
}

// scriptStart is where an injected script goes, SaveBlock1's last secret base record (its script at
// +0x12, 32 bytes a battle never reads), and the writes that run it on the next frame:
// sGlobalScriptContext pointed at it, field controls locked (the script releases them), the
// context running. ok false while a script, a dialogue or a lock holds the player.
func scriptStart(g Game, read func(addr, n uint32) []byte) (rec uint32, ws []Write, ok bool) {
	le := binary.LittleEndian
	save1, sbOff := uint32(rsSave1), uint32(RSSecretBasesOffset)
	statusAddr, ctxAddr, lockAddr := uint32(rsScriptStatus), uint32(rsScriptCtx), uint32(rsLock)
	if g == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return 0, nil, false
		}
		save1 = le.Uint32(p)
		if !inEWRAM(save1, save1Len) {
			return 0, nil, false
		}
		sbOff = EmeraldSecretBasesOffset
		statusAddr, ctxAddr, lockAddr = eScriptStatus, eScriptCtx, eLock
	}
	st := read(statusAddr, 1)
	lk := read(lockAddr, 1)
	if len(st) != 1 || st[0] != scriptContextShutdown || len(lk) != 1 || lk[0] != 0 {
		return 0, nil, false
	}
	rec = save1 + sbOff + invasionSecretBaseSlot*SecretBaseRecordLen

	// First 12 bytes of struct ScriptContext (leaving cmdTable/cmdTableEnd untouched):
	// +0x00 stackDepth=0, +0x01 mode=SCRIPT_MODE_BYTECODE(1), +0x02 comparisonResult=0, +0x03 pad=0
	// +0x04 nativePtr=0, +0x08 scriptPtr
	var ctxHdr [12]byte
	ctxHdr[1] = scriptModeBytecode
	le.PutUint32(ctxHdr[8:12], rec+invasionScriptInRecord)
	return rec, []Write{
		{Addr: ctxAddr, Data: ctxHdr[:]},
		{Addr: lockAddr, Data: []byte{1}},
		{Addr: statusAddr, Data: []byte{scriptContextRunning}},
	}, true
}

func buildInvasionScript(slot uint16, battleSpecial uint16) []byte {
	le := binary.LittleEndian
	buf := make([]byte, 0, 28)
	// lock
	buf = append(buf, 0x6A)
	// setvar VAR_CURRENT_SECRET_BASE, slot
	buf = append(buf, 0x16, 0, 0, 0, 0)
	le.PutUint16(buf[len(buf)-4:], varCurrentSecretBase)
	le.PutUint16(buf[len(buf)-2:], slot)
	// special PrepSecretBaseBattleFlags
	buf = append(buf, 0x25, 0, 0)
	le.PutUint16(buf[len(buf)-2:], specialPrepSecretBase)
	// setvar VAR_0x8004, SPECIAL_BATTLE_SECRET_BASE (1)
	buf = append(buf, 0x16, 0, 0, 0, 0)
	le.PutUint16(buf[len(buf)-4:], var0x8004)
	le.PutUint16(buf[len(buf)-2:], specialBattleSecretBase)
	// setvar VAR_0x8005, 0
	buf = append(buf, 0x16, 0, 0, 0, 0)
	le.PutUint16(buf[len(buf)-4:], var0x8005)
	le.PutUint16(buf[len(buf)-2:], 0)
	// special DoSpecialTrainerBattle / StartSpecialBattle
	buf = append(buf, 0x25, 0, 0)
	le.PutUint16(buf[len(buf)-2:], battleSpecial)
	// waitstate
	buf = append(buf, 0x27)
	// special HealPlayerParty
	buf = append(buf, 0x25, 0, 0)
	le.PutUint16(buf[len(buf)-2:], specialHealPlayerParty)
	// release; end
	buf = append(buf, 0x6C, 0x02)
	return buf
}

// BuildSecretBaseRecord encodes an invader's trainer info and party into a 160-byte
// struct SecretBase (same binary layout across Ruby, Sapphire, and Emerald) so the game's own
// CreateSecretBaseEnemyParty can spawn them as an AI trainer battle in the victim's overworld.
// Levels are clamped to [1, maxLevel] (if maxLevel > 0) for fair play. Eggs are skipped.
func BuildSecretBaseRecord(name string, gender uint8, trainerID uint16, party []Mon, maxLevel uint8) [SecretBaseRecordLen]byte {
	var rec [SecretBaseRecordLen]byte
	le := binary.LittleEndian

	// Header:
	// +0x00 secretBaseId (1) = 1 (non-zero active slot)
	// +0x01 flags: bit 4 = gender (0=Brendan, 1=May)
	// +0x02 trainerName[7] (Gen 3 charset, 0xFF terminated)
	// +0x09 trainerId[4] (u32 LE)
	rec[0x00] = 1
	rec[0x01] = (gender & 1) << 4
	encName := encodeGen3Text(name, 7)
	copy(rec[0x02:0x09], encName)
	le.PutUint32(rec[0x09:0x0D], uint32(trainerID))

	// SecretBaseParty starts at +0x38 (pret include/global.h):
	// +0x38 u32 personality[6] (24 bytes)
	// +0x50 u16 moves[24]      (48 bytes)
	// +0x80 u16 species[6]     (12 bytes)
	// +0x8C u16 heldItems[6]   (12 bytes)
	// +0x98 u8  levels[6]      (6 bytes)
	// +0x9E u8  EVs[6] ... wait: SecretBaseParty is 104 bytes starting at 0x38 -> ends at 0xA0!
	// Exact offsets inside struct SecretBaseParty (size 0x68 = 104 bytes):
	//   +0x00 personality[6]  (24) -> rec+0x38
	//   +0x18 moves[6*4]      (48) -> rec+0x50
	//   +0x48 species[6]      (12) -> rec+0x80
	//   +0x54 heldItems[6]    (12) -> rec+0x8C
	//   +0x60 levels[6]       (6)  -> rec+0x98
	//   +0x66 EVs[6] ... note: in pret struct SecretBase, party is at +0x34 (108 bytes total: 24+48+12+12+6+6=108 = 0x6C -> 0x34+0x6C = 0xA0!).
	// Let's use the exact pret layout: party at +0x34:
	//   +0x34 personality[6] (24)
	//   +0x4C moves[24]      (48)
	//   +0x7C species[6]     (12)
	//   +0x88 heldItems[6]   (12)
	//   +0x94 levels[6]      (6)
	//   +0x9A EVs[6]         (6)  -> ends at 0xA0!
	slot := 0
	for _, m := range party {
		if slot >= 6 {
			break
		}
		if m.Egg || m.Species == 0 {
			continue
		}
		lvl := m.Level
		if lvl == 0 {
			lvl = 5
		}
		if maxLevel > 0 && lvl > maxLevel {
			lvl = maxLevel
		}
		le.PutUint32(rec[0x34+slot*4:], m.Personality)
		for j := 0; j < 4; j++ {
			le.PutUint16(rec[0x4C+(slot*4+j)*2:], m.Moves[j])
		}
		le.PutUint16(rec[0x7C+slot*2:], m.Species)
		le.PutUint16(rec[0x88+slot*2:], m.HeldItem)
		rec[0x94+slot] = lvl
		rec[0x9A+slot] = 60 // modest balanced EVs
		slot++
	}
	return rec
}

// encodeGen3Text encodes ASCII text into Gen 3's proprietary character encoding, padded with 0xFF.
func encodeGen3Text(s string, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = 0xFF
	}
	for i := 0; i < len(s) && i < n; i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z':
			out[i] = 0xBB + (c - 'A')
		case c >= 'a' && c <= 'z':
			out[i] = 0xD5 + (c - 'a')
		case c >= '0' && c <= '9':
			out[i] = 0xA1 + (c - '0')
		case c == ' ':
			out[i] = 0x00
		default:
			out[i] = 0xAE // '-'
		}
	}
	return out
}

// IsInvasionSafeMap returns true if mapKey is a safe sanctuary where invasions are forbidden
// (Pokémon Centers, Gyms, Elite Four / League, Safari Zone, Battle Frontier, Cable Club).
func IsInvasionSafeMap(mapKey string) bool {
	if mapKey == "" {
		return true
	}
	k := strings.ToLower(mapKey)
	for _, safe := range []string{
		"pokemon_center", "pokecenter", "gym", "league", "ever_grande",
		"safari", "cable_club", "colosseum", "trade_center", "frontier",
		"contest", "mart", "house", "lab", "school",
	} {
		if strings.Contains(k, safe) {
			return true
		}
	}
	return false
}
