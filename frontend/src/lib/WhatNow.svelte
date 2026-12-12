<script lang="ts">
	import { live } from '#lib/live.svelte.ts';
	import { closeGuide, guide } from '#lib/whatnow.svelte.ts';

	// What now?: the brain's next story step for this save (guide/steps.yaml).
	const w = $derived(live.whatNow);

</script>

{#if guide.open}
	<section class="whatnow" aria-live="polite">
		<header>
			<h2>What now?</h2>
			<button type="button" aria-label="Close What now?" onclick={() => closeGuide(w?.step)}>✕</button>
		</header>
		{#if !w}
			<p class="muted">Play a little and it shows up here.</p>
		{:else}
			{#if w.stuck}<p class="lead">Been a while. Here's what's next:</p>{/if}
			<p class="say">{w.text}</p>
		{/if}
	</section>
{/if}

<style>
	.whatnow {
		display: grid;
		gap: 0.4rem;
		padding: 0.85rem 1rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		border-left: 3px solid var(--accent);
		box-sizing: border-box;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	h2,
	p {
		margin: 0;
	}
	h2 {
		font-size: 0.95rem;
	}
	header button {
		min-height: 32px;
		padding: 0 0.5rem;
	}
	.lead {
		color: var(--muted);
		font-size: 0.85rem;
	}
	.say {
		color: var(--text-2);
		overflow: auto; /* a short phone's strip: the text scrolls, the close button stays */
		max-height: min(8rem, 30cqh);
	}
</style>
