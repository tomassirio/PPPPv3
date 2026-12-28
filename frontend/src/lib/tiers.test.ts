// node --test (npm test): the tier ladder's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ladder, locked, rankOf, tierUp, within, tierLines, formatTier } from './tiers.ts';

test('tierUp: plays nothing when the grade was seen, or is lower', () => {
	assert.equal(tierUp('C', 'C'), null);
	assert.equal(tierUp('A', 'B'), null);
	assert.equal(tierUp(undefined, 'F'), null);
	assert.equal(tierUp('', 'F'), null);
});
test('tierUp: plays one step: short up to B, then the big three', () => {
	assert.deepEqual(tierUp('F', 'E'), { from: 'F', to: 'E', moment: 'short', chain: [] });
	assert.equal(tierUp('C', 'B')?.moment, 'short');
	assert.equal(tierUp('B', 'A')?.moment, 'champ');
	assert.equal(tierUp('A', 'S')?.moment, 'legend');
	assert.deepEqual(tierUp('S', 'S+'), { from: 'S', to: 'S+', moment: 'master', chain: [] });
});
test('tierUp: plays only the highest step of several, with the chain', () => {
	assert.deepEqual(tierUp(undefined, 'C'), { from: 'D', to: 'C', moment: 'short', chain: ['F', 'E', 'D', 'C'] });
	assert.deepEqual(tierUp('B', 'S'), { from: 'A', to: 'S', moment: 'legend', chain: ['B', 'A', 'S'] });
});
test('tierUp: ignores a grade it does not know', () => {
	assert.equal(tierUp('C', 'Z'), null);
});

test('ladder: is score.Title in order', () => {
	assert.equal(ladder.map((t) => t.grade).join(' '), 'F E D C B A S S+');
	assert.equal(rankOf('S+'), 7);
	assert.equal(rankOf('?'), 0);
});
test('within: fills a tier to the next floor, the top to 1000', () => {
	assert.equal(within(250, 'D'), 50);
	assert.equal(within(960, 'S+'), 50);
	assert.equal(within(99, 'F'), 99);
});
test('locked: locks the next tier only at its floor without the game', () => {
	assert.deepEqual(locked(612, 'B'), { name: 'Champion', needs: 'Hall of Fame' });
	assert.equal(locked(590, 'B'), null);
	assert.deepEqual(locked(930, 'S'), { name: 'Pokémon Master', needs: 'Hoenn Dex' });
	assert.equal(locked(330, 'D'), null);
	assert.equal(locked(999, 'S+'), null);
});

test("tierLines: the side's host leads, the other teases, both sign off", () => {
	const l = tierLines('aqua', 'C', 305);
	assert.equal(l.length, 3);
	assert.equal(l[0].host, 'reef');
	assert.equal(l[0].text, 'Aqua Gym Leader! 305 points: the Amethyst is yours, grade C.');
	assert.equal(l[1].host, 'cinder');
	assert.deepEqual(l[2].duet, ['YOU ARE NOW', 'A GYM LEADER!']);
	assert.deepEqual(tierLines('magma', 'B', 452)[2].duet, ['YOU ARE NOW', 'AN ELITE FOUR!']);
	assert.ok(l[0].set.reveal && !l[1].set.reveal && l[0].view === l[1].view); // the curtain once, the stone stays
	assert.ok(!l[0].set.party && tierLines('magma', 'A', 604)[0].set.party === 'magma'); // the party from Champion up
	assert.match(tierLines('magma', 'A', 604, ['B', 'C', 'A'])[0].text, /Climbed B → C → A in one go!$/);
});
test('formatTier: title, stone and grade in gold, the score a number', () => {
	const kinds = formatTier('Magma Gym Leader! 305 points: the Amethyst is yours, grade C.').filter((t) => t.kind !== 'plain');
	assert.deepEqual(
		kinds.map((t) => [t.kind, t.text]),
		[
			['magma', 'Magma'],
			['gold', 'Gym Leader'],
			['num', '305 points'],
			['gold', 'Amethyst'],
			['gold', 'grade C']
		]
	);
});
