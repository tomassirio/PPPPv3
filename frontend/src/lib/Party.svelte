<script lang="ts">
	// A party as the Party cards show it (three by two: sprite, name, level, HP), each framed by its
	// species' tier (app.css .tier-card): /play's own, and a watched Pib's on /watch. full: bigger, all six
	// slots (the empty ones faint), HP in numbers, shiny.
	import * as brain from '#lib/api.ts';
	import { tierName } from '#lib/score.ts';
	import Ball from '#lib/Ball.svelte';

	// species: the Pokédex list in National order (names and tiers); empty: the line with no Pokémon.
	let { party, species, empty, full = false }: { party: brain.Progress['party']; species: brain.DexEntry[]; empty: string; full?: boolean } = $props();

	function hpClass(hp: number, maxHp: number): string {
		if (!maxHp) return 'ok';
		const pct = (hp / maxHp) * 100;
		return pct > 50 ? 'ok' : pct > 20 ? 'mid' : 'low';
	}

	// The nickname, when it has one: the game keeps the species' own name (in capitals) otherwise.
	function nickOf(nick: string | undefined, name: string | undefined): string {
		return nick && name && nick.toUpperCase() !== name.toUpperCase() ? nick : '';
	}
</script>

<ul class="party" class:full>
	{#each party as mon, i (i)}
		{@const pct = mon.maxHp ? Math.round((mon.hp / mon.maxHp) * 100) : 0}
		{@const sp = mon.egg ? undefined : species[mon.dex - 1]}
		{@const nick = mon.egg ? '' : nickOf(mon.nick, sp?.name)}
		<li class={sp?.tier ? `tier-card tier-${sp.tier}` : ''}>
			{#if mon.egg}
				<span class="egg" aria-hidden="true"></span><b>Egg</b>
			{:else}
				{#if sp?.tier === 'S+' || sp?.tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
				{#if sp?.tier}<span class="tier-tag tier-{sp.tier}" title="{sp.tier} tier · {tierName[sp.tier]}">{sp.tier}</span>{/if}
				{#key sp?.name}<img class="pi" src={brain.dexSprite(mon.dex)} alt="" width="40" height="40" />{/key}<!-- the sprite again once the name comes -->
				<span class="mon">
					<b class="name"><Ball id={mon.ball} /><span>{nick || sp?.name || `No. ${mon.dex}`}</span>{#if mon.shiny}<i class="shiny" title="Shiny">★</i>{/if}</b>
					<small class="muted">{#if nick}{sp?.name}{' · '}{/if}Lv {mon.level}</small>
					{#if full}<small class="muted num hpn">HP {mon.hp}/{mon.maxHp}</small>{/if}
					<span class="hp" role="img" aria-label="HP {pct}%"><span class={hpClass(mon.hp, mon.maxHp)} style:width="{pct}%"></span></span>
				</span>
			{/if}
		</li>
	{:else}
		{#if !full}<li class="muted none">{empty}</li>{/if}
	{/each}
	{#if full}
		{#each { length: Math.max(0, 6 - party.length) }, i (i)}<li class="slot" aria-hidden="true"></li>{/each}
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
	.hp {
		height: 4px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--bg);
	}
	.hp span {
		display: block;
		height: 100%;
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
	.shiny {
		flex: none;
		color: #f5c542;
		font-style: normal;
	}
	/* full (Team watch): bigger, six slots wide where they fit, else three by two. */
	.full {
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 12px;
	}
	.full li {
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
	.full .hp {
		height: 6px;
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
