<script module lang="ts">
	export const INK_COVERS = 400;
</script>

<script lang="ts">
	// One of /play's side panels (spec 2026-12-22-play-panels): it folds to a 44px bar that says its
	// summary; its place and size come from PlaySide's CSS. sweep: each new number sends a wave of ink in
	// the tint's colour across it (back: from the right), with the mark on it (the dynamic panel changed
	// its kind). The wave covers all of it from INK_COVERS ms on, for about 80 ms.
	import type { Snippet } from 'svelte';
	import { fold, folds, type PanelId } from './folds.svelte.ts';

	let {
		id,
		label,
		summary,
		children,
		tint,
		sweep = 0,
		back = false,
		mark
	}: { id: PanelId; label: string; summary: Snippet; children: Snippet; tint?: string; sweep?: number; back?: boolean; mark?: Snippet } = $props();

	const shut = $derived(!!folds[id]);
</script>

<section class="framed fp {id}-panel" class:shut class:tinted={!!mark} aria-label={label} style:--tint={tint}>
	<button type="button" class="fold" aria-expanded={!shut} aria-label={shut ? undefined : `Fold ${label}`} title={shut ? `Open ${label}` : `Fold ${label}`} onclick={() => fold(id, !shut)}>
		<span class="sum" aria-hidden={!shut}>{@render summary()}</span>
		<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 15l6-6 6 6" /></svg>
	</button>
	<div class="body" inert={shut}>{@render children()}</div>
	{#if sweep}
		{#key sweep}
			<div class="ink" class:back aria-hidden="true">
				{#each ['pale', 'deep', 'full'] as layer (layer)}
					<svg class={layer} viewBox="0 0 200 100" preserveAspectRatio="none"><path d="M20 0C8 16 34 30 20 49S6 82 22 100H182C196 84 168 70 184 50S170 18 186 0Z" /></svg>
				{/each}
				{#if mark}<span class="mark">{@render mark()}</span>{/if}
			</div>
		{/key}
	{/if}
</section>

<style>
	/* Typed, so the panel's colour fades to the next. */
	@property --tint {
		syntax: '<color>';
		inherits: true;
		initial-value: transparent;
	}
	.fp {
		position: absolute;
		box-sizing: border-box;
		overflow: hidden;
		isolation: isolate;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		transition:
			top 0.36s var(--slide),
			left 0.36s var(--slide),
			width 0.36s var(--slide),
			height 0.36s var(--slide),
			--tint 0.5s;
		--slide: cubic-bezier(0.22, 1, 0.36, 1);
	}
	.tinted {
		background: linear-gradient(180deg, color-mix(in srgb, var(--tint) 24%, var(--panel)), var(--panel) 11rem);
	}
	.body {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		overflow: hidden auto; /* what the ink pushes out sideways is no reason to scroll */
		transition: opacity 0.2s;
	}
	/* Inside the drawing of a picked window frame. */
	:global(:root[data-frame]) .fp:not(.shut) .body {
		inset: 0 9px;
	}
	:global(:root[data-frame]) .fp:not(.shut) .fold {
		top: 10px;
		right: 10px;
	}
	.shut .body {
		opacity: 0;
		visibility: hidden;
		transition:
			opacity 0.15s,
			visibility 0s 0.15s;
	}
	/* Open: the arrow in the corner. Folded: the whole bar. */
	.fold {
		position: absolute;
		z-index: 2;
		top: 6px;
		right: 6px;
		width: 32px;
		height: 32px;
		min-height: 32px;
		padding: 0;
		border: 0;
		border-radius: 8px;
		background: none;
		color: var(--muted);
	}
	.fold svg {
		flex: none;
		transition: transform 0.3s;
	}
	.shut .fold {
		inset: 0;
		width: 100%;
		height: 100%;
		padding: 0 13px;
		gap: 10px;
		border-radius: 0;
		font-size: 0.85rem;
		font-weight: 400;
	}
	.fold:active:not(:disabled) {
		transform: none;
	}
	.shut .fold:focus-visible {
		outline-offset: -3px;
		border-radius: 13px;
	}
	.shut .fold svg {
		transform: rotate(180deg);
	}
	.sum {
		display: none;
	}
	.shut .sum {
		flex: 1;
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 10px;
		white-space: nowrap;
		color: var(--text-2);
		animation: show 0.25s 0.1s backwards;
	}
	.sum :global(b) {
		flex: none;
		color: var(--text);
	}
	.sum :global(.cut) {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	@keyframes show {
		from {
			opacity: 0;
		}
	}
	/* Three sheets with wavy edges, one behind the other coming in and going out; the last one covers. */
	.ink {
		position: absolute;
		inset: 0;
		z-index: 3;
		pointer-events: none;
		overflow: hidden;
	}
	.ink.back {
		transform: scaleX(-1);
	}
	.ink svg {
		position: absolute;
		top: -2%;
		left: -50%;
		width: 200%;
		height: 104%;
		fill: var(--tint);
		transform: translateX(-100%);
		animation: wave 620ms 90ms;
	}
	.ink .pale {
		fill: color-mix(in srgb, var(--tint) 55%, #fff);
		animation-duration: 800ms;
		animation-delay: 0ms;
	}
	.ink .deep {
		fill: color-mix(in srgb, var(--tint) 65%, #000);
		animation-duration: 710ms;
		animation-delay: 45ms;
	}
	@keyframes wave {
		0% {
			transform: translateX(-100%);
			animation-timing-function: cubic-bezier(0.3, 0.6, 0.25, 1);
		}
		46%,
		60% {
			transform: translateX(0);
			animation-timing-function: cubic-bezier(0.65, 0, 0.75, 0.4);
		}
		100% {
			transform: translateX(100%);
		}
	}
	.mark {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		color: #fff;
		opacity: 0;
		animation: mark 420ms 210ms;
	}
	.back .mark {
		scale: -1 1; /* the wave is mirrored, its mark is not */
	}
	.shut .mark {
		display: none;
	}
	@keyframes mark {
		0% {
			opacity: 0;
			transform: scale(0.4) rotate(-25deg);
			animation-timing-function: cubic-bezier(0.3, 1.5, 0.5, 1);
		}
		45%,
		60% {
			opacity: 1;
			transform: none;
		}
		100% {
			opacity: 0;
			transform: translateX(60px) scale(0.9);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fp,
		.fp .body,
		.fold svg {
			transition: none;
		}
		.shut .sum {
			animation: none;
		}
		.ink {
			display: none;
		}
	}
</style>
