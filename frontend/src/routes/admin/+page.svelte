<script lang="ts">
	import '#lib/admin/admin.css';
	import * as brain from '#lib/api.ts';
	import type { AccessRequest, Cartridge, Console, Person, Report as ReportData, SideBalance, Side, WorkerInfo } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { gameName } from '#lib/names.ts';
	import { scenarios, type Scenario } from '#lib/reportScenarios.ts';
	import Report from '#lib/Report.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';
	import PibHistory from '#lib/admin/PibHistory.svelte';
	import ConsoleCard from '#lib/admin/ConsoleCard.svelte';
	import MysteryGift from '#lib/admin/MysteryGift.svelte';
	import TierUp from '#lib/TierUp.svelte';
	import RunTier from '#lib/RunTier.svelte';
	import { ladder, type Grade } from '#lib/tiers.ts';

	type Tab = 'desk' | 'broadcasts' | 'players' | 'history' | 'consoles' | 'cartridges';
	type ScenarioFilter = 'all' | Scenario['group'];
	type PlayerFilter = 'all' | 'online' | 'magma' | 'aqua' | 'muted';
	type ConsoleFilter = 'all' | 'running' | 'crashed';

	let tab = $state<Tab>('desk');
	let scenarioFilter = $state<ScenarioFilter>('all');
	let playerFilter = $state<PlayerFilter>('all');
	let playerQuery = $state('');
	let consoleFilter = $state<ConsoleFilter>('all');

	let requests = $state<AccessRequest[]>([]);
	let carts = $state<Cartridge[]>([]);
	let consoles = $state<Console[]>([]);
	let people = $state<Person[]>([]);
	let workerList = $state<WorkerInfo[]>([]);
	let sides = $state<Record<Side, SideBalance> | null>(null);
	let names = $state<string[]>([]); // species names, National order (the Mystery Gift's Pokémon)
	let watchAll = $state(false);
	let gifting = $state(false);

	let error = $state('');
	let note = $state('');
	let busy = $state(false);
	let uploading = $state(false);
	let previewReport = $state<ReportData | null>(null);
	// Tier-up preview: the real moment with sample numbers (each step's score just past its floor).
	let previewTier = $state<{ from: Grade; to: Grade; score: number } | null>(null);
	let tierSide = $state<Side>('magma');
	let demo = $state({ score: 205, grade: 'D' as Grade });
	const steps = ladder.slice(1).map((t, i) => ({ from: ladder[i].grade, to: t.grade, score: t.at + 4 }));

	const fail = (e: unknown) => {
		error = (e as Error).message || 'Request failed';
		note = '';
	};

	const loadRequests = () => brain.accessRequests().then((r) => (requests = r), fail);
	const loadCarts = () => brain.cartridges().then((c) => (carts = c), fail);
	const loadConsoles = () => brain.consoles().then((c) => (consoles = c), fail);
	const loadPeople = () => brain.people().then((p) => (people = p), fail);
	const loadWorkers = () => brain.workers().then((w) => (workerList = w), fail);
	const loadBalance = () => brain.balance().then((b) => (sides = b), fail);

	async function refreshAll() {
		error = '';
		await Promise.all([loadRequests(), loadCarts(), loadConsoles(), loadPeople(), loadWorkers(), loadBalance()]);
	}

	refreshAll();
	brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});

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
	const awake = $derived(consoles.filter((c) => c.state === 'running').length);
	const playing = $derived(consoles.filter((c) => c.viewers > 0)); // someone at the keys: watchable
	const pct = (v: number) => `${Math.round(v * 100)}%`;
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
			note = verdict === 'approve' ? `Approved ${email}.` : `Denied ${email}.`;
		} catch (e) {
			fail(e);
		}
	}

	// History ("help one player"): the shared component, for the Pib picked here.
	let historyPib = $state<number | null>(null);

	function openHistory(p: Person) {
		historyPib = p.pib;
		tab = 'history';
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
			<p class="sub counts">{onlineCount} online · {awake} Game Boy{awake === 1 ? '' : 's'} awake · {workerList.length} worker{workerList.length === 1 ? '' : 's'}</p>
			<h1>Admin Control Center</h1>
		</div>
		<div class="row-actions">
			<button type="button" onclick={() => ((tab = 'desk'), (watchAll = !watchAll))} aria-pressed={watchAll}>Watch everyone</button>
			<button type="button" class="btn-primary" onclick={() => ((tab = 'desk'), (gifting = !gifting))} aria-pressed={gifting}>Mystery Gift</button>
			<button type="button" class="ghost-btn" onclick={refreshAll}>Refresh all</button>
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
		<button type="button" role="tab" class="tab" class:active={tab === 'desk'} aria-selected={tab === 'desk'} onclick={() => (tab = 'desk')}>Desk</button>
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

	{#if tab === 'desk'}
		{#if gifting}
			<section class="panel-card">
				<div class="card-head">
					<div>
						<h2>Mystery Gift</h2>
						<p class="hint">An item or a Pokémon into their PC. It lands with their next report, as a claimed reward does.</p>
					</div>
				</div>
				<MysteryGift {people} {names} onnote={(m) => (note = m)} onerror={fail} />
			</section>
		{/if}
		{#if watchAll}
			<section class="panel-card">
				<div class="card-head">
					<div>
						<h2>Everyone playing</h2>
						<p class="hint">Read only: what each Pib at the keys sees. Watching never keeps a Game Boy awake.</p>
					</div>
					<span class="count-pill">{playing.length} playing</span>
				</div>
				{#if playing.length === 0}
					<p class="empty">Nobody is playing right now.</p>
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
		{/if}
		<div class="desk">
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
					<p class="hint">A side 15% stronger than the other closes to new Pibs. The handicap is the one in force since the last tick.</p>
				{:else}
					<p class="empty">Loading…</p>
				{/if}
			</section>
			<section class="panel-card">
				<div class="card-head"><h2>Workers</h2><button type="button" class="ghost-btn" onclick={loadWorkers}>Refresh</button></div>
				{#if workerList.length === 0}
					<p class="empty">No worker is linked.</p>
				{:else}
					<ul class="list">
						{#each workerList as w (w.name)}
							{@const load = w.load >= 0 ? Math.min(1, w.load / w.cores) : null}
							<li class="worker">
								<strong>{w.name}</strong>
								<span class="meter" role="img" aria-label={load === null ? 'Load unknown' : `Load ${pct(load)}`}><span style:width={load === null ? '0' : pct(load)}></span></span>
								<span class="muted">{w.consoles} console{w.consoles === 1 ? '' : 's'} · {load === null ? '' : `load ${w.load.toFixed(2)} of `}{w.cores} cores</span>
							</li>
						{/each}
					</ul>
				{/if}
			</section>
			<section class="panel-card">
				<div class="card-head">
					<div>
						<h2>Chat</h2>
						<p class="hint">System messages: the unlocks, firsts and spy targets the server posts.</p>
					</div>
				</div>
				<button type="button" class="btn-danger" onclick={clearSystem}>Clear system messages</button>
			</section>
		</div>
	{:else if tab === 'broadcasts'}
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
					<button
						type="button"
						class="btn-primary"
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
		<section class="panel-card">
			<div class="card-head">
				<div>
					<h2>Tier-up preview</h2>
					<p class="hint">Play a Pib's tier-up moment, or the Your run card's small ones. Changes nothing.</p>
				</div>
				<div class="tag-row" role="group" aria-label="Side">
					{#each ['magma', 'aqua'] as const as sd (sd)}
						<button type="button" class="tag-btn" class:on={tierSide === sd} onclick={() => (tierSide = sd)}>{sd === 'magma' ? 'Magma' : 'Aqua'}</button>
					{/each}
				</div>
			</div>
			<div class="tag-row" role="group" aria-label="Tier-ups">
				{#each steps as st (st.to)}
					<button type="button" class="tag-btn" onclick={() => (previewTier = st)}>{st.from} → {st.to}</button>
				{/each}
			</div>
			<div class="tier-demo">
				<RunTier score={demo.score} grade={demo.grade} title="{tierSide === 'magma' ? 'Magma' : 'Aqua'} {ladder.find((t) => t.grade === demo.grade)?.name}" week={80} />
			</div>
			<div class="tag-row" role="group" aria-label="Small moments">
				<button type="button" class="tag-btn" onclick={() => (demo = { score: Math.min(demo.score + 15, 299), grade: 'D' })}>+15 points, same tier</button>
				<button type="button" class="tag-btn" onclick={() => (demo = { score: 612, grade: 'B' })}>At Champion's floor, no Hall of Fame</button>
				<button type="button" class="tag-btn" onclick={() => (demo = { score: 205, grade: 'D' })}>Reset</button>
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
								<a class="button" href="/admin/pibs/{p.pib}">Manage</a>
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
			<label class="history-filters">
				Pib
				<select bind:value={historyPib} aria-label="Pib">
					<option value={null} disabled>Pick a Pib…</option>
					{#each people as p (p.pib)}
						<option value={p.pib}>@{p.handle} · {p.name}</option>
					{/each}
				</select>
			</label>
		</section>
		<PibHistory pib={historyPib} onerror={fail} />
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
						<ConsoleCard {c} onchange={loadConsoles} onnote={(m) => (note = m)} onerror={fail} />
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
	.counts {
		margin: 0 0 0.2rem;
	}
	.desk {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(18rem, 1fr));
		gap: 1rem;
	}
	.bar,
	.meter {
		display: flex;
		height: 12px;
		border-radius: 6px;
		overflow: hidden;
		background: var(--sunk);
	}
	.bar .magma {
		background: var(--magma);
	}
	.bar .aqua {
		background: var(--aqua);
		margin-left: auto;
	}
	.balance {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.75rem;
		font-size: 0.82rem;
	}
	.side-col {
		display: grid;
		gap: 0.25rem;
		align-content: start;
	}
	.side-col[data-side='magma'] strong {
		color: var(--magma-tint);
	}
	.side-col[data-side='aqua'] strong {
		color: var(--aqua-tint);
	}
	.side-col .status-tag {
		justify-self: start;
	}
	.worker {
		display: grid;
		grid-template-columns: minmax(6rem, auto) 1fr auto;
		align-items: center;
		gap: 0.6rem;
		font-size: 0.84rem;
	}
	.meter {
		height: 8px;
	}
	.meter span {
		background: var(--ok);
	}
	.wall {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(14rem, 1fr));
		gap: 0.75rem;
	}
	.wall-tile {
		display: grid;
		gap: 0.3rem;
		color: var(--text);
		text-decoration: none;
		font-size: 0.82rem;
		font-weight: 600;
	}
</style>
