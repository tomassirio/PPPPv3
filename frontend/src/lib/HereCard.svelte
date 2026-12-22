<script lang="ts">
	// /play's dynamic panel while you walk: the zone you stand in, one line each for where you are, who holds it, how close
	// the next count is, and what playing here does (spec 2026-12-15-play-cards). The rules live on
	// /turf/rules; the zone's own page has its history and season points.
	import * as brain from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import EarnIcon from '#lib/EarnIcon.svelte';
	import Odometer from '#lib/Odometer.svelte';
	import CountRing from '#lib/CountRing.svelte';
	import ZoneBar from '#lib/ZoneBar.svelte';
	import { countdown, direction, earnsHere, holderChip, lead, nearestAtRisk, verdict } from '#lib/turf.ts';

	let {
		turf,
		standing,
		run,
		share,
		nuz = '',
		nuzKind = '',
		now
	}: {
		turf: brain.Turf | null;
		standing: { zone: string; off: boolean } | null;
		run: brain.Run | null;
		share: brain.Shares | null;
		nuz?: string;
		nuzKind?: string;
		now: number;
	} = $props();

	const zone = $derived(turf && standing ? (turf.zones.find((z) => z.id === standing!.zone) ?? null) : null);
	const atRisk = $derived(turf && run ? nearestAtRisk(turf.zones, standing?.zone ?? null, run.side) : null);
	const sideName = (s: brain.Side) => (s === 'magma' ? 'Magma' : 'Aqua');
	// How much of the day until the next count is left.
	const dayLeft = $derived(turf ? Math.min(1, Math.max(0, (Date.parse(turf.nextTick) - now) / 86_400_000)) : 0);
	const fmt = (n: number) => (Math.round(n * 10) / 10).toString();
</script>

<section class="here" class:off={standing?.off} aria-label="Where you are">
	{#if zone && run}
		{@const chip = holderChip(zone)}
		{@const pct = Math.round(zone.share * 100)}
		{@const v = verdict(zone)}
		{@const earns = earnsHere(zone, run.side)}
		<div class="head">
			{#if chip.side}<img src="/ui/{chip.side}-emblem.svg" alt="" width="52" height="52" />{/if}
			<div class="where">
				<a class="name" href="/turf/{zone.id}">{zone.name}</a>
				<p class="state">
					{#if standing?.off}<span class="muted">Not a turf zone. You were last in {zone.name}.</span>
					{:else}
						<b class="holder ink" data-side={chip.side} class:contested={chip.text === 'Contested'}>{chip.text}</b>
						{#if zone.weight > 1}<span class="weight" title="Counts as {zone.weight} zones in the map share when the season closes">Counts ×{zone.weight}</span>{/if}
						{#if nuz}<span class="nuz" data-kind={nuzKind}>{nuz}</span>{/if}
					{/if}
				</p>
			</div>
			{#if share && !standing?.off}
				{@const team = Math.max(share.side, share.you)}
				<div class="today" data-side={run.side} title="Points earned in {zone.name} since the last count">
					<p><b class="num"><Odometer value={share.you} gain={false} /></b><span>You</span></p>
					<p><b class="num">{fmt(team)}</b><span>{sideName(run.side)}</span></p>
					<i class="part" aria-hidden="true"><i style:width="{team ? (share.you / team) * 100 : 0}%"></i></i>
					<small>earned here today</small>
				</div>
			{/if}
		</div>

		<div class="blocks">
			<div>
				<div class="split">
					{#if zone.magma + zone.aqua > 0}
						<span class="ink" data-side="magma">Magma {pct}%</span><span class="ink" data-side="aqua">{100 - pct}% Aqua</span>
					{:else}<span class="muted">Nobody has points here</span>{/if}
				</div>
				<div class="bar" role="img" aria-label={zone.magma + zone.aqua > 0 ? `Magma ${pct}%, Aqua ${100 - pct}%` : 'No points yet'}>
					<ZoneBar {zone} />
				</div>
				<div class="count" class:soon={dayLeft < 1 / 24}>
					<CountRing tick={turf?.nextTick} {now} />
					<p class="when"><b class="num">{turf ? countdown(turf.nextTick, now) : '…'}</b><span class="muted">to the count</span></p>
					<p class="verdict"><b class="ink" data-side={v.side}>{v.short}</b><span class="muted">{v.rest}</span></p>
				</div>
			</div>
			<div>
				<div class="split">
					<span class="muted">Earn here</span>
				</div>
				<ul class="earns" aria-label="Points earned here">
					{#each earns.lines.filter((e) => e.pts) as e (e.label)}
						<li title={e.label}>
							<i aria-hidden="true">
								{#if e.badge}<Badge n={e.badge} size={32} />
								{:else}<EarnIcon kind={e.short === 'Catch' ? 'catch' : 'trainer'} />{/if}
							</i>
							<b class="num">+{e.pts}</b><span>{e.short}</span>
						</li>
					{/each}
					{#if earns.bonus}
						<li class="bonus" data-side={run.side} title="{earns.bonus.label}: every point you earn here">
							<i aria-hidden="true">
								<EarnIcon kind={zone.sea ? 'sea' : 'land'} />
							</i>
							<b class="num">{earns.bonus.mult}</b><span>{zone.sea ? 'At sea' : 'On land'}</span>
						</li>
					{/if}
				</ul>
			</div>
		</div>
	{:else if standing?.off === true || (turf && !standing)}
		<p class="muted">{standing ? 'Not a turf zone' : 'Waiting for your game…'}</p>
	{:else}
		<p class="muted">Loading…</p>
	{/if}

	<div class="foot">
		{#if atRisk}
			{@const l = lead(atRisk)}
			{@const dir = standing ? direction(standing.zone, atRisk.id) : ''}
			<a class="risk" href="/turf/{atRisk.id}">
				<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 4 2.5 20h19ZM12 10v4M12 17v.1" /></svg>
				<span class="muted">At risk nearby</span>
				<b>{atRisk.name}</b>
				<span class="ink" data-side={l.side}>{l.text}</span>{#if dir}<span class="muted">· {dir}</span>{/if}
				<span class="go" aria-hidden="true">→</span>
			</a>
		{:else if turf}
			<span class="muted">Nothing at risk near you.</span>
		{/if}
		<a class="rules" href="/turf/rules" title="How turf works">
			<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 7C10 5 7 4.5 3 5v13c4-.5 7 0 9 2 2-2 5-2.5 9-2V5c-4-.5-7 0-9 2ZM12 7v13" /></svg>Rules
		</a>
	</div>
</section>

<style>
	.here {
		flex: 1;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 9px;
		padding: 13px 18px 12px;
	}
	p {
		margin: 0;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
		padding-right: 30px; /* the panel's arrow */
	}
	.head img {
		flex: none;
	}
	.where {
		flex: 1;
		min-width: 0;
	}
	.where p {
		margin-top: 2px;
		font-size: 0.85rem;
	}
	.name {
		display: block;
		font-size: 1.6rem;
		font-weight: 700;
		letter-spacing: -0.02em;
		line-height: 1.2;
		color: var(--text);
		text-decoration: none;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.name:hover {
		text-decoration: underline;
	}
	.where .state {
		display: flex;
		align-items: center;
		gap: 9px;
		white-space: nowrap;
	}
	.holder {
		color: var(--text-2);
	}
	.holder[data-side] {
		color: var(--accent-tint);
	}
	.holder.contested {
		color: var(--contested);
	}
	.weight {
		padding: 0 7px;
		border-radius: 6px;
		border: 1px solid var(--border-strong);
		font-size: 0.74rem;
		color: var(--text-2);
		cursor: help;
	}
	.nuz {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		font-weight: 600;
		color: var(--accent-tint);
	}
	.nuz:is([data-kind='used'], [data-kind='encounter'], [data-kind='dupe'], [data-kind='noballs']) {
		color: var(--text-2);
	}
	.nuz[data-kind='shiny'] {
		color: var(--gold);
	}
	.blocks {
		display: grid;
		gap: 12px 26px;
	}
	/* Both halves end on one line: the count sits level with the tiles' foot. */
	.blocks > div {
		display: flex;
		flex-direction: column;
	}
	.blocks .count {
		margin-block: auto;
	}
	@container (max-width: 479px) {
		.head img {
			width: 40px;
			height: 40px;
		}
		.name {
			font-size: 1.3rem;
		}
		.today {
			gap: 0 10px;
			font-size: 0.7rem;
		}
		.today b {
			font-size: 1rem;
		}
	}
	@container (min-width: 480px) {
		.blocks {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.split {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font-size: 0.82rem;
		font-weight: 600;
	}
	.bar {
		--war-h: 14px;
		margin: 7px 0 13px;
	}
	/* The next count: a ring that runs down over the day, the time left, and what it will do here. */
	.count {
		display: flex;
		align-items: center;
		gap: 9px;
	}
	.count p {
		display: grid;
		font-size: 0.76rem;
		line-height: 1.25;
	}
	.count b {
		font-size: 1.05rem;
		white-space: nowrap;
	}
	.count .verdict {
		flex: 1;
		min-width: 0;
		text-align: right;
	}
	.count .verdict b {
		font-size: 0.9rem;
		line-height: 1.46;
	}
	.soon .when b {
		color: var(--hp-low);
		animation: soon 1s ease-in-out infinite alternate;
	}
	@keyframes soon {
		to {
			opacity: 0.55;
		}
	}
	/* One tile per way to earn; the home bonus, which multiplies them, in the side's colour. */
	.earns {
		list-style: none;
		margin: 7px 0 0;
		padding: 0;
		display: flex;
		gap: 7px;
	}
	.earns li {
		flex: 1;
		min-width: 0;
		display: grid;
		justify-items: center;
		gap: 1px;
		padding: 6px 4px;
		border: 1px solid var(--border);
		border-radius: 10px;
		background: color-mix(in srgb, var(--sunk) 70%, transparent);
		font-size: 0.76rem;
		line-height: 1.2;
		color: var(--text-2);
	}
	.earns i {
		height: 32px;
		display: grid;
		place-items: center;
	}
	.earns li > b {
		font-size: 1.15rem;
		color: var(--accent-tint);
	}
	.earns .bonus {
		border-style: dashed; /* a multiplier of the others, not one more of them */
		border-color: color-mix(in srgb, var(--accent) 60%, transparent);
	}
	@container (max-width: 559px) {
		.earns {
			gap: 5px;
		}
		.earns li > b {
			font-size: 0.9rem;
		}
		.earns li {
			padding-inline: 0;
			font-size: 0.72rem;
			white-space: nowrap;
		}
		.count {
			gap: 6px;
		}
		.count b {
			font-size: 0.92rem;
		}
		.count .verdict b {
			font-size: 0.76rem;
			line-height: 1.5;
		}
	}
	/* What you and your side earned here since the last count; the bar is your part of it. */
	.today {
		flex: none;
		display: grid;
		grid-template-columns: auto auto;
		justify-content: end;
		gap: 0 16px;
		font-size: 0.76rem;
		line-height: 1.2;
		color: var(--text-2);
	}
	.today p {
		display: flex;
		align-items: baseline;
		gap: 5px;
	}
	.today b {
		font-size: 1.25rem;
		color: var(--text);
	}
	.today p:first-child b {
		color: var(--accent-tint);
	}
	.part {
		grid-column: 1 / -1;
		height: 5px;
		margin: 4px 0;
		border-radius: 999px;
		background: var(--border);
		overflow: hidden;
	}
	.part i {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--accent);
		transition: width 600ms ease;
	}
	.today small {
		grid-column: 1 / -1;
		text-align: right;
		font-size: 0.72rem;
		color: var(--muted);
	}
	.foot {
		display: flex;
		align-items: center;
		gap: 10px;
		padding-top: 10px;
		border-top: 1px solid var(--rule);
		font-size: 0.8rem;
	}
	.risk {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 2px 6px;
		color: var(--text-2);
		text-decoration: none;
	}
	.risk svg {
		align-self: center;
		color: var(--hp-mid);
	}
	.risk b {
		color: var(--text);
	}
	.risk:hover b {
		text-decoration: underline;
	}
	.go {
		color: var(--accent-tint);
	}
	.foot > .muted {
		flex: 1;
	}
	.rules {
		flex: none;
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 30px;
		padding: 0 12px;
		border: 1px solid var(--border-strong);
		border-radius: 999px;
		background: color-mix(in srgb, var(--sunk) 70%, transparent);
		color: var(--text-2);
		font-weight: 600;
		text-decoration: none;
		transition: background 0.15s;
	}
	.rules:hover {
		background: var(--raised);
		color: var(--text);
	}
	@media (pointer: coarse) {
		.rules {
			min-height: 44px;
		}
	}
	/* Off a turf zone: the last zone dimmed by colour, not opacity, so its text keeps AA contrast. */
	.off :is(.name, .split span, .count b, .earns b) {
		color: var(--muted);
	}
	.off :is(.bar, .head img) {
		opacity: 0.5;
	}
	@media (prefers-reduced-motion: reduce) {
		.soon .when b {
			animation: none;
		}
	}
</style>
