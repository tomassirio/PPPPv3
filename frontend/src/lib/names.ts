import type { Game, Side } from './api.ts';

export const gameName: Record<Game, string> = { ruby: 'Ruby', sapphire: 'Sapphire', emerald: 'Emerald' };
export const sideName: Record<Side, string> = { magma: 'Team Magma', aqua: 'Team Aqua' };

/** Two letters for an avatar: the first letters of two words, or a one-word name's first two. */
export function initials(name: string): string {
	const w = name.trim().split(/\s+/).filter(Boolean);
	return (w.length > 1 ? w[0][0] + w[1][0] : (w[0] ?? '?').slice(0, 2)).toUpperCase();
}

/** Play time as the game shows it: hours:minutes. */
export const played = (s: number) => `${Math.floor(s / 3600)}:${String(Math.floor(s / 60) % 60).padStart(2, '0')}`;
