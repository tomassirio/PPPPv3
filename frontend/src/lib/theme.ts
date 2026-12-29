// The PPPPv3 theme, "Legend": a recorded orchestra (samples: VSCO 2 CE, CC0), an arrangement a mode. Each comes with
// its tune (full) and without (sung): over that one Cinder and Reef sing it (THEME, by the menus' choir). Nuzlocke's
// drums would bury them, so there the orchestra plays the tune with them. All of it is one loop in step, so picking a mode or signing in only moves levels: the song never restarts.
import type { Mode } from './api.ts';
import type { HostBalance, ScoreNote, SongScore } from './choir.ts';
import type { Host } from './report.ts';

const EIGHTH = 60 / 152 / 2; // 152 BPM
const PAD = 0.25; // each file has this much of the loop again at both ends: an encoder's silence never shows

/** Each bar's chord: its root (MIDI) and the notes over it. */
const CHORDS: Record<string, [number, number, number]> = { Em: [52, 3, 7], C: [48, 4, 7], D: [50, 4, 7], B: [47, 4, 7], Am: [45, 3, 7], G: [43, 4, 7] };
const BARS = 'Em C D Em Em C D B Am Em D G Am Em C B C D Em G C D B B'.split(' ');
const SECONDS = BARS.length * 8 * EIGHTH;

/** The tune, a bar each: a pitch and its eighths; "-" rests. */
const TUNE = [
	'E5:3 B4:1 E5:1 F#5:1 G5:2', 'G5:3 F#5:1 E5:2 G5:2', 'A5:3 G5:1 F#5:2 A5:2', 'B5:6 -:2',
	'E5:3 B4:1 E5:1 F#5:1 G5:2', 'C6:3 B5:1 G5:2 E5:2', 'A5:2 B5:1 A5:1 F#5:2 D5:2', 'D#5:2 F#5:2 B5:4',
	'C6:3 B5:1 A5:2 E5:2', 'B5:3 A5:1 G5:2 E5:2', 'A5:3 G5:1 F#5:2 D5:2', 'G5:2 A5:2 B5:4',
	'C6:3 B5:1 A5:2 C6:2', 'B5:3 G5:1 E5:2 G5:2', 'A5:1 G5:1 E5:1 G5:1 C6:4', 'B5:3 A5:1 F#5:2 D#5:2',
	'G5:4 E5:2 G5:2', 'A5:4 F#5:2 A5:2', 'B5:4 G5:2 B5:2', 'D6:6 B5:2',
	'C6:3 B5:1 G5:4', 'A5:3 B5:1 A5:2 F#5:2', 'B5:2 F#5:1 D#5:1 F#5:2 B5:2', 'B5:4 A5:2 F#5:2'
];
const SEMI: Record<string, number> = { C: 0, 'C#': 1, D: 2, 'D#': 3, E: 4, F: 5, 'F#': 6, G: 7, 'G#': 8, A: 9, B: 11 };

function compose(): SongScore {
	const high: ScoreNote[] = [];
	const low: ScoreNote[] = [];
	TUNE.forEach((bar, b) => {
		let at = b * 8;
		const [root, ...over] = CHORDS[BARS[b]];
		const chord = [0, ...over].map((i) => (root + i) % 12);
		for (const word of bar.split(' ')) {
			const [pitch, eighths] = word.split(':');
			const note = { t: at * EIGHTH, d: Number(eighths) * EIGHTH, v: 110 };
			at += Number(eighths);
			if (pitch === '-') continue;
			const k = SEMI[pitch.slice(0, -1)] + 12 * (Number(pitch.slice(-1)) + 1);
			high.push({ ...note, k });
			// Reef under her: the chord's next note down, an octave lower
			let under = k - 15;
			while (!chord.includes(under % 12)) under--;
			low.push({ ...note, k: under });
		}
	});
	const track = (part: 'low' | 'high', notes: ScoreNote[]) => ({ part, notes, avgPitch: notes.reduce((sum, n) => sum + n.k, 0) / notes.length });
	return { loops: true, loopStart: 0, loopEnd: SECONDS, beat: EIGHTH * 2, tracks: [track('high', high), track('low', low)] };
}
/** What Cinder (the tune) and Reef (under it) sing. */
export const THEME = compose();

/** The tune by one host alone, in their own register: the other has no part in it. */
const alone = (part: 'low' | 'high'): SongScore => ({ ...THEME, tracks: [{ ...THEME.tracks[0], part }] });
export const SOLO: Record<Host, SongScore> = { cinder: alone('high'), reef: alone('low') };

const MODES: Mode[] = ['experienced', 'rookie', 'nuzlocke'];
const UNDER = 0.9; // the orchestra's level while the hosts sing over it
/** How loud the hosts sing over each arrangement. */
export const SING: Record<Mode, number> = { rookie: 0.28, experienced: 0.58, nuzlocke: 0.8 };

/** How loud each host sings. `lead`: the one pointed at comes forward, the other falls back under them. */
export function themeBalance(mode: Mode, lead: Host | null): HostBalance {
	const { reef, cinder } = { reef: SING[mode] * 0.8, cinder: SING[mode] };
	if (!lead) return { reef, cinder };
	const level = (h: Host, own: number) => own * (h === lead ? 1.3 : 0.18);
	return { reef: level('reef', reef), cinder: level('cinder', cinder) };
}

export class ThemePlayer {
	private ctx?: AudioContext;
	private master?: GainNode;
	private decks = new Map<string, { src: AudioBufferSourceNode; gain: GainNode }>();
	private loaded = new Map<string, Promise<AudioBuffer>>();
	private began = 0; // the context's time at the song's start
	private on = false;
	private seq = 0;
	private sound?: { src: AudioBufferSourceNode; gain: GainNode }; // once()
	private onceSeq = 0;
	private heard = ''; // the file to be heard
	private level = 1; // and how loud
	private onAwake: (awake: boolean) => void;

	/** `onAwake`: whether the browser lets sound out yet (it waits for the first press). */
	constructor(onAwake: (awake: boolean) => void) {
		this.onAwake = onAwake;
	}

	private context(): AudioContext {
		if (this.ctx) return this.ctx;
		const ctx = (this.ctx = new AudioContext());
		this.master = ctx.createGain();
		this.master.connect(ctx.destination);
		ctx.onstatechange = () => this.onAwake(ctx.state === 'running');
		this.onAwake(ctx.state === 'running');
		return ctx;
	}

	/** From a press: lets the sound out. */
	unlock() {
		if (this.ctx?.state !== 'running') this.ctx?.resume().catch(() => {});
	}

	/** Where the song is, in seconds. */
	position(): number {
		return this.ctx ? (this.ctx.currentTime - this.began) % SECONDS : 0;
	}

	private load(ctx: AudioContext, url: string): Promise<AudioBuffer> {
		let p = this.loaded.get(url);
		if (!p) {
			p = fetch(url)
				.then((r) => (r.ok ? r.arrayBuffer() : Promise.reject(new Error(`${url}: ${r.status}`))))
				.then((b) => ctx.decodeAudioData(b));
			p.catch(() => this.loaded.delete(url));
			this.loaded.set(url, p);
		}
		return p;
	}

	/** Fetches sounds ahead of their press. */
	ready(urls: string[]) {
		for (const url of urls) void this.load(this.context(), url).catch(() => {});
	}

	/** Plays a sound over the song, in place of the last one. */
	async once(url: string, volume: number) {
		const ctx = this.context();
		const seq = ++this.onceSeq;
		const buffer = await this.load(ctx, url).catch(() => null);
		if (!buffer || seq !== this.onceSeq) return;
		this.sound?.gain.gain.setTargetAtTime(0, ctx.currentTime, 0.03);
		this.sound?.src.stop(ctx.currentTime + 0.2);
		const src = new AudioBufferSourceNode(ctx, { buffer });
		const gain = new GainNode(ctx, { gain: volume });
		src.connect(gain).connect(ctx.destination);
		src.start();
		this.sound = { src, gain };
	}

	/** The levels: the one to be heard up, the others down. Until it has come, what plays plays on. */
	private mix() {
		if (!this.decks.has(this.heard)) return;
		for (const [file, d] of this.decks)
			d.gain.gain.setTargetAtTime(file === this.heard ? this.level : 0, this.ctx!.currentTime, 0.18);
	}

	/** Plays a mode's arrangement, with its tune or for the hosts to sing over; from `from` when it was off. `spare`:
	 * the other modes' come too, for a change at once. */
	async play(from: number, mode: Mode, sung: boolean, volume: number, spare: boolean) {
		const ctx = this.context();
		const seq = ++this.seq;
		const master = this.master!.gain;
		if (!this.on) {
			this.on = true;
			this.began = ctx.currentTime - (from % SECONDS);
			master.setValueAtTime(0, ctx.currentTime);
		}
		master.setTargetAtTime(volume, ctx.currentTime, 0.12);
		const file = (m: Mode) => `${sung && m !== 'nuzlocke' ? 'sung' : 'full'}-${m}`;
		this.heard = file(mode);
		this.level = sung ? UNDER : 1;
		this.mix();
		// the one that is heard first, then the others
		for (const f of [this.heard, ...(spare ? MODES.map(file) : [])]) {
			if (this.decks.has(f)) continue;
			const buffer = await this.load(ctx, `/theme/${f}.m4a`).catch(() => null);
			if (seq !== this.seq) return;
			if (!buffer) continue;
			const src = new AudioBufferSourceNode(ctx, { buffer, loop: true, loopStart: PAD, loopEnd: PAD + SECONDS });
			const gain = new GainNode(ctx, { gain: 0 });
			src.connect(gain).connect(this.master!);
			const at = ctx.currentTime + 0.03;
			src.start(at, PAD + ((at - this.began) % SECONDS));
			this.decks.set(f, { src, gain });
			this.mix();
		}
	}

	stop() {
		this.seq++;
		this.on = false;
		if (!this.ctx) return;
		const now = this.ctx.currentTime;
		for (const { src, gain } of this.decks.values()) {
			gain.gain.cancelScheduledValues(now);
			gain.gain.setTargetAtTime(0, now, 0.12);
			src.stop(now + 0.7);
		}
		this.decks.clear();
	}
}
