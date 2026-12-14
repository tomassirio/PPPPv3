// Veterans: the page's words.
import type { VetMon, VetSource } from './api.ts';

const games: Record<VetSource['game'], string> = { red: 'Red', gold: 'Gold', silver: 'Silver', crystal: 'Crystal' };

/** A source's tab: "TUVI's Crystal". */
export const title = (s: Pick<VetSource, 'trainer' | 'game'>) => `${s.trainer}'s ${games[s.game]}`;

/** The Withdraw button for m: its label and whether it can be pressed. */
export function action(m: VetMon, open: boolean): { label: string; can: boolean } {
	if (m.egg) return { label: 'Eggs stay behind', can: false };
	if (!open) return { label: 'Locked', can: false };
	if (m.state === 'hoenn') return { label: 'In Hoenn', can: false };
	if (m.state === 'full') return { label: 'PC full: make room', can: false };
	if (m.state === 'waiting') return { label: 'On its way: stand free in the game', can: false };
	return { label: 'Withdraw', can: true };
}

/** The Pokédex line: "Johto Pokédex 187/251 brought over" once written, else how many it holds. */
export function dexLine(s: VetSource): string {
	const total = s.source === 'v1' ? 151 : 251;
	const region = s.source === 'v1' ? 'Kanto' : 'Johto';
	if (s.dexAt) return `${region} Pokédex ${s.caught}/${total} brought over on ${new Date(s.dexAt).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })}`;
	return `${region} Pokédex: ${s.caught} caught, ${s.seen} seen`;
}

/** Stats in Gen 3's order, labelled. */
export const statNames = ['HP', 'Atk', 'Def', 'Spe', 'SpA', 'SpD'];

/** Every Pokémon of a source, party first. */
export const all = (s: VetSource) => [...s.party, ...s.boxes.flat()];
