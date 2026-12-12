import { test } from 'node:test';
import assert from 'node:assert/strict';
import { opensItself } from './whatnow.ts';

test('only a stuck Rookie, once per step', () => {
	const w = { t: 'whatnow' as const, step: 'rustboro-gym', text: 'x', stuck: true };
	assert.equal(opensItself('rookie', w, ''), true);
	assert.equal(opensItself('rookie', w, 'rustboro-gym'), false); // closed on this step
	assert.equal(opensItself('rookie', w, 'devon-goods'), true); // closed an older one
	assert.equal(opensItself('rookie', { ...w, stuck: false }, ''), false);
	assert.equal(opensItself('experienced', w, ''), false);
	assert.equal(opensItself('nuzlocke', w, ''), false);
	assert.equal(opensItself('rookie', null, ''), false);
});
