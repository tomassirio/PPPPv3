// The Konami code (8f): ↑ ↑ ↓ ↓ ← → ← → B A, typed anywhere. B and A are the letter keys, or the keys
// the Pib plays B and A with.

const CODE = ['up', 'up', 'down', 'down', 'left', 'right', 'left', 'right', 'b', 'a'] as const;
const ARROWS: Record<string, string> = { ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right', KeyB: 'b', KeyA: 'a' };

/** The step after key code at step n (n keys of the code typed so far): CODE.length means done. */
export function konamiStep(n: number, code: string, keys: { a: string; b: string }): number {
	const k = ARROWS[code] ?? (code === keys.b ? 'b' : code === keys.a ? 'a' : '');
	if (k === CODE[n]) return n + 1;
	if (k !== 'up') return 0;
	return n === 2 ? 2 : 1; // ↑↑↑: the last two still start it
}

export const KONAMI_DONE = CODE.length;
