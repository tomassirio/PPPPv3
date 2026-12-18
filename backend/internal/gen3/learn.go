package gen3

import "encoding/binary"

// MoveLearn is the live move-learning state read directly from GBA RAM (no ROM hooks required).
// Phase is "asking" ("Delete an older move?" / "Stop learning?" in battle) or "choosing" (Summary
// Screen move picker across battle level-up, Rare Candy, Evolution, TM/HM, Move Tutor and Move
// Relearner). Cursor is 0..3 for an existing move, 4 for the incoming move, or -1 in "asking".
type MoveLearn struct {
	On      bool
	Phase   string
	NewMove uint16
	Cursor  int8
	Mon     LearnMon
}

// LearnMon is the party Pokémon currently learning a move.
type LearnMon struct {
	Species   uint16
	Dex       uint16
	Nick      string
	Level     uint8
	Moves     [4]uint16
	PP        [4]uint8
	PPBonuses uint8
}

// RAM addresses for Move Learning detection (verified on BPEE0, AXVE2 and AXPE2).
const (
	// Emerald (BPEE0):
	eCB2Summary     = 0x081BFAB5 // CB2_PokemonSummaryScreen | 1
	eSummaryPtr     = 0x0203CF1C // struct PokemonSummaryScreenData *sMonSummaryScreen
	eSummaryModeOff = 0x40BC     // u8 mode (3 = SUMMARY_MODE_SELECT_MOVE)
	eSummaryMinLen  = 0x40D0
	eSummarySelect  = 3
	eLearnState     = 0x02024493 // gBattleScripting (0x02024474) + 0x1F (learnMoveState)
	eBattleStructP  = 0x0202449C // struct BattleStruct *gBattleStruct (+0x10 = expGetterMonId)
	eMoveToLearn    = 0x020244E2 // u16 gMoveToLearn

	// Ruby / Sapphire (AXVE2 / AXPE2):
	rsCB2Summary     = 0x0809D865 // CB2_PokemonSummaryScreen | 1
	rsSummaryData    = 0x02018000 // struct PokemonSummaryScreenData sSummaryScreenData
	rsSummarySelect  = 2          // PSS_MODE_SELECT_MOVE
	rsBattleStruct18 = 0x02016018 // +0 expGetterMonId, +2 learnMoveState (0x0201601A)
	rsMoveToLearn    = 0x02024E82 // u16 gMoveToLearn
)

// ReadMoveLearn reads whether a move-learning prompt is active through read(addr, n).
// ok false means "keep the last state" (short read or mid-fade transition between asking and choosing).
func ReadMoveLearn(g Game, read func(addr, n uint32) []byte) (MoveLearn, bool) {
	if g == Emerald {
		return readMoveLearnEmerald(read)
	}
	return readMoveLearnRS(read)
}

func readMoveLearnEmerald(read func(addr, n uint32) []byte) (MoveLearn, bool) {
	le := binary.LittleEndian
	cb := read(eMain+4, 4)
	if len(cb) != 4 {
		return MoveLearn{}, false
	}
	if le.Uint32(cb) == eCB2Summary {
		p := read(eSummaryPtr, 4)
		if len(p) != 4 {
			return MoveLearn{}, false
		}
		ptr := le.Uint32(p)
		if !inEWRAM(ptr, eSummaryMinLen) {
			return MoveLearn{}, false
		}
		hdr := read(ptr+eSummaryModeOff, 12)
		if len(hdr) != 12 {
			return MoveLearn{}, false
		}
		mode := hdr[0]
		if mode != eSummarySelect {
			return MoveLearn{}, true
		}
		slot := hdr[2]
		newMove := le.Uint16(hdr[8:10])
		cursor := hdr[10]
		if slot >= 6 || newMove == 0 || int(newMove) >= moveCount || cursor > 4 {
			return MoveLearn{}, false
		}
		mon, ok := readPartyLearnMon(eParty+ePartySkip, slot, read)
		if !ok {
			return MoveLearn{}, false
		}
		return MoveLearn{On: true, Phase: "choosing", NewMove: newMove, Cursor: int8(cursor), Mon: mon}, true
	}

	inb := read(eBattleRAM.inBattle, 1)
	if len(inb) != 1 {
		return MoveLearn{}, false
	}
	if inb[0]&0x02 == 0 {
		return MoveLearn{}, true
	}
	st := read(eLearnState, 1)
	if len(st) != 1 {
		return MoveLearn{}, false
	}
	switch st[0] {
	case 2, 3:
		return MoveLearn{}, false // fading to/from Summary Screen: hold previous card
	case 1, 5:
	default:
		return MoveLearn{}, true
	}
	bsp := read(eBattleStructP, 4)
	if len(bsp) != 4 {
		return MoveLearn{}, false
	}
	bs := le.Uint32(bsp)
	if !inEWRAM(bs, 0x20) {
		return MoveLearn{}, false
	}
	sl := read(bs+0x10, 1)
	mv := read(eMoveToLearn, 2)
	if len(sl) != 1 || len(mv) != 2 {
		return MoveLearn{}, false
	}
	slot, newMove := sl[0], le.Uint16(mv)
	if slot >= 6 || newMove == 0 || int(newMove) >= moveCount {
		return MoveLearn{}, false
	}
	mon, ok := readPartyLearnMon(eParty+ePartySkip, slot, read)
	if !ok {
		return MoveLearn{}, false
	}
	return MoveLearn{On: true, Phase: "asking", NewMove: newMove, Cursor: -1, Mon: mon}, true
}

func readMoveLearnRS(read func(addr, n uint32) []byte) (MoveLearn, bool) {
	le := binary.LittleEndian
	cb := read(rsMain+4, 4)
	if len(cb) != 4 {
		return MoveLearn{}, false
	}
	if le.Uint32(cb) == rsCB2Summary {
		b := read(rsSummaryData, 0x80)
		if len(b) != 0x80 {
			return MoveLearn{}, false
		}
		if b[0x08] != rsSummarySelect {
			return MoveLearn{}, true
		}
		slot := b[0x09]
		cursor := b[0x79]
		newMove := le.Uint16(b[0x7C:0x7E])
		if slot >= 6 || newMove == 0 || int(newMove) >= moveCount || cursor > 4 {
			return MoveLearn{}, false
		}
		mon, ok := readPartyLearnMon(rsParty+rsPartySkip, slot, read)
		if !ok {
			return MoveLearn{}, false
		}
		return MoveLearn{On: true, Phase: "choosing", NewMove: newMove, Cursor: int8(cursor), Mon: mon}, true
	}

	inb := read(rsBattleRAM.inBattle, 1)
	if len(inb) != 1 {
		return MoveLearn{}, false
	}
	if inb[0]&0x02 == 0 {
		return MoveLearn{}, true
	}
	bs := read(rsBattleStruct18, 3)
	if len(bs) != 3 {
		return MoveLearn{}, false
	}
	switch bs[2] {
	case 2, 3:
		return MoveLearn{}, false
	case 1, 5:
	default:
		return MoveLearn{}, true
	}
	mv := read(rsMoveToLearn, 2)
	if len(mv) != 2 {
		return MoveLearn{}, false
	}
	slot, newMove := bs[0], le.Uint16(mv)
	if slot >= 6 || newMove == 0 || int(newMove) >= moveCount {
		return MoveLearn{}, false
	}
	mon, ok := readPartyLearnMon(rsParty+rsPartySkip, slot, read)
	if !ok {
		return MoveLearn{}, false
	}
	return MoveLearn{On: true, Phase: "asking", NewMove: newMove, Cursor: -1, Mon: mon}, true
}

func readPartyLearnMon(partyBase uint32, slot uint8, read func(addr, n uint32) []byte) (LearnMon, bool) {
	b := read(partyBase+uint32(slot)*100, 100)
	if len(b) != 100 {
		return LearnMon{}, false
	}
	return decodePartyLearnMon(b)
}

// decodePartyLearnMon extracts species, nickname, level, moves, current PP and PP bonuses from a
// 100-byte encrypted Gen 3 party entry.
func decodePartyLearnMon(b []byte) (LearnMon, bool) {
	if len(b) < 100 {
		return LearnMon{}, false
	}
	le := binary.LittleEndian
	pid, otid := le.Uint32(b), le.Uint32(b[4:])
	key := pid ^ otid
	var data [48]byte
	var sum uint16
	for i := 0; i < 48; i += 4 {
		le.PutUint32(data[i:], le.Uint32(b[0x20+i:])^key)
	}
	for i := 0; i < 48; i += 2 {
		sum += le.Uint16(data[i:])
	}
	if sum != le.Uint16(b[0x1C:]) {
		return LearnMon{}, false
	}
	o := orders[pid%24]
	growth, attacks := data[12*o[0]:], data[12*o[1]:]
	sp := le.Uint16(growth)
	if sp == 0 || int(sp) >= speciesCount {
		return LearnMon{}, false
	}
	return LearnMon{
		Species: sp,
		Dex:     NationalDex(sp),
		Nick:    name(b[8 : 8+nameLen]),
		Level:   b[0x54],
		Moves: [4]uint16{
			le.Uint16(attacks[0:]),
			le.Uint16(attacks[2:]),
			le.Uint16(attacks[4:]),
			le.Uint16(attacks[6:]),
		},
		PP:        [4]uint8{attacks[8], attacks[9], attacks[10], attacks[11]},
		PPBonuses: growth[8],
	}, true
}
