<script lang="ts">
	// New alerts (titles, server-first catches) as a two-bubble stack, top right, on every page (canvas NotifyDesk). A tap
	// opens the bell (a title: your trainer card).
	import { page } from '$app/state';
	import { live } from './live.svelte.ts';
	import { bubblesOn } from './alerts.ts';

	const shown = $derived(live.bubbles.filter((a) => bubblesOn(a, page.url.pathname)));
</script>

<div class="bubbles" aria-live="polite">
	{#each shown as a (a.id)}
		<a class="bubble {a.kind}" href={a.href} data-side={a.side}>{a.text}</a>
	{/each}
</div>

<style>
	.bubbles {
		position: fixed;
		top: 12px;
		right: 12px;
		z-index: 20;
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: min(320px, calc(100vw - 24px));
		pointer-events: none;
	}
	.bubble {
		pointer-events: auto;
		padding: 10px 14px;
		border-radius: 14px;
		border: 1px solid var(--border);
		background: var(--raised);
		color: var(--text);
		font-size: 14px;
		text-decoration: none;
		box-shadow: 0 6px 20px rgb(0 0 0 / 0.4);
		animation: pop var(--in);
	}
	.bubble.flip {
		border-color: var(--alert);
	}
	.bubble.title,
	.bubble.dex {
		border-color: var(--accent);
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(-8px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bubble {
			animation: none;
		}
	}
	@media (max-width: 767px) {
		.bubbles {
			top: 64px; /* under the top bar */
		}
	}
	/* A landscape phone: over the top of the game in the middle, never over the pad's columns. */
	@media (pointer: coarse) and (max-height: 500px) {
		.bubbles {
			top: 8px;
			left: 50%;
			right: auto;
			translate: -50% 0;
			width: min(320px, 50vw);
		}
	}
</style>
