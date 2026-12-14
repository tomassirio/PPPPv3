package gen12

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"

	"github.com/tomassirio/PPPPv3/backend/internal/gen3"
)

const unown = 201

// Convert turns an old Pokémon into the one Gen 3 will hold (the spec's "Gen 1/Gen 2 to Gen 3").
// game is the Save's Game. Eggs stay behind: ok is false for an egg or a species outside 1-251.
func Convert(game string, m Mon) (f gen3.Foreign, ok bool) {
	if m.IsEgg || m.Dex < 1 || m.Dex > 251 {
		return f, false
	}
	atk, def, spe, spc := dvs(m.DVs)
	hp := atk&1<<3 | def&1<<2 | spe&1<<1 | spc&1 // the HP DV, as both games derive it
	iv := func(dv uint8) uint8 { return dv*2 + dv&1 }
	ribbon := uint32(gen3.RibbonV2)
	if game == "red" {
		ribbon = gen3.RibbonV1
	}
	return gen3.Foreign{
		Dex:        m.Dex,
		Name:       m.Nickname,
		Level:      m.Level,
		Exp:        m.Exp,
		PID:        personality(m),
		OTID:       uint32(m.OTID),
		OTName:     m.OTName,
		OTFemale:   m.OTFemale,
		IVs:        [6]uint8{iv(hp), iv(atk), iv(def), iv(spe), iv(spc), iv(spc)}, // Special is both
		EVs:        evs(m.StatExp),
		Moves:      [4]uint16{uint16(m.Moves[0]), uint16(m.Moves[1]), uint16(m.Moves[2]), uint16(m.Moves[3])},
		PPUps:      m.PPUps,
		Item:       gen2Items[m.Item], // Mail and items Gen 3 lacks: absent, 0
		Friendship: m.Friendship,
		Pokerus:    m.Pokerus, // strain and days nibbles, the same in Gen 3
		Origin:     gen3.OriginKanto,
		Ribbon:     ribbon,
	}, true
}

func dvs(d uint16) (atk, def, spe, spc uint8) {
	return uint8(d >> 12), uint8(d >> 8 & 15), uint8(d >> 4 & 15), uint8(d & 15)
}

// evs scales stat experience (0-65535) into EVs. Gen 2 adds ceil(sqrt(stat exp))/4 to a stat at
// level 100, Gen 3 EV/4: so EV = min(255, ceil(sqrt(stat exp))) keeps the bonus. Special feeds Sp.
// Atk and Sp. Def both. Past Gen 3's 510 in all, every EV shrinks by 510/total (rounded down).
func evs(se [5]uint16) [6]uint8 {
	in := [6]uint16{se[0], se[1], se[2], se[3], se[4], se[4]}
	var ev [6]int
	total := 0
	for i, x := range in {
		ev[i] = min(255, int(math.Ceil(math.Sqrt(float64(x)))))
		total += ev[i]
	}
	var out [6]uint8
	for i, e := range ev {
		if total > 510 {
			e = e * 510 / total
		}
		out[i] = uint8(e)
	}
	return out
}

// shiny is Gen 2's rule (pokecrystal engine/gfx/color.asm CheckShininess): Defense, Speed and
// Special DVs 10, Attack 2, 3, 6, 7, 10, 11, 14 or 15. A Gen 1 Pokémon gets the same rule: what
// it is once traded to Gen 2.
func shiny(d uint16) bool {
	atk, def, spe, spc := dvs(d)
	return def == 10 && spe == 10 && spc == 10 && atk&2 != 0
}

// female is Gen 2's GetGender (engine/pokemon/mon_stats.asm): Attack and Speed DVs as one byte,
// female when at most the species' ratio. Only for gendered species.
func female(dex uint16, d uint16) bool {
	atk, _, spe, _ := dvs(d)
	return atk<<4|spe <= genderRatio[dex-1]
}

// unownLetter is Gen 2's GetUnownLetter (engine/gfx/load_pics.asm), 0 = A: bits 1-2 of each DV.
func unownLetter(d uint16) uint8 {
	atk, def, spe, spc := dvs(d)
	return (atk&6<<5 | def&6<<3 | spe&6<<1 | spc&6>>1) / 10
}

// Gender is a converted Pokémon's gender in Gen 3 (pokeemerald GetGenderFromSpeciesAndPersonality):
// "m", "f", or "" when genderless or dex is outside 1-251.
func Gender(dex uint16, pid uint32) string {
	if dex < 1 || dex > 251 {
		return ""
	}
	switch r := genderRatio[dex-1]; {
	case r == 255:
		return ""
	case r == 254 || r != 0 && uint32(r) > pid&0xFF:
		return "f"
	}
	return "m"
}

// The same three in Gen 3 terms (pokeemerald src/pokemon.c, include/pokemon.h), secret id 0.
func shiny3(otid uint16, p uint32) bool { return uint32(otid)^p>>16^p&0xFFFF < 8 }
func unown3(p uint32) uint8 {
	return uint8((p>>18&0xC0 | p>>12&0x30 | p>>6&0x0C | p&3) % 28)
}

// personality picks a PID that keeps the old game's shininess, gender and Unown letter. The
// generator is seeded from the Pokémon itself, so the same Pokémon always gets the same PID.
func personality(m Mon) uint32 {
	h := fnv.New64a()
	fmt.Fprint(h, m.Dex, m.OTID, m.DVs, m.Exp, m.StatExp, m.Moves, m.Nickname, m.OTName)
	seed := h.Sum64()
	r := rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15))
	want := shiny(m.DVs)
	t := uint32(genderRatio[m.Dex-1])
	for {
		p := r.Uint32()
		if t != 0 && t < 254 { // gendered: Gen 3 is female when the low byte is below the ratio
			if female(m.Dex, m.DVs) {
				p = p&^0xFF | r.Uint32N(t)
			} else {
				p = p&^0xFF | t + r.Uint32N(256-t)
			}
		}
		if want { // the high half from the low one: tid ^ hi ^ lo is 0-7
			p = p&0xFFFF | (uint32(m.OTID)^p&0xFFFF^r.Uint32N(8))<<16
		}
		// ponytail: Unown retries until the letter lands, about 28 draws
		if shiny3(m.OTID, p) != want || m.Dex == unown && unown3(p) != unownLetter(m.DVs) {
			continue
		}
		return p
	}
}

// genderRatio is each species' gender byte, National Dex 1-251 (pokecrystal
// data/pokemon/base_stats/*.asm; GENDER_F12_5 31, F25 63, F50 127, F75 191). 0 male only, 254
// female only, 255 genderless: Gen 3 has the same values (pokeemerald gSpeciesInfo genderRatio).
var genderRatio = [251]uint8{
	31, 31, 31, 31, 31, 31, 31, 31, 31, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127,
	127, 127, 127, 127, 127, 127, 127, 127, 254, 254, 254, 0, 0, 0, 191, 191, 191, 191, 191, 191,
	127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 63, 63, 127,
	127, 127, 63, 63, 63, 63, 63, 63, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127,
	255, 255, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 255,
	255, 127, 127, 127, 127, 0, 0, 127, 127, 127, 127, 127, 254, 127, 254, 127, 127, 127, 127, 255,
	255, 127, 127, 254, 63, 63, 127, 0, 127, 127, 127, 255, 31, 31, 31, 31, 255, 31, 31, 31,
	31, 31, 31, 255, 255, 255, 127, 127, 127, 255, 255, 31, 31, 31, 31, 31, 31, 31, 31, 31,
	127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 191, 191, 31, 31, 127, 127, 127, 127,
	127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 31, 31, 127, 127, 127,
	255, 127, 127, 127, 127, 127, 127, 127, 191, 191, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127,
	127, 191, 127, 127, 127, 127, 127, 127, 127, 127, 127, 127, 255, 127, 127, 0, 0, 254, 63, 63,
	254, 254, 255, 255, 255, 127, 127, 127, 255, 255, 255,
}

// gen2Items maps a Gen 2 item (pokecrystal constants/item_constants.asm) to its Gen 3 counterpart
// (pokeemerald include/constants/items.h, the same ids in Ruby and Sapphire for these). Renamed
// berries go by effect, as the later games converted them; the bows boost Normal, as Silk Scarf
// does. Mail, key items, TMs/HMs, Apricorns and the Johto balls have no counterpart: absent, 0.
var gen2Items = map[uint8]uint16{
	0x01: 1,   // MASTER_BALL
	0x02: 2,   // ULTRA_BALL
	0x03: 179, // BRIGHTPOWDER → BRIGHT_POWDER
	0x04: 3,   // GREAT_BALL
	0x05: 4,   // POKE_BALL
	0x08: 94,  // MOON_STONE
	0x09: 14,  // ANTIDOTE
	0x0A: 15,  // BURN_HEAL
	0x0B: 16,  // ICE_HEAL
	0x0C: 17,  // AWAKENING
	0x0D: 18,  // PARLYZ_HEAL → PARALYZE_HEAL
	0x0E: 19,  // FULL_RESTORE
	0x0F: 20,  // MAX_POTION
	0x10: 21,  // HYPER_POTION
	0x11: 22,  // SUPER_POTION
	0x12: 13,  // POTION
	0x13: 85,  // ESCAPE_ROPE
	0x14: 86,  // REPEL
	0x15: 37,  // MAX_ELIXER → MAX_ELIXIR
	0x16: 95,  // FIRE_STONE
	0x17: 96,  // THUNDERSTONE → THUNDER_STONE
	0x18: 97,  // WATER_STONE
	0x1A: 63,  // HP_UP
	0x1B: 64,  // PROTEIN
	0x1C: 65,  // IRON
	0x1D: 66,  // CARBOS
	0x1E: 222, // LUCKY_PUNCH
	0x1F: 67,  // CALCIUM
	0x20: 68,  // RARE_CANDY
	0x21: 78,  // X_ACCURACY
	0x22: 98,  // LEAF_STONE
	0x23: 223, // METAL_POWDER
	0x24: 110, // NUGGET
	0x25: 80,  // POKE_DOLL
	0x26: 23,  // FULL_HEAL
	0x27: 24,  // REVIVE
	0x28: 25,  // MAX_REVIVE
	0x29: 73,  // GUARD_SPEC
	0x2A: 83,  // SUPER_REPEL
	0x2B: 84,  // MAX_REPEL
	0x2C: 74,  // DIRE_HIT
	0x2E: 26,  // FRESH_WATER
	0x2F: 27,  // SODA_POP
	0x30: 28,  // LEMONADE
	0x31: 75,  // X_ATTACK
	0x33: 76,  // X_DEFEND
	0x34: 77,  // X_SPEED
	0x35: 79,  // X_SPECIAL
	0x39: 182, // EXP_SHARE
	0x3E: 69,  // PP_UP
	0x3F: 34,  // ETHER
	0x40: 35,  // MAX_ETHER
	0x41: 36,  // ELIXER → ELIXIR
	0x48: 29,  // MOOMOO_MILK
	0x49: 183, // QUICK_CLAW
	0x4A: 135, // PSNCUREBERRY → PECHA_BERRY
	0x4C: 203, // SOFT_SAND
	0x4D: 210, // SHARP_BEAK
	0x4E: 133, // PRZCUREBERRY → CHERI_BERRY
	0x4F: 137, // BURNT_BERRY → ASPEAR_BERRY
	0x50: 136, // ICE_BERRY → RAWST_BERRY
	0x51: 211, // POISON_BARB
	0x52: 187, // KINGS_ROCK
	0x53: 140, // BITTER_BERRY → PERSIM_BERRY
	0x54: 134, // MINT_BERRY → CHESTO_BERRY
	0x56: 103, // TINYMUSHROOM → TINY_MUSHROOM
	0x57: 104, // BIG_MUSHROOM
	0x58: 188, // SILVERPOWDER → SILVER_POWDER
	0x5B: 189, // AMULET_COIN
	0x5E: 190, // CLEANSE_TAG
	0x5F: 209, // MYSTIC_WATER
	0x60: 214, // TWISTEDSPOON → TWISTED_SPOON
	0x62: 207, // BLACKBELT_I → BLACK_BELT
	0x66: 206, // BLACKGLASSES → BLACK_GLASSES
	0x68: 217, // PINK_BOW → SILK_SCARF
	0x69: 225, // STICK
	0x6A: 194, // SMOKE_BALL
	0x6B: 212, // NEVERMELTICE → NEVER_MELT_ICE
	0x6C: 208, // MAGNET
	0x6D: 141, // MIRACLEBERRY → LUM_BERRY
	0x6E: 106, // PEARL
	0x6F: 107, // BIG_PEARL
	0x70: 195, // EVERSTONE
	0x71: 213, // SPELL_TAG
	0x75: 205, // MIRACLE_SEED
	0x76: 224, // THICK_CLUB
	0x77: 196, // FOCUS_BAND
	0x79: 30,  // ENERGYPOWDER → ENERGY_POWDER
	0x7A: 31,  // ENERGY_ROOT
	0x7B: 32,  // HEAL_POWDER
	0x7C: 33,  // REVIVAL_HERB
	0x7D: 204, // HARD_STONE
	0x7E: 197, // LUCKY_EGG
	0x83: 108, // STARDUST
	0x84: 109, // STAR_PIECE
	0x8A: 215, // CHARCOAL
	0x8B: 44,  // BERRY_JUICE
	0x8C: 198, // SCOPE_LENS
	0x8F: 199, // METAL_COAT
	0x90: 216, // DRAGON_FANG
	0x92: 200, // LEFTOVERS
	0x96: 138, // MYSTERYBERRY → LEPPA_BERRY
	0x97: 201, // DRAGON_SCALE
	0x9C: 45,  // SACRED_ASH
	0xA3: 202, // LIGHT_BALL
	0xA9: 93,  // SUN_STONE
	0xAA: 217, // POLKADOT_BOW → SILK_SCARF
	0xAC: 218, // UP_GRADE
	0xAD: 139, // BERRY → ORAN_BERRY
	0xAE: 142, // GOLD_BERRY → SITRUS_BERRY
}
