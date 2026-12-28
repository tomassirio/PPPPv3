import assert from 'node:assert/strict';
import { test } from 'node:test';
import { axes, tilts } from './parallax.ts';

test('a tilt is read in the axes of the screen as it is turned', () => {
	assert.deepEqual(axes(10, 5, 0), [5, 10]);
	assert.deepEqual(axes(10, 5, 90), [10, -5]);
	assert.deepEqual(axes(10, 5, 270), [-10, 5]);
});

test('a lean is from how the phone is held, never past 1, and settles', () => {
	const read = tilts();
	assert.deepEqual(read(50, 0, 0), [0, 0]); // held at 50 degrees: no lean
	const [x, y] = read(50, 9, 0);
	assert.ok(x > 0.4 && x < 0.6 && y === 0);
	assert.equal(read(50, 50, 0)[0], 1);
	let last = 1;
	for (let i = 0; i < 2000; i++) last = read(50, 9, 0)[0];
	assert.ok(Math.abs(last) < 0.01);
});

test('turning the phone, or an angle that jumps, starts again', () => {
	const read = tilts();
	read(50, 0, 0);
	assert.deepEqual(read(0, -50, 90), [0, 0]);
	assert.deepEqual(read(0, 80, 90), [0, 0]);
});
