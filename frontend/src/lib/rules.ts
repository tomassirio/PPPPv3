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

export type Chip = { label: string; on: boolean };

/** What one action pays: base × home ground × handicap × mode, to one decimal. Playing pays
 * presenceBase × top level ÷ presenceLevel for every presenceEvery minutes. A chip that changes
 * nothing (×1) comes back with on false, so the page can dim it. */
export function earn(
	r: Rules,
	a: { action: Action; sea: boolean; side: Side; mode: Mode; cleared: boolean; level: number }
): { base: string; chips: Chip[]; total: number } {
	const base = a.action === 'presence' ? (r.presenceBase * a.level) / r.presenceLevel : r.points[a.action];
	const name = actions.find((b) => b.id === a.action)!.name;
	const home = a.side === 'magma' ? (a.sea ? 1 : r.home.magma) : a.sea ? r.home.aqua : 1;
	const hc = r.handicap[a.side];
	const rate = r.modes[a.cleared ? `cleared:${a.mode}` : a.mode] ?? 1;
	return {
		base: a.action === 'presence' ? `${r.presenceEvery} min, Lv ${a.level} +${x(base)}` : `${name} +${x(base)}`,
		chips: [
			{ label: home !== 1 ? `home ground ×${x(home)}` : 'away ×1', on: home !== 1 },
			{ label: `handicap ×${x(hc)}`, on: hc !== 1 },
			{ label: `mode ×${x(rate)}`, on: rate !== 1 }
		],
		total: round1(base * home * hc * rate)
	};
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
