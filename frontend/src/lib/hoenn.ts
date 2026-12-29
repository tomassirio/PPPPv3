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

// The turf and the Nuzlocke maps are drawn on that picture, CELL units a cell.
export const CELL = 28;
export const WORLD = { w: W * CELL, h: H * CELL };

/** Each zone's box, in units: x, y, width, height. */
export const places: Record<string, [x: number, y: number, w: number, h: number]> = Object.fromEntries(
	zoneIds.map((id) => {
		const at = grid.flatMap((row, y) => row.flatMap((z, x) => (z === id ? [[x, y]] : [])));
		const [xs, ys] = [at.map((c) => c[0]), at.map((c) => c[1])];
		const [x, y] = [Math.min(...xs), Math.min(...ys)];
		return [id, [x, y, Math.max(...xs) + 1 - x, Math.max(...ys) + 1 - y].map((n) => n * CELL) as [number, number, number, number]];
	})
);

// The zones that are not their box: Route 114 turns a corner, Route 121 has the Safari Zone on top, and Route 126
// lies round Sootopolis (cut out the other way round). As a path in cells, and the middle of what is left.
const odd: Record<string, { path: string; mid: [x: number, y: number] }> = {
	'route-114': { path: 'M1 0h2v1h-1v2h-1z', mid: [1.5, 1.5] },
	'route-121': { path: 'M14 3h2v-1h1v1h1v1h-4z', mid: [15, 3.5] },
	'route-126': { path: 'M20 6h3v3h-3zM21 7v1h1v-1z', mid: [21.5, 6.5] }
};

export type Spot = { x: number; y: number };

/** The middle of a zone, in units; undefined for a zone not on the map. */
export function middle(zone: string): Spot | undefined {
	const p = places[zone];
	if (!p) return undefined;
	const mid = odd[zone]?.mid;
	return mid ? { x: mid[0] * CELL, y: mid[1] * CELL } : { x: p[0] + p[2] / 2, y: p[1] + p[3] / 2 };
}

/** A zone's ground as an SVG path, in units. */
export function area(zone: string): string {
	const [x, y, w, h] = places[zone];
	return odd[zone]?.path.replace(/\d+/g, (n) => String(+n * CELL)) ?? `M${x} ${y}h${w}v${h}h${-w}z`;
}

/** The stretches of a zone a line across it runs over (at: its y in a tall zone, else its x), in units: from, to. */
export function across(zone: string, at: number, tall: boolean): [from: number, to: number][] {
	const line = Math.floor(at / CELL);
	const out: [number, number][] = [];
	for (let i = 0; i < Math.max(W, H); i++) {
		if ((tall ? grid[line]?.[i] : grid[i]?.[line]) !== zone) continue;
		if (out.at(-1)?.[1] === i * CELL) out.at(-1)![1] += CELL;
		else out.push([i * CELL, (i + 1) * CELL]);
	}
	return out;
}

// Where a town's name sits, in cells: beside or under it, over the land or the sea between the zones, so no name
// hides what a zone is marked with. right: x is its right end; stack: a word a line, the weight last.
export const townTags: { id: string; x: number; y: number; right?: boolean; stack?: boolean }[] = [
	{ id: 'fallarbor', x: 2.1, y: 1.08 },
	{ id: 'lavaridge', x: 4.95, y: 3.3, right: true },
	{ id: 'rustboro', x: 1.05, y: 6.1 },
	{ id: 'verdanturf', x: 3.6, y: 7.08 },
	{ id: 'mauville', x: 9.1, y: 7.08 },
	{ id: 'oldale', x: 5.05, y: 9.3 },
	{ id: 'petalburg', x: 1.05, y: 10.08 },
	{ id: 'littleroot', x: 3.2, y: 12.08 },
	{ id: 'dewford', x: 3.05, y: 13.5 },
	{ id: 'slateport', x: 9.1, y: 11.3 },
	{ id: 'fortree', x: 11.65, y: 1.08, stack: true },
	{ id: 'lilycove', x: 17.1, y: 2.5 },
	{ id: 'mossdeep', x: 26.05, y: 5.15, stack: true },
	{ id: 'sootopolis', x: 19.95, y: 7.3, right: true },
	{ id: 'pacifidlog', x: 16.2, y: 9.5 },
	{ id: 'ever-grande', x: 27.95, y: 10.08, right: true, stack: true }
];
