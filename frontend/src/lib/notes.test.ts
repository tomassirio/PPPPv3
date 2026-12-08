// node --test (npm test): the composer's step machine, its preview and type-ahead.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { act, draft, filterWords, jump, preview, render, start, type Composer } from './notes.ts';
import type { NoteWords } from './api.ts';

const w: NoteWords = {
	phrases: ['____ ahead', 'No ____ ahead', 'Beware of ____', 'Try ____', 'Praise ____!'],
	conjunctions: ['and then', 'but', ','],
	words: { Pokémon: ['Bulbasaur', 'Ivysaur', 'Kyogre'], Items: ['Poké Ball', 'Potion', 'PP Up', 'Rare Candy'], Moves: [], Things: ['rain', 'Team Aqua', 'Team Magma'] }
};

/** Runs actions from c, failing on a close or a leave. */
function run(c: Composer, ...as: Parameters<typeof act>[2][]): Composer {
	for (const a of as) {
		const next = act(c, w, a);
		assert.ok(next && next !== 'leave', `${a} at ${c.step} ended the composer`);
		c = next;
	}
	return c;
}

test('render matches the brain', () => {
	assert.equal(render(w, 0, 'Team Magma', null, 0, ''), 'Team Magma ahead');
	assert.equal(render(w, 2, 'Team Aqua', 1, 4, 'rain'), 'Beware of Team Aqua\nbut praise rain!');
	assert.equal(render(w, 3, 'Surf', 0, 0, 'Kyogre'), 'Try Surf\nand then Kyogre ahead'); // starts with the word
	assert.equal(render(w, 2, 'a trap', 2, 1, 'rain'), 'Beware of a trap,\nNo rain ahead'); // "," keeps the capital
});

test('one part: phrase, category, word, Done, preview, Leave', () => {
	let c = run(start(), 'down', 'down', 'choose'); // Beware of ____
	assert.equal(c.step, 'cat');
	assert.equal(preview(c, w), 'Beware of …');
	c = run(c, 'down', 'down', 'down', 'choose'); // Things
	assert.equal(c.step, 'word');
	c = run(c, 'down');
	assert.equal(preview(c, w), 'Beware of Team Aqua'); // the highlighted word shows
	c = run(c, 'choose');
	assert.equal(c.step, 'more');
	c = run(c, 'choose'); // Done
	assert.equal(c.step, 'preview');
	c = run(c, 'right');
	assert.equal(c.scope, 'team');
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Things', word: 'Team Aqua', scope: 'team' });
	assert.equal(act(c, w, 'choose'), 'leave');
});

test('two parts, and back through every step', () => {
	let c = run(start(), 'choose', 'down', 'choose', 'pageDown', 'choose'); // ____ ahead, Items, Rare Candy (the last)
	assert.equal(c.word, 'Rare Candy');
	c = run(c, 'down', 'down', 'choose'); // but
	assert.equal(c.step, 'phrase2');
	assert.equal(preview(c, w), 'Rare Candy ahead\nbut … ahead'); // the highlighted phrase shows
	c = run(c, 'pageDown', 'choose', 'pageDown', 'choose', 'choose'); // Praise ____!, Things, rain
	assert.equal(c.step, 'preview');
	assert.equal(preview(c, w), 'Rare Candy ahead\nbut praise rain!');
	assert.deepEqual(draft(c), { phrase: 0, cat: 'Items', word: 'Rare Candy', conj: 1, phrase2: 4, cat2: 'Things', word2: 'rain', scope: 'public' });
	const steps = [];
	for (;;) {
		const b = act(c, w, 'back');
		if (b === null) break;
		c = b as Composer;
		steps.push(`${c.step}@${c.cursor}`);
	}
	// Each step back lands on what was picked there.
	assert.deepEqual(steps, ['word2@0', 'cat2@3', 'phrase2@4', 'more@2', 'word@3', 'cat@1', 'phrase@0']);
});

test('preview Back and an empty list', () => {
	let c = run(start(), 'choose', 'down', 'down', 'choose'); // Moves: no words yet
	assert.equal(c.step, 'word');
	assert.equal(act(c, w, 'choose'), c); // nothing to pick
	c = run(start(), 'choose', 'pageDown', 'choose', 'choose', 'choose', 'down'); // Things, rain, Done, then Back
	assert.equal(run(c, 'choose').step, 'more');
});

test('type-ahead: substring, case and accents blind; L and R jump by initial', () => {
	assert.deepEqual(filterWords(w.words.Items, 'poke'), ['Poké Ball']);
	assert.deepEqual(filterWords(w.words.Items, ' P '), ['Poké Ball', 'Potion', 'PP Up']);
	assert.deepEqual(filterWords(w.words.Items, ''), w.words.Items);
	const list = ['Abra', 'Aron', 'Bagon', 'Beldum', 'Cacnea'];
	assert.equal(jump(list, 0, 1), 2);
	assert.equal(jump(list, 2, 1), 4);
	assert.equal(jump(list, 4, 1), 4); // the last letter
	assert.equal(jump(list, 4, -1), 2); // the start of the B's
	assert.equal(jump(list, 3, -1), 0);
	let c = run(start(), 'choose', 'choose'); // ____ ahead, Pokémon
	c = run({ ...c, filter: 'saur' }, 'down');
	assert.equal(preview(c, w), 'Ivysaur ahead');
	c = run({ ...c, filter: '', cursor: 0 }, 'r');
	assert.equal(c.cursor, 1); // B to I
	assert.equal(run(start(), 'r').cursor, 4); // off the word steps R pages (8 lines, clamped)
});

test('close', () => {
	assert.equal(act(start(), w, 'back'), null); // back at the first step
	assert.equal(act(run(start(), 'choose'), w, 'close'), null);
});
