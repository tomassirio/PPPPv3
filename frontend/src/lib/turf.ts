// Turf page logic, kept out of the components so node --test can reach it.
import type { Side, Zone } from './api.ts';

/** The n zones closest to flipping: points on both sides, nearest to 50% first. */
export function fightingOver(zones: Zone[], n = 5): Zone[] {
	return zones
		.filter((z) => z.magma > 0 && z.aqua > 0)
		.sort((a, b) => Math.abs(a.share - 0.5) - Math.abs(b.share - 0.5))
		.slice(0, n);
}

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

/** Magma's share of the zones either side holds, 0–100; null while nobody holds any. */
export function claimed(held: Record<Side, number>): number | null {
	const all = held.magma + held.aqua;
	return all ? Math.round((held.magma * 100) / all) : null;
}

/** An earning's source as the live log says it. */
export const said = (source: string) =>
	({ catch: 'caught Pokémon', trainer: 'beat a trainer', badge: 'won a badge', blackout: 'blacked out', presence: 'was around' })[
		source
	] ?? source;
