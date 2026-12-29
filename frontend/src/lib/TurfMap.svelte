<script lang="ts">
	// The turf map (one-map-language spec), on HoennMap: Hoenn itself, each held zone in its holder's colour with
	// one of its grunts on patrol. The rival's share at the count as it would go now is the rival's colour, up to a
	// torn seam. Two grunts face to face in a dashed gold edge: too close to call. A gold edge and a boss: that side
	// takes it at the count. Nobody's zone is cream (the sea's own blue would pass for Aqua's). The zone flip of 8d plays here too.
	import type { ScoreRow, Side, Zone } from './api.ts';
	import HoennMap, { type Actor, type MapZone } from './HoennMap.svelte';
	import { across, CELL, middle, places, WORLD } from './hoenn.ts';
	import { ink, part, pts, weightMark } from './turf.ts';
	import { flipNews, flipped, remember, remembered, states, type ZoneState } from './motion.ts';

	let {
		zones,
		selected,
		onpick,
		band = [0.45, 0.55],
		mates = [],
		enemies = [],
		me = null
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
	} = $props();

	const sideName = (s: Side) => (s === 'magma' ? 'Magma' : 'Aqua');
	const label = (z: Zone) => {
		const i = ink(z, band);
		const held = z.holder ? `Held by ${sideName(z.holder)}` : 'Nobody holds it';
		const pts_ = i.share === null ? 'No points yet' : `At the count Magma ${pts(i.magma)}, Aqua ${pts(i.aqua)}`;
		return `${z.name}, ×${z.weight}${z.jackpot ? ', the jackpot zone' : ''}. ${held}. ${pts_}.${i.contested ? ' Contested.' : ''}${i.flips ? ' Flips at the count.' : ''}`;
	};
	const drawn = $derived(
		zones.map((z): MapZone => {
			const i = ink(z, band);
			return { id: z.id, name: z.name, look: z.holder ?? 'nobody', label: label(z), edge: i.flips ? 'act' : i.contested ? 'close' : undefined };
		})
	);
	/** The sides with ink on a zone that is not theirs, and how much of it each covers. */
	const inked = (z: Zone) => {
		const { share } = ink(z, band);
		if (share === null) return [];
		return ([['magma', share], ['aqua', 1 - share]] as const).filter(([side, n]) => side !== z.holder && n > 0.02).map(([side, n]) => ({ side, at: part(z.id, side, n) }));
	};
	/** The war seams: the torn edge at the end of each part, a stretch at a time. HTML over the map and not SVG in it, so
	 * that running along the zone paints nothing anew. */
	const TOOTH = CELL / 3;
	const fronts = $derived(
		zones.flatMap((z) => {
			if (!places[z.id]) return [];
			return inked(z).flatMap(({ side, at: p }) => {
				const at = p.tall ? (side === 'aqua' ? p.y : p.y + p.h) : side === 'aqua' ? p.x : p.x + p.w;
				return across(z.id, at, p.tall).map(([from, to], i) => ({ key: `${z.id}-${side}-${i}`, tall: p.tall, at, from, len: to - from }));
			});
		})
	);
	/** Teeth of a third of a cell, one more than fits. */
	const teeth = (len: number, tall: boolean) =>
		'M' + Array.from({ length: Math.round((2 * len) / TOOTH) + 3 }, (_, i) => [(i / 2) * TOOTH, i % 2 ? 4.8 : 1.2]).map(([a, b]) => (tall ? `${a} ${b}` : `${b} ${a}`)).join('L');

	const byId = $derived(new Map(zones.map((z) => [z.id, z])));
	const byName = $derived(new Map(zones.map((z) => [z.name, z])));
	// Everyone standing in a zone is one stack on it: you first, then your side, then who else is online;
	// up to three show, the rest is the count.
	const pins = $derived.by(() => {
		const at = new Map<string, ScoreRow[]>();
		for (const p of [...mates, ...enemies]) {
			const z = p.where.zone ? byName.get(p.where.zone) : undefined;
			if (z && places[z.id]) at.set(z.id, [...(at.get(z.id) ?? []), p]);
		}
		const ours = new Set(mates.map((m) => m.pib));
		return [...at].map(([key, people]) => ({
			key,
			...middle(key)!,
			people: people
				.toSorted((a, b) => +(b.pib === me) - +(a.pib === me) || +ours.has(b.pib) - +ours.has(a.pib) || +b.where.online - +a.where.online)
				.map((p) => ({ pib: p.pib, sprite: p.sprite, side: p.side, online: p.where.online }))
		}));
	});
	const crowd = $derived(new Set(pins.map((p) => p.key)));

	/** A grunt's beat: its side's end of the zone the long way, up to the front, as far as fits a small map (0.9 px a
	 * unit); on the spot where nothing does. */
	const beat = (z: Zone, side: Side): Pick<Actor, 'x' | 'y' | 'does' | 'far'> => {
		const { share } = ink(z, band);
		const p = part(z.id, side, share === null ? 1 : side === 'magma' ? share : 1 - share);
		const c = middle(z.id)!;
		const len = p.tall ? p.h : p.w;
		const at = len < CELL / 2 ? c : p.tall ? { x: c.x, y: p.y + p.h / 2 } : { x: p.x + p.w / 2, y: c.y };
		const far = Math.floor((len * 0.9 - (p.tall ? 32 : 16)) / 32);
		return { ...at, ...(far < 1 ? { does: 'marches' } : { does: p.tall ? 'along' : 'across', far }) };
	};

	/** Who stands on each zone, for its side. A zone with players on it needs no grunt. */
	const actors = $derived(
		zones.flatMap((z, n): Actor[] => {
			const i = ink(z, band);
			const c = middle(z.id);
			if (!c) return [];
			if (i.flips) {
				const y = crowd.has(z.id) ? c.y - 14 : c.y;
				return i.next ? [{ key: z.id, x: c.x, y, id: i.next === 'magma' ? 'maxie' : 'archie', act: true }] : [];
			}
			if (crowd.has(z.id)) return [];
			if (i.contested) {
				// Face to face over the front.
				const p = part(z.id, 'magma', i.share ?? 0.5);
				const at = p.tall ? { x: c.x, y: p.y + p.h } : { x: p.x + p.w, y: c.y };
				const off = p.tall && p.w <= CELL ? 7 : 10;
				return [
					{ key: `${z.id}-m`, x: at.x - off, y: at.y, id: n % 2 ? 'magma_f' : 'magma_m', face: 'right', does: 'marches', fights: true },
					{ key: `${z.id}-a`, x: at.x + off, y: at.y, id: n % 3 ? 'aqua_m' : 'aqua_f', face: 'left', does: 'marches', fights: true }
				];
			}
			if (!z.holder || !z.id.startsWith('route-')) return [];
			const way = beat(z, z.holder);
			// Another way is another grunt: they fade over, where one would jump into its new stride.
			return [{ key: `${z.id}-${z.holder}-${way.does}-${way.far}`, ...way, id: `${z.holder}_${n % 2 ? 'f' : 'm'}`, delay: ((n * 37) % 48) / 10, extra: true }];
		})
	);

	// Zone flip (8d, canvas MotionDesk): over the zones a side took since this browser last read the map the
	// winner's colour spreads (HoennMap does that for any new look), its emblem lands, the news types out. The
	// first read only remembers.
	const SEEN = 'pppp.turf.seen';
	let flips = $state<Zone[]>([]);
	let flipN = $state(0);
	let news = $state('');
	$effect(() => {
		const seen = remembered<Record<string, ZoneState> | null>(SEEN, null);
		remember(SEEN, states(zones));
		const f = seen ? flipped(seen, zones) : [];
		if (!f.length) return;
		flips = f.filter((z) => places[z.id]);
		flipN++;
		news = flipNews(f);
	});
	const pct = (v: number, of: number) => `${(v / of) * 100}%`;
</script>

<HoennMap label="Map of Hoenn. Each zone is a button: open it to see what the count will do there." zones={drawn} {selected} {onpick} {pins} {me} {actors}>
	{#snippet fill(id)}
		{@const z = byId.get(id)!}
		{#each inked(z) as { side, at } (side)}
			<rect class="ink" clip-path="url(#clip-{id})" x={at.x} y={at.y} width={at.w} height={at.h} fill="var(--map-{side})" />
		{/each}
	{/snippet}
	{#snippet weight(id)}
		{@const z = byId.get(id)}
		{#if z && weightMark(z)}<i class:jackpot={z.jackpot}>{z.jackpot ? '★ ' : ''}{weightMark(z)}</i>{/if}
	{/snippet}
	{#each fronts as f (f.key)}
		{@const [w, h] = f.tall ? [f.len, 6] : [6, f.len]}
		<span class="front" class:tall={f.tall} aria-hidden="true" style:left={pct(f.tall ? f.from : f.at - 3, WORLD.w)} style:top={pct(f.tall ? f.at - 3 : f.from, WORLD.h)} style:width={pct(w, WORLD.w)} style:height={pct(h, WORLD.h)}>
			<svg viewBox="0 0 {f.tall ? w + TOOTH : w} {f.tall ? h : h + TOOTH}" style:--long="{(1 + TOOTH / f.len) * 100}%" style:--tooth="{(-100 * TOOTH) / (f.len + TOOTH)}%">
				<path class="seam" d={teeth(f.len, f.tall)} /><path class="seam cream" d={teeth(f.len, f.tall)} />
			</svg>
		</span>
	{/each}
	<!-- A town says its weight after its name; a route's ×10 stands on it. -->
	{#each zones.filter((z) => z.jackpot && z.id.startsWith('route-') && places[z.id]) as z (z.id)}
		<b class="ten" style:left={pct(middle(z.id)!.x, WORLD.w)} style:top={pct(places[z.id][1] + places[z.id][3], WORLD.h)}>★ {weightMark(z)}</b>
	{/each}
	{#key flipN}
		{#each flips as z (z.id)}
			{#if z.holder}<img class="landed" src="/ui/{z.holder}.png" alt="" style:left={pct(middle(z.id)!.x, WORLD.w)} style:top={pct(middle(z.id)!.y, WORLD.h)} />{/if}
		{/each}
	{/key}
</HoennMap>
{#if news}
	{#key flipN}
		<p class="news" role="status" style:--d="600ms">
			<span class="typed" role="img" aria-label={news}>{#each [...news] as ch, i (i)}<span aria-hidden="true" style:--i={i}>{ch}</span>{/each}</span>
			<button class="cur" aria-label="Close" onclick={() => (news = '')}>▼</button>
		</p>
	{/key}
{/if}

<style>
	.front {
		position: absolute;
		z-index: 1;
		overflow: hidden;
		pointer-events: none;
	}
	/* It never rests: its teeth run along it, a tooth a round. */
	.front svg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: var(--long);
		animation: front 0.9s linear infinite;
	}
	.front.tall svg {
		width: var(--long);
		height: 100%;
		animation-name: front-tall;
	}
	@keyframes front {
		to {
			transform: translateY(var(--tooth));
		}
	}
	@keyframes front-tall {
		to {
			transform: translateX(var(--tooth));
		}
	}
	.seam {
		fill: none;
		stroke: #14090f;
		stroke-width: 3.4;
	}
	.seam.cream {
		stroke: #fff8ee;
		stroke-width: 1.2;
	}
	.ten {
		position: absolute;
		z-index: 2;
		translate: -50% -40%;
		padding: 0 0.5em;
		border: 2px solid #14090f;
		background: linear-gradient(135deg, #fff, #fde047 50%, #f59e0b);
		color: #14090f;
		font: 400 clamp(9px, 1.15cqw, 15px) / 1.4 var(--font-label);
		pointer-events: none;
	}
	.landed {
		position: absolute;
		width: min(40px, 5cqw);
		z-index: 5;
		translate: -50% -50%;
		image-rendering: pixelated;
		pointer-events: none;
		filter: drop-shadow(0 2px 4px rgb(0 0 0 / 0.6));
		animation: landed 3s ease-out 500ms both;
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
	/* Reduced motion: nothing moves. The emblem fades instead. */
	@media (prefers-reduced-motion: reduce) {
		.front svg,
		.typed span,
		.cur {
			animation: none;
		}
		.landed {
			animation: fade 3s ease-out both;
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
