// node --test (npm test): avatar initials and play time.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { initials, played } from './names.ts';

test('initials', () => {
	assert.equal(initials('Tomas Sirio'), 'TS');
	assert.equal(initials('tuvi'), 'TU');
	assert.equal(initials('  '), '?');
});

test('played', () => {
	assert.equal(played(5 * 3600 + 41 * 60 + 59), '5:41');
	assert.equal(played(59), '0:00');
});
