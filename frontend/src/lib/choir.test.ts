import test from 'node:test';
import assert from 'node:assert/strict';
import { hostBalance, menuDistance, midiToHz, MenuChoir, mouthAt, pickLeadTrack, shiftTrackKey, trackOctaveShift, wrapSongOffset } from './choir.ts';

test('trackOctaveShift preserves smooth melodic contour while placing Reef lower than Cinder', () => {
	// A melody crossing B3 -> C4 (59 -> 60) must keep its exact +1 semitone step, never jumping an octave!
	const melody = [57, 59, 60, 62, 64];
	const reefShift = trackOctaveShift(60.4, 'reef');
	const cinderShift = trackOctaveShift(60.4, 'cinder');
	const reefNotes = melody.map((k) => shiftTrackKey(k, reefShift, 'reef'));
	const cinderNotes = melody.map((k) => shiftTrackKey(k, cinderShift, 'cinder'));
	for (let i = 1; i < melody.length; i++) {
		assert.equal(reefNotes[i] - reefNotes[i - 1], melody[i] - melody[i - 1], 'Reef preserves exact melodic interval');
		assert.equal(cinderNotes[i] - cinderNotes[i - 1], melody[i] - melody[i - 1], 'Cinder preserves exact melodic interval');
	}
	for (let i = 0; i < melody.length; i++) {
		assert.ok(midiToHz(cinderNotes[i]) > midiToHz(reefNotes[i]), 'Cinder sings higher than Reef');
	}
});

test('wrapSongOffset continues seamlessly across loop points and ends one-shot jingles', () => {
	const loop = { loops: true, loopStart: 24, loopEnd: 57 };
	assert.equal(wrapSongOffset(loop, 12.5), 12.5);
	assert.equal(wrapSongOffset(loop, 57), 24);
	assert.ok(Math.abs((wrapSongOffset(loop, 60.5) ?? 0) - 27.5) < 1e-9);
	assert.ok(Math.abs((wrapSongOffset(loop, 57 + 33 * 3 + 2) ?? 0) - 26) < 1e-9);

	const oneshot = { loops: false, loopStart: 0, loopEnd: 2.3 };
	assert.equal(wrapSongOffset(oneshot, 1.1), 1.1);
	assert.equal(wrapSongOffset(oneshot, 2.35), null);
});

test('menuDistance maps screens from Play (0) to furthest menu (1) and pins mobile side menus', () => {
	const nav = ['/play', '/turf', '/team', '/scoreboard', '/hall', '/dex', '/veterans', '/alerts', '/settings'];
	assert.equal(menuDistance('/play', nav, false, 'left'), 0);
	assert.equal(menuDistance('/turf', nav, false, 'left'), 1 / 8);
	assert.equal(menuDistance('/turf/littleroot', nav, false, 'left'), 1 / 8);
	assert.equal(menuDistance('/hall', nav, false, 'left'), 4 / 8);
	assert.equal(menuDistance('/settings', nav, false, 'left'), 1);
	// Mobile side menus pin to the two ends regardless of the screen behind them:
	assert.equal(menuDistance('/dex', nav, true, 'left'), 0);
	assert.equal(menuDistance('/play', nav, true, 'right'), 1);
	// Mobile bottom tabs progress monotonically toward the right-hand More menu:
	const mobTabs = ['/play', '/turf', '/team', '/scoreboard', '/dex'];
	const dTurf = menuDistance('/turf', nav, false, 'left', mobTabs);
	const dTeam = menuDistance('/team', nav, false, 'left', mobTabs);
	const dScores = menuDistance('/scoreboard', nav, false, 'left', mobTabs);
	const dDex = menuDistance('/dex', nav, false, 'left', mobTabs);
	const dSettings = menuDistance('/settings', nav, false, 'left', mobTabs);
	assert.ok(0 < dTurf && dTurf < dTeam && dTeam < dScores && dScores < dDex && dDex < dSettings && dSettings < 1);
});

test('hostBalance gives Aqua louder Reef near Play and louder Cinder far away, reversed for Magma', () => {
	const aquaNear = hostBalance('aqua', 0);
	const aquaMid = hostBalance('aqua', 0.5);
	const aquaFar = hostBalance('aqua', 1);
	assert.ok(aquaNear.reef > aquaNear.cinder * 3, 'Aqua near Play: Reef strongly leads');
	assert.ok(Math.abs(aquaMid.reef - aquaMid.cinder) < 1e-6, 'Midpoint: balanced duet');
	assert.ok(aquaFar.cinder > aquaFar.reef * 3, 'Aqua far from Play: Cinder strongly leads');

	const magmaNear = hostBalance('magma', 0);
	const magmaFar = hostBalance('magma', 1);
	assert.ok(magmaNear.cinder > magmaNear.reef * 3, 'Magma near Play: Cinder strongly leads');
	assert.ok(magmaFar.reef > magmaFar.cinder * 3, 'Magma far from Play: Reef strongly leads');
});

test('pickLeadTrack chooses the strongest melodic track for each host', () => {
	const tracks = [
		{ part: 'low' as const, avgPitch: 45, notes: [{ t: 0, d: 2, k: 45, v: 90 }] },
		{ part: 'low' as const, avgPitch: 55, notes: [{ t: 0, d: 0.2, k: 55, v: 30 }] },
		{ part: 'high' as const, avgPitch: 70, notes: [{ t: 0, d: 0.3, k: 70, v: 40 }] },
		{ part: 'high' as const, avgPitch: 76, notes: [{ t: 0, d: 3, k: 76, v: 85 }] }
	];
	assert.equal(pickLeadTrack(tracks, 'low'), tracks[0]);
	assert.equal(pickLeadTrack(tracks, 'high'), tracks[3]);
});

test('mouthAt opens for the note in the air, closes between notes and forgets the past', () => {
	const notes = [
		{ at: 1, end: 1.4, mouth: 'open' as const },
		{ at: 1.5, end: 2, mouth: 'o' as const }
	];
	assert.equal(mouthAt(notes, 0.9), 'closed');
	assert.equal(mouthAt(notes, 1.2), 'open');
	assert.equal(mouthAt(notes, 1.45), 'closed');
	assert.equal(mouthAt(notes, 1.6), 'o');
	assert.equal(notes.length, 1);
	assert.equal(mouthAt(notes, 3), 'closed');
	assert.equal(notes.length, 0);
});

test('mouthAt keeps the held note under a short one and shows the newest sounding', () => {
	const notes = [
		{ at: 1, end: 4, mouth: 'o' as const },
		{ at: 2, end: 2.5, mouth: 'open' as const }
	];
	assert.equal(mouthAt(notes, 1.5), 'o');
	assert.equal(mouthAt(notes, 2.2), 'open');
	assert.equal(mouthAt(notes, 3), 'o');
	assert.equal(mouthAt(notes, 4.1), 'closed');
});

test('stop() forgets the sung notes, so the mouth shuts at once', () => {
	const choir = new MenuChoir();
	// A running context makes stop() take the fade branch, where the mouth must shut before the fade ends.
	const fake = choir as unknown as { ctx: unknown; master: unknown; sung: Record<string, { at: number; end: number; mouth: string }[]> };
	fake.ctx = { state: 'running', currentTime: 0 };
	fake.master = { gain: { value: 1, cancelScheduledValues() {}, setValueAtTime() {}, linearRampToValueAtTime() {} } };
	fake.sung.reef.push({ at: -1, end: 99, mouth: 'open' });
	assert.equal(choir.mouthOf('reef'), 'open');
	choir.stop();
	assert.equal(choir.mouthOf('reef'), 'closed');
});

test('a lead note that is played opens the mouth', () => {
	const choir = new MenuChoir();
	const param = () => ({ value: 0, setValueAtTime() {}, linearRampToValueAtTime() {}, exponentialRampToValueAtTime() {}, setTargetAtTime() {} });
	const node = () => ({ type: '', frequency: param(), Q: param(), gain: param(), connect() {}, start() {}, stop() {} });
	const ctx = { currentTime: 1, createOscillator: node, createGain: node, createBiquadFilter: node };
	const fake = choir as unknown as { ctx: unknown; reefBus: unknown; playVocalNote: (...a: unknown[]) => void };
	fake.ctx = ctx;
	fake.reefBus = { input: node() };
	assert.equal(choir.mouthOf('reef'), 'closed');
	fake.playVocalNote(ctx, 'reef', true, { t: 0, d: 0.2, k: 60, v: 90 }, 0, 1, 1, 0);
	assert.notEqual(choir.mouthOf('reef'), 'closed');
});
