package gen3

import (
	"encoding/binary"
	"testing"
)

func TestBuildSecretBaseRecord(t *testing.T) {
	party := []Mon{
		{Personality: 0x12345678, Species: 258, Level: 50, HeldItem: 13, Moves: [4]uint16{33, 45, 55, 189}},
		{Personality: 0xAABBCCDD, Species: 255, Level: 12, Egg: true}, // eggs must be skipped
		{Personality: 0xCAFEBABE, Species: 280, Level: 18, HeldItem: 0, Moves: [4]uint16{45, 93, 0, 0}},
	}
	rec := BuildSecretBaseRecord("CAMI", 1, 0x1337, party, 25)
	le := binary.LittleEndian

	if rec[0] != 1 {
		t.Fatalf("secretBaseId = %d, want 1", rec[0])
	}
	if rec[1] != 1<<4 {
		t.Fatalf("gender flag = %#x, want 0x10", rec[1])
	}
	if got := le.Uint32(rec[0x09:0x0D]); got != 0x1337 {
		t.Fatalf("trainerID = %#x, want 0x1337", got)
	}
	// Slot 0: Mudkip (clamped from 50 -> 25)
	if got := le.Uint16(rec[0x7C:]); got != 258 {
		t.Fatalf("slot 0 species = %d, want 258", got)
	}
	if rec[0x94] != 25 {
		t.Fatalf("slot 0 level = %d, want 25 (clamped)", rec[0x94])
	}
	if got := le.Uint16(rec[0x88:]); got != 13 {
		t.Fatalf("slot 0 heldItem = %d, want 13", got)
	}
	if got := le.Uint16(rec[0x4C:]); got != 33 {
		t.Fatalf("slot 0 move 0 = %d, want 33", got)
	}
	// Slot 1: Ralts (egg was skipped, level 18 unchanged)
	if got := le.Uint16(rec[0x7C+2:]); got != 280 {
		t.Fatalf("slot 1 species = %d, want 280", got)
	}
	if rec[0x94+1] != 18 {
		t.Fatalf("slot 1 level = %d, want 18", rec[0x94+1])
	}
}

func TestIsInvasionSafeMap(t *testing.T) {
	if !IsInvasionSafeMap("") {
		t.Error("empty map key should be safe")
	}
	if !IsInvasionSafeMap("rustboro_gym") {
		t.Error("gym should be safe")
	}
	if !IsInvasionSafeMap("petalburg_pokemon_center_1f") {
		t.Error("pokemon center should be safe")
	}
	if IsInvasionSafeMap("route_110") {
		t.Error("route_110 should be invadable")
	}
}

func TestInvasionBattleWrites(t *testing.T) {
	save1 := uint32(0x02025A00)
	read := func(addr, n uint32) []byte {
		b := make([]byte, n)
		switch addr {
		case eSave1:
			binary.LittleEndian.PutUint32(b, save1)
		case eScriptStatus:
			b[0] = scriptContextShutdown
		case eLock:
			b[0] = 0
		}
		return b
	}
	party := []Mon{{Personality: 1, Species: 258, Level: 12, Moves: [4]uint16{33, 55}}}
	ws, ok := InvasionBattleWrites(Emerald, read, "TOMAS", 0, 42, party)
	if !ok || len(ws) != 4 {
		t.Fatalf("InvasionBattleWrites ok=%v len=%d", ok, len(ws))
	}
	wantRec := save1 + EmeraldSecretBasesOffset + invasionSecretBaseSlot*SecretBaseRecordLen
	if ws[0].Addr != wantRec || len(ws[0].Data) != SecretBaseRecordLen {
		t.Fatalf("rec write = %x (%d bytes), want %x (%d)", ws[0].Addr, len(ws[0].Data), wantRec, SecretBaseRecordLen)
	}
	if gotPtr := binary.LittleEndian.Uint32(ws[1].Data[8:12]); gotPtr != wantRec+invasionScriptInRecord {
		t.Fatalf("scriptPtr = %x, want %x", gotPtr, wantRec+invasionScriptInRecord)
	}
	if ws[2].Addr != eLock || ws[2].Data[0] != 1 || ws[3].Addr != eScriptStatus || ws[3].Data[0] != scriptContextRunning {
		t.Fatalf("lock/status writes = %+v %+v", ws[2], ws[3])
	}
}

func TestPvPBattleWrites(t *testing.T) {
	read := func(addr, n uint32) []byte {
		b := make([]byte, n)
		if addr == eScriptStatus || addr == rsScriptStatus {
			b[0] = scriptContextShutdown
		}
		return b
	}
	for _, g := range []Game{Emerald, Ruby, Sapphire} {
		ws, ok := PvPBattleWrites(g, read, 0)
		wantLen := 7
		if g == Emerald {
			wantLen = 10
		}
		if !ok || len(ws) != wantLen {
			t.Fatalf("PvPBattleWrites(%v) ok=%v len=%d, want %d", g, ok, len(ws), wantLen)
		}
		last := ws[len(ws)-1]
		if len(last.Data) != 8 {
			t.Fatalf("callback write len = %d, want 8", len(last.Data))
		}
		cb2 := binary.LittleEndian.Uint32(last.Data[0:4])
		if cb2&1 != 1 {
			t.Fatalf("CB2_InitBattle missing Thumb bit: %x", cb2)
		}
	}

	// Emerald with saved link player identities clears gWirelessCommType, restores SerialIntr/Timer3Intr,
	// and populates gLocalLinkPlayer.id, gSavedLinkPlayerCount, and sSavedLinkPlayers.
	p0 := LinkPlayerIdentity{TrainerID: 0x9E0E4456, Name: [8]byte{0xBB, 0xBB, 0xFF}}
	p1 := LinkPlayerIdentity{TrainerID: 0x770AD585, Name: [8]byte{0xBC, 0xBC, 0xFF}}
	ws, ok := PvPBattleWrites(Emerald, read, 1, p0, p1)
	if !ok || len(ws) != 13 {
		t.Fatalf("PvPBattleWrites(Emerald, 2 players) ok=%v len=%d, want 13", ok, len(ws))
	}
	if ws[5].Addr != eWirelessCommType || ws[5].Data[0] != 0 {
		t.Fatalf("wireless comm type write = %+v, want addr=%x val=0", ws[5], eWirelessCommType)
	}
	if ws[6].Addr != eIntrTableSerial || binary.LittleEndian.Uint32(ws[6].Data[0:4]) != eSerialIntr || binary.LittleEndian.Uint32(ws[6].Data[4:8]) != eTimer3Intr {
		t.Fatalf("serial/timer3 intr write = %+v", ws[6])
	}
	if ws[7].Addr != eLocalLinkPlayerID || binary.LittleEndian.Uint16(ws[7].Data) != 1 {
		t.Fatalf("local link player id write = %+v, want addr=%x val=1", ws[7], eLocalLinkPlayerID)
	}
	if ws[8].Addr != eSavedLinkPlayerCount || ws[8].Data[0] != 2 {
		t.Fatalf("saved player count write = %+v, want addr=%x val=2", ws[8], eSavedLinkPlayerCount)
	}
	if ws[9].Addr != eSavedLinkPlayers+0x04 || binary.LittleEndian.Uint32(ws[9].Data[0:4]) != p0.TrainerID {
		t.Fatalf("slot 0 saved player write = %+v", ws[9])
	}
	if ws[10].Addr != eSavedLinkPlayers+eLinkPlayerLen+0x04 || binary.LittleEndian.Uint32(ws[10].Data[0:4]) != p1.TrainerID {
		t.Fatalf("slot 1 saved player write = %+v", ws[10])
	}
}

func TestReadLinkPlayerIdentity(t *testing.T) {
	sb2 := uint32(0x02024EA4)
	read := func(addr, n uint32) []byte {
		b := make([]byte, n)
		switch addr {
		case eSave2:
			binary.LittleEndian.PutUint32(b, sb2)
		case sb2:
			copy(b[0:8], []byte{0xBB, 0xBC, 0xFF})
			binary.LittleEndian.PutUint32(b[0x0A:0x0E], 0x12345678)
		}
		return b
	}
	for _, g := range []Game{Emerald, Ruby, Sapphire} {
		id, ok := ReadLinkPlayerIdentity(g, read)
		if !ok || id.TrainerID != 0x12345678 || id.Name[0] != 0xBB || id.Name[2] != 0xFF {
			t.Fatalf("ReadLinkPlayerIdentity(%v) = %+v, %v", g, id, ok)
		}
	}
}
