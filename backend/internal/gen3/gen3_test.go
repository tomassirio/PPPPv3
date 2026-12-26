package gen3

import (
	"encoding/binary"
	"encoding/json"
	"slices"
	"testing"
)

// memory is a fake GBA bus: a few byte slices at addresses. Where two overlap (R/S SaveBlock2 as
// Read takes it runs into SaveBlock1, as in the real RAM), the one starting later wins.
type memory map[uint32][]byte

func (m memory) read(addr, n uint32) []byte {
	var out []byte
	at := uint32(0)
	for base, b := range m {
		if addr >= base && addr+n <= base+uint32(len(b)) && (out == nil || base > at) {
			out, at = b[addr-base:addr-base+n], base
		}
	}
	if out == nil {
		return make([]byte, n) // unmapped: zeros
	}
	return out
}

// encode builds a party entry the way the games store it.
func encode(pid, otid uint32, species uint16, level uint8, hp uint16, egg bool) []byte {
	b := append(encodeBox(pid, otid, species, egg, 0), make([]byte, 20)...)
	b[0x54] = level
	binary.LittleEndian.PutUint16(b[0x56:], hp)
	binary.LittleEndian.PutUint16(b[0x58:], 20)
	return b
}

// encodeBox builds a BoxPokemon (a PC slot; a party entry's first 80 bytes) with contest ribbons.
func encodeBox(pid, otid uint32, species uint16, egg bool, ribbons uint32) []byte {
	le := binary.LittleEndian
	b := make([]byte, boxMonLen)
	le.PutUint32(b, pid)
	le.PutUint32(b[4:], otid)
	var data [48]byte
	o := orders[pid%24]
	le.PutUint16(data[12*o[0]:], species)
	if egg {
		le.PutUint32(data[12*o[3]+4:], 1<<30)
	}
	le.PutUint32(data[12*o[3]+8:], ribbons)
	sum := uint16(0)
	for i := 0; i < 48; i += 2 {
		sum += le.Uint16(data[i:])
	}
	le.PutUint16(b[0x1C:], sum)
	for i := 0; i < 48; i += 4 {
		le.PutUint32(b[0x20+i:], le.Uint32(data[i:])^pid^otid)
	}
	return b
}

// game lays out save blocks for g with a trainer "MAY", badges 1 and 3, a 2-mon party, and in
// the PC a shiny Treecko with contest ribbons, an egg and a Mewtwo.
func game(g Game) (memory, []byte, []byte) {
	b1, b2 := make([]byte, save1Len), make([]byte, save2Len)
	copy(b2, []byte{0xC7, 0xBB, 0xD3, 0xFF}) // "MAY"
	binary.LittleEndian.PutUint16(b2[0x0E:], 4)
	b2[0x10], b2[0x11] = 21, 7
	b2[0x28] = 0b1       // owned #1
	b2[0x28+31] = 0b1000 // owned #252
	b2[0x5C] = 0b111
	b1[0], b1[2] = 12, 0xFE // pos (12, -2): a tile on the map's edge row above, as seams allow
	b1[3] = 0xFF
	b1[4], b1[5] = 0, 9
	flags, first := 0x1220, 0x807
	if g == Emerald {
		flags, first = 0x1270, 0x867
	}
	for _, f := range []int{first, first + 2} {
		b1[flags+f/8] |= 1 << (f % 8)
	}
	stats, key := 0x1540, uint32(0)
	if g == Emerald {
		stats, key = 0x159C, 0xDEADBEEF
		binary.LittleEndian.PutUint32(b2[0xAC:], key)
	}
	binary.LittleEndian.PutUint32(b1[stats+4*11:], 3^key) // 3 captures
	b1[flags+0x500/8] |= 1 << 5                           // trainer 5 beaten
	f := rsFamily
	if g == Emerald {
		f = eFamily
	}
	for _, n := range []int{f.gameClear, f.nationalDex, f.e4 + 1, symbolFlags + 1} { // + Elite Four 2, Tower gold
		b1[flags+n/8] |= 1 << (n % 8)
	}
	binary.LittleEndian.PutUint16(b1[f.keyItems:], 259)   // Mach Bike
	binary.LittleEndian.PutUint16(b1[f.keyItems+4:], 266) // Contest Pass
	binary.LittleEndian.PutUint16(b1[f.tmhm+12:], 341)    // HM03
	binary.LittleEndian.PutUint16(b1[f.tmhm+16:], 300)    // TM (not an HM)
	b1[f.trees+8*5+1] = 0x83                              // tree 5: stage 3, sparkling
	b1[f.ownBase] = 0x12
	if g == Emerald {
		binary.LittleEndian.PutUint16(b2[f.tower+4*2:], 21) // doubles, level 50
		binary.LittleEndian.PutUint16(b2[f.tower+2:], 7)    // singles, open level
		binary.LittleEndian.PutUint16(b2[f.tower+4+2:], 3)  // doubles, open level
	} else {
		binary.LittleEndian.PutUint16(b2[f.tower:], 21)
		binary.LittleEndian.PutUint16(b2[f.tower+2:], 7)
	}
	boxes := make([]byte, 4+boxesLen)
	copy(boxes[4:], encodeBox(0x00010001, 0, 277, false, 2|1<<12))       // shiny Treecko: Cool Super, Tough Normal
	copy(boxes[4+31*boxMonLen:], encodeBox(0x00010001, 0, 280, true, 0)) // a shiny egg: not held
	copy(boxes[4+50*boxMonLen:], encodeBox(0x55, 0x99, 150, false, 0))   // Mewtwo
	// The live party: gPlayerPartyCount, then gPlayerParty. SaveBlock1's copy is left empty, as
	// it is until the player saves.
	at, skip := uint32(rsParty), rsPartySkip
	if g == Emerald {
		at, skip = eParty, ePartySkip
	}
	live := make([]byte, skip+600)
	live[0] = 2
	copy(live[skip:], encode(0x12345678, 0xCAFEBABE, 277, 5, 20, false))
	copy(live[skip+100:], encode(0x0000000B, 0x1, 280, 7, 0, true))
	if g == Emerald {
		ptrs := make([]byte, 8)
		binary.LittleEndian.PutUint32(ptrs, 0x02010000)
		binary.LittleEndian.PutUint32(ptrs[4:], 0x02020000)
		storage := make([]byte, 4)
		binary.LittleEndian.PutUint32(storage, 0x02030000)
		return memory{eSave1: ptrs, 0x02010000: b1, 0x02020000: b2, at: live, eFamily.storage: storage, 0x02030000: boxes}, b1, b2
	}
	return memory{rsSave1: b1, rsSave2: b2, at: live, rsFamily.storage: boxes}, b1, b2
}

func TestRead(t *testing.T) {
	for _, g := range []Game{Ruby, Sapphire, Emerald} {
		m, b1, b2 := game(g)
		b2[8] = 1 // playerGender: May
		f := rsFamily
		if g == Emerald {
			f = eFamily
		}
		b1[f.flags+0x0BA/8] |= 1 << (0x0BA % 8)                          // a story flag
		binary.LittleEndian.PutUint16(b1[f.flags+f.flagsLen+2*0x50:], 3) // VAR 0x4050 = 3
		key := uint16(0)
		if g == Emerald {
			key = 0xBEEF // the low half of the game's key, as gen3_test's game() set it
		}
		balls := f.keyItems + 4*f.keySlots                      // bagPocket_PokeBalls follows the key items
		binary.LittleEndian.PutUint16(b1[balls+4:], 4)          // Poké Ball
		binary.LittleEndian.PutUint16(b1[balls+6:], 5^key)      // ×5
		binary.LittleEndian.PutUint16(b1[balls+4*15:], 2)       // Ultra Ball, the last slot
		binary.LittleEndian.PutUint16(b1[balls+4*15+2:], 1^key) // ×1
		s, ok := Read(g, m.read)
		if !ok {
			t.Fatalf("%s: not ok", g)
		}
		if s.Balls != 6 {
			t.Fatalf("%s: %d balls, want 6", g, s.Balls)
		}
		if len(s.Flags) != f.flagsLen || s.Flags[0x0BA/8]>>(0x0BA%8)&1 != 1 || len(s.Vars) != 256 || s.Vars[0x50] != 3 {
			t.Fatalf("%s: flags %d bytes, vars %v", g, len(s.Flags), s.Vars[0x4E:0x52])
		}
		if s.Name != "MAY" || s.Gender != 1 || s.Badges != 0b101 || s.DexOwned != 2 || s.DexSeen != 3 || s.MapNum != 9 || s.X != 12 || s.Y != -2 ||
			s.PlayHours != 4 || s.PlayMinutes != 21 || s.PlaySeconds != 7 {
			t.Fatalf("%s: %+v", g, s)
		}
		if len(s.Party) != 2 || s.Party[0].Species != 277 || s.Party[0].Level != 5 || s.Party[0].HP != 20 || !s.Party[1].Egg {
			t.Fatalf("%s party: %+v", g, s.Party)
		}
		trainers := 87 // R/S: 693 trainer flags
		if g == Emerald {
			trainers = 108 // 864
		}
		if s.Captures != 3 || s.TopLevel != 5 || len(s.Trainers) != trainers || s.Trainers[0] != 1<<5 {
			t.Fatalf("%s: captures %d, top level %d, trainers %x", g, s.Captures, s.TopLevel, s.Trainers)
		}
		symbols := uint16(0)
		if g == Emerald {
			symbols = 0b10 // Tower gold; R/S has no Frontier
		}
		if s.Seen[0] != 0b111 || !s.GameClear || !s.NationalDex || s.EliteFour != 0b10 || s.Symbols != symbols ||
			!slices.Equal(s.KeyItems, []uint16{259, 266}) || s.HMs != 0b100 || s.Tower != [2]uint16{21, 7} ||
			!s.SecretBase || len(s.Berries) != 128 || s.Berries[5] != 3 || s.Berries[4] != 0 {
			t.Fatalf("%s: %+v", g, s)
		}
		if len(s.Daycare) != 0 {
			t.Fatalf("%s daycare: %+v", g, s.Daycare)
		}
		// Day Care: the second slot (Emerald's DaycareMon carries mail and steps; R/S's are back to back).
		base := uint32(rsSave1)
		if g == Emerald {
			base = 0x02010000
		}
		dc := make([]byte, f.daycareStep+boxMonLen)
		copy(dc[f.daycareStep:], encodeBox(0x42, 0x43, 280, false, 0))
		m[base+uint32(f.daycare)] = dc
		if s, _ := Read(g, m.read); len(s.Daycare) != 1 || s.Daycare[0].Key() != (Key{0x42, 0x43}) {
			t.Fatalf("%s daycare: %+v", g, s.Daycare)
		}
		// Held: the party's Treecko (#252; its egg is not), the boxed Treecko and Mewtwo.
		if s.Party[0].Dex != 252 || s.Party[0].Shiny || count(s.Held[:]) != 2 || s.Held[(252-1)/8]>>((252-1)%8)&1 != 1 ||
			s.Held[(150-1)/8]>>((150-1)%8)&1 != 1 || !slices.Equal(s.Shinies, []uint32{0x00010001}) || s.Contest != 3 {
			t.Fatalf("%s: held %v, shinies %x, contest %d", g, s.Held, s.Shinies, s.Contest)
		}
	}
}

func TestEveryOrderDecodes(t *testing.T) {
	for pid := uint32(0); pid < 24; pid++ {
		if m, ok := mon(encode(pid, 77, 300+uint16(pid), 9, 1, false)); !ok || m.Species != 300+uint16(pid) {
			t.Fatalf("order %d: %+v %v", pid, m, ok)
		}
	}
}

func TestBadMonSkipped(t *testing.T) {
	m, _, _ := game(Ruby)
	m[rsParty][rsPartySkip+0x30] ^= 0xFF // corrupt the first mon's encrypted data
	s, ok := Read(Ruby, m.read)
	if !ok || len(s.Party) != 1 || s.Party[0].Species != 280 {
		t.Fatalf("party = %+v", s.Party)
	}
}

func TestHMDittoExcludedFromHeldAndShinies(t *testing.T) {
	m, _, _ := game(Ruby)
	// Put a Lv. 1 Shiny HM Ditto (met at fatefulMet=0xFF, metLevel=1) in PC box slot 3.
	le := binary.LittleEndian
	pid, otid := uint32(0x00020002), uint32(0) // shiny: (pidHi^pidLo^otidHi^otidLo) == 0 < 8
	b := make([]byte, boxMonLen)
	le.PutUint32(b, pid)
	le.PutUint32(b[4:], otid)
	var data [48]byte
	o := orders[pid%24]
	le.PutUint16(data[12*o[0]:], DittoDex)
	data[12*o[3]+1] = fatefulMet      // metLocation
	le.PutUint16(data[12*o[3]+2:], 1) // origins: metLevel = 1
	var sum uint16
	for i := 0; i < 48; i += 2 {
		sum += le.Uint16(data[i:])
	}
	le.PutUint16(b[0x1C:], sum)
	for i := 0; i < 48; i += 4 {
		le.PutUint32(b[0x20+i:], le.Uint32(data[i:])^pid^otid)
	}
	copy(m[rsFamily.storage][4+3*boxMonLen:], b)

	s, ok := Read(Ruby, m.read)
	if !ok {
		t.Fatal("Read failed")
	}
	if !slices.ContainsFunc(s.Boxes, IsHMDitto) {
		t.Fatalf("HM Ditto missing from s.Boxes: %+v", s.Boxes)
	}
	if s.Held[(DittoDex-1)/8]>>((DittoDex-1)%8)&1 != 0 {
		t.Fatalf("HM Ditto should not set Held bit for Ditto")
	}
	if slices.Contains(s.Shinies, pid) {
		t.Fatalf("HM Ditto should not appear in Shinies: %x", s.Shinies)
	}
}

func TestNotAGame(t *testing.T) {
	if _, ok := Read(Emerald, memory{}.read); ok {
		t.Fatal("zero pointers read as a game")
	}
	m, _, _ := game(Sapphire)
	m[rsParty][0] = 7
	if _, ok := Read(Sapphire, m.read); ok {
		t.Fatal("party of 7 read as a game")
	}
	if _, ok := Read(Ruby, memory{}.read); ok {
		t.Fatal("empty RAM read as a game")
	}
	m, _, _ = game(Emerald)
	delete(m, eFamily.storage)
	if _, ok := Read(Emerald, m.read); ok {
		t.Fatal("no PC storage read as a game")
	}
}

func TestDiff(t *testing.T) {
	m, _, _ := game(Emerald)
	prev, _ := Read(Emerald, m.read)
	cur := prev
	cur.Party = []Mon{prev.Party[0], prev.Party[1]}
	cur.Badges |= 0b10
	cur.Owned[0] |= 0b100 // #3
	cur.Party[0].Level = 6
	cur.Party[0].HP = 0
	cur.MapNum = 10
	got := map[string]any{}
	for _, e := range Diff(prev, cur) {
		got[e.Kind] = e.Data
	}
	if len(got) != 6 || got["badge"].(map[string]any)["badge"] != 2 || got["catch"].(map[string]any)["dex"] != 3 {
		t.Fatalf("events = %v", got)
	}
	if _, ok := got["blackout"]; !ok {
		t.Fatalf("no blackout in %v", got)
	}
	// The blackout carries where the read that saw it stood, through JSON too (the link's way).
	for _, e := range Diff(prev, cur) {
		if e.Kind != "blackout" {
			if _, _, _, _, ok := e.Tile(); ok {
				t.Fatalf("%s has a tile", e.Kind)
			}
			continue
		}
		var back Event
		b, _ := json.Marshal(e)
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		for _, e := range []Event{e, back} {
			if g, n, x, y, ok := e.Tile(); !ok || g != 0 || n != 10 || x != 12 || y != -2 {
				t.Fatalf("blackout tile %d.%d (%d, %d) %v from %v", g, n, x, y, ok, e.Data)
			}
		}
	}
	if ev := Diff(prev, prev); len(ev) != 0 {
		t.Fatalf("no change gave %v", ev)
	}
}

func TestDiffTurf(t *testing.T) {
	m, _, _ := game(Ruby)
	prev, _ := Read(Ruby, m.read)
	cur := prev
	cur.Captures = prev.Captures + 2
	cur.Trainers = append([]byte{}, prev.Trainers...)
	cur.Trainers[1] |= 1 << 2 // trainer 10
	cur.Trainers[2] |= 1      // trainer 16
	var trainers []int
	n := uint32(0)
	for _, e := range Diff(prev, cur) {
		switch e.Kind {
		case "catch_any":
			n = e.Data["n"].(uint32)
		case "trainer":
			trainers = append(trainers, e.Data["trainer"].(int))
		case "blackout":
			t.Fatal("blackout with a healthy party")
		}
	}
	if n != 2 || len(trainers) != 2 || trainers[0] != 10 || trainers[1] != 16 {
		t.Fatalf("catches %d, trainers %v", n, trainers)
	}

	// Two able mons, one faints: no blackout. The last one faints: a blackout, once.
	two := prev
	two.Party = []Mon{{Personality: 1, Species: 1, Level: 5, HP: 10}, {Personality: 2, Species: 2, Level: 5, HP: 10}}
	one := two
	one.Party = []Mon{two.Party[0], {Personality: 2, Species: 2, Level: 5, HP: 0}}
	none := one
	none.Party = []Mon{{Personality: 1, Species: 1, Level: 5, HP: 0}, one.Party[1]}
	count := func(a, b Snapshot) (k int) {
		for _, e := range Diff(a, b) {
			if e.Kind == "blackout" {
				k++
			}
		}
		return
	}
	if count(two, one) != 0 || count(one, none) != 1 || count(none, none) != 0 {
		t.Fatal("blackout detection")
	}
}

// A party entry's status (status1 at 0x50) as the games' box names it; toxic counts as poison.
func TestMonStatus(t *testing.T) {
	for status, want := range map[uint32]string{0: "", 3: "SLP", 1 << 3: "PSN", 1<<7 | 2<<8: "PSN", 1 << 4: "BRN", 1 << 5: "FRZ", 1 << 6: "PAR"} {
		b := encode(5, 77, 277, 9, 12, false)
		binary.LittleEndian.PutUint32(b[0x50:], status)
		if m, ok := mon(b); !ok || m.Status != want || m.HP != 12 {
			t.Errorf("status %#x: %+v %v, want %q", status, m, ok, want)
		}
	}
}
