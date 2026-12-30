<script lang="ts">
	// A party as the Party cards show it (three by two: sprite, name, level, HP), each framed by its
	// species' tier (app.css .tier-card): /play's own, and a watched Pib's on /watch. full: bigger, all six
	// slots (the empty ones faint), HP in numbers, shiny. row: one row of six slots, where there is room (/play).
	// out: the personalities of those in the battle now, lit; hover: the one under the game's own cursor.
	import { flip } from 'svelte/animate';
	import { effects } from '#lib/calm.svelte.ts';
	import * as brain from '#lib/api.ts';
	import { tierName } from '#lib/score.ts';
	import Ball from '#lib/Ball.svelte';
	import MonVitals from '#lib/MonVitals.svelte';
	import { monKeys, nickOf } from '#lib/party.ts';

	// species: the Pokédex list in National order (names and tiers); empty: the line with no Pokémon.
	// onpick: each one opens something (/play: its stats); eggs do not.
	let { party, species, empty, full = false, row = false, out, hover = 0, onpick }: { party: brain.Progress['party']; species: brain.DexEntry[]; empty: string; full?: boolean; row?: boolean; out?: number[]; hover?: number; onpick?: (i: number) => void } = $props();

	const keys = $derived(monKeys(party));
</script>

<ul class="party" class:full class:row aria-label={row && !party.length ? empty : undefined}>
	{#each party as mon, i (keys[i])}
		{@const sp = mon.egg ? undefined : species[mon.dex - 1]}
		{@const nick = mon.egg ? '' : nickOf(mon.nick, sp?.name)}
		<li class={sp?.tier ? `tier-card tier-${sp.tier}` : ''} class:out={mon.personality !== undefined && out?.includes(mon.personality)} class:hov={!!hover && mon.personality === hover} animate:flip={{ duration: effects.calm ? 0 : 400 }}>
			{#if mon.egg}
				<span class="egg" aria-hidden="true"></span><b>Egg</b>
			{:else}
				{#if sp?.tier === 'S+' || sp?.tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
				{#if sp?.tier}<span class="tier-tag tier-{sp.tier}" title="{sp.tier} tier · {tierName[sp.tier]}">{sp.tier}</span>{/if}
				{#key `${sp?.name}-${mon.shiny}`}<img class="pi" src={brain.dexSprite(mon.dex, mon.shiny)} alt="" width="40" height="40" />{/key}<!-- the sprite again once the name comes -->
				<span class="mon">
					<b class="name"><Ball id={mon.ball} /><span>{nick || sp?.name || `No. ${mon.dex}`}</span>{#if mon.shiny}<i class="shiny" title="Shiny">★</i>{/if}</b>
					<small class="muted">{#if nick}{sp?.name}{' · '}{/if}Lv {mon.level}{#if row}<span class="num">{mon.hp}/{mon.maxHp}</span>{/if}</small>
					{#if full}<small class="muted num hpn">HP {mon.hp}/{mon.maxHp}</small>{/if}
					<MonVitals {mon} />
				</span>
				{#if onpick}<button type="button" class="mon-hit" aria-label="{nick || sp?.name || `No. ${mon.dex}`}: stats" onclick={() => onpick(i)}></button>{/if}
			{/if}
		</li>
	{:else}
		{#if !full && !row}<li class="muted none">{empty}</li>{/if}
	{/each}
	{#if full || row}
		{#each { length: Math.max(0, 6 - party.length) }, i (i)}<li class="slot" aria-hidden="true">{#if row}<i></i>{/if}</li>{/each}
	{/if}
</ul>
{#if full && party.length === 0}<p class="muted sr-empty">{empty}</p>{/if}
<style>
	.party {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 10px;
		padding-top: 4px; /* room for the tier tags over the top row */
	}
	.party li {
		position: relative;
		min-height: 52px;
		box-sizing: border-box;
		padding: 4px 8px 4px 4px;
		border-radius: 9px;
		--frame-bg: var(--sunk);
		background: var(--sunk);
		border: 1px solid var(--border);
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 0.78rem;
	}
	/* In the battle now: lit and lifted (outline: the tier frame keeps its border and shadow). */
	.party li.out {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
		translate: 0 -2px;
	}
	.party li {
		transition:
			translate 0.3s cubic-bezier(0.22, 1, 0.36, 1),
			background-color 0.15s;
	}
	/* Under the game's own cursor, in the battle's party screen. */
	.party li.hov {
		background: var(--cream);
		color: var(--black);
		translate: 0 -5px;
	}
	.party li.hov small {
		color: inherit;
	}
	/* Sent out: out of its ball. */
	.party li.out img {
		animation: sent-out 0.5s cubic-bezier(0.2, 1.4, 0.4, 1);
	}
	.party li.none {
		grid-column: 1 / -1;
		justify-content: center;
	}
	.party img {
		width: 40px;
		height: 40px;
		flex-shrink: 0;
	}
	.egg {
		width: 22px;
		height: 28px;
		margin: 0 9px;
		border-radius: 50% 50% 45% 45% / 60% 60% 40% 40%;
		background: #eee8d5;
	}
	.mon {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.name {
		display: flex;
		align-items: center;
		gap: 4px;
		min-width: 0;
	}
	.name span,
	.mon small {
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.mon small {
		font-size: 0.7rem;
	}
	.shiny {
		flex: none;
		color: #f5c542;
		font-style: normal;
	}
	.row .mon small {
		display: flex;
		justify-content: space-between;
		gap: 6px;
	}
	.row li {
		min-height: 64px;
	}
	@container (min-width: 620px) and (max-width: 859px) {
		.row small .num {
			display: none; /* no room by the level: the bar says it */
		}
	}
	.row .slot {
		opacity: 0.5;
		border-style: dashed;
		background: none;
		justify-content: center;
	}
	.slot i {
		width: 18px;
		height: 18px;
		border: 1.5px solid var(--border-strong);
		border-radius: 50%;
	}
	@container (min-width: 620px) {
		.row {
			grid-template-columns: repeat(6, minmax(0, 1fr));
		}
	}
	/* full (Team watch): bigger, six slots wide where they fit, else three by two. */
	.full {
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 12px;
	}
	.full li {
		--hp-h: 6px;
		min-height: 66px;
		padding: 4px 10px 4px 4px;
		gap: 8px;
		font-size: 15px;
	}
	.full img {
		width: 58px;
		height: 58px;
	}
	.full .mon small {
		font-size: 13px;
	}
	.full .slot {
		opacity: 0.35;
		border-style: dashed;
	}
	.sr-empty {
		margin: 6px 0 0;
		font-size: 14px;
	}
</style>
