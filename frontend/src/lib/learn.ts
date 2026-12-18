// Pure helpers for MoveLearning.svelte (Move Learning Companion Card).
import type { LearnCard, LearnMon, LearnMove } from './api.ts';

export type Delta = 'up' | 'down' | null;

/** Format Gen 3 move power: 0 = status (—), 1 = variable (Var), else numeric. */
export function formatPower(power: number): string {
	if (power === 0) return '—';
	if (power === 1) return 'Var';
	return String(power);
}

/** Format Gen 3 move accuracy: 0 = never misses / self (—), else percent. */
export function formatAcc(acc: number): string {
	return acc === 0 ? '—' : `${acc}%`;
}

/**
 * Compare incoming move's power against a known move's power.
 * 'up' = incoming is stronger; 'down' = incoming is weaker; null = not comparable or equal.
 */
export function powerDelta(incoming: LearnMove, known: LearnMove): Delta {
	if (incoming.power <= 1 || known.power <= 1) return null;
	if (incoming.power > known.power) return 'up';
	if (incoming.power < known.power) return 'down';
	return null;
}

/**
 * Compare incoming move's accuracy against a known move's accuracy.
 * Self-targeted status moves (power 0 && accuracy 0) are not compared.
 * Damaging moves with accuracy 0 (never misses, e.g. Aerial Ace) rank above 100%.
 */
export function accDelta(incoming: LearnMove, known: LearnMove): Delta {
	if ((incoming.power === 0 && incoming.accuracy === 0) || (known.power === 0 && known.accuracy === 0)) {
		return null;
	}
	const eff = (a: number) => (a === 0 ? 101 : a);
	const a = eff(incoming.accuracy);
	const b = eff(known.accuracy);
	if (a > b) return 'up';
	if (a < b) return 'down';
	return null;
}

/** Display title for the learning Pokémon: custom nickname when set, otherwise species name. */
export function learnTitle(mon: LearnMon): string {
	return mon.nick || mon.species;
}

/** Compact phone chip label. */
export function learnChipLine(card: LearnCard): string {
	if (!card.mon || !card.newMove) return 'Learning a move';
	return `${learnTitle(card.mon)} · ${card.newMove.name}`;
}
