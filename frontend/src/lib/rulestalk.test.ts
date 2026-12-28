import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Rules, Zone } from './api.ts';
import { chapters, chips, nuzlockeChapters, quip } from './rulestalk.ts';

const r = {
	points: { catch: 1, trainer: 2, badge: 10, blackout: 1, invasion: 10, ghost: 5 },
	decay: 0.9,
	tick: '00:00',
	seasons: true,
	seasonTicks: 7
} as unknown as Rules;
const zone = (name: string, weight: number, jackpot = false) => ({ name, weight, jackpot }) as Zone;
const words = (c: ReturnType<typeof chapters>) => c.flatMap((k) => k.lines.map((l) => l.text)).join(' ');

test('chapters: eight, both hosts in each, with the live numbers', () => {
	const c = chapters(r, [zone('Route 109', 10, true), zone('Route 113', 10, true), zone('Mauville City', 3)], 'magma');
	assert.equal(c.length, 8);
	for (const k of c) assert.equal(new Set(k.lines.map((l) => l.host)).size, 2, k.key);
	const all = words(c);
	for (const s of ['Route 109 and Route 113 are worth ×10', 'badge: +10', '×0.9', 'at 00:00', 'live battle: +10', 'Beat it: +5', '7-night season']) assert.ok(all.includes(s), s);
	assert.match(words(chapters(r, [zone('Route 109', 10, true)], null)), /Route 109 is worth ×10/);
});

test('chapters: your own host sends you off; no seasons, no season talk', () => {
	const bye = (side: 'magma' | 'aqua' | null) => chapters(r, [], side).at(-1)!.lines.at(-1)!;
	assert.equal(bye('aqua').host, 'reef');
	assert.equal(bye('magma').host, 'cinder');
	assert.match(bye(null).text, /Pick a side/);
	assert.doesNotMatch(chapters({ ...r, seasons: false }, [], 'magma').at(-1)!.lines.map((l) => l.text).join(' '), /season/);
});

test('chips: sides and numbers stand out, and nothing is lost', () => {
	for (const l of chapters(r, [], 'aqua').flatMap((c) => c.lines)) assert.equal(chips(l.text).map((t) => t.text).join(''), l.text);
	assert.deepEqual(chips('Beat it: +5.').map((t) => t.kind), ['plain', 'gold', 'plain']);
});

test('quip: the side’s own host, proud at home', () => {
	assert.deepEqual([quip('magma', 2.3, false).host, quip('magma', 2.3, false).mood], ['cinder', 'smug']);
	assert.equal(quip('aqua', 2, false).mood, 'salty');
	assert.equal(quip('aqua', 13, true).mood, 'hyped');
});

test('nuzlocke chapters: both hosts tell, your own sends you off, the rates are the real ones', () => {
	for (const side of ['magma', 'aqua'] as const) {
		const c = nuzlockeChapters(side);
		for (const k of c.slice(0, -1)) assert.equal(new Set(k.lines.map((l) => l.host)).size, 2, k.key);
		assert.equal(c.at(-1)!.lines[0].host, side === 'magma' ? 'cinder' : 'reef');
		const all = c.flatMap((k) => k.lines.map((l) => l.text)).join(' ');
		for (const s of ['turf counts ×1.6 and your Points ×1.6', 'Turf stays ×1.6, Points go back to ×1.']) assert.ok(all.includes(s), s);
	}
});
