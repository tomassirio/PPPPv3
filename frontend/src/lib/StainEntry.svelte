<script lang="ts">
	// A stain in the box (social spec, "The box"): who blacked out here and when, the six faces with
	// their counts (yours lit; again takes it back; never on your own), Replay when it has one, Remove
	// for an admin only (your own blackouts stay). A USOABDNTT wipe (Nuzlocke spec, "Bloodstains") says so: deep red, a
	// skull, the fallen with their sprites.
	import { dexSprite, react, unreact, removeStain, type Face, type StainView } from '#lib/api.ts';
	import { ago } from '#lib/ground.ts';
	import { floatReaction, playReplay } from '#lib/StainMarks.svelte';
	import { untrack } from 'svelte';
	import { live } from '#lib/live.svelte.ts';

	let { stain, admin }: { stain: StainView; admin: boolean } = $props();
	const faces: Face[] = ['like', 'love', 'haha', 'wow', 'sad', 'angry'];
	let error = $state('');

	// The live socket brings the change; only a refusal shows here.
	const run = (f: () => Promise<void>) => () => {
		error = '';
		f().catch((e) => (error = e.message));
	};
	const pick = (face: Face) => run(() => (stain.mine_face === face ? unreact(stain.id) : react(stain.id, face)));

	// Reaction float (8d): a face whose count goes up floats over the screen (StainMarks draws it); yours
	// rides your side's starter, others' float bare (the stain view does not say their side).
	let before: { counts: Partial<Record<Face, number>>; mine: string } | undefined;
	$effect(() => {
		const counts = stain.reactions;
		const mine = stain.mine_face;
		untrack(() => {
			if (before)
				for (const f of faces)
					if ((counts[f] ?? 0) > (before.counts[f] ?? 0)) floatReaction(f, faces.indexOf(f), mine === f && before.mine !== f ? (live.hello?.me.side ?? undefined) : undefined);
			before = { counts: { ...counts }, mine };
		});
	});
</script>

<article class="entry" class:wipe={stain.wipe}>
	<p class="head">
		{#if stain.wipe}
			<svg class="skull" viewBox="0 0 8 8" shape-rendering="crispEdges" aria-hidden="true">
				<path fill="currentColor" fill-rule="evenodd" d="M2 0h4v1h1v1h1v3H7v1H6v2H2V6H1V5H0V2h1V1h1zM1 2h2v2H1zM5 2h2v2H5zM3 5h2v1H3z" />
			</svg>
			<span><span class="handle">{stain.mine ? 'Your' : stain.handle}</span>{stain.mine ? '' : "'s"}</span>
			<span class="sub">{stain.wipe.over ? 'run ended here' : 'party was wiped out here'} · {ago(stain.at)}</span>
		{:else}
			<span class="dot" aria-hidden="true"></span>
			<span class="handle">{stain.mine ? 'You' : stain.handle}</span>
			<span class="sub">blacked out here · {ago(stain.at)}</span>
		{/if}
	</p>
	{#if stain.wipe}
		<ul class="fallen">
			{#each stain.wipe.fallen as f, i (i)}
				<li title="{f.nickname} · Lv {f.level}">
					<img src={dexSprite(f.species)} alt="" width="32" height="32" />
					<span>† {f.nickname}</span>
				</li>
			{/each}
		</ul>
	{/if}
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
			{#if admin}<button class="danger" onclick={run(() => removeStain(stain.id))}>Remove</button>{/if}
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
	.wipe {
		margin: 0 -6px;
		padding: 5px 6px;
		border-radius: 6px;
		border: 1px solid #5c0b16;
		background: linear-gradient(180deg, rgb(92 11 22 / 0.55), rgb(40 4 10 / 0.6));
	}
	.wipe .handle,
	.skull {
		color: #ff6b78;
	}
	.wipe .sub {
		color: #d9a3a8;
	}
	.skull {
		width: 0.95em;
		height: 0.95em;
		flex-shrink: 0;
		filter: drop-shadow(0 0 4px rgb(239 68 82 / 0.7));
	}
	.fallen {
		display: flex;
		flex-wrap: wrap;
		gap: 2px 6px;
		margin: 4px 0 0;
		padding: 0;
		list-style: none;
	}
	.fallen li {
		display: flex;
		flex-direction: column;
		align-items: center;
		min-width: 40px;
		font-size: 0.78em;
		color: #e8c4c7;
	}
	.fallen img {
		image-rendering: pixelated;
		filter: grayscale(1) sepia(0.6) hue-rotate(-30deg) saturate(2.2) brightness(0.8);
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
