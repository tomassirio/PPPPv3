// node --test (npm test): tiles on the screen, your own tile, "ago", and the live ground state.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ago, mergeGround, onTile, tileAt } from './ground.ts';
import { ME_X, ME_Y } from './ghosts.ts';
import type { Here, NoteView } from './api.ts';

test('tile placement', () => {
	assert.deepEqual(tileAt(0, 0), { x: ME_X, y: ME_Y });
	assert.deepEqual(tileAt(-7, -4), { x: 0, y: ME_Y - 64 });
	assert.deepEqual(tileAt(7, 5), { x: 224, y: ME_Y + 80 });
	assert.equal(tileAt(8, 0), null);
	assert.equal(tileAt(0, -6), null);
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
	const here = (map: string) => ({ t: 'here', map, you: { x: 0, y: 0, ow: true, free: true }, pibs: [] }) as Here;
	const note = { id: 1 } as NoteView;
	let g = mergeGround({ map: '' }, here('MAP_A'), { t: 'ground', map: 'MAP_A', notes: [note] } as never);
	assert.deepEqual(g, { map: 'MAP_A', notes: [note] });
	const withStains = mergeGround(g, here('MAP_A'), { map: 'MAP_A', stains: [] } as never);
	assert.deepEqual(withStains, { map: 'MAP_A', notes: [note], stains: [] }); // another layer's part keeps the notes
	assert.equal(mergeGround(g, here('MAP_B'), { map: 'MAP_A', notes: [] }), g); // a map you left
	g = mergeGround(withStains, here('MAP_B'), { map: 'MAP_B', notes: [] });
	assert.deepEqual(g, { map: 'MAP_B', notes: [] }); // a new map starts from nothing
});
