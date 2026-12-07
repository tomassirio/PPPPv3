// node --test (npm test): the browser decoder against frames made the way the console makes them.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { deflateRawSync } from 'node:zlib';
import { Frames, W, H } from './screen.ts';

const frame = (key: boolean, xor: Uint16Array) =>
	new Uint8Array([key ? 1 : 0, ...deflateRawSync(new Uint8Array(xor.buffer))]);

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
