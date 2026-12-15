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
	<p class="serif text">{note.text}</p>
	<div class="meta">
		<p class="by">{note.handle} · {ago(note.at)}{note.scope === 'team' ? ' · team' : ''} · {note.goods} good</p>
		{#if !note.mine}
			{#if note.good}<span class="good-done">✓ good</span>{:else}<button onclick={run(() => goodNote(note.id))}>Good</button>{/if}
		{/if}
		{#if note.mine || admin}<button class="danger" onclick={run(() => removeNote(note.id))}>Remove</button>{/if}
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</article>

<style>
	p {
		margin: 0;
	}
	.text {
		white-space: pre-line;
	}
	.good-done {
		color: #d9b46a;
	}
	.team[data-side='magma'] .text.serif {
		color: color-mix(in srgb, var(--magma-tint) 55%, #efe6d2);
	}
	.team[data-side='aqua'] .text.serif {
		color: color-mix(in srgb, var(--aqua-tint) 55%, #efe6d2);
	}
	.error {
		margin-top: 3px;
		color: #ff7a86;
		font-size: 0.9em;
	}
</style>
