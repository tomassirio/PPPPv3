<script lang="ts">
	// The Nuzlocke rules told by Cinder and Reef (rulestalk.ts nuzlockeChapters): a picture for each, moving with its
	// lines, and all of them on one board at the end. Sprites come off a cartridge, by the brain.
	import { dexShadow, dexSprite, noteItemIcon, spriteSheet, type Game, type Side } from '#lib/api.ts';
	import { ratesOf } from '#lib/nuzlocke.ts';
	import RulesLesson from '#lib/RulesLesson.svelte';
	import { nuzlockeChapters } from '#lib/rulestalk.ts';

	let { side, game, onclose }: { side: Side; game: Game; onclose: () => void } = $props();

	const on = ratesOf('nuzlocke');
	const after = ratesOf('', 'nuzlocke');
	const all: [item: string, title: string, text: string][] = [
		['Spell Tag', 'Fainted is gone', 'Straight to the Graveyard'],
		['Ultra Ball', 'One per area', 'The first wild Pokémon only'],
		['Poké Ball', 'Poké Balls first', 'No area is spent before them'],
		['Repeat Ball', 'Dupes don’t count', 'Skip families you caught'],
		['Star Piece', 'Shinies are free', 'Always yours'],
		['Root Fossil', 'Gifts are free', 'Starters, fossils, legendaries'],
		['Soothe Bell', 'Name them all', 'Every catch and gift'],
		['Escape Rope', 'Party wiped', '6 from the PC, or game over'],
		['HM01', 'Mr. Slave (HM Ditto)', 'PC Box 1: HMs, no EXP, no death'],
		['Master Ball', 'Beat the Champion', `Rules end, turf stays ×${after.turf}`]
	];
	// No Pib has seen a shiny one yet: its shape will do.
	const unseen = (e: Event) => {
		const img = e.currentTarget as HTMLImageElement;
		if (!img.src.includes('/shadow/')) img.src = dexShadow(132);
	};
</script>

{#snippet item(name: string, size = 48)}<img src={noteItemIcon(name)} alt="" width={size} height={size} />{/snippet}
{#snippet mon(n: number, size = 96)}<img class="mon" src={dexShadow(n)} alt="" width={size} height={size} />{/snippet}
{#snippet free(name: string, text: string)}<figure>{@render item(name)}<figcaption>{text}</figcaption></figure>{/snippet}

<RulesLesson told={nuzlockeChapters(side)} {side} label="Nuzlocke rules" {onclose}>
	{#snippet pic(key, beat)}
		{#if key === 'all'}
			<ul class="all">
				{#each all as [name, title, text] (name)}<li>{@render item(name, 32)}<span><b>{title}</b><small>{text}</small></span></li>{/each}
			</ul>
		{:else}
			<div class="scene {key}" data-beat={beat}>
				{#if key === 'fainted'}
					{#if beat}
						{@render free('Soothe Bell', 'Switch')}{@render free('Super Potion', 'Heal')}
					{:else}
						<span class="faint">{@render mon(263, 112)}</span>
						<span class="stone">{@render item('Spell Tag', 44)}<b>Gone</b></span>
					{/if}
				{:else if key === 'area'}
					<figure class:spent={beat}>{@render mon(263)}<span class="ball">{@render item('Ultra Ball', 36)}</span><figcaption>{beat ? 'Spent' : 'First'}</figcaption></figure>
					<figure class="no">{@render mon(261, 72)}<figcaption>Second</figcaption></figure>
					<figure class="no">{@render mon(265, 72)}<figcaption>Third</figcaption></figure>
				{:else if key === 'free'}
					{#if beat}
						{@render free('Star Piece', 'Shiny')}{@render free('Poké Ball', 'Starter')}{@render free('Root Fossil', 'Fossil')}{@render free('Master Ball', 'Legendary')}
					{:else}
						<figure>{@render mon(263)}<figcaption>Yours</figcaption></figure>
						<i class="arrow"></i>
						<figure class="no">{@render mon(264)}<figcaption>Same family</figcaption></figure>
					{/if}
				{:else if key === 'names'}
					<figure>{@render mon(263, 112)}<b class="name">{#each 'BISCUIT' as c, n (n)}<span style:--n={n}>{c}</span>{/each}</b></figure>
				{:else if key === 'wipe'}
					<div class="balls down">{#each Array(6) as _, n (n)}<span style:--n={n}>{@render item('Poké Ball', 40)}</span>{/each}</div>
					<b class="big" class:over={beat}>{beat ? 'Game over' : 'From the PC'}</b>
					<div class="balls" class:down={beat} class:up={!beat}>{#each Array(6) as _, n (n)}<span style:--n={n}>{@render item('Poké Ball', 40)}</span>{/each}</div>
				{:else if key === 'ditto'}
					<figure><img class="mon hop" src={dexSprite(132, true)} alt="" width="112" height="112" onerror={unseen} /><figcaption>{beat ? 'No EXP, no death' : 'Lv. 1, Box 1'}</figcaption></figure>
					{@render free('HM01', 'HMs')}
				{:else if key === 'safe'}
					<i class="walker flip" style:background-image="url({spriteSheet(game, 'magma_m')})"></i>
					<b class="big">{beat ? '' : 'Safe'}{#if beat}<span class="over">Not safe</span>{/if}</b>
					<i class="walker" style:background-image="url({spriteSheet(game, beat ? 'youngster' : 'aqua_m')})"></i>
				{:else}
					{@const rate = beat ? after : on}
					{#each [['Turf', rate.turf], ['Points', rate.points]] as const as [of, n] (of + n)}<figure><b class="rate">×{n}</b><figcaption>{of}</figcaption></figure>{/each}
				{/if}
			</div>
		{/if}
	{/snippet}
</RulesLesson>

<style>
	/* drawn small: RulesLesson says how large */
	.scene {
		scale: var(--fit);
		width: 320px;
		height: 160px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 20px;
		font-family: var(--poster);
	}
	img {
		display: block;
		object-fit: contain;
		image-rendering: pixelated;
	}
	/* cut out in chalk: a Pokémon no Pib has seen is a dark shape on a dark board */
	.mon {
		--chalk: drop-shadow(1.5px 0 #fff8ee) drop-shadow(-1.5px 0 #fff8ee) drop-shadow(0 1.5px #fff8ee) drop-shadow(0 -1.5px #fff8ee);
		filter: var(--chalk);
	}
	:is(.area, .free, .ditto) {
		align-items: flex-end;
		padding-bottom: 14px;
		box-sizing: border-box;
	}
	.free[data-beat='1'] {
		align-items: center;
	}
	.arrow {
		align-self: center;
	}
	figure {
		position: relative;
		margin: 0;
		display: grid;
		justify-items: center;
		align-content: end;
		gap: 6px;
		animation: pop 0.42s cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	figure:nth-of-type(2) {
		animation-delay: 0.2s;
	}
	figure:nth-of-type(3) {
		animation-delay: 0.4s;
	}
	figure:nth-of-type(4) {
		animation-delay: 0.6s;
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(14px) scale(0.7);
		}
	}
	figcaption {
		font-size: 13px;
		line-height: 1.1;
		white-space: nowrap;
	}
	.no .mon,
	.spent .mon {
		filter: grayscale(1) brightness(0.6) var(--chalk);
		opacity: 0.6;
	}
	.no figcaption {
		text-decoration: line-through;
		text-decoration-thickness: 2px;
		opacity: 0.75;
	}
	.spent figcaption {
		color: #ff9a80;
	}

	.fainted {
		gap: 34px;
	}
	.faint {
		animation: faint 1.1s 0.7s ease-in forwards;
	}
	@keyframes faint {
		to {
			transform: translateY(26px) rotate(82deg);
			filter: grayscale(1) brightness(0.55);
		}
	}
	.stone {
		display: grid;
		justify-items: center;
		align-content: center;
		gap: 4px;
		width: 88px;
		height: 116px;
		border-radius: 44px 44px 4px 4px;
		background: #8f8a94;
		color: #14090f;
		box-shadow: inset -9px -7px 0 #6d6873;
		animation: drop 0.5s 1.6s cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	@keyframes drop {
		from {
			opacity: 0;
			transform: translateY(-90px);
		}
	}
	.ball {
		position: absolute;
		right: -10px;
		bottom: 18px;
		animation: drop 0.5s 0.7s cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	.spent .ball {
		opacity: 0.25;
		animation: none;
	}
	.arrow {
		width: 30px;
		height: 22px;
		background: #f2c14e;
		clip-path: polygon(0 30%, 55% 30%, 55% 0, 100% 50%, 55% 100%, 55% 70%, 0 70%);
	}
	.name {
		padding: 5px 16px 7px;
		background: #fff8ee;
		color: #14090f;
		font-size: 22px;
		font-weight: 400;
		line-height: 1;
		clip-path: polygon(2% 0, 100% 6%, 98% 100%, 0 94%);
	}
	.name span {
		animation: letter 0.01s calc(0.6s + var(--n) * 0.13s) both;
	}
	@keyframes letter {
		from {
			opacity: 0;
		}
	}
	.wipe {
		flex-direction: column;
		gap: 10px;
	}
	.balls {
		display: flex;
		gap: 8px;
	}
	.balls span {
		animation: pop 0.35s calc(var(--n) * 0.08s) cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	.up span {
		animation-delay: calc(0.8s + var(--n) * 0.1s);
	}
	.down img {
		filter: grayscale(1) brightness(0.5);
	}
	.big {
		font-size: 24px;
		font-weight: 400;
		line-height: 1;
	}
	.over {
		color: #ff9a80;
	}
	.hop {
		animation: hop 0.9s ease-in-out infinite alternate;
	}
	@keyframes hop {
		to {
			transform: translateY(-7px) scaleY(1.05);
		}
	}
	.walker {
		width: 48px;
		height: 96px;
		background-size: 900% 100%;
		background-position: 25% 0;
		image-rendering: pixelated;
	}
	.flip {
		transform: scaleX(-1);
	}
	.champion {
		gap: 38px;
	}
	.rate {
		font-size: 58px;
		font-weight: 400;
		line-height: 1;
		color: #f2c14e;
	}

	.all {
		box-sizing: border-box;
		width: 100%;
		height: 100%;
		margin: 0;
		padding: 0.6cqh 3cqw 2.5cqh;
		display: grid;
		grid-template-columns: 1fr 1fr;
		grid-auto-rows: 1fr;
		gap: 0 3cqw;
		list-style: none;
	}
	li {
		display: flex;
		align-items: center;
		gap: 2cqw;
		min-width: 0;
	}
	li img {
		flex: none;
		width: min(8cqw, 11cqh);
		height: auto;
	}
	li span {
		display: grid;
		gap: 0.15em;
	}
	li b {
		font: 400 clamp(11px, min(2.7cqw, 4.2cqh), 21px) / 1.1 var(--poster);
	}
	li small {
		font-size: clamp(10.5px, min(2.3cqw, 3.6cqh), 17px);
		line-height: 1.15;
	}
	@media (prefers-reduced-motion: reduce) {
		figure,
		.stone,
		.ball,
		.name span,
		.balls span,
		.hop {
			animation: none;
		}
		.faint {
			animation: none;
			transform: translateY(26px) rotate(82deg);
			filter: grayscale(1) brightness(0.55);
		}
	}
</style>
