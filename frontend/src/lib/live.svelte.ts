// The site-wide live socket (/ws/live): one per tab while signed in. It reconnects with backoff
// (1 s doubling to 30 s), keeps the last hello and here, what lies on your map, the bell's unread
// count and its bubbles, and hands every chat line and delete to whoever listens (the chat panel, the bubbles).
import { alerts, liveSocket, myHelp, type Advice, type FoeCard, type LearnCard, type ShownMark, type Alert, type Del, type DexFirst, type GiftNews, type GiftsWaiting, type Ground, type Hello, type Here, type Invasion, type Line, type LinkInvite, type NuzlockePanel, type Progress, type Side, type WhatNow } from './api.ts';
import { asks, bubblesOn, card, giftCard, rank, stack, type Bubble } from './alerts.ts';
import type { ChatEvent } from './chat.ts';
import { firstLine } from './dex.ts';
import { HANDHELD } from './handheld.svelte.ts';
import { swings } from './motion.ts';
import { takePart } from './ground.ts';
import { toneBook } from './tones.svelte.ts';
import { storyBeat } from './story.ts';
import type { Cam } from './screen.ts';

class Live {
	hello = $state<Hello | null>(null);
	/** The turf points you won last; n counts them, so an equal one still shows. */
	earned = $state<{ points: number; source: string; zone: string; n: number } | null>(null);
	here = $state<Here | null>(null);
	/** Your picture as just picked on your card, for the rail and the menus; '' until then. */
	picture = $state('');
	/** What lies on your map (notes; stains with plan 5), merged from "ground" parts. */
	ground = $state<Ground>({ map: '' });
	/** The camera of the frame on /play's screen, set with each frame drawn: the ground layers follow it. */
	cam = $state.raw<Cam | null>(null);
	#listeners = new Set<(m: Line | Del) => void>();
	unread = $state(0);
	/** The bell (8d): ring counts live alerts (the badge pops on each), swing team alerts that bubbled
	 * (the bell swings, at most once a minute). */
	ring = $state(0);
	swing = $state(0);
	#swungAt = 0;
	/** Every bubble on screen, in order (alerts.ts stack). Each leaves when its count runs out: whoever
	 * shows it (Notice) calls drop. */
	bubbles = $state<Bubble[]>([]);
	/** Where a phone shows the Cable Club's invites and invasions (Notices). */
	noticeDock = $state<HTMLElement>();
	#key = 0;
	/** Counts server-first catches since the tab opened: the Pokédex reads itself again when it moves. */
	dexFirsts = $state(0);
	/** The war bar's push: the live map share as the brain read it after points or a tick, the sides
	 * that just earned (they splash), n counting pushes. live is null until the first one. */
	ink = $state<{ live: Record<Side, number> | null; sides: Side[]; n: number }>({ live: null, sides: [], n: 0 });
	/** Admin → War preview: Magma's share in percent on this screen only (Aqua the rest), until cleared or a reload. */
	warPreview = $state<number | null>(null);
	/** Incremented on every message from the brain (/ws/live), used by the SP yellow activity LED. */
	brainTick = $state(0);
	/** Incremented when Cable Club rooms or sessions change on the brain. */
	linkTick = $state(0);
	/** Live party pushed from the brain on every change (HP, level, species, order); null until first push or after reset. */
	party = $state<Progress['party'] | null>(null);
	/** Incremented when the brain changed your party (the Nuzlocke rules took some out, refilled it, or reset): /play reloads it. */
	partyTick = $state(0);
	/** Incremented when your title (and so maybe your grade) changed: /play reads the board and plays the tier-up. */
	titleTick = $state(0);
	/** Latest overworld invasion update involving this Pib. */
	invasion = $state<Invasion | null>(null);
	/** The newest answer to an invite you sent: who, and whether they joined (the Cable Club toasts it). */
	inviteReply = $state<{ invite: LinkInvite; accepted: boolean; n: number } | null>(null);
	/** Gifts waiting for you to be free on the overworld (/play's notice); each one landing takes one off. */
	giftsWaiting = $state(0);
	/** News since the tab opened that is no alert, for the chat log: server firsts, records, story steps, gifts. */
	landed = $state<ChatEvent[]>([]);
	/** The brain's next story step for this save (What now?), pushed on change and on connect. */
	whatNow = $state<WhatNow | null>(null);
	/** A Rookie's battle advice, while a battle is on. */
	battle = $state<Advice | null>(null);
	/** The foe card: who you are fighting, while a wild or trainer battle is on (every mode). */
	foe = $state<FoeCard | null>(null);
	/** The personality of the one under the cursor of the battle's party screen; 0: none. */
	hover = $state(0);
	/** The move-learning companion card: active while teaching a Pokémon a new move. */
	learn = $state<LearnCard | null>(null);
	/** USOABDNTT: the area panel and the Pokémon still to name (null: not a USOABDNTT run, or cleared). */
	nuzlocke = $state<NuzlockePanel | null>(null);
	/** Veterans: a milestone reached or a reward landed; the page reads itself again when it moves. */
	veteransTick = $state(0);
	/** Counts deaths since the tab opened: the Graveyard reads itself again when it moves. */
	/** The USOABDNTT run just ended: the layout goes to the Game over screen. */
	gameOver = $state(false);
	/** An admin deleted this Pib's progress: the layout sends the tab to /start. */
	startOver = $state(false);
	/** Help me: your side's open requests, pib to when each ends; one leaves at its end by itself. */
	help = $state<Record<number, string>>({});
	#helpEnds = new Map<number, ReturnType<typeof setTimeout>>();
	/** Help me: teammates' marks on your screen, each until its fade ends (whoever shows it calls unmark). */
	marks = $state<ShownMark[]>([]);
	#late = false; // a hello came before: the next one is a reconnect
	#ws: WebSocket | undefined;
	#on = false;
	#wait = 1000;
	#timer: ReturnType<typeof setTimeout> | undefined;
	#wake = () => {
		if (!this.#on || (typeof document !== 'undefined' && document.hidden)) return;
		if (!this.#ws || this.#ws.readyState === WebSocket.CLOSED || this.#ws.readyState === WebSocket.CLOSING) {
			clearTimeout(this.#timer);
			this.#timer = undefined;
			this.#wait = 1000;
			this.#open();
		}
	};

	start() {
		if (this.#on) return;
		this.#on = true;
		if (typeof document !== 'undefined') document.addEventListener('visibilitychange', this.#wake);
		if (typeof window !== 'undefined') window.addEventListener('online', this.#wake);
		this.#open();
	}

	/** Calls fn with every line and del from now on; the returned function stops it. */
	listen(fn: (m: Line | Del) => void): () => void {
		this.#listeners.add(fn);
		return () => this.#listeners.delete(fn);
	}

	stop() {
		this.#on = false;
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', this.#wake);
		if (typeof window !== 'undefined') window.removeEventListener('online', this.#wake);
		this.#wait = 1000;
		clearTimeout(this.#timer);
		this.#ws?.close();
		this.#ws = undefined;
		this.hello = this.here = null;
		this.ground = { map: '' };
		this.unread = 0;
		this.giftsWaiting = 0;
		this.landed = [];
		this.whatNow = null;
		this.battle = null;
		this.foe = null;
		this.hover = 0;
		this.learn = null;
		this.nuzlocke = null;
		this.party = null;
		this.gameOver = false;
		this.bubbles = [];
		for (const t of this.#helpEnds.values()) clearTimeout(t);
		this.#helpEnds.clear();
		this.help = {};
		this.marks = [];
		this.#late = false;
	}

	/** Puts a bubble on screen (alerts and firsts come by themselves; /play adds chat lines). /play on a
	 * desktop shows the chat log all along: there news is its line only. logged: the log gets a line. */
	bubble(b: Omit<Bubble, 'key'>, logged = !asks(b) && ['dex', 'record', 'story', 'gift'].includes(b.kind)) {
		const key = ++this.#key;
		if (logged) this.landed = [...this.landed, { key: `news:${key}`, at: new Date().toISOString(), text: b.title, side: b.side, href: b.href }].slice(-20);
		if (rank(b) === 2 && location.pathname === '/play' && !matchMedia(HANDHELD).matches) return;
		this.bubbles = stack(this.bubbles, { ...b, key });
	}

	drop(key: number) {
		this.bubbles = this.bubbles.filter((b) => b.key !== key);
	}

	/** Sets pib's request open until then, or closed (null, or a time gone). */
	asking(pib: number, until: string | null) {
		clearTimeout(this.#helpEnds.get(pib));
		const left = until ? Date.parse(until) - Date.now() : 0;
		const { [pib]: _, ...rest } = this.help;
		this.help = left > 0 ? { ...rest, [pib]: until! } : rest;
		if (left <= 0) this.bubbles = this.bubbles.filter((b) => b.kind !== 'help' || b.href !== `/team/watch?pib=${pib}`); // answered or over
		if (left > 0) this.#helpEnds.set(pib, setTimeout(() => this.asking(pib, null), left));
	}

	/** A mark still worth showing: a tab off /play gets them too, and they must not burst out on return. */
	fresh = (m: ShownMark) => Date.now() - (m.at ?? Date.now()) < 4000;

	unmark(key: number) {
		this.marks = this.marks.filter((m) => m.key !== key);
	}

	/** After a reconnect, closings and openings may have been missed: ask again for your own request, and drop others' that ran out. */
	#catchUp(me: number) {
		myHelp().then((r) => this.asking(me, r?.until ?? null), () => {});
		for (const [pib, until] of Object.entries(this.help)) if (Date.parse(until) <= Date.now()) this.asking(Number(pib), null);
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
			this.brainTick++;
			if (m?.t === 'hello') {
				this.hello = m;
				this.#wait = 1000; // the brain took us, not just the TCP handshake
				alerts().then((p) => (this.unread = p.unread), () => {}); // what came while we were away
				toneBook.load(); // and the tones of the Pibs who joined meanwhile
				if (this.#late) this.#catchUp(m.me.pib);
				this.#late = true;
			} else if (m && takePart(this, m)) {
				// here and ground: what lies on your map (a new map drops the last one's)
			} else if (m?.t === 'line' || m?.t === 'del') {
				if (m.t === 'del') this.bubbles = this.bubbles.filter((b) => b.lineId !== m.id);
				for (const fn of this.#listeners) fn(m);
			} else if (m?.t === 'alert') {
				const a: Alert = m;
				this.unread++;
				this.ring++;
				// On /play, DMs and mentions are the chat's edge bubbles (they come as lines).
				const shows = bubblesOn(a, location.pathname);
				if (shows) this.bubble({ kind: a.kind, ...card(a) });
				if (swings(a.kind, shows, this.#swungAt, Date.now())) {
					this.#swungAt = Date.now();
					this.swing++;
				}
			} else if (m?.t === 'title' && this.hello) {
				// a new title, so a new grade: /play plays the tier-up; the bell's tier alert (with Replay) tells the rest
				this.titleTick++;
			} else if (m?.t === 'dex_first') {
				const f: DexFirst = m; // everyone hears it; no alert row
				this.dexFirsts++;
				this.bubble({ kind: 'dex', title: firstLine(f), line: '', action: 'Open Dex', href: `/dex?n=${f.species}`, side: f.side });
			} else if (m?.t === 'tone') {
				toneBook.add(m); // a Pib took a side: their name's shade, no bubble
			} else if (m?.t === 'gift') {
				const g: GiftNews = m; // a claimed reward landed in your PC, or waits for room
				if (!g.full) this.bubbles = this.bubbles.filter((b) => b.kind !== 'gift' || !asks(b)); // there is room again
				this.bubble({ kind: 'gift', ...giftCard(g, !g.full) }, g.full || !g.from); // a mentor's is an alert in the log already, until it finds no room
				if (!g.full) this.giftsWaiting = Math.max(0, this.giftsWaiting - 1);
			} else if (m?.t === 'gifts_waiting') {
				const w: GiftsWaiting = m;
				this.giftsWaiting = w.n;
			} else if (m?.t === 'whatnow') {
				const prev = this.whatNow?.step;
				const next = m as WhatNow;
				this.whatNow = next;
				if (prev && prev !== next.step && this.hello?.me.game && this.hello?.me.side) {
					const beat = storyBeat(prev, this.hello.me.game, this.hello.me.side);
					if (beat) this.bubble({ kind: 'story', title: beat.title, line: beat.line, chip: beat.chip, mood: beat.mood, action: '', href: null });
				}
			} else if (m?.t === 'battle') {
				this.battle = m.on ? (m as Advice) : null;
			} else if (m?.t === 'foe') {
				const f: FoeCard = m;
				this.foe = f.on && f.foes?.length ? f : null;
			} else if (m?.t === 'earned') {
				this.earned = { points: m.points, source: m.source, zone: m.zone, n: (this.earned?.n ?? 0) + 1 };
			} else if (m?.t === 'hover') {
				this.hover = m.personality ?? 0;
			} else if (m?.t === 'learn') {
				const l: LearnCard = m;
				this.learn = l.on && l.mon && l.newMove ? l : null;
			} else if (m?.t === 'nuzlocke') {
				const n: NuzlockePanel = m;
				this.nuzlocke = n.on ? n : null;
			} else if (m?.t === 'veterans') {
				this.veteransTick++;
			} else if (m?.t === 'party') {
				if (Array.isArray(m.party)) {
					this.party = m.party as Progress['party'];
				} else {
					this.party = null;
					this.partyTick++;
				}
			} else if (m?.t === 'gameover') {
				this.nuzlocke = null;
				this.foe = null;
				this.hover = 0;
				this.battle = null;
				this.learn = null;
				this.whatNow = null;
				this.party = null;
				this.gameOver = true;
			} else if (m?.t === 'startover') {
				this.nuzlocke = null;
				this.foe = null;
				this.hover = 0;
				this.battle = null;
				this.learn = null;
				this.whatNow = null;
				this.party = null;
				this.startOver = true;
			} else if (m?.t === 'help') {
				this.asking(m.pib, m.open ? m.until : null);
			} else if (m?.t === 'mark') {
				// ponytail: at most 60 on screen; a hidden tab runs no fades, so the oldest go first.
				this.marks = [...this.marks.filter(this.fresh), { kind: m.kind, points: m.points, from: m.from, key: ++this.#key, at: Date.now() }].slice(-60);
			} else if (m?.t === 'turf' && m.live) {
				this.ink = { live: m.live, sides: m.sides ?? [], n: this.ink.n + 1 };
			} else if (m?.t === 'link' || m?.t === 'link_invite') {
				this.linkTick++;
			} else if (m?.t === 'link_invite_reply' && m.invite) {
				this.inviteReply = { invite: m.invite as LinkInvite, accepted: !!m.accepted, n: (this.inviteReply?.n ?? 0) + 1 };
			} else if (m?.t === 'invasion' && m.invasion) {
				this.invasion = m.invasion as Invasion;
				this.linkTick++;
			} else if (m?.t === 'cooldown_reset' && this.here) {
				const target = Number(m.pib || 0);
				this.here = {
					...this.here,
					pibs: this.here.pibs.map((g) => (target === 0 || g.pib === target ? { ...g, cooldownUntil: undefined } : g))
				};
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
