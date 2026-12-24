// The main war bar's state (docs/superpowers/specs/2026-12-24-war-bar-moments-design.md): the
// percentages on screen and the moment playing. The layout feeds it; the top bar and /play's bezel draw it.
import { tick } from 'svelte';
import type { Side } from './api.ts';
import { warMoment, type War, type WarMoment } from './motion.ts';

/** How long a moment is on screen, then how long your side beats dimly after a loss. */
const LASTS = { gain: 1700, loss: 2700 };
const LOW = 20_000;

class WarBarState {
	/** The percentages to draw; null until the first read. */
	pct = $state<War | null>(null);
	/** side: yours; from: your percentage before; n: its key. */
	moment = $state<(WarMoment & { side: Side; from: number; n: number }) | null>(null);
	side = $state<Side | null>(null);
	/** You lost ground a moment ago. */
	low = $state(false);
	#next: War | null = null;
	#n = 0;
	#over: ReturnType<typeof setTimeout> | undefined;
	#up: ReturnType<typeof setTimeout> | undefined;

	/** The live percentages, as often as they are read. A hidden tab waits for seen(). */
	see(next: War, side: Side | null) {
		this.#next = next;
		this.side = side;
		this.seen();
	}

	/** Brings the bar to the last percentages seen, with one moment for the whole change. */
	seen = () => {
		const next = this.#next;
		if (!next || document.hidden) return;
		const was = this.pct;
		if (was && was.magma === next.magma && was.aqua === next.aqua) return;
		const m = was && this.side ? warMoment(was, next, this.side) : null;
		if (m && this.moment) {
			// One is playing: a reflow without it, so the CSS animations start over.
			this.moment = null;
			tick().then(() => {
				void document.body.offsetWidth;
				this.seen();
			});
			return;
		}
		this.pct = next;
		if (!m) return;
		this.moment = { ...m, side: this.side!, from: was![this.side!], n: ++this.#n };
		clearTimeout(this.#over);
		clearTimeout(this.#up);
		this.#over = setTimeout(() => (this.moment = null), LASTS[m.kind]);
		this.low = m.kind === 'loss';
		if (this.low) this.#up = setTimeout(() => (this.low = false), LASTS.loss + LOW);
	};
}

export const war = new WarBarState();
