// node --test (npm test): the hold-A timer that opens the note composer.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { HoldA, HOLD_MS } from './hold.ts';

test('hold A while free and still opens, once', (t) => {
	t.mock.timers.enable({ apis: ['setTimeout'] });
	let free = true;
	let opened = 0;
	const h = new HoldA(() => free, () => opened++);

	h.press('a', true);
	t.mock.timers.tick(HOLD_MS - 1);
	assert.equal(opened, 0);
	t.mock.timers.tick(1);
	assert.equal(opened, 1);
	h.press('a', false);

	h.press('a', true); // a tap
	t.mock.timers.tick(300);
	h.press('a', false);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);

	h.press('a', true); // A talked to someone: free went false mid-hold
	free = false;
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);
	h.press('a', false);

	h.press('a', true); // not free when pressed
	free = true;
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);
	h.press('a', false);
});

test('a direction held or pressed stops it', (t) => {
	t.mock.timers.enable({ apis: ['setTimeout'] });
	let opened = 0;
	const h = new HoldA(() => true, () => opened++);
	h.press('left', true);
	h.press('a', true);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 0);
	h.press('a', false);
	h.press('left', false);

	h.press('a', true);
	t.mock.timers.tick(200);
	h.press('down', true);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 0);
	h.press('down', false);
	h.press('b', true); // other buttons change nothing
	h.press('a', false);
	h.press('a', true);
	t.mock.timers.tick(HOLD_MS);
	assert.equal(opened, 1);
});
