// node --test (npm test): the turf pages' pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fightingOver, countdown, sparkline, lead, claimed, said, weatherMark } from './turf.ts';
import type { Zone } from './api.ts';

const zone = (id: string, magma: number, aqua: number): Zone => ({
	id, name: id, sea: false, magma, aqua,
	share: magma + aqua ? magma / (magma + aqua) : 0,
	holder: null, contested: false
});

test('fighting over: both sides present, closest to 50% first, at most n', () => {
	const zs = [zone('a', 10, 0), zone('b', 6, 4), zone('c', 5, 5), zone('d', 1, 9), zone('e', 0, 0)];
	assert.deepEqual(fightingOver(zs, 2).map((z) => z.id), ['c', 'b']);
	assert.deepEqual(fightingOver(zs).map((z) => z.id), ['c', 'b', 'd']);
});

test('countdown', () => {
	const now = Date.parse('2026-12-07T10:00:00Z');
	assert.equal(countdown('2026-12-07T10:00:00Z', now), 'now');
	assert.equal(countdown('2026-12-07T09:00:00Z', now), 'now');
	assert.equal(countdown('2026-12-07T10:04:09Z', now), '4m 09s');
	assert.equal(countdown('2026-12-07T13:05:00Z', now), '3h 05m');
	assert.equal(countdown('2026-12-08T12:00:00Z', now), '1d 2h');
});

test('sparkline', () => {
	assert.equal(sparkline([1, 0.5, 0], 100, 40), '0.0,0.0 50.0,20.0 100.0,40.0');
	assert.equal(sparkline([0.5], 100, 40), '0,20.0 100,20.0');
});

test('weather mark: sun for Magma, rain for Aqua, none otherwise', () => {
	assert.equal(weatherMark({ ...zone('a', 1, 0), weather: 'sun' }), '☀︎');
	assert.equal(weatherMark({ ...zone('b', 0, 1), weather: 'rain' }), '☂︎');
	assert.equal(weatherMark(zone('c', 1, 1)), '');
	assert.equal(weatherMark(undefined), '');
});

test('lead', () => {
	assert.deepEqual(lead({ magma: 12.4, aqua: 10 }), { side: 'magma', text: 'Magma by 2' });
	assert.deepEqual(lead({ magma: 1, aqua: 10 }), { side: 'aqua', text: 'Aqua by 9' });
	assert.deepEqual(lead({ magma: 3.2, aqua: 3 }), { side: null, text: 'Tied' });
});

test('claimed', () => {
	assert.equal(claimed({ magma: 13, aqua: 12 }), 52);
	assert.equal(claimed({ magma: 0, aqua: 4 }), 0);
	assert.equal(claimed({ magma: 0, aqua: 0 }), null);
});

test('said', () => {
	assert.equal(said('trainer'), 'beat a trainer');
	assert.equal(said('something new'), 'something new');
});
