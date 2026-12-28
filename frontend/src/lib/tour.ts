import type { Game, Mode, Side } from './api.ts';
import { gameName, sideName } from './names.ts';
import type { Mood } from './report.ts';

/** One stop of the first day tour: the screen it goes to, and what it lights up there (the first
 * selector on screen: the rail on a desktop, the top bar on a phone; none, the page is the thing).
 * The side's host says the text, then the other host chips in with the aside (in its mood, the lead
 * reacting with react). */
export type Step = {
	title: string;
	screen: string;
	text: string;
	href: string;
	spot: string[];
	whatNow?: boolean;
	aside: { text: string; mood: Mood; react: Mood };
};

/** What the other host says after each stop, by stop key and who is chipping in: Cinder loud, Reef dry. */
type StopKey = 'screen' | 'whatNow' | 'chat' | 'alerts' | 'turf' | 'team' | 'nuzlocke';
const asides: Record<'cinder' | 'reef', Record<StopKey, string>> = {
	cinder: {
		screen: 'Play loud, play fast — fast-forward is your best friend!',
		whatNow: 'I never get lost. I just take fiery scenic routes.',
		chat: 'Drop your best trash talk in Everyone. I live for it!',
		alerts: 'Hear that bell ring? Something of yours is probably on fire!',
		turf: 'Crimson red looks way better on Hoenn, just saying.',
		team: 'Bring friends! Preferably loud ones with big teams.',
		nuzlocke: "Give them great nicknames — you'll remember every single one."
	},
	reef: {
		screen: 'Play smooth, stay sharp — kick on the sound and vibe.',
		whatNow: "Even I peek at it sometimes. Don't tell Cinder.",
		chat: 'Team chat is where the real master plans happen. Nice and quiet.',
		alerts: 'Bell rings, zone flips. Usually one of yours, too.',
		turf: 'Ocean blue suits Hoenn way better. Just facts.',
		team: 'A smaller crew still makes huge waves — thank the handicap!',
		nuzlocke: 'Every grave tells a story. Keep that list short, friend.'
	}
};
// The asides that poke the lead's side; the lead pouts at those and smiles at the rest.
const digs = new Set<StopKey>(['alerts', 'turf']);

const rail = (href: string) => `.rail > a:not(.p3)[href="${href}"]`;

/** The tour for a Pib of side playing game in mode: /play's stops first, then alerts, the map and
 * the team; a Nuzlocke Pib skips What now? (unavailable in Nuzlocke) and gets the Nuzlocke page
 * instead. */
export function steps(side: Side, game: Game, mode: Mode | ''): Step[] {
	const team = sideName[side];
	const rookie = mode === 'rookie';
	const nuzlocke = mode === 'nuzlocke';
	const extra: Record<string, string> = {
		rookie: ' In battles, live advice pops up right beside the screen.',
		nuzlocke: ' The emulator enforces the first-encounter rule automatically, so no accidental second catches.'
	};
	const out: (Omit<Step, 'aside'> & { key: StopKey })[] = [
		{
			key: 'screen',
			title: 'Your Game Boy',
			screen: 'Play',
			text: `Here's your live ${gameName[game]} screen! Play with your keyboard or touch controls, and use the bar underneath for fast-forward, audio, or fullscreen — your save syncs automatically.${extra[mode] ?? ''}`,
			href: '/play',
			spot: ['.screen']
		}
	];
	if (!nuzlocke) {
		out.push({
			key: 'whatNow',
			title: 'What now?',
			screen: 'Play',
			text: rookie
				? 'Your next story step, always here. Stuck a while and it opens by itself; Help me asks your side to point the way on your screen.'
				: 'Lost the thread? What now? waits in your menu and tells you your next story step, any time.',
			href: '/play',
			spot: ['.whatnow'],
			whatNow: true
		});
	}
	out.push(
		{
			key: 'chat',
			title: 'Chat',
			screen: 'Play',
			text: 'What you type goes to your side. Start with /all for the whole server or /dm @handle for one trainer; @handle pings someone.',
			href: '/play',
			spot: ['.fp.chat-panel', '.mb-chat', '.x-chat']
		},
		{
			key: 'alerts',
			title: 'Alerts',
			screen: 'Alerts',
			text: 'Zones your side lost, mentions, messages and achievements land on the bell.',
			href: '/alerts',
			spot: [rail('/alerts'), '.top .mob-bell']
		},
		{
			key: 'turf',
			title: 'The turf map',
			screen: 'Turf Map',
			text: 'Hoenn in zones. Every night the side with more points in a zone takes it. Rules, up in the corner, has Cinder and Reef explain it all.',
			href: '/turf',
			spot: ['.map']
		},
		{
			key: 'team',
			title: 'Your team',
			screen: 'Team',
			text: `Everyone playing for ${team}, and where we need you. ${
				rookie ? 'Teammates can mentor you from here: gifts, and a hand when you are stuck.' : 'Mentor a Rookie from here and earn a share of their Points.'
			} Scores, Hall and Dex are in the menu.`,
			href: '/team',
			spot: ['header.poster-head']
		}
	);
	const tease = side === 'magma' ? 'reef' : 'cinder';
	if (nuzlocke) {
		out.push({
			key: 'nuzlocke',
			title: 'Your Nuzlocke',
			screen: 'Nuzlocke',
			text: "Your Graveyard and every area's first encounter. A Pokémon that faints is gone; none left anywhere ends the run. Beat the Champion and the rules end.",
			href: '/nuzlocke',
			spot: ['main > header']
		});
	}
	return out.map(({ key, ...x }) => ({
		...x,
		aside: { text: asides[tease][key], mood: key === 'nuzlocke' ? 'happy' : 'smug', react: digs.has(key) ? 'salty' : 'happy' }
	}));
}

export type Box = { x: number; y: number; w: number; h: number };
/** Where the card goes and which way its pointer looks (at: the pointer's offset along that edge). */
export type Placed = { x: number; y: number; arrow: 'left' | 'right' | 'up' | 'down' | null; at: number };

const GAP = 18; // card to spotlight, room for the pointer
const M = 12; // card to the window's edge
const clamp = (v: number, lo: number, hi: number) => Math.max(lo, Math.min(v, Math.max(lo, hi)));

/** The card beside what it talks about, never over it when there is room: on a desktop right of it,
 * else left, below, above, else the bottom right corner; on a phone (full width) below it when it is
 * in the top half, else above; without a spotlight at the bottom. */
export function place(spot: Box | null, card: { w: number; h: number }, view: { w: number; h: number }, phone: boolean): Placed {
	const bottom = Math.max(M, view.h - card.h - M);
	const point = (arrow: Placed['arrow'], x: number, y: number): Placed => {
		if (!spot || !arrow) return { x, y, arrow: null, at: 0 };
		const along = arrow === 'left' || arrow === 'right' ? spot.y + spot.h / 2 - y : spot.x + spot.w / 2 - x;
		const len = arrow === 'left' || arrow === 'right' ? card.h : card.w;
		return { x, y, arrow, at: clamp(along, 24, len - 24) };
	};
	if (phone) {
		if (!spot) return point(null, M, bottom);
		if (spot.y + spot.h / 2 < view.h / 2) {
			const y = spot.y + spot.h + GAP;
			return y <= bottom ? point('up', M, y) : point(null, M, bottom);
		}
		const y = spot.y - GAP - card.h;
		return y >= M ? point('down', M, y) : point(null, M, M);
	}
	if (!spot) return point(null, (view.w - card.w) / 2, view.h - card.h - 24);
	const midY = clamp(spot.y + spot.h / 2 - card.h / 2, M, bottom);
	const midX = clamp(spot.x + spot.w / 2 - card.w / 2, M, view.w - card.w - M);
	if (spot.x + spot.w + GAP + card.w <= view.w - M) return point('left', spot.x + spot.w + GAP, midY);
	if (spot.x - GAP - card.w >= M) return point('right', spot.x - GAP - card.w, midY);
	if (spot.y + spot.h + GAP <= bottom) return point('up', midX, spot.y + spot.h + GAP);
	if (spot.y - GAP - card.h >= M) return point('down', midX, spot.y - GAP - card.h);
	return point(null, view.w - card.w - 24, view.h - card.h - 24);
}
