<script lang="ts">
	import * as brain from '#lib/api.ts';
	import type { Game, SpriteChoice } from '#lib/api.ts';

	let {
		game,
		current = '',
		inline = false,
		onchange
	}: {
		game: Game;
		current?: string;
		inline?: boolean;
		onchange?: (sprite: string) => void;
	} = $props();

	let choices = $state<SpriteChoice[]>([]);
	let loading = $state(true);
	let saving = $state('');
	let error = $state('');
	let note = $state('');
	let category = $state('All');
	let open = $state(false);
	const expanded = $derived(inline || open);

	$effect(() => {
		loading = true;
		error = '';
		brain.spriteChoices(game).then(
			(list) => {
				choices = list;
				loading = false;
			},
			(e) => {
				error = e instanceof Error ? e.message : 'Could not load sprites';
				loading = false;
			}
		);
	});

	const categories = $derived(['All', ...new Set(choices.map((c) => c.category))]);
	const shown = $derived(category === 'All' ? choices : choices.filter((c) => c.category === category));
	const activeChoice = $derived(choices.find((c) => c.id === current));

	async function pick(id: string) {
		if (saving || id === current) return;
		saving = id || '__default__';
		error = '';
		note = '';
		try {
			const updated = await brain.setSprite(id);
			const next = updated.sprite ?? '';
			onchange?.(next);
			if (!next) {
				note = 'Reset to default Brendan / May: your game shows it the next time it draws you.';
			} else {
				const ch = choices.find((c) => c.id === next);
				note = `${ch?.name ?? next} applied: your game shows it the next time it draws you.`;
			}
		} catch (e) {
			error = e instanceof Error ? e.message : 'Could not save sprite';
		} finally {
			saving = '';
		}
	}
</script>

<section class:win={!inline} class="picker">
	<div class="head">
		<div class="preview-wrap">
			<span
				class="spr"
				style:background-image="url({brain.spriteSheet(game, current || 'brendan')})"
				aria-hidden="true"
			></span>
			<div>
				<h2>Character sprite</h2>
				<p class="muted">
					{#if activeChoice}
						Playing as <b>{activeChoice.name}</b>
					{:else}
						Default Brendan / May — pick any Hoenn character to customize your ROM.
					{/if}
				</p>
			</div>
		</div>
		<div class="actions">
			{#if current}
				<button type="button" class="reset" disabled={!!saving} onclick={() => pick('')}>Reset</button>
			{/if}
			{#if !inline}
				<button type="button" class="toggle" aria-expanded={open} onclick={() => (open = !open)}>
					{open ? 'Hide sprites' : 'Change sprite'}
				</button>
			{/if}
		</div>
	</div>

	{#if note}<p class="note" role="status">{note}</p>{/if}
	{#if error}<p class="down" role="alert">{error}</p>{/if}

	{#if expanded}
		{#if loading}
			<p class="muted">Loading sprites…</p>
		{:else}
			<div class="cats" role="tablist" aria-label="Sprite category">
				{#each categories as cat (cat)}
					<button type="button" role="tab" aria-selected={category === cat} onclick={() => (category = cat)}>{cat}</button>
				{/each}
			</div>

			<div class="grid">
				{#each shown as c (c.id)}
					{@const active = c.id === current}
					<button
						type="button"
						class="tile"
						class:active
						disabled={!!saving}
						aria-pressed={active}
						title={c.name}
						onclick={() => pick(c.id)}
					>
						<span class="spr" style:background-image="url({brain.spriteSheet(game, c.id)})" aria-hidden="true"></span>
						<span class="cname">{c.name}</span>
					</button>
				{/each}
			</div>
		{/if}
	{/if}
</section>

<style>
	.picker {
		display: grid;
		gap: 12px;
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		flex-wrap: wrap;
	}
	.preview-wrap {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}
	.preview-wrap h2 {
		margin: 0;
		font-size: 16px;
	}
	.preview-wrap p {
		margin: 2px 0 0;
		font-size: 13px;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.toggle,
	.reset {
		font: inherit;
		font-size: 13px;
		font-weight: 600;
		padding: 7px 12px;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--well);
		color: var(--ink);
		cursor: pointer;
	}
	.toggle:hover,
	.reset:hover {
		border-color: var(--accent);
	}
	.reset {
		color: var(--muted);
	}
	.note {
		margin: 0;
		font-size: 13px;
		color: var(--accent);
	}
	.cats {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.cats button {
		font: inherit;
		font-size: 12px;
		font-weight: 600;
		padding: 4px 10px;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: transparent;
		color: var(--muted);
		cursor: pointer;
	}
	.cats button[aria-selected='true'] {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--accent-ink);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(92px, 1fr));
		gap: 8px;
	}
	.tile {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		padding: 8px 6px 7px;
		border-radius: 10px;
		border: 1px solid var(--border);
		background: var(--well);
		color: var(--ink);
		font: inherit;
		cursor: pointer;
		transition: border-color 120ms ease, transform 120ms ease;
	}
	.tile:hover:not(:disabled) {
		border-color: var(--accent);
		transform: translateY(-1px);
	}
	.tile.active {
		border-color: var(--accent);
		box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 30%, transparent);
	}
	.tile:disabled {
		opacity: 0.6;
		cursor: wait;
	}
	.spr {
		width: 32px;
		height: 64px;
		flex: none;
		background-repeat: no-repeat;
		background-size: 900% 100%;
		background-position: 0 0;
		image-rendering: pixelated;
	}
	.cname {
		font-size: 11px;
		font-weight: 600;
		text-align: center;
		line-height: 1.2;
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
</style>
