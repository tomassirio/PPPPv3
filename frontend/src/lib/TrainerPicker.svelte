<script lang="ts">
	// Your character in the game (in EditYou, whose styles these tiles wear): the default Brendan or May, or
	// anyone in Hoenn, by group.
	import * as brain from '#lib/api.ts';
	import type { Game, SpriteChoice } from '#lib/api.ts';

	let { game, current, onchange, onerror }: { game: Game; current: string; onchange: (sprite: string) => void; onerror: (message: string) => void } = $props();

	let choices = $state<SpriteChoice[]>([]);
	let saving = $state(false);
	let group = $state('All');
	$effect(() => {
		brain.spriteChoices(game).then((list) => (choices = list), (e) => onerror((e as Error).message));
	});
	const groups = $derived(['All', ...new Set(choices.map((c) => c.category))]);
	const shown = $derived(group === 'All' ? [{ id: '', name: 'Default' }, ...choices] : choices.filter((c) => c.category === group));

	async function pick(id: string) {
		if (saving || id === current) return;
		saving = true;
		try {
			onchange((await brain.setSprite(id)).sprite ?? '');
		} catch (e) {
			onerror((e as Error).message);
		} finally {
			saving = false;
		}
	}
</script>

<div class="groups" role="tablist" aria-label="Group">
	{#each groups as g (g)}<button type="button" role="tab" aria-selected={group === g} onclick={() => (group = g)}>{g}</button>{/each}
</div>
{#key group}
	<div class="tiles" role="radiogroup" aria-label="Your character">
		{#each choices.length ? shown : [] as c (c.id)}
			<button type="button" role="radio" aria-checked={c.id === current} onclick={() => pick(c.id)}>
				<span class="spr" style:background-image="url({brain.spriteSheet(game, c.id || 'brendan')})" aria-hidden="true"></span>
				<span class="name">{c.name}</span>
			</button>
		{/each}
	</div>
{/key}

<style>
	.name {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
</style>
