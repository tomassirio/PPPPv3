// The console's sound: s16le mono at 32768 Hz, fed to an AudioWorklet (static/audio-worklet.js)
// that keeps a small buffer against network jitter. When 1× music in 4× mode is active, the live
// emulator stream is muted and replaced with the current BGM track rendered at 1× from the ROM.

import { musicURL, type Game } from './api.ts';

export const SAMPLE_RATE = 32768;

interface CachedTrack {
	buffer: AudioBuffer;
	loops: boolean;
	loopStart: number;
	loopEnd: number;
}

const MAX_CACHE = 20;
const FADE_SEC = 0.12;

export class Speaker {
	private ctx?: AudioContext;
	private node?: AudioWorkletNode;
	private emuGain?: GainNode;
	private gain?: GainNode;
	private starting?: Promise<void>;
	private muted = false;
	private volume = 0.85;

	// 1× jukebox state (used when fastMusicMode is true)
	private fastMusicMode = false;
	private game: Game | '' = '';
	private song = 0;
	private playingKey = '';
	private bgmSource?: AudioBufferSourceNode;
	private bgmGain?: GainNode;
	private musicSeq = 0;
	private cache = new Map<string, CachedTrack>();

	private onVisibility = () => {
		if (!document.hidden && this.ctx && this.ctx.state !== 'running') {
			this.ctx.resume().catch(() => {});
		}
	};

	/** Browsers allow sound only after a user gesture: call it from one (any press). */
	start(): Promise<void> {
		if (this.ctx) {
			if (this.ctx.state !== 'running') return this.ctx.resume().catch(() => {});
			return this.starting ?? Promise.resolve();
		}
		// Create and resume synchronously inside the user gesture so iOS Safari keeps activation
		// across the async addModule() load. Fall back to default sample rate if 32768 is rejected.
		let ctx: AudioContext;
		try {
			ctx = new AudioContext({ sampleRate: SAMPLE_RATE, latencyHint: 'interactive' });
		} catch {
			ctx = new AudioContext({ latencyHint: 'interactive' });
		}
		this.ctx = ctx;
		ctx.resume().catch(() => {});
		if (typeof document !== 'undefined') {
			document.addEventListener('visibilitychange', this.onVisibility);
		}
		this.starting = ctx.audioWorklet
			.addModule('/audio-worklet.js')
			.then(() => {
				if (this.ctx !== ctx) return;
				this.node = new AudioWorkletNode(ctx, 'pcm', { outputChannelCount: [1] });
				this.emuGain = ctx.createGain();
				this.gain = ctx.createGain();
				this.applyGain();
				this.applyEmuGain();
				this.node.connect(this.emuGain);
				this.emuGain.connect(this.gain);
				this.gain.connect(ctx.destination);
				if (ctx.state !== 'running') ctx.resume().catch(() => {});
				this.syncBGM();
			})
			.catch(() => {
				if (this.ctx === ctx) {
					this.ctx = undefined;
					this.starting = undefined;
					ctx.close().catch(() => {});
				}
			});
		return this.starting;
	}

	setMuted(muted: boolean) {
		this.muted = muted;
		this.applyGain();
	}

	setVolume(volume: number) {
		this.volume = Math.min(1, Math.max(0, volume));
		this.applyGain();
	}

	/** Enables or disables 1× BGM replacement (call with `fast && prefs.fastMusic`). */
	setFastMusic(on: boolean) {
		if (this.fastMusicMode === on) return;
		this.fastMusicMode = on;
		this.applyEmuGain();
		this.syncBGM();
	}

	/** Updates the console's currently active BGM song ID (0 = stopped/silent). */
	setSong(game: Game | '', song: number) {
		if (this.game === game && this.song === song) return;
		this.game = game;
		this.song = song;
		if (this.fastMusicMode) this.syncBGM();
	}

	private applyGain() {
		if (this.gain) this.gain.gain.value = this.muted ? 0 : this.volume;
	}

	private applyEmuGain() {
		if (this.emuGain) this.emuGain.gain.value = this.fastMusicMode ? 0 : 1;
	}

	private stopBGM(fade = true) {
		this.playingKey = '';
		const src = this.bgmSource;
		const g = this.bgmGain;
		this.bgmSource = undefined;
		this.bgmGain = undefined;
		if (!src || !g) return;
		const ctx = this.ctx;
		if (fade && ctx && ctx.state === 'running') {
			const now = ctx.currentTime;
			g.gain.cancelScheduledValues(now);
			g.gain.setValueAtTime(g.gain.value, now);
			g.gain.linearRampToValueAtTime(0, now + FADE_SEC);
			setTimeout(() => {
				try {
					src.stop();
				} catch {
					// already stopped
				}
				src.disconnect();
				g.disconnect();
			}, Math.ceil(FADE_SEC * 1000) + 20);
		} else {
			try {
				src.stop();
			} catch {
				// already stopped
			}
			src.disconnect();
			g.disconnect();
		}
	}

	private syncBGM() {
		const req = ++this.musicSeq;
		if (!this.fastMusicMode || !this.game || this.song <= 0) {
			this.stopBGM(true);
			return;
		}
		const ctx = this.ctx;
		const master = this.gain;
		if (!ctx || !master) return;

		const key = `${this.game}:${this.song}`;
		if (this.playingKey === key && this.bgmSource) return;

		const game = this.game;
		const song = this.song;
		this.loadTrack(ctx, key, game, song).then((track) => {
			if (!track || req !== this.musicSeq || !this.fastMusicMode || this.ctx !== ctx || !this.gain) return;
			this.stopBGM(true);
			const src = ctx.createBufferSource();
			src.buffer = track.buffer;
			src.loop = track.loops;
			if (track.loops && track.loopEnd > track.loopStart) {
				src.loopStart = track.loopStart;
				src.loopEnd = track.loopEnd;
			}
			const g = ctx.createGain();
			const now = ctx.currentTime;
			g.gain.setValueAtTime(0, now);
			g.gain.linearRampToValueAtTime(1, now + FADE_SEC);
			src.connect(g);
			g.connect(this.gain);
			src.onended = () => {
				if (this.bgmSource === src) {
					this.bgmSource = undefined;
					this.bgmGain = undefined;
					this.playingKey = '';
				}
			};
			src.start(0);
			this.bgmSource = src;
			this.bgmGain = g;
			this.playingKey = key;
		});
	}

	private async loadTrack(ctx: AudioContext, key: string, game: Game, song: number): Promise<CachedTrack | null> {
		const cached = this.cache.get(key);
		if (cached) {
			// Refresh LRU position
			this.cache.delete(key);
			this.cache.set(key, cached);
			return cached;
		}
		try {
			const res = await fetch(musicURL(game, song), { credentials: 'same-origin' });
			if (!res.ok) return null;
			const loops = res.headers.get('X-Music-Loop') !== '0';
			const loopStart = Number(res.headers.get('X-Music-Loop-Start') ?? '0') || 0;
			const loopEnd = Number(res.headers.get('X-Music-Loop-End') ?? '0') || 0;
			const raw = await res.arrayBuffer();
			const buffer = await ctx.decodeAudioData(raw);
			const track: CachedTrack = { buffer, loops, loopStart, loopEnd };
			this.cache.set(key, track);
			if (this.cache.size > MAX_CACHE) {
				const oldest = this.cache.keys().next().value;
				if (oldest !== undefined) this.cache.delete(oldest);
			}
			return track;
		} catch {
			return null;
		}
	}

	push(pcm: ArrayBuffer) {
		if (this.fastMusicMode) return;
		this.node?.port.postMessage(pcm, [pcm]);
	}

	close() {
		++this.musicSeq;
		this.stopBGM(false);
		this.cache.clear();
		if (typeof document !== 'undefined') {
			document.removeEventListener('visibilitychange', this.onVisibility);
		}
		const ctx = this.ctx;
		this.ctx = undefined;
		this.node = undefined;
		this.emuGain = undefined;
		this.gain = undefined;
		this.starting = undefined;
		ctx?.close().catch(() => {});
	}
}
