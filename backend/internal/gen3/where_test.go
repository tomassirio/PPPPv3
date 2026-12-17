package gen3

import (
	"encoding/binary"
	"testing"
)

// header is a ROM with only a GBA header: game code at 0xAC, version at 0xBC.
func header(code string, version byte) []byte {
	rom := make([]byte, 0xC0)
	copy(rom[0xAC:], code)
	rom[0xBC] = version
	return rom
}

func TestIdentify(t *testing.T) {
	for _, c := range []struct {
		code    string
		version byte
		want    Game
	}{
		{"AXVE", 0, Ruby}, {"AXVE", 2, Ruby}, {"AXPE", 1, Sapphire}, {"BPEE", 0, Emerald},
		{"BPEE", 1, ""}, // no Emerald 1.1
		{"BPRE", 0, ""}, // FireRed
	} {
		r, ok := Identify(header(c.code, c.version))
		if ok != (c.want != "") || r.Game != c.want {
			t.Errorf("%s%d = %q %v, want %q", c.code, c.version, r.Game, ok, c.want)
		}
	}
	if _, ok := Identify([]byte("short")); ok {
		t.Error("a 5-byte ROM identified")
	}
	r1, _ := Identify(header("AXVE", 1))
	r2, _ := Identify(header("AXVE", 2))
	if r1 != r2 || r1.overworld != 0x080543C4 {
		t.Errorf("Ruby 1.1 and 1.2 share pret's rev1 symbols: %+v %+v", r1, r2)
	}
}

func TestReadWhere(t *testing.T) {
	for _, c := range []struct {
		code               string
		g                  Game
		main, lock, avatar uint32
		overworld          uint32
	}{
		{"AXVE", Ruby, rsMain, rsLock, rsAvatar, 0x080543A4},
		{"AXPE", Sapphire, rsMain, rsLock, rsAvatar, 0x080543A8},
		{"BPEE", Emerald, eMain, eLock, eAvatar, 0x08085E5C},
	} {
		r, _ := Identify(header(c.code, 0))
		m, b1, _ := game(c.g) // standing on map 0.9
		binary.LittleEndian.PutUint16(b1, 12)
		binary.LittleEndian.PutUint16(b1[2:], 0xFFFF) // y -1: just across a map seam
		avatar := make([]byte, 12)
		avatar[0], avatar[7] = 1<<7, 1 // running shoes; May
		cb2 := binary.LittleEndian.AppendUint32(nil, c.overworld|1)
		lock := []byte{0}
		m[c.avatar], m[c.main+4], m[c.lock] = avatar, cb2, lock

		w, ok := ReadWhere(r, m.read)
		want := Where{Group: 0, Num: 9, X: 12, Y: -1, Gender: 1, OW: true, Free: true, Gait: GaitRun}
		if !ok || w != want {
			t.Fatalf("%s: %+v %v, want %+v", c.g, w, ok, want)
		}
		lock[0] = 1 // a script or the start menu holds the player
		if w, _ := ReadWhere(r, m.read); !w.OW || w.Free {
			t.Fatalf("%s held: %+v", c.g, w)
		}
		binary.LittleEndian.PutUint32(cb2, 0x08000001) // a battle: another callback
		lock[0] = 0
		if w, _ := ReadWhere(r, m.read); w.OW || w.Free || w.X != 12 {
			t.Fatalf("%s in battle: %+v", c.g, w)
		}
		short := func(addr, n uint32) []byte { // the core gave back nothing for the avatar
			if addr == c.avatar {
				return nil
			}
			return m.read(addr, n)
		}
		if _, ok := ReadWhere(r, short); ok {
			t.Fatalf("%s: a short avatar read is ok", c.g)
		}
	}
	r, _ := Identify(header("BPEE", 0))
	m, _, _ := game(Emerald)
	reads := 0
	torn := func(addr, n uint32) []byte { // the blocks move between the first and the last read
		if addr == eSave1 {
			if reads++; reads > 1 {
				return binary.LittleEndian.AppendUint32(nil, 0x02001000)
			}
		}
		return m.read(addr, n)
	}
	if _, ok := ReadWhere(r, m.read); !ok {
		t.Fatal("Emerald: not ok")
	}
	if _, ok := ReadWhere(r, torn); ok {
		t.Fatal("Emerald: a torn read is ok")
	}
	if _, ok := ReadWhere(ROM{Game: Emerald}, memory{}.read); ok {
		t.Fatal("Emerald with null save pointers read as a game")
	}
}

func TestGait(t *testing.T) {
	const machBike, acroBike, surfing, underwater, dash = 1 << 1, 1 << 2, 1 << 3, 1 << 4, 1 << 7
	for _, c := range []struct {
		name               string
		flags, acro, speed uint8
		want               Gait
	}{
		{"on foot", 1, 0, 0, GaitWalk},
		{"running shoes", 1 | dash, 0, 0, GaitRun},
		{"Mach Bike, getting going", machBike, 0, 1, GaitBike},
		{"Mach Bike, top speed", machBike, 0, 3, GaitMach},
		{"Acro Bike", acroBike, 0, 1, GaitBike},
		{"Acro Bike wheelie, moving", acroBike, 4, 1, GaitBike},
		{"Acro Bike bunny hop", acroBike, 3, 0, GaitJump},
		{"Acro Bike side jump", acroBike, 5, 0, GaitJump},
		{"Acro Bike turn jump", acroBike, 6, 0, GaitJump},
		{"Mach Bike, a stale Acro state", machBike, 3, 1, GaitBike},
		{"surfing", surfing, 0, 0, GaitSurf},
		{"diving", underwater, 0, 0, GaitDive},
		{"diving with the surf bit", surfing | underwater, 0, 0, GaitDive},
	} {
		if got := gaitOf(c.flags, c.acro, c.speed); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestReadCamera(t *testing.T) {
	for _, c := range []struct {
		code                        string
		g                           Game
		main, lock, cam, pan, tasks uint32
		overworld                   uint32
		popW, popH                  uint8
	}{
		{"AXVE", Ruby, rsMain, rsLock, rsCamera, rsPan, rsTasks, 0x080543A4, 112, 32},
		{"BPEE", Emerald, eMain, eLock, eCamera, ePan, eTasks, 0x08085E5C, 96, 40},
	} {
		r, _ := Identify(header(c.code, 0))
		m, b1, _ := game(c.g) // map 0.9
		binary.LittleEndian.PutUint16(b1, 12)
		binary.LittleEndian.PutUint16(b1[2:], 7)
		cb2 := binary.LittleEndian.AppendUint32(nil, c.overworld|1)
		lock := []byte{0}
		cur := make([]byte, 8)
		binary.LittleEndian.PutUint32(cur, 3)              // 3 px into a step right: pos already moved
		binary.LittleEndian.PutUint32(cur[4:], ^uint32(4)) // -5: 5 px into a step up
		pan := []byte{2, 0, 32 - 1, 0}                     // a shake: 2 right, 1 up
		m[c.main+4], m[c.lock], m[c.cam+0x10], m[c.pan] = cb2, lock, cur, pan

		got, ok := ReadCamera(r, m.read)
		if want := (Camera{Group: 0, Num: 9, X: 12, Y: 7, DX: -13 + 2, DY: 11 - 1}); !ok || got != want {
			t.Fatalf("%s: %+v %v, want %+v", c.g, got, ok, want)
		}
		// Map name popup sliding in, waiting, and hidden in gTasks.
		tasks := make([]byte, numTasks*taskSize)
		m[c.tasks] = tasks
		setPopup := func(active byte, st, yOff int16) {
			tk := tasks[2*taskSize:]
			binary.LittleEndian.PutUint32(tk, popupTask[c.overworld]|1)
			tk[4] = active
			binary.LittleEndian.PutUint16(tk[8:], uint16(st))
			binary.LittleEndian.PutUint16(tk[12:], uint16(yOff))
		}
		setPopup(1, 0, 10) // sliding in: 10 px scrolled up off top
		if got, ok := ReadCamera(r, m.read); !ok || got.PopupW != c.popW || got.PopupH != c.popH-10 {
			t.Fatalf("%s slide-in: popup (%d, %d), want (%d, %d)", c.g, got.PopupW, got.PopupH, c.popW, c.popH-10)
		}
		setPopup(1, 1, 0) // fully on screen
		if got, ok := ReadCamera(r, m.read); !ok || got.PopupW != c.popW || got.PopupH != c.popH {
			t.Fatalf("%s wait: popup (%d, %d), want (%d, %d)", c.g, got.PopupW, got.PopupH, c.popW, c.popH)
		}
		setPopup(1, 2, int16(c.popH)) // slid completely offscreen
		if got, ok := ReadCamera(r, m.read); !ok || got.PopupW != 0 || got.PopupH != 0 {
			t.Fatalf("%s offscreen: popup (%d, %d), want (0, 0)", c.g, got.PopupW, got.PopupH)
		}
		setPopup(1, 6, 0) // STATE_PRINT: not printed yet
		if got, ok := ReadCamera(r, m.read); !ok || got.PopupW != 0 || got.PopupH != 0 {
			t.Fatalf("%s state 6: popup (%d, %d), want (0, 0)", c.g, got.PopupW, got.PopupH)
		}
		setPopup(0, 1, 0) // inactive task
		if got, ok := ReadCamera(r, m.read); !ok || got.PopupW != 0 || got.PopupH != 0 {
			t.Fatalf("%s inactive: popup (%d, %d), want (0, 0)", c.g, got.PopupW, got.PopupH)
		}

		lock[0] = 1 // start menu, save prompt, or dialogue box
		if _, ok := ReadCamera(r, m.read); ok {
			t.Fatalf("%s: a camera while field controls are locked", c.g)
		}
		lock[0] = 0
		binary.LittleEndian.PutUint32(cb2, 0x08000001) // a battle
		if _, ok := ReadCamera(r, m.read); ok {
			t.Fatalf("%s: a camera in battle", c.g)
		}
	}
	if _, ok := ReadCamera(ROM{Game: Emerald}, memory{}.read); ok {
		t.Fatal("Emerald with a null save pointer has a camera")
	}
}
