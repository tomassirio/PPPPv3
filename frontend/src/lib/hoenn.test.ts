// node --test (npm test): the drawing grid covers every zone, and nothing else.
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
