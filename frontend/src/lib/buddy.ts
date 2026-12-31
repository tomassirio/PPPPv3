// The Pokémon walking behind you on /play: which tile it is on, how far between two it is on the frame
// shown, and what it does when you talk to it. Pure, so node --test checks it.
import type { PartyStatus } from './api.ts';
import { facingOf, TILE, type Facing } from './ghosts.ts';
import type { Cam } from './screen.ts';

/** You on map group.num's tile x, y; it walks from (fx, fy) to (tx, ty), the tile you stepped off. On
 * your own tile it is not out yet. */
export type Trail = { group: number; num: number; x: number; y: number; fx: number; fy: number; tx: number; ty: number };

/** The trail once the picture's camera is at cam: the same one while you stay on your tile. The camera
 * is on your new tile from a step's first frame, with the picture still up to 15 px behind (cam.dx, dy). */
export function follow(t: Trail | null, cam: Cam): Trail {
	const { group, num, x, y } = cam;
	const fresh = { group, num, x, y, fx: x, fy: y, tx: x, ty: y };
	if (!t) return fresh;
	if (t.group !== group || t.num !== num) {
		// Mid-step on a new map: you walked over its edge, so count its tiles on the last one. A warp stands still.
		if (!cam.dx === !cam.dy) return fresh;
		const ox = x + Math.sign(cam.dx) - t.x;
		const oy = y + Math.sign(cam.dy) - t.y;
		t = { ...t, group, num, x: t.x + ox, y: t.y + oy, fx: t.fx + ox, fy: t.fy + oy, tx: t.tx + ox, ty: t.ty + oy };
	}
	const dx = x - t.x;
	const dy = y - t.y;
	const n = Math.abs(dx) + Math.abs(dy);
	if (n === 0) return t;
	if (n > 4) return fresh; // a warp on the same map
	// Frames may miss a tile when the game runs fast: it is then right behind you.
	const across = Math.abs(dx) >= Math.abs(dy);
	const tx = across ? x - Math.sign(dx) : x;
	const ty = across ? y : y - Math.sign(dy);
	return { group, num, x, y, fx: t.tx, fy: t.ty, tx, ty };
}

/** The way something on (x, y) faces to look at (tx, ty). */
export const looksAt = (x: number, y: number, tx: number, ty: number): Facing => facingOf(Math.sign(tx - x), Math.sign(ty - y), 'down');
const walking = (t: Trail, cam: Cam) => (cam.dx !== 0 || cam.dy !== 0) && (t.fx !== t.tx || t.fy !== t.ty);
/** Whether its other foot is out on cam's frame: for the first half of a tile. It stands still when you do. */
export const steps = (t: Trail, cam: Cam): boolean => walking(t, cam) && Math.max(Math.abs(cam.dx), Math.abs(cam.dy)) > TILE / 2;
/** The way it faces on cam's frame: where it is walking, then at you. */
export const faces = (t: Trail, cam: Cam): Facing =>
	walking(t, cam) ? looksAt(t.fx, t.fy, t.tx, t.ty) : looksAt(t.tx, t.ty, t.x, t.y);
export const BEHIND: Record<Facing, Facing> = { up: 'down', down: 'up', left: 'right', right: 'left' };
export { BIG, buddyScale, heightTier, shadowWidth, TIER_SCALES, type HeightTier } from './heights.ts';

/** Visual cue for a follower's ailment or critical HP; null when healthy. */
export type BuddyCue = 'slp' | 'psn' | 'brn' | 'par' | 'frz' | 'low' | null;

/** Status or low-HP cue for the lead Pokémon. */
export function statusCue(mon: { status?: PartyStatus; hp: number; maxHp: number } | undefined): BuddyCue {
	if (!mon) return null;
	if (mon.status) return mon.status.toLowerCase() as Exclude<BuddyCue, 'low' | null>;
	if (mon.maxHp > 0 && mon.hp / mon.maxHp <= 0.25) return 'low';
	return null;
}

/** Idle animation interval in ms (0 when frozen). Healthy followers bob gently in place like HGSS. */
export function idleInterval(cue: BuddyCue): number {
	if (cue === 'frz') return 0;
	if (cue === 'slp' || cue === 'low') return 780;
	return 420;
}

const SIDEWAYS: Record<Facing, [Facing, Facing]> = {
	up: ['left', 'right'],
	down: ['right', 'left'],
	left: ['up', 'down'],
	right: ['down', 'up']
};
/** A curious sideways glance away from base facing (n alternates left/right). */
export const glance = (base: Facing, n: number): Facing => SIDEWAYS[base][n % 2];

/** Where it is on cam's frame, in map pixels (its tile's top-left); null while it is not out. */
export function stands(t: Trail, cam: Cam): { x: number; y: number } | null {
	if (t.tx === t.x && t.ty === t.y) return null;
	const p = Math.max(0, 1 - Math.max(Math.abs(cam.dx), Math.abs(cam.dy)) / TILE);
	return { x: (t.fx + (t.tx - t.fx) * p) * TILE, y: (t.fy + (t.ty - t.fy) * p) * TILE };
}

const AHEAD: Record<number, [number, number]> = { 1: [0, 1], 2: [0, -1], 3: [-1, 0], 4: [1, 0] };
/** Whether you, facing that way (Here.you.facing), look at it. */
export function facing(t: Trail, way: number | undefined): boolean {
	const d = AHEAD[way ?? 0];
	return !!d && t.tx === t.x + d[0] && t.ty === t.y + d[1];
}

/** does: turns its back, looks, hops or hops about. emote: of the games' three (emotesURL), and how many. */
export type Mood = { does: 'sulks' | 'looks' | 'hops' | 'dances'; emote: 0 | 1 | 2 | null; many: number; line: string };

/** Extra context for richer, situation-aware follower dialogue. */
export type MoodContext = { cue?: BuddyCue; shiny?: boolean; map?: string };

// The games' own steps of friendship (the Verdanturf and Pacifidlog raters'), with rich HGSS-style lines.
const MOODS: { to: number; does: Mood['does']; emote: Mood['emote']; many: number; lines: readonly string[] }[] = [
	{
		to: 50,
		does: 'sulks',
		emote: null,
		many: 0,
		lines: [
			'won’t look at you.',
			'turns its back on you.',
			'pretends it didn’t hear you.',
			'stares off at the horizon instead.',
			'takes a tiny step back when you reach out.',
			'huffs quietly and crosses its arms.'
		]
	},
	{
		to: 100,
		does: 'looks',
		emote: 0,
		many: 1,
		lines: [
			'is still sizing you up.',
			'tilts its head at you.',
			'sniffs the air around your shoes.',
			'watches your every step with bright eyes.',
			'is poking at a pebble on the ground.',
			'looks up, wondering where you’re headed next.'
		]
	},
	{
		to: 150,
		does: 'hops',
		emote: 1,
		many: 1,
		lines: [
			'perks up!',
			'is getting used to you.',
			'gives a happy little hop at the sound of your voice!',
			'seems excited to be walking around Hoenn!',
			'is looking around eagerly for wild Pokémon!',
			'bounces on its toes, ready to go!',
			'trots up close and grins at you!'
		]
	},
	{
		to: 220,
		does: 'hops',
		emote: 2,
		many: 1,
		lines: [
			'leans against your leg.',
			'is happy to walk with you.',
			'hums cheerfully as it trots beside you!',
			'looks up at you with trusting eyes.',
			'twirls around once, full of energy!',
			'seems proud to be leading your team!',
			'nudges your hand gently, asking for a pat.'
		]
	},
	{
		to: 255,
		does: 'dances',
		emote: 2,
		many: 2,
		lines: [
			'can’t stop hopping around you!',
			'wants to be picked up!',
			'is beaming from ear to ear!',
			'rubs its cheek against your knee happily!',
			'looks ready to take on the whole Hoenn League with you!',
			'does a little victory spin just for you!',
			'is bursting with joy!'
		]
	},
	{
		to: 256,
		does: 'dances',
		emote: 2,
		many: 3,
		lines: [
			'would follow you anywhere.',
			'adores you!',
			'is so happy it started dancing!',
			'looks at you like you’re the best Trainer in Hoenn!',
			'refuses to leave your side for even a second!',
			'glows with pure happiness just being near you!',
			'is hugging your leg and won’t let go!'
		]
	}
];

const CUE_LINES: Record<Exclude<BuddyCue, null>, { does: Mood['does']; emote: Mood['emote']; lines: readonly string[] }> = {
	slp: {
		does: 'looks',
		emote: null,
		lines: [
			'is fast asleep… it’s snoring softly.',
			'yawns and curls up by your feet.',
			'is dreaming about Pokéblocks.'
		]
	},
	psn: {
		does: 'looks',
		emote: 0,
		lines: [
			'shivers and looks pale… it needs an Antidote.',
			'is trying to stay strong despite the poison.',
			'winces and leans weakly against your shoe.'
		]
	},
	brn: {
		does: 'looks',
		emote: 1,
		lines: [
			'is wincing from its burn!',
			'blows on its burn and looks up at you.',
			'looks uncomfortable from the heat…'
		]
	},
	par: {
		does: 'looks',
		emote: 1,
		lines: [
			'is tingling with static and can barely move!',
			'gives you a tiny shock when you reach out!',
			'tries to hop, but its legs are stiff.'
		]
	},
	frz: {
		does: 'looks',
		emote: 0,
		lines: [
			'is shivering! It’s freezing cold!',
			'looks at you from behind a sheen of frost.'
		]
	},
	low: {
		does: 'looks',
		emote: 0,
		lines: [
			'looks worn out… maybe a Pokémon Center soon?',
			'is breathing hard, yet refuses to fall behind.',
			'nudges your bag, hoping for a Potion.',
			'is swaying a little, but stays right at your side.'
		]
	}
};

const SHINY_LINES = [
	'catches the sunlight and sparkles proudly!',
	'shows off its rare colours with a smug little hop!'
] as const;

function placeLines(map: string): readonly string[] | null {
	const u = map.toUpperCase();
	if (!u) return null;
	if (u.includes('WOODS') || u.includes('FOREST')) return ['is sniffing the fresh forest breeze!', 'listens to the leaves rustling overhead.'];
	if (u.includes('CAVE') || u.includes('TUNNEL') || u.includes('CAVERN') || u.includes('MT_')) return ['listens closely to the echoes in the dark…', 'stays a little closer to you in the shadows.'];
	if (u.includes('CITY') || u.includes('TOWN')) return ['is taking in all the sights of town!', 'watches the townspeople passing by with curiosity.'];
	if (u.includes('ROUTE')) return ['seems eager to explore the road ahead!', 'is scanning the tall grass nearby!'];
	return null;
}

/** What it does the nth time you talk to it. */
export function mood(friendship: number, name: string, n: number, ctx?: MoodContext): Mood {
	if (ctx?.cue && n % 2 === 0) {
		const c = CUE_LINES[ctx.cue];
		return { does: c.does, emote: c.emote, many: c.emote === null ? 0 : 1, line: `${name} ${c.lines[Math.floor(n / 2) % c.lines.length]}` };
	}
	const m = MOODS.find((m) => friendship < m.to) ?? MOODS[MOODS.length - 1];
	if (ctx?.shiny && friendship >= 100 && n % 5 === 2) {
		return { does: m.does, emote: m.emote, many: m.many, line: `${name} ${SHINY_LINES[Math.floor(n / 5) % SHINY_LINES.length]}` };
	}
	const where = ctx?.map && friendship >= 100 && n % 4 === 3 ? placeLines(ctx.map) : null;
	if (where) {
		return { does: m.does, emote: m.emote, many: m.many, line: `${name} ${where[Math.floor(n / 4) % where.length]}` };
	}
	return { does: m.does, emote: m.emote, many: m.many, line: `${name} ${m.lines[n % m.lines.length]}` };
}
