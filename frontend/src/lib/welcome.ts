// The welcome (2026-12-15-welcome-design.md): Cinder (Magma) and Reef (Aqua) greet a new Pib, ask
// about the tour, then tell the season from the brain's numbers. The Pib's side's host leads, the
// other teases. Pure, so node --test reaches every line.
import type { Game, Mode, Rules, Side, Team, Turf } from './api.ts';
import { gameName, sideName } from './names.ts';
import { hostOf, SIGNOFFS, type Host, type Mood } from './report.ts';
import { shortDate } from './turf.ts';

/** One line of a scene. panel: what the stage shows between the hosts (the side's emblem, the season's numbers). */
export type Line = { host: Host; mood: Mood; text: string; both?: boolean; panel: 'hello' | 'season' };

const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');
const word: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
const DAY = 86_400_000;

/** The nightly count's time as said aloud: "midnight, Buenos Aires time", "21:00, Amsterdam time". */
export function tickText(tick: string, tz: string): string {
	const city = tz.split('/').at(-1)?.replaceAll('_', ' ');
	return `${tick === '00:00' ? 'midnight' : tick}${city ? `, ${city} time` : ''}`;
}

/** The greeting; its last line asks about the tour (the scene shows Show me / Skip under it). again:
 * Settings' "Show the tour again", a shorter hello for someone who has met them. */
export function welcomeLines(side: Side, game: Game, handle: string, again = false): Line[] {
	const lead = hostOf[side];
	const tease = hostOf[other(side)];
	const say = (host: Host, mood: Mood, text: string): Line => ({ host, mood, text, panel: 'hello' });
	const name = handle ? `, ${handle}` : '';
	if (again) {
		return [
			say(lead, 'happy', `Back for another look${name}? Sure thing.`),
			say(tease, 'smug', 'We never get tired of this part.'),
			say(lead, 'happy', 'Want the quick tour again?')
		];
	}
	const intro: Record<Side, [string, string]> = {
		magma: ["I'm Cinder, and I call the war for Team Magma.", "And I'm Reef, Team Aqua. The calm one. The right one."],
		aqua: ["I'm Reef, and I call the war for Team Aqua.", "And I'm Cinder, Team Magma. The loud one. The winning one."]
	};
	return [
		say(lead, 'hyped', `Welcome to PPPPv3${name}!`),
		say(lead, 'happy', intro[side][0]),
		say(tease, 'smug', intro[side][1]),
		say(
			lead,
			'happy',
			`You're ${sideName[side]} now. Your ${gameName[game]} runs on a real Game Boy in our server, and everything you do in it pushes ${word[side]} across Hoenn.`
		),
		say(tease, 'smug', side === 'magma' ? "Pushes. Sure. The sea has opinions about that." : 'Cute. Land is where wars get won.'),
		say(lead, 'happy', 'Want a quick look around first? Six stops, under a minute.')
	];
}

export type SeasonFacts = {
	side: Side;
	mode: Mode | '';
	now: number;
	turf: Pick<Turf, 'season' | 'held' | 'share' | 'zones'> | null;
	team: Pick<Team, 'roster' | 'handicap'> | null;
	rules: Pick<Rules, 'points' | 'tick' | 'tz' | 'seasonTicks'> | null;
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
	const say = (host: Host, mood: Mood, text: string) => out.push({ host, mood, text, panel: 'season' });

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
			say(lead, 'happy', "Right now nobody holds a single zone. The map is wide open: the first catches claim it.");
			say(tease, 'smug', `Wide open for ${word[them]}, you mean.`);
		} else if (ours > theirs) {
			say(lead, 'smug', `${word[side]} holds ${ours} zone${ours === 1 ? '' : 's'}, ${pct(side)}% of the map. ${word[them]} has ${theirs}.`);
			say(tease, 'salty', 'For now. Leads melt overnight.');
		} else if (ours < theirs) {
			say(tease, 'smug', `${word[them]} holds ${theirs} zone${theirs === 1 ? '' : 's'}, ${pct(them)}% of the map. ${word[side]} has ${ours}.`);
			say(lead, 'salty', "That's why you're here. We take it back one catch at a time.");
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

	const first = f.whatNow ? `First up: ${f.whatNow}` : 'First up: play! What now? under your screen always knows your next story step.';
	say(lead, 'happy', first);
	if (f.rules) {
		const p = f.rules.points;
		say(tease, 'happy', `Then every catch is +${p.catch} and every trainer +${p.trainer} for ${word[side]}, in the zone you stand in.`);
	}
	if (f.mode === 'rookie') say(lead, 'happy', 'Stuck? Help me, next to What now?, asks your side to point the way on your screen.');

	const [a, b] = SIGNOFFS[0];
	out.push({ host: lead, mood: 'hyped', text: `${a} ${b}`, both: true, panel: 'season' });
	return out;
}
