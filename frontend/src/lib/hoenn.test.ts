// node --test (npm test): the drawing grid covers every zone, and nothing else, on the games' grid.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { grid, rows, townCells, zoneIds, W, H } from './hoenn.ts';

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
