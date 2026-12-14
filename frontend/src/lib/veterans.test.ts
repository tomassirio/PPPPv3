// node --test (npm test): the Veterans page's words.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { action, dexLine, title } from './veterans.ts';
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

test('dexLine', () => {
	const s = { source: 'v2', caught: 187, seen: 200, dexAt: null } as unknown as VetSource;
	assert.equal(dexLine(s), 'Johto Pokédex: 187 caught, 200 seen');
	assert.match(dexLine({ ...s, dexAt: '2026-12-14T12:00:00Z' }), /^Johto Pokédex 187\/251 brought over on 14 Dec 2026$/);
	assert.match(dexLine({ ...s, source: 'v1', caught: 69 }), /^Kanto Pokédex: 69/);
});
