import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chip } from './advice.ts';

test('a hit becomes its chip', () => {
	const h = { move: 'Water Gun', foe: 'Geodude' };
	assert.deepEqual(chip({ ...h, mult: 4, label: 'Super effective ×4' }), { text: 'Super effective ×4', kind: 'super' });
	assert.deepEqual(chip({ ...h, mult: 2, label: 'Super effective ×2' }), { text: 'Super effective ×2', kind: 'super' });
	assert.deepEqual(chip({ ...h, mult: 0.5, label: 'Not very effective' }), { text: 'Not very effective', kind: 'weak' });
	assert.deepEqual(chip({ ...h, mult: 0.25, label: 'Not very effective' }), { text: 'Not very effective', kind: 'weak' });
	assert.deepEqual(chip({ ...h, mult: 0, label: 'No effect' }), { text: 'No effect', kind: 'none' });
	assert.deepEqual(chip({ ...h, mult: -1, label: '' }), { text: 'Status', kind: 'status' });
	assert.equal(chip({ ...h, mult: 1, label: '' }), null);
});
