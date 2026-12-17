// node --test (npm test): the composer's steps, its sentence and search.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { act, complete, draft, filterWords, go, options, pick, render, sentence, start, type Action, type Composer } from './notes.ts';
import type { NoteWords } from './api.ts';

const w: NoteWords = {
	phrases: ['____ ahead', 'No ____ ahead', 'Beware of ____', 'Try ____', 'Praise ____!'],
	conjunctions: ['and then', 'but', ','],
	words: { Pokémon: ['Bulbasaur', 'Ivysaur', 'Kyogre', 'Zubat'], Items: ['Poké Ball', 'Potion', 'PP Up', 'Rare Candy'], Moves: [], Things: ['rain', 'Team Aqua', 'Team Magma'] },
	moveTypes: []
};

/** Runs actions from c with cols columns, failing on a close or a leave. */
function run(c: Composer, cols: number, ...as: Action[]): Composer {
	for (const a of as) {
		const next = act(c, w, a, cols);
		assert.ok(next && next !== 'leave', `${a} at ${c.step} ended the composer`);
		c = next;
	}
	return c;
}
const text = (c: Composer) =>
	sentence(c, w)
		.map((line) => line.map((s) => s.text).join(''))
		.join('\n');

test('render matches the brain', () => {
	assert.equal(render(w, 0, 'Team Magma', null, 0, ''), 'Team Magma ahead');
	assert.equal(render(w, 2, 'Team Aqua', 1, 4, 'rain'), 'Beware of Team Aqua\nbut praise rain!');
	assert.equal(render(w, 3, 'Surf', 0, 0, 'Kyogre'), 'Try Surf\nand then Kyogre ahead'); // starts with the word
	assert.equal(render(w, 2, 'a trap', 2, 1, 'rain'), 'Beware of a trap,\nNo rain ahead'); // "," keeps the capital
	const withBare: NoteWords = { ...w, phrases: [...w.phrases, '____'] };
	assert.equal(render(withBare, 2, 'Team Aqua', 1, 5, 'Bulbasaur'), 'Beware of Team Aqua\nbut Bulbasaur');
});

test('the phrase first, then its word, then the review: one part and Leave', () => {
	let c = start();
	assert.deepEqual([c.step, c.cursor, c.find], ['phrase', 0, false]); // keys go to the phrase list, never the search
	assert.equal(text(c), '___');
	assert.equal(act(c, w, 'start'), c); // Start does nothing until complete
	c = run(c, 1, 'down', 'down', 'choose'); // Beware of ____
	assert.deepEqual([c.step, c.tab, c.cursor], ['word', 'Pokémon', 0]);
	assert.equal(text(c), 'Beware of ___');
	c = run(c, 3, 'right', 'right', 'right', 'choose'); // Zubat, on the second row of three
	assert.deepEqual([c.step, c.cursor], ['review', 0]);
	assert.equal(text(c), 'Beware of Zubat');
	assert.equal(act(c, w, 'choose'), 'leave'); // the review opens on Leave
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Pokémon', word: 'Zubat', scope: 'public' });
});

test('the grid: rows wrap, columns clamp, pages, and up off the top reaches the search', () => {
	let c = run(start(), 1, 'choose');
	c = run(c, 3, 'right', 'right', 'right');
	assert.equal(c.cursor, 3);
	c = run(c, 3, 'up');
	assert.equal(c.cursor, 0);
	c = run(c, 3, 'left');
	assert.equal(c.cursor, 0); // the edges hold
	c = run(c, 3, 'right', 'down');
	assert.equal(c.cursor, 3); // under a missing cell: the last one
	c = run(c, 3, 'pageUp', 'pageDown');
	assert.equal(c.cursor, 3);
	c = run(c, 3, 'up', 'up');
	assert.equal(c.find, true);
	assert.equal(act(c, w, 'choose', 3) && (act(c, w, 'choose', 3) as Composer).word, ''); // in the search, A picks nothing
	c = run(c, 3, 'down');
	assert.deepEqual([c.find, c.cursor], [false, 0]);
	const phrases = run(start(), 2, 'up');
	assert.equal(phrases.find, false); // no search over the phrases
});

test('L and R switch the word categories; a word keeps its category when revisited', () => {
	let c = run(start(), 1, 'down', 'down', 'down', 'down', 'choose'); // Praise ____!
	c = run(c, 2, 'r', 'r', 'r');
	assert.equal(c.tab, 'Things');
	c = run(c, 2, 'l', 'l', 'l', 'l');
	assert.equal(c.tab, 'Things'); // tabs wrap
	c = run(c, 2, 'right', 'choose');
	assert.equal(text(c), 'Praise Team Aqua!');
	c = go(c, w, 'word');
	assert.deepEqual([c.tab, c.cursor], ['Things', 1]);
	c = run(c, 2, 'l'); // Moves: no words yet
	assert.equal(options(c, w).length, 0);
	assert.equal(act(c, w, 'choose'), c);
	c = go(c, w, 'phrase');
	c = run(c, 1, 'up', 'up', 'up', 'choose'); // from Praise up to No ____ ahead: the word is kept, so straight to the review
	assert.deepEqual([c.step, text(c)], ['review', 'No Team Aqua ahead']);
});

test('the second part: added from the review, filled in order, removed', () => {
	let c = pick(pick(start(), w, 2), w, 3); // Beware of Zubat
	c = run(c, 1, 'down', 'choose'); // "Add a second part"
	assert.deepEqual([c.step, c.two], ['conj', true]);
	assert.equal(text(c), 'Beware of Zubat\n___ ___');
	assert.equal(complete(c), false);
	c = pick(c, w, 1); // but
	assert.deepEqual([c.step, c.cursor], ['phrase2', 0]);
	c = pick(c, w, 4); // praise ____!
	assert.deepEqual([c.step, c.tab], ['word2', 'Pokémon']);
	assert.equal(text(c), 'Beware of Zubat\nbut praise ___!');
	c = pick(run(c, 1, 'r', 'r', 'r'), w, 0); // Things: rain
	assert.equal(c.step, 'review');
	assert.equal(text(c), render(w, 2, 'Zubat', 1, 4, 'rain'));
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Pokémon', word: 'Zubat', conj: 1, phrase2: 4, cat2: 'Things', word2: 'rain', scope: 'public' });
	c = pick(go(c, w, 'conj'), w, 2); // ","
	assert.equal(text(c), 'Beware of Zubat,\nPraise rain!');
	c = run(c, 1, 'down', 'choose'); // "Remove the second part"
	assert.equal(text(c), 'Beware of Zubat');
	assert.deepEqual([c.step, c.cursor], ['review', 1]);
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Pokémon', word: 'Zubat', scope: 'public' });
});

test('B goes back a step; from the phrase it closes; from an unpicked conjunction it drops the second part', () => {
	let c = pick(pick(start(), w, 0), w, 0); // Bulbasaur ahead
	c = run(c, 1, 'back');
	assert.equal(c.step, 'word');
	c = run(c, 1, 'back');
	assert.equal(c.step, 'phrase');
	assert.equal(act(c, w, 'back'), null);
	c = run(go(c, w, 'review'), 1, 'down', 'choose', 'back');
	assert.deepEqual([c.step, c.two, text(c)], ['review', false, 'Bulbasaur ahead']);
	c = run(c, 1, 'down', 'choose');
	c = pick(c, w, 0); // and then
	c = run(c, 1, 'back', 'back');
	assert.deepEqual([c.step, c.two], ['review', true]); // a picked conjunction stays
	c = run(c, 1, 'back');
	assert.equal(c.step, 'word2');
});

test('who reads it: the review row, left and right, and Select anywhere', () => {
	let c = pick(pick(start(), w, 0), w, 0);
	c = run(c, 1, 'down', 'down', 'right');
	assert.equal(c.scope, 'team');
	c = run(c, 1, 'choose');
	assert.equal(c.scope, 'public');
	c = run(go(c, w, 'phrase'), 1, 'select');
	assert.equal(c.scope, 'team');
	assert.equal(act(c, w, 'start'), 'leave'); // Start leaves from anywhere once complete
});

test('search: substring, case and accents blind; a new category or step clears it', () => {
	assert.deepEqual(filterWords(w.words.Items, 'poke'), ['Poké Ball']);
	assert.deepEqual(filterWords(w.words.Items, ' P '), ['Poké Ball', 'Potion', 'PP Up']);
	let c = { ...run(start(), 1, 'choose', 'r'), filter: 'pot' };
	assert.deepEqual(options(c, w), ['Potion']);
	assert.equal(run(c, 1, 'r').filter, '');
	assert.equal(go(c, w, 'word').filter, '');
});

test('no words yet: the composer still opens', () => {
	const none: NoteWords = { phrases: [], conjunctions: [], words: {}, moveTypes: [] };
	const c = start();
	assert.equal(options(c, none).length, 0);
	assert.equal(act(c, none, 'choose'), c);
});
