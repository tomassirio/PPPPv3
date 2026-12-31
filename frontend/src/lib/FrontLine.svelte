<!-- The signed-out stage: one Hoenn town torn between Magma and Aqua, the seam where the war stands.
     docs/superpowers/specs/2026-12-23-front-line-design.md -->
<script lang="ts">
	import { onMount, untrack, type Snippet } from 'svelte';
	import * as brain from './api.ts';
	import { effects } from './calm.svelte.ts';
	import HostFullBody from './HostFullBody.svelte';
	import InstallButton from './InstallButton.svelte';
	import MusicButton from './MusicButton.svelte';
	import { danceMood } from './dance.ts';
	import { sings } from './hover.svelte.ts';
	import { music } from './music.svelte.ts';
	import type { Host } from './report.ts';
	import { boss, frontLine, stageTown } from './splash.ts';

	/** `crash` is a sign-in link's onclick: both sides hit the seam, then the browser follows it. */
	let { children }: { children: Snippet<[crash: (e: MouseEvent) => void]> } = $props();

	const still = $derived(effects.calm);
	const lips = (h: Host) => (music.onAir && music.solo === h ? () => music.mouthOf(h) : undefined);
	let pulse = $state.raw<brain.Pulse | null>(null);
	let known = $state(false); // the pulse came, or will not
	const war = $derived(frontLine(pulse));

	// Each land is where one of its Pibs is right now, them in the middle. The sides take turns: one land
	// flashes and is another Pib's, a beat later the other's.
	const BEAT_MS = 4000;
	type View = { src: string; width: number; x: number; y: number; pib?: brain.PulsePlayer; empty: boolean };
	const views = $state<Record<brain.Side, View | null>>({ magma: null, aqua: null });
	const turns = { magma: 0, aqua: 0 };

	async function show(side: brain.Side) {
		const pibs = pulse?.players?.[side] ?? [];
		const empty = !!pulse && !pibs.length;
		let pib: brain.PulsePlayer | undefined = empty ? boss(side, pulse!) : pibs[turns[side]++ % Math.max(1, pibs.length)];
		const was = views[side];
		if (was && (!pib || pib.handle === was.pib?.handle)) return;
		const zone = pib?.zone ?? stageTown(pulse?.zones, Math.random());
		const img = new Image();
		img.src = brain.publicScene(zone, side);
		const sheet = new Image();
		if (pib) sheet.src = brain.publicSheet(pib);
		try {
			await img.decode();
			if (pib) await sheet.decode().catch(() => (pib = undefined)); // the land without them
			await Promise.allSettled((pib?.party ?? []).map((dex) => Object.assign(new Image(), { src: brain.publicMon(dex) }).decode()));
		} catch {
			return; // no cartridge to draw it from: the land stays as it is
		}
		const width = img.naturalWidth / 16;
		const middle = { x: width / 2 - brain.SCENE_MARGIN, y: img.naturalHeight / 32 - brain.SCENE_MARGIN };
		views[side] = { src: img.src, width, x: pib?.x ?? middle.x, y: pib?.y ?? middle.y, pib, empty };
	}
	$effect(() => {
		if (!known) return;
		untrack(() => {
			show('magma');
			show('aqua');
		});
		if (still) return;
		let beat = 0;
		const t = setInterval(() => !document.hidden && show(beat++ % 2 ? 'aqua' : 'magma'), BEAT_MS);
		return () => clearInterval(t);
	});

	let arrived = $state(untrack(() => still));
	$effect(() => {
		if (still) arrived = true;
	});
	let crashing = $state(false);
	let stage: HTMLElement;
	let aqua: HTMLElement;
	let canvas: HTMLCanvasElement;

	function crash(e: MouseEvent) {
		if (still || e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
		e.preventDefault();
		if (crashing) return;
		const { href } = e.currentTarget as HTMLAnchorElement;
		crashing = true;
		setTimeout(() => location.assign(href), 520);
		setTimeout(() => (crashing = false), 6000); // Google never came: give the page back
	}

	onMount(() => {
		brain
			.pulse()
			.then((p) => (pulse = p), () => {})
			.finally(() => (known = true));

		const c = canvas.getContext('2d')!;
		let W = 0;
		let H = 0;
		let upright = false;
		let frame = 0;

		// The seam: N points along it, each `jag` off the line. It is a spring, so everything overshoots.
		const N = 22;
		const jag = Array.from({ length: N + 1 }, (_, i) => (i % 2 ? 1 : -1) * (0.5 + ((i * 7919) % 13) / 13));
		const rest = () => 0.5 + war.lean * (upright ? 0.05 : 0.1);
		let front = still ? rest() : 1.25; // Magma holds everything until Aqua slams in
		let speed = 0;
		let landed = still;
		let px = 0;
		let py = 0;
		type P = [x: number, y: number];

		function seam(t: number): P[] {
			const [long, deep] = upright ? [W, H] : [H, W];
			const tilt = (upright ? 0.07 : 0.16) * deep;
			const a = upright ? 13 : 20;
			return jag.map((j, i) => {
				const u = i / N;
				const v = front * deep + tilt * (0.5 - u) + a * (j + Math.sin(t * 1.7 + i * 0.9) * 0.35 + Math.sin(t * 3.1 + i * 2.3) * 0.2);
				const l = u * (long + 40) - 20;
				return upright ? [l, v] : [v, l];
			});
		}
		function onMagma(x: number, y: number, s: P[]) {
			const [l, d, long] = upright ? [x, y, W] : [y, x, H];
			const u = Math.max(0, Math.min(N - 0.001, ((l + 20) / (long + 40)) * N));
			const i = Math.floor(u);
			const k = upright ? 1 : 0;
			return d < s[i][k] + (s[i + 1][k] - s[i][k]) * (u - i);
		}
		function stroke(s: P[], width: number, colour: string, off = 0) {
			c.beginPath();
			for (const [x, y] of s) c.lineTo(upright ? x : x + off, upright ? y + off : y);
			c.lineWidth = width;
			c.strokeStyle = colour;
			c.stroke();
		}

		// Embers rise over Magma's land, rain falls on Aqua's, sparks fly off the seam.
		type Bit = { kind: 'ember' | 'rain' | 'spark'; x: number; y: number; vx: number; vy: number; r: number; life: number; hot: boolean };
		let bits: Bit[] = [];
		const R = Math.random;
		function spawn(s: P[]) {
			if (bits.length > 150) return;
			bits.push(
				{ kind: 'ember', x: R() * W, y: H + 10, vx: (R() - 0.3) * 30, vy: -60 - R() * 130, r: 1.5 + R() * 3.5, life: 4, hot: true },
				{ kind: 'rain', x: R() * W * 1.15, y: -20, vx: -90, vy: 900 + R() * 400, r: 14 + R() * 20, life: 2, hot: false }
			);
			const [x, y] = s[1 + Math.floor(R() * (N - 1))];
			if (R() < 0.6) bits.push({ kind: 'spark', x, y, vx: (R() - 0.5) * 260, vy: (R() - 0.75) * 260, r: 2 + R() * 4, life: 0.5 + R() * 0.4, hot: R() < 0.5 });
		}
		function drawBit(b: Bit, s: P[]) {
			if (b.kind !== 'spark' && onMagma(b.x, b.y, s) !== b.hot) return;
			if (b.kind === 'rain') {
				c.globalAlpha = 0.4;
				c.lineWidth = 1.6;
				c.strokeStyle = '#a9e6ff';
				c.beginPath();
				c.moveTo(b.x, b.y);
				c.lineTo(b.x + b.r * 0.1, b.y - b.r);
				c.stroke();
			} else {
				c.globalAlpha = b.kind === 'ember' ? 0.85 : Math.min(1, b.life * 3);
				c.fillStyle = b.hot ? (b.r > 3.2 ? '#ffd36b' : '#ff8a3c') : '#8fe2ff';
				c.fillRect(b.x, b.y, b.r, b.r);
			}
			c.globalAlpha = 1;
		}

		let last = 0;
		function draw(ms: number) {
			const t = still ? 0 : ms / 1000;
			const dt = Math.min(0.033, Math.max(0, t - last));
			last = t;
			if (still) front = rest();
			else {
				const goal = !landed ? 1.25 : crashing ? 0.5 : rest() + (upright ? py * 0.02 : px * 0.03);
				speed += ((goal - front) * 95 - speed * 11) * dt;
				front += speed * dt;
			}
			const s = seam(t);
			const far = upright ? `,${W + 20}px ${H + 20}px,-20px ${H + 20}px` : `,${W + 20}px ${H + 20}px,${W + 20}px -20px`;
			aqua.style.clipPath = `polygon(${s.map(([x, y]) => `${x.toFixed(1)}px ${y.toFixed(1)}px`).join()}${far})`;
			c.clearRect(0, 0, W, H);
			if (!still) {
				spawn(s);
				for (const b of bits) {
					b.life -= dt;
					b.x += b.vx * dt;
					b.y += b.vy * dt;
				}
				bits = bits.filter((b) => b.life > 0 && b.y > -30 && b.y < H + 40);
				for (const b of bits) if (b.kind !== 'spark') drawBit(b, s);
			}
			const k = upright ? 0.7 : 1;
			stroke(s, 34 * k, '#14090f');
			stroke(s, 11 * k, '#ff6a35', -9 * k);
			stroke(s, 11 * k, '#35c4ff', 9 * k);
			stroke(s, 9 * k, '#fff8ee');
			for (const b of bits) if (b.kind === 'spark') drawBit(b, s);
			if (!still) frame = requestAnimationFrame(draw);
		}

		const sized = new ResizeObserver(() => {
			W = stage.clientWidth;
			H = stage.clientHeight;
			upright = H > W;
			const dpr = Math.min(devicePixelRatio, 2);
			canvas.width = W * dpr;
			canvas.height = H * dpr;
			c.setTransform(dpr, 0, 0, dpr, 0, 0);
			if (still) draw(0);
		});
		sized.observe(stage);

		const timers: ReturnType<typeof setTimeout>[] = [];
		if (!still) {
			frame = requestAnimationFrame(draw);
			timers.push(
				setTimeout(() => {
					landed = true;
					speed = -2.5;
				}, 350),
				setTimeout(() => (arrived = true), 720)
			);
		}
		redraw = () => still && draw(0);
		const push = (e: PointerEvent) => {
			px = (e.clientX / W) * 2 - 1;
			py = (e.clientY / H) * 2 - 1;
		};
		// Back from Google: the page may be woken as it was left, all white.
		const woken = () => (crashing = false);
		addEventListener('pointermove', push);
		addEventListener('pageshow', woken);
		return () => {
			cancelAnimationFrame(frame);
			timers.forEach(clearTimeout);
			sized.disconnect();
			removeEventListener('pointermove', push);
			removeEventListener('pageshow', woken);
		};
	});

	// Reduced motion has no frame loop: a new score draws once.
	let redraw = $state.raw(() => {});
	$effect(() => {
		void war.lean;
		redraw();
	});
</script>

<main class="stage" class:drifts={!still} class:arrived class:crashing bind:this={stage}>
	<h1 class="sr">PPPPv3</h1>
	{#snippet land(side: brain.Side)}
		{@const v = views[side]}
		<div class="map">
			{#key v}
				{#if v}<img src={v.src} alt="" style:--w={v.width} style:--x={v.x + brain.SCENE_MARGIN} style:--y={v.y + brain.SCENE_MARGIN} />{/if}
			{/key}
		</div>
		<div class="mark" aria-hidden="true">PPPP<i>v3</i></div>
		{#key v}
			{#if v && turns[side] > 1}<div class="swap"></div>{/if}
		{/key}
	{/snippet}
	<div class="land magma">{@render land('magma')}</div>
	<div class="host cinder" {@attach sings('cinder')}><HostFullBody host="cinder" mood={lips('cinder') ? danceMood[music.dance] : war.cinder} mouth={lips('cinder')} /></div>
	<div class="land aqua" bind:this={aqua}>{@render land('aqua')}</div>
	<canvas bind:this={canvas} aria-hidden="true"></canvas>
	<div class="mark whole" aria-hidden="true">PPPP<i>v</i><i class="three">3</i></div>
	<p class="tag">Pibs &amp; Pibettes Play Pokémon</p>
	<div class="host reef" {@attach sings('reef')}><HostFullBody host="reef" mood={lips('reef') ? danceMood[music.dance] : war.reef} mouth={lips('reef')} /></div>
	{#each ['magma', 'aqua'] as const as side (side)}
		{@const v = views[side]}
		{#if v?.pib}
			{#key v}
				<div class="pib {side}" class:boss={v.empty}>
					{#each v.pib.party ?? [] as dex, i (i)}
						<img class="mon" src={brain.publicMon(dex)} alt="" style:--i={i} onerror={(e) => (e.currentTarget as HTMLElement).remove()} />
					{/each}
					<span style:background-image="url({brain.publicSheet(v.pib)})"></span>
					<p>{v.pib.handle}</p>
				</div>
			{/key}
		{/if}
	{/each}
	{#if war.live}
		{#each ['magma', 'aqua'] as const as side (side)}
			<div class="score {side}" role="img" aria-label="Team {side === 'magma' ? 'Magma' : 'Aqua'} {war[side]}%">
				<img src="/ui/{side}-emblem.svg" alt="" />
				<p><b data-n={war[side]}>{war[side]}</b><b class="pct" data-n="%">%</b></p>
			</div>
		{/each}
	{/if}
	<div class="act">{@render children(crash)}</div>
	{#if music.themed}<MusicButton />{/if}
	<InstallButton />
	<div class="flash" aria-hidden="true"></div>
</main>

<style>
	/* A poster: the same in both themes. */
	.stage {
		--cream: #fff8ee;
		--black: #14090f;
		--poster: 'Dela Gothic One', var(--font-display);
		max-width: none; /* over the pages' own main */
		margin: 0;
		padding: 0;
		--tile: max(100vw / 30, 5dvh);
		position: relative;
		height: 100vh;
		height: 100dvh;
		overflow: hidden;
		background: #12070a;
		color: var(--cream);
		color-scheme: light;
		user-select: none;
		-webkit-user-select: none;
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: 0;
		overflow: hidden;
		clip-path: inset(50%);
	}
	p {
		margin: 0;
	}
	.magma {
		--at-x: 34.5%;
		--at-y: 63%;
		--ink: #24090c;
		--hot: #ff6a35;
	}
	.aqua {
		--at-x: 62%;
		--at-y: 63%;
		--ink: #061a36;
		--hot: #35c4ff;
	}

	.land {
		position: absolute;
		inset: 0;
		overflow: hidden;
		isolation: isolate;
	}
	.land.magma {
		background: #7a2417;
	}
	.land.aqua {
		background: #0d4a86;
	}
	/* A zone's map, --tile px a tile, its Pib's tile (--x, --y) at the land's own spot (--at-x, --at-y). */
	.map {
		position: absolute;
		inset: 0;
		overflow: hidden;
	}
	.map img {
		position: absolute;
		left: calc(var(--at-x) - (var(--x) + 0.5) * var(--tile));
		top: calc(var(--at-y) - (var(--y) + 1) * var(--tile));
		width: calc(var(--w) * var(--tile));
		max-width: none;
		image-rendering: pixelated;
	}
	/* The camera drifts over the land, its Pib with it: both are keyed on the view, so they start together. */
	.drifts :is(.map img, .pib) {
		animation: drift 8s ease-in-out infinite alternate;
	}
	.drifts :is(.aqua .map img, .pib.aqua) {
		--way: -1;
	}
	@keyframes drift {
		from {
			translate: calc(var(--way, 1) * var(--tile)) calc(var(--tile) * 0.35);
		}
		to {
			translate: calc(var(--way, 1) * var(--tile) * -1) calc(var(--tile) * -0.35);
		}
	}
	.swap {
		position: absolute;
		inset: 0;
		z-index: 2;
		background: var(--cream);
		opacity: 0;
		animation: swap 0.55s ease-out;
	}
	@keyframes swap {
		0%,
		15% {
			opacity: 1;
		}
	}
	/* The Pib there: 16x32 game pixels, feet on the tile. */
	.pib {
		position: absolute;
		z-index: 3;
		left: var(--at-x);
		top: calc(var(--at-y) - 2 * var(--tile));
		width: var(--tile);
		height: calc(2 * var(--tile));
		margin-left: calc(var(--tile) / -2);
		pointer-events: none;
		transition: opacity 0.3s 0.1s;
	}
	.pib span {
		--e: calc(var(--tile) / 16);
		position: absolute;
		inset: 0;
		background: 0 0 / 900% 100% no-repeat;
		image-rendering: pixelated;
		filter: drop-shadow(var(--e) 0 var(--cream)) drop-shadow(calc(var(--e) * -1) 0 var(--cream))
			drop-shadow(0 calc(var(--e) * -1) var(--cream)) drop-shadow(0 var(--e) var(--cream));
	}
	/* Their party round them, 64 game pixels drawn small: the lead and the second beside, two behind, two
	   further out. --dx, --dy: from the Pib's feet, in tiles. */
	.mon {
		--size: calc(1.75 * var(--tile));
		position: absolute;
		left: calc(50% + var(--dx) * var(--spread, 1) * var(--tile));
		bottom: calc(var(--dy) * var(--tile));
		width: var(--size);
		height: var(--size);
		max-width: none;
		margin-left: calc(var(--size) / -2);
		image-rendering: pixelated;
		filter: drop-shadow(0 3px 0 #0006);
		animation: bob 1s calc(var(--i) * -0.37s) steps(2, jump-none) infinite alternate;
	}
	.mon:nth-of-type(1) {
		--dx: -1.25;
		--dy: -0.15;
		z-index: 1;
	}
	.mon:nth-of-type(2) {
		--dx: 1.25;
		--dy: -0.15;
		z-index: 1;
	}
	.mon:nth-of-type(3) {
		--dx: -0.8;
		--dy: var(--lift, 1);
	}
	.mon:nth-of-type(4) {
		--dx: 0.8;
		--dy: var(--lift, 1);
	}
	.mon:nth-of-type(5) {
		--dx: -2.2;
		--dy: 0.7;
	}
	.mon:nth-of-type(6) {
		--dx: 2.2;
		--dy: 0.7;
	}
	/* An empty side: its boss, the legendary towering beside them, clear of the seam and the wordmark. */
	.boss .mon {
		--size: calc(3.8 * var(--tile));
		--dx: -2;
		--dy: -0.3;
		z-index: 0;
	}
	.boss.aqua .mon {
		--dx: 2;
	}
	.boss span {
		z-index: 1;
	}
	@keyframes bob {
		to {
			translate: 0 calc(var(--tile) / -12);
		}
	}
	/* Their name, lettered as the wordmark is. */
	.pib p {
		z-index: 2;
		position: absolute;
		top: calc(100% + 6px);
		left: 50%;
		transform: translate(-50%, 0) rotate(-4deg) skewX(-8deg);
		font: 400 clamp(17px, 1.6vw, 25px) / 1.1 var(--poster);
		letter-spacing: -0.01em;
		white-space: nowrap;
		color: var(--cream);
		paint-order: stroke fill;
		-webkit-text-stroke: 0.34em var(--ink);
		text-shadow: 0.06em 0.14em 0 var(--ink);
	}
	.magma .map {
		filter: saturate(1.15) contrast(1.1) brightness(0.8);
	}
	.aqua .map {
		filter: saturate(1.1) contrast(1.05) brightness(0.72);
	}
	.land::after {
		content: '';
		position: absolute;
		inset: 0;
		mix-blend-mode: hard-light;
	}
	.land.magma::after {
		background:
			radial-gradient(90% 80% at 8% 105%, #ff5a1fcc, transparent 62%),
			linear-gradient(200deg, #3a0a0ecc, #c9301899 60%, #ff7a2a88);
	}
	.land.aqua::after {
		background:
			radial-gradient(90% 80% at 95% 105%, #1cc8ffbb, transparent 60%),
			linear-gradient(160deg, #04142ecc, #0a4f9a99 60%, #139be088);
	}
	canvas {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
	}

	.mark {
		position: absolute;
		z-index: 1;
		left: 50%;
		top: 29%;
		/* One transform: the build's minifier drops translate, rotate and scale set beside one. */
		transform: translate(-50%, -50%) rotate(-5deg) scale(var(--zoom, 1)) skewX(-8deg);
		font: 400 min(14.2vw, 30dvh, 214px) / 0.86 var(--poster);
		letter-spacing: -0.045em;
		white-space: nowrap;
		paint-order: stroke fill;
		-webkit-text-stroke: 0.11em var(--ink);
		text-shadow:
			0.045em 0.075em 0 var(--ink),
			0.06em 0.1em 0 var(--ink);
		transition:
			transform 0.35s cubic-bezier(0.2, 1.6, 0.4, 1),
			opacity 0.15s;
	}
	.mark i {
		margin-left: 0.03em;
		font-style: normal;
		color: var(--hot);
	}
	.mark.whole {
		--ink: var(--black);
		--hot: #ff6a35;
		display: none;
	}
	.mark .three {
		color: #35c4ff;
	}
	.tag {
		position: absolute;
		z-index: 2;
		left: 50%;
		top: 46.5%;
		transform: translate(-50%, -50%) rotate(-5deg) skewX(-8deg);
		padding: 0.6em 1em 0.65em;
		background: var(--black);
		font: 800 clamp(13px, 1.45vw, 21px) / 1 var(--font-body);
		white-space: nowrap;
		transition: opacity 0.3s 0.1s;
	}

	.host {
		position: absolute;
		bottom: -20dvh;
		height: 76dvh;
		aspect-ratio: 210 / 280;
		pointer-events: none;
		transition:
			translate 0.5s cubic-bezier(0.2, 1.3, 0.4, 1),
			scale 0.5s cubic-bezier(0.2, 1.3, 0.4, 1);
	}
	.host.cinder {
		z-index: 2;
		left: -3vw;
	}
	.host.reef {
		z-index: 2;
		right: -3vw;
	}

	/* As a fighting game shows damage: the side's emblem, its number slammed over it. */
	.score {
		--h: clamp(84px, 9.5vw, 136px);
		position: absolute;
		z-index: 3;
		top: max(20px, env(safe-area-inset-top));
		display: flex;
		flex-direction: column;
		align-items: center;
		animation: slam 0.45s cubic-bezier(0.2, 1.6, 0.4, 1) backwards;
	}
	.score.aqua {
		animation-delay: 0.12s;
	}
	@keyframes slam {
		from {
			scale: 1.9;
			opacity: 0;
		}
	}
	.score img {
		height: var(--h);
		filter: drop-shadow(0 4px 0 var(--ink));
	}
	.score p {
		display: flex;
		align-items: baseline;
		margin-top: calc(var(--h) * -0.4);
		transform: skewX(-10deg);
		font: 400 calc(var(--h) * 0.62) / 1 var(--poster);
		letter-spacing: -0.05em;
	}
	/* The ink is the text's own stroke, the shaded fill a copy over it. */
	.score b {
		position: relative;
		font-weight: 400;
		color: var(--ink);
		-webkit-text-stroke: 0.2em var(--ink);
		text-shadow: 0.04em 0.09em 0 var(--ink);
	}
	.score b::after {
		content: attr(data-n);
		position: absolute;
		inset: 0;
		background: linear-gradient(var(--cream) 38%, var(--hot) 82%);
		background-clip: text;
		-webkit-background-clip: text;
		color: transparent;
		-webkit-text-stroke: 0;
		text-shadow: none;
	}
	.score .pct {
		margin-left: 0.12em;
		font-size: 0.52em;
	}
	.score.magma {
		left: max(32px, env(safe-area-inset-left));
	}
	.score.aqua {
		right: max(32px, env(safe-area-inset-right));
	}

	.act {
		position: absolute;
		z-index: 4;
		left: 50%;
		top: 71%;
		translate: -50% 0;
		width: min(320px, calc(100vw - 44px));
		transition: opacity 0.3s 0.1s;
	}
	.flash {
		position: absolute;
		inset: 0;
		z-index: 5;
		background: var(--cream);
		opacity: 0;
		pointer-events: none;
	}

	/* Until the entrance: hosts wait outside, the wordmark is about to be stamped. */
	.stage:not(.arrived) .cinder {
		translate: -70% 20%;
	}
	.stage:not(.arrived) .reef {
		translate: 70% 20%;
	}
	.stage:not(.arrived) .mark {
		--zoom: 1.7;
		opacity: 0;
	}
	.stage:not(.arrived) :is(.tag, .act, .pib) {
		opacity: 0;
	}

	.crashing {
		animation: shake 0.5s steps(8);
	}
	.crashing .cinder {
		translate: 24vw -4dvh;
		scale: 1.12;
	}
	.crashing .reef {
		translate: -24vw -4dvh;
		scale: 1.12;
	}
	.crashing .mark {
		--zoom: 1.12;
	}
	.crashing .flash {
		opacity: 1;
		transition: opacity 0.2s 0.3s;
	}
	@keyframes shake {
		20% {
			translate: -9px 5px;
		}
		40% {
			translate: 8px -7px;
		}
		60% {
			translate: -6px -4px;
		}
		80% {
			translate: 5px 6px;
		}
	}

	@media (orientation: portrait) {
		.magma {
			--spread: 0.8;
			--at-x: 71%;
			--at-y: 35.5%;
		}
		.aqua {
			--spread: 0.8;
			--at-x: 25%;
			--at-y: 79%;
		}
		.land .mark {
			display: none;
		}
		.mark {
			top: 47%;
			font-size: 19.5vw;
		}
		.mark.whole {
			display: block;
		}
		.tag {
			top: 54.5%;
			font-size: clamp(13px, 3.5vw, 26px);
		}
		.host {
			height: 46dvh;
			bottom: auto;
		}
		.host.cinder {
			z-index: 0;
			left: -9vw;
			top: 7dvh;
		}
		.host.reef {
			right: -13vw;
			bottom: -7dvh;
		}
		.score {
			--h: clamp(44px, 7.5dvh, 90px);
			flex-direction: row;
			align-items: flex-end;
		}
		.score p {
			margin: 0 0 0 calc(var(--h) * -0.42);
		}
		.boss.magma .mon {
			--size: calc(4.4 * var(--tile));
			--dx: 0;
			--dy: 0.7;
		}
		.boss.aqua .mon {
			--size: calc(3.4 * var(--tile));
			--dx: 0.5;
			--dy: 0.1;
		}
		/* A status panel takes Aqua's spot. */
		.stage:has(.act :global(:is(.sent, .soon))) .pib.aqua {
			display: none;
		}
		.score.magma {
			left: auto;
			right: 22px;
		}
		.score.aqua {
			top: 58%;
			right: auto;
			left: 18px;
		}
		.act {
			top: auto;
			bottom: calc(env(safe-area-inset-bottom) + 6dvh);
			width: min(420px, calc(100vw - 44px));
		}
		.crashing .cinder {
			translate: 12vw 14dvh;
		}
		.crashing .reef {
			translate: -12vw -14dvh;
		}
	}
	@media (orientation: landscape) and (max-height: 500px) {
		.magma,
		.aqua {
			--at-y: 66%;
		}
		.mark {
			font-size: min(12.5vw, 30dvh);
		}
		.score {
			--h: 66px;
			top: 12px;
		}
	}
	/* Short screens: from the bottom up, so a tall panel never runs off. */
	@media (orientation: landscape) and (max-height: 640px) {
		.pib {
			--lift: 0.6;
		}
		.act {
			top: auto;
			bottom: calc(env(safe-area-inset-bottom) + 6dvh);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.stage,
		.stage :global(*) {
			animation: none !important;
			transition: none !important;
		}
	}
</style>
