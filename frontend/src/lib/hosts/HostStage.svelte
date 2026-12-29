<script lang="ts">
	// A host on a canvas, alive (docs/superpowers/specs/2026-12-28-hosts-and-report-show-design.md). It fills its
	// parent's width at 3:4; the canvas reaches past that box so a hop or a pointing arm is never cut. The still of the
	// mood shows until the drawings are in, and stays where there is no WebGL2.
	// ponytail: one host per canvas. The report show wants both on one: draw() takes the second then.
	import { untrack } from 'svelte';
	import { effects } from '../calm.svelte.ts';
	import { music } from '../music.svelte.ts';
	import type { Host, Mood } from '../report.ts';
	import { HostGL } from './gl.ts';
	import { Motion, type Mouth } from './motion.ts';
	import { moods, still } from './still.ts';

	let {
		host,
		mood = 'happy',
		speaking = false,
		said,
		mouth,
		dancing = !!mouth
	}: {
		host: Host;
		mood?: Mood;
		speaking?: boolean;
		said?: string; // the line as typed so far: the lips follow its letters; without it they babble
		mouth?: () => Mouth; // while singing: the mouth of the note in the air
		dancing?: boolean; // to the song on air, rests included
	} = $props();

	let canvas: HTMLCanvasElement | undefined = $state();
	let life = $state(0); // which canvas: a lost context gets a fresh one
	let tries = $state(0); // canvases lost in a row: at three the still stays
	let motion: Motion | undefined = $state.raw(); // set once the first mood can be drawn
	let failed: Mood | undefined = $state(); // a later mood whose drawings did not come: its still stands in
	let asked: Mood = 'happy'; // the mood it is in, or on its way to
	let load: ((m: Mood) => Promise<void>) | undefined;

	$effect(() => {
		void host; // another host starts its count again
		tries = 0;
	});

	$effect(() => {
		if (effects.low || !canvas) return;
		const el = canvas;
		const m = new Motion(host, untrack(() => effects.calm));
		let gl: HostGL | undefined;
		let raf = 0;
		let last = 0;
		let seen = false;
		let gone = false;
		let healthy = 0; // seconds this canvas has been drawing

		const lost = () => {
			if (gone) return;
			motion = undefined;
			tries++;
			life++;
		};
		const size = () => {
			// twice the pixels at most, and no more than the drawings hold
			const dpr = Math.min(2, devicePixelRatio || 1, 2200 / el.clientHeight || 1);
			const w = Math.round(el.clientWidth * dpr);
			const h = Math.round(el.clientHeight * dpr);
			if (el.width !== w || el.height !== h) {
				el.width = w;
				el.height = h;
			}
		};
		const frame = (now: number) => {
			raf = requestAnimationFrame(frame);
			const dt = (now - last) / 1000;
			last = now;
			// the closed menu is hidden, not off screen
			if (el.checkVisibility?.({ visibilityProperty: true }) === false) return;
			// no context is made and no drawings are fetched until the host is first visible
			if (!motion) {
				if (!gl) void start();
				return;
			}
			size();
			if (mouth) m.sing(mouth());
			const beat = dancing ? music.beatNow() : null;
			m.groove(beat === null ? null : music.dance, beat ?? 0);
			m.advance(dt);
			gl?.draw(m);
			if (tries && (healthy += dt) > 5) tries = 0;
		};
		const run = () => {
			cancelAnimationFrame(raf);
			if (!seen || document.hidden) return;
			last = performance.now();
			raf = requestAnimationFrame(frame);
		};
		const start = async () => {
			try {
				gl = new HostGL(el);
				await gl.ready();
				if (gone) return;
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
				const rest = async () => {
					for (const x of moods) if (!gone) await gl!.load(m, x).catch(() => {}); // one after the other
				};
				if ('requestIdleCallback' in window) requestIdleCallback(rest);
				else setTimeout(rest, 400);
			} catch (e) {
				if (gone) return;
				console.warn('host', e); // the still stays
				// the lost event that follows gives a fresh canvas and so another try, up to the limit of three;
				// with no WebGL2 there is no gl and nothing is retried
				eye.disconnect();
				seen = false;
				cancelAnimationFrame(raf);
				gl?.free();
			}
		};
		// being on screen only starts the frame loop: a closed menu is hidden, yet part of it is inside the viewport
		const eye = new IntersectionObserver((entries) => {
			seen = entries.at(-1)!.isIntersecting; // the newest
			run();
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

	$effect(() => {
		motion?.setStill(effects.calm);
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
		// only what is typed while speaking: a line that turns up whole is not spoken in one burst
		if (speaking) for (const ch of line.slice(heard)) motion?.say(ch);
		heard = line.length;
	});
</script>

<div class="host-stage">
	{#if effects.low || !motion || failed === mood}<img src={still(host, mood)} alt="" draggable="false" />{/if}
	{#if !effects.low && tries < 3}{#key `${host}${life}`}<canvas bind:this={canvas} class:on={motion && failed !== mood}></canvas>{/key}{/if}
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
