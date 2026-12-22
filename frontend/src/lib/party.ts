// A party on screen: what its health bar and status tag say, and which Pokémon is which.
import type { Progress } from './api.ts';

export type PartyMon = Progress['party'][number];
/** What the bar and tag need: a party Pokémon's or a foe's. */
export type Vitals = Pick<PartyMon, 'hp' | 'maxHp' | 'level'> & { egg?: boolean; status?: string; personality?: number };

export const hpPct = (m: Pick<PartyMon, 'hp' | 'maxHp'>) => (m.maxHp ? Math.min(100, Math.round((m.hp / m.maxHp) * 100)) : 0);
/** The bar's colour, as the games': green over half, yellow over a fifth, then red. */
export const hpClass = (m: Pick<PartyMon, 'hp' | 'maxHp'>) => (!m.maxHp ? 'ok' : m.hp * 2 > m.maxHp ? 'ok' : m.hp * 5 > m.maxHp ? 'mid' : 'low');
/** Its tag: FNT at no HP, else its status. */
export const ailment = (m: Vitals) => (m.egg || !m.maxHp ? '' : m.hp === 0 ? 'FNT' : (m.status ?? ''));

/** What just happened to it, the one worth showing: a new ailment, a level, then HP lost or won. */
export function happened(old: Vitals, now: Vitals): 'ail' | 'level' | 'hit' | 'heal' | null {
	const tag = ailment(now);
	if (tag && tag !== ailment(old)) return 'ail';
	if (now.level > old.level) return 'level';
	return now.hp < old.hp ? 'hit' : now.hp > old.hp ? 'heal' : null;
}

/** The nickname, when it has one: the game keeps the species' own name (in capitals) otherwise. */
export const nickOf = (nick: string | undefined, name: string | undefined) => (nick && name && nick.toUpperCase() !== name.toUpperCase() ? nick : '');

/** A key per slot that follows its Pokémon when the party is reordered (clones share a personality). */
export function monKeys(party: Pick<PartyMon, 'personality'>[]): string[] {
	const n = new Map<number | undefined, number>();
	return party.map((m, i) => {
		if (m.personality === undefined) return `slot${i}`;
		const k = n.get(m.personality) ?? 0;
		n.set(m.personality, k + 1);
		return `${m.personality}:${k}`;
	});
}
