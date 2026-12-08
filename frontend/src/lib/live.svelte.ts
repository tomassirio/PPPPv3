// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s) and keeps the last message of each kind the pages read, the bell's unread
// count and its bubbles.
import { alerts, liveSocket, type Alert, type Hello, type Here } from './api.ts';
import { stack } from './alerts.ts';

class Live {
	hello = $state<Hello | null>(null);
	here = $state<Here | null>(null);
	unread = $state(0);
	bubbles = $state<Alert[]>([]); // newest on top, two at most, 8 s each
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
		this.unread = 0;
		this.bubbles = [];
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
				alerts().then((p) => (this.unread = p.unread), () => {}); // what came while we were away
			} else if (m?.t === 'here') this.here = m;
			else if (m?.t === 'alert') {
				const { t: _, ...a } = m;
				this.unread++;
				this.bubbles = stack(this.bubbles, a);
				setTimeout(() => (this.bubbles = this.bubbles.filter((b) => b.id !== a.id)), 8000);
			}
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
