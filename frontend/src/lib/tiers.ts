// Trainer tiers (docs/superpowers/specs/2026-12-15-trainer-tiers-design.md): the grade ladder as cut
// gems, which tier-up moment plays, how far into a tier a score is, and what locks the next one.

import type { Side } from './api.ts';
import { ALL, formatLine, hostOf, type Host, type Mood, type Stage, type Token, type View } from './report.ts';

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

/** One line of the tier-up show (HostShow): the Pib's side's host announces,
 * the other gives an aside, both sign off in two colours. react: the other host's face meanwhile. */
export type TierLine = { host: Host; mood: Mood; react?: Mood; text: string; both?: boolean; duet?: [string, string]; view: View; set: Stage };

const word: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
const article = (name: string) => (/^[AEIOU]/.test(name) ? 'an' : 'a');

/** The other host's aside, per tier reached: a tease up to B, grudging respect from Champion up. */
const asides: Record<Grade, [Mood, string]> = {
	F: ['happy', 'Everybody starts somewhere.'],
	E: ['smug', 'A Bug Catcher. Shorts and all, I hope.'],
	D: ['smug', 'Ace Trainer. The cap suits you, I guess.'],
	C: ['smug', 'A Gym Leader? Better start handing out badges, then.'],
	B: ['shocked', 'Elite Four already? Somebody check their save file.'],
	A: ['shocked', 'Champion of Hoenn. Fine. I clapped. A little.'],
	S: ['shocked', 'Sky Pillar Legend. Rayquaza wants its tower back, for the record.'],
	'S+': ['happy', 'Pokémon Master. I have nothing clever to say. Respect.']
};

/** The scene for a climb to `to` on side, at score; chain: every grade climbed when more than one. */
export function tierLines(side: Side, to: Grade, score: number, chain: Grade[] = []): TierLine[] {
	const t = ladder[rankOf(to)];
	const lead = hostOf[side];
	const other: Host = lead === 'cinder' ? 'reef' : 'cinder';
	const climbed = chain.length > 2 ? ` Climbed ${chain.join(' → ')} in one go!` : '';
	const [mood, aside] = asides[to];
	const big = rankOf(to) >= 5;
	const duet: [string, string] = ['YOU ARE NOW', `${article(t.name).toUpperCase()} ${t.name.toUpperCase()}!`];
	// Champion and up get everything there is; gold for Champion, and a ground nobody else has for Pokémon Master
	// on the screen: YOU ARE NOW in one row, and no A alone in one
	const huge: [string, string] = [duet[0].replaceAll(' ', '\u00a0'), duet[1].replace(' ', '\u00a0')];
	const view: View = { kind: 'tier', name: t.name, grade: to, stone: t.stone, score };
	const set: Stage = { at: `${lead}-won`, seam: ALL[side], ...(big ? { party: side } : { confetti: true }), ...(to === 'A' ? { ground: 'gold' as const } : to === 'S+' ? { ground: 'prism' as const } : {}) };
	return [
		{ host: lead, mood: 'cheer', react: to === 'S+' ? 'cheer' : mood === 'shocked' ? 'shocked' : 'happy', text: `${word[side]} ${t.name}! ${score} points: the ${t.stone} is yours, grade ${to}.${climbed}`, view, set: { ...set, reveal: true } },
		{ host: other, mood, react: 'cheer', text: aside, view, set },
		{ host: lead, mood: 'hyped', both: true, text: `You are now ${article(t.name)} ${t.name}!`, duet, view: { kind: 'phrase', duet: huge }, set: { at: 'both', seam: [50, 50] } }
	];
}

export const tierFace = (l: TierLine, h: Host): Mood => (l.both ? 'cheer' : h === l.host ? l.mood : (l.react ?? 'happy'));

const TIER_RE = new RegExp(`(?<gold>\\b(?:${ladder.map((t) => t.name).join('|')})\\b|\\bgrade (?:S\\+|[A-FS])|\\b(?:${ladder.map((t) => t.stone).join('|')})\\b)|(?<num>\\b\\d+ points\\b)`, 'g');

/** A tier line as chips: the report's (Magma / Aqua in their colours), then titles, stones and the
 * grade in gold and the score as a number. */
export function formatTier(text: string): Token[] {
	return formatLine(text).flatMap((t) => {
		if (t.kind !== 'plain') return [t];
		const out: Token[] = [];
		let pos = 0;
		for (const m of t.text.matchAll(TIER_RE)) {
			const at = m.index ?? 0;
			if (at > pos) out.push({ kind: 'plain', text: t.text.slice(pos, at) });
			out.push({ kind: m.groups!.gold ? 'gold' : 'num', text: m[0] });
			pos = at + m[0].length;
		}
		if (pos < t.text.length) out.push({ kind: 'plain', text: t.text.slice(pos) });
		return out;
	});
}
