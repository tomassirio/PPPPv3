import type { Mode, Rules, Side } from './api.ts';

// The rules page's toys (rules-interactive spec): each plays a rule the way the brain does, with the
// numbers GET /api/v1/turf/rules serves. Pure, so node --test checks them against the brain's own
// code (backend/internal/turf: worth and presence in turf.go, home, handicap and holder in rules.go,
// decay in tick.go, mapShares in seasons.go; runs.Closed).

/** A multiplier as the rules page writes it: 1.15, 0.8, 1.3. */
export const x = (n: number) => String(Math.round(n * 100) / 100);
/** A share as a percentage: 0.45 → 45%. */
export const pct = (n: number) => `${Math.round(n * 100)}%`;
/** The brain's round1. */
export const round1 = (n: number) => Math.round(n * 10) / 10;

export type Action = 'catch' | 'trainer' | 'badge' | 'invasion' | 'ghost' | 'presence';
export const actions: { id: Action; name: string }[] = [
	{ id: 'catch', name: 'Catch' },
	{ id: 'trainer', name: 'Trainer' },
	{ id: 'badge', name: 'Badge' },
	{ id: 'invasion', name: 'Invasion won' },
	{ id: 'ghost', name: 'Ghost beaten' },
	{ id: 'presence', name: 'Playing' }
];

/** One factor of a sum: the chip's text, the word under it, what it means when tapped, and its part
 * of the read-out sentence ('' when it changes nothing). */
export type Part = { label: string; caption: string; why: string; say: string; on: boolean };

const did: Record<Action, string> = {
	catch: 'You catch a Pokémon',
	trainer: 'You beat a trainer',
	badge: "You win the gym's badge",
	invasion: 'You win an invasion',
	ghost: "You beat a Pib's ghost",
	presence: ''
};
const points = (n: number) => `${x(n)} point${n === 1 ? '' : 's'}`;
const sideWord = (s: Side) => (s === 'magma' ? 'Magma' : 'Aqua');

/** What one action pays: base × home ground × handicap × mode, to one decimal. Playing pays
 * presenceBase × top level ÷ presenceLevel for every presenceEvery minutes. modeName: the mode's
 * label (modes.ts). The parts read out as plain sentences; reading is the whole of it. */
export function earn(
	r: Rules,
	a: { action: Action; sea: boolean; side: Side; mode: Mode; cleared: boolean; level: number },
	zone = 'this zone',
	modeName = a.mode as string
): { parts: Part[]; total: number; reading: string } {
	const base = a.action === 'presence' ? (r.presenceBase * a.level) / r.presenceLevel : r.points[a.action];
	const name = actions.find((b) => b.id === a.action)!.name;
	const home = a.side === 'magma' ? (a.sea ? 1 : r.home.magma) : a.sea ? r.home.aqua : 1;
	const hc = r.handicap[a.side];
	const rate = r.modes[a.cleared ? `cleared:${a.mode}` : a.mode] ?? 1;
	const ground = a.side === 'magma' ? `Magma does better on land, ×${x(r.home.magma)}` : `Aqua does better at sea, ×${x(r.home.aqua)}`;
	const total = round1(base * home * hc * rate);
	const parts: Part[] = [
		{
			label: a.action === 'presence' ? `${r.presenceEvery} min, Lv ${a.level} +${x(base)}` : `${name} +${x(base)}`,
			caption: 'what',
			why:
				a.action === 'presence'
					? `Playing pays ${x(r.presenceBase)} × your top level ÷ ${r.presenceLevel} for every ${r.presenceEvery} minutes in a zone.`
					: `What you did, before anything else: ${name.toLowerCase()} is worth ${points(base)}.`,
			say:
				a.action === 'presence'
					? `You play ${r.presenceEvery} minutes in ${zone} with a Lv ${a.level} Pokémon at the top of your party: +${points(base)}.`
					: `${did[a.action]} in ${zone}: +${points(base)}.`,
			on: true
		},
		{
			label: home !== 1 ? `home ×${x(home)}` : 'away ×1',
			caption: 'home ground',
			why: `${ground}. Elsewhere no bonus.`,
			say: home !== 1 ? `It's your home ground (${ground.replace(/, ×.*/, '')}): ×${x(home)}.` : `It's not your home ground (${ground.replace(/, ×.*/, '')}), so no bonus.`,
			on: home !== 1
		},
		{
			label: `fair ×${x(hc)}`,
			caption: 'fairness',
			why: `The smaller side's points count more and the bigger side's less, ${x(r.handicapMin)} to ${x(r.handicapMax)}, set every night.`,
			say:
				hc < 1
					? `Your side is stronger right now, so it counts a bit less: ×${x(hc)}.`
					: hc > 1
						? `Your side is smaller right now, so it counts a bit more: ×${x(hc)}.`
						: 'The sides are even right now: no change.',
			on: hc !== 1
		},
		{
			label: `mode ×${x(rate)}`,
			caption: 'mode',
			why: `Your play mode weighs your turf points${a.cleared ? ', and it changes after the Champion' : ''}: ${modeName} ×${x(rate)}.`,
			say: rate > 1 ? `${modeName} counts more: ×${x(rate)}.` : rate < 1 ? `${modeName} counts a bit less: ×${x(rate)}.` : '',
			on: rate !== 1
		}
	];
	const reading = [...parts.map((p) => p.say).filter(Boolean), `Total: +${points(total)} for ${sideWord(a.side)} in ${zone}.`].join(' ');
	return { parts, total, reading };
}

/** A zone at the count: Magma's share (0 with no points), contested inside the band with both
 * sides there, and who holds after it: more points holds, a tie keeps the holder. */
export function hold(r: Pick<Rules, 'contested'>, magma: number, aqua: number, prev: Side | null) {
	const share = magma + aqua > 0 ? magma / (magma + aqua) : 0;
	const contested = magma > 0 && aqua > 0 && share >= r.contested[0] && share <= r.contested[1];
	const holder: Side | null = magma > aqua ? 'magma' : aqua > magma ? 'aqua' : prev;
	return { share, contested, holder };
}

/** Points after n nights of decay (× decay at every tick). */
export const decayed = (points: number, decay: number, n: number) => points * decay ** n;

/** Each side's handicap from both strengths (theirs ÷ mine within the band, each at least 1), and
 * the side closed to new Pibs (ClosedAt × the other or more). */
export function fair(r: Pick<Rules, 'handicapMin' | 'handicapMax' | 'closedAt'>, magma: number, aqua: number) {
	const hc = (mine: number, theirs: number) => Math.min(Math.max(Math.max(theirs, 1) / Math.max(mine, 1), r.handicapMin), r.handicapMax);
	const m = Math.max(magma, 1);
	const a = Math.max(aqua, 1);
	const closed: Side | null = m > a && m >= a * r.closedAt ? 'magma' : a > m && a >= m * r.closedAt ? 'aqua' : null;
	return { magma: hc(magma, aqua), aqua: hc(aqua, magma), closed };
}

/** The season's close: the zone weight each side holds ÷ the map's weight, to three places; the
 * larger share wins, equal is a draw (null). */
export function season(zones: { weight: number; holder: Side | null }[], mapWeight: number) {
	const f = (s: Side) => Math.round((zones.reduce((n, z) => n + (z.holder === s ? z.weight : 0), 0) / mapWeight) * 1000) / 1000;
	const magma = f('magma');
	const aqua = f('aqua');
	return { magma, aqua, winner: (magma > aqua ? 'magma' : aqua > magma ? 'aqua' : null) as Side | null };
}

/** This season's ×10 zones: marked jackpot by the brain (or weighing 10). */
export const jackpots = <Z extends { jackpot?: boolean; weight: number }>(zones: Z[]) => zones.filter((z) => z.jackpot || z.weight >= 10);

/** The sentence about them: by name once the brain marks them, else the rule. */
export function jackpotLine(zones: { name: string; jackpot?: boolean; weight: number }[]): string {
	const j = jackpots(zones).map((z) => z.name);
	if (!j.length) return 'Each season one or two zones are worth ×10: fight for them.';
	const names = new Intl.ListFormat('en', { type: 'conjunction' }).format(j);
	return `This season, ${names} ${j.length === 1 ? 'is' : 'are'} worth ×10: fight for ${j.length === 1 ? 'it' : 'them'}.`;
}

/** A colour blended toward a side's red or blue: how a held zone's buildings and ground look. */
export function tint(hex: string, toward: string, amount = 0.45): string {
	const c = (h: string, i: number) => parseInt(h.slice(1 + i * 2, 3 + i * 2), 16);
	return `#${[0, 1, 2].map((i) => Math.round(c(hex, i) + (c(toward, i) - c(hex, i)) * amount).toString(16).padStart(2, '0')).join('')}`;
}
