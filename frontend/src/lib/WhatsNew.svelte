<script lang="ts">
	// Settings' What's new (8e): the running version and the newest changes from
	// whatsnew.ts, New until seen here; the older ones folded under their dates.
	import { onMount } from 'svelte';
	import { markSeen, newsDay, unseen, whatsNew, type News } from './whatsnew.ts';

	let { version = '' }: { version?: string } = $props();
	const fresh = unseen();
	onMount(markSeen);
</script>

{#snippet lines(n: News)}
	<ul>{#each n.lines as l (l)}<li>{l}</li>{/each}</ul>
{/snippet}
{#if whatsNew[0]}
	<section class="paper latest">
		<header>
			<h3>{newsDay(whatsNew[0].date)}</h3>
			{#if fresh}<span class="new">New</span>{/if}
		</header>
		{@render lines(whatsNew[0])}
	</section>
{/if}
{#each whatsNew.slice(1) as n (n.date)}
	<details name="news">
		<summary>{newsDay(n.date)}</summary>
		{@render lines(n)}
	</details>
{/each}
{#if version}<small>Version {version}</small>{/if}

<style>
	h3,
	ul {
		margin: 0;
	}
	/* The newest: a sheet torn off, pinned up crooked. */
	.latest {
		padding: 2.2rem 2.2rem 2.6rem;
		rotate: -1deg;
		background: var(--cream);
		clip-path: polygon(0 14px, 9% 2px, 21% 16px, 34% 4px, 47% 17px, 58% 0, 71% 14px, 83% 3px, 92% 16px, 100% 6px, 99% 97%, 88% 100%, 74% 96%, 60% 100%, 44% 97%, 28% 100%, 12% 96%, 1% 100%);
	}
	header {
		display: flex;
		align-items: center;
		gap: 1rem;
		margin-bottom: 1.2rem;
	}
	h3 {
		font: 400 clamp(2.4rem, 5vw, 3.8rem) / 1 var(--poster);
		letter-spacing: -0.03em;
	}
	.new {
		padding: 0.35rem 0.7rem;
		rotate: 5deg;
		background: var(--accent);
		color: var(--black);
		font: 400 1.1rem/1 var(--poster);
	}
	ul {
		display: grid;
		gap: 0.7rem;
		padding: 0;
		list-style: none;
		font-weight: 600;
		line-height: 1.45;
	}
	li {
		position: relative;
		padding-left: 1.6rem;
	}
	li::before {
		content: '';
		position: absolute;
		left: 0;
		top: 0.35em;
		width: 0.7em;
		height: 0.7em;
		rotate: 45deg;
		background: var(--accent);
	}
	details {
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	details ul {
		padding: 0.2rem 1.8rem 1.4rem;
		font-size: 0.92rem;
	}
	summary {
		padding: 0.8rem 1.6rem 0.95rem;
		font: 400 1.5rem/1 var(--poster);
		list-style: none;
		cursor: pointer;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	summary:hover {
		background: #2b1d28;
	}
	summary:focus-visible {
		outline-offset: -4px;
	}
	small {
		width: fit-content;
		padding: 0.35rem 0.6rem;
		background: var(--black);
		color: var(--cream);
	}
	@media (max-width: 767px) {
		.latest {
			padding: 1.8rem 1.3rem 2.2rem;
		}
	}
</style>
