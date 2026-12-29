import { test } from 'node:test';
import assert from 'node:assert/strict';
import { SIGNOFFS } from './report.ts';
import { shoutBlips } from './voice.ts';

test('a shout is a short run of syllables that ends high, Cinder above Reef', () => {
	const mean = (b: ReturnType<typeof shoutBlips>) => b.reduce((s, x) => s + x.spec.freq, 0) / b.length;
	for (const [c, r] of SIGNOFFS) {
		const [cinder, reef] = [shoutBlips('cinder', c), shoutBlips('reef', r)];
		for (const b of [cinder, reef]) {
			assert.ok(b.every((x, i) => x.spec && (!i || x.at > b[i - 1].at)));
			assert.ok(b.at(-1)!.at < 1.6, `${b.at(-1)!.at}s`);
			assert.equal(Math.max(...b.map((x) => x.spec.freq)), b.at(-1)!.spec.freq);
		}
		assert.ok(mean(cinder) > mean(reef));
	}
});
