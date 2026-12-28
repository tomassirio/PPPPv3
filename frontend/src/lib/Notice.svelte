<script lang="ts">
	// One notice (2026-12-28-notices-design.md): a slim slanted slab with the side's colour under it, the
	// host's face with a little icon of what it is about, the news, and a ring that counts its seconds down and puts it away when pressed. A finger
	// swipes it away, sideways or up. With a deadline (until) nothing holds the count; else the mouse, a
	// finger, focus or being out of sight does. No typing and no voice: it must not ask for attention.
	import type { Snippet } from 'svelte';
	import { countdown, endsAt } from './alerts.ts';
	import { effects } from './calm.svelte.ts';
	import type { HostLine } from './hostline.ts';
	import { icons } from './icons.ts';
	import { swipe } from './swipe.ts';
	import HostPortrait from './HostPortrait.svelte';

	let {
		icon,
		line,
		small = '',
		secs,
		until,
		bare = false,
		href,
		action = '',
		actions,
		ongone
	}: {
		icon: keyof typeof icons;
		line: HostLine;
		small?: string;
		secs: number;
		until?: string;
		/** The icon alone, no face: the answer to what you just did. */
		bare?: boolean;
		href?: string | null;
		action?: string;
		actions?: Snippet;
		/** Its time ran out, or it was put away. */
		ongone: () => void;
	} = $props();

	let el: HTMLElement | undefined = $state();
	// svelte-ignore state_referenced_locally
	const end = until ? endsAt(until, secs, Date.now()) : undefined;
	// svelte-ignore state_referenced_locally
	const total = Math.max(1, countdown(secs, { end, now: Date.now(), held: true }));
	let left = $state(total);
	let running = $state(false); // the ring glides to where the next second ends
	const held = () =>
		document.hidden || !el?.checkVisibility() || el.matches(':active, :focus-within') || (matchMedia('(hover: hover)').matches && el.matches(':hover'));
	$effect(() => {
		running = true;
		const t = setInterval(() => {
			left = countdown(left, { end, now: Date.now(), held: held() });
			if (left > 0) return;
			clearInterval(t);
			ongone();
		}, 1000);
		return () => clearInterval(t);
	});
	const arc = $derived((running && !effects.calm ? left - 1 : left) / total);
</script>

{#snippet words()}
	{#if line.chip}<span class="kind">{line.chip}</span>{/if}
	<span class="text"><b>{line.text}</b>{#if small}{' '}<span class="small" class:quote={small.startsWith('“')}>{small}</span>{/if}</span>
{/snippet}

<div class="notice" class:bare data-host={line.host} bind:this={el} {@attach swipe(() => ongone(), () => effects.calm)}>
	<div class="slab">
		<span class="who">
			{#if !bare}<span class="face"><HostPortrait host={line.host} mood={line.mood} speaking={false} /></span>{/if}
			<span class="icon"><svg viewBox="0 0 24 24" aria-hidden="true"><path d={icons[icon]} /></svg></span>
		</span>
		{#if href}
			<a class="body" {href} onclick={() => ongone()}>{@render words()}</a>
			{#if action}<a class="go" {href} tabindex="-1" aria-hidden="true" onclick={() => ongone()}>{action}</a>{/if}
		{:else}
			<div class="body">{@render words()}</div>
		{/if}
		{#if actions}<div class="acts">{@render actions()}</div>{/if}
		<button type="button" class="ring" aria-label="Dismiss" onclick={() => ongone()}>
			<svg viewBox="0 0 32 32" aria-hidden="true">
				<circle cx="16" cy="16" r="13.5" />
				<circle class="arc" cx="16" cy="16" r="13.5" pathLength="1" stroke-dasharray="{arc} 1" />
				<path d="M11.5 11.5l9 9M20.5 11.5l-9 9" />
			</svg>
			<span class="secs" aria-hidden="true">{left}</span>
		</button>
	</div>
</div>

<style>
	.notice {
		--ink: var(--cream);
		--ground: var(--black);
		--host-c: var(--magma);
		--host-tint: #ff957a;
		--cut: 9px;
		--slant: polygon(var(--cut) 0, 100% 0, calc(100% - var(--cut)) 100%, 0 100%);
		box-sizing: border-box;
		padding-bottom: 3px; /* the side's colour, a torn edge under the slab */
		background: var(--host-c);
		clip-path: var(--slant);
		pointer-events: auto;
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
		animation: come 200ms cubic-bezier(0.32, 0.02, 0.12, 1);
	}
	.notice[data-host='reef'] {
		--host-c: var(--aqua);
		--host-tint: #82d4ff;
	}
	:global(:root[data-theme='light']) .notice {
		--ink: var(--black);
		--ground: var(--cream);
		--host-tint: #b83a1d;
	}
	:global(:root[data-theme='light']) .notice[data-host='reef'] {
		--host-tint: #0f6ea3;
	}
	.slab {
		display: flex;
		align-items: center;
		gap: 10px;
		box-sizing: border-box;
		min-height: 54px;
		padding: 4px 6px 4px 16px;
		background: var(--ground);
		color: var(--ink);
		clip-path: polygon(var(--cut) 0, 100% 0, calc(100% - var(--cut)) 100%, 1px 100%);
	}
	.who {
		position: relative;
		flex: none;
		align-self: flex-end;
		margin-bottom: -4px; /* the face stands on the slab's edge */
	}
	.face {
		display: block;
		width: 44px;
		height: 44px;
	}
	/* On the face's shoulder; with no face, a tile in its place. */
	.icon {
		position: absolute;
		right: -5px;
		bottom: 5px;
		display: grid;
		place-items: center;
		width: 19px;
		height: 19px;
		background: var(--host-c);
		color: var(--black);
		box-shadow: 0 0 0 2px var(--ground);
		transform: skewX(-9deg);
	}
	.icon svg {
		width: 13px;
		height: 13px;
		fill: none;
		stroke: currentColor;
		stroke-width: 2.6;
		stroke-linecap: round;
		stroke-linejoin: round;
		transform: skewX(9deg);
	}
	.bare .who {
		align-self: center;
		margin: 0;
	}
	.bare .icon {
		position: static;
		width: 26px;
		height: 26px;
		box-shadow: none;
	}
	.bare .icon svg {
		width: 17px;
		height: 17px;
		stroke-width: 2.2;
	}
	.body {
		flex: 1;
		min-width: 0;
		color: inherit;
		text-decoration: none;
	}
	.body:focus-visible {
		outline-offset: -2px; /* the slant would cut it */
	}
	.kind {
		display: block;
		font: 400 0.66rem / 1.3 var(--font-label);
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--host-tint);
	}
	.text {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		overflow: hidden;
		overflow-wrap: anywhere;
		font-size: 0.86rem;
		line-height: 1.3;
	}
	.small {
		opacity: 0.74;
	}
	.go {
		flex: none;
		font-size: 0.8rem;
		font-style: italic;
		font-weight: 800;
		color: var(--host-tint);
		text-decoration: none;
	}
	.notice:hover .go {
		text-decoration: underline;
	}
	.acts {
		flex: none;
		display: flex;
		gap: 5px;
	}
	.acts :global(button) {
		min-height: 36px;
		padding: 0 12px;
		border: 0;
		border-radius: 0;
		background: color-mix(in srgb, var(--ink) 16%, var(--ground));
		color: var(--ink);
		font-size: 0.8rem;
		font-style: italic;
		font-weight: 800;
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	.acts :global(button.primary) {
		background: var(--host-c);
		color: var(--black);
		box-shadow: none;
	}
	.acts :global(button:focus-visible) {
		outline-offset: -4px;
	}
	.ring {
		position: relative;
		flex: none;
		width: 40px;
		min-height: 44px;
		padding: 0;
		border: 0;
		background: none;
		color: inherit;
	}
	.ring:hover:not(:disabled) {
		background: none;
	}
	.ring:focus-visible {
		outline-offset: -4px;
	}
	.ring svg {
		width: 28px;
		height: 28px;
		fill: none;
		stroke: color-mix(in srgb, var(--ink) 22%, transparent);
		stroke-width: 3;
	}
	.ring .arc {
		stroke: var(--host-c);
		rotate: -90deg;
		transform-origin: center;
		transition: stroke-dasharray 1s linear;
	}
	.ring path {
		display: none;
		stroke: currentColor;
		stroke-linecap: round;
	}
	.secs {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		font: 700 0.72rem / 1 var(--font-num);
		font-variant-numeric: tabular-nums;
	}
	/* Under the mouse or focused, the count holds and the ring says what a press does. */
	.ring:focus-visible path {
		display: block;
	}
	.ring:focus-visible .secs {
		visibility: hidden;
	}
	@media (hover: hover) {
		.ring:hover path {
			display: block;
		}
		.ring:hover .secs {
			visibility: hidden;
		}
	}
	.bare .slab {
		min-height: 40px;
	}
	@keyframes come {
		from {
			opacity: 0;
			translate: 0 -8px;
		}
	}
	/* A phone: the news and no more, to fit in the top bar. */
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px), (pointer: coarse) and (max-width: 1024px) {
		.slab,
		.bare .slab {
			gap: 6px;
			height: 43px;
			min-height: 0;
			padding: 0 2px 0 12px;
		}
		.who {
			margin-bottom: 0;
		}
		.face {
			width: 34px;
			height: 34px;
		}
		.icon {
			right: -3px;
			bottom: 2px;
			width: 16px;
			height: 16px;
		}
		.icon svg {
			width: 11px;
			height: 11px;
		}
		.kind,
		.go,
		.small:not(.quote) {
			display: none;
		}
		.text {
			-webkit-line-clamp: 2;
			line-clamp: 2;
			font-size: 0.78rem;
			line-height: 1.2;
		}
		.acts :global(button) {
			min-height: 38px;
			padding: 0 10px;
			font-size: 0.75rem;
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.slab,
		.bare .slab {
			height: 32px;
		}
		.face {
			width: 28px;
			height: 28px;
		}
		.bare .icon {
			width: 22px;
			height: 22px;
		}
		.text {
			-webkit-line-clamp: 1;
			line-clamp: 1;
		}
		.ring {
			min-height: 32px;
		}
		.ring svg {
			width: 26px;
			height: 26px;
		}
		.acts :global(button) {
			min-height: 28px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.notice {
			animation: none;
		}
		.ring .arc {
			transition: none;
		}
	}
</style>
