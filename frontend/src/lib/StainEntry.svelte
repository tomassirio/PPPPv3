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
	<p class="head">
		<span class="dot" aria-hidden="true"></span>
		<span class="handle">{stain.mine ? 'You' : stain.handle}</span>
		<span class="sub">blacked out here · {ago(stain.at)}</span>
	</p>
	<div class="acts">
		<div class="faces">
			{#each faces as face (face)}
				<button class="face" class:lit={stain.mine_face === face} disabled={stain.mine} aria-pressed={stain.mine_face === face} aria-label={face} onclick={pick(face)}>
					<img src="/faces/{face}.png" alt="" /><span class="cnt">{stain.reactions[face] ?? 0}</span>
				</button>
			{/each}
		</div>
		<div class="ops">
			{#if stain.replay}<button class="replay-btn" onclick={() => playReplay(stain.id)}>▶ Replay</button>{/if}
			{#if stain.mine || admin}<button class="danger" onclick={run(() => removeStain(stain.id))}>Remove</button>{/if}
		</div>
		{#if error}<span class="error" role="alert">{error}</span>{/if}
	</div>
</article>

<style>
	p {
		margin: 0;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 5px;
		font-size: 0.95em;
	}
	.dot {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: #ef4452;
		box-shadow: 0 0 6px rgb(239 68 82 / 0.7);
		flex-shrink: 0;
	}
	.handle {
		font-weight: 700;
		text-transform: uppercase;
		color: var(--text);
	}
	.sub {
		color: var(--muted);
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 5px;
		align-items: center;
		margin-top: 5px;
	}
	.faces {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
	}
	.ops {
		display: flex;
		gap: 4px;
		margin-left: auto;
	}
	.face {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		border-radius: 999px;
		padding: 2px 7px 2px 5px;
		background: var(--sunk);
	}
	.face.lit {
		border-color: color-mix(in srgb, var(--alert) 70%, transparent);
		background: color-mix(in srgb, var(--alert) 18%, var(--sunk));
		color: #fff;
	}
	.face img {
		width: 1.25em;
		height: 1.25em;
		opacity: 0.72;
	}
	.face.lit img,
	.face:hover:not(:disabled) img {
		opacity: 1;
	}
	.cnt {
		font-variant-numeric: tabular-nums;
		font-size: 0.92em;
	}
	.replay-btn {
		border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
		color: var(--accent-tint);
	}
	.error {
		color: var(--alert);
		font-size: 0.9em;
	}
</style>
