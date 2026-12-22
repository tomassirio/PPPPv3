<script lang="ts">
	// A Pokémon's health bar and status tag, in its card (a party's li, the foe card; positioned). What
	// changes moves: the bar runs down with a pale trail behind it, a hit shakes the card, a heal, a level
	// or a new status flashes it, a faint drops the sprite, a critical hit bursts over it (live.foe.crit).
	import { untrack } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';
	import { live } from './live.svelte.ts';
	import { ailment, happened, hpClass, hpPct, type Vitals } from './party.ts';

	let { mon }: { mon: Vitals } = $props();

	// The card that shakes: a party's own, the whole panel the foe is in, else the foe's window.
	const shaken = (el: HTMLElement) => el.closest('li') ?? el.closest('.fp') ?? el.closest('.foe');

	const pct = $derived(hpPct(mon));
	const tag = $derived(ailment(mon));
	let flash: HTMLElement | undefined = $state();
	let was: Vitals | undefined;

	$effect(() => {
		const what = was && happened(was, mon);
		was = mon;
		if (!what || !flash || prefersReducedMotion.current) return;
		flash.dataset.what = what;
		flash.animate({ opacity: [0, 0.55, 0] }, { duration: what === 'hit' ? 420 : 900, easing: 'ease-out' });
		if (what === 'hit' || tag === 'FNT') shaken(flash)?.animate({ translate: ['0', '-5px', '5px', '-3px', '2px', '0'] }, 380);
	});

	const crits = $derived(live.foe?.crit && live.foe.crit.personality === mon.personality ? live.foe.crit.n : 0);
	let counted = untrack(() => crits); // a tab opened after it does not play it
	let burst = $state(0);
	$effect(() => {
		if (crits > counted) untrack(() => burst++);
		counted = crits;
	});
	const slam = (el: HTMLElement) => {
		if (!prefersReducedMotion.current)
			shaken(el)?.animate({ translate: ['0', '-9px 3px', '8px -4px', '-7px -2px', '5px 3px', '-2px', '0'], scale: ['1', '1.03', '1', '1.015', '1'] }, 560);
	};
</script>

<i class="flash st-{tag}" class:out={tag === 'FNT'} bind:this={flash} aria-hidden="true"></i>
{#if burst}{#key burst}<span class="crit" role="status" onanimationend={(e) => e.target === e.currentTarget && (burst = 0)} {@attach slam}><i></i><b>Critical!</b></span>{/key}{/if}
{#if tag}{#key tag}<span class="tag st-{tag}">{tag}</span>{/key}{/if}
<span class="hp" role="img" aria-label="HP {pct}%"><span class="trail" style:width="{pct}%"></span><span class={hpClass(mon)} style:width="{pct}%"></span></span>

<style>
	.st-PSN {
		--st: #a259d9;
	}
	.st-PAR {
		--st: #d9a514;
	}
	.st-BRN {
		--st: #e0562b;
	}
	.st-FRZ {
		--st: #3aa5d8;
	}
	.st-SLP {
		--st: #7d8a93;
	}
	.st-FNT {
		--st: #c33a3a;
	}
	.flash {
		position: absolute;
		inset: 0;
		z-index: 1;
		border-radius: inherit;
		opacity: 0;
		filter: opacity(var(--flash, 1)); /* softer on a big card */
		pointer-events: none;
		background: var(--st, var(--gold));
	}
	.flash:global([data-what='hit']) {
		background: var(--hp-low);
	}
	.flash:global([data-what='heal']) {
		background: var(--hp-ok);
	}
	.flash:global([data-what='level']) {
		background: var(--gold);
	}
	.tag {
		position: absolute;
		left: var(--tag-left, 6px);
		top: var(--tag-top, auto);
		bottom: var(--tag-bottom, 5px);
		translate: var(--tag-shift, 0);
		z-index: 2;
		padding: 1px 5px;
		border-radius: 5px;
		background: var(--st);
		color: #fff;
		font-size: var(--tag-size, 0.62rem);
		font-weight: 800;
		line-height: 1.3;
		letter-spacing: 0.03em;
		animation: pop 0.4s cubic-bezier(0.3, 1.6, 0.5, 1);
	}
	/* A critical hit: a white flash, a jagged star and the word stamped over the card. */
	.crit {
		position: absolute;
		inset: 0;
		z-index: 3;
		display: grid;
		place-items: center;
		overflow: var(--crit-over, hidden);
		border-radius: inherit;
		pointer-events: none;
		animation: crit 1.35s both;
	}
	:global(li:has(.crit)) {
		z-index: 4; /* over its neighbours */
	}
	.crit > * {
		grid-area: 1 / 1;
	}
	.crit i {
		width: var(--star, 150px);
		aspect-ratio: 1.7;
		background: linear-gradient(#ffd84a, #ff6a2b);
		clip-path: polygon(50% 0, 58% 24%, 77% 7%, 74% 31%, 100% 27%, 82% 48%, 100% 66%, 75% 66%, 80% 94%, 59% 75%, 48% 100%, 41% 76%, 19% 93%, 25% 66%, 0 69%, 18% 49%, 1% 28%, 27% 32%, 23% 7%, 42% 24%);
		animation: star 1.35s cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}
	.crit b {
		color: #fff;
		font-size: var(--crit, 0.95rem);
		font-weight: 900;
		font-style: italic;
		letter-spacing: 0.01em;
		text-transform: uppercase;
		-webkit-text-stroke: 0.28em #5c1208;
		paint-order: stroke fill;
		animation: stamp 0.34s 0.06s cubic-bezier(0.2, 1.3, 0.4, 1) both;
	}
	@keyframes crit {
		0% {
			background: rgb(255 255 255 / 0.9);
		}
		22% {
			background: rgb(255 90 40 / 0.3);
		}
		75% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			background: transparent;
		}
	}
	@keyframes fade {
		0%,
		75% {
			opacity: 1;
		}
		100% {
			opacity: 0;
		}
	}
	@keyframes star {
		0% {
			transform: scale(0) rotate(-40deg);
		}
		30%,
		100% {
			transform: scale(1) rotate(-5deg);
		}
	}
	@keyframes stamp {
		from {
			opacity: 0;
			transform: scale(2.8) rotate(-16deg);
		}
		to {
			transform: rotate(-5deg);
		}
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: scale(0.3);
		}
	}
	.hp {
		position: relative;
		display: block;
		height: var(--hp-h, 4px);
		border-radius: 999px;
		overflow: hidden;
		background: var(--bg);
	}
	.hp span {
		position: absolute;
		inset: 0 auto 0 0;
		border-radius: inherit;
		transition:
			width 0.6s cubic-bezier(0.22, 1, 0.36, 1),
			background-color 0.4s;
	}
	.hp .trail {
		background: color-mix(in srgb, var(--text) 75%, transparent);
		transition: width 0.7s ease-in 0.35s;
	}
	.hp .ok {
		background: var(--hp-ok);
	}
	.hp .mid {
		background: var(--hp-mid);
	}
	.hp .low {
		background: var(--hp-low);
	}
	:global(:is(li:has(.flash) > img, .foe:has(.flash) .sprite img)) {
		transition:
			filter 0.5s,
			opacity 0.5s,
			transform 0.5s cubic-bezier(0.5, 0, 0.75, 0);
	}
	:global(:is(li:has(.flash.out) > img, .foe:has(.flash.out) .sprite img)) {
		filter: grayscale(1);
		opacity: 0.45;
		transform: translateY(6px);
	}
	@media (prefers-reduced-motion: reduce) {
		/* It shows, still, and fades. */
		.crit {
			animation-name: fade;
		}
		.crit :is(i, b) {
			animation: none;
			transform: rotate(-5deg);
		}
		.hp span,
		.hp .trail,
		:global(:is(li:has(.flash) > img, .foe:has(.flash) .sprite img)) {
			transition: none;
		}
		.tag {
			animation: none;
		}
	}
</style>
