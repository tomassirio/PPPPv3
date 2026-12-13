// node --test (npm test): Never Taxi's words and the rates after the game clear.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { areaLine, areaNames, areaState, areaWords, areaZone, championLine, pins, playTime, ratesOf } from './nuzlocke.ts';
import type { AreaRow } from './api.ts';

test('areaLine', () => {
	assert.equal(areaLine({ kind: 'free', area: 'Route 104' }), 'First encounter available');
	assert.equal(areaLine({ kind: 'used', species: 'Wurmple' }), 'Encounter used: Wurmple');
	assert.equal(areaLine({ kind: 'encounter', species: 'Wurmple' }), 'Encounter used: Wurmple');
	assert.equal(areaLine({ kind: 'shiny' }), "Shiny: catch it, it's free");
	assert.equal(areaLine({ kind: 'noballs', area: 'Route 101' }), "No Poké Balls yet: this one doesn't count");
	assert.equal(areaLine({ kind: '' }), '');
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

const row = (o: Partial<AreaRow>): AreaRow => ({ id: 1, name: 'Route 104', x: 0, y: 7, w: 1, h: 3, ...o });

test('areaState and areaWords', () => {
	assert.equal(areaState(row({})), 'open');
	assert.equal(areaState(row({ species: 288, speciesName: 'Zigzagoon' })), 'away');
	assert.equal(areaState(row({ species: 265, caught: true })), 'caught');
	assert.equal(areaState(row({ species: 265, caught: true, dead: true })), 'dead');
	assert.equal(areaWords(row({})), 'Not met yet');
	assert.equal(areaWords(row({ species: 288, speciesName: 'Zigzagoon' })), 'Zigzagoon got away');
	assert.equal(areaWords(row({ species: 265, speciesName: 'Wurmple', caught: true, nickname: 'Wiggles' })), 'Caught Wurmple · Wiggles');
	assert.equal(areaWords(row({ species: 265, speciesName: 'Wurmple', caught: true, nickname: 'Wiggles', dead: true })), 'Caught Wurmple · Wiggles fainted');
});

test('areaZone', () => {
	assert.equal(areaZone('Route 104'), 'route-104');
	assert.equal(areaZone('Ever Grande City'), 'ever-grande');
	assert.equal(areaZone('Dewford Town'), 'dewford');
	assert.equal(areaZone('Petalburg Woods'), undefined);
});

test('areaNames: twin names get the route they lie under', () => {
	const rows = [row({ id: 39, name: 'Route 124', x: 20, y: 3, w: 4, h: 3 }), row({ id: 50, name: 'Underwater', x: 20, y: 3, w: 4, h: 3 }), row({ id: 51, name: 'Underwater', x: 9, y: 9 })];
	assert.deepEqual(areaNames(rows).map((r) => r.name), ['Route 124', 'Underwater (Route 124)', 'Underwater']);
});

test('pins: areas off the grid sit at their box, side by side when they share one', () => {
	const rows = [row({}), row({ id: 74, name: 'Fiery Path', x: 6, y: 3, h: 1 }), row({ id: 76, name: 'Jagged Pass', x: 6, y: 3, h: 1 }), row({ id: 59, name: 'Petalburg Woods', x: 0, y: 8, h: 1 })];
	assert.deepEqual(
		pins(rows).map((p) => [p.row.id, p.x, p.y]),
		[
			[74, 6.2, 3.5],
			[76, 6.8, 3.5],
			[59, 0.5, 8.5]
		]
	);
});
