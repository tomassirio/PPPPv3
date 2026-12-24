package gen3

import (
	"cmp"
	"encoding/binary"
	"image"
	"image/color"
	"slices"
	"strings"
)

// The Pokédex's reads from the ROM: each species' front sprite, and where it lives wild. Built in
// memory only: ROM-derived art and tables are never written to disk or committed.

const (
	picSide    = 64      // a front sprite is 64x64 at 4 bits a pixel: 8x8 tiles of 8x8, row-major
	picBytes   = 64 * 32 // Emerald's front pics are two frames tall; the first is the still one
	wildHeader = 20      // struct WildPokemonHeader: mapGroup, mapNum, then four WildPokemonInfo pointers
	feebas     = 349     // National Dex
)

// internal is the games' species index of a National Dex number (NationalDex's inverse); 0 for none.
func internal(dex uint16) uint16 {
	if dex >= 1 && dex <= 251 {
		return dex
	}
	if i := slices.Index(hoennSpecies[:], dex); i >= 0 {
		return uint16(277 + i)
	}
	return 0
}

// from is the ROM from pointer p on; ok is false when p points outside it.
func from(rom []byte, p uint32) ([]byte, bool) {
	if p < romBase || int(p-romBase) >= len(rom) {
		return nil, false
	}
	return rom[p-romBase:], true
}

// span is the n bytes at ROM pointer p; ok is false when they run outside the ROM.
func span(rom []byte, p uint32, n int) ([]byte, bool) {
	b, ok := from(rom, p)
	if !ok || len(b) < n {
		return nil, false
	}
	return b[:n], true
}

// pointer reads the ROM pointer at table + 4·i.
func pointer(rom []byte, table uint32, i int) (uint32, bool) {
	b, ok := span(rom, table+uint32(4*i), 4)
	if !ok {
		return 0, false
	}
	return binary.LittleEndian.Uint32(b), true
}

// lz77 decompresses the BIOS's LZ77 (type 0x10: a 24-bit size, then flag bytes, a set bit a
// 2-byte back reference of 3–18 bytes up to 4096 back), as the games' LZ77UnCompWram does.
// ok is false for anything else, or data that runs off src.
func lz77(src []byte) ([]byte, bool) {
	if len(src) < 4 || src[0] != 0x10 {
		return nil, false
	}
	n := int(src[1]) | int(src[2])<<8 | int(src[3])<<16
	out := make([]byte, 0, n+18)
	i := 4
	for len(out) < n {
		if i >= len(src) {
			return nil, false
		}
		flags := src[i]
		i++
		for bit := 0; bit < 8 && len(out) < n; bit++ {
			if flags&(0x80>>bit) == 0 {
				if i >= len(src) {
					return nil, false
				}
				out = append(out, src[i])
				i++
				continue
			}
			if i+1 >= len(src) {
				return nil, false
			}
			length, back := int(src[i]>>4)+3, (int(src[i]&0x0F)<<8|int(src[i+1]))+1
			i += 2
			if back > len(out) {
				return nil, false
			}
			for range length {
				out = append(out, out[len(out)-back])
			}
		}
	}
	return out[:n], true
}

// palette16 is a 16-colour BGR555 palette, colour 0 transparent.
func palette16(b []byte) color.Palette {
	p := make(color.Palette, 16)
	p[0] = color.NRGBA{}
	for i := 1; i < 16; i++ {
		p[i] = bgr555(binary.LittleEndian.Uint16(b[2*i:]))
	}
	return p
}

// bgr555 is a GBA colour, opaque.
func bgr555(c uint16) color.NRGBA {
	five := func(c uint16) uint8 { v := uint8(c & 31); return v<<3 | v>>2 }
	return color.NRGBA{five(c), five(c >> 5), five(c >> 10), 255}
}

// FrontSprite is National Dex species dex's front sprite, 64x64 in its normal palette, colour 0
// transparent: gMonFrontPicTable and gMonPaletteTable (pret src/data/pokemon_graphics/, 8 bytes per
// internal species: an LZ77 pointer first). ok is false for an unknown revision, species or a short ROM.
func FrontSprite(rom []byte, dex uint16) (*image.Paletted, bool) {
	return frontSprite(rom, dex, false)
}

// FrontSpriteShiny is FrontSprite in the species' shiny palette (gMonShinyPaletteTable, directly
// after gMonPaletteTable at +0xDC0 = 440*8 bytes in every Gen 3 revision).
func FrontSpriteShiny(rom []byte, dex uint16) (*image.Paletted, bool) {
	return frontSprite(rom, dex, true)
}

func frontSprite(rom []byte, dex uint16, shiny bool) (*image.Paletted, bool) {
	r, ok := Identify(rom)
	sp := internal(dex)
	if !ok || sp == 0 {
		return nil, false
	}
	palTable := r.palettes
	if shiny {
		palTable += 0xDC0 // gMonShinyPaletteTable: 440 * 8 bytes after gMonPaletteTable
	}
	picAt, ok1 := pointer(rom, r.frontPics, 2*int(sp))
	palAt, ok2 := pointer(rom, palTable, 2*int(sp))
	picZ, ok3 := from(rom, picAt)
	palZ, ok4 := from(rom, palAt)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, false
	}
	pic, ok1 := lz77(picZ)
	pal, ok2 := lz77(palZ)
	if !ok1 || !ok2 || len(pic) < picBytes || len(pal) < 32 {
		return nil, false
	}
	img := image.NewPaletted(image.Rect(0, 0, picSide, picSide), palette16(pal))
	for t := range 64 {
		x0, y0 := t%8*8, t/8*8
		for i, b := range pic[t*32 : t*32+32] { // 4 bytes a row, the left pixel in the low nibble
			x, y := x0+i%4*2, y0+i/4
			img.SetColorIndex(x, y, b&0x0F)
			img.SetColorIndex(x+1, y, b>>4)
		}
	}
	return img, true
}

// Slot is where a species lives wild in one game: a place, how it is met there, its levels and its
// chance among that method's encounters there (percent; the best map when the place has several).
type Slot struct {
	Dex    uint16 `json:"-"`
	Place  string `json:"place"`  // the map section's name: "Route 119", "Granite Cave"
	Method string `json:"method"` // Grass, Cave, Inside, Surf, Dive, Rock Smash, Old Rod, Good Rod, Super Rod, Feebas tiles
	Min    int    `json:"min"`
	Max    int    `json:"max"`
	Rate   int    `json:"rate"`
}

// The slot chances (pret src/data/wild_encounters.json "fields"): land 12 slots, water and rock
// smash 5, fishing 10 (Old Rod 0–1, Good Rod 2–4, Super Rod 5–9).
var (
	landRates  = []int{20, 20, 10, 10, 10, 10, 5, 5, 4, 4, 1, 1}
	waterRates = []int{60, 30, 5, 4, 1}
	fishRates  = []int{70, 30, 60, 20, 20, 40, 40, 15, 4, 1}
	rods       = []struct {
		name     string
		from, to int
	}{{"Old Rod", 0, 2}, {"Good Rod", 2, 5}, {"Super Rod", 5, 10}}
)

// Wild is every wild slot of the ROM's gWildMonHeaders (pret include/wild_encounter.h, ended by map
// group 0xFF), merged by species, place and method, plus Feebas on Route 119's hidden tiles
// (src/wild_encounter.c sWildFeebas: Lv 20–25, half the bites there; no table holds it). A map's
// place is its header's region map section (MapHeader +0x14; +0x17 the map type) named by
// gRegionMapEntries. Emerald's Altering Cave keeps its first set (the rest come from a Mystery
// Event). ok is false for an unknown revision or a table that points off the ROM.
func Wild(rom []byte) ([]Slot, bool) {
	r, ok := Identify(rom)
	if !ok {
		return nil, false
	}
	sections := 88 // gRegionMapEntries: MAPSEC_NONE in R/S
	if r.Game == Emerald {
		sections = 213
	}
	type key struct {
		dex           uint16
		place, method string
	}
	merged := map[key]*Slot{}
	var order []key
	add := func(place, method string, mons []byte, rates []int, from, to int) {
		here := map[uint16]*Slot{} // this map's slots by species
		for i := from; i < to; i++ {
			m := mons[4*i:] // struct WildPokemon: minLevel, maxLevel, species
			dex := NationalDex(binary.LittleEndian.Uint16(m[2:]))
			if dex == 0 {
				continue
			}
			s := here[dex]
			if s == nil {
				s = &Slot{Dex: dex, Place: place, Method: method, Min: int(m[0]), Max: int(m[1])}
				here[dex] = s
			}
			s.Min, s.Max, s.Rate = min(s.Min, int(m[0])), max(s.Max, int(m[1])), s.Rate+rates[i]
		}
		for dex, s := range here {
			k := key{dex, place, method}
			if m := merged[k]; m != nil {
				m.Min, m.Max, m.Rate = min(m.Min, s.Min), max(m.Max, s.Max), max(m.Rate, s.Rate)
			} else {
				merged[k] = s
				order = append(order, k)
			}
		}
	}
	done := map[[2]byte]bool{}
	for h := 0; ; h++ {
		hdr, ok := span(rom, r.wild+uint32(wildHeader*h), wildHeader)
		if !ok {
			return nil, false
		}
		at := [2]byte{hdr[0], hdr[1]}
		if at[0] == 0xFF {
			break
		}
		if done[at] {
			continue
		}
		done[at] = true
		group, ok1 := pointer(rom, r.mapGroups, int(at[0]))
		mh, ok2 := pointer(rom, group, int(at[1]))
		head, ok3 := span(rom, mh, 0x18)
		if !ok1 || !ok2 || !ok3 || int(head[0x14]) >= sections {
			return nil, false
		}
		nameAt, ok1 := pointer(rom, r.mapSections+8*uint32(head[0x14])+4, 0) // struct RegionMapLocation: x, y, width, height, name
		raw, ok2 := from(rom, nameAt)
		if !ok1 || !ok2 {
			return nil, false
		}
		place := strings.ReplaceAll(title(name(raw[:min(32, len(raw))])), " Of ", " of ") // Cave of Origin
		land, water := "Grass", "Surf"
		switch head[0x17] { // MAP_TYPE_* (include/constants/map_types.h)
		case 4:
			land = "Cave"
		case 5:
			water = "Dive"
		case 8:
			land = "Inside"
		}
		for f, n := range []int{12, 5, 5, 10} { // land, water, rock smash, fishing
			info, ok := pointer(rom, r.wild+uint32(wildHeader*h)+4, f)
			if !ok {
				return nil, false
			}
			if info == 0 {
				continue
			}
			monsAt, ok1 := pointer(rom, info+4, 0)
			mons, ok2 := span(rom, monsAt, 4*n)
			if !ok1 || !ok2 {
				return nil, false
			}
			switch f {
			case 0:
				add(place, land, mons, landRates, 0, n)
			case 1:
				add(place, water, mons, waterRates, 0, n)
			case 2:
				add(place, "Rock Smash", mons, waterRates, 0, n)
			case 3:
				for _, rod := range rods {
					add(place, rod.name, mons, fishRates, rod.from, rod.to)
				}
			}
		}
	}
	out := make([]Slot, 0, len(order)+1)
	for _, k := range order {
		out = append(out, *merged[k])
	}
	out = append(out, Slot{Dex: feebas, Place: "Route 119", Method: "Feebas tiles", Min: 20, Max: 25, Rate: 50})
	slices.SortStableFunc(out, func(a, b Slot) int { return cmp.Or(cmp.Compare(a.Dex, b.Dex), cmp.Compare(b.Rate, a.Rate)) })
	return out, true
}
