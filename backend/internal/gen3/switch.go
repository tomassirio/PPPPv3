package gen3

import (
	"encoding/binary"
	"slices"
)

// The battle's menus, read for the party bar on the page: which Pokémon the party screen's cursor is on
// (ReadHover), and sending one out by pressing the game's own buttons (Switcher).
//
// Addresses from pret's .sym files. Where R/S 1.0 and 1.1/1.2 differ both are listed: each is mid-function
// in the other revision, so it is never a callback there.
type menuRAM struct {
	main, inBattle, typeFlags uint32
	special                   uint32
	controllers, cursors      uint32   // gBattlerControllerFuncs (u32 each), gActionSelectionCursor (u8 each)
	action, moves             uint32   // HandleInputChooseAction, HandleInputChooseMove
	fade, tasks               uint32   // gPaletteFade, gTasks
	party, choose, popup      []uint32 // the party screen's main callback, its task while choosing, and with SHIFT / SUMMARY / CANCEL open
	why                       uint32   // what the screen was opened for (PARTY_ACTION_*)
}

const (
	whyUseItem = 3 // PARTY_ACTION_USE_ITEM

	keyA, keyB = 1 << 0, 1 << 1
	keyRight   = 1 << 4
	keyLeft    = 1 << 5
	keyUp      = 1 << 6
	keyDown    = 1 << 7

	taskLen, taskCount = 0x28, 16
	ePartyMenuSlot     = 0x0203CEC8 + 9 // gPartyMenu.slotId
	rsSprites          = 0x02020004     // gSprites: the cursor's sprite keeps the slot in data[0]
	spriteLen          = 0x44
)

var (
	rsMenuRAM = menuRAM{main: rsMain, inBattle: rsMain + 0x43D, typeFlags: rsBattleTypeFlags, special: rsSpecial,
		controllers: 0x03004330, cursors: 0x02024E60, action: 0x0802C098, moves: 0x0802C68C, fade: 0x0202F388, tasks: 0x03004B20,
		party:  []uint32{0x0806AEDC, 0x0806AEFC, 0x0806AEE0, 0x0806AF00},
		choose: []uint32{0x08095118, 0x08095138}, popup: []uint32{0x08095408, 0x08095428}, why: 0x02038473}
	eMenuRAM = menuRAM{main: eMain, inBattle: eMain + 0x439, typeFlags: eBattleTypeFlags, special: eSpecial,
		controllers: 0x03005D60, cursors: 0x020244AC, action: 0x08057588, moves: 0x08057BFC, fade: 0x02037FD4, tasks: 0x03005E00,
		party: []uint32{0x081B01B0}, choose: []uint32{0x081B1370}, popup: []uint32{0x081B3730}, why: 0x0203CEC8 + 11}
)

type menuKind uint8

const (
	menuNone   menuKind = iota // no battle, or one whose choices are not the player's own
	menuBusy                   // the battle runs or a screen fades: wait
	menuAction                 // FIGHT, BAG, POKéMON, RUN
	menuMoves                  // the moves
	menuParty                  // the party screen
	menuPopup                  // the party screen, with SHIFT / SUMMARY / CANCEL open on slot
)

type battleMenu struct {
	kind   menuKind
	cursor uint8 // menuAction: bit 0 right, bit 1 down
	slot   uint8 // menuParty, menuPopup: 0-5, or 7 on CANCEL
	why    uint8
}

func readMenu(g Game, read func(addr, n uint32) []byte) battleMenu {
	le := binary.LittleEndian
	a := rsMenuRAM
	if g == Emerald {
		a = eMenuRAM
	}
	b := read(a.inBattle, 1)
	if len(b) != 1 || b[0]&0x02 == 0 {
		return battleMenu{}
	}
	if b = read(a.typeFlags, 4); len(b) != 4 || le.Uint32(b)&(battleLink|a.special) != 0 {
		return battleMenu{}
	}
	busy := battleMenu{kind: menuBusy}
	if b = read(a.fade, 8); len(b) != 8 || b[7]&0x80 != 0 { // gPaletteFade.active
		return busy
	}
	if b = read(a.main+4, 4); len(b) != 4 {
		return busy
	}
	if !slices.Contains(a.party, le.Uint32(b)&^1) {
		if b = read(a.controllers, 16); len(b) != 16 {
			return busy
		}
		for i := range uint32(4) {
			switch le.Uint32(b[4*i:]) &^ 1 {
			case a.moves:
				return battleMenu{kind: menuMoves}
			case a.action:
				if c := read(a.cursors+i, 1); len(c) == 1 {
					return battleMenu{kind: menuAction, cursor: c[0]}
				}
			}
		}
		return busy
	}
	tasks := slices.Clone(read(a.tasks, taskCount*taskLen)) // read may hand back memory it reuses
	why := slices.Clone(read(a.why, 1))
	if len(tasks) != taskCount*taskLen || len(why) != 1 {
		return busy
	}
	for t := tasks; len(t) > 0; t = t[taskLen:] {
		m := battleMenu{why: why[0]}
		switch fn := le.Uint32(t) &^ 1; {
		case t[4] == 0: // isActive
			continue
		case slices.Contains(a.choose, fn):
			m.kind = menuParty
		case slices.Contains(a.popup, fn):
			m.kind = menuPopup
		default:
			continue
		}
		at := uint32(ePartyMenuSlot)
		if g != Emerald {
			at = rsSprites + uint32(t[8+2*3+1])*spriteLen + 0x2E // the task's data[3] >> 8: the cursor's sprite
		}
		if b = read(at, 1); len(b) != 1 {
			return busy
		}
		m.slot = b[0]
		return m
	}
	return busy
}

// slotPID is the personality in a slot of the live party as it lies in memory now: the party screen of
// a battle puts it in battle order while it is open.
func slotPID(g Game, slot uint8, read func(addr, n uint32) []byte) uint32 {
	at := uint32(rsParty + rsPartySkip)
	if g == Emerald {
		at = eParty + ePartySkip
	}
	if b := read(at+uint32(slot)*partyLen, 4); slot < 6 && len(b) == 4 {
		return binary.LittleEndian.Uint32(b)
	}
	return 0
}

// ReadHover is the personality of the Pokémon a battle's party screen has its cursor on; 0 for none.
func ReadHover(g Game, read func(addr, n uint32) []byte) uint32 {
	if m := readMenu(g, read); m.kind == menuParty || m.kind == menuPopup {
		return slotPID(g, m.slot, read)
	}
	return 0
}

// CanSwitch says whether pid may be sent out right now: the player is at one of the battle's menus, not
// using an item, and pid is in the party, awake enough to fight and not in the battle. Whether something holds the
// one in battle (Shadow Tag, Mean Look) the game itself says once asked.
func CanSwitch(g Game, read func(addr, n uint32) []byte, pid uint32) bool {
	m := readMenu(g, read)
	if m.kind < menuAction || (m.kind == menuParty || m.kind == menuPopup) && m.why == whyUseItem {
		return false
	}
	party, ok := ReadLiveParty(g, read)
	i := slices.IndexFunc(party, func(p Mon) bool { return p.Personality == pid })
	if !ok || i < 0 || party[i].Egg || party[i].HP == 0 {
		return false
	}
	v, ok := ReadBattleVitals(g, read)
	for j := 0; j < len(v.Mons); j += 2 { // the player's side
		if v.Mons[j].PID == pid && v.Mons[j].HP > 0 {
			return false
		}
	}
	return ok
}

const (
	tapFrames    = 2   // a button is down this long
	settleFrames = 6   // and up this long before the next look
	switchFrames = 900 // 15 s of game: whatever happened, the buttons are the player's again
)

// Switcher sends one Pokémon of the party out as the player would: from the battle's menu to POKéMON, down to
// it, SHIFT (or SEND OUT after a faint). It only presses buttons and looks before each one, so it can leave
// the game nowhere a player could not: when the screen is not what it expects, it stops there.
type Switcher struct {
	pid    uint32
	frames int
	key    uint16
	hold   int  // frames left of the tap and its settling
	party  bool // the party screen was seen
	opened bool // SHIFT / SUMMARY / CANCEL is open on pid because of us
	last   bool // the last tap: done once it is up
}

func NewSwitcher(pid uint32) *Switcher { return &Switcher{pid: pid, hold: settleFrames} }

// Step gives the buttons to hold for the next frame; done: the player has them back.
func (s *Switcher) Step(g Game, read func(addr, n uint32) []byte) (keys uint16, done bool) {
	if s.frames++; s.frames > switchFrames {
		return 0, true
	}
	if s.hold > 0 {
		if s.hold--; s.hold >= settleFrames {
			return s.key, false
		}
		return 0, false
	}
	if s.last {
		return 0, true
	}
	key := uint16(0)
	switch m := readMenu(g, read); m.kind {
	case menuNone:
		return 0, true
	case menuBusy:
		return 0, false
	case menuMoves:
		if s.party {
			return 0, true
		}
		key = keyB
	case menuAction:
		switch {
		case s.party: // back at the menu: the screen was left
			return 0, true
		case m.cursor&1 != 0:
			key = keyLeft
		case m.cursor&2 == 0:
			key = keyDown
		default:
			key = keyA
		}
	case menuParty:
		s.party = true
		switch {
		case m.why == whyUseItem:
			return 0, true
		case slotPID(g, m.slot, read) == s.pid:
			key, s.opened = keyA, true
		default:
			key, s.opened = keyDown, false // round and round, CANCEL and all
		}
	case menuPopup:
		s.party = true
		if key = keyB; s.opened {
			key, s.last = keyA, true // its first line: SHIFT or SEND OUT
		}
	}
	s.key, s.hold = key, tapFrames+settleFrames-1
	return key, false
}

// KeepOrder is cur in prev's order when both hold the same Pokémon: a battle's party screen shuffles the
// party while it is open, and puts it back.
func KeepOrder(prev, cur []Mon) []Mon {
	if len(prev) != len(cur) {
		return cur
	}
	out := make([]Mon, 0, len(cur))
	for _, p := range prev {
		i := slices.IndexFunc(cur, func(m Mon) bool { return m.Key() == p.Key() })
		if i < 0 {
			return cur
		}
		out = append(out, cur[i])
	}
	return out
}
