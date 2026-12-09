// node --test (npm test): the Pokédex page's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { DexEntry } from './api.ts';
import { cardNumber, firstLine, inTab, numberOf, race, shown, slotLine, stateOf, tileLabel, totals, when, ranges } from './dex.ts';

const who = { pib: 1, name: 'Ana', side: 'magma' as const, at: '2026-12-08T10:00:00Z' };
const entry = (n: number, hoenn: number, name: string, s: 'caught' | 'seen' | 'missing', mine: DexEntry['mine'] = ''): DexEntry => ({
	n,
	hoenn,
	name,
	tier: 'B',
	points: 45,
	seen: { magma: s === 'missing' ? 0 : 1, aqua: 0 },
	caught: { magma: s === 'caught' ? 1 : 0, aqua: 0 },
	firstSeen: s === 'missing' ? null : who,
	firstCaught: s === 'caught' ? who : null,
	mine
});
const absol = entry(359, 152, 'Absol', 'caught', 'caught');
const pikachu = entry(25, 156, 'Pikachu', 'seen', 'seen');
const mew = entry(151, 0, '', 'missing');
const treecko = entry(252, 1, 'Treecko', 'caught');

test('state, tabs and numbers', () => {
	assert.deepEqual([absol, pikachu, mew].map(stateOf), ['caught', 'seen', 'missing']);
	assert.deepEqual(inTab([absol, pikachu, mew, treecko], 'hoenn').map((e) => e.n), [252, 359, 25]);
	assert.deepEqual(inTab([absol, mew], 'national').map((e) => e.n), [359, 151]);
	assert.equal(numberOf(pikachu, 'hoenn'), '156');
	assert.equal(numberOf(pikachu, 'national'), '025');
});

test('chips and search', () => {
	const all = [absol, pikachu, mew, treecko];
	const pick = (f: Parameters<typeof shown>[1], q = '', tab: 'hoenn' | 'national' = 'national') =>
		all.filter((e) => shown(e, f, q, tab)).map((e) => e.n);
	assert.deepEqual(pick('caught'), [359, 252]);
	assert.deepEqual(pick('seen'), [25]);
	assert.deepEqual(pick('missing'), [151]);
	assert.deepEqual(pick('mine'), [252]);
	assert.deepEqual(pick('all', 'ABS'), [359]);
	assert.deepEqual(pick('all', 'No. 25'), [25]);
	assert.deepEqual(pick('all', '152', 'hoenn'), [359]);
	assert.deepEqual(pick('all', 'mew'), []); // a missing species has no name to find
});

test('totals and the side race', () => {
	const aquaAbsol = { ...absol, caught: { magma: 1, aqua: 2 } };
	assert.deepEqual(totals([aquaAbsol, pikachu, mew]), { seen: 2, caught: 1, of: 3 });
	assert.deepEqual(race([aquaAbsol, pikachu, treecko]), { magma: 2, aqua: 1 });
	// a catch counts as seen even when no sighting was recorded first
	assert.deepEqual(totals([{ ...absol, firstSeen: null }, pikachu, mew]), { seen: 2, caught: 1, of: 3 });
});

test('cardNumber', () => {
	assert.equal(cardNumber({ n: 252, hoenn: 1 }), '#252 · H001');
	assert.equal(cardNumber({ n: 151, hoenn: 0 }), '#151');
});

test('labels, times, slots and the toast', () => {
	assert.equal(tileLabel(absol, 'national'), 'No. 359 Absol, caught, yours');
	assert.equal(tileLabel(pikachu, 'national'), 'No. 025 Pikachu, seen only');
	assert.equal(tileLabel(mew, 'national'), 'No. 151, missing');
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(when(null, now), 'before records');
	assert.equal(when('2026-12-08T10:00:00Z', now), '2h ago');
	assert.equal(when('2026-12-08T12:00:00Z', now), 'just now');
	assert.equal(slotLine({ place: 'Route 119', method: 'Grass', min: 12, max: 14, rate: 12 }), 'Route 119 · Grass · Lv 12–14 · 12%');
	assert.equal(slotLine({ place: 'Route 119', method: 'Feebas tiles', min: 20, max: 20, rate: 50 }), 'Route 119 · Feebas tiles · Lv 20 · 50%');
	assert.equal(firstLine({ name: 'Ana', side: 'magma', species: 359, speciesName: 'Absol' }), 'Magma Ana caught the first Absol');
	assert.equal(firstLine({ name: 'Bo', side: 'aqua', species: 359, speciesName: '' }), 'Aqua Bo caught the first No. 359');
});

test('ranges: jump links 50 numbers each', () => {
	assert.deepEqual(ranges(202).map((r) => r.label), ['001–050', '051–100', '101–150', '151–200', '201–202']);
	assert.equal(ranges(386)[7].from, 351);
});
