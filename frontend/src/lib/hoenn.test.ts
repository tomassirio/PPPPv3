// node --test (npm test): the drawing grid covers every zone, and nothing else, on the games' grid.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { grid, rows, townCells, zoneIds, W, H } from './hoenn.ts';
import { centreOf } from './marks.ts';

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

test('every town has a label cell on that town', () => {
	assert.equal(townCells.length, 16);
	for (const t of townCells) assert.equal(grid[t.y][t.x], t.id);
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

// The turf map's labels at their narrowest (1280 px wide: a 715 px map, 25.5 px cells), in pixels
// measured there: a dot of 12 and a gap of 6, then the tag (6 + 8.5 a letter + 6, the weight pill
// and its gap of 5 inside), 18 tall (a ×5 pokes 3 out of it), 4 off the cell's corner. Weights are
// the brain's (turf/seasons.go). Route pills sit on their middle cell.
test('town labels and weight pills never overlap on the turf map', () => {
	const cell = 715 / W;
	const weight: Record<string, number> = {
		'ever-grande': 5, sootopolis: 5, rustboro: 3, dewford: 3, mauville: 3, lavaridge: 3, petalburg: 3, fortree: 3, mossdeep: 3,
		littleroot: 2, oldale: 2, slateport: 2, verdanturf: 2, fallarbor: 2, lilycove: 2, pacifidlog: 2
	};
	const pillW = { 2: 26, 3: 32, 5: 44 } as Record<number, number>;
	type Box = { what: string; l: number; t: number; r: number; b: number };
	const boxes: Box[] = [];
	for (const t of townCells) {
		const name = t.id.replace('-', ' ');
		const tag = 12 + 8.5 * name.length + 5 + pillW[weight[t.id]];
		const poke = weight[t.id] === 5 ? 3 : 0;
		const x = t.x * cell + 4,
			y = t.y * cell + 4;
		if (t.side === 'below') boxes.push({ what: `${t.id}'s dot`, l: x, t: y, r: x + 12, b: y + 12 }, { what: t.id, l: x, t: y + 18, r: x + tag, b: y + 36 + poke });
		else if (t.side === 'left') boxes.push({ what: t.id, l: (t.x + 1) * cell - 4 - 18 - tag, t: y - poke, r: (t.x + 1) * cell - 4, b: y + 18 + poke });
		else boxes.push({ what: t.id, l: x, t: y - poke, r: x + 18 + tag, b: y + 18 + poke });
	}
	for (const id of ['route-112', 'route-121', 'route-131']) {
		const c = centreOf(id)!;
		boxes.push({ what: id, l: (c.x + 0.5) * cell - 13, t: (c.y + 0.5) * cell - 9, r: (c.x + 0.5) * cell + 13, b: (c.y + 0.5) * cell + 9 });
	}
	for (const [i, a] of boxes.entries()) {
		assert.ok(a.l >= 0 && a.r <= W * cell, `${a.what} runs off the map`);
		for (const b of boxes.slice(i + 1))
			assert.ok(a.r <= b.l || b.r <= a.l || a.b <= b.t || b.b <= a.t, `${a.what} overlaps ${b.what}`);
	}
});
