// The note composer's steps (souls marks spec, "The composer"): the phrase first, then the word for its
// blank, then, if wanted, a conjunction and a second phrase and word, then a review to Leave from.
// Pure, so node --test checks it; Composer.svelte draws it and feeds it keys.
import type { NoteDraft, NoteWords } from './api.ts';

export const CATS = ['Pokémon', 'Items', 'Moves', 'Things'] as const;
export type Cat = (typeof CATS)[number];
export type Step = 'phrase' | 'word' | 'conj' | 'phrase2' | 'word2' | 'review';
/** The review's rows, top to bottom. */
export const REVIEW = ['leave', 'second', 'scope'] as const;

export type Composer = {
	phrase: number | null;
	cat: Cat;
	word: string; // '' is empty
	two: boolean; // a second part
	conj: number | null;
	phrase2: number | null;
	cat2: Cat;
	word2: string;
	scope: 'public' | 'team';
	step: Step;
	cursor: number; // in the step's list, or the review's rows
	tab: Cat; // a word step's category
	filter: string; // a word step's search
	find: boolean; // a word step's search field has the keys
};

export type Action = 'up' | 'down' | 'left' | 'right' | 'pageUp' | 'pageDown' | 'l' | 'r' | 'choose' | 'back' | 'start' | 'select' | 'find';

/** Case- and accent-blind: "poke" finds "Poké Ball". */
const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
export const filterWords = (list: string[], q: string) => (q.trim() ? list.filter((w) => fold(w).includes(fold(q.trim()))) : list);

/** The note's text, as the brain renders it (ground.Render): a second part goes on its own line after
 * the conjunction, lowercased unless it starts with the word; "," ends the first line instead. */
export function render(w: NoteWords, phrase: number, word: string, conj: number | null, phrase2: number, word2: string): string {
	const first = w.phrases[phrase].replace('____', word);
	if (conj === null) return first;
	const second = w.phrases[phrase2].replace('____', word2);
	if (w.conjunctions[conj] === ',') return `${first},\n${second}`;
	const lower = w.phrases[phrase2].startsWith('____') ? second : second.charAt(0).toLowerCase() + second.slice(1);
	return `${first}\n${w.conjunctions[conj]} ${lower}`;
}

export const isWord = (s: Step) => s === 'word' || s === 'word2';
/** The steps there are, in order. */
export const steps = (c: Composer): Step[] => (c.two ? ['phrase', 'word', 'conj', 'phrase2', 'word2', 'review'] : ['phrase', 'word', 'review']);
const empty = (c: Composer, s: Step) =>
	({ phrase: c.phrase === null, word: !c.word, conj: c.conj === null, phrase2: c.phrase2 === null, word2: !c.word2, review: false })[s];
export const complete = (c: Composer) => steps(c).every((s) => !empty(c, s));

export function start(): Composer {
	return {
		phrase: null,
		cat: 'Pokémon',
		word: '',
		two: false,
		conj: null,
		phrase2: null,
		cat2: 'Pokémon',
		word2: '',
		scope: 'public',
		step: 'phrase',
		cursor: 0,
		tab: 'Pokémon',
		filter: '',
		find: false
	};
}

/** What a list step lists (the review has its rows instead). */
export function options(c: Composer, w: NoteWords): string[] {
	switch (c.step) {
		case 'phrase':
		case 'phrase2':
			return w.phrases;
		case 'conj':
			return w.conjunctions;
		case 'word':
		case 'word2':
			return filterWords(w.words[c.tab] ?? [], c.filter);
		case 'review':
			return [];
	}
}

/** Goes to a step, its cursor on what it holds. */
export function go(c: Composer, w: NoteWords, step: Step): Composer {
	const tab = step === 'word2' ? c.cat2 : c.cat;
	const at = {
		phrase: c.phrase ?? 0,
		phrase2: c.phrase2 ?? 0,
		conj: c.conj ?? 0,
		word: (w.words[tab] ?? []).indexOf(c.word),
		word2: (w.words[tab] ?? []).indexOf(c.word2),
		review: 0
	}[step];
	return { ...c, step, tab, filter: '', find: false, cursor: Math.max(0, at) };
}

/** Picks entry i of a list step, then goes to the next empty step, or the review. */
export function pick(c: Composer, w: NoteWords, i: number): Composer {
	const lit = options(c, w)[i];
	if (lit === undefined) return c; // an empty list: nothing to pick
	let d: Composer;
	if (c.step === 'word') d = { ...c, word: lit, cat: c.tab };
	else if (c.step === 'word2') d = { ...c, word2: lit, cat2: c.tab };
	else d = { ...c, [c.step]: i };
	const order = steps(d);
	return go(d, w, order.slice(order.indexOf(c.step) + 1).find((s) => empty(d, s)) ?? 'review');
}

const one = (c: Composer): Composer => ({ ...c, two: false, conj: null, phrase2: null, word2: '' });

/** One key or button; cols is the grid's column count. null closes; 'leave' sends the note. */
export function act(c: Composer, w: NoteWords, a: Action, cols = 1): Composer | 'leave' | null {
	if (a === 'start') return complete(c) ? 'leave' : c;
	if (a === 'select') return { ...c, scope: c.scope === 'public' ? 'team' : 'public' };
	const order = steps(c);
	const back = () => {
		if (c.step === 'phrase') return null;
		if (c.step === 'conj') return go(c.conj === null ? one(c) : c, w, 'review'); // B drops an unpicked second part
		return go(c, w, order[order.indexOf(c.step) - 1]);
	};
	if (c.find) return a === 'down' || a === 'choose' || a === 'back' ? { ...c, find: false, cursor: 0 } : c;
	if (c.step === 'review') {
		const row = REVIEW[c.cursor];
		switch (a) {
			case 'up':
			case 'down':
				return { ...c, cursor: Math.max(0, Math.min(REVIEW.length - 1, c.cursor + (a === 'up' ? -1 : 1))) };
			case 'left':
			case 'right':
				return row === 'scope' ? { ...c, scope: a === 'left' ? 'public' : 'team' } : c;
			case 'choose':
				if (row === 'leave') return complete(c) ? 'leave' : c;
				if (row === 'scope') return { ...c, scope: c.scope === 'public' ? 'team' : 'public' };
				return c.two ? { ...one(c), cursor: 1 } : go({ ...c, two: true }, w, 'conj');
			case 'back':
				return back();
			default:
				return c;
		}
	}
	const n = options(c, w).length;
	const at = (i: number) => ({ ...c, cursor: Math.max(0, Math.min(n - 1, i)) });
	switch (a) {
		case 'left':
			return at(c.cursor - 1);
		case 'right':
			return at(c.cursor + 1);
		case 'up': // off the top row of a word grid: its search
			return c.cursor >= cols ? at(c.cursor - cols) : isWord(c.step) ? { ...c, find: true } : c;
		case 'down': // under a missing cell of the last row: its last cell
			return Math.floor(c.cursor / cols) < Math.floor((n - 1) / cols) ? at(c.cursor + cols) : c;
		case 'pageUp':
			return at(c.cursor - 4 * cols);
		case 'pageDown':
			return at(c.cursor + 4 * cols);
		case 'l':
		case 'r':
			if (!isWord(c.step)) return c;
			return { ...c, tab: CATS[(CATS.indexOf(c.tab) + (a === 'r' ? 1 : 3)) % 4], cursor: 0, filter: '' };
		case 'find':
			return isWord(c.step) ? { ...c, find: true } : c;
		case 'choose':
			return pick(c, w, c.cursor);
		case 'back':
			return back();
	}
}

/** A piece of the sentence: its text, and the step a tap goes to (null: a space between). */
export type Piece = { text: string; step: Step | null };

/** The sentence as lines of pieces; joined, they read as render() (an empty blank reads "___"). */
export function sentence(c: Composer, w: NoteWords): Piece[][] {
	const part = (phrase: number | null, word: string, ps: Step, ws: Step, lower: boolean): Piece[] => {
		if (phrase === null) return [{ text: '___', step: ps }];
		const [a, b] = w.phrases[phrase].split('____');
		return [
			...(a ? [{ text: lower ? a.charAt(0).toLowerCase() + a.slice(1) : a, step: ps }] : []),
			{ text: word || '___', step: ws },
			...(b ? [{ text: b, step: ps }] : [])
		];
	};
	const first = part(c.phrase, c.word, 'phrase', 'word', false);
	if (!c.two) return [first];
	const conj = c.conj === null ? '___' : w.conjunctions[c.conj];
	if (conj === ',') return [[...first, { text: ',', step: 'conj' }], part(c.phrase2, c.word2, 'phrase2', 'word2', false)];
	return [first, [{ text: conj, step: 'conj' }, { text: ' ', step: null }, ...part(c.phrase2, c.word2, 'phrase2', 'word2', true)]];
}

/** The note to send (only once complete). */
export function draft(c: Composer): NoteDraft {
	const d: NoteDraft = { phrase: c.phrase ?? 0, cat: c.cat, word: c.word, scope: c.scope };
	if (c.two && c.conj !== null) Object.assign(d, { conj: c.conj, phrase2: c.phrase2 ?? 0, cat2: c.cat2, word2: c.word2 });
	return d;
}
