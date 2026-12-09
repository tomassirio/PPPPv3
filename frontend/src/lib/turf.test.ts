// node --test (npm test): the turf pages' pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fightingOver, countdown, sparkline, lead, claimed, said, weatherMark, holderChip, earnsHere, direction, nearestAtRisk, stoodIn } from './turf.ts';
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

test('holder chip: contested first, then the holder, else nobody', () => {
	assert.deepEqual(holderChip({ holder: 'magma', contested: true }), { side: null, text: 'Contested' });
	assert.deepEqual(holderChip({ holder: 'aqua', contested: false }), { side: 'aqua', text: 'Aqua holds' });
	assert.deepEqual(holderChip({ holder: null, contested: false }), { side: null, text: 'Nobody yet' });
});

test('earns here: a badge only in a gym town, the home bonus by side and ground', () => {
	const rustboro = { id: 'rustboro', name: 'Rustboro City', sea: false };
	assert.deepEqual(earnsHere(rustboro, 'magma'), {
		lines: [
			{ label: 'A catch here', pts: 1 },
			{ label: 'A trainer beaten here', pts: 2 },
			{ label: 'A badge (Rustboro Gym)', pts: 10 }
		],
		bonus: { label: 'Magma on land', mult: '×1.15' }
	});
	assert.equal(earnsHere(rustboro, 'aqua').bonus, null);
	assert.deepEqual(earnsHere({ id: 'oldale', name: 'Oldale Town', sea: false }, 'aqua').lines[2], { label: 'A badge (Oldale has no gym)', pts: 0 });
	const r105 = earnsHere({ id: 'route-105', name: 'Route 105', sea: true }, 'aqua');
	assert.equal(r105.lines[2].pts, 0);
	assert.deepEqual(r105.bonus, { label: 'Aqua at sea', mult: '×1.3' });
});

test('direction on the turf map', () => {
	assert.equal(direction('oldale', 'route-103'), 'north-east'); // as the turf map draws it
	assert.equal(direction('oldale', 'route-101'), 'south');
	assert.equal(direction('petalburg', 'oldale'), 'east');
	assert.equal(direction('oldale', 'nowhere'), '');
});

test('nearest at risk: our share 55% or less, contested first, then the nearest; never here', () => {
	const c = (z: Zone) => ({ ...z, contested: z.share >= 0.45 && z.share <= 0.55 && z.magma > 0 && z.aqua > 0 });
	const zs = [
		c(zone('oldale', 1, 9)),
		c(zone('route-103', 2, 8)), // Magma behind, next door
		c(zone('route-101', 9, 1)), // safe for Magma
		c(zone('ever-grande', 5, 5)), // contested, far
		c(zone('littleroot', 0, 0)) // nobody's
	];
	assert.equal(nearestAtRisk(zs, 'oldale', 'magma')?.id, 'ever-grande');
	assert.equal(nearestAtRisk(zs.slice(0, 3), 'oldale', 'magma')?.id, 'route-103');
	assert.equal(nearestAtRisk(zs.slice(0, 3), 'oldale', 'aqua')?.id, 'route-101');
	assert.equal(nearestAtRisk([zs[2]], 'oldale', 'magma'), null);
});

test('stood in: a zone moves the card, a map of no zone keeps the last one, off', () => {
	assert.equal(stoodIn(null, ''), null);
	const oldale = stoodIn(null, 'oldale');
	assert.deepEqual(oldale, { zone: 'oldale', off: false });
	assert.deepEqual(stoodIn(oldale, ''), { zone: 'oldale', off: true });
	assert.deepEqual(stoodIn(stoodIn(oldale, ''), 'route-101'), { zone: 'route-101', off: false });
});
