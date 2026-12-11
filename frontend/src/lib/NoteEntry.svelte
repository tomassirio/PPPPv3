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
	<div class="meta">
		<p class="by">
			<span class="handle">{note.handle}</span> · {ago(note.at)}{note.scope === 'team' ? ' · team' : ''} · {note.goods} good
		</p>
		<div class="acts">
			{#if !note.mine}
				{#if note.good}<span class="good-done">✓ Good</span>{:else}<button class="good-btn" onclick={run(() => goodNote(note.id))}>Good</button>{/if}
			{/if}
			{#if note.mine || admin}<button class="danger" onclick={run(() => removeNote(note.id))}>Remove</button>{/if}
		</div>
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</article>

<style>
	p {
		margin: 0;
	}
	.text {
		white-space: pre-line;
		font-family: var(--font-num);
		font-size: 1.08em;
		font-weight: 600;
		color: var(--text);
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px;
		margin-top: 4px;
	}
	.by {
		font-size: 0.85em;
		color: var(--muted);
	}
	.handle {
		font-weight: 700;
		text-transform: uppercase;
		color: var(--text-2);
	}
	.acts {
		display: flex;
		gap: 5px;
		align-items: center;
		margin-left: auto;
	}
	.good-btn {
		border-color: color-mix(in srgb, var(--contested) 45%, var(--border));
		color: var(--contested);
	}
	.good-done {
		font-size: 0.85em;
		font-weight: 600;
		color: var(--ok);
	}
	.team[data-side='magma'] .text {
		color: var(--magma-tint);
	}
	.team[data-side='aqua'] .text {
		color: var(--aqua-tint);
	}
	.error {
		margin-top: 3px;
		color: var(--alert);
		font-size: 0.9em;
	}
</style>
