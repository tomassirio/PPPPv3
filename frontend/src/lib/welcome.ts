// The welcome (2026-12-15-welcome-design.md): Cinder (Magma) and Reef (Aqua) greet a new Pib, ask
// about the tour, then tell the season from the brain's numbers. The Pib's side's host leads, the
// other teases. Pure, so node --test reaches every line.
import type { Game, Mode, Rules, Side, Team, Turf } from './api.ts';
import { gameName, sideName } from './names.ts';
import { formatLine, hostOf, SIGNOFFS, type Host, type Mood, type Token, type TokenKind } from './report.ts';
import { shortDate } from './turf.ts';

/** One line of a scene. react: the other host's face meanwhile. panel: what the stage shows between
 * the hosts (the side's emblem, the season's numbers). */
export type Line = { host: Host; mood: Mood; react?: Mood; text: string; both?: boolean; duet?: [string, string]; panel: 'hello' | 'season' };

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
 * the Pib's own side in Ruby (Magma) and Sapphire (Aqua), and both in Emerald. */
function gameLines(side: Side, game: Game): [string, string] {
	const c = cartridge[game];
	const g = gameName[game];
	if (c.villain === 'both') {
		return [
			`Your ${g} has ${c.mascot} on the box and ${c.extra}. In its story both teams are the villains; here you picked ${word[side]}.`,
			side === 'magma' ? 'Picked the side that sweats a lot. Bold.' : 'Picked the side that smells of seaweed. Bold.'
		];
	}
	if (c.villain === side) {
		return [
			`Your ${g} has ${c.mascot} on the box, and its story calls Team ${word[side]} the villains. Out here, we're the heroes.`,
			'The game had it right, if you ask me.'
		];
	}
	return [`Your ${g} has ${c.mascot} on the box, and its story calls Team ${word[other(side)]} the villains.`, 'Rude. Accurate, but rude.'];
}

/** The mode line and the other host's comeback, from modes.ts and the Nuzlocke rules the game enforces. */
function modeLines(mode: Mode | ''): [Mood, string, Mood, string] | null {
	if (mode === 'rookie')
		return [
			'happy',
			'Rookie mode: What now? opens by itself when you are stuck, battle advice shows beside the screen, and Help me asks your side for a hand.',
			'happy',
			'And a teammate can pick you as their pupil and send you gifts. We were all rookies once.'
		];
	if (mode === 'experienced')
		return [
			'smug',
			'Experienced: just the game. What now? and battle advice wait in the menu if you ever want them.',
			'happy',
			'And you can mentor a Rookie on your side. Beat the Champion and your turf counts ×1.2 from then on.'
		];
	if (mode === 'nuzlocke')
		return [
			'shocked',
			'Never Taxi. Brave. Only the first wild Pokémon in each area can be caught, every one gets a nickname, and one that faints is gone for good.',
			'smug',
			'No Pokémon left anywhere and the run is over. Your turf and Points count ×1.6 for the pain.'
		];
	return null;
}

/** The greeting, tailored to side, cartridge and mode; its last line asks about the tour (the scene
 * shows Show me / Skip under it). stops: how many the tour has. again: Settings' "Show the tour
 * again", a shorter hello for someone who has met them. */
export function welcomeLines(side: Side, game: Game, mode: Mode | '', handle: string, stops: number, again = false): Line[] {
	const lead = hostOf[side];
	const tease = hostOf[other(side)];
	const say = (host: Host, mood: Mood, text: string, react: Mood = 'happy'): Line => ({ host, mood, react, text, panel: 'hello' });
	const name = handle ? `, ${handle}` : '';
	const ask = say(lead, 'happy', `Want a quick look around first? ${stops} stops, under a minute.`);
	if (again) return [say(lead, 'happy', `Back for another look${name}? Sure thing.`), say(tease, 'smug', 'We never get tired of this part.'), ask];
	const intro: Record<Side, [string, string]> = {
		magma: ["I'm Cinder, and I call the war for Team Magma.", "And I'm Reef, Team Aqua. The calm one. The right one."],
		aqua: ["I'm Reef, and I call the war for Team Aqua.", "And I'm Cinder, Team Magma. The loud one. The winning one."]
	};
	const [g1, g2] = gameLines(side, game);
	const out = [
		say(lead, 'hyped', `Welcome to PPPPv3${name}!`, 'happy'),
		say(lead, 'happy', intro[side][0], 'smug'),
		say(tease, 'smug', intro[side][1], 'salty'),
		say(lead, 'happy', `You're ${sideName[side]} now. It runs on a real Game Boy in our server, and everything you do from Littleroot on pushes ${word[side]} across Hoenn.`, 'smug'),
		say(lead, 'hyped', g1, 'smug'),
		say(tease, 'smug', g2, 'salty')
	];
	const m = modeLines(mode);
	if (m) out.push(say(lead, m[0], m[1], m[2] === 'smug' ? 'shocked' : 'happy'), say(tease, m[2], m[3], 'happy'));
	return [...out, ask];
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
	const out: Line[] = [];
	const say = (host: Host, mood: Mood, text: string, react: Mood = 'happy') => out.push({ host, mood, react, text, panel: 'season' });

	if (f.skipped) say(lead, 'happy', 'No problem. The tour waits in Settings whenever you want it.');

	const s = f.turf?.season;
	if (s) {
		const from = Date.parse(s.from);
		const to = Date.parse(s.to);
		if (from > f.now) say(lead, 'hyped', `Season ${s.n} opens ${shortDate(s.from)}. Every point you earn before then still counts for the map.`);
		else {
			const days = Math.floor((to - f.now) / DAY); // as the season banner counts them
			const left = days > 1 ? `${days} days left` : days === 1 ? 'one day left' : 'its last hours';
			say(lead, 'hyped', `This is Season ${s.n}. It runs until ${shortDate(s.to)}: ${left}.`);
		}
		if (f.rules?.seasonTicks) {
			say(tease, 'happy', `Every night at ${tickText(f.rules.tick, f.rules.tz)} the map is counted. Whoever holds more of Hoenn at the last count takes the season.`);
		}
	} else if (f.turf) {
		say(lead, 'hyped', 'Every night the map is counted, and the side holding more of Hoenn on Sunday wins the week.');
	}

	if (f.turf) {
		const ours = f.turf.held[side];
		const theirs = f.turf.held[them];
		const pct = (x: Side) => Math.round(f.turf!.share[x] * 100);
		if (ours + theirs === 0) {
			say(lead, 'happy', "Right now nobody holds a single zone. The map is wide open: the first catches claim it.", 'smug');
			say(tease, 'smug', `Wide open for ${word[them]}, you mean.`, 'salty');
		} else if (ours > theirs) {
			say(lead, 'smug', `${word[side]} holds ${ours} zone${ours === 1 ? '' : 's'}, ${pct(side)}% of the map. ${word[them]} has ${theirs}.`, 'salty');
			say(tease, 'salty', 'For now. Leads melt overnight.', 'smug');
		} else if (ours < theirs) {
			say(tease, 'smug', `${word[them]} holds ${theirs} zone${theirs === 1 ? '' : 's'}, ${pct(them)}% of the map. ${word[side]} has ${ours}.`, 'salty');
			say(lead, 'salty', "That's why you're here. We take it back one catch at a time.", 'smug');
		} else {
			say(lead, 'shocked', `Dead even: ${ours} zone${ours === 1 ? '' : 's'} each. You could be the one who tips it.`);
		}
	}

	const roster = f.team?.roster.length ?? 0;
	if (f.team && roster) {
		const h = f.team.handicap[side];
		const bonus = h > 1.005 ? ` Your side is the smaller one, so your points count ×${h.toFixed(2)} until it evens out.` : '';
		say(lead, 'happy', `${roster} Pib${roster === 1 ? ' plays' : 's play'} for ${word[side]} so far.${bonus}`);
	}

	const menu = f.mode === 'rookie' ? 'under your screen' : 'in your menu';
	say(lead, 'happy', f.whatNow ? `First up: ${f.whatNow}` : `First up: play! What now? ${menu} always knows your next story step.`);
	if (f.rules) {
		const p = f.rules.points;
		const home = f.rules.home[side];
		const ground = side === 'magma' ? 'on land' : 'at sea';
		const homeText = home > 1 ? ` On home ground, ${ground}, it counts ×${home}.` : '';
		say(tease, 'happy', `Then every catch is +${p.catch} and every trainer +${p.trainer} for ${word[side]}, in the zone you stand in.${homeText}`);
	}
	const rate = f.mode ? f.rules?.modes[f.mode] : undefined;
	if (f.mode === 'rookie')
		say(lead, 'happy', `${rate && rate < 1 ? `As a Rookie your turf counts ×${rate} while you learn. ` : ''}Stuck? Help me, next to What now?, asks your side to point the way on your screen.`);
	else if (f.mode === 'nuzlocke')
		say(lead, 'shocked', `${rate ? `Never Taxi turf counts ×${rate}. ` : ''}Your Graveyard and every area's encounter are on the Nuzlocke page.`, 'smug');

	const [a, b] = SIGNOFFS[0];
	out.push({ host: lead, mood: 'hyped', text: `${a} ${b}`, both: true, duet: [a, b], panel: 'season' });
	return out;
}

/** Each host's face on a line: the speaker in the line's mood, the other in its reaction; together, hyped. */
export const faceOf = (l: Line, h: Host): Mood => (l.both ? 'hyped' : h === l.host ? l.mood : (l.react ?? 'happy'));

// The welcome's chips on top of the report's: the cartridges and their legendaries in their colours,
// modes and places in gold, rates and points as numbers.
const WELCOME_RE = /(?<magma>\b(?:Ruby|Groudon)\b)|(?<aqua>\b(?:Sapphire|Kyogre)\b)|(?<gold>\b(?:Emerald|Rayquaza|Rookie|Experienced|Never Taxi|Battle Frontier|Battle Tower|Littleroot|PPPPv3)\b)|(?<num>×\d+(?:\.\d+)?|\+\d+\b|\b\d+ (?:days|stops|Pibs?)\b)/g;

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
