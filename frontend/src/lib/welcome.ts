// The welcome (2026-12-15-welcome-design.md): Cinder (Magma) and Reef (Aqua) greet a new Pib and ask about the
// tour; after it (or at once, without it) they tell the season and today from the brain's numbers. The Pib's side's host leads, the
// other teases. Pure, so node --test reaches every line.
import type { Game, Mode, Report, Reward, Side, Turf } from './api.ts';
import { gameName, sideName } from './names.ts';
import { ALL, formatLine, grantText, hostName, hostOf, lines, moodOf, seam, type Host, type Mood, type ShowLine, type Stage, type Token, type TokenKind, type View } from './report.ts';
import { shortDate } from './turf.ts';

/** One line of the show (HostShow). react: the other host's face meanwhile. */
export type Line = Omit<ShowLine, 'view'> & { mood: Mood; react?: Mood; view: View };
/** How a show ended: its last button, the other one, or skipped before that. */
export type Answer = 'end' | 'other' | 'skip';
/** A line before the ground is known: cut is where the seam ends up; by itself, all the ground is the lone speaker's. */
type Draft = Omit<Line, 'set'> & { set: Omit<Stage, 'seam'> & { cut?: number } };

/** Each line's ground tears on from the one before. */
function stage(drafts: Draft[]): Line[] {
	let from = 50;
	return drafts.map(({ set: { cut, ...set }, ...l }) => {
		const to = cut ?? (set.at === 'cinder' ? ALL.magma[1] : set.at === 'reef' ? ALL.aqua[1] : 50);
		const at: [number, number] = [from, to];
		from = to;
		return { ...l, set: { ...set, seam: at } };
	});
}

const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');
const word: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
const DAY = 86_400_000;

const card = (big: string, tags: { text: string; side?: Side }[] = [], img?: string): View => ({ kind: 'card', big, tags, img });

/** The mode in one line: its name, what it does and its rate. */
const modeLine: Record<Mode, { mood: Mood; name: string; tag: string; text: string }> = {
	rookie: { mood: 'happy', name: 'Rookie', tag: 'Guided', text: 'Rookie mode, love to see it! Stuck? What now? opens by itself, and Help me asks your side for a hand.' },
	experienced: { mood: 'smug', name: 'Experienced', tag: 'Standard', text: 'Experienced mode: no training wheels, just you and the game!' },
	nuzlocke: { mood: 'shocked', name: 'Nuzlocke', tag: '×1.6 turf', text: 'USOABDNTT?! One catch per area, all with nicknames, and one that faints is gone for good.' }
};

export type WelcomeFacts = {
	side: Side;
	game: Game;
	mode: Mode | '';
	handle: string;
	now: number;
	/** How many stops the tour has. */
	stops: number;
	turf: Pick<Turf, 'season' | 'held' | 'share'> | null;
	/** The What now? step, when the brain has said it. */
	whatNow: string | null;
	/** Today's reward, when this show pays it. */
	reward: Reward | null;
	/** The report that closes a season, when this show takes its place: the season's end is told here. */
	closed: Report | null;
	/** Settings' "Show the tour again": a shorter hello for someone who has met them. */
	again: boolean;
};

/** A report the welcome takes the place of: its reward is still to claim.
 * ponytail: a pack to pick waits in Today's report and the next daily one; pick it here if a new game often has one. */
export const folds = (r: Pick<Report, 'reward'> | null): boolean => !!r && !r.reward.claimed;

/** The views of a season's end: HostScene plays the finale's songs on them. */
export const closing: View['kind'][] = ['over', 'won', 'drawn', 'grand', 'prize', 'farewell'];

/** The report's own lines for a season's end: who won, your prize. Not its "Season N starts now, the map is empty":
 * the brain tells a season's end to whoever never claimed a report, days into the next one too. */
const seasonEnd = (r: Report): Draft[] =>
	lines(r)
		.filter((l) => closing.includes(l.view.kind))
		.map(({ set: { seam, ...set }, ...l }) => ({ ...l, mood: moodOf(l, l.host), react: moodOf(l, l.host === 'cinder' ? 'reef' : 'cinder'), set: { ...set, cut: seam[1] } }));

const sayer =
	(out: Draft[]) =>
	(host: Host, mood: Mood, text: string, react: Mood, view: View, set: Draft['set'] = { at: host }) =>
		out.push({ host, mood, react, text, view, set });

/** What a new Pib gets first: hello, and the tour question (Show me around / Skip the tour). One short idea a line.
 * byeLines has the rest. */
export function welcomeLines(f: WelcomeFacts): Line[] {
	const { side } = f;
	const them = other(side);
	const lead = hostOf[side];
	const tease = hostOf[them];
	const out: Draft[] = [];
	const say = sayer(out);
	const name = f.handle ? `, ${f.handle}` : '';

	// Hello.
	if (f.again) say(lead, 'hyped', `Back for another look${name}? Mic's hot and we're rolling!`, 'happy', card('Welcome back', f.handle ? [{ text: f.handle, side }] : []), { at: 'both' });
	else {
		say(lead, 'hyped', `Welcome to PPPPv3${name}! I'm ${hostName[lead]}, and you're ${sideName[side]} now!`, 'hyped', { kind: 'hello', who: f.handle || 'Welcome', side }, { at: 'both', confetti: true });
		say(tease, 'smug', `And I'm ${hostName[tease]}, ${sideName[them]}. Every step you take in ${gameName[f.game]} pushes ${word[side]} across Hoenn. We push back!`, 'salty', card(gameName[f.game], [], `/cartridges/${f.game}.png`), { at: 'both' });
		if (f.mode) {
			const m = modeLine[f.mode];
			say(lead, m.mood, m.text, 'happy', card(m.name, [{ text: m.tag }], `/modes/${f.mode}.webp`));
		}
	}

	say(lead, 'hyped', `Want a quick look around first? ${f.stops} stops, under a minute!`, 'happy', card('The tour', [{ text: `${f.stops} stops` }]), { at: 'both', ground: 'blank' });
	return stage(out);
}

/** After the tour, or in its place when they would rather not: how the season stands, today, and goodbye with the two
 * halves of a catchphrase (report.ts SIGNOFFS). A fact the brain did not send is left out. */
export function byeLines(f: WelcomeFacts, toured: boolean, duet: [string, string]): Line[] {
	const { side } = f;
	const them = other(side);
	const lead = hostOf[side];
	const tease = hostOf[them];
	const out: Draft[] = [];
	const say = sayer(out);
	const name = f.handle ? `, ${f.handle}` : '';

	if (toured) say(lead, 'hyped', `That's the tour${name}! One last thing before you go.`, 'happy', card("That's the tour", f.handle ? [{ text: f.handle, side }] : []), { at: 'both', confetti: true });

	// How the last season ended, then the one that is on, and who is ahead.
	if (f.closed?.finale) out.push(...seasonEnd(f.closed));
	if (f.turf) {
		const s = f.turf.season;
		const open: Draft['set'] = { at: 'both', ground: 'blank' };
		if (!s) say(lead, 'hyped', 'Every night the map is counted. The side holding more of Hoenn on Sunday wins the week.', 'happy', card('Sunday', [{ text: 'Every week' }]), open);
		else if (Date.parse(s.from) > f.now) say(lead, 'hyped', `Season ${s.n} opens ${shortDate(s.from)}. What you earn before then still counts.`, 'happy', card(`Season ${s.n}`, [{ text: shortDate(s.from) }]), open);
		else {
			const days = Math.floor((Date.parse(s.to) - f.now) / DAY); // as the season banner counts them
			const left = days > 1 ? `${days} days left` : days === 1 ? 'one day left' : 'its last hours';
			say(lead, 'hyped', `Season ${s.n} is on: ${left}. Whoever holds more of Hoenn at the end takes it.`, 'happy', card(`Season ${s.n}`, [{ text: left }]), open);
		}
		const { held, share } = f.turf;
		const war: View = { kind: 'war', score: held, moved: [] };
		const field: Draft['set'] = { at: 'both', cut: seam(share) };
		if (held.magma + held.aqua === 0) say(tease, 'smug', 'Nobody holds a single zone yet. The map is wide open!', 'happy', war, field);
		else if (held.magma === held.aqua) say(lead, 'shocked', 'Dead even! You could be the one who tips it.', 'happy', war, field);
		else if (held[side] > held[them]) say(lead, 'smug', `${word[side]} is ahead. Help us keep it that way!`, 'salty', war, field);
		else say(tease, 'smug', `${word[them]} is ahead. Good luck catching up!`, 'salty', war, field);
	}

	// Today.
	say(lead, 'happy', `First up: ${f.whatNow ?? 'play! Every catch and every trainer you beat counts.'}`, 'happy', card('Today', [{ text: 'First up' }]));
	if (f.reward) say(lead, 'happy', `And today's reward is yours: ${grantText(f.reward)}! There's one every day.`, 'happy', { kind: 'gift', items: f.reward.bonus ? [f.reward, f.reward.bonus] : [f.reward], day: f.reward.day });

	say(tease, 'happy', `Have a great time out there${name}! Enjoy every step, even the ones against us.`, 'smug', card('Enjoy Hoenn'));
	out.push({ host: lead, mood: 'hyped', text: duet.join(' '), view: { kind: 'phrase', duet }, both: true, duet, set: { at: 'both' } });
	return stage(out);
}

/** Each host's face on a line: the speaker in the line's mood, the other in its reaction; together, hyped. */
export const faceOf = (l: Line, h: Host): Mood => (l.both ? 'hyped' : h === l.host ? l.mood : (l.react ?? 'happy'));

// The welcome's chips on top of the report's: the cartridges and their legendaries in their colours,
// modes and places in gold, rates and points as numbers.
const WELCOME_RE = /(?<magma>\b(?:Ruby|Groudon)\b)|(?<aqua>\b(?:Sapphire|Kyogre)\b)|(?<gold>\b(?:Emerald|Rayquaza|Rookie|Experienced|USOABDNTT|Nuzlocke|Battle Frontier|Battle Tower|Littleroot|Gouda HQ|PPPPv3)\b)|(?<num>×\d+(?:\.\d+)?|\+\d+\b|\b\d+ (?:days|stops|Pibs?)\b)/g;

/** A welcome line as chips: the report's formatting, then the welcome's names and numbers in its plain parts. */
export function formatWelcome(text: string): Token[] {
	return formatLine(text).flatMap((t) => {
		if (t.kind !== 'plain') return [t];
		const out: Token[] = [];
		let pos = 0;
		for (const m of t.text.matchAll(WELCOME_RE)) {
			const at = m.index ?? 0;
			if (at > pos) out.push({ kind: 'plain', text: t.text.slice(pos, at) });
			const g = m.groups!;
			const kind: TokenKind = g.magma ? 'magma' : g.aqua ? 'aqua' : g.gold ? 'gold' : 'num';
			out.push({ kind, text: m[0] });
			pos = at + m[0].length;
		}
		if (pos < t.text.length) out.push({ kind: 'plain', text: t.text.slice(pos) });
		return out;
	});
}
