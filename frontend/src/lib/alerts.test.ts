// node --test (npm test): the bell's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { badge, stack, bubblesOn, ago, alertHref } from './alerts.ts';
import type { Alert } from './api.ts';

const alert = (id: number, kind: Alert['kind'] = 'flip'): Alert => ({ id, kind, text: `a${id}`, ref: '', at: '2026-12-08T12:00:00Z', read: false });

test('badge', () => {
	assert.equal(badge(0), '');
	assert.equal(badge(-1), '');
	assert.equal(badge(1), '1');
	assert.equal(badge(9), '9');
	assert.equal(badge(10), '9+');
});

test('stack: newest on top, two at most', () => {
	let s: Alert[] = [];
	s = stack(s, alert(1));
	s = stack(s, alert(2));
	s = stack(s, alert(3));
	assert.deepEqual(s.map((a) => a.id), [3, 2]);
});

test('bubbles: DMs and mentions stay off /play (the chat shows them there)', () => {
	assert.equal(bubblesOn(alert(1, 'dm'), '/play'), false);
	assert.equal(bubblesOn(alert(1, 'mention'), '/play'), false);
	assert.equal(bubblesOn(alert(1, 'flip'), '/play'), true);
	assert.equal(bubblesOn(alert(1, 'stain'), '/play'), true);
	assert.equal(bubblesOn(alert(1, 'dm'), '/turf'), true);
});

test('ago', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(ago('2026-12-08T11:59:30Z', now), 'now');
	assert.equal(ago('2026-12-08T11:55:00Z', now), '5m');
	assert.equal(ago('2026-12-08T10:00:00Z', now), '2h');
	assert.equal(ago('2026-12-05T11:00:00Z', now), '3d');
});

test('alertHref', () => {
	const href = (kind: Alert['kind'], ref: string) => alertHref({ kind, ref });
	assert.equal(href('dm', 'dm:7'), '/play?chat=dm&with=7');
	assert.equal(href('mention', 'team:42'), '/play?chat=team&line=42');
	assert.equal(href('mention', 'all:42'), '/play?chat=all&line=42');
	assert.equal(href('mention', 'say:42'), '/play?chat=team');
	assert.equal(href('flip', 'route-104'), '/turf/route-104');
	assert.equal(href('dm', '42'), null); // before refs said where
	assert.equal(href('mention', 'dm:7'), null);
	assert.equal(href('dm', 'team:42'), null);
	assert.equal(href('stain', '9'), null);
});
