<script lang="ts">
	// The turf war told by Cinder and Reef (rulestalk.ts chapters): a picture for each chapter, moving with its lines.
	// Game pictures are cut from a cartridge by the brain at runtime; the rest is ours.
	import * as brain from '#lib/api.ts';
	import type { Game, Rules, Side, Zone } from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { jackpots, pct, x } from '#lib/rules.ts';
	import { chapters } from '#lib/rulestalk.ts';
	import RulesLesson from '#lib/RulesLesson.svelte';

	let { r, zones, side, other, onother, onclose }: { r: Rules; zones: Zone[]; side: Side | null; other?: string; onother?: () => void; onclose: () => void } = $props();

	let game = $state<Game>('emerald');
	brain.run().then((v) => v && (game = v.game), () => {});
	const holder = $derived(new Map(zones.map((z) => [z.id, z.holder])));
	let mapped = $state(true); // the region map loaded
	let mon = $state(true); // the Pokémon's sprite loaded (only once some Pib has seen it)

	// Pixel art from rows of characters; each character a colour, '.' empty.
	const rects = (art: string[], pal: Record<string, string>) =>
		art.flatMap((row, y) => [...row].flatMap((c, x) => (pal[c] ? [{ x, y, fill: pal[c] }] : [])));
	const ball = rects(
		['....kkkk....', '..kkrrrrkk..', '.krrrrrrwrk.', '.krrrrrrrrk.', 'krrrrrrrrrrk', 'kkkkkwwkkkkk', 'kwwwkwwkwwwk', 'kwwwwkkwwwwk', '.kwwwwwwwwk.', '.kwwwwwwwwk.', '..kkwwwwkk..', '....kkkk....'],
		{ k: '#1b1b1b', r: '#e8433a', w: '#f4f1e8' }
	);
	// When a zone's cell lights up on the map: from the west, a little uneven.
	const wake = (cx: number, y: number) => cx * 34 + ((cx * 37 + y * 11) % 7) * 30;
</script>

{#snippet art(px: { x: number; y: number; fill: string }[], w: number, h: number, size: number, label: string)}
	<svg viewBox="0 0 {w} {h}" width={w * size} height={h * size} role="img" aria-label={label} shape-rendering="crispEdges">
		{#each px as p, i (i)}<rect x={p.x} y={p.y} width="1" height="1" fill={p.fill} />{/each}
	</svg>
{/snippet}

{#snippet walker(sprite: string, frame = 2, flip = false)}
	<i class="walker" class:flip style:background-image="url({brain.spriteSheet(game, sprite)})" style:background-position="{(frame / 8) * 100}% 0"></i>
{/snippet}

<RulesLesson told={chapters(r, zones, side)} side={side ?? 'magma'} label="Turf rules" {other} {onother} {onclose}>
	{#snippet pic(key, beat)}
	{#if key === 'zones'}
		<div class="hoenn" class:pic-on={mapped} style:--w={W} style:--h={H}>
			<img src={brain.regionMap} alt="" onerror={() => (mapped = false)} />
			{#each grid as row, y (y)}
				{#each row as id, cx (cx)}
					<i class:z={!!id} data-side={(id && holder.get(id)) || undefined} style:--d="{wake(cx, y)}ms"></i>
				{/each}
			{/each}
			{#if beat > 0}
				{#each jackpots(zones) as z (z.id)}
					{@const c = centreOf(z.id)}
					{#if c}<b class="weight jackpot ten" style:left="{((c.x + 0.5) / W) * 100}%" style:top="{((c.y + 0.5) / H) * 100}%">×10</b>{/if}
				{/each}
			{/if}
		</div>
	{:else if key === 'points'}
		<div class="trio">
			<figure>
				<b class="fly">+{x(r.points.catch)}</b>
				<span class="catch" class:alone={!mon}>
					{#if mon}<img class="px" src={brain.dexSprite(263)} alt="" width="64" height="64" onerror={() => (mon = false)} />{/if}
					{@render art(ball, 12, 12, 5, 'Poké Ball')}
				</span>
				<figcaption>Catch</figcaption>
			</figure>
			<figure>
				<b class="fly">+{x(r.points.trainer)}</b>
				<span class="duel">{@render walker('brendan', 2, true)}<b>!</b>{@render walker('youngster')}</span>
				<figcaption>Trainer</figcaption>
			</figure>
			<figure>
				<b class="fly">+{x(r.points.badge)}</b>
				<span class="badge"><Badge n={1} size={64} /></span>
				<figcaption>Badge</figcaption>
			</figure>
		</div>
	{:else if key === 'count'}
		{@const tie = beat > 0}
		<div class="count">
			<span class="stack" data-side="magma"><i style:height="{tie ? 72 : 96}px"></i><b>{tie ? 9 : 12}</b></span>
			<span class="stack" data-side="aqua"><i style:height="72px"></i><b>9</b></span>
			<span class="arrow">→</span>
			{#key tie}<span class="tile" data-side={tie ? 'aqua' : 'magma'}><span class="emb" data-side={tie ? 'aqua' : 'magma'}></span><small>{tie ? 'Tie: Aqua held it' : 'Magma takes it'}</small></span>{/key}
		</div>
	{:else if key === 'colours'}
		<div class="town">
			{#each [null, 'magma', 'aqua'] as const as k (k)}
				<img src={brain.zoneScene('verdanturf', k)} alt="" class={k ?? 'own'} class:show={!k || (k === 'magma' ? beat === 0 : beat === 1)} />
			{/each}
			{@render walker('brendan', 0)}
		</div>
	{:else if key === 'fade'}
		<div class="fade">
			{#each [0, 1, 2, 3, 4] as n (n)}
				{@const v = 40 * r.decay ** n + (beat && n === 4 ? 10 : 0)}
				<span class:stomp={beat > 0 && n === 4}><b>{Math.round(v * 10) / 10}</b><i style:height="{(v / 40) * 110}px" style:--n={beat && n === 4 ? 0 : n}></i><small>{n ? `+${n}` : 'Tonight'}</small></span>
			{/each}
		</div>
	{:else if key === 'invasions'}
		<div class="duel big">
			<span class="in-l">{@render walker('magma_m', 2, true)}</span>
			<b class="vs">VS</b>
			<span class="in-r">{@render walker('aqua_m')}</span>
			<b class="fly late">+{x(r.points.invasion)}</b>
		</div>
	{:else if key === 'ghosts'}
		<div class="ghost">
			<b class="fly late">+{x(r.points.ghost)}</b>
			{@render walker(beat ? 'magma_f' : 'aqua_f', 0)}
			<span class="balls">{#each [0, 1, 2] as i (i)}{@render art(ball, 12, 12, 2, '')}{/each}</span>
			{#if beat}<b class="zzz">Z z z</b>{/if}
		</div>
	{:else}
		<div class="close">
			<div class="legends">
				<img class="px" src={brain.reportSprite(383)} alt="" width="96" height="96" />
				<img class="px flip" src={brain.reportSprite(382)} alt="" width="96" height="96" />
			</div>
			<div class="race"><i data-side="magma" style:--to="58%"></i><i data-side="aqua" style:--to="34%"></i></div>
			<p class="shares"><span class="ink" data-side="magma">Magma {pct(0.58)}</span><span class="ink" data-side="aqua">{pct(0.34)} Aqua</span></p>
		</div>
	{/if}
	{/snippet}
</RulesLesson>

<style>
	/* drawn small: RulesLesson says how large */
	.trio,
	.count,
	.fade,
	.duel.big,
	.ghost,
	.close {
		scale: var(--fit);
	}
	.px,
	svg,
	.walker {
		image-rendering: pixelated;
	}
	figure {
		position: relative;
		margin: 0;
		display: grid;
		justify-items: center;
		gap: 0.4rem;
		animation: pop 420ms cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	figure:nth-child(2) {
		animation-delay: 550ms;
	}
	figure:nth-child(3) {
		animation-delay: 1100ms;
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(14px) scale(0.7);
		}
	}
	figcaption {
		font-size: 0.7rem;
		font-weight: 600;
		color: var(--text-2);
	}
	/* Points float up off what earned them. */
	.fly {
		position: absolute;
		z-index: 2;
		top: -4px;
		right: -6px;
		color: var(--gold);
		font-size: 1.05rem;
		text-shadow: 0 2px 4px #000;
		animation: fly 900ms 500ms ease-out both;
	}
	figure:nth-child(2) .fly {
		animation-delay: 1050ms;
	}
	figure:nth-child(3) .fly {
		animation-delay: 1600ms;
	}
	@keyframes fly {
		from {
			opacity: 0;
			transform: translateY(26px) scale(0.6);
		}
	}

	/* Zones: Hoenn wakes up cell by cell. */
	.hoenn {
		position: relative;
		width: min(100cqw - 18px, calc(var(--pic) * 28 / 15));
		aspect-ratio: var(--w) / var(--h);
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		grid-template-rows: repeat(var(--h), 1fr);
		overflow: hidden;
	}
	.hoenn img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		filter: saturate(0.6) brightness(0.65);
	}
	.hoenn:not(.pic-on) img {
		display: none;
	}
	.hoenn i {
		position: relative;
	}
	.hoenn i.z {
		outline: 1px solid rgb(255 255 255 / 0.2);
		outline-offset: -1px;
		background: rgb(255 255 255 / 0.12);
		animation: wake 520ms var(--d) ease-out both;
	}
	.hoenn i.z[data-side] {
		background: color-mix(in srgb, var(--accent) 66%, transparent);
	}
	@keyframes wake {
		0% {
			opacity: 0;
		}
		45% {
			opacity: 1;
			filter: brightness(2.2);
		}
	}
	.ten {
		position: absolute;
		translate: -50% -50%;
		font-size: 12px;
		padding: 1px 7px;
		animation: ten 700ms cubic-bezier(0.3, 1.7, 0.5, 1) both;
	}
	@keyframes ten {
		from {
			opacity: 0;
			transform: scale(3) rotate(-14deg);
		}
	}

	.trio {
		display: flex;
		align-items: end;
		gap: 1.5rem;
	}
	.catch {
		position: relative;
		display: grid;
		place-items: end center;
		height: 110px;
	}
	.catch svg {
		position: absolute;
		right: -14px;
		bottom: 0;
	}
	.catch.alone svg {
		position: static;
	}
	.duel {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		height: 110px;
	}
	.duel > b:not(.fly) {
		color: var(--contested);
		font-family: var(--font-pixel);
		font-size: 1.3rem;
	}
	.walker {
		display: block;
		width: 48px;
		height: 96px;
		background-size: 900% 100%;
		background-repeat: no-repeat;
	}
	.flip {
		transform: scaleX(-1);
	}
	.badge {
		display: grid;
		place-items: center;
		height: 110px;
	}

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
		width: 38px;
		border-radius: 5px 5px 0 0;
		background: linear-gradient(var(--accent-tint), var(--accent));
		transition: height 500ms cubic-bezier(0.3, 1.4, 0.5, 1);
		animation: grow 900ms cubic-bezier(0.3, 1.2, 0.5, 1) both;
		transform-origin: bottom;
	}
	@keyframes grow {
		from {
			transform: scaleY(0);
		}
	}
	.stack b {
		color: var(--accent-tint);
	}
	.arrow {
		align-self: center;
		font-size: 1.6rem;
		color: var(--muted);
	}
	.tile {
		align-self: center;
		width: 112px;
		height: 104px;
		border-radius: 12px;
		display: grid;
		place-items: center;
		align-content: center;
		gap: 4px;
		background: color-mix(in srgb, var(--accent) 26%, var(--sunk));
		border: 2px solid var(--accent);
		animation: ten 600ms 700ms cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	.tile small {
		font-size: 0.62rem;
		font-weight: 700;
	}

	/* Your colours: one town off the cartridge, washed over from the left by whoever holds it. */
	.town {
		position: relative;
		height: min(100%, (100cqw - 18px) / 1.5);
		aspect-ratio: 3 / 2;
		overflow: hidden;
	}
	.town img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		clip-path: inset(0 100% 0 0);
		transition: clip-path 900ms 350ms cubic-bezier(0.6, 0, 0.3, 1);
	}
	.town .show {
		clip-path: inset(0);
	}
	/* The player, on the screen's middle tile. */
	.town .walker {
		position: absolute;
		left: 46.67%;
		top: 40%;
		width: 6.67%;
		height: 20%;
	}
	.town .magma.show {
		animation: wash 1.1s 500ms cubic-bezier(0.6, 0, 0.3, 1) both;
	}
	@keyframes wash {
		from {
			clip-path: inset(0 100% 0 0);
		}
	}

	.fade {
		display: flex;
		align-items: end;
		gap: 12px;
		height: 160px;
	}
	.fade span {
		display: grid;
		justify-items: center;
		gap: 3px;
	}
	.fade i {
		width: 34px;
		border-radius: 5px 5px 0 0;
		background: color-mix(in srgb, var(--accent) calc(100% - var(--n) * 15%), var(--sunk));
		transform-origin: bottom;
		transition: height 450ms cubic-bezier(0.3, 1.6, 0.5, 1), background 300ms;
		animation: grow 500ms calc(var(--n) * 260ms) ease-out both;
	}
	.fade b,
	.fade small {
		font-size: 0.7rem;
	}
	.fade small {
		color: var(--muted);
	}
	.stomp b {
		color: var(--gold);
	}

	.big {
		gap: 1.25rem;
	}
	.in-l {
		animation: in-l 700ms cubic-bezier(0.2, 0.8, 0.3, 1) both;
	}
	.in-r {
		animation: in-r 700ms cubic-bezier(0.2, 0.8, 0.3, 1) both;
	}
	@keyframes in-l {
		from {
			transform: translateX(-140px);
		}
	}
	@keyframes in-r {
		from {
			transform: translateX(140px);
		}
	}
	.vs {
		animation: ten 500ms 700ms cubic-bezier(0.3, 1.7, 0.5, 1) both;
	}
	.late {
		animation-delay: 1500ms;
	}
	.ghost {
		position: relative;
		display: grid;
		justify-items: center;
		gap: 0.5rem;
	}
	.ghost .late {
		right: -34px;
	}
	.ghost .walker {
		opacity: 0.6;
		filter: grayscale(0.4) drop-shadow(0 0 6px #9fd8ff);
		animation: hover 2.2s ease-in-out infinite alternate;
	}
	@keyframes hover {
		to {
			transform: translateY(-9px);
			opacity: 0.85;
		}
	}
	.zzz {
		position: absolute;
		left: -34px;
		top: 6px;
		color: var(--text-2);
		font-family: var(--font-pixel);
		font-size: 0.8rem;
		animation: hover 1.4s ease-in-out infinite alternate;
	}
	.balls {
		display: flex;
		gap: 4px;
	}

	.close {
		width: 280px;
		display: grid;
		gap: 0.5rem;
	}
	.legends {
		display: flex;
		justify-content: space-between;
	}
	.race {
		position: relative;
		height: 14px;
		border-radius: 999px;
		background: var(--border);
		overflow: hidden;
	}
	.race i {
		position: absolute;
		inset: 0 auto 0 0;
		width: var(--to);
		background: linear-gradient(90deg, var(--accent), var(--accent-tint));
		animation: fill 1.4s 300ms cubic-bezier(0.3, 0.8, 0.3, 1) both;
	}
	.race [data-side='aqua'] {
		inset: 0 0 0 auto;
		background: linear-gradient(270deg, var(--accent), var(--accent-tint));
	}
	@keyframes fill {
		from {
			width: 0;
		}
	}
	.shares {
		margin: 0;
		display: flex;
		justify-content: space-between;
		font-size: 0.8rem;
		font-weight: 700;
	}
	@media (prefers-reduced-motion: reduce) {
		figure,
		.fly,
		.hoenn i.z,
		.ten,
		.stack i,
		.tile,
		.town .magma.show,
		.fade i,
		.in-l,
		.in-r,
		.vs,
		.ghost .walker,
		.zzz,
		.race i {
			animation: none;
		}
		.stack i,
		.town img,
		.fade i {
			transition: none;
		}
	}
</style>
