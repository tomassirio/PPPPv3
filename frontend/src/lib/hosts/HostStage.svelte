<script lang="ts">
	// A host on a canvas, alive (docs/superpowers/specs/2026-12-28-hosts-and-report-show-design.md). It fills its
	// parent's width at 3:4; the canvas reaches past that box so a hop or a pointing arm is never cut. The still of the
	// mood shows until the drawings are in, and stays where there is no WebGL2.
	// ponytail: one host per canvas. The report show wants both on one: draw() takes the second then.
	import type { Host, Mood } from '../report.ts';
	import { HostGL } from './gl.ts';
	import { Motion, type Mouth } from './motion.ts';
	import { still } from './still.ts';

	let {
		host,
		mood = 'happy',
		speaking = false,
		said,
		mouth
	}: {
		host: Host;
		mood?: Mood;
		speaking?: boolean;
		said?: string; // the line as typed so far: the lips follow its letters; without it they babble
		mouth?: () => Mouth; // while singing: the mouth of the note in the air
	} = $props();

	const moods: Mood[] = ['happy', 'hyped', 'smug', 'salty', 'shocked'];
	let canvas: HTMLCanvasElement | undefined = $state();
	let life = $state(0); // a lost context gets a fresh canvas, twice; then the still
	let motion: Motion | undefined = $state.raw(); // set once the first mood can be drawn
	let failed: Mood | undefined = $state(); // a later mood whose drawings did not come: its still stands in
	let asked: Mood = 'happy'; // the mood it is in, or on its way to
	let load: ((m: Mood) => Promise<void>) | undefined;

	$effect(() => {
		if (!canvas) return;
		const el = canvas;
		const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
		const m = new Motion(host, calm);
		let gl: HostGL | undefined;
		let raf = 0;
		let last = 0;
		let seen = false;
		let gone = false;

		const lost = () => {
			if (gone) return;
			motion = undefined;
			life++;
		};
		const size = () => {
			const dpr = Math.min(2, devicePixelRatio || 1);
			const w = Math.round(el.clientWidth * dpr);
			const h = Math.round(el.clientHeight * dpr);
			if (el.width !== w || el.height !== h) {
				el.width = w;
				el.height = h;
			}
		};
		const frame = (now: number) => {
			raf = requestAnimationFrame(frame);
			// the closed menu is hidden, not off screen
			if (el.checkVisibility?.({ visibilityProperty: true }) === false) {
				last = now;
				return;
			}
			size();
			if (mouth) m.sing(mouth());
			m.advance((now - last) / 1000);
			last = now;
			gl?.draw(m);
		};
		const run = () => {
			cancelAnimationFrame(raf);
			if (!seen || document.hidden || !motion) return;
			last = performance.now();
			raf = requestAnimationFrame(frame);
		};
		const start = async () => {
			try {
				gl = new HostGL(el);
				load = (x) => gl!.load(m, x);
				const first = mood;
				await load(first);
				if (gone) return;
				m.mood = asked = first;
				m.rest();
				Object.assign(m.q, m.to);
				size();
				gl.draw(m); // the still goes as motion is set: there is a picture under it by then
				motion = m;
				run();
				const rest = () => {
					if (gone) return;
					void Promise.all(moods.map((x) => gl!.load(m, x))).catch(() => {});
				};
				if ('requestIdleCallback' in window) requestIdleCallback(rest);
				else setTimeout(rest, 400);
			} catch (e) {
				if (gone) return;
				console.warn('host', e); // the still stays
				// the lost event that follows gives a fresh canvas and so another try, up to the limit of three;
				// with no WebGL2 there is no gl and nothing is retried
				gl?.free();
			}
		};
		// nothing is fetched or drawn for a host nobody can see
		const eye = new IntersectionObserver((entries) => {
			seen = entries.at(-1)!.isIntersecting; // the newest
			if (seen && !gl) void start();
			else run();
		});
		eye.observe(el);
		el.addEventListener('webglcontextlost', lost);
		document.addEventListener('visibilitychange', run);
		return () => {
			gone = true;
			cancelAnimationFrame(raf);
			eye.disconnect();
			document.removeEventListener('visibilitychange', run);
			gl?.free();
			motion = undefined;
			load = undefined;
			failed = undefined;
		};
	});

	$effect(() => {
		const m = motion;
		const to = mood;
		if (!m || !load || to === asked) return;
		asked = to;
		load(to).then(
			() => {
				if (asked !== to || m !== motion) return;
				failed = undefined;
				m.go(to);
			},
			(e) => {
				if (asked !== to || m !== motion) return;
				failed = to;
				console.warn('host', e);
			}
		);
	});

	const singing = $derived(!!mouth);
	const talking = $derived(speaking || singing);
	$effect(() => {
		const on = talking;
		void singing; // singing straight into speaking starts over, so the babble starts
		motion?.talk(false);
		motion?.talk(on);
	});
	let heard = 0;
	$effect(() => {
		const line = said ?? '';
		if (line.length < heard) heard = 0;
		for (const ch of line.slice(heard)) motion?.say(ch);
		heard = line.length;
	});
</script>

<div class="host-stage">
	{#if !motion || failed === mood}<img src={still(host, mood)} alt="" draggable="false" />{/if}
	{#if life < 3}{#key `${host}${life}`}<canvas bind:this={canvas} class:on={motion && failed !== mood}></canvas>{/key}{/if}
</div>

<style>
	.host-stage {
		position: relative;
		width: 100%;
		aspect-ratio: 3 / 4;
	}
	img,
	canvas {
		position: absolute;
		left: -12%; /* rig.json's box.pad */
		top: -12%;
		width: 124%;
		height: 124%;
		max-width: none;
		pointer-events: none;
	}
	canvas {
		opacity: 0;
	}
	canvas.on {
		opacity: 1;
	}
</style>
