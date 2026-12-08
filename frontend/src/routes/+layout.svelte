<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import { afterNavigate, goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { icons } from '#lib/icons.ts';
	import { gameName, initials, sideName } from '#lib/names.ts';
	import { live } from '#lib/live.svelte.ts';
	import { badge } from '#lib/alerts.ts';
	import AlertBubbles from '#lib/AlertBubbles.svelte';

	let { children } = $props();
	let pib = $state<brain.Pib | null>(); // undefined while loading: keep the shell, no flash
	let run = $state<brain.Run | null>(null);
	let version = $state('');
	let menu: HTMLDialogElement | undefined = $state();

	brain.me().then((p) => (pib = p), () => (pib = null));
	brain.status().then((s) => (version = s.version), () => {});
	// The run changes on /start: read it again after every navigation (and close the phone menu).
	afterNavigate(() => {
		menu?.close();
		brain.run().then((r) => (run = r), () => {});
	});

	// Sign-in and the waiting page stand alone; every other page wears the shell.
	const bare = $derived(pib === null || page.url.pathname === '/' || page.url.pathname === '/pending');
	$effect(() => {
		if (pib === null && page.url.pathname !== '/' && page.url.pathname !== '/pending') goto('/', { replaceState: true });
	});
	// One live socket per tab while signed in (ghosts now; chat and the bell later).
	$effect(() => {
		if (!pib) return;
		live.start();
		return () => live.stop();
	});
	const nav = $derived([
		{ href: '/play', label: 'Play', d: icons.play },
		{ href: '/turf', label: 'Turf', d: icons.turf },
		{ href: '/team', label: 'Team', d: icons.team },
		{ href: '/scoreboard', label: 'Scores', d: icons.scores },
		{ href: '/alerts', label: 'Alerts', d: icons.bell },
		{ href: '/settings', label: 'Settings', d: icons.settings },
		...(pib?.role === 'admin' ? [{ href: '/admin', label: 'Admin', d: icons.admin }] : [])
	]);
	// /turf/littleroot lights Turf too.
	const here = (href: string) => page.url.pathname === href || page.url.pathname.startsWith(href + '/');

	async function signOut() {
		await brain.signOut();
		location.href = '/';
	}
</script>

{#snippet icon(d: string)}
	<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

{#snippet links()}
	{#each nav as it (it.href)}
		<a href={it.href} class:on={here(it.href)} aria-current={here(it.href) ? 'page' : undefined}
			>{@render icon(it.d)}<span>{it.label}</span>{#if it.href === '/alerts' && live.unread}<b class="badge">{badge(live.unread)}</b>{/if}</a
		>
	{/each}
	<!-- ponytail: Dex, Club and Live get their slots with their items; no empty buttons until then. Chat lives on /play. -->
{/snippet}

{#snippet wordmark()}
	<span class="wordmark">PPPP<span class="v">v</span><span class="three">3</span></span>
{/snippet}

{#if bare}
	{@render children()}
{:else}
	<div class="shell" data-side={run?.side}>
		<nav class="rail" aria-label="Main">
			<a class="p3" href="/play" aria-label="PPPPv3">P3</a>
			{@render links()}
			<span class="grow"></span>
			<button class="out" onclick={signOut}>{@render icon(icons.signOut)}<span>Sign out</span></button>
			{#if pib}<span class="avatar" title={pib.name}>{initials(pib.name)}</span>{/if}
		</nav>

		<header class="top">
			<button class="burger" aria-label="Menu" onclick={() => menu?.showModal()}>{@render icon(icons.menu)}</button>
			{@render wordmark()}
			<span class="grow"></span>
			<a class="bell" href="/alerts" aria-label="Alerts{live.unread ? `, ${live.unread} unread` : ''}"
				>{@render icon(icons.bell)}{#if live.unread}<b class="badge">{badge(live.unread)}</b>{/if}</a
			>
			{#if run}<span class="team">{run.side === 'magma' ? 'MAGMA' : 'AQUA'}</span>{/if}
		</header>

		<!-- Esc and the backdrop close it (native dialog); a click on the backdrop lands on the dialog itself. -->
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
		<dialog class="drawer" bind:this={menu} aria-label="Menu" onclick={(e) => e.target === menu && menu.close()}>
			<div class="drawer-in">
				<div class="drawer-head">
					{@render wordmark()}
					<button class="burger" aria-label="Close menu" onclick={() => menu?.close()}>{@render icon(icons.close)}</button>
				</div>
				{#if pib}
					<div class="me">
						<span class="avatar">{initials(pib.name)}</span>
						<span><b>{pib.name}</b>{#if run}<small>{sideName[run.side]} · {gameName[run.game]}</small>{/if}</span>
					</div>
				{/if}
				<nav class="rows" aria-label="Main">{@render links()}</nav>
				<span class="grow"></span>
				<footer>
					<button class="link" onclick={signOut}>Sign out</button>
					<span class="muted">v{version}</span>
				</footer>
			</div>
		</dialog>

		<div class="content">{@render children()}</div>
		<AlertBubbles />
	</div>
{/if}

<style>
	.shell {
		min-height: 100svh;
		min-height: 100dvh;
		display: grid;
		grid-template-columns: 72px minmax(0, 1fr);
	}
	.content {
		min-width: 0;
	}
	.grow {
		flex: 1;
	}
	.rail {
		position: sticky;
		top: 0;
		height: 100svh;
		height: 100dvh;
		box-sizing: border-box;
		padding: 16px 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		background: var(--rail);
		border-right: 1px solid var(--border);
	}
	.p3 {
		width: 44px;
		height: 44px;
		margin-bottom: 14px;
		border-radius: 14px;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--bg);
		font-family: var(--font-display);
		font-size: 16px;
		text-decoration: none;
	}
	.rail a:not(.p3),
	.out {
		width: 60px;
		min-height: 0;
		padding: 8px 0 6px;
		border: 0;
		border-radius: 12px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		color: var(--muted);
		font-size: 10px;
		font-weight: 500;
		text-decoration: none;
	}
	.rail a.on,
	.rows a.on {
		color: var(--accent-tint);
		background: color-mix(in srgb, var(--accent) 16%, transparent);
	}
	.avatar {
		width: 40px;
		height: 40px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
		font-size: 13px;
	}
	.rail .avatar {
		margin-top: 6px;
		box-shadow:
			0 0 0 3px var(--rail),
			0 0 0 5px var(--accent);
	}

	/* Phones: a top bar and a drawer instead of the rail. */
	.top {
		display: none;
	}
	.burger {
		width: 44px;
		height: 44px;
		padding: 0;
		border: 0;
		color: var(--text-2);
	}
	@media (max-width: 767px) {
		.shell {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto 1fr;
		}
		.rail {
			display: none;
		}
		.top {
			position: sticky;
			top: 0;
			z-index: 10;
			height: 56px;
			box-sizing: border-box;
			padding: 0 8px 0 4px;
			display: flex;
			align-items: center;
			gap: 8px;
			background: var(--bg);
			border-bottom: 1px solid var(--border);
		}
		.top .wordmark {
			font-size: 18px;
		}
	}
	.rail a,
	.rows a,
	.bell {
		position: relative;
	}
	.badge {
		position: absolute;
		top: 2px;
		left: calc(50% + 4px);
		min-width: 16px;
		height: 16px;
		padding: 0 4px;
		box-sizing: border-box;
		border-radius: 8px;
		background: var(--alert);
		color: var(--text);
		font-family: var(--font-num);
		font-size: 11px;
		line-height: 16px;
		text-align: center;
	}
	.rows .badge {
		position: static;
	}
	.bell {
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		color: var(--text-2);
	}
	.team {
		height: 30px;
		padding: 0 10px;
		border-radius: 999px;
		display: flex;
		align-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-family: var(--font-display);
		font-size: 12px;
	}
	.drawer {
		margin: 0;
		padding: 0;
		width: min(312px, 85vw);
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		border: 0;
		border-right: 1px solid var(--border);
		background: #121424;
		color: var(--text);
	}
	.drawer[open] {
		animation: slide-in var(--in);
	}
	.drawer::backdrop {
		background: rgb(5 6 12 / 0.6);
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
		height: 100%;
		padding: 18px 14px 16px;
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.drawer-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		font-size: 22px;
	}
	.me {
		padding: 14px;
		border-radius: 16px;
		display: flex;
		align-items: center;
		gap: 12px;
		background: var(--accent-deep);
	}
	.me .avatar {
		width: 48px;
		height: 48px;
	}
	.me small {
		display: block;
		font-size: 12px;
		color: var(--accent-tint);
	}
	.rows {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.rows a {
		height: 44px;
		padding: 0 12px;
		border-radius: 10px;
		display: flex;
		align-items: center;
		gap: 14px;
		color: var(--text);
		font-size: 15px;
		text-decoration: none;
	}
	footer {
		display: flex;
		justify-content: space-between;
		align-items: center;
		font-size: 13px;
	}
	.link {
		padding: 0;
		border: 0;
		color: var(--text-2);
		text-decoration: underline;
	}
</style>
