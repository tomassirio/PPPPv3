// node --test (npm test): the Veterans page's words.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { action, badgeCounts, playTime, progress, steps, tagParts, title } from './veterans.ts';
import type { VetMon, VetSource } from './api.ts';

const mon: VetMon = { id: 1, dex: 25, species: 'Pikachu', ivs: [], evs: [] };

test('title', () => {
	assert.equal(title({ trainer: 'TUVI', game: 'crystal' }), "TUVI's Crystal");
	assert.equal(title({ trainer: 'AAAA', game: 'red' }), "AAAA's Red");
});

test('action', () => {
	assert.deepEqual(action(mon, true), { label: 'Withdraw', can: true });
	assert.equal(action(mon, false).can, false);
	assert.equal(action({ ...mon, egg: true }, true).label, 'Eggs stay behind');
	assert.equal(action({ ...mon, state: 'full' }, true).label, 'PC full: make room');
	assert.equal(action({ ...mon, state: 'hoenn' }, true).label, 'In Hoenn');
	assert.equal(action({ ...mon, state: 'waiting' }, true).can, false);
});

test('steps: v2 one step with both rewards; v1 two, each with its own state and progress', () => {
	const lock = (need: string, open = false) => ({ open, need, how: 'x', ...(open ? { at: '2026-12-14T12:00:00Z' } : {}) });
	const v2 = { source: 'v2', game: 'crystal', trainer: 'TUVI', caught: 187, seen: 200, party: [mon, { ...mon, egg: true }], boxes: [[mon]], mons: lock('hall_of_fame'), dex: lock('hall_of_fame') } as unknown as VetSource;
	const p = { badges: 5, hallOfFame: false, tower: 4, hoenn: 120 };
	const [one, ...more] = steps(v2, p);
	assert.equal(more.length, 0);
	assert.deepEqual(one.rewards, ['Your 2 Pokémon, each with the PPPPv2 Ribbon', 'The Johto Pokédex: 187 caught, 200 seen']);
	assert.equal(one.line, '5/8 badges · Hall of Fame not yet');
	const v1 = { ...v2, source: 'v1', game: 'red', trainer: 'AAAA', mons: lock('hoenn_dex'), dex: lock('tower21', true) } as unknown as VetSource;
	const [tower, hoenn] = steps(v1, p);
	assert.equal(tower.need, 'tower21');
	assert.equal(tower.open, true);
	assert.match(tower.line, /^Unlocked on 14 Dec 2026 · Pokédex on its way/);
	assert.equal(hoenn.line, 'Hoenn Pokédex 120/200 caught · counts after your Hall of Fame');
	assert.deepEqual(hoenn.rewards, ["AAAA's 2 Pokémon, each with the PPPPv1 Ribbon"]);
	assert.equal(progress('tower21', null)[1], null);
	assert.deepEqual(progress('hall_of_fame', { ...p, hallOfFame: true }), ['Hall of Fame entered', 1]);
});

test('the old trainer card', () => {
	assert.equal(playTime(1928), '32h 08m');
	assert.deepEqual(badgeCounts({ game: 'red', badges: 0xff }), [{ label: 'Badges', n: 8, of: 8 }]);
	assert.deepEqual(badgeCounts({ game: 'crystal', badges: 0x03ff }).map((b) => b.n), [8, 2]);
	assert.deepEqual(badgeCounts({ game: 'gold', badges: null }), []);
});

test('tagParts', () => {
	assert.deepEqual(tagParts({ v1: true, v2: true, title: 'Champion', grade: 'A' }), [
		{ key: 'v2', name: 'PPPPv2', tier: 'Champion · A' },
		{ key: 'v1', name: 'PPPPv1', tier: '' }
	]);
	assert.deepEqual(tagParts(undefined), []);
});
