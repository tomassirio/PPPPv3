// node --test (npm test): the wall's tile size.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { tileWidth } from './watch.ts';

test('one count per term: width and height limits for 1..n columns', () => {
	assert.equal(tileWidth(1, 8), 'max(min((100cqw - 0px) / 1, (100cqh - 0px) / 1 * 1.5))');
	assert.equal(
		tileWidth(3, 10),
		'max(min((100cqw - 0px) / 1, (100cqh - 20px) / 3 * 1.5), min((100cqw - 10px) / 2, (100cqh - 10px) / 2 * 1.5), min((100cqw - 20px) / 3, (100cqh - 0px) / 1 * 1.5))'
	);
	assert.equal(tileWidth(0, 8), tileWidth(1, 8));
});
