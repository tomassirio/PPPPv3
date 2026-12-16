<script lang="ts">
	// The box over the bottom of the screen (at most a quarter of it, then it scrolls) while you stand free on a tile with something on it
	// (social spec, "The box"): one entry per thing, each its own component passed as children (notes;
	// stains in social plan 5). The game keeps its keys until R moves focus in: then the d-pad walks
	// every enabled button inside, in page order, A presses it, B or R give the keys back. Mouse and
	// touch press the buttons directly, without taking focus from the game.
	import type { Snippet } from 'svelte';
	import type { Button } from '#lib/input.ts';

	// resting: hidden for now (a stain's replay plays first, souls-marks spec), keeping focus and cursor.
	let { focused = $bindable(false), resting = false, children }: { focused: boolean; resting?: boolean; children: Snippet } = $props();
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
<section class="box" class:focused class:resting bind:this={box} aria-label="On this spot" onmousedown={(e) => e.preventDefault()}>
	<span class="rule" aria-hidden="true"></span>
	{@render children()}
	<p class="hint">{focused ? 'B: back to game' : 'R: choose'}</p>
</section>

<style>
	/* A caption, not a card (souls-marks spec): a band across the bottom of the screen on a dark
	   gradient, centred serif text under a thin ornamental rule, text buttons. */
	.box {
		--px: calc(100cqw / 240);
		--serif: 'Iowan Old Style', 'Palatino Linotype', Palatino, 'Book Antiqua', Georgia, serif;
		--ink: #efe6d2;
		--ink-dim: #a99f8c;
		--gold: #e8b65c;
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		z-index: 5;
		max-height: 45%;
		box-sizing: border-box;
		overflow-y: auto;
		scrollbar-width: none;
		padding: max(14px, calc(9 * var(--px))) 12px max(5px, calc(3 * var(--px)));
		border-radius: 0 0 4px 4px;
		background: linear-gradient(to top, rgb(6 4 3 / 0.92), rgb(6 4 3 / 0.78) 55%, rgb(6 4 3 / 0.35) 85%, transparent);
		color: var(--ink);
		font-size: max(11px, calc(5.2 * var(--px)));
		line-height: 1.3;
		text-align: center;
		animation: caption 250ms ease-out both;
	}
	.box.resting {
		visibility: hidden;
		animation: none;
	}
	@keyframes caption {
		from {
			opacity: 0;
			transform: translateY(3px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.box {
			animation: none;
		}
	}
	/* A hairline fading out at both ends, a small diamond in the middle. */
	.rule {
		position: relative;
		display: block;
		width: min(70%, 320px);
		height: 7px;
		margin: 0 auto 3px;
		background: linear-gradient(to right, transparent, color-mix(in srgb, var(--gold) 70%, transparent) 30% 70%, transparent) center / 100% 1px no-repeat;
		opacity: 0.7;
	}
	.rule::after {
		content: '';
		position: absolute;
		left: 50%;
		top: 50%;
		width: 5px;
		height: 5px;
		translate: -50% -50%;
		rotate: 45deg;
		border: 1px solid var(--gold);
		background: rgb(6 4 3);
	}
	.box.focused .rule {
		opacity: 1;
		filter: drop-shadow(0 0 3px var(--gold));
	}
	.box :global(.serif) {
		margin: 0;
		font-family: var(--serif);
		font-size: 1.32em;
		font-weight: 400;
		letter-spacing: 0.01em;
		line-height: 1.2;
		color: var(--ink);
		text-shadow:
			0 0 10px rgb(0 0 0 / 0.9),
			0 1px 1px rgb(0 0 0 / 0.9);
	}
	.box :global(.meta) {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		align-items: baseline;
		gap: 2px 12px;
		margin: 2px 0 0;
		font-family: var(--serif);
		font-variant: small-caps;
		letter-spacing: 0.06em;
		color: var(--ink-dim);
	}
	.box :global(.entry + .entry) {
		margin-top: 6px;
		padding-top: 6px;
		border-top: 1px solid rgb(232 182 92 / 0.18);
	}
	.box :global(button) {
		min-height: 24px;
		padding: 0 4px;
		border: 0;
		background: none;
		color: var(--ink);
		font-family: var(--serif);
		font-size: 1em;
		font-variant: small-caps;
		letter-spacing: 0.08em;
		cursor: pointer;
		transition:
			color 100ms ease,
			text-shadow 100ms ease;
	}
	.box :global(button:disabled) {
		cursor: default;
	}
	.box :global(button:hover:not(:disabled)),
	.box :global(button.cursor) {
		color: var(--gold);
		text-shadow: 0 0 8px rgb(232 182 92 / 0.6);
		outline: none;
	}
	.box :global(button.cursor)::before {
		content: '◆ ';
		font-size: 0.7em;
		vertical-align: 0.15em;
	}
	.box :global(button:focus-visible) {
		outline: 1px solid var(--gold);
		outline-offset: 1px;
	}
	.box :global(button.danger) {
		color: var(--ink-dim);
	}
	.box :global(button.danger:hover:not(:disabled)) {
		color: #ff7a86;
		text-shadow: 0 0 8px rgb(255 80 96 / 0.5);
	}
	.hint {
		position: absolute;
		right: 8px;
		bottom: max(4px, calc(2.5 * var(--px)));
		margin: 0;
		font-family: var(--font-label);
		font-size: 0.62em;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: rgb(169 159 140 / 0.8);
		text-shadow: 0 1px 2px rgb(0 0 0 / 0.9);
	}
	/* No R key on a touch screen: the buttons are tapped. */
	@media (pointer: coarse) {
		.hint {
			display: none;
		}
		.box :global(button) {
			min-height: 36px;
			padding: 4px 8px;
		}
	}
	.box.focused .hint {
		color: var(--gold);
	}
</style>
