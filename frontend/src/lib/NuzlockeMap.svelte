<script lang="ts">
	// The Nuzlocke map (one-map-language spec), on HoennMap: each area in the colour of what its one encounter came to,
	// with the Pokémon caught there walking on it, one of Mt. Pyre's gravestones once it fell, or the shadow of the
	// one that got away. As the game has it: still open. A gold edge: you stand in it and can catch now. Caves and
	// the like are round pins where the region map has them.
	import type { AreaRow } from './api.ts';
	import { zoneIds } from './hoenn.ts';
	import HoennMap, { type Actor, type MapZone, type Person } from './HoennMap.svelte';
	import { areaState, areaWords, areaZone, markAt, pins } from './nuzlocke.ts';

	let {
		rows,
		selected,
		ring = null,
		onpick,
		only = null,
		hot = null,
		you,
		me,
		focus
	}: {
		/** The areas with wild Pokémon (areaNames'). */
		rows: AreaRow[];
		/** The picked area. */
		selected: number | null;
		/** A zone to ring that is no area (a fallen one's town). */
		ring?: string | null;
		onpick: (area: number) => void;
		/** Only areas in this state stand out. */
		only?: ReturnType<typeof areaState> | null;
		/** The area you can catch in now. */
		hot?: number | null;
		you?: { x: number; y: number };
		me: Person | null;
		focus?: { x: number; y: number };
	} = $props();

	const byZone = $derived(new Map(rows.flatMap((r) => (areaZone(r.name) ? [[areaZone(r.name)!, r] as const] : []))));
	const caves = $derived(pins(rows));
	const faded = (r: AreaRow) => only !== null && areaState(r) !== only;
	const label = (r: AreaRow) => `${r.name}: ${areaWords(r)}`;
	const looks = { open: 'wild', caught: 'caught', dead: 'dead', away: 'away' } as const;
	const zones = $derived(
		zoneIds.map((id): MapZone => {
			const r = byZone.get(id);
			return r ? { id, name: r.name, look: looks[areaState(r)], label: label(r), edge: r.id === hot ? 'act' : undefined, faded: faded(r) } : { id, name: '', look: 'idle', label: '', idle: true, faded: only !== null };
		})
	);
	/** What stands on an area: nothing while it is open. */
	const actors = $derived(
		[...[...byZone].map(([id, row]) => ({ row, ...markAt(id, caves) })), ...caves].flatMap(({ row, x, y }): Actor[] => {
			const s = areaState(row);
			if (s === 'open') return [];
			const at = { key: String(row.id), x, y, faded: faded(row) };
			return [s === 'dead' ? at : { ...at, dex: row.species, delay: (row.id % 5) / 10, gone: s === 'away' }];
		})
	);
	const picked = $derived([...byZone].find(([, r]) => r.id === selected)?.[0] ?? ring);
	/** You stand beside a mark, not on it. */
	const pin = $derived.by(() => {
		if (!you || !me) return [];
		const on = actors.some((a) => Math.hypot(a.x - you.x, a.y - you.y) < 14);
		return [{ key: 'you', x: on ? you.x - 14 : you.x, y: you.y, people: [me] }];
	});
	const colour = (r: AreaRow) => `var(--map-${areaState(r) === 'open' ? 'land' : areaState(r)})`;
	const key = (e: KeyboardEvent, id: number) => {
		if (e.key === 'Enter' || e.key === ' ') {
			e.preventDefault();
			onpick(id);
		}
	};
</script>

<HoennMap
	label="Map of Hoenn. Each area is a button: open it to see its encounter."
	{zones}
	selected={picked}
	onpick={(id) => onpick(byZone.get(id)!.id)}
	{actors}
	pins={pin}
	me={me?.pib ?? null}
	{focus}
>
	{#snippet marks()}
		{#each rows.filter((r) => r.shinies?.length && areaZone(r.name)) as r (r.id)}
			{@const at = markAt(areaZone(r.name)!, caves)}
			<text x={at.x + 9} y={at.y - 6}>★</text>
		{/each}
		{#each caves as s (s.row.id)}
			<g
				class="cave"
				class:sel={s.row.id === selected}
				class:hot={s.row.id === hot}
				class:faded={faded(s.row)}
				role="button"
				tabindex="0"
				aria-label={label(s.row)}
				aria-pressed={s.row.id === selected}
				transform="translate({s.x} {s.y})"
				onclick={() => onpick(s.row.id)}
				onkeydown={(e) => key(e, s.row.id)}
			>
				<title>{label(s.row)}</title>
				<circle r="8" fill={colour(s.row)} />
				{#if !s.row.species}<path d="M-4.2 4.5V0a4.2 4.2 0 0 1 8.4 0V4.5z" />{/if}
			</g>
		{/each}
	{/snippet}
</HoennMap>

<style>
	text {
		font: 700 13px/1 var(--font-body);
		fill: var(--map-gold);
		stroke: #14090f;
		stroke-width: 3;
		paint-order: stroke;
		pointer-events: none;
	}
	.cave {
		cursor: pointer;
		outline: none;
		transition: opacity 180ms ease;
	}
	.cave.faded {
		opacity: 0.22;
	}
	circle {
		stroke: #14090f;
		stroke-width: 2.4;
	}
	.cave path {
		fill: #14090f;
	}
	.cave:hover {
		filter: brightness(1.12);
	}
	.hot circle {
		stroke: var(--map-gold);
		stroke-width: 3.4;
	}
	.sel circle,
	.cave:focus-visible circle {
		stroke: #fff8ee;
		stroke-width: 3.4;
	}
	@media (prefers-reduced-motion: reduce) {
		.cave {
			transition: none;
		}
	}
</style>
