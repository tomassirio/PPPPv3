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
<section class="box win" class:focused bind:this={box} aria-label="On this spot" onmousedown={(e) => e.preventDefault()}>
	{@render children()}
	<p class="hint">{focused ? 'B: back to the game' : 'R: choose'}</p>
</section>

<style>
	.box {
		--px: calc(100cqw / 240);
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		max-height: 25%;
		box-sizing: border-box;
		overflow-y: auto;
		padding: 4px 8px;
		border: 2px solid #404858;
		border-radius: 4px;
		background: #f8f8f8;
		color: #202020;
		font-size: max(11px, calc(7 * var(--px)));
		line-height: 1.3;
	}
	.box :global(.entry + .entry) {
		margin-top: 4px;
		padding-top: 4px;
		border-top: 1px solid #d0d0d0;
	}
	.box :global(button) {
		padding: 0 6px;
		border: 1px solid #303030;
		border-radius: 4px;
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}
	.box :global(button.cursor) {
		background: #f8e8a8;
		outline: 2px solid #303030;
	}
	.hint {
		margin: 2px 0 0;
		font-family: var(--font-label);
		font-size: 0.8em;
		text-align: right;
		opacity: 0.7;
	}
</style>
