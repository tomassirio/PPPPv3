// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s) and keeps the last message of each kind the pages read.
import { liveSocket, type Ground, type Hello, type Here } from './api.ts';
import { mergeGround } from './ground.ts';

class Live {
	hello = $state<Hello | null>(null);
	here = $state<Here | null>(null);
	/** What lies on your map (notes; stains with plan 5), merged from "ground" parts. */
	ground = $state<Ground>({ map: '' });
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
		this.#wait = 1000;
		clearTimeout(this.#timer);
		this.#ws?.close();
		this.#ws = undefined;
		this.hello = this.here = null;
		this.ground = { map: '' };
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
			} else if (m?.t === 'here') {
				this.here = m;
				if (m.map !== this.ground.map) this.ground = { map: m.map }; // left the map: its things go
			} else if (m?.t === 'ground') this.ground = mergeGround(this.ground, this.here, m);
		};
		ws.onclose = () => {
			if (!this.#on || this.#ws !== ws) return;
			this.here = null; // a brain restart: ghosts come back with the next here
			this.ground = { map: '' };
			this.#timer = setTimeout(() => this.#open(), this.#wait);
			this.#wait = Math.min(this.#wait * 2, 30_000);
		};
	}
}

export const live = new Live();
