// node --test (npm test): Help me's strokes.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { markOf, pointIn, simplify, type Point } from './help.ts';

test('simplify: at most 64, the ends kept, short strokes untouched', () => {
	const stroke = Array.from({ length: 500 }, (_, i): Point => [i / 499, 0.5]);
	const s = simplify(stroke);
	assert.equal(s.length, 64);
	assert.deepEqual(s[0], stroke[0]);
	assert.deepEqual(s[63], stroke[499]);
	assert.ok(s.every((p, i) => i === 0 || p[0] > s[i - 1][0]), 'in order, no repeats');
	const short = stroke.slice(0, 10);
	assert.equal(simplify(short), short);
	assert.equal(simplify(stroke.slice(0, 65)).length, 64);
});

test('markOf: a tap when it barely moves, else a line', () => {
	assert.deepEqual(markOf([[0.5, 0.5], [0.51, 0.505]]), { kind: 'tap', points: [[0.5, 0.5]] });
	assert.deepEqual(markOf([[0.5, 0.5]]), { kind: 'tap', points: [[0.5, 0.5]] });
	assert.deepEqual(markOf([[0.1, 0.1], [0.4, 0.1]]), { kind: 'line', points: [[0.1, 0.1], [0.4, 0.1]] });
});

test('pointIn: 0–1, clamped, 3 decimals', () => {
	const box = { left: 100, top: 50, width: 300, height: 200 };
	assert.deepEqual(pointIn(250, 150, box), [0.5, 0.5]);
	assert.deepEqual(pointIn(0, 400, box), [0, 1]);
	assert.deepEqual(pointIn(200, 100, box), [0.333, 0.25]);
});
