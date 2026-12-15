package gen3

import (
	"encoding/binary"
	"strings"
)

// The zone sign (docs/superpowers/specs/2026-12-15-zone-sign-design.md): while the map name popup
// shows on a town or route of a held, uncontested zone, its name is drawn in the holder's colour
// and, on Emerald's wooden sign, "HELD BY MAGMA" / "HELD BY AQUA" goes under it.
//
// The popup (pret src/map_name_popup.c) is a task: Task_MapNamePopup (R/S) or
// Task_MapNamePopUpWindow (Emerald) in gTasks, its state in data[0]. Its window sits on BG0 at
// tilemap (1,1): R/S a standard window 12×2 tiles inside (Menu_DrawStdWindowFrame(0, 0, 13, 3),
// one 16 px line of text), Emerald 10×3 tiles (AddMapNamePopUpWindow: 80×24 px, the name printed
// in FONT_NARROW at y 3, its rows 6–15, which leaves 17–23 for a small second line). The name's
// pixels are colour 2 (the font's foreground; 3 is its shadow) of the window's palette. Signer
// moves them to a colour no pixel of the window or its frame uses and sets that colour in
// gPlttBufferUnfaded (and Faded, with no fade running), so nothing else on screen changes.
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

// signTo is each look's colour on the sign (R, G, B, 0–31): brighter than the tint's, to read on
// wood or a white window.
var signTo = map[string][3]int{"magma": {31, 7, 4}, "aqua": {6, 16, 31}}

// Signer keeps one console's sign colour between frames: which palette slot it took and the
// colour that was there, so it goes back once the popup is gone.
type Signer struct {
	slot      uint32 // gPlttBufferUnfaded offset of the colour taken; 0 when none
	base, out uint16
}

// Step is the writes that colour the popup for looks (zone id → "magma"/"aqua") where the game
// stands now; run it between two frames, after Tinter.Step. Each frame it checks the window again:
// the game prints the name, then copies it to VRAM a frame later, and a second popup prints anew.
func (s *Signer) Step(r ROM, read func(addr, n uint32) []byte, looks map[string]string) []Write {
	if len(looks) == 0 && s.slot == 0 {
		return nil
	}
	ws, ok := s.draw(r, read, looks)
	if !ok && s.slot != 0 { // no coloured popup now: the colour taken goes back
		unfaded, faded := buffers(r)
		if c := read(unfaded+s.slot, 2); len(c) == 2 && binary.LittleEndian.Uint16(c) == s.out {
			ws = append(ws, Write{unfaded + s.slot, le16(s.base)})
			if f := read(faded+s.slot, 2); len(f) == 2 && binary.LittleEndian.Uint16(f) == s.out {
				ws = append(ws, Write{faded + s.slot, le16(s.base)})
			}
		}
		s.slot = 0
	}
	return ws
}

// draw is the writes for a popup of a held zone on screen now; ok is false when there is none.
func (s *Signer) draw(r ROM, read func(addr, n uint32) []byte, looks map[string]string) ([]Write, bool) {
	le := binary.LittleEndian
	look, ok := signLook(r, read, looks)
	if !ok {
		return nil, false
	}
	fn, tasks, w, h := popupTask[r.overworld], uint32(rsTasks), 12, 2
	if r.Game == Emerald {
		tasks, w, h = eTasks, 10, 3
	}
	if fn == 0 {
		return nil, false
	}
	all := read(tasks, numTasks*taskSize)
	if len(all) != numTasks*taskSize {
		return nil, false
	}
	shown := false
	for i := range numTasks {
		t := all[i*taskSize:]
		if le.Uint32(t)&^1 == fn && t[4] == 1 {
			st := int16(le.Uint16(t[8:]))
			shown = st >= 0 && st <= 2 // sliding in, waiting, sliding out: printed (Emerald's 6 has not printed yet)
		}
	}
	if !shown {
		return nil, false
	}
	cnt := read(bg0cnt, 2)
	if len(cnt) != 2 {
		return nil, false
	}
	c := le.Uint16(cnt)
	char, screen := 0x06000000+uint32(c>>2&3)*0x4000, 0x06000000+uint32(c>>8&31)*0x800
	// The window with its frame: tilemap (0,0) to (w+1,h+1), 32 entries a row.
	rows := make([][]byte, h+2)
	for y := range rows {
		if rows[y] = read(screen+uint32(y*32*2), uint32((w+2)*2)); len(rows[y]) != (w+2)*2 {
			return nil, false
		}
	}
	entry := func(x, y int) uint16 { return le.Uint16(rows[y][x*2:]) }
	pal := uint32(entry(1, 1) >> 12)
	// A window's tiles are its own, one per cell: an interior of blank or repeated tiles is no
	// popup (its window not put yet, or erased), and those tiles are shared with the rest of BG0.
	seen := map[uint16]bool{}
	for y := 1; y <= h; y++ {
		for x := 1; x <= w; x++ {
			t := entry(x, y) & 0x3FF
			if t == 0 || seen[t] {
				return nil, false
			}
			seen[t] = true
		}
	}
	used := [16]bool{}
	tiles := make([][]byte, w*h) // the window's tiles, row by row
	for y := range h + 2 {
		for x := range w + 2 {
			e := entry(x, y)
			inside := x >= 1 && x <= w && y >= 1 && y <= h
			if uint32(e>>12) != pal {
				if inside {
					return nil, false // not the popup's window (another one over it)
				}
				continue // a frame in its own palette (R/S: 14, the text 15)
			}
			b := read(char+uint32(e&0x3FF)*32, 32)
			if len(b) != 32 {
				return nil, false
			}
			if inside {
				tiles[(y-1)*w+x-1] = b
			}
			for _, v := range b {
				used[v&15], used[v>>4] = true, true
			}
		}
	}
	// The colour: the one taken already when it is still free of the window's pixels, else the
	// highest one nothing in the window or its frame uses.
	idx := -1
	if s.slot != 0 && s.slot/palBytes == pal {
		idx = int(s.slot % palBytes / 2)
	}
	if idx < 0 {
		for i := 15; i > textShadow; i-- {
			if !used[i] {
				idx = i
				break
			}
		}
	}
	if idx < 0 {
		return nil, false
	}
	var ws []Write
	// The pixels: the name's foreground to idx, and on Emerald the second line under it.
	get := func(x, y int) byte {
		b := tiles[(y/8)*w+x/8][(y%8)*4+(x%8)/2]
		if x%2 == 1 {
			return b >> 4
		}
		return b & 15
	}
	want := make([][]byte, len(tiles))
	for i, t := range tiles {
		want[i] = append([]byte(nil), t...)
	}
	set := func(x, y int, v byte) {
		if x < 0 || y < 0 || x >= w*8 || y >= h*8 {
			return
		}
		tile, i := want[(y/8)*w+x/8], (y%8)*4+(x%8)/2
		if x%2 == 1 {
			tile[i] = tile[i]&0x0F | v<<4
		} else {
			tile[i] = tile[i]&0xF0 | v
		}
	}
	for y := range h * 8 {
		for x := range w * 8 {
			if get(x, y) == textFg {
				set(x, y, byte(idx))
			}
		}
	}
	if r.Game == Emerald {
		line := "HELD BY " + strings.ToUpper(look)
		x0 := (w*8 - smallWidth(line)) / 2
		for _, sh := range []bool{true, false} { // shadow first, the letters over it
			x := x0
			for _, ch := range line {
				g := smallFont[ch]
				for gy, row := range g {
					for gx, on := range row {
						if on != '#' {
							continue
						}
						if sh {
							set(x+gx+1, signRow+gy, textShadow)
							set(x+gx, signRow+gy+1, textShadow)
							set(x+gx+1, signRow+gy+1, textShadow)
						} else {
							set(x+gx, signRow+gy, byte(idx))
						}
					}
				}
				x += len(g[0]) + 1
			}
		}
	}
	for y := range h {
		for x := range w {
			i := y*w + x
			if string(want[i]) != string(tiles[i]) {
				e := entry(x+1, y+1)
				ws = append(ws, Write{char + uint32(e&0x3FF)*32, want[i]})
			}
		}
	}
	// The colour in the window's palette.
	slot := pal*palBytes + uint32(idx)*2
	col := signColour(look)
	unfaded, faded := buffers(r)
	u, f := read(unfaded+pal*palBytes, palBytes), read(faded+pal*palBytes, palBytes)
	if len(u) != palBytes || len(f) != palBytes {
		return nil, false
	}
	cur := le.Uint16(u[idx*2:])
	if cur != col && (s.slot != slot || cur != s.out) {
		s.base = cur // the game's own colour there (a new popup loads its palette again), not ours of another look
	}
	s.slot, s.out = slot, col
	if cur != col {
		if string(u) == string(f) { // no fade running: the screen shows it at once
			ws = append(ws, Write{faded + slot, le16(col)})
		}
		ws = append(ws, Write{unfaded + slot, le16(col)})
	}
	return ws, true
}

// signRow is the second line's top row in Emerald's window: under the name (rows 6–15), its
// shadow on row 22 of 24.
const signRow = 17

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

func signColour(look string) uint16 {
	c := signTo[look]
	return uint16(c[0] | c[1]<<5 | c[2]<<10)
}

func le16(v uint16) []byte { return binary.LittleEndian.AppendUint16(nil, v) }

// smallFont is the second line's letters, 5 rows high: only those "HELD BY MAGMA" and
// "HELD BY AQUA" need.
var smallFont = map[rune][]string{
	'A': {".#.", "#.#", "###", "#.#", "#.#"},
	'B': {"##.", "#.#", "##.", "#.#", "##."},
	'D': {"##.", "#.#", "#.#", "#.#", "##."},
	'E': {"###", "#..", "##.", "#..", "###"},
	'G': {".##", "#..", "#.#", "#.#", ".##"},
	'H': {"#.#", "#.#", "###", "#.#", "#.#"},
	'L': {"#..", "#..", "#..", "#..", "###"},
	'M': {"#...#", "##.##", "#.#.#", "#...#", "#...#"},
	'Q': {".#.", "#.#", "#.#", "##.", ".##"},
	'U': {"#.#", "#.#", "#.#", "#.#", "###"},
	'Y': {"#.#", "#.#", ".#.", ".#.", ".#."},
	' ': {".", ".", ".", ".", "."},
}

// smallWidth is line's width in pixels with smallFont: each letter and a pixel after it, the
// last one's taken by its shadow.
func smallWidth(line string) int {
	n := 0
	for _, ch := range line {
		n += len(smallFont[ch][0]) + 1
	}
	return n
}
