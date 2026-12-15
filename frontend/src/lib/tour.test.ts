import { test } from 'node:test';
import assert from 'node:assert/strict';
import { steps } from './tour.ts';

test('the tour walks the real screens and ends on /play', () => {
	const s = steps('aqua', 'sapphire', false);
	assert.deepEqual(
		s.map((x) => x.href),
		['/play', '/turf', '/team', '/scoreboard', '/hall', '/dex', '/alerts', '/play', '/play']
	);
	assert.equal(s[0].title, 'You are Team Aqua');
	assert.match(s[0].text, /Sapphire/);
	assert.ok(s.every((x) => x.spot.length > 0));
	assert.equal(s.at(-1)?.whatNow, true);
});

test('only a Rookie hears about Help me and mentors', () => {
	assert.match(steps('magma', 'ruby', true).at(-1)!.text, /Help me/);
	assert.doesNotMatch(steps('magma', 'ruby', false).at(-1)!.text, /Help me/);
});
