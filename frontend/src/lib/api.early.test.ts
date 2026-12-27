// node --test: answers asked for ahead of a move are taken once, by the screen they were for.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { early, hall, landed, readAlerts } from './api.ts';

test('early: one answer for the next call, then the brain again', async () => {
	let calls = 0;
	globalThis.fetch = (async () => new Response(JSON.stringify({ n: ++calls }))) as typeof fetch;
	early(() => void [hall(), hall()]);
	assert.equal(calls, 1);
	await landed();
	assert.deepEqual(await hall(), { n: 1 });
	assert.deepEqual(await hall(), { n: 2 });
	early(() => void hall());
	await readAlerts(1); // a change: what was asked before it is dropped
	assert.deepEqual(await hall(), { n: 5 });
});

test('early: a failure reaches whoever takes it, and nobody else', async () => {
	globalThis.fetch = (async () => new Response('{"error":"down"}', { status: 500 })) as typeof fetch;
	early(() => void hall());
	await landed();
	await assert.rejects(hall(), /down/);
});
