package gen3

import "encoding/binary"

// RAM the position read needs, from pret's .sym files (every R/S revision agrees).
const (
	rsMain, eMain     = 0x03001770, 0x030022C0 // gMain; callback2 at +4
	rsLock, eLock     = 0x030006A4, 0x03000F2C // sLockFieldControls: a script, a text box or the start menu
	rsAvatar, eAvatar = 0x0202E858, 0x02037590 // gPlayerAvatar (struct PlayerAvatar, same layout in both)
)

// PlayerAvatar flags and states (include/global.fieldmap.h, include/bike.h: the same in both families).
const (
	avatarMachBike   = 1 << 1
	avatarAcroBike   = 1 << 2
	avatarSurfing    = 1 << 3
	avatarUnderwater = 1 << 4
	avatarDash       = 1 << 7

	acroBunnyHop, acroSideJump, acroTurnJump = 3, 5, 6
	machTop                                  = 3 // bikeFrameCounter 2 + (2 >> 1): the Mach Bike's top speed
)

// Gait is how the player moves.
type Gait string

const (
	GaitWalk Gait = "walk"
	GaitRun  Gait = "run"  // running shoes
	GaitBike Gait = "bike" // either bike, normal speed
	GaitMach Gait = "mach" // the Mach Bike at top speed
	GaitJump Gait = "jump" // an Acro Bike hop, side jump or turn jump
	GaitSurf Gait = "surf"
	GaitDive Gait = "dive"
)

// Where is where the player stands and how, read every 250 ms while someone watches.
type Where struct {
	Group, Num int8
	// X, Y: the tile in map coordinates, SaveBlock1.pos. It follows the camera: in a scripted camera
	// pan (a cutscene) it is the camera's, and a ghost drifts for those seconds.
	X, Y   int16
	Gender uint8 // gPlayerAvatar.gender: 0 Brendan, 1 May
	OW     bool  // the overworld runs: not a battle, the bag, the party screen, the PC
	Free   bool  // OW, and no script, text box or start menu holds the player
	Gait   Gait
}

// ReadWhere reads where the player stands through read(addr, n): SaveBlock1's first 8 bytes (pos,
// map group and number; Emerald's through gSaveBlock1Ptr), gPlayerAvatar's first 12,
// gMain.callback2 and sLockFieldControls. ok is false only when Emerald's SaveBlock1 pointer is not
// set yet (boot) or moved during the read, or a read comes back short: before the overworld first runs the bytes are garbage,
// so the caller waits for OW once (worker.reportWhere).
func ReadWhere(r ROM, read func(addr, n uint32) []byte) (Where, bool) {
	le := binary.LittleEndian
	save1, main, lock, avatar := uint32(rsSave1), uint32(rsMain), uint32(rsLock), uint32(rsAvatar)
	if r.Game == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return Where{}, false
		}
		save1, main, lock, avatar = le.Uint32(p), eMain, eLock, eAvatar
		if !inEWRAM(save1, save1Len) {
			return Where{}, false
		}
	}
	var w Where
	b := read(save1, 8) // decoded before the next read: read may hand back memory it reuses
	if len(b) != 8 {
		return Where{}, false
	}
	w.X, w.Y = int16(le.Uint16(b)), int16(le.Uint16(b[2:]))
	w.Group, w.Num = int8(b[4]), int8(b[5])
	if b = read(avatar, 12); len(b) != 12 {
		return Where{}, false
	}
	w.Gender = b[7] & 1
	w.Gait = gaitOf(b[0], b[8], b[11])
	if b = read(main+4, 4); len(b) != 4 {
		return Where{}, false
	}
	w.OW = le.Uint32(b)&^1 == r.overworld
	if b = read(lock, 1); len(b) != 1 {
		return Where{}, false
	}
	w.Free = w.OW && b[0] == 0
	if r.Game == Emerald { // the save blocks moved meanwhile (they do on every map load): a torn read
		if b = read(eSave1, 4); len(b) != 4 || le.Uint32(b) != save1 {
			return Where{}, false
		}
	}
	return w, true
}

// gaitOf is the gait from gPlayerAvatar's flags, acroBikeState and bikeSpeed.
func gaitOf(flags, acro, speed uint8) Gait {
	switch {
	case flags&avatarUnderwater != 0:
		return GaitDive
	case flags&avatarSurfing != 0:
		return GaitSurf
	case flags&avatarAcroBike != 0 && (acro == acroBunnyHop || acro == acroSideJump || acro == acroTurnJump):
		return GaitJump
	case flags&avatarMachBike != 0 && speed >= machTop:
		return GaitMach
	case flags&(avatarMachBike|avatarAcroBike) != 0:
		return GaitBike
	case flags&avatarDash != 0:
		return GaitRun
	}
	return GaitWalk
}
