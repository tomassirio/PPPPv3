// Fast mode's sound effects at 1×: the console says which began and ended (effects.go), and each plays
// here whole, as the cartridge has it. Four times as many come as in 1×, so they may overlap.

import { cryURL, musicURL, type Game } from './api.ts';

/** What the console says of a sound: a song of the cartridge, or a cry. on: 0 ended, 1 began, 2 on already. */
export type Heard = { fx: number; cry: boolean; on: number };
type Track = { buffer: AudioBuffer; loops: boolean; loopStart: number; loopEnd: number };

/** From here on the cartridges' songs are music: on an effects' player, a fanfare, and the music waits for it. */
const FANFARE = 350;
/** Later than this after its press (still loading), an effect is worse than none. */
const LATE_MS = 600;
const VOICES = 8;
/** A cry is cut raw off the cartridge; the game plays it this much softer. */
const CRY_GAIN = 0.6;

/** Whether a sound that has loaded still plays: a loop while it is on, the rest when just begun. */
export const plays = (loops: boolean, on: number, stillOn: boolean, waited: number) => (loops ? stillOn : on === 1 && waited <= LATE_MS);

export class Effects {
	private ctx: AudioContext;
	private out: AudioNode;
	private music: GainNode;
	private on = new Set<string>(); // what the console has on now
	private voices = new Map<string, { src: AudioBufferSourceNode; loops: boolean; fanfare: boolean }>(); // oldest first
	// ponytail: kept for the page's life, a few hundred short sounds at most; drop the oldest if memory shows it.
	private tracks = new Map<string, Promise<Track | null>>();

	/** music: turned down while a fanfare plays. */
	constructor(ctx: AudioContext, out: AudioNode, music: GainNode) {
		this.ctx = ctx;
		this.out = out;
		this.music = music;
	}

	async hear(game: Game, h: Heard) {
		const key = `${game}:${h.cry ? 'cry' : 'fx'}:${h.fx}`;
		if (h.on === 0) {
			this.on.delete(key);
			if (this.voices.get(key)?.loops) this.stop(key);
			return; // the rest ring out at their own pace
		}
		this.on.add(key);
		const asked = performance.now();
		const t = await this.track(key, h.cry ? cryURL(game, h.fx) : musicURL(game, h.fx));
		if (!t || !plays(t.loops, h.on, this.on.has(key), performance.now() - asked)) return;
		if (t.loops && this.voices.has(key)) return;
		this.stop(key);
		if (this.voices.size >= VOICES) {
			const oldest = [...this.voices].find(([, v]) => !v.loops && !v.fanfare);
			if (oldest) this.stop(oldest[0]);
		}
		const src = this.ctx.createBufferSource();
		src.buffer = t.buffer;
		src.loop = t.loops;
		if (t.loops && t.loopEnd > t.loopStart) {
			src.loopStart = t.loopStart;
			src.loopEnd = t.loopEnd;
		}
		const g = this.ctx.createGain();
		g.gain.value = h.cry ? CRY_GAIN : 1;
		src.connect(g).connect(this.out);
		src.onended = () => {
			g.disconnect();
			if (this.voices.get(key)?.src === src) this.voices.delete(key);
			this.mix();
		};
		this.voices.set(key, { src, loops: t.loops, fanfare: !h.cry && h.fx >= FANFARE });
		src.start();
		this.mix();
	}

	/** Out of fast mode, or of the game: silence, and nothing still loading may play. */
	clear() {
		this.on.clear();
		for (const key of [...this.voices.keys()]) this.stop(key);
		this.mix();
	}

	private stop(key: string) {
		const v = this.voices.get(key);
		this.voices.delete(key);
		v?.src.stop();
	}

	private mix() {
		const fanfare = [...this.voices.values()].some((v) => v.fanfare);
		this.music.gain.setTargetAtTime(fanfare ? 0 : 1, this.ctx.currentTime, fanfare ? 0.02 : 0.15);
	}

	private track(key: string, url: string): Promise<Track | null> {
		let p = this.tracks.get(key);
		if (!p) {
			p = this.load(url).catch(() => {
				this.tracks.delete(key); // asked again the next time
				return null;
			});
			this.tracks.set(key, p);
		}
		return p;
	}

	private async load(url: string): Promise<Track> {
		const res = await fetch(url, { credentials: 'same-origin' });
		if (!res.ok) throw new Error(res.statusText);
		const at = (name: string) => Number(res.headers.get(name)) || 0;
		const loops = res.headers.get('X-Music-Loop') === '1';
		return { buffer: await this.ctx.decodeAudioData(await res.arrayBuffer()), loops, loopStart: at('X-Music-Loop-Start'), loopEnd: at('X-Music-Loop-End') };
	}
}
