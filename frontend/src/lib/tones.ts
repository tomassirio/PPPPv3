import type { Side } from './api.ts';

// Name tones: each Pib's name wears its own shade of the side's colour (reds for Magma, blues for Aqua).
// n is the Pib's tone number on their side (the brain gives the lowest free one); it walks the hue range
// by the golden ratio so neighbours differ, and lightness steps 0.70 to 0.82, all readable on the dark page.
const hues: Record<Side, [number, number]> = { magma: [15, 45], aqua: [195, 255] };
const GOLDEN = 0.618033988749895;

/** The oklch() colour of tone n on a side. */
export function tone(side: Side, n: number): string {
	const [lo, hi] = hues[side];
	const hue = lo + ((n * GOLDEN) % 1) * (hi - lo);
	const light = 0.7 + 0.04 * (n % 4);
	return `oklch(${light.toFixed(2)} 0.15 ${hue.toFixed(1)})`;
}
