// Package gen3 reads Pokémon Ruby, Sapphire and Emerald (US) from their RAM: trainer, badges,
// Pokédex, play time, location and party. Pure Go: the caller supplies the memory.
// Addresses and offsets are pret's (pokeruby, pokeemerald).
package gen3

import (
	"bytes"
	"encoding/binary"
	"math/bits"
	"strings"
)

type Game string

const (
	Ruby     Game = "ruby"
	Sapphire Game = "sapphire"
	Emerald  Game = "emerald"
)

type Mon struct {
	Personality uint32 `json:"personality"`
	Species     uint16 `json:"species"` // internal index, not the national dex number
	Level       uint8  `json:"level"`
	HP          uint16 `json:"hp"`
	MaxHP       uint16 `json:"maxHp"`
	Egg         bool   `json:"egg"`
}

type Snapshot struct {
	Name        string
	Gender      uint8 // SaveBlock2.playerGender: 0 Brendan, 1 May
	TrainerID   uint16
	Badges      uint8 // bit n-1 = badge n
	MapGroup    int8
	MapNum      int8
	X, Y        int16 // SaveBlock1.pos: the player's tile (a battle leaves it where the battle was)
	DexSeen     int
	DexOwned    int
	Owned       [52]byte // bit n-1 = national dex n
	PlayHours   uint16
	PlayMinutes uint8
	PlaySeconds uint8
	Party       []Mon
	Captures    uint32 // the game's own counter: every catch, not only new species
	TopLevel    uint8  // highest level in the party, eggs excluded
	Trainers    []byte // bit n = trainer n beaten (flag 0x500+n)
	Weather     uint8  // SaveBlock1's weather: the map's own, or turf weather once written
}

const (
	rsSave1 = 0x02025734
	rsSave2 = 0x02024EA4
	eSave1  = 0x03005D8C // pointers: the blocks move
	eSave2  = 0x03005D90
	// The live party: gPlayerPartyCount (u8), then gPlayerParty[6] (100 bytes each). SaveBlock1's
	// playerParty is only a copy SavePlayerParty makes when the game saves (src/load_save.c).
	// Addresses from pret's symbols branch: pokeruby.sym, pokeruby_rev1/2.sym, pokesapphire*.sym
	// (all revisions agree) and pokeemerald.sym.
	rsParty, rsPartySkip = 0x03004350, 0x10 // IWRAM; gPlayerParty at 0x03004360
	eParty, ePartySkip   = 0x020244E9, 3    // EWRAM; gPlayerParty at 0x020244EC

	ewram    = 0x02000000
	ewramEnd = 0x02040000

	save1Len = 0x16A0 // through Emerald's game stats (0x159C + 64×4); R/S end earlier
	save2Len = 0xB0   // through Emerald's encryption key (0xAC)

	rsStats, eStats = 0x1540, 0x159C // u32 gameStats[]; Emerald XORs each with SaveBlock2's key
	statCaptures    = 11             // GAME_STAT_POKEMON_CAPTURES
	trainerFlags    = 0x500          // TRAINER_FLAGS_START: trainer n is flag 0x500+n
)

// Read takes a snapshot through read(addr, n). ok is false when memory does not hold a game in
// progress (boot, title screen, intro), so callers never diff garbage.
func Read(g Game, read func(addr, n uint32) []byte) (s Snapshot, ok bool) {
	a1, a2 := uint32(rsSave1), uint32(rsSave2)
	flags, firstBadge, stats, trainers := 0x1220, 0x807, rsStats, 87 // R/S: 693 trainers
	if g == Emerald {
		p := read(eSave1, 8)
		if len(p) != 8 {
			return s, false
		}
		a1, a2 = binary.LittleEndian.Uint32(p), binary.LittleEndian.Uint32(p[4:])
		flags, firstBadge, stats, trainers = 0x1270, 0x867, eStats, 108 // MAX_TRAINERS_COUNT 864
		if !inEWRAM(a1, save1Len) || !inEWRAM(a2, save2Len) {
			return s, false
		}
	}
	b1, b2 := read(a1, save1Len), read(a2, save2Len)
	if len(b1) != save1Len || len(b2) != save2Len {
		return s, false
	}

	s.Name = strings.TrimSpace(text(b2[:7]))
	s.Gender = b2[8]
	s.TrainerID = binary.LittleEndian.Uint16(b2[0x0A:])
	s.PlayHours = binary.LittleEndian.Uint16(b2[0x0E:])
	s.PlayMinutes, s.PlaySeconds = b2[0x10], b2[0x11]
	copy(s.Owned[:], b2[0x28:])
	s.DexOwned = count(b2[0x28 : 0x28+52])
	s.DexSeen = count(b2[0x5C : 0x5C+52])
	s.X, s.Y = int16(binary.LittleEndian.Uint16(b1)), int16(binary.LittleEndian.Uint16(b1[2:]))
	s.MapGroup, s.MapNum = int8(b1[4]), int8(b1[5])
	s.Weather = b1[savedWeather]
	for i := range 8 {
		f := firstBadge + i
		if b1[flags+f/8]>>(f%8)&1 == 1 {
			s.Badges |= 1 << i
		}
	}
	var key uint32
	if g == Emerald {
		key = binary.LittleEndian.Uint32(b2[0xAC:])
	}
	s.Captures = binary.LittleEndian.Uint32(b1[stats+4*statCaptures:]) ^ key
	t := flags + trainerFlags/8
	s.Trainers = bytes.Clone(b1[t : t+trainers]) // read may hand back memory it reuses
	at, skip := uint32(rsParty), uint32(rsPartySkip)
	if g == Emerald {
		at, skip = eParty, ePartySkip
	}
	p := read(at, skip+600)
	if len(p) != int(skip+600) {
		return Snapshot{}, false
	}
	n := p[0]
	if n > 6 || s.Name == "" || s.PlayMinutes > 59 || s.PlaySeconds > 59 {
		return Snapshot{}, false
	}
	for i := range int(n) {
		if m, ok := mon(p[skip+100*uint32(i) : skip+100*uint32(i+1)]); ok {
			s.Party = append(s.Party, m)
			if !m.Egg && m.Level > s.TopLevel {
				s.TopLevel = m.Level
			}
		}
	}
	return s, true
}

func inEWRAM(addr, n uint32) bool { return addr >= ewram && addr+n <= ewramEnd }

func count(b []byte) int {
	n := 0
	for _, x := range b {
		n += bits.OnesCount8(x)
	}
	return n
}

// text decodes the games' character set, enough for names: letters, digits, space.
func text(b []byte) string {
	var out []byte
	for _, c := range b {
		switch {
		case c == 0xFF:
			return string(out)
		case c == 0x00:
			out = append(out, ' ')
		case c >= 0xA1 && c <= 0xAA:
			out = append(out, '0'+c-0xA1)
		case c >= 0xBB && c <= 0xD4:
			out = append(out, 'A'+c-0xBB)
		case c >= 0xD5 && c <= 0xEE:
			out = append(out, 'a'+c-0xD5)
		default:
			out = append(out, '?')
		}
	}
	return string(out)
}
