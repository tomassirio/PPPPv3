// node --test (npm test): where a signed-in Pib belongs before any page shows.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { belongs, stepDown } from './modes.ts';

test('belongs: a game over lands on /gameover, never /mode', () => {
	assert.equal(belongs('/play', { mode: '', ended: true }), '/gameover');
	assert.equal(belongs('/mode', { mode: '', ended: true }), '/gameover');
	assert.equal(belongs('/nuzlocke', { mode: '', ended: true }), '/gameover');
	assert.equal(belongs('/gameover', { mode: '', ended: true }), null);
	assert.equal(belongs('/', { mode: '', ended: true }), null);
});

test('belongs: no mode picks one, once the ended run is known', () => {
	assert.equal(belongs('/play', { mode: '', ended: false }), '/mode');
	assert.equal(belongs('/play', { mode: '', ended: undefined }), null); // still asking: no detour through /mode
	assert.equal(belongs('/start', { mode: '', ended: false }), null);
	assert.equal(belongs('/mode', { mode: '', ended: false }), null);
	assert.equal(belongs('/play', { mode: 'nuzlocke', ended: false }), null);
	assert.equal(belongs('/play', { mode: undefined, ended: undefined }), null);
});

test('belongs: admin pages stay put without a mode or after a game over', () => {
	assert.equal(belongs('/admin', { mode: '', ended: false }), null);
	assert.equal(belongs('/admin/pibs/x', { mode: '', ended: false }), null);
	assert.equal(belongs('/admin', { mode: '', ended: true }), null);
	assert.equal(belongs('/administrator', { mode: '', ended: false }), '/mode');
});

test('stepDown: says what drops, and that it is for good', () => {
	assert.deepEqual(stepDown('experienced', 'rookie'), {
		title: 'Leave Experienced for Rookie?',
		body: "Your turf points go from ×1 to ×0.75. You can't come back up."
	});
	assert.match(stepDown('nuzlocke', 'experienced').body, /^The Nuzlocke rules end\. .*×1\.6 to ×1\..*weekly points go from ×1\.6 to ×1\./);
	assert.equal(stepDown('nuzlocke', 'rookie', true).body, "You can't come back up."); // a Champion's rates stay
});
