<script lang="ts">
	// Settings' What's new (canvas SettingsDesk, 8e): the running version and the newest changes from
	// whatsnew.ts, New until seen here; older entries behind "Earlier".
	import { onMount } from 'svelte';
	import { markSeen, unseen, whatsNew, type News } from './whatsnew.ts';

	let { version = '' }: { version?: string } = $props();
	const fresh = unseen();
	onMount(markSeen);
	const day = (d: string) => new Date(d + 'T12:00:00').toLocaleDateString([], { day: 'numeric', month: 'short' });
</script>

<div class="head">
	<h2>What's new {#if version}<span class="muted">{version}</span>{/if}</h2>
	{#if fresh}<span class="new">New</span>{/if}
</div>
{#snippet news(n: News)}
	<small class="label muted">{day(n.date)}</small>
	<ul>{#each n.lines as l (l)}<li>{l}</li>{/each}</ul>
{/snippet}
{#if whatsNew[0]}{@render news(whatsNew[0])}{/if}
{#if whatsNew.length > 1}
	<details>
		<summary class="muted">Earlier</summary>
		{#each whatsNew.slice(1) as n (n.date)}{@render news(n)}{/each}
	</details>
{/if}

<style>
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
	}
	h2 span {
		font-weight: 400;
	}
	.new {
		padding: 2px 8px;
		border-radius: 999px;
		background: var(--accent);
		color: var(--accent-ink);
		font-size: 0.7rem;
		font-weight: 700;
	}
	ul {
		margin: 0;
		padding: 0 0 0 1.1rem;
		display: flex;
		flex-direction: column;
		gap: 0.3rem;
		font-size: 0.85rem;
		line-height: 1.45;
		color: var(--text-2);
	}
	small {
		display: block;
		margin: 0.4rem 0 0.2rem;
	}
	details {
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
	}
	summary {
		cursor: pointer;
		font-size: 0.85rem;
		margin-bottom: 0.5rem;
	}
</style>
