// node --test (npm test): ask resolves true on OK, false on cancel.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ask, host } from './confirm.ts';

test('ask resolves with the answer and clears', async () => {
	const yes = ask({ title: 'Sure?' });
	host.open?.done(true);
	assert.equal(await yes, true);
	assert.equal(host.open, undefined);
	const no = ask({ title: 'Sure?' });
	host.open?.done(false);
	assert.equal(await no, false);
});
