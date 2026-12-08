// The note composer's step machine (social spec, "The composer"): one list at a time, a preview line
// on top. Pure, so node --test checks it; Composer.svelte draws it and feeds it keys.
import type { NoteDraft, NoteWords } from './api.ts';

export const CATS = ['Pokémon', 'Items', 'Moves', 'Things'] as const;
export type Cat = (typeof CATS)[number];
export type Step = 'phrase' | 'cat' | 'word' | 'more' | 'phrase2' | 'cat2' | 'word2' | 'preview';
const ORDER: Step[] = ['phrase', 'cat', 'word', 'more', 'phrase2', 'cat2', 'word2', 'preview'];
/** Lines a page moves (PgUp/PgDn, L/R off the word steps). */
export const PAGE = 8;

export type Composer = {
	step: Step;
	cursor: number; // in the step's list
	filter: string; // type-ahead, on the word steps
	phrase: number;
	cat: Cat;
	word: string;
	conj: number | null; // null: one part
	phrase2: number;
	cat2: Cat;
	word2: string;
	scope: 'public' | 'team';
};

export type Action = 'up' | 'down' | 'left' | 'right' | 'pageUp' | 'pageDown' | 'l' | 'r' | 'choose' | 'back' | 'close';

export const start = (): Composer => ({
	step: 'phrase',
	cursor: 0,
	filter: '',
	phrase: 0,
	cat: 'Pokémon',
	word: '',
	conj: null,
	phrase2: 0,
	cat2: 'Pokémon',
	word2: '',
	scope: 'public'
});

export const isWordStep = (c: Composer) => c.step === 'word' || c.step === 'word2';
const past = (c: Composer, s: Step) => ORDER.indexOf(c.step) > ORDER.indexOf(s);

/** Case- and accent-blind: "poke" finds "Poké Ball". */
const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
export const filterWords = (list: string[], q: string) => (q.trim() ? list.filter((w) => fold(w).includes(fold(q.trim()))) : list);

/** What the step lists. */
export function options(c: Composer, w: NoteWords): string[] {
	switch (c.step) {
		case 'phrase':
		case 'phrase2':
			return w.phrases;
		case 'cat':
		case 'cat2':
			return [...CATS];
		case 'word':
			return filterWords(w.words[c.cat] ?? [], c.filter);
		case 'word2':
			return filterWords(w.words[c.cat2] ?? [], c.filter);
		case 'more':
			return ['Done', ...w.conjunctions];
		case 'preview':
			return ['Leave', 'Back'];
	}
}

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

/** The preview line: what is chosen so far, the highlighted entry of the current list, "…" for a word
 * still to pick. */
export function preview(c: Composer, w: NoteWords): string {
	const lit = options(c, w)[c.cursor];
	const phrase = c.step === 'phrase' ? c.cursor : c.phrase;
	const word = past(c, 'word') ? c.word : c.step === 'word' && lit ? lit : '…';
	const conj = past(c, 'more') ? c.conj : c.step === 'more' && c.cursor > 0 ? c.cursor - 1 : null;
	const phrase2 = c.step === 'phrase2' ? c.cursor : c.phrase2;
	const word2 = past(c, 'word2') ? c.word2 : c.step === 'word2' && lit ? lit : '…';
	return render(w, phrase, word, conj, phrase2, word2);
}

/** The note to send. */
export function draft(c: Composer): NoteDraft {
	const d: NoteDraft = { phrase: c.phrase, cat: c.cat, word: c.word, scope: c.scope };
	if (c.conj !== null) Object.assign(d, { conj: c.conj, phrase2: c.phrase2, cat2: c.cat2, word2: c.word2 });
	return d;
}

const to = (c: Composer, step: Step, cursor = 0): Composer => ({ ...c, step, cursor: Math.max(0, cursor), filter: '' });

/** Picks the highlighted entry; 'leave' on Leave. */
export function choose(c: Composer, w: NoteWords): Composer | 'leave' {
	const lit = options(c, w)[c.cursor];
	if (lit === undefined) return c; // an empty list: nothing to pick
	switch (c.step) {
		case 'phrase':
			return to({ ...c, phrase: c.cursor }, 'cat', CATS.indexOf(c.cat));
		case 'cat':
			return to({ ...c, cat: CATS[c.cursor] }, 'word');
		case 'word':
			return to({ ...c, word: lit }, 'more');
		case 'more':
			return c.cursor === 0 ? to({ ...c, conj: null }, 'preview') : to({ ...c, conj: c.cursor - 1 }, 'phrase2', c.phrase2);
		case 'phrase2':
			return to({ ...c, phrase2: c.cursor }, 'cat2', CATS.indexOf(c.cat2));
		case 'cat2':
			return to({ ...c, cat2: CATS[c.cursor] }, 'word2');
		case 'word2':
			return to({ ...c, word2: lit }, 'preview');
		case 'preview':
			return c.cursor === 0 ? 'leave' : back(c, w)!;
	}
}

/** One step back, the cursor on what was picked there; null closes (back at the first step). */
export function back(c: Composer, w: NoteWords): Composer | null {
	switch (c.step) {
		case 'phrase':
			return null;
		case 'cat':
			return to(c, 'phrase', c.phrase);
		case 'word':
			return to(c, 'cat', CATS.indexOf(c.cat));
		case 'more':
			return to(c, 'word', (w.words[c.cat] ?? []).indexOf(c.word));
		case 'phrase2':
			return to(c, 'more', (c.conj ?? -1) + 1);
		case 'cat2':
			return to(c, 'phrase2', c.phrase2);
		case 'word2':
			return to(c, 'cat2', CATS.indexOf(c.cat2));
		case 'preview':
			return c.conj === null ? to(c, 'more') : to(c, 'word2', (w.words[c.cat2] ?? []).indexOf(c.word2));
	}
}

/** The next (dir 1) or previous (-1) entry whose initial letter differs from the highlighted one. */
export function jump(list: string[], cursor: number, dir: 1 | -1): number {
	const initial = (i: number) => fold(list[i] ?? '').charAt(0);
	const here = initial(cursor);
	let i = cursor;
	while (i + dir >= 0 && i + dir < list.length) {
		i += dir;
		if (initial(i) !== here) {
			if (dir < 0) while (i > 0 && initial(i - 1) === initial(i)) i--; // the start of that letter
			return i;
		}
	}
	return cursor;
}

/** One key or button. null closes; 'leave' sends the note. */
export function act(c: Composer, w: NoteWords, a: Action): Composer | 'leave' | null {
	const n = options(c, w).length;
	const at = (i: number) => ({ ...c, cursor: Math.min(Math.max(0, n - 1), Math.max(0, i)) });
	switch (a) {
		case 'up':
			return at(c.cursor - 1);
		case 'down':
			return at(c.cursor + 1);
		case 'pageUp':
			return at(c.cursor - PAGE);
		case 'pageDown':
			return at(c.cursor + PAGE);
		case 'l':
		case 'r':
			if (isWordStep(c)) return at(jump(options(c, w), c.cursor, a === 'r' ? 1 : -1));
			return at(c.cursor + (a === 'r' ? PAGE : -PAGE));
		case 'left':
		case 'right':
			return c.step === 'preview' ? { ...c, scope: a === 'left' ? 'public' : 'team' } : c;
		case 'choose':
			return choose(c, w);
		case 'back':
			return back(c, w);
		case 'close':
			return null;
	}
}
