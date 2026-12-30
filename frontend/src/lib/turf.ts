// Turf page logic, kept out of the components so node --test can reach it.
import type { Rules, Side, Zone } from './api.ts';
import { grid, places } from './hoenn.ts';

/** Time left until `to`: "1d 2h", "3h 05m", "4m 09s"; "now" once it has passed. */
export function countdown(to: string, now: number): string {
	let s = Math.max(0, Math.floor((Date.parse(to) - now) / 1000));
	if (s === 0) return 'now';
	const d = Math.floor(s / 86400);
	const h = Math.floor(s / 3600) % 24;
	const m = Math.floor(s / 60) % 60;
	s %= 60;
	const two = (n: number) => String(n).padStart(2, '0');
	if (d) return `${d}d ${h}h`;
	if (h) return `${h}h ${two(m)}m`;
	return `${m}m ${two(s)}s`;
}

/** A ticking countdown to the second: "3d 04:05:06", "04:05:06"; "now" once past (the launch page). */
export function clock(to: string, now: number): string {
	const s = Math.max(0, Math.floor((Date.parse(to) - now) / 1000));
	if (s === 0) return 'now';
	const two = (n: number) => String(n).padStart(2, '0');
	const hms = `${two(Math.floor(s / 3600) % 24)}:${two(Math.floor(s / 60) % 60)}:${two(s % 60)}`;
	return s >= 86400 ? `${Math.floor(s / 86400)}d ${hms}` : hms;
}

/**
 * How long the launch page waits to ask the gate again, ms: 3 s past `to`. Capped at setTimeout's longest
 * wait (24.8 days): a longer one fires at once, and the page reloads forever.
 */
export function gateWait(to: string, now: number): number {
	return Math.min(2 ** 31 - 1, Math.max(0, Date.parse(to) - now) + 3000);
}

/** Who leads a zone on points, as the lists say it: "Magma by 2", "Aqua by 9", "Tied". */
export function lead(z: Pick<Zone, 'magma' | 'aqua'>): { side: Side | null; text: string } {
	const d = Math.round(z.magma - z.aqua);
	if (d === 0) return { side: null, text: 'Tied' };
	return d > 0 ? { side: 'magma', text: `Magma by ${d}` } : { side: 'aqua', text: `Aqua by ${-d}` };
}

/** Each side's map share as whole percents (the rest is nobody's): "Magma 46% · Aqua 41%". */
export function mapShare(share: Record<Side, number>): { magma: number; aqua: number; text: string } {
	const magma = Math.round(share.magma * 100);
	const aqua = Math.min(Math.round(share.aqua * 100), 100 - magma); // two halves rounded up never pass 100
	return { magma, aqua, text: `Magma ${magma}% · Aqua ${aqua}%` };
}

/** A zone's weight pill on the map: "×3", "×10" for a season's ×10 zone; none for ×1. */
export const weightPill = (z: Pick<Zone, 'weight'> | undefined) => (z && z.weight > 1 ? `×${z.weight}` : '');

export const shortDate = (iso: string) =>
	new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric', timeZone: 'UTC' });

/** The season banner: "Season 3 · Started Dec 7 · 4 days left", "Season 1 · Starts Dec 14 (2d 4h)". */
export function seasonBanner(s: { n: number; from: string; to: string }, now: number): string {
	if (Date.parse(s.from) > now) return `Season ${s.n} · Starts ${shortDate(s.from)} (${countdown(s.from, now)})`;
	const days = Math.floor((Date.parse(s.to) - now) / 86_400_000);
	const left = days >= 1 ? `${days} day${days === 1 ? '' : 's'} left` : `${countdown(s.to, now)} left`;
	return `Season ${s.n} · Started ${shortDate(s.from)} · ${left}`;
}

/** Magma's share of the zones either side holds, 0–100; null while nobody holds any. */
export function claimed(held: Record<Side, number>): number | null {
	const all = held.magma + held.aqua;
	return all ? Math.round((held.magma * 100) / all) : null;
}

/** An earning's source as the live log says it. */
export const said = (source: string) =>
	({
		catch: 'caught Pokémon',
		trainer: 'beat a trainer',
		badge: 'won a badge',
		blackout: 'blacked out',
		presence: 'was around',
		invasion: 'won an invasion',
		ghost: 'beat a ghost',
	})[source] ?? source;

/** What just won you points, for the moment they land (Earned). */
export const won = (source: string): { icon: 'catch' | 'trainer' | 'ghost' | 'badge'; text: string } =>
	({
		catch: { icon: 'catch', text: 'Pokémon caught' } as const,
		badge: { icon: 'badge', text: 'Badge won' } as const,
		ghost: { icon: 'ghost', text: 'Ghost beaten' } as const,
		invasion: { icon: 'trainer', text: 'Invasion won' } as const
	})[source] ?? { icon: 'trainer', text: 'Trainer beaten' };

/** Concise label for a per-source zone breakdown row. */
export function sourceReason(source: string, count: number): string {
	switch (source) {
		case 'catch':
			return count === 1 ? '1 catch' : `${count} catches`;
		case 'trainer':
			return count === 1 ? '1 trainer' : `${count} trainers`;
		case 'badge':
			return count === 1 ? '1 badge' : `${count} badges`;
		case 'invasion':
			return count === 1 ? '1 invasion' : `${count} invasions`;
		case 'presence':
			return 'Time here';
		case 'blackout':
			return count === 1 ? '1 blackout' : `${count} blackouts`;
		default:
			return count > 1 ? `${count} × ${source}` : source;
	}
}

/** Who holds a zone, as the Here card's chip says it; contested comes first (holders move only at ticks). */
export function holderChip(z: Pick<Zone, 'holder' | 'contested'>): { side: Side | null; text: string } {
	if (z.contested) return { side: null, text: 'Contested' };
	if (z.holder) return { side: z.holder, text: z.holder === 'magma' ? 'Magma holds' : 'Aqua holds' };
	return { side: null, text: 'Nobody yet' };
}

/** The location strip's mark after a zone's name (what the zone sign says in the game): "Held by
 * Magma"/"Held by Aqua" in the holder's colour, "Contested", or nothing for a zone nobody holds. */
export function heldBy(z: Pick<Zone, 'holder' | 'contested'>): { side: Side | null; text: string } | null {
	if (z.contested) return { side: null, text: 'Contested' };
	if (z.holder) return { side: z.holder, text: z.holder === 'magma' ? 'Held by Magma' : 'Held by Aqua' };
	return null;
}

export const gyms = ['rustboro', 'dewford', 'mauville', 'lavaridge', 'petalburg', 'fortree', 'mossdeep', 'sootopolis']; // gen3.BadgeTown

/** What earns points in a zone: base points per line (0: none here; badge: the gym's badge number), and side's home bonus there (×1.15
 * Magma on land, ×1.3 Aqua at sea), null when it does not apply. */
export function earnsHere(
	z: Pick<Zone, 'id' | 'name' | 'sea'>,
	side: Side
): { lines: { label: string; short: string; pts: number; badge?: number }[]; bonus: { label: string; mult: string } | null } {
	const town = z.name.replace(/ (Town|City)$/, '');
	const lines = [
		{ label: 'A catch here', short: 'Catch', pts: 1 },
		{ label: 'A trainer beaten here', short: 'Trainer', pts: 2 },
		gyms.includes(z.id)
			? { label: `A badge (${town} Gym)`, short: 'Badge', pts: 10, badge: gyms.indexOf(z.id) + 1 }
			: { label: z.id.startsWith('route-') ? 'A badge (no gym on a route)' : `A badge (${town} has no gym)`, short: 'Badge', pts: 0 }
	];
	const bonus =
		side === 'magma' && !z.sea ? { label: 'Magma on land', mult: '×1.15' } : side === 'aqua' && z.sea ? { label: 'Aqua at sea', mult: '×1.3' } : null;
	return { lines, bonus };
}

/** Each zone's middle on the turf map's grid. */
const middles = (() => {
	const acc: Record<string, { x: number; y: number; n: number }> = {};
	grid.forEach((row, y) =>
		row.forEach((id, x) => {
			if (!id) return;
			const a = (acc[id] ??= { x: 0, y: 0, n: 0 });
			a.x += x;
			a.y += y;
			a.n++;
		})
	);
	return Object.fromEntries(Object.entries(acc).map(([id, a]) => [id, { x: a.x / a.n, y: a.y / a.n }]));
})();

/** Which way `to` lies from `from` on the turf map: "north", "south-east", ... ('' when either is unknown). */
export function direction(from: string, to: string): string {
	const a = middles[from];
	const b = middles[to];
	if (!a || !b) return '';
	const dx = b.x - a.x;
	const dy = b.y - a.y; // y grows southwards
	const ns = Math.abs(dy) > Math.abs(dx) / 2 ? (dy < 0 ? 'north' : 'south') : '';
	const ew = Math.abs(dx) > Math.abs(dy) / 2 ? (dx < 0 ? 'west' : 'east') : '';
	return ns && ew ? `${ns}-${ew}` : ns || ew;
}

const dist = (from: string, to: string) => {
	const a = middles[from];
	const b = middles[to];
	return a && b ? Math.hypot(a.x - b.x, a.y - b.y) : 0;
};

/** The zone nearest `here` that side may lose or could take: points on it and side's share 55% or less
 * (a small lead, a tie or behind). Contested ones first, then the nearest. null when there is none. */
export function nearestAtRisk(zones: Zone[], here: string | null, side: Side): Zone | null {
	const ours = (z: Zone) => (side === 'magma' ? z.share : 1 - z.share);
	const risky = zones.filter((z) => z.id !== here && z.magma + z.aqua > 0 && ours(z) <= 0.55);
	risky.sort((a, b) => +b.contested - +a.contested || (here ? dist(here, a.id) - dist(here, b.id) : ours(a) - ours(b)));
	return risky[0] ?? null;
}

/** Where the Here card stands after a look message's zone: a zone moves it there; a map of no zone ('')
 * keeps the last zone, marked off; before any zone, null. */
export function stoodIn(prev: { zone: string; off: boolean } | null, zone: string): { zone: string; off: boolean } | null {
	return zone ? { zone, off: false } : prev && { zone: prev.zone, off: true };
}

/** The n zones nearest here, here first (none when here is unknown). */
export function nearest(zones: Zone[], here: string | null, n: number): Zone[] {
	if (!here || !middles[here]) return [];
	return zones.toSorted((a, b) => dist(here, a.id) - dist(here, b.id)).slice(0, n);
}

/** Where side is needed, three at most and never none while Hoenn has a zone: contested zones going
 * against us, then the zones closest to flipping, each by weight × closeness (a ×5 zone at 70/30 before
 * a ×1 at 50/50), then the unclaimed, heaviest and then nearest here first. */
export function needs(zones: Zone[], side: Side, here: string | null): { zone: Zone; why: string }[] {
	const ours = (z: Zone) => (side === 'magma' ? z.share : 1 - z.share);
	const worth = (z: Zone) => z.weight * (1 - 2 * Math.abs(z.share - 0.5));
	const out: { zone: Zone; why: string }[] = [];
	const push = (zs: Zone[], why: string) => {
		for (const z of zs) if (out.length < 3 && !out.some((o) => o.zone.id === z.id)) out.push({ zone: z, why });
	};
	push(
		zones.filter((z) => z.contested && ours(z) < 0.5).toSorted((a, b) => worth(b) - worth(a)),
		'Contested against us'
	);
	push(
		zones.filter((z) => z.magma + z.aqua > 0).toSorted((a, b) => worth(b) - worth(a)),
		'Closest to flipping'
	);
	const open = zones.filter((z) => z.magma + z.aqua === 0);
	push(open.toSorted((a, b) => b.weight - a.weight || (here ? dist(here, a.id) - dist(here, b.id) : 0)), 'Nearest unclaimed');
	return out;
}

/** What side should do in a zone, by the ink of the next count: "Claim it" with no points there,
 * "Too close" in the contested band, "Defend it" when side would hold it, else "Take it back". */
export function call(z: Zone, side: Side, band?: [number, number]): { text: string; urgent: boolean } {
	const i = ink(z, band);
	if (!i.magma && !i.aqua) return { text: 'Claim it', urgent: false };
	if (i.contested) return { text: 'Too close', urgent: true };
	return i.next === side ? { text: 'Defend it', urgent: false } : { text: 'Take it back', urgent: true };
}

// The turf map (one-map-language spec): a zone is its holder's, and the count as it would go now is the
// rival's ink over it.

const name = (s: Side) => (s === 'magma' ? 'Magma' : 'Aqua');
const r1 = (n: number) => Math.round(n * 10) / 10;
/** Points as the map says them: 3, 2.5. */
export const pts = (n: number) => String(r1(n));

/** The count's holder rule (turf.holder): more points holds, a tie keeps prev, no points is nobody's. */
export function holderAt(magma: number, aqua: number, prev: Side | null): Side | null {
	if (magma + aqua === 0) return null;
	return magma > aqua ? 'magma' : aqua > magma ? 'aqua' : prev;
}

export type Ink = {
	/** Points at the count if it ran now. */
	magma: number;
	aqua: number;
	/** Magma's share at the count (0–1); null with no points. */
	share: number | null;
	/** Held since the last count: the zone's colour. */
	holder: Side | null;
	/** Who holds it after the count if it ran now. */
	next: Side | null;
	/** Both sides scored and the share is in the contested band. */
	contested: boolean;
	/** Held now, and someone else (or nobody) at the count. */
	flips: boolean;
	/** The leader's lead in points at the count. */
	gap: number;
};

/** A zone as the living map draws it. band: the rules' contested band. */
export function ink(z: Pick<Zone, 'magma' | 'aqua' | 'holder' | 'count'>, band: [number, number] = [0.45, 0.55]): Ink {
	const magma = z.count?.magma ?? z.magma;
	const aqua = z.count?.aqua ?? z.aqua;
	const next = z.count ? z.count.holder : holderAt(magma, aqua, z.holder);
	const share = magma + aqua ? magma / (magma + aqua) : null;
	const contested = magma > 0 && aqua > 0 && share !== null && share >= band[0] && share <= band[1];
	return { magma, aqua, share, holder: z.holder, next, contested, flips: !!z.holder && next !== z.holder, gap: r1(Math.abs(magma - aqua)) };
}

/** The zones closest to flipping: scored, nearest an even split first, the heavier first among equals. */
export function closest(zones: Zone[], n: number, band?: [number, number]): Zone[] {
	const away = (z: Zone) => Math.abs((ink(z, band).share ?? 0) - 0.5);
	return zones
		.filter((z) => ink(z, band).share !== null)
		.toSorted((a, b) => away(a) - away(b) || b.weight - a.weight)
		.slice(0, n);
}

const sideWord = (s: Side) => (s === 'magma' ? 'Magma' : 'Aqua');
/** A points gap as the Here card says it: one decimal under 10 ("3.2"), whole above; never "0.0". */
const gap = (d: number) => (d >= 10 ? String(Math.round(d)) : Math.max(d, 0.1).toFixed(1));

/** What the next count does to a zone, by the tick's rule (more points holds, a tie keeps the holder).
 * short: "Aqua takes it"; rest: "ahead by 3.2"; count: the short happens at the next count. side: who
 * leads now (the line's colour), null for none. */
export function verdict(z: Pick<Zone, 'magma' | 'aqua' | 'holder'>): { side: Side | null; short: string; rest: string; count: boolean } {
	if (z.magma + z.aqua === 0) return { side: null, short: 'No points yet', rest: 'the first catch claims it', count: false };
	if (z.magma === z.aqua)
		return z.holder
			? { side: z.holder, short: 'Tied', rest: `${sideWord(z.holder)} keeps it unless someone scores`, count: false }
			: { side: null, short: 'Tied', rest: 'the next point claims it', count: false };
	const leader: Side = z.magma > z.aqua ? 'magma' : 'aqua';
	const how = leader === z.holder ? 'keeps it' : z.holder ? 'takes it' : 'claims it';
	return { side: leader, short: `${sideWord(leader)} ${how}`, rest: `ahead by ${gap(Math.abs(z.magma - z.aqua))}`, count: true };
}
/** verdict by the ink the next count will use (the map's and its zone card's words). */
export function atCount(z: Pick<Zone, 'magma' | 'aqua' | 'holder' | 'count'>) {
	const i = ink(z);
	return verdict({ magma: i.magma, aqua: i.aqua, holder: z.holder });
}
/** Whether a player on `mine` can spot enemy players inside zone `z`:
 * visible in zones held by `mine` or currently contested; hidden in untaken or enemy-held zones. */
export function canSeeEnemies(z: Pick<Zone, 'holder' | 'magma' | 'aqua' | 'count'>, mine: Side | null, band?: [number, number]): boolean {
	if (!mine) return false;
	return z.holder === mine || ink(z, band).contested;
}

/** The map share if the count ran now (0–100 each): each side's zones at the count, by weight. */
export function shareAtCount(zones: Zone[], mapWeight: number): Record<Side, number> {
	const w = { magma: 0, aqua: 0 };
	for (const z of zones) {
		const next = ink(z).next;
		if (next) w[next] += z.weight;
	}
	return { magma: Math.round((w.magma * 100) / mapWeight), aqua: Math.round((w.aqua * 100) / mapWeight) };
}

/** What the count does to a zone, in plain words, for a Pib of side mine (null: no run). */
export function status(z: Zone, mine: Side | null, band?: [number, number]): string {
	const i = ink(z, band);
	const who = (s: Side) => (s === mine ? 'your side' : name(s));
	const Who = (s: Side) => (s === mine ? 'Your side' : name(s));
	if (i.share === null) return 'Nobody has scored here yet. The first catch decides who takes it at the count.';
	const close = i.contested ? ' Too close to call.' : '';
	if (!i.holder) {
		if (!i.next) return 'Level, and nobody holds it yet. Whoever scores next takes it at the count.';
		return `Nobody holds it yet. ${Who(i.next)} takes it at the count, ahead by ${pts(i.gap)}.${close}`;
	}
	if (i.flips) {
		if (!i.next) return `${Who(i.holder)} loses it at the count: nobody has points left here.`;
		return `${Who(i.next)} takes it from ${who(i.holder)} at the count, ahead by ${pts(i.gap)}.${close}`;
	}
	if (i.gap === 0) return `Level: ${who(i.holder)} keeps it at the count only because it holds it.`;
	return `${Who(i.holder)} keeps it at the count, ahead by ${pts(i.gap)}.${close}`;
}

export type Act = {
	key: 'catch' | 'trainer' | 'ghost';
	name: string;
	/** Points it would add for your side. */
	add: number;
	/** Your side's share at the count after it, 0–100. */
	after: number;
	/** takes: it would win the zone; saves: stops a flip; keeps: you lead anyway; short: still behind. */
	verdict: 'takes' | 'saves' | 'keeps' | 'short';
	note: string;
	/** Map share (0–100) it swings to your side at the count: the zone's weight when it takes or saves it. */
	swing: number;
};

/** What one catch, one trainer beaten and one AI ghost beaten would do for side in z, by the rules the
 * brain plays (base × home ground × handicap × your mode's rate, r.example.rate).
 * ponytail: a small copy of the rules page's sum (PR #77's earn); share it once that lands. */
export function oneMore(z: Zone, r: Rules, side: Side): Act[] {
	const swing = Math.round((z.weight * 100) / (r.mapWeight || 82));
	const i = ink(z, r.contested);
	const home = side === 'magma' ? (z.sea ? 1 : r.home.magma) : z.sea ? r.home.aqua : 1;
	const mult = home * (r.handicap[side] ?? 1) * r.example.rate;
	const acts: [Act['key'], string, number][] = [
		['catch', 'catch', r.points.catch],
		['trainer', 'trainer beaten', r.points.trainer],
		['ghost', 'ghost beaten', r.points.ghost]
	];
	return acts.map(([key, label, base]) => {
		const add = r1(base * mult);
		const m = i.magma + (side === 'magma' ? add : 0);
		const a = i.aqua + (side === 'aqua' ? add : 0);
		const next = holderAt(m, a, z.holder);
		const after = Math.round(((side === 'magma' ? m : a) * 100) / (m + a || 1));
		let verdict: Act['verdict'];
		let note: string;
		if (i.next === side) [verdict, note] = ['keeps', 'you lead anyway'];
		else if (next === side) [verdict, note] = z.holder === side ? ['saves', 'stops the flip'] : ['takes', 'takes it'];
		else [verdict, note] = ['short', `${pts(Math.abs(m - a))} short`];
		return { key, name: label, add, after, verdict, note, swing: verdict === 'takes' || verdict === 'saves' ? swing : 0 };
	});
}

/** Painted in everyone's game (the tint): held and not contested. ponytail: the brain paints from the
 * last count's contested band, this reads the live one; send the look in the API if they differ. */
export const painted = (z: Pick<Zone, 'holder' | 'contested'>): Side | null => (z.contested ? null : z.holder);

/** The weight mark: "×10" for a jackpot zone, "×3", none for ×1. */
export const weightMark = (z: Pick<Zone, 'weight' | 'jackpot'>) => (z.jackpot || z.weight > 1 ? `×${z.weight}` : '');

/** The night of the season the count ends: "Night 4 of 7"; '' before the season opens. */
export function nightOf(season: { from: string } | null, nextTick: string, ticks: number): string {
	if (!season || !ticks) return '';
	const n = Math.round((Date.parse(nextTick) - Date.parse(season.from)) / 86_400_000);
	return n >= 1 ? `Night ${Math.min(n, ticks)} of ${ticks}` : '';
}

/** The part of a zone a side's share covers, in the map's units: Magma from the west (a tall zone: the north), Aqua
 * from the east (the south). tall: the zone is. */
export function part(id: string, side: Side, share: number): { x: number; y: number; w: number; h: number; tall: boolean } {
	const [x, y, w, h] = places[id];
	const n = Math.min(1, Math.max(0, share));
	const tall = h > w;
	return tall ? { x, y: side === 'aqua' ? y + h * (1 - n) : y, w, h: h * n, tall } : { x: side === 'aqua' ? x + w * (1 - n) : x, y, w: w * n, h, tall };
}
