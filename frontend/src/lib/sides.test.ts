// node --test (npm test): which side a game fights for, and when the picker greys it out.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fullText, gameOpen, sideAllowed, sideOf } from './sides.ts';

test('the cartridge decides the side; Emerald takes the choice', () => {
	assert.equal(sideOf('ruby'), 'magma');
	assert.equal(sideOf('ruby', 'aqua'), 'magma');
	assert.equal(sideOf('sapphire'), 'aqua');
	assert.equal(sideOf('emerald'), undefined);
	assert.equal(sideOf('emerald', 'aqua'), 'aqua');
});

test('a game is open when its side is; Emerald when either is', () => {
	const sides = { magma: { strength: 115, open: false }, aqua: { strength: 100, open: true } };
	assert.equal(gameOpen('ruby', sides), false);
	assert.equal(gameOpen('sapphire', sides), true);
	assert.equal(gameOpen('emerald', sides), true);
	assert.equal(fullText('magma'), 'Magma is full: play Sapphire, or Emerald as Aqua');
});

test('closed sides: Aqua text, Emerald shut for new Pibs, current side stays allowed', () => {
	const closed = { magma: { strength: 1, open: false }, aqua: { strength: 1, open: false } };
	assert.equal(fullText('aqua'), 'Aqua is full: play Ruby, or Emerald as Magma');
	assert.equal(gameOpen('emerald', closed), false);
	assert.equal(gameOpen('ruby', closed, 'magma'), true);
	assert.equal(gameOpen('emerald', closed, 'magma'), true);
	assert.equal(gameOpen('sapphire', closed, 'magma'), false);
	assert.equal(sideAllowed('magma', closed, 'magma'), true);
	assert.equal(sideAllowed('aqua', closed, 'magma'), false);
});
