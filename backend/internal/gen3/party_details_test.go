package gen3

import (
	"encoding/binary"
	"testing"
)

func TestReadPartyDetails(t *testing.T) {
	le := binary.LittleEndian
	r := ROM{Game: Emerald, baseStats: romBase}
	rom := make([]byte, 28*speciesCount)
	copy(rom[28*280+6:], []byte{TypeFire, TypeFire})
	rom[28*280+22], rom[28*280+23] = 66, 3 // Blaze, and a second one to see the bit

	entry := func(misc uint32) []byte {
		b := makeTestPartyMon(280, "TORCH", 16, [4]uint16{10, 45, 52}, [4]uint8{30, 40, 25}, 0b010000)
		key := le.Uint32(b) ^ le.Uint32(b[4:])
		at := 0x20 + 12*orders[le.Uint32(b)%24][3] + 4
		le.PutUint32(b[at:], misc^key)
		b[0x20+12*orders[le.Uint32(b)%24][0]+9] ^= 200 // friendship, the high byte of its halfword
		le.PutUint16(b[0x1C:], le.Uint16(b[0x1C:])+200<<8)
		le.PutUint16(b[0x1C:], le.Uint16(b[0x1C:])+uint16(misc)+uint16(misc>>16))
		le.PutUint32(b[0x50:], 1<<6)
		for i, v := range []uint16{20, 45, 31, 22, 28, 35, 25} { // HP, max HP, then the five stats
			le.PutUint16(b[0x56+2*i:], v)
		}
		return b
	}
	ram := make([]byte, ePartySkip+6*partyLen)
	ram[0] = 3
	ivs := uint32(1 | 2<<5 | 3<<10 | 4<<15 | 5<<20 | 31<<25)
	copy(ram[ePartySkip:], entry(ivs))
	copy(ram[ePartySkip+partyLen:], entry(ivs|1<<30)) // an egg
	copy(ram[ePartySkip+2*partyLen:], entry(ivs|1<<31))
	read := func(addr, n uint32) []byte {
		if addr != eParty {
			t.Fatalf("read %#x", addr)
		}
		return ram[:n]
	}
	got, ok := ReadPartyDetails(r, rom, read)
	if !ok || len(got) != 2 {
		t.Fatalf("party = %+v, %v; want two, no egg", got, ok)
	}
	want := FoeInfo{Level: 16, HP: 20, MaxHP: 45, Stats: [5]uint16{31, 22, 28, 35, 25}, IVs: ivs, Ability: 66,
		PP: [4]uint8{30, 40, 25}, PPBonuses: 0b010000, Friendship: 200, Status: 1 << 6}
	if m := got[0]; m.Info != want || m.Species != 280 || m.Types != [2]uint8{TypeFire, TypeFire} || m.Moves != [4]uint16{10, 45, 52} || m.Foe {
		t.Errorf("mon = %+v", m)
	}
	if got[1].Info.Ability != 3 {
		t.Errorf("second ability = %d", got[1].Info.Ability)
	}
	// Who walks behind the player: the first that is no egg and stands.
	le.PutUint16(ram[ePartySkip+0x56:], 0) // the lead faints
	le.PutUint16(ram[ePartySkip+2*partyLen+0x56:], 5)
	if dex, f, _, ok := ReadBuddy(Emerald, read); dex != NationalDex(280) || f != 200 || !ok {
		t.Errorf("buddy = %d, friendship %d, %v", dex, f, ok)
	}
	le.PutUint16(ram[ePartySkip+2*partyLen+0x56:], 0)
	if dex, _, _, ok := ReadBuddy(Emerald, read); dex != 0 || !ok {
		t.Errorf("nobody stands: buddy = %d, %v", dex, ok)
	}
	ram[0] = 0
	if _, ok := ReadPartyDetails(r, rom, read); ok {
		t.Error("no party yet: want not ok")
	}
}
