<script lang="ts">
	// While the game has no place to show yet (the title screen, the professor asking who you are): who you play for,
	// with your side's host. fresh: a game with nothing in it yet. poster: all of /play's side panel;
	// otherwise the strip under a phone's pad.
	import type { Run } from './api.ts';
	import HostFullBody from './HostFullBody.svelte';
	import HostPortrait from './HostPortrait.svelte';
	import { me } from './mode.svelte.ts';
	import { modes } from './modes.ts';
	import { hostOf } from './report.ts';

	let { run, fresh = false, poster = false }: { run: Run; fresh?: boolean; poster?: boolean } = $props();
	const word = (s: string) => s[0].toUpperCase() + s.slice(1);
	const mode = $derived(modes.find((m) => m.id === me.mode)?.short);
</script>

{#if poster}
	<section class="poster" data-side={run.side} aria-label="Team {word(run.side)}">
		<img class="mark" src="/ui/{run.side}-emblem.svg" alt="" />
		<div class="body" aria-hidden="true"><HostFullBody host={hostOf[run.side]} mood="hyped" /></div>
		<h2><span>Team</span> {word(run.side)}</h2>
		<p>
			<b><img src="/cartridges/{run.game}.png" alt="" />{word(run.game)}</b>
			{#if mode}<b class="dark">{mode}</b>{/if}
		</p>
		{#if fresh}<b class="new">New recruit</b>{/if}
		<a href="/turf?rules">Turf rules</a>
	</section>
{:else}
<div class="team" data-side={run.side}>
	<img class="mark" src="/ui/{run.side}-emblem.svg" alt="" />
	<span class="host" aria-hidden="true"><HostPortrait host={hostOf[run.side]} mood="hyped" speaking /></span>
	<span class="words">
		<b>Team {word(run.side)}</b>
		<small>{word(run.game)}{mode ? ` · ${mode}` : ''}</small>
	</span>
	{#if fresh}<b class="new">New recruit</b>{/if}
</div>
{/if}

<style>
	.poster {
		position: relative;
		container-type: size;
		flex: 1;
		overflow: hidden;
		padding: 0;
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, linear-gradient(100deg, #8f2616, #c8412b 45%, #ff6a35);
		color: var(--cream);
	}
	.poster[data-side='aqua'] {
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, linear-gradient(100deg, #0b3f78, #1673c4 45%, #35c4ff);
	}
	.poster > * {
		position: absolute;
	}
	.poster .mark {
		right: 6cqw;
		top: -14cqh;
		height: 128cqh;
		opacity: 0.22;
	}
	.poster .body {
		right: 3cqw;
		top: 5cqh;
		height: min(172cqh, 96cqw);
		aspect-ratio: 210 / 280;
	}
	.poster h2 {
		left: 18px;
		top: 16px;
		margin: 0;
		font: 400 min(13cqw, 27cqh, 84px) / 0.9 var(--poster);
		letter-spacing: -0.045em;
		paint-order: stroke fill;
		-webkit-text-stroke: 0.14em var(--black);
		text-shadow: 0.04em 0.09em 0 var(--black);
		transform: rotate(-4deg) skewX(-6deg);
		transform-origin: 0 100%;
	}
	.poster h2 span {
		display: block;
		font-size: 0.62em;
	}
	.poster p {
		left: 18px;
		bottom: 54px;
		display: flex;
		gap: 6px;
		margin: 0;
	}
	.poster p b,
	.poster a {
		display: flex;
		align-items: center;
		gap: 7px;
		height: 32px;
		padding: 0 13px;
		background: var(--cream);
		color: var(--black);
		font: 400 0.86rem/1 var(--poster);
		letter-spacing: -0.02em;
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	.poster p img {
		height: 24px;
	}
	.poster p .dark,
	.poster a {
		background: var(--black);
		color: var(--cream);
	}
	.poster a {
		left: 18px;
		bottom: 14px;
		text-decoration: none;
	}
	.poster a:hover {
		background: var(--cream);
		color: var(--black);
	}
	.poster .new {
		right: 14px;
		bottom: 16px;
		padding: 7px 14px 9px;
		font-size: 1rem;
	}
	/* The panel's arrow, on the poster's colours. */
	:global(.fp:not(.shut):has(.poster) .fold) {
		color: var(--cream);
	}
	@media (pointer: coarse) {
		.poster a {
			height: 44px;
			bottom: 8px;
		}
		.poster p {
			bottom: 58px;
		}
	}
	.team .mark {
		position: absolute;
		right: 60px;
		top: -40%;
		height: 180%;
		opacity: 0.2;
	}
	.team {
		position: relative;
		box-sizing: border-box;
		min-height: 58px;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 0 16px 0 12px;
		overflow: hidden;
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, #c8412b;
		color: var(--cream);
		clip-path: polygon(0 4px, 100% 0, 98.5% 97%, 1% 100%);
		white-space: nowrap;
	}
	.team[data-side='aqua'] {
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, #1673c4;
	}
	.host {
		align-self: end;
		flex: none;
		position: relative;
		width: 64px;
		height: 100%;
		min-height: 58px;
	}
	.words {
		position: relative;
		min-width: 0;
		display: grid;
		line-height: 1.2;
	}
	.words b {
		font: 400 1.3rem/1.1 var(--poster);
		letter-spacing: -0.03em;
		paint-order: stroke fill;
		-webkit-text-stroke: 4px var(--black);
	}
	small {
		font-size: 0.76rem;
		font-weight: 700;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.new {
		flex: none;
		margin-left: auto;
		padding: 3px 10px 5px;
		background: var(--cream);
		color: var(--black);
		font: 400 0.72rem/1.2 var(--poster);
		letter-spacing: -0.02em;
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		rotate: -3deg;
	}
	@media (max-width: 430px) {
		.words b {
			font-size: 1.1rem;
		}
	}
	/* A short phone's strip is one line high. */
	@media (max-height: 760px) {
		.team {
			min-height: 0;
			height: 100%;
		}
		.host {
			width: 44px;
			height: 40px;
			min-height: 0;
		}
		.words {
			display: flex;
			align-items: baseline;
			gap: 8px;
		}
		.words b {
			font-size: 1rem;
		}
		.words small {
			display: none;
		}
	}
</style>
