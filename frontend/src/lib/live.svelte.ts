// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s), keeps the last hello and here, what lies on your map, the bell's unread
// count and its bubbles, and hands every chat line and delete to whoever listens (the chat panel, the bubbles).
import { alerts, liveSocket, type Alert, type Del, type DexFirst, type Ground, type Hello, type Here, type Line } from './api.ts';
import { alertHref, stack, type Bubble } from './alerts.ts';
import { firstLine } from './dex.ts';
import { mergeGround } from './ground.ts';

class Live {
	hello = $state<Hello | null>(null);
	here = $state<Here | null>(null);
	/** What lies on your map (notes; stains with plan 5), merged from "ground" parts. */
	ground = $state<Ground>({ map: '' });
	#listeners = new Set<(m: Line | Del) => void>();
	unread = $state(0);
	bubbles = $state<Bubble[]>([]); // newest on top, two at most, 8 s each
	/** Counts server-first catches since the tab opened: the Pokédex reads itself again when it moves. */
	dexFirsts = $state(0);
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
		this.ground = { map: '' };
		this.unread = 0;
		this.bubbles = [];
	}

	#bubble(b: Bubble) {
		this.bubbles = stack(this.bubbles, b);
		setTimeout(() => (this.bubbles = this.bubbles.filter((x) => x.id !== b.id)), 8000);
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
			} else if (m?.t === 'here') {
				this.here = m;
				if (m.map !== this.ground.map) this.ground = { map: m.map }; // left the map: its things go
			} else if (m?.t === 'ground') this.ground = mergeGround(this.ground, this.here, m);
			else if (m?.t === 'line' || m?.t === 'del') for (const fn of this.#listeners) fn(m);
			else if (m?.t === 'alert') {
				const a: Alert = m;
				this.unread++;
				this.#bubble({ id: a.id, kind: a.kind, text: a.text, href: alertHref(a) ?? '/alerts' });
			} else if (m?.t === 'title' && this.hello)
				// a new title: no alert row, a bubble to your trainer card. Negative ids never meet an alert's.
				this.#bubble({ id: -Date.now(), kind: 'title', text: `You are now ${m.title} (${m.grade})`, href: `/trainer/${this.hello.me.pib}` });
			else if (m?.t === 'dex_first') {
				const f: DexFirst = m; // everyone hears it; no alert row
				this.dexFirsts++;
				this.#bubble({ id: -Date.now(), kind: 'dex', text: firstLine(f), href: `/dex?n=${f.species}`, side: f.side });
			}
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
