<script lang="ts">
	// One Pib in the Admin Control Center: live read-only screen, header actions, and 5 focused tabs
	// (Overview, Party, Turf, Activity, Game Boy — snapshots always available even when parked).
	import '#lib/admin/admin.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import type { Console, Intel, Mode, Person, Pib, Snapshot, TrainerCard } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { gameName, initials, played } from '#lib/names.ts';
	import { modes } from '#lib/modes.ts';
	import TierGem from '#lib/TierGem.svelte';
	import { ago } from '#lib/alerts.ts';
	import Party from '#lib/Party.svelte';
	import WatchScreen from '#lib/WatchScreen.svelte';
	import PibHistory from '#lib/admin/PibHistory.svelte';
	import ConsoleCard from '#lib/admin/ConsoleCard.svelte';
	import SnapshotsPanel from '#lib/admin/SnapshotsPanel.svelte';
	import MysteryGift from '#lib/admin/MysteryGift.svelte';

	type Tab = 'overview' | 'party' | 'turf' | 'activity' | 'gameboy';
	const tabs: { id: Tab; name: string }[] = [
		{ id: 'overview', name: 'Overview' },
		{ id: 'party', name: 'Party' },
		{ id: 'turf', name: 'Turf' },
		{ id: 'activity', name: 'Activity' },
		{ id: 'gameboy', name: 'Game Boy' }
	];

	const id = $derived(Number(page.params.pib));
	let tab = $state<Tab>('overview');
	let pib = $state<Pib | null>(null);
	let person = $state<Person | null>(null);
	let people = $state<Person[]>([]);
	let card = $state<TrainerCard | null>(null);
	let intel = $state<Intel | null>(null);
	let c = $state<Console | null>(null);
	let parkedSnaps = $state<Snapshot[] | null>(null);
	let loadingSnaps = $state(false);
	let species = $state<brain.DexEntry[]>([]);
	const names = $derived(species.map((e) => e.name));
	let now = $state(Date.now());
	let error = $state('');
	let note = $state('');
	let gifting = $state(false);
	let mode = $state<Mode>('experienced');

	const fail = (e: unknown) => {
		error = (e as Error).message || 'Request failed';
		note = '';
	};
	const ok = (m: string) => {
		note = m;
		error = '';
	};

	const handle = $derived(pib?.handle ?? person?.handle ?? `Pib ${id}`);
	const side = $derived(person?.side ?? card?.side);
	const playing = $derived((c?.viewers ?? 0) > 0);
	const lastSeen = $derived(card?.where.at ?? null);

	const loadConsole = () => brain.consoles().then((cs) => (c = cs.find((x) => x.pibId === id) ?? null), fail);
	const loadIntel = () => brain.watchIntel(id).then((i) => (intel = i), () => (intel = null));
	const loadPib = () =>
		brain.adminPib(id).then((p) => {
			pib = p;
			if (p.mode) mode = p.mode;
		}, fail);

	async function loadParkedSnaps() {
		loadingSnaps = true;
		try {
			parkedSnaps = await brain.snapshots(id);
		} catch {
			parkedSnaps = [];
		} finally {
			loadingSnaps = false;
		}
	}

	$effect(() => {
		if (tab === 'gameboy' && !c && parkedSnaps === null && !loadingSnaps) {
			loadParkedSnaps();
		}
	});

	onMount(() => {
		loadPib();
		brain.people().then((ps) => ((people = ps), (person = ps.find((p) => p.pib === id) ?? null)), fail);
		brain.trainer(id).then((t) => (card = t), () => (card = null));
		brain.dex().then((d) => (species = d.species), () => {});
		loadConsole();
		loadIntel();
		const poll = setInterval(() => {
			now = Date.now();
			loadConsole();
			loadIntel();
		}, 15_000);
		return () => clearInterval(poll);
	});

	async function setMode() {
		try {
			pib = await brain.setPibMode(id, mode);
			ok(`@${handle} plays ${modes.find((m) => m.id === mode)?.short ?? mode} now.`);
		} catch (e) {
			fail(e);
		}
	}

	async function mute(length: '10m' | '1h' | '24h' | '0') {
		try {
			pib = await brain.mutePib(id, length);
			ok(length === '0' ? `Unmuted @${handle}.` : `Muted @${handle} for ${length}.`);
		} catch (e) {
			fail(e);
		}
	}

	async function closeGameBoy() {
		if (!(await ask({ title: `Close @${handle}'s Game Boy?`, body: 'A state is written first; they are dropped and play again from it.', ok: 'Close it', danger: true }))) return;
		try {
			await brain.closeConsole(id);
			ok(`Closed @${handle}'s Game Boy.`);
			await loadConsole();
			loadParkedSnaps();
		} catch (e) {
			fail(e);
		}
	}
</script>

<main class="admin player">
	<header class="framed head panel-card" data-side={side}>
		<a href="/admin">Admin</a><span class="muted" aria-hidden="true">/</span>
		<span class="avatar" aria-hidden="true">{initials(handle)}</span>
		<h1>@{handle}</h1>
		{#if pib?.origin === 'seed'}<span class="origin-tag bot">BOT</span>{/if}
		{#if pib?.origin === 'dev'}<span class="origin-tag dev">DEV</span>{/if}
		{#if pib?.role === 'admin'}<span class="origin-tag admin-role">ADMIN</span>{/if}
		{#if c}
			<span class="status-tag" class:ok={c.state === 'running'} class:warn={c.state === 'paused'}>
				{c.state}{c.worker ? ` · ${c.worker}` : ''}
			</span>
		{:else}
			<span class="status-tag">Game Boy parked</span>
		{/if}
		{#if side}<span class="side-tag" data-side={side}>{side === 'magma' ? 'Magma' : 'Aqua'}{card ? ` · ${gameName[card.game]}` : ''}</span>{/if}
		{#if lastSeen && !playing}{@const seen = ago(lastSeen, now)}<span class="status-tag">seen {seen === 'now' ? 'just now' : `${seen} ago`}</span>{/if}
		<span class="grow"></span>
		<div class="row-actions">
			<a class="button" href="/trainer/{id}">Profile</a>
			<button type="button" aria-pressed={gifting} onclick={() => (gifting = !gifting)}>Gift</button>
			<a class="button" href={brain.savUrl(id)} download>Download .sav</a>
			<button type="button" class="btn-danger" disabled={!c} onclick={closeGameBoy}>Close Game Boy</button>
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
	{#if gifting}
		<section class="framed panel-card">
			<h2>Mystery Gift for @{handle}</h2>
			<MysteryGift {people} pib={id} {names} onnote={(m) => (ok(m), (gifting = false))} onerror={fail} />
		</section>
	{/if}

	<div class="split">
		<section class="screen-col">
			<div class="framed edge frame" data-side={side}>
				<WatchScreen pib={id} online={playing} {lastSeen} {now} />
			</div>
			<p class="muted hint">Read only: what @{handle} sees.{playing ? '' : ' Nobody is at the keys.'}</p>
		</section>

		<section class="framed panel-card tabs-col">
			<div class="tabs" role="tablist" aria-label="@{handle}">
				{#each tabs as t (t.id)}
					<button type="button" role="tab" class="tab" class:active={tab === t.id} aria-selected={tab === t.id} onclick={() => (tab = t.id)}>{t.name}</button>
				{/each}
			</div>

			{#if tab === 'overview'}
				<dl class="facts">
					<dt>Trainer Score</dt>
					<dd>{#if card}<span class="tiered"><TierGem grade={card.grade} size={20} />{card.score} · {card.title} · #{card.rank}</span>{:else}None yet{/if}</dd>
					<dt>Badges · Pokédex</dt>
					<dd>{card ? `${card.badges} · ${card.dex}` : '—'}</dd>
					<dt>Turf</dt>
					<dd>{card ? Math.round(card.turf) : '—'}</dd>
					<dt>Play time</dt>
					<dd>{card ? played(card.playSeconds) : '—'}</dd>
					<dt>Signed in as</dt>
					<dd>{pib?.email ?? '—'}{pib?.role === 'admin' ? ' · admin' : ''}</dd>
				</dl>
				<form class="history-filters" onsubmit={(e) => (e.preventDefault(), setMode())}>
					<label>
						Mode {pib?.mode ? '' : '(none picked yet)'}
						<select bind:value={mode}>
							{#each modes as m (m.id)}
								<option value={m.id} disabled={m.id === 'nuzlocke' && pib?.mode !== 'nuzlocke'}>{m.short}</option>
							{/each}
						</select>
					</label>
					<button type="submit" class="btn-ok" disabled={!pib || mode === pib.mode}>Set mode</button>
				</form>
				<p class="hint">Rookie and Experienced either way, and out of USOABDNTT. Only a new run can be USOABDNTT: its rules judge the game from its start.</p>
				<div class="row-actions">
					{#if pib?.mutedUntil}
						<span class="status-tag danger">Muted until {new Date(pib.mutedUntil).toLocaleString()}</span>
						<button type="button" class="btn-ok" onclick={() => mute('0')}>Unmute</button>
					{:else}
						<span class="muted">Mute:</span>
						<button type="button" onclick={() => mute('10m')}>10m</button>
						<button type="button" onclick={() => mute('1h')}>1h</button>
						<button type="button" onclick={() => mute('24h')}>24h</button>
					{/if}
				</div>
			{:else if tab === 'party'}
				<Party party={intel?.progress?.party ?? []} {species} empty={intel ? 'No Pokémon yet.' : 'No run, or nothing reported yet.'} full />
				{#if intel?.zone}<p class="hint">In {intel.zone.name}{intel.zone.holder ? `, held by ${intel.zone.holder === 'magma' ? 'Magma' : 'Aqua'}` : ''}{intel.zone.contested ? ' (contested)' : ''}.</p>{/if}
			{:else if tab === 'turf'}
				<dl class="facts">
					<dt>Turf points</dt>
					<dd>{card ? Math.round(card.turf) : '—'}</dd>
					<dt>Where now</dt>
					<dd>{intel?.zone ? `${intel.zone.name}${intel.zone.holder ? ` · ${intel.zone.holder === 'magma' ? 'Magma' : 'Aqua'}'s` : ' · nobody holds it'}` : (card?.where.zone ?? '—')}</dd>
					<dt>Tipped since the tick</dt>
					<dd>{intel?.today.tipped.length ? intel.today.tipped.join(', ') : 'None'}</dd>
					<dt>Caught since the tick</dt>
					<dd>{intel ? intel.today.catches.length : '—'}</dd>
				</dl>
				<a href="/turf">The turf map</a>
			{:else if tab === 'activity'}
				<PibHistory pib={id} onerror={fail} />
			{:else if c}
				<ul class="list">
					<ConsoleCard {c} open onchange={loadConsole} onnote={ok} onerror={fail} />
				</ul>
			{:else}
				<div class="parked-box">
					<div class="card-head">
						<div>
							<h3>Game Boy is parked</h3>
							<p class="hint">Starts automatically when @{handle} opens /play. You can still inspect and restore snapshots or download their battery save below.</p>
						</div>
						<div class="row-actions">
							<a class="button" href={brain.savUrl(id)} download>Download .sav</a>
							<button type="button" class="ghost-btn" onclick={loadParkedSnaps}>Refresh</button>
						</div>
					</div>
					<SnapshotsPanel
						pib={id}
						who={`@${handle}`}
						snaps={parkedSnaps}
						loading={loadingSnaps}
						onrestored={() => {
							loadConsole();
							loadParkedSnaps();
						}}
						onnote={ok}
						onerror={fail}
					/>
				</div>
			{/if}
		</section>
	</div>
</main>

<style>
	.player {
		max-width: 90rem;
	}
	.head {
		flex-direction: row;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.6rem;
		padding: 0.75rem 1rem;
	}
	.head h1 {
		margin: 0;
		font-family: var(--font-display, inherit);
		font-size: 1.25rem;
	}
	.grow {
		flex: 1;
	}
	.avatar {
		display: grid;
		place-items: center;
		width: 40px;
		height: 40px;
		border-radius: 50%;
		background: var(--sunk);
		font-weight: 700;
		font-size: 0.85rem;
	}
	.head[data-side='magma'] .avatar {
		background: var(--magma);
		color: #1a0a05;
	}
	.head[data-side='aqua'] .avatar {
		background: var(--aqua);
		color: #04161e;
	}
	.split {
		display: grid;
		grid-template-columns: minmax(0, 1.1fr) minmax(0, 1.25fr);
		gap: 1rem;
		align-items: start;
	}
	@media (max-width: 60rem) {
		.split {
			grid-template-columns: 1fr;
		}
	}
	.frame {
		padding: 14px;
		border-radius: 24px;
		background: var(--panel);
		box-shadow: inset 0 0 0 2px var(--border-strong);
	}
	.frame[data-side='magma'] {
		box-shadow: inset 0 0 0 2px var(--magma);
	}
	.frame[data-side='aqua'] {
		box-shadow: inset 0 0 0 2px var(--aqua);
	}
	.screen-col .hint {
		margin-top: 0.5rem;
	}
	.tabs-col {
		min-width: 0;
	}
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 0.4rem 1rem;
		margin: 0;
		font-size: 0.88rem;
	}
	.facts dt {
		color: var(--muted);
	}
	.tiered {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.facts dd {
		margin: 0;
	}
	.tabs-col :global(.panel-card) {
		padding: 0;
		border: 0;
		background: transparent;
	}
	.parked-box {
		display: flex;
		flex-direction: column;
		gap: 0.8rem;
	}
	.parked-box h3 {
		margin: 0;
		font-size: 0.96rem;
	}
</style>
