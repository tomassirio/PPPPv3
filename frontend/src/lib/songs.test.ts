import assert from 'node:assert/strict';
import { test } from 'node:test';
import { songName } from './songs.ts';

test('songs by number: shared up to 456, then each game its own', () => {
	assert.equal(songName('ruby', 359), 'Route 101');
	assert.equal(songName('emerald', 474), 'Battle! Wild Pokémon');
	assert.equal(songName('sapphire', 457), 'Battle! Wild Pokémon');
	assert.equal(songName('emerald', 457), 'Battle Frontier');
	assert.equal(songName('emerald', 9999), '');
});
