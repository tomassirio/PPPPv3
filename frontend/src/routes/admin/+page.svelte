<script lang="ts">
	// The admin screen: Players (find one, open them), Live (who plays now, crashes, servers) and World
	// (what changes the game for everyone). One screen each, phones too: lists page, nothing scrolls.
	import '#lib/admin/admin.css';
	import { onMount } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { AccessRequest, AdminOrigin, AdminPlayer, AdminPlayersQuery, Cartridge, Console, Report as ReportData, Side, SideBalance, WorkerInfo } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { ago } from '#lib/alerts.ts';
	import { cut } from '#lib/nds.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import Report from '#lib/Report.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';
	import FitList from '#lib/admin/FitList.svelte';
	import MysteryGift from '#lib/admin/MysteryGift.svelte';
	import Previews from '#lib/admin/Previews.svelte';
	import Sheet from '#lib/admin/Sheet.svelte';

	type Tab = 'players' | 'live' | 'world';
	const tabs: { id: Tab; name: string }[] = [
		{ id: 'players', name: 'Players' },
		{ id: 'live', name: 'Live' },
		{ id: 'world', name: 'World' }
	];
	let tab = $state<Tab>('players');
	let liveView = $state<'playing' | 'crashed' | 'servers'>('playing');
	let worldView = $state<'season' | 'cartridges' | 'chat' | 'balance' | 'previews'>('season');

	let said = $state<{ text: string; bad: boolean } | null>(null);
	let quiet: ReturnType<typeof setTimeout> | undefined;
	function say(text: string, bad = false) {
		said = { text, bad };
		clearTimeout(quiet);
		if (!bad) quiet = setTimeout(() => (said = null), 5000);
	}
	const fail = (e: unknown) => say((e as Error).message || 'That did not work.', true);
	let busy = $state(false);
	async function act(done: string, fn: () => Promise<unknown>) {
		busy = true;
		try {
			await fn();
			say(done);
		} catch (e) {
			fail(e);
		} finally {
			busy = false;
		}
	}

	// Players: the brain searches, sorts and pages.
	type Show = '' | 'online' | 'magma' | 'aqua' | 'muted' | 'alpha' | AdminOrigin;
	let q = $state('');
	let show = $state<Show>('');
	let sort = $state<NonNullable<AdminPlayersQuery['sort']>>('default');
	let players = $state<AdminPlayer[]>([]);
	let total = $state(0);
	let page = $state(1);
	let loaded = $state(false);
	let size = 0;
	let asked = 0;
	async function loadPlayers(p = page, n = size) {
		size = n;
		page = p;
		if (!n) return; // the list has no size yet: it asks once it has
		const mine = ++asked;
		const origin = show === 'google' || show === 'dev' || show === 'seed' ? show : undefined;
		try {
			const r = await brain.adminPibs({ q: q.trim(), origin, filter: origin ? '' : (show as Exclude<Show, AdminOrigin>), sort, page: p, pageSize: n });
			if (mine !== asked) return; // a newer question is out
			[players, total, page] = [r.items, r.total, r.page];
		} catch (e) {
			fail(e);
		}
		loaded = true;
	}
	let typing: ReturnType<typeof setTimeout> | undefined;
	function search() {
		clearTimeout(typing);
		typing = setTimeout(() => loadPlayers(1), 180);
	}

	let gateClosed = $state(false);
	let requests = $state<AccessRequest[]>([]);
	let nth = $state(0);
	const request = $derived(requests[Math.min(nth, requests.length - 1)]);
	const loadRequests = () => brain.accessRequests().then((r) => (requests = r), fail);
	const decide = (r: AccessRequest, verdict: 'approve' | 'deny') =>
		act(`${r.name} is ${verdict === 'approve' ? (gateClosed ? 'in (alpha)' : 'in') : 'refused'}.`, async () => {
			if (verdict === 'approve' && gateClosed) {
				await brain.decideAccess(r.email, 'approve');
				await brain.invitePib(r.email, true);
			} else {
				await brain.decideAccess(r.email, verdict);
			}
			requests = requests.filter((x) => x.email !== r.email);
			if (verdict === 'approve') loadPlayers();
		});

	let inviting = $state(false);
	let inviteEmail = $state('');
	let inviteAlpha = $state(true);
	async function sendInvite(e: Event) {
		e.preventDefault();
		const email = inviteEmail.trim();
		if (!email) return;
		await act(`${email} is ${inviteAlpha ? 'in (alpha)' : 'invited'}.`, async () => {
			await brain.invitePib(email, inviteAlpha);
			inviteEmail = '';
			inviting = false;
			loadPlayers();
			loadRequests();
		});
	}

	let consoles = $state<Console[]>([]);
	let servers = $state<WorkerInfo[]>([]);
	let carts = $state<Cartridge[]>([]);
	let sides = $state<Record<Side, SideBalance> | null>(null);
	let devTools = $state(false);
	let names = $state<string[]>([]);
	let now = $state(Date.now());
	const playing = $derived(consoles.filter((c) => c.viewers > 0));
	const crashed = $derived(consoles.filter((c) => c.crashes > 0));
	const pct = (v: number) => `${Math.round(v * 100)}%`;
	const who = (c: Console) => c.name || `Pib ${c.pibId}`;

	const loadLive = () => {
		now = Date.now();
		brain.consoles().then((c) => (consoles = c), fail);
		brain.workers().then((w) => (servers = w), fail);
	};
	onMount(() => {
		loadRequests();
		loadLive();
		brain.cartridges().then((c) => (carts = c), fail);
		brain.balance().then((b) => (sides = b), fail);
		brain.adminMeta().then((m) => (devTools = m.devTools), () => {});
		brain.gate().then((g) => (gateClosed = g.closed), () => {});
		brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});
		const poll = setInterval(loadLive, 15_000);
		return () => (clearInterval(poll), clearTimeout(quiet), clearTimeout(typing));
	});
	function refresh() {
		loadRequests();
		loadLive();
		loadPlayers();
		brain.balance().then((b) => (sides = b), fail);
	}

	let gifting = $state(false);
	let report = $state<ReportData | null>(null);
	async function sure(title: string, body: string, ok: string, done: string, fn: () => Promise<unknown>) {
		if (await ask({ title, body, ok, danger: true })) act(done, fn);
	}

	async function upload(e: Event & { currentTarget: HTMLInputElement }) {
		const input = e.currentTarget;
		const files = [...(input.files ?? [])];
		await act(`Added ${files.length} cartridge${files.length === 1 ? '' : 's'}.`, async () => {
			for (const f of files) {
				const nds = /\.nds$/i.test(f.name);
				const part = nds ? await cut(f) : f;
				if (!part) throw new Error(`${f.name} is not HeartGold or SoulSilver.`);
				await brain.uploadCartridge(nds ? new File([part], 'followers.narc') : f);
			}
			carts = await brain.cartridges();
		});
		input.value = '';
	}
</script>

<main class="admin">
	<div class="top-bar">
	<header class="head">
		<h1>Admin</h1>
		<span class="grow"></span>
		<button type="button" class="primary" onclick={() => (inviting = true)}>Invite</button>
		<button type="button" onclick={() => (gifting = true)}>Gift to everyone</button>
		<button type="button" onclick={refresh}>Refresh</button>
	</header>

	<div role="tablist" aria-label="Admin">
		{#each tabs as t (t.id)}
			<button type="button" role="tab" aria-selected={tab === t.id} onclick={() => (tab = t.id)}>
				{t.name}
				{#if t.id === 'players' && requests.length}<span class="tag bad">{requests.length}</span>{/if}
				{#if t.id === 'live' && crashed.length}<span class="tag bad">{crashed.length}</span>{/if}
			</button>
		{/each}
	</div>
	</div>

	<section class="panel">
		{#if tab === 'players'}
			{#if request}
				<div class="request">
					<span class="grow"><b>{request.name} asks to join</b><small>{request.email}</small></span>
					{#if requests.length > 1}<button type="button" aria-label="Next request" onclick={() => (nth = (nth + 1) % requests.length)}>1 of {requests.length}</button>{/if}
					<button type="button" class="primary" disabled={busy} onclick={() => decide(request, 'approve')}>Let in</button>
					<button type="button" class="danger" disabled={busy} onclick={() => decide(request, 'deny')}>Refuse</button>
				</div>
			{/if}
			<div class="find">
				<input type="search" placeholder="Name, @handle or email" aria-label="Find a player" bind:value={q} oninput={search} />
				<select aria-label="Show" bind:value={show} onchange={() => loadPlayers(1)}>
					<option value="">Everyone</option>
					<option value="online">Online</option>
					<option value="alpha">Alpha access</option>
					<option value="muted">Muted</option>
					<option value="magma">Magma</option>
					<option value="aqua">Aqua</option>
					<option value="google">Real players</option>
					<option value="seed">Bots</option>
					<option value="dev">Dev accounts</option>
				</select>
				<select aria-label="Sort" bind:value={sort} onchange={() => loadPlayers(1)}>
					<option value="default">Online first</option>
					<option value="lastSeen">Last seen</option>
					<option value="score">Trainer Score</option>
					<option value="turf">Turf</option>
					<option value="handle">Name</option>
				</select>
			</div>
			<FitList items={players} {total} bind:page rowH={60} onpage={loadPlayers} empty={loaded ? 'Nobody matches.' : 'Loading…'}>
				{#snippet row(p)}
					<a class="admin-row" href="/admin/pibs/{p.pib}">
						<span class="dot" class:on={p.online}></span>
						<span class="grow"><b>@{p.handle}</b><small>{p.name}{p.origin === 'seed' ? ' · Bot' : p.origin === 'dev' ? ' · Dev' : ''}{p.role === 'admin' ? ' · Admin' : ''}</small></span>
						{#if p.earlyAccess && p.role !== 'admin'}<span class="tag ok">Alpha</span>{/if}
						{#if p.mutedUntil}<span class="tag bad">Muted</span>{/if}
						{#if p.side}<span class="tag" data-side={p.side}>{p.game ? gameName[p.game] : sideName[p.side]}</span>{/if}
						<span class="score">{p.grade ?? ''} {p.score}</span>
						<span class="seen">{p.online ? 'Online' : p.lastSeenAt ? ago(p.lastSeenAt, now) : 'Never'}</span>
					</a>
				{/snippet}
			</FitList>
		{:else if tab === 'live'}
			<div class="switch" role="group" aria-label="Live">
				<button type="button" aria-pressed={liveView === 'playing'} onclick={() => (liveView = 'playing')}>Playing {playing.length}</button>
				<button type="button" aria-pressed={liveView === 'crashed'} onclick={() => (liveView = 'crashed')}>Crashed {crashed.length}</button>
				<button type="button" aria-pressed={liveView === 'servers'} onclick={() => (liveView = 'servers')}>Servers {servers.length}</button>
			</div>
			{#if liveView === 'playing'}
				<FitList items={playing} rowH={36} minW={220} ratio={2 / 3} empty="Nobody is playing right now.">
					{#snippet row(c)}
						<a class="tile" href="/admin/pibs/{c.pibId}">
							{#key c.pibId}<WatchScreen pib={c.pibId} online lastSeen={null} now={0} />{/key}
							<b>{who(c)}</b>
						</a>
					{/snippet}
				</FitList>
			{:else if liveView === 'crashed'}
				<FitList items={crashed} rowH={60} empty="No crashes.">
					{#snippet row(c)}
						<a class="admin-row" href="/admin/pibs/{c.pibId}">
							<span class="grow"><b>{who(c)}</b><small>{gameName[c.game]} · {c.worker}</small></span>
							<span class="tag bad">{c.crashes} in the last minute</span>
						</a>
					{/snippet}
				</FitList>
			{:else}
				<FitList items={servers} rowH={60} empty="No server is connected.">
					{#snippet row(s)}
						<div class="admin-row">
							<span class="grow"><b>{s.name}</b><small>{s.consoles} game{s.consoles === 1 ? '' : 's'}</small></span>
							{#if s.load >= 0}<span class="tag" class:bad={s.load > s.cores}>{pct(s.load / s.cores)} busy</span>{/if}
						</div>
					{/snippet}
				</FitList>
			{/if}
		{:else}
			<select aria-label="World" bind:value={worldView}>
				<option value="season">Season</option>
				<option value="cartridges">Cartridges</option>
				<option value="chat">Chat</option>
				<option value="balance">Team balance</option>
				{#if devTools}<option value="previews">Previews</option>{/if}
			</select>
			{#if worldView === 'season'}
				<div class="actions">
					<button type="button" disabled={busy} onclick={() => brain.report('?preview=1').then((r) => (report = r), fail)}>Play today's report</button>
					<button
						type="button"
						disabled={busy}
						onclick={() => sure('Let everyone invade again?', 'The 1-hour wait between invasions is cleared for every player.', 'Clear it', 'Everyone can invade again.', () => brain.resetInvasionCooldown())}
						>Clear invasion waits</button
					>
					<button
						type="button"
						class="danger"
						disabled={busy}
						onclick={() => sure('End the day now?', 'Zones are counted and the season moves one day on, for everyone.', 'End the day', 'The day is over.', brain.advanceTick)}>End the day now</button
					>
					<button
						type="button"
						class="danger"
						disabled={busy}
						onclick={() => sure('Go back to Season 1, Day 1?', 'Every past day, season and claimed report is deleted, for everyone.', 'Start again', 'Back to Season 1, Day 1.', brain.resetSeason)}
						>Restart the seasons</button
					>
				</div>
			{:else if worldView === 'cartridges'}
				<FitList items={carts} rowH={60} empty="No cartridges yet.">
					{#snippet row(c)}
						<div class="admin-row"><span class="grow"><b>{c.game === 'heartgold' ? 'HeartGold and SoulSilver’s walking Pokémon' : `${gameName[c.game]} ${c.revision || '1.0'}`}</b><small>{c.sha1.slice(0, 12)} · {new Date(c.uploadedAt).toLocaleDateString()}</small></span></div>
					{/snippet}
				</FitList>
				<label class="button primary upload" class:busy>Add .gba or .nds files<input type="file" accept=".gba,.nds" multiple disabled={busy} onchange={upload} /></label>
			{:else if worldView === 'chat'}
				<div class="actions">
					<button
						type="button"
						class="danger"
						disabled={busy}
						onclick={() => sure('Delete the server\'s messages?', 'Every line the server posted in chat goes, for everyone.', 'Delete', 'Deleted.', brain.clearSystemLines)}>Delete the server's messages</button
					>
				</div>
			{:else if worldView === 'balance' && sides}
				<div class="balance">
					{#each ['magma', 'aqua'] as const as s (s)}
						{@const b = sides[s]}
						<dl data-side={s}>
							<h2>{sideName[s]}</h2>
							<dt>Map</dt><dd>{pct(b.share)}</dd>
							<dt>Zones</dt><dd>{b.held}</dd>
							<dt>Pibs</dt><dd>{b.pibs}</dd>
							<dt>Online</dt><dd>{b.online}</dd>
							<dt>Playing</dt><dd>{b.playing}</dd>
							<dt>Strength</dt><dd>{Math.round(b.strength)}</dd>
							<dt>Turf points</dt><dd>×{b.handicap.toFixed(2)}</dd>
							<dt>New Pibs</dt><dd>{b.open ? 'Can join' : 'Full'}</dd>
						</dl>
					{/each}
				</div>
			{:else if worldView === 'previews'}
				<Previews {act} />
			{/if}
		{/if}
	</section>

	{#if said}<button type="button" class={['said', said.bad && 'bad']} role={said.bad ? 'alert' : 'status'} onclick={() => (said = null)}>{said.text}</button>{/if}
</main>

{#if inviting}
	<Sheet title="Invite player" onclose={() => (inviting = false)}>
		<form class="fields" onsubmit={sendInvite}>
			<input type="email" required placeholder="player@gmail.com" aria-label="Email address" bind:value={inviteEmail} />
			<label class="check"><input type="checkbox" bind:checked={inviteAlpha} /> Alpha access (can sign in before launch)</label>
			<button type="submit" class="primary" disabled={busy || !inviteEmail.trim()}>Invite</button>
		</form>
	</Sheet>
{/if}
{#if gifting}
	<Sheet title="Gift to everyone" onclose={() => (gifting = false)}>
		<MysteryGift pib={null} who="everyone" {names} ondone={(m) => (say(m), (gifting = false))} onerror={(e) => (fail(e), (gifting = false))} />
	</Sheet>
{/if}
{#if report}<Report {report} demo onclose={() => (report = null)} />{/if}

<style>
	.find {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 11rem 11rem;
		gap: 8px;
	}
	.request {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 8px 12px;
		border: 1px solid var(--gold);
		border-radius: 10px;
	}
	.request .grow {
		flex: 1;
		min-width: 0;
		display: grid;
	}
	.request .grow > * {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.check {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 0.9rem;
		cursor: pointer;
	}
	.dot {
		flex: none;
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: var(--border-strong);
	}
	.dot.on {
		background: var(--ok);
	}
	.score,
	.seen {
		flex: none;
		width: 4.5rem;
		text-align: right;
		font-variant-numeric: tabular-nums;
	}
	.seen {
		color: var(--muted);
	}
	.tile {
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 0.82rem;
		text-decoration: none;
	}
	.tile b {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.upload input {
		position: absolute;
		width: 1px;
		height: 1px;
		opacity: 0;
	}
	.upload.busy {
		opacity: 0.4;
	}
	.upload:focus-within {
		outline: 2px solid var(--accent);
		outline-offset: 2px;
	}
	.balance {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		max-width: 640px;
	}
	dl {
		margin: 0;
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 4px 8px;
		font-size: 0.875rem;
	}
	dl h2 {
		grid-column: 1 / -1;
		color: var(--accent-tint);
	}
	dt {
		color: var(--muted);
	}
	dd {
		margin: 0;
		font-variant-numeric: tabular-nums;
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.find {
			grid-template-columns: 1fr 1fr;
		}
		.find input {
			grid-column: 1 / -1;
		}
		.score {
			display: none;
		}
		.seen {
			width: auto;
		}
		.request button {
			padding: 0 10px;
		}
	}
	@media (max-height: 500px) {
		dl {
			grid-template-columns: 1fr auto 1fr auto;
			gap: 2px 8px;
		}
	}
</style>
