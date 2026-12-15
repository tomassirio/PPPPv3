// Turf page logic, kept out of the components so node --test can reach it.
import type { Side, Zone } from './api.ts';
import { grid } from './hoenn.ts';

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

/** SVG polyline points for Magma's shares (0–1) across a w×h box, 100% at the top. */
export function sparkline(shares: number[], w: number, h: number): string {
	const y = (s: number) => ((1 - s) * h).toFixed(1);
	if (shares.length === 1) return `0,${y(shares[0])} ${w},${y(shares[0])}`;
	return shares.map((s, i) => `${((i * w) / (shares.length - 1)).toFixed(1)},${y(s)}`).join(' ');
}

/** The turf map's weather mark for a zone ('' for none); U+FE0E keeps it a text glyph, not an emoji. */
export function weatherMark(z: Zone | undefined): string {
	return z?.weather === 'sun' ? '☀︎' : z?.weather === 'rain' ? '☂︎' : '';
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

/** A zone's weight pill on the map: "×3"; none for ×1. */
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
	})[source] ?? source;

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

/** A zone's 7-day trend for side: its share up or down by more than 2 points since weekAgo. */
export function trend(z: Zone, side: Side): 'rising' | 'falling' | 'steady' {
	if (z.weekAgo === undefined) return 'steady';
	const d = (z.share - z.weekAgo) * (side === 'magma' ? 1 : -1);
	return d > 0.02 ? 'rising' : d < -0.02 ? 'falling' : 'steady';
}

export type ZoneFilter = 'all' | 'land' | 'sea' | 'near';

/** The All zones table: filtered (near: the 8 nearest here), heaviest first, contested first among
 * equals, then the map's order. */
export function zoneRows(zones: Zone[], f: ZoneFilter, here: string | null): Zone[] {
	const near = f === 'near' ? new Set(nearest(zones, here, 8).map((z) => z.id)) : null;
	return zones
		.filter((z) => (f === 'land' ? !z.sea : f === 'sea' ? z.sea : near ? near.has(z.id) : true))
		.toSorted((a, b) => b.weight - a.weight || +b.contested - +a.contested);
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
