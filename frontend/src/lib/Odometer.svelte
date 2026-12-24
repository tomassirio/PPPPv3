<script lang="ts">
	// Influence tick (canvas MotionDesk): the number rolls like an odometer, digit by digit, and a gain
	// floats off once; gains that come while one still floats are bunched into it. Reduced motion: no
	// roll, the gain fades in place. Units are keyed from the right, so a new digit grows on the left.
	import { gainText, odoText } from '#lib/motion.ts';

	let { value, fixed, gain = true }: { value: number; fixed?: number; gain?: boolean } = $props();

	const chars = $derived([...odoText(value, fixed)].reverse().map((ch, i) => ({ ch, i })));
	let prev: number | undefined;
	let floating = $state(0); // the gain floating now (0: none)
	let n = $state(0); // restarts the float when bunched
	$effect(() => {
		const v = value;
		if (prev !== undefined && v > prev && gain) {
			floating += v - prev;
			n++;
		}
		prev = v;
	});
</script>

<span class="odo" aria-label={odoText(value, fixed)}>
	<span class="cols" aria-hidden="true">
		{#each chars.toReversed() as c (c.i)}
			{#if /\d/.test(c.ch)}
				<span class="col"><span class="strip" style:--d={Number(c.ch)} style:--i={c.i}>{#each [0, 1, 2, 3, 4, 5, 6, 7, 8, 9] as d (d)}<span>{d}</span>{/each}</span></span>
			{:else}
				<span>{c.ch}</span>
			{/if}
		{/each}
	</span>
	{#if floating}
		{#key n}
			<span class="gain" aria-hidden="true" onanimationend={() => (floating = 0)}>{gainText(floating)}</span>
		{/key}
	{/if}
</span>

<style>
	.odo {
		position: relative;
		display: inline-flex;
		vertical-align: bottom;
		/* every digit as wide as the others: proportional digits left a gap round a narrow 1 */
		font-variant-numeric: tabular-nums;
	}
	.cols {
		display: inline-flex;
		height: var(--line, 1.2em);
		line-height: var(--line, 1.2em);
		overflow: hidden;
	}
	.col {
		display: inline-block;
		height: var(--line, 1.2em);
	}
	.strip {
		display: flex;
		flex-direction: column;
		transform: translateY(calc(var(--d) * -1 * var(--line, 1.2em)));
		/* fast in, slow out; the higher digits follow the units a beat later */
		transition: transform 700ms cubic-bezier(0.2, 0.8, 0.2, 1) calc(var(--i) * 60ms);
	}
	.strip span {
		height: var(--line, 1.2em);
	}
	.gain {
		position: absolute;
		right: 0;
		bottom: 80%; /* above the number: it never runs off a card's edge */
		font-size: 0.8em;
		white-space: nowrap;
		color: var(--accent-tint);
		pointer-events: none;
		animation: tick 2.8s ease-out both;
	}
	@keyframes tick {
		0% {
			opacity: 0;
			transform: translateY(6px);
		}
		10% {
			opacity: 1;
			transform: translateY(0) scale(1.2);
		}
		16% {
			transform: scale(1);
		}
		75% {
			opacity: 1;
			transform: translateY(-1.6em);
		}
		100% {
			opacity: 0;
			transform: translateY(-2.1em);
		}
	}
	@keyframes fade {
		0%,
		100% {
			opacity: 0;
		}
		15%,
		75% {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.strip {
			transition: none;
		}
		.gain {
			animation-name: fade;
		}
	}
</style>
