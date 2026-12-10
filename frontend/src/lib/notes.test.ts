// node --test (npm test): the composer's slot machine, its sentence and type-ahead.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { act, complete, draft, filterWords, open, options, pick, render, sentence, start, type Action, type Composer } from './notes.ts';
import type { NoteWords } from './api.ts';

const w: NoteWords = {
	phrases: ['____ ahead', 'No ____ ahead', 'Beware of ____', 'Try ____', 'Praise ____!'],
	conjunctions: ['and then', 'but', ','],
	words: { Pokémon: ['Bulbasaur', 'Ivysaur', 'Kyogre', 'Zubat'], Items: ['Poké Ball', 'Potion', 'PP Up', 'Rare Candy'], Moves: [], Things: ['rain', 'Team Aqua', 'Team Magma'] }
};

/** Runs actions from c, failing on a close or a leave. */
function run(c: Composer, ...as: Action[]): Composer {
	for (const a of as) {
		const next = act(c, w, a);
		assert.ok(next && next !== 'leave', `${a} at ${c.slot}/${c.focus} ended the composer`);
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
});

test('opens on a random phrase, its word slot open: one pick and Leave', () => {
	let c = start(w, () => 0.5); // phrase 2 of 5
	assert.equal(c.phrase, 2);
	assert.deepEqual([c.slot, c.focus, c.tab, c.cursor], ['word', 'grid', 'Pokémon', 0]);
	assert.equal(text(c), 'Beware of ___');
	assert.equal(complete(c), false);
	assert.equal(act(c, w, 'start'), c); // Start does nothing until complete
	c = run(c, 'right', 'right', 'right', 'choose'); // Zubat
	assert.equal(c.word, 'Zubat');
	assert.equal(c.focus, 'leave'); // nothing empty left
	assert.equal(text(c), 'Beware of Zubat');
	assert.equal(act(c, w, 'choose'), 'leave');
	assert.equal(act(run(c, 'back'), w, 'start'), 'leave'); // Start leaves from anywhere
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Pokémon', word: 'Zubat', scope: 'public' });
});

test('the grid: rows wrap, columns clamp, pages', () => {
	let c = start(w, () => 0); // words: 3 columns
	c = run(c, 'right', 'right', 'right');
	assert.equal(c.cursor, 3); // wrapped to the second row
	c = run(c, 'up');
	assert.equal(c.cursor, 0);
	c = run(c, 'up', 'left');
	assert.equal(c.cursor, 0); // the edges hold
	c = run(c, 'right', 'down');
	assert.equal(c.cursor, 3); // under a missing cell: the last one
	c = run(c, 'pageUp');
	assert.equal(c.cursor, 0);
	c = run(c, 'pageDown');
	assert.equal(c.cursor, 3);
});

test('reopening a slot replaces only it; a word keeps its category', () => {
	let c = start(w, () => 0);
	c = run(c, 'r', 'r', 'r', 'right', 'choose'); // Things: Team Aqua
	assert.deepEqual([c.cat, c.word], ['Things', 'Team Aqua']);
	c = open(c, w, 'phrase');
	assert.deepEqual([c.focus, c.cursor], ['grid', 0]);
	c = run(c, 'right', 'right', 'right', 'right', 'choose'); // Praise ____!
	assert.equal(text(c), 'Praise Team Aqua!');
	assert.equal(c.focus, 'leave');
	c = open(c, w, 'word');
	assert.deepEqual([c.tab, c.cursor], ['Things', 1]); // its tab, the word selected
	c = run(c, 'l'); // Moves: no words yet
	assert.equal(options(c, w).length, 0);
	assert.equal(act(c, w, 'choose'), c); // nothing to pick
	assert.equal(c.word, 'Team Aqua'); // switching tabs picks nothing
});

test('the second part: add, fill in order, remove', () => {
	let c = pick(start(w, () => 0.5), w, 3); // Beware of Zubat
	c = open(c, w, 'more');
	assert.deepEqual([c.slot, c.focus], ['conj', 'grid']);
	assert.equal(text(c), 'Beware of Zubat\n___ ___');
	assert.equal(complete(c), false);
	c = pick(c, w, 1); // but
	assert.deepEqual([c.slot, c.cursor], ['phrase2', 0]);
	c = pick(c, w, 4); // praise ____!
	assert.deepEqual([c.slot, c.tab], ['word2', 'Pokémon']);
	assert.equal(text(c), 'Beware of Zubat\nbut praise ___!');
	c = pick(run(c, 'r', 'r', 'r'), w, 0); // Things: rain
	assert.equal(c.focus, 'leave');
	assert.equal(text(c), render(w, 2, 'Zubat', 1, 4, 'rain'));
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Pokémon', word: 'Zubat', conj: 1, phrase2: 4, cat2: 'Things', word2: 'rain', scope: 'public' });
	c = open(c, w, 'conj');
	assert.equal(c.cursor, 1);
	c = pick(c, w, 2); // ","
	assert.equal(text(c), 'Beware of Zubat,\nPraise rain!');
	c = open(c, w, 'conj');
	assert.equal(options(c, w).at(-1), 'Remove second part');
	c = pick(c, w, 3);
	assert.equal(text(c), 'Beware of Zubat');
	assert.deepEqual(draft(c), { phrase: 2, cat: 'Pokémon', word: 'Zubat', scope: 'public' });
	assert.equal(c.focus, 'leave');
});

test('L and R: slots, except in a word grid where they switch tabs; Tab always moves slots', () => {
	let c = start(w, () => 0);
	c = run(c, 'r');
	assert.deepEqual([c.slot, c.tab, c.cursor], ['word', 'Items', 0]);
	c = run(c, 'l', 'l');
	assert.equal(c.tab, 'Things'); // tabs wrap
	c = run(c, 'prevSlot');
	assert.equal(c.slot, 'phrase');
	c = run(c, 'l');
	assert.equal(c.slot, 'phrase'); // the first slot holds
	c = run(c, 'r');
	assert.equal(c.slot, 'word');
	c = run(c, 'nextSlot');
	assert.equal(c.slot, 'word'); // one part: no further slot in the grid
	c = open(c, w, 'more');
	c = run(c, 'r', 'r', 'r');
	assert.deepEqual([c.slot, c.focus], ['word2', 'grid']);
});

test('B goes up a level: grid, slots, close; slots reach + and then…', () => {
	let c = start(w, () => 0);
	c = run(c, 'back');
	assert.deepEqual([c.slot, c.focus], ['word', 'slots']);
	c = run(c, 'left');
	assert.equal(c.slot, 'phrase');
	c = run(c, 'right', 'right');
	assert.equal(c.slot, 'more');
	c = run(c, 'right');
	assert.equal(c.slot, 'more'); // the last holds
	c = run(c, 'choose');
	assert.deepEqual([c.slot, c.focus], ['conj', 'grid']); // the second part, its conjunction open
	c = run(c, 'back', 'left', 'choose');
	assert.deepEqual([c.slot, c.focus], ['word', 'grid']);
	assert.equal(act(run(c, 'back'), w, 'back'), null);
	c = pick(c, w, 0); // a word: on to the empty conjunction
	assert.equal(c.slot, 'conj');
});

test('Leave focus and Select', () => {
	let c = pick(start(w, () => 0), w, 0);
	assert.equal(c.focus, 'leave');
	c = run(c, 'select');
	assert.equal(c.scope, 'team');
	assert.equal(run(c, 'select').scope, 'public');
	c = run(c, 'back');
	assert.deepEqual([c.slot, c.focus], ['word', 'slots']);
});

test('type-ahead: substring, case and accents blind; reopening clears it', () => {
	assert.deepEqual(filterWords(w.words.Items, 'poke'), ['Poké Ball']);
	assert.deepEqual(filterWords(w.words.Items, ' P '), ['Poké Ball', 'Potion', 'PP Up']);
	assert.deepEqual(filterWords(w.words.Items, ''), w.words.Items);
	const c = { ...start(w, () => 0), filter: 'saur' };
	assert.deepEqual(options(c, w), ['Bulbasaur', 'Ivysaur']);
	assert.equal(pick(c, w, 1).word, 'Ivysaur');
	assert.equal(open(pick(c, w, 1), w, 'word').filter, '');
});

test('no words yet: the composer still opens', () => {
	const c = start({ phrases: [], conjunctions: [], words: {} });
	assert.equal(complete(c), false);
	assert.deepEqual(options(c, w), w.words['Pokémon']);
});
