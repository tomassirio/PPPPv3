<script lang="ts">
	// The turf war as a story before any number (rules-interactive spec, rounds 2-3): eight steps,
	// a headline, one picture and one sentence each; Back/Next, ←/→ and a swipe. Game pictures are cut from a cartridge by the brain at runtime
	// (region map, sprites, badge, Pokémon); the Poké Ball, sun and rain are our own pixel drawings.
	import * as brain from '#lib/api.ts';
	import type { Game, Rules, Zone } from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { jackpotLine, jackpots, pct, tint, x } from '#lib/rules.ts';

	let { r, zones, game, ontry }: { r: Rules; zones: Zone[]; game: Game; ontry: () => void } = $props();

	const holder = $derived(new Map(zones.map((z) => [z.id, z.holder])));
	let step = $state(0);
	let pic = $state(true); // the region map loaded
	let mon = $state(true); // the Pokémon's sprite loaded (only once some Pib has seen it)
	const steps = $derived([
		{ head: 'Zones', line: `Hoenn is split into zones: every town, route and stretch of sea. ${jackpotLine(zones)}` },
		{ head: 'Points', line: 'What you do in a zone earns your side points there: catches, trainers beaten, badges, even just playing.' },
		{ head: 'The nightly count', line: `Every night at ${r.tick} each zone goes to the side with more points in it.` },
		{
			head: 'Your colours',
			line: "The side holding a zone paints it: buildings and ground turn red for Magma, blue for Aqua, in everyone's game. Contested or unheld zones look normal."
		},
		{ head: 'Fade', line: `Points fade a little every night (×${x(r.decay)}), so keep playing where you want to hold.` },
		{
			head: 'Invasions',
			line: `See a Pib from the other side on your map? Walk up next to them and press A. Win the live battle: +${x(r.points.invasion)}, on top of the ${x(r.cap)}-a-day limit.`
		},
		{
			head: 'Ghosts',
			line: `If they're busy or away, you fight their ghost: their own team, played by the game. Beat it: +${x(r.points.ghost)}.`
		},
		{
			head: 'The season',
			line: r.seasons
				? `When the ${r.seasonTicks}-night season ends, the side holding most of the map wins. Big towns count up to ×5, and ${jackpots(zones).length ? 'this season’s ×10 zones' : 'each season’s one or two ×10 zones'} the most.`
				: "Sunday's count wins the week: the side holding most of the map."
		}
	]);
	let from = -1; // where a swipe began
	const go = (d: number) => (step = Math.max(0, Math.min(steps.length - 1, step + d)));
	function onkey(e: KeyboardEvent) {
		if (e.target instanceof HTMLElement && e.target.closest('input, select, textarea, [role="tab"]')) return;
		if (e.key === 'ArrowRight') go(1);
		if (e.key === 'ArrowLeft') go(-1);
	}
	const last = $derived(step === steps.length - 1);

	// Pixel art from rows of characters; each character a colour, '.' empty.
	const rects = (art: string[], pal: Record<string, string>) =>
		art.flatMap((row, y) => [...row].flatMap((c, x) => (pal[c] ? [{ x, y, fill: pal[c] }] : [])));
	const ball = rects(
		['....kkkk....', '..kkrrrrkk..', '.krrrrrrwrk.', '.krrrrrrrrk.', 'krrrrrrrrrrk', 'kkkkkwwkkkkk', 'kwwwkwwkwwwk', 'kwwwwkkwwwwk', '.kwwwwwwwwk.', '.kwwwwwwwwk.', '..kkwwwwkk..', '....kkkk....'],
		{ k: '#1b1b1b', r: '#e8433a', w: '#f4f1e8' }
	);
	// A small town, our own pixel art, drawn three ways: as it is, and held by each side (only the
	// buildings and the ground take the side's colour; the Pib on it stays as they are).
	const town = [
		'gggggGgggggggggggGgggggg',
		'gggtttgggRRRRRRRRRRgggGg',
		'ggtttttgRRRRRRRRRRRRgggg',
		'gtttttttRrrrrrrrrrrRgggg',
		'gtttttttwwwwwwwwwwwwgggg',
		'ggtttttgwkkwwddwwkkwgGgg',
		'gggTTgggwkkwwddwwkkwgggg',
		'gggTTgggwwwwwddwwwwwgggg',
		'gGggggggggggpppgggggggGg',
		'ggggggggggggpppggggggggg',
		'pppppppppppppppppppppppp',
		'pppppppppppppppppppppppp',
		'ggggGggggggggggggggGgggg',
		'gggggggggggggGgggggggggg',
		'ggGgggggtttgggggggggggGg',
		'gggggggtttttgggggGgggggg',
		'ggggggggtTtggggggggggggg',
		'gggggggggTgggggggggggggg'
	];
	const ground: Record<string, string> = { g: '#68b848', G: '#4f9a38', t: '#2f7a30', T: '#7a5230', R: '#d05a3a', r: '#9a3a26', w: '#ece4c8', k: '#5a8ad0', d: '#7a5230', p: '#d8c088' };
	const paint = (to: string | null) => Object.fromEntries(Object.entries(ground).map(([k, v]) => [k, to ? tint(v, to, 0.55) : v]));
	const towns = [
		{ name: 'Unheld', side: undefined, px: rects(town, paint(null)) },
		{ name: 'Magma', side: 'magma', px: rects(town, paint('#ff2a1a')) },
		{ name: 'Aqua', side: 'aqua', px: rects(town, paint('#1a7aff')) }
	];
	const pib = rects(['..hh..', '.hhhh.', '.hssh.', '..ss..', '.cccc.', 'scccs.', '.cccc.', '.b..b.', '.k..k.'], {
		h: '#f0f0f0',
		s: '#f0c090',
		c: '#3a9a4a',
		b: '#2a2a6a',
		k: '#222222'
	});

</script>

{#snippet art(px: { x: number; y: number; fill: string }[], w: number, h: number, size: number, label: string)}
	<svg viewBox="0 0 {w} {h}" width={w * size} height={h * size} role="img" aria-label={label} shape-rendering="crispEdges">
		{#each px as p, i (i)}<rect x={p.x} y={p.y} width="1" height="1" fill={p.fill} />{/each}
	</svg>
{/snippet}

<svelte:window onkeydown={onkey} />

<section class="win story" aria-label="How the turf war works" aria-roledescription="walk-through">
	<div
		class="stage"
		role="group"
		aria-label="Step {step + 1} of {steps.length}: swipe or use the arrow keys"
		aria-live="polite"
		onpointerdown={(e) => e.pointerType !== 'mouse' && (from = e.clientX)}
		onpointerup={(e) => {
			if (from >= 0 && Math.abs(e.clientX - from) > 50) go(e.clientX < from ? 1 : -1);
			from = -1;
		}}
		onpointercancel={() => (from = -1)}
	>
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
							{#each jackpots(zones) as z (z.id)}
								{@const c = centreOf(z.id)}
								{#if c}<b class="weight jackpot" style:left="{((c.x + 0.5) / W) * 100}%" style:top="{((c.y + 0.5) / H) * 100}%">×10</b>{/if}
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
						<div class="colours">
							{#each towns as t (t.name)}
								<figure>
									<svg viewBox="0 0 24 18" width="96" height="72" shape-rendering="crispEdges">
										{#each t.px as p, i (i)}<rect x={p.x} y={p.y} width="1" height="1" fill={p.fill} />{/each}
										{#each pib as p, i (i)}<rect x={p.x + 19} y={p.y + 3} width="1" height="1" fill={p.fill} />{/each}
									</svg>
									<figcaption class:ink={!!t.side} data-side={t.side}>{t.name}</figcaption>
								</figure>
							{/each}
						</div>
					{:else if step === 4}
						<div class="fade">
							{#each [0, 1, 2, 3, 4] as n (n)}
								{@const v = 40 * r.decay ** n}
								<span><i style:height="{(v / 40) * 110}px" style:--n={n}></i><b>{Math.round(v * 10) / 10}</b></span>
							{/each}
						</div>
					{:else if step === 5}
						<div class="duel big">
							<i class="walker" style:background-image="url({brain.spriteSheet(game, 'magma_m')})" style:background-position="{(2 / 8) * 100}% 0" style:transform="scaleX(-1)"></i>
							<b class="vs">VS</b>
							<i class="walker" style:background-image="url({brain.spriteSheet(game, 'aqua_m')})" style:background-position="{(2 / 8) * 100}% 0"></i>
						</div>
					{:else if step === 6}
						<div class="ghost">
							<i class="walker" style:background-image="url({brain.spriteSheet(game, 'aqua_f')})" style:background-position="0 0"></i>
							<span class="balls">{#each [0, 1, 2] as i (i)}{@render art(ball, 12, 12, 2, '')}{/each}</span>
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
				<p class="count-of label">{step + 1} / {steps.length}</p>
				<h2 class="head">{steps[step].head}</h2>
				<p class="line">{steps[step].line}</p>
			</div>
		{/key}
	</div>
	<div class="nav">
		<button type="button" onclick={() => step--} disabled={!step}>Back</button>
		<span class="dots" role="group" aria-label="Steps">
			{#each steps as s, i (i)}
				<button type="button" class="dot" aria-label="Step {i + 1}: {s.head}" aria-current={i === step ? 'step' : undefined} onclick={() => (step = i)}></button>
			{/each}
		</span>
		{#if last}
			<button type="button" class="primary" onclick={ontry}>Try the calculator →</button>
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
	.stage {
		border-radius: 10px;
		touch-action: pan-y;
		user-select: none;
	}
	.count-of {
		margin: 0;
	}
	.head {
		margin: 0;
		font-size: 1.7rem;
		line-height: 1.15;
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
		--z: 1.6;
		height: 320px;
		width: 100%;
		display: grid;
		place-items: center;
		border-radius: 12px;
		background: var(--sunk);
	}
	/* The pictures are drawn small and zoomed whole: pixel art stays crisp. */
	.pic > :not(.hoenn) {
		zoom: var(--z);
	}
	.line {
		margin: 0;
		max-width: 44ch;
		font-size: 1.3rem;
		line-height: 1.45;
		min-height: 4.4em;
	}
	.duel.big {
		gap: 1.25rem;
	}
	.vs {
		font-family: var(--font-pixel);
		font-size: 1.2rem;
		color: var(--contested);
	}
	.ghost {
		display: grid;
		justify-items: center;
		gap: 0.5rem;
	}
	.ghost .walker {
		opacity: 0.55;
		filter: grayscale(0.4) drop-shadow(0 0 6px #9fd8ff);
	}
	.balls {
		display: flex;
		gap: 4px;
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
		width: min(100%, 560px);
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

	/* 4: a held zone's colours. */
	.hoenn .jackpot {
		position: absolute;
		transform: translate(-50%, -50%);
	}
	.jackpot {
		background: var(--gold);
		border-color: #fff3c4;
		color: var(--accent-ink);
		font-weight: 700;
	}
	.colours {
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
			--z: 1;
			height: 230px;
		}
		.trio {
			gap: 0.75rem;
		}
		.colours {
			gap: 0.6rem;
		}
		.colours svg {
			width: 92px;
			height: 69px;
		}
		.dots {
			gap: 0;
		}
		.nav {
			flex-wrap: wrap;
			gap: 0.5rem;
		}
		.dots {
			order: -1;
			width: 100%;
			justify-content: center;
		}
		.nav button {
			padding: 0 0.8rem;
		}
		.head {
			font-size: 1.4rem;
		}
		.line {
			font-size: 1.08rem;
			min-height: 6em;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.frame {
			animation: none;
		}
	}
</style>
