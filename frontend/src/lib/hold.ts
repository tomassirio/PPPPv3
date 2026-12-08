// Holding A ~0.7 s while free and standing still opens the note composer (social spec, "The
// composer"). The press still reaches the game: if it talked to someone, free goes false and nothing
// opens.
import type { Button } from './input.ts';

export const HOLD_MS = 700;
const DIRS: Button[] = ['up', 'down', 'left', 'right'];

export class HoldA {
	#timer: ReturnType<typeof setTimeout> | undefined;
	#dirs = new Set<Button>();
	#free: () => boolean;
	#open: () => void;

	/** free: whether the Pib stands free in the overworld now; open: what a full hold does. */
	constructor(free: () => boolean, open: () => void) {
		this.#free = free;
		this.#open = open;
	}

	/** Every game button change, as the page sends it. */
	press(b: Button, down: boolean) {
		if (DIRS.includes(b)) {
			if (down) {
				this.#dirs.add(b);
				this.cancel(); // walking, not standing
			} else this.#dirs.delete(b);
			return;
		}
		if (b !== 'a') return;
		this.cancel();
		if (!down || this.#dirs.size || !this.#free()) return;
		this.#timer = setTimeout(() => {
			this.#timer = undefined;
			if (this.#free() && !this.#dirs.size) this.#open();
		}, HOLD_MS);
	}

	cancel() {
		clearTimeout(this.#timer);
		this.#timer = undefined;
	}
}
