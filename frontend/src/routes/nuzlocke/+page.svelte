<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import NuzlockeLesson from '#lib/NuzlockeLesson.svelte';
	import RulesButton from '#lib/RulesButton.svelte';
	import * as brain from '#lib/api.ts';
	import { effects } from '#lib/calm.svelte.ts';
	import MapKey from '#lib/MapKey.svelte';
	import NuzlockeMap from '#lib/NuzlockeMap.svelte';
	import { middle } from '#lib/hoenn.ts';
	import { live } from '#lib/live.svelte.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { gameName } from '#lib/names.ts';
	import { icons } from '#lib/icons.ts';
	import { areaNames, areaState, areaWords, areaZone, championLine, hereAt, pins, ratesOf } from '#lib/nuzlocke.ts';

	// Mt. Pyre at night: the fallen's stones on the ridge, or the living party while nobody has fallen, and
	// Hoenn right under them (NuzlockeMap). Beside it (a phone: below) the slab of what is picked, the counts,
	// which filter the map and are its key, the party, and the Areas/Squad lists.
	let view = $state<brain.NuzlockeView | null>();
	let progress = $state<brain.Progress | null>(null);
	let dexNames = $state<string[]>([]);
	let sel = $state<number | null>(null);
	let dockTab = $state<'areas' | 'squad'>('areas');
	let filter = $state<'used' | 'open' | 'lost' | 'all' | null>(null);
	let mapFocus = $state<'caught' | 'dead' | 'away' | 'open' | null>(null);
	let expanded = $state<Record<string, boolean>>({});
	let query = $state('');
	let self = $state<brain.Pib | null>(null);
	brain.me().then((p) => (self = p), () => {});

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
	const here = $derived(live.nuzlocke?.status.here ?? view?.status.here);
	const youAt = $derived(hereAt(here, rows));
	const cur = $derived(sel ?? here?.id ?? null);
	const picked = $derived(rows.find((r) => r.id === cur));
	/** The stone picked, on the map or in the yard: the slab tells who lies there. */
	let stone = $state<string | null>(null);
	const graveKey = (g: brain.Grave) => `${g.key.personality}:${g.key.otid}`;
	const fallen = $derived(view?.graves.find((g) => graveKey(g) === stone));
	const fallenArea = $derived(fallen ? rows.find((r) => r.name === fallen.area) : undefined);
	/** Where the picked one fell: the map rings its area, or its town. */
	const fellAt = $derived(fallen ? areaZone(fallen.area) : undefined);
	function pickStone(g: brain.Grave) {
		sel = null; // so that any area tapped next is a change
		stone = graveKey(g);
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
	/** The area you stand in while its encounter is still open and a ball can take it. */
	const hot = $derived(ruled && (live.nuzlocke?.status ?? view?.status)?.kind === 'free' ? (here?.id ?? null) : null);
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

	/** What the zoomed map looks at, in units: the fallen one's place, the picked area, else you. */
	const focus = $derived.by(() => {
		const z = fallen ? fellAt : picked && areaZone(picked.name);
		if (z) return middle(z);
		const area = fallen ? fallenArea : picked;
		return pins(rows).find((p) => p.row === area) ?? youAt;
	});

	function jumpHere() {
		sel = null;
	}

	function pickArea(r: brain.AreaRow) {
		sel = r.id;
	}
</script>

<svelte:head><title>Nuzlocke · PPPPv3</title></svelte:head>

<main class="cockpit">
	{#if me.mode !== undefined && me.mode !== 'nuzlocke'}
		<p class="muted only">Only for Nuzlocke players.</p>
	{:else if view}
		<RulesButton onclick={() => goto('?rules', { reset: false })} />
		{#if page.url.searchParams.has('rules')}
			<NuzlockeLesson side={view.run.side} game={view.run.game} onclose={() => page.url.searchParams.has('rules') && goto('/nuzlocke', { replaceState: true, reset: false })} />
		{/if}
		<header class="win top-bar poster-head">
			<h1 class="poster-title">Nuzlocke</h1>
			<p class="tags">
				<b class="tag">{view.alive ? `${living} alive, ` : ''}{view.graves.length || 'none'} fallen</b>
				<b class="tag gold num">×{rates.turf}</b>
				{#if shinies}<b class="tag num">★ {shinies}</b>{/if}
				{#if !ruled}<b class="tag">{stateLine}</b>{/if}
			</p>
		</header>

		<div class="body">
				<section class="grave" aria-label="Your encounters on the map">
					{#if view.graves.length}
						<ol class="yard" aria-label="Fallen">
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
						<div class="fit">
							<NuzlockeMap
								{rows}
								selected={fallen ? (fallenArea?.id ?? null) : cur}
								ring={fallen ? fellAt : here && cur === here.id ? areaZone(here.name) : null}
								onpick={(id) => ((stone = null), (sel = id))}
								only={mapFocus}
								{hot}
								you={youAt}
								me={self && view && { pib: self.id, sprite: self.sprite, side: view.run.side, online: true }}
								{focus}
							/>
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
							<b class="num">{item.count}</b><span>{item.label}</span><MapKey mark={item.key} />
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

	{:else if view === null}
		<p class="muted only">No Nuzlocke run yet.</p>
	{/if}
</main>

<style>

	p {
		margin: 0;
	}

	/* Area state colours: the map's. */
	[data-state='caught'] {
		--c: var(--map-caught);
	}
	[data-state='dead'] {
		--c: var(--map-dead);
	}
	[data-state='away'] {
		--c: var(--map-away);
	}
	[data-state='open'] {
		--c: var(--map-land);
	}
	.areas-pane .cell {
		width: 10px;
		height: 10px;
		flex: none;
		background: var(--c);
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
		color: color-mix(in srgb, #a08a7c 55%, var(--text));
		border-color: color-mix(in srgb, #a08a7c 45%, transparent);
		background: color-mix(in srgb, #a08a7c 12%, var(--sunk));
	}
	.status-pill[data-state='dead'] {
		color: color-mix(in srgb, #8a6aa0 50%, var(--text));
		border-color: color-mix(in srgb, #8a6aa0 60%, transparent);
		background: color-mix(in srgb, #8a6aa0 18%, var(--sunk));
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
		color: color-mix(in srgb, #8a6aa0 50%, var(--text));
	}
	.what[data-state='away'] {
		color: color-mix(in srgb, #a08a7c 55%, var(--text));
	}
	.shiny {
		color: var(--gold);
	}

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

	@media (max-width: 640px) {
		.zone-grid {
			grid-template-columns: minmax(0, 1fr);
		}
	}

	/* Portrait phones: sleek /turf-aligned header, frameless 1×/2× no-stretch map, clean legend & inspector */
	@media (max-width: 767px) and (min-height: 501px) {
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
	}

	/* Landscape phones: sleek 1-row survival header + 2-column Hoenn map & sticky dock */
	@media (max-height: 500px) and (max-width: 960px) {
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
	}
	/* The page: title, then the graveyard beside its slabs. */
	.cockpit {
		position: relative;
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
		position: relative;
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
	.flag[data-state='dead'] {
		color: var(--cream);
	}
	.flag :global(.key) {
		position: absolute;
		right: 8px;
		top: 6px;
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
		.map-frame {
			container-type: size;
			padding-top: 6px;
		}
		.fit {
			width: min(100cqw, 100cqh * 28 / 15);
			margin: 0 auto;
			box-shadow: 0 0 0 4px var(--black);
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
