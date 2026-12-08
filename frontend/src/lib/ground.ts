// Things on tiles on /play (social spec, "On the screen"): where a 16x16 tile sits on the GBA's
// 240x160 screen, what lies on your own tile, how long ago. Shared by every layer on the ground
// (notes here, stains in social plan 5). Pure, so node --test checks it.
import { ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from './ghosts.ts';
import type { Ground, Here } from './api.ts';

/** The top-left of the tile dx, dy tiles from yours, in GBA pixels; null when off screen. */
export function tileAt(dx: number, dy: number): { x: number; y: number } | null {
	const x = ME_X + dx * TILE;
	const y = ME_Y + dy * TILE;
	return x + TILE > 0 && x < SCREEN_W && y + TILE > 0 && y < SCREEN_H ? { x, y } : null;
}

/** What of list lies on the tile you stand on. */
export const onTile = <T extends { x: number; y: number }>(list: T[] | undefined, you: { x: number; y: number }) =>
	(list ?? []).filter((t) => t.x === you.x && t.y === you.y);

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
