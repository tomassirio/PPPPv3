import test from 'node:test';
import assert from 'node:assert/strict';
import { DEFAULT_KEYMAP, DEFAULT_PADMAP, formatKeyCode, keysOnStart, loadPrefs, rebindButton, resolveShell } from './prefs.ts';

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

test('keysOnStart: the key legend shows by itself for the first five sessions', () => {
	const m = new Map<string, string>();
	const store = { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
	const shown = Array.from({ length: 7 }, () => keysOnStart(store));
	assert.deepEqual(shown, [true, true, true, true, true, false, false]);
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
