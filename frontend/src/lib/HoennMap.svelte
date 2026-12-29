<script lang="ts">
	// Hoenn, as the turf and the Nuzlocke maps both draw it (one-map-language spec): the games' own region map,
	// off a cartridge, with the games' own sprites on it. A zone nothing marks looks as the game has it; a colour
	// over it is what became of it, a gold edge is where to act now, and who stands there says why. This draws the
	// land, the zones, the names, the sprites and the zoom; the map that uses it says what each zone is.
	import type { Snippet } from 'svelte';
	import { fade } from 'svelte/transition';
	import { gravestone, regionMap, type Side } from './api.ts';
	import { area, CELL, middle, townTags, WORLD, zoneIds } from './hoenn.ts';
	import MapSprite from './MapSprite.svelte';
	import { MapZoom } from './mapZoom.svelte.ts';

	/** What a zone wears: wild as the game has it, idle likewise but out of play. */
	export type Look = 'wild' | 'idle' | 'nobody' | 'magma' | 'aqua' | 'caught' | 'dead' | 'away';
	/** idle: drawn, but nothing to open there. */
	export type MapZone = { id: string; name: string; look: Look; label: string; edge?: 'close' | 'act'; faded?: boolean; idle?: boolean };
	export type Person = { pib: number; sprite?: string; side?: Side | null; online?: boolean };
	export type MapPin = { key: string; x: number; y: number; people: Person[] };
	/** A sprite on the map, its feet at x, y (units): a character (id), a Pokémon (dex) or a gravestone (neither). */
	export type Actor = {
		key: string;
		x: number;
		y: number;
		id?: string;
		dex?: number;
		face?: 'left' | 'right';
		does?: 'marches' | 'across' | 'along';
		far?: number;
		delay?: number;
		/** Comes to act: with the games' "!" over it. */
		act?: boolean;
		/** Lunges at who it faces. */
		fights?: boolean;
		/** Only its shadow is left. */
		gone?: boolean;
		faded?: boolean;
		/** Left out where the map is small. */
		extra?: boolean;
	};

	let {
		label,
		zones,
		selected = null,
		onpick,
		fill,
		marks,
		weight,
		actors = [],
		pins = [],
		me = null,
		focus,
		children
	}: {
		label: string;
		zones: MapZone[];
		selected?: string | null;
		onpick: (id: string) => void;
		/** What lies over a zone's colour, in units; clip to #clip-<zone>. */
		fill?: Snippet<[string]>;
		/** SVG over the zones, in units. */
		marks?: Snippet;
		/** What follows a town's name. */
		weight?: Snippet<[string]>;
		actors?: Actor[];
		pins?: MapPin[];
		me?: number | null;
		/** Where the zoom looks, in units; the selected zone, else you. */
		focus?: { x: number; y: number };
		/** HTML over the map. */
		children?: Snippet;
	} = $props();

	const { w: W, h: H } = WORLD;
	/** All that is no zone. */
	const country = `M0 0h${W}v${H}h${-W}z${zoneIds.map(area).join('')}`;
	// Who lives between the zones: a Pokémon, where its way starts (units), how far it goes and in how many seconds.
	const life = [
		{ dex: 278, x: 290, y: 235, by: 200, s: 34 }, // Wingull
		{ dex: 278, x: 270, y: 262, by: 200, s: 37 },
		{ dex: 279, x: 740, y: 375, by: -330, s: 52 }, // Pelipper
		{ dex: 321, x: 400, y: 350, by: 100, s: 60 }, // Wailord
		{ dex: 333, x: 70, y: 70, by: 80, s: 40 }, // Swablu
		{ dex: 276, x: 50, y: 211, by: 120, s: 26 } // Taillow
	];

	// Reading order for Tab: by each zone's middle, top to bottom, then left to right.
	const ordered = $derived(
		zones
			.filter((z) => middle(z.id))
			.toSorted((a, b) => {
				const ca = middle(a.id)!;
				const cb = middle(b.id)!;
				return ca.y - cb.y || ca.x - cb.x;
			})
	);
	const marked = $derived(ordered.filter((z) => z.look !== 'wild' && z.look !== 'idle').map((z) => area(z.id)).join(''));
	const key = (e: KeyboardEvent, id: string) => {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			onpick(id);
		}
	};
	const pct = (v: number, of: number) => `${(v / of) * 100}%`;

	// The zone under the pointer or the focus says its name (towns wear theirs).
	let over = $state<string | null>(null);
	let focused = $state<string | null>(null);
	const towns = new Set(townTags.map((t) => t.id));
	const tip = $derived(ordered.find((z) => z.id === over && !towns.has(z.id)));

	const zoom = new MapZoom();
	const mine = $derived(pins.find((p) => p.people[0]?.pib === me));
	const target = $derived(focus ?? (selected ? middle(selected) : undefined) ?? mine);
	const tx = $derived(target?.x);
	const ty = $derived(target?.y);
	$effect(() => {
		if (zoom.zoomed && tx !== undefined && ty !== undefined) zoom.centre(tx / W, ty / H, true);
	});
</script>

<div class="map-wrap">
	<div class="map-scroll" class:zoomed={zoom.zoomed} {@attach zoom.pinch}>
		<div class="map" style:--zoom={zoom.level}>
			<svg viewBox="0 0 {W} {H}" role="group" aria-label={label}>
				<defs>
					{#each ordered as z (z.id)}<clipPath id="clip-{z.id}"><path d={area(z.id)} /></clipPath>{/each}
				</defs>
				<image href={regionMap} width={W} height={H} preserveAspectRatio="none" />
				{#if zones.some((z) => z.faded)}<path class="veil" d={country} fill-rule="evenodd" />{/if}
				<!-- The colours lie flat, then the land's own light and shade over them all: one red, whatever is under it. -->
				{#each ordered as z (z.id)}
					{@const c = middle(z.id)!}
					{#key z.look}<path class="look" data-look={z.look} d={area(z.id)} style:--far="{Math.round(Math.hypot(c.x - W / 2, c.y - H / 2) * 1.6)}ms" />{/key}
					{@render fill?.(z.id)}
				{/each}
				<clipPath id="clip-marked"><path d={marked} /></clipPath>
				<g class="shade" clip-path="url(#clip-marked)"><image href={regionMap} width={W} height={H} preserveAspectRatio="none" /></g>
				{#each ordered as z (z.id)}
					{@const d = area(z.id)}
					{#snippet drawn()}
						<g clip-path="url(#clip-{z.id})">
							<path class="lit" {d} />
							<path class="edge" data-look={z.look} {d} />
							{#if z.edge}<path class="gold" class:close={z.edge === 'close'} {d} />{/if}
							{#if z.faded}<path class="veil" {d} />{/if}
						</g>
						<path class="line" {d} />
					{/snippet}
					{#if z.idle}
						{@render drawn()}
					{:else}
						<g
							class="zone"
							role="button"
							tabindex="0"
							aria-label={z.label}
							aria-pressed={selected === z.id}
							onclick={() => onpick(z.id)}
							onpointerenter={() => (over = z.id)}
							onpointerleave={() => (over = null)}
							onfocus={(e) => e.currentTarget.matches(':focus-visible') && (over = focused = z.id)}
							onblur={() => (over = focused = null)}
							onkeydown={(e) => key(e, z.id)}>{@render drawn()}</g
						>
					{/if}
				{/each}
				<!-- Over every zone, so that no neighbour cuts it. -->
				{#each [selected, focused] as id, i (i)}
					{#if id && middle(id)}<path class="ring under" d={area(id)} /><path class="ring" d={area(id)} />{/if}
				{/each}
				{@render marks?.()}
			</svg>
			{#each life as l, i (i)}
				<span class="life" aria-hidden="true" style:left={pct(l.x, W)} style:top={pct(l.y, H)} style:--by="{(l.by / W) * 100}cqw" style:--s="{l.s}s"
					><span class="about" class:east={l.by > 0}><MapSprite dex={l.dex} delay={i * 0.17} /></span></span
				>
			{/each}
			{#each townTags as t (t.id)}
				<span
					class="town"
					class:stack={t.stack}
					class:right={t.right}
					aria-hidden="true"
					style:left={t.right ? null : pct(t.x * CELL, W)}
					style:right={t.right ? pct(W - t.x * CELL, W) : null}
					style:top={pct(t.y * CELL, H)}><b>{t.id.replace('-', ' ')}</b>{@render weight?.(t.id)}</span
				>
			{/each}
			{#each actors as a (a.key)}
				<span
					class="actor"
					class:act={a.act}
					class:fights={a.fights}
					class:gone={a.gone}
					class:faded={a.faded}
					class:extra={a.extra}
					data-face={a.face}
					aria-hidden="true"
					transition:fade={{ duration: 300 }}
					style:left={pct(a.x, W)}
					style:top={pct(a.y, H)}
				>
					{#if a.act}<b class="bang" class:beside={a.y < 20}>!</b>{/if}
					{#if a.id || a.dex}<MapSprite id={a.id} dex={a.dex} face={a.face} does={a.does} far={a.far} delay={a.delay} />{:else}<img class="stone" src={gravestone} alt="" />{/if}
				</span>
			{/each}
			{#each pins as p (p.key)}
				<span class="pins" class:mine={p === mine} aria-hidden="true" style:left={pct(p.x, W)} style:top={pct(p.y, H)}>
					{#each p.people.slice(0, 3) as m, n (m.pib)}
						<span class="pin" class:you={m.pib === me} class:online={m.online} data-side={m.side} style:z-index={3 - n}><MapSprite id={m.sprite || 'brendan'} /></span>
					{/each}
					{#if p.people.length > 3}<b class="more">+{p.people.length - 3}</b>{/if}
				</span>
			{/each}
			{#if tip}
				{@const c = middle(tip.id)!}
				<span class="tip" class:low={c.y < 60} aria-hidden="true" style:left="clamp(3.5rem, {pct(c.x, W)}, calc(100% - 3.5rem))" style:top={pct(c.y, H)}>{tip.name}</span>
			{/if}
			{@render children?.()}
		</div>
	</div>
	<div class="map-controls">
		{#if zoom.zoomed && mine}
			<button type="button" class="map-ctrl" aria-label="Center on your location" onclick={() => zoom.centre(mine.x / W, mine.y / H, true)}>
				<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<circle cx="12" cy="12" r="4" /><path d="M12 2v3M12 19v3M2 12h3M19 12h3" />
				</svg>
			</button>
		{/if}
		<button
			type="button"
			class="map-ctrl zoom-btn"
			aria-pressed={zoom.zoomed}
			aria-label={zoom.zoomed ? 'Zoom out to full Hoenn map' : 'Zoom in on map'}
			onclick={() => zoom.toggle((target?.x ?? W / 2) / W, (target?.y ?? H / 2) / H)}
		>
			<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
				<circle cx="11" cy="11" r="7" /><path d="M21 21l-4.3-4.3" /><path d={zoom.zoomed ? 'M8 11h6' : 'M11 8v6M8 11h6'} />
			</svg>
			<span>{zoom.zoomed ? '1×' : '2×'}</span>
		</button>
	</div>
</div>

<style>
	.map-wrap {
		position: relative;
		width: 100%;
	}
	.map-controls {
		display: none;
	}
	.map-scroll {
		width: 100%;
	}
	.map {
		position: relative;
		aspect-ratio: 28 / 15;
		container-type: inline-size;
		overflow: hidden;
		background: #3f6fb5;
	}
	/* How large a game pixel is drawn. */
	.map > :global(*) {
		--gb: 1;
	}
	.map > svg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	image {
		image-rendering: pixelated;
	}
	.zone {
		cursor: pointer;
		outline: none;
	}
	/* A zone's colour, spread out from its middle when it takes it. */
	.look {
		--a: transparent;
		fill: var(--a);
		transform-box: fill-box;
		transform-origin: center;
		animation: spread 620ms cubic-bezier(0.32, 0.02, 0.12, 1) var(--far) backwards;
	}
	@keyframes spread {
		from {
			transform: scale(0);
		}
	}
	.shade {
		mix-blend-mode: soft-light;
		filter: grayscale(1) contrast(1.25);
		pointer-events: none;
	}
	[data-look='magma'] {
		--a: var(--map-magma);
	}
	[data-look='aqua'] {
		--a: var(--map-aqua);
	}
	[data-look='nobody'] {
		--a: var(--map-nobody);
	}
	[data-look='caught'] {
		--a: var(--map-caught);
	}
	[data-look='dead'] {
		--a: var(--map-dead);
	}
	[data-look='away'] {
		--a: var(--map-away);
	}
	[data-look='idle'] {
		--a: rgb(20 9 25 / 0.55);
	}
	.edge {
		fill: none;
		stroke: var(--a, transparent);
		stroke-width: 6;
	}
	.edge[data-look='idle'] {
		stroke: none;
	}
	.lit {
		fill: #fff;
		opacity: 0;
		transition: opacity 180ms ease;
	}
	.zone:hover .lit {
		opacity: 0.22;
	}
	.veil {
		fill: rgb(20 9 25 / 0.72);
	}
	.line {
		fill: none;
		stroke: #14090f;
		stroke-width: 1.6;
	}
	/* Act here: half of it lies outside the zone and is cut off. */
	.gold {
		fill: none;
		stroke: var(--map-gold);
		stroke-width: 7;
		pointer-events: none;
	}
	.gold.close {
		stroke-dasharray: 6 5;
		animation: march 1.2s steps(12) infinite; /* each step paints the whole land */
	}
	@keyframes march {
		to {
			stroke-dashoffset: -11;
		}
	}
	.ring {
		fill: none;
		stroke: #fff8ee;
		stroke-width: 2.6;
		pointer-events: none;
	}
	.ring.under {
		stroke: #14090f;
		stroke-width: 6;
	}
	.actor,
	.life,
	.pins {
		position: absolute;
		z-index: 2;
		pointer-events: none;
	}
	.actor {
		display: grid;
		justify-items: center;
		translate: -50% -72%;
		transition:
			opacity 180ms ease,
			left 900ms ease,
			top 900ms ease;
	}
	.actor.act {
		z-index: 3;
	}
	.actor.faded {
		opacity: 0.2;
	}
	.gone {
		filter: brightness(0);
		opacity: 0.6;
	}
	.stone {
		width: calc(16px * var(--gb));
		image-rendering: pixelated;
		scale: 1.4;
	}
	/* The games' "!" over a trainer who has seen you. */
	.bang {
		position: absolute;
		bottom: 66%;
		z-index: 1;
		width: 1.25em;
		border: 2px solid #14090f;
		border-radius: 4px;
		background: #fff8ee;
		color: #d8321c;
		font: 400 calc(11px * var(--gb)) / 1.25 var(--poster);
		text-align: center;
		animation: hop 0.5s ease-in-out infinite alternate;
	}
	.bang.beside {
		bottom: -4%;
		left: 100%;
	}
	@keyframes hop {
		to {
			translate: 0 -4px;
		}
	}
	/* At each other and back, without a stop. */
	.fights {
		--to: 3px;
		animation: lunge 0.8s ease-in-out infinite alternate;
	}
	.fights[data-face='left'] {
		--to: -3px;
	}
	@keyframes lunge {
		to {
			transform: translateX(var(--to));
		}
	}
	.life {
		z-index: 1;
		translate: -50% -50%;
		animation: roam var(--s) linear infinite alternate;
	}
	.about {
		display: block;
		animation: about calc(var(--s) * 2) steps(1) infinite;
	}
	.about.east {
		animation-delay: calc(var(--s) * -1);
		animation-direction: normal;
	}
	@keyframes roam {
		to {
			transform: translateX(var(--by));
		}
	}
	@keyframes about {
		50% {
			transform: scaleX(-1);
		}
	}
	.town {
		position: absolute;
		z-index: 2;
		display: flex;
		pointer-events: none;
		font: 400 clamp(8px, 1cqw, 13px) / 1.4 var(--font-label);
		text-transform: uppercase;
		white-space: nowrap;
	}
	.town.stack {
		flex-direction: column;
		align-items: flex-start;
	}
	.town.stack b {
		width: min-content;
		white-space: normal;
	}
	.town.stack.right {
		align-items: flex-end;
	}
	.town b {
		padding: 0 0.5em;
		background: #14090f;
		color: #fff8ee;
		font-weight: 400;
	}
	.town :global(i) {
		padding: 0 0.35em;
		background: #fff8ee;
		color: #14090f;
		font-style: normal;
	}
	/* The jackpot zone's weight. */
	.town :global(i.jackpot) {
		background: linear-gradient(135deg, #fff, #fde047 50%, #f59e0b);
		animation: jackpot 1.4s ease-in-out infinite alternate;
	}
	@keyframes jackpot {
		from {
			box-shadow: 0 0 4px rgb(253 224 71 / 0.6);
		}
		to {
			box-shadow: 0 0 16px 3px rgb(253 224 71 / 0.95);
		}
	}
	.pins {
		z-index: 4;
		translate: -50% -72%;
		display: flex;
		align-items: flex-end;
	}
	.pins.mine {
		z-index: 5;
	}
	.pin {
		position: relative;
		flex: none;
		filter: brightness(0.6);
	}
	.pin + .pin {
		margin-left: calc(var(--gb) * -5px);
	}
	.pin.online,
	.pin.you {
		filter: none;
	}
	/* Whose they are, under their feet; you: cream, and pointed at. */
	.pin::before {
		content: '';
		position: absolute;
		left: -1px;
		right: -1px;
		bottom: calc(var(--gb) * -3px);
		height: calc(var(--gb) * 9px);
		border: 2px solid #14090f;
		border-radius: 50%;
		background: var(--accent);
	}
	.pin :global(.on) {
		position: relative;
	}
	.pin.you::before {
		background: #fff8ee;
	}
	.pin.you::after {
		content: '';
		position: absolute;
		left: 50%;
		bottom: calc(100% - var(--gb) * 11px);
		translate: -50% 0;
		border: calc(var(--gb) * 6px) solid transparent;
		border-top-color: #fff8ee;
		border-bottom: 0;
		filter: drop-shadow(0 2px 0 #14090f) drop-shadow(0 -1px 0 #14090f);
		animation: hop 0.5s ease-in-out infinite alternate;
	}
	.more {
		margin-left: 5px;
		padding: 1px 6px;
		border-radius: 999px;
		background: rgb(8 13 22 / 0.9);
		color: #f6f4ee;
		font-size: calc(11px * var(--gb));
		line-height: 1.4;
	}
	/* A route's name, over it while the pointer or the keyboard's focus is there. */
	.tip {
		position: absolute;
		z-index: 6;
		translate: -50% calc(-100% - 2.2cqw);
		padding: 3px 10px;
		background: #14090f;
		color: #fff8ee;
		font-size: clamp(11px, 1.15cqw, 15px);
		font-weight: 700;
		white-space: nowrap;
		pointer-events: none;
	}
	.tip.low {
		translate: -50% 2.2cqw;
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.map-scroll {
			aspect-ratio: 28 / 15;
			overflow: hidden;
		}
		.map-scroll.zoomed {
			overflow: auto;
			-webkit-overflow-scrolling: touch;
			scrollbar-width: none;
		}
		.map-scroll::-webkit-scrollbar {
			display: none;
		}
		.map {
			width: calc(100% * var(--zoom, 1));
		}
		.map-controls {
			position: absolute;
			right: 6px;
			bottom: 6px;
			z-index: 8;
			display: flex;
			align-items: center;
			gap: 5px;
		}
		.map-ctrl {
			min-height: 30px;
			padding: 0 8px;
			border-radius: 999px;
			border: 1px solid rgb(255 255 255 / 0.22);
			background: rgb(11 16 24 / 0.86);
			backdrop-filter: blur(8px);
			-webkit-backdrop-filter: blur(8px);
			color: var(--cream, #fff8ee);
			font-size: 0.72rem;
			font-weight: 700;
			gap: 4px;
			box-shadow: 0 4px 14px rgb(0 0 0 / 0.55);
		}
		.map-ctrl.zoom-btn[aria-pressed='true'] {
			border-color: color-mix(in srgb, var(--accent) 65%, #fff);
			color: var(--accent-tint);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.look,
		.gold.close,
		.bang,
		.fights,
		.life,
		.about,
		.town :global(i.jackpot),
		.pin.you::after {
			animation: none;
		}
		.lit,
		.actor {
			transition: none;
		}
	}
	@container (min-width: 1280px) {
		.map > :global(*) {
			--gb: 1.5;
		}
	}
	/* A whole map on a phone: no room for names nor for a crowd. Hidden, not gone: a relayout measures the map small
	   for a moment, and display: none would start every walk over. */
	@container (max-width: 560px) {
		.map > :global(*) {
			--gb: 0.75;
		}
		.town,
		.extra,
		.fights,
		.life {
			visibility: hidden;
		}
	}
</style>
