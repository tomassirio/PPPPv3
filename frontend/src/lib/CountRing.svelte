<script lang="ts">
	// A clock whose ring runs down over the day to the next count.
	let { tick, now, size = 36 }: { tick: string | undefined; now: number; size?: number } = $props();
	const left = $derived(tick ? Math.min(1, Math.max(0, (Date.parse(tick) - now) / 86_400_000)) : 0);
</script>

<svg width={size} height={size} class:soon={left < 1 / 24} viewBox="0 0 36 36" aria-hidden="true">
	<circle cx="18" cy="18" r="15.5" /><circle class="left" cx="18" cy="18" r="15.5" pathLength="1" stroke-dasharray="{left} 1" /><path d="M18 11v7l4.5 2.5" />
</svg>

<style>
	svg {
		flex: none;
		fill: none;
		stroke: var(--border-strong);
		stroke-width: 3;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.left {
		stroke: var(--gold);
		transform: rotate(-90deg);
		transform-origin: center;
		transition: stroke-dasharray 1s linear;
	}
	.soon .left {
		stroke: var(--hp-low);
	}
	path {
		stroke: var(--text);
		stroke-width: 2;
	}
	@media (prefers-reduced-motion: reduce) {
		.left {
			transition: none;
		}
	}
</style>
