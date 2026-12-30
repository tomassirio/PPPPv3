import assert from 'node:assert/strict';
import test from 'node:test';
import { boss, frontLine, LANDMARKS, stageTown } from './splash.ts';

test('stageTown prefers contested landmarks and always finds a town', () => {
	const zones = [
		{ id: 'route-118', name: 'Route 118', contested: true },
		{ id: 'mossdeep', name: 'Mossdeep City', contested: true },
		{ id: 'lilycove', name: 'Lilycove City', holder: 'magma' as const }
	];
	assert.equal(stageTown(zones, 0), 'mossdeep');
	assert.equal(stageTown(zones, 0.99), 'mossdeep');
	assert.equal(stageTown(undefined, 0), LANDMARKS[0]);
	assert.ok(LANDMARKS.includes(stageTown([], 1)));
});

test('frontLine: no war is an even standoff without numbers', () => {
	for (const p of [null, { magma: 0, aqua: 0 }]) {
		const f = frontLine(p);
		assert.equal(f.live, false);
		assert.equal(f.lean, 0);
		assert.equal(f.cinder, 'happy');
	}
});

test('frontLine: the seam and the moods follow the lead', () => {
	const m = frontLine({ magma: 0.56, aqua: 0.38 });
	assert.deepEqual([m.magma, m.aqua, m.cinder, m.reef], [56, 38, 'hyped', 'salty']);
	assert.ok(m.lean > 0 && m.lean < 1);
	const a = frontLine({ magma: 0.05, aqua: 0.9 });
	assert.deepEqual([a.lean, a.cinder, a.reef], [-1, 'salty', 'hyped']);
	assert.equal(frontLine({ magma: 0.49, aqua: 0.48 }).reef, 'happy');
});

test('boss: an empty side is its boss, in a game somebody plays', () => {
	const ana = { handle: 'ANA', game: 'ruby' as const, sprite: 'may', zone: 'route-101', x: 1, y: 1 };
	const b = boss('magma', { magma: 0, aqua: 1, players: { magma: [], aqua: [ana] } });
	assert.deepEqual([b.sprite, b.game], ['maxie', 'ruby']);
	assert.equal(boss('aqua', { magma: 0, aqua: 0 }).game, 'emerald');
});
