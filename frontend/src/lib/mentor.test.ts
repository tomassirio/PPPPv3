// node --test (npm test): the Mentor panel's words and cards.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { cards, rookieReason, stateLine } from './mentor.ts';
import type { MentorGift, SentGift } from './api.ts';

test('stateLine', () => {
	const s: SentGift = { id: 1, what: '3 Rare Candies', to: 'Ana', at: '2026-12-09T12:00:00Z', state: 'waiting' };
	assert.equal(stateLine(s), 'Waiting for Ana to play');
	assert.equal(stateLine({ ...s, state: 'full' }), "Ana's PC is full");
	assert.equal(stateLine({ ...s, state: 'delivered' }), "In Ana's PC");
});

test('rookieReason', () => {
	assert.equal(rookieReason('', null), '');
	assert.equal(rookieReason('full', null), 'Has 2 mentors');
	assert.equal(rookieReason('switched', '2026-12-21T12:00:00Z'), 'Next pick on Mon 21 Dec');
});

test('cards: the stones share one card', () => {
	const g = (id: string): MentorGift => ({ id, name: id, qty: 1, why: '', used: false });
	const ids = cards(['rare-candy', 'pp-up', 'fire-stone', 'water-stone', 'moon-stone', 'lucky-egg'].map(g)).map((c) => c.map((x) => x.id).join('+'));
	assert.deepEqual(ids, ['rare-candy', 'pp-up', 'fire-stone+water-stone+moon-stone', 'lucky-egg']);
});
