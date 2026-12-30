<script lang="ts">
	// Nuzlocke: what the area you stand in allows, as a slab with its Poké Ball: lit while the encounter is open,
	// spent (grey, the Pokémon it went to) once it is used. small: the landscape bezel's.
	// line: all in one row, over the turf's own row in the strip.
	import type { AreaStatus } from './api.ts';
	import Ball from './Ball.svelte';
	import { areaLine, areaRow, areaShort } from './nuzlocke.ts';

	let { status, small = false, line = false }: { status: AreaStatus; small?: boolean; line?: boolean } = $props();
	const s = $derived(line ? areaRow(status) : areaShort(status));
</script>

{#if s}
	<span class="nz {s.tone}" class:small class:line title={areaLine(status)}>
		<span class="ball" aria-hidden="true"><Ball id={4} size={small ? 12 : line ? 14 : 18} /></span>
		<span class="words">{#if s.head}<small>{s.head}</small>{/if}<b>{s.text}</b></span>
	</span>
{/if}

<style>
	.nz {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		min-width: 0;
		max-width: 100%;
		box-sizing: border-box;
		padding: 3px 13px 4px 9px;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		white-space: nowrap;
	}
	.words {
		min-width: 0;
		display: grid;
		line-height: 1.15;
	}
	small,
	b {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	small {
		font-size: 0.6rem;
		font-weight: 700;
		opacity: 0.75;
	}
	b {
		font: 400 0.82rem/1.15 var(--poster);
		letter-spacing: -0.02em;
	}
	.ball {
		display: grid;
		flex: none;
	}
	.open {
		background: var(--hp-ok);
		color: var(--black);
	}
	.open .ball {
		animation: wobble 2.8s ease-in-out infinite;
	}
	.gold {
		background: var(--gold);
		color: var(--black);
	}
	.spent .ball {
		filter: grayscale(1) brightness(0.8);
	}
	/* As the ball shakes in the game: three times, then still. */
	@keyframes wobble {
		0%,
		36%,
		100% {
			rotate: 0deg;
		}
		6%,
		18%,
		30% {
			rotate: -16deg;
		}
		12%,
		24% {
			rotate: 16deg;
		}
	}
	.small {
		gap: 5px;
		padding: 1px 9px 1px 7px;
	}
	.small small {
		display: none;
	}
	.small b {
		font-size: 0.68rem;
	}
	.line {
		gap: 6px;
		padding: 2px 13px 3px 8px;
	}
	.line .words {
		display: flex;
		align-items: baseline;
		gap: 5px;
	}
	.line small {
		flex: 0 9 auto;
		min-width: 0;
	}
	.line b {
		flex: 0 1 auto;
		min-width: 0;
	}
	@media (max-width: 375px) {
		.line small {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.open .ball {
			animation: none;
		}
	}
	:global(:root:is([data-effects='calm'], [data-effects='low'])) .open .ball {
		animation: none;
	}
</style>
