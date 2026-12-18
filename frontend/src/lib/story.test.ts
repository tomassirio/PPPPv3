import { test } from 'node:test';
import assert from 'node:assert/strict';
import { storyBeat } from './story.ts';

test('Ruby (Aqua) celebrates sabotaging Magma ops', () => {
	const b = storyBeat('mt-chimney', 'ruby', 'aqua');
	assert.ok(b);
	assert.equal(b.chip, 'Team ops');
	assert.equal(b.mood, 'hyped');
	assert.match(b.title, /Maxie.*Mt\. Chimney/);
});

test('Sapphire (Magma) celebrates sabotaging Aqua ops', () => {
	const b = storyBeat('villain-hideout', 'sapphire', 'magma');
	assert.ok(b);
	assert.equal(b.chip, 'Team ops');
	assert.match(b.title, /Aqua Hideout/);
});

test('Emerald wildcards get Team ops on rival ops and Friendly fire on own-team ops', () => {
	const rival = storyBeat('magma-hideout', 'emerald', 'aqua');
	assert.ok(rival);
	assert.equal(rival.chip, 'Team ops');
	assert.equal(rival.mood, 'hyped');

	const ffMagma = storyBeat('magma-hideout', 'emerald', 'magma');
	assert.ok(ffMagma);
	assert.equal(ffMagma.chip, 'Friendly fire');
	assert.equal(ffMagma.mood, 'smug');

	const ffAqua = storyBeat('seafloor-cavern', 'emerald', 'aqua');
	assert.ok(ffAqua);
	assert.equal(ffAqua.chip, 'Friendly fire');
	assert.match(ffAqua.title, /Archie/);

	const pyre = storyBeat('mt-pyre', 'emerald', 'magma');
	assert.ok(pyre);
	assert.equal(pyre.chip, 'Wildcard');
});

test('non-team steps return null', () => {
	assert.equal(storyBeat('badge-1', 'ruby', 'aqua'), null);
	assert.equal(storyBeat('magma-hideout', 'ruby', 'aqua'), null);
	assert.equal(storyBeat('hall-of-fame', 'emerald', 'magma'), null);
});
