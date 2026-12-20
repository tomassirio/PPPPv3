// The hosts' lines for the small panels (2026-12-15-host-panels-design.md): every toast, the
// invasion prompt, What now? and the game over page, said by the viewer's side's host in the
// report's voice (Cinder hot-headed, Reef laid back). The news itself comes first and untouched, so
// nothing a card said is lost; the host's tag follows it.
import type { Bubble } from './alerts.ts';
import type { Side } from './api.ts';
import { hostOf, type Host, type Mood } from './report.ts';

/** What a HostCard says: who, in which mood, the topic chip and the line. */
export type HostLine = { host: Host; mood: Mood; chip: string; text: string };

/** Who speaks to the viewer: their side's host; before a run, the news's own side's; else Cinder. */
export const speaker = (mine: Side | null | undefined, fallback?: Side): Host => hostOf[mine ?? fallback ?? 'magma'];

type Kind = Bubble['kind'];
const chip: Record<Kind, string> = {
	flip: 'Turf',
	points: 'Turf',
	dm: 'Chat',
	mention: 'Chat',
	line: 'Chat',
	stain: 'Bloodstain',
	title: 'New title',
	achievement: 'Achievement',
	help: 'Help call',
	mentor: 'Mentor',
	dex: 'Server first',
	gift: 'Gift',
	champion: 'Champion',
	tier: 'Tier up',
	record: 'Record',
	story: 'Team ops'
};
const mood: Record<Kind, Mood> = {
	flip: 'salty',
	points: 'happy',
	dm: 'happy',
	mention: 'happy',
	line: 'happy',
	stain: 'smug',
	title: 'hyped',
	achievement: 'hyped',
	help: 'shocked',
	mentor: 'happy',
	dex: 'hyped',
	gift: 'hyped',
	champion: 'hyped',
	tier: 'hyped',
	record: 'hyped',
	story: 'hyped'
};
// One tag per kind per host, after the news.
const tag: Record<Host, Record<Kind, string>> = {
	cinder: {
		flip: 'We want it back before the tick!',
		points: 'Keep the heat on!',
		dm: 'Go on, answer!',
		mention: 'They want you!',
		line: 'Go on, answer!',
		stain: 'They saw where you fell.',
		title: 'Look at you!',
		achievement: 'Burning bright!',
		help: 'A Rookie needs you, go!',
		mentor: 'Family business!',
		dex: 'Nobody got there first but you!',
		gift: 'Special delivery!',
		champion: 'Champion! Hoenn bows!',
		tier: 'New stone, new shine!',
		record: 'Nobody touches that!',
		story: 'Team Magma on top!'
	},
	reef: {
		flip: "Not cool. Let's surf it back.",
		points: 'Smooth.',
		dm: 'Someone wants a word.',
		mention: 'Your name came up.',
		line: 'Someone wants a word.',
		stain: 'Folks stopped by your spot.',
		title: 'Wears it well.',
		achievement: 'Nice and easy.',
		help: 'A Rookie is stuck. Lend a hand?',
		mentor: 'Good crew.',
		dex: 'First wave, all yours.',
		gift: 'Fresh catch for you.',
		champion: 'Champion. Totally tubular.',
		tier: 'Leveled up. Gnarly.',
		record: 'Top of the wave.',
		story: 'Team Aqua riding high.'
	}
};

/** A sentence ends with a stop: a title with none gets one before the tag. */
const stop = (s: string) => (/[.!?…”"]$/.test(s.trim()) ? s.trim() : `${s.trim()}.`);

/** A toast's line: its news, then the host's tag; small: the card's line under the bubble. Two
 * kinds read better reworded: earnings ("+1.5 points", "Route 104") say where, and a chat line
 * ("CAMI · Team", its text) says who pinged you, its text quoted under it. mine: the viewer's side. */
export function toastLine(
	b: Pick<Bubble, 'kind' | 'title' | 'line' | 'side' | 'chip' | 'mood'>,
	mine: Side | null | undefined
): HostLine & { small: string } {
	const host = speaker(mine, b.side);
	if (b.kind === 'story' && b.chip) {
		return { host, mood: b.mood ?? mood.story, chip: b.chip, text: b.title, small: b.line };
	}
	let news = b.title;
	let small = b.line;
	const pts = b.kind === 'points' && b.line ? /^\+(\S+) points$/.exec(b.title) : null;
	if (pts) [news, small] = [`${pts[1]} points on ${b.line}`, ''];
	const ping = b.kind === 'line' ? /^(.+) · (DM|Team|Everyone|nearby)$/.exec(b.title) : null;
	if (ping) news = ping[2] === 'DM' ? `${ping[1]} sent you a DM` : `${ping[1]} pinged you ${ping[2] === 'nearby' ? 'nearby' : `in ${ping[2]}`}`;
	if (b.kind === 'line' && small && !/^“/.test(small)) small = `“${small}”`;
	return { host, mood: b.mood ?? mood[b.kind], chip: b.chip ?? chip[b.kind], text: `${stop(news)} ${tag[host][b.kind]}`, small };
}

/** A map constant as words: ROUTE_104 → Route 104. */
const mapName = (m: string) => m.replace(/_/g, ' ').toLowerCase().replace(/\b\p{L}/gu, (c) => c.toUpperCase());

/** The invasion prompt: invaded (you answer) or invading (you wait); map: the brain's map constant. */
export function invasionLine(i: { invaded: boolean; who: string; map: string }, mine: Side | null | undefined): HostLine {
	const host = speaker(mine);
	const who = i.who || 'A trainer';
	if (!i.invaded) return { host, mood: 'smug', chip: 'Invasion', text: `Knocking on ${who}'s door… waiting for an answer.` };
	const fight = host === 'cinder' ? 'Fight them off!' : 'Your call, take them on?';
	return { host, mood: 'shocked', chip: 'Invasion', text: `${who} invaded you on ${mapName(i.map)}! ${fight}` };
}

/** A Cable Club invite: who asks you into which room, and how full it is. */
export function inviteLine(i: { from: string; room: string; seats: number; max: number }, mine: Side | null | undefined): HostLine {
	const host = speaker(mine);
	const who = i.from || 'A trainer';
	const seats = i.max > 2 ? ` (${i.seats}/${i.max})` : '';
	return { host, mood: 'hyped', chip: 'Cable Club', text: `${who} invites you to a ${i.room}${seats}! Join, and meet at a Pokémon Center's 2F.` };
}

/** What now?: the brain's next story step, said by the host; stuck: it has been a while. */
export function whatNowLine(w: { text: string; stuck: boolean } | null, mine: Side | null | undefined): HostLine {
	const host = speaker(mine);
	if (!w) return { host, mood: 'happy', chip: 'What now?', text: 'Play a little and I will tell you where to head next.' };
	const lead = w.stuck ? (host === 'cinder' ? 'Been a while! ' : 'No rush. ') : '';
	return { host, mood: w.stuck ? 'smug' : 'happy', chip: 'What now?', text: `${lead}${w.text}` };
}

/** The game over page: how far the run got, and the host's farewell to it. */
export function gameOverLine(far: { badges: number; dexOwned: number } | undefined, fallen: number, mine: Side | null | undefined): HostLine {
	const host = speaker(mine);
	const lost = fallen === 1 ? '1 Pokémon fell' : `${fallen} Pokémon fell`;
	const got = far ? ` ${far.badges} badge${far.badges === 1 ? '' : 's'}, ${far.dexOwned} caught.` : '';
	const bye = host === 'cinder' ? 'That one hurt. Up again!' : 'Rough wave. Paddle back out.';
	return { host, mood: 'shocked', chip: 'Game over', text: `That's the run: ${lost}.${got} ${bye}` };
}
