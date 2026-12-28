<script lang="ts">
	// The living map (turf-living-map spec): Hoenn's region map from the cartridge, each zone filling
	// with the count's ink (Magma hatched from the west, Aqua lined from the east, by the split as the
	// count would go now), its outline who held it at the last count; contested zones dashed gold and
	// shimmering, a zone that flips at the count glowing gold and marked "Flips", a zone nobody scored in
	// dotted. Every zone is a button (Tab, Enter or Space): onpick opens its sheet. Teammates sit on
	// their zones. The zone flip of 8d plays here too.
	import type { ScoreRow, Side, Zone } from './api.ts';
	import { regionMap } from './api.ts';
	import Avatar from './Avatar.svelte';
	import { grid, townCells, W, H } from './hoenn.ts';
	import { centreOf } from './marks.ts';
	import { ink, pts, shapes, weightMark } from './turf.ts';
	import { flipNews, flipped, remember, remembered, states, type ZoneState } from './motion.ts';
	import { MapZoom } from './mapZoom.svelte.ts';

	let {
		zones,
		selected,
		onpick,
		band = [0.45, 0.55],
		mates = [],
		enemies = [],
		me = null,
		labels = true
	}: {
		zones: Zone[];
		selected: string | null;
		onpick: (id: string) => void;
		band?: [number, number];
		/** You and your teammates, where.zone a zone's name. */
		mates?: ScoreRow[];
		/** Visible enemy players (in your held zones or contested zones). */
		enemies?: ScoreRow[];
		me?: number | null;
		labels?: boolean;
	} = $props();

	let pic = $state(false); // the region map loaded (no cartridge yet: the ink on the dark grid alone)
	const sideName = (s: Side) => (s === 'magma' ? 'Magma' : 'Aqua');

	// Reading order for Tab: by each zone's middle, top to bottom, then left to right.
	const ordered = $derived(
		zones
			.filter((z) => shapes[z.id])
			.toSorted((a, b) => {
				const ca = centreOf(a.id)!;
				const cb = centreOf(b.id)!;
				return ca.y - cb.y || ca.x - cb.x;
			})
	);
	const label = (z: Zone) => {
		const i = ink(z, band);
		const held = z.holder ? `Held by ${sideName(z.holder)}` : 'Nobody holds it';
		const pts_ = i.share === null ? 'No points yet' : `At the count Magma ${pts(i.magma)}, Aqua ${pts(i.aqua)}`;
		return `${z.name}, ×${z.weight}${z.jackpot ? ', the jackpot zone' : ''}. ${held}. ${pts_}.${i.contested ? ' Contested.' : ''}${i.flips ? ' Flips at the count.' : ''}`;
	};
	const key = (e: KeyboardEvent, id: string) => {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			onpick(id);
		}
	};

	// Zone flip (8d, canvas MotionDesk): the zones a side took since this browser last read the map
	// ripple to the winner, the emblem lands, the news types out. The first read only remembers.
	const SEEN = 'pppp.turf.seen';
	type Flip = { z: Zone; from: ZoneState; c: { x: number; y: number }; end: number };
	/** The zones that flip at the count, each with its mark on it: above a town's name and the faces standing there. */
	const flipping = $derived(ordered.filter((z) => ink(z, band).flips).map((z) => ({ z, c: centreOf(z.id)!, off: townIds.has(z.id) || crowd.has(z.id) })));
	let flips = $state<Flip[]>([]);
	let flipN = $state(0);
	let news = $state('');
	const fromColour: Record<ZoneState, string> = { magma: 'var(--magma)', aqua: 'var(--aqua)', contested: 'var(--contested)', nobody: 'var(--nobody)' };
	const rippleAt = (x: number, y: number, c: { x: number; y: number }) => Math.round(Math.hypot(x - c.x, y - c.y) * 90 + ((x * 37 + y * 11) % 7) * 25);
	$effect(() => {
		const seen = remembered<Record<string, ZoneState> | null>(SEEN, null);
		remember(SEEN, states(zones));
		const f = seen ? flipped(seen, zones) : [];
		if (!f.length) return;
		flips = f.flatMap((z) => {
			const c = centreOf(z.id);
			if (!c) return [];
			let end = 0;
			grid.forEach((row, y) => row.forEach((id, x) => id === z.id && (end = Math.max(end, rippleAt(x, y, c)))));
			return [{ z, from: seen![z.id], c, end }];
		});
		flipN++;
		news = flipNews(f);
	});

	const byId = $derived(new Map(zones.map((z) => [z.id, z])));
	const byName = $derived(new Map(zones.map((z) => [z.name, z])));
	// Everyone standing in a zone is one stack on it: you first, then your side, then who else is online;
	// up to three faces show, the rest is the count.
	const pins = $derived.by(() => {
		const at = new Map<string, ScoreRow[]>();
		for (const p of [...mates, ...enemies]) {
			const z = p.where.zone ? byName.get(p.where.zone) : undefined;
			if (z && centreOf(z.id)) at.set(z.id, [...(at.get(z.id) ?? []), p]);
		}
		const ours = new Set(mates.map((m) => m.pib));
		return [...at].map(([id, people]) => ({
			id,
			c: centreOf(id)!,
			people: people.toSorted((a, b) => +(b.pib === me) - +(a.pib === me) || +ours.has(b.pib) - +ours.has(a.pib) || +b.where.online - +a.where.online)
		}));
	});
	const crowd = $derived(new Set(pins.map((p) => p.id)));
	const townIds = new Set(townCells.map((t) => t.id));
	// The zone under the pointer or the focus says its name (towns wear theirs).
	let over = $state<string | null>(null);
	const tip = $derived(byId.get(over ?? ''));
	const pct = (v: number, of: number) => `${(v / of) * 100}%`;

	// Portrait phones: 1× whole-Hoenn overview by default (compact labels), with 2× toggle and
	// pinch-to-zoom for detailed inspection and panning.
	const zoom = new MapZoom();
	const myPin = $derived(pins.find((p) => p.people[0]?.pib === me));
	function focusPoint(): { x: number; y: number } {
		if (selected) {
			const c = centreOf(selected);
			if (c) return { x: (c.x + 0.5) / W, y: (c.y + 0.5) / H };
		}
		if (myPin) return { x: (myPin.c.x + 0.5) / W, y: (myPin.c.y + 0.5) / H };
		return { x: 0.5, y: 0.5 };
	}
	$effect(() => {
		if (!zoom.zoomed || !selected) return;
		const c = centreOf(selected);
		if (c) zoom.centre((c.x + 0.5) / W, (c.y + 0.5) / H, true);
	});
</script>

<div class="map-wrap">
<div class="map-scroll" class:zoomed={zoom.zoomed} {@attach zoom.pinch}>
<div class="map" class:pic class:overview={zoom.level <= 1.25} style:--zoom={zoom.level}>
	<img class="region" src={regionMap} alt="" onload={() => (pic = true)} onerror={() => (pic = false)} />
	<svg viewBox="0 0 {W} {H}" role="group" aria-label="Map of Hoenn. Each zone is a button: open it to see what the count will do there.">
		<defs>
			<linearGradient id="fill-magma" x1="0" y1="0" x2="1" y2="1">
				<stop offset="0%" stop-color="#ff7448" />
				<stop offset="100%" stop-color="#d43222" />
			</linearGradient>
			<linearGradient id="fill-aqua" x1="0" y1="0" x2="1" y2="1">
				<stop offset="0%" stop-color="#4fd8ff" />
				<stop offset="100%" stop-color="#1174c4" />
			</linearGradient>
			<linearGradient id="fill-contested" x1="0" y1="0" x2="1" y2="1">
				<stop offset="0%" stop-color="#ffd152" />
				<stop offset="100%" stop-color="#d98a16" />
			</linearGradient>
			<linearGradient id="ink-sheen-m" x1="0" y1="0" x2="1" y2="0.4">
				<stop offset="0%" stop-color="#fff0d4" stop-opacity="0" />
				<stop offset="50%" stop-color="#ffd699" stop-opacity="0.32" />
				<stop offset="100%" stop-color="#fff0d4" stop-opacity="0" />
			</linearGradient>
			<linearGradient id="ink-sheen-a" x1="0" y1="0" x2="1" y2="0.4">
				<stop offset="0%" stop-color="#d4f6ff" stop-opacity="0" />
				<stop offset="50%" stop-color="#a8eeff" stop-opacity="0.34" />
				<stop offset="100%" stop-color="#d4f6ff" stop-opacity="0" />
			</linearGradient>
			<pattern id="ink-none" width="0.34" height="0.34" patternUnits="userSpaceOnUse">
				<circle cx="0.17" cy="0.17" r="0.045" fill="var(--text)" opacity="0.28" />
			</pattern>
			<linearGradient id="shine" x1="0" x2="1">
				<stop offset="0" stop-color="var(--contested)" stop-opacity="0" />
				<stop offset="0.5" stop-color="#fff4c2" stop-opacity="0.65" />
				<stop offset="1" stop-color="var(--contested)" stop-opacity="0" />
			</linearGradient>
			{#each ordered as z (z.id)}
				<clipPath id="clip-{z.id}">
					{#each shapes[z.id].cells as c (`${c.x},${c.y}`)}<rect x={c.x} y={c.y} width="1" height="1" />{/each}
				</clipPath>
			{/each}
		</defs>
		{#each ordered as z (z.id)}
			{@const s = shapes[z.id]}
			{@const i = ink(z, band)}
			{@const leadSide = i.share === null ? null : i.contested ? 'contested' : i.magma > i.aqua ? 'magma' : i.aqua > i.magma ? 'aqua' : (z.holder ?? 'contested')}
			<g
				class="zone"
				class:sel={selected === z.id}
				class:contested={i.contested}
				class:flips={i.flips}
				data-lead={leadSide ?? 'none'}
				role="button"
				tabindex="0"
				aria-label={label(z)}
				aria-pressed={selected === z.id}
				onclick={() => onpick(z.id)}
				onpointerenter={() => (over = z.id)}
				onpointerleave={() => (over = null)}
				onfocus={(e) => e.currentTarget.matches(':focus-visible') && (over = z.id)}
				onblur={() => (over = null)}
				onkeydown={(e) => key(e, z.id)}
			>
				<g clip-path="url(#clip-{z.id})">
					{#if leadSide === null}
						<rect class="none" x={s.x0} y="0" width={s.x1 - s.x0} height={H} fill="url(#ink-none)" />
					{:else if leadSide === 'contested'}
						<rect class="ink contested-fill" x={s.x0} y="0" width={s.x1 - s.x0} height={H} fill="url(#fill-contested)" />
					{:else}
						<rect class="ink" x={s.x0} y="0" width={s.x1 - s.x0} height={H} fill="url(#fill-{leadSide})" />
						<rect
							class="ink-sheen {leadSide}"
							x={s.x0 - 3}
							y="0"
							width="3"
							height={H}
							fill="url(#ink-sheen-{leadSide === 'magma' ? 'm' : 'a'})"
							style:--w="{s.x1 - s.x0 + 4}px"
							style:--delay="{((s.x0 * 37 + z.weight * 19) % 14) * -0.45}s"
						/>
					{/if}
					{#if i.contested || i.flips}<rect class="shine" x={s.x0 - 2} y="0" width="2" height={H} fill="url(#shine)" style:--w="{s.x1 - s.x0 + 2}px" />{/if}
					{#each flips.filter((f) => f.z.id === z.id) as f (flipN)}
						{#each s.cells as c (`${c.x},${c.y}`)}
							<rect class="px" x={c.x} y={c.y} width="1" height="1" style:--from={fromColour[f.from]} style:--to={fromColour[f.z.holder ?? 'nobody']} style:--d="{rippleAt(c.x, c.y, f.c)}ms" />
						{/each}
					{/each}
				</g>
				<path class="edge" d={s.outline} />
				{#if i.flips}<path class="flip-edge" d={s.outline} />{/if}
				<path class="ring" d={s.outline} />
			</g>
		{/each}
	</svg>
	{#if labels}
		{#each townCells as t (t.id)}
			{@const z = byId.get(t.id)}
			{@const flip = t.side === 'left'}
			{@const nearBottom = t.y >= H - 2}
			<span
				class="town"
				class:flip
				class:crowd={crowd.has(t.id)}
				class:below={t.side === 'below'}
				class:above={nearBottom}
				aria-hidden="true"
				style:left={flip ? null : pct(t.x + 0.5, W)}
				style:right={flip ? pct(W - t.x - 0.5, W) : null}
				style:top={pct(t.y + 0.5, H)}
			>
				<i></i>
				<span class="tag">
					<span class="tname">{(z?.name ?? t.id).replace(/ (City|Town)$/, '').toUpperCase()}</span>
					{#if z && weightMark(z)}
						<b
							class="weight"
							class:jackpot={z.jackpot}
							class:w2={z.weight === 2}
							class:w3={z.weight === 3}
							class:w5={z.weight >= 5 && !z.jackpot}
						>{z.jackpot ? `★ ${weightMark(z)}` : weightMark(z)}</b>
					{/if}
				</span>
			</span>
		{/each}
	{/if}
	{#each pins as p (p.id)}
		<span class="pins" class:mine={p.people[0].pib === me} aria-hidden="true" style:left={pct(p.c.x + 0.5, W)} style:top={pct(p.c.y + 0.5, H)}>
			{#each p.people.slice(0, 3) as m, n (m.pib)}
				<span class="pin" class:you={m.pib === me} class:online={m.where.online} data-side={m.side} style:z-index={3 - n}><span class="av"><Avatar name={m.name} picture={m.picture} /></span></span>
			{/each}
			{#if p.people.length > 3}<b class="more">+{p.people.length - 3}</b>{/if}
		</span>
	{/each}
	{#if labels && tip && !townIds.has(tip.id) && shapes[tip.id]}
		{@const c = centreOf(tip.id)!}
		<span class="tip" class:low={c.y < 2} aria-hidden="true" style:left="clamp(3.5rem, {pct(c.x + 0.5, W)}, calc(100% - 3.5rem))" style:top={pct(c.y + 0.5, H)}>{tip.name}</span>
	{/if}
	<svg class="marks" viewBox="0 0 {W} {H}" aria-hidden="true">
		{#each ordered.filter((z) => z.jackpot) as z (z.id)}
			{@const c = centreOf(z.id)}
			{#if c}
				<g class="jack" aria-hidden="true" transform="translate({c.x + 0.5} {c.y + 0.85})">
					<g class="fit"><rect x="-0.62" y="-0.3" width="1.24" height="0.6" rx="0.12" /><text y="0.15" text-anchor="middle">×{z.weight}</text></g>
				</g>
			{/if}
		{/each}
	</svg>
	{#each flipping as { z, c, off } (z.id)}
		<span class="flip-tag" class:off class:low={c.y < 2} style:left={pct(c.x + 0.5, W)} style:top={pct(c.y + 0.5, H)} aria-hidden="true"><b>!</b><span>Flips</span></span>
	{/each}
	{#key flipN}
		{#each flips as f (f.z.id)}
			<img class="landed" src="/ui/{f.z.holder}.png" alt="" style:left={pct(f.c.x + 0.5, W)} style:top={pct(f.c.y + 0.5, H)} style:--d="{f.end + 250}ms" />
		{/each}
	{/key}
</div>
</div>
<div class="map-controls">
	{#if zoom.zoomed && myPin}
		<button
			type="button"
			class="map-ctrl"
			aria-label="Center on your location"
			onclick={() => zoom.centre((myPin.c.x + 0.5) / W, (myPin.c.y + 0.5) / H, true)}
		>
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
		onclick={() => {
			const pt = focusPoint();
			zoom.toggle(pt.x, pt.y);
		}}
	>
		<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<circle cx="11" cy="11" r="7" /><path d="M21 21l-4.3-4.3" />
			{#if zoom.zoomed}
				<path d="M8 11h6" />
			{:else}
				<path d="M11 8v6M8 11h6" />
			{/if}
		</svg>
		<span>{zoom.zoomed ? '1×' : '2×'}</span>
	</button>
</div>
</div>
{#if news}
	{#key flipN}
		<p class="news" role="status" style:--d="{Math.max(0, ...flips.map((f) => f.end)) + 600}ms">
			<span class="typed" role="img" aria-label={news}>{#each [...news] as ch, i (i)}<span aria-hidden="true" style:--i={i}>{ch}</span>{/each}</span>
			<button class="cur" aria-label="Close" onclick={() => (news = '')}>▼</button>
		</p>
	{/key}
{/if}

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
		border-radius: 8px;
		overflow: hidden;
		background:
			radial-gradient(circle, var(--border) 1px, transparent 1.5px) 0 0 / calc(100% / 28) calc(100% / 15),
			var(--sunk);
	}
	.region {
		display: none;
	}
	.pic .region {
		display: block;
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		filter: saturate(0.55) brightness(0.62);
		pointer-events: none;
	}
	.map > svg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		overflow: visible;
	}
	.marks {
		z-index: 5;
		pointer-events: none;
	}
	.zone {
		cursor: pointer;
		outline: none;
	}
	.ink {
		opacity: 0.56;
		transition: opacity var(--in), filter var(--in);
	}
	.ink.contested-fill {
		opacity: 0.44;
		animation: contested-breathe 2.2s ease-in-out infinite alternate;
	}
	@keyframes contested-breathe {
		from {
			opacity: 0.32;
		}
		to {
			opacity: 0.56;
		}
	}
	/* Living territory sheen drifting gently across Magma & Aqua zones */
	.ink-sheen {
		pointer-events: none;
		animation: territory-sheen 5.5s ease-in-out var(--delay, 0s) infinite;
	}
	.ink-sheen.aqua {
		animation-duration: 6.2s;
	}
	@keyframes territory-sheen {
		0%,
		20% {
			transform: translateX(0);
			opacity: 0;
		}
		35% {
			opacity: 0.9;
		}
		75% {
			transform: translateX(var(--w));
			opacity: 0.9;
		}
		90%,
		100% {
			transform: translateX(var(--w));
			opacity: 0;
		}
	}
	.none {
		opacity: 0.85;
	}
	.zone:hover .ink,
	.sel .ink {
		opacity: 0.8;
		filter: brightness(1.1);
	}
	/* Clean single-team territory outline matching the zone's lead color (marching gold when contested). */
	.edge {
		fill: none;
		stroke: rgb(255 255 255 / 0.22);
		stroke-width: 0.06;
		stroke-linecap: square;
	}
	[data-lead='magma'] .edge {
		stroke: color-mix(in srgb, var(--magma-tint) 85%, #fff);
		stroke-width: 0.11;
	}
	[data-lead='aqua'] .edge {
		stroke: color-mix(in srgb, var(--aqua-tint) 85%, #fff);
		stroke-width: 0.11;
	}
	.contested .edge {
		stroke: var(--contested);
		stroke-width: 0.15;
		stroke-dasharray: 0.3 0.2;
		stroke-linecap: butt;
		animation: march 1.4s linear infinite;
	}
	@keyframes march {
		to {
			stroke-dashoffset: -1;
		}
	}
	/* Selected or focused: a crisp glowing white ring over the outline. */
	.ring {
		fill: none;
		stroke: var(--text);
		stroke-width: 0.2;
		opacity: 0;
		pointer-events: none;
	}
	.sel .ring,
	.zone:focus-visible .ring {
		opacity: 1;
		animation: sel-pulse 1.8s ease-in-out infinite alternate;
	}
	@keyframes sel-pulse {
		from {
			stroke-opacity: 0.72;
		}
		to {
			stroke-opacity: 1;
		}
	}
	.zone:focus-visible .ring {
		stroke-dasharray: none;
		stroke-width: 0.26;
	}
	.sel {
		filter: drop-shadow(0 0 0.2px rgb(0 0 0));
	}
	.shine {
		animation: shine 2.6s linear infinite;
		pointer-events: none;
	}
	@keyframes shine {
		to {
			transform: translateX(var(--w));
		}
	}
	/* The big map's marks grow slower than the map. */
	@container (min-width: 800px) {
		.fit {
			transform: scale(0.62);
		}
	}
	/* Flips at the count: the zone glows gold, a light runs over it, and it says so. */
	.flip-edge {
		fill: none;
		stroke: #ffe06a;
		stroke-width: 0.2;
		stroke-linejoin: round;
		pointer-events: none;
		animation: flip-glow 1.1s ease-in-out infinite alternate;
	}
	@keyframes flip-glow {
		from {
			stroke: #f2b84b;
			filter: drop-shadow(0 0 0.1px #ffd24a);
		}
		to {
			stroke: #fff6cf;
			filter: drop-shadow(0 0 0.35px #ffd24a);
		}
	}
	.flips .shine {
		animation-duration: 1.7s;
	}
	/* This season's ×10 zone: a gold tag over its middle. */
	.jack {
		pointer-events: none;
	}
	.jack rect {
		fill: var(--gold);
		stroke: #1b180e;
		stroke-width: 0.06;
	}
	.jack text {
		font: 400 0.36px/1 var(--font-label);
		fill: #1b180e;
	}
	.town .weight.jackpot {
		background: var(--gold);
		border-color: #1b180e;
		color: #1b180e;
	}
	/* Zone flip: each cell flashes white and lands in the winner's colour, then shows the ink. */
	.px {
		pointer-events: none;
		transform-box: fill-box;
		transform-origin: center;
		animation: px 700ms steps(1) var(--d) both;
	}
	@keyframes px {
		0% {
			fill: var(--from);
			transform: scale(1);
		}
		15% {
			fill: #fff;
			transform: scale(0.55);
		}
		35% {
			fill: var(--to);
			transform: scale(1);
		}
		100% {
			fill: var(--to);
			opacity: 0;
		}
	}
	.landed {
		position: absolute;
		width: min(32px, calc(200% / 28));
		z-index: 4;
		translate: -50% -50%;
		image-rendering: pixelated;
		pointer-events: none;
		filter: drop-shadow(0 2px 4px rgb(0 0 0 / 0.6));
		animation: landed 3s ease-out var(--d) both;
	}
	@keyframes landed {
		0% {
			opacity: 0;
			transform: scale(0.4);
		}
		12% {
			opacity: 1;
			transform: scale(1.15);
		}
		20%,
		80% {
			opacity: 1;
			transform: scale(1);
		}
		100% {
			opacity: 0;
		}
	}
	.town {
		position: absolute;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		translate: -2px -50%;
		pointer-events: none;
		z-index: 4;
	}
	.town i {
		width: 5px;
		height: 5px;
		flex: none;
		border-radius: 50%;
		background: #fff;
		box-shadow: 0 0 0 1.5px rgb(0 0 0 / 0.85);
	}
	.town .tag {
		display: inline-flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 2px;
	}
	.town.flip .tag {
		align-items: flex-end;
	}
	.town.below .tag {
		align-items: center;
	}
	.town.above .tag {
		flex-direction: column-reverse;
	}
	.tname {
		padding: 1.5px 4.5px;
		border-radius: 4px;
		background: rgb(8 13 22 / 0.84);
		border: 1px solid rgb(255 255 255 / 0.14);
		box-shadow: 0 2px 6px rgb(0 0 0 / 0.65);
		font-family: var(--font-label);
		font-size: clamp(8.5px, 0.85cqw, 12px);
		font-weight: 700;
		letter-spacing: 0.04em;
		line-height: 1.1;
		white-space: nowrap;
		color: #f6f4ee;
	}
	/* High-contrast tiered multiplier badges stacked cleanly above/below the town placard */
	.town .weight {
		font-family: var(--font-label);
		font-size: clamp(7.5px, 0.75cqw, 10.5px);
		font-weight: 800;
		line-height: 1.15;
		padding: 1px 4.5px;
		border-radius: 999px;
		background: rgb(9 14 22 / 0.94);
		border: 1px solid rgb(255 255 255 / 0.35);
		color: #e6edf7;
		box-shadow: 0 1px 4px rgb(0 0 0 / 0.8);
		text-shadow: none;
	}
	.town .weight.w2 {
		border-color: rgb(203 213 225 / 0.55);
		color: #f1f5f9;
	}
	.town .weight.w3 {
		background: rgb(32 22 6 / 0.94);
		border-color: rgb(251 191 36 / 0.75);
		color: #fde68a;
		box-shadow: 0 0 8px -1px rgb(251 191 36 / 0.45), 0 1px 4px rgb(0 0 0 / 0.8);
	}
	.town .weight.w5 {
		background: linear-gradient(135deg, #fff1a8 0%, #f5b942 100%);
		border-color: #fff8d6;
		color: #1b1404;
		box-shadow: 0 0 10px rgb(245 185 66 / 0.65), 0 1px 4px rgb(0 0 0 / 0.8);
	}
	.town .weight.jackpot {
		background: linear-gradient(135deg, #ffffff 0%, #fde047 50%, #f59e0b 100%);
		border-color: #ffffff;
		color: #1b1404;
		box-shadow: 0 0 14px rgb(253 224 71 / 0.85), 0 1px 4px rgb(0 0 0 / 0.85);
		animation: jack-glow 1.4s ease-in-out infinite alternate;
	}
	@keyframes jack-glow {
		from {
			transform: scale(0.98);
			box-shadow: 0 0 8px rgb(253 224 71 / 0.6);
		}
		to {
			transform: scale(1.08);
			box-shadow: 0 0 16px rgb(253 224 71 / 0.95);
		}
	}
	.town.flip {
		flex-direction: row-reverse;
		translate: 2px -50%;
	}
	.town.below {
		flex-direction: column;
		align-items: center;
		translate: -50% -2px;
	}
	/* People on a town: its name moves out from under them. */
	.crowd i {
		visibility: hidden;
	}
	.crowd .tag {
		margin: 0 clamp(12px, 1.4cqw, 20px);
	}
	.crowd.below .tag {
		margin: clamp(8px, 1cqw, 14px) 0 0;
	}
	.pins {
		--pin: clamp(20px, 2.1cqw, 30px);
		position: absolute;
		translate: -50% -50%;
		z-index: 3;
		display: flex;
		align-items: center;
		pointer-events: none;
	}
	.pins.mine {
		z-index: 4;
	}
	.pin {
		position: relative;
		width: var(--pin);
		height: var(--pin);
		flex: none;
		border-radius: 50%;
		background: var(--panel);
		color: var(--text);
		font-size: calc(var(--pin) * 0.36);
		font-weight: 700;
		filter: saturate(0.6) brightness(0.8);
		box-shadow:
			0 0 0 2px var(--accent),
			0 2px 6px rgb(0 0 0 / 0.75);
	}
	.pin + .pin {
		margin-left: calc(var(--pin) * -0.42);
	}
	.pin.online,
	.pin.you {
		filter: none;
	}
	.pin.you {
		box-shadow:
			0 0 0 2px var(--bg),
			0 0 0 4px var(--gold),
			0 2px 8px rgb(0 0 0 / 0.85);
	}
	.pin.you::after {
		content: '';
		position: absolute;
		inset: -3px;
		border-radius: 50%;
		border: 1.5px solid var(--gold);
		animation: pin-ping 1.8s ease-out infinite;
	}
	@keyframes pin-ping {
		0% {
			transform: scale(0.95);
			opacity: 0.8;
		}
		100% {
			transform: scale(1.75);
			opacity: 0;
		}
	}
	.av {
		width: 100%;
		height: 100%;
		border-radius: 50%;
		overflow: hidden;
		display: grid;
		place-items: center;
	}
	.more {
		margin-left: 5px;
		padding: 1px 6px;
		border-radius: 999px;
		background: rgb(8 13 22 / 0.9);
		color: #f6f4ee;
		font-size: calc(var(--pin) * 0.4);
		line-height: 1.4;
	}
	/* A route's name, over it while the pointer or the keyboard's focus is there. */
	.tip {
		position: absolute;
		z-index: 6;
		translate: -50% calc(-100% - 1.6cqw);
		padding: 3px 10px;
		border-radius: 7px;
		background: rgb(8 13 22 / 0.94);
		border: 1px solid rgb(255 255 255 / 0.3);
		box-shadow: 0 4px 14px rgb(0 0 0 / 0.6);
		color: #fff;
		font-size: clamp(11px, 1.05cqw, 14px);
		font-weight: 700;
		white-space: nowrap;
		pointer-events: none;
	}
	.tip.low {
		translate: -50% 1.6cqw;
	}
	.news {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 10px 0 0;
		padding: 6px 6px 6px 14px;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		font-family: var(--font-pixel);
		font-size: 15px;
	}
	.typed {
		flex: 1;
		white-space: pre-wrap;
	}
	.typed span {
		animation: type 1ms linear calc(var(--d) + var(--i) * 50ms) both;
	}
	@keyframes type {
		from {
			opacity: 0;
		}
		to {
			opacity: 1;
		}
	}
	.cur {
		padding: 0 4px;
		border: 0;
		background: none;
		color: var(--accent-tint);
		font-size: 11px;
		animation: blink 0.6s steps(1) var(--d) infinite;
	}
	@keyframes blink {
		50% {
			opacity: 0;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.map-scroll {
			aspect-ratio: 28 / 15;
			overflow: hidden;
			border-radius: 8px;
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
			min-width: 0;
			width: calc(100% * var(--zoom, 1));
			height: auto;
			max-height: none;
		}
		.town {
			transition: opacity 160ms ease;
		}
		.map.overview .town {
			opacity: 0;
		}
		.map.overview .pins {
			--pin: clamp(14px, 4.2cqw, 20px);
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
	@media (max-height: 500px) and (max-width: 960px) {
		.map-scroll {
			overflow: visible;
		}
		.map {
			min-width: 0;
			width: 100%;
		}
	}
	/* Reduced motion: nothing moves. The flip fades instead. */
	@media (prefers-reduced-motion: reduce) {
		.shine,
		.ink-sheen,
		.ink.contested-fill,
		.contested .edge,
		.sel .ring,
		.town .weight.jackpot,
		.pin.you::after,
		.typed span,
		.cur {
			animation: none;
		}
		.shine {
			opacity: 0.5;
			transform: translateX(calc(var(--w) / 2));
		}
		.px {
			animation: fade-out 600ms ease-out both;
			transform: none;
		}
		.landed {
			animation: fade 3s ease-out both;
		}
		.ink {
			transition: none;
		}
	}
	@keyframes fade-out {
		0% {
			fill: var(--from);
		}
		100% {
			fill: var(--from);
			opacity: 0;
		}
	}
	@keyframes fade {
		0%,
		100% {
			opacity: 0;
		}
		15%,
		80% {
			opacity: 1;
		}
	}
	.flip-tag {
		position: absolute;
		z-index: 5;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 8px 2px 3px;
		border-radius: 999px;
		border: 1.5px solid #14090f;
		background: linear-gradient(100deg, #f5b942, #ffe98f 50%, #f5b942);
		color: #14090f;
		font: 800 clamp(9.5px, 0.95cqw, 13px) / 1.2 var(--font-body);
		white-space: nowrap;
		pointer-events: none;
		translate: -50% -50%;
		animation: flip-ping 1.6s ease-out infinite;
	}
	.flip-tag b {
		display: grid;
		place-items: center;
		width: 1.35em;
		height: 1.35em;
		border-radius: 50%;
		background: #14090f;
		color: #ffe06a;
	}
	.flip-tag.off {
		translate: -50% calc(-50% - 2.4cqw);
	}
	.flip-tag.off.low {
		translate: -50% calc(-50% + 2.4cqw);
	}
	@keyframes flip-ping {
		from {
			box-shadow: 0 0 0 0 rgb(255 210 74 / 0.9);
		}
		to {
			box-shadow: 0 0 0 11px rgb(255 210 74 / 0);
		}
	}
	/* The whole map on a phone: the mark alone. */
	@container (max-width: 500px) {
		.flip-tag {
			padding: 1px;
		}
		.flip-tag span {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.flip-tag,
		.flip-edge {
			animation: none;
		}
	}
</style>
