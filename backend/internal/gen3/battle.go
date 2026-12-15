package gen3

import (
	"encoding/binary"
	"slices"
)

// Battle is the battle on screen, for battle advice: who fights and with which moves.
type Battle struct {
	On     bool
	Wild   bool // BATTLE_TYPE_TRAINER clear, and not Birch's first battle (BATTLE_TYPE_FIRST_BATTLE: its Poochyena is not catchable)
	Static bool // a scripted encounter, not the area's grass: a legendary, Regi, roamer or Kyogre/Groudon flag, or any battle that ends in CB2_EndScriptedWildBattle (Kecleon, the Voltorb/Electrode balls, Sudowoodo)
	Link   bool // a link battle (Cable Club, invasions): On is false; its faints are not real (the party comes back)
	Mons   []BattleMon
}

// BattleMon is one battler present: not absent, HP above 0.
type BattleMon struct {
	Foe     bool
	Species uint16    // internal species id
	Types   [2]uint8  // type1, type2 (equal when single-typed)
	Moves   [4]uint16 // the player's battlers only; zeros for foes
	Shiny   bool      // personality (+0x48) against otId (+0x54)
	PID     uint32    // personality: the Nuzlocke catch block lets the area's own encounter through
}

// Equal says whether two reads show the same battle.
func (b Battle) Equal(o Battle) bool {
	return b.On == o.On && b.Wild == o.Wild && b.Static == o.Static && b.Link == o.Link && slices.Equal(b.Mons, o.Mons)
}

// Battle RAM from pret's .sym files (every R/S revision agrees): docs/superpowers/specs/
// 2026-12-12-battle-ram-notes.md. gBattlersCount, gBattlerPositions, gBattleMons and
// gAbsentBattlerFlags sit at the same offsets from gBattlersCount in both families, so one read.
type battleRAM struct {
	inBattle, mainFunc, typeFlags, count uint32
	choosing                             uint32   // HandleTurnActionSelectionState (ROM, same in every revision of a family)
	special                              uint32   // BATTLE_TYPE_ bits of battles that are not the Rookie's to be advised on
	scripted                             []uint32 // CB2_EndScriptedWildBattle|1: gMain.savedCallback of every scripted wild battle (BattleSetup_StartScriptedWildBattle and the legendaries')
}

var (
	// R/S: 1.0 and 1.1/1.2 put CB2_EndScriptedWildBattle in two places; each address is mid-function
	// in the other revision, so it can never be a callback there.
	rsBattleRAM = battleRAM{rsMain + 0x43D, 0x030042D4, rsBattleTypeFlags, 0x02024A68, 0x08012324, rsSpecial, []uint32{0x08081CED, 0x08081D0D}}
	eBattleRAM  = battleRAM{eMain + 0x439, 0x03005D04, eBattleTypeFlags, 0x0202406C, 0x0803BE74, eSpecial, []uint32{0x080B0B6D}}
)

const (
	battleLink    = 0x02
	battleTrainer = 0x08
	battleFirst   = 0x10 // BATTLE_TYPE_FIRST_BATTLE: Birch's Poochyena on Route 101
	// BATTLE_TYPE_ROAMER, KYOGRE_GROUDON, LEGENDARY, REGI: the same bits in pokeruby and pokeemerald.
	battleStatic = 0x400 | 0x1000 | 0x2000 | 0x4000

	// Wally's tutorial (both families); in Emerald also Battle Palace, Pyramid, the in-game partner
	// and recorded battles. R/S's flag set stops at 1<<14 (u16): the rest mean nothing there.
	rsSpecial = 0x200
	eSpecial  = 0x200 | 1<<17 | 1<<21 | 1<<22 | 1<<24

	battlersLen   = 0x1A5 // gBattlersCount through gAbsentBattlerFlags
	positionsAt   = 0x0A
	battleMonsAt  = 0x18
	absentAt      = 0x1A4
	battleMonSize = 0x58
)

// ReadBattle reads the battle through read(addr, n). ok false means "keep the last one": the game
// is in a battle but not at the player's choice of action (gBattleMons still holds the previous
// battle's data during the transition, and later turns re-read at each choice), or a read came
// back short. Out of a battle, and in link and special battles (not the Rookie's to be advised on),
// it is Battle{} and ok.
func ReadBattle(g Game, read func(addr, n uint32) []byte) (Battle, bool) {
	le := binary.LittleEndian
	a := rsBattleRAM
	if g == Emerald {
		a = eBattleRAM
	}
	b := read(a.inBattle, 1)
	if len(b) != 1 {
		return Battle{}, false
	}
	if b[0]&0x02 == 0 {
		return Battle{}, true
	}
	b = read(a.mainFunc, 4)
	if len(b) != 4 || le.Uint32(b) != a.choosing|1 {
		return Battle{}, false
	}
	b = read(a.typeFlags, 4)
	if len(b) != 4 {
		return Battle{}, false
	}
	flags := le.Uint32(b)
	if flags&battleLink != 0 {
		return Battle{Link: true}, true
	}
	if flags&a.special != 0 {
		return Battle{}, true
	}
	b = read(a.count, battlersLen)
	if len(b) != battlersLen {
		return Battle{}, false
	}
	main := uint32(rsMain)
	if g == Emerald {
		main = eMain
	}
	saved := read(main+8, 4) // gMain.savedCallback: where the battle returns to
	if len(saved) != 4 {
		return Battle{}, false
	}
	out := Battle{On: true, Wild: flags&(battleTrainer|battleFirst) == 0,
		Static: flags&battleStatic != 0 || slices.Contains(a.scripted, le.Uint32(saved))}
	for i := range min(int(b[0]), 4) {
		m := b[battleMonsAt+i*battleMonSize:][:battleMonSize]
		sp, hp := le.Uint16(m), le.Uint16(m[0x28:])
		if b[absentAt]&(1<<i) != 0 || sp == 0 || sp >= speciesCount || hp == 0 { // a Safari battle's player is species 0
			continue
		}
		bm := BattleMon{Foe: b[positionsAt+i]&1 == 1, Species: sp, Types: [2]uint8{m[0x21], m[0x22]},
			Shiny: shiny(le.Uint32(m[0x54:]), le.Uint32(m[0x48:])), PID: le.Uint32(m[0x48:])}
		if !bm.Foe {
			for j := range 4 {
				bm.Moves[j] = le.Uint16(m[0x0C+2*j:])
			}
		}
		out.Mons = append(out.Mons, bm)
	}
	return out, true
}

// TypeNames are the type names by id (9 is the unused ??? type).
var TypeNames = [...]string{"Normal", "Fighting", "Flying", "Poison", "Ground", "Rock", "Bug", "Ghost", "Steel", "???",
	"Fire", "Water", "Grass", "Electric", "Psychic", "Ice", "Dragon", "Dark"}

// Type ids (include/constants/pokemon.h): Mystery (9, "???") never matches.
const (
	TypeNormal uint8 = iota
	TypeFighting
	TypeFlying
	TypePoison
	TypeGround
	TypeRock
	TypeBug
	TypeGhost
	TypeSteel
	TypeMystery
	TypeFire
	TypeWater
	TypeGrass
	TypeElectric
	TypePsychic
	TypeIce
	TypeDragon
	TypeDark
)

// chart is gTypeEffectiveness without its Foresight split: attack, defend, ×10 (0, 5 or 20).
// Unlisted pairs are ×1. Checked against the ROM's table by TestChartROMs.
var chart = [][3]uint8{
	{TypeNormal, TypeRock, 5}, {TypeNormal, TypeSteel, 5},
	{TypeFire, TypeFire, 5}, {TypeFire, TypeWater, 5}, {TypeFire, TypeGrass, 20}, {TypeFire, TypeIce, 20},
	{TypeFire, TypeBug, 20}, {TypeFire, TypeRock, 5}, {TypeFire, TypeDragon, 5}, {TypeFire, TypeSteel, 20},
	{TypeWater, TypeFire, 20}, {TypeWater, TypeWater, 5}, {TypeWater, TypeGrass, 5}, {TypeWater, TypeGround, 20},
	{TypeWater, TypeRock, 20}, {TypeWater, TypeDragon, 5},
	{TypeElectric, TypeWater, 20}, {TypeElectric, TypeElectric, 5}, {TypeElectric, TypeGrass, 5},
	{TypeElectric, TypeGround, 0}, {TypeElectric, TypeFlying, 20}, {TypeElectric, TypeDragon, 5},
	{TypeGrass, TypeFire, 5}, {TypeGrass, TypeWater, 20}, {TypeGrass, TypeGrass, 5}, {TypeGrass, TypePoison, 5},
	{TypeGrass, TypeGround, 20}, {TypeGrass, TypeFlying, 5}, {TypeGrass, TypeBug, 5}, {TypeGrass, TypeRock, 20},
	{TypeGrass, TypeDragon, 5}, {TypeGrass, TypeSteel, 5},
	{TypeIce, TypeWater, 5}, {TypeIce, TypeGrass, 20}, {TypeIce, TypeIce, 5}, {TypeIce, TypeGround, 20},
	{TypeIce, TypeFlying, 20}, {TypeIce, TypeDragon, 20}, {TypeIce, TypeSteel, 5}, {TypeIce, TypeFire, 5},
	{TypeFighting, TypeNormal, 20}, {TypeFighting, TypeIce, 20}, {TypeFighting, TypePoison, 5},
	{TypeFighting, TypeFlying, 5}, {TypeFighting, TypePsychic, 5}, {TypeFighting, TypeBug, 5},
	{TypeFighting, TypeRock, 20}, {TypeFighting, TypeDark, 20}, {TypeFighting, TypeSteel, 20},
	{TypePoison, TypeGrass, 20}, {TypePoison, TypePoison, 5}, {TypePoison, TypeGround, 5}, {TypePoison, TypeRock, 5},
	{TypePoison, TypeGhost, 5}, {TypePoison, TypeSteel, 0},
	{TypeGround, TypeFire, 20}, {TypeGround, TypeElectric, 20}, {TypeGround, TypeGrass, 5}, {TypeGround, TypePoison, 20},
	{TypeGround, TypeFlying, 0}, {TypeGround, TypeBug, 5}, {TypeGround, TypeRock, 20}, {TypeGround, TypeSteel, 20},
	{TypeFlying, TypeElectric, 5}, {TypeFlying, TypeGrass, 20}, {TypeFlying, TypeFighting, 20}, {TypeFlying, TypeBug, 20},
	{TypeFlying, TypeRock, 5}, {TypeFlying, TypeSteel, 5},
	{TypePsychic, TypeFighting, 20}, {TypePsychic, TypePoison, 20}, {TypePsychic, TypePsychic, 5},
	{TypePsychic, TypeDark, 0}, {TypePsychic, TypeSteel, 5},
	{TypeBug, TypeFire, 5}, {TypeBug, TypeGrass, 20}, {TypeBug, TypeFighting, 5}, {TypeBug, TypePoison, 5},
	{TypeBug, TypeFlying, 5}, {TypeBug, TypePsychic, 20}, {TypeBug, TypeGhost, 5}, {TypeBug, TypeDark, 20},
	{TypeBug, TypeSteel, 5},
	{TypeRock, TypeFire, 20}, {TypeRock, TypeIce, 20}, {TypeRock, TypeFighting, 5}, {TypeRock, TypeGround, 5},
	{TypeRock, TypeFlying, 20}, {TypeRock, TypeBug, 20}, {TypeRock, TypeSteel, 5},
	{TypeGhost, TypeNormal, 0}, {TypeGhost, TypePsychic, 20}, {TypeGhost, TypeDark, 5}, {TypeGhost, TypeSteel, 5},
	{TypeGhost, TypeGhost, 20},
	{TypeDragon, TypeDragon, 20}, {TypeDragon, TypeSteel, 5},
	{TypeDark, TypeFighting, 5}, {TypeDark, TypePsychic, 20}, {TypeDark, TypeGhost, 20}, {TypeDark, TypeDark, 5},
	{TypeDark, TypeSteel, 5},
	{TypeSteel, TypeFire, 5}, {TypeSteel, TypeWater, 5}, {TypeSteel, TypeElectric, 5}, {TypeSteel, TypeIce, 20},
	{TypeSteel, TypeRock, 20}, {TypeSteel, TypeSteel, 5},
	// After TYPE_FORESIGHT: skipped against a target under Foresight, plain ×0 here.
	{TypeNormal, TypeGhost, 0}, {TypeFighting, TypeGhost, 0},
}

// Effect is how well a move of type attack works on a Pokémon of types defend: the product over
// both (type2 only when it differs), 0 to 4. ponytail: abilities (Levitate, Wonder Guard, Flash
// Fire, Thick Fat …) and Hidden Power's real type are ignored; add them when a Rookie is misled by one.
func Effect(attack uint8, defend [2]uint8) float64 {
	m := 1.0
	for i, d := range defend {
		if i == 1 && d == defend[0] {
			break
		}
		for _, c := range chart {
			if c[0] == attack && c[1] == d {
				m *= float64(c[2]) / 10
			}
		}
	}
	return m
}

// Move is one move's name and what battle advice needs of it (gBattleMoves).
type Move struct {
	Name  string
	Type  uint8
	Power uint8
}

// Names are a cartridge's species and move names (title-cased) and its moves' types and power, by
// internal id, for battle advice.
type Names struct {
	Species []string
	Moves   []Move
}

// ReadNames reads Names out of rom; ok is false for a revision gen3 does not know or a short ROM.
func ReadNames(rom []byte) (Names, bool) {
	r, ok := Identify(rom)
	if !ok {
		return Names{}, false
	}
	sp, mv, bm := int(r.speciesNames-romBase), int(r.moveNames-romBase), int(r.battleMoves-romBase)
	if sp+speciesCount*speciesLen > len(rom) || mv+moveCount*moveLen > len(rom) || bm+moveCount*12 > len(rom) {
		return Names{}, false
	}
	var n Names
	for i := range speciesCount {
		n.Species = append(n.Species, title(name(rom[sp+i*speciesLen:][:speciesLen])))
	}
	for i := range moveCount {
		b := rom[bm+i*12:]
		n.Moves = append(n.Moves, Move{title(name(rom[mv+i*moveLen:][:moveLen])), b[2], b[1]})
	}
	return n, true
}
