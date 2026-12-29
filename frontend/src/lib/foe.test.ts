import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chipLine, dexBadgeMeta, hpBar, hpLine, lanes, moveFacts, natureLine, stars } from './foe.ts';
import type { FoeMon } from './api.ts';

const geodude = { name: 'Geodude', level: 12, hp: 15, maxHp: 33, status: 'PAR' } as FoeMon;

test('the HP bar and line read like the battle box', () => {
	assert.deepEqual(hpBar(geodude), { pct: 45, kind: 'mid' });
	assert.deepEqual(hpBar({ hp: 33, maxHp: 33 }), { pct: 100, kind: 'ok' });
	assert.deepEqual(hpBar({ hp: 3, maxHp: 33 }), { pct: 9, kind: 'low' });
	assert.deepEqual(hpBar({ hp: 0, maxHp: 0 }), { pct: 0, kind: 'low' });
	assert.equal(hpLine(geodude), '15/33 · PAR');
	assert.equal(hpLine({ hp: 0, maxHp: 102 }), '0/102');
	assert.equal(chipLine(geodude), 'Geodude Lv 12 · 45%');
});

test('stars, natures and moves in words', () => {
	assert.equal(stars(2), '★★☆');
	assert.equal(stars(0), '☆☆☆');
	assert.equal(natureLine({ name: 'Jolly', up: 'Spe', down: 'SpA' }), '+Spe −SpA');
	assert.equal(natureLine({ name: 'Docile' }), '');
	assert.deepEqual(moveFacts({ name: 'Tackle', type: 'Normal', power: 35, accuracy: 95, pp: 30, maxPp: 35 }), { power: '35', accuracy: '95%', pp: '30/35' });
	assert.deepEqual(moveFacts({ name: 'Howl', type: 'Normal', power: 0, accuracy: 0, pp: 40, maxPp: 40 }), { power: 'Status', accuracy: '—', pp: '40/40' });
	assert.equal(moveFacts({ name: 'Seismic Toss', type: 'Fighting', power: 1, accuracy: 100, pp: 20, maxPp: 20 }).power, '?');
});

test('wild encounter dex badge metadata', () => {
	assert.equal(dexBadgeMeta('dupe')?.label, 'Family owned');
	assert.equal(dexBadgeMeta('team-new', 'aqua')?.label, 'First for Aqua');
	assert.equal(dexBadgeMeta('team-new')?.label, 'First for your side');
	assert.equal(dexBadgeMeta('new')?.label, 'New to you');
	assert.equal(dexBadgeMeta('caught')?.label, 'Caught');
	assert.equal(dexBadgeMeta(undefined), null);
});

test("a double's foes keep their places; a fainted one stays until replaced", () => {
	const mon = (personality: number, hp = 10) => ({ personality, hp, maxHp: 10 }) as FoeMon;
	const ids = (l: FoeMon[]) => l.map((f) => `${f.personality}:${f.hp}`);
	assert.deepEqual(ids(lanes([], [mon(1), mon(2)])), ['1:10', '2:10']);
	assert.deepEqual(ids(lanes([mon(1), mon(2)], [mon(2, 4)])), ['1:0', '2:4']);
	assert.deepEqual(ids(lanes([mon(1, 0), mon(2)], [mon(3), mon(2)])), ['3:10', '2:10']);
	assert.deepEqual(ids(lanes([mon(1)], [mon(1), mon(2)])), ['1:10', '2:10']);
});
