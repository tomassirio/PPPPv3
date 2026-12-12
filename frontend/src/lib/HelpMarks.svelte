<script lang="ts">
	// Help me's marks over a game screen: teammates' on yours (/play), your own on the Rookie's
	// (/team/watch). A tap is a pulsing ring, a line a stroke, each with the helper's name in their
	// tone, fading out over 4 s (CSS); its animationend calls done. The same box as the screen (CSS,
	// the SVG keeps 3:2 inside it), pointer-events none: pictures only, never input.
	import type { ShownMark } from './api.ts';
	import { inkOf } from './tones.svelte.ts';

	let { marks, done }: { marks: ShownMark[]; done: (key: number) => void } = $props();

	const X = 240,
		Y = 160; // the GBA screen
	const line = (m: ShownMark) => m.points.map(([x, y]) => `${x * X},${y * Y}`).join(' ');
</script>

<svg class="help-marks" viewBox="0 0 {X} {Y}" aria-hidden="true">
	{#each marks as m (m.key)}
		{@const [x, y] = m.points[m.points.length - 1]}
		{@const left = x > 0.7}
		{@const w = m.from.handle.length * 3.3 + 6}
		{@const tx = x * X + (left ? -6 - w : 6)}
		{@const ty = y * Y + (y < 0.1 ? 4 : -13)}
		<g class="mark" data-side={m.from.side} style:color={inkOf(m.from)} onanimationend={(e) => e.target === e.currentTarget && done(m.key)}>
			{#if m.kind === 'tap'}
				<circle class="ring" cx={x * X} cy={y * Y} r="11" />
				<circle class="dot" cx={x * X} cy={y * Y} r="3" />
			{:else}
				<polyline class="under" points={line(m)} />
				<polyline class="stroke" points={line(m)} />
			{/if}
			<!-- The helper's name: a small tag in their tone where the mark ends. -->
			<rect class="tag" x={tx} y={ty} width={w} height="9" rx="4.5" />
			<text x={tx + w / 2} y={ty + 6.4} text-anchor="middle">{m.from.handle}</text>
		</g>
	{/each}
</svg>

<style>
	.help-marks {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
		overflow: visible;
	}
	.mark {
		color: var(--accent-tint);
		animation: help-fade 4s linear forwards;
	}
	@keyframes help-fade {
		0%,
		55% {
			opacity: 1;
		}
		100% {
			opacity: 0;
		}
	}
	.ring {
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-opacity: 0.7;
		filter: drop-shadow(0 0 1px rgb(0 0 0 / 0.5));
		transform-box: fill-box;
		transform-origin: center;
		animation: help-ring 1s ease-out 3 forwards;
	}
	@keyframes help-ring {
		from {
			transform: scale(0.25);
			opacity: 1;
		}
		to {
			transform: scale(1.5);
			opacity: 0;
		}
	}
	.dot {
		fill: currentColor;
		fill-opacity: 0.8;
		stroke: rgb(0 0 0 / 0.4);
		stroke-width: 1;
	}
	.under,
	.stroke {
		fill: none;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.under {
		stroke: rgb(0 0 0 / 0.2);
		stroke-width: 4.5;
	}
	/* Translucent: the game stays readable under a mark. */
	.stroke {
		stroke: currentColor;
		stroke-opacity: 0.55;
		stroke-width: 2.5;
	}
	.tag {
		fill: currentColor;
		fill-opacity: 0.8;
	}
	text {
		font: 700 5.5px var(--font-body);
		fill: rgb(0 0 0 / 0.8);
	}
	@media (prefers-reduced-motion: reduce) {
		.ring {
			animation: none;
		}
	}
</style>
