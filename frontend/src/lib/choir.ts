// Cinder & Reef polyphonic Web Audio vocal choir for the menus.
// Takes a Gen 3 song's parsed polyphonic note score (/api/v1/music/{game}/{song}/score),
// sings the lower tracks in Reef's warm baritone voice and the higher tracks in Cinder's bright
// higher-pitched voice, continues seamlessly from the exact gameplay playback position, and tilts
// their relative volumes based on the user's team and distance from the Play screen.

import { musicScoreURL, type Game, type Side } from './api.ts';
import { bodyBeat } from './dance.ts';
import type { Mouth } from './hosts/motion.ts';
import type { Host } from './report.ts';

export interface ScoreNote {
	t: number; // start time in seconds
	d: number; // duration in seconds
	k: number; // MIDI note number (0..127)
	v: number; // effective velocity (1..127)
}

export interface ScoreTrack {
	part: 'low' | 'high';
	avgPitch: number;
	notes: ScoreNote[];
}

export interface SongScore {
	loops: boolean;
	loopStart: number;
	loopEnd: number;
	beat?: number; // seconds
	tracks: ScoreTrack[];
}

export interface HostBalance {
	reef: number;
	cinder: number;
}

// Target vocal centers (MIDI note) for whole-track octave transposition so melodies keep their
// exact original contour and intervals without awkward mid-phrase octave wraps.
const REEF_CENTER = 50; // D3 (~147 Hz, warm male baritone)
const CINDER_CENTER = 71; // B4 (~494 Hz, bright female alto/soprano)

// Distinct per-note vocal vowel formant pairs [F1, F2] (Hz) applied ONLY to each host's lead voice
// using serial peaking EQ (never fighting on a shared bus, never wiping out fundamentals).
const REEF_LEAD_VOWELS: ReadonlyArray<readonly [number, number]> = [
	[430, 960], // "do"
	[520, 1140], // "ba"
	[390, 880], // "oo"
	[480, 1080] // "oh"
];
const CINDER_LEAD_VOWELS: ReadonlyArray<readonly [number, number]> = [
	[760, 1980], // "la"
	[840, 1780], // "da"
	[680, 2320], // "eh"
	[790, 2120] // "ah"
];
/** The mouth each vowel above is sung with, in the same order. */
const LEAD_MOUTHS: Record<Host, readonly Mouth[]> = { reef: ['o', 'open', 'o', 'o'], cinder: ['open', 'open', 'mid', 'open'] };

/** Converts a MIDI note number (69 = A4 = 440 Hz) to frequency in Hz. */
export function midiToHz(midi: number): number {
	return 440 * Math.pow(2, (midi - 69) / 12);
}

/** Computes a constant whole-octave shift (multiple of 12 semitones) that places an entire track
 * comfortably in Reef's lower baritone register or Cinder's higher register without breaking contour. */
export function trackOctaveShift(avgPitch: number, host: Host): number {
	const target = host === 'reef' ? REEF_CENTER : CINDER_CENTER;
	return Math.round((target - avgPitch) / 12) * 12;
}

/** Transposes a single note by a track's whole-octave shift, keeping extreme outliers singable. */
export function shiftTrackKey(midiKey: number, shift: number, host: Host): number {
	const [lo, hi] = host === 'reef' ? [38, 65] : [55, 86];
	let k = midiKey + shift;
	while (k < lo) k += 12;
	while (k > hi) k -= 12;
	return k;
}

/** Picks the primary lead track among a host's tracks by musical presence (audible duration × velocity). */
export function pickLeadTrack(tracks: readonly ScoreTrack[], part: 'low' | 'high'): ScoreTrack | null {
	let best: ScoreTrack | null = null;
	let bestScore = -1;
	for (const tr of tracks) {
		if (tr.part !== part) continue;
		let energy = 0;
		for (const n of tr.notes) {
			if (n.v >= 16) energy += n.d * n.v;
		}
		// Slight preference for the lowest bassline on Reef and the strongest main melody on Cinder.
		if (energy > bestScore) {
			bestScore = energy;
			best = tr;
		}
	}
	return best;
}

/** Wraps elapsed playback time into a song's loop window, or returns null when a one-shot song has ended. */
export function wrapSongOffset(score: Pick<SongScore, 'loops' | 'loopStart' | 'loopEnd'>, elapsedSec: number): number | null {
	if (!Number.isFinite(elapsedSec) || elapsedSec < 0) return 0;
	if (score.loops && score.loopEnd > score.loopStart) {
		if (elapsedSec >= score.loopEnd) {
			const loopLen = score.loopEnd - score.loopStart;
			return score.loopStart + ((elapsedSec - score.loopStart) % loopLen);
		}
		return elapsedSec;
	}
	if (score.loopEnd > 0 && elapsedSec >= score.loopEnd - 0.03) return null;
	return elapsedSec;
}

/** Maps the current menu screen (and open mobile drawer side) to a 0..1 distance from /play.
 * When `mobileTabs` is provided (phone layout), the bottom tabs span evenly from Play (0) toward
 * the right-hand More menu (1), with More screens sitting near 0.92. */
export function menuDistance(
	pathname: string,
	navHrefs: readonly string[],
	moreOpen: boolean,
	moreSide: 'left' | 'right',
	mobileTabs?: readonly string[]
): number {
	if (moreOpen) {
		return moreSide === 'right' ? 1 : 0;
	}
	if (pathname === '/play') return 0;
	if (mobileTabs && mobileTabs.length > 0) {
		const tabIdx = mobileTabs.findIndex((href) => pathname === href || pathname.startsWith(href + '/'));
		if (tabIdx > 0) {
			return Math.min(1, tabIdx / mobileTabs.length);
		}
		if (tabIdx === 0) return 0;
		// Screens reached through More (Hall, Veterans, Alerts, Settings, Admin, Trainer card) sit near the far end.
		return 0.92;
	}
	if (pathname.startsWith('/trainer/')) return 0.95;
	const idx = navHrefs.findIndex((href) => pathname === href || pathname.startsWith(href + '/'));
	if (idx <= 0) return 0;
	if (navHrefs.length <= 1) return 0;
	return Math.min(1, Math.max(0, idx / (navHrefs.length - 1)));
}

/** Computes Reef & Cinder's relative vocal volumes (0.18..1.0) from team affiliation and distance from Play.
 * Aqua: closer to Play -> Reef louder; further from Play -> Cinder louder.
 * Magma: closer to Play -> Cinder louder; further from Play -> Reef louder. */
export function hostBalance(side: Side | null, distance: number): HostBalance {
	if (!side) return { reef: 0.72, cinder: 0.72 };
	const d = Math.min(1, Math.max(0, distance));
	const angle = d * (Math.PI / 2);
	const own = 0.18 + 0.82 * Math.cos(angle);
	const other = 0.18 + 0.82 * Math.sin(angle);
	return side === 'aqua' ? { reef: own, cinder: other } : { reef: other, cinder: own };
}

/** The mouth at a moment, among notes in the order they start (the newest one sounding wins); forgets the ones that are over. */
export function mouthAt(notes: { at: number; end: number; mouth: Mouth }[], now: number): Mouth {
	while (notes.length && notes[0].end <= now) notes.shift();
	let mouth: Mouth = 'closed';
	for (const n of notes) {
		if (n.at > now) break;
		if (n.end > now) mouth = n.mouth;
	}
	return mouth;
}

interface VocalBus {
	input: GainNode;
	gain: GainNode;
}

export type MenuSoundKind = 'next' | 'prev' | 'open' | 'close' | 'sub' | 'pick';

const LOOKAHEAD_SEC = 0.18;
const TICK_MS = 45;
const FADE_SEC = 0.32;
const MAX_SCORE_CACHE = 40;

export class MenuChoir {
	private ctx?: AudioContext;
	private master?: GainNode;
	private duckGain?: GainNode;
	private reefBus?: VocalBus;
	private cinderBus?: VocalBus;
	private activeOscs = new Set<OscillatorNode>();

	private scoreCache = new Map<string, SongScore>();
	private failedAt = new Map<string, number>();
	private inflight = new Map<string, Promise<SongScore | null>>();

	private playing = false;
	private ready = false;
	private seq = 0;
	private timer?: ReturnType<typeof setInterval>;
	private score?: SongScore;
	private reefLead?: ScoreTrack | null;
	private cinderLead?: ScoreTrack | null;
	private cursor = 0; // song position in seconds already scheduled up to
	private scheduledUntilCtx = 0;
	private needsPickup = false;
	private clock?: () => number; // sing(): where the song is, by whoever plays it

	private volume = 0.85;
	private ducked = false;
	private balance: HostBalance = { reef: 0.72, cinder: 0.72 };
	private reefActiveUntil = 0;
	private cinderActiveUntil = 0;
	private sung: Record<Host, { at: number; end: number; mouth: Mouth }[]> = { reef: [], cinder: [] };
	private lastSfxAt = 0;
	private noiseBuf?: AudioBuffer;
	private onActivity?: (state: { ready: boolean; singing: boolean; reef: boolean; cinder: boolean }) => void;

	constructor(onActivity?: (state: { ready: boolean; singing: boolean; reef: boolean; cinder: boolean }) => void) {
		this.onActivity = onActivity;
	}

	/** Eagerly fetches and caches a song's polyphonic note score so switching into menus starts instantly. */
	prefetch(game: Game, song: number): Promise<SongScore | null> {
		if (!game || song <= 0) return Promise.resolve(null);
		const key = `${game}:${song}`;
		const cached = this.scoreCache.get(key);
		if (cached) {
			this.scoreCache.delete(key);
			this.scoreCache.set(key, cached);
			return Promise.resolve(cached);
		}
		const failed = this.failedAt.get(key);
		if (failed !== undefined && performance.now() - failed < 5000) {
			return Promise.resolve(null);
		}
		const pending = this.inflight.get(key);
		if (pending) return pending;

		const p = (async (): Promise<SongScore | null> => {
			try {
				const res = await fetch(musicScoreURL(game, song), { credentials: 'same-origin' });
				if (!res.ok) {
					this.failedAt.set(key, performance.now());
					return null;
				}
				const data = (await res.json()) as SongScore;
				if (!data || !Array.isArray(data.tracks) || data.tracks.length === 0) {
					this.failedAt.set(key, performance.now());
					return null;
				}
				this.failedAt.delete(key);
				this.scoreCache.set(key, data);
				if (this.scoreCache.size > MAX_SCORE_CACHE) {
					const oldest = this.scoreCache.keys().next().value;
					if (oldest !== undefined) this.scoreCache.delete(oldest);
				}
				return data;
			} catch {
				return null;
			} finally {
				this.inflight.delete(key);
			}
		})();
		this.inflight.set(key, p);
		return p;
	}

	/** Ensures Web Audio context and vocal formant buses exist and are resumed on user gesture. */
	unlock() {
		const ctx = this.ensureContext();
		if (ctx && ctx.state !== 'running') {
			ctx.resume().catch(() => {});
		}
	}

	setVolume(volume: number) {
		this.volume = Math.min(1, Math.max(0, volume));
		this.applyMaster();
	}

	/** Softly ducks choir while Cinder & Reef speak dialogue (report, welcome, tour). */
	setDucked(ducked: boolean) {
		if (this.ducked === ducked) return;
		this.ducked = ducked;
		if (this.ctx && this.duckGain) {
			const now = this.ctx.currentTime;
			this.duckGain.gain.setTargetAtTime(ducked ? 0.24 : 1, now, 0.08);
		}
	}

	/** Smoothly glides Reef & Cinder's vocal track volumes when moving between menu screens. */
	setBalance(balance: HostBalance) {
		this.balance = balance;
		if (!this.ctx || !this.reefBus || !this.cinderBus) return;
		const now = this.ctx.currentTime;
		this.reefBus.gain.gain.setTargetAtTime(balance.reef, now, 0.09);
		this.cinderBus.gain.gain.setTargetAtTime(balance.cinder, now, 0.09);
	}

	/** Sings a score that is at hand, in step with `clock`: where the song is, in seconds. */
	sing(score: SongScore, clock: () => number) {
		++this.seq;
		this.playing = true;
		this.begin(score, clock);
		this.clock = clock;
	}

	/** Starts singing (game, song) from the exact elapsed gameplay position in seconds. */
	start(game: Game, song: number, getOffsetSec: () => number) {
		const req = ++this.seq;
		this.playing = true;
		this.ready = false;

		void this.prefetch(game, song).then((score) => {
			if (!this.playing || req !== this.seq) return;
			if (!score) {
				this.playing = false;
				this.ready = false;
				this.onActivity?.({ ready: false, singing: false, reef: false, cinder: false });
				return;
			}
			this.begin(score, getOffsetSec);
		});
	}

	private begin(score: SongScore, getOffsetSec: () => number) {
		this.clock = undefined;
		const ctx = this.ensureContext();
		if (!ctx) {
			this.playing = false;
			return;
		}
		if (ctx.state !== 'running') {
			ctx.resume().catch(() => {});
		}
		const startOffset = wrapSongOffset(score, getOffsetSec());
		if (startOffset === null) {
			this.stop(false);
			return;
		}

		this.clearScheduledOscs();
		this.score = score;
		this.reefLead = pickLeadTrack(score.tracks, 'low');
		this.cinderLead = pickLeadTrack(score.tracks, 'high');
		this.ready = true;
		this.cursor = startOffset;
		this.scheduledUntilCtx = 0;
		this.needsPickup = true;

		if (this.master) {
			const now = ctx.currentTime;
			this.master.gain.cancelScheduledValues(now);
			this.master.gain.setValueAtTime(Math.max(0.0001, this.master.gain.value), now);
			this.master.gain.linearRampToValueAtTime(this.volume, now + FADE_SEC);
		}
		this.setBalance(this.balance);
		// still locked: not on air, so that the game is not turned down for a silent choir
		this.onActivity?.({ ready: ctx.state === 'running', singing: false, reef: false, cinder: false });

		if (this.timer) clearInterval(this.timer);
		this.scheduleAhead();
		this.timer = setInterval(() => this.scheduleAhead(), TICK_MS);
	}

	/** Stops singing cleanly with a fade-out and disconnects scheduled oscillators. */
	stop(fade = true, sec = FADE_SEC) {
		++this.seq;
		this.playing = false;
		this.ready = false;
		if (this.timer) {
			clearInterval(this.timer);
			this.timer = undefined;
		}
		this.score = undefined;
		this.reefLead = undefined;
		this.cinderLead = undefined;
		this.reefActiveUntil = 0;
		this.sung = { reef: [], cinder: [] };
		this.cinderActiveUntil = 0;
		this.onActivity?.({ ready: false, singing: false, reef: false, cinder: false });

		const ctx = this.ctx;
		const master = this.master;
		if (fade && ctx && master && ctx.state === 'running') {
			const now = ctx.currentTime;
			master.gain.cancelScheduledValues(now);
			master.gain.setValueAtTime(master.gain.value, now);
			master.gain.linearRampToValueAtTime(0, now + sec);
			const oscs = [...this.activeOscs];
			this.activeOscs.clear();
			setTimeout(() => {
				for (const o of oscs) {
					try {
						o.stop();
						o.disconnect();
					} catch {
						// already ended
					}
				}
			}, Math.ceil(sec * 1000) + 25);
		} else {
			if (ctx && master) {
				master.gain.cancelScheduledValues(ctx.currentTime);
				master.gain.setValueAtTime(0, ctx.currentTime);
			}
			this.clearScheduledOscs();
		}
	}

	/** Plays a juicy Splatoon-style wet turf-paint swipe & ink-bloop sound when changing menus,
	 * subtly tinted toward Aqua (deeper/liquid) or Magma (brighter/snappier). */
	playMenuSound(kind: MenuSoundKind, tintSide?: Side | null) {
		if (this.volume <= 0) return;
		const ctx = this.ensureContext();
		if (!ctx || ctx.state !== 'running') return;

		const now = ctx.currentTime;
		if (now - this.lastSfxAt < 0.065) return;
		this.lastSfxAt = now;

		const vol = this.volume;
		const isSub = kind === 'sub';
		const forward = kind === 'next' || kind === 'open' || kind === 'pick' || isSub;
		// Subtle team tonal colour: Magma splashes slightly brighter, Aqua slightly deeper & rounder.
		const pitchMul = tintSide === 'magma' ? 1.07 : tintSide === 'aqua' ? 0.93 : 1.0;
		const gainScale = isSub ? 0.62 : 1.0;

		// Layer 1: wet turf-paint roller/splash sweep (resonant bandpass noise glide)
		if (!this.noiseBuf) {
			const len = Math.floor(ctx.sampleRate * 0.14);
			const buf = ctx.createBuffer(1, len, ctx.sampleRate);
			const ch = buf.getChannelData(0);
			// Slightly smoothed pink-ish noise sounds thicker and wetter than harsh white noise.
			let prev = 0;
			for (let i = 0; i < len; i++) {
				prev = prev * 0.45 + (Math.random() * 2 - 1) * 0.55;
				ch[i] = prev;
			}
			this.noiseBuf = buf;
		}
		const splash = ctx.createBufferSource();
		splash.buffer = this.noiseBuf;
		const bp = ctx.createBiquadFilter();
		bp.type = 'bandpass';
		bp.Q.value = isSub ? 2.6 : 3.1;
		const lp = ctx.createBiquadFilter();
		lp.type = 'lowpass';
		lp.frequency.value = tintSide === 'magma' ? 3500 : 2900;
		const sGain = ctx.createGain();

		const fStart = (kind === 'open' ? 420 : isSub ? 760 : forward ? 520 : 1850) * pitchMul;
		const fEnd = (kind === 'close' ? 380 : isSub ? 1680 : forward ? 2100 : 480) * pitchMul;
		const splashDur = isSub ? 0.065 : 0.105;
		bp.frequency.setValueAtTime(fStart, now);
		bp.frequency.exponentialRampToValueAtTime(fEnd, now + splashDur * 0.82);

		sGain.gain.setValueAtTime(0.0001, now);
		sGain.gain.linearRampToValueAtTime(0.085 * vol * gainScale, now + 0.012);
		sGain.gain.exponentialRampToValueAtTime(0.0001, now + splashDur);

		splash.connect(bp);
		bp.connect(lp);
		lp.connect(sGain);
		sGain.connect(ctx.destination);
		splash.start(now);
		splash.stop(now + splashDur + 0.02);

		// Layer 2: main liquid ink "bloop" (fast exponential pitch-bent bubble pop)
		const bloop = ctx.createOscillator();
		const bFilter = ctx.createBiquadFilter();
		const bGain = ctx.createGain();
		bloop.type = 'sine';
		const [b0, b1] =
			kind === 'next'
				? [270, 660]
				: kind === 'prev'
					? [580, 250]
					: kind === 'open'
						? [230, 740]
						: kind === 'sub'
							? [380, 720]
							: kind === 'pick'
								? [440, 1050]
							: [520, 210];
		const bDur = isSub ? 0.055 : 0.088;
		bloop.frequency.setValueAtTime(b0 * pitchMul, now + 0.006);
		bloop.frequency.exponentialRampToValueAtTime(b1 * pitchMul, now + bDur * 0.8);

		bFilter.type = 'lowpass';
		bFilter.frequency.value = 1800;

		bGain.gain.setValueAtTime(0.0001, now + 0.006);
		bGain.gain.linearRampToValueAtTime(0.115 * vol * gainScale, now + 0.018);
		bGain.gain.exponentialRampToValueAtTime(0.0001, now + bDur);

		bloop.connect(bFilter);
		bFilter.connect(bGain);
		bGain.connect(ctx.destination);
		bloop.start(now + 0.006);
		bloop.stop(now + bDur + 0.015);

		if (isSub) return;

		// Layer 3: tiny secondary paint-droplet flick right at the end of the splash
		const drop = ctx.createOscillator();
		const dGain = ctx.createGain();
		const dAt = now + 0.044;
		drop.type = 'triangle';
		drop.frequency.setValueAtTime((forward ? 640 : 880) * pitchMul, dAt);
		drop.frequency.exponentialRampToValueAtTime((forward ? 1180 : 460) * pitchMul, dAt + 0.042);

		dGain.gain.setValueAtTime(0.0001, dAt);
		dGain.gain.linearRampToValueAtTime(0.042 * vol, dAt + 0.007);
		dGain.gain.exponentialRampToValueAtTime(0.0001, dAt + 0.052);

		drop.connect(dGain);
		dGain.connect(ctx.destination);
		drop.start(dAt);
		drop.stop(dAt + 0.06);
	}

	isPlaying(): boolean {
		return this.playing;
	}

	private ensureContext(): AudioContext | undefined {
		if (typeof window === 'undefined') return undefined;
		if (this.ctx) return this.ctx;
		const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
		if (!AC) return undefined;

		const ctx = new AC();
		const compressor = ctx.createDynamicsCompressor();
		compressor.threshold.value = -14;
		compressor.knee.value = 18;
		compressor.ratio.value = 4;
		compressor.attack.value = 0.008;
		compressor.release.value = 0.12;

		const duckGain = ctx.createGain();
		duckGain.gain.value = this.ducked ? 0.24 : 1;

		const master = ctx.createGain();
		master.gain.value = 0;

		compressor.connect(duckGain);
		duckGain.connect(master);
		master.connect(ctx.destination);

		this.reefBus = this.createVocalBus(ctx, 'reef', compressor);
		this.cinderBus = this.createVocalBus(ctx, 'cinder', compressor);
		this.ctx = ctx;
		this.duckGain = duckGain;
		this.master = master;
		return ctx;
	}

	private createVocalBus(ctx: AudioContext, host: Host, dest: AudioNode): VocalBus {
		const input = ctx.createGain();
		const gain = ctx.createGain();
		gain.gain.value = host === 'reef' ? this.balance.reef : this.balance.cinder;

		// Gentle serial peaking formant EQ + smooth lowpass (matching voice.ts): gives unmistakable
		// warm baritone (Reef) and bright idol (Cinder) colour while keeping every note even and in tune.
		const f1 = ctx.createBiquadFilter();
		f1.type = 'peaking';
		f1.frequency.value = host === 'reef' ? 500 : 820;
		f1.Q.value = host === 'reef' ? 1.5 : 1.8;
		f1.gain.value = 3.5;

		const f2 = ctx.createBiquadFilter();
		f2.type = 'peaking';
		f2.frequency.value = host === 'reef' ? 1150 : 2350;
		f2.Q.value = host === 'reef' ? 1.9 : 2.1;
		f2.gain.value = host === 'reef' ? 2.5 : 4.2;

		const smooth = ctx.createBiquadFilter();
		smooth.type = 'lowpass';
		smooth.frequency.value = host === 'reef' ? 1650 : 3200;

		input.connect(f1);
		f1.connect(f2);
		f2.connect(smooth);
		smooth.connect(gain);
		gain.connect(dest);

		return { input, gain };
	}

	private applyMaster() {
		if (!this.ctx || !this.master || !this.playing) return;
		this.master.gain.setTargetAtTime(this.volume, this.ctx.currentTime, 0.05);
	}

	private clearScheduledOscs() {
		this.sung = { reef: [], cinder: [] };
		for (const o of this.activeOscs) {
			try {
				o.stop();
				o.disconnect();
			} catch {
				// already stopped
			}
		}
		this.activeOscs.clear();
	}

	private scheduleAhead() {
		const ctx = this.ctx;
		const score = this.score;
		if (!this.playing || !ctx || !score) return;

		if (ctx.state !== 'running') {
			return;
		}

		this.scheduleWindow(ctx, score, ctx.currentTime);
	}

	private scheduleWindow(ctx: AudioContext, score: SongScore, now: number) {
		// Initialize or recover if tab hiccupped (> 0.35s behind).
		if (this.scheduledUntilCtx < now - 0.05 || this.scheduledUntilCtx > now + LOOKAHEAD_SEC + 0.25) {
			this.scheduledUntilCtx = now + 0.015;
		}
		// Two audio clocks, and either can wait for the browser: off by more than an ear forgives, it starts from the other's.
		if (this.clock) {
			const at = this.clock() + this.scheduledUntilCtx - now;
			const off = (at - this.cursor) / score.loopEnd;
			if (Math.abs(off - Math.round(off)) * score.loopEnd > 0.04) {
				this.clearScheduledOscs();
				this.cursor = at % score.loopEnd;
				this.needsPickup = true;
			}
		}

		const lowTracks = score.tracks.filter((t) => t.part === 'low');
		const highTracks = score.tracks.filter((t) => t.part === 'high');
		const lowNorm = 1 / Math.sqrt(Math.max(1, lowTracks.length));
		const highNorm = 1 / Math.sqrt(Math.max(1, highTracks.length));

		// On initial seamless handoff from gameplay, pick up any held notes already sounding at cursor.
		if (this.needsPickup) {
			this.needsPickup = false;
			for (const tr of score.tracks) {
				const host: Host = tr.part === 'low' ? 'reef' : 'cinder';
				const isLead = host === 'reef' ? tr === this.reefLead : tr === this.cinderLead;
				const norm = tr.part === 'low' ? lowNorm : highNorm;
				this.schedulePickupNotes(ctx, tr, host, isLead, norm, this.cursor, this.scheduledUntilCtx);
			}
		}

		const horizon = now + LOOKAHEAD_SEC;
		if (this.scheduledUntilCtx >= horizon) {
			this.emitActivity(now);
			return;
		}

		let chunkStart = this.cursor;
		let ctxAtChunk = this.scheduledUntilCtx;
		let need = horizon - ctxAtChunk;

		let guard = 0;
		while (need > 0.0005 && guard++ < 8) {
			const endBound = score.loopEnd > 0 ? score.loopEnd : 0;
			let chunkEnd = chunkStart + need;
			let wrapped = false;

			if (endBound > 0 && chunkEnd >= endBound) {
				chunkEnd = endBound;
				wrapped = true;
			}

			for (const tr of score.tracks) {
				const host: Host = tr.part === 'low' ? 'reef' : 'cinder';
				const isLead = host === 'reef' ? tr === this.reefLead : tr === this.cinderLead;
				const norm = tr.part === 'low' ? lowNorm : highNorm;
				this.scheduleTrackNotes(ctx, tr, host, isLead, norm, chunkStart, chunkEnd, ctxAtChunk);
			}

			const consumed = chunkEnd - chunkStart;
			ctxAtChunk += consumed;
			need -= consumed;

			if (wrapped) {
				if (score.loops && score.loopEnd > score.loopStart) {
					chunkStart = score.loopStart;
				} else {
					this.cursor = endBound;
					this.scheduledUntilCtx = ctxAtChunk;
					this.stop(true);
					return;
				}
			} else {
				chunkStart = chunkEnd;
			}
		}

		this.cursor = chunkStart;
		this.scheduledUntilCtx = ctxAtChunk;
		this.emitActivity(now);
	}

	private schedulePickupNotes(
		ctx: AudioContext,
		track: ScoreTrack,
		host: Host,
		isLead: boolean,
		norm: number,
		atSongSec: number,
		ctxAt: number
	) {
		const shift = trackOctaveShift(track.avgPitch, host);
		for (let i = 0; i < track.notes.length; i++) {
			const n = track.notes[i];
			if (n.t >= atSongSec) break;
			const rem = n.t + n.d - atSongSec;
			if (rem > 0.08) {
				this.playVocalNote(ctx, host, isLead, { ...n, d: rem }, shift, norm, ctxAt, i);
			}
		}
	}

	private scheduleTrackNotes(
		ctx: AudioContext,
		track: ScoreTrack,
		host: Host,
		isLead: boolean,
		norm: number,
		winStart: number,
		winEnd: number,
		ctxAtWinStart: number
	) {
		const notes = track.notes;
		if (notes.length === 0) return;
		const shift = trackOctaveShift(track.avgPitch, host);

		// Binary search first note with t >= winStart.
		let lo = 0;
		let hi = notes.length;
		while (lo < hi) {
			const mid = (lo + hi) >> 1;
			if (notes[mid].t < winStart - 0.0001) lo = mid + 1;
			else hi = mid;
		}

		for (let i = lo; i < notes.length; i++) {
			const n = notes[i];
			if (n.t >= winEnd - 0.0001) break;
			if (n.t < winStart - 0.0001) continue;
			const at = ctxAtWinStart + (n.t - winStart);
			this.playVocalNote(ctx, host, isLead, n, shift, norm, at, i);
		}
	}

	private playVocalNote(
		ctx: AudioContext,
		host: Host,
		isLead: boolean,
		note: ScoreNote,
		octaveShift: number,
		norm: number,
		at: number,
		idx: number
	) {
		const bus = host === 'reef' ? this.reefBus : this.cinderBus;
		if (!bus || note.v < 16) return;

		const key = shiftTrackKey(note.k, octaveShift, host);
		const freq = midiToHz(key);
		// Lead syllables articulate cleanly with a short breath gap; backing hums flow smoother.
		const rawDur = Math.max(0.045, note.d);
		const gap = isLead ? 0.018 : 0.008;
		const dur = rawDur > 0.09 ? rawDur - gap : rawDur;
		const vel = Math.pow(Math.min(1, Math.max(0.1, note.v / 127)), 1.15);

		if (!isLead) {
			// Soft velvety backing hum underneath Cinder & Reef's lead vocals.
			const hum = ctx.createOscillator();
			const lp = ctx.createBiquadFilter();
			const env = ctx.createGain();
			hum.type = 'triangle';
			hum.frequency.setValueAtTime(freq, at);
			lp.type = 'lowpass';
			lp.frequency.value = host === 'reef' ? 1050 : 1950;

			const peak = (host === 'reef' ? 0.068 : 0.055) * vel * norm;
			const attack = Math.min(0.026, dur * 0.3);
			const release = Math.min(0.05, dur * 0.35);
			env.gain.setValueAtTime(0.0001, at);
			env.gain.linearRampToValueAtTime(peak, at + attack);
			env.gain.setValueAtTime(peak * 0.88, Math.max(at + attack, at + dur - release));
			env.gain.exponentialRampToValueAtTime(0.0001, at + dur + 0.025);

			hum.connect(lp);
			lp.connect(env);
			env.connect(bus.input);
			hum.start(at);
			hum.stop(at + dur + 0.04);
			this.activeOscs.add(hum);
			hum.onended = () => {
				this.activeOscs.delete(hum);
				try {
					hum.disconnect();
					lp.disconnect();
					env.disconnect();
				} catch {
					// ignore
				}
			};
			return;
		}

		// Lead vocal voice: per-note serial peaking vowel formants ("la/da/ah" for Cinder, "do/ba/oh" for Reef)
		// so every sung syllable articulates like a Splatoon / K.K. Slider voice without shared-bus filter clash!
		const osc = ctx.createOscillator();
		const harmonic = ctx.createOscillator();
		const harmonicMix = ctx.createGain();
		const vf1 = ctx.createBiquadFilter();
		const vf2 = ctx.createBiquadFilter();
		const env = ctx.createGain();

		osc.type = 'triangle';
		harmonic.type = 'sawtooth';
		harmonicMix.gain.value = host === 'reef' ? 0.28 : 0.34;

		const vowels = host === 'reef' ? REEF_LEAD_VOWELS : CINDER_LEAD_VOWELS;
		const vowel = (note.k + idx) % vowels.length;
		const [f1Hz, f2Hz] = vowels[vowel];
		vf1.type = 'peaking';
		vf1.frequency.setValueAtTime(f1Hz, at);
		vf1.Q.value = host === 'reef' ? 2.4 : 2.6;
		vf1.gain.value = 5.5;

		vf2.type = 'peaking';
		vf2.frequency.setValueAtTime(f2Hz, at);
		vf2.Q.value = host === 'reef' ? 2.6 : 2.9;
		vf2.gain.value = host === 'reef' ? 4.5 : 6.0;

		// Expressive vocal attack scoop (Reef warm & chill, Cinder crisp & fiery).
		const scoopMul = host === 'reef' ? 0.968 : 0.955;
		const scoopDur = Math.min(dur * 0.3, host === 'reef' ? 0.022 : 0.017);
		osc.frequency.setValueAtTime(freq * scoopMul, at);
		osc.frequency.exponentialRampToValueAtTime(freq, at + scoopDur);
		harmonic.frequency.setValueAtTime(freq * scoopMul, at);
		harmonic.frequency.exponentialRampToValueAtTime(freq, at + scoopDur);

		// Expressive vibrato on sustained sung notes.
		if (dur >= 0.28) {
			const vibOsc = ctx.createOscillator();
			const vibGain = ctx.createGain();
			vibOsc.type = 'sine';
			vibOsc.frequency.value = host === 'reef' ? 5.0 : 5.7;
			const depthHz = freq * (host === 'reef' ? 0.0044 : 0.0052);
			vibGain.gain.setValueAtTime(0, at);
			vibGain.gain.setValueAtTime(0, at + 0.13);
			vibGain.gain.linearRampToValueAtTime(depthHz, at + Math.min(dur * 0.75, 0.28));
			vibOsc.connect(vibGain);
			vibGain.connect(osc.frequency);
			vibGain.connect(harmonic.frequency);
			vibOsc.start(at);
			vibOsc.stop(at + dur + 0.04);
			this.activeOscs.add(vibOsc);
			vibOsc.onended = () => this.activeOscs.delete(vibOsc);
		}

		// Natural vocal syllable envelope: crisp consonant onset, singing sustain, clean release.
		const baseGain = (host === 'reef' ? 0.155 : 0.125) * vel * Math.max(0.7, norm);
		const attack = Math.min(host === 'reef' ? 0.016 : 0.012, dur * 0.24);
		const release = Math.min(0.044, dur * 0.35);
		const sustainLevel = baseGain * 0.82;

		env.gain.setValueAtTime(0.0001, at);
		env.gain.linearRampToValueAtTime(baseGain, at + attack);
		env.gain.setTargetAtTime(sustainLevel, at + attack, 0.055);
		env.gain.setValueAtTime(sustainLevel, Math.max(at + attack, at + dur - release));
		env.gain.exponentialRampToValueAtTime(0.0001, at + dur + 0.02);

		osc.connect(vf1);
		harmonic.connect(harmonicMix);
		harmonicMix.connect(vf1);
		vf1.connect(vf2);
		vf2.connect(env);
		env.connect(bus.input);

		const stopAt = at + dur + 0.035;
		osc.start(at);
		harmonic.start(at);
		osc.stop(stopAt);
		harmonic.stop(stopAt);

		this.activeOscs.add(osc);
		this.activeOscs.add(harmonic);
		osc.onended = () => {
			this.activeOscs.delete(osc);
			try {
				osc.disconnect();
				vf1.disconnect();
				vf2.disconnect();
				env.disconnect();
			} catch {
				// ignore
			}
		};
		harmonic.onended = () => {
			this.activeOscs.delete(harmonic);
			try {
				harmonic.disconnect();
				harmonicMix.disconnect();
			} catch {
				// ignore
			}
		};

		mouthAt(this.sung[host], this.audibleNow()); // drops what is over, also when no host is on screen to ask
		this.sung[host].push({ at, end: at + dur, mouth: LEAD_MOUTHS[host][vowel] });
		if (host === 'reef') {
			this.reefActiveUntil = Math.max(this.reefActiveUntil, at + dur);
		} else {
			this.cinderActiveUntil = Math.max(this.cinderActiveUntil, at + dur);
		}
	}

	/** The mouth of the note a host is singing right now. */
	mouthOf(host: Host): Mouth {
		return mouthAt(this.sung[host], this.audibleNow());
	}

	/** When the note a host is singing right now began; 0 between notes. */
	noteOf(host: Host): number {
		const now = this.audibleNow();
		return this.sung[host].findLast((n) => n.at <= now && n.end > now)?.at ?? 0;
	}

	/** Where the song being heard is, in beats from its loop's start; null when nothing is sung. */
	beatNow(): number | null {
		if (!this.playing || !this.score || !this.scheduledUntilCtx) return null;
		const at = this.cursor - (this.scheduledUntilCtx - this.audibleNow());
		return (at - this.score.loopStart) / bodyBeat(this.score.beat);
	}

	/** The clock of the sound the listener hears: output latency (Bluetooth is late) puts it behind currentTime. */
	private audibleNow(): number {
		return this.ctx ? this.ctx.currentTime - (this.ctx.outputLatency || 0) : 0;
	}

	private emitActivity(now: number) {
		const reef = this.playing && this.ready && now < this.reefActiveUntil && this.balance.reef >= 0.22;
		const cinder = this.playing && this.ready && now < this.cinderActiveUntil && this.balance.cinder >= 0.22;
		this.onActivity?.({ ready: this.ready, singing: reef || cinder, reef, cinder });
	}
}
