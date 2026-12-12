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
		{@const [x, y] = m.points[0]}
		{@const left = x > 0.7}
		<g class="mark" data-side={m.from.side} style:color={inkOf(m.from)} onanimationend={(e) => e.target === e.currentTarget && done(m.key)}>
			{#if m.kind === 'tap'}
				<circle class="ring" cx={x * X} cy={y * Y} r="11" />
				<circle class="dot" cx={x * X} cy={y * Y} r="3" />
			{:else}
				<polyline class="under" points={line(m)} />
				<polyline class="stroke" points={line(m)} />
			{/if}
			<text x={x * X + (left ? -9 : 9)} y={y * Y + (y < 0.12 ? 15 : -8)} text-anchor={left ? 'end' : 'start'}>{m.from.handle}</text>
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
		stroke-width: 2.5;
		filter: drop-shadow(0 0 1px rgb(0 0 0 / 0.9));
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
		stroke: rgb(0 0 0 / 0.8);
		stroke-width: 1;
	}
	.under,
	.stroke {
		fill: none;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.under {
		stroke: rgb(0 0 0 / 0.7);
		stroke-width: 5.5;
	}
	.stroke {
		stroke: currentColor;
		stroke-width: 3;
	}
	text {
		font: 700 9px var(--font-body);
		fill: currentColor;
		stroke: rgb(0 0 0 / 0.85);
		stroke-width: 2.5px;
		stroke-linejoin: round;
		paint-order: stroke;
	}
	@media (prefers-reduced-motion: reduce) {
		.ring {
			animation: none;
		}
	}
</style>
