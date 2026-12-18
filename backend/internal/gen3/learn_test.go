package gen3

import (
	"encoding/binary"
	"testing"
)

// makeTestPartyMon builds a valid encrypted 100-byte Gen 3 party entry for tests.
func makeTestPartyMon(species uint16, nick string, level uint8, moves [4]uint16, pp [4]uint8, ppBonuses uint8) []byte {
	le := binary.LittleEndian
	b := make([]byte, 100)
	const pid, otid uint32 = 24*7 + 1, 0x11223344 // pid%24 == 1 ("GAME")
	le.PutUint32(b[0:], pid)
	le.PutUint32(b[4:], otid)
	enc := encodeQoLText(nick)
	copy(b[8:8+nameLen], enc)
	for i := len(enc); i < nameLen; i++ {
		b[8+i] = 0xFF
	}

	var data [48]byte
	o := orders[pid%24]
	growth := data[12*o[0]:]
	attacks := data[12*o[1]:]
	le.PutUint16(growth[0:], species)
	growth[8] = ppBonuses
	for i := range 4 {
		le.PutUint16(attacks[2*i:], moves[i])
		attacks[8+i] = pp[i]
	}
	var sum uint16
	for i := 0; i < 48; i += 2 {
		sum += le.Uint16(data[i:])
	}
	le.PutUint16(b[0x1C:], sum)
	key := pid ^ otid
	for i := 0; i < 48; i += 4 {
		le.PutUint32(b[0x20+i:], le.Uint32(data[i:])^key)
	}
	b[0x54] = level
	return b
}

func TestReadMoveLearnEmerald(t *testing.T) {
	le := binary.LittleEndian
	mon := makeTestPartyMon(283, "KIP", 16, [4]uint16{33, 45, 55, 189}, [4]uint8{35, 40, 22, 10}, 0b010000) // Tackle, Growl, Water Gun, Mud-Slap; 1 PP Up on slot 2
	const summaryPtr uint32 = 0x02038000
	const battlePtr uint32 = 0x02030000

	// Choosing in Summary Screen (slot 1, cursor on move 2, learning Water Pulse 352)
	hdr := make([]byte, 12)
	hdr[0] = eSummarySelect
	hdr[2] = 1
	le.PutUint16(hdr[8:], 352)
	hdr[10] = 2
	m := memory{
		eMain + 4:                    le.AppendUint32(nil, eCB2Summary),
		eSummaryPtr:                  le.AppendUint32(nil, summaryPtr),
		summaryPtr + eSummaryModeOff: hdr,
		eParty + ePartySkip + 100:    mon,
	}
	got, ok := ReadMoveLearn(Emerald, m.read)
	if !ok || !got.On || got.Phase != "choosing" || got.NewMove != 352 || got.Cursor != 2 || got.Mon.Species != 283 || got.Mon.Dex != 258 || got.Mon.Nick != "KIP" || got.Mon.Level != 16 || got.Mon.PP[2] != 22 || got.Mon.PPBonuses != 0b010000 {
		t.Fatalf("Emerald choosing = %+v, ok=%v", got, ok)
	}

	// Normal Summary Screen (mode 0) -> off
	hdr[0] = 0
	if got, ok := ReadMoveLearn(Emerald, m.read); !ok || got.On {
		t.Fatalf("Emerald normal summary = %+v, ok=%v", got, ok)
	}

	// Battle asking ("Delete an older move?", state 1)
	m = memory{
		eMain + 4:           le.AppendUint32(nil, 0x08038501),
		eBattleRAM.inBattle: {0x02},
		eLearnState:         {1},
		eBattleStructP:      le.AppendUint32(nil, battlePtr),
		battlePtr + 0x10:    {0},
		eMoveToLearn:        le.AppendUint16(nil, 56), // Hydro Pump
		eParty + ePartySkip: mon,
	}
	got, ok = ReadMoveLearn(Emerald, m.read)
	if !ok || !got.On || got.Phase != "asking" || got.NewMove != 56 || got.Cursor != -1 || got.Mon.Species != 283 {
		t.Fatalf("Emerald asking = %+v, ok=%v", got, ok)
	}

	// Mid-fade transition (state 2) -> ok=false (keep previous)
	m[eLearnState] = []byte{2}
	if _, ok := ReadMoveLearn(Emerald, m.read); ok {
		t.Fatalf("Emerald fade state should return ok=false")
	}

	// Out of battle -> off
	m[eBattleRAM.inBattle] = []byte{0}
	if got, ok := ReadMoveLearn(Emerald, m.read); !ok || got.On {
		t.Fatalf("Emerald overworld = %+v, ok=%v", got, ok)
	}
}

func TestReadMoveLearnRS(t *testing.T) {
	le := binary.LittleEndian
	mon := makeTestPartyMon(280, "TORCH", 16, [4]uint16{10, 45, 52, 64}, [4]uint8{35, 40, 25, 35}, 0)

	// Choosing in Summary Screen (slot 2, cursor 4 = incoming move, learning Double Kick 24)
	sum := make([]byte, 0x80)
	sum[0x08] = rsSummarySelect
	sum[0x09] = 2
	sum[0x79] = 4
	le.PutUint16(sum[0x7C:], 24)
	m := memory{
		rsMain + 4:                  le.AppendUint32(nil, rsCB2Summary),
		rsSummaryData:               sum,
		rsParty + rsPartySkip + 200: mon,
	}
	got, ok := ReadMoveLearn(Ruby, m.read)
	if !ok || !got.On || got.Phase != "choosing" || got.NewMove != 24 || got.Cursor != 4 || got.Mon.Species != 280 || got.Mon.Dex != 255 || got.Mon.Nick != "TORCH" {
		t.Fatalf("Ruby choosing = %+v, ok=%v", got, ok)
	}

	// Battle asking (state 5 = "Stop learning?")
	m = memory{
		rsMain + 4:            le.AppendUint32(nil, 0x08011111),
		rsBattleRAM.inBattle:  {0x02},
		rsBattleStruct18:      {0, 0, 5},
		rsMoveToLearn:         le.AppendUint16(nil, 24),
		rsParty + rsPartySkip: mon,
	}
	got, ok = ReadMoveLearn(Sapphire, m.read)
	if !ok || !got.On || got.Phase != "asking" || got.NewMove != 24 || got.Cursor != -1 {
		t.Fatalf("Sapphire asking = %+v, ok=%v", got, ok)
	}
}
