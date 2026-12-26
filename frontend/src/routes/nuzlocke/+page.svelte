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

	// Modern Nuzlocke cockpit matching /turf and /team: side-tinted survival header with integrated
	// Hoenn progress bar, frameless Hoenn map (with 1× overview + 2×/pinch zoom on portrait phones)
	// + legend underneath, tinted encounter inspector, and a full-height Areas/Squad/Fallen dock.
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
	const usedPct = $derived(rows.length ? Math.round((usedCount / rows.length) * 100) : 0);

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
		return !!expanded[id];
	}

	function toggleGroup(id: string) {
		expanded[id] = !expanded[id];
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
		<header class="win top-bar poster-head" class:long-state={!ruled} data-tone={view.run.endedAt ? 'over' : view.run.clearedAt ? 'champ' : view.graves.length > 0 ? 'scarred' : 'live'}>
			<svg class="hero-mark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={icons.nuzlocke} /></svg>
			<div class="title">
				<div class="eyebrow">
					<span class="game-tag" data-game={view.run.game}>{gameName[view.run.game]}</span>
					<span class="sep" aria-hidden="true">·</span>
					<span class="rate-tag">×{rates.turf} Turf{rates.points > 1 ? ` & Pts` : ''}</span>
					<span class="chip state" class:on={ruled} class:over={!!view.run.endedAt} class:contested={!!view.run.clearedAt}>
						{#if ruled}<i class="live-dot" aria-hidden="true"></i>{/if}{stateLine}
					</span>
				</div>
				<h1 class="poster-title">Nuzlocke</h1>
			</div>

			<div class="progress-block" aria-label="Encounter progress: {usedCount} of {rows.length} areas used">
				<div class="prog-ends">
					<span class="prog-k">
						<b class="ok-txt num">{caughtCount}</b> caught
						<span class="muted">· {openCount} open</span>
						{#if lostCount > 0}<span class="muted">·</span> <b class="lost-txt num">{lostCount}</b> <span class="lost-txt">lost</span>{/if}
					</span>
					<b class="prog-n num">{usedCount}<span class="muted">/{rows.length}</span> <small class="muted">({usedPct}%)</small></b>
				</div>
				<div class="prog-track">
					<span class="prog-seg caught" style:width="{rows.length ? (caughtCount / rows.length) * 100 : 0}%"></span>
					<span class="prog-seg away" style:width="{rows.length ? (awayCount / rows.length) * 100 : 0}%"></span>
					<span class="prog-seg dead" style:width="{rows.length ? (deadCount / rows.length) * 100 : 0}%"></span>
				</div>
			</div>

			{#if view.alive || view.graves.length > 0 || shinies > 0}
				<dl class="vitals">
					{#if view.alive}
						<div>
							<dd class="num ok-txt">{view.alive.party}</dd>
							<dt>Party</dt>
						</div>
						<div>
							<dd class="num">{view.alive.pc + view.alive.daycare}</dd>
							<dt>PC</dt>
						</div>
					{/if}
					<div>
						<dd class="num" class:dead={view.graves.length > 0}>{view.graves.length}</dd>
						<dt>Fallen</dt>
					</div>
					{#if shinies}
						<div>
							<dd class="num gold">★ {shinies}</dd>
							<dt>Shinies</dt>
						</div>
					{/if}
				</dl>
			{/if}

			<button type="button" class="button rules-btn" onclick={() => rulesDialog?.showModal()}>
				<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M12 6.5C10 5 7 4.5 3 4.5V18c4 0 7 .5 9 2 2-1.5 5-2 9-2V4.5c-4 0-7 .5-9 2ZM12 6.5V20" />
				</svg>
				<span>Rules</span>
			</button>
		</header>

		<div class="body">
			<div class="left-col">
				<section class="map-col" aria-label="Your encounters on the map">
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

					{#if view.graves.length}
						<ol class="yard" aria-label="Fallen" bind:this={yard}>
							{#each view.graves as g (graveKey(g))}
								<li>
									<button type="button" aria-pressed={graveKey(g) === stone} onclick={() => pickStone(g)}>
										<img src={brain.dexSprite(g.species)} alt="" width="56" height="56" loading="lazy" /><b>{g.nickname}</b><span>Lv {g.level}</span>
									</button>
								</li>
							{/each}
						</ol>
					{/if}
			{#if progress?.party.length}
				<ul class="alive" aria-label="Party">
					{#each Array.from({ length: 6 }, (_, i) => progress?.party[i]) as m, i (i)}
						<li>{#if m && !m.egg}<img src={brain.dexSprite(m.dex)} alt={m.nick || dexNames[m.dex - 1] || `No. ${m.dex}`} width="44" height="44" />{:else}<i class:egg={m?.egg}></i>{/if}</li>
					{/each}
				</ul>
			{/if}
					<div class="under">
						<div class="glossary" role="group" aria-label="Filter map by encounter status">
							{#each legendItems as item (item.key)}
								<button
									type="button"
									class="gloss-chip"
									class:active={mapFocus === item.key}
									class:dim={mapFocus !== null && mapFocus !== item.key}
									data-state={item.key}
									aria-pressed={mapFocus === item.key}
									onclick={() => toggleLegend(item.key)}
								>
									<i class="cell" data-state={item.key}></i>
									<span>{item.label}</span>
									<b class="num">{item.count}</b>
								</button>
							{/each}
							<span class="gloss-tag"><i class="star">★</i>Shiny</span>
							<span class="gloss-tag"><i class="you-dot"></i>You</span>
						</div>
						<div class="shape-key" aria-label="Map shapes">
							<span><i class="sq"></i>Towns &amp; routes</span>
							<span><i class="dot"></i>Caves &amp; landmarks</span>
						</div>
					</div>
				</section>

				<section class="framed inspector-bar" class:paper={!fallen && !!picked && areaState(picked) === 'open'} class:idle={!fallen && !picked && !(here && cur === here.id)} data-state={fallen ? 'dead' : picked ? areaState(picked) : 'safe'} aria-live="polite">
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
			</div>

			<aside class="dock">
				<section class="framed panel tab-dock">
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
								<div class="dock-scroll">
									{#each groupedRows as group (group.id)}
										{@const open = isGroupOpen(group.id)}
										<div class="area-group">
											<button
												type="button"
												class="group-bar"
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
																class="zone-card"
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
						<div class="dock-scroll squad-pane">
							{#if progress?.party.length}
								<ul class="squad-grid">
									{#each progress.party as m, i (i)}
										{@const pct = m.maxHp > 0 ? Math.max(0, Math.min(100, (m.hp / m.maxHp) * 100)) : 100}
										<li>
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
	.cockpit {
		height: 100%;
		min-height: 0;
		min-width: 0;
		box-sizing: border-box;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.85rem;
		padding: 1rem 1.25rem 1.1rem;
		overflow: hidden;
		max-width: 1840px;
		width: 100%;
		margin: 0 auto;
	}
	.only {
		margin: 3rem 0;
		text-align: center;
	}
	p,
	dl,
	dd {
		margin: 0;
	}

	/* Distinctive Survival Ledger Header: emerald/crimson atmospheric glow, top accent hairline & skull watermark */
	.top-bar {
		--nuz-c: var(--ok);
		position: relative;
		overflow: hidden;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto auto;
		align-items: center;
		gap: 1.5rem;
		padding: 0.78rem 1.15rem 0.72rem;
		border-color: color-mix(in srgb, var(--nuz-c) 34%, var(--border));
		background:
			radial-gradient(ellipse 58% 150% at 4% 0%, color-mix(in srgb, var(--nuz-c) 22%, transparent), transparent 68%),
			repeating-linear-gradient(-45deg, rgb(255 255 255 / 0.014) 0 2px, transparent 2px 12px),
			var(--panel);
	}
	.top-bar::before {
		content: '';
		position: absolute;
		inset: 0 0 auto 0;
		height: 2.5px;
		background: linear-gradient(90deg, var(--nuz-c) 0%, color-mix(in srgb, var(--gold) 75%, var(--nuz-c)) 62%, transparent 100%);
		pointer-events: none;
	}
	.top-bar[data-tone='scarred'] {
		--nuz-c: var(--hp-low);
		background:
			radial-gradient(ellipse 46% 145% at 4% 0%, color-mix(in srgb, var(--ok) 18%, transparent), transparent 65%),
			radial-gradient(ellipse 46% 145% at 96% 100%, color-mix(in srgb, var(--hp-low) 18%, transparent), transparent 65%),
			repeating-linear-gradient(-45deg, rgb(255 255 255 / 0.014) 0 2px, transparent 2px 12px),
			var(--panel);
	}
	.top-bar[data-tone='over'] {
		--nuz-c: var(--hp-low);
	}
	.top-bar[data-tone='champ'] {
		--nuz-c: var(--gold);
	}
	.top-bar > :not(.hero-mark) {
		position: relative;
		z-index: 1;
	}
	.hero-mark {
		position: absolute;
		right: -6px;
		top: -10px;
		width: 92px;
		height: 92px;
		color: var(--nuz-c);
		opacity: 0.08;
		pointer-events: none;
		transform: rotate(-12deg);
	}
	.title {
		display: grid;
		gap: 2px;
		min-width: 0;
	}
	.eyebrow {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.35rem;
		font-size: 0.75rem;
	}
	.game-tag {
		font-weight: 700;
	}
	.game-tag[data-game='ruby'] {
		color: #f87171;
	}
	.game-tag[data-game='sapphire'] {
		color: #38bdf8;
	}
	.game-tag[data-game='emerald'] {
		color: #4ade80;
	}
	.sep {
		color: var(--border-strong);
	}
	.rate-tag {
		color: var(--gold);
		font-weight: 700;
	}
	.title h1 {
		margin: 0;
		font-size: 1.38rem;
		line-height: 1.15;
	}
	.state {
		padding: 0.1rem 0.5rem;
		font-size: 0.7rem;
		gap: 0.32rem;
	}
	.state.on {
		color: var(--ok);
		border-color: color-mix(in srgb, var(--ok) 45%, transparent);
		background: color-mix(in srgb, var(--ok) 12%, var(--sunk));
	}
	.state.over {
		color: var(--alert);
		border-color: color-mix(in srgb, var(--alert) 45%, transparent);
		background: color-mix(in srgb, var(--alert) 12%, var(--sunk));
	}
	.live-dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--ok);
		box-shadow: 0 0 6px var(--ok);
	}

	/* Integrated Hoenn Progress Bar in Header */
	.progress-block {
		display: grid;
		gap: 6px;
		min-width: 0;
	}
	.prog-ends {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.75rem;
		font-size: 0.84rem;
		white-space: nowrap;
	}
	.prog-k {
		color: var(--text-2);
	}
	.prog-n {
		font-size: 0.9rem;
	}
	.prog-n small {
		font-weight: 500;
	}
	.ok-txt {
		color: var(--ok);
	}
	.lost-txt {
		color: var(--hp-low);
	}
	.prog-track {
		height: 12px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		overflow: hidden;
		display: flex;
		box-shadow: inset 0 1px 3px rgb(0 0 0 / 0.35);
	}
	.prog-seg.caught {
		background: linear-gradient(90deg, #2e993a, #4ade80);
	}
	.prog-seg.away {
		background: linear-gradient(90deg, #e0720e, #ff9c40);
	}
	.prog-seg.dead {
		background: linear-gradient(90deg, #b83220, #f05a42);
	}

	/* Header Vitals */
	.vitals {
		display: flex;
		align-items: center;
		gap: 1.1rem;
		padding-left: 1.25rem;
		border-left: 1px solid var(--rule);
	}
	.vitals div {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1px;
	}
	dt {
		color: var(--muted);
		font-size: 0.68rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}
	dd {
		font-size: 1.15rem;
		font-weight: 700;
		line-height: 1.15;
		font-variant-numeric: tabular-nums;
	}
	dd.dead {
		color: var(--hp-low);
	}
	dd.gold {
		color: var(--gold);
	}
	.rules-btn {
		border-radius: 999px;
		min-height: 36px;
		padding: 0 0.85rem;
		font-size: 0.82rem;
		flex: none;
	}

	/* 2-Column Cockpit matching /turf */
	.body {
		min-height: 0;
		min-width: 0;
		height: 100%;
		display: grid;
		grid-template-columns: minmax(0, 1fr) 26rem;
		gap: 0.85rem;
		align-items: stretch;
	}
	.left-col {
		min-height: 0;
		min-width: 0;
		height: 100%;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: minmax(0, 1fr) auto;
		gap: 0.75rem;
	}
	.panel {
		padding: 0.75rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		box-sizing: border-box;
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

	/* Frameless Map Column (matches /turf: map directly in .framed.edge, legend cleanly underneath) */
	.map-col {
		min-height: 0;
		min-width: 0;
		height: 100%;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: minmax(0, 1fr) auto;
		gap: 0.55rem;
	}
	.map-frame {
		min-height: 0;
		min-width: 0;
		width: 100%;
		height: 100%;
		border-radius: 14px;
		background:
			radial-gradient(circle at 50% 50%, rgb(16 34 54 / 0.55), rgb(7 12 20 / 0.9));
		border: 1px solid var(--border);
		overflow: hidden;
		box-sizing: border-box;
	}
	.map-wrap {
		position: relative;
		min-height: 0;
		min-width: 0;
		width: 100%;
		height: 100%;
	}
	.map-controls {
		display: none;
	}
	.map-fit {
		min-height: 0;
		min-width: 0;
		width: 100%;
		height: 100%;
		display: grid;
		place-items: center;
		overflow: hidden;
		padding: 6px;
		box-sizing: border-box;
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
		.map-fit {
			container-type: size;
		}
		.map {
			width: min(100cqw, calc(100cqh * var(--w) / var(--h)));
			height: auto;
		}
	}

	/* Legend Row Under the Map (matches /turf .under) */
	.under {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.4rem 0.85rem;
		min-width: 0;
	}
	.glossary {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.35rem;
		min-width: 0;
	}
	.gloss-chip {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		min-height: 27px;
		padding: 0 0.55rem;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--panel);
		color: var(--text-2);
		font: inherit;
		font-size: 0.74rem;
		cursor: pointer;
		transition: border-color 140ms ease, background 140ms ease, opacity 140ms ease;
	}
	.gloss-chip:hover {
		border-color: var(--border-strong);
		color: var(--text);
	}
	.gloss-chip.active {
		border-color: color-mix(in srgb, var(--c, var(--gold)) 80%, #fff);
		background: color-mix(in srgb, var(--c, var(--gold)) 18%, var(--panel));
		color: var(--text);
	}
	.gloss-chip[data-state='open'].active {
		border-color: var(--text-2);
		background: rgb(255 255 255 / 0.1);
	}
	.gloss-chip.dim {
		opacity: 0.45;
	}
	.gloss-chip b {
		font-size: 0.72rem;
		color: var(--text);
	}
	.gloss-tag {
		display: inline-flex;
		align-items: center;
		gap: 0.28rem;
		padding: 0 0.35rem;
		font-size: 0.74rem;
		color: var(--text-2);
	}
	.shape-key {
		display: inline-flex;
		align-items: center;
		gap: 0.7rem;
		font-size: 0.72rem;
		color: var(--muted);
	}
	.shape-key span {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
	}
	.shape-key .sq {
		width: 8px;
		height: 8px;
		border-radius: 2px;
		border: 1.5px solid var(--text-2);
		opacity: 0.75;
	}
	.shape-key .dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		border: 1.5px solid var(--text-2);
		opacity: 0.75;
	}
	.glossary .cell,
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
	.you i,
	.you-dot {
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #facc15;
		box-shadow: 0 0 0 2px var(--bg), 0 2px 6px rgb(0 0 0 / 0.8);
	}
	.you-dot {
		width: 9px;
		height: 9px;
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

	/* Modern State-Tinted Encounter Inspector Card (matches /turf .sheet) */
	.inspector-bar {
		--insp-c: var(--accent);
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0.85rem 1.05rem;
		border-radius: 14px;
		border: 1px solid var(--border);
		background: linear-gradient(color-mix(in srgb, var(--insp-c) 18%, var(--panel)), var(--panel) 5.5rem);
		min-width: 0;
		box-sizing: border-box;
	}
	.inspector-bar[data-state='safe'] {
		background: var(--panel);
	}
	.inspector-bar[data-state='caught'],
	.inspector-bar[data-state='open'] {
		--insp-c: var(--ok);
	}
	.inspector-bar[data-state='away'] {
		--insp-c: #ff8a1c;
	}
	.inspector-bar[data-state='dead'] {
		--insp-c: var(--hp-low);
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

	/* Right Full-Height Tabbed Dock */
	.dock {
		min-height: 0;
		min-width: 0;
		height: 100%;
		display: flex;
		flex-direction: column;
	}
	.tab-dock {
		min-height: 0;
		min-width: 0;
		height: 100%;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.65rem;
		overflow: hidden;
	}
	.dock-tabs {
		width: 100%;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.dock-tabs button {
		min-height: 32px;
		padding: 0 0.35rem;
		gap: 5px;
		font-size: 0.8rem;
		font-weight: 600;
		white-space: nowrap;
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
	.mini-filters button .num {
		color: var(--muted);
		font-size: 0.7rem;
	}
	.mini-filters button[aria-selected='true'] .num {
		color: var(--accent-tint);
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
		.cockpit {
			height: auto;
			overflow: visible;
			padding: 0.85rem;
		}
		.top-bar {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 0.65rem 1rem;
		}
		.progress-block {
			grid-column: 1 / -1;
			grid-row: 2;
		}
		.vitals {
			grid-column: 1 / -1;
			grid-row: 3;
			padding-left: 0;
			border-left: 0;
			padding-top: 0.45rem;
			border-top: 1px solid var(--rule);
		}
		.body {
			grid-template-columns: minmax(0, 1fr);
			height: auto;
		}
		.left-col,
		.map-col,
		.map-frame,
		.dock {
			height: auto;
		}
		.map-fit {
			container-type: normal;
		}
		.map {
			width: 100%;
		}
		.tab-dock {
			height: 28rem;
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
		.cockpit {
			gap: 0.6rem;
			padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
			overflow-x: clip;
		}
		.top-bar {
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 0.5rem 0.65rem;
			padding: 0.65rem 0.85rem;
		}
		.title {
			grid-column: 1;
			grid-row: 1;
		}
		.eyebrow {
			font-size: 0.7rem;
			gap: 0.28rem;
		}
		.title h1 {
			font-size: 1.15rem;
		}
		.rules-btn {
			grid-column: 2;
			grid-row: 1;
			min-height: 32px;
			padding: 0 0.72rem;
			font-size: 0.76rem;
		}
		.progress-block {
			grid-column: 1 / -1;
			grid-row: 2;
			gap: 5px;
		}
		.prog-ends {
			font-size: 0.76rem;
		}
		.prog-n {
			font-size: 0.8rem;
		}
		.prog-track {
			height: 10px;
		}
		.vitals {
			grid-column: 1 / -1;
			grid-row: 3;
			display: grid;
			grid-auto-flow: column;
			grid-auto-columns: minmax(0, 1fr);
			gap: 0.35rem;
			padding-top: 0;
			border-top: 0;
		}
		.vitals div {
			padding: 0.32rem 0.25rem;
			border-radius: 9px;
			background: var(--sunk);
			border: 1px solid var(--border);
		}
		dt {
			font-size: 0.58rem;
		}
		dd {
			font-size: 0.96rem;
		}
		.inspector-bar.idle {
			display: none;
		}
		.map-col {
			gap: 0.5rem;
		}
		.map-frame {
			border-radius: 12px;
		}
		.map-wrap {
			height: auto;
		}
		.map-fit {
			display: block;
			place-items: normal;
			justify-items: start;
			width: 100%;
			aspect-ratio: 28 / 15;
			height: auto;
			overflow: hidden;
			padding: 0;
			border-radius: 11px;
		}
		.map-fit.zoomed {
			overflow: auto;
			-webkit-overflow-scrolling: touch;
			scrollbar-width: none;
		}
		.map-fit::-webkit-scrollbar {
			display: none;
		}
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
		.under {
			display: grid;
			grid-template-columns: minmax(0, 1fr);
			gap: 0.3rem;
		}
		.glossary {
			width: 100%;
			max-width: 100%;
			box-sizing: border-box;
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			gap: 0.3rem;
			padding-right: 18px;
			mask-image: linear-gradient(90deg, #000 88%, transparent);
			-webkit-mask-image: linear-gradient(90deg, #000 88%, transparent);
		}
		.glossary::-webkit-scrollbar {
			display: none;
		}
		.gloss-chip {
			min-height: 30px;
		}
		.gloss-chip,
		.gloss-tag {
			flex-shrink: 0;
			white-space: nowrap;
		}
		.shape-key {
			display: none;
		}
		.inspector-bar {
			padding: 0.75rem 0.85rem;
			gap: 0.55rem;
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
		.tab-dock {
			height: auto;
			max-height: none;
			overflow: visible;
			padding: 0.65rem;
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
		.cockpit {
			height: auto;
			overflow-x: clip;
			overflow-y: visible;
			gap: 0.5rem;
			padding: 0.45rem max(0.75rem, env(safe-area-inset-right)) max(0.75rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		}
		.top-bar {
			grid-template-columns: auto minmax(0, 1fr) auto auto;
			gap: 0.4rem 0.75rem;
			padding: 0.42rem 0.75rem;
		}
		.progress-block {
			grid-column: auto;
			grid-row: auto;
			gap: 3px;
		}
		.eyebrow {
			font-size: 0.66rem;
			gap: 0.25rem;
		}
		.rate-tag,
		.sep {
			display: none;
		}
		.state {
			padding: 0.06rem 0.4rem;
			font-size: 0.64rem;
			max-width: 16ch;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
		.title h1 {
			font-size: 1rem;
			white-space: nowrap;
		}
		.prog-ends {
			font-size: 0.72rem;
		}
		.prog-n {
			font-size: 0.74rem;
		}
		.prog-track {
			height: 9px;
		}
		.vitals {
			grid-column: auto;
			grid-row: auto;
			gap: 0.7rem;
			padding: 0 0 0 0.75rem;
			border-top: 0;
			border-left: 1px solid var(--rule);
		}
		dt {
			font-size: 0.56rem;
		}
		dd {
			font-size: 0.9rem;
		}
		.rules-btn {
			min-height: 30px;
			padding: 0 0.65rem;
			font-size: 0.74rem;
		}
		.body {
			grid-template-columns: minmax(0, 1.25fr) minmax(15rem, 0.85fr);
			gap: 0.6rem;
			align-items: start;
		}
		.left-col {
			gap: 0.45rem;
		}
		.map-col {
			gap: 0.4rem;
		}
		.map-fit {
			display: grid;
			place-items: center;
			aspect-ratio: 28 / 15;
			overflow: hidden;
			padding: 0;
		}
		.map {
			min-width: 0;
			width: 100%;
			max-height: none;
			border-radius: 0;
		}
		.under {
			display: grid;
			grid-template-columns: minmax(0, 1fr);
		}
		.glossary {
			width: 100%;
			max-width: 100%;
			box-sizing: border-box;
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			gap: 0.25rem;
			padding-right: 14px;
			mask-image: linear-gradient(90deg, #000 90%, transparent);
			-webkit-mask-image: linear-gradient(90deg, #000 90%, transparent);
		}
		.glossary::-webkit-scrollbar {
			display: none;
		}
		.gloss-chip {
			min-height: 25px;
			padding: 0 0.45rem;
			font-size: 0.68rem;
		}
		.gloss-chip,
		.gloss-tag {
			flex-shrink: 0;
			white-space: nowrap;
		}
		.shape-key {
			display: none;
		}
		.inspector-bar {
			padding: 0.55rem 0.75rem;
			gap: 0.5rem;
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
		.dock {
			position: sticky;
			top: 46px;
		}
		.tab-dock {
			height: clamp(15.5rem, calc(100dvh - 96px), 23rem);
			padding: 0.55rem;
			gap: 0.45rem;
		}
		.dock-tabs {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.dock-tabs button {
			min-height: 28px;
			min-width: 0;
			padding: 0 0.2rem;
			font-size: 0.72rem;
			gap: 3px;
		}
		.dock-tabs .tab-n {
			font-size: 0.6rem;
			padding: 1px 4px;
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
	@media (max-height: 500px) and (max-width: 720px) {
		.vitals {
			display: none;
		}
		.top-bar {
			grid-template-columns: auto minmax(0, 1fr) auto;
		}
	}
	.alive {
		display: none;
	}
	.vitals div {
		padding: 0.35rem 0.8rem;
		background: var(--black);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	/* Phones. */
	@media (max-width: 767px) and (min-height: 501px) {
		.cockpit {
			--title: clamp(1.5rem, 7.4vw, 2.6rem); /* clear of Rules */
		}
		.alive {
			grid-column: 1 / -1;
			display: grid;
			grid-template-columns: repeat(6, minmax(0, 1fr));
			align-items: center;
			justify-items: center;
			margin: 0;
			padding: 4px 12px;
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
			width: 24px;
			height: 24px;
			border: 2px dashed var(--border-strong);
			border-radius: 50%;
		}
		.alive i.egg {
			border-style: solid;
			background: var(--cream);
		}
		/* Where you stand comes before the map. */
		.inspector-bar {
			order: -1;
			clip-path: polygon(0 5px, 100% 0, 98.5% 98%, 1% 100%);
		}
		/* The map's key is the count, a block a state. */
		.glossary {
			flex-wrap: wrap;
			overflow: visible;
			mask-image: none;
			-webkit-mask-image: none;
		}
		.gloss-chip {
			flex: 1 1 21%;
			display: grid;
			grid-template-columns: auto minmax(0, 1fr);
			align-items: center;
			gap: 0 6px;
			min-height: 52px;
			padding: 5px 10px;
			border: 0;
			border-radius: 0;
			background: var(--cream);
			color: var(--black);
			font-size: 0.7rem;
			clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		}
		.gloss-chip b {
			grid-row: 1;
			grid-column: 1 / -1;
			justify-self: start;
			padding: 0;
			background: none;
			color: inherit;
			font: 400 1.3rem/1 var(--poster);
		}
		.gloss-chip span {
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
		.gloss-chip[data-state='caught'] {
			background: #8fd06a;
		}
		.gloss-chip[data-state='dead'] {
			background: #e98b7a;
		}
		.gloss-chip[data-state='away'] {
			background: #a99fc6;
		}
		.gloss-chip[data-state='open'] {
			background: #ffd24a;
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
	.yard {
		display: flex;
		align-items: flex-end;
		gap: 8px;
		min-width: 0;
		margin: -0.55rem 0 0;
		padding: 14px 12px 0;
		overflow-x: auto;
		scrollbar-width: none;
		scroll-padding-inline: 12px;
		list-style: none;
		background: linear-gradient(#14090f 0 0) bottom / 100% 14px no-repeat, #2b2440;
	}
	:global(:root[data-frame]) .yard {
		margin-top: 0;
	}
	:global(:root[data-frame]) .left-col {
		gap: 1rem;
	}
	.yard li {
		flex: 0 0 auto;
		width: 6.8rem;
		padding-bottom: 8px;
	}
	.yard li:nth-child(3n + 2) {
		padding-bottom: 14px;
	}
	.yard button {
		display: grid;
		justify-items: center;
		gap: 1px;
		width: 100%;
		min-height: 0;
		padding: 2px 6px 8px;
		border: 3px solid #14090f;
		border-radius: 3rem 3rem 0 0;
		background: #a99fc6;
		color: #14090f;
		font-size: 0.72rem;
	}
	.yard button:hover:not(:disabled) {
		background: #c3badb;
	}
	.yard button[aria-pressed='true'] {
		background: var(--cream);
	}
	.yard img {
		filter: grayscale(1);
		image-rendering: pixelated;
	}
	.yard b {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font: 400 0.82rem/1.2 var(--poster);
	}
	@media (min-width: 768px) and (min-height: 501px) {
		.map-col {
			grid-template-rows: minmax(0, 1fr) auto auto;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.yard {
			margin-top: -0.5rem;
		}
		:global(:root[data-frame]) .yard {
			margin-top: 0;
		}
	}
	@media (max-height: 500px) {
		.yard {
			margin-top: -0.4rem;
		}
		:global(:root[data-frame]) .yard {
			margin-top: 0;
		}
		.yard img {
			width: 40px;
			height: 40px;
		}
	}
</style>
