// The daily report's pure logic (4c): what happened, told by two hosts, Cinder (Magma) and Reef
// (Aqua), as speech bubbles; the words are reportScript.ts's. The day picks the variant, so a tick
// always reads the same and the next one differs. A segment with no data says nothing. The host
// whose side held fewer zones after the tick is salty. The first report after a season closed (4d)
// opens with its finale, where the season's loser is the salty one.
import { draw, script, type Named } from './reportScript.ts';
import { mapShare } from './turf.ts';
import type { Grant, Prize, Report, Side } from './api.ts';

export type Host = 'cinder' | 'reef';
export type Segment = 'season' | 'finale' | 'prize' | 'war' | 'you' | 'crowd' | 'forecast' | 'reward' | 'signoff';
/** One bubble: who says it (or both hosts together), whether they are salty, and where its link goes. */
/** What the hosts' panel needs of a line: who says it (both: together; duet: the two-colour
 * sign-off), the text, and an optional quoted hint under it. */
export type Spoken = { host: Host; text: string; both?: boolean; duet?: [string, string]; hint?: string };

export type Said = {
	host: Host;
	both?: boolean;
	duet?: [string, string];
	segment: Segment;
	text: string;
	hint?: string;
	salty: boolean;
	mood?: Mood; // the speaker's, when the words ask for one
	facts?: Fact[];
	href?: string;
};

export const SIGNOFFS: [string, string][] = [
	["Don't get burned,", "don't get washed!"],
	['Stay scorching,', 'stay surging!'],
	["Don't get toasted,", "don't get soaked!"],
	['Keep the heat up,', 'ride the tide out!'],
	['Spark it up,', 'make a splash!']
];

export const hostOf: Record<Side, Host> = { magma: 'cinder', aqua: 'reef' };
export const hostName: Record<Host, string> = { cinder: 'Cinder', reef: 'Reef' };
const sideWord: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');

/** The side that lost the night: fewer zones held after the tick; null on a tie. */
export function loser(r: Pick<Report, 'war'>): Side | null {
	const { magma, aqua } = r.war.score;
	return magma === aqua ? null : magma < aqua ? 'magma' : 'aqua';
}

/** "Route 101", "Route 101 and Route 102", "Route 101, Route 102 and 3 more". */
export function list(names: string[]): string {
	if (names.length <= 1) return names[0] ?? '';
	if (names.length > 3) return `${names.slice(0, 2).join(', ')} and ${names.length - 2} more`;
	return `${names.slice(0, -1).join(', ')} and ${names.at(-1)}`;
}

/** "3× Great Ball". */
export const grantText = (g: Grant) => `${g.qty}× ${g.name}`;

/** "Mew Lv 5", "a Master Ball". */
export const prizeText = (p: Prize) => (p.species ? `${p.name} Lv ${p.level}` : `a ${p.name}`);

/** A number the panel shows beside a line, so that nobody has to read it aloud; side: in its colour. */
export type Fact = { text: string; side?: Side; tone?: 'up' | 'down' | 'gold' };

const round = (n: number) => `${n} point${n === 1 ? '' : 's'}`;
const named = (names: string[]): Named => ({ text: list(names), many: names.length > 1 });
/** A zone's split at the count: "Magma 52%", "Aqua 48%". */
const split = (share: number): Fact[] => {
	const m = Math.round(share * 100);
	return [
		{ text: `Magma ${m}%`, side: 'magma' },
		{ text: `Aqua ${100 - m}%`, side: 'aqua' }
	];
};
const mvpFact = (w: { name: string; points?: number }, side: Side): Fact => ({ text: w.points ? `${w.name} · ${round(w.points)}` : w.name, side });

/** The report as bubbles, one idea each (reportScript.ts has the words): your night, the war and its
 * answer, somebody to cheer, one thing to do today, the reward. A season's first day and its end have
 * their own shows. */
export function lines(r: Report): Said[] {
	const day = Math.floor(Date.parse(r.tick) / 86_400_000);
	const pick = <T>(xs: T[]) => xs[day % xs.length]; // the next day, the next variant
	const lost = loser(r);
	const ours = r.side;
	const them = other(ours);
	const out: Said[] = [];
	const say = (side: Side, segment: Segment, text: string, more: Partial<Said> = {}) =>
		out.push({ host: hostOf[side], segment, text, salty: false, ...more });
	const words = (side: Side) => script[hostOf[side]];
	const reward = () => {
		const w = r.reward;
		const facts: Fact[] = [{ text: `Day ${w.day}` }, { text: grantText(w), tone: 'gold' }];
		if (w.bonus) say(ours, 'reward', pick(words(ours).streak(w.streak)), { facts: [...facts, { text: `+ ${grantText(w.bonus)}`, tone: 'gold' }] });
		else say(ours, 'reward', pick(words(ours).reward(grantText(w))), { facts: facts.slice(0, 1) });
	};
	const signoff = () => {
		const duet = pick(SIGNOFFS);
		say(ours, 'signoff', `${duet[0]} ${duet[1]}`, { both: true, duet });
	};

	// A season just closed: the finale, on its own stage (the shares are on it).
	const f = r.finale;
	if (f) {
		const s = f.season;
		const won = s.winner || null;
		const first: Side = won ?? 'magma';
		const more = !s.grand || s.nextCycle; // another season follows
		const sayF = (side: Side, text: string) => say(side, 'finale', text, { salty: won !== null && side !== won });
		sayF(first, pick(words(first).over(s.n)));
		const best = (['magma', 'aqua'] as Side[]).flatMap((x) => (f.mvp[x] ? [mvpFact(f.mvp[x], x)] : []));
		const stars = (['magma', 'aqua'] as Side[]).flatMap((x) => (f.mvp[x] ? [f.mvp[x].name] : []));
		if (stars.length) say(other(first), 'finale', pick(words(other(first)).mvps(list(stars))), { facts: best, mood: 'happy' });
		if (won) {
			sayF(won, pick(words(won).won(s.n)));
			sayF(other(won), pick(more ? [...words(other(won)).beaten, ...words(other(won)).next(s.n + 1)] : words(other(won)).beaten));
		} else {
			sayF('magma', pick(draw.season));
			sayF('aqua', pick(s.prized ? draw.prized : draw.bare));
		}
		if (s.grand === 'both') sayF(first, pick(words(first).shared));
		else if (s.grand) sayF(s.grand, pick(words(s.grand).grand));
		if (f.prize) say(ours, 'prize', pick(words(ours).prize(prizeText(f.prize))));
		if (f.earlier?.length) say(ours, 'prize', pick(words(ours).missed(list(f.earlier.map(prizeText)))));
		if (more) sayF(ours, pick(words(ours).restart(s.n + 1)));
		else sayF(ours, pick(words(ours).farewell));
		reward();
		if (r.pack) say(ours, 'prize', pick(words(ours).pack));
		signoff();
		return out;
	}

	// A season's first day: the map was just emptied, so there is no night to tell.
	if (r.season?.day === 1) {
		const s = r.season;
		say(ours, 'season', pick(words(ours).open(s.n)), { facts: [{ text: `${s.totalDays} days` }] });
		const ten = s.jackpots ?? [];
		if (ten.length) say(them, 'season', pick(words(them).jackpot(named(ten))), { facts: ten.map((z) => ({ text: `${z} ×10`, tone: 'gold' as const })) });
		else say(them, 'season', pick(words(them).rival));
		if (s.prized && s.prizeHint) say(ours, 'prize', pick(words(ours).prizeTease), { hint: s.prizeHint });
		reward();
		if (r.pack) say(ours, 'prize', pick(words(ours).pack));
		signoff();
		return out;
	}

	// 1. You: the best thing that happened to you.
	const y = r.you;
	if (y) {
		const w = words(ours);
		const facts: Fact[] = [{ text: round(y.points) }];
		if (y.rank) facts.push({ text: `#${y.rank}` });
		if (y.rankDelta) facts.push(y.rankDelta > 0 ? { text: `▲ ${y.rankDelta}`, tone: 'up' } : { text: `▼ ${-y.rankDelta}`, tone: 'down' });
		const [text, mood]: [string[], Mood] = y.title
			? [w.title(y.title), 'hyped']
			: y.tipped.length
				? [w.tookPart(named(y.tipped)), 'hyped']
				: y.rankDelta > 0
					? [y.rank === 1 ? w.first : w.up, 'hyped']
					: y.rankDelta < 0
						? [w.down, 'shocked']
						: [w.points, 'happy'];
		say(ours, 'you', pick(text), { facts, mood });
	}

	// 2. The war: the side ahead opens, the other answers. The gauge has the count, the chips the zones.
	const { score, flips, share, prevShare, closest } = r.war;
	const lead: Side = lost ? other(lost) : 'magma';
	const behind = other(lead);
	const gap = Math.abs(score.magma - score.aqua);
	const turned = share && prevShare && share[lead] > share[behind] && prevShare[lead] < prevShare[behind];
	const count: Fact[] = share ? [] : [{ text: `Magma ${score.magma}`, side: 'magma' }, { text: `Aqua ${score.aqua}`, side: 'aqua' }];
	if (!lost) say('magma', 'war', pick(draw.night), { facts: count, mood: 'shocked' });
	else {
		const w = words(lead);
		say(lead, 'war', pick(turned ? w.turned : gap >= 10 ? w.landslide : gap <= 2 ? w.narrow : w.ahead), { facts: count, mood: turned ? 'hyped' : 'smug' });
	}
	const w = words(behind);
	const gone = flips.filter((x) => x.from === behind).map((x) => x.name);
	const taken = flips.filter((x) => x.to === behind).map((x) => x.name);
	const moved: Fact[] = flips.slice(0, 4).map((x) => ({ text: x.to ? `${x.name} → ${sideWord[x.to]}` : `${x.name} → nobody`, ...(x.to ? { side: x.to } : {}) }));
	if (flips.length > 4) moved.push({ text: `+${flips.length - 4} more` });
	const facts = moved.length ? moved : closest ? [{ text: closest.name }, ...split(closest.share)] : [];
	const [answer, mood]: [string[], Mood] = !lost
		? [draw.calm, 'smug']
		: gone.length
			? [w.lost(named(gone)), 'shocked']
			: taken.length
				? [w.gained(named(taken)), 'smug']
				: closest
					? [w.close(closest.name), 'salty']
					: [w.behind, 'salty'];
	say(behind, 'war', pick(answer), { facts, mood, salty: lost !== null });

	// 3. Somebody to cheer: a first catch of the whole server, new players, else the night's best of your side.
	const { firsts, newcomers, mvp } = r.crowd;
	const best = mvp[ours] ? ours : mvp[them] ? them : null;
	const mvps = (['magma', 'aqua'] as Side[]).flatMap((s) => (mvp[s] ? [mvpFact(mvp[s], s)] : []));
	if (firsts.length) {
		const c = firsts[0];
		say(c.side, 'crowd', pick(words(c.side).caught(c.name, c.speciesName || `No. ${c.species}`)), {
			facts: firsts.slice(1, 4).map((x) => ({ text: `${x.name} · first ${x.speciesName || `No. ${x.species}`}`, side: x.side })),
			mood: 'hyped'
		});
	} else if (newcomers.length) say(newcomers[0].side, 'crowd', pick(words(newcomers[0].side).hello(list(newcomers.map((n) => n.name)))), { facts: newcomers.slice(0, 4).map((n) => ({ text: n.name, side: n.side })) });
	else if (best) say(best, 'crowd', pick(words(best).mvp(mvp[best]!.name)), { facts: mvps });

	// 4. One thing to do today, with its map.
	const { atRisk, needYou } = r.forecast;
	const todo = needYou[0] ?? atRisk[0];
	if (todo) {
		const text = needYou[0] ? words(ours).attack(todo.name) : words(ours).defend(todo.name);
		say(ours, 'forecast', pick(text), { facts: split(todo.share), href: `/turf/${todo.id}`, mood: needYou[0] ? 'hyped' : 'shocked' });
	}

	// 5. The reward, and a Grand Champion's pack still to pick.
	reward();
	if (r.pack) say(ours, 'prize', pick(words(ours).pack));
	signoff();
	return out;
}

/** What the report says when a claim fails: '' for a 409 (claimed already, another tab: nothing to
 * pay twice); the brain's error for any other status; no status is a network error. */
export function claimError(e: unknown): string {
	const status = (e as { status?: unknown } | null)?.status;
	if (status === 409) return '';
	if (typeof status === 'number') return `The claim failed: ${(e as Error).message}. Try again.`;
	return 'No connection, the claim did not go through. Try again.';
}

export type TokenKind = 'plain' | 'magma' | 'aqua' | 'gold' | 'up' | 'down' | 'num';
export type Token = { kind: TokenKind; text: string };
export type Mood = 'happy' | 'hyped' | 'smug' | 'salty' | 'shocked';

/** Milliseconds per typing tick (two characters) in each mood: hyped and shocked rush, smug and salty drawl. */
export const moodCadence: Record<Mood, number> = { hyped: 19, shocked: 16, happy: 25, smug: 31, salty: 35 };

/** Facial expression for either host on a given line — both the speaker and the reacting co-host. */
export function moodOf(line: Said, host: Host): Mood {
	if (line.both) return 'hyped';
	if (host === line.host) {
		if (line.mood) return line.mood;
		if (line.salty) {
			if (/\bgone\b|\blost\b|A draw!/i.test(line.text)) return 'shocked';
			return 'salty';
		}
		if (line.segment === 'reward' || line.segment === 'finale' || line.segment === 'prize' || line.segment === 'season') return 'hyped';
		if (line.segment === 'war') return 'smug';
		if (line.segment === 'you' && /\bDown \d+/.test(line.text)) return 'shocked';
		return 'happy';
	}
	// Co-host reacts in the background!
	if (line.salty) return 'smug';
	if (line.segment === 'war' || line.segment === 'finale') return 'salty';
	return 'happy';
}

export const segmentLabel: Record<Segment, string> = {
	season: 'Season kickoff',
	finale: 'Season finale',
	prize: 'Season prize',
	war: 'Turf war',
	you: 'Your day',
	crowd: 'Shout-out',
	forecast: 'Today',
	reward: 'Daily reward',
	signoff: 'Sign-off'
};

// Ordered patterns for rich formatting in daily report bubbles; concatenating all tokens reproduces
// the exact original text with zero HTML injection.
const FORMAT_RE = new RegExp(
	[
		'(?<up>\\bUp \\d+ to #\\d+)',
		'(?<down>\\bDown \\d+ to #\\d+)',
		'(?<magma>\\bMagma(?: (?:holds )?\\d+%?| red)?)',
		'(?<aqua>\\bAqua(?: \\d+%?| blue)?)',
		'(?<gold>\\bGrand Champion\\b|\\bSeason \\d+\\b|\\bDay \\d+\\b|\\b\\d+ days straight\\b|\\b\\d+× [^.,]+|\\bMaster Ball\\b|×10\\b|\\bLv \\d+\\b)',
		'(?<num>\\b\\d+(?:\\.\\d+)? (?:points|zones)\\b|\\b\\d+–\\d+\\b|#\\d+\\b|\\(\\d+(?:\\.\\d+)?\\))'
	].join('|'),
	'g'
);

/** The tokens cut at the typewriter's position, each word with a stagger index (wi, counted across
 * tokens; -1 for spaces) for the kinetic text. */
export type Chunk = { kind: TokenKind; parts: { text: string; wi: number }[] };
export function revealed(tokens: Token[], shown: number): Chunk[] {
	let left = shown;
	let wi = 0;
	const out: Chunk[] = [];
	for (const tok of tokens) {
		if (left <= 0) break;
		const slice = tok.text.length <= left ? tok.text : tok.text.slice(0, left);
		left -= slice.length;
		const parts = slice.split(/(\s+)/).filter(Boolean).map((text) => ({ text, wi: /^\s+$/.test(text) ? -1 : wi++ }));
		out.push({ kind: tok.kind, parts });
	}
	return out;
}

/** Splits a report line into styled tokens so key numbers, sides, rank changes and rewards pop. */
export function formatLine(text: string): Token[] {
	const out: Token[] = [];
	let pos = 0;
	for (const m of text.matchAll(FORMAT_RE)) {
		const at = m.index ?? 0;
		if (at > pos) out.push({ kind: 'plain', text: text.slice(pos, at) });
		const g = m.groups!;
		const kind: TokenKind = g.up ? 'up' : g.down ? 'down' : g.magma ? 'magma' : g.aqua ? 'aqua' : g.gold ? 'gold' : 'num';
		out.push({ kind, text: m[0] });
		pos = at + m[0].length;
	}
	if (pos < text.length) out.push({ kind: 'plain', text: text.slice(pos) });
	return out;
}

/** The turf war step's gauge: the map share (whole percents) after the tick before (from) and after
 * this one (to), the zones each side holds, and the sides whose share grew (they splash). null when
 * the brain sent no shares (an older brain, the admin's scenarios without them). */
export function gauge(r: Pick<Report, 'war'>): { from: Record<Side, number>; to: Record<Side, number>; zones: Record<Side, number>; grew: Side[] } | null {
	const { share, prevShare, score } = r.war;
	if (!share) return null;
	const pct = (s: Record<Side, number>) => {
		const m = mapShare(s);
		return { magma: m.magma, aqua: m.aqua };
	};
	const to = pct(share);
	const from = prevShare ? pct(prevShare) : { magma: 0, aqua: 0 };
	return { from, to, zones: score, grew: (['magma', 'aqua'] as const).filter((s) => to[s] > from[s]) };
}
