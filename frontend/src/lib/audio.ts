// The console's sound: s16le mono at 32768 Hz, fed to an AudioWorklet (static/audio-worklet.js)
// that keeps a small buffer against network jitter. When 1× music in 4× mode is active, the live
// emulator stream is muted and replaced with the current BGM track rendered at 1× from the ROM, and with
// the sound effects (effects.ts) when those are on too.

import { musicURL, type Game } from './api.ts';
import { Effects, type Heard } from './effects.ts';

export const SAMPLE_RATE = 32768;

interface CachedTrack {
	buffer: AudioBuffer;
	loops: boolean;
	loopStart: number;
	loopEnd: number;
}

interface RawTrack {
	raw: ArrayBuffer;
	loops: boolean;
	loopStart: number;
	loopEnd: number;
}

const MAX_CACHE = 40;
const MAX_RAW_CACHE = 8;
const FADE_SEC = 0.1;
export const CROSSFADE_SEC = 0.32;

export class Speaker {
	private ctx?: AudioContext;
	private node?: AudioWorkletNode;
	private fallbackNode?: ScriptProcessorNode;
	private fallbackBuf?: Float32Array;
	private fallbackR = 0;
	private fallbackW = 0;
	private fallbackPlaying = false;
	private emuGain?: GainNode;
	private gain?: GainNode;
	private starting?: Promise<void>;
	private muted = false;
	private ducked = false;
	private volume = 0.85;

	// 1× jukebox state (used when fastMusicMode is true)
	private fastMusicMode = false;
	private game: Game | '' = '';
	private song = 0;
	private songStartedAt = 0; // performance.now() anchor for seamless 1× ↔ 4× continuity
	/** How long a song takes to come in, in seconds. */
	fadeIn = FADE_SEC;
	private playingKey = '';
	private bgmSource?: AudioBufferSourceNode;
	private bgmGain?: GainNode;
	private bgmBus?: GainNode; // the BGM's way to gain: down while a fanfare plays
	private effects?: Effects;
	private fastEffects = false;
	private musicSeq = 0;
	private cache = new Map<string, CachedTrack>();
	private rawCache = new Map<string, RawTrack>();
	private inflight = new Map<string, Promise<RawTrack | null>>();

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
		const wire = (src: AudioNode) => {
			this.emuGain = ctx.createGain();
			this.gain = ctx.createGain();
			const target = this.muted || this.ducked ? 0 : this.volume;
			const now = ctx.currentTime;
			if (target > 0 && ctx.state === 'running') {
				this.gain.gain.setValueAtTime(0.0001, now);
				this.gain.gain.linearRampToValueAtTime(target, now + CROSSFADE_SEC);
			} else {
				this.gain.gain.setValueAtTime(target, now);
			}
			this.applyEmuGain();
			src.connect(this.emuGain);
			this.emuGain.connect(this.gain);
			this.gain.connect(ctx.destination);
			this.bgmBus = ctx.createGain();
			this.bgmBus.connect(this.gain);
			this.effects = new Effects(ctx, this.gain, this.bgmBus);
			if (ctx.state !== 'running') {
				ctx.resume()
					.then(() => this.applyGain(true))
					.catch(() => {});
			}
			this.syncBGM();
		};
		if (!ctx.audioWorklet) {
			// Non-secure HTTP origins (e.g. LAN IPs like http://192.168.x.x) omit AudioWorklet:
			// fall back to ScriptProcessorNode with the same ring buffer so audio never crashes.
			const proc = ctx.createScriptProcessor(1024, 0, 1);
			const buf = new Float32Array(32768);
			this.fallbackNode = proc;
			this.fallbackBuf = buf;
			this.fallbackR = 0;
			this.fallbackW = 0;
			this.fallbackPlaying = false;
			proc.onaudioprocess = (e) => {
				const out = e.outputBuffer.getChannelData(0);
				const len = buf.length;
				const size = () => (this.fallbackW - this.fallbackR + len) % len;
				if (!this.fallbackPlaying && size() >= 2048) this.fallbackPlaying = true;
				for (let i = 0; i < out.length; i++) {
					if (this.fallbackPlaying && size() > 0) {
						out[i] = buf[this.fallbackR];
						this.fallbackR = (this.fallbackR + 1) % len;
					} else {
						out[i] = 0;
						this.fallbackPlaying = false;
					}
				}
			};
			wire(proc);
			this.starting = Promise.resolve();
			return this.starting;
		}
		this.starting = ctx.audioWorklet
			.addModule('/audio-worklet.js')
			.then(() => {
				if (this.ctx !== ctx) return;
				this.node = new AudioWorkletNode(ctx, 'pcm', { outputChannelCount: [1] });
				wire(this.node);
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
		this.applyGain(false);
	}

	/** Smoothly fades live game audio out/in when transitioning between /play and the menus. */
	setDucked(ducked: boolean, sec = CROSSFADE_SEC) {
		if (this.ducked === ducked) return;
		this.ducked = ducked;
		if (!ducked && this.ctx && this.ctx.state !== 'running') {
			this.ctx
				.resume()
				.then(() => this.applyGain(true, sec))
				.catch(() => {});
			return;
		}
		this.applyGain(true, sec);
	}

	setVolume(volume: number) {
		this.volume = Math.min(1, Math.max(0, volume));
		if (!this.ducked) this.applyGain(false);
	}

	/** Enables or disables 1× BGM replacement (call with `fast && prefs.fastMusic`). */
	setFastMusic(on: boolean) {
		if (this.fastMusicMode === on) return;
		this.fastMusicMode = on;
		if (!on) this.effects?.clear();
		this.applyEmuGain();
		this.syncBGM();
	}

	/** Whether 1× music has the sound effects over it. */
	setFastEffects(on: boolean) {
		this.fastEffects = on;
		if (!on) this.effects?.clear();
	}

	/** The console is gone: its loops with it. */
	clearEffects() {
		this.effects?.clear();
	}

	/** The console says a sound effect or a cry began or ended (in fast mode only). */
	hear(game: Game, h: Heard) {
		if (this.fastMusicMode && this.fastEffects && this.ctx?.state === 'running') void this.effects?.hear(game, h);
	}

	/** Updates the console's currently active BGM song ID (0 = stopped/silent), with optional exact ms offset. */
	setSong(game: Game | '', song: number, offsetMs?: number) {
		const same = this.game === game && this.song === song;
		this.game = game;
		this.song = song;
		if (game && song > 0 && typeof offsetMs === 'number' && Number.isFinite(offsetMs) && offsetMs >= 0) {
			this.songStartedAt = performance.now() - offsetMs;
		} else if (!same) {
			// Anchor playback clock when a new song starts in 1× so switching 1× → 4× continues from
			// the current position instead of restarting from 0:00. In 4×, anchor when audio actually
			// begins so a brand-new zone's intro is never clipped while fetching.
			this.songStartedAt = game && song > 0 && !this.fastMusicMode ? performance.now() : 0;
		}
		if (same) return;
		// Eagerly fetch the track even before AudioContext is unlocked or 4×/unmute is toggled,
		// so enabling sound or fast mode starts playing immediately.
		if (game && song > 0) {
			void this.fetchRaw(`${game}:${song}`, game, song);
		}
		if (this.fastMusicMode) this.syncBGM();
	}

	private applyGain(smooth = false, sec = CROSSFADE_SEC) {
		if (!this.gain || !this.ctx) return;
		const target = this.muted || this.ducked ? 0 : this.volume;
		const now = this.ctx.currentTime;
		this.gain.gain.cancelScheduledValues(now);
		if (smooth && this.ctx.state === 'running') {
			this.gain.gain.setValueAtTime(this.gain.gain.value, now);
			this.gain.gain.linearRampToValueAtTime(target, now + sec);
		} else {
			this.gain.gain.setValueAtTime(target, now);
		}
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

	private currentOffset(track: CachedTrack): number {
		if (!this.songStartedAt) return 0;
		let elapsed = (performance.now() - this.songStartedAt) / 1000;
		if (elapsed <= 0) return 0;
		if (track.loops && track.loopEnd > track.loopStart) {
			if (elapsed >= track.loopEnd) {
				const loopLen = track.loopEnd - track.loopStart;
				elapsed = track.loopStart + ((elapsed - track.loopStart) % loopLen);
			}
			return elapsed;
		}
		return elapsed;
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
			if (!track || req !== this.musicSeq || !this.fastMusicMode || this.ctx !== ctx || !this.bgmBus) return;
			const offset = this.currentOffset(track);
			if (!track.loops && offset >= Math.max(0, track.buffer.duration - 0.05)) {
				this.stopBGM(true);
				return;
			}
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
			g.gain.linearRampToValueAtTime(1, now + this.fadeIn);
			src.connect(g);
			g.connect(this.bgmBus);
			src.onended = () => {
				if (this.bgmSource === src) {
					this.bgmSource = undefined;
					this.bgmGain = undefined;
					this.playingKey = '';
				}
			};
			if (!this.songStartedAt) this.songStartedAt = performance.now();
			src.start(0, offset);
			this.bgmSource = src;
			this.bgmGain = g;
			this.playingKey = key;
		});
	}

	private fetchRaw(key: string, game: Game, song: number): Promise<RawTrack | null> {
		if (this.cache.has(key)) return Promise.resolve(null);
		const existing = this.rawCache.get(key);
		if (existing) return Promise.resolve(existing);
		const pending = this.inflight.get(key);
		if (pending) return pending;

		const p = (async (): Promise<RawTrack | null> => {
			try {
				const res = await fetch(musicURL(game, song), { credentials: 'same-origin' });
				if (!res.ok) return null;
				const loops = res.headers.get('X-Music-Loop') !== '0';
				const loopStart = Number(res.headers.get('X-Music-Loop-Start') ?? '0') || 0;
				const loopEnd = Number(res.headers.get('X-Music-Loop-End') ?? '0') || 0;
				const raw = await res.arrayBuffer();
				const entry: RawTrack = { raw, loops, loopStart, loopEnd };
				this.rawCache.set(key, entry);
				if (this.rawCache.size > MAX_RAW_CACHE) {
					const oldest = this.rawCache.keys().next().value;
					if (oldest !== undefined) this.rawCache.delete(oldest);
				}
				return entry;
			} catch {
				return null;
			} finally {
				this.inflight.delete(key);
			}
		})();
		this.inflight.set(key, p);
		return p;
	}

	private async loadTrack(ctx: AudioContext, key: string, game: Game, song: number): Promise<CachedTrack | null> {
		const cached = this.cache.get(key);
		if (cached) {
			this.cache.delete(key);
			this.cache.set(key, cached);
			return cached;
		}
		try {
			const rawTrack = await this.fetchRaw(key, game, song);
			if (!rawTrack) return this.cache.get(key) ?? null;
			this.rawCache.delete(key);
			const buffer = await ctx.decodeAudioData(rawTrack.raw.slice(0));
			const track: CachedTrack = {
				buffer,
				loops: rawTrack.loops,
				loopStart: rawTrack.loopStart,
				loopEnd: rawTrack.loopEnd
			};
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
		if (this.node) {
			this.node.port.postMessage(pcm, [pcm]);
			return;
		}
		const buf = this.fallbackBuf;
		if (!buf) return;
		const s = new Int16Array(pcm);
		const len = buf.length;
		for (let i = 0; i < s.length; i++) {
			buf[this.fallbackW] = s[i] / 32768;
			this.fallbackW = (this.fallbackW + 1) % len;
		}
		if ((this.fallbackW - this.fallbackR + len) % len > 8192) {
			this.fallbackR = (this.fallbackW - 2048 + len) % len;
		}
	}

	close() {
		++this.musicSeq;
		this.stopBGM(false);
		this.cache.clear();
		this.rawCache.clear();
		this.inflight.clear();
		if (typeof document !== 'undefined') {
			document.removeEventListener('visibilitychange', this.onVisibility);
		}
		if (this.fallbackNode) {
			this.fallbackNode.onaudioprocess = null;
			this.fallbackNode.disconnect();
		}
		const ctx = this.ctx;
		this.ctx = undefined;
		this.node = undefined;
		this.fallbackNode = undefined;
		this.fallbackBuf = undefined;
		this.emuGain = undefined;
		this.gain = undefined;
		this.bgmBus = undefined;
		this.effects = undefined;
		this.starting = undefined;
		ctx?.close().catch(() => {});
	}
}
