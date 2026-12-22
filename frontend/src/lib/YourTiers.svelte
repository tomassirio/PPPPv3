<script lang="ts">
	// "Your tiers" (trainer tiers): the 8-gem ladder of your run in the daily report's panel look, each
	// tier you reached with the day you reached it ("before go-live" when the brain kept no date) and
	// Replay, which plays that step's tier-up moment again (nothing is written: what you saw stays).
	// A native dialog: focus stays inside, Esc closes.
	import TierGem from './TierGem.svelte';
	import TierUp from './TierUp.svelte';
	import { ladder, rankOf, type Grade } from './tiers.ts';
	import type { Side } from './api.ts';

	let {
		open = $bindable(false),
		grade,
		score,
		side,
		dates = {}
	}: { open?: boolean; grade: string; score: number; side: Side; dates?: Record<string, string> } = $props();

	let el: HTMLDialogElement | undefined = $state();
	let replay = $state<{ from: Grade; to: Grade } | null>(null);
	const rank = $derived(rankOf(grade));
	const sideName = $derived(side === 'magma' ? 'Magma' : 'Aqua');

	$effect(() => {
		if (open && !el?.open) el?.showModal();
		else if (!open && el?.open) el.close();
	});

	const day = (at: string) => new Date(at).toLocaleDateString([], { day: 'numeric', month: 'short', year: 'numeric' });

	function play(i: number) {
		replay = { from: ladder[i - 1].grade, to: ladder[i].grade };
		open = false;
	}
</script>

<dialog bind:this={el} class="tiers" data-side={side} aria-labelledby="tiers-h" onclose={() => (open = false)} onclick={(e) => e.target === el && el.close()}>
	<div class="framed card">
		<header>
			<span class="label">Your tiers</span>
			<span class="pill">{ladder[rank].name} · {grade}</span>
			<span class="pill side">{sideName}</span>
			<button type="button" class="skip" onclick={() => el?.close()}>Close</button>
		</header>
		<h2 id="tiers-h">{score} points, {rank + 1} of {ladder.length} tiers</h2>
		<ol>
			{#each ladder as t, i (t.grade)}
				{@const got = i <= rank}
				<li class:off={!got}>
					<TierGem grade={t.grade} size={32} still={!got || i < rank} />
					<span class="what">
						<b>{t.name} <span class="g">· {t.grade}</span></b>
						<small>
							{#if got}{dates[t.grade] ? day(dates[t.grade]) : 'Before go-live'}{:else}At {t.at}{#if t.needs}, needs the {t.needs}{/if}{/if}
						</small>
					</span>
					{#if got && i > 0}
						<button type="button" class="button replay" aria-label="Replay the {t.name} tier-up" onclick={() => play(i)}>Replay</button>
					{/if}
				</li>
			{/each}
		</ol>
	</div>
</dialog>

{#if replay}
	<TierUp from={replay.from} to={replay.to} score={replay.to === grade ? score : ladder[rankOf(replay.to)].at} {side} onclose={() => (replay = null)} />
{/if}

<style>
	.tiers {
		margin: auto;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--text);
		width: min(440px, calc(100vw - 24px));
		max-height: calc(100dvh - 24px);
	}
	.tiers::backdrop {
		background: rgb(6 10 14 / 0.62);
		backdrop-filter: blur(12px) saturate(0.8);
		-webkit-backdrop-filter: blur(12px) saturate(0.8);
	}
	.card {
		--host-c: var(--magma);
		box-sizing: border-box;
		padding: 16px 18px;
		border-radius: 20px;
		background:
			radial-gradient(ellipse 90% 45% at 50% 0%, color-mix(in srgb, var(--host-c) 14%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
		box-shadow: 0 28px 70px -18px rgb(0 0 0 / 0.85);
	}
	[data-side='aqua'] .card {
		--host-c: var(--aqua);
	}
	header {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
	}
	.pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.7rem;
		font-weight: 700;
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
		color: var(--gold);
	}
	.pill.side {
		color: var(--host-c);
		background: color-mix(in srgb, var(--host-c) 14%, var(--sunk));
		border-color: color-mix(in srgb, var(--host-c) 45%, var(--border));
	}
	.skip {
		margin-left: auto;
		min-height: 36px;
		padding: 0 12px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		cursor: pointer;
	}
	h2 {
		margin: 12px 0 8px;
		font-size: 1rem;
	}
	ol {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column-reverse;
		gap: 4px;
	}
	li {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 48px;
		padding: 4px 8px;
		border-radius: 12px;
		background: var(--sunk);
	}
	li.off {
		background: transparent;
	}
	li.off :global(.gem) {
		opacity: 0.25;
		filter: grayscale(1);
	}
	.what {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.g {
		color: var(--text-2);
		font-weight: 400;
	}
	small {
		color: var(--text-2);
	}
	.off b {
		color: var(--text-2);
	}
	.replay {
		min-height: 36px;
	}
</style>
