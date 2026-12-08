package gen3

// hoennSpecies is the National Dex number of each Hoenn species in the games' internal order
// (internal 277 Treecko to 411 Chimecho). Generated from pokeemerald's src/pokemon.c
// sSpeciesToNationalPokedexNum (the same in pokeruby); TestNationalDexROMs checks it against each
// ROM's own table. Internal 1–251 are their own National number; 252–276 are unused slots.
var hoennSpecies = [135]uint16{
	252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271,
	272, 273, 274, 275, 290, 291, 292, 276, 277, 285, 286, 327, 278, 279, 283, 284, 320, 321, 300, 301,
	352, 343, 344, 299, 324, 302, 339, 340, 370, 341, 342, 349, 350, 318, 319, 328, 329, 330, 296, 297,
	309, 310, 322, 323, 363, 364, 365, 331, 332, 361, 362, 337, 338, 298, 325, 326, 311, 312, 303, 307,
	308, 333, 334, 360, 355, 356, 315, 287, 288, 289, 316, 317, 357, 293, 294, 295, 366, 367, 368, 359,
	353, 354, 336, 335, 369, 304, 305, 306, 351, 313, 314, 345, 346, 347, 348, 280, 281, 282, 371, 372,
	373, 374, 375, 376, 377, 378, 379, 382, 383, 384, 380, 381, 385, 386, 358,
}

// HoennDex is the 202 Hoenn Pokédex entries as National numbers, in Hoenn order: pokeemerald's
// sHoennToNationalOrder, first 202 (Jirachi and Deoxys last).
var HoennDex = [202]uint16{
	252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271,
	272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 288, 289, 63, 64,
	65, 290, 291, 292, 293, 294, 295, 296, 297, 118, 119, 129, 130, 298, 183, 184, 74, 75, 76, 299,
	300, 301, 41, 42, 169, 72, 73, 302, 303, 304, 305, 306, 66, 67, 68, 307, 308, 309, 310, 311,
	312, 81, 82, 100, 101, 313, 314, 43, 44, 45, 182, 84, 85, 315, 316, 317, 318, 319, 320, 321,
	322, 323, 218, 219, 324, 88, 89, 109, 110, 325, 326, 27, 28, 327, 227, 328, 329, 330, 331, 332,
	333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 348, 174, 39, 40, 349,
	350, 351, 120, 121, 352, 353, 354, 355, 356, 357, 358, 359, 37, 38, 172, 25, 26, 54, 55, 360,
	202, 177, 178, 203, 231, 232, 127, 214, 111, 112, 361, 362, 363, 364, 365, 366, 367, 368, 369, 222,
	170, 171, 370, 116, 117, 230, 371, 372, 373, 374, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384,
	385, 386,
}

// NationalDex is internal species' National Dex number; 0 for none or an unused slot.
func NationalDex(species uint16) uint16 {
	switch {
	case species >= 1 && species <= 251:
		return species
	case species >= 277 && species <= 411:
		return hoennSpecies[species-277]
	}
	return 0
}

// keyItems is the key items a player of each family can get without an event or another game: the
// item table's key pocket (pret src/data/items.h, pokeruby src/data/items_en.h) minus the Eon,
// Mystic and Aurora Tickets, the Old Sea Map, the Red and Blue Orbs (never handed to the player)
// and Emerald's FireRed imports. TestDexROMs checks each is in the ROM's key pocket.
var keyItems = func() map[Game][]uint16 {
	var rs []uint16
	for id := uint16(259); id <= 288; id++ { // Mach Bike .. Devon Scope
		if id != 267 && (id < 275 || id > 277) { // 267 is no key item; Eon Ticket, Red and Blue Orb
			rs = append(rs, id)
		}
	}
	e := append(append([]uint16{}, rs...), 372, 375) // Powder Jar, Magma Emblem
	return map[Game][]uint16{Ruby: rs, Sapphire: rs, Emerald: e}
}()

// KeyItems is the key items a player of g can hold (ids), the Score's list.
func KeyItems(g Game) []uint16 { return keyItems[g] }

// BaseTotals is each National Dex species' base-stat total (index = dex number, 0 unused), read
// from the ROM's base stats (R/S gBaseStats, Emerald gSpeciesInfo: 28 bytes per internal species,
// the six stats first). ok is false for a revision gen3 does not know or a short ROM.
func BaseTotals(rom []byte) (t [387]int, ok bool) {
	r, ok := Identify(rom)
	if !ok {
		return t, false
	}
	at := int(r.baseStats - romBase)
	if at+28*speciesCount > len(rom) {
		return t, false
	}
	for sp := uint16(1); sp < speciesCount; sp++ {
		if n := NationalDex(sp); n != 0 {
			b := rom[at+28*int(sp):]
			t[n] = int(b[0]) + int(b[1]) + int(b[2]) + int(b[3]) + int(b[4]) + int(b[5])
		}
	}
	return t, true
}
