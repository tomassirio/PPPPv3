// node --test (npm test): the browser decoder against frames made the way the console makes them.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { deflateRawSync } from 'node:zlib';
import { camOf, Frames, W, H, STALE_MS, streamBadge } from './screen.ts';

// The camera bytes TestEncoder pins: map 0.9, tile (12, -1), the picture 15 px left of it, 3 down, popup 96×40.
const cam = [0, 9, 12, 0, 0xff, 0xff, 0xf1, 0xff, 3, 0, 96, 40];
const frame = (key: boolean, xor: Uint16Array) =>
	new Uint8Array([key ? 1 : 0, ...cam, ...deflateRawSync(new Uint8Array(xor.buffer))]);

test('the camera a frame shows', () => {
	assert.deepEqual(camOf(frame(false, new Uint16Array(1))), { group: 0, num: 9, x: 12, y: -1, dx: -15, dy: 3, pw: 96, ph: 40 });
	assert.equal(camOf(new Uint8Array([0, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0])), null); // off the overworld
});

test('key frame, then a delta', async () => {
	const f = new Frames();
	const first = new Uint16Array(W * H);
	first[0] = 31; // red
	let px = await f.apply(frame(true, first));
	assert.deepEqual([...px.subarray(0, 4)], [255, 0, 0, 255]);

	const delta = new Uint16Array(W * H);
	delta[0] = 31 ^ (31 << 10); // red → blue
	delta[W * H - 1] = 31 << 5; // last pixel green
	px = await f.apply(frame(false, delta));
	assert.deepEqual([...px.subarray(0, 4)], [0, 0, 255, 255]);
	assert.deepEqual([...px.subarray(px.length - 4)], [0, 255, 0, 255]);

	px = await f.apply(frame(true, new Uint16Array(W * H))); // key frame: black again
	assert.deepEqual([...px.subarray(0, 4)], [0, 0, 0, 255]);
});

test('the stream badge shows only when something is wrong', () => {
	assert.equal(streamBadge('playing', 0), null);
	assert.equal(streamBadge('playing', STALE_MS), null);
	assert.equal(streamBadge('playing', STALE_MS + 1), 'STALLED');
	assert.equal(streamBadge('connecting', 0), 'CONNECTING');
	assert.equal(streamBadge('restarting', 0), 'RESTARTING');
	assert.equal(streamBadge('closed', 0), 'OFFLINE');
});
