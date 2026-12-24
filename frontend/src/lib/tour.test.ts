import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Mode } from './api.ts';
import { place, steps } from './tour.ts';

test('the tour walks /play first, then alerts, the map and the team', () => {
	const s = steps('aqua', 'sapphire', 'experienced');
	assert.deepEqual(
		s.map((x) => x.href),
		['/play', '/play', '/play', '/alerts', '/turf', '/team']
	);
	assert.match(s[0].text, /Sapphire/);
	assert.match(s.at(-1)!.text, /Team Aqua/);
	assert.ok(s.every((x) => x.spot.length > 0));
	assert.equal(s.filter((x) => x.whatNow).length, 1);
	const chat = s.find((x) => x.title === 'Chat')!;
	assert.ok(chat.spot.includes('.mb-chat') && chat.spot.includes('.x-chat'));
});

test('each mode hears its own tour, each cartridge its own screen', () => {
	const text = (m: Mode) => steps('magma', 'ruby', m).map((x) => x.text).join(' ');
	assert.match(text('rookie'), /Help me/);
	assert.match(text('rookie'), /advice/);
	assert.match(text('rookie'), /mentor you/);
	assert.match(text('experienced'), /Mentor a Rookie/);
	assert.match(text('experienced'), /waits in your menu/);
	assert.doesNotMatch(text('experienced'), /Help me|Rookie mode|mentor you/);
	const nz = steps('aqua', 'sapphire', 'nuzlocke');
	assert.equal(nz.length, 6);
	assert.equal(nz.filter((x) => x.whatNow).length, 0);
	assert.doesNotMatch(text('nuzlocke'), /What now\?|Help me|Rookie mode|mentor you/);
	assert.match(text('nuzlocke'), /Mentor a Rookie/);
	assert.equal(nz.at(-1)!.href, '/nuzlocke');
	assert.match(nz.map((x) => x.text).join(' '), /second catches/);
	assert.equal(steps('aqua', 'sapphire', 'rookie').length, 6);
	assert.match(steps('aqua', 'emerald', 'rookie')[0].text, /Emerald/);
	assert.match(steps('aqua', 'ruby', 'rookie')[0].text, /Ruby/);
	assert.match(nz[0].text, /Sapphire/);
});

test('the card sits beside its spotlight, pointing at it', () => {
	const view = { w: 1440, h: 900 };
	const card = { w: 400, h: 220 };
	// the rail's bell, bottom left: right of it, the pointer at its middle
	const bell = place({ x: 4, y: 780, w: 64, h: 62 }, card, view, false);
	assert.equal(bell.arrow, 'left');
	assert.equal(bell.x, 4 + 64 + 18);
	assert.equal(bell.y, 900 - 220 - 12);
	assert.equal(bell.at, 780 + 31 - bell.y);
	// right at the window's right edge: left of it
	assert.equal(place({ x: 1100, y: 60, w: 300, h: 100 }, card, view, false).arrow, 'right');
	// as wide as the window: below it
	assert.equal(place({ x: 0, y: 60, w: 1440, h: 300 }, card, view, false).arrow, 'up');
	// nothing fits: the corner, no pointer
	assert.deepEqual(place({ x: 0, y: 0, w: 1440, h: 900 }, card, view, false), { x: 1016, y: 656, arrow: null, at: 0 });
	// no spotlight: bottom centre
	assert.equal(place(null, card, view, false).x, 520);
});

test('on a phone the card goes below a spot in the top half, above one in the bottom half', () => {
	const view = { w: 390, h: 844 };
	const card = { w: 366, h: 200 };
	assert.equal(place({ x: 16, y: 100, w: 358, h: 230 }, card, view, true).arrow, 'up');
	const tabs = place({ x: 0, y: 800, w: 390, h: 44 }, card, view, true);
	assert.equal(tabs.arrow, 'down');
	assert.equal(tabs.y, 800 - 18 - 200);
	assert.equal(place(null, card, view, true).y, 844 - 200 - 12);
});
