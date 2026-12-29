import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { shiftTrackKey, trackOctaveShift } from './choir.ts';
import { SOLO, THEME, themeBalance } from './theme.ts';

test('Cinder and Reef sing the whole theme together, in order, to the end of the loop', () => {
	const [high, low] = THEME.tracks;
	assert.deepEqual(low.notes.map((n) => [n.t, n.d]), high.notes.map((n) => [n.t, n.d]));
	for (const [i, n] of high.notes.entries()) if (i) assert.ok(n.t >= high.notes[i - 1].t + high.notes[i - 1].d - 1e-6, `note ${i}`);
	const last = high.notes.at(-1)!;
	assert.ok(Math.abs(last.t + last.d - THEME.loopEnd) < 1e-6);
});

test('they sing it as it is written, no note folded an octave, Reef always under Cinder', () => {
	const sung = THEME.tracks.map((t) => {
		const host = t.part === 'low' ? 'reef' : 'cinder';
		const shift = trackOctaveShift(t.avgPitch, host);
		for (const n of t.notes) assert.equal(shiftTrackKey(n.k, shift, host), n.k + shift);
		return t.notes.map((n) => n.k + shift);
	});
	sung[0].forEach((k, i) => assert.ok(sung[1][i] < k));
});

test('every arrangement is there', () => {
	for (const f of ['full-rookie', 'full-experienced', 'full-nuzlocke', 'sung-rookie', 'sung-experienced']) assert.ok(existsSync(new URL(`../../static/theme/${f}.m4a`, import.meta.url)), f);
});

test('alone, a host sings the tune in their own register, and the other has no part', () => {
	const tune = THEME.tracks[0].notes;
	for (const [host, part] of [['cinder', 'high'], ['reef', 'low']] as const) {
		const { tracks } = SOLO[host];
		assert.deepEqual(tracks.map((t) => t.part), [part]);
		assert.equal(tracks[0].notes, tune);
		const shift = trackOctaveShift(tracks[0].avgPitch, host);
		for (const n of tune) assert.equal(shiftTrackKey(n.k, shift, host), n.k + shift, `${host} ${n.k}`);
	}
});

test('the host pointed at leads, the other falls back under them', () => {
	for (const mode of ['rookie', 'experienced', 'nuzlocke'] as const) {
		const both = themeBalance(mode, null);
		const c = themeBalance(mode, 'cinder');
		const r = themeBalance(mode, 'reef');
		assert.ok(c.cinder > both.cinder && c.reef < both.reef && c.cinder > 4 * c.reef);
		assert.ok(r.reef > both.reef && r.cinder < both.cinder && r.reef > 4 * r.cinder);
	}
});
