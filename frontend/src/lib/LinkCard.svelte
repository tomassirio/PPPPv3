<script lang="ts">
	// /play's dynamic panel while you are linked (in the Route card's place; a battle's foe card and
	// move learning still come first): the room, who is on the cable, for how long, Unplug.
	import type { LinkSession } from '#lib/api.ts';
	import { inkOf } from '#lib/tones.svelte.ts';
	import LinkKindIcon from '#lib/LinkKindIcon.svelte';

	let {
		session,
		me,
		now,
		onopen,
		onunplug
	}: { session: LinkSession; me: number | null; now: number; onopen: () => void; onunplug: () => void } = $props();

	const NAMES: Record<string, string> = { trade: 'Trade', battle: 'Single Battle', multi: 'Multi Battle', mix: 'Record Corner' };
	const WHERE: Record<string, string> = {
		trade: 'the Trade Center',
		battle: 'the Colosseum',
		multi: 'the Colosseum',
		mix: 'the Record Corner'
	};
	const minutes = $derived(Math.max(0, Math.floor((now - Date.parse(session.startedAt)) / 60000)));
</script>

<section class="link" aria-label="Link cable">
	<div class="head">
		<LinkKindIcon kind={session.kind} size={28} />
		<span class="name">{NAMES[session.kind] ?? session.kind}</span>
		<span class="linked"><i></i>Linked</span>
	</div>

	<ul class="who">
		{#each session.members as m (m.pib)}
			<li>
				<span class="num">P{m.slot + 1}</span>
				<b style:color={inkOf(m)}>{m.handle || `Pib #${m.pib}`}</b>
				{#if m.pib === me}<span class="you">you</span>{/if}
			</li>
		{/each}
	</ul>

	<p class="hint">You're at the Cable Club counter: talk to the attendant to step into {WHERE[session.kind] ?? 'the room'} together.</p>

	<div class="foot">
		<span class="muted">{minutes < 1 ? 'Plugged in just now' : `Plugged in ${minutes} min`}</span>
		<button type="button" class="open" onclick={onopen}>Cable Club ›</button>
		<button type="button" class="unplug" onclick={onunplug}>Unplug</button>
	</div>
</section>

<style>
	.link {
		--cable: #4f8df5;
		display: flex;
		flex-direction: column;
		gap: 12px;
		flex: 1;
		padding: 16px 18px;
	}
	.head {
		padding-right: 30px; /* the panel's arrow */
		display: flex;
		align-items: center;
		gap: 10px;
		min-width: 0;
	}
	.name {
		flex: 1;
		min-width: 0;
		font-size: 1.3rem;
		font-weight: 700;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.linked {
		flex: none;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 2px 10px;
		border-radius: 999px;
		font-size: 0.75rem;
		font-weight: 700;
		color: #fff;
		background: var(--cable);
	}
	.linked i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: #7fe07f;
	}
	.who {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.who li {
		display: flex;
		align-items: baseline;
		gap: 10px;
		padding: 7px 0;
		font-size: 0.92rem;
	}
	.who li + li {
		border-top: 1px solid var(--border);
	}
	.num {
		font-family: var(--font-pixel);
		font-size: 0.72rem;
		color: var(--text-2);
	}
	.you {
		font-size: 0.78rem;
		color: var(--text-2);
	}
	.hint {
		margin: 0;
		font-size: 0.82rem;
		color: var(--text-2);
	}
	.foot {
		margin-top: auto;
		display: flex;
		align-items: center;
		gap: 10px;
		padding-top: 10px;
		border-top: 1px solid var(--border);
		font-size: 0.8rem;
	}
	.foot .muted {
		flex: 1;
		color: var(--text-2);
	}
	.open,
	.unplug {
		padding: 4px 12px;
		border-radius: 999px;
		font: inherit;
		font-weight: 600;
		cursor: pointer;
	}
	.open {
		border: 1px solid color-mix(in srgb, var(--cable) 50%, var(--border));
		background: none;
		color: var(--cable);
	}
	.unplug {
		border: 0;
		background: #c8414b;
		color: #fff;
	}
</style>
