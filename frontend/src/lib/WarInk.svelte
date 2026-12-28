<script lang="ts">
	// The main war bar's ink: WarBar's, drawn live, with the turf map's pixels at its fronts
	// (docs/superpowers/specs/2026-12-24-war-bar-moments-design.md). One shader on a canvas that fills its
	// parent: the top strip, the phone's bar, the Turf page's, and the bezel round /play's screen in landscape
	// (quiet). edge: how deep the fronts bite; cell: its pixels' size. It takes your side from war.svelte.ts: a
	// gain slams the front forward on a spring, a loss drains your ink and lets it crawl back. Without WebGL
	// it is the plain WarBar.
	import { untrack } from 'svelte';
	import WarBar from './WarBar.svelte';
	import { effects } from './calm.svelte.ts';
	import { live } from './live.svelte.ts';
	import { war } from './war.svelte.ts';
	import { FRAG, VERT } from './warInk.ts';

	let { edge = 8, cell = 3, quiet = false }: { edge?: number; cell?: number; quiet?: boolean } = $props();
	let canvas: HTMLCanvasElement | undefined = $state();
	let failed = $state(false);
	const plain = $derived(effects.low || failed);

	$effect(() => {
		if (!canvas || plain) return;
		const el = canvas;
		const opts = { edge, cell, quiet };
		let gl: WebGLRenderingContext | null = null;
		let at: Record<string, WebGLUniformLocation | null> = {};
		let raf = 0;
		let last = 0;
		let time = Math.random() * 100;
		// Each side's front as a share of the width, on a spring; cold: how far each ink has cooled.
		const pos = { magma: 0, aqua: 0 };
		const vel = { magma: 0, aqua: 0 };
		const cold = { magma: 0, aqua: 0 };
		const flow = { magma: 0, aqua: 0 };
		let placed = false;
		let playing = 0; // the moment's n
		let since = 99; // seconds into it
		let slammed = true;
		let earned = untrack(() => live.ink.n); // the last push of points seen; tracked, each push would rebuild the canvas

		function start() {
			gl = el.getContext('webgl', { alpha: true, premultipliedAlpha: true, antialias: false, powerPreference: 'low-power' });
			if (!gl) return void (failed = true);
			const prog = gl.createProgram()!;
			for (const [type, src] of [[gl.VERTEX_SHADER, VERT], [gl.FRAGMENT_SHADER, FRAG]] as const) {
				const s = gl.createShader(type)!;
				gl.shaderSource(s, src);
				gl.compileShader(s);
				gl.attachShader(prog, s);
			}
			gl.linkProgram(prog);
			if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
				console.warn('war ink', gl.getProgramInfoLog(prog));
				return void (failed = true);
			}
			gl.useProgram(prog);
			gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
			gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
			gl.enableVertexAttribArray(0);
			gl.bindAttribLocation(prog, 0, 'a');
			gl.vertexAttribPointer(gl.getAttribLocation(prog, 'a'), 2, gl.FLOAT, false, 0, 0);
			at = Object.fromEntries(['size', 'dpr', 'time', 'front', 'cold', 'hit', 'side', 'edge', 'cell', 'quiet', 'flow'].map((u) => [u, gl!.getUniformLocation(prog, u)]));
		}

		function step(dt: number, w: number) {
			const pct = war.pct;
			if (!pct) return;
			const m = war.moment;
			const goal = { magma: pct.magma / 100, aqua: pct.aqua / 100 };
			const calm = effects.calm;
			if (!placed || calm) Object.assign(pos, goal);
			placed = true;
			if (m && m.n !== playing) {
				playing = m.n;
				since = 0;
				slammed = m.kind !== 'gain';
			}
			since += dt;
			// Points that move no percentage: that side's front laps forward.
			if (live.ink.n !== earned) {
				earned = live.ink.n;
				if (!m) for (const s of live.ink.sides) vel[s] += Math.min(0.03, 14 / w) * 20;
			}
			const mine = m?.side ?? war.side;
			const foe = mine === 'magma' ? 'aqua' : 'magma';
			// About 45 px past the mark whatever the bar's width, more for the lead.
			const lunge = Math.min(0.1, (m?.lead ? 80 : 50) / w);
			if (m?.kind === 'gain' && !slammed) {
				if (since < 0.18) goal[m.side] = m.from / 100 - lunge * 0.5; // draws back
				else {
					slammed = true;
					vel[m.side] = lunge * 26;
				}
			}
			const slow = m?.kind === 'loss';
			for (const s of ['magma', 'aqua'] as const) {
				const [k, damp] = slow ? [2.4, 1] : [13, 0.3];
				if (!calm) {
					vel[s] += (k * k * (goal[s] - pos[s]) - 2 * damp * k * vel[s]) * dt;
					pos[s] += vel[s] * dt;
				}
				const to = s !== war.side ? 0 : slow ? 1 : war.low ? 0.5 + 0.18 * Math.sin(time * 2.6) : 0;
				cold[s] += (to - cold[s]) * Math.min(1, dt * (calm ? 99 : 4));
				if (!calm) flow[s] += dt * (m?.kind === 'gain' && s === mine ? 60 : 15) * (1 - cold[s]);
			}
			// Two fronts never cross: whoever moves pushes the other back.
			if (mine) pos[foe] = Math.min(pos[foe], 1 - pos[mine]);
			else pos.aqua = Math.min(pos.aqua, 1 - pos.magma);
		}

		function draw(now: number) {
			raf = requestAnimationFrame(draw);
			const calm = effects.calm;
			const busy = war.moment || since < 2.5;
			// ponytail: 30 a second at rest, all of them in a moment; lower it if a phone runs warm.
			if (now - last < (calm ? 250 : busy ? 0 : 32)) return;
			const w = el.clientWidth;
			const h = el.clientHeight;
			if (!w || !h) return; // this layout hides it
			if (!gl) start();
			if (!gl || plain) return cancelAnimationFrame(raf);
			const dt = Math.min(0.05, (now - last) / 1000);
			last = now;
			if (!calm) time += dt;
			for (let i = 0; i < 4; i++) step(dt / 4, w);
			const dpr = Math.min(devicePixelRatio, w * h > 90_000 ? 1 : 2);
			if (el.width !== Math.round(w * dpr) || el.height !== Math.round(h * dpr)) {
				el.width = Math.round(w * dpr);
				el.height = Math.round(h * dpr);
				gl.viewport(0, 0, el.width, el.height);
			}
			const gain = !calm && slammed && war.moment?.kind === 'gain';
			gl.uniform2f(at.size, w, h);
			gl.uniform1f(at.dpr, dpr);
			gl.uniform1f(at.time, time);
			gl.uniform2f(at.front, pos.magma, pos.aqua);
			gl.uniform2f(at.cold, cold.magma, cold.aqua);
			gl.uniform2f(at.hit, gain ? since - 0.18 : 9, war.moment?.lead ? 1 : 0);
			gl.uniform1f(at.side, war.side === 'aqua' ? 1 : 0);
			gl.uniform1f(at.edge, opts.edge);
			gl.uniform1f(at.cell, opts.cell);
			gl.uniform1f(at.quiet, opts.quiet ? 1 : 0);
			gl.uniform2f(at.flow, flow.magma, flow.aqua);
			gl.drawArrays(gl.TRIANGLES, 0, 3);
		}
		const lost = () => (failed = true);
		el.addEventListener('webglcontextlost', lost);
		raf = requestAnimationFrame(draw);
		return () => {
			cancelAnimationFrame(raf);
			el.removeEventListener('webglcontextlost', lost);
			gl?.getExtension('WEBGL_lose_context')?.loseContext();
		};
	});
</script>

{#if plain}
	{#if war.pct}<WarBar magma={war.pct.magma} aqua={war.pct.aqua} splash={live.ink} />{/if}
{:else}
	<canvas bind:this={canvas} aria-hidden="true"></canvas>
{/if}

<style>
	canvas {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		border-radius: inherit;
		pointer-events: none;
	}
</style>
