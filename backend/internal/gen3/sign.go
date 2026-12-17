package gen3

import "encoding/binary"

// The zone sign (docs/superpowers/specs/2026-12-15-zone-sign-design.md): while the map name popup
// shows on a town or route of a held, uncontested zone, its panel (Emerald's wooden sign, the R/S
// window and frame) is stained toward the holder's colour. The letters stay the game's own.
//
// The popup (pret src/map_name_popup.c) is a task: Task_MapNamePopup (R/S) or
// Task_MapNamePopUpWindow (Emerald) in gTasks, its state in data[0]. Its window sits on BG0 at
// tilemap (1,1): R/S a standard window 12×2 tiles inside (Menu_DrawStdWindowFrame(0, 0, 13, 3); the
// frame in palette 14, the text in 15), Emerald 10×3 tiles with its frame (AddMapNamePopUpWindow,
// LoadMapNamePopUpWindowBg: palette 14, the theme's). The name's pixels are colours 2 and 3 (the
// font's foreground and shadow) of the window's palette: those, and colour 0, are never changed.
// Signer blends the rest of the window's palettes in gPlttBufferUnfaded (and Faded, with no fade
// running), only while no tile of BG0 outside the popup uses them, and puts them back after.
//
// Addresses from pret's .sym files: gTasks (R/S 0x03004B20 in every revision, Emerald 0x03005E00),
// the task functions by revision (pokeruby.sym / pokesapphire.sym 0x080A2FF4, the _rev1 and _rev2
// files 0x080A3014, pokeemerald.sym 0x080D487C), keyed here by CB2_Overworld, which tells the
// revisions apart the same way.
const (
	rsTasks, eTasks = 0x03004B20, 0x03005E00
	taskSize        = 40 // struct Task: func, isActive, prev, next, priority, data[16]
	numTasks        = 16
	bg0cnt          = 0x04000008
	textFg          = 2
	textShadow      = 3
)

var popupTask = map[uint32]uint32{
	0x080543A4: 0x080A2FF4, // Ruby 1.0
	0x080543A8: 0x080A2FF4, // Sapphire 1.0
	0x080543C4: 0x080A3014, // Ruby 1.1, 1.2
	0x080543C8: 0x080A3014, // Sapphire 1.1, 1.2
	0x08085E5C: 0x080D487C, // Emerald
}

// signTo is each look's stain (R, G, B, 0–31: the site's --magma #e85d3f and --aqua #38b6ff) and
// signWeight how much of it goes in, out of 20 (9/20: 45%), enough to read as a red or blue sign
// with the wood's grain still there.
var signTo = map[string][3]int{"magma": {29, 11, 7}, "aqua": {7, 22, 31}}

// signTone is how aqua is laid on instead: the wood's orange blended toward blue only greyed it, so
// each shade first takes aqua's colour at its own lightness (the grain kept), then 16/20 of that.
const signTone = 16

const signWeight = 9

// Signer keeps one console's stained palettes between frames: the game's own colours (base) and
// what Step wrote (out), per palette, so they go back once the popup is gone.
type Signer struct {
	pals map[uint32]*[2][palBytes]byte // palette number → {base, out}
}

// Step is the writes that stain the popup's panel for looks (zone id → "magma"/"aqua") where the
// game stands now; run it between two frames, after Tinter.Step.
func (s *Signer) Step(r ROM, read func(addr, n uint32) []byte, looks map[string]string) []Write {
	if len(looks) == 0 && len(s.pals) == 0 {
		return nil
	}
	unfaded, faded := buffers(r)
	want, look := s.window(r, read, looks)
	var ws []Write
	for p, bo := range s.pals { // ours, no popup to stain now: the game's own back
		if _, ok := want[p]; ok {
			continue
		}
		at := p * palBytes
		if u := read(unfaded+at, palBytes); string(u) == string(bo[1][:]) {
			ws = append(ws, Write{unfaded + at, bo[0][:]})
			if f := read(faded+at, palBytes); string(f) == string(bo[1][:]) {
				ws = append(ws, Write{faded + at, bo[0][:]})
			}
		}
		delete(s.pals, p)
	}
	for p, keep := range want {
		at := p * palBytes
		u, f := read(unfaded+at, palBytes), read(faded+at, palBytes)
		if len(u) != palBytes || len(f) != palBytes {
			continue
		}
		bo := s.pals[p]
		if bo == nil {
			bo = new([2][palBytes]byte)
			if s.pals == nil {
				s.pals = map[uint32]*[2][palBytes]byte{}
			}
			s.pals[p] = bo
		} else if string(u) == string(bo[1][:]) {
			continue // stained already
		}
		copy(bo[0][:], u) // the game's colours: first sight, or a new popup loaded them again
		bo[1] = stain(bo[0], look, keep)
		if string(u) == string(f) { // no fade running: the screen shows it at once
			ws = append(ws, Write{faded + at, bo[1][:]})
		}
		ws = append(ws, Write{unfaded + at, bo[1][:]})
	}
	return ws
}

// window is the palettes to stain now (palette number → colours to leave alone, as bits) and the
// look; none without a popup of a held zone on screen, or while another window uses its palettes.
func (s *Signer) window(r ROM, read func(addr, n uint32) []byte, looks map[string]string) (map[uint32]uint16, string) {
	le := binary.LittleEndian
	look, ok := signLook(r, read, looks)
	fn, tasks, w, h := popupTask[r.overworld], uint32(rsTasks), 12, 2
	if r.Game == Emerald {
		tasks, w, h = eTasks, 10, 3
	}
	if !ok || fn == 0 {
		return nil, ""
	}
	all := read(tasks, numTasks*taskSize)
	if len(all) != numTasks*taskSize {
		return nil, ""
	}
	shown := false
	for i := range numTasks {
		t := all[i*taskSize:]
		if le.Uint32(t)&^1 == fn && t[4] == 1 {
			st := int16(le.Uint16(t[8:]))
			shown = st >= 0 && st <= 2 // sliding in, waiting, sliding out: printed (Emerald's 6 has not printed yet)
		}
	}
	cnt := read(bg0cnt, 2)
	if !shown || len(cnt) != 2 {
		return nil, ""
	}
	tilemap := read(0x06000000+uint32(le.Uint16(cnt)>>8&31)*0x800, 32*32*2)
	if len(tilemap) != 32*32*2 {
		return nil, ""
	}
	entry := func(x, y int) uint16 { return le.Uint16(tilemap[(y*32+x)*2:]) }
	// A window's tiles are its own, one per cell: an interior of blank or repeated tiles is no
	// popup (its window not put yet, or erased).
	text := uint32(entry(1, 1) >> 12)
	seen := map[uint16]bool{}
	for y := 1; y <= h; y++ {
		for x := 1; x <= w; x++ {
			e := entry(x, y)
			if e&0x3FF == 0 || seen[e&0x3FF] || uint32(e>>12) != text {
				return nil, ""
			}
			seen[e&0x3FF] = true
		}
	}
	want := map[uint32]uint16{uint32(entry(0, 0) >> 12): 1} // the frame: all but colour 0
	want[text] = 1 | 1<<textFg | 1<<textShadow              // the panel: the letters stay (Emerald's frame shares it)
	for y := range 32 {
		for x := range 32 {
			e := entry(x, y)
			if x <= w+1 && y <= h+1 || e&0x3FF == 0 {
				continue
			}
			if _, ok := want[uint32(e>>12)]; ok {
				return nil, "" // another window on screen in the popup's palette: leave it be
			}
		}
	}
	return want, look
}

// stain is base blended toward look's colour, the colours whose bits are in keep left as they are.
func stain(base [palBytes]byte, look string, keep uint16) [palBytes]byte {
	to, out := signTo[look], base
	for i := range 16 {
		if keep&(1<<i) != 0 {
			continue
		}
		c := binary.LittleEndian.Uint16(base[i*2:])
		ch := [3]int{int(c & 31), int(c >> 5 & 31), int(c >> 10 & 31)}
		if look == "aqua" {
			// lightness ×100 (Rec. 601 weights) of the shade and of aqua
			l, lt := 30*ch[0]+59*ch[1]+11*ch[2], 30*to[0]+59*to[1]+11*to[2]
			for k := range ch {
				ch[k] += (min(31, to[k]*l/lt) - ch[k]) * signTone / 20
			}
		} else {
			for k := range ch {
				ch[k] += (to[k] - ch[k]) * signWeight / 20
			}
		}
		binary.LittleEndian.PutUint16(out[i*2:], uint16(ch[0]|ch[1]<<5|ch[2]<<10))
	}
	return out
}

// signLook is the look of the zone the overworld stands in, on a town or route; ok is false
// elsewhere (indoors, caves, battles, menus) or with no look.
func signLook(r ROM, read func(addr, n uint32) []byte, looks map[string]string) (string, bool) {
	le := binary.LittleEndian
	save1, main := uint32(rsSave1), uint32(rsMain)
	if r.Game == Emerald {
		p := read(eSave1, 4)
		if len(p) != 4 {
			return "", false
		}
		save1, main = le.Uint32(p), eMain
		if !inEWRAM(save1, 8) {
			return "", false
		}
	}
	if b := read(main+4, 4); len(b) != 4 || le.Uint32(b)&^1 != r.overworld {
		return "", false
	}
	m := read(save1+4, 2)
	if len(m) != 2 {
		return "", false
	}
	group, num := int8(m[0]), int8(m[1])
	if group != 0 || num < 0 || num >= outdoorMaps {
		return "", false
	}
	zone, ok := ZoneOf(r.Game, group, num)
	if !ok {
		return "", false
	}
	look := looks[zone]
	_, ok = signTo[look]
	return look, ok
}

func buffers(r ROM) (unfaded, faded uint32) {
	if r.Game == Emerald {
		return eUnfaded, eFaded
	}
	return rsUnfaded, rsFaded
}

// popupRect is the map name popup's visible top-left rectangle in GBA pixels (0, 0 when no popup is
// shown). Both families keep the popup's state in data[0] (0..2 = slide in, wait, slide out) and
// its BG0VOFS scroll in data[2]: Emerald 96×40 (POPUP_OFFSCREEN_Y 40), R/S 112×32 (offscreen 32).
func popupRect(r ROM, read func(addr, n uint32) []byte) (uint8, uint8) {
	fn := popupTask[r.overworld]
	if fn == 0 {
		return 0, 0
	}
	tasks, fullW, fullH := uint32(rsTasks), 112, 32
	if r.Game == Emerald {
		tasks, fullW, fullH = eTasks, 96, 40
	}
	all := read(tasks, numTasks*taskSize)
	if len(all) != numTasks*taskSize {
		return 0, 0
	}
	le := binary.LittleEndian
	for i := range numTasks {
		t := all[i*taskSize:]
		if le.Uint32(t)&^1 == fn && t[4] == 1 {
			st := int16(le.Uint16(t[8:]))
			if st < 0 || st > 2 {
				return 0, 0
			}
			vis := fullH - int(int16(le.Uint16(t[12:])))
			if vis <= 0 {
				return 0, 0
			}
			if vis > fullH {
				vis = fullH
			}
			return uint8(fullW), uint8(vis)
		}
	}
	return 0, 0
}
