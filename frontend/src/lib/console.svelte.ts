// Persistent console stream & speaker session for /play.
// Keeps the GBA WebSocket, decoded framebuffer, and Web Audio Speaker warm for a short grace
// period when browsing menu screens so swiping back to /play is instantaneous (no black screen,
// no "Connecting…" flash, no audio drop, and beat-locked crossfade with Cinder & Reef's choir).

import * as brain from './api.ts';
import { Speaker } from './audio.ts';
import type { Button } from './input.ts';
import { live } from './live.svelte.ts';
import { music, SHOW_FADE_SEC } from './music.svelte.ts';
import { loadPrefs, volumeOf } from './prefs.ts';
import { camOf, CAM_LEN, Frames, H, W, type Cam, type Status } from './screen.ts';
import { stoodIn } from './turf.ts';
import { tintOf } from './tint.ts';

const PARK_MS = 90_000; // close background socket after 90 s away from /play

export interface PlayHooks {
	onPulse: () => void;
	onToast: (text: string) => void;
	onStanding: (standing: { zone: string; off: boolean } | null, zoneName: string) => void;
	isDying: () => boolean;
}

class PlaySession {
	status = $state<Status>('connecting');
	ready = $state(false);
	closed = $state({ title: '', line: '' });
	lastData = $state(Date.now());
	run = $state<brain.Run | null>(null);
	standing = $state<{ zone: string; off: boolean } | null>(null);
	zoneName = $state('');

	readonly speaker = new Speaker();

	private ws?: WebSocket;
	private frames?: Frames;
	private lastPixels?: Uint8ClampedArray;
	private lastCam: Cam | null = null;
	private camKey = '';
	private chain = Promise.resolve();

	private mounted = false;
	private ctx?: CanvasRenderingContext2D;
	private image?: ImageData;
	private hooks?: PlayHooks;
	private parkTimer?: ReturnType<typeof setTimeout>;
	private desiredFast = false;

	constructor() {
		if (typeof window !== 'undefined') {
			const sync = () => {
				const p = loadPrefs();
				this.speaker.setMuted(p.muted);
				this.speaker.setVolume(volumeOf(p, 'game'));
			};
			window.addEventListener('pppp:audio-prefs', sync);
			window.addEventListener('storage', sync);
			const wake = () => {
				if (this.mounted && !loadPrefs().muted) {
					this.speaker.start();
				}
			};
			window.addEventListener('pointerup', wake, { passive: true });
			window.addEventListener('keydown', wake, { passive: true });
		}
		if (typeof document !== 'undefined') {
			document.addEventListener('visibilitychange', () => {
				if (document.hidden && !this.mounted && this.ws) {
					this.park();
				}
			});
		}
	}

	/** Unlocks/resumes the game Speaker synchronously inside a user gesture (e.g. clicking Play). */
	wakeAudio() {
		const p = loadPrefs();
		const v = volumeOf(p, 'game');
		if (v <= 0) return;
		this.speaker.setMuted(false);
		this.speaker.setVolume(v);
		this.speaker.start();
	}

	/** Binds /play's canvas & UI callbacks. Paints the last frame immediately and reuses any warm socket. */
	attach(canvas: HTMLCanvasElement, hooks: PlayHooks) {
		this.clearParkTimer();
		this.hooks = hooks;
		const ctx = canvas.getContext('2d')!;
		this.ctx = ctx;
		this.image = ctx.createImageData(W, H);

		if (this.lastPixels) {
			this.image.data.set(this.lastPixels);
			ctx.putImageData(this.image, 0, 0);
		}
		if (this.lastCam) live.cam = this.lastCam;
		if (this.standing) hooks.onStanding(this.standing, this.zoneName);

		const p = loadPrefs();
		this.speaker.setMuted(p.muted);
		this.speaker.setVolume(volumeOf(p, 'game'));
		if (!p.muted) {
			this.speaker.start();
		}
		this.mounted = true;
		this.syncDuck();
	}

	/** Keeps the socket & speaker warm (at 1× speed, silently ducked) while the user browses menus. */
	detach() {
		this.mounted = false;
		this.ctx = undefined;
		this.image = undefined;
		this.hooks = undefined;
		this.syncDuck();

		if (this.ws && this.ws.readyState === WebSocket.OPEN) {
			// Drop to 1× speed in the background so the live GBA BGM stays beat-locked to Cinder & Reef.
			if (this.desiredFast) {
				this.send('fast', false);
			}
			this.speaker.setFastMusic(false);
			this.clearParkTimer();
			this.parkTimer = setTimeout(() => this.park(), PARK_MS);
		} else {
			music.leavePlay();
		}
	}

	/** Syncs Speaker ducking whenever mounted state or mobile side-menu choir state changes. */
	syncDuck() {
		this.speaker.setDucked(!this.mounted || music.duckPlay || music.onShow, music.onShow ? SHOW_FADE_SEC : undefined);
	}

	setFast(on: boolean) {
		this.desiredFast = on;
		if (this.mounted) this.send('fast', on);
	}

	send(b: Button, down: boolean): boolean {
		if (this.ws?.readyState === WebSocket.OPEN) {
			this.ws.send(JSON.stringify({ b, d: down }));
			return true;
		}
		return false;
	}

	/** Connects /ws/play if not already connected (or reconnects after a drop/park). */
	ensureConnected(run: brain.Run, fast: boolean, force = false) {
		this.run = run;
		this.desiredFast = fast;
		if (!force && this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) {
			if (this.ws.readyState === WebSocket.OPEN) {
				this.send('fast', fast);
			}
			return;
		}
		this.connect(run, fast);
	}

	private connect(run: brain.Run, fast: boolean) {
		this.closeSocketOnly();
		this.run = run;
		this.desiredFast = fast;
		const frames = new Frames();
		this.frames = frames;
		this.chain = Promise.resolve();
		this.camKey = '';
		this.status = 'connecting';
		this.ready = false;
		this.closed = { title: '', line: '' };

		const ws = brain.playSocket();
		this.ws = ws;
		ws.binaryType = 'arraybuffer';
		ws.onopen = () => {
			if (this.ws !== ws) return;
			ws.send(JSON.stringify({ b: 'fast', d: this.mounted ? this.desiredFast : false }));
		};
		ws.onmessage = (e) => {
			if (this.ws !== ws) return;
			if (typeof e.data === 'string') {
				let m;
				try {
					m = JSON.parse(e.data) ?? {};
				} catch {
					return;
				}
				this.hooks?.onPulse();
				if (m.status === 'restarting') {
					this.status = 'restarting';
					this.ready = false;
				}
				if (m.toast) this.hooks?.onToast(m.toast);
				if (typeof m.music === 'number' && this.run) {
					const offsetMs = typeof m.musicMs === 'number' ? m.musicMs : undefined;
					this.speaker.setSong(this.run.game, m.music, offsetMs);
					music.setGameSong(this.run.game, m.music, offsetMs);
				}
				if (typeof m.fx === 'number' && this.run) this.speaker.hear(this.run.game, m);
				if (typeof m.zone === 'string' && tintOf(m) !== undefined) {
					this.standing = stoodIn(this.standing, m.zone);
					if (m.zone && typeof m.name === 'string') this.zoneName = m.name;
					this.hooks?.onStanding(this.standing, this.zoneName);
				}
				return;
			}
			const msg = new Uint8Array(e.data);
			this.lastData = Date.now();
			if (msg[0] === 0x56 /* V */) {
				this.status = 'playing';
				if (!this.ready) this.ready = true;
				const v = msg.subarray(1);
				this.chain = this.chain
					.then(() => frames.apply(v))
					.then((px) => {
						if (this.frames !== frames) return;
						if (!this.lastPixels || this.lastPixels.length !== px.length) {
							this.lastPixels = new Uint8ClampedArray(px.length);
						}
						this.lastPixels.set(px);
						if (this.mounted && this.ctx && this.image) {
							this.image.data.set(px);
							this.ctx.putImageData(this.image, 0, 0);
						}
						const k = v.subarray(1, 1 + CAM_LEN).join();
						if (k !== this.camKey) {
							this.camKey = k;
							this.lastCam = camOf(v);
							if (this.mounted) live.cam = this.lastCam;
						}
					});
			} else if (msg[0] === 0x41 /* A */) {
				this.speaker.push(e.data.slice(1));
			}
		};
		ws.onclose = (e) => {
			if (this.ws !== ws) return;
			this.ws = undefined;
			this.ready = false;
			this.speaker.setSong('', 0);
			this.speaker.clearEffects();
			if (this.mounted) live.cam = null;
			if (!this.mounted || this.hooks?.isDying() || live.gameOver) return;
			this.status = 'closed';
			this.closed =
				e.code === 1006
					? { title: 'Lost the connection', line: 'Check your network, then reconnect.' }
					: { title: 'Your Game Boy went away', line: e.reason };
		};
	}

	/** Gracefully closes an idle background console while keeping lastPixels & menu choir singing. */
	private park() {
		this.clearParkTimer();
		if (this.mounted) return;
		music.leavePlay();
		this.closeSocketOnly();
		this.speaker.close();
		this.ready = false;
		this.status = 'connecting';
	}

	/** Full teardown (sign out, start over, game over): drops socket, audio, and cached frame. */
	disconnect(clearFrame = true) {
		this.clearParkTimer();
		this.closeSocketOnly();
		this.speaker.close();
		this.ready = false;
		this.status = 'connecting';
		this.closed = { title: '', line: '' };
		if (clearFrame) {
			this.lastPixels = undefined;
			this.lastCam = null;
			this.standing = null;
			this.zoneName = '';
			this.run = null;
		}
	}

	private closeSocketOnly() {
		const ws = this.ws;
		this.ws = undefined;
		if (ws) {
			ws.onclose = null;
			ws.onmessage = null;
			ws.close();
		}
	}

	private clearParkTimer() {
		if (this.parkTimer) {
			clearTimeout(this.parkTimer);
			this.parkTimer = undefined;
		}
	}
}

export const playSession = new PlaySession();
