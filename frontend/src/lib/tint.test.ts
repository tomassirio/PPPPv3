// node --test (npm test): the play screen's tint.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { tintOf } from './tint.ts';

test('tint from a play socket message', () => {
	assert.equal(tintOf({ zone: 'route-104', name: 'Route 104', look: 'magma' }), 'magma');
	assert.equal(tintOf({ zone: 'route-103', name: 'Route 103', look: 'aqua' }), 'aqua');
	assert.equal(tintOf({ zone: 'route-101', name: 'Route 101', look: null }), null);
	assert.equal(tintOf({ zone: '', name: '', look: 'purple' }), null);
	assert.equal(tintOf({ toast: '+2.3 Route 110' }), undefined);
	assert.equal(tintOf({ status: 'restarting' }), undefined);
	assert.equal(tintOf(null), undefined);
});
