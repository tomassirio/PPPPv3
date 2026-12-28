// The words of the small panels (2026-12-15-host-panels-design.md): What now? and the game over page,
// said by the viewer's side's host in the report's voice (Cinder hot-headed, Reef laid back), and the
// notices (2026-12-28-notices-design.md), which show the host's face and only the news.
import type { Bubble } from './alerts.ts';
import type { Side } from './api.ts';
import type { icons } from './icons.ts';
import { hostOf, type Host, type Mood } from './report.ts';

/** What a HostCard or a Notice says: who, in which mood, the topic chip and the line. */
export type HostLine = { host: Host; mood: Mood; chip: string; text: string };

/** Who speaks to the viewer: their side's host; before a run, the news's own side's; else Cinder. */
export const speaker = (mine: Side | null | undefined, fallback?: Side): Host => hostOf[mine ?? fallback ?? 'magma'];

type Kind = Bubble['kind'];
const chip: Record<Kind, string> = {
	flip: 'Turf',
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
	story: 'Team ops',
	note: ''
};
const mood: Record<Kind, Mood> = {
	flip: 'salty',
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
	story: 'hyped',
	note: 'happy'
};
const icon: Record<Exclude<Kind, 'note'>, keyof typeof icons> = {
	flip: 'turf',
	dm: 'chat',
	mention: 'chat',
	line: 'chat',
	stain: 'nuzlocke',
	title: 'veterans',
	achievement: 'scores',
	help: 'help',
	mentor: 'team',
	dex: 'dex',
	gift: 'gift',
	champion: 'hall',
	tier: 'veterans',
	record: 'scores',
	story: 'news'
};
// ponytail: a note is only text (the brain's too), so its words pick the icon, the first that fits; send a
// kind with the toast if the words ever stop telling.
const said: [RegExp, keyof typeof icons][] = [
	[/\bgifts? waiting/i, 'gift'],
	[/invasion|invade|battle vs/i, 'battle'],
	[/beat the champion/i, 'hall'],
	[/your party is gone/i, 'nuzlocke'],
	[/^note\b/i, 'write'],
	[/cable|unplug|^invited|^joined| joined your | said no to your /i, 'link'],
	[/restart/i, 'restart'],
	[/\bPC\b|pok[eé]dex|pok[eé]mon|caught/i, 'dex']
];
/** What a notice's little icon shows: its kind, or what a note talks about. */
export const noticeIcon = (b: Pick<Bubble, 'kind' | 'title'>): keyof typeof icons =>
	b.kind === 'note' ? (said.find(([re]) => re.test(b.title))?.[1] ?? 'news') : icon[b.kind];

/** A notice's words: its news; small: the card's line. A chat line ("CAMI · Team", its text) reads better
 * reworded: who pinged you, its text quoted. mine: the viewer's side. */
export function noticeLine(b: Pick<Bubble, 'kind' | 'title' | 'line' | 'side' | 'chip' | 'mood'>, mine: Side | null | undefined): HostLine & { small: string } {
	let text = b.title;
	let small = b.line;
	const ping = b.kind === 'line' ? /^(.+) · (DM|Team|Everyone|nearby)$/.exec(b.title) : null;
	if (ping) text = ping[2] === 'DM' ? `${ping[1]} sent you a DM` : `${ping[1]} pinged you ${ping[2] === 'nearby' ? 'nearby' : `in ${ping[2]}`}`;
	if (b.kind === 'line' && small && !/^“/.test(small)) small = `“${small}”`;
	return { host: speaker(mine, b.side), mood: b.mood ?? mood[b.kind], chip: b.chip ?? chip[b.kind], text, small };
}

/** A map constant as words: ROUTE_104 → Route 104. */
const mapName = (m: string) => m.replace(/_/g, ' ').toLowerCase().replace(/\b\p{L}/gu, (c) => c.toUpperCase());

/** The invasion prompt: invaded (you answer) or invading (you wait); map: the brain's map constant. */
export function invasionLine(i: { invaded: boolean; who: string; map: string }, mine: Side | null | undefined): HostLine {
	const who = i.who || 'A trainer';
	const line = { host: speaker(mine), chip: 'Invasion' };
	if (!i.invaded) return { ...line, mood: 'smug', text: `Waiting for ${who} to answer` };
	return { ...line, mood: 'shocked', text: `${who} invaded you on ${mapName(i.map)}!` };
}

/** A Cable Club invite: who asks you into which room, how full it is, and where to meet. */
export function inviteLine(i: { from: string; room: string; seats: number; max: number }, mine: Side | null | undefined): HostLine & { small: string } {
	const seats = i.max > 2 ? ` (${i.seats}/${i.max})` : '';
	return { host: speaker(mine), mood: 'hyped', chip: 'Cable Club', text: `${i.from || 'A trainer'} invites you to a ${i.room}${seats}`, small: "Meet at a Pokémon Center's 2F." };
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
