// node --test (npm test): the bell's pure logic.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { badge, stack, bubblesOn, ago, alertHref, card, countdown, endsAt, giftCard, giftsWaitingLine, group, lasts } from './alerts.ts';
import { leaves, travel } from './swipe.ts';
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

test('stack: a note, then what needs you, then news, which never pushes it out', () => {
	const b = (id: number, kind: string, ask?: true) => ({ id, kind, ask });
	let s = stack([], b(1, 'help'));
	for (const n of [2, 3, 4]) s = stack(s, b(n, 'dex'));
	assert.deepEqual(s.map((x) => x.id), [1, 4, 3]);
	s = stack(stack(s, b(5, 'gift', true)), b(6, 'help'));
	assert.deepEqual(s.map((x) => x.id), [6, 5, 4, 3]); // two of each at most
	s = stack(stack(s, b(7, 'note')), b(8, 'note'));
	assert.deepEqual(s.map((x) => x.id), [8, 6, 5, 4, 3]); // one note: the last thing you did
});

test('lasts: as long as it takes to read, longer when it needs you', () => {
	const b = (kind: string, title: string, line = '', ask?: true) => lasts({ kind, title, line, ask });
	assert.equal(b('note', 'Note left'), 3);
	assert.equal(b('note', 'x'.repeat(200)), 6);
	assert.equal(b('flip', 'Aqua took Route 104'), 5);
	assert.equal(b('line', 'ANA · Team', 'x'.repeat(75)), 7);
	assert.equal(b('dm', 'DM from ANA', 'x'.repeat(300)), 9);
	assert.equal(b('help', 'ROO needs help'), 30);
	assert.equal(b('gift', 'PC full, make room', '', true), 30);
});

test('countdown: a second at a time, held or not; a deadline waits for nothing', () => {
	assert.equal(countdown(5, { now: 0, held: false }), 4);
	assert.equal(countdown(5, { now: 0, held: true }), 5);
	assert.equal(countdown(1, { now: 0, held: false }), 0);
	assert.equal(countdown(9, { end: 7200, now: 1000, held: true }), 7);
	assert.equal(countdown(9, { end: 500, now: 1000, held: false }), 0);
});

test('endsAt: the brain says when, unless this clock is off', () => {
	const now = Date.parse('2026-12-28T12:00:00Z');
	assert.equal(endsAt('2026-12-28T12:00:40Z', 60, now), now + 40_000);
	assert.equal(endsAt('2026-12-28T11:59:00Z', 60, now), now + 60_000); // over already
	assert.equal(endsAt('2026-12-28T13:00:00Z', 60, now), now + 60_000); // an hour off
	assert.equal(endsAt('', 20, now), now + 20_000);
});

test('swipe: one axis, and vertically only up', () => {
	assert.deepEqual(travel(-30, 10), { x: -30, y: 0 });
	assert.deepEqual(travel(5, -40), { x: 0, y: -40 });
	assert.deepEqual(travel(5, 40), { x: 0, y: 0 });
});

test('swipe: far enough or fast enough takes it away, a tap does not', () => {
	assert.equal(leaves({ x: -60, y: 0 }, 900), true);
	assert.equal(leaves({ x: 30, y: 0 }, 50), true); // a flick
	assert.equal(leaves({ x: 30, y: 0 }, 400), false);
	assert.equal(leaves({ x: 0, y: -20 }, 400), true); // up: no room for more
	assert.equal(leaves({ x: 6, y: 0 }, 5), false);
});

test('card: an alert as a title, one line and one action', () => {
	assert.deepEqual(card({ kind: 'dm', text: 'ANA: rematch at 9?', ref: 'dm:7' }), {
		title: 'DM from ANA', line: '“rematch at 9?”', action: 'Reply', href: '/play?chat=dm&with=7'
	});
	assert.deepEqual(card({ kind: 'mention', text: 'CAMI mentioned you in Team: @jo look: here', ref: 'team:42' }), {
		title: 'CAMI mentioned you in Team', line: '“@jo look: here”', action: 'Reply', href: '/play?chat=team&line=42'
	});
	const flip = card({ kind: 'flip', text: 'Aqua took Route 104', ref: 'route-104' });
	assert.equal(flip.side, 'aqua');
	assert.equal(flip.action, 'Open zone');
	assert.equal(card({ kind: 'flip', text: 'Magma lost Route 104', ref: 'route-104' }).side, 'magma');
	const stain = card({ kind: 'stain', text: 'JO reacted 👍 where you blacked out', ref: '9' });
	assert.deepEqual(stain, { title: 'JO reacted 👍 where you blacked out', line: '', action: '', href: null });
	assert.equal(card({ kind: 'dm', text: 'hi', ref: '42' }).action, ''); // an old alert: nowhere to go
	assert.deepEqual(card({ kind: 'achievement', text: 'Champion unlocked · +40 points', ref: '7:champion' }), {
		title: 'Champion unlocked · +40 points', line: 'Your trainer card has it.', action: 'Open card', href: '/trainer/7#achievements'
	});
});

test('group: Now, Today, Earlier', () => {
	const now = new Date(2026, 11, 8, 15, 0).getTime();
	const at = (h: number, m = 0, d = 8) => new Date(2026, 11, d, h, m).toISOString();
	assert.equal(group(at(14, 30), now), 'Now');
	assert.equal(group(at(13, 59), now), 'Today');
	assert.equal(group(at(0, 0), now), 'Today');
	assert.equal(group(at(23, 59, 7), now), 'Earlier');
});

test('bubbles: DMs and mentions stay off /play (the chat shows them there)', () => {
	assert.equal(bubblesOn(alert(1, 'dm'), '/play'), false);
	assert.equal(bubblesOn(alert(1, 'mention'), '/play'), false);
	assert.equal(bubblesOn(alert(1, 'flip'), '/play'), true);
	assert.equal(bubblesOn(alert(1, 'stain'), '/play'), true);
	assert.equal(bubblesOn(alert(1, 'dm'), '/turf'), true);
	assert.equal(bubblesOn({ kind: 'mentor', ref: 'gift:7' }, '/turf'), false); // the gift toast says it
	assert.equal(bubblesOn({ kind: 'mentor', ref: 'reached:4' }, '/turf'), true);
});

test('mentor alerts lead to the team', () => {
	assert.deepEqual(card({ kind: 'mentor', text: 'Your gift reached Ana', ref: 'reached:4' }), {
		title: 'Your gift reached Ana',
		line: '',
		action: 'Open team',
		href: '/team'
	});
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
	assert.equal(href('achievement', '7:champion'), '/trainer/7#achievements');
	assert.equal(href('achievement', 'champion'), null);
	assert.equal(href('tier', 'S+'), '/play?tier=S%2B');
	assert.equal(href('tier', 'Z'), null);
});

test('giftCard: on its way, landed, PC full', () => {
	const g = { item: 'Great Ball', qty: 3 };
	assert.equal(giftCard(g, false).title, '3× Great Ball on its way');
	assert.equal(giftCard(g, true).title, '3× Great Ball in your PC');
	assert.equal(giftCard({ ...g, full: true }, false).title, 'PC full, make room');
	const mew = { item: 'Mew', qty: 1, level: 5 };
	assert.equal(giftCard(mew, true).title, 'Mew Lv 5 in your PC');
	assert.equal(giftCard({ ...mew, full: true }, false).title, 'Boxes full, make room');
	const candy = { item: 'Rare Candy', qty: 3, from: 'Dante' };
	assert.equal(giftCard(candy, true).title, 'Gift from Dante: 3× Rare Candy');
	assert.equal(giftCard({ ...candy, full: true }, false).title, 'PC full, make room');
});

test('giftsWaitingLine: only while gifts wait and the player is not free', () => {
	assert.equal(giftsWaitingLine(2, false), '2 gifts waiting: close your menus to receive them');
	assert.equal(giftsWaitingLine(1, false), '1 gift waiting: close your menus to receive it');
	assert.equal(giftsWaitingLine(2, true), '');
	assert.equal(giftsWaitingLine(0, false), '');
});

test('a call for help leads to the Rookie on Watch', () => {
	const a = { kind: 'help' as const, text: 'ROO needs help in Route 104', ref: '7' };
	assert.equal(alertHref(a), '/team/watch?pib=7');
	assert.deepEqual(card(a), { title: 'ROO needs help in Route 104', line: 'Open their screen, then tap or draw on it to show the way.', action: 'Help', href: '/team/watch?pib=7' });
	assert.equal(alertHref({ kind: 'help', ref: '' }), null);
});

test('champion alerts lead to Settings', () => {
	assert.deepEqual(card({ kind: 'champion', text: "You beat the Champion! You're Experienced now.", ref: '3' }), {
		title: "You beat the Champion! You're Experienced now.",
		line: 'Your play mode and rates are in Settings.',
		action: 'Open Settings',
		href: '/settings?s=mode'
	});
});
