// The Pokédex page's pure logic: a species' state, the tabs and chips, totals and the side race,
// the card's lines and the toast.
import type { DexEntry, DexFirst, DexSlot, Side } from './api.ts';
import { ago } from './alerts.ts';

export type DexState = 'caught' | 'seen' | 'missing';
export type DexTab = 'hoenn' | 'national';
export type DexFilter = 'all' | 'caught' | 'seen' | 'missing' | 'mine';

/** Whether any Pib caught it, only saw it, or nobody has. */
export const stateOf = (e: DexEntry): DexState => (e.firstCaught ? 'caught' : e.firstSeen ? 'seen' : 'missing');

export const filters: { key: DexFilter; label: string }[] = [
	{ key: 'all', label: 'All' },
	{ key: 'caught', label: 'Caught' },
	{ key: 'seen', label: 'Seen only' },
	{ key: 'missing', label: 'Missing' },
	{ key: 'mine', label: 'Mine missing' }
];

/** The tab's species in its own order: Hoenn's 202 by Hoenn number, or all 386 by National. */
export const inTab = (all: DexEntry[], tab: DexTab) =>
	tab === 'national' ? all : all.filter((e) => e.hoenn > 0).sort((a, b) => a.hoenn - b.hoenn);

/** The tab's number for a species: No. 001 in its own order. */
export const numberOf = (e: DexEntry, tab: DexTab) => String(tab === 'hoenn' ? e.hoenn : e.n).padStart(3, '0');

/** The card's number line: "#252 · H001", or "#151" outside the Hoenn Dex. */
export const cardNumber = (e: Pick<DexEntry, 'n' | 'hoenn'>) =>
	`#${String(e.n).padStart(3, '0')}${e.hoenn ? ` · H${String(e.hoenn).padStart(3, '0')}` : ''}`;

/** Whether a species shows under a chip and a search ("abs", "359", "No. 359"). A missing species
 * has no name to find it by. "Mine missing": some Pib has caught it and the asker has not. */
export function shown(e: DexEntry, f: DexFilter, query: string, tab: DexTab): boolean {
	const s = stateOf(e);
	if (f === 'caught' && s !== 'caught') return false;
	if (f === 'seen' && s !== 'seen') return false;
	if (f === 'missing' && s !== 'missing') return false;
	if (f === 'mine' && (s !== 'caught' || e.mine === 'caught')) return false;
	const q = query.trim().toLowerCase().replace(/^no\.?\s*/, '');
	if (!q) return true;
	if (/^\d+$/.test(q)) return Number(q) === (tab === 'hoenn' ? e.hoenn : e.n);
	return s !== 'missing' && e.name.toLowerCase().includes(q);
}

/** The header's totals over a tab: species seen (caught included: a catch is a sighting) and caught, of how many. */
export function totals(list: DexEntry[]) {
	const seen = list.filter((e) => e.firstSeen || e.firstCaught).length;
	const caught = list.filter((e) => e.firstCaught).length;
	return { seen, caught, of: list.length };
}

/** The side race over a tab: species at least one Pib of each side caught. */
export const race = (list: DexEntry[]): Record<Side, number> => ({
	magma: list.filter((e) => e.caught.magma > 0).length,
	aqua: list.filter((e) => e.caught.aqua > 0).length
});

/** A tile's label for screen readers: "No. 359 Absol, caught"; a missing one has no name. */
export function tileLabel(e: DexEntry, tab: DexTab): string {
	const s = stateOf(e);
	const name = s === 'missing' || !e.name ? '' : ` ${e.name}`;
	return `No. ${numberOf(e, tab)}${name}, ${s === 'seen' ? 'seen only' : s}${e.mine === 'caught' ? ', yours' : ''}`;
}

/** When a first happened: "2h ago", "just now", or "before records" for what came before the Pokédex. */
export function when(at: string | null, now: number): string {
	if (!at) return 'before records';
	const a = ago(at, now);
	return a === 'now' ? 'just now' : `${a} ago`;
}

/** Where a slot is: "Route 119 · Grass · Lv 12–14 · 12%". */
export const slotLine = (s: DexSlot) => `${s.place} · ${s.method} · Lv ${s.min === s.max ? s.min : `${s.min}–${s.max}`} · ${s.rate}%`;

const sideWord: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };

/** The toast: "Magma Ana caught the first Absol" ("No. 359" before the brain knows names). */
export const firstLine = (f: Pick<DexFirst, 'name' | 'side' | 'species' | 'speciesName'>) =>
	`${sideWord[f.side]} ${f.name} caught the first ${f.speciesName || `No. ${f.species}`}`;

/** Jump links over a tab's numbers, 50 a link: "001–050", "051–100", … */
export function ranges(count: number): { from: number; label: string }[] {
	const pad = (n: number) => String(n).padStart(3, '0');
	return Array.from({ length: Math.ceil(count / 50) }, (_, i) => ({ from: i * 50 + 1, label: `${pad(i * 50 + 1)}–${pad(Math.min(count, i * 50 + 50))}` }));
}
