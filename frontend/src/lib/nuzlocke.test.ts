// node --test (npm test): USOABDNTT's words and the rates after the game clear.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { middle } from './hoenn.ts';
import { areaLine, areaNames, areaRow, areaShort, areaState, areaWords, areaZone, championLine, hereAt, markAt, pins, playTime, ratesOf } from './nuzlocke.ts';
import type { AreaRow } from './api.ts';

test('areaLine', () => {
	assert.equal(areaLine({ kind: 'free' }), 'Encounter available');
	assert.equal(areaLine({ kind: 'used', species: 'Wurmple' }), 'Encounter used: Wurmple');
	assert.equal(areaLine({ kind: 'encounter', species: 'Wurmple' }), 'Encounter used: Wurmple');
	assert.equal(areaLine({ kind: 'shiny' }), "Shiny: catch it, it's free");
	assert.equal(areaLine({ kind: 'noballs' }), "No Poké Balls yet: this one doesn't count");
	assert.equal(areaLine({ kind: '' }), '');
});

test('areaShort: every kind the line has words for has a badge', () => {
	for (const kind of ['free', 'encounter', 'used', 'shiny', 'static', 'dupe', 'noballs', ''] as const) assert.equal(!!areaShort({ kind, species: 'Lotad' }), !!areaLine({ kind, species: 'Lotad' }), kind);
	assert.deepEqual(areaShort({ kind: 'used', species: 'Lotad' }), { head: 'Encounter used', text: 'Lotad', tone: 'spent' });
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
			[74, 173.5, 98],
			[76, 190.5, 98],
			[59, 14, 238]
		]
	);
});

test('hereAt', () => {
	const rows: AreaRow[] = [
		{ id: 16, name: 'Route 104', x: 0, y: 7, w: 1, h: 3 },
		{ id: 24, name: 'Petalburg Woods', x: 0, y: 7, w: 1, h: 3 }
	];
	assert.equal(hereAt(undefined, rows), undefined);
	// A town without wild Pokémon (not a row): its middle.
	const l = hereAt({ id: 0, name: 'Littleroot Town', x: 4, y: 11, w: 1, h: 1 }, rows);
	assert.equal(l?.name, 'Littleroot Town');
	assert.deepEqual([l?.x, l?.y], [126, 322]);
	// A cave or the like: its door.
	assert.deepEqual(hereAt({ id: 24, name: 'Petalburg Woods', x: 0, y: 7, w: 1, h: 3 }, rows), { x: 14, y: 238, name: 'Petalburg Woods' });
	// Neither a row nor a zone: near its box; no box, no pin.
	assert.equal(hereAt({ id: 70, name: 'Battle Frontier', x: 22, y: 12, w: 2, h: 1 }, rows)?.name, 'Battle Frontier');
	assert.equal(hereAt({ id: 90, name: 'Secret Base', x: 0, y: 0, w: 0, h: 0 }, rows), undefined);
});

test("an area's mark makes room for a cave's pin", () => {
	const mid = middle('route-104')!;
	assert.deepEqual(markAt('route-104', []), mid);
	assert.notDeepEqual(markAt('route-104', [mid]), mid);
	assert.deepEqual(markAt('littleroot', [middle('littleroot')!]), middle('littleroot')); // too small: nowhere to go
});

test('areaRow: one row keeps the word that matters', () => {
	const row = (s: object) => areaRow(s as Parameters<typeof areaRow>[0]);
	assert.deepEqual(row({ kind: 'used', species: 'Shroomish' }), { head: 'Used', text: 'Shroomish', tone: 'spent' });
	assert.deepEqual(row({ kind: 'used' }), { head: '', text: 'Encounter used', tone: 'spent' });
	assert.deepEqual(row({ kind: 'dupe' }), { head: '', text: 'Family owned', tone: 'spent' });
	assert.deepEqual(row({ kind: 'free' }), { head: 'Encounter', text: 'Open', tone: 'open' });
});
