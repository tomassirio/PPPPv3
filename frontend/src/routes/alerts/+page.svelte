<script lang="ts">
	// The bell: every alert, newest first. Opening it marks them all read.
	import * as brain from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { ago, alertHref } from '#lib/alerts.ts';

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
			{@const href = alertHref(a)}
			<li class:unread={!a.read}>
				<span class="kind {a.kind}">{kindName[a.kind]}</span>
				{#if href}<a class="text" {href}>{a.text}</a>{:else}<span class="text">{a.text}</span>{/if}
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
		max-width: 48rem;
		margin: 1.25rem 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 0.55rem;
	}
	li {
		padding: 12px 14px;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		align-items: baseline;
		gap: 12px;
	}
	li.unread {
		border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
		background: color-mix(in srgb, var(--accent) 8%, var(--panel));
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
	a.text {
		text-decoration: none;
	}
	a.text:hover {
		text-decoration: underline;
	}
	time {
		font-family: var(--font-num);
		font-size: 13px;
	}
</style>
