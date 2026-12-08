// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s), keeps the last hello and here, and hands every chat line and delete to
// whoever listens (the chat panel, the bubbles).
import { liveSocket, type Del, type Hello, type Here, type Line } from './api.ts';

class Live {
	hello = $state<Hello | null>(null);
	here = $state<Here | null>(null);
	#listeners = new Set<(m: Line | Del) => void>();
	#ws: WebSocket | undefined;
	#on = false;
	#wait = 1000;
	#timer: ReturnType<typeof setTimeout> | undefined;

	start() {
		if (this.#on) return;
		this.#on = true;
		this.#open();
	}

	/** Calls fn with every line and del from now on; the returned function stops it. */
	listen(fn: (m: Line | Del) => void): () => void {
		this.#listeners.add(fn);
		return () => this.#listeners.delete(fn);
	}

	stop() {
		this.#on = false;
		this.#wait = 1000;
		clearTimeout(this.#timer);
		this.#ws?.close();
		this.#ws = undefined;
		this.hello = this.here = null;
	}

	#open() {
		const ws = (this.#ws = liveSocket());
		ws.onmessage = (e) => {
			if (this.#ws !== ws) return;
			let m;
			try {
				m = JSON.parse(e.data);
			} catch {
				return; // not ours: ignore, never break the socket
			}
			if (m?.t === 'hello') {
				this.hello = m;
				this.#wait = 1000; // the brain took us, not just the TCP handshake
			} else if (m?.t === 'here') this.here = m;
			else if (m?.t === 'line' || m?.t === 'del') for (const fn of this.#listeners) fn(m);
		};
		ws.onclose = () => {
			if (!this.#on || this.#ws !== ws) return;
			this.here = null; // a brain restart: ghosts come back with the next here
			this.#timer = setTimeout(() => this.#open(), this.#wait);
			this.#wait = Math.min(this.#wait * 2, 30_000);
		};
	}
}

export const live = new Live();
