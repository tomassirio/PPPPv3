// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s) and keeps the last message of each kind the pages read.
import { liveSocket, type Hello, type Here } from './api.ts';

class Live {
	hello = $state<Hello | null>(null);
	here = $state<Here | null>(null);
	#ws: WebSocket | undefined;
	#on = false;
	#wait = 1000;
	#timer: ReturnType<typeof setTimeout> | undefined;

	start() {
		if (this.#on) return;
		this.#on = true;
		this.#open();
	}

	stop() {
		this.#on = false;
		clearTimeout(this.#timer);
		this.#ws?.close();
		this.#ws = undefined;
		this.hello = this.here = null;
	}

	#open() {
		const ws = (this.#ws = liveSocket());
		ws.onopen = () => (this.#wait = 1000);
		ws.onmessage = (e) => {
			let m;
			try {
				m = JSON.parse(e.data);
			} catch {
				return; // not ours: ignore, never break the socket
			}
			if (m?.t === 'hello') this.hello = m;
			else if (m?.t === 'here') this.here = m;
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
