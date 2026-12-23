<script lang="ts">
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import Graveyard from '#lib/Graveyard.svelte';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { live } from '#lib/live.svelte.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { modes } from '#lib/modes.ts';
	import { areaNames, areaState, areaWords, areaZone, championLine, hereAt, pins } from '#lib/nuzlocke.ts';

	// Zero-scroll Nuzlocke cockpit: single-row survival header, tightly framed Hoenn map with
	// interactive glossary filter chips + bottom encounter inspector bar, and a full-height right
	// dock with 2-column collapsible area categories, Squad, and Graveyard.
	let view = $state<brain.NuzlockeView | null>();
	let progress = $state<brain.Progress | null>(null);
	let dexNames = $state<string[]>([]);
	let pic = $state(false);
	let sel = $state<number | null>(null);
	let dockTab = $state<'areas' | 'squad' | 'graves'>('areas');
	let mobTab = $state<'map' | 'dock'>('map');
	let filter = $state<'used' | 'open' | 'lost' | 'all' | null>(null);
	let mapFocus = $state<'caught' | 'dead' | 'away' | 'open' | null>(null);
	let collapsed = $state<Record<string, boolean>>({});
	let query = $state('');
	let rulesDialog = $state<HTMLDialogElement>();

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
		return !collapsed[id];
	}

	function toggleGroup(id: string) {
		collapsed[id] = !collapsed[id];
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

	const fullModeName = modes.find((m) => m.id === 'nuzlocke')?.subtitle ?? 'Ultra Super Omega Archi Big-D Never Taxi Trainer';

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
		{ id: 'shiny', item: 'Star Piece', tone: 'gold', title: 'Shiny clause', desc: 'Shinies are always free.' }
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

	function statusPill(r: brain.AreaRow): { label: string; state: string } {
		const st = areaState(r);
		if (st === 'open') return { label: 'OPEN ENCOUNTER', state: 'open' };
		if (st === 'caught') return { label: 'CAUGHT', state: 'caught' };
		if (st === 'dead') return { label: 'FALLEN', state: 'dead' };
		return { label: 'ENCOUNTER LOST', state: 'away' };
	}

	function hpTone(hp: number, max: number): 'ok' | 'mid' | 'low' {
		if (!max) return 'ok';
		const pct = hp / max;
		if (pct <= 0.25) return 'low';
		if (pct <= 0.5) return 'mid';
		return 'ok';
	}
</script>

<svelte:head><title>Nuzlocke · PPPPv3</title></svelte:head>

<main class="cockpit">
	{#if me.mode !== undefined && me.mode !== 'nuzlocke'}
		<p class="muted only">Only for Nuzlocke players.</p>
	{:else if view}
		<header class="win top-bar">
			<div class="title">
				<p class="label">{fullModeName.toUpperCase()} · {view.run.game.toUpperCase()}</p>
				<h1>Your Nuzlocke</h1>
			</div>

			<dl class="vitals">
				{#if view.alive}
					<div>
						<dt>Party</dt>
						<dd class="num">{view.alive.party}</dd>
					</div>
					<div>
						<dt>PC</dt>
						<dd class="num">{view.alive.pc + view.alive.daycare}</dd>
					</div>
				{/if}
				<div>
					<dt>Fallen</dt>
					<dd class="num" class:dead={view.graves.length > 0}>{view.graves.length}</dd>
				</div>
				<div>
					<dt>Areas</dt>
					<dd class="num">{usedCount}<small>/{rows.length}</small></dd>
				</div>
				{#if shinies}
					<div>
						<dt>Shinies</dt>
						<dd class="num gold">★ {shinies}</dd>
					</div>
				{/if}
			</dl>

			<div class="top-actions">
				<span class="chip state" class:on={ruled} class:over={!!view.run.endedAt} class:contested={!!view.run.clearedAt}>{stateLine}</span>
				<button type="button" class="rules-btn" onclick={() => rulesDialog?.showModal()}>
					<svg class="rules-ico" viewBox="0 0 20 20" aria-hidden="true">
						<path d="M3.5 4.8A2.3 2.3 0 0 1 5.8 3H10v13.2H5.6a2.1 2.1 0 0 0-2.1 1.4V4.8Z" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" />
						<path d="M16.5 4.8A2.3 2.3 0 0 0 14.2 3H10v13.2h4.4a2.1 2.1 0 0 1 2.1 1.4V4.8Z" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" />
					</svg>
					<span>Rules</span>
				</button>
			</div>
		</header>

		<div class="seg mob-sub" role="tablist" aria-label="Nuzlocke view">
			<button type="button" role="tab" aria-selected={mobTab === 'map'} onclick={() => (mobTab = 'map')}>Map</button>
			<button type="button" role="tab" aria-selected={mobTab === 'dock'} onclick={() => (mobTab = 'dock')}>Areas &amp; Squad</button>
		</div>

		<div class="body" data-mob={mobTab}>
			<div class="left-col">
				<section class="framed panel map-stage" aria-label="Your encounters on the map">
					<div class="map-bar">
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

					<div class="map-fit">
						<div class="map" class:pic style:--w={W} style:--h={H}>
							<img class="region" src={brain.regionMap} alt="" onload={() => (pic = true)} onerror={() => (pic = false)} />
							{#each grid as line, y (y)}
								{#each line as zone, x (x)}
									{@const r = zone ? byZone.get(zone) : undefined}
									{#if r}
										{@const st = areaState(r)}
										<button
											class="cell"
											data-state={st}
											class:sel={cur === r.id}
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
									class:sel={cur === p.row.id}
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
							{#if youAt}
								<span
									class="you"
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
				</section>

				<!-- Bottom Encounter Inspector + Run Progress Bar (eliminates dead vertical space under the map) -->
				<section class="framed panel inspector-bar" data-state={picked ? areaState(picked) : 'safe'} aria-live="polite">
					<div class="insp-main">
						{#if picked}
							{@const pill = statusPill(picked)}
							<div class="mon" data-state={areaState(picked)}>
								{#if picked.species}<img src={brain.dexSprite(picked.species)} alt="" width="54" height="54" />{:else}<span class="blank">?</span>{/if}
								<div class="mon-meta">
									<div class="mon-top">
										<span class="label insp-loc">
											{#if isViewingHere && here}YOU ARE HERE · {here.name.toUpperCase()}{:else}{picked.name.toUpperCase()}{/if}
										</span>
										<span class="status-pill label" data-state={pill.state}>{pill.label}</span>
										{#if !isViewingHere && here}
											<button type="button" class="jump-here" onclick={() => (sel = null)}>My location</button>
										{/if}
									</div>
									<b>{areaWords(picked)}</b>
									<small class="muted">
										{#if areaState(picked) === 'open'}Your first wild encounter here counts.{:else if areaState(picked) === 'away'}Encounter used: nothing else may be caught here.{:else if picked.dead}In the Graveyard.{:else}Your encounter for this area.{/if}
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
								<span class="status-pill label" data-state="safe">SAFE ZONE · {here.name.toUpperCase()}</span>
								<p class="muted">No wild Pokémon here — safe to heal and regroup.</p>
							</div>
						{:else}
							<div class="insp-empty">
								<span class="label muted">AREA INSPECTOR</span>
								<p class="muted">Tap any zone on the Hoenn map or in the dock to inspect its encounter.</p>
							</div>
						{/if}
					</div>

					<div class="insp-progress" aria-label="Encounter progress: {usedCount} of {rows.length} areas used">
						<div class="prog-head">
							<span class="label">HOENN PROGRESS</span>
							<b class="num">{usedCount}/{rows.length} <small>({usedPct}%)</small></b>
						</div>
						<div class="prog-track">
							<span class="prog-seg caught" style:width="{rows.length ? (caughtCount / rows.length) * 100 : 0}%"></span>
							<span class="prog-seg away" style:width="{rows.length ? (awayCount / rows.length) * 100 : 0}%"></span>
							<span class="prog-seg dead" style:width="{rows.length ? (deadCount / rows.length) * 100 : 0}%"></span>
						</div>
						<div class="prog-foot muted">
							<span>{caughtCount} caught</span>
							<span>·</span>
							<span>{openCount} open</span>
							{#if lostCount > 0}<span>·</span><span class="lost-txt">{lostCount} lost</span>{/if}
						</div>
					</div>
				</section>
			</div>

			<aside class="dock">
				<section class="framed panel tab-dock">
					<div class="dock-tabs" role="tablist" aria-label="Nuzlocke panels">
						<button type="button" role="tab" aria-selected={dockTab === 'areas'} onclick={() => (dockTab = 'areas')}>
							Areas <span class="tab-n">{rows.length}</span>
						</button>
						<button type="button" role="tab" aria-selected={dockTab === 'squad'} onclick={() => (dockTab = 'squad')}>
							Squad <span class="tab-n">{progress?.party.length ?? 0}/6</span>
						</button>
						<button type="button" role="tab" aria-selected={dockTab === 'graves'} onclick={() => (dockTab = 'graves')}>
							Graveyard <span class="tab-n" class:dead-n={view.graves.length > 0}>{view.graves.length}</span>
						</button>
					</div>

					{#if dockTab === 'areas'}
						<div class="dock-body areas-pane">
							<div class="areas-toolbar">
								<input class="search" type="search" bind:value={query} placeholder="Search area or Pokémon…" aria-label="Filter areas" />
								<div class="mini-filters" role="tablist" aria-label="Filter areas by status">
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'used'} onclick={() => pickTabFilter('used')}>
										Used ({usedCount})
									</button>
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'open'} onclick={() => pickTabFilter('open')}>
										Open ({openCount})
									</button>
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'lost'} onclick={() => pickTabFilter('lost')}>
										Lost ({lostCount})
									</button>
									<button type="button" role="tab" aria-selected={!mapFocus && activeFilter === 'all'} onclick={() => pickTabFilter('all')}>
										All ({rows.length})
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
																onclick={() => (sel = r.id)}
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
					{:else if dockTab === 'squad'}
						<div class="dock-scroll squad-pane">
							{#if progress?.party.length}
								<ul class="squad-grid">
									{#each progress.party as m, i (i)}
										{@const pct = m.maxHp > 0 ? Math.max(0, Math.min(100, (m.hp / m.maxHp) * 100)) : 100}
										<li>
											<img src={brain.dexSprite(m.dex)} alt="" width="40" height="40" loading="lazy" />
											<div class="sq-meta">
												<span class="sq-name">
													<b>{m.egg ? 'Egg' : m.nick || dexNames[m.dex - 1] || `#${m.dex}`}</b>
													<small class="muted num">Lv {m.level}</small>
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
					{:else}
						<div class="dock-scroll graves-pane">
							{#if view.graves.length > 0}
								<Graveyard graves={view.graves} />
							{:else}
								<p class="muted zero-graves">0 fallen so far — keep it that way.</p>
							{/if}
						</div>
					{/if}
				</section>
			</aside>
		</div>

		<dialog class="framed edge rules-dialog" bind:this={rulesDialog} onclick={(e) => e.target === rulesDialog && rulesDialog.close()}>
			<div class="dialog-inner">
				<div class="dialog-bar">
					<div class="dialog-title">
						<span class="rules-eyebrow">NUZLOCKE RULES · {fullModeName.toUpperCase()}</span>
						<h2>High Stakes, ×1.6 Glory</h2>
					</div>
					<div class="dialog-right">
						<span class="mult-pill">×1.6 Turf &amp; Points</span>
						<button type="button" class="close-btn" aria-label="Close rules" onclick={() => rulesDialog?.close()}>✕</button>
					</div>
				</div>

				<!-- Tier 1: Core Ironclad Laws (Largest) -->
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

				<!-- Tier 2: Key Run Rules (Medium) -->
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

				<!-- Tier 3: Supporting Clauses (Compact) -->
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
		box-sizing: border-box;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.85rem;
		padding: 0.9rem 1.25rem;
		overflow: hidden;
		max-width: 1520px;
		width: 100%;
		margin: 0 auto;
	}
	.only {
		margin: 3rem 0;
		text-align: center;
	}
	p {
		margin: 0;
	}

	/* Single-Row Compact Survival Header */
	.top-bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.65rem 1.25rem;
		padding: 0.68rem 1rem;
		background:
			radial-gradient(ellipse 55% 140% at 6% 10%, color-mix(in srgb, var(--ok) 11%, transparent), transparent 65%),
			var(--panel);
	}
	.title p {
		margin: 0 0 0.1rem;
		font-size: 0.66rem;
		color: var(--muted);
	}
	.title h1 {
		margin: 0;
		font-size: 1.3rem;
		line-height: 1.15;
	}
	.vitals {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.5rem 0;
		margin: 0;
	}
	.vitals div {
		padding: 0 0.95rem;
		border-left: 1px solid var(--border);
		display: flex;
		align-items: baseline;
		gap: 0.4rem;
	}
	.vitals div:first-child {
		padding-left: 0;
		border-left: 0;
	}
	dt {
		color: var(--muted);
		font-size: 0.68rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	dd {
		margin: 0;
		font-size: 1.08rem;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	dd small {
		color: var(--muted);
		font-size: 0.8rem;
		font-weight: 500;
	}
	dd.dead {
		color: var(--hp-low);
	}
	dd.gold {
		color: var(--gold);
	}
	.top-actions {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.state.on {
		color: var(--ok);
		border-color: color-mix(in srgb, var(--ok) 45%, transparent);
		background: color-mix(in srgb, var(--ok) 12%, var(--sunk));
	}
	.state.over {
		color: var(--alert);
	}
	.rules-btn {
		display: inline-flex;
		align-items: center;
		gap: 0.38rem;
		min-height: 28px;
		padding: 0 0.78rem;
		border-radius: 999px;
		border: 1px solid color-mix(in srgb, var(--gold) 42%, var(--border-strong));
		background: color-mix(in srgb, var(--gold) 10%, var(--sunk));
		color: color-mix(in srgb, var(--gold) 82%, var(--text));
		font-size: 0.76rem;
		font-weight: 700;
		letter-spacing: 0.01em;
		transition: background 140ms ease, border-color 140ms ease, color 140ms ease, transform 140ms ease;
	}
	.rules-btn:hover {
		background: color-mix(in srgb, var(--gold) 18%, var(--sunk));
		border-color: color-mix(in srgb, var(--gold) 70%, transparent);
		color: var(--text);
		transform: translateY(-1px);
	}
	.rules-btn:active {
		transform: translateY(0);
	}
	.rules-ico {
		width: 14px;
		height: 14px;
		flex: none;
	}

	/* Fixed 2-Column Cockpit: Left = Tight Map + Inspector Bar, Right = Full-Height 2-Col Dock */
	.body {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-columns: minmax(0, 1fr) 460px;
		gap: 0.9rem;
		align-items: stretch;
	}
	.left-col {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-rows: minmax(0, 1fr) auto;
		gap: 0.85rem;
	}
	.panel {
		padding: 0.85rem;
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

	/* Left Map Stage: fills cleanly with rich ocean-slate backdrop and tight framing */
	.map-stage {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.65rem;
		background:
			radial-gradient(ellipse 90% 80% at 50% 55%, rgb(24 52 84 / 0.28), transparent 75%),
			var(--panel);
	}
	.map-bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.45rem 0.8rem;
		padding-bottom: 0.55rem;
		border-bottom: 1px solid var(--rule);
	}
	.glossary {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.35rem;
	}
	.gloss-chip {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		min-height: 27px;
		padding: 0 0.52rem;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--sunk);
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
		background: color-mix(in srgb, var(--c, var(--gold)) 18%, var(--sunk));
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
		font-size: 0.7rem;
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

	.map-fit {
		min-height: 0;
		width: 100%;
		height: 100%;
		display: grid;
		place-items: center;
		overflow: hidden;
		border-radius: 10px;
		background:
			radial-gradient(circle at 50% 50%, rgb(16 34 54 / 0.55), rgb(7 12 20 / 0.88));
		border: 1px solid rgb(255 255 255 / 0.05);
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
		filter: saturate(0.45) brightness(0.58);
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
		z-index: 5;
		translate: -50% -50%;
		display: grid;
		place-items: center;
		pointer-events: none;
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

	/* Bottom Horizontal Encounter Inspector + Hoenn Progress Bar */
	.inspector-bar {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 230px;
		align-items: center;
		gap: 1rem;
		padding: 0.75rem 1rem;
		border-left: 3px solid var(--border-strong);
	}
	.inspector-bar[data-state='open'],
	.inspector-bar[data-state='caught'] {
		border-left-color: var(--ok);
	}
	.inspector-bar[data-state='away'] {
		border-left-color: #ff8a1c;
	}
	.inspector-bar[data-state='dead'] {
		border-left-color: var(--hp-low);
	}
	.insp-main {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
		min-width: 0;
	}
	.mon {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-width: 0;
	}
	.mon img,
	.blank {
		width: 54px;
		height: 54px;
		flex: none;
		image-rendering: pixelated;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.mon[data-state='dead'] img {
		filter: grayscale(0.85) opacity(0.75);
	}
	.blank {
		display: grid;
		place-items: center;
		color: var(--muted);
		font-weight: 700;
		font-size: 1.25rem;
	}
	.mon-meta {
		display: flex;
		flex-direction: column;
		gap: 0.16rem;
		min-width: 0;
	}
	.mon-top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.45rem;
	}
	.insp-loc {
		font-size: 0.68rem;
		color: var(--text-2);
	}
	.jump-here {
		min-height: 22px;
		padding: 0 0.5rem;
		font-size: 0.7rem;
	}
	.status-pill {
		display: inline-block;
		width: fit-content;
		font-size: 0.6rem;
		padding: 0.1rem 0.45rem;
		border-radius: 999px;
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
	.mon b {
		font-size: 0.94rem;
	}
	.mon small {
		font-size: 0.78rem;
	}
	.insp-shinies {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
	}
	.shiny-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.74rem;
		font-weight: 650;
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.insp-empty {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}
	.insp-progress {
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
		padding-left: 1rem;
		border-left: 1px solid var(--rule);
	}
	.prog-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.5rem;
		font-size: 0.76rem;
	}
	.prog-head .label {
		font-size: 0.64rem;
		color: var(--muted);
	}
	.prog-head small {
		color: var(--muted);
		font-weight: 500;
	}
	.prog-track {
		height: 7px;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		overflow: hidden;
		display: flex;
	}
	.prog-seg.caught {
		background: var(--ok);
	}
	.prog-seg.away {
		background: #ff8a1c;
	}
	.prog-seg.dead {
		background: var(--hp-low);
	}
	.prog-foot {
		display: flex;
		align-items: center;
		gap: 0.35rem;
		font-size: 0.72rem;
	}
	.lost-txt {
		color: var(--hp-low);
	}

	/* Right Full-Height Tabbed Dock */
	.dock {
		min-height: 0;
		height: 100%;
		display: flex;
		flex-direction: column;
	}
	.tab-dock {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.7rem;
		overflow: hidden;
	}
	.dock-tabs {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 4px;
		padding: 3px;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.dock-tabs button {
		min-height: 32px;
		padding: 0 0.45rem;
		border: 0;
		border-radius: 7px;
		background: transparent;
		color: var(--muted);
		font: inherit;
		font-size: 0.78rem;
		font-weight: 650;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 5px;
		cursor: pointer;
		transition: background 140ms ease, color 140ms ease;
	}
	.dock-tabs button[aria-selected='true'] {
		background: var(--panel);
		color: var(--text);
		box-shadow: 0 1px 4px rgb(0 0 0 / 0.35);
	}
	.tab-n {
		font-family: var(--font-label);
		font-size: 0.66rem;
		font-variant-numeric: tabular-nums;
		padding: 1px 5px;
		border-radius: 999px;
		background: rgb(255 255 255 / 0.06);
		color: var(--text-2);
	}
	.tab-n.dead-n {
		color: var(--hp-low);
		background: color-mix(in srgb, var(--hp-low) 18%, transparent);
	}

	.areas-pane {
		min-height: 0;
		height: 100%;
		display: grid;
		grid-template-rows: auto minmax(0, 1fr);
		gap: 0.6rem;
	}
	.areas-toolbar {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
	}
	.search {
		width: 100%;
		box-sizing: border-box;
		min-height: 32px;
		padding: 0 0.7rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text);
		font: inherit;
		font-size: 0.82rem;
	}
	.mini-filters {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 4px;
	}
	.mini-filters button {
		min-height: 26px;
		padding: 0 4px;
		border-radius: 7px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--muted);
		font: inherit;
		font-size: 0.72rem;
		font-weight: 600;
		cursor: pointer;
	}
	.mini-filters button[aria-selected='true'] {
		background: color-mix(in srgb, var(--accent, var(--gold)) 16%, var(--sunk));
		border-color: color-mix(in srgb, var(--accent, var(--gold)) 55%, var(--border));
		color: var(--text);
	}
	@media (pointer: coarse) {
		.search {
			min-height: 44px;
			font-size: 16px;
		}
		.mini-filters button {
			min-height: 40px;
		}
	}
	.mob-sub {
		display: none;
	}
	.focus-note {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 4px 8px;
		border-radius: 7px;
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 35%, var(--border));
		font-size: 0.74rem;
		color: var(--text-2);
	}
	.clear-focus {
		min-height: 22px;
		padding: 0 7px;
		font-size: 0.7rem;
	}

	/* Internal Dock Scroll Area with Collapsible Categories & 2-Column Zone Cards */
	.dock-scroll {
		min-height: 0;
		height: 100%;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding-right: 0.3rem;
		display: flex;
		flex-direction: column;
		gap: 0.7rem;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
	}
	.area-group {
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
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
		padding: 0.25rem 0.6rem;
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
		gap: 0.38rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.zone-card {
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr);
		align-items: center;
		gap: 0.45rem;
		width: 100%;
		min-height: 44px;
		padding: 0.34rem 0.48rem;
		border: 1px solid var(--border);
		border-left: 3px solid color-mix(in srgb, var(--c, var(--border-strong)) 85%, var(--border));
		border-radius: 9px;
		background: color-mix(in srgb, var(--sunk) 88%, #0a1019);
		color: var(--text);
		font: inherit;
		font-size: 0.8rem;
		text-align: left;
		cursor: pointer;
		transition: background 130ms ease, border-color 130ms ease;
	}
	.zone-card[data-state='open'] {
		border-left-color: var(--border-strong);
	}
	.zone-card:hover {
		background: color-mix(in srgb, var(--sunk) 65%, var(--panel));
		border-color: var(--border-strong);
	}
	.zone-card.sel {
		border-color: color-mix(in srgb, var(--accent, var(--gold)) 75%, #fff);
		border-left-color: var(--accent, var(--gold));
		background: color-mix(in srgb, var(--accent, var(--gold)) 11%, var(--sunk));
	}
	.zone-card.here {
		border-color: color-mix(in srgb, #facc15 55%, var(--border));
	}
	.z-ico {
		width: 28px;
		height: 28px;
		border-radius: 7px;
		background: color-mix(in srgb, var(--panel) 80%, #060a10);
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
		font-weight: 650;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.here-pill {
		flex-shrink: 0;
		padding: 0 4px;
		border-radius: 4px;
		background: rgb(250 204 21 / 0.16);
		border: 1px solid rgb(250 204 21 / 0.45);
		color: #fde047;
		font-family: var(--font-label);
		font-size: 0.54rem;
		font-weight: 800;
		letter-spacing: 0.06em;
		line-height: 1.45;
	}
	.what {
		font-size: 0.71rem;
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
	.zero-graves {
		font-size: 0.84rem;
		padding: 0.6rem 0.2rem;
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
		gap: 0.65rem;
		padding: 0.45rem 0.6rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.squad-grid img {
		image-rendering: pixelated;
		flex: none;
	}
	.sq-meta {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: 0.28rem;
	}
	.sq-name {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.4rem;
	}
	.sq-name b {
		font-size: 0.84rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.hp-bar {
		height: 5px;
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

	/* Polished Nuzlocke Rules Modal */
	.rules-dialog {
		padding: 0;
		border: 1px solid color-mix(in srgb, var(--gold) 38%, var(--border-strong));
		border-radius: 20px;
		background:
			radial-gradient(ellipse 90% 45% at 50% -6%, rgb(242 184 75 / 0.14), transparent 70%),
			linear-gradient(180deg, color-mix(in srgb, var(--panel) 96%, #142030) 0%, var(--panel) 100%);
		color: var(--text);
		width: min(760px, calc(100vw - 2rem));
		max-width: none;
		box-shadow:
			0 32px 84px -16px rgb(0 0 0 / 0.88),
			0 0 0 1px rgb(255 255 255 / 0.05) inset;
	}
	.rules-dialog::backdrop {
		background: rgb(5 8 14 / 0.72);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
	}
	.dialog-inner {
		display: grid;
		gap: 0.75rem;
		padding: 1.15rem 1.35rem 1.25rem;
	}
	.dialog-bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.65rem;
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
	.close-btn {
		width: 32px;
		height: 32px;
		min-height: 32px;
		padding: 0;
		border-radius: 999px;
		font-size: 0.88rem;
		display: grid;
		place-items: center;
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
	/* Tier 1: Core Laws — largest, glowing, 2× pixel-perfect 48px in-game sprites */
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
	/* Tier 2: Major Rules — medium */
	.rule-card.is-major {
		display: grid;
		grid-template-columns: 42px minmax(0, 1fr);
		align-items: center;
		gap: 0.7rem;
		padding: 0.7rem 0.85rem;
	}
	/* Tier 3: Supporting Clauses — compact 3-up */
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
		.body {
			grid-template-columns: minmax(0, 1fr);
			height: auto;
		}
		.left-col,
		.map-stage,
		.dock {
			height: auto;
		}
		.map-fit {
			container-type: normal;
		}
		.map {
			width: 100%;
		}
		.inspector-bar {
			grid-template-columns: minmax(0, 1fr);
		}
		.insp-progress {
			padding-left: 0;
			padding-top: 0.65rem;
			border-left: 0;
			border-top: 1px solid var(--rule);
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
	@media (max-width: 767px) and (min-height: 501px) {
		.cockpit {
			gap: 0.6rem;
			padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		}
		.top-bar {
			display: grid;
			grid-template-columns: minmax(0, 1fr) auto;
			align-items: center;
			gap: 0.55rem 0.65rem;
			padding: 0.65rem 0.85rem;
		}
		.title {
			min-width: 0;
		}
		.title p {
			white-space: nowrap;
			overflow: hidden;
			text-overflow: ellipsis;
			font-size: 0.62rem;
		}
		.title h1 {
			font-size: 1.15rem;
		}
		.top-actions {
			gap: 0.35rem;
		}
		.top-actions .chip {
			padding: 0.15rem 0.5rem;
			font-size: 0.7rem;
		}
		.rules-btn {
			min-height: 32px;
			padding: 0 0.65rem;
		}
		.vitals {
			grid-column: 1 / -1;
			display: grid;
			grid-template-columns: repeat(4, minmax(0, 1fr));
			gap: 0.35rem;
		}
		.vitals div {
			flex-direction: column-reverse;
			align-items: center;
			gap: 1px;
			padding: 0.35rem 0.25rem;
			border-left: 0;
			border-radius: 9px;
			background: var(--sunk);
			border: 1px solid var(--border);
		}
		.vitals div:first-child {
			padding-left: 0.25rem;
		}
		dt {
			font-size: 0.6rem;
		}
		dd {
			font-size: 0.98rem;
		}
		.mob-sub {
			display: inline-flex;
			width: 100%;
			margin-bottom: 0;
		}
		.mob-sub button {
			flex: 1;
			min-height: 36px;
		}
		.body[data-mob='map'] .dock {
			display: none;
		}
		.body[data-mob='dock'] .left-col {
			display: none;
		}
		.map-stage {
			padding: 0.65rem;
			gap: 0.5rem;
		}
		.map-bar {
			flex-direction: column;
			align-items: stretch;
			gap: 0.35rem;
			padding-bottom: 0.45rem;
		}
		.glossary {
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			gap: 0.3rem;
			padding-right: 14px;
			mask-image: linear-gradient(90deg, #000 90%, transparent);
			-webkit-mask-image: linear-gradient(90deg, #000 90%, transparent);
		}
		.glossary::-webkit-scrollbar {
			display: none;
		}
		.gloss-chip,
		.gloss-tag {
			flex-shrink: 0;
			white-space: nowrap;
		}
		.shape-key {
			font-size: 0.66rem;
			gap: 0.55rem;
		}
		.tab-dock {
			height: auto;
			max-height: 68dvh;
		}
	}
	/* Landscape phones: 2-column survival cockpit (Hoenn map + inspector left, areas/squad dock right). */
	@media (max-height: 500px) and (max-width: 960px) {
		.cockpit {
			height: auto;
			overflow: visible;
			gap: 0.5rem;
			padding: 0.45rem max(0.8rem, env(safe-area-inset-right)) max(0.75rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		.top-bar {
			flex-wrap: nowrap;
			padding: 0.45rem 0.75rem;
			gap: 0.5rem 0.8rem;
		}
		.title p {
			display: none;
		}
		.title h1 {
			font-size: 1.05rem;
			white-space: nowrap;
		}
		.vitals {
			flex-wrap: nowrap;
		}
		.vitals div {
			padding: 0 0.55rem;
		}
		dd {
			font-size: 0.92rem;
		}
		.body {
			grid-template-columns: minmax(0, 1.15fr) minmax(15.5rem, 0.85fr);
			gap: 0.6rem;
			align-items: start;
		}
		.left-col {
			gap: 0.5rem;
		}
		.map-stage,
		.panel {
			padding: 0.6rem;
		}
		.glossary {
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
		}
		.glossary::-webkit-scrollbar {
			display: none;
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
			padding: 0.55rem 0.7rem;
			gap: 0.55rem;
		}
		.tab-dock {
			height: 22rem;
		}
		.zone-grid {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
