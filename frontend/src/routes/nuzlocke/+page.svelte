<script lang="ts">
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { live } from '#lib/live.svelte.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { modes } from '#lib/modes.ts';
	import { gameName } from '#lib/names.ts';
	import { icons } from '#lib/icons.ts';
	import { areaNames, areaState, areaWords, areaZone, championLine, hereAt, pins, ratesOf, stonesAt } from '#lib/nuzlocke.ts';
	import { MapZoom } from '#lib/mapZoom.svelte.ts';

	// Mt. Pyre at night: the fallen's stones on the ridge, or the living party while nobody has fallen, and
	// Hoenn right under them with a small stone where each one fell. Beside it (a phone: below) the slab of
	// what is picked, the counts, which filter the map, the party, and the Areas/Squad lists.
	let view = $state<brain.NuzlockeView | null>();
	let progress = $state<brain.Progress | null>(null);
	let dexNames = $state<string[]>([]);
	let pic = $state(false);
	let sel = $state<number | null>(null);
	let dockTab = $state<'areas' | 'squad'>('areas');
	let filter = $state<'used' | 'open' | 'lost' | 'all' | null>(null);
	let mapFocus = $state<'caught' | 'dead' | 'away' | 'open' | null>(null);
	let expanded = $state<Record<string, boolean>>({});
	let query = $state('');
	let rulesDialog = $state<HTMLDialogElement>();
	const zoom = new MapZoom();

	const load = () => {
		brain.nuzlocke().then(
			(v) => (view = v),
			() => (view = null)
		);
		brain.progress().then(
			(p) => (progress = p),
			() => {}
		);
	};
	load();
	brain.dex().then((d) => (dexNames = d.species.map((e) => e.name)), () => {});

	$effect(() => {
		if (live.nuzlocke?.newGame || live.nuzlocke?.died || live.partyTick) untrack(load);
	});

	const rows = $derived(areaNames(view?.areas ?? []));
	const byZone = $derived(new Map(rows.flatMap((r) => (areaZone(r.name) ? [[areaZone(r.name)!, r] as const] : []))));
	const offGrid = $derived(pins(rows));
	const shinyAt = $derived(
		rows.flatMap((r) => {
			if (!r.shinies?.length) return [];
			const c = areaZone(r.name) ? centreOf(areaZone(r.name)!) : offGrid.find((p) => p.row === r);
			return c ? [{ r, x: c.x + (areaZone(r.name) ? 0.5 : 0), y: c.y + (areaZone(r.name) ? 0.5 : 0) }] : [];
		})
	);

	const here = $derived(live.nuzlocke?.status.here ?? view?.status.here);
	const youAt = $derived(hereAt(here, rows));
	const cur = $derived(sel ?? here?.id ?? null);
	const picked = $derived(rows.find((r) => r.id === cur));
	/** The stone picked, on the map or in the yard: the slab tells who lies there. */
	let stone = $state<string | null>(null);
	const graveKey = (g: brain.Grave) => `${g.key.personality}:${g.key.otid}`;
	const fallen = $derived(view?.graves.find((g) => graveKey(g) === stone));
	const fallenArea = $derived(fallen ? rows.find((r) => r.name === fallen.area) : undefined);
	const stones = $derived(stonesAt(view?.graves ?? [], rows));
	const sameSpot = (a: { x: number; y: number }, b: { x: number; y: number }) => Math.hypot(a.x - b.x, a.y - b.y) < 0.6;
	const youOnStone = $derived(!!youAt && stones.some((s) => sameSpot(s, youAt)));
	let yard: HTMLElement | undefined = $state();
	function pickStone(g: brain.Grave, onMap = false) {
		sel = null; // so that any area tapped next is a change
		stone = graveKey(g);
		if (onMap) yard?.children[view!.graves.indexOf(g)]?.scrollIntoView({ block: 'nearest', inline: 'center', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
		else {
			const at = stones.find((p) => p.graves.includes(g));
			if (at && zoom.zoomed) zoom.centre(at.x / W, at.y / H, true);
		}
	}
	function pickMapStone(graves: brain.Grave[]) {
		const i = graves.findIndex((g) => graveKey(g) === stone);
		pickStone(graves[(i + 1) % graves.length], true);
	}
	const fellOn = (at: string) => new Date(at).toLocaleDateString(undefined, { day: 'numeric', month: 'short' });
	$effect(() => {
		if (sel !== null) stone = null; // an area picked: the slab is the area's again
	});
	const isViewingHere = $derived(sel === null || (here !== undefined && sel === here.id));

	const caughtCount = $derived(rows.filter((r) => areaState(r) === 'caught').length);
	const deadCount = $derived(rows.filter((r) => areaState(r) === 'dead').length);
	const awayCount = $derived(rows.filter((r) => areaState(r) === 'away').length);
	const usedCount = $derived(rows.filter((r) => r.species).length);
	const openCount = $derived(rows.filter((r) => areaState(r) === 'open').length);
	const lostCount = $derived(awayCount + deadCount);
	const shinies = $derived(rows.reduce((n, r) => n + (r.shinies?.length ?? 0), 0));
	const living = $derived(view?.alive ? view.alive.party + view.alive.pc + view.alive.daycare : 0);

	const activeFilter = $derived(filter ?? (usedCount > 0 ? 'used' : 'all'));
	const filteredRows = $derived.by(() => {
		const q = query.trim().toLowerCase();
		return rows.filter((r) => {
			const st = areaState(r);
			if (mapFocus && st !== mapFocus) return false;
			if (!mapFocus) {
				if (activeFilter === 'used' && st === 'open') return false;
				if (activeFilter === 'open' && st !== 'open') return false;
				if (activeFilter === 'lost' && st !== 'away' && st !== 'dead') return false;
			}
			if (!q) return true;
			const hay = `${r.name} ${r.speciesName ?? ''} ${r.nickname ?? ''}`.toLowerCase();
			return hay.includes(q);
		});
	});

	type AreaGroup = { id: 'routes' | 'towns' | 'landmarks'; label: string; items: brain.AreaRow[] };
	const routeNum = (name: string) => {
		const m = /^Route (\d+)/i.exec(name);
		return m ? Number(m[1]) : 9999;
	};
	const groupedRows = $derived.by<AreaGroup[]>(() => {
		const routes: brain.AreaRow[] = [];
		const towns: brain.AreaRow[] = [];
		const landmarks: brain.AreaRow[] = [];
		for (const r of filteredRows) {
			if (/^Route \d+/i.test(r.name)) routes.push(r);
			else if (/\b(?:Town|City)$/i.test(r.name)) towns.push(r);
			else landmarks.push(r);
		}
		routes.sort((a, b) => routeNum(a.name) - routeNum(b.name));
		towns.sort((a, b) => a.name.localeCompare(b.name));
		landmarks.sort((a, b) => a.name.localeCompare(b.name));
		return [
			{ id: 'routes' as const, label: 'Routes', items: routes },
			{ id: 'towns' as const, label: 'Towns & Cities', items: towns },
			{ id: 'landmarks' as const, label: 'Caves, Woods & Landmarks', items: landmarks }
		].filter((g) => g.items.length > 0);
	});

	function isGroupOpen(id: string): boolean {
		if (query.trim().length > 0) return true;
		return expanded[id] ?? matchMedia('(min-width: 1000px) and (min-height: 501px)').matches; // beside the map there is room
	}

	function toggleGroup(id: string) {
		expanded[id] = !isGroupOpen(id);
	}

	const shortBadge: Record<string, string> = {
		caught: 'Caught',
		dead: 'Fallen',
		away: 'Lost',
		open: 'Open'
	};

	const legendItems = $derived([
		{ key: 'caught' as const, label: 'Caught', count: caughtCount },
		{ key: 'dead' as const, label: 'Fallen', count: deadCount },
		{ key: 'away' as const, label: 'Got away', count: awayCount },
		{ key: 'open' as const, label: 'Open', count: openCount }
	]);

	const fullModeName = modes.find((m) => m.id === 'nuzlocke')?.name ?? 'Ultra Super Omega Archi Big-D Never Taxi Trainer';

	type RuleItem = { id: string; item: string; tone: 'dead' | 'away' | 'ok' | 'gold' | 'info'; tag?: string; title: string; desc: string };

	// Tier 1: Ironclad Nuzlocke laws (largest, 2× pixel-perfect 48px sprites)
	const heroRules: RuleItem[] = [
		{ id: 'grave', item: 'Spell Tag', tone: 'dead', tag: 'Core law', title: 'Fainted is dead', desc: 'Gone for good — straight to the Graveyard.' },
		{ id: 'area', item: 'Ultra Ball', tone: 'away', tag: 'Core law', title: 'One per area', desc: 'First wild encounter only. Flee, faint, or run = spent.' }
	];

	// Tier 2: High-stakes & bond rules (medium)
	const majorRules: RuleItem[] = [
		{ id: 'wipe', item: 'Escape Rope', tone: 'dead', title: 'Party wiped?', desc: 'Up to 6 PC Pokémon step in. None left = Game Over.' },
		{ id: 'tag', item: 'Soothe Bell', tone: 'info', title: 'Nicknames required', desc: 'Every caught or gifted Pokémon must be named.' }
	];

	// Tier 3: Supporting clauses (compact)
	const clauseRules: RuleItem[] = [
		{ id: 'ball', item: 'Poké Ball', tone: 'info', title: 'Poké Balls first', desc: 'Starts once you get Poké Balls.' },
		{ id: 'dupe', item: 'Repeat Ball', tone: 'ok', title: 'Dupe clause', desc: 'Skip families you already caught.' },
		{ id: 'shiny', item: 'Star Piece', tone: 'gold', title: 'Shiny clause', desc: 'Shinies are always free.' },
		{ id: 'hmditto', item: 'HM01', tone: 'gold', title: 'Mr. Slave (HM Ditto)', desc: 'A Lv. 1 Shiny Ditto in PC Box 1 uses unlocked HMs while in your party, gains no EXP, and cannot die.' }
	];

	function toggleLegend(key: 'caught' | 'dead' | 'away' | 'open') {
		mapFocus = mapFocus === key ? null : key;
		if (mapFocus) dockTab = 'areas';
	}

	function pickTabFilter(next: 'used' | 'open' | 'lost' | 'all') {
		mapFocus = null;
		filter = next;
	}

	const stateLine = $derived(
		!view ? '' : view.run.endedAt ? 'Game over: no living Pokémon left' : view.run.clearedAt ? championLine(view.run) : 'Rules active'
	);
	const ruled = $derived(!!view?.run.active && !view.run.clearedAt && !view.run.endedAt);
	const rates = $derived(view ? ratesOf('nuzlocke', view.run.clearedAt ? (view.run.clearedMode ?? 'nuzlocke') : undefined) : { turf: 1.6, points: 1.6 });

	function statusPill(r: brain.AreaRow): { label: string; state: string } {
		const st = areaState(r);
		if (st === 'open') return { label: 'Open', state: 'open' };
		if (st === 'caught') return { label: 'Caught', state: 'caught' };
		if (st === 'dead') return { label: 'Fallen', state: 'dead' };
		return { label: 'Got away', state: 'away' };
	}

	function hpTone(hp: number, max: number): 'ok' | 'mid' | 'low' {
		if (!max) return 'ok';
		const pct = hp / max;
		if (pct <= 0.25) return 'low';
		if (pct <= 0.5) return 'mid';
		return 'ok';
	}

	function areaPoint(r: brain.AreaRow): { x: number; y: number } | null {
		const z = areaZone(r.name);
		const c = z ? centreOf(z) : undefined;
		if (c) return { x: (c.x + 0.5) / W, y: (c.y + 0.5) / H };
		const p = offGrid.find((o) => o.row.id === r.id);
		if (p) return { x: p.x / W, y: p.y / H };
		return r.w > 0 ? { x: (r.x + r.w / 2) / W, y: (r.y + r.h / 2) / H } : null;
	}

	function focusPoint(): { x: number; y: number } {
		if (fallen) {
			const at = stones.find((p) => p.graves.includes(fallen));
			if (at) return { x: at.x / W, y: at.y / H };
		}
		if (picked) {
			const p = areaPoint(picked);
			if (p) return p;
		}
		if (youAt) return { x: youAt.x / W, y: youAt.y / H };
		return { x: 0.5, y: 0.5 };
	}

	function jumpHere() {
		sel = null;
		if (youAt && zoom.zoomed) zoom.centre(youAt.x / W, youAt.y / H, true);
	}

	function pickArea(r: brain.AreaRow) {
		sel = r.id;
		const pt = areaPoint(r);
		if (pt && zoom.zoomed) zoom.centre(pt.x, pt.y, true);
	}
</script>

<svelte:head><title>Nuzlocke · PPPPv3</title></svelte:head>

<main class="cockpit">
	{#if me.mode !== undefined && me.mode !== 'nuzlocke'}
		<p class="muted only">Only for Nuzlocke players.</p>
	{:else if view}
		<header class="win top-bar poster-head">
			<h1 class="poster-title">Nuzlocke</h1>
			<p class="tags">
				<b class="tag">{view.alive ? `${living} alive, ` : ''}{view.graves.length || 'none'} fallen</b>
				<b class="tag gold num">×{rates.turf}</b>
				{#if shinies}<b class="tag num">★ {shinies}</b>{/if}
				{#if !ruled}<b class="tag">{stateLine}</b>{/if}
			</p>
			<button type="button" class="rules-btn" aria-label="Rules" onclick={() => rulesDialog?.showModal()}>
				<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M12 6.5C10 5 7 4.5 3 4.5V18c4 0 7 .5 9 2 2-1.5 5-2 9-2V4.5c-4 0-7 .5-9 2ZM12 6.5V20" />
				</svg>
			</button>
		</header>

		<div class="body">
				<section class="grave" aria-label="Your encounters on the map">
					{#if view.graves.length}
						<ol class="yard" aria-label="Fallen" bind:this={yard}>
							{#each view.graves as g (graveKey(g))}
								<li>
									<button type="button" aria-pressed={graveKey(g) === stone} onclick={() => pickStone(g)}>
										<img src={brain.dexSprite(g.species)} alt="" width="64" height="64" loading="lazy" /><span><b>{g.nickname}</b><small>Lv {g.level}</small></span>
									</button>
								</li>
							{/each}
						</ol>
						<div class="ridge" aria-hidden="true"></div>
					{:else if progress?.party.length}
						<ul class="yard hill" aria-label="Party">
							{#each progress.party.filter((m) => !m.egg) as m, i (i)}
								<li><img src={brain.dexSprite(m.dex)} alt={m.nick || dexNames[m.dex - 1] || `No. ${m.dex}`} width="96" height="96" /></li>
							{/each}
						</ul>
						<div class="ridge" aria-hidden="true"></div>
					{/if}
					<div class="framed edge map-frame">
						<div class="map-wrap">
							<div class="map-fit" class:zoomed={zoom.zoomed} {@attach zoom.pinch}>
								<div class="map" class:pic class:overview={!zoom.zoomed} style:--w={W} style:--h={H} style:--zoom={zoom.level}>
									<img class="region" src={brain.regionMap} alt="" onload={() => (pic = true)} onerror={() => (pic = false)} />
									{#each grid as line, y (y)}
										{#each line as zone, x (x)}
											{@const r = zone ? byZone.get(zone) : undefined}
											{#if r}
												{@const st = areaState(r)}
												<button
													class="cell"
													data-state={st}
													class:sel={!fallen && cur === r.id}
													class:faded={mapFocus !== null && st !== mapFocus}
													title="{r.name}: {areaWords(r)}"
													tabindex="-1"
													onclick={() => (sel = r.id)}
												></button>
											{:else}
												<span class="cell" class:land={!!zone}></span>
											{/if}
										{/each}
									{/each}
									{#each offGrid as p (p.row.id)}
										{@const st = areaState(p.row)}
										<button
											class="pin"
											data-state={st}
											class:sel={!fallen && cur === p.row.id}
											class:faded={mapFocus !== null && st !== mapFocus}
											style:left="{(p.x / W) * 100}%"
											style:top="{(p.y / H) * 100}%"
											title="{p.row.name}: {areaWords(p.row)}"
											tabindex="-1"
											onclick={() => (sel = p.row.id)}
										></button>
									{/each}
									{#each shinyAt as s (s.r.id)}
										<span class="star on-map" style:left="{(s.x / W) * 100}%" style:top="{(s.y / H) * 100}%">★</span>
									{/each}
									{#each stones as p (p.graves[0].area)}
										<button
											class="stone"
											class:sel={p.graves.some((g) => graveKey(g) === stone)}
											class:at-you={!!youAt && sameSpot(p, youAt)}
											style:left="{(p.x / W) * 100}%"
											style:top="{(p.y / H) * 100}%"
											aria-label="Fallen at {p.graves[0].area}: {p.graves.map((g) => g.nickname).join(', ')}"
											onclick={() => pickMapStone(p.graves)}>{p.graves.length > 1 ? p.graves.length : ''}</button>
									{/each}
									{#if youAt}
										<span
											class="you"
											class:on-stone={youOnStone}
											class:edge-l={youAt.x <= 2}
											class:edge-r={youAt.x >= W - 3}
											class:edge-b={youAt.y >= H - 2}
											style:left="{(youAt.x / W) * 100}%"
											style:top="{(youAt.y / H) * 100}%"
											title="You are here: {youAt.name}"
										>
											<i aria-hidden="true"></i><b>YOU</b>
										</span>
									{/if}
								</div>
							</div>
							<div class="map-controls">
								{#if zoom.zoomed && youAt}
									<button
										type="button"
										class="map-ctrl"
										aria-label="Center on your location"
										onclick={() => zoom.centre(youAt.x / W, youAt.y / H, true)}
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
					</div>

				</section>

				<aside class="side">

				<section class="framed paper inspector-bar" class:idle={!fallen && !picked && !(here && cur === here.id)} data-state={fallen ? 'dead' : picked ? areaState(picked) : 'safe'} aria-live="polite">
					{#if fallen}
						<div class="mon" data-state="dead">
							<span class="mon-well"><img src={brain.dexSprite(fallen.species)} alt="" width="52" height="52" /></span>
							<div class="mon-meta">
								<div class="mon-top">
									<h2>{fallen.nickname}</h2>
									<span class="status-pill" data-state="dead">Fallen</span>
									{#if fallenArea}
										<button type="button" class="jump-here" onclick={() => pickArea(fallenArea)}>{fallen.area}</button>
									{/if}
								</div>
								<p class="enc-line">{fallen.speciesName}, Lv {fallen.level}</p>
								<small class="muted">{fallen.area}, {fellOn(fallen.at)}</small>
							</div>
						</div>
					{:else if picked}
						{@const pill = statusPill(picked)}
						<div class="mon" data-state={areaState(picked)}>
							<span class="mon-well">
								{#if picked.species}
									<img src={brain.dexSprite(picked.species)} alt="" width="52" height="52" />
								{:else}
									<span class="blank">?</span>
								{/if}
							</span>
							<div class="mon-meta">
								<div class="mon-top">
									<h2>{picked.name}</h2>
									<span class="status-pill" data-state={pill.state}>{pill.label}</span>
									{#if isViewingHere && here}<span class="here-pill">YOU</span>{/if}
									{#if !isViewingHere && here}
										<button type="button" class="jump-here" onclick={jumpHere}>My location</button>
									{/if}
								</div>
								<p class="enc-line">{areaWords(picked)}</p>
								<small class="muted">
									{#if areaState(picked) === 'open'}Your first wild encounter here counts.{:else if areaState(picked) === 'away'}Encounter spent — nothing else may be caught here.{:else if picked.dead}Resting in the Graveyard.{:else}Your encounter for this area.{/if}
								</small>
							</div>
						</div>
						{#if picked.shinies?.length}
							<div class="insp-shinies">
								{#each picked.shinies as s (s.nickname)}
									<span class="shiny-pill">★ {s.nickname} ({s.speciesName})</span>
								{/each}
							</div>
						{/if}
					{:else if here && cur === here.id}
						<div class="insp-empty">
							<div class="mon-top">
								<h2>{here.name}</h2>
								<span class="status-pill" data-state="safe">Safe zone</span>
								<span class="here-pill">YOU</span>
							</div>
							<p class="muted">No wild Pokémon here — safe to heal and regroup.</p>
						</div>
					{:else}
						<div class="insp-empty">
							<div class="mon-top">
								<h2>Hoenn encounters</h2>
								<span class="status-pill" data-state="safe">{openCount} open</span>
							</div>
							<p class="muted">Tap any zone on the map or in Areas to inspect its encounter.</p>
						</div>
					{/if}
				</section>
				<div class="flags" role="group" aria-label="Filter map by encounter status">
					{#each legendItems as item (item.key)}
						<button type="button" class="flag" class:dim={mapFocus !== null && mapFocus !== item.key} data-state={item.key} aria-pressed={mapFocus === item.key} onclick={() => toggleLegend(item.key)}>
							<b class="num">{item.count}</b><span>{item.label}</span>
						</button>
					{/each}
				</div>
				{#if view.graves.length && progress?.party.length}
					<ul class="alive" aria-label="Party">
						{#each Array.from({ length: 6 }, (_, i) => progress?.party[i]) as m, i (i)}
							<li>{#if m && !m.egg}<img src={brain.dexSprite(m.dex)} alt={m.nick || dexNames[m.dex - 1] || `No. ${m.dex}`} width="48" height="48" />{:else}<i class:egg={m?.egg}></i>{/if}</li>
						{/each}
					</ul>
				{/if}
				<section class="tab-dock">
					<div class="seg dock-tabs" role="tablist" aria-label="Nuzlocke panels">
						<button type="button" role="tab" aria-selected={dockTab === 'areas'} onclick={() => (dockTab = 'areas')}>
							Areas <span class="tab-n">{rows.length}</span>
						</button>
						<button type="button" role="tab" aria-selected={dockTab === 'squad'} onclick={() => (dockTab = 'squad')}>
							Squad <span class="tab-n">{progress?.party.length ?? 0}/6</span>
						</button>
					</div>

					{#if dockTab === 'areas'}
						<div class="dock-body areas-pane">
							<div class="areas-toolbar">
								<input class="search" type="search" bind:value={query} placeholder="Search area or Pokémon…" aria-label="Filter areas" />
								<div class="seg mini-filters" role="tablist" aria-label="Filter areas by status">
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'used'} onclick={() => pickTabFilter('used')}>
										Used <span class="num">{usedCount}</span>
									</button>
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'open'} onclick={() => pickTabFilter('open')}>
										Open <span class="num">{openCount}</span>
									</button>
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'lost'} onclick={() => pickTabFilter('lost')}>
										Lost <span class="num">{lostCount}</span>
									</button>
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'all'} onclick={() => pickTabFilter('all')}>
										All <span class="num">{rows.length}</span>
									</button>
								</div>
								{#if mapFocus}
									<div class="focus-note">
										<span>Filtered by map key: <b>{shortBadge[mapFocus]}</b></span>
										<button type="button" class="clear-focus" onclick={() => (mapFocus = null)}>Clear</button>
									</div>
								{/if}
							</div>

							{#if groupedRows.length}
								<div class="dock-scroll frame-room">
									{#each groupedRows as group (group.id)}
										{@const open = isGroupOpen(group.id)}
										<div class="area-group">
											<button
												type="button"
												class="win group-bar"
												aria-expanded={open}
												onclick={() => toggleGroup(group.id)}
											>
												<span class="group-left">
													<span class="chev" class:open aria-hidden="true">▸</span>
													<span class="label">{group.label}</span>
												</span>
												<span class="group-count">{group.items.length}</span>
											</button>
											{#if open}
												<ul class="zone-grid">
													{#each group.items as r (r.id)}
														{@const st = areaState(r)}
														{@const isHere = here?.id === r.id}
														<li>
															<button
																type="button"
																class="win zone-card"
																class:sel={cur === r.id}
																class:here={isHere}
																data-state={st}
																onclick={() => pickArea(r)}
															>
																<span class="z-ico" data-state={st}>
																	{#if r.species}
																		<img src={brain.dexSprite(r.species)} alt="" width="28" height="28" loading="lazy" />
																	{:else if isHere}
																		<span class="z-you" title="You are here"></span>
																	{:else}
																		<i class="cell" data-state={st}></i>
																	{/if}
																</span>
																<span class="z-info">
																	<span class="z-top">
																		<span class="name">{r.name}</span>
																		{#if isHere}<span class="here-pill">YOU</span>{/if}
																	</span>
																	<span class="what" data-state={st}>
																		{#if r.caught}
																			{r.speciesName}{r.nickname ? ` · ${r.nickname}` : ''}
																		{:else if st === 'open'}
																			Open
																		{:else}
																			{areaWords(r)}
																		{/if}
																		{#each r.shinies ?? [] as s (s.nickname)}<span class="shiny">{` · ★`}</span>{/each}
																	</span>
																</span>
															</button>
														</li>
													{/each}
												</ul>
											{/if}
										</div>
									{/each}
								</div>
							{:else}
								<p class="muted empty-areas">No areas match this filter.</p>
							{/if}
						</div>
					{:else}
						<div class="dock-scroll frame-room squad-pane">
							{#if progress?.party.length}
								<ul class="squad-grid">
									{#each progress.party as m, i (i)}
										{@const pct = m.maxHp > 0 ? Math.max(0, Math.min(100, (m.hp / m.maxHp) * 100)) : 100}
										<li class="win">
											<span class="sq-ico"><img src={brain.dexSprite(m.dex)} alt="" width="40" height="40" loading="lazy" /></span>
											<div class="sq-meta">
												<span class="sq-name">
													<b>{m.egg ? 'Egg' : m.nick || dexNames[m.dex - 1] || `#${m.dex}`}</b>
													<span class="lv-pill num">Lv {m.level}</span>
												</span>
												{#if !m.egg && m.maxHp > 0}
													<div class="hp-bar" role="meter" aria-label="HP" aria-valuemin="0" aria-valuemax={m.maxHp} aria-valuenow={m.hp}>
														<span data-hp={hpTone(m.hp, m.maxHp)} style:width="{pct}%"></span>
													</div>
												{/if}
											</div>
										</li>
									{/each}
								</ul>
							{:else}
								<p class="muted empty-areas">Your living squad will appear here once you start your adventure.</p>
							{/if}
						</div>
					{/if}
				</section>
			</aside>
		</div>

		<dialog class="hp-dialog rules-dialog" bind:this={rulesDialog} onclick={(e) => e.target === rulesDialog && rulesDialog.close()}>
			<div class="dialog-inner">
				<div class="hp-head dialog-bar">
					<div class="dialog-title">
						<span class="rules-eyebrow">NUZLOCKE RULES · {fullModeName.toUpperCase()}</span>
						<h2>High Stakes, ×1.6 Glory</h2>
					</div>
					<div class="dialog-right">
						<span class="mult-pill">×1.6 Turf &amp; Points</span>
						<button type="button" class="hp-x" aria-label="Close rules" onclick={() => rulesDialog?.close()}>✕</button>
					</div>
				</div>

				<!-- Tier 1: Core Ironclad Laws -->
				<div class="rule-tier tier-hero">
					{#each heroRules as r (r.id)}
						<article class="rule-card is-hero" data-tone={r.tone}>
							<span class="rule-sprite hero-sprite">
								<img class="rsprite-img" src={brain.noteItemIcon(r.item)} alt="" width="48" height="48" />
							</span>
							<div class="rule-copy">
								<div class="rule-head">
									<b>{r.title}</b>
									{#if r.tag}<span class="core-tag">{r.tag}</span>{/if}
								</div>
								<p>{r.desc}</p>
							</div>
						</article>
					{/each}
				</div>

				<!-- Tier 2: Key Run Rules -->
				<div class="rule-tier tier-major">
					{#each majorRules as r (r.id)}
						<article class="rule-card is-major" data-tone={r.tone}>
							<span class="rule-sprite major-sprite">
								<img class="rsprite-img" src={brain.noteItemIcon(r.item)} alt="" width="32" height="32" />
							</span>
							<div class="rule-copy">
								<b>{r.title}</b>
								<p>{r.desc}</p>
							</div>
						</article>
					{/each}
				</div>

				<!-- Tier 3: Supporting Clauses -->
				<div class="rule-tier tier-clause">
					{#each clauseRules as r (r.id)}
						<article class="rule-card is-clause" data-tone={r.tone}>
							<div class="clause-top">
								<span class="rule-sprite clause-sprite">
									<img class="rsprite-img" src={brain.noteItemIcon(r.item)} alt="" width="24" height="24" />
								</span>
								<b>{r.title}</b>
							</div>
							<p>{r.desc}</p>
						</article>
					{/each}
				</div>

				<div class="rule-callouts">
					<div class="callout safe">
						<div class="callout-head">
							<span class="callout-sprite">
								<img class="rsprite-img" src={brain.noteItemIcon('Root Fossil')} alt="" width="24" height="24" />
							</span>
							<span class="callout-k">FREE &amp; SAFE</span>
						</div>
						<p>Starters, gifts, fossils &amp; legendaries use no area. Invasions, link &amp; Frontier battles never kill.</p>
					</div>
					<div class="callout champ">
						<div class="callout-head">
							<span class="callout-sprite">
								<img class="rsprite-img" src={brain.noteItemIcon('Master Ball')} alt="" width="24" height="24" />
							</span>
							<span class="callout-k">CHAMPION CLEAR</span>
						</div>
						<p>Beat the Champion to lift the rules — keep <b>×1.6</b> turf all season!</p>
					</div>
				</div>
			</div>
		</dialog>
	{:else if view === null}
		<p class="muted only">No Nuzlocke run yet.</p>
	{/if}
</main>

<style>

	p {
		margin: 0;
	}

	/* Area state colours */
	[data-state='caught'] {
		--c: var(--ok);
	}
	[data-state='dead'] {
		--c: var(--hp-low);
	}
	[data-state='away'] {
		--c: #ff8a1c;
	}
	[data-state='open'] {
		--c: transparent;
	}
	.map {
		position: relative;
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		gap: 2px;
		width: 100%;
		max-height: 100%;
		aspect-ratio: var(--w) / var(--h);
		box-shadow: 0 12px 32px -10px rgb(0 0 0 / 0.75);
	}
	@supports (container-type: size) {
		.map {
			width: min(100cqw, calc(100cqh * var(--w) / var(--h)));
			height: auto;
		}
	}
	.areas-pane .cell {
		width: 10px;
		height: 10px;
		aspect-ratio: auto;
		flex: none;
	}

	/* Map Cells & Pins */
	.region {
		display: none;
	}
	.cell {
		position: relative;
		display: block;
		aspect-ratio: 1;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 3px;
		background: var(--c, transparent);
		box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--c, var(--border-strong)) 70%, var(--text) 10%);
	}
	.cell[data-state='open'] {
		background: rgb(255 255 255 / 0.04);
		box-shadow: inset 0 0 0 1px rgb(255 255 255 / 0.28);
	}
	.cell[data-state='away'],
	.pin[data-state='away'] {
		background: linear-gradient(135deg, var(--c) 0 38%, #1a0e04 38% 62%, var(--c) 62%) padding-box;
	}
	span.cell {
		box-shadow: none;
		background: var(--sunk);
		opacity: 0.5;
	}
	span.cell.land {
		background: var(--nobody);
		opacity: 0.6;
	}
	button.cell,
	.pin {
		cursor: pointer;
		transition: transform var(--in), filter var(--in), opacity 180ms ease;
	}
	button.cell.faded,
	.pin.faded {
		opacity: 0.16;
	}
	button.cell:hover,
	.pin:hover {
		transform: scale(1.15);
		filter: brightness(1.2);
		z-index: 2;
	}
	.cell.sel,
	.pin.sel {
		outline: 2px solid var(--text);
		outline-offset: 1px;
		opacity: 1;
		z-index: 3;
	}
	.map.pic {
		gap: 0;
		border-radius: 8px;
		overflow: hidden;
	}
	.pic .region {
		display: block;
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		filter: saturate(0.5) brightness(0.6);
		pointer-events: none;
	}
	.pic .cell {
		border: 1px solid transparent;
		border-radius: 2px;
		background-clip: padding-box;
	}
	.pic button.cell:not([data-state='open']):not([data-state='away']) {
		background: color-mix(in srgb, var(--c) 75%, transparent);
		background-clip: padding-box;
	}
	.pic span.cell {
		background: none;
	}
	.pin {
		position: absolute;
		width: max(9px, 2.4%);
		height: auto;
		min-height: 0;
		aspect-ratio: 1;
		padding: 0;
		translate: -50% -50%;
		border-radius: 50%;
		border: 2px solid var(--bg);
		background: var(--c);
		box-shadow: 0 0 0 1.5px color-mix(in srgb, var(--c) 60%, var(--text) 40%), 0 1px 4px rgb(0 0 0 / 0.7);
	}
	.pin[data-state='open'] {
		width: max(7px, 1.7%);
		border-color: transparent;
		background: rgb(0 0 0 / 0.35);
		box-shadow: inset 0 0 0 1.5px rgb(255 255 255 / 0.6);
	}
	.star {
		color: var(--gold);
		font-style: normal;
		text-shadow: 0 0 3px var(--bg);
	}
	.star.on-map {
		position: absolute;
		translate: -10% -90%;
		font-size: clamp(0.6rem, 1.2vw, 0.95rem);
		line-height: 1;
		pointer-events: none;
		z-index: 4;
	}
	.you {
		position: absolute;
		z-index: 7;
		translate: -50% -50%;
		display: grid;
		place-items: center;
		pointer-events: none;
	}
	.you.on-stone {
		translate: -14% -32%;
	}
	.you i {
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #facc15;
		box-shadow: 0 0 0 2px var(--bg), 0 2px 6px rgb(0 0 0 / 0.8);
	}
	.you i::after {
		content: '';
		position: absolute;
		left: 50%;
		top: 50%;
		width: 14px;
		height: 14px;
		translate: -50% -50%;
		border-radius: 50%;
		border: 2px solid #facc15;
		animation: you-pulse 1.6s ease-out infinite;
	}
	.you b {
		position: absolute;
		top: calc(100% + 1px);
		padding: 0 4px;
		border-radius: 4px;
		background: rgb(0 0 0 / 0.75);
		color: #facc15;
		font-size: 9px;
		letter-spacing: 0.06em;
		line-height: 1.4;
		white-space: nowrap;
	}
	.you.edge-l b {
		left: -4px;
	}
	.you.edge-r b {
		right: -4px;
	}
	.you.edge-b b {
		top: auto;
		bottom: calc(100% + 2px);
	}
	@keyframes you-pulse {
		from {
			opacity: 0.9;
			scale: 1;
		}
		to {
			opacity: 0;
			scale: 2.6;
		}
	}
	.mon {
		display: flex;
		align-items: center;
		gap: 0.85rem;
		min-width: 0;
		flex: 1;
	}
	.mon-well {
		width: 56px;
		height: 56px;
		flex: none;
		border-radius: 12px;
		display: grid;
		place-items: center;
		background:
			radial-gradient(circle at 50% 50%, color-mix(in srgb, var(--insp-c) 18%, transparent), transparent 72%),
			var(--sunk);
		border: 1px solid color-mix(in srgb, var(--insp-c) 30%, var(--border));
	}
	.mon-well img {
		width: 52px;
		height: 52px;
		image-rendering: pixelated;
	}
	.mon[data-state='dead'] .mon-well img {
		filter: grayscale(0.85) opacity(0.75);
	}
	.blank {
		color: var(--muted);
		font-weight: 700;
		font-size: 1.25rem;
	}
	.mon-meta {
		display: flex;
		flex-direction: column;
		gap: 0.14rem;
		min-width: 0;
	}
	.mon-top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.45rem;
	}
	.mon-top h2 {
		font-size: 1.08rem;
		line-height: 1.2;
	}
	.enc-line {
		font-size: 0.9rem;
		font-weight: 600;
		color: var(--text);
	}
	.mon small {
		font-size: 0.78rem;
	}
	.jump-here {
		min-height: 24px;
		padding: 0 0.55rem;
		border-radius: 999px;
		font-size: 0.72rem;
	}
	.status-pill {
		display: inline-flex;
		align-items: center;
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.7rem;
		font-weight: 700;
		background: var(--sunk);
		color: var(--text-2);
		border: 1px solid var(--border);
	}
	.status-pill[data-state='open'],
	.status-pill[data-state='caught'] {
		color: var(--ok);
		border-color: color-mix(in srgb, var(--ok) 45%, transparent);
		background: color-mix(in srgb, var(--ok) 12%, var(--sunk));
	}
	.status-pill[data-state='away'] {
		color: #ff8a1c;
		border-color: color-mix(in srgb, #ff8a1c 45%, transparent);
		background: color-mix(in srgb, #ff8a1c 12%, var(--sunk));
	}
	.status-pill[data-state='dead'] {
		color: var(--hp-low);
		border-color: color-mix(in srgb, var(--hp-low) 45%, transparent);
		background: color-mix(in srgb, var(--hp-low) 12%, var(--sunk));
	}
	.insp-shinies {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
	}
	.shiny-pill {
		padding: 3px 9px;
		border-radius: 999px;
		font-size: 0.74rem;
		font-weight: 700;
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.insp-empty {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		min-width: 0;
	}
	.insp-empty p {
		font-size: 0.85rem;
	}
	.tab-n {
		font-family: var(--font-label);
		font-size: 0.64rem;
		font-variant-numeric: tabular-nums;
		padding: 1px 5px;
		border-radius: 999px;
		background: rgb(255 255 255 / 0.08);
		color: inherit;
		opacity: 0.8;
	}

	.areas-pane {
		min-height: 0;
		min-width: 0;
		height: 100%;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.55rem;
	}
	.areas-toolbar {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
	}
	.search {
		width: 100%;
		box-sizing: border-box;
		min-height: 36px;
		padding: 0 0.75rem;
		border-radius: 10px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text);
		font: inherit;
		font-size: 0.84rem;
	}
	.mini-filters {
		width: 100%;
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
	}
	.mini-filters button {
		min-height: 28px;
		padding: 0 4px;
		font-size: 0.74rem;
		gap: 4px;
		white-space: nowrap;
	}
	@media (pointer: coarse) {
		.search {
			min-height: 44px;
			font-size: 16px;
		}
		.mini-filters button {
			min-height: 38px;
		}
	}
	.focus-note {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 5px 9px;
		border-radius: 8px;
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 35%, var(--border));
		font-size: 0.76rem;
		color: var(--text-2);
	}
	.clear-focus {
		min-height: 24px;
		padding: 0 8px;
		border-radius: 999px;
		font-size: 0.72rem;
	}

	/* Scrollable Dock Body */
	.dock-scroll {
		min-height: 0;
		height: 100%;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding-right: 0.25rem;
		display: flex;
		flex-direction: column;
		gap: 0.65rem;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
	}
	.area-group {
		display: flex;
		flex-direction: column;
		gap: 0.38rem;
	}
	.group-bar {
		position: sticky;
		top: 0;
		z-index: 2;
		width: 100%;
		display: flex;
		align-items: center;
		justify-content: space-between;
		min-height: 30px;
		padding: 0.2rem 0.6rem;
		border-radius: 8px;
		background: color-mix(in srgb, var(--panel) 95%, #0c1320);
		border: 1px solid var(--border);
		color: var(--text-2);
		cursor: pointer;
		transition: border-color 140ms ease, background 140ms ease;
	}
	.group-bar:hover {
		border-color: var(--border-strong);
		color: var(--text);
	}
	.group-left {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
	}
	.chev {
		display: inline-block;
		font-size: 0.78rem;
		line-height: 1;
		color: var(--muted);
		transition: transform 160ms ease;
	}
	.chev.open {
		transform: rotate(90deg);
		color: var(--text-2);
	}
	.group-bar .label {
		font-size: 0.66rem;
		color: inherit;
	}
	.group-count {
		font-family: var(--font-label);
		font-size: 0.66rem;
		font-variant-numeric: tabular-nums;
		padding: 1px 6px;
		border-radius: 999px;
		background: rgb(255 255 255 / 0.05);
		color: var(--muted);
	}
	.zone-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.35rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.zone-card {
		display: grid;
		grid-template-columns: 30px minmax(0, 1fr);
		align-items: center;
		gap: 0.48rem;
		width: 100%;
		min-height: 44px;
		padding: 0.34rem 0.5rem;
		border: 1px solid var(--border);
		border-left: 3px solid color-mix(in srgb, var(--c, var(--border-strong)) 85%, var(--border));
		border-radius: 10px;
		background: var(--sunk);
		color: var(--text);
		font: inherit;
		font-size: 0.82rem;
		text-align: left;
		cursor: pointer;
		transition: background 130ms ease, border-color 130ms ease;
	}
	.zone-card[data-state='open'] {
		border-left-color: var(--border-strong);
	}
	.zone-card:hover {
		background: color-mix(in srgb, var(--raised) 70%, var(--sunk));
		border-color: var(--border-strong);
	}
	.zone-card.sel {
		border-color: color-mix(in srgb, var(--accent) 75%, #fff);
		border-left-color: var(--accent);
		background: color-mix(in srgb, var(--raised) 85%, var(--accent-soft));
	}
	.zone-card.here {
		border-color: color-mix(in srgb, #facc15 55%, var(--border));
	}
	.z-ico {
		width: 30px;
		height: 30px;
		border-radius: 8px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: grid;
		place-items: center;
		flex-shrink: 0;
	}
	.z-ico img {
		image-rendering: pixelated;
	}
	.z-ico[data-state='dead'] img {
		filter: grayscale(0.85) opacity(0.75);
	}
	.z-you {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #facc15;
		box-shadow: 0 0 8px #facc15;
	}
	.z-info {
		display: flex;
		flex-direction: column;
		gap: 1px;
		min-width: 0;
	}
	.z-top {
		display: flex;
		align-items: center;
		gap: 0.3rem;
		min-width: 0;
	}
	.name {
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.here-pill {
		flex-shrink: 0;
		padding: 1px 5px;
		border-radius: 4px;
		background: rgb(250 204 21 / 0.16);
		border: 1px solid rgb(250 204 21 / 0.45);
		color: var(--contested);
		font-family: var(--font-label);
		font-size: 0.56rem;
		font-weight: 800;
		letter-spacing: 0.06em;
		line-height: 1.4;
	}
	.what {
		font-size: 0.72rem;
		color: var(--text-2);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.what[data-state='open'] {
		color: var(--muted);
	}
	.what[data-state='caught'] {
		color: var(--ok);
	}
	.what[data-state='dead'] {
		color: var(--hp-low);
	}
	.what[data-state='away'] {
		color: #ff9c40;
	}
	.shiny {
		color: var(--gold);
	}
	.empty-areas,

	/* Living Squad inside Dock */
	.squad-grid {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.squad-grid li {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		padding: 0.5rem 0.65rem;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.sq-ico {
		width: 44px;
		height: 44px;
		flex: none;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: grid;
		place-items: center;
	}
	.sq-ico img {
		image-rendering: pixelated;
	}
	.sq-meta {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: 0.35rem;
	}
	.sq-name {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.4rem;
	}
	.sq-name b {
		font-size: 0.88rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.lv-pill {
		flex: none;
		padding: 1px 7px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid var(--border);
		color: var(--text-2);
		font-size: 0.72rem;
	}
	.hp-bar {
		height: 6px;
		border-radius: 999px;
		background: var(--border);
		overflow: hidden;
	}
	.hp-bar span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--ok);
	}
	.hp-bar span[data-hp='mid'] {
		background: var(--gold);
	}
	.hp-bar span[data-hp='low'] {
		background: var(--hp-low);
	}

	/* Rules Modal (uses .hp-dialog) */
	.rules-dialog {
		padding: 0;
		width: min(760px, calc(100vw - 2rem));
		max-width: none;
		max-height: min(88dvh, calc(100dvh - 2rem));
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	.dialog-inner {
		display: grid;
		gap: 0.75rem;
		padding: 1.15rem 1.35rem 1.25rem;
	}
	.dialog-bar {
		align-items: center;
		padding-bottom: 0.75rem;
		border-bottom: 1px solid var(--rule);
	}
	.dialog-title {
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		min-width: 0;
	}
	.rules-eyebrow {
		font-family: var(--font-label);
		font-size: 0.62rem;
		letter-spacing: 0.08em;
		color: var(--gold);
		line-height: 1.35;
	}
	.dialog-title h2 {
		margin: 0;
		font-size: 1.2rem;
	}
	.dialog-right {
		display: flex;
		align-items: center;
		gap: 0.55rem;
	}
	.mult-pill {
		padding: 3px 10px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.68rem;
		font-weight: 800;
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.rule-tier {
		display: grid;
		gap: 0.55rem;
	}
	.tier-hero,
	.tier-major {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.tier-clause {
		grid-template-columns: repeat(3, minmax(0, 1fr));
	}
	.rule-card {
		border-radius: 12px;
		background: color-mix(in srgb, var(--sunk) 88%, #0a1019);
		border: 1px solid var(--border);
		border-left: 3px solid var(--tone-c, var(--border-strong));
		--tone-c: var(--aqua);
	}
	.rule-card[data-tone='dead'] {
		--tone-c: var(--hp-low);
	}
	.rule-card[data-tone='away'] {
		--tone-c: #ff8a1c;
	}
	.rule-card[data-tone='ok'] {
		--tone-c: var(--ok);
	}
	.rule-card[data-tone='gold'] {
		--tone-c: var(--gold);
	}
	.rule-card.is-hero {
		display: grid;
		grid-template-columns: 56px minmax(0, 1fr);
		align-items: center;
		gap: 0.85rem;
		padding: 0.95rem 1.05rem;
		border-left-width: 4px;
		border-color: color-mix(in srgb, var(--tone-c) 34%, var(--border));
		background:
			radial-gradient(ellipse 90% 90% at 6% 12%, color-mix(in srgb, var(--tone-c) 16%, transparent), transparent 72%),
			color-mix(in srgb, var(--sunk) 92%, #0a1019);
	}
	.rule-card.is-major {
		display: grid;
		grid-template-columns: 42px minmax(0, 1fr);
		align-items: center;
		gap: 0.7rem;
		padding: 0.7rem 0.85rem;
	}
	.rule-card.is-clause {
		display: flex;
		flex-direction: column;
		gap: 0.28rem;
		padding: 0.55rem 0.7rem;
		border-left-width: 2.5px;
		background: color-mix(in srgb, var(--sunk) 76%, #0a1019);
	}
	.clause-top {
		display: flex;
		align-items: center;
		gap: 0.45rem;
	}
	.clause-top b {
		font-size: 0.8rem;
		color: var(--text);
	}
	.rule-card.is-clause p {
		font-size: 0.71rem;
		line-height: 1.38;
		color: var(--muted);
	}
	.rule-sprite {
		display: grid;
		place-items: center;
		border-radius: 10px;
		background: color-mix(in srgb, var(--tone-c) 14%, var(--panel));
		border: 1px solid color-mix(in srgb, var(--tone-c) 38%, transparent);
		flex: none;
	}
	.hero-sprite {
		width: 56px;
		height: 56px;
		border-radius: 13px;
		box-shadow: 0 6px 18px -6px color-mix(in srgb, var(--tone-c) 55%, transparent);
	}
	.hero-sprite .rsprite-img {
		width: 48px;
		height: 48px;
	}
	.major-sprite {
		width: 42px;
		height: 42px;
	}
	.major-sprite .rsprite-img {
		width: 32px;
		height: 32px;
	}
	.clause-sprite {
		width: 28px;
		height: 28px;
		border-radius: 7px;
	}
	.clause-sprite .rsprite-img {
		width: 24px;
		height: 24px;
	}
	.rsprite-img {
		display: block;
		image-rendering: pixelated;
		object-fit: contain;
		filter: drop-shadow(0 1px 2px rgb(0 0 0 / 0.5));
	}
	.rule-copy {
		display: flex;
		flex-direction: column;
		gap: 0.22rem;
		min-width: 0;
	}
	.rule-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.4rem;
		flex-wrap: wrap;
	}
	.core-tag {
		font-family: var(--font-label);
		font-size: 0.56rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--tone-c);
		padding: 1px 6px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--tone-c) 14%, var(--panel));
		border: 1px solid color-mix(in srgb, var(--tone-c) 35%, transparent);
	}
	.is-hero .rule-copy b {
		font-size: 1.02rem;
		color: var(--text);
	}
	.is-hero .rule-copy p {
		font-size: 0.82rem;
		line-height: 1.44;
		color: var(--text-2);
	}
	.is-major .rule-copy b {
		font-size: 0.88rem;
		color: var(--text);
	}
	.is-major .rule-copy p {
		font-size: 0.76rem;
		line-height: 1.4;
		color: var(--text-2);
	}
	.rule-callouts {
		display: grid;
		grid-template-columns: 1.4fr 1fr;
		gap: 0.55rem;
	}
	.callout {
		display: flex;
		flex-direction: column;
		gap: 0.3rem;
		padding: 0.68rem 0.85rem;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.75rem;
		line-height: 1.42;
		color: var(--text-2);
	}
	.callout-head {
		display: flex;
		align-items: center;
		gap: 0.4rem;
	}
	.callout-sprite {
		width: 26px;
		height: 26px;
		display: grid;
		place-items: center;
		border-radius: 7px;
		background: color-mix(in srgb, var(--border-strong) 45%, var(--panel));
	}
	.callout.champ .callout-sprite {
		background: color-mix(in srgb, var(--gold) 18%, var(--panel));
	}
	.callout-sprite .rsprite-img {
		width: 22px;
		height: 22px;
	}
	.callout.champ {
		background: color-mix(in srgb, var(--gold) 10%, var(--sunk));
		border-color: color-mix(in srgb, var(--gold) 36%, var(--border));
	}
	.callout-k {
		font-family: var(--font-label);
		font-size: 0.62rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		color: var(--muted);
	}
	.callout.champ .callout-k,
	.callout.champ b {
		color: var(--gold);
	}

	@media (prefers-reduced-motion: reduce) {
		.you i::after {
			animation: none;
			opacity: 0.5;
			scale: 1.6;
		}
	}

	@media (max-width: 1120px) {
		.map {
			width: 100%;
		}
	}

	@media (max-width: 640px) {
		.zone-grid,
		.tier-hero,
		.tier-major,
		.tier-clause,
		.rule-callouts {
			grid-template-columns: minmax(0, 1fr);
		}
	}

	/* Portrait phones: sleek /turf-aligned header, frameless 1×/2× no-stretch map, clean legend & inspector */
	@media (max-width: 767px) and (min-height: 501px) {
		.map {
			min-width: 0;
			width: calc(100% * var(--zoom, 1));
			height: auto;
			max-height: none;
			border-radius: 0;
		}
		.map.overview .you i,
		.map.overview .you i::after {
			width: 11px;
			height: 11px;
		}
		.map.overview .you b {
			font-size: 8px;
			padding: 0 3px;
		}
		.map-ctrl {
			min-height: 30px;
			padding: 0 8px;
			border-radius: 999px;
			border: 1px solid rgb(255 255 255 / 0.22);
			background: rgb(11 16 24 / 0.86);
			backdrop-filter: blur(8px);
			-webkit-backdrop-filter: blur(8px);
			color: var(--cream);
			font-size: 0.72rem;
			font-weight: 700;
			gap: 4px;
			box-shadow: 0 4px 14px rgb(0 0 0 / 0.55);
		}
		.map-ctrl.zoom-btn[aria-pressed='true'] {
			border-color: color-mix(in srgb, var(--accent) 65%, #fff);
			color: var(--accent-tint);
		}
		.mon-well {
			width: 48px;
			height: 48px;
		}
		.mon-well img {
			width: 44px;
			height: 44px;
		}
		.mon-top h2 {
			font-size: 1rem;
		}
		.enc-line {
			font-size: 0.84rem;
		}
		.areas-pane,
		.dock-scroll {
			height: auto;
			overflow: visible;
			padding-right: 0;
		}
		.group-bar {
			position: static;
		}
		.rules-dialog {
			width: calc(100vw - 1.25rem);
			max-height: calc(100dvh - max(1.5rem, env(safe-area-inset-top) + env(safe-area-inset-bottom) + 1rem));
			border-radius: 16px;
		}
		.dialog-inner {
			padding: 0.9rem 1rem 1rem;
			gap: 0.6rem;
		}
		.dialog-title h2 {
			font-size: 1.05rem;
		}
		.rule-card.is-hero {
			grid-template-columns: 44px minmax(0, 1fr);
			gap: 0.65rem;
			padding: 0.75rem 0.85rem;
		}
		.hero-sprite {
			width: 44px;
			height: 44px;
		}
		.hero-sprite .rsprite-img {
			width: 36px;
			height: 36px;
		}
	}

	/* Landscape phones: sleek 1-row survival header + 2-column Hoenn map & sticky dock */
	@media (max-height: 500px) and (max-width: 960px) {
		.map {
			min-width: 0;
			width: 100%;
			max-height: none;
			border-radius: 0;
		}
		.mon {
			gap: 0.6rem;
		}
		.mon-well {
			width: 40px;
			height: 40px;
		}
		.mon-well img {
			width: 36px;
			height: 36px;
		}
		.mon-top h2 {
			font-size: 0.92rem;
		}
		.enc-line {
			font-size: 0.8rem;
		}
		.mon small,
		.insp-empty p {
			font-size: 0.74rem;
		}
		.areas-pane {
			gap: 0.4rem;
		}
		.areas-toolbar {
			gap: 0.32rem;
		}
		.search {
			min-height: 32px;
			font-size: 13px;
			padding: 0 0.55rem;
		}
		.mini-filters button {
			min-height: 26px;
			font-size: 0.68rem;
		}
		.zone-grid {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.3rem;
		}
		.zone-card {
			min-height: 38px;
			padding: 0.28rem 0.42rem;
			font-size: 0.76rem;
		}
		.rules-dialog {
			width: min(720px, calc(100vw - max(1.5rem, env(safe-area-inset-left) + env(safe-area-inset-right))));
			max-height: calc(100dvh - 1rem);
			border-radius: 14px;
		}
		.dialog-inner {
			padding: 0.75rem 0.95rem 0.85rem;
			gap: 0.5rem;
		}
		.dialog-bar {
			padding-bottom: 0.45rem;
		}
		.dialog-title h2 {
			font-size: 1rem;
		}
		.tier-hero,
		.tier-major,
		.rule-callouts {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.tier-clause {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.rule-card.is-hero {
			grid-template-columns: 42px minmax(0, 1fr);
			gap: 0.6rem;
			padding: 0.65rem 0.75rem;
		}
		.hero-sprite {
			width: 42px;
			height: 42px;
		}
		.hero-sprite .rsprite-img {
			width: 34px;
			height: 34px;
		}
	}
	/* The map is the graveyard: a small stone where each one fell, and the yard at its foot has them all. */
	.stone {
		position: absolute;
		z-index: 5;
		width: max(12px, calc(76% / var(--w)));
		min-height: 0;
		aspect-ratio: 5 / 6;
		padding: 0;
		border: 2px solid #14090f;
		border-radius: 50% 50% 0 0 / 42% 42% 0 0;
		background: #cfc6e8;
		color: #14090f;
		font: 800 9px/1 var(--font-body);
		translate: -50% -66%;
	}
	.stone.at-you {
		translate: -74% -66%;
	}
	.stone::after {
		content: '';
		position: absolute;
		inset: -2px;
	}
	.map.overview .stone::after {
		inset: 0;
	}
	.stone.sel {
		z-index: 6;
		background: var(--cream);
		outline: 2px solid var(--accent);
		outline-offset: 1px;
	}

	/* The page: title, then the graveyard beside its slabs. */
	.cockpit {
		--ground: var(--black);
		box-sizing: border-box;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-content: start;
		gap: 0.6rem;
		width: 100%;
		max-width: 1840px;
		margin: 0 auto;
		padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		overflow-x: clip;
	}
	.only {
		margin: 3rem 0;
		text-align: center;
	}
	.top-bar {
		--title: clamp(2rem, 11vw, 3.4rem);
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		padding: 0;
	}
	.top-bar h1 {
		grid-column: 1 / -1;
	}
	.tags {
		position: relative;
		z-index: 1; /* over the moon */
		display: flex;
		flex-wrap: wrap;
		gap: 8px 12px;
		rotate: -3deg;
	}
	.tag {
		padding: 6px 12px;
		background: var(--black);
		color: var(--cream);
		font-size: 0.86rem;
		font-weight: 800;
	}
	.tag.gold {
		background: #ffd24a;
		color: var(--black);
	}
	.rules-btn {
		display: grid;
		place-items: center;
		width: 46px;
		height: 46px;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(14% 0, 100% 0, 86% 100%, 0 100%);
	}

	/* The ridge: big stones with who lies there sitting on top, or the living in colour. */
	.grave {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		min-width: 0;
	}
	.yard {
		--stone: 6.7rem;
		display: flex;
		align-items: flex-end;
		gap: 10px;
		min-width: 0;
		margin: 0;
		padding: 0 10px;
		overflow-x: auto;
		overscroll-behavior-x: contain;
		scrollbar-width: none;
		list-style: none;
	}
	.yard li {
		flex: 0 1 var(--stone);
		min-width: min(var(--stone), 5.8rem);
	}
	.yard li:nth-child(odd) {
		rotate: -2deg;
	}
	.yard li:nth-child(3n) {
		rotate: 2deg;
	}
	.yard button {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		justify-items: center;
		width: 100%;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: none;
		color: var(--black);
	}
	.yard button img {
		width: 56%;
		height: auto;
		margin-bottom: -14%;
		filter: grayscale(1);
	}
	.yard img {
		position: relative;
		z-index: 1;
		image-rendering: pixelated;
	}
	.yard button span {
		box-sizing: border-box;
		display: grid;
		align-content: center;
		justify-items: center;
		width: 100%;
		height: calc(var(--stone) * 0.86);
		padding: 8px 6px 12px;
		border: 4px solid var(--black);
		border-bottom: 0;
		border-radius: 48% 48% 0 0 / 56% 56% 0 0;
		background: #a99fc6;
	}
	.yard button:hover span {
		background: #c3badb;
	}
	.yard button[aria-pressed='true'] span {
		background: var(--cream);
	}
	.yard b {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font: 400 clamp(0.8rem, calc(var(--stone) * 0.15), 1.05rem) / 1.3 var(--poster);
	}
	.yard small {
		font-size: 0.74rem;
		font-weight: 700;
	}
	.hill {
		justify-content: center;
		gap: 0;
	}
	.hill li,
	.hill li:nth-child(n) {
		flex: 0 1 var(--stone);
		min-width: 0;
		rotate: none;
	}
	.hill img {
		display: block;
		width: 100%;
		height: auto;
	}
	.ridge {
		position: relative;
		z-index: 2;
		height: 22px;
		margin: -10px -6px 0;
		background: var(--ground);
		clip-path: polygon(0 42%, 9% 20%, 19% 48%, 31% 12%, 44% 40%, 57% 8%, 69% 44%, 80% 16%, 91% 38%, 100% 14%, 100% 100%, 0 100%);
	}
	main .grave .map-frame {
		min-width: 0;
		padding: 0;
		border: 0 solid var(--black);
		border-width: 0 3px 3px;
		background: rgb(20 9 15 / 0.5);
		overflow: hidden;
	}
	/* On the map the states wear their flags' colours. */
	.map,
	.flags {
		--c-caught: #8fd06a;
		--c-dead: #e98b7a;
		--c-away: #a99fc6;
		--c-open: #ffd24a;
	}
	.map [data-state='caught'],
	.flag[data-state='caught'] {
		--c: var(--c-caught);
	}
	.map [data-state='dead'],
	.flag[data-state='dead'] {
		--c: var(--c-dead);
	}
	.map [data-state='away'],
	.flag[data-state='away'] {
		--c: var(--c-away);
	}
	.flag[data-state='open'] {
		--c: var(--c-open);
	}
	.map .cell[data-state='away'],
	.map .pin[data-state='away'] {
		background: color-mix(in srgb, var(--c) 78%, transparent) padding-box;
	}
	.map .cell[data-state='open'],
	.map .pin[data-state='open'] {
		box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--c-open) 62%, transparent);
	}
	.map-wrap {
		position: relative;
		min-width: 0;
	}
	.map-fit {
		aspect-ratio: 28 / 15;
		overflow: hidden;
	}
	.map-controls {
		display: none;
	}

	/* What is picked, the counts, the party, the lists. */
	.side {
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
		min-width: 0;
		min-height: 0;
	}
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 0.6rem;
		min-width: 0;
		min-height: 0;
	}
	.inspector-bar {
		flex-shrink: 0;
		box-sizing: border-box;
		min-width: 0;
		padding: 0.8rem 1.1rem 0.85rem;
		clip-path: polygon(0 5px, 100% 0, 98.5% 98%, 1% 100%);
	}
	.flags {
		flex-shrink: 0;
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 6px;
	}
	.flag {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		justify-items: start;
		align-content: center;
		min-width: 0;
		min-height: 62px;
		padding: 6px 6px 7px 13px;
		border: 0;
		border-radius: 0;
		background: var(--c);
		color: var(--black);
		clip-path: polygon(9px 0, 100% 0, calc(100% - 9px) 100%, 0 100%);
	}
	.flag:hover:not(:disabled) {
		background: color-mix(in srgb, var(--c) 80%, #fff);
	}
	.flag.dim {
		opacity: 0.5;
	}
	.flag b {
		font: 400 1.55rem/1 var(--poster);
	}
	.flag span {
		max-width: 100%;
		overflow: hidden;
		white-space: nowrap;
		font-size: 0.72rem;
		font-style: italic;
		font-weight: 800;
	}
	.alive {
		flex-shrink: 0;
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		align-items: center;
		justify-items: center;
		margin: 0;
		padding: 7px 14px;
		list-style: none;
		background: var(--black);
		clip-path: polygon(0 4px, 100% 0, 98.5% 97%, 1% 100%);
	}
	.alive img {
		display: block;
		image-rendering: pixelated;
	}
	.alive i {
		display: block;
		width: 26px;
		height: 26px;
		border: 2px dashed var(--border-strong);
		border-radius: 50%;
	}
	.alive i.egg {
		border-style: solid;
		background: var(--cream);
	}
	.tab-dock {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 0.6rem;
		min-width: 0;
		min-height: 0;
	}
	.dock-tabs {
		display: flex;
	}
	.dock-tabs button {
		min-height: 40px;
		padding: 0 1.1rem;
		gap: 6px;
	}
	/* The lists are slabs of their own, straight on the place. */
	.search {
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
	}
	.win.group-bar,
	.win.zone-card,
	.squad-grid li.win {
		border: 0;
		border-radius: 0;
	}
	.win.group-bar {
		min-height: 42px;
		padding: 0.3rem 1rem;
		color: var(--text);
		clip-path: polygon(0 3px, 100% 0, 99% 97%, 0.6% 100%);
	}
	.win.zone-card.sel {
		box-shadow: inset 5px 0 0 var(--accent);
	}

	/* Beside each other, the page as high as the screen. */
	@media (min-width: 1000px) and (min-height: 501px) {
		.cockpit {
			height: 100%;
			min-height: 0;
			grid-template-rows: auto minmax(0, 1fr);
			gap: 0.4rem;
			padding: 0.5rem 2rem 1.25rem;
			overflow: hidden;
		}
		.top-bar {
			--title: clamp(3rem, min(6.6vw, 12dvh), 6.2rem);
			grid-template-columns: auto minmax(0, 1fr) auto;
			gap: 0 1.6rem;
		}
		.top-bar h1 {
			grid-column: 1;
		}
		/* The moon over Mt. Pyre. */
		.top-bar::after {
			content: '';
			position: absolute;
			right: 21%;
			top: 14px;
			width: clamp(70px, 13dvh, 120px);
			aspect-ratio: 1;
			border-radius: 50%;
			background: #efe3c2;
			box-shadow: inset -12px -8px 0 #d8c898;
		}
		.rules-btn {
			grid-column: 3;
			grid-row: 1;
			align-self: start;
			margin-top: 1rem;
		}
		.tags {
			grid-column: 2;
			grid-row: 1;
			align-self: end;
			padding-bottom: 1.1rem;
		}
		.body {
			grid-template-columns: minmax(0, 1fr) clamp(20rem, 27vw, 27rem);
			gap: 2rem;
		}
		.grave {
			grid-template-rows: auto auto minmax(0, 1fr);
			min-height: 0;
		}
		.grave .map-frame:first-child {
			grid-row: 1 / -1;
		}
		.yard {
			--stone: clamp(6rem, min(7.6vw, 15dvh), 8.6rem);
		}
		main .grave .map-frame {
			border: 0;
			background: none;
			overflow: visible;
		}
		.map-wrap {
			height: 100%;
		}
		.map-fit {
			container-type: size;
			display: grid;
			place-items: start center;
			height: 100%;
			aspect-ratio: auto;
			overflow: visible;
			padding-top: 6px;
			box-sizing: border-box;
		}
		.map {
			width: min(100cqw, 100cqh * 28 / 15);
			box-shadow: 0 0 0 4px var(--black);
			background: rgb(20 9 15 / 0.5);
		}
		.zone-grid {
			grid-template-columns: minmax(0, 1fr);
		}
		.tab-dock {
			flex: 1;
			grid-template-rows: auto minmax(0, 1fr);
		}
	}
	@media (min-width: 600px) and (max-width: 999px) and (min-height: 501px) {
		.yard {
			--stone: 8rem;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.map-controls {
			position: absolute;
			right: 6px;
			bottom: 6px;
			z-index: 8;
			display: flex;
			align-items: center;
			gap: 5px;
		}
		.map-fit.zoomed {
			overflow: auto;
			scrollbar-width: none;
		}
		/* Edge to edge, as the board has it. */
		.grave {
			margin: 0 -0.75rem;
		}
		.tab-dock .dock-scroll,
		.areas-pane {
			height: auto;
			overflow: visible;
		}
	}
	@media (max-height: 500px) {
		.cockpit {
			gap: 0.3rem;
			padding-top: 0.3rem;
		}
		.top-bar {
			--title: 1.6rem;
			grid-template-columns: auto minmax(0, 1fr) auto;
			gap: 0 1rem;
		}
		.top-bar h1 {
			grid-column: 1;
		}
		.tags {
			rotate: none;
		}
		.tag {
			padding: 3px 9px;
			font-size: 0.76rem;
		}
		.rules-btn {
			width: 38px;
			height: 34px;
		}
		.body {
			grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
			align-items: start;
			gap: 0.8rem;
		}
		.yard {
			--stone: 4.9rem;
			gap: 6px;
		}
		.yard small {
			display: none;
		}
		.flag {
			min-height: 48px;
		}
		.flag b {
			font-size: 1.15rem;
		}
	}
</style>
