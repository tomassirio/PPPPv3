import { test } from 'node:test';
import assert from 'node:assert/strict';
import { decayed, earn, fair, hold, jackpotLine, pct, season, tint, x } from './rules.ts';
import type { Rules } from './api.ts';

// The brain's numbers (GET /api/v1/turf/rules), with a handicap in force.
const r = {
	points: { catch: 1, trainer: 2, badge: 10, blackout: 1, invasion: 10, ghost: 5 },
	presenceBase: 0.5,
	presenceLevel: 25,
	presenceEvery: 5,
	home: { magma: 1.15, aqua: 1.3 },
	handicap: { magma: 1.09, aqua: 1 },
	handicapMin: 0.8,
	handicapMax: 1.25,
	closedAt: 1.15,
	contested: [0.45, 0.55],
	modes: { rookie: 0.75, experienced: 1, nuzlocke: 1.6, 'cleared:rookie': 1, 'cleared:experienced': 1.2, 'cleared:nuzlocke': 1.6 }
} as unknown as Rules;
const me = { action: 'trainer', sea: false, side: 'magma', mode: 'experienced', cleared: false, level: 50 } as const;

test('numbers as the rules page writes them', () => {
	assert.equal(x(1.15), '1.15');
	assert.equal(x(0.8000001), '0.8');
	assert.equal(pct(0.55), '55%');
});

test('earn: base × home × handicap × mode, to one decimal (the old worked example)', () => {
	const e = earn(r, me);
	assert.deepEqual(
		e.parts.map((p) => [p.label, p.caption, p.on]),
		[
			['Trainer +2', 'what', true],
			['home ×1.15', 'home ground', true],
			['fair ×1.09', 'fairness', true],
			['mode ×1', 'mode', false]
		]
	);
	assert.equal(e.total, 2.5); // 2 × 1.15 × 1.09 = 2.507
	assert.equal(earn(r, { ...me, side: 'aqua', sea: true, mode: 'rookie' }).total, 2); // 2 × 1.3 × 1 × 0.75 = 1.95
	assert.equal(earn(r, { ...me, sea: true }).parts[1].label, 'away ×1');
	assert.equal(earn(r, { ...me, mode: 'nuzlocke', cleared: true, action: 'badge', sea: true }).total, 17.4); // 10 × 1.09 × 1.6
	assert.equal(earn(r, { ...me, mode: 'experienced', cleared: true, action: 'ghost', side: 'aqua' }).total, 6); // 5 × 1.2
});

test('earn reads the sum out in plain words', () => {
	const strong = { ...r, handicap: { magma: 0.8, aqua: 1.25 } } as Rules;
	assert.equal(
		earn(strong, { ...me, action: 'catch', mode: 'nuzlocke' }, 'Petalburg City', 'USOABDNTT').reading,
		"You catch a Pokémon in Petalburg City: +1 point. It's your home ground (Magma does better on land): ×1.15. " +
			'Your side is stronger right now, so it counts a bit less: ×0.8. USOABDNTT counts more: ×1.6. Total: +1.5 points for Magma in Petalburg City.'
	);
	assert.equal(
		earn(r, { ...me, side: 'aqua', sea: false }, 'Route 110').reading,
		"You beat a trainer in Route 110: +2 points. It's not your home ground (Aqua does better at sea), so no bonus. " +
			'The sides are even right now: no change. Total: +2 points for Aqua in Route 110.'
	);
});

test('earn: playing pays half a point × top level ÷ 25 every 5 minutes', () => {
	const e = earn(r, { ...me, action: 'presence', side: 'aqua', level: 50 });
	assert.equal(e.parts[0].label, '5 min, Lv 50 +1');
	assert.equal(e.total, 1);
	assert.equal(earn(r, { ...me, action: 'presence', side: 'aqua', level: 12 }).total, 0.2);
});

test('hold: more points holds, a tie keeps the holder, 45–55% with both there is contested', () => {
	assert.deepEqual(hold(r, 60, 40, 'aqua'), { share: 0.6, contested: false, holder: 'magma' });
	assert.deepEqual(hold(r, 52, 48, 'aqua'), { share: 0.52, contested: true, holder: 'magma' });
	assert.deepEqual(hold(r, 50, 50, 'aqua'), { share: 0.5, contested: true, holder: 'aqua' });
	assert.deepEqual(hold(r, 0, 0, null), { share: 0, contested: false, holder: null });
	assert.equal(hold(r, 45, 55, null).contested, true);
	assert.equal(hold(r, 44, 56, null).contested, false);
});

test('decay: × 0.85 a night', () => {
	assert.equal(decayed(100, 0.85, 0), 100);
	assert.ok(Math.abs(decayed(100, 0.85, 2) - 72.25) < 1e-9);
});

test('fair: the weaker side counts more within 0.8–1.25; 15% stronger closes', () => {
	assert.deepEqual(fair(r, 100, 100), { magma: 1, aqua: 1, closed: null });
	assert.deepEqual(fair(r, 100, 80), { magma: 0.8, aqua: 1.25, closed: 'magma' });
	const f = fair(r, 100, 90);
	assert.equal(f.magma, 0.9);
	assert.ok(Math.abs(f.aqua - 100 / 90) < 1e-9);
	assert.equal(f.closed, null);
	assert.equal(fair(r, 100, 115).closed, 'aqua');
	assert.deepEqual(fair(r, 0, 0), { magma: 1, aqua: 1, closed: null });
});

test('season: map share by weight, the larger wins, equal is a draw', () => {
	const z = [
		{ weight: 5, holder: 'magma' },
		{ weight: 3, holder: 'aqua' },
		{ weight: 1, holder: 'aqua' },
		{ weight: 2, holder: null }
	] as const;
	assert.deepEqual(season([...z], 82), { magma: 0.061, aqua: 0.049, winner: 'magma' });
	assert.equal(season([{ weight: 2, holder: 'magma' }, { weight: 2, holder: 'aqua' }], 82).winner, null);
});

test('jackpot zones: by name once the brain marks them, the rule until then', () => {
	assert.equal(jackpotLine([{ name: 'Route 110', weight: 1 }]), 'Each season one or two zones are worth ×10: fight for them.');
	assert.equal(
		jackpotLine([{ name: 'Route 119', weight: 10, jackpot: true }, { name: 'Ever Grande City', weight: 10 }, { name: 'Route 110', weight: 1 }]),
		'This season, Route 119 and Ever Grande City are worth ×10: fight for them.'
	);
	assert.equal(jackpotLine([{ name: 'Route 119', weight: 1, jackpot: true }]), 'This season, Route 119 is worth ×10: fight for it.');
});

test('tint blends a colour toward the side', () => {
	assert.equal(tint('#000000', '#ffffff', 0.5), '#808080');
	assert.equal(tint('#68b848', '#ff3a2a', 0), '#68b848');
});
