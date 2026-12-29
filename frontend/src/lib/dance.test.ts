import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bodyBeat, danceOf } from './dance.ts';

test('towns and routes sway, battles bounce, great moments are an anthem', () => {
	for (const g of ['ruby', 'sapphire', 'emerald'] as const) {
		for (const calm of [359, 362, 400, 405, 365]) assert.equal(danceOf(g, calm), 'sway', `${g} ${calm}`);
		for (const fight of [417, 430]) assert.equal(danceOf(g, fight), 'bounce', `${g} ${fight}`);
		for (const epic of [353, 377, 413, 436, 455]) assert.equal(danceOf(g, epic), 'anthem', `${g} ${epic}`);
	}
	// the same number, another song: Ruby's trainer battle is Emerald's register jingle and so on
	assert.equal(danceOf('ruby', 457), 'bounce'); // wild battle
	assert.equal(danceOf('emerald', 457), 'sway'); // the Battle Frontier's grounds
	assert.equal(danceOf('ruby', 464), 'bounce'); // the rival
	assert.equal(danceOf('emerald', 464), 'anthem'); // Rayquaza appears
	assert.equal(danceOf('emerald', 474), 'bounce');
});

test('a beat a body can keep', () => {
	for (const s of [undefined, 0, 0.2, 0.33, 0.5, 1, 1.7]) assert.ok(bodyBeat(s) >= 0.42 && bodyBeat(s) < 0.84, `${s}`);
	assert.equal(bodyBeat(0.3), 0.6);
});
