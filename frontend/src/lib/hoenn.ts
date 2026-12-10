// Hoenn as the turf map draws it: the games' own region-map grid (pret region_map_layout.h, the
// same in Ruby, Sapphire and Emerald), 28×15, one character per map section, '.' = no zone. The
// brain's region map picture (GET /api/v1/turf/region.png) is cut to this grid, one cell a section.
// Zone ids are gen3.Zones' ids (backend/internal/gen3); towns are capitals, Routes 101–126 are a–z,
// 127–134 the remaining capitals. Mt Chimney is drawn as Route 112 and the Safari Zone as Route 121
// (gen3.ZoneOf counts them there); Southern Island and the Battle Frontier earn nothing. Drawing
// only: the brain never sees cells.

export const W = 28;
export const H = 15;

// prettier-ignore
export const rows = [
	'.nnFmmmmk..sTt..............',
	'.n....llk..s.t..............',
	'on....llk..s.t..u...........',
	'o....Allk..s.tuuuuYYxxxxyy..',
	'o.......k..s....v...xxxxyy..',
	'Rpppp...k..s....v...xxxxXX..',
	'R...VqqqMMrrwwwww...zzzBBB..',
	'd.......j...........zZzBBB..',
	'd...ccccj...........zzzBBB.E',
	'dPbbO...j..............GGGGE',
	'e...a...SQQQNNNKKCJJJIIIHH..',
	'e...L...S...................',
	'e.......i...................',
	'fff.....i...................',
	'..Dggghhi...................'
];

const towns: Record<string, string> = {
	L: 'littleroot', O: 'oldale', P: 'petalburg', R: 'rustboro', D: 'dewford', S: 'slateport',
	M: 'mauville', V: 'verdanturf', F: 'fallarbor', A: 'lavaridge', T: 'fortree', Y: 'lilycove',
	X: 'mossdeep', Z: 'sootopolis', C: 'pacifidlog', E: 'ever-grande'
};
const late = 'BGHIJKNQ'; // Routes 127–134

/** Zone id of a grid character, or undefined for '.' and unknown characters. */
export function zoneOfChar(ch: string): string | undefined {
	if (towns[ch]) return towns[ch];
	if (ch >= 'a' && ch <= 'z') return `route-${101 + ch.charCodeAt(0) - 97}`;
	const i = late.indexOf(ch);
	return i >= 0 ? `route-${127 + i}` : undefined;
}

/** Every zone id on the map, towns first then routes 101–134 (the same 50 as gen3.Zones). */
export const zoneIds = [
	...Object.values(towns),
	...Array.from({ length: 34 }, (_, i) => `route-${101 + i}`)
];

/** The grid as zone ids: grid[y][x], undefined where no zone is. */
export const grid: (string | undefined)[][] = rows.map((r) => [...r].map(zoneOfChar));

// Where a town's label (its name and weight pill) runs from its cell when rightwards would run into
// a neighbour's label, a route's pill or off the map: left of it, or under it. hoenn.test.ts checks
// that no two of them overlap.
const labelSides: Record<string, 'left' | 'below'> = {
	petalburg: 'below', verdanturf: 'below', pacifidlog: 'below', sootopolis: 'left', mossdeep: 'left', 'ever-grande': 'left'
};

/** Each town's top-left cell, where the map puts its label, and the way the label runs from it. */
export const townCells = Object.entries(towns).map(([ch, id]) => {
	const y = rows.findIndex((r) => r.includes(ch));
	return { id, x: rows[y].indexOf(ch), y, side: labelSides[id] ?? 'right' };
});
