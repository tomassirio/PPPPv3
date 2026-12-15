import { test } from 'node:test';
import assert from 'node:assert/strict';
import { example, pct, x } from './rules.ts';
import type { Rules } from './api.ts';

test('numbers as the rules page writes them', () => {
	assert.equal(x(1.15), '1.15');
	assert.equal(x(0.8000001), '0.8');
	assert.equal(pct(0.55), '55%');
});

test('the worked example: the mode only when it counts', () => {
	const e = { side: 'magma', zone: 'Route 110', sea: false, base: 2, home: 1.15, handicap: 1.09, rate: 1, points: 2.5 } as const;
	assert.deepEqual(example({ example: e } as unknown as Rules), {
		parts: ['Trainer +2', 'land ×1.15', 'handicap ×1.09'],
		total: '+2.5 Magma'
	});
	const rookie = example({ example: { ...e, side: 'aqua', sea: true, home: 1.3, rate: 0.75, points: 2.1 } } as unknown as Rules);
	assert.deepEqual(rookie.parts.slice(1), ['sea ×1.3', 'handicap ×1.09', 'your mode ×0.75']);
	assert.equal(rookie.total, '+2.1 Aqua');
});
