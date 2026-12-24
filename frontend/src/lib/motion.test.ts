// node --test (npm test): the moments' pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { flipped, flipNews, gainText, newRecords, odoText, states, swings, warMoment, zoneState } from './motion.ts';
import type { PibRecord, Zone } from './api.ts';

const zone = (id: string, holder: Zone['holder'], contested = false): Zone => ({ id, name: id, sea: false, magma: 1, aqua: 1, share: 0.5, holder, contested, weight: 1, baseWeight: 1 });

test('zoneState', () => {
	assert.equal(zoneState(zone('a', 'aqua')), 'aqua');
	assert.equal(zoneState(zone('a', 'aqua', true)), 'contested');
	assert.equal(zoneState(zone('a', null)), 'nobody');
});

test('flipped: a side took it from another state; new zones and losses to nobody never flip', () => {
	const seen = states([zone('a', 'magma'), zone('b', null), zone('c', 'aqua'), zone('d', 'aqua', true), zone('e', 'aqua')]);
	const now = [zone('a', 'aqua'), zone('b', 'magma'), zone('c', 'aqua'), zone('d', 'magma'), zone('e', null), zone('f', 'magma')];
	assert.deepEqual(flipped(seen, now).map((z) => z.id), ['a', 'b', 'd']);
	assert.deepEqual(flipped({}, now), []);
});

test('flipNews', () => {
	assert.equal(flipNews([]), '');
	assert.equal(flipNews([{ name: 'Littleroot Town', holder: 'aqua' }]), 'Aqua took Littleroot Town!');
	assert.equal(flipNews([{ name: 'Route 104', holder: 'magma' }, { name: 'X', holder: 'aqua' }, { name: 'Y', holder: 'aqua' }]), 'Magma took Route 104 and 2 more!');
});

test('newRecords: #1 now, not then, seen before', () => {
	const r = (id: string, rank: number, at: string | null = '2026-12-14T10:00:00Z') => ({ id, name: id, low: false, value: 1, rank, at }) as PibRecord;
	const seen = { catches: 2, owned: 1, tower: 0 };
	const recs = [r('catches', 1), r('owned', 1), r('tower', 1), r('shinies', 1), r('streak', 0, null)];
	assert.deepEqual(newRecords(seen, recs).map((x) => x.id), ['catches', 'tower']);
});

test('swings: team alerts that bubble, once a minute', () => {
	assert.equal(swings('flip', true, 0, 100_000), true);
	assert.equal(swings('help', true, 50_000, 100_000), false);
	assert.equal(swings('help', true, 40_000, 100_000), true);
	assert.equal(swings('flip', false, 0, 100_000), false);
	assert.equal(swings('dm', true, 0, 100_000), false);
});

test('odoText and gainText', () => {
	assert.equal(odoText(290), '290');
	assert.equal(odoText(12.25), '12.3');
	assert.equal(odoText(12, 1), '12.0');
	assert.equal(gainText(3), '+3');
	assert.equal(gainText(1.15), '+1.2');
	assert.equal(gainText(0.30000000000000004), '+0.3');
	assert.equal(gainText(0), '');
	assert.equal(gainText(-2), '');
});

test('warMoment', () => {
	const at = (magma: number, aqua: number) => ({ magma, aqua });
	assert.equal(warMoment(at(44, 42), at(44, 42), 'magma'), null);
	assert.equal(warMoment(at(44, 42), at(45, 43), 'magma'), null); // both took unheld land
	assert.deepEqual(warMoment(at(44, 42), at(46, 40), 'magma'), { kind: 'gain', lead: false, on: 'magma', delta: 2 });
	assert.deepEqual(warMoment(at(44, 42), at(46, 40), 'aqua'), { kind: 'loss', lead: false, on: 'aqua', delta: -2 });
	// they took land nobody held: your number stands, your margin does not
	assert.deepEqual(warMoment(at(44, 40), at(44, 42), 'magma'), { kind: 'loss', lead: false, on: 'aqua', delta: 2 });
	// the lead, both ways and through a tie
	assert.deepEqual(warMoment(at(44, 42), at(42, 44), 'magma'), { kind: 'loss', lead: true, on: 'magma', delta: -2 });
	assert.deepEqual(warMoment(at(44, 42), at(42, 44), 'aqua'), { kind: 'gain', lead: true, on: 'aqua', delta: 2 });
	assert.equal(warMoment(at(43, 43), at(44, 43), 'magma')?.lead, true);
	assert.equal(warMoment(at(44, 43), at(43, 43), 'magma')?.lead, false);
});
