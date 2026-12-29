import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import type { Mood } from '../report.ts';
import { build, Motion, type Rig } from './motion.ts';

const rig: Rig = JSON.parse(readFileSync(new URL('./art/rig.json', import.meta.url), 'utf8'));
const moods: Mood[] = ['happy', 'hyped', 'smug', 'salty', 'shocked', 'cheer'];
const host = (h: 'cinder' | 'reef', still = false) => {
	let n = 0;
	const m = new Motion(h, still, () => (n = (n + 0.37) % 1));
	for (const mood of moods) m.bodies[mood] = build(rig.poses[`${h}-${mood}`]);
	return m;
};
const run = (m: Motion, sec: number, each: () => void = () => {}) => {
	for (let t = 0; t < sec; t += 1 / 60) {
		m.advance(1 / 60);
		each();
	}
};

test('a mood change lands on the mood, hops, and settles', () => {
	const m = host('cinder');
	let top = 0;
	m.go('hyped');
	assert.equal(m.mood, 'happy', 'the wind-up still wears the old drawing');
	run(m, 1.2, () => (top = Math.min(top, m.y)));
	assert.equal(m.mood, 'hyped');
	assert.ok(top < -10, `it hopped: ${top}`);
	assert.equal(m.y, 0, 'and landed');
	assert.ok(Math.abs(m.q.sq) < 0.03 && m.ghost === 0, 'and settled');
});

test('the mood it already has is a nod, not a hop', () => {
	const m = host('reef');
	m.go('hyped'); // the mood that hops
	run(m, 1.5);
	const before = m.v.nod;
	m.go('hyped');
	assert.ok(m.v.nod > before + 5, 'it nods');
	run(m, 0.5, () => {
		assert.equal(m.y, 0);
		assert.equal(m.ghost, 0);
	});
});

test('only the last of two quick mood changes happens', () => {
	const m = host('reef');
	m.go('hyped');
	run(m, 0.05);
	m.go('salty');
	run(m, 1, () => assert.notEqual(m.mood, 'hyped'));
	assert.equal(m.mood, 'salty');
});

test('nothing flattens the wind-up', () => {
	const m = host('reef');
	m.go('hyped');
	m.talk(true);
	m.say('.');
	assert.equal(m.to.sq, 0.06);
});

test('reduced motion: the pose changes at once and nothing but the mouth and the blink moves', () => {
	const m = host('cinder', true);
	m.go('smug');
	assert.equal(m.mood, 'smug');
	m.deform();
	const before = m.body!.parts.map((p) => [...p.at]);
	m.talk(true);
	const mouths = new Set<string>();
	run(m, 2, () => mouths.add(m.mouth));
	m.deform();
	assert.deepEqual(m.body!.parts.map((p) => [...p.at]), before);
	assert.ok(mouths.size > 1);
});

test('vowels open the mouth; stops and the end close it', () => {
	const m = host('cinder');
	m.talk(true);
	m.say('m');
	m.say('a');
	assert.equal(m.mouth, 'open');
	run(m, 0.12);
	m.say('.');
	assert.equal(m.mouth, 'closed');
	m.say('o');
	assert.equal(m.mouth, 'o');
	m.talk(false);
	assert.equal(m.mouth, 'closed');
});

test('planted feet stay put and rigid parts keep their shape, whatever the host does', () => {
	for (const h of ['cinder', 'reef'] as const)
		for (const mood of moods) {
			const m = host(h);
			m.go(mood);
			run(m, 0.6);
			m.talk(true);
			for (let i = 0; i < 90; i++) {
				if (i % 3 === 0) m.say('WE WON the map, '[(i / 3) % 16]);
				m.advance(1 / 60);
				m.deform();
				for (const p of m.body!.parts) {
					// the shoe and the head: the two ends of their mesh stay as far apart as drawn
					if (p.l.kind !== 'head' && !(p.l.kind === 'tap' && p.l.r1! < 0)) continue;
					const end = p.at.length - 2;
					const far = (a: Float32Array) => Math.hypot(a[end] - a[0], a[end + 1] - a[1]);
					const off = Math.abs(far(p.at) - far(p.rest));
					assert.ok(off < (p.l.kind === 'head' ? 0.01 : 12), `${h} ${mood} ${p.l.kind}: ${off}`);
				}
				const base = m.body!.parts.find((p) => p.l.kind === 'body')!;
				let soles = 0;
				for (let v = 0; v < base.bend.length; v++) {
					const [x, y] = [base.rest[2 * v], base.rest[2 * v + 1]];
					if (!m.body!.pose.feet.some((f) => Math.hypot(x - f[0], y - f[1]) <= 70)) continue;
					soles++;
					assert.ok(Math.hypot(base.at[2 * v] - x, base.at[2 * v + 1] - y) < 1, `${h} ${mood}: a foot slid`);
				}
				assert.ok(soles > 0, `${h} ${mood}: no vertex at the feet`);
			}
		}
});

test('loose parts sway', () => {
	for (const h of ['cinder', 'reef'] as const) {
		const m = host(h);
		const loose = m.body!.parts.filter((p) => ['hair', 'lock', 'tail', 'cloth', 'pend'].includes(p.l.kind));
		assert.ok(loose.length > 0);
		const most = loose.map(() => 0);
		run(m, 3, () => {
			m.deform();
			const bent = loose.map((p) => [...p.at]);
			// the same moment with the springs straight: what is left is the sway
			const springs = loose.map((p) => [p.a, p.b]);
			for (const p of loose) p.a = p.b = 0;
			m.deform();
			loose.forEach((p, i) => {
				most[i] = Math.max(most[i], ...bent[i].map((at, v) => Math.abs(at - p.at[v])));
				[p.a, p.b] = springs[i];
			});
		});
		loose.forEach((p, i) => assert.ok(most[i] > 1, `${h} ${p.l.kind} hangs still: ${most[i]}`));
	}
});

test('a sung note shows on the face, and the mouth shuts after it', () => {
	const m = host('cinder');
	m.talk(true);
	const shut = m.faceNow();
	m.sing('open');
	assert.ok(m.faceNow().includes('open'), `singing: ${m.faceNow()}`);
	assert.notDeepEqual(m.faceNow(), shut);
	m.sing('closed');
	assert.deepEqual(m.faceNow(), shut);
});

test('a cheer jumps on by itself, in turns, and never at reduced motion', () => {
	const jumps = (m: Motion) => {
		m.go('cheer');
		m.talk(true);
		let n = 0;
		let air = false;
		const at: number[] = [];
		run(m, 3, () => {
			if (m.y < 0 && !air) at.push(n);
			air = m.y < 0;
			n++;
		});
		return at;
	};
	const [c, r] = [jumps(host('cinder')), jumps(host('reef'))];
	assert.ok(c.length >= 4 && r.length >= 4, `${c.length} ${r.length}`);
	assert.ok(Math.abs(c[2] - r[2]) > 6, 'not both at once');
	assert.equal(jumps(host('cinder', true)).length, 0);
});

test('three dances, each its own: a sway stays on the ground, a bounce hops, an anthem leaps highest', () => {
	for (const h of ['cinder', 'reef'] as const) {
		const seen = (['sway', 'bounce', 'anthem'] as const).map((dance) => {
			const m = host(h);
			let t = 0;
			const s = { high: 0, hip: 0, nods: 0 };
			let was = 0;
			m.talk(true);
			run(m, 9, () => {
				m.groove(dance, (t += 1 / 60) / 0.5);
				s.high = Math.min(s.high, m.y);
				s.hip = Math.max(s.hip, Math.abs(m.q.hip));
				if (was < 0.8 && m.q.nod >= 0.8) s.nods++;
				was = m.q.nod;
				for (const a of ['arm', 'arm2'] as const) assert.ok(Math.abs(m.q[a]) < 0.32, `${dance} ${a} ${m.q[a]}`);
				assert.ok(Math.abs(m.q.tilt) < 0.16 && Math.abs(m.q.sq) < 0.14, `${dance} tilt ${m.q.tilt} sq ${m.q.sq}`);
			});
			m.groove(null);
			run(m, 2);
			assert.equal(m.y, 0, 'and it stops');
			return s;
		});
		const [sway, bounce, anthem] = seen;
		assert.equal(sway.high, 0);
		assert.ok(bounce.high < -5 && anthem.high < bounce.high * 2, JSON.stringify(seen));
		assert.ok(bounce.nods >= 12, `nods on the beat: ${bounce.nods}`);
		assert.ok(sway.hip > bounce.hip && anthem.hip > bounce.hip);
	}
});

test('reduced motion does not dance', () => {
	const m = host('cinder', true);
	run(m, 2, () => m.groove('anthem', 3));
	assert.deepEqual([m.y, m.q.hip], [0, 0]);
});
