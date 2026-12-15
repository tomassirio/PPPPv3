// node --test (npm test): the turf borders' SVG path.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { borderPath } from './borders.ts';

test('the line sits on the walkable side of each run', () => {
	// The floor under a walkable row 1 (walker above the line y=2), tiles 1..2, and the walker below.
	assert.equal(borderPath([[1, 2, 2, 'u', 0]]), 'M16 31h32v1h-32z');
	assert.equal(borderPath([[1, 2, 2, 'd', 0]]), 'M16 32h32v1h-32z');
	// A wall left of column 3, the walker right of it, then left of it.
	assert.equal(borderPath([[3, 0, 1, 'r', 0]]), 'M48 0h1v16h-1z');
	assert.equal(borderPath([[3, 0, 1, 'l', 0]]), 'M47 0h1v16h-1z');
	assert.equal(borderPath([]), '');
});

test('an inner corner closes: the run reaches 1 px further at that end', () => {
	assert.equal(borderPath([[1, 2, 2, 'd', 1]]), 'M15 32h33v1h-33z');
	assert.equal(borderPath([[1, 2, 2, 'd', 3]]), 'M15 32h34v1h-34z');
	assert.equal(borderPath([[3, 0, 1, 'r', 2]]), 'M48 0h1v17h-1z');
});
