<script lang="ts">
	import * as brain from '#lib/api.ts';
	import type { AccessRequest, Cartridge, Console, HistoryEvent, Person, Report as ReportData, Snapshot } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { gameName } from '#lib/names.ts';
	import { scenarios, type Scenario } from '#lib/reportScenarios.ts';
	import Report from '#lib/Report.svelte';

	type Tab = 'broadcasts' | 'players' | 'history' | 'consoles' | 'cartridges';
	type ScenarioFilter = 'all' | Scenario['group'];
	type PlayerFilter = 'all' | 'online' | 'magma' | 'aqua' | 'muted';
	type ConsoleFilter = 'all' | 'running' | 'crashed';

	let tab = $state<Tab>('broadcasts');
	let scenarioFilter = $state<ScenarioFilter>('all');
	let playerFilter = $state<PlayerFilter>('all');
	let playerQuery = $state('');
	let consoleFilter = $state<ConsoleFilter>('all');

	let requests = $state<AccessRequest[]>([]);
	let carts = $state<Cartridge[]>([]);
	let consoles = $state<Console[]>([]);
	let people = $state<Person[]>([]);
	let snaps = $state<Record<number, Snapshot[]>>({}); // by Pib, once its disclosure opened

	let error = $state('');
	let note = $state('');
	let busy = $state(false);
	let uploading = $state(false);
	let previewReport = $state<ReportData | null>(null);

	const fail = (e: unknown) => {
		error = (e as Error).message || 'Request failed';
		note = '';
	};

	const loadRequests = () => brain.accessRequests().then((r) => (requests = r), fail);
	const loadCarts = () => brain.cartridges().then((c) => (carts = c), fail);
	const loadConsoles = () => brain.consoles().then((c) => (consoles = c), fail);
	const loadPeople = () => brain.people().then((p) => (people = p), fail);

	async function refreshAll() {
		error = '';
		await Promise.all([loadRequests(), loadCarts(), loadConsoles(), loadPeople()]);
	}

	refreshAll();

	const filteredScenarios = $derived(
		scenarioFilter === 'all' ? scenarios : scenarios.filter((s) => s.group === scenarioFilter)
	);

	const filteredPeople = $derived.by(() => {
		const q = playerQuery.trim().toLowerCase();
		return people.filter((p) => {
			if (playerFilter === 'online' && !p.online) return false;
			if (playerFilter === 'magma' && p.side !== 'magma') return false;
			if (playerFilter === 'aqua' && p.side !== 'aqua') return false;
			if (playerFilter === 'muted' && !p.mutedUntil) return false;
			if (q && !p.handle.toLowerCase().includes(q) && !p.name.toLowerCase().includes(q)) return false;
			return true;
		});
	});

	const filteredConsoles = $derived.by(() => {
		if (consoleFilter === 'running') return consoles.filter((c) => c.state === 'running');
		if (consoleFilter === 'crashed') return consoles.filter((c) => c.crashes > 0);
		return consoles;
	});

	const onlineCount = $derived(people.filter((p) => p.online).length);
	const crashedCount = $derived(consoles.filter((c) => c.crashes > 0).length);
	const mutedCount = $derived(people.filter((p) => Boolean(p.mutedUntil)).length);

	const groupLabel: Record<Scenario['group'], string> = {
		day1: 'Day 1 Kickoff',
		daily: 'Daily',
		finale: 'Season Finale'
	};

	const cartTheme: Record<Cartridge['game'], { shell: string; hi: string; deep: string; foil: string; mascot: number }> = {
		ruby: { shell: '#b91c1c', hi: '#f87171', deep: '#7f1d1d', foil: '#dc2626', mascot: 383 },
		sapphire: { shell: '#1d4ed8', hi: '#60a5fa', deep: '#1e3a8a', foil: '#2563eb', mascot: 382 },
		emerald: { shell: '#047857', hi: '#34d399', deep: '#064e3b', foil: '#10b981', mascot: 384 }
	};

	async function runAction(label: string, fn: () => Promise<unknown>) {
		busy = true;
		error = '';
		note = '';
		try {
			const res = await fn();
			const tick = res && typeof res === 'object' && 'tick' in res ? ` (tick ${(res as { tick: string }).tick})` : '';
			note = `${label} complete${tick}.`;
		} catch (e) {
			fail(e);
		} finally {
			busy = false;
		}
	}

	async function openLiveReport() {
		busy = true;
		error = '';
		try {
			previewReport = await brain.report('?preview=1');
		} catch (e) {
			fail(e);
		} finally {
			busy = false;
		}
	}

	// Mutes (PPPPv2's presets): a muted Pib reads and plays on, but sends no lines and leaves no notes.
	async function mute(p: Person, length: '10m' | '1h' | '24h' | '0') {
		error = '';
		try {
			await brain.mutePib(p.pib, length);
			people = await brain.people();
			note = length === '0' ? `Unmuted @${p.handle}.` : `Muted @${p.handle} for ${length}.`;
		} catch (e) {
			fail(e);
		}
	}

	async function restart(c: Console) {
		error = '';
		try {
			await brain.restartConsole(c.pibId);
			await loadConsoles();
			note = `Restarted console for ${c.name || 'Pib ' + c.pibId}.`;
		} catch (e) {
			fail(e);
		}
	}

	function openSnaps(pib: number, e: Event & { currentTarget: HTMLDetailsElement }) {
		if (e.currentTarget.open) brain.snapshots(pib).then((s) => (snaps[pib] = s), fail);
	}

	async function restore(c: Console, s: Snapshot) {
		const who = c.name || 'Pib ' + c.pibId;
		const when = new Date(s.time).toLocaleString();
		if (!(await ask({ title: `Restore ${who}?`, body: `Back to ${when}. Their console restarts; the state it is in now stays listed.`, ok: 'Restore', danger: true }))) return;
		error = '';
		try {
			await brain.restoreSnapshot(c.pibId, s.stamp);
			snaps[c.pibId] = await brain.snapshots(c.pibId);
			await loadConsoles();
			note = `Restored ${c.name || 'Pib ' + c.pibId} to ${new Date(s.time).toLocaleString()}.`;
		} catch (e) {
			fail(e);
		}
	}

	const upSince = (c: Console) => (c.state === 'starting' ? 'Starting…' : new Date(c.since).toLocaleString());

	async function decide(email: string, verdict: 'approve' | 'deny') {
		error = '';
		try {
			await brain.decideAccess(email, verdict);
			requests = requests.filter((r) => r.email !== email);
			note = verdict === 'approve' ? `Approved ${email}.` : `Denied ${email}.`;
		} catch (e) {
			fail(e);
		}
	}

	// History ("help one player"): a Pib's events across every topic, and their rows as of a time.
	let historyPib = $state<number | null>(null);
	let historyTopic = $state('');
	let historyKind = $state('');
	let historyFrom = $state('');
	let historyTo = $state('');
	let historyAt = $state('');
	let history = $state<HistoryEvent[] | null>(null);
	let topics = $state<string[]>([]);
	let stateAt = $state<{ at: string; tables: Record<string, Record<string, unknown>[]> } | null>(null);
	const iso = (local: string) => (local ? new Date(local).toISOString() : undefined); // a datetime-local, in the admin's zone
	const historyKinds = $derived([...new Set((history ?? []).map((e) => e.kind))].sort());

	async function loadHistory() {
		if (historyPib == null) return;
		busy = true;
		error = '';
		try {
			const r = await brain.pibEvents(historyPib, { topic: historyTopic, kind: historyKind, from: iso(historyFrom), to: iso(historyTo) });
			history = r.events.reverse(); // newest first
			topics = r.topics;
		} catch (e) {
			fail(e);
		} finally {
			busy = false;
		}
	}

	async function loadState(e?: HistoryEvent) {
		if (historyPib == null) return;
		busy = true;
		error = '';
		try {
			stateAt = e ? await brain.pibState(historyPib, e.at, e.id) : await brain.pibState(historyPib, iso(historyAt));
		} catch (e) {
			fail(e);
		} finally {
			busy = false;
		}
	}

	function openHistory(p: Person) {
		historyPib = p.pib;
		history = stateAt = null;
		tab = 'history';
		loadHistory();
	}

	async function upload(e: Event & { currentTarget: HTMLInputElement }) {
		const input = e.currentTarget;
		const count = input.files?.length ?? 0;
		error = '';
		uploading = true;
		try {
			for (const f of input.files ?? []) await brain.uploadCartridge(f);
			carts = await brain.cartridges();
			if (count) note = `Uploaded ${count} ROM${count > 1 ? 's' : ''}.`;
		} catch (e) {
			fail(e);
		} finally {
			uploading = false;
			input.value = '';
		}
	}
</script>

<main class="admin">
	<header class="top">
		<div>
			<h1>Admin Control Center</h1>
			<p class="sub">Seasons, Cinder &amp; Reef broadcasts, player access, consoles &amp; cartridges.</p>
		</div>
		<button type="button" class="ghost-btn" onclick={refreshAll}>Refresh all</button>
	</header>

	{#if error}
		<div class="banner err" role="alert">
			<span>{error}</span>
			<button type="button" class="x" aria-label="Dismiss error" onclick={() => (error = '')}>×</button>
		</div>
	{/if}
	{#if note}
		<div class="banner ok" role="status">
			<span>{note}</span>
			<button type="button" class="x" aria-label="Dismiss notice" onclick={() => (note = '')}>×</button>
		</div>
	{/if}

	<section class="kpis" aria-label="System overview">
		<button type="button" class="kpi" class:alert={requests.length > 0} onclick={() => (tab = 'players')}>
			<span class="kpi-label">Access queue</span>
			<strong class="kpi-val">{requests.length}</strong>
			<span class="kpi-meta">{requests.length === 1 ? '1 waiting' : `${requests.length} waiting`}</span>
		</button>
		<button type="button" class="kpi" onclick={() => (tab = 'players')}>
			<span class="kpi-label">Players</span>
			<strong class="kpi-val">{people.length}</strong>
			<span class="kpi-meta">{onlineCount} online · {mutedCount} muted</span>
		</button>
		<button type="button" class="kpi" class:alert={crashedCount > 0} onclick={() => (tab = 'consoles')}>
			<span class="kpi-label">Consoles</span>
			<strong class="kpi-val">{consoles.length}</strong>
			<span class="kpi-meta">{crashedCount ? `${crashedCount} with crashes` : 'All healthy'}</span>
		</button>
		<button type="button" class="kpi" onclick={() => (tab = 'cartridges')}>
			<span class="kpi-label">Cartridges</span>
			<strong class="kpi-val">{carts.length}</strong>
			<span class="kpi-meta">Uploaded .gba ROMs</span>
		</button>
	</section>

	<div class="tabs" role="tablist" aria-label="Admin sections">
		<button
			type="button"
			role="tab"
			class="tab"
			class:active={tab === 'broadcasts'}
			aria-selected={tab === 'broadcasts'}
			onclick={() => (tab = 'broadcasts')}
		>
			Broadcasts &amp; Seasons
		</button>
		<button
			type="button"
			role="tab"
			class="tab"
			class:active={tab === 'players'}
			aria-selected={tab === 'players'}
			onclick={() => (tab = 'players')}
		>
			Players &amp; Access
			{#if requests.length > 0}<span class="badge warn">{requests.length}</span>{/if}
		</button>
		<button
			type="button"
			role="tab"
			class="tab"
			class:active={tab === 'history'}
			aria-selected={tab === 'history'}
			onclick={() => (tab = 'history')}
		>
			Player History
		</button>
		<button
			type="button"
			role="tab"
			class="tab"
			class:active={tab === 'consoles'}
			aria-selected={tab === 'consoles'}
			onclick={() => (tab = 'consoles')}
		>
			Consoles
			<span class="badge">{consoles.length}</span>
		</button>
		<button
			type="button"
			role="tab"
			class="tab"
			class:active={tab === 'cartridges'}
			aria-selected={tab === 'cartridges'}
			onclick={() => (tab = 'cartridges')}
		>
			Cartridges
			<span class="badge">{carts.length}</span>
		</button>
	</div>

	{#if tab === 'broadcasts'}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Live Cycle &amp; Tick Controls</h2>
					<p class="hint">Advance the turf war clock, reset the whole 5-season cycle, or replay today's live report.</p>
				</div>
			</div>
			<div class="action-grid">
				<div class="action-tile">
					<div>
						<strong>Advance +1 Tick</strong>
						<p>Tallies zones and moves the live season forward by one daily tick immediately.</p>
					</div>
					<button type="button" class="btn-primary" disabled={busy} onclick={() => runAction('Advanced +1 tick', brain.advanceTick)}>
						Advance tick
					</button>
				</div>

				<div class="action-tile">
					<div>
						<strong>Play Live Report</strong>
						<p>Opens Cinder &amp; Reef's broadcast for the current live tick in preview mode.</p>
					</div>
					<button type="button" disabled={busy} onclick={openLiveReport}>Open live report</button>
				</div>

				<div class="action-tile">
					<div>
						<strong>Reset My Claim</strong>
						<p>Forgets your claim for the latest tick so the daily report pops up again normally.</p>
					</div>
					<button type="button" disabled={busy} onclick={() => runAction('Report claim reset', brain.resetReport)}>
						Reset claim
					</button>
				</div>

				<div class="action-tile">
					<div>
						<strong>Reset Invasion Cooldowns</strong>
						<p>Clears the 1-hour live PvP invasion cooldown for all players immediately.</p>
					</div>
					<button type="button" disabled={busy} onclick={() => runAction('Invasion cooldowns reset', () => brain.resetInvasionCooldown())}>
						Reset all cooldowns
					</button>
				</div>

				<div class="action-tile danger-tile">
					<div>
						<strong>Reset Cycle → Season 1 Day 1</strong>
						<p>Clears all ticks, seasons, zone days, and daily claims, then boots Season 1 Day 1.</p>
					</div>
					<button
						type="button"
						class="btn-danger"
						disabled={busy}
						onclick={async () => {
							if (await ask({ title: 'Reset the cycle?', body: 'All ticks, seasons, and report claims go back to Season 1 Day 1.', ok: 'Reset', danger: true })) {
								runAction('Cycle reset to Season 1 Day 1', brain.resetSeason);
							}
						}}
					>
						Reset cycle
					</button>
				</div>
			</div>
		</section>

		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Broadcast Preview Studio</h2>
					<p class="hint">Test any Cinder &amp; Reef broadcast beat offline without mutating live season state.</p>
				</div>
				<div class="tag-row" role="group" aria-label="Filter broadcast scenarios">
					{#each [
						{ id: 'all', label: 'All' },
						{ id: 'day1', label: 'Day 1 Kickoffs' },
						{ id: 'daily', label: 'Daily' },
						{ id: 'finale', label: 'Season Finales' }
					] as f (f.id)}
						<button
							type="button"
							class="tag-btn"
							class:on={scenarioFilter === f.id}
							onclick={() => (scenarioFilter = f.id as ScenarioFilter)}
						>
							{f.label}
						</button>
					{/each}
				</div>
			</div>

			<div class="scenario-grid">
				{#each filteredScenarios as sc (sc.id)}
					<button
						type="button"
						class="scenario-card"
						class:finale={sc.group === 'finale'}
						onclick={() => (previewReport = sc.report)}
					>
						<span class="sc-tag" data-group={sc.group}>{groupLabel[sc.group]}</span>
						<strong>{sc.label}</strong>
						<span class="sc-detail">{sc.detail}</span>
					</button>
				{/each}
			</div>
		</section>
	{:else if tab === 'players'}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Access Requests</h2>
					<p class="hint">Approve or deny new trainers waiting to join the server.</p>
				</div>
				<span class="count-pill">{requests.length} pending</span>
			</div>
			{#if requests.length === 0}
				<p class="empty">Nobody is waiting for access right now.</p>
			{:else}
				<ul class="list">
					{#each requests as r (r.email)}
						<li class="row">
							<div class="row-main">
								<strong>{r.name}</strong>
								<span class="muted">{r.email}</span>
							</div>
							<div class="row-actions">
								<button type="button" class="btn-ok" onclick={() => decide(r.email, 'approve')}>Approve</button>
								<button type="button" class="btn-danger" onclick={() => decide(r.email, 'deny')}>Deny</button>
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Pibs &amp; Moderation</h2>
					<p class="hint">Search trainers by handle or name, filter by side or status, and manage chat mutes.</p>
				</div>
				<div class="toolbar">
					<input
						type="search"
						class="search"
						placeholder="Filter @handle or name…"
						aria-label="Filter players"
						bind:value={playerQuery}
					/>
					<div class="tag-row" role="group" aria-label="Filter players by tag">
						{#each [
							{ id: 'all', label: 'All' },
							{ id: 'online', label: 'Online' },
							{ id: 'magma', label: 'Magma' },
							{ id: 'aqua', label: 'Aqua' },
							{ id: 'muted', label: 'Muted' }
						] as f (f.id)}
							<button
								type="button"
								class="tag-btn"
								class:on={playerFilter === f.id}
								onclick={() => (playerFilter = f.id as PlayerFilter)}
							>
								{f.label}
							</button>
						{/each}
					</div>
				</div>
			</div>

			{#if filteredPeople.length === 0}
				<p class="empty">No Pibs match the current filter.</p>
			{:else}
				<ul class="list">
					{#each filteredPeople as p (p.pib)}
						<li class="row">
							<div class="row-main">
								<span class="dot" class:on={p.online} title={p.online ? 'Online' : 'Offline'}></span>
								<strong>@{p.handle}</strong>
								<span class="muted">{p.name}</span>
								<span class="side-tag" data-side={p.side}>{p.side === 'magma' ? 'Magma' : 'Aqua'}</span>
								{#if p.mutedUntil}
									<span class="status-tag danger">Muted until {new Date(p.mutedUntil).toLocaleString()}</span>
								{/if}
							</div>
							<div class="row-actions">
								<button type="button" title="Every event of this Pib, and their state at a time" onclick={() => openHistory(p)}>History</button>
								<button
									type="button"
									disabled={busy}
									title="Clear 1-hour invasion cooldown"
									onclick={() => runAction(`Cleared invasion cooldown for @${p.handle}`, () => brain.resetInvasionCooldown(p.pib))}
								>
									Reset CD
								</button>
								{#if p.mutedUntil}
									<button type="button" class="btn-ok" onclick={() => mute(p, '0')}>Unmute</button>
								{:else}
									<button type="button" onclick={() => mute(p, '10m')}>Mute 10m</button>
									<button type="button" onclick={() => mute(p, '1h')}>1h</button>
									<button type="button" onclick={() => mute(p, '24h')}>24h</button>
								{/if}
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{:else if tab === 'history'}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Player History</h2>
					<p class="hint">Everything one Pib did and had done to them, across every topic and the archive, newest first.</p>
				</div>
				{#if history}<span class="count-pill">{history.length} events</span>{/if}
			</div>
			<form class="history-filters" onsubmit={(e) => (e.preventDefault(), loadHistory())}>
				<label>
					Pib
					<select bind:value={historyPib} aria-label="Pib">
						<option value={null} disabled>Pick a Pib…</option>
						{#each people as p (p.pib)}
							<option value={p.pib}>@{p.handle} · {p.name}</option>
						{/each}
					</select>
				</label>
				<label>
					Topic
					<select bind:value={historyTopic}>
						<option value="">All topics</option>
						{#each topics.length ? topics : ['ev:game', 'ev:world', 'ev:player', 'ev:delivery', 'ev:link', 'ev:social', 'ev:admin'] as t (t)}
							<option value={t}>{t}</option>
						{/each}
					</select>
				</label>
				<label>
					Kind
					<input list="history-kinds" placeholder="any (comma for several)" bind:value={historyKind} />
					<datalist id="history-kinds">
						{#each historyKinds as k (k)}<option value={k}></option>{/each}
					</datalist>
				</label>
				<label>From <input type="datetime-local" bind:value={historyFrom} /></label>
				<label>To <input type="datetime-local" bind:value={historyTo} /></label>
				<button type="submit" class="btn-ok" disabled={busy || historyPib == null}>Show events</button>
			</form>
			{#if history === null}
				<p class="empty">Pick a Pib to see their events.</p>
			{:else if history.length === 0}
				<p class="empty">No events match.</p>
			{:else}
				<ul class="list history">
					{#each history as e (e.topic + e.id)}
						<li class="row">
							<div class="row-main">
								<time class="muted" datetime={e.at}>{new Date(e.at).toLocaleString()}</time>
								<span class="topic-tag" data-topic={e.topic}>{e.topic.replace('ev:', '')}</span>
								<strong>{e.kind}</strong>
								<span class="summary">{e.summary}</span>
							</div>
							<div class="row-actions">
								<button type="button" title="Their rows just after this event" onclick={() => loadState(e)}>State here</button>
								{#if e.data !== undefined}
									<details>
										<summary>Data</summary>
										<pre>{JSON.stringify(e.data, null, 2)}</pre>
									</details>
								{/if}
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>State at a Time</h2>
					<p class="hint">Their rows in every table as a replay of the events up to then rebuilds them. Nothing live changes.</p>
				</div>
				<form class="history-filters" onsubmit={(ev) => (ev.preventDefault(), loadState())}>
					<input type="datetime-local" step="1" aria-label="State at" bind:value={historyAt} />
					<button type="submit" class="btn-ok" disabled={busy || historyPib == null}>{historyAt ? 'Rebuild' : 'Rebuild now'}</button>
				</form>
			</div>
			{#if stateAt}
				<p class="hint">As of {new Date(stateAt.at).toLocaleString()}</p>
				<ul class="list">
					{#each Object.entries(stateAt.tables).sort((a, b) => Number(!b[1].length) - Number(!a[1].length) || a[0].localeCompare(b[0])) as [table, rows] (table)}
						<li class="row state-row">
							<details open={rows.length > 0 && rows.length <= 3}>
								<summary><strong>{table}</strong> <span class="muted">{rows.length} row{rows.length === 1 ? '' : 's'}</span></summary>
								{#if rows.length}<pre>{JSON.stringify(rows, null, 2)}</pre>{/if}
							</details>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="empty">Pick a time, or "State here" on an event.</p>
			{/if}
		</section>
	{:else if tab === 'consoles'}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Consoles &amp; Save Snapshots</h2>
					<p class="hint">Inspect running mGBA instances, restart stuck consoles, or roll back save snapshots.</p>
				</div>
				<div class="toolbar">
					<div class="tag-row" role="group" aria-label="Filter consoles">
						{#each [
							{ id: 'all', label: 'All' },
							{ id: 'running', label: 'Running' },
							{ id: 'crashed', label: 'Crashed' }
						] as f (f.id)}
							<button
								type="button"
								class="tag-btn"
								class:on={consoleFilter === f.id}
								onclick={() => (consoleFilter = f.id as ConsoleFilter)}
							>
								{f.label}
							</button>
						{/each}
					</div>
					<button type="button" class="ghost-btn" onclick={loadConsoles}>Refresh</button>
				</div>
			</div>

			{#if filteredConsoles.length === 0}
				<p class="empty">{consoles.length === 0 ? 'No consoles running right now.' : 'No consoles match this filter.'}</p>
			{:else}
				<ul class="list">
					{#each filteredConsoles as c (c.pibId)}
						<li class="console-item">
							<div class="console-top">
								<div class="row-main">
									<strong>{c.name || `Pib #${c.pibId}`}</strong>
									<span class="game-tag">{gameName[c.game] ?? c.game}</span>
									<span class="status-tag" class:ok={c.state === 'running'} class:danger={c.crashes > 0}>
										{c.state}
									</span>
									{#if c.crashes}
										<span class="status-tag danger">{c.crashes} crash{c.crashes > 1 ? 'es' : ''}</span>
									{/if}
								</div>
								<div class="row-actions">
									<span class="muted meta-txt">{c.viewers} viewer{c.viewers === 1 ? '' : 's'} · {upSince(c)}</span>
									<button type="button" onclick={() => restart(c)} disabled={c.state === 'starting'}>Restart</button>
								</div>
							</div>

							<details class="snaps" ontoggle={(e) => openSnaps(c.pibId, e)}>
								<summary>Snapshots</summary>
								<ul class="snap-list">
									{#each snaps[c.pibId] ?? [] as s, idx (s.stamp)}
										<li class="snap-row">
											<span>
												{new Date(s.time).toLocaleString()}
												{#if idx === 0}<span class="status-tag">boots next</span>{/if}
											</span>
											<span class="muted">{Math.round(s.size / 1024)} KB</span>
											<button type="button" onclick={() => restore(c, s)}>Restore</button>
										</li>
									{:else}
										<li class="muted">No snapshots found.</li>
									{/each}
								</ul>
							</details>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{:else if tab === 'cartridges'}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Cartridges (.gba)</h2>
					<p class="hint">Uploaded GBA ROMs available for trainer consoles.</p>
				</div>
				<label class="button btn-primary upload-btn">
					{uploading ? 'Uploading…' : '+ Upload ROMs (.gba)'}
					<input type="file" accept=".gba" multiple disabled={uploading} onchange={upload} />
				</label>
			</div>

			{#if carts.length === 0}
				<p class="empty">No cartridges uploaded yet. Upload Ruby, Sapphire, or Emerald `.gba` ROMs above.</p>
			{:else}
				<div class="cart-grid">
					{#each carts as c (c.id)}
						{@const theme = cartTheme[c.game]}
						<div class="cart-card" data-game={c.game}>
							<div class="gba-cart" aria-hidden="true">
								<svg viewBox="0 0 120 76" width="120" height="76">
									<defs>
										<linearGradient id="shell-{c.id}" x1="0" y1="0" x2="1" y2="1">
											<stop offset="0%" stop-color={theme.hi} stop-opacity="0.92" />
											<stop offset="50%" stop-color={theme.shell} stop-opacity="0.95" />
											<stop offset="100%" stop-color={theme.deep} />
										</linearGradient>
										<linearGradient id="foil-{c.id}" x1="0" y1="0" x2="1" y2="1">
											<stop offset="0%" stop-color={theme.hi} />
											<stop offset="55%" stop-color={theme.foil} />
											<stop offset="100%" stop-color={theme.deep} />
										</linearGradient>
									</defs>
									<!-- Outer translucent GBA cartridge body -->
									<path
										d="M8 6 H112 Q116 6 116 10 V14 H112 V68 Q112 72 108 72 H12 Q8 72 8 68 V14 H4 V10 Q4 6 8 6 Z"
										fill="url(#shell-{c.id})"
										stroke="#0b0d12"
										stroke-width="2.5"
									/>
									<!-- Faint internal PCB silhouette visible through translucent plastic -->
									<rect x="20" y="14" width="80" height="46" rx="4" fill="#090d14" opacity="0.22" />
									<circle cx="90" cy="24" r="6" fill="#e2e8f0" opacity="0.22" />
									<!-- Top embossed GAME BOY ADVANCE oval header -->
									<rect x="24" y="9" width="72" height="8" rx="4" fill="#000" opacity="0.22" />
									<rect x="26" y="10" width="68" height="2" rx="1" fill="#fff" opacity="0.32" />
									<!-- Side grip notches -->
									<rect x="9" y="18" width="4" height="42" rx="1.5" fill="#000" opacity="0.18" />
									<rect x="107" y="18" width="4" height="42" rx="1.5" fill="#000" opacity="0.18" />
									<!-- Metallic sticker label -->
									<rect
										x="18"
										y="20"
										width="84"
										height="42"
										rx="4"
										fill="url(#foil-{c.id})"
										stroke="#ffffff66"
										stroke-width="1.2"
									/>
									<!-- Gloss sheen stripe across sticker -->
									<path d="M22 20 L48 20 L30 62 L18 62 Z" fill="#ffffff" opacity="0.18" />
									<!-- Bottom insertion arrow -->
									<polygon points="60,69 54,64 66,64" fill="#000" opacity="0.32" />
								</svg>
								<img
									class="cart-mascot"
									src={brain.reportSprite(theme.mascot)}
									alt=""
									width="42"
									height="42"
								/>
							</div>
							<div class="cart-info">
								<span class="game-tag" data-game={c.game}>{gameName[c.game]}</span>
								<strong>Rev {c.revision || '1.0'}</strong>
								<code class="sha">{c.sha1.slice(0, 12)}</code>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</section>
	{/if}
</main>

{#if previewReport}
	<Report report={previewReport} demo onclose={() => (previewReport = null)} />
{/if}

<style>
	.admin {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		max-width: 64rem;
		width: 100%;
		margin: 0 auto;
	}
	.top {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: 0.75rem;
	}
	.top h1 {
		margin: 0;
		font-size: 1.45rem;
	}
	.sub {
		margin: 0.2rem 0 0;
		font-size: 0.88rem;
		color: var(--muted);
	}
	.banner {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0.65rem 0.9rem;
		border-radius: 10px;
		font-size: 0.88rem;
		border: 1px solid var(--border);
	}
	.banner.err {
		color: var(--down);
		background: color-mix(in srgb, var(--down) 12%, var(--panel));
		border-color: color-mix(in srgb, var(--down) 45%, var(--border));
	}
	.banner.ok {
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 12%, var(--panel));
		border-color: color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.banner .x {
		padding: 0 0.45rem;
		min-height: 28px;
		background: transparent;
		border: 0;
		color: inherit;
		font-size: 1.1rem;
		cursor: pointer;
	}

	.kpis {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 0.65rem;
	}
	@media (max-width: 44rem) {
		.kpis {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.kpi {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.2rem;
		padding: 0.85rem 1rem;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		text-align: left;
		cursor: pointer;
		transition: border-color var(--in), transform var(--in);
	}
	.kpi:hover {
		border-color: var(--border-strong);
		transform: translateY(-1px);
	}
	.kpi.alert {
		border-color: color-mix(in srgb, var(--gold) 60%, var(--border));
	}
	.kpi-label {
		font-family: var(--font-label);
		font-size: 0.68rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: var(--muted);
	}
	.kpi-val {
		font-size: 1.5rem;
		line-height: 1.1;
		color: var(--text);
		font-variant-numeric: tabular-nums;
	}
	.kpi-meta {
		font-size: 0.76rem;
		color: var(--muted);
	}

	.tabs {
		display: flex;
		gap: 0.4rem;
		overflow-x: auto;
		padding-bottom: 2px;
		border-bottom: 1px solid var(--border);
	}
	.tab {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		padding: 0.55rem 0.95rem;
		border-radius: 10px 10px 0 0;
		border: 1px solid transparent;
		border-bottom: 0;
		background: transparent;
		color: var(--muted);
		font-weight: 600;
		font-size: 0.88rem;
		white-space: nowrap;
		cursor: pointer;
	}
	.history-filters {
		display: flex;
		flex-wrap: wrap;
		gap: 0.6rem;
		align-items: end;
		margin-bottom: 0.8rem;
	}
	.history-filters label {
		display: grid;
		gap: 0.2rem;
		font-size: 0.8rem;
	}
	.history .row-main {
		flex-wrap: wrap;
		min-width: 0;
	}
	.history .summary {
		overflow-wrap: anywhere;
	}
	.topic-tag {
		font-size: 0.7rem;
		padding: 0.1rem 0.45rem;
		border-radius: 999px;
		background: color-mix(in srgb, currentColor 12%, transparent);
	}
	.history pre,
	.state-row pre {
		max-height: 20rem;
		overflow: auto;
		font-size: 0.75rem;
		white-space: pre-wrap;
	}
	.state-row {
		display: block;
	}
	.tab:hover {
		color: var(--text);
		background: color-mix(in srgb, var(--panel) 60%, transparent);
	}
	.tab.active {
		color: var(--text);
		background: var(--panel);
		border-color: var(--border);
	}
	.badge {
		padding: 1px 7px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		background: var(--sunk);
		color: var(--text-2);
	}
	.badge.warn {
		background: color-mix(in srgb, var(--gold) 25%, var(--sunk));
		color: var(--gold);
	}

	.panel-card {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		padding: 1.15rem;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.card-head {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: 0.75rem;
	}
	.card-head h2 {
		margin: 0;
		font-size: 1.02rem;
	}
	.hint {
		margin: 0.2rem 0 0;
		font-size: 0.82rem;
		color: var(--muted);
	}
	.count-pill {
		padding: 0.25rem 0.65rem;
		border-radius: 999px;
		font-size: 0.76rem;
		font-weight: 700;
		background: var(--sunk);
		border: 1px solid var(--border);
		color: var(--text-2);
	}

	.action-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.75rem;
	}
	@media (max-width: 42rem) {
		.action-grid {
			grid-template-columns: 1fr;
		}
	}
	.action-tile {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0.9rem 1rem;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.action-tile strong {
		font-size: 0.92rem;
	}
	.action-tile p {
		margin: 0.25rem 0 0;
		font-size: 0.8rem;
		color: var(--muted);
		line-height: 1.4;
	}
	.action-tile button {
		align-self: flex-start;
	}
	.danger-tile {
		border-color: color-mix(in srgb, var(--down) 35%, var(--border));
	}

	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.search {
		min-width: 13rem;
		padding: 0.45rem 0.75rem;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text);
		font-size: 0.84rem;
	}
	.tag-row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
	}
	.tag-btn {
		padding: 0.32rem 0.7rem;
		min-height: 30px;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--muted);
		font-size: 0.76rem;
		font-weight: 600;
		cursor: pointer;
	}
	.tag-btn.on {
		color: var(--text);
		border-color: color-mix(in srgb, var(--gold) 65%, var(--border-strong));
		background: color-mix(in srgb, var(--gold) 16%, var(--sunk));
	}

	.scenario-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
		gap: 0.65rem;
	}
	.scenario-card {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.3rem;
		padding: 0.85rem 0.95rem;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
		text-align: left;
		cursor: pointer;
		transition: border-color var(--in), transform var(--in);
	}
	.scenario-card:hover {
		border-color: var(--border-strong);
		transform: translateY(-1px);
	}
	.scenario-card.finale {
		border-color: color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.scenario-card strong {
		font-size: 0.9rem;
		color: var(--text);
	}
	.sc-detail {
		font-size: 0.76rem;
		color: var(--muted);
		line-height: 1.35;
	}
	.sc-tag {
		padding: 2px 7px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.64rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		background: var(--panel);
		color: var(--text-2);
		border: 1px solid var(--border);
	}
	.sc-tag[data-group='finale'] {
		color: var(--gold);
		border-color: color-mix(in srgb, var(--gold) 50%, var(--border));
	}
	.sc-tag[data-group='day1'] {
		color: var(--aqua-tint);
		border-color: color-mix(in srgb, var(--aqua) 45%, var(--border));
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.row,
	.console-item {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.65rem;
		padding: 0.75rem 0.9rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.console-item {
		flex-direction: column;
		align-items: stretch;
	}
	.console-top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.65rem;
	}
	.row-main {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.row-actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.4rem;
	}
	.meta-txt {
		font-size: 0.78rem;
		margin-right: 0.35rem;
	}

	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--border-strong);
	}
	.dot.on {
		background: var(--ok);
		box-shadow: 0 0 6px var(--ok);
	}
	.side-tag,
	.game-tag,
	.status-tag {
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		background: var(--panel);
		border: 1px solid var(--border);
		color: var(--text-2);
	}
	.side-tag[data-side='magma'] {
		color: var(--magma-tint);
		border-color: color-mix(in srgb, var(--magma) 45%, var(--border));
	}
	.side-tag[data-side='aqua'] {
		color: var(--aqua-tint);
		border-color: color-mix(in srgb, var(--aqua) 45%, var(--border));
	}
	.status-tag.ok {
		color: var(--ok);
		border-color: color-mix(in srgb, var(--ok) 45%, var(--border));
	}
	.status-tag.danger {
		color: var(--down);
		border-color: color-mix(in srgb, var(--down) 45%, var(--border));
	}

	.snaps {
		border-top: 1px solid var(--border);
		padding-top: 0.55rem;
	}
	.snaps summary {
		font-size: 0.82rem;
		font-weight: 600;
		color: var(--text-2);
		cursor: pointer;
	}
	.snap-list {
		list-style: none;
		margin: 0.55rem 0 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
	}
	.snap-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		padding: 0.45rem 0.65rem;
		border-radius: 8px;
		background: var(--panel);
		font-size: 0.82rem;
	}

	.cart-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(17rem, 1fr));
		gap: 0.75rem;
	}
	.cart-card {
		display: flex;
		align-items: center;
		gap: 0.9rem;
		padding: 0.85rem 1rem;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
		transition: border-color var(--in), transform var(--in);
	}
	.cart-card:hover {
		transform: translateY(-1px);
	}
	.cart-card[data-game='ruby'] {
		border-color: rgb(220 38 38 / 0.4);
	}
	.cart-card[data-game='sapphire'] {
		border-color: rgb(37 99 235 / 0.45);
	}
	.cart-card[data-game='emerald'] {
		border-color: rgb(16 185 129 / 0.42);
	}
	.gba-cart {
		position: relative;
		width: 112px;
		height: 72px;
		flex-shrink: 0;
		display: grid;
		place-items: center;
		filter: drop-shadow(0 5px 10px rgb(0 0 0 / 0.45));
	}
	.gba-cart svg {
		width: 100%;
		height: 100%;
	}
	.cart-mascot {
		position: absolute;
		top: 20px;
		left: 50%;
		transform: translateX(-50%);
		width: 38px;
		height: 38px;
		image-rendering: pixelated;
		filter: drop-shadow(0 2px 3px rgb(0 0 0 / 0.55));
		pointer-events: none;
	}
	.cart-info {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.3rem;
		min-width: 0;
	}
	.game-tag[data-game='ruby'] {
		color: #fca5a5;
		border-color: rgb(220 38 38 / 0.55);
	}
	.game-tag[data-game='sapphire'] {
		color: #93c5fd;
		border-color: rgb(59 130 246 / 0.55);
	}
	.game-tag[data-game='emerald'] {
		color: #6ee7b7;
		border-color: rgb(16 185 129 / 0.55);
	}
	.sha {
		font-size: 0.76rem;
		color: var(--muted);
	}
	.empty {
		margin: 0;
		padding: 1.25rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px dashed var(--border);
		color: var(--muted);
		text-align: center;
		font-size: 0.86rem;
	}

	.btn-primary {
		border-color: color-mix(in srgb, var(--gold) 55%, var(--border-strong));
		color: var(--gold);
	}
	.btn-ok {
		border-color: color-mix(in srgb, var(--ok) 55%, var(--border-strong));
		color: var(--ok);
	}
	.btn-danger {
		border-color: color-mix(in srgb, var(--down) 55%, var(--border-strong));
		color: var(--down);
	}
	.ghost-btn {
		background: transparent;
	}
	.upload-btn {
		cursor: pointer;
	}
	input[type='file'] {
		display: none;
	}
</style>
