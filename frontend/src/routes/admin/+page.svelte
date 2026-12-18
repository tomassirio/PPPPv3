<script lang="ts">
	import '#lib/admin/admin.css';
	import * as brain from '#lib/api.ts';
	import type {
		AccessRequest,
		AdminOrigin,
		AdminPlayer,
		AdminPlayerCounts,
		Cartridge,
		Console,
		Person,
		Report as ReportData,
		Side,
		SideBalance,
		WorkerInfo
	} from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { ago } from '#lib/alerts.ts';
	import { gameName } from '#lib/names.ts';
	import { scenarios, type Scenario } from '#lib/reportScenarios.ts';
	import Report from '#lib/Report.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';
	import ConsoleCard from '#lib/admin/ConsoleCard.svelte';
	import MysteryGift from '#lib/admin/MysteryGift.svelte';
	import Pagination from '#lib/admin/Pagination.svelte';
	import TierUp from '#lib/TierUp.svelte';
	import RunTier from '#lib/RunTier.svelte';
	import { ladder, type Grade } from '#lib/tiers.ts';

	type Tab = 'overview' | 'players' | 'consoles' | 'world' | 'dev';
	type ScenarioFilter = 'all' | Scenario['group'];
	type OriginFilter = '' | AdminOrigin;
	type StatusFilter = '' | 'online' | 'magma' | 'aqua' | 'muted';
	type SortKey = 'default' | 'score' | 'points' | 'turf' | 'handle' | 'lastSeen';
	type ConsoleFilter = 'all' | 'running' | 'paused' | 'crashed';

	let tab = $state<Tab>('overview');
	let devTools = $state(false);
	let giftModal = $state(false);

	// Players directory state (server-sorted & server-paginated)
	const playerPageSize = 20;
	let playerQuery = $state('');
	let originFilter = $state<OriginFilter>('');
	let statusFilter = $state<StatusFilter>('');
	let playerSort = $state<SortKey>('default');
	let playerDir = $state<'asc' | 'desc'>('desc');
	let playerPage = $state(1);
	let players = $state<AdminPlayer[]>([]);
	let playersTotal = $state(0);
	let playersTotalPages = $state(1);
	let playerCounts = $state<AdminPlayerCounts>({ all: 0, online: 0, muted: 0, real: 0, bots: 0, dev: 0 });
	let playersLoading = $state(false);
	let openMenuPib = $state<number | null>(null);

	// Consoles state (client-paginated at 15/page)
	const consolePageSize = 15;
	let consoleFilter = $state<ConsoleFilter>('all');
	let consoleQuery = $state('');
	let consolePage = $state(1);

	// Dev preview state
	let scenarioFilter = $state<ScenarioFilter>('all');
	let previewReport = $state<ReportData | null>(null);
	let previewTier = $state<{ from: Grade; to: Grade; score: number } | null>(null);
	let tierSide = $state<Side>('magma');
	let demo = $state({ score: 205, grade: 'D' as Grade });
	const steps = ladder.slice(1).map((t, i) => ({ from: ladder[i].grade, to: t.grade, score: t.at + 4 }));

	let requests = $state<AccessRequest[]>([]);
	let carts = $state<Cartridge[]>([]);
	let consoles = $state<Console[]>([]);
	let people = $state<Person[]>([]);
	let workerList = $state<WorkerInfo[]>([]);
	let sides = $state<Record<Side, SideBalance> | null>(null);
	let names = $state<string[]>([]);

	let error = $state('');
	let note = $state('');
	let busy = $state(false);
	let uploading = $state(false);
	let now = $state(Date.now());

	const fail = (e: unknown) => {
		error = (e as Error).message || 'Request failed';
		note = '';
	};

	const loadMeta = () => brain.adminMeta().then((m) => (devTools = m.devTools), () => {});
	const loadRequests = () => brain.accessRequests().then((r) => (requests = r), fail);
	const loadCarts = () => brain.cartridges().then((c) => (carts = c), fail);
	const loadConsoles = () => brain.consoles().then((c) => (consoles = c), fail);
	const loadPeople = () => brain.people().then((p) => (people = p), () => {});
	const loadWorkers = () => brain.workers().then((w) => (workerList = w), fail);
	const loadBalance = () => brain.balance().then((b) => (sides = b), fail);

	async function loadPlayers(nextPage = playerPage) {
		playersLoading = true;
		playerPage = nextPage;
		try {
			const res = await brain.adminPibs({
				q: playerQuery.trim() || undefined,
				origin: originFilter || undefined,
				filter: statusFilter || undefined,
				sort: playerSort,
				dir: playerDir,
				page: nextPage,
				pageSize: playerPageSize
			});
			players = res.items;
			playersTotal = res.total;
			playerPage = res.page;
			playersTotalPages = res.totalPages;
			playerCounts = res.counts;
		} catch (e) {
			fail(e);
		} finally {
			playersLoading = false;
		}
	}

	async function refreshAll() {
		error = '';
		now = Date.now();
		await Promise.all([loadMeta(), loadRequests(), loadCarts(), loadConsoles(), loadPlayers(playerPage), loadPeople(), loadWorkers(), loadBalance()]);
	}

	refreshAll();
	brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});

	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	function onPlayerSearch() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => loadPlayers(1), 180);
	}

	function setOrigin(o: OriginFilter) {
		originFilter = o;
		loadPlayers(1);
	}

	function setStatus(s: StatusFilter) {
		statusFilter = s;
		loadPlayers(1);
	}

	function toggleSort(col: SortKey) {
		if (playerSort === col) {
			playerDir = playerDir === 'desc' ? 'asc' : 'desc';
		} else {
			playerSort = col;
			playerDir = col === 'handle' ? 'asc' : 'desc';
		}
		loadPlayers(1);
	}

	const filteredScenarios = $derived(
		scenarioFilter === 'all' ? scenarios : scenarios.filter((s) => s.group === scenarioFilter)
	);

	const filteredConsoles = $derived.by(() => {
		const q = consoleQuery.trim().toLowerCase();
		return consoles.filter((c) => {
			if (consoleFilter === 'running' && c.state !== 'running') return false;
			if (consoleFilter === 'paused' && c.state !== 'paused') return false;
			if (consoleFilter === 'crashed' && c.crashes === 0) return false;
			if (q) {
				const hay = `${c.name ?? ''} ${c.worker ?? ''} ${c.game} ${c.pibId}`.toLowerCase();
				if (!hay.includes(q)) return false;
			}
			return true;
		});
	});

	const consoleTotalPages = $derived(Math.max(1, Math.ceil(filteredConsoles.length / consolePageSize)));
	const safeConsolePage = $derived(Math.min(consolePage, consoleTotalPages));
	const pagedConsoles = $derived(
		filteredConsoles.slice((safeConsolePage - 1) * consolePageSize, safeConsolePage * consolePageSize)
	);

	const awake = $derived(consoles.filter((c) => c.state === 'running').length);
	const playing = $derived(consoles.filter((c) => c.viewers > 0));
	const crashedCount = $derived(consoles.filter((c) => c.crashes > 0).length);
	const pct = (v: number) => `${Math.round(v * 100)}%`;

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

	async function mute(p: AdminPlayer, length: '10m' | '1h' | '24h' | '0') {
		openMenuPib = null;
		error = '';
		try {
			await brain.mutePib(p.pib, length);
			await loadPlayers(playerPage);
			note = length === '0' ? `Unmuted @${p.handle}.` : `Muted @${p.handle} for ${length}.`;
		} catch (e) {
			fail(e);
		}
	}

	async function resetCD(p: AdminPlayer) {
		openMenuPib = null;
		await runAction(`Cleared invasion cooldown for @${p.handle}`, () => brain.resetInvasionCooldown(p.pib));
	}

	async function clearSystem() {
		if (!(await ask({ title: 'Clear system messages?', body: 'Every line the server posted in chat (unlocks, firsts, spy targets) goes, for everyone.', ok: 'Clear', danger: true }))) return;
		error = '';
		try {
			const r = await brain.clearSystemLines();
			note = `Cleared ${r.cleared} system message${r.cleared === 1 ? '' : 's'}.`;
		} catch (e) {
			fail(e);
		}
	}

	async function decide(email: string, verdict: 'approve' | 'deny') {
		error = '';
		try {
			await brain.decideAccess(email, verdict);
			requests = requests.filter((r) => r.email !== email);
			if (verdict === 'approve') loadPlayers(playerPage);
			note = verdict === 'approve' ? `Approved ${email}.` : `Denied ${email}.`;
		} catch (e) {
			fail(e);
		}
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

	function onWindowClick(e: MouseEvent) {
		if (openMenuPib !== null && !(e.target as HTMLElement)?.closest('.row-menu')) {
			openMenuPib = null;
		}
	}

	function onKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			giftModal = false;
			openMenuPib = null;
		}
	}
</script>

<svelte:window onclick={onWindowClick} onkeydown={onKeydown} />

<main class="admin">
	<header class="top">
		<div>
			<p class="sub counts">
				{playerCounts.online} online · {awake} Game Boy{awake === 1 ? '' : 's'} awake · {workerList.length} worker{workerList.length === 1 ? '' : 's'}
			</p>
			<h1>Admin Control Center</h1>
		</div>
		<div class="row-actions">
			<button type="button" class="btn-primary" onclick={() => (giftModal = true)}>Mystery Gift</button>
			<button type="button" class="ghost-btn" onclick={refreshAll}>Refresh</button>
		</div>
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

	<div class="tabs" role="tablist" aria-label="Admin sections">
		<button type="button" role="tab" class="tab" class:active={tab === 'overview'} aria-selected={tab === 'overview'} onclick={() => (tab = 'overview')}>
			Overview
		</button>
		<button type="button" role="tab" class="tab" class:active={tab === 'players'} aria-selected={tab === 'players'} onclick={() => (tab = 'players')}>
			Players
			{#if requests.length > 0}
				<span class="badge warn" title="Pending access requests">{requests.length}</span>
			{:else}
				<span class="badge">{playerCounts.all}</span>
			{/if}
		</button>
		<button type="button" role="tab" class="tab" class:active={tab === 'consoles'} aria-selected={tab === 'consoles'} onclick={() => (tab = 'consoles')}>
			Consoles
			<span class="badge" class:danger={crashedCount > 0}>{consoles.length}</span>
		</button>
		<button type="button" role="tab" class="tab" class:active={tab === 'world'} aria-selected={tab === 'world'} onclick={() => (tab = 'world')}>
			Seasons &amp; World
		</button>
		{#if devTools}
			<button type="button" role="tab" class="tab" class:active={tab === 'dev'} aria-selected={tab === 'dev'} onclick={() => (tab = 'dev')}>
				Dev &amp; Previews
			</button>
		{/if}
	</div>

	{#if tab === 'overview'}
		{#if requests.length > 0 || crashedCount > 0}
			<div class="alert-stack">
				{#if requests.length > 0}
					<div class="ops-alert warn">
						<div>
							<strong>{requests.length} pending access request{requests.length === 1 ? '' : 's'}</strong>
							<span class="muted">New trainers are waiting to be approved or denied.</span>
						</div>
						<button type="button" class="btn-primary" onclick={() => (tab = 'players')}>Review queue</button>
					</div>
				{/if}
				{#if crashedCount > 0}
					<div class="ops-alert danger">
						<div>
							<strong>{crashedCount} console{crashedCount === 1 ? '' : 's'} crashed recently</strong>
							<span class="muted">Inspect worker logs, restart, or restore a save snapshot.</span>
						</div>
						<button
							type="button"
							class="btn-danger"
							onclick={() => {
								consoleFilter = 'crashed';
								consolePage = 1;
								tab = 'consoles';
							}}
						>
							Inspect crashed
						</button>
					</div>
				{/if}
			</div>
		{/if}

		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Live Playing Wall</h2>
					<p class="hint">Read-only view of everyone currently at the keys. Watching never keeps a Game Boy awake.</p>
				</div>
				<span class="count-pill">{playing.length} playing</span>
			</div>
			{#if playing.length === 0}
				<p class="empty compact">Nobody is actively playing right now.</p>
			{:else}
				<div class="wall">
					{#each playing as c (c.pibId)}
						<a class="wall-tile" href="/admin/pibs/{c.pibId}">
							<WatchScreen pib={c.pibId} online lastSeen={null} now={0} />
							<span>{c.name || `Pib ${c.pibId}`}</span>
						</a>
					{/each}
				</div>
			{/if}
		</section>

		<div class="overview-grid">
			<section class="panel-card">
				<div class="card-head"><h2>Team balance</h2></div>
				{#if sides}
					{@const m = sides.magma}
					{@const a = sides.aqua}
					<div class="bar" role="img" aria-label="Map share: Magma {pct(m.share)}, Aqua {pct(a.share)}">
						<span class="magma" style:width={pct(m.share)}></span><span class="aqua" style:width={pct(a.share)}></span>
					</div>
					<div class="balance">
						{#each [['magma', m], ['aqua', a]] as const as [side, b] (side)}
							<div class="side-col" data-side={side}>
								<strong>{side === 'magma' ? 'Magma' : 'Aqua'}</strong>
								<span>{b.pibs} Pib{b.pibs === 1 ? '' : 's'} · {b.online} online · {b.playing} playing</span>
								<span>{pct(b.share)} of the map · {b.held} zone{b.held === 1 ? '' : 's'}</span>
								<span>Strength {Math.round(b.strength)} · handicap ×{b.handicap.toFixed(2)}</span>
								<span class="status-tag" class:ok={b.open} class:danger={!b.open}>{b.open ? 'Open to new Pibs' : 'Closed to new Pibs'}</span>
							</div>
						{/each}
					</div>
					<p class="hint">A side 15% stronger than the other closes to new Pibs. Handicap is fixed from the last tick.</p>
				{:else}
					<p class="empty compact">Loading…</p>
				{/if}
			</section>

			<section class="panel-card">
				<div class="card-head">
					<h2>Workers</h2>
					<button type="button" class="ghost-btn" onclick={loadWorkers}>Refresh</button>
				</div>
				{#if workerList.length === 0}
					<p class="empty compact">No worker is linked.</p>
				{:else}
					<ul class="list">
						{#each workerList as w (w.name)}
							{@const load = w.load >= 0 ? Math.min(1, w.load / w.cores) : null}
							<li class="worker-row">
								<div class="worker-top">
									<strong>{w.name}</strong>
									<span class="muted">{w.consoles} console{w.consoles === 1 ? '' : 's'} · {w.cores} cores</span>
								</div>
								{#if load !== null}
									<div class="worker-load">
										<span class="meter" role="img" aria-label="Load {pct(load)}"><span style:width={pct(load)}></span></span>
										<span class="muted mono">load {w.load.toFixed(2)}</span>
									</div>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</section>
		</div>
	{:else if tab === 'players'}
		{#if requests.length > 0}
			<section class="panel-card queue-card">
				<div class="card-head">
					<div>
						<h2>Access Requests</h2>
						<p class="hint">Approve or deny new trainers waiting to join the server.</p>
					</div>
					<span class="count-pill warn">{requests.length} pending</span>
				</div>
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
			</section>
		{/if}

		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Players Directory</h2>
					<p class="hint">
						Default sort: online first, then Trainer Score &amp; Points.
						{#if requests.length === 0}No pending access requests.{/if}
					</p>
				</div>
				<input
					type="search"
					class="search"
					placeholder="Search @handle, name, or email…"
					aria-label="Search players"
					bind:value={playerQuery}
					oninput={onPlayerSearch}
				/>
			</div>

			<div class="filter-bars">
				<div class="tag-row" role="group" aria-label="Filter by account type">
					{#each [
						{ id: '', label: `All (${playerCounts.all})` },
						{ id: 'google', label: `Real (${playerCounts.real})` },
						{ id: 'seed', label: `Bots (${playerCounts.bots})` },
						{ id: 'dev', label: `Dev (${playerCounts.dev})` }
					] as f (f.id)}
						<button type="button" class="tag-btn" class:on={originFilter === f.id} onclick={() => setOrigin(f.id as OriginFilter)}>
							{f.label}
						</button>
					{/each}
				</div>
				<div class="tag-row" role="group" aria-label="Filter by status">
					{#each [
						{ id: '', label: 'Any status' },
						{ id: 'online', label: `Online (${playerCounts.online})` },
						{ id: 'magma', label: 'Magma' },
						{ id: 'aqua', label: 'Aqua' },
						{ id: 'muted', label: `Muted (${playerCounts.muted})` }
					] as f (f.id)}
						<button type="button" class="tag-btn" class:on={statusFilter === f.id} onclick={() => setStatus(f.id as StatusFilter)}>
							{f.label}
						</button>
					{/each}
				</div>
			</div>

			{#if playersLoading && players.length === 0}
				<p class="empty">Loading players…</p>
			{:else if players.length === 0}
				<p class="empty">No players match the current filters.</p>
			{:else}
				<div class="table-wrap">
					<table class="admin-table">
						<thead>
							<tr>
								<th>
									<button type="button" class="sort-th" class:active={playerSort === 'handle'} onclick={() => toggleSort('handle')}>
										Player {#if playerSort === 'handle'}<span>{playerDir === 'asc' ? '↑' : '↓'}</span>{/if}
									</button>
								</th>
								<th>Side &amp; Game</th>
								<th class="num">
									<button
										type="button"
										class="sort-th"
										class:active={playerSort === 'default' || playerSort === 'score'}
										onclick={() => toggleSort(playerSort === 'default' ? 'default' : 'score')}
									>
										Score / Points {#if playerSort === 'default' || playerSort === 'score'}<span>{playerDir === 'asc' ? '↑' : '↓'}</span>{/if}
									</button>
								</th>
								<th class="num">
									<button type="button" class="sort-th" class:active={playerSort === 'turf'} onclick={() => toggleSort('turf')}>
										Turf {#if playerSort === 'turf'}<span>{playerDir === 'asc' ? '↑' : '↓'}</span>{/if}
									</button>
								</th>
								<th>
									<button type="button" class="sort-th" class:active={playerSort === 'lastSeen'} onclick={() => toggleSort('lastSeen')}>
										Last Seen {#if playerSort === 'lastSeen'}<span>{playerDir === 'asc' ? '↑' : '↓'}</span>{/if}
									</button>
								</th>
								<th class="actions-col">Actions</th>
							</tr>
						</thead>
						<tbody>
							{#each players as p (p.pib)}
								<tr>
									<td>
										<div class="player-cell">
											<span class="dot" class:on={p.online} title={p.online ? 'Online' : 'Offline'}></span>
											<div class="player-ident">
												<div class="player-top">
													<a class="player-link" href="/admin/pibs/{p.pib}"><strong>@{p.handle}</strong></a>
													{#if p.origin === 'seed'}<span class="origin-tag bot">BOT</span>{/if}
													{#if p.origin === 'dev'}<span class="origin-tag dev">DEV</span>{/if}
													{#if p.role === 'admin'}<span class="origin-tag admin-role">ADMIN</span>{/if}
													{#if p.mutedUntil}<span class="status-tag danger" title="Muted until {new Date(p.mutedUntil).toLocaleString()}">Muted</span>{/if}
												</div>
												<span class="muted sub-line">{p.name}</span>
											</div>
										</div>
									</td>
									<td>
										<div class="side-cell">
											{#if p.side}
												<span class="side-tag" data-side={p.side}>{p.side === 'magma' ? 'Magma' : 'Aqua'}</span>
											{:else}
												<span class="muted">No run</span>
											{/if}
											{#if p.game}
												<span class="game-tag" data-game={p.game}>{gameName[p.game] ?? p.game}</span>
											{/if}
										</div>
									</td>
									<td class="num">
										<div class="score-cell">
											<strong>
												{#if p.grade}<span class="grade-pill">{p.grade}</span>{/if}
												{p.score}
											</strong>
											<span class="muted sub-line">{p.points.toLocaleString()} pts · {p.badges}b</span>
										</div>
									</td>
									<td class="num mono">{Math.round(p.turf)}</td>
									<td>
										{#if p.online}
											<span class="status-tag ok">Online</span>
										{:else if p.lastSeenAt}
											{@const seen = ago(p.lastSeenAt, now)}
											<span class="muted" title={new Date(p.lastSeenAt).toLocaleString()}>{seen === 'now' ? 'just now' : `${seen} ago`}</span>
										{:else}
											<span class="muted">—</span>
										{/if}
									</td>
									<td class="actions-col">
										<div class="row-actions end">
											<a class="button" href="/admin/pibs/{p.pib}">Manage</a>
											<div class="row-menu">
												<button
													type="button"
													class="menu-trigger"
													aria-label="More actions for @{p.handle}"
													aria-expanded={openMenuPib === p.pib}
													onclick={() => (openMenuPib = openMenuPib === p.pib ? null : p.pib)}
												>
													⋯
												</button>
												{#if openMenuPib === p.pib}
													<div class="menu-pop" role="menu">
														<button type="button" role="menuitem" disabled={busy} onclick={() => resetCD(p)}>Reset invasion CD</button>
														{#if p.mutedUntil}
															<button type="button" role="menuitem" class="ok" onclick={() => mute(p, '0')}>Unmute chat</button>
														{:else}
															<button type="button" role="menuitem" onclick={() => mute(p, '10m')}>Mute 10m</button>
															<button type="button" role="menuitem" onclick={() => mute(p, '1h')}>Mute 1h</button>
															<button type="button" role="menuitem" class="danger" onclick={() => mute(p, '24h')}>Mute 24h</button>
														{/if}
													</div>
												{/if}
											</div>
										</div>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				<Pagination page={playerPage} totalPages={playersTotalPages} total={playersTotal} pageSize={playerPageSize} onchange={(p) => loadPlayers(p)} />
			{/if}
		</section>
	{:else if tab === 'consoles'}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Running Consoles &amp; Save Snapshots</h2>
					<p class="hint">
						Active mGBA instances. Auto-saves run every 5 min while actively playing (GFS tiered retention: 6 recent, 12 hourly, 7 daily, 5 pinned).
						For parked/offline players, open their <strong>Manage → Game Boy</strong> tab.
					</p>
				</div>
				<div class="toolbar">
					<input
						type="search"
						class="search"
						placeholder="Filter player, game, worker…"
						aria-label="Filter consoles"
						bind:value={consoleQuery}
						oninput={() => (consolePage = 1)}
					/>
					<div class="tag-row" role="group" aria-label="Filter consoles">
						{#each [
							{ id: 'all', label: 'All' },
							{ id: 'running', label: 'Running' },
							{ id: 'paused', label: 'Paused' },
							{ id: 'crashed', label: 'Crashed' }
						] as f (f.id)}
							<button
								type="button"
								class="tag-btn"
								class:on={consoleFilter === f.id}
								onclick={() => {
									consoleFilter = f.id as ConsoleFilter;
									consolePage = 1;
								}}
							>
								{f.label}
							</button>
						{/each}
					</div>
					<button type="button" class="ghost-btn" onclick={loadConsoles}>Refresh</button>
				</div>
			</div>

			{#if pagedConsoles.length === 0}
				<p class="empty">{consoles.length === 0 ? 'No consoles awake right now.' : 'No consoles match this filter.'}</p>
			{:else}
				<ul class="list">
					{#each pagedConsoles as c (c.pibId)}
						<ConsoleCard {c} onchange={loadConsoles} onnote={(m) => (note = m)} onerror={fail} />
					{/each}
				</ul>
				<Pagination
					page={safeConsolePage}
					totalPages={consoleTotalPages}
					total={filteredConsoles.length}
					pageSize={consolePageSize}
					onchange={(p) => (consolePage = p)}
				/>
			{/if}
		</section>
	{:else if tab === 'world'}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Live Controls</h2>
					<p class="hint">Safe live-ops actions for today's report and PvP invasion cooldowns.</p>
				</div>
			</div>
			<div class="action-grid">
				<div class="action-tile">
					<div>
						<strong>Play Live Report</strong>
						<p>Opens Cinder &amp; Reef's broadcast for the current live tick in preview mode.</p>
					</div>
					<button type="button" disabled={busy} onclick={openLiveReport}>Open live report</button>
				</div>

				<div class="action-tile">
					<div>
						<strong>Reset Invasion Cooldowns</strong>
						<p>Clears the 1-hour live PvP invasion cooldown for all players immediately.</p>
					</div>
					<button
						type="button"
						disabled={busy}
						onclick={async () => {
							if (await ask({ title: 'Reset all invasion cooldowns?', body: 'Clears the 1-hour live PvP invasion cooldown for every player immediately.', ok: 'Reset cooldowns', danger: true })) {
								runAction('Invasion cooldowns reset', () => brain.resetInvasionCooldown());
							}
						}}
					>
						Reset all cooldowns
					</button>
				</div>
			</div>
		</section>

		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Cartridges (.gba)</h2>
					<p class="hint">Uploaded GBA ROMs available for trainer consoles ({carts.length} uploaded).</p>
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
									<path
										d="M8 6 H112 Q116 6 116 10 V14 H112 V68 Q112 72 108 72 H12 Q8 72 8 68 V14 H4 V10 Q4 6 8 6 Z"
										fill="url(#shell-{c.id})"
										stroke="#0b0d12"
										stroke-width="2.5"
									/>
									<rect x="20" y="14" width="80" height="46" rx="4" fill="#090d14" opacity="0.22" />
									<circle cx="90" cy="24" r="6" fill="#e2e8f0" opacity="0.22" />
									<rect x="24" y="9" width="72" height="8" rx="4" fill="#000" opacity="0.22" />
									<rect x="26" y="10" width="68" height="2" rx="1" fill="#fff" opacity="0.32" />
									<rect x="9" y="18" width="4" height="42" rx="1.5" fill="#000" opacity="0.18" />
									<rect x="107" y="18" width="4" height="42" rx="1.5" fill="#000" opacity="0.18" />
									<rect x="18" y="20" width="84" height="42" rx="4" fill="url(#foil-{c.id})" stroke="#ffffff66" stroke-width="1.2" />
									<path d="M22 20 L48 20 L30 62 L18 62 Z" fill="#ffffff" opacity="0.18" />
									<polygon points="60,69 54,64 66,64" fill="#000" opacity="0.32" />
								</svg>
								<img class="cart-mascot" src={brain.reportSprite(theme.mascot)} alt="" width="42" height="42" />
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

		<section class="panel-card danger-zone">
			<div class="card-head">
				<div>
					<h2>Danger Zone</h2>
					<p class="hint">High-impact actions that mutate live seasons, ticks, or server-wide chat for all players.</p>
				</div>
			</div>
			<div class="action-grid">
				<div class="action-tile danger-tile">
					<div>
						<strong>Advance +1 Tick</strong>
						<p>Tallies zones and moves the live season forward by one daily tick immediately for everyone.</p>
					</div>
					<button
						type="button"
						class="btn-danger"
						disabled={busy}
						onclick={async () => {
							if (await ask({ title: 'Advance +1 tick?', body: 'Tallies zones and moves the live season forward by one daily tick immediately for all players.', ok: 'Advance tick', danger: true })) {
								runAction('Advanced +1 tick', brain.advanceTick);
							}
						}}
					>
						Advance tick
					</button>
				</div>

				<div class="action-tile danger-tile">
					<div>
						<strong>Clear System Messages</strong>
						<p>Removes every server-posted system line in chat (unlocks, server firsts, spy targets) for everyone.</p>
					</div>
					<button type="button" class="btn-danger" disabled={busy} onclick={clearSystem}>Clear system messages</button>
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
	{:else if tab === 'dev' && devTools}
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Dev Helpers</h2>
					<p class="hint">Visible only when <code>PPPP_DEV_TOOLS=true</code>.</p>
				</div>
			</div>
			<div class="action-grid">
				<div class="action-tile">
					<div>
						<strong>Reset My Claim</strong>
						<p>Forgets your claim for the latest tick so the daily report pops up again normally.</p>
					</div>
					<button type="button" disabled={busy} onclick={() => runAction('Report claim reset', brain.resetReport)}>
						Reset claim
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

		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Tier-up preview</h2>
					<p class="hint">Play a Pib's tier-up moment, or the Your run card's small ones. Changes nothing.</p>
				</div>
				<div class="tag-row" role="group" aria-label="Side">
					{#each ['magma', 'aqua'] as const as sd (sd)}
						<button type="button" class="tag-btn" class:on={tierSide === sd} onclick={() => (tierSide = sd)}>
							{sd === 'magma' ? 'Magma' : 'Aqua'}
						</button>
					{/each}
				</div>
			</div>
			<div class="tag-row" role="group" aria-label="Tier-ups">
				{#each steps as st (st.to)}
					<button type="button" class="tag-btn" onclick={() => (previewTier = st)}>{st.from} → {st.to}</button>
				{/each}
			</div>
			<div class="tier-demo">
				<RunTier
					score={demo.score}
					grade={demo.grade}
					title="{tierSide === 'magma' ? 'Magma' : 'Aqua'} {ladder.find((t) => t.grade === demo.grade)?.name}"
					week={80}
				/>
			</div>
			<div class="tag-row" role="group" aria-label="Small moments">
				<button type="button" class="tag-btn" onclick={() => (demo = { score: Math.min(demo.score + 15, 299), grade: 'D' })}>+15 points, same tier</button>
				<button type="button" class="tag-btn" onclick={() => (demo = { score: 612, grade: 'B' })}>At Champion's floor, no Hall of Fame</button>
				<button type="button" class="tag-btn" onclick={() => (demo = { score: 205, grade: 'D' })}>Reset</button>
			</div>
		</section>
	{/if}
</main>

{#if giftModal}
	<div class="modal-backdrop" role="presentation" onclick={(e) => e.target === e.currentTarget && (giftModal = false)}>
		<div class="modal-card admin" role="dialog" aria-modal="true" aria-labelledby="gift-modal-title">
			<div class="card-head">
				<div>
					<h2 id="gift-modal-title">Mystery Gift</h2>
					<p class="hint">Deliver an item or Pokémon into a player's PC (or everyone with a run). It lands on their next report.</p>
				</div>
				<button type="button" class="ghost-btn" aria-label="Close modal" onclick={() => (giftModal = false)}>×</button>
			</div>
			<MysteryGift
				{people}
				{names}
				onnote={(m) => {
					note = m;
					giftModal = false;
				}}
				onerror={fail}
			/>
		</div>
	</div>
{/if}

{#if previewTier}
	<TierUp from={previewTier.from} to={previewTier.to} score={previewTier.score} side={tierSide} onclose={() => (previewTier = null)} />
{/if}
{#if previewReport}
	<Report report={previewReport} demo onclose={() => (previewReport = null)} />
{/if}

<style>
	.tier-demo {
		max-width: 460px;
		margin: 14px 0;
		padding: 18px 20px;
		display: flex;
		flex-direction: column;
		gap: 12px;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
</style>
