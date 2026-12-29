// Undertale / Animal Crossing / Splatoon–style speech synthesizer for Cinder & Reef using pure Web Audio API.
// Maps characters onto host-specific pentatonic speech pitches and mood inflections, plus an excited
// dual-formant vocal cheer engine for their signature duet catchphrase!
import { loadPrefs, volumeOf } from './prefs.ts';
import type { Host, Mood } from './report.ts';

export type BlipSpec = {
	freq: number;
	endFreq: number;
	wave: OscillatorType;
	filterHz: number;
	duration: number;
	gain: number;
};

export type CatchphraseSpec = BlipSpec & {
	harmonicFreq: number;
	harmonicEndFreq: number;
	formantHz: number;
};

// Pentatonic semitone steps keep speech melodies cute and musical instead of harsh random beeps.
const PENTATONIC = [0, 2, 4, 7, 9, 12];
// Bright major-hexatonic steps for excited catchphrase delivery.
const HYPE_SCALE = [0, 2, 4, 7, 9, 12, 14, 16];

const MOOD_PITCH: Record<Mood, number> = {
	happy: 1.0,
	hyped: 1.12,
	smug: 0.98,
	salty: 0.87,
	shocked: 1.18,
	cheer: 1.16
};

/** Computes a single syllable synth spec for a typed character, or null for spaces/punctuation. */
export function voiceBlip(host: Host, mood: Mood, ch: string): BlipSpec | null {
	if (!/[a-zA-Z0-9]/.test(ch)) return null;
	const code = ch.toUpperCase().charCodeAt(0);
	const step = PENTATONIC[code % PENTATONIC.length];
	const semi = Math.pow(2, step / 12);
	const moodMul = MOOD_PITCH[mood];

	if (host === 'cinder') {
		// Bright, fiery, energetic voice (higher pitch, crisp triangle/square feel).
		const base = 415 * semi * moodMul;
		const slide = mood === 'hyped' || mood === 'shocked' ? 1.14 : mood === 'salty' ? 0.89 : 1.05;
		return {
			freq: Math.round(base),
			endFreq: Math.round(base * slide),
			wave: mood === 'salty' ? 'sawtooth' : 'triangle',
			filterHz: mood === 'salty' ? 1700 : 2500,
			duration: 0.046,
			gain: mood === 'salty' ? 0.075 : 0.1
		};
	}

	// Reef: warm, breezy, chill surfer-buddy voice (lower pitch, mellow sine/triangle bloop).
	const base = 225 * semi * moodMul;
	const slide = mood === 'smug' ? 1.09 : mood === 'salty' ? 0.91 : mood === 'shocked' ? 1.18 : 1.04;
	return {
		freq: Math.round(base),
		endFreq: Math.round(base * slide),
		wave: mood === 'salty' ? 'triangle' : 'sine',
		filterHz: 1450,
		duration: 0.054,
		gain: mood === 'salty' ? 0.09 : 0.115
	};
}

/** Computes an excited, rising vocal-formant syllable spec for the hosts' daily catchphrase callout.
 * progress (0..1) lifts excitement toward the exclamation mark! */
export function catchphraseBlip(host: Host, ch: string, progress = 0.5): CatchphraseSpec | null {
	if (!/[a-zA-Z0-9!]/.test(ch)) return null;
	const clamped = Math.min(1, Math.max(0, progress));
	const lift = 1 + clamped * 0.22;
	const code = ch.toUpperCase().charCodeAt(0);
	const step = ch === '!' ? 16 : HYPE_SCALE[code % HYPE_SCALE.length];
	const semi = Math.pow(2, step / 12);

	if (host === 'cinder') {
		// Exuberant fiery idol callout: soaring bright scoop + crisp upper formant shimmer!
		const base = 490 * semi * lift;
		const scoop = ch === '!' ? 1.32 : 1.22;
		return {
			freq: Math.round(base),
			endFreq: Math.round(base * scoop),
			harmonicFreq: Math.round(base * 1.5),
			harmonicEndFreq: Math.round(base * 1.5 * scoop),
			formantHz: 2950,
			wave: 'triangle',
			filterHz: 3400,
			duration: ch === '!' ? 0.13 : 0.064,
			gain: ch === '!' ? 0.125 : 0.11
		};
	}

	// Reef: stoked surfer-hype whoop: rich buoyant scoop + warm resonant fifth!
	const base = 275 * semi * lift;
	const scoop = ch === '!' ? 1.28 : 1.19;
	return {
		freq: Math.round(base),
		endFreq: Math.round(base * scoop),
		harmonicFreq: Math.round(base * 1.498),
		harmonicEndFreq: Math.round(base * 1.498 * scoop),
		formantHz: 1750,
		wave: 'triangle',
		filterHz: 2100,
		duration: ch === '!' ? 0.14 : 0.072,
		gain: ch === '!' ? 0.135 : 0.12
	};
}

/** A shout's syllables, each with its second: every other letter, a breath between words, the end held as a "!". */
export function shoutBlips(host: Host, words: string): { at: number; spec: CatchphraseSpec }[] {
	const text = words.replace(/[^a-z0-9 ]/gi, '');
	const out: { at: number; spec: CatchphraseSpec }[] = [];
	let at = 0;
	for (const word of text.split(' ').filter(Boolean)) {
		for (let i = 0; i < word.length; i += 2) {
			out.push({ at, spec: catchphraseBlip(host, word[i], out.length / (text.length / 2))! });
			at += 0.075;
		}
		at += 0.045;
	}
	out.push({ at, spec: catchphraseBlip(host, '!', 1)! });
	return out;
}

/** Whether Cinder and Reef are heard: on until turned off (Settings, or a mute button beside them), and
 * apart from the game's own mute. This browser's. */
const VOICES_KEY = 'ppppv3:voices:v1';
export function voicesOn(): boolean {
	try {
		return localStorage.getItem(VOICES_KEY) !== 'off';
	} catch {
		return true;
	}
}
let voiceVolume = volumeOf(loadPrefs(), 'voices');
let voiceMuted = !voicesOn();

function syncVoicePrefs() {
	voiceVolume = volumeOf(loadPrefs(), 'voices');
	try {
		voiceMuted = localStorage.getItem(VOICES_KEY) === 'off';
	} catch {
		// keep in-memory voiceMuted in private mode
	}
}

export function setVoices(on: boolean) {
	voiceMuted = !on;
	try {
		localStorage.setItem(VOICES_KEY, on ? 'on' : 'off');
	} catch {
		// private mode: until the page goes
	}
	if (typeof window !== 'undefined') {
		window.dispatchEvent(new Event('pppp:audio-prefs'));
	}
}

// One context for every host on the page: browsers keep it silent until the first click, tap or key, so
// that one, wherever it lands, opens it for all of them (a host card arrives without any).
let shared: AudioContext | undefined;
let lastAt = 0; // the last syllable: cards that talk at once take turns
if (typeof window !== 'undefined') {
	window.addEventListener('pppp:audio-prefs', syncVoicePrefs);
	window.addEventListener('storage', syncVoicePrefs);
	const wake = () => shared?.state === 'running' || new VoiceSynth().unlock();
	for (const e of ['pointerup', 'keydown']) window.addEventListener(e, wake, { passive: true });
}

export class VoiceSynth {
	constructor() {
		syncVoicePrefs();
	}

	private get muted(): boolean {
		return voiceMuted;
	}

	private get volume(): number {
		return voiceVolume;
	}

	/** Kept for every host, on every page. */
	setMuted(muted: boolean) {
		setVoices(!muted);
	}

	isMuted(): boolean {
		return this.muted;
	}

	private ensure(): AudioContext | undefined {
		if (typeof window === 'undefined') return undefined;
		const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
		if (!AC) return undefined;
		return (shared ??= new AC());
	}

	/** Unlocks Web Audio on a user gesture (click, tap, keypress). */
	unlock() {
		if (this.muted) return;
		const ctx = this.ensure();
		if (ctx && ctx.state !== 'running') {
			ctx.resume().catch(() => {});
		}
	}

	/** Plays one Undertale/Animalese syllable blip for the speaking host. */
	speakChar(host: Host, mood: Mood, ch: string) {
		if (this.muted || this.volume <= 0) return;
		const spec = voiceBlip(host, mood, ch);
		if (!spec) return;
		const ctx = this.ensure();
		if (!ctx || ctx.state !== 'running') return;

		const now = ctx.currentTime;
		if (now - lastAt < 0.04) return; // gentle throttle so fast typing stays smooth
		lastAt = now;

		this.playSpec(ctx, spec, now, 1);
	}

	/** Plays an excited, dual-formant vocal syllable for the day's catchphrase callout! */
	speakCatchphrase(host: Host, ch: string, progress: number) {
		if (this.muted || this.volume <= 0) return;
		const spec = catchphraseBlip(host, ch, progress);
		if (!spec) return;
		const ctx = this.ensure();
		if (!ctx || ctx.state !== 'running') return;

		const now = ctx.currentTime;
		if (now - lastAt < 0.044) return;
		lastAt = now;

		this.playCatchphraseSpec(ctx, spec, now, 1);
	}

	/** One host's shout, their half of a catchphrase, by itself: no line is typed with it. From a press. */
	shout(host: Host, words: string) {
		if (this.muted || this.volume <= 0) return;
		const ctx = this.ensure();
		if (!ctx) return;
		const play = () => {
			for (const { at, spec } of shoutBlips(host, words)) this.playCatchphraseSpec(ctx, spec, ctx.currentTime + 0.02 + at, 1);
		};
		if (ctx.state === 'running') play();
		else ctx.resume().then(play, () => {});
	}

	/** Exuberant Splatoon-style dual-host unison cheer + sparkle chime at the end of the catchphrase! */
	catchphraseCheer() {
		if (this.muted || this.volume <= 0) return;
		const ctx = this.ensure();
		if (!ctx || ctx.state !== 'running') return;

		const t0 = ctx.currentTime + 0.015;
		// Cinder & Reef harmonized rising whoop!
		const voices: Array<{ startHz: number; peakHz: number; wave: OscillatorType; delay: number; gain: number }> = [
			{ startHz: 587.33, peakHz: 880.0, wave: 'triangle', delay: 0, gain: 0.095 }, // Cinder D5 -> A5
			{ startHz: 329.63, peakHz: 440.0, wave: 'triangle', delay: 0.018, gain: 0.105 }, // Reef E4 -> A4
			{ startHz: 783.99, peakHz: 1174.66, wave: 'sine', delay: 0.04, gain: 0.065 } // Sparkle harmonic G5 -> D6
		];

		for (const v of voices) {
			const at = t0 + v.delay;
			const dur = 0.22;
			const osc = ctx.createOscillator();
			const bp = ctx.createBiquadFilter();
			const amp = ctx.createGain();

			osc.type = v.wave;
			osc.frequency.setValueAtTime(v.startHz, at);
			osc.frequency.exponentialRampToValueAtTime(v.peakHz, at + 0.11);
			osc.frequency.exponentialRampToValueAtTime(v.peakHz * 1.03, at + dur);

			bp.type = 'lowpass';
			bp.frequency.setValueAtTime(3200, at);

			const peak = v.gain * this.volume;
			amp.gain.setValueAtTime(0.0001, at);
			amp.gain.linearRampToValueAtTime(peak, at + 0.018);
			amp.gain.exponentialRampToValueAtTime(0.0001, at + dur);

			osc.connect(bp);
			bp.connect(amp);
			amp.connect(ctx.destination);
			osc.start(at);
			osc.stop(at + dur + 0.02);
		}

		// Bright 2-note broadcast sparkle tail
		[1046.5, 1318.5].forEach((hz, idx) => {
			const at = t0 + 0.09 + idx * 0.065;
			const dur = 0.18;
			const osc = ctx.createOscillator();
			const amp = ctx.createGain();
			osc.type = 'sine';
			osc.frequency.setValueAtTime(hz, at);
			const peak = 0.055 * this.volume;
			amp.gain.setValueAtTime(0.0001, at);
			amp.gain.linearRampToValueAtTime(peak, at + 0.01);
			amp.gain.exponentialRampToValueAtTime(0.0001, at + dur);
			osc.connect(amp);
			amp.connect(ctx.destination);
			osc.start(at);
			osc.stop(at + dur + 0.02);
		});
	}

	/** Plays Cinder & Reef in playful unison for their joint Splatoon-style catchphrase. */
	speakBoth(mood: Mood, ch: string) {
		if (this.muted || this.volume <= 0) return;
		const c = voiceBlip('cinder', mood, ch);
		const r = voiceBlip('reef', mood, ch);
		if (!c || !r) return;
		const ctx = this.ensure();
		if (!ctx || ctx.state !== 'running') return;

		const now = ctx.currentTime;
		if (now - lastAt < 0.045) return;
		lastAt = now;

		this.playSpec(ctx, c, now, 0.65);
		this.playSpec(ctx, r, now + 0.008, 0.7);
	}

	private playSpec(ctx: AudioContext, spec: BlipSpec, at: number, scale: number) {
		const osc = ctx.createOscillator();
		const filter = ctx.createBiquadFilter();
		const amp = ctx.createGain();

		osc.type = spec.wave;
		osc.frequency.setValueAtTime(spec.freq, at);
		osc.frequency.exponentialRampToValueAtTime(Math.max(40, spec.endFreq), at + spec.duration);

		filter.type = 'lowpass';
		filter.frequency.setValueAtTime(spec.filterHz, at);

		const peak = spec.gain * this.volume * scale;
		amp.gain.setValueAtTime(0.0001, at);
		amp.gain.linearRampToValueAtTime(peak, at + 0.006);
		amp.gain.exponentialRampToValueAtTime(0.0001, at + spec.duration);

		osc.connect(filter);
		filter.connect(amp);
		amp.connect(ctx.destination);

		osc.start(at);
		osc.stop(at + spec.duration + 0.01);
	}

	private playCatchphraseSpec(ctx: AudioContext, spec: CatchphraseSpec, at: number, scale: number) {
		// Layer 1: expressive fundamental voice with enthusiastic upward pitch scoop
		const osc = ctx.createOscillator();
		const formant = ctx.createBiquadFilter();
		const amp = ctx.createGain();

		osc.type = spec.wave;
		osc.frequency.setValueAtTime(spec.freq, at);
		osc.frequency.exponentialRampToValueAtTime(Math.max(50, spec.endFreq), at + spec.duration);

		formant.type = 'peaking';
		formant.frequency.setValueAtTime(spec.formantHz, at);
		formant.Q.setValueAtTime(2.6, at);
		formant.gain.setValueAtTime(5.5, at);

		const lp = ctx.createBiquadFilter();
		lp.type = 'lowpass';
		lp.frequency.setValueAtTime(spec.filterHz, at);

		const peak = spec.gain * this.volume * scale;
		amp.gain.setValueAtTime(0.0001, at);
		amp.gain.linearRampToValueAtTime(peak, at + 0.007);
		amp.gain.exponentialRampToValueAtTime(0.0001, at + spec.duration);

		osc.connect(formant);
		formant.connect(lp);
		lp.connect(amp);
		amp.connect(ctx.destination);

		osc.start(at);
		osc.stop(at + spec.duration + 0.015);

		// Layer 2: bright harmonic overtone for excited broadcast sparkle
		const harm = ctx.createOscillator();
		const hAmp = ctx.createGain();
		harm.type = 'sine';
		harm.frequency.setValueAtTime(spec.harmonicFreq, at);
		harm.frequency.exponentialRampToValueAtTime(Math.max(60, spec.harmonicEndFreq), at + spec.duration);

		const hPeak = peak * 0.36;
		hAmp.gain.setValueAtTime(0.0001, at);
		hAmp.gain.linearRampToValueAtTime(hPeak, at + 0.008);
		hAmp.gain.exponentialRampToValueAtTime(0.0001, at + spec.duration * 0.92);

		harm.connect(hAmp);
		hAmp.connect(ctx.destination);
		harm.start(at);
		harm.stop(at + spec.duration + 0.015);
	}

	/** Short 4-note celebratory chiptune fanfare for Season Finale broadcasts. Returns true if played. */
	fanfare(): boolean {
		if (this.muted || this.volume <= 0) return false;
		const ctx = this.ensure();
		if (!ctx || ctx.state !== 'running') return false;

		const notes = [523.25, 659.25, 783.99, 1046.5]; // C5, E5, G5, C6
		const t0 = ctx.currentTime + 0.02;
		notes.forEach((freq, idx) => {
			const start = t0 + idx * 0.085;
			const dur = idx === notes.length - 1 ? 0.28 : 0.095;
			const osc = ctx.createOscillator();
			const amp = ctx.createGain();
			osc.type = 'triangle';
			osc.frequency.setValueAtTime(freq, start);
			const peak = 0.095 * this.volume;
			amp.gain.setValueAtTime(0.0001, start);
			amp.gain.linearRampToValueAtTime(peak, start + 0.012);
			amp.gain.exponentialRampToValueAtTime(0.0001, start + dur);
			osc.connect(amp);
			amp.connect(ctx.destination);
			osc.start(start);
			osc.stop(start + dur + 0.02);
		});
		return true;
	}

	/** A snare roll that swells for `sec` seconds, before a winner is named. Returns what stops it. */
	drumroll(sec: number): () => void {
		if (this.muted || this.volume <= 0) return () => {};
		const ctx = this.ensure();
		if (!ctx || ctx.state !== 'running') return () => {};
		const buf = ctx.createBuffer(1, Math.ceil(ctx.sampleRate * sec), ctx.sampleRate);
		const ch = buf.getChannelData(0);
		const hit = ctx.sampleRate / 22;
		for (let i = 0; i < ch.length; i++) ch[i] = (Math.random() * 2 - 1) * Math.exp((-5 * (i % hit)) / hit) * (0.25 + 0.75 * (i / ch.length) ** 2);
		const src = ctx.createBufferSource();
		const band = ctx.createBiquadFilter();
		const amp = ctx.createGain();
		src.buffer = buf;
		band.type = 'bandpass';
		band.frequency.value = 1150;
		band.Q.value = 0.6;
		amp.gain.value = 0.3 * this.volume;
		src.connect(band).connect(amp).connect(ctx.destination);
		src.start();
		return () => amp.gain.setTargetAtTime(0, ctx.currentTime, 0.02);
	}

	/** Extended royal championship fanfare for the Grand Finale. Returns true if played. */
	grandFanfare(): boolean {
		if (this.muted || this.volume <= 0) return false;
		const ctx = this.ensure();
		if (!ctx || ctx.state !== 'running') return false;

		const notes = [392.0, 523.25, 659.25, 783.99, 987.77, 1046.5]; // G4, C5, E5, G5, B5, C6
		const t0 = ctx.currentTime + 0.02;
		notes.forEach((freq, idx) => {
			const start = t0 + idx * 0.085;
			const dur = idx === notes.length - 1 ? 0.56 : 0.16;
			for (const [type, mult, detune] of [
				['triangle', 1, 0],
				['sine', 0.45, 700]
			] as const) {
				const osc = ctx.createOscillator();
				const amp = ctx.createGain();
				osc.type = type;
				osc.frequency.setValueAtTime(freq, start);
				if (detune) osc.detune.setValueAtTime(detune, start);
				const peak = 0.095 * mult * this.volume;
				amp.gain.setValueAtTime(0.0001, start);
				amp.gain.linearRampToValueAtTime(peak, start + 0.015);
				amp.gain.exponentialRampToValueAtTime(0.0001, start + dur);
				osc.connect(amp);
				amp.connect(ctx.destination);
				osc.start(start);
				osc.stop(start + dur + 0.02);
			}
		});
		return true;
	}
}
