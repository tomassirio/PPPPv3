// node --test (npm test): the turf pages' pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Zone } from './api.ts';
import { atCount, call, canSeeEnemies, clock, countdown, gateWait, lead, claimed, said, sourceReason, holderChip, heldBy, earnsHere, direction, nearestAtRisk, stoodIn, needs, nearest, mapShare, ink, closest, status, oneMore, holderAt, shareAtCount, nightOf, part, painted, weightMark, weightPill, seasonBanner, verdict } from './turf.ts';
import type { Rules, Zone } from './api.ts';

const zone = (id: string, magma: number, aqua: number): Zone => ({
	id, name: id, sea: false, magma, aqua,
	share: magma + aqua ? magma / (magma + aqua) : 0,
	holder: null, contested: false, weight: 1, baseWeight: 1
});

test('clock', () => {
	const now = Date.parse('2026-12-07T10:00:00Z');
	assert.equal(clock('2026-12-07T09:59:59Z', now), 'now');
	assert.equal(clock('2026-12-07T10:00:09Z', now), '00:00:09');
	assert.equal(clock('2026-12-08T13:05:01Z', now), '1d 03:05:01');
});

test('gateWait', () => {
	const now = Date.parse('2026-12-28T20:00:00Z');
	assert.equal(gateWait('2026-12-28T19:00:00Z', now), 3000);
	assert.equal(gateWait('2026-12-28T20:01:00Z', now), 63_000);
	assert.equal(gateWait('2027-02-15T03:00:00Z', now), 2 ** 31 - 1); // over it, setTimeout fires at once
});

test('countdown', () => {
	const now = Date.parse('2026-12-07T10:00:00Z');
	assert.equal(countdown('2026-12-07T10:00:00Z', now), 'now');
	assert.equal(countdown('2026-12-07T09:00:00Z', now), 'now');
	assert.equal(countdown('2026-12-07T10:04:09Z', now), '4m 09s');
	assert.equal(countdown('2026-12-07T13:05:00Z', now), '3h 05m');
	assert.equal(countdown('2026-12-08T12:00:00Z', now), '1d 2h');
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
	assert.deepEqual(heldBy({ holder: 'magma', contested: false }), { side: 'magma', text: 'Held by Magma' });
	assert.deepEqual(heldBy({ holder: 'aqua', contested: true }), { side: null, text: 'Contested' });
	assert.equal(heldBy({ holder: null, contested: false }), null);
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
	assert.equal(weightPill({ weight: 10 }), '×10'); // a season's ×10 zone
	const s = { n: 3, from: '2026-12-28T03:00:00Z', to: '2027-01-04T03:00:00Z' };
	assert.equal(seasonBanner(s, Date.parse('2026-12-30T12:00:00Z')), 'Season 3 · Started Dec 28 · 4 days left');
	assert.equal(seasonBanner(s, Date.parse('2027-01-02T12:00:00Z')), 'Season 3 · Started Dec 28 · 1 day left');
	assert.equal(seasonBanner(s, Date.parse('2027-01-03T22:00:00Z')), 'Season 3 · Started Dec 28 · 5h 00m left');
	assert.equal(seasonBanner(s, Date.parse('2026-12-26T03:00:00Z')), 'Season 3 · Starts Dec 28 (2d 0h)');
});

test('nearest', () => {
	const zs = [zone('ever-grande', 1, 0), zone('route-101', 1, 1), { ...zone('route-103', 5, 5), contested: true, sea: true }];
	assert.deepEqual(nearest(zs, 'oldale', 2).map((z) => z.id), ['route-101', 'route-103']);
	assert.deepEqual(nearest(zs, null, 2), []);
});

const at = (id: string, holder: Zone['holder'], magma: number, aqua: number, next: Zone['holder'] = holderAt(magma, aqua, holder)): Zone => ({
	...zone(id, magma, aqua), holder, count: { magma, aqua, holder: next }
});

test('holderAt: the count rule', () => {
	assert.equal(holderAt(0, 0, 'magma'), null);
	assert.equal(holderAt(3, 2, null), 'magma');
	assert.equal(holderAt(2, 2, 'aqua'), 'aqua');
});

test('ink: flips and contested come from the count, not the live split', () => {
	const held = at('route-101', 'magma', 9, 11);
	assert.deepEqual([ink(held).next, ink(held).flips, ink(held).contested, ink(held).gap], ['aqua', true, true, 2]);
	const day1 = at('route-101', null, 3, 0);
	assert.deepEqual([ink(day1).next, ink(day1).flips, ink(day1).share], ['magma', false, 1]); // day 1: nothing to flip
	assert.equal(ink(at('route-101', null, 0, 0)).share, null);
	// Without a count (a zone page's view): the live points.
	assert.equal(ink({ ...zone('x', 1, 4), holder: 'magma' }).flips, true);
});

test('closest: nearest an even split, unscored left out', () => {
	const zs = [at('a', null, 9, 1), at('b', null, 5, 5), { ...at('c', null, 6, 4), weight: 3 }, at('d', null, 4, 6), at('e', null, 0, 0)];
	assert.deepEqual(closest(zs, 3).map((z) => z.id), ['b', 'c', 'd']);
});

test('shareAtCount', () => {
	assert.deepEqual(shareAtCount([{ ...at('a', null, 1, 0), weight: 41 }, at('b', 'magma', 1, 3)], 82), { magma: 50, aqua: 1 });
});

test('status in plain words', () => {
	assert.match(status(at('x', null, 0, 0), 'magma'), /Nobody has scored/);
	assert.equal(status(at('x', null, 6, 2), 'magma'), 'Nobody holds it yet. Your side takes it at the count, ahead by 4.');
	assert.equal(status(at('x', 'magma', 9, 11), 'magma'), 'Aqua takes it from your side at the count, ahead by 2. Too close to call.');
	assert.equal(status(at('x', 'aqua', 2, 12), null), 'Aqua keeps it at the count, ahead by 10.');
});

const rules = {
	points: { catch: 1, trainer: 2, badge: 10, blackout: 1, invasion: 10, ghost: 5 },
	home: { magma: 1.15, aqua: 1.3 },
	handicap: { magma: 1, aqua: 1.2 },
	contested: [0.45, 0.55],
	example: { rate: 1 }
} as unknown as Rules;

test('oneMore: what one action does, by the rules', () => {
	// Magma on land, 1 behind: a catch (1.15) takes it, a trainer (2.3) too, a ghost (5.8 after rounding 5.75).
	const z = at('route-101', null, 4, 5);
	const acts = oneMore(z, rules, 'magma');
	assert.deepEqual(acts.map((a) => [a.key, a.add, a.verdict]), [['catch', 1.2, 'takes'], ['trainer', 2.3, 'takes'], ['ghost', 5.8, 'takes']]);
	// Holding it and about to lose it: one action saves it.
	assert.equal(oneMore(at('route-101', 'magma', 4, 5), rules, 'magma')[1].verdict, 'saves');
	// Far behind: short, by how much.
	assert.equal(oneMore(at('route-101', 'aqua', 0, 20), rules, 'magma')[0].note, '18.8 short');
	// Aqua at sea with the handicap: 1 × 1.3 × 1.2; already ahead.
	const sea = { ...at('route-124', 'aqua', 1, 9), sea: true };
	assert.deepEqual(oneMore(sea, rules, 'aqua').map((a) => [a.add, a.verdict]), [[1.6, 'keeps'], [3.1, 'keeps'], [7.8, 'keeps']]);
	// A ×10 jackpot zone taken swings 10 of the map's weight.
	const r = { ...rules, mapWeight: 91 } as Rules;
	assert.deepEqual(oneMore({ ...z, weight: 10, jackpot: true }, r, 'magma').map((a) => a.swing), [11, 11, 11]);
	assert.equal(oneMore(at('route-101', 'aqua', 0, 20), r, 'magma')[0].swing, 0);
});

test('painted and the weight mark', () => {
	assert.equal(painted({ holder: 'magma', contested: false }), 'magma');
	assert.equal(painted({ holder: 'magma', contested: true }), null);
	assert.equal(painted({ holder: null, contested: false }), null);
	assert.equal(weightMark({ weight: 10, jackpot: true }), '×10');
	assert.equal(weightMark({ weight: 1 }), '');
});

test('nightOf', () => {
	const s = { from: '2026-12-13T00:00:00Z' };
	assert.equal(nightOf(s, '2026-12-14T00:00:00Z', 7), 'Night 1 of 7');
	assert.equal(nightOf(s, '2026-12-17T00:00:00Z', 7), 'Night 4 of 7');
	assert.equal(nightOf(s, '2026-12-13T00:00:00Z', 7), '');
	assert.equal(nightOf(null, '2026-12-17T00:00:00Z', 7), '');
});

test('part: the share of a zone, from its own end', () => {
	assert.deepEqual(part('route-102', 'magma', 0.25), { x: 56, y: 252, w: 14, h: 28, tall: false });
	assert.deepEqual(part('route-102', 'aqua', 0.25), { x: 98, y: 252, w: 14, h: 28, tall: false });
	assert.deepEqual(part('route-110', 'aqua', 0.5), { x: 224, y: 238, w: 28, h: 42, tall: true }); // tall: from the south
	assert.equal(part('littleroot', 'magma', 0).w, 0);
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

test('canSeeEnemies: visible in own-held or contested zones only, never untaken or enemy-held', () => {
	assert.equal(canSeeEnemies({ holder: 'aqua', magma: 10, aqua: 0 }, 'aqua'), true);
	assert.equal(canSeeEnemies({ holder: 'magma', magma: 5, aqua: 5 }, 'aqua'), true);
	assert.equal(canSeeEnemies({ holder: null, magma: 5, aqua: 5 }, 'aqua'), true);
	assert.equal(canSeeEnemies({ holder: null, magma: 0, aqua: 0 }, 'aqua'), false);
	assert.equal(canSeeEnemies({ holder: null, magma: 10, aqua: 0 }, 'aqua'), false);
	assert.equal(canSeeEnemies({ holder: 'magma', magma: 10, aqua: 2 }, 'aqua'), false);
	assert.equal(canSeeEnemies({ holder: 'aqua', magma: 5, aqua: 5 }, null), false);
});

test('atCount: the verdict follows the count’s ink when the brain sends it', () => {
	const z = { magma: 10, aqua: 2, holder: 'magma', count: { magma: 3, aqua: 5 } } as const;
	const v = atCount(z as unknown as Parameters<typeof atCount>[0]);
	assert.deepEqual([v.side, v.short], ['aqua', 'Aqua takes it']);
});

test('call: what a side should do, by the lead and not only the band', () => {
	const z = (magma: number, aqua: number) => ({ ...zone('z', magma, aqua), holder: null });
	assert.equal(call(z(0, 0), 'magma').text, 'Claim it');
	assert.equal(call(z(50, 50), 'magma').text, 'Too close');
	assert.equal(call(z(83, 17), 'magma').text, 'Defend it');
	assert.equal(call(z(83, 17), 'aqua').text, 'Take it back');
});

test('won: every source that pays a moment has its words', async () => {
	const { won } = await import('./turf.ts');
	for (const [source, text] of [['catch', 'Pokémon caught'], ['trainer', 'Trainer beaten'], ['badge', 'Badge won'], ['ghost', 'Ghost beaten'], ['invasion', 'Invasion won']]) assert.equal(won(source).text, text);
});
