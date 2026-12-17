// node --test (npm test): tiles on the screen, your own tile, "ago", and the live ground state.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ago, bordersOn, camOn, camShift, mergeGround, onTile, popupClip, tileAt, underYou } from './ground.ts';
import { ME_X, ME_Y } from './ghosts.ts';
import type { Here, NoteView } from './api.ts';
import type { Cam } from './screen.ts';

const still: Cam = { group: 0, num: 9, x: 10, y: 20, dx: 0, dy: 0, pw: 0, ph: 0 };

test('tile placement', () => {
	assert.deepEqual(tileAt(10, 20, still), { x: ME_X, y: ME_Y });
	assert.ok(underYou(tileAt(10, 20, still)!));
	assert.ok(!underYou(tileAt(11, 20, still)!));
	assert.deepEqual(tileAt(3, 16, still), { x: 0, y: ME_Y - 64 });
	assert.deepEqual(tileAt(17, 25, still), { x: 224, y: ME_Y + 80 });
	assert.equal(tileAt(18, 20, still), null);
	assert.equal(tileAt(10, 14, still), null);
});

test('a tile stays on the picture through a step', () => {
	// A step right, 1 px a frame (backend TestWhere): pos moves to 11 on the first frame, the picture
	// scrolls a pixel a frame, so the camera says 11 with dx -15, -14, ... 0.
	const glow = { x: 12, y: 20 };
	for (let moved = 0; moved <= 16; moved++) {
		const cam = moved === 0 ? still : { ...still, x: 11, dx: moved - 16 };
		assert.deepEqual(tileAt(glow.x, glow.y, cam), { x: ME_X + 32 - moved, y: ME_Y }, `${moved} px into the step`);
	}
	// Up, mid-step: pos already 19, the picture 6 px of the way.
	assert.deepEqual(tileAt(10, 20, { ...still, y: 19, dy: 10 }), { x: ME_X, y: ME_Y + 6 });
	// A shake pans the picture 2 px right: the glow moves 2 px left with it.
	assert.deepEqual(tileAt(10, 20, { ...still, dx: 2 }), { x: ME_X - 2, y: ME_Y });
	assert.deepEqual(camShift({ ...still, x: 11, dx: -15 }), { x: 161, y: 320 });
});

test('the camera counts on here\'s map only', () => {
	const here = { t: 'here', map: 'MAP_A', you: { x: 10, y: 20, ow: true, free: true, group: 0, num: 9 }, pibs: [] } as Here;
	assert.equal(camOn(still, here), still);
	assert.equal(camOn(still, { ...here, you: { ...here.you, free: false } }), null); // start menu or dialogue open
	assert.equal(camOn({ ...still, num: 10 }, here), null); // crossed into the next map: here has not caught up
	assert.equal(camOn(still, null), null);
	assert.equal(camOn(null, here), null); // off the overworld
});

test('on your tile', () => {
	const l = [{ x: 1, y: 2, id: 1 }, { x: 2, y: 2, id: 2 }, { x: 1, y: 2, id: 3 }];
	assert.deepEqual(onTile(l, { x: 1, y: 2 }).map((t) => t.id), [1, 3]);
	assert.deepEqual(onTile(undefined, { x: 1, y: 2 }), []);
});

test('ago', () => {
	const now = Date.parse('2026-12-08T12:00:00Z');
	assert.equal(ago('2026-12-08T11:59:30Z', now), 'just now');
	assert.equal(ago('2026-12-08T11:55:00Z', now), '5 min ago');
	assert.equal(ago('2026-12-08T10:00:00Z', now), '2 h ago');
	assert.equal(ago('2026-12-05T11:00:00Z', now), '3 d ago');
});

test('ground parts merge per map', () => {
	const here = (map: string) => ({ t: 'here', map, you: { x: 0, y: 0, ow: true, free: true, group: 0, num: 0 }, pibs: [] }) as Here;
	const note = { id: 1 } as NoteView;
	let g = mergeGround({ map: '' }, here('MAP_A'), { t: 'ground', map: 'MAP_A', notes: [note] } as never);
	assert.deepEqual(g, { map: 'MAP_A', notes: [note] });
	const withStains = mergeGround(g, here('MAP_A'), { map: 'MAP_A', stains: [] } as never);
	assert.deepEqual(withStains, { map: 'MAP_A', notes: [note], stains: [] }); // another layer's part keeps the notes
	assert.equal(mergeGround(g, here('MAP_B'), { map: 'MAP_A', notes: [] }), g); // a map you left
	g = mergeGround(withStains, here('MAP_B'), { map: 'MAP_B', notes: [] });
	assert.deepEqual(g, { map: 'MAP_B', notes: [] }); // a new map starts from nothing
});

test('borders stay put on the picture as the camera crosses into a linked map', () => {
	const cam = (num: number) => ({ group: 0, num, x: 10, y: 19, dx: 0, dy: 0, pw: 0, ph: 0 });
	const part = (num: number, mx: number, my: number, look: 'aqua' | 'magma' | '') =>
		({ group: 0, num, mx, my, look, x: mx, y: my, w: 20, h: look ? 20 : 0, png: look ? 'p' : undefined });
	// On Route 101 (16): its own outline and Oldale (10) north of it, unheld.
	const held = { group: 0, num: 16, parts: [part(16, 0, 0, 'aqua'), part(10, 0, -20, '')] };
	assert.deepEqual(bordersOn(cam(16), held), [part(16, 0, 0, 'aqua')]);
	// The camera is on Oldale before its borders come: Route 101's outline moves 20 rows down.
	assert.deepEqual(bordersOn(cam(10), held), [{ ...part(16, 0, 0, 'aqua'), y: 20, my: 20 }]);
	// A map that isn't linked (a warp): nothing.
	assert.equal(bordersOn(cam(9), held), null);
});

test('popupClip masks the top-left zone sign rectangle', () => {
	assert.equal(popupClip(null), undefined);
	assert.equal(popupClip(still), undefined);
	assert.equal(popupClip({ ...still, pw: 96, ph: 0 }), undefined);
	assert.equal(popupClip({ ...still, pw: 96, ph: 40 }), 'polygon(40% 0, 100% 0, 100% 100%, 0 100%, 0 25%, 40% 25%)');
});
