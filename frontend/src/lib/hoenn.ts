// Hoenn as the turf map draws it: a 26×16 grid, one character per cell, '.' = no zone. Zone ids are
// gen3.Zones' ids (backend/internal/gen3); towns are capitals, Routes 101–126 are a–z, 127–134 the
// remaining capitals. Drawing only: the brain never sees cells.

export const W = 26;
export const H = 16;

// prettier-ignore
export const rows = [
	'..........................',
	'....FFmmmmk..TTttt...xxxyy',
	'...nn.....k.s..ttt.YYxxxyy',
	'...nn..AA.k.s...uuuYYxxxyy',
	'..oo....llk.s....vv...XX..',
	'..oo....llk.swwwwvv...XX..',
	'..RRpppV..k.s....zz..zBBBB',
	'..RR...VqqMMrrr..zzZZzBBBB',
	'.dd.......MM.....zzZZzGG..',
	'.dd....ccc.j.....zzzzzGGEE',
	'.ddPPbbO...j..........GGEE',
	'.ee....a...j............EE',
	'.ee....LL..SS..........HH.',
	'.ff......iii......CJJIIHH.',
	'.DDggghhhiii.QQNNKC.......',
	'..........................'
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

/** Each town's top-left cell, where the map puts its label. */
export const townCells = Object.entries(towns).map(([ch, id]) => {
	const y = rows.findIndex((r) => r.includes(ch));
	return { id, x: rows[y].indexOf(ch), y };
});
