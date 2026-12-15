// Turf borders on /play and the watch screens (docs/superpowers/specs/2026-12-15-turf-borders-design.md):
// a held zone's walkable ground outlined in the holder's colour. Pure, so node --test checks it.
import type { Edge } from './api.ts';
import { TILE } from './ghosts.ts';

/** SVG path data, in map pixels, for edges: a 1 px line on the walkable side of each run, reaching
 * 1 px further at an end that turns an inner corner, so corners close. One path, filled once: where
 * two runs overlap at a corner it is not drawn twice. */
export function borderPath(edges: Edge[]): string {
	let d = '';
	const rect = (x: number, y: number, w: number, h: number) => `M${x} ${y}h${w}v${h}h${-w}z`;
	for (const [x, y, n, side, ext] of edges) {
		const a = ext & 1 ? 1 : 0;
		const b = ext & 2 ? 1 : 0;
		if (side === 'u' || side === 'd') d += rect(x * TILE - a, side === 'u' ? y * TILE - 1 : y * TILE, n * TILE + a + b, 1);
		else d += rect(side === 'l' ? x * TILE - 1 : x * TILE, y * TILE - a, 1, n * TILE + a + b);
	}
	return d;
}
