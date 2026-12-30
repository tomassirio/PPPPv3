// node --test (npm test): a file found by its path in an .nds. PPPP_TEST_NDS=<a HeartGold .nds> checks a real one.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { openAsBlob } from 'node:fs';
import { cut } from './nds.ts';

/** An .nds with /x (file 0), /a/y (1) and /a/1 (2). */
function tiny(): Blob {
	const b = new Uint8Array(0x100);
	const v = new DataView(b.buffer);
	const put = (at: number, ...s: (string | number)[]) => s.forEach((c) => (typeof c === 'string' ? [...c].forEach((x) => (b[at++] = x.charCodeAt(0))) : (b[at++] = c)));
	[0x50, 0x30, 0x80, 24].forEach((n, i) => v.setUint32(0x40 + 4 * i, n, true));
	v.setUint32(0x50, 16, true); // the root's list
	v.setUint32(0x58, 28, true); // a's
	v.setUint16(0x5c, 1, true); // whose first file is 1
	put(0x60, 1, 'x', 0x81, 'a', 0x01, 0xf0, 0);
	put(0x6c, 1, 'y', 1, '1', 0);
	[[0xa0, 0xa2], [0xa2, 0xa4], [0xa4, 0xa9]].flat().forEach((n, i) => v.setUint32(0x80 + 4 * i, n, true));
	put(0xa0, 'xxyyhello');
	return new Blob([b]);
}

test('a file by its path', async () => {
	assert.equal(await (await cut(tiny(), ['a', '1']))?.text(), 'hello');
	assert.equal(await (await cut(tiny(), ['x']))?.text(), 'xx');
	assert.equal(await cut(tiny(), ['b', '1']), null);
	assert.equal(await cut(new Blob(['no game'])), null);
	assert.equal(await cut(new Blob([new Uint8Array(500)])), null);
});

test('the real one', { skip: !process.env.PPPP_TEST_NDS }, async () => {
	const got = await cut(await openAsBlob(process.env.PPPP_TEST_NDS!));
	const sha = await crypto.subtle.digest('SHA-1', await got!.arrayBuffer());
	assert.equal(Buffer.from(sha).toString('hex'), '6190d96bea106745e0aab9f3011cb78f10d5c646'); // gen4.FollowersSHA1
});
