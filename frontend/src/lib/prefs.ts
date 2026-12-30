import type { Button } from './input.ts';
import type { Side } from './api.ts';

export type ShellGroup = 'classic' | 'pokemon' | 'special';
export type StickerId =
	| 'magma'
	| 'aqua'
	| 'groudon'
	| 'kyogre'
	| 'rayquaza'
	| 'pikachu'
	| 'torchic'
	| 'venusaur'
	| 'charizard'
	| 'celebi'
	| 'suicune'
	| 'eon'
	| 'nes'
	| 'famicom'
	| 'zelda'
	| 'tribal'
	| 'spongebob'
	| 'kingdom'
	| 'fzero';

export type ShellId =
	| 'team'
	| 'indigo'
	| 'glacier'
	| 'arctic'
	| 'spice'
	| 'platinum'
	| 'cobalt'
	| 'flame'
	| 'onyx'
	| 'pearl-pink'
	| 'pearl-blue'
	| 'pearl-mint'
	| 'purple'
	| 'emerald'
	| 'magma'
	| 'aqua'
	| 'groudon'
	| 'kyogre'
	| 'rayquaza'
	| 'pikachu'
	| 'torchic'
	| 'venusaur'
	| 'charizard'
	| 'celebi'
	| 'suicune'
	| 'latios-latias'
	| 'nes'
	| 'famicom'
	| 'zelda'
	| 'tribal'
	| 'spongebob'
	| 'spicelime'
	| 'kingdom'
	| 'fzero';

export type Plastic = 'solid' | 'clear';
export type BindableButton = Exclude<Button, 'fast'>;
export type KeyMap = Record<BindableButton, string>;

export type Theme = 'auto' | 'light' | 'dark';
export type EffectsMode = 'auto' | 'calm' | 'low';
/** Overlays drawn over the GBA screen (/play and watched screens). */
export interface Overlays {
	ghosts: boolean;
	prints: boolean;
	stains: boolean;
	notes: boolean;
	borders: boolean;
	bubbles: boolean;
	/** The Pokémon walking behind you, and behind the others. */
	buddy: boolean;
}
export type OverlayKey = keyof Overlays;
/** Per-channel volume multipliers (0..1), multiplied by the master volume. */
export interface Volumes {
	game: number;
	menus: number;
	voices: number;
}
export type VolumeChannel = keyof Volumes;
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
	/** Play 1×-speed music rendered from the cartridge while in 4× fast mode (mutes choppy 4× PCM). */
	fastMusic: boolean;
	/** With fastMusic: the sound effects and cries too, at 1×. */
	fastEffects: boolean;
	/** Window frame 1–20 on every page's panels (app.css), 0 for none. */
	frame: number;
	theme: Theme;
	effects: EffectsMode;
	overlays: Overlays;
	volumes: Volumes;
	padmap: PadMap;
}

export interface ShellSpec {
	id: ShellId;
	label: string;
	short: string;
	group: ShellGroup;
	body: string;
	shade: string;
	/** Optional second colour for dual-tone shells (SpiceLime, Latios & Latias, Famicom). */
	body2?: string;
	/** Optional faceplate decal / sticker artwork. */
	sticker?: StickerId;
	/** Optional button colour override for special editions (NES, Famicom, Pikachu, SpongeBob). */
	btnTop?: string;
	btnFace?: string;
	/** Optional A/B-only button colour override (NES crimson A/B, Famicom burgundy A/B). */
	abTop?: string;
	abFace?: string;
	/** Light-coloured shell: keep engraved text dark for crisp legibility. */
	light?: boolean;
}

export const SHELLS: ShellSpec[] = [
	// Classic Original GBA & GBA SP colourways
	{ id: 'team', label: 'Team color', short: 'Team', group: 'classic', body: 'var(--accent)', shade: 'var(--accent-shade)' },
	{ id: 'indigo', label: 'Indigo', short: 'Indigo', group: 'classic', body: '#4952b8', shade: '#2c3380' },
	{ id: 'purple', label: 'Atomic Purple', short: 'Purple', group: 'classic', body: '#7c5cbf', shade: '#4c3286' },
	{ id: 'glacier', label: 'Glacier', short: 'Glacier', group: 'classic', body: '#a9c6e2', shade: '#6687ad', light: true },
	{ id: 'arctic', label: 'Arctic White', short: 'Arctic', group: 'classic', body: '#e5e9ef', shade: '#adb5c2', btnTop: '#969ca8', btnFace: '#6e7582', light: true },
	{ id: 'spice', label: 'Spice Orange', short: 'Spice', group: 'classic', body: '#ec6e22', shade: '#a64109' },
	{ id: 'platinum', label: 'Platinum', short: 'Platinum', group: 'classic', body: '#c5cbd4', shade: '#858d9b', light: true },
	{ id: 'cobalt', label: 'Cobalt Blue', short: 'Cobalt', group: 'classic', body: '#1f49b0', shade: '#10296e' },
	{ id: 'flame', label: 'Flame Red', short: 'Flame', group: 'classic', body: '#e03e2d', shade: '#9b1f14' },
	{ id: 'emerald', label: 'Emerald', short: 'Emerald', group: 'classic', body: '#27a86b', shade: '#156b42' },
	{ id: 'onyx', label: 'Onyx', short: 'Onyx', group: 'classic', body: '#2c2f44', shade: '#171928' },
	{ id: 'pearl-pink', label: 'Pearl Pink', short: 'P. Pink', group: 'classic', body: '#f0b6cc', shade: '#bc7593', light: true },
	{ id: 'pearl-blue', label: 'Pearl Blue', short: 'P. Blue', group: 'classic', body: '#9bd2ea', shade: '#5c97b5', light: true },
	{ id: 'pearl-mint', label: 'Pearl Mint', short: 'P. Mint', group: 'classic', body: '#a6d9c2', shade: '#659e85', light: true },

	// Pokémon Center Limited Editions (with authentic faceplate decals)
	{ id: 'magma', label: 'Team Magma', short: 'Magma', group: 'pokemon', body: '#c8361a', shade: '#6e1608', sticker: 'magma', btnTop: '#241418', btnFace: '#12080a' },
	{ id: 'aqua', label: 'Team Aqua', short: 'Aqua', group: 'pokemon', body: '#1278bf', shade: '#073663', sticker: 'aqua', btnTop: '#0d223b', btnFace: '#061121' },
	{ id: 'groudon', label: 'Ruby Groudon', short: 'Groudon', group: 'pokemon', body: '#c61f26', shade: '#7c0d13', sticker: 'groudon' },
	{ id: 'kyogre', label: 'Sapphire Kyogre', short: 'Kyogre', group: 'pokemon', body: '#1554ba', shade: '#0a2d6e', sticker: 'kyogre' },
	{ id: 'rayquaza', label: 'Emerald Rayquaza', short: 'Rayquaza', group: 'pokemon', body: '#1f7c4a', shade: '#0e4727', sticker: 'rayquaza' },
	{ id: 'pikachu', label: 'Pikachu', short: 'Pikachu', group: 'pokemon', body: '#f5cc26', shade: '#bf9408', sticker: 'pikachu', btnTop: '#6b492c', btnFace: '#452c18', light: true },
	{ id: 'torchic', label: 'Torchic', short: 'Torchic', group: 'pokemon', body: '#f17924', shade: '#b0480b', sticker: 'torchic' },
	{ id: 'charizard', label: 'Charizard', short: 'Charizard', group: 'pokemon', body: '#d8451b', shade: '#8d2107', sticker: 'charizard' },
	{ id: 'venusaur', label: 'Venusaur', short: 'Venusaur', group: 'pokemon', body: '#3da055', shade: '#1f6430', sticker: 'venusaur' },
	{ id: 'celebi', label: 'Celebi', short: 'Celebi', group: 'pokemon', body: '#98cf7d', shade: '#5c9145', sticker: 'celebi', light: true },
	{ id: 'suicune', label: 'Suicune', short: 'Suicune', group: 'pokemon', body: '#8faad2', shade: '#526d99', sticker: 'suicune', light: true },
	{ id: 'latios-latias', label: 'Latios & Latias', short: 'Eon Duo', group: 'pokemon', body: '#d4313c', body2: '#2364c8', shade: '#5a1b4a', sticker: 'eon' },

	// Iconic Special & Collector Editions (with decals & authentic button sets)
	{
		id: 'nes',
		label: 'Classic NES',
		short: 'NES',
		group: 'special',
		body: '#d4d7dc',
		shade: '#9298a3',
		sticker: 'nes',
		btnTop: '#32353d',
		btnFace: '#1c1e24',
		abTop: '#e0332b',
		abFace: '#a11914',
		light: true
	},
	{
		id: 'famicom',
		label: 'Famicom 20th',
		short: 'Famicom',
		group: 'special',
		body: '#efe6d1',
		body2: '#8c1d2d',
		shade: '#6a1220',
		sticker: 'famicom',
		btnTop: '#9c2234',
		btnFace: '#66121f',
		light: true
	},
	{ id: 'zelda', label: 'Zelda Triforce', short: 'Zelda', group: 'special', body: '#d8b136', shade: '#927012', sticker: 'zelda', light: true },
	{ id: 'tribal', label: 'Tribal', short: 'Tribal', group: 'special', body: '#c1c8d2', shade: '#7f8794', sticker: 'tribal', light: true },
	{
		id: 'spongebob',
		label: 'SpongeBob',
		short: 'SpongeBob',
		group: 'special',
		body: '#f6d82b',
		body2: '#9a5b25',
		shade: '#8f6b0c',
		sticker: 'spongebob',
		btnTop: '#8f5220',
		btnFace: '#5d3210',
		light: true
	},
	{ id: 'spicelime', label: 'Spice & Lime', short: 'SpiceLime', group: 'special', body: '#a4d628', body2: '#ec6e22', shade: '#5c820f', light: true },
	{ id: 'kingdom', label: 'Kingdom Hearts', short: 'Kingdom', group: 'special', body: '#c8ced8', shade: '#87909e', sticker: 'kingdom', light: true },
	{ id: 'fzero', label: 'F-Zero Violet', short: 'F-Zero', group: 'special', body: '#6c2c91', shade: '#3c1357', sticker: 'fzero', abTop: '#e5b832', abFace: '#9e750c' }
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
export const EFFECTS_MODES: EffectsMode[] = ['auto', 'calm', 'low'];
export const OVERLAY_KEYS: OverlayKey[] = ['ghosts', 'prints', 'stains', 'notes', 'borders', 'bubbles', 'buddy'];
export const VOLUME_CHANNELS: VolumeChannel[] = ['game', 'menus', 'voices'];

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
		fastMusic: true,
		fastEffects: true,
		frame: 0,
		theme: 'dark',
		effects: 'auto',
		overlays: { ghosts: true, prints: true, stains: true, notes: true, borders: true, bubbles: true, buddy: true },
		volumes: { game: 1, menus: 1, voices: 1 },
		padmap: { ...DEFAULT_PADMAP }
	};
}

/** Effective volume (0..1) for a channel: master times its own, or 0 while muted. */
export function volumeOf(prefs: Pick<Prefs, 'muted' | 'volume' | 'volumes'>, channel: VolumeChannel): number {
	if (prefs.muted) return 0;
	return Math.min(1, Math.max(0, prefs.volume * prefs.volumes[channel]));
}

/** Resolves the Effects setting and the device's reduced-motion preference into calm/low flags. */
export function resolveEffects(mode: EffectsMode, deviceReduced: boolean): { calm: boolean; low: boolean } {
	return {
		calm: mode === 'calm' || mode === 'low' || deviceReduced,
		low: mode === 'low'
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
		const fastMusic = typeof parsed.fastMusic === 'boolean' ? parsed.fastMusic : base.fastMusic;
		const fastEffects = typeof parsed.fastEffects === 'boolean' ? parsed.fastEffects : base.fastEffects;
		const frame = Number.isInteger(parsed.frame) && parsed.frame! >= 0 && parsed.frame! <= FRAMES ? parsed.frame! : base.frame;
		const theme = THEMES.includes(parsed.theme as Theme) ? (parsed.theme as Theme) : base.theme;
		const effects: EffectsMode = EFFECTS_MODES.includes(parsed.effects as EffectsMode)
			? (parsed.effects as EffectsMode)
			: base.effects;
		const overlays: Overlays = { ...base.overlays };
		if (parsed.overlays && typeof parsed.overlays === 'object') {
			for (const k of OVERLAY_KEYS) {
				const v: unknown = parsed.overlays[k];
				if (typeof v === 'boolean') overlays[k] = v;
			}
		}
		const volumes: Volumes = { ...base.volumes };
		if (parsed.volumes && typeof parsed.volumes === 'object') {
			for (const k of VOLUME_CHANNELS) {
				const v: unknown = parsed.volumes[k];
				if (typeof v === 'number' && Number.isFinite(v)) volumes[k] = Math.min(1, Math.max(0, v));
			}
		}
		const padmap: PadMap = { ...DEFAULT_PADMAP };
		for (const b of BUTTON_ORDER) {
			const i = parsed.padmap?.[b];
			if (Number.isInteger(i) && i! >= 0) padmap[b] = i!;
		}
		return { shell, plastic, keymap, muted, volume, fastMusic, fastEffects, frame, theme, effects, overlays, volumes, padmap };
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
	if (typeof window !== 'undefined') {
		window.dispatchEvent(new Event('pppp:audio-prefs'));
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

export interface ResolvedShell {
	id: ShellId;
	body: string;
	body2?: string;
	shade: string;
	clear: boolean;
	sticker?: StickerId;
	btnTop?: string;
	btnFace?: string;
	abTop?: string;
	abFace?: string;
	light?: boolean;
}

export function resolveShell(shell: ShellId, plastic: Plastic, side: Side | null = null): ResolvedShell {
	if (shell === 'team') {
		const body = side === 'aqua' ? '#22c7ff' : side === 'magma' ? '#ff5a36' : '#3a3e5c';
		const shade = side === 'aqua' ? '#1592bd' : side === 'magma' ? '#c8361a' : '#23263d';
		const sticker: StickerId | undefined = side === 'aqua' ? 'aqua' : side === 'magma' ? 'magma' : undefined;
		return { id: 'team', body, shade, clear: plastic === 'clear', sticker };
	}
	const spec = SHELLS.find((s) => s.id === shell) ?? SHELLS[1];
	return {
		id: spec.id,
		body: spec.body,
		body2: spec.body2,
		shade: spec.shade,
		clear: plastic === 'clear',
		sticker: spec.sticker,
		btnTop: spec.btnTop,
		btnFace: spec.btnFace,
		abTop: spec.abTop,
		abFace: spec.abFace,
		light: spec.light
	};
}

/** The shell's colours as inline CSS, what Pad and Casing draw with. */
export const shellVars = (s: ResolvedShell) =>
	(
		[
			['body', s.body],
			['body2', s.body2],
			['shade', s.shade],
			['btn-top', s.btnTop],
			['btn-face', s.btnFace],
			['ab-top', s.abTop],
			['ab-face', s.abFace]
		] as const
	)
		.filter(([, v]) => v)
		.map(([k, v]) => `--shell-${k}: ${v}`)
		.join('; ');
