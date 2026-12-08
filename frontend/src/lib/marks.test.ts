// node --test (npm test): footprints in the game and on the turf map.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { centreOf, printOpacity, turfOpacity } from './marks.ts';

test('prints fade over the window, turf footprints keep 0.2', () => {
	const h = 3_600_000;
	assert.equal(printOpacity(0, h), 0.6);
	assert.equal(printOpacity(h / 2, h), 0.35);
	assert.equal(printOpacity(h, h), 0);
	assert.equal(turfOpacity(0, 6 * h), 1);
	assert.ok(Math.abs(turfOpacity(3 * h, 6 * h) - 0.6) < 1e-9);
	assert.equal(turfOpacity(7 * h, 6 * h), 0.2);
});

test('a zone’s footprints sit on one of its cells', () => {
	assert.deepEqual(centreOf('littleroot'), { x: 7, y: 12 });
	assert.deepEqual(centreOf('route-101'), { x: 7, y: 11 });
	assert.equal(centreOf('nowhere'), undefined);
});
