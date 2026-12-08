// Footprints (social spec, "Footprints and going dark"): how faded a print is, which way it turns,
// where a zone's footprints go on the turf map. Where a tile sits on the screen is ground.ts's. Pure,
// so node --test checks it.
import type { Step } from './api.ts';
import { grid } from './hoenn.ts';

/** How long prints stay (PPPP_STEPS_WINDOW's default): they fade over it. ponytail: the default, not
 * the chart's value; send it in hello if the chart ever changes it. */
export const STEPS_WINDOW = 3_600_000;

/** A print's opacity: 0.6 fresh, down to 0.1 at the end of the window; 0 past it. */
export function printOpacity(ageMs: number, windowMs: number): number {
	if (ageMs >= windowMs) return 0;
	return 0.6 - 0.5 * (Math.max(0, ageMs) / windowMs);
}

/** A turf-map footprint's opacity: 1.0 just seen, down to 0.2 at the end of the window. */
export function turfOpacity(ageMs: number, windowMs: number): number {
	return Math.max(0.2, 1 - 0.8 * (Math.max(0, ageMs) / windowMs));
}

/** The CSS rotation of a print drawn pointing up, for the way the Pib went. */
export const turn: Record<Step['dir'], number> = { up: 0, right: 90, down: 180, left: 270 };

/** Where a zone's footprints go on the turf map: its cell nearest the zone's middle (cells of the
 * hoenn.ts grid); undefined for a zone not on it. */
export function centreOf(zone: string): { x: number; y: number } | undefined {
	const cells: { x: number; y: number }[] = [];
	grid.forEach((row, y) => row.forEach((id, x) => id === zone && cells.push({ x, y })));
	if (!cells.length) return undefined;
	const mx = cells.reduce((a, c) => a + c.x, 0) / cells.length;
	const my = cells.reduce((a, c) => a + c.y, 0) / cells.length;
	return cells.reduce((a, c) => ((c.x - mx) ** 2 + (c.y - my) ** 2 < (a.x - mx) ** 2 + (a.y - my) ** 2 ? c : a));
}
