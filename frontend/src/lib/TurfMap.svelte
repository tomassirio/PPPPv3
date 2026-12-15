<script lang="ts">
	// The living map (turf-living-map spec): Hoenn's region map from the cartridge, each zone filling
	// with the count's ink (Magma hatched from the west, Aqua lined from the east, by the split as the
	// count would go now), its outline who held it at the last count; contested zones dashed gold and
	// shimmering, a zone that flips at the count marked "!" and pulsing, a zone nobody scored in
	// dotted. Every zone is a button (Tab, Enter or Space): onpick opens its sheet. Teammates sit on
	// their zones. The zone flip of 8d plays here too.
	import type { ScoreRow, Side, Zone } from './api.ts';
	import { regionMap } from './api.ts';
	import Avatar from './Avatar.svelte';
	import { grid, townCells, W, H } from './hoenn.ts';
	import { centreOf } from './marks.ts';
	import { ink, pts, shapes, weightMark } from './turf.ts';
	import { flipNews, flipped, remember, remembered, states, type ZoneState } from './motion.ts';

	let {
		zones,
		selected,
		onpick,
		band = [0.45, 0.55],
		mates = [],
		me = null,
		labels = true
	}: {
		zones: Zone[];
		selected: string | null;
		onpick: (id: string) => void;
		band?: [number, number];
		/** You and your teammates, where.zone a zone's name. */
		mates?: ScoreRow[];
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
	// You and teammates grouped by zone; your own pin drawn last, on top.
	const pins = $derived.by(() => {
		const g = new Map<string, ScoreRow[]>();
		for (const r of mates) {
			const z = r.where.zone ? byName.get(r.where.zone) : undefined;
			if (z && centreOf(z.id)) g.set(z.id, [...(g.get(z.id) ?? []), r]);
		}
		return [...g.entries()]
			.map(([id, people]) => ({ id, c: centreOf(id)!, people: people.toSorted((a, b) => +(b.pib === me) - +(a.pib === me) || +b.where.online - +a.where.online) }))
			.toSorted((a, b) => +(a.people[0].pib === me) - +(b.people[0].pib === me));
	});
	const pct = (v: number, of: number) => `${(v / of) * 100}%`;
</script>

<div class="map" class:pic>
	<img class="region" src={regionMap} alt="" onload={() => (pic = true)} onerror={() => (pic = false)} />
	<svg viewBox="0 0 {W} {H}" role="group" aria-label="Map of Hoenn. Each zone is a button: open it to see what the count will do there.">
		<defs>
			<pattern id="ink-magma" width="0.3" height="0.3" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
				<rect width="0.3" height="0.3" fill="var(--magma)" />
				<rect width="0.1" height="0.3" fill="var(--magma-shade)" />
			</pattern>
			<pattern id="ink-aqua" width="0.3" height="0.3" patternUnits="userSpaceOnUse">
				<rect width="0.3" height="0.3" fill="var(--aqua)" />
				<rect width="0.3" height="0.09" fill="var(--aqua-shade)" />
			</pattern>
			<pattern id="ink-none" width="0.34" height="0.34" patternUnits="userSpaceOnUse">
				<circle cx="0.17" cy="0.17" r="0.045" fill="var(--text)" opacity="0.32" />
			</pattern>
			<linearGradient id="shine" x1="0" x2="1">
				<stop offset="0" stop-color="var(--contested)" stop-opacity="0" />
				<stop offset="0.5" stop-color="var(--contested)" stop-opacity="0.6" />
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
			{@const split = s.x0 + (i.share ?? 0) * (s.x1 - s.x0)}
			<g
				class="zone"
				class:sel={selected === z.id}
				class:contested={i.contested}
				class:flips={i.flips}
				data-holder={z.holder ?? 'none'}
				role="button"
				tabindex="0"
				aria-label={label(z)}
				aria-pressed={selected === z.id}
				onclick={() => onpick(z.id)}
				onkeydown={(e) => key(e, z.id)}
			>
				<g clip-path="url(#clip-{z.id})">
					{#if i.share === null}
						<rect class="none" x={s.x0} y="0" width={s.x1 - s.x0} height={H} fill="url(#ink-none)" />
					{:else}
						<rect class="ink" x={s.x0} y="0" width={split - s.x0} height={H} fill="url(#ink-magma)" />
						<rect class="ink" x={split} y="0" width={s.x1 - split} height={H} fill="url(#ink-aqua)" />
					{/if}
					{#if i.contested}<rect class="shine" x={s.x0 - 2} y="0" width="2" height={H} fill="url(#shine)" style:--w="{s.x1 - s.x0 + 2}px" />{/if}
					{#each flips.filter((f) => f.z.id === z.id) as f (flipN)}
						{#each s.cells as c (`${c.x},${c.y}`)}
							<rect class="px" x={c.x} y={c.y} width="1" height="1" style:--from={fromColour[f.from]} style:--to={fromColour[f.z.holder ?? 'nobody']} style:--d="{rippleAt(c.x, c.y, f.c)}ms" />
						{/each}
					{/each}
				</g>
				<path class="edge" d={s.outline} />
				<path class="ring" d={s.outline} />
			</g>
		{/each}
	</svg>
	{#if labels}
		{#each townCells as t (t.id)}
			{@const z = byId.get(t.id)}
			{@const flip = t.side === 'left'}
			<span
				class="town"
				class:flip
				class:below={t.side === 'below'}
				aria-hidden="true"
				style:left={flip ? null : pct(t.x + 0.5, W)}
				style:right={flip ? pct(W - t.x - 0.5, W) : null}
				style:top={pct(t.y + 0.5, H)}
				><i></i><span class="tag"
					>{(z?.name ?? t.id).replace(/ (City|Town)$/, '').toUpperCase()}{#if z && weightMark(z)}<b class="weight" class:jackpot={z.jackpot} data-side={z.jackpot ? undefined : (z.holder ?? undefined)}>{weightMark(z)}</b>{/if}</span
				></span
			>
		{/each}
	{/if}
	{#each pins as p (p.id)}
		{@const lead = p.people[0]}
		<span
			class="pin"
			class:you={lead.pib === me}
			class:online={p.people.some((r) => r.where.online)}
			data-side={lead.side}
			aria-hidden="true"
			style:left={pct(p.c.x + 0.5, W)}
			style:top={pct(p.c.y + 0.5, H)}
		>
			<span class="av"><Avatar name={lead.name} picture={lead.picture} /></span>
			{#if p.people.length > 1}<span class="more">+{p.people.length - 1}</span>{/if}
		</span>
	{/each}
	<svg class="marks" viewBox="0 0 {W} {H}" aria-hidden="true">
		{#each ordered as z (z.id)}
			{@const i = ink(z, band)}
			{@const c = centreOf(z.id)}
			{#if i.flips && c}
				<g class="bang" aria-hidden="true" transform="translate({c.x + 0.92} {c.y + 0.1})">
					<circle class="pulse" r="0.42" />
					<circle r="0.36" />
					<text y="0.15" text-anchor="middle">!</text>
				</g>
			{/if}
		{/each}
		{#each ordered.filter((z) => z.jackpot) as z (z.id)}
			{@const c = centreOf(z.id)}
			{#if c}
				<g class="jack" aria-hidden="true" transform="translate({c.x + 0.5} {c.y + 0.85})">
					<rect x="-0.62" y="-0.3" width="1.24" height="0.6" rx="0.12" />
					<text y="0.15" text-anchor="middle">×{z.weight}</text>
				</g>
			{/if}
		{/each}
	</svg>
	{#key flipN}
		{#each flips as f (f.z.id)}
			<img class="landed" src="/ui/{f.z.holder}.png" alt="" style:left={pct(f.c.x + 0.5, W)} style:top={pct(f.c.y + 0.5, H)} style:--d="{f.end + 250}ms" />
		{/each}
	{/key}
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
	.map {
		position: relative;
		aspect-ratio: 28 / 15;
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
	svg {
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
		opacity: 0.58;
		transition: opacity var(--in);
	}
	.none {
		opacity: 0.9;
	}
	.zone:hover .ink,
	.sel .ink {
		opacity: 0.8;
	}
	/* The outline: who held it at the last count; nobody's a faint line. */
	.edge {
		fill: none;
		stroke: rgb(255 255 255 / 0.22);
		stroke-width: 0.06;
		stroke-linecap: square;
	}
	[data-holder='magma'] .edge {
		stroke: var(--magma-tint);
		stroke-width: 0.13;
	}
	[data-holder='aqua'] .edge {
		stroke: var(--aqua-tint);
		stroke-width: 0.13;
	}
	.contested .edge {
		stroke: var(--contested);
		stroke-width: 0.13;
		stroke-dasharray: 0.28 0.18;
		stroke-linecap: butt;
	}
	/* Selected or focused: a white ring over the outline. */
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
	/* Flips at the count: a gold "!" in a pulsing ring. */
	.bang {
		pointer-events: none;
	}
	.bang circle {
		fill: var(--contested);
		stroke: var(--bg);
		stroke-width: 0.08;
	}
	.bang .pulse {
		fill: none;
		stroke: var(--contested);
		stroke-width: 0.1;
		transform-box: fill-box;
		transform-origin: center;
		animation: pulse 1.6s ease-out infinite;
	}
	@keyframes pulse {
		from {
			transform: scale(1);
			opacity: 0.9;
		}
		to {
			transform: scale(2.1);
			opacity: 0;
		}
	}
	.bang text {
		font: 700 0.5px/1 var(--font-body);
		fill: var(--accent-ink, #1b180e);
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
		display: flex;
		align-items: center;
		gap: 3px;
		translate: -2px -50%;
		pointer-events: none;
		z-index: 2;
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
		align-items: center;
		gap: 3px;
		font-family: var(--font-label);
		font-size: 9px;
		line-height: 1;
		white-space: nowrap;
		color: #f3f1ea;
		text-shadow:
			0 0 3px rgb(0 0 0),
			0 1px 2px rgb(0 0 0),
			0 0 6px rgb(0 0 0 / 0.85);
	}
	.town .weight {
		font-size: 8px;
		line-height: 1.2;
		padding: 0 3px;
		border-radius: 3px;
		text-shadow: none;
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
	.pin {
		position: absolute;
		translate: -50% -50%;
		z-index: 3;
		width: 22px;
		height: 22px;
		border-radius: 50%;
		pointer-events: none;
		background: var(--panel);
		color: var(--text);
		font-size: 8px;
		font-weight: 700;
		box-shadow:
			0 0 0 2px var(--accent),
			0 2px 6px rgb(0 0 0 / 0.75);
		opacity: 0.8;
	}
	.pin.online {
		opacity: 1;
	}
	.pin.you {
		z-index: 4;
		opacity: 1;
		box-shadow:
			0 0 0 2px var(--bg),
			0 0 0 4px var(--gold),
			0 2px 8px rgb(0 0 0 / 0.85);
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
		position: absolute;
		top: -6px;
		right: -8px;
		padding: 0 3px;
		min-width: 13px;
		height: 13px;
		border-radius: 999px;
		background: var(--bg);
		border: 1px solid var(--border-strong);
		font-size: 8px;
		line-height: 11px;
		text-align: center;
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
	@media (max-width: 767px) {
		.town {
			display: none;
		}
		.pin {
			width: 16px;
			height: 16px;
			font-size: 6px;
		}
		.pin .more {
			display: none;
		}
	}
	/* Reduced motion: nothing moves. The flip fades instead. */
	@media (prefers-reduced-motion: reduce) {
		.shine,
		.bang .pulse,
		.typed span,
		.cur {
			animation: none;
		}
		.shine {
			opacity: 0.5;
			transform: translateX(calc(var(--w) / 2));
		}
		.bang .pulse {
			opacity: 0;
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
</style>
