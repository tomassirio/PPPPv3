<script lang="ts">
	// A party as the Party cards show it (three by two: sprite, name, level, HP): /play's own, and a
	// watched Pib's on /watch.
	import * as brain from '#lib/api.ts';

	// names: species names in National order (the Pokédex's); empty: the line with no Pokémon.
	let { party, names, empty }: { party: brain.Progress['party']; names: string[]; empty: string } = $props();

	function hpClass(hp: number, maxHp: number): string {
		if (!maxHp) return 'ok';
		const pct = (hp / maxHp) * 100;
		return pct > 50 ? 'ok' : pct > 20 ? 'mid' : 'low';
	}
</script>

<ul class="party">
	{#each party as mon, i (i)}
		{@const pct = mon.maxHp ? Math.round((mon.hp / mon.maxHp) * 100) : 0}
		<li>
			{#if mon.egg}
				<span class="egg" aria-hidden="true"></span><b>Egg</b>
			{:else}
				{#key names[mon.dex - 1]}<img class="pi" src={brain.dexSprite(mon.dex)} alt="" width="40" height="40" />{/key}<!-- the sprite again once the name comes -->
				<span class="mon">
					<b>{names[mon.dex - 1] || `No. ${mon.dex}`}</b>
					<small class="muted">Lv {mon.level}</small>
					<span class="hp" role="img" aria-label="HP {pct}%"><span class={hpClass(mon.hp, mon.maxHp)} style:width="{pct}%"></span></span>
				</span>
			{/if}
		</li>
	{:else}
		<li class="muted none">{empty}</li>
	{/each}
</ul>

<style>
	.party {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	.party li {
		min-height: 52px;
		box-sizing: border-box;
		padding: 4px 8px 4px 4px;
		border-radius: 9px;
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
	.mon b {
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
</style>
