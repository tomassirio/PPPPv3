// node --test (npm test): the name tone palette.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { tone } from './tones.ts';

const parse = (c: string) => {
	const m = /^oklch\(([\d.]+) ([\d.]+) ([\d.]+)\)$/.exec(c);
	assert.ok(m, c);
	return { l: Number(m[1]), c: Number(m[2]), h: Number(m[3]) };
};

for (const [side, lo, hi] of [['magma', 15, 45], ['aqua', 195, 255]] as const) {
	test(`${side}: the first 24 tones differ and stay in the side's hues`, () => {
		const all = Array.from({ length: 24 }, (_, n) => tone(side, n));
		assert.equal(new Set(all).size, 24);
		for (const c of all) {
			const { l, h } = parse(c);
			assert.ok(h >= lo && h <= hi, c);
			assert.ok(l >= 0.7 && l <= 0.82, c);
		}
	});
}

test('the sides never share a hue', () => {
	for (let n = 0; n < 24; n++) assert.notEqual(parse(tone('magma', n)).h, parse(tone('aqua', n)).h);
});
