// Trainer tiers (docs/superpowers/specs/2026-12-15-trainer-tiers-design.md): the grade ladder as cut
// gems, which tier-up moment plays, how far into a tier a score is, and what locks the next one.

export type Grade = 'F' | 'E' | 'D' | 'C' | 'B' | 'A' | 'S' | 'S+';

/** The ladder, lowest first: score.Title's table (floors; Champion and up need the Hall of Fame,
 * Pokémon Master the Hoenn Dex too) and each grade's stone. */
export const ladder: { grade: Grade; name: string; at: number; stone: string; needs?: 'Hall of Fame' | 'Hoenn Dex' }[] = [
	{ grade: 'F', name: 'Youngster', at: 0, stone: 'Quartz' },
	{ grade: 'E', name: 'Bug Catcher', at: 100, stone: 'Emerald' },
	{ grade: 'D', name: 'Ace Trainer', at: 200, stone: 'Sapphire' },
	{ grade: 'C', name: 'Gym Leader', at: 300, stone: 'Amethyst' },
	{ grade: 'B', name: 'Elite Four', at: 450, stone: 'Diamond' },
	{ grade: 'A', name: 'Champion', at: 600, stone: 'Topaz', needs: 'Hall of Fame' },
	{ grade: 'S', name: 'Sky Pillar Legend', at: 800, stone: 'Ruby', needs: 'Hall of Fame' },
	{ grade: 'S+', name: 'Pokémon Master', at: 920, stone: 'Brilliant', needs: 'Hoenn Dex' }
];

/** A grade's place on the ladder: 0 for F, and for anything unknown ('' is a run that saw none). */
export const rankOf = (grade: string | undefined) => Math.max(0, ladder.findIndex((t) => t.grade === grade));

export const tierOf = (grade: string | undefined) => ladder[rankOf(grade)];

/** Which moment a climb to a grade plays: the short one up to B, then the big three. */
export type Moment = 'short' | 'champ' | 'legend' | 'master';
const moments: Partial<Record<Grade, Moment>> = { A: 'champ', S: 'legend', 'S+': 'master' };

export type TierUp = { from: Grade; to: Grade; moment: Moment; chain: Grade[] };

/** The tier-up to play when a run that has seen `seen` now has `now`: only the highest step plays
 * (the grade below now → now); chain is every grade from seen up, when more than one was climbed.
 * null when nothing new. */
export function tierUp(seen: string | undefined, now: string): TierUp | null {
	const a = rankOf(seen);
	const b = ladder.findIndex((t) => t.grade === now);
	if (b <= a) return null;
	const to = ladder[b].grade;
	return {
		from: ladder[b - 1].grade,
		to,
		moment: moments[to] ?? 'short',
		chain: b - a > 1 ? ladder.slice(a, b + 1).map((t) => t.grade) : []
	};
}

/** How far into its tier a score is, 0-100: to the next floor, or at the top up to 1000. */
export function within(score: number, grade: string): number {
	const i = rankOf(grade);
	const lo = ladder[i].at;
	const hi = ladder[i + 1]?.at ?? 1000;
	return Math.max(0, Math.min(100, ((score - lo) / (hi - lo)) * 100));
}

/** The next tier when the points are there but the game is not: Champion without the Hall of Fame,
 * Pokémon Master without the Hoenn Dex. null otherwise. */
export function locked(score: number, grade: string) {
	const next = ladder[rankOf(grade) + 1];
	return next?.needs && score >= next.at ? { name: next.name, needs: next.needs } : null;
}
