import test from 'node:test';
import assert from 'node:assert/strict';
import { DEFAULT_KEYMAP, formatKeyCode, keysOnStart, rebindButton, resolveShell } from './prefs.ts';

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

	const purple = resolveShell('purple', 'clear', 'aqua');
	assert.equal(purple.body, '#7c5cbf');
	assert.equal(purple.clear, true);
});

test('keysOnStart: the key legend shows by itself for the first five sessions', () => {
	const m = new Map<string, string>();
	const store = { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
	const shown = Array.from({ length: 7 }, () => keysOnStart(store));
	assert.deepEqual(shown, [true, true, true, true, true, false, false]);
});
