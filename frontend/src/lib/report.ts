// The daily report's pure logic (4c): what happened, told by two hosts, Cinder (Magma) and Reef
// (Aqua), as speech bubbles; the words are reportScript.ts's. The day picks the variant, so a tick
// always reads the same and the next one differs. A segment with no data says nothing. The host
// whose side held fewer zones after the tick is salty. The first report after a season closed (4d)
// opens with its finale, where the season's loser is the salty one.
import { draw, script, type Named } from './reportScript.ts';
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
	cheer?: Host | 'both'; // who jumps for joy, speaking or not
	view: View;
	set: Stage;
	late?: boolean; // the answer to a line with the same view: its second half shows now
	href?: string;
};

/** What a show needs of a line (HostShow). */
export type ShowLine = Pick<Said, 'host' | 'both' | 'duet' | 'text' | 'set' | 'href'> & { view: unknown; chapter?: string };

type Zoned = { text: string; side?: Side };
/** The one big thing on the screen while a line is said. Two lines on one thing share the object, so it stays put. */
export type View =
	| { kind: 'you'; points: number; rank: number; delta: number; note: string }
	| { kind: 'war'; score: Record<Side, number>; moved: Zoned[] }
	| { kind: 'first'; who: string; species: number; name: string }
	| { kind: 'hello'; who: string; side?: Side }
	| { kind: 'mvp'; who: string; points: number }
	| { kind: 'zone'; name: string; share: Record<Side, number> }
	| { kind: 'gift'; items: Grant[]; day: number }
	| { kind: 'open'; n: number; days: number }
	| { kind: 'ten'; zones: string[] }
	| { kind: 'tease'; species: number; hint: string }
	| { kind: 'over'; n: number; share: Record<Side, number> }
	| { kind: 'mvps'; who: { name: string; points: number; side: Side }[] }
	| { kind: 'won'; side: Side; n: number }
	| { kind: 'drawn' }
	| { kind: 'grand'; side: Side | 'both' }
	| { kind: 'prize'; prizes: Prize[] }
	| { kind: 'packs' }
	| { kind: 'farewell' }
	| { kind: 'tier'; name: string; grade: string; stone: string; score: number }
	| { kind: 'card'; big: string; img?: string; tags: Zoned[] }
	| { kind: 'pair'; two: [string, string][] }
	| { kind: 'phrase'; duet: [string, string] };

/** Who stands where (one host large, both, or the winner large and the loser small) and on what: the seam is
 * Magma's part of the screen in percent, before the line and after it; past the edges, one side has it all. */
export type Stage = {
	at: Host | 'both' | 'cinder-won' | 'reef-won';
	seam: [number, number];
	ground?: 'blank' | 'gold' | 'prism'; // prism: a Pokémon Master's alone
	confetti?: boolean;
	party?: Side | 'both'; // the season's winner, with everything there is
	reveal?: boolean; // behind a curtain first
	rain?: Host; // on the one who lost
};
export const ALL: Record<Side, [number, number]> = { magma: [125, 125], aqua: [-25, -25] };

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

/** localStorage's report-seen: by run, so a skip in the game before a Start over does not count in the next. */
export const seenKey = (run: number, tick: string) => `${run} ${tick}`;

/** Whether a report plays by itself: its reward unclaimed, and not skipped before in this run (seen). */
export const playsItself = (r: Pick<Report, 'tick' | 'reward'>, run: number, seen: string | null) => !r.reward.claimed && seen !== seenKey(run, r.tick);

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

/** Magma's part of the screen for two shares. Never under a fifth: the host behind has to stand on something. */
export const seam = (s: Record<Side, number>) => (s.magma + s.aqua ? Math.min(80, Math.max(20, Math.round((100 * s.magma) / (s.magma + s.aqua)))) : 50);
const daysOf = (s: { from: string; to: string }) => Math.round((Date.parse(s.to) - Date.parse(s.from)) / 86_400_000);
const named = (names: string[]): Named => ({ text: list(names), many: names.length > 1 });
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
	const say = (side: Side, segment: Segment, text: string, view: View, more: Partial<Said> = {}) =>
		out.push({ host: hostOf[side], segment, text, salty: false, view, set: { at: hostOf[side], seam: ALL[side] }, ...more });
	const words = (side: Side) => script[hostOf[side]];
	const reward = () => {
		const w = r.reward;
		const text = pick(w.bonus ? words(ours).streak(w.streak) : words(ours).reward(grantText(w)));
		say(ours, 'reward', text, { kind: 'gift', items: w.bonus ? [w, w.bonus] : [w], day: w.day });
	};
	const pack = () => {
		if (r.pack) say(ours, 'prize', pick(words(ours).pack), { kind: 'packs' }, { set: { at: hostOf[ours], seam: ALL[ours], ground: 'gold' } });
	};
	const signoff = () => {
		const duet = pick(SIGNOFFS);
		say(ours, 'signoff', `${duet[0]} ${duet[1]}`, { kind: 'phrase', duet }, { both: true, duet, set: { at: 'both', seam: [50, 50] } });
	};

	// A season just closed: the finale, on its own stage (the shares are on it).
	const f = r.finale;
	if (f) {
		const s = f.season;
		const won = s.winner || null;
		const first: Side = won ?? 'magma';
		const more = !s.grand || s.nextCycle; // another season follows
		const sayF = (side: Side, text: string, view: View, set: Stage, cheer?: Host | 'both') => say(side, 'finale', text, view, { salty: won !== null && side !== won, set, cheer });
		const cut = seam(s.share);
		const both: Stage = { at: 'both', seam: [cut, cut] };
		const gold: Stage = { at: 'both', seam: [50, 50], ground: 'gold', confetti: true };
		sayF(first, pick(words(first).over(s.n)), { kind: 'over', n: s.n, share: s.share }, { at: 'both', seam: [50, cut] });
		const stars = (['magma', 'aqua'] as Side[]).flatMap((side) => (f.mvp[side] ? [{ name: f.mvp[side].name, points: f.mvp[side].points ?? 0, side }] : []));
		if (stars.length)
			say(other(first), 'finale', pick(words(other(first)).mvps(list(stars.map((x) => x.name)))), { kind: 'mvps', who: stars }, { mood: 'happy', set: both });
		if (won) {
			const view: View = { kind: 'won', side: won, n: s.n };
			const set: Stage = { at: `${hostOf[won]}-won`, seam: ALL[won], party: won, rain: hostOf[other(won)] };
			sayF(won, pick(words(won).won(s.n)), view, { ...set, reveal: true }, hostOf[won]);
			sayF(other(won), pick(more ? [...words(other(won)).beaten, ...words(other(won)).next(s.n + 1)] : words(other(won)).beaten), view, set, hostOf[won]);
		} else {
			const view: View = { kind: 'drawn' };
			sayF('magma', pick(draw.season), view, { at: 'both', seam: [50, 50] });
			sayF('aqua', pick(s.prized ? draw.prized : draw.bare), view, { at: 'both', seam: [50, 50] });
		}
		if (s.grand === 'both') sayF(first, pick(words(first).shared), { kind: 'grand', side: 'both' }, { ...gold, confetti: false, party: 'both' }, 'both');
		else if (s.grand) sayF(s.grand, pick(words(s.grand).grand), { kind: 'grand', side: s.grand }, { ...gold, at: `${hostOf[s.grand]}-won`, confetti: false, party: s.grand }, hostOf[s.grand]);
		const mine: Stage = { at: hostOf[ours], seam: ALL[ours], confetti: true };
		if (f.prize) say(ours, 'prize', pick(words(ours).prize(prizeText(f.prize))), { kind: 'prize', prizes: [f.prize] }, { set: mine });
		if (f.earlier?.length) say(ours, 'prize', pick(words(ours).missed(list(f.earlier.map(prizeText)))), { kind: 'prize', prizes: f.earlier }, { set: mine });
		pack();
		if (more) sayF(ours, pick(words(ours).restart(s.n + 1)), { kind: 'open', n: s.n + 1, days: daysOf(s) }, { at: 'both', seam: [50, 50], ground: 'blank' });
		else sayF(ours, pick(words(ours).farewell), { kind: 'farewell' }, gold);
		reward();
		signoff();
		return out;
	}

	// A season's first day: the map was just emptied, so there is no night to tell.
	if (r.season?.day === 1) {
		const s = r.season;
		const open: View = { kind: 'open', n: s.n, days: s.totalDays };
		const duo: Stage = { at: 'both', seam: [50, 50], ground: 'blank' };
		say(ours, 'season', pick(words(ours).open(s.n)), open, { set: duo });
		const ten = s.jackpots ?? [];
		if (ten.length) say(them, 'season', pick(words(them).jackpot(named(ten))), { kind: 'ten', zones: ten }, { set: { ...duo, at: hostOf[them] } });
		else say(them, 'season', pick(words(them).rival), open, { set: duo });
		if (s.prized && s.prizeHint)
			say(ours, 'prize', pick(words(ours).prizeTease), { kind: 'tease', species: s.prizeSpecies ?? 0, hint: s.prizeHint }, { set: { ...duo, at: hostOf[ours] } });
		reward();
		pack();
		signoff();
		return out;
	}

	// 1. You: the best thing that happened to you.
	const y = r.you;
	if (y) {
		const w = words(ours);
		const [text, mood]: [string[], Mood] = y.title
			? [w.title(y.title), 'hyped']
			: y.tipped.length
				? [w.tookPart(named(y.tipped)), 'hyped']
				: y.rankDelta > 0
					? [y.rank === 1 ? w.first : w.up, 'hyped']
					: y.rankDelta < 0
						? [w.down, 'shocked']
						: [w.points, 'happy'];
		say(
			ours,
			'you',
			pick(text),
			{ kind: 'you', points: y.points, rank: y.rank, delta: y.rankDelta, note: y.title || (y.tipped.length ? `You took ${list(y.tipped)}` : '') },
			{ mood }
		);
	}

	// 2. The war: the side ahead opens, the other answers. The count is on the screen; the answer adds the zones that moved.
	const { score, flips, share, prevShare, closest } = r.war;
	const lead: Side = lost ? other(lost) : 'magma';
	const behind = other(lead);
	const gap = Math.abs(score.magma - score.aqua);
	const turned = share && prevShare && share[lead] > share[behind] && prevShare[lead] < prevShare[behind];
	const moved: Zoned[] = flips.slice(0, 4).map((x) => ({ text: `${x.name} to ${x.to ? sideWord[x.to] : 'nobody'}`, ...(x.to ? { side: x.to } : {}) }));
	if (flips.length > 4) moved.push({ text: `+${flips.length - 4} more` });
	if (!moved.length && closest) moved.push({ text: `${closest.name} was closest` });
	const count: View = { kind: 'war', score, moved };
	const now = seam(share ?? score);
	const field: Stage = { at: 'both', seam: [share && prevShare ? seam(prevShare) : 50, now] };
	if (!lost) say('magma', 'war', pick(draw.night), count, { mood: 'shocked', set: field });
	else {
		const w = words(lead);
		say(lead, 'war', pick(turned ? w.turned : gap >= 10 ? w.landslide : gap <= 2 ? w.narrow : w.ahead), count, { mood: turned ? 'hyped' : 'smug', set: field });
	}
	const w = words(behind);
	const gone = flips.filter((x) => x.from === behind).map((x) => x.name);
	const taken = flips.filter((x) => x.to === behind).map((x) => x.name);
	const [answer, mood]: [string[], Mood] = !lost
		? [draw.calm, 'smug']
		: gone.length
			? [w.lost(named(gone)), 'shocked']
			: taken.length
				? [w.gained(named(taken)), 'smug']
				: closest
					? [w.close(closest.name), 'salty']
					: [w.behind, 'salty'];
	say(behind, 'war', pick(answer), count, { mood, salty: lost !== null, late: true, set: { ...field, seam: [now, now] } });

	// 3. Somebody to cheer: a first catch of the whole server, new players, else the night's best of your side.
	const { firsts, newcomers, mvp } = r.crowd;
	const best = mvp[ours] ? ours : mvp[them] ? them : null;
	if (firsts.length) {
		const c = firsts[0];
		const mon = c.speciesName || `No. ${c.species}`;
		say(c.side, 'crowd', pick(words(c.side).caught(c.name, mon)), { kind: 'first', who: c.name, species: c.species, name: mon }, { mood: 'hyped' });
	} else if (newcomers.length) {
		const { side } = newcomers[0];
		const who = list(newcomers.map((n) => n.name));
		say(side, 'crowd', pick(words(side).hello(who)), { kind: 'hello', who, ...(newcomers.every((n) => n.side === side) ? { side } : {}) });
	} else if (best) say(best, 'crowd', pick(words(best).mvp(mvp[best]!.name)), { kind: 'mvp', who: mvp[best]!.name, points: mvp[best]!.points ?? 0 });

	// 4. One thing to do today, with its map.
	const { atRisk, needYou } = r.forecast;
	const todo = needYou[0] ?? atRisk[0];
	if (todo) {
		const text = needYou[0] ? words(ours).attack(todo.name) : words(ours).defend(todo.name);
		say(ours, 'forecast', pick(text), { kind: 'zone', name: todo.name, share: { magma: todo.share, aqua: 1 - todo.share } }, { href: `/turf/${todo.id}`, mood: needYou[0] ? 'hyped' : 'shocked' });
	}

	// 5. The reward, and a Grand Champion's pack still to pick.
	reward();
	pack();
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
export type Mood = 'happy' | 'hyped' | 'smug' | 'salty' | 'shocked' | 'cheer';

/** Milliseconds per typing tick (two characters) in each mood: hyped and shocked rush, smug and salty drawl. */
export const moodCadence: Record<Mood, number> = { hyped: 19, shocked: 16, happy: 25, smug: 31, salty: 35, cheer: 19 };

/** Facial expression for either host on a given line — both the speaker and the reacting co-host. */
export function moodOf(line: Omit<Said, 'view' | 'set'>, host: Host): Mood {
	if (line.both || line.cheer === 'both' || line.cheer === host) return 'cheer';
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

// Ordered patterns for rich formatting in daily report bubbles; concatenating all tokens reproduces
// the exact original text with zero HTML injection.
/** The games' own songs a report plays (the same numbers in all three): the TV crew's theme; a finale has the
 * contest results until the winner is out, then the Hall of Fame; a tier-up the Gym Leader victory. */
export const songs = { daily: 453, count: 446, won: 436, tier: 354 };

const FORMAT_RE = new RegExp(
	[
		'(?<up>\\bUp \\d+ to #\\d+)',
		'(?<down>\\bDown \\d+ to #\\d+)',
		'(?<magma>\\bMagma(?: (?:holds )?\\d+%?| red)?)',
		'(?<aqua>\\bAqua(?: \\d+%?| blue)?)',
		'(?<gold>\\bGrand Champion\\b|\\bSeason \\d+\\b|\\bDay \\d+\\b|\\b\\d+ days straight\\b|\\b\\d+× [^.,!?]+|\\bMaster Ball\\b|×10\\b|\\bLv \\d+\\b)',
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
