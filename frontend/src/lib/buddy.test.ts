// node --test (npm test): the Pokémon behind you keeps to your tiles, in step with the picture.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { BIG, buddyScale, faces, facing, follow, glance, heightTier, idleInterval, looksAt, mood, shadowWidth, stands, statusCue, steps, TIER_SCALES, type Trail } from './buddy.ts';
import { HEIGHTS } from './heights.ts';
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
	// Varied lines per tier, plus status, low-HP, shiny, and location context.
	const lines = new Set(Array.from({ length: 6 }, (_, i) => mood(120, 'LEL', i).line));
	assert.equal(lines.size, 6);
	assert.match(mood(200, 'LEL', 0, { cue: 'slp' }).line, /asleep|snoring/);
	assert.match(mood(200, 'LEL', 0, { cue: 'low' }).line, /worn out|Pokémon Center/);
	assert.match(mood(150, 'LEL', 2, { shiny: true }).line, /sparkles|colours/);
	assert.match(mood(150, 'LEL', 3, { map: 'PETALBURG_WOODS' }).line, /forest|leaves/);
});

test('all 386 species map into 5 height categories and render scales', () => {
	assert.equal(HEIGHTS.length, 386);
	assert.ok(HEIGHTS.every((h) => Number.isInteger(h) && h > 0));
	// Representative Pokémon across all 5 categories: tiny, small, medium, large, huge.
	assert.deepEqual(
		[50, 25, 255, 1, 4, 259, 5, 359, 6, 257, 306, 130, 149, 321].map(heightTier),
		[0, 0, 0, 1, 1, 1, 2, 2, 3, 3, 3, 4, 4, 4]
	);
	assert.equal(heightTier(0), 2);
	assert.equal(heightTier(999), 2);
	// Scales increase across tiers for normal sprites; BIG (64x64) sprites stay at 1.
	for (let i = 1; i < TIER_SCALES.length; i++) assert.ok(TIER_SCALES[i] > TIER_SCALES[i - 1]);
	assert.equal(buddyScale(25), TIER_SCALES[0]); // Pikachu (tiny)
	assert.equal(buddyScale(1), TIER_SCALES[1]); // Bulbasaur (small)
	assert.equal(buddyScale(5), TIER_SCALES[2]); // Charmeleon (medium)
	assert.equal(buddyScale(6), TIER_SCALES[3]); // Charizard (large)
	assert.equal(buddyScale(130), TIER_SCALES[4]); // Gyarados (huge, 32x32 sheet)
	for (const dex of BIG) {
		assert.equal(heightTier(dex), 4);
		assert.equal(buddyScale(dex), 1);
		assert.ok(shadowWidth(dex) > shadowWidth(130));
	}
	assert.ok(shadowWidth(25) < shadowWidth(6));
});

test('status cues, idle tempo, and glances', () => {
	assert.equal(statusCue(undefined), null);
	assert.equal(statusCue({ hp: 20, maxHp: 40 }), null);
	assert.equal(statusCue({ hp: 10, maxHp: 40 }), 'low');
	assert.equal(statusCue({ hp: 10, maxHp: 40, status: 'SLP' }), 'slp');
	assert.equal(statusCue({ hp: 40, maxHp: 40, status: 'FRZ' }), 'frz');
	assert.equal(idleInterval(null), 420);
	assert.equal(idleInterval('slp'), 780);
	assert.equal(idleInterval('low'), 780);
	assert.equal(idleInterval('frz'), 0);
	assert.equal(glance('down', 0), 'right');
	assert.equal(glance('down', 1), 'left');
});
