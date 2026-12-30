// node --test (npm test): the Pokémon behind you keeps to your tiles, in step with the picture.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { faces, facing, follow, looksAt, mood, stands, steps, type Trail } from './buddy.ts';
import type { Cam } from './screen.ts';

const cam = (x: number, y: number, dx = 0, dy = 0, num = 16): Cam => ({ group: 0, num, x, y, dx, dy, pw: 0, ph: 0 });
const walk = (...cams: Cam[]) => cams.reduce<Trail | null>(follow, null)!;

test('it comes out from under you on your first step, then takes your tiles', () => {
	assert.equal(stands(walk(cam(5, 5)), cam(5, 5)), null);
	const one = walk(cam(5, 5), cam(6, 5, -15));
	assert.deepEqual(stands(one, cam(6, 5)), { x: 80, y: 80 });
	const two = follow(one, cam(6, 6, 0, -8)); // round a corner, half way
	assert.deepEqual(stands(two, cam(6, 6, 0, -8)), { x: 88, y: 80 });
	assert.deepEqual(stands(two, cam(6, 6)), { x: 96, y: 80 });
	assert.equal(faces(one, cam(6, 5, -15)), 'right'); // out from under you: after you
	assert.equal(faces(two, cam(6, 6, 0, -8)), 'right'); // still walking to the corner
	assert.equal(faces(two, cam(6, 6)), 'down'); // there, it looks round it at you
	assert.deepEqual([-15, -9, -8, -1, 0].map((dy) => steps(two, cam(6, 6, 0, dy))), [true, true, false, false, false]);
	assert.equal(steps(one, cam(6, 5, -15)), false); // it waits for you to get off it
	const back = follow(two, cam(6, 5, 0, 8)); // you turn round, through it
	assert.equal(faces(back, cam(6, 5, 0, 8)), 'down');
	assert.equal(faces(back, cam(6, 5)), 'up');
	assert.equal(follow(two, cam(6, 6, 0, -3)), two); // the same tile: the same trail
});

test('over a map’s edge it keeps up; through a door it starts again', () => {
	const t = walk(cam(5, 1), cam(5, 0, 0, 15));
	const over = follow(t, cam(9, 39, 0, 15, 17)); // north, onto a map 40 tiles high, 4 further left
	assert.deepEqual(stands(over, cam(9, 39, 0, 0, 17)), { x: 144, y: 640 });
	assert.deepEqual(stands(over, cam(9, 39, 0, 15, 17)), { x: 144, y: 655 });
	assert.equal(stands(follow(t, cam(3, 3, 0, 0, 40)), cam(3, 3, 0, 0, 40)), null);
	assert.equal(stands(follow(t, cam(30, 30)), cam(30, 30)), null);
});

test('a tile missed: right behind you', () => {
	assert.deepEqual(stands(walk(cam(5, 5), cam(8, 5)), cam(8, 5)), { x: 112, y: 80 });
});

test('you talk to it facing it', () => {
	assert.equal(looksAt(4, 5, 5, 5), 'right');
	assert.equal(looksAt(5, 6, 5, 5), 'up');
	const t = walk(cam(5, 5), cam(6, 5));
	assert.deepEqual([1, 2, 3, 4, undefined].map((w) => facing(t, w)), [false, false, true, false, false]);
	assert.equal(facing(walk(cam(5, 5)), 3), false);
});

test('the better friends, the warmer', () => {
	assert.deepEqual([0, 49, 50, 99, 100, 150, 220, 254, 255].map((f) => mood(f, 'A', 0).many), [0, 0, 1, 1, 1, 1, 2, 2, 3]);
	assert.equal(mood(70, 'MUDKIP', 1).line, 'MUDKIP tilts its head at you.');
});
