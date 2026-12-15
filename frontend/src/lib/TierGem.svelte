<script lang="ts">
	// A Trainer Score grade as a cut gem (docs/superpowers/specs/2026-12-15-trainer-tiers-design.md,
	// the approved mockup's "cut gem"): F quartz, E emerald, D sapphire, C amethyst, B diamond, A topaz,
	// S ruby, S+ a brilliant in a gold bezel with prismatic fire. Under 24 px it draws a bigger letter and
	// no fine lines. S twinkles and S+ fires, from 24 px up and only while on screen: HTML layers moving
	// opacity and transform only, so the compositor does it; the glow stays a static filter on the SVG.
	import { rankOf } from './tiers.ts';

	let { grade, size = 32, still = false }: { grade: string; size?: number; still?: boolean } = $props();

	// facets f0-f7 (lit from the top left), table, deep, edge, ink, glow: the mockup's colours.
	const G = [
		['#ffffff', '#e4e9ec', '#c9d0d4', '#a3acb2', '#8e989e', '#a3acb2', '#d6dcdf', '#f2f4f5', '#dfe4e7', '#5f686e', '#3f474c', '#3b4449', '#ffffff'],
		['#b8f5d2', '#5fd894', '#2fbf71', '#16924f', '#0f7a40', '#16924f', '#3fcc80', '#8eecb8', '#34c477', '#063a1e', '#0a5a2f', '#eafff2', '#7dffb0'],
		['#c6dcff', '#76a4f7', '#3d7bf0', '#2557c4', '#1a479f', '#2557c4', '#5590f2', '#a3c4ff', '#3f7ff0', '#0a1f50', '#0f2f75', '#eef4ff', '#8ab8ff'],
		['#ecdcff', '#bb92f0', '#9b5de5', '#7442bf', '#5c2fa0', '#7442bf', '#a875ea', '#d7bcfb', '#9a5ce6', '#26104a', '#3f1a73', '#f8f0ff', '#c7a2f2'],
		['#ffffff', '#eaf6ff', '#c9e4f4', '#a9cfe6', '#91bcd6', '#b6d7ea', '#e2f2fc', '#ffffff', '#f2f9ff', '#4f7690', '#6f97b0', '#2f5670', '#ffffff'],
		['#fff3bf', '#ffd36a', '#f7b733', '#d98e12', '#c77d0a', '#d98e12', '#fbc54f', '#ffe48f', '#f6b42e', '#5a3600', '#7a4a00', '#fffaf0', '#ffd166'],
		['#ffc2c2', '#f45a6a', '#e0243a', '#b51627', '#a3121f', '#b51627', '#ea3e52', '#ff8f9a', '#dc2238', '#3e040b', '#5c0610', '#fff0f0', '#ff6b6b'],
		['#ffffff', '#f3fbff', '#dceefa', '#bcd9ec', '#a7c8de', '#c4dff0', '#eef8ff', '#ffffff', '#f7fcff', '#5c7c92', '#e0b23a', '#1f2f48', '#ffffff']
	];
	const OUTER = '12,1.5 28,1.5 38.5,12 38.5,28 28,38.5 12,38.5 1.5,28 1.5,12';
	const TABLE = '15,9 25,9 31,15 31,25 25,31 15,31 9,25 9,15';
	const FACETS = [
		'12,1.5 28,1.5 25,9 15,9',
		'28,1.5 38.5,12 31,15 25,9',
		'38.5,12 38.5,28 31,25 31,15',
		'38.5,28 28,38.5 25,31 31,25',
		'28,38.5 12,38.5 15,31 25,31',
		'12,38.5 1.5,28 9,25 15,31',
		'1.5,28 1.5,12 9,15 9,25',
		'1.5,12 12,1.5 15,9 9,15'
	];
	// S+'s fire: a facet each, its colour and delay (the mockup's), as CSS clip-paths in % of the 40 box.
	const FIRE = [
		[1, '#ff9ecb', 0],
		[3, '#8fe3ff', 0.8],
		[5, '#fff08a', 1.6],
		[7, '#b9a4ff', 2.4],
		[0, '#9dffc8', 1.2],
		[2, '#ffc48f', 2]
	] as const;
	const clip = (pts: string) =>
		`polygon(${pts
			.split(' ')
			.map((p) => p.split(',').map((n) => `${(Number(n) / 40) * 100}%`).join(' '))
			.join(', ')})`;

	const i = $derived(rankOf(grade));
	const plus = $derived(grade === 'S+');
	const c = $derived(G[i]);
	const small = $derived(size < 24);
	const moving = $derived(!still && !small && i >= 6);

	// Idle motion only while the gem is on screen.
	let el = $state<HTMLElement>();
	let seen = $state(false);
	$effect(() => {
		if (!moving || !el) return;
		const io = new IntersectionObserver(([e]) => (seen = e.isIntersecting));
		io.observe(el);
		return () => io.disconnect();
	});
</script>

<span class="gem" class:run={moving && seen} data-g={grade} style:--s="{size}px" role="img" aria-label="Grade {grade}" bind:this={el}>
	<svg viewBox="0 0 40 40" aria-hidden="true">
		<polygon points={OUTER} fill={c[9]} />
		{#each FACETS as f, n (n)}<polygon points={f} fill={c[n]} />{/each}
		<polygon points={TABLE} fill={c[8]} />
		<polygon points={OUTER} fill="none" stroke={c[10]} stroke-width={plus ? 2.4 : 1} />
		{#if !small}<polygon points={TABLE} fill="none" stroke="#fff" stroke-opacity="0.35" stroke-width="0.6" />{/if}
		<g font-family="Inter, system-ui, sans-serif" font-weight="800" text-anchor="middle" dominant-baseline="central">
			{#if plus}
				{#if !small}<text x="18" y="20.8" font-size="20" fill="#fff" fill-opacity="0.6">S</text>{/if}
				<text x={small ? 17 : 18} y="20" font-size={small ? 25 : 20} fill={c[11]}>S</text>
				<text x={small ? 30 : 27.4} y={small ? 11.5 : 13.6} font-size={small ? 16 : 12} fill={c[11]}>+</text>
			{:else}
				{#if !small}<text x="20" y="20.4" font-size="17" fill={c[9]} fill-opacity="0.55">{grade}</text>{/if}
				<text x="20" y={small ? 20.5 : 19.6} font-size={small ? 26 : 17} fill={c[11]} class:glow={!small && i !== 0 && i !== 4} style:--glow={c[12]}>{grade}</text>
			{/if}
		</g>
		{#if !small && !moving}<path d="M13 10.5 l0.9 2.1 2.1 0.9 -2.1 0.9 -0.9 2.1 -0.9 -2.1 -2.1 -0.9 2.1 -0.9 z" fill="#fff" opacity="0.55" />{/if}
	</svg>
	{#if moving}
		{#if plus}
			{#each FIRE as [f, colour, delay] (f)}<i class="fire" style:clip-path={clip(FACETS[f])} style:background={colour} style:animation-delay="{delay}s"></i>{/each}
		{/if}
		<i class="twinkle"><svg viewBox="10.9 10.5 4.2 4.2" aria-hidden="true"><path d="M13 10.5 l0.9 2.1 2.1 0.9 -2.1 0.9 -0.9 2.1 -0.9 -2.1 -2.1 -0.9 2.1 -0.9 z" fill="#fff" /></svg></i>
	{/if}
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
		display: block;
		width: 100%;
		height: 100%;
		overflow: visible;
	}
	/* The glows (static: painted once). */
	.gem[data-g='A'] > svg {
		filter: drop-shadow(0 1px 5px rgb(247 200 80 / 0.45));
	}
	.gem[data-g='S'] > svg {
		filter: drop-shadow(0 0 6px rgb(240 60 60 / 0.6));
	}
	.gem[data-g='S+'] > svg {
		filter: drop-shadow(0 0 6px rgb(200 235 255 / 0.7)) drop-shadow(0 0 2px rgb(255 209 102 / 0.6));
	}
	.glow {
		filter: drop-shadow(0 0 1.6px var(--glow));
	}
	.fire,
	.twinkle {
		position: absolute;
		pointer-events: none;
		opacity: 0;
	}
	.fire {
		inset: 0;
	}
	.twinkle {
		left: 27.25%;
		top: 26.25%;
		width: 10.5%;
		height: 10.5%;
	}
	.run .fire {
		animation: fireflash 3.2s ease-in-out infinite;
	}
	.run .twinkle {
		animation: twinkle 2.4s ease-in-out infinite;
	}
	@keyframes fireflash {
		0%,
		100% {
			opacity: 0;
		}
		12% {
			opacity: 0.6;
		}
		30% {
			opacity: 0;
		}
	}
	@keyframes twinkle {
		0%,
		100% {
			opacity: 0;
			transform: scale(0.3);
		}
		50% {
			opacity: 1;
			transform: scale(1);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.run .fire,
		.run .twinkle {
			animation: none;
		}
		.twinkle {
			opacity: 0.55;
		}
	}
</style>
