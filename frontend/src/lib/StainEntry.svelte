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
	{#if stain.wipe}
		<p class="serif head">
			<svg class="skull" viewBox="0 0 8 8" shape-rendering="crispEdges" aria-hidden="true">
				<path fill="currentColor" fill-rule="evenodd" d="M2 0h4v1h1v1h1v3H7v1H6v2H2V6H1V5H0V2h1V1h1zM1 2h2v2H1zM5 2h2v2H5zM3 5h2v1H3z" />
			</svg>
			{stain.mine ? 'Your' : `${stain.handle}'s`}
			{stain.wipe.over ? 'run ended here' : 'party was wiped out here'}
		</p>
		<ul class="fallen">
			{#each stain.wipe.fallen as f, i (i)}
				<li title="{f.nickname} · Lv {f.level}">
					<img src={dexSprite(f.species)} alt="" width="24" height="24" />
					<span>† {f.nickname}</span>
				</li>
			{/each}
		</ul>
	{:else}
		<p class="serif head">{stain.mine ? 'You' : stain.handle} blacked out here</p>
	{/if}
	<div class="meta">
		<span>{ago(stain.at)}</span>
		<span class="faces">
			{#each faces as face (face)}
				<button class="face" class:lit={stain.mine_face === face} disabled={stain.mine} aria-pressed={stain.mine_face === face} aria-label={face} onclick={pick(face)}>
					<img src="/faces/{face}.png" alt="" />{#if stain.reactions[face]}<span class="cnt">{stain.reactions[face]}</span>{/if}
				</button>
			{/each}
		</span>
		{#if stain.replay}<button onclick={() => playReplay(stain.id)}>Replay</button>{/if}
		{#if admin}<button class="danger" onclick={run(() => removeStain(stain.id))}>Remove</button>{/if}
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</article>

<style>
	p {
		margin: 0;
	}
	.wipe .head.serif,
	.skull {
		color: #ff8a94;
	}
	.skull {
		width: 0.7em;
		height: 0.7em;
		margin-right: 0.15em;
		filter: drop-shadow(0 0 4px rgb(239 68 82 / 0.7));
	}
	.fallen {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 0 10px;
		margin: 2px 0 0;
		padding: 0;
		list-style: none;
	}
	.fallen li {
		display: flex;
		align-items: center;
		gap: 2px;
		font-family: var(--serif);
		font-variant: small-caps;
		font-size: 0.9em;
		color: #d9a3a8;
	}
	.fallen img {
		image-rendering: pixelated;
		filter: grayscale(1) sepia(0.6) hue-rotate(-30deg) saturate(2.2) brightness(0.8);
	}
	.faces {
		display: inline-flex;
		flex-wrap: wrap;
		gap: 0;
	}
	.faces .face {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 2px;
		padding: 0 3px;
	}
	@media (pointer: coarse) {
		.faces {
			gap: 4px;
		}
		.faces .face {
			min-width: 36px;
			min-height: 36px;
			padding: 0 6px;
		}
		.face img {
			width: 18px;
			height: 18px;
		}
	}
	.face img {
		width: 14px;
		height: 14px;
		opacity: 0.45;
		filter: grayscale(0.6);
		transition:
			opacity 100ms ease,
			filter 100ms ease;
	}
	.face.lit img,
	.face:global(.cursor) img,
	.face:hover:not(:disabled) img {
		opacity: 1;
		filter: none;
	}
	/* The cursor on a face: lit and haloed instead of the box's ◆ (whose rule comes later at equal specificity). */
	.face:global(.cursor)::before {
		content: none !important;
	}
	.face:global(.cursor) img {
		filter: drop-shadow(0 0 3px #e8b65c);
	}
	.face:disabled img {
		opacity: 0.35;
	}
	.cnt {
		font-family: var(--font-num);
		font-variant: normal;
		font-variant-numeric: tabular-nums;
		font-size: 0.78em;
		letter-spacing: 0;
		color: #a99f8c;
	}
	.face.lit .cnt {
		color: #efe6d2;
	}
	.error {
		margin-top: 3px;
		color: #ff7a86;
		font-size: 0.9em;
	}
</style>
