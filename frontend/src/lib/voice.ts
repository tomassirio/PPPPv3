// Undertale / Animal Crossing–style speech synthesizer for Cinder & Reef using pure Web Audio API.
// Maps characters onto host-specific pentatonic speech pitches and mood inflections so each host
// has a distinct, lovable vocal personality without any external audio assets.
import type { Host, Mood } from './report.ts';

export type BlipSpec = {
	freq: number;
	endFreq: number;
	wave: OscillatorType;
	filterHz: number;
	duration: number;
	gain: number;
};

// Pentatonic semitone steps keep speech melodies cute and musical instead of harsh random beeps.
const PENTATONIC = [0, 2, 4, 7, 9, 12];

const MOOD_PITCH: Record<Mood, number> = {
	happy: 1.0,
	hyped: 1.12,
	smug: 0.98,
	salty: 0.87,
	shocked: 1.18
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
		const slide = mood === 'hyped' || mood === 'shocked' ? 1.12 : mood === 'salty' ? 0.9 : 1.04;
		return {
			freq: Math.round(base),
			endFreq: Math.round(base * slide),
			wave: mood === 'salty' ? 'sawtooth' : 'triangle',
			filterHz: mood === 'salty' ? 1700 : 2400,
			duration: 0.044,
			gain: mood === 'salty' ? 0.075 : 0.1
		};
	}

	// Reef: warm, breezy, chill surfer-buddy voice (lower pitch, mellow sine/triangle bloop).
	const base = 225 * semi * moodMul;
	const slide = mood === 'smug' ? 1.08 : mood === 'salty' ? 0.92 : mood === 'shocked' ? 1.16 : 1.03;
	return {
		freq: Math.round(base),
		endFreq: Math.round(base * slide),
		wave: mood === 'salty' ? 'triangle' : 'sine',
		filterHz: 1400,
		duration: 0.052,
		gain: mood === 'salty' ? 0.09 : 0.115
	};
}

export class VoiceSynth {
	private ctx?: AudioContext;
	private muted: boolean;
	private volume: number;
	private lastAt = 0;

	constructor(muted = false, volume = 0.85) {
		this.muted = muted;
		this.volume = Math.min(1, Math.max(0, volume));
	}

	setMuted(muted: boolean) {
		this.muted = muted;
	}

	isMuted(): boolean {
		return this.muted;
	}

	private ensure(): AudioContext | undefined {
		if (typeof window === 'undefined') return undefined;
		const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
		if (!AC) return undefined;
		if (!this.ctx) this.ctx = new AC();
		return this.ctx;
	}

	/** Unlocks Web Audio on a user gesture (click, tap, keypress). */
	unlock() {
		const ctx = this.ensure();
		if (ctx && ctx.state === 'suspended') {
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
		if (now - this.lastAt < 0.042) return; // gentle throttle so fast typing stays smooth
		this.lastAt = now;

		this.playSpec(ctx, spec, now, 1);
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
		if (now - this.lastAt < 0.045) return;
		this.lastAt = now;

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

	close() {
		this.ctx?.close().catch(() => {});
		this.ctx = undefined;
	}
}
