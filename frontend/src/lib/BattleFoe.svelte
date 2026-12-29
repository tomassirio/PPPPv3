<script module lang="ts">
	// Shared by the chip (phones, in the strip) and its window (outside the strip, which clips).
	const view = $state({ open: false, pick: 0 });
</script>

<script lang="ts">
	// The foe card (spec 2026-12-15-battle-foe): the Pokémon you are fighting, in the Here card's place
	// while a wild or trainer battle is on (live.foe, from the brain's guide.Foes). mode: "card" in /play's
	// dynamic panel (desktop: no stats, "All stats" opens the window; a Rookie's advice in the moves'
	// place); "chip" a row in the phone strip, a tap opens "window", a card over
	// the page with Minimize (canvas PlayPhoneBattle); "own" the window's card for one of your own
	// Pokémon (own, nick), inside MonStats' dialog. A double: the chip splits in two (one per living
	// foe), the panel shows both foes on top (lanes: a fainted one greys out in its place) and the
	// details of the one picked; the window keeps a switcher.
	import * as brain from '#lib/api.ts';
	import { typeColor } from '#lib/advice.ts';
	import { untrack } from 'svelte';
	import { chipLine, dexBadgeMeta, hpBar, hpLine, lanes, moveFacts, natureLine, statNames, stars } from '#lib/foe.ts';
	import BattleAdvice from '#lib/BattleAdvice.svelte';
	import MonVitals from '#lib/MonVitals.svelte';
	import Ball from '#lib/Ball.svelte';
	import MoveCat from '#lib/MoveCat.svelte';
	import { nickOf } from '#lib/party.ts';
	import { live } from '#lib/live.svelte.ts';
	import { tierName } from '#lib/score.ts';

	let { mode, own, nick }: { mode: 'card' | 'chip' | 'window' | 'own'; own?: brain.FoeMon; nick?: string } = $props();

	// In the panel the last foe stays, with its advice, until the ink covers it and takes this away.
	let kept: brain.FoeCard | null = null;
	let keptAdvice = false;
	const card = $derived(live.foe ? (kept = live.foe) : mode === 'card' ? kept : null);
	const advised = $derived(live.foe ? (keptAdvice = !!live.battle?.on && !!(live.battle.mons?.length || live.battle.catch)) : keptAdvice);
	// The foes in their places over the battle; kept after it, for the panel's last look.
	let lane = $state<brain.FoeMon[]>([]);
	let ended = true;
	$effect(() => {
		const now = live.foe?.foes;
		if (!now) {
			ended = true;
			return;
		}
		lane = lanes(ended ? [] : untrack(() => lane), now);
		ended = false;
	});
	const foes = $derived(own ? [own] : card ? lane : []);
	const foe = $derived(foes[Math.min(view.pick, foes.length - 1)]);
	const alive = $derived(foes.filter((f) => f.hp > 0));
	// A tap on one half of the split chip opens that foe.
	function open(f: brain.FoeMon) {
		view.pick = Math.max(0, foes.indexOf(f));
		view.open = true;
	}
	$effect(() => {
		if (!own && !card) view.open = false; // the battle ended: the next one starts folded
	});

	// The sprite: the Pokédex serves it once a report has the species seen, which a first sighting
	// beats by a second or so. ponytail: four tries, 1.5 s apart.
	let tries = $state(0);
	let lastDex = 0;
	$effect(() => {
		if (foe && foe.dex !== lastDex) {
			lastDex = foe.dex;
			tries = 0;
		}
	});
	function retry() {
		if (tries < 4) setTimeout(() => tries++, 1500);
	}
</script>

{#snippet type(t: string)}
	<span class="type" style:--t={typeColor(t)}>{t}</span>
{/snippet}

{#snippet pill(b: NonNullable<ReturnType<typeof dexBadgeMeta>>)}
	<span class="dex-pill {b.kind}" title={b.title}>{#if b.kind !== 'team-new'}<Ball id={4} />{/if}{b.label}</span>
{/snippet}

{#snippet sprite(f: brain.FoeMon, size: number)}
	<span class="sprite {f.tier ? `tier-card tier-${f.tier}` : ''}" style:--s="{size}px">
		{#if f.tier === 'S+' || f.tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
		{#key `${f.dex}-${f.shiny}-${tries}`}<img class="pi" src={brain.dexSprite(f.dex, f.shiny)} alt="" width="64" height="64" onerror={retry} />{/key}
	</span>
{/snippet}

<!-- fill: the panel's four slots, as in the game; a foe with fewer moves leaves some empty. -->
{#snippet moveList(fill = false)}
	{#if foe.moves.length}
		<ul class="moves" aria-label="Moves">
			{#each foe.moves as m, i (i)}
				{@const x = moveFacts(m)}
				<li>
					<span class="mv"><b>{m.name}</b><span class="mv-tags"><MoveCat category={m.category} />{@render type(m.type)}</span></span>
					<span class="muted small num mv-facts"><span>{x.power}{m.power > 1 ? ' pow' : ''} · {x.accuracy}</span><span class="sep">{' · '}</span><span>PP {x.pp}</span></span>
				</li>
			{/each}
			{#if fill}{#each { length: 4 - foe.moves.length } as _, i (i)}<li class="none" aria-hidden="true"></li>{/each}{/if}
		</ul>
	{/if}
{/snippet}

{#if foe && mode === 'chip' && alive.length > 1}
	<div class="foe-chip duo-chip" role="group" aria-label="The Pokémon you are fighting">
		{#each alive as f (f.personality)}
			{@const hp = hpBar(f)}
			<button type="button" class="half" aria-label="{chipLine(f)}: open" onclick={() => open(f)}>
				{@render sprite(f, 28)}
				<span class="half-text">
					<span class="chip-name"><b>{f.name}</b> <span class="muted">Lv {f.level}</span></span>
					<span class="half-hp"><span class="hp chip-hp" aria-hidden="true"><span class={hp.kind} style:width="{hp.pct}%"></span></span><span class="num chip-pct">{hp.pct}%</span></span>
				</span>
			</button>
		{/each}
	</div>
{:else if foe && mode === 'chip'}
	{@const one = alive.length === 1 ? alive[0] : foe}
	{@const hp = hpBar(one)}
	{@const badge = card?.wild ? dexBadgeMeta(one.dexBadge, live.hello?.me.side) : null}
	<button type="button" class="foe-chip" aria-expanded={view.open} aria-label="{chipLine(one)}: the Pokémon you are fighting" onclick={() => open(one)}>
		{@render sprite(one, 32)}
		<span class="chip-name"><b>{one.name}</b> <span class="muted">Lv {one.level}</span></span>
		{#if card?.wally}<span class="dex-pill new">Facing Wally</span>
		{:else if badge && badge.kind !== 'caught'}{@render pill(badge)}{/if}
		<span class="hp chip-hp" aria-hidden="true"><span class={hp.kind} style:width="{hp.pct}%"></span></span>
		<span class="num chip-pct">{hp.pct}%{#if one.status}<span class="status"> {one.status}</span>{/if}</span>
	</button>
{:else if foe && (mode === 'card' || mode === 'own' || view.open)}
	{@const called = own ? nickOf(nick, foe.name) : ''}
	{@const badge = !own && card?.wild ? dexBadgeMeta(foe.dexBadge, live.hello?.me.side) : null}
	{#if mode === 'window'}
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<div class="foe-backdrop" onclick={() => (view.open = false)}></div>
	{/if}
	<section class="foe" class:win={mode === 'window'} class:window={mode === 'window'} class:inpanel={mode === 'card'} class:own={mode === 'own'} aria-label={own ? foe.name : 'The Pokémon you are fighting'} aria-live={own ? undefined : 'polite'}>
		{#if mode === 'card' && foes.length > 1}
			<div class="duo" role="group" aria-label="Foes">
				{#each foes as f, i (f.personality)}
					{@const hp = hpBar(f)}
					<button type="button" class="lane" class:fnt={f.hp === 0} aria-pressed={f === foe} onclick={() => (view.pick = i)}>
						{@render sprite(f, 44)}
						<span class="lane-who">
							<b class="lane-name">{f.name}{#if f.shiny}<i class="shiny" title="Shiny">★</i>{/if} <span class="lv">Lv {f.level}</span></b>
							<span class="types">{#each f.types as t (t)}{@render type(t)}{/each}</span>
							{#if f.hp === 0}<span class="fnt-tag">FNT</span>
							{:else}<span class="half-hp"><span class="hp" aria-hidden="true"><span class={hp.kind} style:width="{hp.pct}%"></span></span><span class="num small">{hpLine(f)}</span></span>{/if}
						</span>
					</button>
				{/each}
			</div>
		{:else}
			<header>
				{@render sprite(foe, 64)}
				<div class="who">
					<span class="muted small who-top">
						<span>{own ? called && foe.name : card?.wild ? 'Wild' : card?.wally ? 'Facing Wally' : "Trainer's"}{#if foe.item}{own ? (called ? ' · Holds ' : 'Holds ') : ' · holds '}<b class="item">{foe.item}</b>{/if}</span>
						{#if badge}{@render pill(badge)}{/if}
					</span>
					<h2>{called || foe.name}{#if foe.gender}<span class="gender" data-g={foe.gender}>{foe.gender}</span>{/if} <span class="lv">Lv {foe.level}</span>{#if foe.shiny}<i class="shiny" title="Shiny">★</i>{/if}</h2>
					<span class="types">
						{#each foe.types as t (t)}{@render type(t)}{/each}
						{#if foe.tier}<span class="tier-tag tier-{foe.tier}" title="{foe.tier} tier · {tierName[foe.tier]}">{foe.tier}</span><span class="muted small">{tierName[foe.tier]}</span>{/if}
					</span>
				</div>
				{#if mode === 'window'}
					<button type="button" class="min" aria-label="Minimize" title="Minimize" onclick={() => (view.open = false)}>
						<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true"><path d="M5 12h14" /></svg>
					</button>
				{/if}
			</header>

			{#if foes.length > 1}
				<div class="pick" role="group" aria-label="Foes">
					{#each foes as f, i (i)}
						<button type="button" aria-pressed={f === foe} onclick={() => (view.pick = i)}>{f.name} <span class="muted">Lv {f.level}</span></button>
					{/each}
				</div>
			{/if}
		{/if}

		<div class="foe-cols">
			<div class="foe-left">
				<div class="hpbox">
					<div class="row"><span class="muted">HP</span><span class="num">{hpLine(foe)}</span></div>
					{#key `${foe.personality} ${foe.dex} ${foe.level} ${foe.maxHp}`}<MonVitals mon={foe} />{/key}
				</div>

				<dl class="facts">
					<div><dt>Nature</dt><dd>{foe.nature.name}</dd>{#if natureLine(foe.nature)}<dd class="muted small">{natureLine(foe.nature)}</dd>{/if}</div>
					<div><dt>Ability</dt><dd>{foe.ability || '—'}</dd></div>
					<div><dt>Hidden Power</dt><dd>{foe.hiddenPower.type}</dd><dd class="muted small num">{foe.hiddenPower.power}</dd></div>
				</dl>

				{#if mode === 'window' || own}{@render moveList()}{:else}<button type="button" class="all" onclick={() => (view.open = true)}>All stats</button>{/if}
			</div>

			{#if mode === 'card'}
				<div class="foe-right">{#if advised}<BattleAdvice bare />{:else}{@render moveList(true)}{/if}</div>
			{:else}
			<div class="foe-right">
				<div class="stats-head">
					<span>Stats</span>
					<span class="ivs">IVs <b class="num">{foe.ivTotal}/186</b> <span class="stars" role="img" aria-label="{foe.stars} of 3 stars">{stars(foe.stars)}</span></span>
				</div>
				<table class="stats" aria-label="Stats, and each one's IV of 31">
					<tbody>
						{#each statNames as s, i (s)}
							{@const iv = foe.ivs[i]}
							<tr>
								<th scope="row">{s}</th>
								<td class="num val">{foe.stats[i]}</td>
								<td class="iv"><span class="ivbar" aria-hidden="true"><span class:max={iv === 31} style:width="{(iv * 100) / 31}%"></span></span><b class="num">{iv}</b></td>
							</tr>
						{/each}
						{#if foe.friendship !== undefined}
							<tr class="bond">
								<th scope="row">Friendship</th>
								<td class="num val">{foe.friendship}</td>
								<td class="iv"><span class="ivbar" aria-hidden="true"><span style:width="{(foe.friendship * 100) / 255}%"></span></span><b aria-hidden="true">♥</b></td>
							</tr>
						{/if}
					</tbody>
				</table>
			</div>
			{/if}
		</div>
	</section>
{/if}

<style>
	h2,
	dl,
	dd {
		margin: 0;
	}
	.small {
		font-size: 0.75rem;
	}
	.foe {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 14px 16px;
		border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
		box-shadow: inset 0 3px 0 var(--accent);
		font-size: 0.85rem;
		font-weight: 400;
		box-sizing: border-box;
	}
	:global(:root[data-frame]) .foe {
		box-shadow: none;
	}
	header {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.foe {
		position: relative;
		--hp-h: 6px;
		--flash: 0.45;
		--crit: 2.4rem;
		--star: 360px;
		--tag-bottom: auto;
		--tag-top: 60px;
		--tag-left: 14px;
	}
	.sprite {
		--frame-bg: var(--sunk);
		flex-shrink: 0;
		width: var(--s);
		height: var(--s);
		box-sizing: border-box;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
		display: grid;
		place-items: center;
		overflow: visible;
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
	.item {
		color: var(--text);
		font-weight: 600;
	}
	.who-top {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 6px;
	}
	/* What catching it would mean: a slab that says it whole. */
	.dex-pill {
		flex: none;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 9px 3px 8px;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(4px 0, 100% 0, calc(100% - 4px) 100%, 0 100%);
		font-size: 0.68rem;
		font-weight: 800;
		line-height: 1.3;
		white-space: nowrap;
	}
	.dex-pill.team-new {
		background: var(--accent);
		color: var(--accent-ink);
	}
	.dex-pill.new {
		background: var(--cream);
		color: var(--black);
	}
	/* It would not count: the ball is spent. */
	.dex-pill.dupe :global(.ball) {
		filter: grayscale(1);
	}
	.mv-tags {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		flex-shrink: 0;
	}
	h2 {
		font-size: 1.15rem;
		font-weight: 700;
		line-height: 1.2;
	}
	.gender {
		margin-left: 2px;
		font-weight: 400;
		color: var(--aqua);
	}
	.gender[data-g='♀'] {
		color: #ff7fb0;
	}
	.lv {
		font-weight: 500;
		color: var(--muted);
	}
	.shiny {
		margin-left: 4px;
		font-style: normal;
		color: var(--gold);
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
		font-size: 0.7rem;
		font-weight: 700;
		color: #111;
		background: var(--t);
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
	.pick {
		display: flex;
		gap: 6px;
	}
	.pick button {
		flex: 1;
		min-height: 32px;
		border-radius: 8px;
		font-size: 0.78rem;
	}
	@media (pointer: coarse) {
		.min {
			width: 44px;
			height: 44px;
			min-height: 44px;
		}
		.pick button {
			min-height: 44px;
		}
	}
	.pick button[aria-pressed='true'] {
		border-color: var(--accent);
		background: var(--accent-soft);
	}
	.hpbox {
		display: grid;
		gap: 4px;
	}
	.row {
		display: flex;
		justify-content: space-between;
		font-size: 0.78rem;
	}
	.hp,
	.ivbar {
		display: block;
		height: 6px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--sunk);
	}
	.hp > span,
	.ivbar > span {
		display: block;
		height: 100%;
		border-radius: inherit;
		transition: width 0.6s cubic-bezier(0.22, 1, 0.36, 1);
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
	.facts {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 8px;
		padding: 10px 0;
		border-top: 1px solid var(--rule);
		border-bottom: 1px solid var(--rule);
	}
	dt {
		font-size: 0.72rem;
		color: var(--muted);
	}
	.facts dd:first-of-type {
		font-weight: 700;
	}
	.stats {
		width: 100%;
		border-collapse: collapse;
	}
	.stats-head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		margin-bottom: -8px;
		font-weight: 700;
	}
	.ivs {
		font-weight: 400;
		color: var(--muted);
	}
	.ivs b {
		color: var(--text);
	}
	.stars {
		color: var(--gold);
		letter-spacing: 1px;
	}
	.stats th,
	.stats td {
		padding: 2px 0;
		text-align: left;
		font-weight: 400;
	}
	tbody th {
		width: 30%;
		color: var(--text-2, var(--muted));
	}
	.val {
		width: 14%;
		font-weight: 700;
	}
	.iv {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.ivbar {
		flex: 1;
	}
	.ivbar > span {
		background: var(--accent);
	}
	.ivbar > span.max {
		background: var(--gold);
	}
	.bond .ivbar > span {
		background: #ff7fb0;
	}
	.bond .iv b {
		color: #ff7fb0;
	}
	.iv b {
		width: 2ch;
		text-align: right;
	}
	.moves {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		column-gap: 14px;
	}
	.moves li {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 6px 0;
		border-bottom: 1px solid var(--rule);
		min-width: 0;
	}
	.mv {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 6px;
	}
	.foe-chip {
		width: 100%;
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
		padding: 4px 12px 4px 4px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid color-mix(in srgb, var(--accent) 55%, var(--border));
		color: var(--text);
		font-size: 0.8rem;
		text-align: left;
	}
	.foe-chip .sprite {
		border-radius: 999px;
	}
	.foe-chip :global(.tier-tag) {
		display: none;
	}
	.chip-name {
		min-width: 0;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.chip-hp {
		flex: 1;
		min-width: 40px;
	}
	/* A double on the phone: one half per living foe, each opening its own card. */
	.duo-chip {
		padding: 0;
		gap: 0;
		overflow: hidden;
	}
	.half {
		flex: 1;
		min-width: 0;
		min-height: 44px;
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 3px 10px 3px 4px;
		border: 0;
		border-radius: 0;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
	}
	.half + .half {
		border-left: 1px solid color-mix(in srgb, var(--accent) 40%, var(--border));
	}
	.half-text {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: 3px;
	}
	.half-hp {
		display: flex;
		align-items: center;
		gap: 6px;
		min-width: 0;
	}
	.half-hp .hp {
		flex: 1;
		min-width: 24px;
	}
	/* A double in the panel: both foes on top, the picked one's details below. */
	.duo {
		display: grid;
		gap: 8px;
		align-content: start;
	}
	.lane {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 0;
		padding: 6px 10px 6px 6px;
		border: 1px solid var(--border);
		border-radius: 12px;
		background: color-mix(in srgb, var(--sunk) 60%, transparent);
		color: inherit;
		font: inherit;
		text-align: left;
		transition:
			opacity 0.4s,
			filter 0.4s,
			border-color 0.2s;
	}
	.lane[aria-pressed='true'] {
		border-color: var(--accent);
		background: var(--accent-soft);
	}
	.lane.fnt {
		opacity: 0.55;
		filter: grayscale(1);
	}
	.lane-who {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: 4px;
	}
	.lane-name {
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.lane .types {
		display: flex;
		gap: 4px;
	}
	.fnt-tag {
		justify-self: start;
		padding: 0 6px;
		border-radius: 5px;
		background: var(--hp-low);
		color: #fff;
		font-size: 0.7rem;
		font-weight: 800;
		letter-spacing: 0.04em;
	}
	.status {
		color: var(--hp-mid);
		font-weight: 700;
	}
	/* Phones: centered modal card with backdrop scrim; tap outside or − to minimize. */
	.foe-backdrop {
		position: fixed;
		inset: 0;
		z-index: 34;
		background: rgb(6 10 14 / 0.56);
		backdrop-filter: blur(4px);
		-webkit-backdrop-filter: blur(4px);
	}
	.window {
		position: fixed;
		left: 50%;
		top: 50%;
		translate: -50% -50%;
		width: min(400px, calc(100vw - 24px));
		max-height: calc(100dvh - 32px - env(safe-area-inset-top) - env(safe-area-inset-bottom));
		overflow-y: auto;
		z-index: 35;
		box-shadow: 0 24px 60px rgb(0 0 0 / 0.7);
		gap: 10px;
		padding: 12px 14px;
		font-size: 0.8rem;
	}
	/* In the panel: no frame of its own, the foe left, its moves (or the advice) right. */
	.inpanel {
		flex: 1;
		min-height: 0;
		border: 0;
		box-shadow: none;
		padding: 14px 18px;
	}
	.inpanel header {
		padding-right: 30px; /* the panel's arrow */
	}
	.all {
		align-self: start;
		min-height: 30px;
		padding: 0 12px;
		font-size: 0.78rem;
	}
	.foe-cols,
	.foe-left,
	.foe-right {
		display: contents;
	}
	@container (min-width: 480px) {
		.inpanel {
			display: grid;
			grid-template: auto auto 1fr / minmax(0, 0.9fr) minmax(0, 1.1fr);
			gap: 10px 20px;
			padding-block: 12px;
		}
		.inpanel > :is(header, .pick, .duo),
		.inpanel .foe-left {
			grid-column: 1;
			padding-right: 0;
		}
		.inpanel :is(.foe-left, .foe-right) {
			display: flex;
			flex-direction: column;
			gap: 10px;
			min-width: 0;
		}
		.inpanel .foe-left {
			grid-row: 3;
			justify-content: space-between;
		}
		.inpanel > .duo {
			grid-row: 1 / 3;
		}
		.inpanel .foe-right {
			grid-area: 1 / 2 / 4 / 3;
			padding-right: 30px; /* the panel's arrow */
		}
		/* The moves: four equal tiles over the panel's height. */
		.inpanel .moves {
			flex: 1;
			grid-template-rows: repeat(2, minmax(0, 1fr));
			gap: 8px;
		}
		.inpanel .moves li {
			justify-content: center;
			gap: 6px;
			padding: 6px 11px;
			border: 1px solid var(--border);
			border-radius: 10px;
			background: color-mix(in srgb, var(--sunk) 70%, transparent);
		}
		.inpanel .moves .none {
			border-style: dashed;
			background: none;
			opacity: 0.6;
		}
		.inpanel .mv {
			flex-direction: column;
			align-items: flex-start;
		}
		.inpanel .mv-facts {
			display: flex;
			flex-direction: column;
			line-height: 1.35;
		}
		.inpanel .mv-facts .sep {
			display: none;
		}
		.inpanel .mv b {
			font-size: 0.95rem;
		}
		.inpanel .facts {
			grid-template-columns: 1.15fr 1fr 1fr;
			padding: 8px 0 0;
			border-bottom: 0;
		}
	}
	/* Your own, in MonStats' dialog (the container): its frame, two columns where they fit. */
	.own {
		border: 0;
		padding: 0;
		box-shadow: none;
	}
	@container (min-width: 520px) {
		.own .foe-cols {
			display: grid;
			grid-template-columns: minmax(0, 1.1fr) minmax(0, 0.9fr);
			gap: 24px;
		}
		.own :is(.foe-left, .foe-right) {
			display: flex;
			flex-direction: column;
			gap: 12px;
			min-width: 0;
		}
		.own .stats :is(th, td) {
			padding: 5px 0;
		}
		.own .stats-head {
			margin-bottom: 0;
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
		.own {
			gap: 8px;
		}
		.own .facts {
			padding: 6px 0;
		}
		.own .foe-cols :is(.foe-left, .foe-right) {
			gap: 8px;
		}
		.window {
			width: min(720px, calc(100vw - 24px));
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
		.window .foe-cols {
			display: grid;
			grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
			gap: 14px;
			align-items: start;
		}
		.window .foe-left,
		.window .foe-right {
			display: flex;
			flex-direction: column;
			gap: 8px;
			min-width: 0;
		}
		.window .facts {
			padding: 6px 0;
		}
		.window .stats-head {
			margin-bottom: -4px;
		}
		.window .moves li {
			padding: 4px 0;
		}
	}
</style>
