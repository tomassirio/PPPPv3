<script lang="ts" module>
	// Every grade its own outline in a 64 box, grander as you climb: F a chipped stone, E a hexagon, D a shield, C a gym
	// badge's eight teeth, B a compass star, A a crowned shield, S a dragon's wings, S+ a twelve-point burst that turns.
	const star = (...radii: number[]) => (n: number) =>
		Array.from({ length: n }, (_, k) => {
			const a = (k / n) * 2 * Math.PI - Math.PI / 2;
			const r = radii[k % radii.length];
			return `${(32 + r * Math.cos(a)).toFixed(1)},${(32 + r * Math.sin(a)).toFixed(1)}`;
		}).join(' ');
	const burst = star(37, 23.5, 30, 23.5)(24).split(' ');
	// outline, colour, its shade, its light, where the letter sits
	const looks = [
		['13,19 30,7 47,12 57,30 48,51 27,57 8,43', '#aeb9c2', '#7d8a96', '#dfe6ea', 33],
		['32,4 56,18 56,46 32,60 8,46 8,18', '#2fb86c', '#157d45', '#8af0b4', 32],
		['32,4 58,11 55,38 32,61 9,38 6,11', '#3f82f5', '#1f4fc0', '#9cc6ff', 30],
		[star(30, 30, 23.5, 23.5)(32), '#a05cf0', '#6a2fb5', '#dcbcff', 32],
		[star(32, 20, 25, 20)(16), '#8fdcf5', '#4a9fc4', '#e9fbff', 32],
		['5,12 19,20 32,2 45,20 59,12 55,43 32,62 9,43', '#f6b52c', '#c4790c', '#ffe795', 35],
		['32,0 39,13 49,4 51,14 66,5 61,20 68,25 58,32 61,41 49,44 43,56 32,64 21,56 15,44 3,41 6,32 -4,25 3,20 -2,5 13,14 15,4 25,13', '#e5283c', '#9c0f22', '#ff9a8a', 33],
		[burst.join(' '), '#fff8ee', '#d9c7ee', '#fff', 32]
	] as const;
	const prism = ['#ff5d8f', '#ff8f3f', '#ffd23f', '#5fe08a', '#43c6ff', '#a77bff'];
	// S+: from one valley over a point to the next, a colour each
	const wedges = Array.from({ length: 12 }, (_, k) => `32,32 ${burst[(2 * k + 23) % 24]} ${burst[2 * k]} ${burst[2 * k + 1]}`);
</script>

<script lang="ts">
	// A Trainer Score grade as a badge: a sticker in the show's own hand (HostShow), cream edge, ink line, flat colour,
	// poster letter, in the colour of its stone (docs/superpowers/specs/2026-12-15-trainer-tiers-design.md). Under 24 px
	// the edge goes and the letter grows. From 24 px up, and only while on screen, S glints and S+ turns: whole layers
	// moving, so the compositor does it.
	import { rankOf } from './tiers.ts';

	let { grade, size = 32, still = false }: { grade: string; size?: number; still?: boolean } = $props();

	const id = $props.id();
	const i = $derived(rankOf(grade));
	const plus = $derived(i === 7);
	const look = $derived(looks[i]);
	const small = $derived(size < 24);
	const moving = $derived(!still && !small && i >= 6);

	let el = $state<HTMLElement>();
	let seen = $state(false);
	$effect(() => {
		if (!moving || !el) return;
		const io = new IntersectionObserver(([e]) => (seen = e.isIntersecting));
		io.observe(el);
		return () => io.disconnect();
	});
</script>

<span class="gem" class:run={moving && seen} class:small style:--s="{size}px" role="img" aria-label="Grade {grade}" bind:this={el}>
	<svg class:turn={plus} viewBox="0 0 64 64" aria-hidden="true">
		{#if !small}<polygon class="edge" points={look[0]} />{/if}
		<polygon class="line" points={look[0]} />
		{#if plus}
			{#each wedges as w, n (n)}<polygon points={w} fill={prism[n % 6]} />{/each}
		{:else}
			<clipPath id="{id}c"><polygon points={look[0]} /></clipPath>
			<g clip-path="url(#{id}c)">
				<rect width="64" height="64" fill={look[1]} />
				<path d="M64 0v64H0z" fill={look[2]} />
				{#if !small}<path d="M-4 27 27-4h9L-4 36zM-4 42 42-4h4L-4 46z" fill={look[3]} />{/if}
			</g>
		{/if}
	</svg>
	<svg viewBox="0 0 64 64" aria-hidden="true">
		{#if plus}<circle cx="32" cy="32" r={small ? 21 : 19.5} fill="#14090f" />{/if}
		<text x={plus ? 30 : 32} y={look[4]} class:plus>{plus ? 'S' : grade}{#if plus}<tspan dx="-1" dy={small ? -8 : -7}>+</tspan>{/if}</text>
	</svg>
	{#if i === 6 && !small}<i class="glint"></i>{/if}
</span>

<style>
	.gem {
		position: relative;
		display: inline-block;
		flex: none;
		width: var(--s);
		height: var(--s);
		line-height: 0;
		vertical-align: middle;
	}
	svg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		overflow: visible;
	}
	polygon {
		stroke-linejoin: round;
	}
	.edge {
		fill: #fff8ee;
		stroke: #fff8ee;
		stroke-width: 11;
	}
	.line {
		fill: #14090f;
		stroke: #14090f;
		stroke-width: 6;
	}
	.small .line {
		stroke-width: 5;
	}
	text {
		font: 400 29px / 1 var(--poster);
		text-anchor: middle;
		dominant-baseline: central;
		fill: #fff8ee;
		stroke: #14090f;
		stroke-width: 7;
		stroke-linejoin: round;
		paint-order: stroke;
	}
	.small text {
		font-size: 37px;
		stroke-width: 9;
	}
	.plus {
		font-size: 25px;
		stroke-width: 0;
	}
	.small .plus {
		font-size: 27px;
		stroke-width: 0;
	}
	tspan {
		font-size: 0.7em;
		fill: #ffd23f;
	}
	.run .turn {
		animation: turn 16s linear infinite;
	}
	.glint {
		position: absolute;
		left: 66%;
		top: 8%;
		width: 26%;
		height: 26%;
		background: #fff8ee;
		clip-path: polygon(50% 0, 60% 40%, 100% 50%, 60% 60%, 50% 100%, 40% 60%, 0 50%, 40% 40%);
		opacity: 0;
	}
	.run .glint {
		animation: glint 2.4s ease-in-out infinite;
	}
	@keyframes turn {
		to {
			transform: rotate(360deg);
		}
	}
	@keyframes glint {
		0%,
		60%,
		100% {
			opacity: 0;
			transform: scale(0.2) rotate(-30deg);
		}
		30% {
			opacity: 1;
			transform: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.run .turn,
		.run .glint {
			animation: none;
		}
	}
</style>
