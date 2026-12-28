// The welcome (2026-12-15-welcome-design.md): Cinder (Magma) and Reef (Aqua) greet a new Pib, ask
// about the tour, then tell the season from the brain's numbers. The Pib's side's host leads, the
// other teases. Pure, so node --test reaches every line.
import type { Game, Mode, Rules, Side, Team, Turf } from './api.ts';
import { gameName, sideName } from './names.ts';
import { ALL, formatLine, hostName, hostOf, seam, SIGNOFFS, type Host, type Mood, type ShowLine, type Stage, type Token, type TokenKind, type View } from './report.ts';
import { shortDate } from './turf.ts';

/** One line of the show (HostShow). react: the other host's face meanwhile. */
export type Line = Omit<ShowLine, 'view'> & { mood: Mood; react?: Mood; view: View };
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

/** Each cartridge as this app cares about it: the legendary on its box, the team its story makes the
 * villain (both in Emerald), and what only it has. */
export const cartridge: Record<Game, { mascot: string; villain: Side | 'both'; extra: string }> = {
	ruby: { mascot: 'Groudon', villain: 'magma', extra: 'the Battle Tower after the League' },
	sapphire: { mascot: 'Kyogre', villain: 'aqua', extra: 'the Battle Tower after the League' },
	emerald: { mascot: 'Rayquaza', villain: 'both', extra: 'the whole Battle Frontier after the League' }
};

/** The nightly count's time as said aloud: "midnight, Buenos Aires time", "21:00, Amsterdam time". */
export function tickText(tick: string, tz: string): string {
	const city = tz.split('/').at(-1)?.replaceAll('_', ' ');
	return `${tick === '00:00' ? 'midnight' : tick}${city ? `, ${city} time` : ''}`;
}

/** The game line and the other host's comeback: the box legendary and the story's villain, which is
 * the other side in Ruby (Magma) and Sapphire (Aqua), and both in Emerald. */
function gameLines(side: Side, game: Game): [string, string] {
	const c = cartridge[game];
	const g = gameName[game];
	const boss: Record<Side, string> = { magma: 'Maxie', aqua: 'Archie' };
	if (c.villain === 'both') {
		return [
			`Your ${g} has ${c.mascot} on the box and ${c.extra}. In its story both teams are the villains — so you're our wildcard: keep ${boss[side]} and ${boss[other(side)]} in check while claiming Hoenn's turf for ${word[side]}!`,
			side === 'magma'
				? 'A rogue operative who still picked the side that sweats through every hoodie. Bold move, honestly.'
				: 'A rogue operative who still picked the side that smells like sea salt and victory. Bold move, honestly.'
		];
	}
	if (c.villain === side) {
		return [
			`Your ${g} has ${c.mascot} on the box, and its story calls Team ${word[side]} the villains. Out here, we're the heroes!`,
			'Pretty sure the cartridge nailed it on the first try, if you ask me.'
		];
	}
	return [
		`Your ${g} has ${c.mascot} on the box, and its story calls Team ${word[other(side)]} the villains — right where they belong! You're fighting alongside ${boss[side]} and Team ${word[side]}!`,
		'Rude. Historically accurate, sure, but still rude.'
	];
}

const card = (big: string, tags: { text: string; side?: Side }[] = [], img?: string): View => ({ kind: 'card', big, tags, img });
const modeName: Record<Mode, [string, string]> = { rookie: ['Rookie', 'Guided'], experienced: ['Experienced', 'Standard'], nuzlocke: ['Nuzlocke', '×1.6 turf'] };

/** The mode line and the other host's comeback, from modes.ts and the Nuzlocke rules the game enforces. */
function modeLines(mode: Mode | ''): [Mood, string, Mood, string] | null {
	if (mode === 'rookie')
		return [
			'happy',
			'Rookie mode — love to see it! What now? opens by itself when you are stuck, battle advice shows beside the screen, and Help me asks your side for a hand.',
			'happy',
			'Plus a teammate can pick you as their pupil and send you gifts. Every Champion started as a rookie!'
		];
	if (mode === 'experienced')
		return [
			'smug',
			'Experienced mode — no training wheels! Just you and the game. What now? waits in the menu if you ever want it.',
			'happy',
			'You can mentor a Rookie on your side too. Beat the Champion and your turf counts ×1.2 from then on!'
		];
	if (mode === 'nuzlocke')
		return [
			'shocked',
			'USOABDNTT?! Now THAT is brave! Only the first wild Pokémon in each area can be caught, every one gets a nickname, and one that faints is gone for good.',
			'smug',
			'No Pokémon left anywhere and the run is over. High stakes, big glory — your turf and Points count ×1.6 for the pain!'
		];
	return null;
}

/** The greeting, tailored to side, cartridge and mode; its last line asks about the tour (the scene
 * shows Show me / Skip under it). stops: how many the tour has. again: Settings' "Show the tour
 * again", a shorter hello for someone who has met them. */
export function welcomeLines(side: Side, game: Game, mode: Mode | '', handle: string, stops: number, again = false): Line[] {
	const lead = hostOf[side];
	const tease = hostOf[other(side)];
	const say = (host: Host, mood: Mood, text: string, react: Mood, view: View, set: Draft['set'] = { at: host }): Draft => ({ host, mood, react, text, view, set });
	const name = handle ? `, ${handle}` : '';
	const ask = say(lead, 'hyped', `Want a quick look around first? ${stops} stops, under a minute — we'll show you the whole setup!`, 'happy', card('The tour', [{ text: `${stops} stops` }]), { at: 'both', ground: 'blank' });
	if (again) {
		const back = card('Welcome back', handle ? [{ text: handle, side }] : []);
		return stage([
			say(lead, 'hyped', `Back for another look${name}? You got it — mic's hot and we're rolling!`, 'happy', back, { at: 'both' }),
			say(tease, 'smug', 'Honestly, we never get tired of showing off the studio.', 'happy', back, { at: 'both' }),
			ask
		]);
	}
	const opener =
		side === 'magma'
			? `Welcome to PPPPv3${name}! Grab your bag — Hoenn's turf war just got a whole lot hotter!`
			: `Welcome to PPPPv3${name}! Wax your board — Hoenn's turf war just caught a fresh wave!`;
	const intro: Record<Side, [string, string]> = {
		magma: [
			"I'm Cinder, Team Magma's hype caster! When the map turns red, you'll hear me cheering from Mt. Chimney.",
			"And I'm Reef, Team Aqua. The cool head on the desk — somebody has to keep the studio from catching fire."
		],
		aqua: [
			"I'm Reef, Team Aqua's voice on the waves! Kick back — I'll keep you riding high across Hoenn.",
			"And I'm Cinder, Team Magma! The loud one, the bold one, and the one calling the winning side."
		]
	};
	const [g1, g2] = gameLines(side, game);
	const me = (s: Side): View => card(hostName[hostOf[s]], [{ text: `Team ${word[s]}`, side: s }]);
	const box: View = card(gameName[game], [{ text: cartridge[game].mascot, side: game === 'ruby' ? 'magma' : game === 'sapphire' ? 'aqua' : undefined }], `/cartridges/${game}.png`);
	const out = [
		say(lead, 'hyped', opener, 'hyped', { kind: 'hello', who: handle || 'Welcome', side }, { at: 'both', confetti: true }),
		say(lead, 'happy', intro[side][0], 'smug', me(side)),
		say(tease, 'smug', intro[side][1], 'salty', me(other(side))),
		say(
			lead,
			'happy',
			`You're ${sideName[side]} now! Your adventure runs live on a real Game Boy at our server in Gouda HQ, the cheese land — and every step from Littleroot on pushes ${word[side]} across Hoenn.`,
			'smug',
			card(word[side], [], `/ui/${side}-emblem.svg`),
			{ at: `${lead}-won`, cut: ALL[side][1], confetti: true }
		),
		say(lead, 'hyped', g1, 'smug', box, { at: 'both' }),
		say(tease, 'smug', g2, 'salty', box, { at: 'both' })
	];
	const m = modeLines(mode);
	if (m && mode) {
		const how = card(modeName[mode][0], [{ text: modeName[mode][1] }], `/modes/${mode}.webp`);
		out.push(say(lead, m[0], m[1], m[2] === 'smug' ? 'shocked' : 'happy', how, { at: 'both' }), say(tease, m[2], m[3], 'happy', how, { at: 'both' }));
	}
	return stage([...out, ask]);
}

export type SeasonFacts = {
	side: Side;
	mode: Mode | '';
	now: number;
	turf: Pick<Turf, 'season' | 'held' | 'share' | 'zones'> | null;
	team: Pick<Team, 'roster' | 'handicap'> | null;
	rules: Pick<Rules, 'points' | 'tick' | 'tz' | 'seasonTicks' | 'home' | 'modes'> | null;
	/** The What now? step, when the brain has said it. */
	whatNow: string | null;
	/** Skipped the tour: they say where it waits. */
	skipped: boolean;
};

/** The season told from the brain's numbers: which season and how long it runs, where the sides
 * stand, the Pib's team, what to do first, the sign-off. A fact the brain did not send is left out. */
export function seasonLines(f: SeasonFacts): Line[] {
	const { side } = f;
	const them = other(side);
	const lead = hostOf[side];
	const tease = hostOf[them];
	const out: Draft[] = [];
	const say = (host: Host, mood: Mood, text: string, react: Mood, view: View, set: Draft['set'] = { at: host }) => out.push({ host, mood, react, text, view, set });

	if (f.skipped) say(lead, 'happy', 'No problem. The tour waits in Settings whenever you want it.', 'happy', card('The tour', [{ text: 'Settings' }]));

	const s = f.turf?.season;
	if (s) {
		const from = Date.parse(s.from);
		const to = Date.parse(s.to);
		const open: Draft['set'] = { at: 'both', ground: 'blank' };
		if (from > f.now) say(lead, 'hyped', `Season ${s.n} opens ${shortDate(s.from)}. Every point you earn before then still counts for the map.`, 'happy', card(`Season ${s.n}`, [{ text: shortDate(s.from) }]), open);
		else {
			const days = Math.floor((to - f.now) / DAY); // as the season banner counts them
			const left = days > 1 ? `${days} days left` : days === 1 ? 'one day left' : 'its last hours';
			say(lead, 'hyped', `This is Season ${s.n}. It runs until ${shortDate(s.to)}: ${left}.`, 'happy', card(`Season ${s.n}`, [{ text: left }]), open);
		}
		if (f.rules?.seasonTicks) {
			say(tease, 'happy', `Every night at ${tickText(f.rules.tick, f.rules.tz)} the map is counted. Whoever holds more of Hoenn at the last count takes the season.`, 'happy', card(f.rules.tick === '00:00' ? 'Midnight' : f.rules.tick, [{ text: 'Every night' }]));
		}
	} else if (f.turf) {
		say(lead, 'hyped', 'Every night the map is counted, and the side holding more of Hoenn on Sunday wins the week.', 'happy', card('Sunday', [{ text: 'Every week' }]), { at: 'both', ground: 'blank' });
	}

	if (f.turf) {
		const ours = f.turf.held[side];
		const theirs = f.turf.held[them];
		const war: View = { kind: 'war', score: f.turf.held, moved: [] };
		const field: Draft['set'] = { at: 'both', cut: seam(f.turf.share) };
		const pct = (x: Side) => Math.round(f.turf!.share[x] * 100);
		if (ours + theirs === 0) {
			say(lead, 'happy', "Right now nobody holds a single zone. The map is wide open: the first catches claim it.", 'smug', war, field);
			say(tease, 'smug', `Wide open for ${word[them]}, you mean.`, 'salty', war, field);
		} else if (ours > theirs) {
			say(lead, 'smug', `${word[side]} holds ${ours} zone${ours === 1 ? '' : 's'}, ${pct(side)}% of the map. ${word[them]} has ${theirs}.`, 'salty', war, field);
			say(tease, 'salty', 'For now. Leads melt overnight.', 'smug', war, field);
		} else if (ours < theirs) {
			say(tease, 'smug', `${word[them]} holds ${theirs} zone${theirs === 1 ? '' : 's'}, ${pct(them)}% of the map. ${word[side]} has ${ours}.`, 'salty', war, field);
			say(lead, 'salty', "That's why you're here. We take it back one catch at a time.", 'smug', war, field);
		} else {
			say(lead, 'shocked', `Dead even: ${ours} zone${ours === 1 ? '' : 's'} each. You could be the one who tips it.`, 'happy', war, field);
		}
	}

	const roster = f.team?.roster.length ?? 0;
	if (f.team && roster) {
		const h = f.team.handicap[side];
		const bonus = h > 1.005 ? ` Your side is the smaller one, so your points count ×${h.toFixed(2)} until it evens out.` : '';
		say(lead, 'happy', `${roster} Pib${roster === 1 ? ' plays' : 's play'} for ${word[side]} so far.${bonus}`, 'happy', card(`${roster} Pib${roster === 1 ? '' : 's'}`, [{ text: `Team ${word[side]}`, side }, ...(bonus ? [{ text: `×${h.toFixed(2)}` }] : [])]));
	}

	const first = card('First up', [{ text: f.mode !== 'nuzlocke' && f.whatNow ? 'What now?' : 'Play!' }]);
	if (f.mode === 'nuzlocke') {
		say(lead, 'happy', 'First up: play! Guard your squad, plan every route, and make every encounter count.', 'happy', first);
	} else {
		const menu = f.mode === 'rookie' ? 'under your screen' : 'in your menu';
		say(lead, 'happy', f.whatNow ? `First up: ${f.whatNow}` : `First up: play! What now? ${menu} always knows your next story step.`, 'happy', first);
	}
	if (f.rules) {
		const p = f.rules.points;
		const home = f.rules.home[side];
		const ground = side === 'magma' ? 'on land' : 'at sea';
		const homeText = home > 1 ? ` On home ground, ${ground}, it counts ×${home}.` : '';
		say(tease, 'happy', `Then every catch is +${p.catch} and every trainer +${p.trainer} for ${word[side]}, in the zone you stand in.${homeText}`, 'happy', { kind: 'pair', two: [[`+${p.catch}`, 'a catch'], [`+${p.trainer}`, 'a trainer']] });
	}
	const rate = f.mode ? f.rules?.modes[f.mode] : undefined;
	if (f.mode === 'rookie')
		say(lead, 'happy', `${rate && rate < 1 ? `As a Rookie your turf counts ×${rate} while you learn. ` : ''}Stuck? Help me, next to What now?, asks your side to point the way on your screen.`, 'happy', card('Help me', rate && rate !== 1 ? [{ text: `×${rate} turf` }] : []));
	else if (f.mode === 'nuzlocke')
		say(lead, 'shocked', `${rate ? `USOABDNTT turf counts ×${rate}. ` : ''}Your Graveyard and every area's encounter are on the Nuzlocke page.`, 'smug', card('Graveyard', rate ? [{ text: `×${rate} turf` }] : []));

	const [a, b] = SIGNOFFS[0];
	out.push({ host: lead, mood: 'hyped', text: `${a} ${b}`, both: true, duet: [a, b], view: { kind: 'phrase', duet: [a, b] }, set: { at: 'both' } });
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
