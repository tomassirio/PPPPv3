import test from 'node:test';
import assert from 'node:assert/strict';
import { KONAMI_DONE, konamiStep } from './konami.ts';

const keys = { a: 'KeyZ', b: 'KeyX' };
const type = (codes: string[]) => codes.reduce((n, c) => konamiStep(n, c, keys), 0);
const arrows = ['ArrowUp', 'ArrowUp', 'ArrowDown', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'ArrowLeft', 'ArrowRight'];

test('the code with letters or with the B and A keys', () => {
	assert.equal(type([...arrows, 'KeyB', 'KeyA']), KONAMI_DONE);
	assert.equal(type([...arrows, 'KeyX', 'KeyZ']), KONAMI_DONE);
});

test('a wrong key starts over; extra Ups still start it', () => {
	assert.equal(type([...arrows.slice(0, 3), 'KeyQ']), 0);
	assert.equal(type(['ArrowUp', ...arrows, 'KeyB', 'KeyA']), KONAMI_DONE);
	assert.equal(type(['ArrowDown', ...arrows, 'KeyB', 'KeyA']), KONAMI_DONE);
});
