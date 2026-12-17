// Things on tiles on /play (social spec, "On the screen"): where a 16x16 tile sits on the GBA's
// 240x160 screen, what lies on your own tile, how long ago. Shared by every layer on the ground
// (notes here, stains in social plan 5). Pure, so node --test checks it.
import { ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from './ghosts.ts';
import type { BorderPart, Ground, Here } from './api.ts';
import type { Cam } from './screen.ts';

/** What a screen's ground layers draw from: the frame's camera, where the Pib stands ("here") and
 * what lies on their map. /play's is the live socket's own (live); a watch screen keeps one for the
 * Pib it watches, from the parts its socket carries. */
export type Scene = { cam: Cam | null; here: Here | null; ground: Ground };

/** The camera to draw here's ground with: the frame's on screen, while it shows here's map and no
 * in-game menu/dialogue locks field controls. The layers follow it, not here.you, which comes 4
 * times a second and leads the picture mid-step. */
export const camOn = (cam: Cam | null, here: Here | null): Cam | null =>
	cam && here && here.you.free && cam.group === here.you.group && cam.num === here.you.num ? cam : null;

/** How far the picture under cam is from the map's origin, in GBA pixels: a layer drawn in map
 * pixels (tile x at ME_X + x * TILE) and shifted back by this sits on the picture. */
export const camShift = (cam: Cam) => ({ x: cam.x * TILE + cam.dx, y: cam.y * TILE + cam.dy });

/** CSS clip-path cutting out the GBA map name popup at top-left (cam.pw × cam.ph px) so ground
 * overlays sit behind the sign as it slides in and out; undefined when no popup shows. */
export function popupClip(cam: Cam | null): string | undefined {
	if (!cam || cam.pw <= 0 || cam.ph <= 0) return undefined;
	const x = `${(cam.pw / SCREEN_W) * 100}%`;
	const y = `${(cam.ph / SCREEN_H) * 100}%`;
	return `polygon(${x} 0, 100% 0, 100% 100%, 0 100%, 0 ${y}, ${x} ${y})`;
}

/** The top-left of map tile x, y on the picture under cam, in GBA pixels; null when off screen. */
export function tileAt(x: number, y: number, cam: Cam): { x: number; y: number } | null {
	const s = camShift(cam);
	const sx = ME_X + x * TILE - s.x;
	const sy = ME_Y + y * TILE - s.y;
	return sx + TILE > 0 && sx < SCREEN_W && sy + TILE > 0 && sy < SCREEN_H ? { x: sx, y: sy } : null;
}

/** Turf borders kept for a map (group, num): the parts drawn in its tiles. */
export type HeldBorders = { group: number; num: number; parts: BorderPart[] };

/** held's drawn parts in the tiles of the map cam shows: as they are on held's map, moved by the
 * camera's map's place when the camera has crossed into a linked map (so the lines stay put on the
 * picture until that map's own borders arrive), null for any other map (a warp). */
export function bordersOn(cam: Cam, held: HeldBorders): BorderPart[] | null {
	let dx = 0;
	let dy = 0;
	if (cam.group !== held.group || cam.num !== held.num) {
		const to = held.parts.find((p) => p.group === cam.group && p.num === cam.num);
		if (!to) return null;
		dx = to.mx;
		dy = to.my;
	}
	return held.parts.filter((p) => p.look && p.png).map((p) => ({ ...p, x: p.x - dx, y: p.y - dy, mx: p.mx - dx, my: p.my - dy }));
}

/** What of list lies on the tile you stand on. */
export const onTile = <T extends { x: number; y: number }>(list: T[] | undefined, you: { x: number; y: number }) =>
	(list ?? []).filter((t) => t.x === you.x && t.y === you.y);

/** Whether a tile placed by tileAt is the one you stand still on (the player sprite is drawn there,
 * in the game's picture, under every layer: a mark there dims so you stay visible). */
export const underYou = (t: { x: number; y: number }) => t.x === ME_X && t.y === ME_Y;

/** "just now", "5 min ago", "2 h ago", "3 d ago". */
export function ago(at: string, now = Date.now()): string {
	const min = Math.floor((now - Date.parse(at)) / 60_000);
	if (min < 1) return 'just now';
	if (min < 60) return `${min} min ago`;
	if (min < 24 * 60) return `${Math.floor(min / 60)} h ago`;
	return `${Math.floor(min / (24 * 60))} d ago`;
}

/** The live "ground" state after message m: each layer's part replaces that part only; a part for a
 * new map starts from nothing; one for a map you already left (here moved on) is dropped. */
export function mergeGround(cur: Ground, here: Here | null, m: Ground): Ground {
	if (m.map !== here?.map) return cur;
	const { t: _, ...part } = m as Ground & { t?: string };
	return m.map === cur.map ? { ...cur, ...part } : part;
}

/** Takes a live "here" or "ground" part into scene (/play's live socket, a watch socket): a new map
 * drops what lay on the last one. False for any other message. */
export function takePart(scene: Scene, m: { t?: string }): boolean {
	if (m.t === 'here') {
		const here = m as Here;
		scene.here = here;
		if (here.map !== scene.ground.map) scene.ground = { map: here.map };
		return true;
	}
	if (m.t === 'ground') {
		scene.ground = mergeGround(scene.ground, scene.here, m as Ground);
		return true;
	}
	return false;
}
