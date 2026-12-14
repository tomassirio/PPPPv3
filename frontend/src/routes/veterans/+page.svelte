<script lang="ts">
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { live } from '#lib/live.svelte.ts';
	import { action, all, dexLine, statNames, title } from '#lib/veterans.ts';

	// Veterans: what PPPPv1 and v2 left behind. A tab per old save (AAAA's Red is everyone's; a v2
	// veteran's own Gold, Silver or Crystal), its party and boxes, what unlocks it, and Withdraw.
	let view = $state<brain.VeteransView | null>();
	let tab = $state(0);
	let picked = $state<number | null>(null);
	let busy = $state(false);
	let error = $state('');
	const load = () =>
		brain.veterans().then(
			(v) => (view = v),
			() => (view = null)
		);
	load();
	$effect(() => {
		if (live.veteransTick) untrack(load); // a milestone, or a Pokémon landed
	});

	const src = $derived(view?.sources[tab]);
	const mon = $derived(src ? all(src).find((m) => m.id === picked) : undefined);
	const act = $derived(mon && src ? action(mon, src.mons.open) : null);

	async function withdraw() {
		if (!mon || !act?.can) return;
		const ok = await ask({
			title: `Bring ${mon.name || mon.species} to Hoenn?`,
			body: 'It goes into the first free slot of your PC, with its ribbon, next time you stand free in the game.',
			ok: 'Withdraw'
		});
		if (!ok) return;
		busy = true;
		error = '';
		brain.withdrawVet(mon.id).then(
			(v) => (view = v),
			(e: Error) => (error = e.message)
		).finally(() => (busy = false));
	}
</script>

<main>
	<header>
		<div class="title">
			<p class="label">VETERANS</p>
			<h1>From the old games</h1>
		</div>
		{#if view?.veteran}<span class="chip vet">v2 veteran</span>{/if}
	</header>

	{#if view === null}
		<p class="muted">The Veterans page did not load.</p>
	{:else if view && view.sources.length === 0}
		<p class="muted">Nothing has been brought from the old games yet.</p>
	{:else if view && src}
		{#if view.sources.length > 1}
			<div class="seg" role="tablist" aria-label="Old saves">
				{#each view.sources as s, i (s.id)}
					<button role="tab" aria-selected={tab === i} onclick={() => ((tab = i), (picked = null))}>{title(s)}</button>
				{/each}
			</div>
		{/if}

		<section class="locks">
			<div class="lock" class:open={src.mons.open}>
				<strong>{src.mons.open ? 'Pokémon unlocked' : 'Pokémon locked'}</strong>
				<span class="muted">{src.mons.open ? (src.source === 'v1' ? 'Take any of them: each one is a copy, yours to keep.' : 'Take whichever you want, whenever your PC has room.') : src.mons.how}</span>
			</div>
			<div class="lock" class:open={src.dex.open}>
				<strong>{dexLine(src)}</strong>
				<span class="muted">{src.dex.open ? (src.dexAt ? 'Written into your game: seen and caught.' : 'On its way into your game: stand free on the overworld.') : src.dex.how}</span>
			</div>
		</section>

		<div class="body">
			<div class="boxes">
				<h2>Party</h2>
				<div class="grid">
					{#each src.party as m (m.id)}
						{@render tile(m)}
					{/each}
				</div>
				{#each src.boxes as box, i (i)}
					{#if box.length}
						<h2>Box {i + 1}</h2>
						<div class="grid">
							{#each box as m (m.id)}
								{@render tile(m)}
							{/each}
						</div>
					{/if}
				{/each}
			</div>

			<aside class="detail" aria-live="polite">
				{#if mon}
					<div class="who">
						<img src={brain.dexSprite(mon.dex)} alt="" width="64" height="64" />
						<div>
							<h3>{mon.egg ? 'Egg' : mon.name || mon.species}{#if mon.shiny}<span class="star" title="Shiny"> ★</span>{/if}</h3>
							<p class="muted">{mon.species}{#if mon.level} · Lv {mon.level}{/if}{#if mon.gender} · {mon.gender === 'm' ? '♂' : '♀'}{/if}</p>
						</div>
					</div>
					{#if !mon.egg}
						<p class="what">In Hoenn it will be:</p>
						<dl>
							<dt>Nature</dt><dd>{mon.nature}</dd>
							<dt>Item</dt><dd>{mon.item || 'None'}</dd>
							<dt>Moves</dt><dd>{mon.moves?.filter(Boolean).join(', ') || '—'}</dd>
							<dt>OT</dt><dd>{mon.ot}</dd>
							<dt>Ribbon</dt><dd>{mon.ribbon}</dd>
							<dt>IVs</dt><dd class="num">{mon.ivs.map((v, i) => `${statNames[i]} ${v}`).join(' · ')}</dd>
							<dt>EVs</dt><dd class="num">{mon.evs.map((v, i) => `${statNames[i]} ${v}`).join(' · ')}</dd>
						</dl>
					{/if}
					{#if act}
						<button class="primary" disabled={!act.can || busy} onclick={withdraw}>{act.label}</button>
					{/if}
					{#if !src.mons.open}<p class="muted small">{src.mons.how}</p>{/if}
					{#if error}<p class="err">{error}</p>{/if}
				{:else}
					<p class="muted">Pick a Pokémon to see what it will be in Hoenn.</p>
				{/if}
			</aside>
		</div>
	{/if}
</main>

{#snippet tile(m: brain.VetMon)}
	<button class="tile" class:on={picked === m.id} class:gone={m.state === 'hoenn'} class:egg={m.egg} aria-label={m.egg ? 'Egg' : `${m.name || m.species}, level ${m.level}`} onclick={() => (picked = m.id)}>
		<img src={brain.dexSprite(m.dex)} alt="" width="48" height="48" loading="lazy" />
		<span class="name">{m.egg ? 'Egg' : m.name || m.species}</span>
		{#if m.state === 'hoenn'}<span class="tag">in Hoenn</span>{:else if m.state}<span class="tag">{m.state === 'full' ? 'PC full' : 'on its way'}</span>{:else if m.level}<span class="lv">Lv {m.level}</span>{/if}
	</button>
{/snippet}

<style>
	main {
		padding-bottom: 2rem;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		justify-content: space-between;
		gap: 0.75rem 1.5rem;
		margin-bottom: 1.25rem;
	}
	.title p {
		margin: 0 0 0.3rem;
	}
	.vet {
		color: var(--gold);
		border-color: color-mix(in srgb, var(--gold) 45%, transparent);
	}
	.seg {
		margin-bottom: 1rem;
	}
	.locks {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr));
		gap: 0.75rem;
		margin-bottom: 1.25rem;
	}
	.lock {
		display: grid;
		gap: 0.25rem;
		padding: 0.75rem 1rem;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.lock.open {
		border-color: color-mix(in srgb, var(--ok) 45%, transparent);
	}
	.body {
		display: grid;
		grid-template-columns: 1fr minmax(16rem, 20rem);
		gap: 1.25rem;
		align-items: start;
	}
	@media (max-width: 760px) {
		.body {
			grid-template-columns: 1fr;
		}
		.detail {
			position: sticky;
			bottom: 0;
		}
	}
	h2 {
		font-size: 0.85rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
		margin: 1rem 0 0.5rem;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(5.5rem, 1fr));
		gap: 0.5rem;
	}
	.tile {
		display: grid;
		justify-items: center;
		gap: 0.15rem;
		padding: 0.4rem 0.25rem;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		color: var(--text);
		cursor: pointer;
	}
	.tile.on {
		border-color: var(--accent);
	}
	.tile.gone,
	.tile.egg {
		opacity: 0.45;
	}
	.tile img {
		image-rendering: pixelated;
	}
	.name {
		font-size: 0.8rem;
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.lv,
	.tag {
		font-size: 0.7rem;
		color: var(--muted);
	}
	.detail {
		padding: 1rem;
		border-radius: 12px;
		background: var(--raised);
		border: 1px solid var(--border);
	}
	.who {
		display: flex;
		gap: 0.75rem;
		align-items: center;
	}
	.who img {
		image-rendering: pixelated;
	}
	h3 {
		margin: 0;
	}
	.star {
		color: var(--gold);
	}
	.what {
		margin: 0.75rem 0 0.25rem;
		font-weight: 600;
	}
	dl {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 0.25rem 0.75rem;
		margin: 0 0 1rem;
		font-size: 0.85rem;
	}
	dt {
		color: var(--muted);
	}
	dd {
		margin: 0;
	}
	.primary {
		width: 100%;
	}
	.small {
		font-size: 0.8rem;
	}
	.err {
		color: var(--alert);
	}
</style>
