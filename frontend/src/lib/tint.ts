// The play socket's zone message ({"zone","name","look"}): the look of the zone the Pib stands in. The game draws it (the turf tint in its palettes).
import type { Side } from './api.ts';

/** The tint a parsed play-socket text message asks for: a side, null for none, or undefined when it
 * is not a look message ({"zone","name","look"}). */
export function tintOf(m: unknown): Side | null | undefined {
	if (typeof m !== 'object' || m === null || !('look' in m)) return undefined;
	const look = (m as { look: unknown }).look;
	return look === 'magma' || look === 'aqua' ? look : null;
}
