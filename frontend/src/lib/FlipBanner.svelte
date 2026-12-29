<script lang="ts">
	// A zone that changes hands at the next count, in shining gold: whose it is, then whose it will be.
	import type { Side } from './api.ts';
	import { sideName } from './names.ts';

	let { from, to }: { from: Side; to: Side | null } = $props();
</script>

<p class="flip">
	<b>Flips tonight</b>
	<span class="way" role="img" aria-label="from {sideName[from]} to {to ? sideName[to] : 'nobody'}">
		<span class="emb was" data-side={from}></span>
		<svg width="22" height="14" viewBox="0 0 22 14" fill="none" stroke="currentColor" stroke-width="3.4" stroke-linecap="square"><path d="M2 7h16M13 2l5 5-5 5" /></svg>
		{#if to}<span class="emb" data-side={to}></span>{:else}<span>Nobody</span>{/if}
	</span>
</p>

<style>
	.flip {
		position: relative;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.8rem;
		margin: 0;
		padding: 0.4rem 1.1rem;
		overflow: hidden;
		background: linear-gradient(100deg, #f5b942, #ffe58a 45%, #f5b942);
		color: #14090f;
		font: 400 1.15rem/1.2 var(--poster);
		clip-path: polygon(8px 0, 100% 0, calc(100% - 8px) 100%, 0 100%);
	}
	.flip::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(105deg, transparent 38%, rgb(255 255 255 / 0.85) 50%, transparent 62%);
		animation: sweep 2.4s ease-in-out infinite;
		pointer-events: none;
	}
	@keyframes sweep {
		from {
			transform: translateX(-100%);
		}
		60%,
		to {
			transform: translateX(100%);
		}
	}
	b {
		font-weight: 400;
	}
	.way {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
	}
	.emb {
		--s: 34px;
	}
	.was {
		--s: 26px;
		opacity: 0.6;
	}
	@media (prefers-reduced-motion: reduce) {
		.flip::after {
			display: none;
		}
	}
</style>
