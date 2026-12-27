<script lang="ts">
	// One of /play's side panels (spec 2026-12-22-play-panels): it folds to a 44px bar that says its
	// summary; its place and size come from PlaySide's CSS. sweep: each new number sends a wave of ink
	// across it (Ink).
	import type { Snippet } from 'svelte';
	import { fold, folds, type PanelId } from './folds.svelte.ts';
	import Ink from './Ink.svelte';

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
	<Ink {sweep} {back} mark={shut ? undefined : mark} />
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
		border-radius: 0;
		background: var(--panel);
		border: 2px solid var(--black);
		border-top: 4px solid var(--tint, var(--accent));
		transition:
			top 0.36s var(--slide),
			left 0.36s var(--slide),
			width 0.36s var(--slide),
			height 0.36s var(--slide),
			--tint 0.5s;
		--slide: cubic-bezier(0.22, 1, 0.36, 1);
	}
	:global(:root[data-frame]) .fp {
		border-top-width: 0;
	}
	.tinted {
		background: linear-gradient(180deg, color-mix(in srgb, var(--tint) 16%, var(--panel)), var(--panel) 9rem);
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
		border-radius: 0;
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
		font-family: var(--poster);
		font-weight: 400;
		font-size: 0.92rem;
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
	@media (prefers-reduced-motion: reduce) {
		.fp,
		.fp .body,
		.fold svg {
			transition: none;
		}
		.shut .sum {
			animation: none;
		}
	}
</style>
