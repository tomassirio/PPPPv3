<script lang="ts">
	// A stain in the box (social spec, "The box"): who blacked out here and when, the six faces with
	// their counts (yours lit; again takes it back; never on your own), Replay when it has one, Remove
	// for its owner or an admin.
	import { react, unreact, removeStain, type Face, type StainView } from '#lib/api.ts';
	import { ago } from '#lib/ground.ts';
	import { playReplay } from '#lib/StainMarks.svelte';

	let { stain, admin }: { stain: StainView; admin: boolean } = $props();
	const faces: Face[] = ['like', 'love', 'haha', 'wow', 'sad', 'angry'];
	let error = $state('');

	// The live socket brings the change; only a refusal shows here.
	const run = (f: () => Promise<void>) => () => {
		error = '';
		f().catch((e) => (error = e.message));
	};
	const pick = (face: Face) => run(() => (stain.mine_face === face ? unreact(stain.id) : react(stain.id, face)));
</script>

<article class="entry">
	<p><span class="handle">{stain.mine ? 'You' : stain.handle}</span> blacked out here · {ago(stain.at)}</p>
	<p class="acts">
		{#each faces as face (face)}
			<button class="face" class:lit={stain.mine_face === face} disabled={stain.mine} aria-pressed={stain.mine_face === face} aria-label={face} onclick={pick(face)}>
				<img src="/faces/{face}.png" alt="" />{stain.reactions[face] ?? 0}
			</button>
		{/each}
		{#if stain.replay}<button onclick={() => playReplay(stain.id)}>Replay</button>{/if}
		{#if stain.mine || admin}<button onclick={run(() => removeStain(stain.id))}>Remove</button>{/if}
		{#if error}<span class="error" role="alert">{error}</span>{/if}
	</p>
</article>

<style>
	p {
		margin: 0;
	}
	.handle {
		text-transform: uppercase;
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		align-items: center;
		margin-top: 2px;
	}
	.face {
		display: inline-flex;
		align-items: center;
		gap: 2px;
	}
	.face.lit {
		border: 2px solid var(--alert); /* the box's cursor is the outline */
	}
	.face img {
		width: 1.2em;
		height: 1.2em;
		opacity: 0.6; /* the face dims, never the count: its text keeps full contrast */
	}
	.face.lit img {
		opacity: 1;
	}
	.error {
		color: var(--alert);
	}
</style>
