<script lang="ts">
	// The box over the bottom of the screen (at most a quarter of it, then it scrolls) while you stand free on a tile with something on it
	// (social spec, "The box"): one entry per thing, each its own component passed as children (notes;
	// stains in social plan 5). The game keeps its keys until R moves focus in: then the d-pad walks
	// every enabled button inside, in page order, A presses it, B or R give the keys back. Mouse and
	// touch press the buttons directly, without taking focus from the game.
	import type { Snippet } from 'svelte';
	import type { Button } from '#lib/input.ts';

	let { focused = $bindable(false), children }: { focused: boolean; children: Snippet } = $props();
	let box: HTMLElement;
	let at = $state(0);

	const buttons = () => [...box.querySelectorAll<HTMLButtonElement>('button:not(:disabled)')];

	/** A game button while focused (the page routes them here). */
	export function button(b: Button) {
		const bs = buttons();
		if (b === 'up' || b === 'left') at = Math.max(0, at - 1);
		else if (b === 'down' || b === 'right') at = Math.min(bs.length - 1, at + 1);
		else if (b === 'a') bs[at]?.click();
		else if (b === 'b' || b === 'r') focused = false;
	}

	// The cursor: a class on the chosen button, set again whenever focus or the choice moves.
	$effect(() => {
		const bs = buttons();
		if (at >= bs.length) at = Math.max(0, bs.length - 1);
		bs.forEach((el, i) => el.classList.toggle('cursor', focused && i === at));
	});
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<section class="box" class:focused bind:this={box} aria-label="On this spot" onmousedown={(e) => e.preventDefault()}>
	{@render children()}
	<p class="hint">{focused ? 'B: back to game' : 'R: choose'}</p>
</section>

<style>
	.box {
		--px: calc(100cqw / 240);
		position: absolute;
		left: 6px;
		right: 6px;
		bottom: 6px;
		z-index: 5;
		max-height: 30%;
		box-sizing: border-box;
		overflow-y: auto;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
		padding: 7px 10px 6px;
		border: 1px solid var(--border-strong);
		border-radius: 9px;
		background: color-mix(in srgb, var(--rail) 90%, transparent);
		backdrop-filter: blur(8px);
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.65);
		color: var(--text);
		font-size: max(11px, calc(5.2 * var(--px)));
		line-height: 1.35;
	}
	.box.focused {
		border-color: var(--accent);
		box-shadow:
			0 0 0 1px color-mix(in srgb, var(--accent) 45%, transparent),
			0 8px 24px rgba(0, 0, 0, 0.72);
	}
	.box :global(.entry + .entry) {
		margin-top: 6px;
		padding-top: 6px;
		border-top: 1px solid var(--rule);
	}
	.box :global(button) {
		min-height: 26px;
		padding: 2px 8px;
		border: 1px solid var(--border);
		border-radius: 6px;
		background: var(--surface);
		color: var(--text);
		font-size: 0.9em;
		font-weight: 600;
		cursor: pointer;
		transition:
			background 100ms ease,
			border-color 100ms ease,
			color 100ms ease;
	}
	.box :global(button:hover:not(:disabled)) {
		background: var(--raised);
		border-color: var(--border-strong);
	}
	.box :global(button.cursor) {
		background: var(--accent);
		border-color: var(--accent-tint);
		color: var(--accent-ink);
		outline: none;
	}
	.box :global(button.danger) {
		color: var(--muted);
	}
	.box :global(button.danger:hover:not(:disabled)) {
		color: var(--alert);
		border-color: color-mix(in srgb, var(--alert) 50%, transparent);
		background: color-mix(in srgb, var(--alert) 12%, var(--surface));
	}
	.hint {
		margin: 4px 0 0;
		font-family: var(--font-label);
		font-size: 0.72em;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		text-align: right;
		color: var(--muted);
	}
	.box.focused .hint {
		color: var(--accent-tint);
	}
</style>
