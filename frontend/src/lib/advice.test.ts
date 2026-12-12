import { test } from 'node:test';
import assert from 'node:assert/strict';
import { typeColor, verdict } from './advice.ts';

test('a hit becomes plain words', () => {
	const h = { move: 'Water Gun', foe: 'Geodude', type: 'Water', label: '' };
	assert.deepEqual(verdict({ ...h, mult: 4 }), { text: 'Very strong ×4', kind: 'strong' });
	assert.deepEqual(verdict({ ...h, mult: 2 }), { text: 'Strong ×2', kind: 'strong' });
	assert.deepEqual(verdict({ ...h, mult: 1 }), { text: 'Normal damage', kind: 'normal' });
	assert.deepEqual(verdict({ ...h, mult: 0.5 }), { text: 'Weak ×½', kind: 'weak' });
	assert.deepEqual(verdict({ ...h, mult: 0.25 }), { text: 'Very weak ×¼', kind: 'weak' });
	assert.deepEqual(verdict({ ...h, mult: 0 }), { text: "Won't work", kind: 'none' });
	assert.deepEqual(verdict({ ...h, mult: -1 }), { text: 'No damage', kind: 'status' });
});

test('every type has a colour', () => {
	assert.equal(typeColor('Water'), '#6890f0');
	assert.equal(typeColor('???'), '#68a090');
});
