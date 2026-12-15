// node --test (npm test): the turf pages' pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { clock, countdown, sparkline, lead, claimed, said, sourceReason, weatherMark, holderChip, earnsHere, direction, nearestAtRisk, stoodIn, needs, nearest, trend, zoneRows, mapShare, weightPill, seasonBanner, verdict } from './turf.ts';
import type { Zone } from './api.ts';

const zone = (id: string, magma: number, aqua: number): Zone => ({
	id, name: id, sea: false, magma, aqua,
	share: magma + aqua ? magma / (magma + aqua) : 0,
	holder: null, contested: false, weight: 1
});

test('clock', () => {
	const now = Date.parse('2026-12-07T10:00:00Z');
	assert.equal(clock('2026-12-07T09:59:59Z', now), 'now');
	assert.equal(clock('2026-12-07T10:00:09Z', now), '00:00:09');
	assert.equal(clock('2026-12-08T13:05:01Z', now), '1d 03:05:01');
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
	assert.equal(said('invasion'), 'won an invasion');
	assert.equal(said('something new'), 'something new');
});

test('sourceReason', () => {
	assert.equal(sourceReason('catch', 1), '1 catch');
	assert.equal(sourceReason('catch', 3), '3 catches');
	assert.equal(sourceReason('invasion', 1), '1 invasion');
	assert.equal(sourceReason('invasion', 2), '2 invasions');
	assert.equal(sourceReason('presence', 5), 'Time here');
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
			{ label: 'A catch here', short: 'Catch', pts: 1 },
			{ label: 'A trainer beaten here', short: 'Trainer', pts: 2 },
			{ label: 'A badge (Rustboro Gym)', short: 'Badge', pts: 10, badge: 1 }
		],
		bonus: { label: 'Magma on land', mult: '×1.15' }
	});
	assert.equal(earnsHere(rustboro, 'aqua').bonus, null);
	assert.deepEqual(earnsHere({ id: 'oldale', name: 'Oldale Town', sea: false }, 'aqua').lines[2], { label: 'A badge (Oldale has no gym)', short: 'Badge', pts: 0 });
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

test('needs: contested against us, then closest to flipping, then the nearest unclaimed; three at most', () => {
	const c = { ...zone('route-103', 52, 48), contested: true }; // against Aqua
	const close = zone('route-101', 40, 60);
	const far = zone('ever-grande', 90, 10);
	const open1 = zone('route-102', 0, 0);
	const open2 = zone('petalburg', 0, 0);
	assert.deepEqual(needs([far, close, c, open1, open2], 'aqua', 'oldale').map((n) => [n.zone.id, n.why]), [
		['route-103', 'Contested against us'],
		['route-101', 'Closest to flipping'],
		['ever-grande', 'Closest to flipping']
	]);
	// Nothing touched: the unclaimed nearest Oldale.
	assert.deepEqual(needs([open2, open1], 'magma', 'oldale').map((n) => n.zone.id), ['route-102', 'petalburg']);
	assert.equal(needs([open2], 'magma', null)[0].why, 'Nearest unclaimed');
	// Weight × closeness: Ever Grande (×5) at 90/10 outranks Route 101 at 40/60; an unclaimed ×3 town first.
	const heavy = { ...far, weight: 5 };
	assert.deepEqual(needs([close, heavy], 'aqua', null).map((n) => n.zone.id), ['ever-grande', 'route-101']);
	assert.deepEqual(needs([open1, { ...open2, weight: 3 }], 'magma', 'oldale').map((n) => n.zone.id), ['petalburg', 'route-102']);
});

test('map share, weight pills and the season banner', () => {
	assert.deepEqual(mapShare({ magma: 0.463, aqua: 0.41 }), { magma: 46, aqua: 41, text: 'Magma 46% · Aqua 41%' });
	assert.deepEqual(mapShare({ magma: 0.305, aqua: 0.695 }), { magma: 31, aqua: 69, text: 'Magma 31% · Aqua 69%' });
	assert.equal(weightPill({ weight: 1 }), '');
	assert.equal(weightPill({ weight: 3 }), '×3');
	const s = { n: 3, from: '2026-12-28T03:00:00Z', to: '2027-01-04T03:00:00Z' };
	assert.equal(seasonBanner(s, Date.parse('2026-12-30T12:00:00Z')), 'Season 3 · Started Dec 28 · 4 days left');
	assert.equal(seasonBanner(s, Date.parse('2027-01-02T12:00:00Z')), 'Season 3 · Started Dec 28 · 1 day left');
	assert.equal(seasonBanner(s, Date.parse('2027-01-03T22:00:00Z')), 'Season 3 · Started Dec 28 · 5h 00m left');
	assert.equal(seasonBanner(s, Date.parse('2026-12-26T03:00:00Z')), 'Season 3 · Starts Dec 28 (2d 0h)');
});

test('nearest, trend and the All zones table', () => {
	const zs = [zone('ever-grande', 1, 0), zone('route-101', 1, 1), { ...zone('route-103', 5, 5), contested: true, sea: true }];
	assert.deepEqual(nearest(zs, 'oldale', 2).map((z) => z.id), ['route-101', 'route-103']);
	assert.deepEqual(nearest(zs, null, 2), []);
	assert.equal(trend({ ...zone('x', 6, 4), weekAgo: 0.5 }, 'magma'), 'rising');
	assert.equal(trend({ ...zone('x', 6, 4), weekAgo: 0.5 }, 'aqua'), 'falling');
	assert.equal(trend({ ...zone('x', 6, 4), weekAgo: 0.59 }, 'aqua'), 'steady');
	assert.equal(trend(zone('x', 6, 4), 'aqua'), 'steady');
	assert.deepEqual(zoneRows(zs, 'all', null).map((z) => z.id), ['route-103', 'ever-grande', 'route-101']);
	assert.deepEqual(zoneRows(zs, 'sea', null).map((z) => z.id), ['route-103']);
	assert.deepEqual(zoneRows(zs, 'land', null).map((z) => z.id), ['ever-grande', 'route-101']);
	assert.equal(zoneRows(zs, 'near', 'oldale').length, 3);
	assert.deepEqual(zoneRows([...zs, { ...zone('sootopolis', 0, 0), weight: 5 }], 'all', null)[0].id, 'sootopolis'); // heaviest first
});

test('verdict', () => {
	assert.deepEqual(verdict({ magma: 0, aqua: 0, holder: null }), { side: null, short: 'No points yet', rest: 'the first catch claims it', count: false });
	assert.deepEqual(verdict({ magma: 2, aqua: 5.2, holder: 'magma' }), { side: 'aqua', short: 'Aqua takes it', rest: 'ahead by 3.2', count: true });
	assert.deepEqual(verdict({ magma: 20, aqua: 8, holder: 'magma' }), { side: 'magma', short: 'Magma keeps it', rest: 'ahead by 12', count: true });
	assert.equal(verdict({ magma: 0.01, aqua: 0, holder: null }).short, 'Magma claims it');
	assert.equal(verdict({ magma: 0.01, aqua: 0, holder: null }).rest, 'ahead by 0.1'); // never "0.0"
	assert.deepEqual(verdict({ magma: 3, aqua: 3, holder: 'aqua' }), { side: 'aqua', short: 'Tied', rest: 'Aqua keeps it unless someone scores', count: false });
	assert.equal(verdict({ magma: 3, aqua: 3, holder: null }).rest, 'the next point claims it');
});
