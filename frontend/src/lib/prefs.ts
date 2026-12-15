import type { Button } from './input.ts';
import type { Side } from './api.ts';

export type ShellId = 'team' | 'purple' | 'indigo' | 'flame' | 'emerald' | 'onyx';
export type Plastic = 'solid' | 'clear';
export type BindableButton = Exclude<Button, 'fast'>;
export type KeyMap = Record<BindableButton, string>;

export type Theme = 'auto' | 'light' | 'dark';
/** Gamepad button (Standard Gamepad index) for each GBA button; the d-pad also takes the left stick. */
export type PadMap = Record<BindableButton, number>;

// Settings 8e: frame, theme and pad live in this browser (they suit a screen and a controller, not a
// Pib); the avatar and the alert kinds are the Pib's (the brain's, ev:player).
export interface Prefs {
	shell: ShellId;
	plastic: Plastic;
	keymap: KeyMap;
	muted: boolean;
	volume: number;
	/** Window frame 1–20 on every .win, 0 for none (the plain card). */
	frame: number;
	theme: Theme;
	padmap: PadMap;
}

export interface ShellSpec {
	id: ShellId;
	label: string;
	body: string;
	shade: string;
}

export const SHELLS: ShellSpec[] = [
	{ id: 'team', label: 'Team color', body: 'var(--accent)', shade: 'var(--accent-shade)' },
	{ id: 'purple', label: 'Atomic Purple', body: '#7c5cbf', shade: '#4c3286' },
	{ id: 'indigo', label: 'Indigo', body: '#4952b8', shade: '#2c3380' },
	{ id: 'flame', label: 'Flame Red', body: '#e03e2d', shade: '#9b1f14' },
	{ id: 'emerald', label: 'Emerald', body: '#27a86b', shade: '#156b42' },
	{ id: 'onyx', label: 'Onyx', body: '#2c2f44', shade: '#171928' }
];

export const DEFAULT_KEYMAP: KeyMap = {
	up: 'ArrowUp',
	down: 'ArrowDown',
	left: 'ArrowLeft',
	right: 'ArrowRight',
	a: 'KeyZ',
	b: 'KeyX',
	l: 'KeyA',
	r: 'KeyS',
	start: 'Enter',
	select: 'Backspace'
};

/** Standard Gamepad mapping: bottom face = A, right = B, bumpers L/R, Back/Start, the d-pad. */
export const DEFAULT_PADMAP: PadMap = { a: 0, b: 1, l: 4, r: 5, select: 8, start: 9, up: 12, down: 13, left: 14, right: 15 };

/** Standard Gamepad button names (Xbox-style), by index. */
const PAD_NAMES = ['A', 'B', 'X', 'Y', 'LB', 'RB', 'LT', 'RT', 'View', 'Menu', 'L3', 'R3', 'D-pad Up', 'D-pad Down', 'D-pad Left', 'D-pad Right', 'Home'];
export const padName = (i: number) => PAD_NAMES[i] ?? `Button ${i}`;

export const FRAMES = 20;
export const THEMES: Theme[] = ['auto', 'light', 'dark'];

export const BUTTON_LABELS: Record<BindableButton, string> = {
	up: 'D-Pad Up',
	down: 'D-Pad Down',
	left: 'D-Pad Left',
	right: 'D-Pad Right',
	a: 'A Button',
	b: 'B Button',
	l: 'L Shoulder',
	r: 'R Shoulder',
	start: 'Start',
	select: 'Select'
};

export const BUTTON_ORDER: BindableButton[] = ['up', 'down', 'left', 'right', 'a', 'b', 'l', 'r', 'start', 'select'];

const STORAGE_KEY = 'ppppv3:prefs:v1';

export function defaultPrefs(): Prefs {
	return {
		shell: 'team',
		plastic: 'solid',
		keymap: { ...DEFAULT_KEYMAP },
		muted: false,
		volume: 0.85,
		frame: 0,
		theme: 'dark',
		padmap: { ...DEFAULT_PADMAP }
	};
}

export function loadPrefs(): Prefs {
	const base = defaultPrefs();
	if (typeof localStorage === 'undefined') return base;
	try {
		const raw = localStorage.getItem(STORAGE_KEY);
		if (!raw) return base;
		const parsed = JSON.parse(raw) as Partial<Prefs>;
		const shell = SHELLS.some((s) => s.id === parsed.shell) ? (parsed.shell as ShellId) : base.shell;
		const plastic: Plastic = parsed.plastic === 'clear' ? 'clear' : 'solid';
		const keymap: KeyMap = { ...DEFAULT_KEYMAP };
		if (parsed.keymap && typeof parsed.keymap === 'object') {
			for (const b of BUTTON_ORDER) {
				const code = parsed.keymap[b];
				if (typeof code === 'string' && code.length > 0) keymap[b] = code;
			}
		}
		const muted = typeof parsed.muted === 'boolean' ? parsed.muted : base.muted;
		const volume =
			typeof parsed.volume === 'number' && Number.isFinite(parsed.volume)
				? Math.min(1, Math.max(0, parsed.volume))
				: base.volume;
		const frame = Number.isInteger(parsed.frame) && parsed.frame! >= 0 && parsed.frame! <= FRAMES ? parsed.frame! : base.frame;
		const theme = THEMES.includes(parsed.theme as Theme) ? (parsed.theme as Theme) : base.theme;
		const padmap: PadMap = { ...DEFAULT_PADMAP };
		for (const b of BUTTON_ORDER) {
			const i = parsed.padmap?.[b];
			if (Number.isInteger(i) && i! >= 0) padmap[b] = i!;
		}
		return { shell, plastic, keymap, muted, volume, frame, theme, padmap };
	} catch {
		return base;
	}
}

export function savePrefs(prefs: Prefs): void {
	if (typeof localStorage === 'undefined') return;
	try {
		localStorage.setItem(STORAGE_KEY, JSON.stringify(prefs));
	} catch {
		// ignore quota or privacy mode errors
	}
}

/** Rebinds a button to `code`, swapping with any button that previously held `code` (keys or pad). */
export function rebindButton<T extends string | number>(keymap: Record<BindableButton, T>, button: BindableButton, code: T): Record<BindableButton, T> {
	const next = { ...keymap };
	const prevCode = next[button];
	for (const other of BUTTON_ORDER) {
		if (other !== button && next[other] === code) {
			next[other] = prevCode;
		}
	}
	next[button] = code;
	return next;
}

export function codeToButton(keymap: KeyMap): Record<string, BindableButton> {
	const map: Record<string, BindableButton> = {};
	for (const b of BUTTON_ORDER) map[keymap[b]] = b;
	return map;
}

export function formatKeyCode(code: string): string {
	if (code.startsWith('Key')) return code.slice(3);
	if (code.startsWith('Digit')) return code.slice(5);
	const pretty: Record<string, string> = {
		ArrowUp: '↑',
		ArrowDown: '↓',
		ArrowLeft: '←',
		ArrowRight: '→',
		Enter: 'Enter',
		Backspace: 'Bksp',
		Space: 'Space',
		ShiftLeft: 'L-Shift',
		ShiftRight: 'R-Shift',
		Tab: 'Tab'
	};
	return pretty[code] ?? code;
}

export function resolveShell(
	shell: ShellId,
	plastic: Plastic,
	side: Side | null = null
): { body: string; shade: string; clear: boolean } {
	if (shell === 'team') {
		const body = side === 'aqua' ? '#22c7ff' : side === 'magma' ? '#ff5a36' : '#3a3e5c';
		const shade = side === 'aqua' ? '#1592bd' : side === 'magma' ? '#c8361a' : '#23263d';
		return { body, shade, clear: plastic === 'clear' };
	}
	const spec = SHELLS.find((s) => s.id === shell) ?? SHELLS[1];
	return { body: spec.body, shade: spec.shade, clear: plastic === 'clear' };
}

const SESSIONS_KEY = 'ppppv3:sessions';

/** Counts a /play session and says whether the key legend shows by itself: the first five do,
 * later ones keep it behind `?`. */
export function keysOnStart(store: Pick<Storage, 'getItem' | 'setItem'> | undefined = globalThis.localStorage): boolean {
	if (!store) return true;
	const n = (Number(store.getItem(SESSIONS_KEY)) || 0) + 1;
	try {
		store.setItem(SESSIONS_KEY, String(n));
	} catch {
		// privacy mode: every session is a first one
	}
	return n <= 5;
}
