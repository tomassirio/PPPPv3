// node --test (npm test): where a ghost goes on the 240x160 screen and which frame it shows.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { facingOf, frameOf, place } from './ghosts.ts';

test('placement from (dx, dy) tiles', () => {
	assert.deepEqual(place(0, 0), { on: true, x: 112, y: 56 }); // your own tile: feet on it, head a tile up
	assert.deepEqual(place(1, 0), { on: true, x: 128, y: 56 });
	assert.deepEqual(place(-3, 2), { on: true, x: 64, y: 88 });
	assert.deepEqual(place(7, 0), { on: true, x: 224, y: 56 }); // the last column
	assert.deepEqual(place(0, 6), { on: true, x: 112, y: 152 }); // only the head shows
	assert.deepEqual(place(-7, -4), { on: true, x: 0, y: -8 }); // the top-left tile, head cut
});

test('edge pinning off screen, nothing past 20 tiles', () => {
	assert.deepEqual(place(8, 0), { on: false, x: 224, y: 80, angle: 0 });
	assert.deepEqual(place(0, 7), { on: false, x: 120, y: 152, angle: 90 });
	assert.deepEqual(place(-20, 0), { on: false, x: 16, y: 80, angle: 180 });
	assert.equal(place(0, -21), null);
	assert.equal(place(21, 3), null);
});

test('facing from steps', () => {
	assert.equal(facingOf(1, 0, 'down'), 'right');
	assert.equal(facingOf(-1, 0, 'down'), 'left');
	assert.equal(facingOf(0, -1, 'down'), 'up');
	assert.equal(facingOf(0, 1, 'up'), 'down');
	assert.equal(facingOf(0, 0, 'left'), 'left'); // still
	assert.equal(facingOf(3, 0, 'up'), 'up'); // a jump or a warp: no step to face
	assert.equal(facingOf(1, 1, 'up'), 'up');
});

test('frames: standing, walking, right mirrors left', () => {
	assert.deepEqual(frameOf('down', false, 0), { frame: 0, flip: false });
	assert.deepEqual(frameOf('up', false, 5), { frame: 1, flip: false });
	assert.deepEqual(frameOf('left', false, 0), { frame: 2, flip: false });
	assert.deepEqual(frameOf('right', false, 0), { frame: 2, flip: true });
	assert.deepEqual(frameOf('down', true, 1), { frame: 4, flip: false });
	assert.deepEqual(frameOf('down', true, 2), { frame: 3, flip: false }); // steps alternate the two
	assert.deepEqual(frameOf('up', true, 0), { frame: 5, flip: false });
	assert.deepEqual(frameOf('right', true, 1), { frame: 8, flip: true });
});
