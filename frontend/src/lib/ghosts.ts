// Ghosts on /play: where another Pib's sprite goes on the GBA's 240x160 screen, which way it faces
// and which frame of its sheet shows (social spec, "Ghosts"). Pure, so node --test checks it.

export const SCREEN_W = 240;
export const SCREEN_H = 160;
export const TILE = 16;
/** The top-left of your own tile on the screen: the camera keeps the player there. */
export const ME_X = 112;
// Measured on Ruby, Sapphire and Emerald (plan Task 15): the game draws the player's 16x32 sprite
// at (112, 56), so its feet's tile starts at (112, 72); Gen 3 shows half a tile at the top and bottom.
export const ME_Y = 72;
/** Off-screen ghosts this many tiles away or nearer are pinned to the edge; further ones hide. */
export const RADAR = 20;

export type Facing = 'down' | 'up' | 'left' | 'right';
/** on: the sprite's top-left; off: the pinned tag's centre and the arrow's angle (degrees, 0 = right). */
export type Spot = { on: true; x: number; y: number } | { on: false; x: number; y: number; angle: number };

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

/** Where a ghost dx, dy tiles from you goes, in GBA pixels; null when it is too far to show. */
export function place(dx: number, dy: number): Spot | null {
	const x = ME_X + dx * TILE;
	const y = ME_Y + dy * TILE - TILE; // 16x32: the feet on the tile, the head on the one above
	if (x + TILE > 0 && x < SCREEN_W && y + 2 * TILE > 0 && y < SCREEN_H) return { on: true, x, y };
	if (Math.max(Math.abs(dx), Math.abs(dy)) > RADAR) return null;
	return {
		on: false,
		x: clamp(ME_X + TILE / 2 + dx * TILE, TILE, SCREEN_W - TILE),
		y: clamp(ME_Y + TILE / 2 + dy * TILE, TILE / 2, SCREEN_H - TILE / 2),
		angle: (Math.atan2(dy, dx) * 180) / Math.PI
	};
}

/** The way a ghost faces after moving (dx, dy) tiles: the move's dominant axis. Still, or over 4
 * tiles (a warp), it keeps prev. */
export function facingOf(dx: number, dy: number, prev: Facing): Facing {
	const n = Math.abs(dx) + Math.abs(dy);
	if (n === 0 || n > 4) return prev;
	if (Math.abs(dx) >= Math.abs(dy)) return dx > 0 ? 'right' : 'left';
	return dy > 0 ? 'down' : 'up';
}

/** The sheet's frame: 0–2 standing down, up, left; then two walk frames each for down, up, left.
 * Right is left mirrored, as the game does. step alternates the two walk frames. */
export function frameOf(facing: Facing, walking: boolean, step: number): { frame: number; flip: boolean } {
	const d = facing === 'down' ? 0 : facing === 'up' ? 1 : 2;
	return { frame: walking ? 3 + d * 2 + (step & 1) : d, flip: facing === 'right' };
}
