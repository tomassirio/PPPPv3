import assert from 'node:assert/strict';
import { test } from 'node:test';
import { plays } from './effects.ts';

test('an effect plays when it just began, unless it took too long to load', () => {
	assert.ok(plays(false, 1, true, 20));
	assert.ok(plays(false, 1, false, 20)); // over already at 4×: it still plays whole
	assert.ok(!plays(false, 1, true, 900));
	assert.ok(!plays(false, 2, true, 20)); // began before fast mode: heard already
});

test('a loop plays for as long as the game has it on', () => {
	assert.ok(plays(true, 1, true, 900));
	assert.ok(plays(true, 2, true, 20));
	assert.ok(!plays(true, 1, false, 20));
});
