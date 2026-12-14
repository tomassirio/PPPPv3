// Veterans: the page's words.
import type { VetMon, VetNeed, VetProgress, VetSource, VetTag } from './api.ts';

const games: Record<VetSource['game'], string> = { red: 'Red', gold: 'Gold', silver: 'Silver', crystal: 'Crystal' };

/** A source's tab: "TUVI's Crystal". */
export const title = (s: Pick<VetSource, 'trainer' | 'game'>) => `${s.trainer}'s ${games[s.game]}`;

/** The game's name: "Pokémon Crystal". */
export const gameTitle = (s: Pick<VetSource, 'game'>) => `Pokémon ${games[s.game]}`;

/** Where the old game is: Kanto for Red, Johto for Gold, Silver and Crystal. */
export const region = (s: Pick<VetSource, 'source'>) => (s.source === 'v1' ? 'Kanto' : 'Johto');

/** The old PC's box count: Red 12, Gold/Silver/Crystal 14; 20 slots each. */
export const boxCount = (s: Pick<VetSource, 'game'>) => (s.game === 'red' ? 12 : 14);
export const perBox = 20;

/** The Withdraw button for m: its label and whether it can be pressed. */
export function action(m: VetMon, open: boolean): { label: string; can: boolean } {
	if (m.egg) return { label: 'Eggs stay behind', can: false };
	if (!open) return { label: 'Locked', can: false };
	if (m.state === 'hoenn') return { label: 'In Hoenn', can: false };
	if (m.state === 'full') return { label: 'PC full: make room', can: false };
	if (m.state === 'waiting') return { label: 'On its way: stand free in the game', can: false };
	return { label: 'Withdraw', can: true };
}

const day = (at: string) => new Date(at).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });

/** The ribbons: their names and the line the game prints when one is opened (gen3/ribbon.go's ribbonLines). */
export const ribbons = {
	v1: { name: 'PPPPv1 Ribbon', line: "Shared from AAAA's RED." },
	v2: { name: 'PPPPv2 Ribbon', line: "PPPPv2's JOHTO veteran." }
} as const;

/** Stats in Gen 3's order, labelled. */
export const statNames = ['HP', 'Atk', 'Def', 'Spe', 'SpA', 'SpD'];

/** Every Pokémon of a source, party first. */
export const all = (s: VetSource) => [...s.party, ...s.boxes.flat()];

/** Play time: "32h 08m". */
export const playTime = (minutes: number) => `${Math.floor(minutes / 60)}h ${String(minutes % 60).padStart(2, '0')}m`;

/** Badges as the old trainer card counts them: Red's 8; Johto's and Kanto's 8 each. */
export function badgeCounts(s: Pick<VetSource, 'game' | 'badges'>): { label: string; n: number; of: number }[] {
	if (s.badges === null) return [];
	const n = (b: number) => [...Array(8).keys()].filter((i) => (b >> i) & 1).length;
	if (s.game === 'red') return [{ label: 'Badges', n: n(s.badges), of: 8 }];
	return [
		{ label: 'Johto badges', n: n(s.badges), of: 8 },
		{ label: 'Kanto badges', n: n(s.badges >> 8), of: 8 }
	];
}

/** A step to unlock: the milestone, its state, your progress toward it (a line, and how far 0..1
 * when known) and what it brings. v2 has one step (Pokémon and Pokédex at the Hall of Fame), v1 two. */
export type Step = { need: VetNeed; open: boolean; at?: string; how: string; line: string; part: number | null; rewards: string[] };

const order: VetNeed[] = ['hall_of_fame', 'tower21', 'hoenn_dex'];

export function steps(s: VetSource, p: VetProgress | null): Step[] {
	const n = all(s).filter((m) => !m.egg).length;
	const mons = `${s.source === 'v1' ? `${s.trainer}'s` : 'Your'} ${n} Pokémon, each with the ${s.source === 'v1' ? 'PPPPv1' : 'PPPPv2'} Ribbon`;
	const dex = `The ${region(s)} Pokédex: ${s.caught} caught, ${s.seen} seen`;
	const out: Step[] = [];
	for (const [lock, reward] of [
		[s.mons, mons],
		[s.dex, dex]
	] as const) {
		const had = out.find((x) => x.need === lock.need);
		if (had) {
			had.rewards.push(reward);
			continue;
		}
		const [line, part] = progress(lock.need, p);
		out.push({ need: lock.need, open: lock.open, at: lock.at, how: lock.how, line: lock.open ? `Unlocked on ${day(lock.at ?? '')}` : line, part: lock.open ? 1 : part, rewards: [reward] });
	}
	const dexStep = out.find((x) => x.need === s.dex.need);
	if (dexStep?.open) dexStep.line += s.dexAt ? ' · Pokédex written into your game' : ' · Pokédex on its way: stand free in the game';
	return out.sort((a, b) => order.indexOf(a.need) - order.indexOf(b.need));
}

/** Your way toward a milestone: a line and how far (0..1), or what is missing to know it. */
export function progress(need: VetNeed, p: VetProgress | null): [string, number | null] {
	if (!p) return ['Your progress shows after your next report from the game', null];
	const after = p.hallOfFame ? '' : ' · counts after your Hall of Fame';
	switch (need) {
		case 'hall_of_fame':
			return p.hallOfFame ? ['Hall of Fame entered', 1] : [`${p.badges}/8 badges · Hall of Fame not yet`, Math.min(p.badges, 8) / 9];
		case 'tower21':
			return [`Best streak ${p.tower}/21${after}`, Math.min(p.tower, 21) / 21];
		case 'hoenn_dex':
			return [`Hoenn Pokédex ${p.hoenn}/200 caught${after}`, Math.min(p.hoenn, 200) / 200];
	}
}

/** The tag's parts: PPPPv2 with its tier, then PPPPv1. */
export function tagParts(t: VetTag | undefined | null): { key: 'v1' | 'v2'; name: string; tier: string }[] {
	if (!t) return [];
	const out: { key: 'v1' | 'v2'; name: string; tier: string }[] = [];
	if (t.v2) out.push({ key: 'v2', name: 'PPPPv2', tier: t.title ? `${t.title} · ${t.grade}` : '' });
	if (t.v1) out.push({ key: 'v1', name: 'PPPPv1', tier: '' });
	return out;
}
