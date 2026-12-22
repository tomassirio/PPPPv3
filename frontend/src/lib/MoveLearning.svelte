<script module lang="ts">
	// Shared by the chip (phones, in the strip) and its window (outside the strip, which clips).
	const view = $state({ open: false, hovered: -1 });
</script>

<script lang="ts">
	// Move Learning companion card (spec 2026-12-18-qol-design): replaces BattleFoe / HereCard while
	// a Pokémon is learning a move (battle level-up, Rare Candy, Evolution, TM/HM, Move Tutor or Move
	// Relearner). Tracks the live GBA Summary Screen cursor and compares incoming stats vs known moves.
	import * as brain from '#lib/api.ts';
	import { typeColor } from '#lib/advice.ts';
	import { accDelta, formatAcc, formatPower, learnChipLine, learnTitle, powerDelta, type Delta } from '#lib/learn.ts';
	import MoveCat from '#lib/MoveCat.svelte';
	import { live } from '#lib/live.svelte.ts';

	let { mode }: { mode: 'card' | 'chip' | 'window' } = $props();

	let kept: typeof live.learn = null; // in the panel the card stays until the ink covers it
	const card = $derived(live.learn ? (kept = live.learn) : mode === 'card' ? kept : null);
	const mon = $derived(card?.mon ?? null);
	const incoming = $derived(card?.newMove ?? null);
	const moves = $derived(card?.moves ?? []);
	const choosing = $derived(card?.phase === 'choosing');
	// Active known-move slot (0..3): driven by GBA cursor in choosing phase, or hover/tap in asking phase.
	const activeSlot = $derived(choosing ? (card?.cursor ?? -1) : view.hovered);

	$effect(() => {
		if (!card) {
			view.open = false;
			view.hovered = -1;
		}
	});
</script>

{#snippet typePill(t: string)}
	<span class="type" style:--t={typeColor(t)}>{t}</span>
{/snippet}

{#snippet deltaArrow(d: Delta, what: string)}
	{#if d === 'up'}
		<span class="delta up" title="Incoming move has higher {what}" aria-label="higher {what}">▲</span>
	{:else if d === 'down'}
		<span class="delta down" title="Incoming move has lower {what}" aria-label="lower {what}">▼</span>
	{/if}
{/snippet}

{#if card && mon && incoming && mode === 'chip'}
	<button
		type="button"
		class="learn-chip"
		aria-expanded={view.open}
		aria-label="{learnChipLine(card)}: move learning helper"
		onclick={() => (view.open = !view.open)}
	>
		<span class="sprite" style:--s="32px">
			<img class="pi" src={brain.dexSprite(mon.dex)} alt="" width="64" height="64" />
		</span>
		<span class="chip-name">
			<span class="chip-tag">Learn</span>
			<b>{incoming.name}</b>
			<span class="muted">· {learnTitle(mon)}</span>
		</span>
		<span class="mv-tags"><MoveCat category={incoming.category} />{@render typePill(incoming.type)}</span>
	</button>
{:else if card && mon && incoming && (mode === 'card' || view.open)}
	{#if mode === 'window'}
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<div class="learn-backdrop" onclick={() => (view.open = false)}></div>
	{/if}
	<section class="learn" class:win={mode === 'window'} class:window={mode === 'window'} class:inpanel={mode === 'card'} aria-label="Learning a move" aria-live="polite">
		<header>
			<span class="sprite" style:--s="60px">
				<img class="pi" src={brain.dexSprite(mon.dex)} alt="" width="64" height="64" />
			</span>
			<div class="who">
				<span class="muted small who-top">
					<span>Learning a Move</span>
					<span class="phase-pill" class:choosing>{choosing ? 'Pick a move to forget' : 'Delete a move?'}</span>
				</span>
				<h2>
					{learnTitle(mon)}
					{#if mon.nick}<span class="species">{mon.species}</span>{/if}
					<span class="lv">Lv {mon.level}</span>
				</h2>
				<span class="types">
					{#each mon.types as t (t)}{@render typePill(t)}{/each}
				</span>
			</div>
			{#if mode === 'window'}
				<button type="button" class="min" aria-label="Minimize" title="Minimize" onclick={() => (view.open = false)}>
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true"><path d="M5 12h14" /></svg>
				</button>
			{/if}
		</header>

		<div class="learn-cols">
			<div class="incoming" class:selected={choosing && card.cursor === 4}>
				<div class="inc-head">
					<span class="inc-label">New Move</span>
					<span class="mv-tags">
						{#if incoming.stab}<span class="stab" title="Same-Type Attack Bonus (1.5×)">STAB</span>{/if}
						<MoveCat category={incoming.category} />
						{@render typePill(incoming.type)}
					</span>
				</div>
				<div class="inc-title">
					<strong>{incoming.name}</strong>
					{#if choosing && card.cursor === 4}<span class="cursor-tag">Selected · Cancel</span>{/if}
				</div>
				<div class="stat-row num">
					<span><span class="muted">Pow</span> <b>{formatPower(incoming.power)}</b></span>
					<span><span class="muted">Acc</span> <b>{formatAcc(incoming.accuracy)}</b></span>
					<span><span class="muted">PP</span> <b>{incoming.maxPp}</b></span>
				</div>
				{#if incoming.description}
					<p class="desc">{incoming.description}</p>
				{/if}
			</div>

			<div class="known-wrap">
				<div class="known-head">
					<span>Current Moves</span>
					<span class="muted small">{choosing ? 'Tracks GBA cursor' : 'Tap a move for details'}</span>
				</div>
				<ul class="known" aria-label="Current moves">
					{#each moves as m, i (i)}
						{@const focused = activeSlot === i}
						{@const pd = powerDelta(incoming, m)}
						{@const ad = accDelta(incoming, m)}
						<li
							class:focused
							onmouseenter={() => !choosing && (view.hovered = i)}
							onmouseleave={() => !choosing && view.hovered === i && (view.hovered = -1)}
						>
							<button
								type="button"
								class="mv-btn"
								aria-pressed={focused}
								onclick={() => !choosing && (view.hovered = view.hovered === i ? -1 : i)}
							>
								<span class="mv-top">
									<span class="mv-name">
										<b>{m.name}</b>
										{#if choosing && focused}<span class="cursor-tag replace">Forget?</span>{/if}
									</span>
									<span class="mv-tags">
										{#if m.stab}<span class="stab" title="Same-Type Attack Bonus (1.5×)">STAB</span>{/if}
										<MoveCat category={m.category} />
										{@render typePill(m.type)}
									</span>
								</span>
								<span class="mv-stats num small">
									<span>
										<span class="muted">Pow</span> <b>{formatPower(m.power)}</b>{@render deltaArrow(pd, 'power')}
									</span>
									<span>
										<span class="muted">Acc</span> <b>{formatAcc(m.accuracy)}</b>{@render deltaArrow(ad, 'accuracy')}
									</span>
									<span class="muted">PP {m.pp}/{m.maxPp}</span>
								</span>
								{#if m.description && focused}
									<span class="mv-desc">{m.description}</span>
								{/if}
							</button>
						</li>
					{/each}
				</ul>
			</div>
		</div>
	</section>
{/if}

<style>
	h2,
	p {
		margin: 0;
	}
	.small {
		font-size: 0.74rem;
	}
	.learn {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 14px 16px;
		border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
		box-shadow: inset 0 3px 0 var(--accent);
		font-size: 0.84rem;
		font-weight: 400;
		box-sizing: border-box;
	}
	:global(:root[data-frame]) .learn {
		box-shadow: none;
	}
	header {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.sprite {
		flex-shrink: 0;
		width: var(--s);
		height: var(--s);
		box-sizing: border-box;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
		display: grid;
		place-items: center;
		overflow: hidden;
	}
	.sprite img {
		width: 100%;
		height: 100%;
	}
	.who {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.who-top {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 6px;
	}
	.phase-pill {
		display: inline-flex;
		align-items: center;
		padding: 1px 7px;
		border-radius: 999px;
		font-size: 0.68rem;
		font-weight: 700;
		background: var(--sunk);
		color: var(--text-2, var(--muted));
		border: 1px solid var(--border);
	}
	.phase-pill.choosing {
		background: var(--accent-soft);
		color: var(--accent);
		border-color: color-mix(in srgb, var(--accent) 45%, transparent);
	}
	h2 {
		font-size: 1.1rem;
		font-weight: 700;
		line-height: 1.2;
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 6px;
	}
	.species {
		font-size: 0.82rem;
		font-weight: 500;
		color: var(--muted);
	}
	.lv {
		font-size: 0.92rem;
		font-weight: 500;
		color: var(--muted);
	}
	.types {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 5px;
	}
	.type {
		padding: 1px 8px;
		border-radius: 999px;
		font-size: 0.68rem;
		font-weight: 700;
		color: #111;
		background: var(--t);
	}
	.mv-tags {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		flex-shrink: 0;
	}
	.stab {
		padding: 1px 5px;
		border-radius: 4px;
		font-size: 0.64rem;
		font-weight: 800;
		letter-spacing: 0.03em;
		background: color-mix(in srgb, var(--gold) 22%, transparent);
		color: var(--gold);
		border: 1px solid color-mix(in srgb, var(--gold) 50%, transparent);
	}
	.min {
		align-self: flex-start;
		width: 36px;
		height: 36px;
		min-height: 36px;
		padding: 0;
		border-radius: 999px;
		display: grid;
		place-items: center;
		color: var(--text-2);
	}
	@media (pointer: coarse) {
		.min {
			width: 44px;
			height: 44px;
			min-height: 44px;
		}
	}
	.incoming {
		display: flex;
		flex-direction: column;
		gap: 6px;
		padding: 10px 12px;
		border-radius: 10px;
		background: color-mix(in srgb, var(--accent) 10%, var(--sunk));
		border: 1.5px solid color-mix(in srgb, var(--accent) 55%, var(--border));
	}
	.incoming.selected {
		border-color: var(--accent);
		box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 28%, transparent);
	}
	.inc-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
	}
	.inc-label {
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--accent);
	}
	.inc-title {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		font-size: 1rem;
	}
	.stat-row {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
		font-size: 0.8rem;
	}
	.desc {
		font-size: 0.76rem;
		line-height: 1.38;
		color: var(--text-2, var(--muted));
	}
	.cursor-tag {
		padding: 1px 6px;
		border-radius: 999px;
		font-size: 0.66rem;
		font-weight: 700;
		background: var(--accent);
		color: #fff;
		flex-shrink: 0;
	}
	.cursor-tag.replace {
		background: color-mix(in srgb, var(--hp-low) 85%, #000);
	}
	.known-wrap {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.known-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		font-weight: 700;
		font-size: 0.8rem;
	}
	.known {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 5px;
	}
	.known li {
		border-radius: 8px;
		border: 1px solid var(--rule);
		background: var(--sunk);
		transition:
			border-color 0.12s ease,
			background-color 0.12s ease;
	}
	.known li.focused {
		border-color: var(--accent);
		background: color-mix(in srgb, var(--accent) 12%, var(--sunk));
		box-shadow: inset 3px 0 0 var(--accent);
	}
	.mv-btn {
		width: 100%;
		padding: 7px 10px;
		border: 0;
		background: transparent;
		color: inherit;
		font: inherit;
		text-align: left;
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-height: 0;
		border-radius: inherit;
	}
	.mv-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
	}
	.mv-name {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-width: 0;
	}
	.mv-stats {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 10px;
	}
	.delta {
		margin-left: 3px;
		font-size: 0.68rem;
		font-weight: 800;
	}
	.delta.up {
		color: var(--hp-ok);
	}
	.delta.down {
		color: var(--hp-low);
	}
	.mv-desc {
		font-size: 0.74rem;
		line-height: 1.35;
		color: var(--text-2, var(--muted));
		padding-top: 2px;
	}
	.learn-chip {
		width: 100%;
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
		padding: 4px 10px 4px 4px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid color-mix(in srgb, var(--accent) 65%, var(--border));
		color: var(--text);
		font-size: 0.8rem;
		text-align: left;
	}
	.learn-chip .sprite {
		border-radius: 999px;
	}
	.chip-tag {
		padding: 0 5px;
		margin-right: 4px;
		border-radius: 999px;
		font-size: 0.64rem;
		font-weight: 800;
		background: var(--accent);
		color: #fff;
		text-transform: uppercase;
	}
	.chip-name {
		flex: 1;
		min-width: 0;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.learn-backdrop {
		position: fixed;
		inset: 0;
		z-index: 36;
		background: rgb(6 10 14 / 0.56);
		backdrop-filter: blur(4px);
		-webkit-backdrop-filter: blur(4px);
	}
	.window {
		position: fixed;
		left: 50%;
		top: 50%;
		translate: -50% -50%;
		width: min(420px, calc(100vw - 24px));
		max-height: calc(100dvh - 32px - env(safe-area-inset-top) - env(safe-area-inset-bottom));
		overflow-y: auto;
		z-index: 37;
		box-shadow: 0 24px 60px rgb(0 0 0 / 0.7);
		gap: 10px;
		padding: 12px 14px;
		font-size: 0.8rem;
	}
	.learn-cols {
		display: contents;
	}
	/* In /play's dynamic panel: no frame of its own, the new move left, the known ones right. */
	.inpanel {
		flex: 1;
		border: 0;
		box-shadow: none;
		padding: 12px 18px;
	}
	@container (min-width: 480px) {
		.inpanel {
			display: grid;
			grid-template: auto 1fr / minmax(0, 0.9fr) minmax(0, 1.1fr);
			gap: 10px 18px;
			align-items: start;
		}
		.inpanel .known-wrap {
			grid-area: 1 / 2 / 3 / 3;
		}
		.inpanel .known-head {
			padding-right: 30px; /* the panel's arrow */
		}
		.inpanel .mv-btn {
			padding-block: 4px;
		}
	}
	.window header {
		position: sticky;
		top: -12px;
		z-index: 2;
		margin: -12px -14px 0;
		padding: 12px 14px 8px;
		background: var(--panel);
		border-bottom: 1px solid var(--rule);
	}
	@media (max-height: 500px) {
		.window {
			width: min(740px, calc(100vw - 24px));
			padding: 10px 14px;
			gap: 8px;
		}
		.window header {
			top: -10px;
			margin: -10px -14px 0;
			padding: 8px 14px 6px;
		}
		.window header .sprite {
			--s: 44px !important;
		}
		.window .learn-cols {
			display: grid;
			grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
			gap: 12px;
			align-items: start;
		}
	}
</style>
