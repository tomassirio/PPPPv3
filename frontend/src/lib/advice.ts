import type { Hit } from './api.ts';

// chip: how a move's row shows its matchup. Neutral moves get none.
export const chip = (h: Hit): { text: string; kind: 'super' | 'weak' | 'none' | 'status' } | null => {
	if (h.mult < 0) return { text: 'Status', kind: 'status' };
	if (h.mult === 0) return { text: h.label, kind: 'none' };
	if (h.mult < 1) return { text: h.label, kind: 'weak' };
	if (h.mult > 1) return { text: h.label, kind: 'super' };
	return null;
};
