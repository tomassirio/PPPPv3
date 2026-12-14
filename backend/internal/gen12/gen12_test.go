package gen12

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

// enc is the inverse of Text for letters, digits and space, padded with the terminator.
func enc(s string) []byte {
	b := make([]byte, nameLen)
	for i := range b {
		b[i] = 0x50
	}
	for i, c := range s {
		switch {
		case c >= 'A' && c <= 'Z':
			b[i] = byte(c-'A') + 0x80
		case c >= 'a' && c <= 'z':
			b[i] = byte(c-'a') + 0xA0
		case c >= '0' && c <= '9':
			b[i] = byte(c-'0') + 0xF6
		default:
			b[i] = 0x7F
		}
	}
	return b
}

// putList writes a party or box: species list entries and per-mon struct bytes.
func putList(sav []byte, l layout, at, cap, size int, species []byte, structs [][]byte, names []string) {
	sav[at] = byte(len(species))
	copy(sav[at+1:], species)
	sav[at+1+len(species)] = 0xFF
	st := at + 1 + cap + 1
	for i, s := range structs {
		copy(sav[st+i*size:], s)
		copy(sav[st+cap*size+i*nameLen:], enc("OT"))
		copy(sav[st+cap*size+cap*nameLen+i*nameLen:], enc(names[i]))
	}
}

// gen2Mon is a Gen 2 box_struct: species, item, one move, OT id, exp, stat exp, DVs, level.
func gen2Mon(dex, item, level byte, dvs uint16) []byte {
	b := make([]byte, 48)
	b[0], b[1], b[2] = dex, item, 33
	b[2+4+0], b[7] = 0x12, 0x34
	b[8], b[9], b[10] = 0, 0x10, 0x00
	binary.BigEndian.PutUint16(b[11:], 65535)
	binary.BigEndian.PutUint16(b[21:], dvs)
	b[23] = 0xC0 | 35 // 3 PP ups
	b[27], b[31] = 70, level
	return b
}

func TestReadGSC(t *testing.T) {
	sav := make([]byte, sramSize+48) // with an RTC footer
	l := crystal
	copy(sav[l.name:], enc("Kris"))
	binary.BigEndian.PutUint16(sav[l.id:], 0x1234)
	sav[crystalGender] = 1
	sav[l.caught] = 0b101 // 1 and 3
	sav[l.seen+31] = 0x04 // 251
	sav[l.curBox] = 1     // box 2
	putList(sav, l, l.party, 6, l.partySize,
		[]byte{25, egg}, [][]byte{gen2Mon(25, 0x92, 30, 0xAAAA), gen2Mon(152, 0, 5, 0)}, []string{"Sparky", "EGG"})
	putList(sav, l, l.box, l.perBox, l.monSize, []byte{201}, [][]byte{gen2Mon(201, 0, 10, 0x1234)}, []string{"UNOWN"})
	stale := boxAt(l, 2)
	putList(sav, l, stale, l.perBox, l.monSize, []byte{1, 2, 3}, [][]byte{gen2Mon(1, 0, 5, 0), gen2Mon(2, 0, 5, 0), gen2Mon(3, 0, 5, 0)}, []string{"A", "B", "C"})
	putList(sav, l, boxAt(l, 14), l.perBox, l.monSize, []byte{250}, [][]byte{gen2Mon(250, 0, 45, 0)}, []string{"HO OH"})
	sav[boxAt(l, 5)] = 0xFF // never written: empty
	var sum uint16
	for _, b := range sav[l.sumFrom:l.sumTo] {
		sum += uint16(b)
	}
	binary.LittleEndian.PutUint16(sav[l.sumAt:], sum)
	sav[l.sumFrom-1], sav[l.sumAt+2] = 99, 127

	s, err := ReadGSC(sav, "crystal")
	if err != nil {
		t.Fatal(err)
	}
	if s.Trainer != "Kris" || s.TrainerID != 0x1234 || !s.Female || s.Caught[0] != 5 || s.Seen[31] != 4 {
		t.Errorf("header %+v", s)
	}
	if len(s.Mons) != 4 {
		t.Fatalf("%d mons, want party 2, box 2's main copy 1, box 14 1: %+v", len(s.Mons), s.Mons)
	}
	p := s.Mons[0]
	if p.Box != 0 || p.Slot != 1 || p.Dex != 25 || p.Nickname != "Sparky" || p.OTName != "OT" || p.Item != 0x92 ||
		p.Level != 30 || p.Exp != 0x1000 || p.DVs != 0xAAAA || p.OTID != 0x1234 || p.PPUps[0] != 3 || p.StatExp[0] != 65535 || p.IsEgg {
		t.Errorf("party mon %+v", p)
	}
	if !s.Mons[1].IsEgg || s.Mons[2].Box != 2 || s.Mons[2].Dex != 201 || s.Mons[3].Box != 14 || s.Mons[3].Dex != 250 {
		t.Errorf("mons %+v", s.Mons)
	}

	sav[l.party+1] ^= 1
	if _, err := ReadGSC(sav, "crystal"); !errors.Is(err, ErrChecksum) {
		t.Errorf("broken checksum: %v", err)
	}
	sav[l.sumAt+2] = 0xFF
	if _, err := ReadGSC(sav, "crystal"); !errors.Is(err, ErrNoSave) {
		t.Errorf("blank save: %v", err)
	}
	if _, err := ReadGSC(sav[:100], "gold"); err == nil {
		t.Error("short save read")
	}
}

func TestReadRed(t *testing.T) {
	sav := make([]byte, sramSize)
	l := red
	copy(sav[l.name:], enc("RED"))
	binary.BigEndian.PutUint16(sav[l.id:], 777)
	sav[l.curBox] = 0x80 // box 1, banks written
	pika := make([]byte, 44)
	pika[0], pika[3], pika[33] = 0x54, 9, 12 // internal PIKACHU; box level lags the party's
	pika[8], pika[29] = 84, 0x40|30
	binary.BigEndian.PutUint16(pika[12:], 777)
	pika[16] = 200
	binary.BigEndian.PutUint16(pika[25:], 400)
	binary.BigEndian.PutUint16(pika[27:], 0xFAAA)
	putList(sav, l, l.party, 6, l.partySize, []byte{0x54}, [][]byte{pika}, []string{"PIKACHU"})
	bulba := make([]byte, 33)
	bulba[0], bulba[3] = 0x99, 5
	putList(sav, l, boxAt(l, 7), l.perBox, l.monSize, []byte{0x99}, [][]byte{bulba}, []string{"BULBASAUR"})
	var sum byte
	for _, b := range sav[l.sumFrom:l.sumTo] {
		sum += b
	}
	sav[l.sumAt] = ^sum

	s, err := ReadRed(sav)
	if err != nil {
		t.Fatal(err)
	}
	if s.Trainer != "RED" || s.TrainerID != 777 || len(s.Mons) != 2 {
		t.Fatalf("%+v", s)
	}
	p, b := s.Mons[0], s.Mons[1]
	if p.Dex != 25 || p.Level != 12 || p.Exp != 200 || p.StatExp[4] != 400 || p.DVs != 0xFAAA || p.PPUps[0] != 1 || p.Friendship != 70 {
		t.Errorf("party %+v", p)
	}
	if b.Dex != 1 || b.Box != 7 || b.Slot != 1 || b.Level != 5 || b.Nickname != "BULBASAUR" {
		t.Errorf("box %+v", b)
	}
	sav[l.sumAt] ^= 1
	if _, err := ReadRed(sav); !errors.Is(err, ErrChecksum) {
		t.Errorf("broken checksum: %v", err)
	}
}

func TestText(t *testing.T) {
	b := []byte{0x80, 0xA0, 0xF6, 0x7F, 0xE1, 0xE2, 0xEF, 0xF5, 0xE7, 0xE8, 0x50, 0x80}
	if got := Text(b); got != "Aa0 PKMN♂♀!." {
		t.Errorf("Text = %q", got)
	}
}

func TestConvert(t *testing.T) {
	base := Mon{Dex: 25, Nickname: "Sparky", OTName: "GOLD", OTID: 54321, Level: 50, Exp: 117360,
		DVs: 0xFAAA, Moves: [4]uint8{84, 85, 0, 0}, PPUps: [4]uint8{3}, Item: 0x92, Friendship: 200, Pokerus: 0x13}

	f, ok := Convert("gold", base)
	if !ok || f.Dex != 25 || f.Name != "Sparky" || f.OTName != "GOLD" || f.OTID != 54321 || f.Level != 50 || f.Exp != 117360 ||
		f.Moves != [4]uint16{84, 85} || f.PPUps != [4]uint8{3} || f.Item != 200 || f.Friendship != 200 || f.Pokerus != 0x13 ||
		f.Origin != gen3.OriginKanto || f.Ribbon != gen3.RibbonV2 {
		t.Errorf("%+v", f)
	}
	if g, _ := Convert("red", base); g.Ribbon != gen3.RibbonV1 {
		t.Error("red ribbon")
	}
	// DVs Atk 15 Def 10 Spe 10 Spc 10: HP 1000b = 8. IVs double, odd ones +1.
	if f.IVs != [6]uint8{16, 31, 20, 20, 20, 20} {
		t.Errorf("IVs %v", f.IVs)
	}
	if !shiny(base.DVs) || !shiny3(base.OTID, f.PID) {
		t.Error("shiny lost")
	}
	if g, _ := Convert("gold", base); g.PID != f.PID {
		t.Error("not deterministic")
	}

	for _, dvs := range []uint16{0x0000, 0x2AAA, 0x3AAA, 0xBAAA, 0xAAA9, 0x1AAA, 0xFFFF, 0x5555} {
		m := base
		m.DVs = dvs
		f, _ := Convert("crystal", m)
		if shiny(dvs) != shiny3(m.OTID, f.PID) {
			t.Errorf("DVs %04x: shiny %v, Gen 3 %v", dvs, shiny(dvs), shiny3(m.OTID, f.PID))
		}
	}

	// Every ratio, every Attack/Speed DV pair: the same gender.
	for _, dex := range []uint16{1, 25, 58, 35, 29, 32, 81, 113} { // 31, 127, 63, 191, 254, 0, 255, 254
		for d := range 256 {
			m := base
			m.Dex, m.DVs = dex, uint16(d>>4)<<12|uint16(d&15)<<4
			f, _ := Convert("gold", m)
			want := "m"
			switch r := genderRatio[dex-1]; {
			case r == 255:
				want = ""
			case r == 254 || r != 0 && female(dex, m.DVs):
				want = "f"
			}
			if g := Gender(dex, f.PID); g != want {
				t.Fatalf("dex %d DVs %04x: Gender %q, want %q", dex, m.DVs, g, want)
			}
		}
	}

	seen := map[uint8]bool{}
	for d := range 1 << 16 {
		if d%97 != 0 && !shiny(uint16(d)) {
			continue
		}
		m := base
		m.Dex, m.DVs = unown, uint16(d)
		f, _ := Convert("gold", m)
		if unown3(f.PID) != unownLetter(m.DVs) || shiny(m.DVs) != shiny3(m.OTID, f.PID) {
			t.Fatalf("Unown DVs %04x: letter %d, Gen 3 %d", d, unownLetter(m.DVs), unown3(f.PID))
		}
		seen[unownLetter(m.DVs)] = true
	}
	if len(seen) != 26 {
		t.Errorf("letters seen %d", len(seen))
	}

	if ev := evs([5]uint16{65535, 65535, 65535, 0, 0}); ev != [6]uint8{170, 170, 170, 0, 0, 0} {
		t.Errorf("capped EVs %v", ev)
	}
	if ev := evs([5]uint16{100, 0, 1, 0, 2500}); ev != [6]uint8{10, 0, 1, 0, 50, 50} {
		t.Errorf("EVs %v", ev)
	}
	if ev := evs([5]uint16{65535, 65535, 65535, 65535, 65535}); sum(ev) > 510 || ev[0] != 85 {
		t.Errorf("full EVs %v", ev)
	}

	for item, want := range map[uint8]uint16{0: 0, 0xAD: 139, 0x6D: 141, 0x9E: 0, 0xB5: 0, 0xBD: 0, 0x07: 0, 0xBF: 0, 0x68: 217} {
		m := base
		m.Item = item
		if f, _ := Convert("gold", m); f.Item != want {
			t.Errorf("item %#x → %d, want %d", item, f.Item, want)
		}
	}

	egg := base
	egg.IsEgg = true
	if _, ok := Convert("gold", egg); ok {
		t.Error("egg converted")
	}
}

func sum(ev [6]uint8) (n int) {
	for _, e := range ev {
		n += int(e)
	}
	return
}

// Real saves, read only, when present: PPPPv1's Red and PPPPv2's test accounts. Counts only, no
// names: they are people's.
func TestRealRed(t *testing.T) {
	sav, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), ".worktrees/PPPPv3/_scratch/v1/saves/pokemon-red-patched.sav"))
	if err != nil {
		t.Skip("no v1 save")
	}
	s, err := ReadRed(sav)
	if err != nil {
		t.Fatal(err)
	}
	party, pc, conv := 0, 0, 0
	for _, m := range s.Mons {
		if m.Box == 0 {
			party++
		} else {
			pc++
		}
		if _, ok := Convert(s.Game, m); ok {
			conv++
		}
	}
	if n, sn := count(s.Caught), count(s.Seen); n != 69 || sn != 140 || party != 6 || pc < 45 || pc > 65 {
		t.Errorf("caught %d seen %d party %d pc %d", n, sn, party, pc)
	}
	if s.Badges != 0xFF || s.Minutes < 60 { // AAAA had all 8
		t.Errorf("badges %b, %d minutes", s.Badges, s.Minutes)
	}
	t.Logf("red: party %d, pc %d, convert %d", party, pc, conv)
}

func TestRealGSC(t *testing.T) {
	saves, _ := filepath.Glob(filepath.Join(os.Getenv("HOME"), "Workspace/Personal/PPPPv2/data/saves/*/*.sav"))
	if len(saves) == 0 {
		t.Skip("no v2 saves")
	}
	mons, eggs, blank := 0, 0, 0
	for i, p := range saves {
		sav, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		game := "gold"
		switch name := filepath.Base(p); {
		case strings.Contains(name, "crystal"):
			game = "crystal"
		case strings.Contains(name, "silver"):
			game = "silver"
		}
		s, err := ReadGSC(sav, game)
		if errors.Is(err, ErrNoSave) {
			blank++ // an account that never saved: all 0xFF
			continue
		}
		if err != nil {
			t.Errorf("save %d (%s): %v", i, game, err)
			continue
		}
		if s.Minutes > 1000*60 || bits.OnesCount16(s.Badges) > 16 {
			t.Errorf("save %d: %d minutes, badges %b", i, s.Minutes, s.Badges)
		}
		t.Logf("save %d: %s %d badges, %dh%02d", i, game, bits.OnesCount16(s.Badges), s.Minutes/60, s.Minutes%60)
		for _, m := range s.Mons {
			if m.Dex < 1 || m.Dex > 251 || m.Level > 100 {
				t.Errorf("save %d: bad mon dex %d level %d", i, m.Dex, m.Level)
			}
			if !m.IsEgg && s.Caught[(m.Dex-1)/8]>>((m.Dex-1)%8)&1 == 0 {
				t.Errorf("save %d: dex %d held but not caught", i, m.Dex) // offsets off
			}
			if _, ok := Convert(s.Game, m); ok {
				mons++
			} else if m.IsEgg {
				eggs++
			}
		}
	}
	t.Logf("v2: %d saves (%d never saved), %d convert, %d eggs", len(saves), blank, mons, eggs)
}

func count(b [32]byte) (n int) {
	for _, x := range b {
		for ; x != 0; x &= x - 1 {
			n++
		}
	}
	return
}
