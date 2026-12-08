<script lang="ts">
	// The bell: every alert, newest first. Opening it marks them all read.
	import * as brain from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { ago } from '#lib/alerts.ts';

	const kindName: Record<brain.Alert['kind'], string> = { dm: 'DM', mention: 'Mention', flip: 'Turf', stain: 'Stain' };
	let list = $state<brain.Alert[]>([]);
	let more = $state(false);
	let error = $state('');

	async function load(before?: number) {
		try {
			const p = await brain.alerts(before);
			list = [...list, ...p.alerts];
			more = p.alerts.length === 50;
			if (!before && p.unread > 0 && p.alerts.length) {
				await brain.readAlerts(p.alerts[0].id);
				live.unread = 0;
			}
		} catch (e) {
			error = (e as Error).message;
		}
	}
	load();
</script>

<main>
	<h1>Alerts</h1>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
	<ul>
		{#each list as a (a.id)}
			<li class:unread={!a.read}>
				<span class="kind {a.kind}">{kindName[a.kind]}</span>
				<span class="text">{a.text}</span>
				<time class="muted" datetime={a.at}>{ago(a.at, Date.now())}</time>
			</li>
		{:else}
			{#if !error}<p class="muted">Nothing yet. DMs, mentions and zones your side loses show up here.</p>{/if}
		{/each}
	</ul>
	{#if more}<button class="button" onclick={() => load(list[list.length - 1].id)}>Older</button>{/if}
</main>

<style>
	ul {
		max-width: 40rem;
		margin: 1rem 0;
		padding: 0;
		list-style: none;
	}
	li {
		padding: 12px 0;
		border-bottom: 1px solid var(--rule);
		display: flex;
		align-items: baseline;
		gap: 12px;
	}
	li.unread .text {
		font-weight: 600;
	}
	.kind {
		flex-shrink: 0;
		width: 64px;
		font-family: var(--font-label);
		font-size: 11px;
		color: var(--muted);
	}
	.kind.flip {
		color: var(--alert);
	}
	.text {
		flex: 1;
		overflow-wrap: anywhere;
	}
	time {
		font-family: var(--font-num);
		font-size: 13px;
	}
</style>
