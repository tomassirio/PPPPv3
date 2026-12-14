package gen3

import (
	"encoding/binary"
	"strings"
)

// VetMon is the write that puts f, a veteran's Pokémon (Foreign), into the first empty slot of the PC
// boxes of the game rom runs, as BoxMon does a new one: its species seen and caught too. Built the
// way the games' CreateBoxMon lays a Pokémon out (pret include/pokemon.h): the experience kept inside
// its level's band of this game's table, each move's PP from gBattleMoves with its PP Ups, the first
// ability unless the species has a second and the personality's low bit picks it (CreateBoxMon),
// met in a fateful encounter at its level, in a Poké Ball, f.Origin as the game. ErrBoxesFull,
// ErrNoGame, ErrNoSpecies as BoxMon. Apply it between two frames, on the overworld.
func VetMon(rom []byte, read func(addr, n uint32) []byte, f Foreign) ([]Write, error) {
	r, ok := Identify(rom)
	if !ok {
		return nil, ErrNoGame
	}
	b, err := blocksOf(r, read)
	if err != nil {
		return nil, err
	}
	slot, err := b.free(read, true)
	if err != nil {
		return nil, err
	}
	mon, err := foreignMon(r, rom, f)
	if err != nil {
		return nil, err
	}
	return b.place(read, slot, f.Dex, mon)
}

// foreignMon is f's 80-byte BoxPokemon.
func foreignMon(r ROM, rom []byte, f Foreign) ([]byte, error) {
	le := binary.LittleEndian
	sp := internal(f.Dex)
	if sp == 0 || f.Dex > 251 || f.Level < 1 || f.Level > maxLevel {
		return nil, ErrNoSpecies
	}
	base, ok := span(rom, r.baseStats+28*uint32(sp), 28) // growthRate at 19, abilities at 22 and 23
	if !ok {
		return nil, ErrNoSpecies
	}
	table := func(level uint32) (uint32, bool) {
		b, ok := span(rom, r.expTables+4*(uint32(base[19])*(maxLevel+1)+level), 4)
		if !ok {
			return 0, false
		}
		return le.Uint32(b), true
	}
	exp, ok := table(uint32(f.Level))
	if !ok {
		return nil, ErrNoSpecies
	}
	if next, ok := table(uint32(f.Level) + 1); f.Exp > exp && (f.Level == maxLevel || ok && f.Exp < next) {
		exp = f.Exp
	}
	var data [48]byte
	o := orders[f.PID%24]
	growth, attacks, evs, misc := data[12*o[0]:], data[12*o[1]:], data[12*o[2]:], data[12*o[3]:]
	le.PutUint16(growth, sp)
	le.PutUint16(growth[2:], f.Item)
	le.PutUint32(growth[4:], exp)
	growth[9] = f.Friendship
	for i, m := range f.Moves {
		if m == 0 {
			continue
		}
		pp, ok := span(rom, r.battleMoves+12*uint32(m)+4, 1) // struct BattleMove: pp at 4
		if !ok || m > 354 {
			return nil, ErrNoSpecies
		}
		up := min(f.PPUps[i], 3)
		growth[8] |= up << (2 * i)
		le.PutUint16(attacks[2*i:], m)
		attacks[8+i] = pp[0] + pp[0]*up/5 // CalculatePPWithBonus
	}
	copy(evs, f.EVs[:]) // the six condition bytes after them stay 0
	misc[0] = f.Pokerus
	misc[1] = fatefulMet
	otGender := uint16(0)
	if f.OTFemale {
		otGender = 1
	}
	le.PutUint16(misc[2:], uint16(f.Level)|uint16(f.Origin&15)<<7|pokeBall<<11|otGender<<15)
	var ivs uint32
	for i, v := range f.IVs {
		ivs |= uint32(min(v, 31)) << (5 * i)
	}
	if base[23] != 0 && f.PID&1 == 1 {
		ivs |= 1 << 31 // the second ability
	}
	le.PutUint32(misc[4:], ivs)
	le.PutUint32(misc[8:], f.Ribbon)
	nick := text3(f.Name, nameLen)
	if strings.TrimSpace(f.Name) == "" {
		name, ok := span(rom, r.speciesNames+11*uint32(sp), nameLen)
		if !ok {
			return nil, ErrNoSpecies
		}
		nick = name
	}
	return seal(f.PID, f.OTID, nick, text3(f.OTName, 7), data), nil
}

// text3 is s in the games' English charset (pret charmap.txt), n bytes padded with EOS (0xFF); a
// character it has not is left out.
func text3(s string, n int) []byte {
	out := make([]byte, 0, n)
	for _, c := range s {
		var b byte
		switch {
		case c >= 'A' && c <= 'Z':
			b = 0xBB + byte(c-'A')
		case c >= 'a' && c <= 'z':
			b = 0xD5 + byte(c-'a')
		case c >= '0' && c <= '9':
			b = 0xA1 + byte(c-'0')
		default:
			v, ok := charset3[c]
			if !ok {
				continue
			}
			b = v
		}
		if len(out) == n {
			break
		}
		out = append(out, b)
	}
	for len(out) < n {
		out = append(out, 0xFF)
	}
	return out
}

var charset3 = map[rune]byte{' ': 0x00, 'é': 0x1B, '!': 0xAB, '?': 0xAC, '.': 0xAD, '-': 0xAE, '…': 0xB0,
	'“': 0xB1, '”': 0xB2, '‘': 0xB3, '’': 0xB4, '\'': 0xB4, '♂': 0xB5, '♀': 0xB6, ',': 0xB8, '/': 0xBA}

// DexImport is the writes that mark every species in seen and caught (bit n-1 = National Dex n) seen
// and caught in the running game, in all its copies (SaveBlock2's owned and seen, SaveBlock1's two
// seen), and unlock the National Pokédex when the game has not (EnableNationalPokedex, the same in
// pokeruby and pokeemerald: pokedex.nationalMagic 0xDA, VAR_NATIONAL_DEX 0x302,
// FLAG_SYS_NATIONAL_DEX, the Pokédex in national mode), so Johto species show. ErrNoGame as BoxMon.
// Apply it between two frames, on the overworld.
func DexImport(rom []byte, read func(addr, n uint32) []byte, seen, caught []byte) ([]Write, error) {
	r, ok := Identify(rom)
	if !ok {
		return nil, ErrNoGame
	}
	b, err := blocksOf(r, read)
	if err != nil {
		return nil, err
	}
	var ws []Write
	or := func(at uint32, add []byte) error {
		cur := read(at, dexBytes)
		if len(cur) != dexBytes {
			return ErrNoGame
		}
		v := make([]byte, dexBytes)
		for i := range v {
			v[i] = cur[i]
			if i < len(add) {
				v[i] |= add[i]
			}
		}
		ws = append(ws, Write{at, v})
		return nil
	}
	seenToo := make([]byte, dexBytes) // what is caught is seen
	for i := range seenToo {
		if i < len(seen) {
			seenToo[i] |= seen[i]
		}
		if i < len(caught) {
			seenToo[i] |= caught[i]
		}
	}
	for _, at := range []uint32{b.save2 + dexSeen, b.save1 + b.seen1, b.save1 + b.seen2} {
		if err := or(at, seenToo); err != nil {
			return nil, err
		}
	}
	if err := or(b.save2+dexOwned, caught); err != nil {
		return nil, err
	}
	flag := b.save1 + uint32(b.f.flags+b.f.nationalDex/8)
	fb := read(flag, 1)
	if len(fb) != 1 {
		return nil, ErrNoGame
	}
	if fb[0]>>(b.f.nationalDex%8)&1 == 0 {
		v := binary.LittleEndian.AppendUint16(nil, nationalVarOn)
		ws = append(ws,
			Write{b.save2 + 0x18 + 1, []byte{1, nationalMagic}}, // pokedex.mode national, nationalMagic
			Write{b.save1 + uint32(b.f.flags+b.f.flagsLen+2*(varNationalDex-0x4000)), v},
			Write{flag, []byte{fb[0] | 1<<(b.f.nationalDex%8)}})
	}
	return ws, nil
}

const (
	nationalMagic  = 0xDA
	nationalVarOn  = 0x302
	varNationalDex = 0x4046 // VAR_NATIONAL_DEX
)
