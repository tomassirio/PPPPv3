// node --test (npm test): which way the land moves between screens.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { goes, ground, way } from './place.ts';
import { zoneIds } from './hoenn.ts';

test('way: as the tabs lie', () => {
	assert.equal(way('/team', '/scoreboard'), 'r');
	assert.equal(way('/scoreboard', '/team'), 'l');
	assert.equal(way('/play', '/dex'), 'r');
	assert.equal(way('/dex', '/nuzlocke'), 'l');
	assert.equal(way('/hall', '/dex'), 'r');
	assert.equal(way('/dex', '/hall'), 'l');
});

test('way: a page inside a place counts as that place', () => {
	assert.equal(way('/turf/route118', '/team'), 'r');
	assert.equal(way('/turf', '/turf/route118'), null);
	assert.equal(way('/team/watch', '/team'), null);
});

test('way: screens outside Hoenn do not move', () => {
	assert.equal(way('/', '/play'), null);
	assert.equal(way('/start', '/play'), null);
	assert.equal(way('/settings', '/admin'), null);
});

test('ground: a real zone behind every place, none on /play, /start and admin', () => {
	for (const p of ['/turf', '/turf/rules', '/nuzlocke', '/gameover', '/scoreboard', '/dex', '/hall', '/veterans', '/alerts', '/settings', '/trainer/7', '/team', '/team/watch'])
		assert.ok(zoneIds.includes(ground(p) ?? ''), p);
	assert.equal(ground('/nuzlocke'), ground('/turf')); // one place behind both maps
	assert.equal(ground('/turf/route-118'), 'route-118');
	for (const p of ['/', '/play', '/start', '/mode', '/admin']) assert.equal(ground(p), null);
});

test('goes: far enough or flicked, never when flicked back', () => {
	assert.equal(goes(-200, 390, 0), true);
	assert.equal(goes(-100, 390, 0), false);
	assert.equal(goes(-60, 390, -0.8), true);
	assert.equal(goes(60, 390, 0.8), true);
	assert.equal(goes(-10, 390, -2), false);
	assert.equal(goes(-250, 390, 0.6), false);
});
