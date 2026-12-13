// Mentors and gifts for Rookies: the Mentor panel's words and its cards.
import type { MentorGift, MentorView, SentGift } from './api.ts';

/** A gift you sent, in words: where it is now. */
export function stateLine(s: SentGift): string {
	if (s.state === 'delivered') return `In ${s.to}'s PC`;
	if (s.state === 'full') return `${s.to}'s PC is full`;
	return `Waiting for ${s.to} to play`;
}

/** Why you cannot be this Rookie's mentor; '' you can. */
export function rookieReason(code: MentorView['rookies'][number], switchAt: string | null): string {
	if (code === 'full') return 'Has 2 mentors';
	if (code === 'switched' && switchAt) return `Next pick ${day(switchAt)}`;
	return '';
}

/** A date as the panel says it: "on Mon 21 Dec". */
export const day = (at: string) => 'on ' + new Date(at).toLocaleDateString('en-GB', { weekday: 'short', day: 'numeric', month: 'short' });

/** The list as the panel's cards: one card a gift, the evolution stones together in one (a pick). */
export function cards(gifts: MentorGift[]): MentorGift[][] {
	const out: MentorGift[][] = [];
	for (const g of gifts) {
		const last = out.at(-1);
		if (g.id.endsWith('-stone') && last?.[0].id.endsWith('-stone')) last.push(g);
		else out.push([g]);
	}
	return out;
}
