import test from 'node:test';
import assert from 'node:assert/strict';
import { DEFAULT_KEYMAP, DEFAULT_PADMAP, defaultPrefs, formatKeyCode, loadPrefs, rebindButton, resolveEffects, resolveShell, volumeOf } from './prefs.ts';

test('rebindButton swaps conflicting key cleanly', () => {
	const next = rebindButton(DEFAULT_KEYMAP, 'a', DEFAULT_KEYMAP.b);
	assert.equal(next.a, DEFAULT_KEYMAP.b);
	assert.equal(next.b, DEFAULT_KEYMAP.a);
});

test('formatKeyCode renders short keycap labels', () => {
	assert.equal(formatKeyCode('KeyZ'), 'Z');
	assert.equal(formatKeyCode('ArrowUp'), '↑');
	assert.equal(formatKeyCode('Backspace'), 'Bksp');
});

test('resolveShell follows side when set to team and supports clear plastic', () => {
	const magma = resolveShell('team', 'solid', 'magma');
	assert.equal(magma.body, '#ff5a36');
	assert.equal(magma.clear, false);
	assert.equal(magma.sticker, 'magma');

	const aqua = resolveShell('team', 'solid', 'aqua');
	assert.equal(aqua.sticker, 'aqua');

	assert.equal(resolveShell('magma', 'solid', 'aqua').sticker, 'magma');
	assert.equal(resolveShell('aqua', 'solid', 'magma').sticker, 'aqua');

	const purple = resolveShell('purple', 'clear', 'aqua');
	assert.equal(purple.body, '#7c5cbf');
	assert.equal(purple.clear, true);

	const nes = resolveShell('nes', 'solid', 'magma');
	assert.equal(nes.sticker, 'nes');
	assert.equal(nes.abTop, '#e0332b');

	const eon = resolveShell('latios-latias', 'solid', 'aqua');
	assert.equal(eon.sticker, 'eon');
	assert.ok(eon.body2);
});

test('loadPrefs keeps a frame, a theme and a pad map, and drops nonsense', () => {
	const store = new Map<string, string>();
	(globalThis as { localStorage?: unknown }).localStorage = { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => store.set(k, v) };
	try {
		store.set('ppppv3:prefs:v1', JSON.stringify({ frame: 13, theme: 'light', padmap: { a: 2, b: 'x' } }));
		const p = loadPrefs();
		assert.equal(p.frame, 13);
		assert.equal(p.theme, 'light');
		assert.equal(p.padmap.a, 2);
		assert.equal(p.padmap.b, DEFAULT_PADMAP.b);
		store.set('ppppv3:prefs:v1', JSON.stringify({ frame: 21, theme: 'neon' }));
		assert.equal(loadPrefs().frame, 0);
		assert.equal(loadPrefs().theme, 'dark');
	} finally {
		delete (globalThis as { localStorage?: unknown }).localStorage;
	}
});

test('rebindButton swaps pad buttons too', () => {
	const next = rebindButton(DEFAULT_PADMAP, 'a', DEFAULT_PADMAP.b);
	assert.equal(next.a, 1);
	assert.equal(next.b, 0);
});

test('loadPrefs defaults old prefs and sanitizes broken effects, overlays and volumes', () => {
	const store = new Map<string, string>();
	(globalThis as { localStorage?: unknown }).localStorage = { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => store.set(k, v) };
	try {
		// Old saved prefs without the new fields load with defaults
		store.set('ppppv3:prefs:v1', JSON.stringify({ shell: 'indigo', volume: 0.7, theme: 'dark' }));
		const old = loadPrefs();
		assert.equal(old.effects, 'auto');
		assert.deepEqual(old.overlays, { ghosts: true, prints: true, stains: true, notes: true, borders: true, bubbles: true, buddy: true });
		assert.deepEqual(old.volumes, { game: 1, menus: 1, voices: 1 });

		// Broken values fall back and numbers clamp to 0..1
		store.set(
			'ppppv3:prefs:v1',
			JSON.stringify({
				effects: 'turbo',
				overlays: { ghosts: false, prints: 'no', stains: 0, notes: null, borders: false },
				volumes: { game: 1.8, menus: -0.4, voices: 'loud' }
			})
		);
		const broken = loadPrefs();
		assert.equal(broken.effects, 'auto');
		assert.deepEqual(broken.overlays, { ghosts: false, prints: true, stains: true, notes: true, borders: false, bubbles: true, buddy: true });
		assert.deepEqual(broken.volumes, { game: 1, menus: 0, voices: 1 });

		// Valid new fields round-trip cleanly
		store.set(
			'ppppv3:prefs:v1',
			JSON.stringify({
				effects: 'low',
				overlays: { ghosts: true, prints: false, stains: true, notes: false, borders: true, bubbles: false, buddy: false },
				volumes: { game: 0.5, menus: 0.25, voices: 0 }
			})
		);
		const valid = loadPrefs();
		assert.equal(valid.effects, 'low');
		assert.deepEqual(valid.overlays, { ghosts: true, prints: false, stains: true, notes: false, borders: true, bubbles: false, buddy: false });
		assert.deepEqual(valid.volumes, { game: 0.5, menus: 0.25, voices: 0 });
	} finally {
		delete (globalThis as { localStorage?: unknown }).localStorage;
	}
});

test('volumeOf multiplies master by channel and returns 0 when muted', () => {
	const p = { ...defaultPrefs(), muted: false, volume: 0.8, volumes: { game: 0.5, menus: 0.25, voices: 1 } };
	assert.equal(volumeOf(p, 'game'), 0.4);
	assert.equal(volumeOf(p, 'menus'), 0.2);
	assert.equal(volumeOf(p, 'voices'), 0.8);
	assert.equal(volumeOf({ ...p, muted: true }, 'game'), 0);
	assert.equal(volumeOf({ ...p, muted: true }, 'menus'), 0);
	assert.equal(volumeOf({ ...p, muted: true }, 'voices'), 0);
	assert.equal(volumeOf({ ...p, volume: 0 }, 'voices'), 0);
});

test('resolveEffects computes calm and low from setting and device reduced motion', () => {
	assert.deepEqual(resolveEffects('auto', false), { calm: false, low: false });
	assert.deepEqual(resolveEffects('auto', true), { calm: true, low: false });
	assert.deepEqual(resolveEffects('calm', false), { calm: true, low: false });
	assert.deepEqual(resolveEffects('calm', true), { calm: true, low: false });
	assert.deepEqual(resolveEffects('low', false), { calm: true, low: true });
	assert.deepEqual(resolveEffects('low', true), { calm: true, low: true });
});
