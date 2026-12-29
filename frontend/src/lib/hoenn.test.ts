// node --test (npm test): the drawing grid covers every zone, and nothing else, on the games' grid.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { across, area, CELL, grid, middle, places, rows, townTags, zoneIds, W, H } from './hoenn.ts';

test('grid is W×H', () => {
	assert.equal(grid.length, H);
	for (const row of grid) assert.equal(row.length, W);
});

test('every zone has a cell, and every cell is a known zone', () => {
	assert.equal(new Set(zoneIds).size, 50);
	const drawn = new Set(grid.flat().filter((z) => z !== undefined));
	assert.deepEqual([...drawn].sort(), [...zoneIds].sort());
});

test('no stray characters: only "." draws nothing', () => {
	rows.forEach((r, y) => [...r].forEach((ch, x) => assert.equal(grid[y][x] === undefined, ch === '.', `${ch} at ${x},${y}`)));
});

test('every town has a name tag', () => {
	assert.deepEqual(townTags.map((t) => t.id).sort(), zoneIds.filter((z) => !z.startsWith('route-')).sort());
});

test("cells sit on the games' map sections (pret region_map_layout.h)", () => {
	assert.equal(W, 28);
	assert.equal(H, 15);
	const at = (x: number, y: number) => grid[y][x];
	assert.equal(at(3, 0), 'fallarbor');
	assert.equal(at(0, 5), 'rustboro');
	assert.equal(at(4, 11), 'littleroot');
	assert.equal(at(21, 7), 'sootopolis');
	assert.equal(at(27, 8), 'ever-grande');
	assert.equal(at(6, 1), 'route-112'); // Mt Chimney
	assert.equal(at(16, 2), 'route-121'); // the Safari Zone
	assert.equal(at(12, 14), undefined); // Southern Island
	assert.equal(at(22, 12), undefined); // the Battle Frontier
});

test("a zone's path is exactly its cells, and its middle is on them", () => {
	for (const id of zoneIds) {
		let [x, y, size, sx, sy] = [0, 0, 0, 0, 0];
		for (const [, op, args] of area(id).matchAll(/([Mhvz])([^Mhvz]*)/g)) {
			const [a, b] = args.trim().split(' ').map(Number);
			if (op === 'M') [x, y, sx, sy] = [a, b, a, b];
			const to = op === 'h' ? [x + a, y] : op === 'v' ? [x, y + a] : op === 'z' ? [sx, sy] : [x, y];
			size += (x * to[1] - to[0] * y) / 2;
			[x, y] = to;
		}
		assert.equal(size, grid.flat().filter((z) => z === id).length * CELL * CELL, id);
		const m = middle(id)!;
		assert.equal(grid[Math.floor(m.y / CELL)][Math.floor(m.x / CELL)], id);
	}
	assert.equal(middle('nowhere'), undefined);
});

test('across: only the zone itself, round a corner and round Sootopolis', () => {
	assert.deepEqual(across('route-110', 7.5 * CELL, true), [[8 * CELL, 9 * CELL]]);
	assert.deepEqual(across('route-114', 0.5 * CELL, true), [[1 * CELL, 3 * CELL]]);
	assert.deepEqual(across('route-114', 1.5 * CELL, true), [[1 * CELL, 2 * CELL]]);
	assert.deepEqual(across('route-126', 21.5 * CELL, false), [[6 * CELL, 7 * CELL], [8 * CELL, 9 * CELL]]);
});

// The names on a 1280 px screen's map (870 px wide), in cells of 31 px: 8 px letters 6.4 wide in a box with 4 each
// side, a weight of 20, a row of 11.
test('town names stay clear of each other and of other zones', () => {
	const cell = 870 / W;
	const boxes = townTags.map((t) => {
		const words = t.stack ? t.id.split('-') : [t.id];
		const w = (8 + 6.4 * Math.max(...words.map((s) => s.length)) + (t.stack ? 0 : 20)) / cell;
		const l = t.right ? t.x - w : t.x;
		return { id: t.id, l, r: l + w, t: t.y, b: t.y + (11 * (t.stack ? words.length + 1 : 1)) / cell };
	});
	for (const [i, a] of boxes.entries()) {
		assert.ok(a.l >= 0 && a.r <= W && a.b <= H, `${a.id} runs off the map`);
		for (const b of boxes.slice(i + 1)) assert.ok(a.r <= b.l || b.r <= a.l || a.b <= b.t || b.b <= a.t, `${a.id} overlaps ${b.id}`);
		if (a.id === 'fortree') continue; // one cell between Routes 119 and 120: it lies on both a little
		for (let y = Math.floor(a.t); y < a.b; y++)
			for (let x = Math.floor(a.l); x < a.r; x++) assert.ok([undefined, a.id].includes(grid[y][x]), `${a.id}'s name covers ${grid[y][x]}`);
	}
});
