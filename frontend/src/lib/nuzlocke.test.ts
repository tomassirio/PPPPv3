// node --test (npm test): Never Taxi's words and the rates after the game clear.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { areaLine, championLine, nameError, playTime, ratesOf } from './nuzlocke.ts';

test('areaLine', () => {
	assert.equal(areaLine({ kind: 'free', area: 'Route 104' }), 'First encounter available');
	assert.equal(areaLine({ kind: 'used', species: 'Wurmple' }), 'Used: Wurmple');
	assert.equal(areaLine({ kind: 'encounter', species: 'Wurmple' }), 'This Wurmple is your encounter here');
	assert.equal(areaLine({ kind: 'shiny' }), "Shiny: catch it, it's free");
	assert.equal(areaLine({ kind: '' }), '');
});

test('nameError', () => {
	assert.equal(nameError('Pip', 'Treecko'), '');
	assert.equal(nameError(' Mr. Pip-2 ', 'Treecko'), '');
	assert.equal(nameError('', 'Treecko'), 'Type a name.');
	assert.equal(nameError('ElevenChars', 'Treecko'), 'Ten characters at most.');
	assert.equal(nameError('Pip😀', 'Treecko'), "Letters, digits, spaces and . , ' ! ? - / only.");
	assert.equal(nameError('TREECKO', 'Treecko'), 'Give it a name of its own.');
});

test('playTime', () => {
	assert.equal(playTime(0), '0:00');
	assert.equal(playTime(12 * 3600 + 5 * 60 + 59), '12:05');
});

test('ratesOf and championLine', () => {
	assert.deepEqual(ratesOf('nuzlocke'), { turf: 1.6, points: 1.6 });
	assert.deepEqual(ratesOf('rookie'), { turf: 0.75, points: 1 });
	assert.deepEqual(ratesOf('nuzlocke', 'nuzlocke'), { turf: 1.6, points: 1 });
	assert.deepEqual(ratesOf('experienced', 'experienced'), { turf: 1.2, points: 1 });
	assert.deepEqual(ratesOf('experienced', 'rookie'), { turf: 1, points: 1 });
	assert.equal(championLine(null), '');
	assert.equal(championLine({ clearedAt: 'x', clearedMode: 'nuzlocke' }), 'Champion: Nuzlocke rules are over. Turf ×1.6 · Points ×1');
	assert.equal(championLine({ clearedAt: 'x', clearedMode: 'experienced' }), 'Champion: Turf ×1.2 · Points ×1');
});
