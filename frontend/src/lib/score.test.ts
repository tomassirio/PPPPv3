// node --test (npm test): the scoreboard's and trainer card's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { badgeList, bars, sourceLabel, tierColour, whereLine } from './score.ts';

test('bars: each part as its share of 1000, clamped to its maximum', () => {
	const b = bars({ story: 200, pokedex: 100, team: 0, keyItems: 50, side: 999, rarities: 25 });
	assert.deepEqual(
		b.map((x) => [x.key, x.width]),
		[['story', 20], ['pokedex', 10], ['team', 0], ['keyItems', 5], ['side', 10], ['rarities', 2.5]]
	);
	assert.equal(b.reduce((n, x) => n + x.max, 0), 1000);
});

test('whereLine: playing, just now, or how long ago', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(whereLine({ zone: 'Route 110', online: true, at: '2026-12-08T10:00:00Z' }, now), 'Route 110 · playing');
	assert.equal(whereLine({ zone: 'Route 110', online: false, at: '2026-12-08T10:00:00Z' }, now), 'Route 110 · 2h ago');
	assert.equal(whereLine({ online: false, at: '2026-12-08T12:00:00Z' }, now), 'Off the map · just now');
});

test('labels, colours and badges', () => {
	assert.equal(sourceLabel('first_badge'), 'First on the server to a badge');
	assert.equal(sourceLabel('club_win'), 'club_win');
	assert.equal(tierColour.A, '#F2C94C');
	assert.deepEqual(badgeList(0b101), [true, false, true, false, false, false, false, false]);
});
