<script lang="ts">
	// A note in the box (social spec, "The box"): its lines, who and when, Good and Remove.
	import { goodNote, removeNote, type NoteView } from '#lib/api.ts';
	import { ago } from '#lib/ground.ts';

	let { note, admin }: { note: NoteView; admin: boolean } = $props();
	let error = $state('');

	// The live socket brings the change; only a refusal shows here.
	const run = (f: () => Promise<void>) => () => {
		error = '';
		f().catch((e) => (error = e.message));
	};
</script>

<article class="entry {note.scope}" data-side={note.side}>
	<p class="text">{note.text}</p>
	<p class="by">
		— <span class="handle">{note.handle}</span> · {ago(note.at)}{note.scope === 'team' ? ' · team' : ''} · {note.goods} found it good
	</p>
	<p class="acts">
		{#if !note.mine}
			{#if note.good}<span>You found it good</span>{:else}<button onclick={run(() => goodNote(note.id))}>Good</button>{/if}
		{/if}
		{#if note.mine || admin}<button onclick={run(() => removeNote(note.id))}>Remove</button>{/if}
		{#if error}<span class="error" role="alert">{error}</span>{/if}
	</p>
</article>

<style>
	p {
		margin: 0;
	}
	.text {
		white-space: pre-line;
		font-family: var(--font-num);
		font-size: 1.15em;
	}
	.by {
		font-size: 0.85em;
		opacity: 0.8;
	}
	.handle {
		text-transform: uppercase;
	}
	.acts {
		display: flex;
		gap: 6px;
		align-items: center;
		margin-top: 2px;
	}
	.team[data-side='magma'] .text {
		color: var(--magma-shade);
	}
	.team[data-side='aqua'] .text {
		color: var(--aqua-shade);
	}
	.error {
		color: var(--alert);
	}
</style>
