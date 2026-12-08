// Keyboard and gamepad to GBA buttons. Each source reports changes only; the page sends them.

export type Button = 'a' | 'b' | 'select' | 'start' | 'right' | 'left' | 'up' | 'down' | 'r' | 'l' | 'fast';
export type Press = (b: Button, down: boolean) => void;

export const keyboard: Record<string, Button> = {
	ArrowUp: 'up',
	ArrowDown: 'down',
	ArrowLeft: 'left',
	ArrowRight: 'right',
	KeyZ: 'a',
	KeyX: 'b',
	Enter: 'start',
	Backspace: 'select',
	KeyA: 'l',
	KeyS: 'r'
};

/** Listens to the keyboard until the returned function is called. */
export function listenKeyboard(press: Press, map: Record<string, Button> = keyboard): () => void {
	const on = (down: boolean) => (e: KeyboardEvent) => {
		const b = map[e.code];
		if (!b || e.metaKey || e.ctrlKey || (e.target as Element).closest?.('a, input, dialog, textarea, button:not(.pad button)')) return;
		e.preventDefault();
		if (!e.repeat) press(b, down);
	};
	const d = on(true),
		u = on(false);
	addEventListener('keydown', d);
	addEventListener('keyup', u);
	return () => {
		removeEventListener('keydown', d);
		removeEventListener('keyup', u);
	};
}

// Standard Gamepad mapping: face buttons (bottom = A, right = B), shoulders, select/start, d-pad.
const pad: [number, Button][] = [
	[0, 'a'], [1, 'b'], [4, 'l'], [5, 'r'], [8, 'select'], [9, 'start'],
	[12, 'up'], [13, 'down'], [14, 'left'], [15, 'right']
];

/** Polls every gamepad once an animation frame (the left stick counts as the d-pad). */
export function listenGamepads(press: Press): () => void {
	const held = new Set<Button>();
	let raf = 0;
	const poll = () => {
		const now = new Set<Button>();
		for (const g of navigator.getGamepads()) {
			if (!g || g.mapping !== 'standard') continue;
			for (const [i, b] of pad) if (g.buttons[i]?.pressed) now.add(b);
			const [x = 0, y = 0] = g.axes;
			if (x < -0.5) now.add('left');
			if (x > 0.5) now.add('right');
			if (y < -0.5) now.add('up');
			if (y > 0.5) now.add('down');
		}
		for (const b of now) if (!held.has(b)) press(b, true);
		for (const b of held) if (!now.has(b)) press(b, false);
		held.clear();
		for (const b of now) held.add(b);
		raf = requestAnimationFrame(poll);
	};
	raf = requestAnimationFrame(poll);
	return () => cancelAnimationFrame(raf);
}
