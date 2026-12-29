// How Cinder and Reef move: springs, mood changes, idle life, lips, and how a pose's parts bend. Pure (no DOM,
// no GL), so it is tested in node; gl.ts draws what this works out. Units: drawing pixels, radians, seconds.
//
// The body moves as one: every part uses the same field, so clothes never slide apart. Only loose parts (hair,
// bangs, hems, tails, the pendant) bend on their own, each from its joint. Heads and shoes are rigid.
import type { Dance } from '../dance.ts';
import type { Host, Mood } from '../report.ts';

type Point = [number, number];
export type Kind = 'body' | 'fix' | 'head' | 'arm' | 'arm2' | 'tap' | 'hair' | 'lock' | 'tail' | 'cloth' | 'pend';
export type Layer = {
	src: string;
	x: number;
	y: number;
	w: number;
	h: number;
	z: number;
	head: 0 | 1;
	kind: Kind;
	p?: Point; // the joint
	r0?: number; // bends from this far off the joint...
	r1?: number; // ...and fully from here
	ry?: Point; // or by height instead
};
export type Patch = { src: string; x: number; y: number; w: number; h: number };
export type Pose = { neck: Point; hip: Point; feet: Point[]; eyes: string | null; rest: string | null; layers: Layer[]; face: Record<string, Patch> };
export type Rig = { box: { w: number; h: number; foot: number; pad: number }; poses: Record<string, Pose> };

/** The mouths drawn for every face. */
export type Mouth = 'closed' | 'mid' | 'open' | 'o';

const smooth = (a: number, b: number, x: number) => {
	const t = Math.min(1, Math.max(0, (x - a) / (b - a)));
	return t * t * (3 - 2 * t);
};

// Loose parts: reach (radians), stiffness, damping, how much the joint's own motion drives them.
const LOOSE: Partial<Record<Kind, [number, number, number, number]>> = {
	hair: [0.11, 42, 0.3, 1],
	lock: [0.075, 60, 0.34, 1],
	tail: [0.22, 34, 0.24, 1.2],
	cloth: [0.06, 75, 0.36, 0.8],
	pend: [0.16, 70, 0.16, 1.6]
};

/** A layer as a small mesh, with its spring. */
export type Part = {
	l: Layer;
	rest: Float32Array;
	at: Float32Array; // where the vertices are now
	uv: Float32Array;
	index: Uint16Array;
	bend: Float32Array;
	field: Float32Array; // per vertex: foot lock, height, chest, upper body
	joint?: Float32Array; // the same for its joint
	a: number; // near and far bend, and their speeds
	b: number;
	va: number;
	vb: number;
	last?: Point;
	vx: number;
	vy: number;
};
export type Body = { pose: Pose; feetY: number; height: number; neck: Float32Array; parts: Part[]; face: Record<string, { rest: number[]; at: Float32Array }> };

/** Where a point sits on the body: planted feet do not move, the chest breathes, the top leans most. */
function place(pose: Pose, feetY: number, height: number, x: number, y: number): [number, number, number, number] {
	let lock = 1;
	for (const f of pose.feet) lock *= smooth(70, 200, Math.hypot(x - f[0], y - f[1]));
	const u = Math.max(0, (feetY - y) / height);
	return [lock, u, Math.exp(-(((u - 0.78) / 0.16) ** 2)), smooth(0.5, 0.85, u)];
}

/** A pose's meshes. A part bends only its own pixels, by their distance from its joint. */
export function build(pose: Pose): Body {
	const feetY = Math.max(...pose.feet.map((f) => f[1])) + 50;
	const height = feetY - pose.neck[1];
	const spot = (x: number, y: number) => new Float32Array(place(pose, feetY, height, x, y));
	const parts = pose.layers.map((l): Part => {
		const cell = l.kind === 'head' ? 1e4 : l.kind === 'body' || l.kind === 'fix' ? 22 : 13;
		const nx = Math.max(1, Math.round(l.w / cell));
		const ny = Math.max(1, Math.round(l.h / cell));
		const n = (nx + 1) * (ny + 1);
		const rest = new Float32Array(n * 2);
		const uv = new Float32Array(n * 2);
		const bend = new Float32Array(n);
		const field = new Float32Array(n * 4);
		const index: number[] = [];
		for (let j = 0, v = 0; j <= ny; j++)
			for (let i = 0; i <= nx; i++, v++) {
				const x = l.x + (l.w * i) / nx;
				const y = l.y + (l.h * j) / ny;
				rest.set([x, y], v * 2);
				uv.set([i / nx, j / ny], v * 2);
				if (l.ry) bend[v] = smooth(l.ry[0], l.ry[1], y);
				else if (l.p) bend[v] = smooth(l.r0 ?? 0, l.r1 ?? 1, Math.hypot(x - l.p[0], y - l.p[1]));
				field.set(place(pose, feetY, height, x, y), v * 4);
				if (i < nx && j < ny) index.push(v, v + 1, v + nx + 1, v + 1, v + nx + 2, v + nx + 1);
			}
		return { l, rest, at: new Float32Array(rest), uv, index: new Uint16Array(index), bend, field, joint: l.p && spot(...l.p), a: 0, b: 0, va: 0, vb: 0, vx: 0, vy: 0 };
	});
	const face = Object.fromEntries(
		Object.entries(pose.face).map(([name, p]) => {
			const rest = [p.x, p.y, p.x + p.w, p.y, p.x, p.y + p.h, p.x + p.w, p.y + p.h];
			return [name, { rest, at: new Float32Array(rest) }];
		})
	);
	return { pose, feetY, height, neck: spot(...pose.neck), parts, face };
}

const AXES = ['tilt', 'turn', 'nod', 'lean', 'hip', 'sq', 'arm', 'arm2', 'tap'] as const;
type Axis = (typeof AXES)[number];
type Axes = Record<Axis, number>;
const zero = (): Axes => ({ tilt: 0, turn: 0, nod: 0, lean: 0, hip: 0, sq: 0, arm: 0, arm2: 0, tap: 0 });
/** How a mood holds itself, on top of its drawing. */
const HOLD: Record<Mood, Partial<Axes>> = {
	happy: {},
	hyped: {},
	salty: {},
	smug: { tilt: -0.05, hip: 13, lean: -0.012, nod: -1 },
	shocked: { lean: -0.03, tilt: -0.03, sq: -0.012, nod: -1 },
	cheer: { nod: -1 }
};
const STEP = 1 / 120;

export class Motion {
	mood: Mood = 'happy';
	bodies: Partial<Record<Mood, Body>> = {};
	q = zero(); // where each axis is, how fast, and where it goes
	v = zero();
	to = zero();
	breath = 0;
	y = 0; // a hop, up is negative
	ghost = 0; // the after-image of a mood change, 1 to 0
	accent = 0; // the ink strokes beside a hyped or shocked head, 1 to 0
	blink = 1; // seconds to the next blink; below 0 it blinks
	mouth: Mouth = 'closed';
	talking = false;

	readonly host: Host;
	private still: boolean;
	private readonly rnd: () => number;
	private readonly d: 1 | -1; // which way is forward
	private readonly k: number; // Cinder snaps, Reef floats
	private readonly z: number;
	private time = 0;
	private left = 0;
	private vy = 0;
	private idle = 1;
	private tap = 0;
	private laugh = 0;
	private leap = 0; // seconds to the next jump of a cheer
	private leaps = 0;
	private plan: { at: number; run: () => void }[] = [];
	private prev = ' ';
	private caps = 0;
	private moved = -9; // when the mouth last changed
	private fed = false; // someone sends the letters or the notes
	private word = 0;
	private hold = 0;
	private dance: Dance | null = null;
	private beatAt = 0; // where the song is, in beats
	private lastBeat = 0;

	/** still: reduced motion. Poses change at once and only the mouth moves. */
	constructor(host: Host, still = false, rnd: () => number = Math.random) {
		this.host = host;
		this.still = still;
		this.rnd = rnd;
		this.d = host === 'cinder' ? 1 : -1;
		this.k = host === 'cinder' ? 210 : 125;
		this.z = host === 'cinder' ? 0.52 : 0.7;
	}

	/** Switches reduced motion live without rebuilding the WebGL stage. */
	setStill(still: boolean) {
		this.still = still;
		if (still) {
			this.plan = [];
			this.y = 0;
			this.vy = 0;
			this.breath = 0;
			this.ghost = 0;
			this.accent = 0;
			this.rest();
			this.q = { ...this.to };
			this.v = zero();
		}
	}

	get body(): Body | undefined {
		return this.bodies[this.mood];
	}

	/** Aims the axes, on top of how the mood holds itself. */
	private aim(o: Partial<Axes>) {
		if (this.plan.length) return; // winding up to another mood
		const base = HOLD[this.mood];
		for (const k of Object.keys(o) as Axis[]) this.to[k] = (o[k] ?? 0) + (base[k] ?? 0) * (k === 'tilt' || k === 'lean' || k === 'hip' ? this.d : 1);
	}
	rest() {
		this.aim(zero());
	}
	private after(sec: number, run: () => void) {
		this.plan.push({ at: this.time + sec, run });
	}

	/** To a mood, whose body is loaded: anticipation, the swap on the fastest frame, overshoot, settle. The mood it
	 * already has is a nod. */
	go(mood: Mood) {
		this.plan = [];
		if (this.still) {
			this.mood = mood;
			this.rest();
			this.q = { ...this.to };
			return;
		}
		if (mood === this.mood) {
			this.rest();
			this.v.nod += 9;
			return;
		}
		const d = this.d;
		Object.assign(this.to, { sq: 0.06, lean: -0.045 * d, nod: 1, arm: 0, arm2: 0, tilt: -0.03 * d });
		const wait = this.host === 'cinder' ? 0.095 : 0.14;
		this.after(wait, () => {
			this.to.sq = -0.03;
			this.v.sq = -0.05 * Math.sqrt(this.k);
		});
		this.after(wait + 0.045, () => this.swap(mood));
	}
	private swap(mood: Mood) {
		const d = this.d;
		const up = mood === 'hyped' || mood === 'cheer';
		const sad = mood === 'salty';
		const gasp = mood === 'shocked';
		this.mood = mood;
		this.ghost = 1;
		this.blink = 0;
		this.accent = up || gasp ? 1 : 0;
		this.idle = gasp ? 1.5 : 0.9;
		this.laugh = mood === 'smug' ? 0.95 : 0;
		this.leap = this.host === 'cinder' ? 0.3 : 0.6; // in turns
		this.leaps = 0;
		this.rest();
		Object.assign(this.q, { sq: up ? -0.05 : sad ? 0.07 : -0.025, lean: (up ? -0.08 : sad ? 0.03 : -0.03) * d, turn: -d, nod: sad ? -2 : 1, arm: up ? 0.2 * d : 0.09 * d, arm2: -0.16 * d, tilt: -0.05 * d });
		if (up) this.vy = -480;
		if (gasp) {
			this.vy = -300;
			this.q.lean = -0.075 * d;
		}
		if (sad) this.v.sq = 0.5;
		for (const p of this.body?.parts ?? []) {
			p.last = undefined;
			const loose = LOOSE[p.l.kind];
			if (loose) p.va += loose[0] * Math.sqrt(loose[1]) * 1.5 * d;
		}
	}

	/** Starts or stops talking. Letters come through say(); without them the mouth babbles. */
	talk(on: boolean) {
		if (on === this.talking) return;
		this.talking = on;
		this.mouth = 'closed';
		this.idle = 0.6;
		this.prev = ' ';
		this.caps = 0;
		this.fed = false;
		if (!on) this.rest();
	}
	/** The letter just typed: vowels open the mouth, pauses and m, b, p close it; a SHOUTED word throws the body in. */
	say(ch: string) {
		const vowel = /[aeiouy]/i;
		const held = this.time - this.moved;
		this.fed = true;
		if (vowel.test(ch) && !vowel.test(this.prev)) this.lips(/[ou]/i.test(ch) ? 'o' : /[ae]/i.test(ch) ? 'open' : 'mid');
		else if (/[.!?,]/.test(ch)) {
			this.lips('closed');
			this.rest();
		} else if (!vowel.test(ch) && held >= (this.host === 'cinder' ? 0.085 : 0.105)) this.lips(/[mbp\s]/i.test(ch) ? 'closed' : 'mid');
		this.caps = /[A-Z]/.test(ch) ? this.caps + 1 : 0;
		if (this.caps === 3) this.beat(true);
		else if (ch === ' ') this.beat(false);
		this.prev = ch;
	}
	private lips(m: Mouth) {
		if (m === this.mouth) return;
		this.mouth = m;
		this.moved = this.time;
	}
	/** The mouth of the note being sung: each new note lifts the body a little. */
	sing(m: Mouth) {
		this.fed = true;
		if (m !== 'closed' && this.mouth === 'closed' && !this.still && !this.dance) {
			this.v.sq -= 0.16;
			this.to.tilt = 0.035 * (this.word++ % 2 ? 1 : -1);
		}
		this.lips(m);
	}
	/** Dances to a song that is `beat` beats in; null stops. Call it every frame. */
	groove(dance: Dance | null, beat = 0) {
		if (dance !== this.dance) {
			this.dance = dance;
			this.lastBeat = Math.floor(beat);
			if (!dance) this.rest();
		}
		this.beatAt = beat;
	}
	/** Where the dance has the body now; the springs carry it there. What falls on a beat is a push. */
	private steps() {
		const d = this.d;
		const b = this.beatAt;
		const n = Math.floor(b);
		const into = b - n;
		const hit = n !== this.lastBeat;
		this.lastBeat = n;
		const side = n % 2 ? 1 : -1;
		const wave = (beats: number, late = 0) => Math.sin(((b - late) / beats) * 2 * Math.PI);
		if (this.dance === 'sway') {
			// the weight goes from foot to foot, four beats there and back, the head a little behind
			const s = wave(4);
			this.aim({ hip: 17 * s, lean: 0.02 * s, tilt: 0.065 * wave(4, 0.35), turn: d + 1.2 * s, nod: 0.9 * wave(2), sq: 0.012 + 0.012 * wave(2, 0.5), arm: 0.07 * wave(4, 0.5), arm2: -0.07 * wave(4, 0.5) });
		} else if (this.dance === 'bounce') {
			// down on every beat, head and fist with it, the weight thrown from foot to foot, a hop every other beat
			const down = into < 0.38;
			this.aim({ sq: down ? 0.07 : -0.03, nod: down ? 3.4 : -1.8, lean: 0.026 * d + 0.024 * side, hip: 13 * side, tilt: 0.06 * side, turn: d * (down ? 2.6 : -0.6), arm: (down ? 0.2 : -0.14) * d, arm2: down ? -0.14 : 0.2 });
			if (hit) this.v.sq += 0.45;
			if (hit && n % 2 === 0) {
				this.vy = n % 4 ? -330 : -480;
				if (n % 4 === 0) this.accent = 1;
			}
		} else {
			// the whole body in one wide arc, eight beats there and back, arms up; a leap as each half opens
			const s = wave(8);
			this.aim({ hip: 20 * s, lean: 0.034 * s, tilt: 0.085 * wave(8, 0.5), turn: d + 2 * s, nod: -1.6 + 0.8 * wave(2), sq: -0.012 + 0.014 * wave(2), arm: -0.06 * d + 0.12 * wave(2), arm2: -0.06 + 0.12 * wave(2, 1) });
			if (hit && n % 4 === 0) {
				this.leaps++;
				this.v.sq = -0.7;
				this.vy = -720;
				this.accent = 1;
			}
		}
	}

	private beat(loud: boolean) {
		if (this.still || this.mood === 'cheer') return; // a cheer has its own beat
		const d = this.d;
		const c = this.host === 'cinder';
		const r = () => this.rnd() * 2 - 1;
		if (loud) {
			this.v.sq += c ? 0.6 : 0.35;
			this.aim({ lean: 0.032 * d, nod: 1.8, arm: -0.085 * d, arm2: -0.1, tilt: 0.03 * d, turn: 2 * d });
			this.hold = 2;
		} else if (--this.hold <= 0) {
			this.hold = 3;
			this.aim({ lean: 0.008 * d, nod: r() * 1.2, tilt: r() * (c ? 0.045 : 0.03), turn: d + r(), hip: r() * 6, arm: r() * 0.045, arm2: r() * 0.05 });
		}
	}

	/** One jump of a cheer: down with the arms, then up with everything, leaning the other way each time. */
	private jump() {
		const d = this.d;
		const side = this.leaps++ % 2 ? 1 : -1;
		Object.assign(this.to, { sq: 0.085, nod: 2, arm: 0.24 * d, arm2: 0.24, tilt: 0, lean: 0, hip: 0 });
		this.after(0.13, () => {
			Object.assign(this.to, { sq: -0.02, nod: -2, arm: -0.1 * d, arm2: -0.1, tilt: 0.075 * side, lean: 0.022 * side, hip: 7 * side });
			this.v.sq = -0.9;
			this.vy = -760;
			this.accent = 1;
		});
	}

	/** Moves on by dt seconds, in even steps whatever the frame rate. */
	advance(dt: number) {
		this.left += Math.max(0, Math.min(0.05, dt)) || 0; // a bad clock must not freeze it
		for (; this.left >= STEP; this.left -= STEP) this.step();
	}
	private step() {
		const dt = STEP;
		const { q, v, to } = this;
		const sad = this.mood === 'salty';
		this.time += dt;
		const due = this.plan.filter((p) => p.at <= this.time);
		this.plan = this.plan.filter((p) => p.at > this.time);
		for (const p of due) p.run();
		if ((this.blink -= dt) < -0.15) this.blink = this.rnd() < 0.2 ? 0.12 : 1.4 + this.rnd() * 3.4;
		if (this.talking && !this.fed && this.time - this.moved > 0.11) {
			// nobody sends the letters: the mouth goes on by itself
			const shapes = (['closed', 'mid', 'open', 'o'] as const).filter((m) => m !== this.mouth);
			this.lips(shapes[Math.floor(this.rnd() * shapes.length)]);
			if (++this.word % 4 === 0) this.beat(false);
		}
		if (this.still) return;
		if (this.dance && !this.plan.length) this.steps();

		for (const a of AXES) {
			const f = a === 'tap' ? 800 : this.k * (a === 'tilt' || a === 'turn' || a === 'nod' ? 1.15 : 1);
			const z = a === 'tap' ? 0.9 : a === 'sq' ? this.z : this.z + 0.18;
			v[a] += (f * (to[a] - q[a]) - 2 * z * Math.sqrt(f) * v[a]) * dt;
			q[a] += v[a] * dt;
		}
		this.accent = Math.max(0, this.accent - dt * 2.1);
		this.ghost = Math.max(0, this.ghost - dt * 5.5);
		if (this.laugh > 0) {
			// a chuckle: three quick shoulder bounces
			const was = this.laugh;
			this.laugh -= dt;
			for (const t of [0.45, 0.3, 0.15])
				if (was > t && this.laugh <= t) {
					v.sq += 0.42;
					v.nod -= 7;
				}
		}
		if (this.mood === 'cheer' && !this.dance && !this.plan.length && (this.leap -= dt) < 0) {
			// on and on while the words last, then now and again
			this.leap = this.talking || this.leaps < 4 ? 0.5 : 1.5;
			this.jump();
		}
		this.breath = Math.sin(this.time * (sad ? 2.6 : 1.9) + (this.host === 'cinder' ? 1 : 7));
		if (this.y < 0 || this.vy < 0) {
			this.vy += 5200 * dt;
			this.y += this.vy * dt;
			if (this.y >= 0) {
				this.y = 0;
				if (this.vy > 200) v.sq += this.vy / 620;
				this.vy = 0;
			}
		}
		// idle life: weight shifts and glances, held between moves
		if (!this.talking && !this.dance && this.mood !== 'cheer' && (this.idle -= dt) < 0) {
			this.idle = this.host === 'cinder' ? 1.6 + this.rnd() * 2 : 2.6 + this.rnd() * 3;
			const r = () => this.rnd() * 2 - 1;
			this.aim({ hip: r() * (sad ? 4 : 9), lean: r() * 0.01, tilt: r() * 0.035, turn: this.d + r() * 0.6, nod: r() * 0.6, arm: r() * 0.035, arm2: r() * 0.04 });
		}
		this.tap += dt;
		const c = this.tap % (sad ? 2.4 : 0.74);
		to.tap = sad ? (c < 0.84 && c % 0.28 < 0.12 ? -0.12 : 0) : c < 0.24 ? 0.09 : -0.02;
		if (this.body) this.sway(this.body, dt);
	}

	/** Loose parts: driven by how their own joint moves, and a light breeze that rolls through all of them. */
	private sway(m: Body, dt: number) {
		const head = this.headOf(m);
		for (const p of m.parts) {
			const loose = LOOSE[p.l.kind];
			if (!loose || !p.l.p || !p.joint) continue;
			const [reach, k, z, drive] = loose;
			const [x, y] = p.l.p;
			const [X, Y0] = p.l.head ? head(x, y) : this.onBody(m, x, y, p.joint, 0);
			const Y = Y0 + this.y;
			const o = p.last ?? [X, Y];
			p.vx = p.vx * 0.85 + ((X - o[0]) / dt) * 0.15;
			p.vy = p.vy * 0.85 + ((Y - o[1]) / dt) * 0.15;
			p.last = [X, Y];
			const dx = p.l.x + p.l.w / 2 - x;
			const dy = p.l.y + p.l.h / 2 - y;
			const len = Math.hypot(dx, dy) || 1;
			const ph = this.time * 1.5 + x * 0.004;
			const wind = reach * (p.l.kind === 'cloth' ? 0.25 : p.l.kind === 'pend' ? 0.05 : 0.36) * (Math.sin(ph) + 0.35 * Math.sin(ph * 2.3 + 1));
			const drag = reach * Math.tanh((((dy * p.vx - dx * p.vy) / len) * 0.0011 * drive) / reach);
			p.va += (k * (wind + drag - p.a) - 2 * z * Math.sqrt(k) * p.va) * dt;
			p.a += p.va * dt;
			p.vb += (k * 0.8 * (p.a * 1.5 - p.b) - 2 * z * Math.sqrt(k * 0.8) * p.vb) * dt;
			p.b += p.vb * dt;
		}
	}

	private onBody(m: Body, x: number, y: number, g: Float32Array, k: number): Point {
		const { q } = this;
		const lock = g[k];
		const u = Math.min(g[k + 1], 1.2);
		return [
			x + (x - m.pose.hip[0]) * (this.breath * 0.012 * g[k + 2] + q.sq * 0.4 * lock) + lock * (q.lean * m.height * u * u * 0.75 + q.hip * Math.sin(Math.min(1, u / 1.15) * Math.PI)),
			y + lock * q.sq * (m.feetY - y) - g[k + 3] * this.breath * 3.2
		];
	}
	/** The head turns whole, about the neck. */
	private headOf(m: Body): (x: number, y: number) => Point {
		const { q } = this;
		const [nx, ny] = m.pose.neck;
		const [bx, by] = this.onBody(m, nx, ny, m.neck, 0);
		const a = q.tilt + q.lean * 0.8;
		const c = Math.cos(a);
		const s = Math.sin(a);
		const hx = bx + q.turn * 4;
		const hy = by + q.nod * 4;
		return (x, y) => [hx + (x - nx) * c - (y - ny) * s, hy + (x - nx) * s + (y - ny) * c];
	}

	/** Writes where every vertex is now; answers where the neck is, for the ink strokes. */
	deform(): Point {
		const m = this.body;
		if (!m) return [0, 0];
		const { q } = this;
		const head = this.headOf(m);
		for (const p of m.parts) {
			const loose = LOOSE[p.l.kind];
			let a = 0;
			let b = 0;
			if (loose) {
				a = loose[0] * Math.tanh(p.a / loose[0]);
				b = loose[0] * 1.6 * Math.tanh(p.b / loose[0] / 1.6);
			} else if (p.l.kind === 'arm' || p.l.kind === 'arm2' || p.l.kind === 'tap') a = b = q[p.l.kind];
			for (let v = 0; v < p.bend.length; v++) {
				let x = p.rest[2 * v];
				let y = p.rest[2 * v + 1];
				const w = p.bend[v];
				if (w && p.l.p && (a || b)) {
					const t = a * w + (b - a) * w * w;
					const c = Math.cos(t);
					const s = Math.sin(t);
					const X = x - p.l.p[0];
					const Y = y - p.l.p[1];
					x = p.l.p[0] + X * c - Y * s;
					y = p.l.p[1] + X * s + Y * c;
				}
				p.at.set(p.l.head ? head(x, y) : this.onBody(m, x, y, p.field, v * 4), v * 2);
			}
		}
		for (const f of Object.values(m.face)) for (let i = 0; i < 8; i += 2) f.at.set(head(f.rest[i], f.rest[i + 1]), i);
		return head(...m.pose.neck);
	}

	/** The face patches to draw over the head now. */
	faceNow(): string[] {
		const m = this.body;
		if (!m) return [];
		const { rest, eyes } = m.pose;
		// a smile closes into a smile; the other faces close into their own resting mouth
		const closed = this.mood === 'hyped' || this.mood === 'happy' || this.mood === 'cheer' ? 'closed' : rest;
		const mouth = !this.talking ? rest : this.mouth === 'closed' ? closed : this.mouth;
		// a cheer laughs its eyes shut every other jump
		const wide = this.mood === 'cheer' && !this.still && this.leaps % 2 === 0;
		const lids = this.blink >= 0 || (this.mood === 'cheer' && !wide) ? (wide ? null : eyes) : this.blink > -0.035 || this.blink < -0.11 ? 'half' : 'blink';
		return [mouth, lids].filter((n): n is string => n !== null && n in m.face);
	}
}
