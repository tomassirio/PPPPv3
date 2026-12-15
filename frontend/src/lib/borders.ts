// Turf borders on /play (docs/superpowers/specs/2026-12-15-turf-borders-design.md): a held zone's
// walkable ground outlined in the holder's colour. Pure, so node --test checks it.
import type { Edge } from './api.ts';
import { TILE } from './ghosts.ts';

/** SVG path data, in map pixels, for edges: line, 1 px on the walkable side of each run; edge, 1 px
 * just past it on the blocked side (the dark rim that keeps the line readable on any ground). */
export function borderPaths(edges: Edge[]): { line: string; edge: string } {
	let line = '';
	let edge = '';
	const rect = (x: number, y: number, w: number, h: number) => `M${x} ${y}h${w}v${h}h${-w}z`;
	for (const [x, y, n, side] of edges) {
		const px = x * TILE;
		const py = y * TILE;
		const len = n * TILE;
		if (side === 'u' || side === 'd') {
			line += rect(px, side === 'u' ? py - 1 : py, len, 1);
			edge += rect(px, side === 'u' ? py : py - 1, len, 1);
		} else {
			line += rect(side === 'l' ? px - 1 : px, py, 1, len);
			edge += rect(side === 'l' ? px : px - 1, py, 1, len);
		}
	}
	return { line, edge };
}
