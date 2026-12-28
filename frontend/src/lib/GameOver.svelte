<script lang="ts">
	import { onMount } from 'svelte';
	import * as brain from './api.ts';
	import { effects } from './calm.svelte.ts';

	// A USOABDNTT game over over the game screen, about 4.6 s: the last frame drains to grey and
	// darkens, the screen shakes (the parent's .dying), GAME OVER drops in letter by letter, the fallen
	// pass by, then black; ondone goes to the Game over page. Reduced motion: a fade to black.
	// --skip and --play exist for stills: a negative start and a paused clock.
	let { ondone }: { ondone: () => void } = $props();

	let fallen = $state<string[]>([]);
	const letters = [...'GAME OVER'];

	onMount(() => {
		brain.nuzlocke().then((v) => (fallen = (v?.graves ?? []).slice(0, 6).map((g) => g.nickname)), () => {});
		const reduced = effects.calm;
		const t = setTimeout(ondone, reduced ? 1200 : 4600);
		return () => clearTimeout(t);
	});
</script>

<div class="over" data-keep-filter role="alert" aria-label="Game over">
	<p class="title" aria-hidden="true">
		{#each letters as ch, i (i)}<span style:--i={i}>{ch === ' ' ? ' ' : ch}</span>{/each}
	</p>
	{#if fallen.length}
		<ul class="fallen" aria-hidden="true">
			{#each fallen as name, i (i)}<li style:--i={i}>{name}</li>{/each}
		</ul>
	{/if}
	<div class="black"></div>
</div>

<style>
	.over {
		position: absolute;
		inset: 0;
		z-index: 50;
		display: grid;
		place-content: center;
		justify-items: center;
		gap: 0.8em;
		overflow: hidden;
		font-family: var(--font-pixel);
		font-size: clamp(14px, 4cqw, 40px);
		color: #f4f1e8;
		pointer-events: none;
		animation: drain 1.2s ease-out calc(0s - var(--skip, 0s)) both;
		animation-play-state: var(--play, running);
	}
	.over * {
		animation-play-state: var(--play, running);
	}
	.title {
		margin: 0;
		font-size: 2em;
		letter-spacing: 0.08em;
		white-space: nowrap;
		text-shadow: 0.08em 0.08em 0 #000;
	}
	.title span {
		display: inline-block;
		animation: drop 0.42s cubic-bezier(0.3, 1.6, 0.6, 1) calc(1.4s + var(--i) * 0.08s - var(--skip, 0s)) both;
	}
	.fallen {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 0.3em 1em;
		max-width: 90%;
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 0.7em;
		color: #c9c3b5;
		text-shadow: 0.1em 0.1em 0 #000;
	}
	.fallen li {
		animation: pass 1.5s ease-in-out calc(2.5s + var(--i) * 0.12s - var(--skip, 0s)) both;
	}
	.fallen li::before {
		content: '✝ ';
		color: #8a8478;
	}
	.black {
		position: absolute;
		inset: 0;
		background: #000;
		animation: black 0.8s ease-in calc(3.8s - var(--skip, 0s)) both;
	}

	@keyframes drain {
		from {
			backdrop-filter: grayscale(0) brightness(1);
		}
		to {
			backdrop-filter: grayscale(1) brightness(0.4);
		}
	}
	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(-1.2em);
		}
		to {
			opacity: 1;
			transform: none;
		}
	}
	@keyframes pass {
		0% {
			opacity: 0;
			transform: translateY(0.6em);
		}
		30%,
		70% {
			opacity: 1;
			transform: none;
		}
		100% {
			opacity: 0;
			transform: translateY(-0.6em);
		}
	}
	@keyframes black {
		from {
			opacity: 0;
		}
		to {
			opacity: 1;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.over {
			animation: none;
			backdrop-filter: grayscale(1) brightness(0.4);
		}
		.title span {
			animation: none;
		}
		.fallen {
			display: none;
		}
		.black {
			animation-duration: 1.2s;
			animation-delay: 0s;
		}
	}
</style>
