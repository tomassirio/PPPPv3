<script lang="ts">
	import '../app.css';
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import { afterNavigate, goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { icons } from '#lib/icons.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import Avatar from '#lib/Avatar.svelte';
	import VetTag from '#lib/VetTag.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import { live } from '#lib/live.svelte.ts';
	import { badge } from '#lib/alerts.ts';
	import { countdown, mapShare, seasonBanner } from '#lib/turf.ts';
	import AlertBubbles from '#lib/AlertBubbles.svelte';
	import RecordBroken from '#lib/RecordBroken.svelte';
	import Report from '#lib/Report.svelte';
	import Confirm from '#lib/Confirm.svelte';
	import ComingSoon from '#lib/ComingSoon.svelte';
	import { handheld } from '#lib/handheld.svelte.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { belongs } from '#lib/modes.ts';
	import { guide } from '#lib/whatnow.svelte.ts';
	import Tour from '#lib/Tour.svelte';
	import HostScene from '#lib/HostScene.svelte';
	import { startWelcome, tour } from '#lib/tour.svelte.ts';
	import { seasonLines, welcomeLines, type SeasonFacts } from '#lib/welcome.ts';
	import { steps } from '#lib/tour.ts';
	import Look from '#lib/Look.svelte';
	import Konami from '#lib/Konami.svelte';
	import WarBar from '#lib/WarBar.svelte';
	import Odometer from '#lib/Odometer.svelte';

	let { children } = $props();
	let pib = $state<brain.Pib | null>(); // undefined while loading: keep the shell, no flash
	let run = $state<brain.Run | null>(null);
	let turf = $state<brain.Turf | null>(null);
	let now = $state(Date.now());
	let version = $state('');
	let menu: HTMLDialogElement | undefined = $state();
	function openMenu() {
		if (pib) brain.trainer(pib.id).then((c) => (myCard = c), () => {});
		menu?.showModal();
		menu?.focus({ preventScroll: true });
	}
	handheld.openMenu = openMenu;

	brain.me().then(
		(p) => {
			pib = p;
			me.mode = p?.mode;
			if (p?.mode !== '') me.ended = false; // a mode: no game over waiting
			else brain.endedRun().then((r) => (me.ended = !!r), () => (me.ended = false));
		},
		() => (pib = null) // 403 "coming soon": nobody, here
	);
	// The launch gate: closed, and you are not an admin, every route is the Coming soon page. The brain
	// refuses the rest anyway; unknown (brain down) counts as open.
	let gate = $state<brain.Gate>();
	brain.gate().then((g) => (gate = g), () => (gate = { closed: false, launch_at: null }));
	const gated = $derived(!!gate?.closed && pib !== undefined && pib?.role !== 'admin');
	brain.status().then((s) => (version = s.version), () => {});
	// The run changes on /start: read it again after every navigation (and close the phone menu).
	afterNavigate(() => {
		menu?.close();
		brain.run().then((r) => (run = r), () => {});
	});

	// Sign-in and the waiting page stand alone; every other page wears the shell.
	const bare = $derived(pib === null || page.url.pathname === '/' || page.url.pathname === '/pending');
	// Locked lifecycle routes: hide full nav rail so users aren't shown clickable links that bounce them back.
	const locked = $derived(page.url.pathname === '/start' || page.url.pathname === '/mode' || page.url.pathname === '/gameover');
	$effect(() => {
		if (gate === undefined || gate.closed) return; // the Coming soon page stays on any route
		if (pib === null && page.url.pathname !== '/' && page.url.pathname !== '/pending') goto('/', { replaceState: true });
	});
	// A game over waits on the Game over screen; no mode yet picks one first (/start sends here after
	// the side; /mode sends to /start without a run).
	$effect(() => {
		const to = gated ? null : belongs(page.url.pathname, me);
		if (to) goto(to, { replaceState: true });
	});
	// A USOABDNTT game over (the brain cleared the mode): every tab goes to the Game over screen, /play
	// after its Game over sequence (it sets me.ended itself).
	$effect(() => {
		if (!live.gameOver || page.url.pathname === '/play') return;
		live.gameOver = false;
		me.mode = '';
		me.ended = true;
	});
	// One live socket per tab while signed in, plus the live Turf Broadcast bar.
	$effect(() => {
		if (!pib) return;
		live.start();
		const loadTurf = () => brain.turf().then((t) => (turf = t), () => {});
		loadTurf();
		const refresh = setInterval(loadTurf, 60_000);
		const tick = setInterval(() => (now = Date.now()), 30_000);
		return () => {
			live.stop();
			clearInterval(refresh);
			clearInterval(tick);
		};
	});
	// The daily report: once per tab, the first time the latest tick is unclaimed it plays by itself;
	// the menu's "Today's report" replays it. In a dev build, ?day=7&streak=7 on the page previews a
	// calendar day (the brain honours it only with PPPP_DEV_TOOLS).
	let daily = $state<brain.Report | null>(null);
	let showReport = $state(false);
	let reportChecked = false;
	const preview = $derived(
		import.meta.env.DEV && page.url.searchParams.has('day')
			? `?day=${page.url.searchParams.get('day')}&streak=${page.url.searchParams.get('streak') ?? 1}`
			: ''
	);
	function loadReport(auto: boolean) {
		menu?.close();
		if (meMenu) meMenu.open = false;
		brain.report(preview).then(
			(r) => {
				daily = r;
				// Skipped once, it waits in the menu until the next tick instead of playing on every load.
				showReport = !!r && (!auto || (!r.reward.claimed && localStorage.getItem('report-seen') !== String(r.tick)));
			},
			() => {}
		);
	}
	async function resetReport() {
		await brain.resetReport().catch(() => {});
		localStorage.removeItem('report-seen'); // a reset report plays by itself again
		loadReport(false);
	}
	$effect(() => {
		if (!pib || reportChecked) return;
		reportChecked = true;
		untrack(() => loadReport(true));
	});
	// The welcome: once per Pib (any device), on /play with a run and a mode, after the report. The
	// hosts greet, ask about the tour, then tell the season. Answering (or skipping) counts as seen.
	$effect(() => {
		if (pib && !pib.toured && run && me.mode && !showReport && !tour.started && page.url.pathname === '/play') startWelcome();
	});
	function welcomed(answer: 'tour' | 'skip' | 'done') {
		if (!tour.again && pib && !pib.toured) {
			pib.toured = true;
			brain.toured().catch(() => {}); // seen on this device anyway: tour.started holds it for the tab
		}
		tour.skipped = answer === 'skip';
		if (answer === 'tour') tour.phase = 'tour';
		else if (answer === 'skip') briefing();
		else tour.phase = null;
	}
	// The season briefing's facts, read when it starts; what fails to come is left out of it.
	let facts = $state<SeasonFacts | null>(null);
	async function briefing() {
		tour.phase = 'season';
		facts = null;
		const [t, team, rules] = await Promise.allSettled([brain.turf(), brain.team(), brain.rules()]);
		const ok = <T,>(r: PromiseSettledResult<T>) => (r.status === 'fulfilled' ? r.value : null);
		if (ok(t)) turf = ok(t);
		if (!run || tour.phase !== 'season') return;
		facts = { side: run.side, mode: me.mode ?? '', now: Date.now(), turf: ok(t), team: ok(team), rules: ok(rules), whatNow: live.whatNow?.text ?? null, skipped: tour.skipped && !tour.again };
	}
	const modeShort = { rookie: 'Rookie', experienced: 'Experienced', nuzlocke: 'Nuzlocke' };
	// The welcome panel's chip: the season, the Pib's game and mode (one chip, so phones keep a short header).
	const sceneChips = $derived(
		run ? [[turf?.season ? `S${turf.season.n}` : '', gameName[run.game], me.mode ? modeShort[me.mode] : ''].filter(Boolean).join(' · ')] : []
	);
	// The war bar is the live map share (season flow): the map if the tick ran now, Magma's ink from the
	// left, Aqua's from the right, nobody's between. The brain pushes it after points and ticks.
	$effect(() => {
		const l = live.ink.live;
		if (l) untrack(() => turf && (turf = { ...turf, live: l }));
	});
	const ms = $derived(
		turf ? mapShare(live.warPreview === null ? (turf.live ?? turf.share) : { magma: live.warPreview / 100, aqua: 1 - live.warPreview / 100 }) : null
	);
	const warTitle = 'Map share if the tick ran now. Zones change hands at the tick.';
	// The Veterans tab: only for those who played PPPPv1 or have a PPPPv2 collection; asked once.
	let vet = $state(false);
	$effect(() => {
		if (pib) brain.vetWho().then((w) => (vet = w.v1 || w.v2), () => {});
	});
	// Nuzlocke: USOABDNTT Pibs only, after the Hall of Fame too (history); a game over clears the mode.
	const mainNav = $derived([
		{ href: '/play', label: 'Play', d: icons.play },
		...(me.mode === 'nuzlocke' ? [{ href: '/nuzlocke', label: 'Nuzlocke', d: icons.nuzlocke }] : []),
		{ href: '/turf', label: 'Turf', d: icons.turf },
		{ href: '/team', label: 'Team', d: icons.team },
		{ href: '/scoreboard', label: 'Scores', d: icons.scores },
		{ href: '/hall', label: 'Hall', d: icons.hall },
		{ href: '/dex', label: 'Dex', d: icons.dex },
		...(vet ? [{ href: '/veterans', label: 'Veterans', d: icons.veterans }] : []) // PPPPv1 and v2 players only
	]);
	const alertsNav = { href: '/alerts', label: 'Alerts', d: icons.bell };
	/** In the avatar's menu on desktop, not on the rail. */
	const menuNav = $derived([
		{ href: '/settings', label: 'Settings', d: icons.settings },
		...(pib?.role === 'admin' ? [{ href: '/admin', label: 'Admin', d: icons.admin }] : [])
	]);
	// /turf/littleroot lights Turf too.
	const here = (href: string) => page.url.pathname === href || page.url.pathname.startsWith(href + '/');
	// On a phone, /play is one screen: the war rides in the top bar (or nowhere, in landscape).
	const playing = $derived(page.url.pathname === '/play');
	// Settings, the team and its watch, Nuzlocke, the turf map and its zones never scroll on desktop.
	const fixed = $derived(
		page.url.pathname === '/settings' ||
			page.url.pathname === '/team' ||
			page.url.pathname === '/team/watch' ||
			page.url.pathname === '/nuzlocke' ||
			page.url.pathname === '/turf' ||
			(page.url.pathname.startsWith('/turf/') && page.url.pathname !== '/turf/rules')
	);

	let meMenu: HTMLDetailsElement | undefined = $state();
	let myCard = $state<brain.TrainerCard | null>(null);
	const meToggled = () => {
		if (meMenu?.open && pib) brain.trainer(pib.id).then((c) => (myCard = c), () => {});
	};
	function closeOutside(el: HTMLElement) {
		const off = (e: PointerEvent) => {
			if (!el.contains(e.target as Node)) el.removeAttribute('open');
		};
		window.addEventListener('pointerdown', off);
		return () => window.removeEventListener('pointerdown', off);
	}
	afterNavigate(() => meMenu && (meMenu.open = false));

	async function signOut() {
		await brain.signOut();
		location.href = '/';
	}
</script>

{#snippet icon(d: string)}
	<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

{#snippet railLinks(items: { href: string; label: string; d: string }[])}
	{#each items as it (it.href)}
		<a href={it.href} class:on={here(it.href)} aria-current={here(it.href) ? 'page' : undefined}>
			{#if it.href === '/alerts'}{@render bell()}{:else}{@render icon(it.d)}{/if}<span>{it.label}</span>
		</a>
	{/each}
{/snippet}

<!-- The bell (canvas MotionDesk): the badge pops with each live alert, the bell swings for a team one. -->
{#snippet bell()}
	{#key live.swing}<span class="bell" class:swing={live.swing > 0}>{@render icon(icons.bell)}</span>{/key}
	{#if live.unread}{#key live.ring}<b class="badge" class:pop={live.ring > 0}>{badge(live.unread)}</b>{/key}{/if}
{/snippet}

{#snippet wordmark()}
	<span class="wordmark">PPPP<span class="v">v</span><span class="three">3</span></span>
{/snippet}

<Confirm />
<Look />

{#if gate === undefined || (gate.closed && pib === undefined)}
	<!-- asking the brain: nothing yet -->
{:else if gated}
	<ComingSoon launchAt={gate.launch_at} />
{:else if bare}
	{@render children()}
{:else}
	<div class="shell" class:playing class:fixed class:locked data-side={run?.side}>
		{#if !locked}
		<!-- The rail's column runs the page's full height; the rail itself sticks to the viewport. -->
		<div class="rail-col">
			<nav class="rail" aria-label="Main">
				<a class="p3" href="/play" aria-label="PPPPv3">P3</a>
				{@render railLinks(mainNav)}
				<!-- ponytail: Club and Live get their slots with their items; no empty buttons until then. Chat lives on /play. -->
				<span class="grow"></span>
				{@render railLinks([alertsNav])}
				{#if pib}
					<!-- The avatar menu: who you are, your card, Settings, Admin, sign out. Esc closes it. -->
					<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
					<details class="me-menu" bind:this={meMenu} {@attach closeOutside} ontoggle={meToggled} onkeydown={(e) => e.key === 'Escape' && meMenu && (meMenu.open = false)}>
						<summary class="avatar" class:on={menuNav.some((it) => here(it.href)) || (pib && here(`/trainer/${pib.id}`))} aria-label="Your menu"><Avatar name={pib.name} picture={live.picture || pib.picture} /></summary>
						<div class="framed edge menu">
							<div class="menu-head">
								<span class="avatar"><Avatar name={pib.name} picture={live.picture || pib.picture} /></span>
								<span><b>{pib.name}</b>{#if myCard}<small class="muted tiered"><TierGem grade={myCard.grade} size={16} />{myCard.title} · {myCard.score}</small>{#if myCard.veteran}<small class="vet-line"><VetTag tag={myCard.veteran} /></small>{/if}{/if}{#if me.mode === 'rookie'}<small class="muted">Rookie mode</small>{/if}</span>
							</div>
							<a href="/trainer/{pib.id}">{@render icon(icons.scores)}Trainer card</a>
							{#each menuNav as it (it.href)}<a href={it.href} aria-current={here(it.href) ? 'page' : undefined}>{@render icon(it.d)}{it.label}</a>{/each}
							<button onclick={() => loadReport(false)}>{@render icon(icons.report)}Today's report</button>
							{#if handheld.play && me.mode !== 'rookie'}
								<button
									class="whatnow-item"
									onclick={() => {
										guide.open = true;
										if (meMenu) meMenu.open = false;
									}}>{@render icon(icons.help)}What now?</button
								>
							{/if}
							{#if import.meta.env.DEV}<button onclick={resetReport}>{@render icon(icons.report)}Reset report (dev)</button>{/if}
							<hr />
							<button onclick={signOut}>{@render icon(icons.signOut)}Sign out</button>
						</div>
					</details>
				{/if}
			</nav>
		</div>

		<header class="top" class:rookie={me.mode === 'rookie'}>
			<button class="burger" aria-label="Menu" onclick={openMenu}>{@render icon(icons.menu)}</button>
			<a class="brand" href="/play">{@render wordmark()}</a>
			<span class="grow"></span>
			{#if turf && ms}
				<a class="mini-war" data-lead={ms.magma >= 50 ? 'magma' : ms.aqua >= 50 ? 'aqua' : undefined} data-fight={Math.abs(Math.max(ms.magma, ms.aqua) - 50) < 3 ? '' : undefined} href="/turf" title={warTitle} aria-label="Hoenn war, map share if the tick ran now: {ms.text}">
					<span class="war-m num"><span class="pct"><Odometer value={ms.magma} gain={false} />%</span></span>
					<span class="war-track"><WarBar magma={ms.magma} aqua={ms.aqua} splash={live.ink} /></span>
					<span class="war-a num"><span class="pct"><Odometer value={ms.aqua} gain={false} />%</span></span>
				</a>
				<span class="grow"></span>
			{/if}
			<a class="mob-bell" href="/alerts" aria-label="Alerts{live.unread ? `, ${live.unread} unread` : ''}">
				{@render bell()}
			</a>
			{#if run}<span class="emb side-emb" data-side={run.side} role="img" aria-label={sideName[run.side]}></span>{/if}
			{#if me.mode === 'rookie'}<span class="chip rookie">Rookie</span>{/if}
		</header>

		<!-- Esc and the backdrop close it (native dialog); a click on the backdrop lands on the dialog itself. -->
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
		<dialog class="drawer" tabindex="-1" bind:this={menu} aria-label="Menu" onclick={(e) => e.target === menu && menu.close()}>
			<div class="drawer-in">
				<div class="drawer-head">
					{@render wordmark()}
					<button class="burger" aria-label="Close menu" onclick={() => menu?.close()}>{@render icon(icons.close)}</button>
				</div>
				{#if pib}
					{@const g = run?.game ?? myCard?.game}
					{@const s = run?.side ?? myCard?.side}
					<a class="me" href="/trainer/{pib.id}" onclick={() => menu?.close()}>
						<span class="avatar"><Avatar name={pib.name} picture={live.picture || pib.picture} /></span>
						<span class="me-info">
							<b class="me-name">{pib.name}</b>
							{#if g || s || myCard}
								<span class="me-sub">
									{#if s}<span class="me-side ink" data-side={s}><span class="emb me-emb" data-side={s} aria-hidden="true"></span>{sideName[s]}</span>{/if}
									{#if g}<span class="me-game" data-game={g}>{gameName[g]}</span>{/if}
									{#if myCard?.rank}<span class="muted">#{myCard.rank}</span>{/if}
									{#if me.mode === 'rookie'}<span class="muted">· Rookie</span>{/if}
								</span>
							{/if}
							{#if myCard}
								<span class="me-tier">
									<b class="num">{myCard.score}</b>
									<span class="muted me-title">{myCard.title}</span>
									<TierGem grade={myCard.grade} size={16} />
								</span>
							{/if}
						</span>
						<svg class="me-chev" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
					</a>
				{/if}
				<nav class="rows" aria-label="Main">
					{@render railLinks(mainNav.slice(0, me.mode === 'nuzlocke' ? 5 : 4))}
				</nav>
				<div class="drawer-sep" aria-hidden="true"></div>
				<nav class="rows" aria-label="More">
					{@render railLinks([...mainNav.slice(me.mode === 'nuzlocke' ? 5 : 4), alertsNav, ...menuNav])}
				</nav>
				<div class="drawer-sep" aria-hidden="true"></div>
				<div class="rows">
					<button onclick={() => loadReport(false)}>{@render icon(icons.report)}<span>Today's report</span></button>
					{#if import.meta.env.DEV}<button onclick={resetReport}>{@render icon(icons.report)}<span>Reset report</span></button>{/if}
					{#if handheld.play && me.mode !== 'rookie'}
						<button
							class="whatnow-item"
							onclick={() => {
								guide.open = true;
								menu?.close();
							}}>{@render icon(icons.help)}<span>What now?</span></button
						>
					{/if}
					{#if handheld.play}
						<button
							disabled={!handheld.play.canReset()}
							onclick={() => {
								menu?.close();
								handheld.play?.reset();
							}}>{@render icon(icons.restart)}<span>Restart Game Boy</span></button
						>
					{/if}
				</div>
				<span class="grow"></span>
				<footer class="drawer-foot">
					<button class="signout-btn" onclick={signOut}>{@render icon(icons.signOut)}<span>Sign out</span></button>
					<span class="muted ver">v{version}</span>
				</footer>
			</div>
		</dialog>
		{/if}

		<div class="content">
			{#if locked}
				<header class="locked-bar">
					{@render wordmark()}
					<span class="grow"></span>
					{#if pib}<button class="link" onclick={signOut}>Sign out</button>{/if}
				</header>
			{:else if turf && ms}
				<div class="war-strip" class:own={page.url.pathname === '/turf'}>
					<a class="war-pill" href="/turf" title={warTitle} aria-label="Hoenn Turf War, map share if the tick ran now: {ms.text}">
						<span class="war-label label" class:season={!!turf.season}>{turf.season ? seasonBanner(turf.season, now) : 'Hoenn War'}</span>
						<span class="war-m num"><span class="emb war-emb" data-side="magma" aria-hidden="true"></span><span class="pct"><Odometer value={ms.magma} gain={false} />%</span></span>
						<span class="war-track"><WarBar magma={ms.magma} aqua={ms.aqua} splash={live.ink} /></span>
						<span class="war-a num"><span class="pct"><Odometer value={ms.aqua} gain={false} />%</span><span class="emb war-emb" data-side="aqua" aria-hidden="true"></span></span>
						<span class="war-tick">{countdown(turf.nextTick, now)}</span>
					</a>
				</div>
			{/if}
			{@render children()}
		</div>
		{#if !locked && !playing}
			<nav class="mob-tabs" aria-label="Primary mobile navigation">
				<a href="/play" class:on={here('/play')} aria-current={here('/play') ? 'page' : undefined}>
					{@render icon(icons.play)}<span>Play</span>
				</a>
				<a href="/turf" class:on={here('/turf')} aria-current={here('/turf') ? 'page' : undefined}>
					{@render icon(icons.turf)}<span>Turf</span>
				</a>
				<a href="/team" class:on={here('/team')} aria-current={here('/team') ? 'page' : undefined}>
					{@render icon(icons.team)}<span>Team</span>
				</a>
				<a href="/scoreboard" class:on={here('/scoreboard')} aria-current={here('/scoreboard') ? 'page' : undefined}>
					{@render icon(icons.scores)}<span>Scores</span>
				</a>
				<button type="button" class="tab-more" aria-label="More pages{live.unread ? `, ${live.unread} unread` : ''}" onclick={openMenu}>
					{@render icon(icons.menu)}<span>More</span>
					{#if live.unread}<b class="tab-dot" aria-hidden="true"></b>{/if}
				</button>
			</nav>
		{/if}
		<AlertBubbles />
		{#if pib}<RecordBroken pib={pib.id} />{/if}
		<Konami />
		{#if showReport && daily}<Report report={daily} {preview} onclose={() => { showReport = false; localStorage.setItem('report-seen', String(daily?.tick)); }} />{/if}
		{#if run && tour.phase === 'welcome'}
			<HostScene
				lines={welcomeLines(run.side, run.game, me.mode ?? '', pib?.handle ?? '', steps(run.side, run.game, me.mode ?? '').length, tour.again)}
				chips={sceneChips}
				profile={{ side: run.side, game: run.game, mode: me.mode ?? '' }}
				ask
				onend={welcomed}
			/>
		{:else if run && tour.phase === 'tour'}
			<Tour side={run.side} game={run.game} mode={me.mode ?? ''} ondone={briefing} />
		{:else if run && tour.phase === 'season' && facts}
			<HostScene
				lines={seasonLines(facts)}
				chips={sceneChips}
				season={facts.turf?.season ? `Season ${facts.turf.season.n}` : ''}
				{facts}
				onend={() => (tour.phase = null)}
			/>
		{/if}
	</div>
{/if}

<style>
	.shell {
		min-height: 100svh;
		min-height: 100dvh;
		display: grid;
		grid-template-columns: 72px minmax(0, 1fr);
		background-image: radial-gradient(
			ellipse 70% 35% at 50% 0%,
			color-mix(in srgb, var(--accent) 6%, transparent),
			transparent 70%
		);
	}
	.content {
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.grow {
		flex: 1;
	}
	.shell.locked {
		grid-template-columns: minmax(0, 1fr);
	}
	.locked-bar {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: max(12px, env(safe-area-inset-top)) max(20px, env(safe-area-inset-right)) 12px max(20px, env(safe-area-inset-left));
		border-bottom: 1px solid var(--rule);
		font-size: 1.05rem;
	}
	.locked-bar .link {
		font-size: 0.875rem;
	}
	.shell.fixed {
		height: 100svh;
		height: 100dvh;
		grid-template-rows: minmax(0, 1fr);
		overflow: hidden;
	}
	.fixed .content {
		min-height: 0;
	}
	/* Fixed-height desktop pages (/turf/[zone], /nuzlocke, /team/watch) stack and scroll naturally on tablets & phones. */
	@media (max-width: 1150px) {
		.shell.fixed {
			height: auto;
			overflow: visible;
		}
	}

	/* Sleek 72px left icon rail: its column painted the page's full height, the rail sticky in it */
	.rail-col {
		background: var(--rail);
		border-right: 1px solid var(--border);
	}
	/* Sticky makes the rail a stacking context: its z-index lifts the account menu it opens over the
	   page (positioned content after it in the page, like the tier-framed party). */
	.rail {
		position: sticky;
		top: 0;
		z-index: 30;
		height: 100svh;
		height: 100dvh;
		box-sizing: border-box;
		padding: 12px 6px 18px; /* the avatar's 4px ring clear of the edge */
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		overflow-y: auto;
		scrollbar-width: none;
	}
	.rail::-webkit-scrollbar {
		display: none;
	}
	.p3 {
		width: 44px;
		height: 44px;
		margin-bottom: 12px;
		border-radius: 12px;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-family: var(--font-pixel);
		font-size: 14px;
		font-weight: 700;
		text-decoration: none;
		box-shadow: 0 4px 14px -4px color-mix(in srgb, var(--accent) 60%, transparent);
		transition: filter 120ms ease, transform var(--in);
	}
	.p3:hover {
		filter: brightness(1.08);
	}
	.rail > a:not(.p3) {
		position: relative;
		width: 58px;
		min-height: 0;
		padding: 5px 0 4px;
		border: 0;
		border-radius: 11px;
		background: transparent;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 3px;
		color: var(--muted);
		font-size: 10px;
		font-weight: 600;
		text-decoration: none;
		transition: color 120ms ease, background 120ms ease;
	}
	.rail > a:not(.p3):hover {
		color: var(--text);
		background: rgb(255 255 255 / 0.04);
	}
	.rail a.on {
		color: var(--accent-tint);
		background: color-mix(in srgb, var(--accent) 16%, transparent);
	}
	.avatar {
		width: 38px;
		height: 38px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
		font-size: 12px;
		text-decoration: none;
	}
	.me-menu {
		position: relative;
	}
	.rail .me-menu {
		margin-top: 10px; /* the avatar's 4px ring clear of the active item above it */
	}
	.me-menu summary {
		list-style: none;
		cursor: pointer;
	}
	.me-menu summary::-webkit-details-marker {
		display: none;
	}
	.menu {
		position: fixed;
		left: 82px; /* past the 72px rail's edge */
		bottom: 14px;
		z-index: 40;
		width: 220px;
		padding: 6px;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border-strong);
		box-shadow: 0 12px 32px -8px rgb(0 0 0 / 0.6);
		display: flex;
		flex-direction: column;
	}
	.menu-head {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px;
	}
	.menu-head span:last-child {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.menu-head .tiered {
		display: flex;
		align-items: center;
		gap: 5px;
	}
	.menu-head small {
		font-size: 0.75rem;
	}
	.menu-head .vet-line {
		margin: 4px 0 0 -0.4rem; /* the tag brings its own left margin */
	}
	.menu a,
	.menu button {
		min-height: 40px;
		padding: 0 10px;
		border: 0;
		border-radius: 8px;
		background: transparent;
		display: flex;
		align-items: center;
		justify-content: flex-start;
		gap: 10px;
		color: var(--text);
		font-size: 0.875rem;
		text-decoration: none;
	}
	.menu a:hover,
	.menu button:hover {
		background: var(--raised);
	}
	.menu a[aria-current] {
		background: color-mix(in srgb, var(--accent) 16%, transparent);
		color: var(--accent-tint);
	}
	.menu hr {
		width: 100%;
		margin: 4px 0;
		border: 0;
		border-top: 1px solid var(--rule);
	}
	/* On your card, Settings or Admin: its place on the rail. */
	.rail summary.avatar.on {
		outline: 2px solid var(--accent-tint);
		outline-offset: 4px;
	}
	.rail .avatar {
		box-shadow:
			0 0 0 2px var(--rail),
			0 0 0 4px color-mix(in srgb, var(--accent) 75%, transparent);
	}
	.badge {
		position: absolute;
		top: 3px;
		right: 7px;
		min-width: 16px;
		height: 16px;
		padding: 0 4px;
		box-sizing: border-box;
		border-radius: 999px;
		background: var(--alert);
		color: #fff;
		font-size: 10px;
		line-height: 16px;
		text-align: center;
	}

	.bell {
		display: grid;
		transform-origin: 50% 10%;
	}
	.bell.swing {
		animation: swing 2.6s ease-out both;
	}
	.badge.pop {
		animation: pop 150ms cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	@keyframes swing {
		0%,
		32%,
		100% {
			transform: rotate(0);
		}
		4% {
			transform: rotate(16deg);
		}
		9% {
			transform: rotate(-14deg);
		}
		14% {
			transform: rotate(10deg);
		}
		19% {
			transform: rotate(-6deg);
		}
		24% {
			transform: rotate(3deg);
		}
	}
	@keyframes pop {
		0% {
			transform: scale(0);
		}
		60% {
			transform: scale(1.35);
		}
		100% {
			transform: scale(1);
		}
	}
	@keyframes fade-in {
		from {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bell.swing {
			animation: none;
		}
		.badge.pop {
			animation: fade-in 150ms ease-out both;
		}
	}

	/* Subtle Hoenn War status strip above content */
	.war-strip {
		position: sticky;
		top: 0;
		z-index: 15;
		display: flex;
		justify-content: center;
		padding: 8px 16px;
		background: color-mix(in srgb, var(--bg) 86%, transparent);
		backdrop-filter: blur(8px);
		border-bottom: 1px solid var(--rule);
	}
	/* The turf map has its own, bigger bar. */
	.war-strip.own {
		display: none;
	}
	.war-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.65rem;
		height: 30px;
		padding: 0 0.85rem;
		border-radius: 999px;
		background: var(--sunk);
		border: 1px solid var(--border);
		text-decoration: none;
		font-size: 0.78rem;
		transition: border-color 120ms ease, background 120ms ease;
	}
	.war-pill:hover {
		border-color: var(--border-strong);
		background: var(--panel);
	}
	.war-label {
		padding-right: 0.5rem;
		border-right: 1px solid var(--border);
	}
	.war-m {
		color: var(--magma-tint);
	}
	.war-a {
		color: var(--aqua-tint);
	}
	.war-emb {
		--s: 16px;
	}
	.war-track {
		display: block;
		width: 132px;
	}
	.war-m,
	.war-a,
	.pct {
		display: inline-flex;
		align-items: center;
		gap: 0.3em;
		line-height: 1.2;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}
	.pct {
		gap: 0;
	}
	.war-tick {
		font-family: var(--font-label);
		font-size: 11px;
		color: var(--muted);
		padding-left: 0.5rem;
		border-left: 1px solid var(--border);
	}

	/* Mobile top bar & drawer */
	.top {
		display: none;
	}
	.brand {
		text-decoration: none;
		font-size: 1.05rem;
	}
	.burger {
		width: 44px;
		height: 44px;
		min-height: 44px;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--text-2);
	}
	.mob-bell {
		position: relative;
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		color: var(--text-2);
	}
	.mini-war {
		display: none;
		min-width: 0; /* the war bar gives way first when the Rookie chip joins the side chip */
	}
	@media (max-width: 429px) {
		.top.rookie .mini-war .num {
			display: none;
		}
	}
	.top .burger,
	.mob-bell {
		flex-shrink: 0;
	}
	.side-emb {
		--s: 28px;
		margin-inline: 8px; /* 44px wide like the burger: the war bar between them sits in the middle */
	}
	.mob-tabs {
		display: none;
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.shell:not(.playing):not(.locked) .content {
			padding-bottom: calc(60px + env(safe-area-inset-bottom));
		}
		.mob-tabs {
			position: fixed;
			left: 0;
			right: 0;
			bottom: 0;
			z-index: 25;
			display: grid;
			grid-template-columns: repeat(5, minmax(0, 1fr));
			padding: 4px max(4px, env(safe-area-inset-right)) max(6px, env(safe-area-inset-bottom)) max(4px, env(safe-area-inset-left));
			background: color-mix(in srgb, var(--rail) 94%, transparent);
			backdrop-filter: blur(12px);
			-webkit-backdrop-filter: blur(12px);
			border-top: 1px solid var(--border);
		}
		.mob-tabs a,
		.mob-tabs button {
			position: relative;
			min-height: 48px;
			padding: 4px 2px;
			border: 0;
			border-radius: 10px;
			background: transparent;
			display: flex;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			gap: 2px;
			color: var(--muted);
			font-size: 10px;
			font-weight: 600;
			text-decoration: none;
		}
		.mob-tabs a.on {
			color: var(--accent-tint);
		}
		.mob-tabs .tab-dot {
			position: absolute;
			top: 7px;
			right: calc(50% - 14px);
			width: 8px;
			height: 8px;
			border-radius: 50%;
			background: var(--alert);
			box-shadow: 0 0 6px var(--alert);
		}
	}
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px) {
		.shell {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto 1fr;
		}
		.rail-col {
			display: none;
		}
		.shell.locked {
			grid-template-rows: minmax(0, 1fr);
		}
		.shell.fixed {
			grid-template-rows: auto minmax(0, 1fr);
		}
		.top {
			position: sticky;
			top: 0;
			z-index: 20;
			min-height: 46px;
			box-sizing: border-box;
			padding: env(safe-area-inset-top) max(4px, env(safe-area-inset-right)) 0 max(4px, env(safe-area-inset-left));
			display: flex;
			align-items: center;
			gap: 6px;
			background: color-mix(in srgb, var(--bg) 86%, transparent);
			backdrop-filter: blur(8px);
			border-bottom: 1px solid var(--border);
		}
		.war-strip {
			display: none;
		}
		.mini-war {
			display: inline-flex;
			align-items: center;
			gap: 5px;
			font-size: 12px;
			text-decoration: none;
		}
		.mini-war .war-track {
			width: 64px;
			--war-h: 8px;
		}
	}

	/* /play on a phone or touch tablet (UX pass chunk 2; HANDHELD in handheld.svelte.ts): one screen.
	   Portrait: the war in the slim top bar, no strip, no bell. Landscape: no rail, no top bar; the pad has the menu. */
	@media (max-width: 767px), (pointer: coarse) and (max-width: 1024px), (max-height: 500px) and (max-width: 960px) {
		.shell.playing {
			height: 100svh;
			height: 100dvh;
			grid-template-rows: auto minmax(0, 1fr);
			overflow: hidden;
			overscroll-behavior: none;
		}
		.playing .war-strip,
		.playing .mob-bell,
		.playing .top .brand {
			display: none;
		}
		.mini-war {
			display: inline-flex;
			align-items: center;
			gap: 6px;
			font-size: 12px;
			text-decoration: none;
		}
		/* The whole width between the burger and the side's emblem: a camera over the middle hides the
		   front line, not the bar (in fullscreen it sits in the lens socket below). */
		.playing .top:not(.rookie) .mini-war {
			position: absolute;
			left: 54px;
			right: 54px;
			justify-content: center;
		}
		.mini-war .war-track {
			width: 72px;
			--war-h: 8px;
		}
		.playing .top:not(.rookie) .mini-war .war-track {
			flex: 1;
			position: relative;
		}
	}
	@media (display-mode: fullscreen) and ((max-width: 767px) or ((pointer: coarse) and (max-width: 1024px))) {
		/* Fullscreen puts the top bar under the front camera: a black socket at the bar's middle, the
		   halfway line, takes it in as the bar's lens. ponytail: assumes a camera centred over the bar
		   (punch-hole, Dynamic Island); an off-centre one just shows beside the socket. */
		/* The bar's row centres on the camera: the cutout's height is twice the camera's middle. No cutout
		   reported (inset 0: the camera is outside the page) keeps the whole 46px bar. */
		.playing .top:not(.rookie) .mini-war {
			top: 0;
			height: clamp(22px, max(env(safe-area-inset-top), calc(46px - env(safe-area-inset-top) * 100)), 46px);
		}
		/* On the mini-war, the same distance from both edges; the track is pushed by the two percentages. */
		.playing .top:not(.rookie) .mini-war::after {
			content: '';
			position: absolute;
			left: 50%;
			/* On the camera's middle (half the cutout), or the bar's when none is reported; free to hang
			   below the bar, as a punch-hole wider than the bar does. ponytail: --lens sized by eye for a
			   Pixel 10; tune it if a phone's hole shows around the socket. */
			top: max(calc(env(safe-area-inset-top) / 2), calc(23px - env(safe-area-inset-top) * 100));
			z-index: 4;
			width: var(--lens, 30px);
			height: var(--lens, 30px);
			translate: -50% -50%;
			border-radius: 50%;
			background: radial-gradient(circle at 35% 30%, #1d2533, #000 62%);
			box-shadow:
				0 0 0 2px color-mix(in srgb, var(--border-strong) 85%, #000),
				0 0 0 3.5px rgb(255 255 255 / 0.08),
				0 0 10px rgb(0 0 0 / 0.7);
			pointer-events: none;
		}
		/* A side at half the map or more: the lens rings in its colour. */
		.playing .top:not(.rookie) .mini-war[data-lead]::after {
			box-shadow:
				0 0 0 2px var(--lead),
				0 0 0 3.5px color-mix(in srgb, var(--lead) 35%, transparent),
				0 0 12px color-mix(in srgb, var(--lead) 70%, transparent);
			transition: box-shadow 0.6s;
		}
		.mini-war[data-lead='magma'] {
			--lead: var(--magma);
		}
		.mini-war[data-lead='aqua'] {
			--lead: var(--aqua);
		}
		/* Within 3 points of half the map: the ring swings between the two sides. */
		.playing .top:not(.rookie) .mini-war[data-fight]::after {
			animation: lens-fight 1.6s ease-in-out infinite alternate;
		}
	}
	@keyframes lens-fight {
		from {
			box-shadow:
				0 0 0 2px var(--magma),
				0 0 0 3.5px color-mix(in srgb, var(--magma) 35%, transparent),
				0 0 12px color-mix(in srgb, var(--magma) 70%, transparent);
		}
		to {
			box-shadow:
				0 0 0 2px var(--aqua),
				0 0 0 3.5px color-mix(in srgb, var(--aqua) 35%, transparent),
				0 0 12px color-mix(in srgb, var(--aqua) 70%, transparent);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.mini-war[data-fight]::after {
			animation: none !important;
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		/* /play shows no What now? panel in landscape (no room beside the game): no way to open it. */
		.whatnow-item {
			display: none;
		}
		.shell.playing {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: minmax(0, 1fr);
		}
		.playing .rail-col,
		.playing .top {
			display: none;
		}
	}

	@media (display-mode: fullscreen) {
		.top {
			padding-top: 0;
		}
		.drawer-in {
			padding-top: 12px;
			padding-left: 14px;
		}
	}

	/* Drawer (PPPPv2-inspired sleek borderless list + rich Trainer profile card) */
	.drawer {
		margin: 0;
		padding: 0;
		width: min(304px, 84vw);
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		border: 0;
		border-right: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		outline: none;
		overflow-y: auto; /* a landscape phone is shorter than the menu */
	}
	.drawer[open] {
		animation: slide-in var(--in);
	}
	.drawer::backdrop {
		background: var(--scrim);
	}
	@keyframes slide-in {
		from {
			transform: translateX(-100%);
		}
	}
	@keyframes fade-in {
		from {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.drawer[open] {
			animation-name: fade-in;
		}
	}
	.drawer-in {
		box-sizing: border-box;
		min-height: 100%;
		padding: max(14px, env(safe-area-inset-top)) 14px max(14px, env(safe-area-inset-bottom)) max(14px, env(safe-area-inset-left));
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.drawer-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 4px;
		font-size: 18px;
	}
	.drawer-sep {
		height: 1px;
		margin: 2px 10px;
		background: var(--rule);
		flex-shrink: 0;
	}
	.me {
		padding: 11px 10px 11px 12px;
		border-radius: 14px;
		display: flex;
		align-items: center;
		gap: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		color: inherit;
		text-decoration: none;
		transition: background 120ms ease, border-color 120ms ease;
	}
	.me:hover {
		background: var(--raised);
		border-color: var(--border-strong);
	}
	.me .avatar {
		width: 42px;
		height: 42px;
		font-size: 14px;
	}
	.me-info {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.me-name {
		font-size: 15px;
		line-height: 1.2;
		color: var(--text);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.me-sub {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 6px;
		font-size: 12px;
		line-height: 1.25;
	}
	.me-side {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-weight: 600;
	}
	.me-emb {
		--s: 14px;
	}
	.me-game {
		font-weight: 700;
	}
	.me-game[data-game='ruby'] {
		color: #f87171;
	}
	.me-game[data-game='sapphire'] {
		color: #38bdf8;
	}
	.me-game[data-game='emerald'] {
		color: #4ade80;
	}
	.me-tier {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 5px;
		font-size: 12px;
		line-height: 1.25;
		margin-top: 1px;
	}
	.me-tier .num {
		color: var(--text);
	}
	.me-title {
		white-space: normal;
	}
	.me-chev {
		flex-shrink: 0;
		color: var(--muted);
	}
	.rows {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.rows a,
	.rows button {
		position: relative;
		min-height: 40px;
		padding: 0 12px;
		border-radius: 10px;
		border: 0;
		background: transparent;
		display: flex;
		align-items: center;
		gap: 12px;
		color: var(--text-2);
		text-decoration: none;
		font-size: 14px;
		font-weight: 600;
		min-width: 0;
		transition: background 120ms ease, color 120ms ease;
	}
	.rows a:hover,
	.rows button:hover:not(:disabled) {
		background: rgb(255 255 255 / 0.04);
		color: var(--text);
	}
	.rows a span,
	.rows button span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.rows a :global(svg),
	.rows button :global(svg) {
		flex-shrink: 0;
		width: 18px;
		height: 18px;
		opacity: 0.85;
	}
	.rows button {
		width: 100%;
		justify-content: flex-start;
	}
	.rows a.on {
		background: color-mix(in srgb, var(--accent) 16%, transparent);
		color: var(--accent-tint);
	}
	.rows a.on :global(svg) {
		opacity: 1;
	}
	.rows .badge {
		position: static;
		margin-left: auto;
	}
	.drawer-foot {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding-top: 8px;
		border-top: 1px solid var(--rule);
	}
	.signout-btn {
		min-height: 40px;
		padding: 0 12px;
		border: 0;
		border-radius: 10px;
		background: transparent;
		display: inline-flex;
		align-items: center;
		gap: 12px;
		color: var(--text-2);
		font-size: 14px;
		font-weight: 600;
	}
	.signout-btn:hover {
		background: rgb(255 255 255 / 0.04);
		color: var(--text);
	}
	.ver {
		font-size: 12px;
		padding-right: 8px;
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.drawer {
			width: min(460px, 78vw);
		}
		.drawer-in {
			padding: 10px 14px max(10px, env(safe-area-inset-bottom));
			gap: 6px;
		}
		.drawer-head .burger {
			width: 36px;
			height: 36px;
			min-height: 36px;
		}
		.me {
			padding: 8px 10px;
		}
		.me .avatar {
			width: 36px;
			height: 36px;
		}
		.rows {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 2px 4px;
		}
		.rows a,
		.rows button {
			min-height: 34px;
			padding: 0 9px;
			font-size: 13px;
			gap: 8px;
		}
		.rows .whatnow-item {
			display: none;
		}
		.drawer-foot {
			padding-top: 4px;
		}
		.signout-btn {
			min-height: 34px;
			font-size: 13px;
		}
	}
	.link {
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--text-2);
		text-decoration: underline;
	}
</style>
