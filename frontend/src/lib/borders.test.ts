// node --test (npm test): the turf borders' SVG paths.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { borderPaths } from './borders.ts';

test('the line sits on the walkable side, the dark edge past it', () => {
	// The floor under a walkable row 1 (walker above the line y=2), tiles 1..2.
	assert.deepEqual(borderPaths([[1, 2, 2, 'u']]), { line: 'M16 31h32v1h-32z', edge: 'M16 32h32v1h-32z' });
	assert.deepEqual(borderPaths([[1, 2, 2, 'd']]), { line: 'M16 32h32v1h-32z', edge: 'M16 31h32v1h-32z' });
	// A wall left of column 3 with the walker on its right.
	assert.deepEqual(borderPaths([[3, 0, 1, 'r']]), { line: 'M48 0h1v16h-1z', edge: 'M47 0h1v16h-1z' });
	assert.deepEqual(borderPaths([[3, 0, 1, 'l']]), { line: 'M47 0h1v16h-1z', edge: 'M48 0h1v16h-1z' });
	assert.deepEqual(borderPaths([]), { line: '', edge: '' });
});
