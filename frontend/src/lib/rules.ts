import type { Rules } from './api.ts';

/** A multiplier as the rules page writes it: 1.15, 0.8, 1.3. */
export const x = (n: number) => String(Math.round(n * 100) / 100);
/** A share as a percentage: 0.45 → 45%. */
export const pct = (n: number) => `${Math.round(n * 100)}%`;

/** The worked example's sum, in the canvas's boxes: what a trainer beaten pays you now. Your mode's
 * rate shows only when it changes something. */
export function example(r: Rules): { parts: string[]; total: string } {
	const e = r.example;
	const parts = [`Trainer +${x(e.base)}`, `${e.sea ? 'sea' : 'land'} ×${x(e.home)}`, `handicap ×${x(e.handicap)}`];
	if (e.rate !== 1) parts.push(`your mode ×${x(e.rate)}`);
	return { parts, total: `+${x(e.points)} ${e.side === 'magma' ? 'Magma' : 'Aqua'}` };
}
