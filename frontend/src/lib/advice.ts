import type { Hit } from './api.ts';

export type Verdict = { text: string; kind: 'strong' | 'normal' | 'weak' | 'none' | 'status' };

// verdict: a move's matchup in plain words, for the battle advice card.
export const verdict = (h: Hit): Verdict => {
	if (h.mult < 0) return { text: 'No damage', kind: 'status' };
	if (h.mult === 0) return { text: "Won't work", kind: 'none' };
	if (h.mult === 0.25) return { text: 'Very weak ×¼', kind: 'weak' };
	if (h.mult < 1) return { text: 'Weak ×½', kind: 'weak' };
	if (h.mult === 4) return { text: 'Very strong ×4', kind: 'strong' };
	if (h.mult > 1) return { text: 'Strong ×2', kind: 'strong' };
	return { text: 'Normal damage', kind: 'normal' };
};

// typeColor: the usual colour of each type, for the small type tags.
const colors: Record<string, string> = {
	Normal: '#a8a878',
	Fighting: '#c03028',
	Flying: '#a890f0',
	Poison: '#a040a0',
	Ground: '#e0c068',
	Rock: '#b8a038',
	Bug: '#a8b820',
	Ghost: '#705898',
	Steel: '#b8b8d0',
	Fire: '#f08030',
	Water: '#6890f0',
	Grass: '#78c850',
	Electric: '#f8d030',
	Psychic: '#f85888',
	Ice: '#98d8d8',
	Dragon: '#7038f8',
	Dark: '#705848'
};
export const typeColor = (t: string) => colors[t] ?? '#68a090';
