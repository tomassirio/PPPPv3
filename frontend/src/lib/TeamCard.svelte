<script lang="ts">
	// While the game has no place to show yet (the title screen, the professor asking who you are): who you play for,
	// with your side's host. fresh: a game with nothing in it yet.
	import type { Run } from './api.ts';
	import HostPortrait from './HostPortrait.svelte';
	import { me } from './mode.svelte.ts';
	import { modes } from './modes.ts';
	import { hostOf } from './report.ts';

	let { run, fresh = false }: { run: Run; fresh?: boolean } = $props();
	const word = (s: string) => s[0].toUpperCase() + s.slice(1);
	const mode = $derived(modes.find((m) => m.id === me.mode)?.short);
</script>

<div class="team" data-side={run.side}>
	<span class="host" aria-hidden="true"><HostPortrait host={hostOf[run.side]} mood="hyped" speaking /></span>
	<span class="words">
		<b>Team {word(run.side)}</b>
		<small>{word(run.game)}{mode ? ` · ${mode}` : ''}</small>
	</span>
	{#if fresh}<b class="new">New recruit</b>{/if}
</div>

<style>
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
		width: 52px;
		height: 52px;
	}
	.words {
		min-width: 0;
		display: grid;
		line-height: 1.2;
	}
	.words b {
		font: 400 1.12rem/1.15 var(--poster);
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
	/* A short phone's strip is one line high. */
	@media (max-height: 760px) {
		.team {
			min-height: 0;
			height: 100%;
		}
		.host {
			width: 40px;
			height: 36px;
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
