package gen3

import "encoding/binary"

// RAM the position read needs, from pret's .sym files (every R/S revision agrees).
const (
	rsMain, eMain                   = 0x03001770, 0x030022C0 // gMain; callback2 at +4
	rsLock, eLock                   = 0x030006A4, 0x03000F2C // sLockFieldControls: a script, a text box or the start menu
	rsAvatar, eAvatar               = 0x0202E858, 0x02037590 // gPlayerAvatar (struct PlayerAvatar, same layout in both)
	rsObjects, eObjects             = 0x030048A0, 0x02037350 // gObjectEvents, 0x24 bytes each; facingDirection is the low half of +0x18
	rsBattleOutcome, eBattleOutcome = 0x02024D26, 0x0202433A // gBattleOutcome (include/constants/battle.h)
)

// gBattleOutcome values (pret pokeemerald/pokeruby include/constants/battle.h).
const (
	BattleOutcomeWon       uint8 = 1
	BattleOutcomeLost      uint8 = 2
	BattleOutcomeDrew      uint8 = 3
	BattleOutcomeRan       uint8 = 4
	BattleOutcomeForfeited uint8 = 9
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
	X, Y          int16
	Gender        uint8 // gPlayerAvatar.gender: 0 Brendan, 1 May
	OW            bool  // the overworld runs: not a battle, the bag, the party screen, the PC
	Free          bool  // OW, and no script, text box or start menu holds the player
	Gait          Gait
	BattleOutcome uint8  // gBattleOutcome: 0 in progress, 1 won, 2 lost, 3 drew, 4 ran, 9 forfeited
	Hover         uint32 // ReadHover: the Pokémon under the cursor of a battle's party screen
	Facing        uint8  // 1 down, 2 up, 3 left, 4 right (DIR_*); 0 unknown
	Buddy         uint16 // WithBuddy: the Pokémon walking behind the player, by National Dex number; 0 for none
	Friendship    uint8  // and how it feels about them
	BuddyShiny    bool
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
	objects := uint32(rsObjects)
	if r.Game == Emerald {
		objects = eObjects
	}
	if id := uint32(b[5]); id < 16 { // the player's own of the map's 16 objects
		if o := read(objects+0x24*id+0x18, 1); len(o) == 1 && o[0]&15 <= 4 {
			w.Facing = o[0] & 15
		}
	}
	if b = read(main+4, 4); len(b) != 4 {
		return Where{}, false
	}
	w.OW = le.Uint32(b)&^1 == r.overworld
	if b = read(lock, 1); len(b) != 1 {
		return Where{}, false
	}
	w.Free = w.OW && b[0] == 0
	outcomeAddr := uint32(rsBattleOutcome)
	if r.Game == Emerald {
		outcomeAddr = eBattleOutcome
	}
	if b = read(outcomeAddr, 1); len(b) == 1 {
		w.BattleOutcome = b[0]
	}
	if !w.OW {
		w.Hover = ReadHover(r.Game, read)
	}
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

// RAM the camera read needs, from pret's .sym files (every R/S revision agrees).
const (
	rsCamera, eCamera = 0x03004880, 0x03005DD0 // gFieldCamera: curMovementOffsetX, Y (s32) at +0x10
	rsPan, ePan       = 0x03000598, 0x03000E28 // sHorizontalCameraPan, sVerticalCameraPan (s16 each)
	panY              = 32                     // sVerticalCameraPan at rest (InstallCameraPanAheadCallback)
)

// Camera is the map spot the picture shows. SaveBlock1.pos moves at the start of a step and the
// screen then scrolls over the step's frames (src/field_camera.c, CameraUpdate), so pos alone leads
// the picture by up to 15 px; DX, DY put it back.
type Camera struct {
	Group, Num int8
	X, Y       int16 // SaveBlock1.pos: the camera's tile, the one ME_X, ME_Y show at rest
	// DX, DY: how far right and down of pos's tile the picture is, in pixels: the step still to
	// scroll (-15..15), plus the pan of a screen shake.
	DX, DY int16
	// PopupW, PopupH: the map name popup's visible top-left rectangle in GBA pixels (0, 0 when none
	// shows), so the browser's ground layers clip behind the sign as it slides in and out.
	PopupW, PopupH uint8
}

// ReadCamera reads where the camera is now. The picture of the next frame shows this: the game
// writes the scroll registers in VBlank from what this frame computed (TestCameraFollowsPicture).
// ok is false off the overworld, while a start menu/dialogue/script locks field controls, or before
// Emerald's SaveBlock1 pointer is set. Unlike ReadWhere it has no torn-read check: it runs between
// two frames, in the console process.
func ReadCamera(r ROM, read func(addr, n uint32) []byte) (Camera, bool) {
	le := binary.LittleEndian
	save1, main, lock, cam, pan := uint32(rsSave1), uint32(rsMain), uint32(rsLock), uint32(rsCamera), uint32(rsPan)
	if r.Game == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return Camera{}, false
		}
		save1, main, lock, cam, pan = le.Uint32(p), eMain, eLock, eCamera, ePan
		if !inEWRAM(save1, save1Len) {
			return Camera{}, false
		}
	}
	if b := read(main+4, 4); len(b) != 4 || le.Uint32(b)&^1 != r.overworld {
		return Camera{}, false
	}
	if b := read(lock, 1); len(b) != 1 || b[0] != 0 {
		return Camera{}, false
	}
	var c Camera
	b := read(save1, 6)
	if len(b) != 6 {
		return Camera{}, false
	}
	c.X, c.Y, c.Group, c.Num = int16(le.Uint16(b)), int16(le.Uint16(b[2:])), int8(b[4]), int8(b[5])
	if b = read(cam+0x10, 8); len(b) != 8 {
		return Camera{}, false
	}
	c.DX, c.DY = behind(int32(le.Uint32(b))), behind(int32(le.Uint32(b[4:])))
	if b = read(pan, 4); len(b) != 4 {
		return Camera{}, false
	}
	c.DX += int16(le.Uint16(b))
	c.DY += int16(le.Uint16(b[2:])) - panY
	c.PopupW, c.PopupH = popupRect(r, read)
	return c, true
}

// behind is how far the picture is from pos's tile along one axis, from the camera's offset into
// the step (curMovementOffset, -15..15): pos moved a whole tile when the step began, the picture
// only cur pixels of it.
func behind(cur int32) int16 {
	switch {
	case cur > 0:
		return int16(cur - 16)
	case cur < 0:
		return int16(cur + 16)
	}
	return 0
}
