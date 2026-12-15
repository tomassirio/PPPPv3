import type { Game, Side } from './api.ts';
import { gameName, sideName } from './names.ts';

/** One stop of the first day tour: the screen it goes to, and what it lights up there (the first
 * selector on screen: the rail on a desktop, the top bar on a phone; none, the page is the thing).
 * The side's host says the text. */
export type Step = { title: string; text: string; href: string; spot: string[]; whatNow?: boolean };

const rail = (href: string) => `.rail > a:not(.p3)[href="${href}"]`;

/** The tour for a Pib of side playing game: /play's stops first, then the map and the team, so it
 * leaves /play only twice. A Rookie's What now? adds Help me. */
export function steps(side: Side, game: Game, rookie: boolean): Step[] {
	const team = sideName[side];
	return [
		{
			title: 'Your Game Boy',
			text: `Your own ${gameName[game]}, running live in our server. Catch, battle, explore: it all counts for ${team} in the zone you stand in.`,
			href: '/play',
			spot: ['.screen']
		},
		{
			title: 'What now?',
			text: rookie
				? 'Your next story step, always here. Stuck a while and it opens by itself; Help me asks your side to point the way on your screen.'
				: 'Lost the thread? This tells you your next story step, any time.',
			href: '/play',
			spot: ['.whatnow'],
			whatNow: true
		},
		{
			title: 'Chat',
			text: 'Team is your side only, Everyone is the whole server. Type @handle to ping someone.',
			href: '/play',
			spot: ['.dock-tabs', '.x-chat']
		},
		{
			title: 'Alerts',
			text: 'Zones your side lost, mentions, messages and achievements land on the bell.',
			href: '/play',
			spot: [rail('/alerts'), '.top .mob-bell']
		},
		{
			title: 'The turf map',
			text: 'Hoenn in zones. Every night the side with more points in a zone takes it. The full rules sit under the map.',
			href: '/turf',
			spot: ['.map']
		},
		{
			title: 'Your team',
			text: `Everyone playing for ${team}, and where we need you. Scores, Hall and Dex are in the menu when you want more.`,
			href: '/team',
			spot: ['header.win', rail('/team')]
		}
	];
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
	const bottom = view.h - card.h - M;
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
