<script lang="ts">
	// The turf war as a story before any number (rules-interactive spec, round 2): six steps, one
	// picture and one sentence each. Game pictures are cut from a cartridge by the brain at runtime
	// (region map, sprites, badge, Pokémon); the Poké Ball, sun and rain are our own pixel drawings.
	import * as brain from '#lib/api.ts';
	import type { Game, Rules, Zone } from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { pct, x } from '#lib/rules.ts';

	let { r, zones, game }: { r: Rules; zones: Zone[]; game: Game } = $props();

	const holder = $derived(new Map(zones.map((z) => [z.id, z.holder])));
	let step = $state(0);
	let pic = $state(true); // the region map loaded
	let mon = $state(true); // the Pokémon's sprite loaded (only once some Pib has seen it)
	const steps = $derived([
		'Hoenn is split into zones: every town, route and stretch of sea.',
		'What you do in a zone earns your side points there: catches, trainers beaten, badges, invasions, even just playing.',
		`Every night at ${r.tick} each zone goes to the side with more points in it.`,
		"The side holding a zone brings its weather to everyone's game there: Magma's sun, Aqua's rain.",
		`Points fade a little every night (×${x(r.decay)}), so keep playing where you want to hold.`,
		r.seasons
			? `When the ${r.seasonTicks}-night season ends, the side holding most of the map wins. Big towns count up to ×5.`
			: "Sunday's count wins the week: the side holding most of the map."
	]);
	const last = $derived(step === steps.length - 1);

	// Pixel art from rows of characters; each character a colour, '.' empty.
	const rects = (art: string[], pal: Record<string, string>) =>
		art.flatMap((row, y) => [...row].flatMap((c, x) => (pal[c] ? [{ x, y, fill: pal[c] }] : [])));
	const ball = rects(
		['....kkkk....', '..kkrrrrkk..', '.krrrrrrwrk.', '.krrrrrrrrk.', 'krrrrrrrrrrk', 'kkkkkwwkkkkk', 'kwwwkwwkwwwk', 'kwwwwkkwwwwk', '.kwwwwwwwwk.', '.kwwwwwwwwk.', '..kkwwwwkk..', '....kkkk....'],
		{ k: '#1b1b1b', r: '#e8433a', w: '#f4f1e8' }
	);
	const sun = rects(
		['......y......', '..y...y...y..', '...y.....y...', '.....ooo.....', '....ooooo....', 'yy.ooowooo.yy', '...oooooooo..', '....ooooo....', '.....ooo.....', '...y.....y...', '..y...y...y..', '......y......'],
		{ y: '#ffd24a', o: '#ff9a2a', w: '#fff3b0' }
	);
	const rain = rects(
		['....ggggg....', '..ggggggggg..', '.gggwwggggggg', 'ggggggggggggg', '.ggggggggggg.', '.............', '..b...b...b..', '.b...b...b...', '...b...b...b.', '..b...b...b..'],
		{ g: '#8da3b4', w: '#c9d6df', b: '#4fb8ff' }
	);

</script>

{#snippet art(px: { x: number; y: number; fill: string }[], w: number, h: number, size: number, label: string)}
	<svg viewBox="0 0 {w} {h}" width={w * size} height={h * size} role="img" aria-label={label} shape-rendering="crispEdges">
		{#each px as p, i (i)}<rect x={p.x} y={p.y} width="1" height="1" fill={p.fill} />{/each}
	</svg>
{/snippet}

<section class="win story" aria-labelledby="h-story" aria-roledescription="walk-through">
	<h2 id="h-story">How the turf war works, in six steps</h2>
	<div class="stage" aria-live="polite">
		{#key step}
			<div class="frame">
				<div class="pic" aria-hidden="true">
					{#if step === 0}
						<div class="hoenn" class:pic={pic} style:--w={W} style:--h={H}>
							<img src={brain.regionMap} alt="" onerror={() => (pic = false)} />
							{#each grid as row, y (y)}
								{#each row as id, cx (cx)}
									<i class:z={!!id} data-side={(id && holder.get(id)) || undefined}></i>
								{/each}
							{/each}
						</div>
					{:else if step === 1}
						<div class="trio">
							<figure>
								<span class="catch" class:alone={!mon}>
									{#if mon}<img class="px" src={brain.dexSprite(263)} alt="" width="64" height="64" onerror={() => (mon = false)} />{/if}
									{@render art(ball, 12, 12, 5, 'Poké Ball')}
								</span>
								<figcaption>Catch +{x(r.points.catch)}</figcaption>
							</figure>
							<figure>
								<span class="duel">
									<i class="walker" style:background-image="url({brain.spriteSheet(game, 'brendan')})" style:background-position="{(2 / 8) * 100}% 0" style:transform="scaleX(-1)"></i>
									<b>!</b>
									<i class="walker" style:background-image="url({brain.spriteSheet(game, 'youngster')})" style:background-position="{(2 / 8) * 100}% 0"></i>
								</span>
								<figcaption>Trainer +{x(r.points.trainer)}</figcaption>
							</figure>
							<figure>
								<span class="badge"><Badge n={1} size={64} /></span>
								<figcaption>Badge +{x(r.points.badge)}</figcaption>
							</figure>
						</div>
					{:else if step === 2}
						<div class="count">
							<span class="stack" data-side="magma"><i style:height="72px"></i><b>12</b></span>
							<span class="stack" data-side="aqua"><i style:height="48px"></i><b>8</b></span>
							<span class="arrow">→</span>
							<span class="tile" data-side="magma"><img src="/ui/magma.png" alt="" width="64" height="64" /></span>
						</div>
					{:else if step === 3}
						<div class="weather">
							<figure data-side="magma">{@render art(sun, 13, 12, 6, 'Sun')}<figcaption class="ink" data-side="magma">Magma: sun</figcaption></figure>
							<figure data-side="aqua">{@render art(rain, 13, 10, 6, 'Rain')}<figcaption class="ink" data-side="aqua">Aqua: rain</figcaption></figure>
						</div>
					{:else if step === 4}
						<div class="fade">
							{#each [0, 1, 2, 3, 4] as n (n)}
								{@const v = 40 * r.decay ** n}
								<span><i style:height="{(v / 40) * 110}px" style:--n={n}></i><b>{Math.round(v * 10) / 10}</b></span>
							{/each}
						</div>
					{:else}
						<div class="close">
							<div class="legends">
								<img class="px" src={brain.reportSprite(383)} alt="" width="96" height="96" />
								<img class="px flip" src={brain.reportSprite(382)} alt="" width="96" height="96" />
							</div>
							<div class="bar share" style:--m={58} style:--a={34}></div>
							<p class="shares"><span class="ink" data-side="magma">Magma {pct(0.58)}</span><span class="ink" data-side="aqua">{pct(0.34)} Aqua</span></p>
						</div>
					{/if}
				</div>
				<p class="line">{steps[step]}</p>
			</div>
		{/key}
	</div>
	<div class="nav">
		<button type="button" onclick={() => step--} disabled={!step}>Back</button>
		<span class="dots" role="group" aria-label="Steps">
			{#each steps as _, i (i)}
				<button type="button" class="dot" aria-label="Step {i + 1}" aria-current={i === step ? 'step' : undefined} onclick={() => (step = i)}></button>
			{/each}
		</span>
		{#if last}
			<a class="button primary" href="#calc">Try it ↓</a>
		{:else}
			<button type="button" class="primary" onclick={() => step++}>Next</button>
		{/if}
	</div>
</section>

<style>
	.story {
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
	}
	.story h2 {
		margin: 0;
		font-size: 1.1rem;
	}
	.stage {
		border-radius: 10px;
	}
	.frame {
		display: grid;
		gap: 0.75rem;
		justify-items: center;
		text-align: center;
		animation: show 260ms var(--in) both;
	}
	@keyframes show {
		from {
			opacity: 0;
			transform: translateX(12px);
		}
	}
	.pic {
		height: 190px;
		width: 100%;
		display: grid;
		place-items: center;
	}
	.line {
		margin: 0;
		max-width: 46ch;
		font-size: 1.02rem;
		line-height: 1.45;
		min-height: 3em;
	}
	.nav {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
	}
	.dots {
		display: flex;
		gap: 4px;
	}
	.dot {
		min-height: 0;
		width: 24px;
		height: 24px;
		padding: 0;
		border: 0;
		background: none;
		display: grid;
		place-items: center;
	}
	.dot::after {
		content: '';
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--border-strong);
	}
	.dot[aria-current='step']::after {
		background: var(--accent);
		width: 20px;
		border-radius: 4px;
	}
	.dot:hover:not(:disabled) {
		background: none;
	}
	.px,
	svg,
	.walker {
		image-rendering: pixelated;
	}
	figure {
		margin: 0;
		display: grid;
		justify-items: center;
		gap: 0.4rem;
	}
	figcaption {
		font-family: var(--font-label);
		font-size: 0.75rem;
		color: var(--text-2);
	}

	/* 1: Hoenn's zones over the cartridge's region map. */
	.hoenn {
		position: relative;
		width: min(100%, 340px);
		aspect-ratio: var(--w) / var(--h);
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		grid-template-rows: repeat(var(--h), 1fr);
		border-radius: 6px;
		overflow: hidden;
	}
	.hoenn img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
	}
	.hoenn:not(.pic) img {
		display: none;
	}
	.hoenn i {
		position: relative;
	}
	.hoenn i.z {
		outline: 1px solid color-mix(in srgb, var(--text) 35%, transparent);
		outline-offset: -1px;
		background: color-mix(in srgb, var(--text) 10%, transparent);
	}
	.hoenn i.z[data-side] {
		background: color-mix(in srgb, var(--accent) 60%, transparent);
	}

	/* 2: the things that earn. */
	.trio {
		display: flex;
		align-items: end;
		justify-content: center;
		gap: clamp(1rem, 5vw, 3rem);
	}
	.catch {
		position: relative;
		display: grid;
		place-items: end center;
		height: 110px;
	}
	.catch.alone svg {
		position: static;
	}
	.catch svg {
		position: absolute;
		right: -14px;
		bottom: 0;
	}
	.duel {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		height: 110px;
	}
	.duel b {
		font-family: var(--font-pixel);
		color: var(--contested);
		font-size: 1.4rem;
	}
	.walker {
		width: 48px;
		height: 96px;
		background-size: 900% 100%;
		background-repeat: no-repeat;
	}
	.badge {
		display: grid;
		place-items: center;
		height: 110px;
	}

	/* 3: the count. */
	.count {
		display: flex;
		align-items: end;
		gap: 0.9rem;
	}
	.stack {
		display: grid;
		justify-items: center;
		gap: 4px;
	}
	.stack i {
		width: 36px;
		border-radius: 4px 4px 0 0;
		background: var(--accent);
	}
	.stack b {
		font-family: var(--font-label);
		color: var(--accent-tint);
	}
	.arrow {
		align-self: center;
		font-size: 1.6rem;
		color: var(--muted);
	}
	.tile {
		width: 96px;
		height: 96px;
		border-radius: 10px;
		display: grid;
		place-items: center;
		background: color-mix(in srgb, var(--accent) 30%, var(--sunk));
		border: 2px solid var(--accent);
		align-self: center;
	}
	.tile img {
		image-rendering: pixelated;
	}

	/* 4: weather. */
	.weather {
		display: flex;
		gap: clamp(1.5rem, 8vw, 4rem);
		align-items: end;
	}

	/* 5: fading points. */
	.fade {
		display: flex;
		align-items: end;
		gap: 10px;
		height: 150px;
	}
	.fade span {
		display: grid;
		justify-items: center;
		gap: 4px;
	}
	.fade i {
		width: 30px;
		border-radius: 4px 4px 0 0;
		background: color-mix(in srgb, var(--accent) calc(100% - var(--n) * 15%), var(--sunk));
	}
	.fade b {
		font-family: var(--font-label);
		font-size: 0.7rem;
		color: var(--muted);
	}

	/* 6: the season's close. */
	.close {
		width: min(100%, 340px);
		display: grid;
		gap: 0.5rem;
	}
	.legends {
		display: flex;
		justify-content: space-between;
	}
	.flip {
		transform: scaleX(-1);
	}
	.shares {
		margin: 0;
		display: flex;
		justify-content: space-between;
		font-weight: 700;
	}
	@media (max-width: 767px) {
		.pic {
			height: 170px;
		}
		.line {
			font-size: 0.95rem;
			min-height: 4.4em;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.frame {
			animation: none;
		}
	}
</style>
