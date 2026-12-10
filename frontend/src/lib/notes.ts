// The note composer's slot machine (note composer spec, take two): the note as slots, one open, a
// picker grid for it. Pure, so node --test checks it; Composer.svelte draws it and feeds it keys.
import type { NoteDraft, NoteWords } from './api.ts';

export const CATS = ['Pokémon', 'Items', 'Moves', 'Things'] as const;
export type Cat = (typeof CATS)[number];
export type Slot = 'phrase' | 'word' | 'conj' | 'phrase2' | 'word2';
/** Where the keys go: the open slot's grid, the sentence's slots, or Leave. */
export type Focus = 'grid' | 'slots' | 'leave';
export const REMOVE = 'Remove second part';

export type Composer = {
	phrase: number; // never empty: it opens prefilled
	cat: Cat;
	word: string; // '' is empty
	two: boolean; // a second part
	conj: number | null;
	phrase2: number | null;
	cat2: Cat;
	word2: string;
	scope: 'public' | 'team';
	slot: Slot | 'more'; // the open slot; 'more' is "+ and then…", reachable only from the slots
	focus: Focus;
	cursor: number; // in the grid
	tab: Cat; // the word grid's category
	filter: string; // the word grid's search
};

export type Action = 'up' | 'down' | 'left' | 'right' | 'pageUp' | 'pageDown' | 'l' | 'r' | 'nextSlot' | 'prevSlot' | 'choose' | 'back' | 'start' | 'select';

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

const isWord = (s: Composer['slot']) => s === 'word' || s === 'word2';
/** The slots there are, in order. */
const slots = (c: Composer): Slot[] => (c.two ? ['phrase', 'word', 'conj', 'phrase2', 'word2'] : ['phrase', 'word']);
const empty = (c: Composer, s: Slot) => (s === 'word' ? !c.word : s === 'word2' ? !c.word2 : s === 'conj' ? c.conj === null : s === 'phrase2' && c.phrase2 === null);
export const complete = (c: Composer) => slots(c).every((s) => !empty(c, s));
/** The grid's columns: words are short. */
export const cols = (c: Composer) => (isWord(c.slot) ? 3 : 2);

export function start(w: NoteWords, rand = Math.random): Composer {
	const c: Composer = {
		phrase: Math.floor(rand() * w.phrases.length),
		cat: 'Pokémon',
		word: '',
		two: false,
		conj: null,
		phrase2: null,
		cat2: 'Pokémon',
		word2: '',
		scope: 'public',
		slot: 'word',
		focus: 'grid',
		cursor: 0,
		tab: 'Pokémon',
		filter: ''
	};
	return open(c, w, 'word');
}

/** What the open slot's grid lists. */
export function options(c: Composer, w: NoteWords): string[] {
	switch (c.slot) {
		case 'phrase':
		case 'phrase2':
			return w.phrases;
		case 'conj':
			return [...w.conjunctions, REMOVE];
		case 'word':
		case 'word2':
			return filterWords(w.words[c.tab] ?? [], c.filter);
		case 'more':
			return [];
	}
}

/** Opens a slot's grid on what it holds; 'more' adds the second part, its conjunction open. */
export function open(c: Composer, w: NoteWords, slot: Composer['slot']): Composer {
	if (slot === 'more') return open({ ...c, two: true }, w, 'conj');
	const tab = slot === 'word' ? c.cat : c.cat2;
	const at = {
		phrase: c.phrase,
		phrase2: c.phrase2 ?? 0,
		conj: c.conj ?? 0,
		word: (w.words[tab] ?? []).indexOf(c.word),
		word2: (w.words[tab] ?? []).indexOf(c.word2)
	}[slot];
	return { ...c, slot, focus: 'grid', tab, filter: '', cursor: Math.max(0, at) };
}

/** Picks entry i of the open grid: fills the slot, then opens the next empty one, or focuses Leave. */
export function pick(c: Composer, w: NoteWords, i: number): Composer {
	const lit = options(c, w)[i];
	if (lit === undefined) return c; // an empty list: nothing to pick
	let d: Composer;
	if (lit === REMOVE && c.slot === 'conj') d = { ...c, two: false, conj: null, phrase2: null, word2: '' };
	else if (c.slot === 'conj') d = { ...c, conj: i };
	else if (c.slot === 'word') d = { ...c, word: lit, cat: c.tab };
	else if (c.slot === 'word2') d = { ...c, word2: lit, cat2: c.tab };
	else d = { ...c, [c.slot]: i };
	const order = slots(d);
	const here = order.indexOf(c.slot as Slot);
	const next = [...order.slice(here + 1), ...order.slice(0, here + 1)].find((s) => empty(d, s));
	return next ? open(d, w, next) : { ...d, focus: 'leave' };
}

/** One key or button. null closes; 'leave' sends the note. */
export function act(c: Composer, w: NoteWords, a: Action): Composer | 'leave' | null {
	if (a === 'start') return complete(c) ? 'leave' : c;
	if (a === 'select') return { ...c, scope: c.scope === 'public' ? 'team' : 'public' };
	const step = (list: Composer['slot'][], d: number) => list[Math.min(list.length - 1, Math.max(0, list.indexOf(c.slot) + d))];
	switch (c.focus) {
		case 'leave':
			if (a === 'choose') return complete(c) ? 'leave' : c;
			return a === 'back' || a === 'up' ? { ...c, focus: 'slots' } : c;
		case 'slots': {
			const list: Composer['slot'][] = c.two ? slots(c) : [...slots(c), 'more'];
			if (a === 'left' || a === 'l' || a === 'prevSlot') return { ...c, slot: step(list, -1) };
			if (a === 'right' || a === 'r' || a === 'nextSlot') return { ...c, slot: step(list, 1) };
			if (a === 'choose' || a === 'down') return open(c, w, c.slot);
			return a === 'back' ? null : c;
		}
		case 'grid': {
			const n = options(c, w).length;
			const k = cols(c);
			const at = (i: number) => ({ ...c, cursor: Math.max(0, Math.min(n - 1, i)) });
			switch (a) {
				case 'left':
					return at(c.cursor - 1);
				case 'right':
					return at(c.cursor + 1);
				case 'up':
					return c.cursor >= k ? at(c.cursor - k) : c;
				case 'down': // under a missing cell of the last row: its last cell
					return Math.floor(c.cursor / k) < Math.floor((n - 1) / k) ? at(c.cursor + k) : c;
				case 'pageUp':
					return at(c.cursor - 4 * k);
				case 'pageDown':
					return at(c.cursor + 4 * k);
				case 'l':
				case 'r':
					if (isWord(c.slot)) return { ...c, tab: CATS[(CATS.indexOf(c.tab) + (a === 'r' ? 1 : 3)) % 4], cursor: 0 };
					return open(c, w, step(slots(c), a === 'r' ? 1 : -1));
				case 'nextSlot':
				case 'prevSlot':
					return open(c, w, step(slots(c), a === 'nextSlot' ? 1 : -1));
				case 'choose':
					return pick(c, w, c.cursor);
				case 'back':
					return { ...c, focus: 'slots' };
			}
		}
	}
}

/** A piece of the sentence: its text, and the slot a tap opens (null: a space between). */
export type Piece = { text: string; slot: Slot | null };

/** The sentence as lines of pieces; joined, they read as render() (an empty slot reads "___"). */
export function sentence(c: Composer, w: NoteWords): Piece[][] {
	const part = (phrase: number | null, word: string, ps: Slot, ws: Slot, lower: boolean): Piece[] => {
		if (phrase === null) return [{ text: '___', slot: ps }];
		const [a, b] = w.phrases[phrase].split('____');
		return [
			...(a ? [{ text: lower ? a.charAt(0).toLowerCase() + a.slice(1) : a, slot: ps }] : []),
			{ text: word || '___', slot: ws },
			...(b ? [{ text: b, slot: ps }] : [])
		];
	};
	const first = part(c.phrase, c.word, 'phrase', 'word', false);
	if (!c.two) return [first];
	const conj = c.conj === null ? '___' : w.conjunctions[c.conj];
	if (conj === ',') return [[...first, { text: ',', slot: 'conj' }], part(c.phrase2, c.word2, 'phrase2', 'word2', false)];
	return [first, [{ text: conj, slot: 'conj' }, { text: ' ', slot: null }, ...part(c.phrase2, c.word2, 'phrase2', 'word2', true)]];
}

/** The note to send (only once complete). */
export function draft(c: Composer): NoteDraft {
	const d: NoteDraft = { phrase: c.phrase, cat: c.cat, word: c.word, scope: c.scope };
	if (c.two && c.conj !== null) Object.assign(d, { conj: c.conj, phrase2: c.phrase2 ?? 0, cat2: c.cat2, word2: c.word2 });
	return d;
}
