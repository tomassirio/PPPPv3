// The play screen's tint: the holder's colour over the game, from the play socket's look message.
import type { Side } from './api.ts';

/** The tint a parsed play-socket text message asks for: a side, null for none, or undefined when it
 * is not a look message ({"zone","name","look"}). */
export function tintOf(m: unknown): Side | null | undefined {
	if (typeof m !== 'object' || m === null || !('look' in m)) return undefined;
	const look = (m as { look: unknown }).look;
	return look === 'magma' || look === 'aqua' ? look : null;
}
