import type { DexBadge, FoeMon, FoeMove, Side } from './api.ts';

/** What catching a wild one would mean, in words that stand alone, and why. side: yours. */
export function dexBadgeMeta(b: DexBadge | undefined, side?: Side | null): { label: string; title: string; kind: DexBadge } | null {
	switch (b) {
		case 'dupe':
			return { label: 'Family owned', title: 'Dupe clause: you already own this evolution family, so it does not use the encounter', kind: 'dupe' };
		case 'team-new':
			return { label: side ? `First for ${side === 'magma' ? 'Magma' : 'Aqua'}` : 'First for your side', title: 'Nobody on your side has caught this species yet', kind: 'team-new' };
		case 'new':
			return { label: 'New to you', title: 'Not yet caught in your Pokédex', kind: 'new' };
		case 'caught':
			return { label: 'Caught', title: 'Already caught in your Pokédex', kind: 'caught' };
		default:
			return null;
	}
}

/** The six stats' names, in the order FoeMon.stats and .ivs keep them. */
export const statNames = ['HP', 'Attack', 'Defense', 'Speed', 'Sp. Atk', 'Sp. Def'];

/** The HP bar: percent left and its colour class (the party's: over half ok, over a fifth mid). */
export const hpBar = (f: Pick<FoeMon, 'hp' | 'maxHp'>) => {
	const pct = f.maxHp ? Math.round((f.hp / f.maxHp) * 100) : 0;
	return { pct, kind: pct > 50 ? 'ok' : pct > 20 ? 'mid' : 'low' };
};

/** "12/12 · PSN": HP in numbers and the status, as the battle box shows them. */
export const hpLine = (f: Pick<FoeMon, 'hp' | 'maxHp' | 'status'>) => `${f.hp}/${f.maxHp}${f.status ? ` · ${f.status}` : ''}`;

/** "★★☆": the IV stars out of three. */
export const stars = (n: number) => '★'.repeat(n) + '☆'.repeat(Math.max(0, 3 - n));

/** "+Spe −SpA" for a nature that moves two stats, "" for a neutral one. */
export const natureLine = (n: FoeMon['nature']) => (n.up && n.down ? `+${n.up} −${n.down}` : '');

/** A move's numbers in words: power (Status for none, ? for the game's variable marker 1),
 *  accuracy (— never misses) and PP left of max. */
export const moveFacts = (m: FoeMove) => ({
	power: m.power === 0 ? 'Status' : m.power === 1 ? '?' : String(m.power),
	accuracy: m.accuracy === 0 ? '—' : `${m.accuracy}%`,
	pp: `${m.pp}/${m.maxPp}`
});

/** The phone chip's words: "Geodude Lv 12 · 46%". */
export const chipLine = (f: FoeMon) => `${f.name} Lv ${f.level} · ${hpBar(f).pct}%`;

/** A double's foes in their places: each one stays where it was, a foe the game no longer lists
 *  (fainted: it reads only the living at the choice) stays as fainted (HP 0) until a new one takes its
 *  place. prev: the last lanes of this battle, [] for a new one. */
export function lanes(prev: FoeMon[], now: FoeMon[]): FoeMon[] {
	const fresh = now.filter((f) => !prev.some((p) => p.personality === f.personality));
	const out = prev.map((p) => now.find((f) => f.personality === p.personality) ?? fresh.shift() ?? { ...p, hp: 0 });
	return [...out, ...fresh];
}
