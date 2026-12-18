import test from 'node:test';
import assert from 'node:assert/strict';
import { accDelta, formatAcc, formatPower, learnChipLine, learnTitle, powerDelta } from './learn.ts';
import type { LearnMove } from './api.ts';

const mv = (over: Partial<LearnMove>): LearnMove => ({
	id: 1,
	name: 'Move',
	type: 'Normal',
	category: 'physical',
	power: 40,
	accuracy: 100,
	pp: 20,
	maxPp: 20,
	...over
});

test('formats power and accuracy', () => {
	assert.equal(formatPower(0), '—');
	assert.equal(formatPower(1), 'Var');
	assert.equal(formatPower(95), '95');
	assert.equal(formatAcc(0), '—');
	assert.equal(formatAcc(85), '85%');
});

test('computes power deltas only for fixed damaging moves', () => {
	assert.equal(powerDelta(mv({ power: 95 }), mv({ power: 40 })), 'up');
	assert.equal(powerDelta(mv({ power: 40 }), mv({ power: 95 })), 'down');
	assert.equal(powerDelta(mv({ power: 80 }), mv({ power: 80 })), null);
	assert.equal(powerDelta(mv({ power: 0, category: 'status' }), mv({ power: 40 })), null);
	assert.equal(powerDelta(mv({ power: 1 }), mv({ power: 40 })), null);
});

test('computes accuracy deltas including never-miss attacks and skipping self-status', () => {
	assert.equal(accDelta(mv({ accuracy: 100 }), mv({ accuracy: 85 })), 'up');
	assert.equal(accDelta(mv({ accuracy: 85 }), mv({ accuracy: 100 })), 'down');
	assert.equal(accDelta(mv({ power: 60, accuracy: 0 }), mv({ power: 60, accuracy: 100 })), 'up');
	assert.equal(accDelta(mv({ power: 0, accuracy: 0, category: 'status' }), mv({ power: 40, accuracy: 100 })), null);
});

test('formats mon title and chip line', () => {
	assert.equal(learnTitle({ dex: 258, species: 'Mudkip', level: 12, types: ['Water'] }), 'Mudkip');
	assert.equal(learnTitle({ dex: 258, species: 'Mudkip', nick: 'KIP', level: 12, types: ['Water'] }), 'KIP');
	assert.equal(
		learnChipLine({
			t: 'learn',
			on: true,
			cursor: 0,
			mon: { dex: 260, species: 'Swampert', nick: 'Swampy', level: 42, types: ['Water', 'Ground'] },
			newMove: mv({ name: 'Earthquake', power: 100 })
		}),
		'Swampy · Earthquake'
	);
});
