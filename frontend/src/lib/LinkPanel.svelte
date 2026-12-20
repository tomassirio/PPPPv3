<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	import { onMount } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { Invasion, LinkKind, LinkState } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { invasionLine } from '#lib/hostline.ts';
	import HostCard from '#lib/HostCard.svelte';

	// state: the lobby as last read, bound by /play for the Cable Club button's badge.
	let {
		open = $bindable(false),
		state: data = $bindable({ rooms: [] }),
		ontoast
	}: { open: boolean; state?: LinkState; ontoast?: (msg: string) => void } = $props();

	let dialog: HTMLDialogElement | undefined = $state();
	let err = $state('');
	let busy = $state(false);

	const me = $derived(live.hello?.me.pib ?? null);
	const pendingInvasion = $derived<Invasion | null>(
		live.invasion?.status === 'pending' ? live.invasion : data.invasion?.status === 'pending' ? data.invasion : null
	);

	// The four rooms the Cable Club counter offers, in its own order. Multi and Mix take up to 4.
	const KINDS: { kind: LinkKind; name: string; min: number; max: number; line: string }[] = [
		{ kind: 'trade', name: 'Trade', min: 2, max: 2, line: 'Swap Pokémon at the Trade Center.' },
		{ kind: 'battle', name: 'Single Battle', min: 2, max: 2, line: 'One on one in the Colosseum.' },
		{ kind: 'multi', name: 'Multi Battle', min: 4, max: 4, line: 'Two on two, a partner each.' },
		{ kind: 'mix', name: 'Record Corner', min: 2, max: 4, line: 'Mix records: news, TV, secret bases.' }
	];
	const nameOf = (k: string) => KINDS.find((x) => x.kind === k)?.name ?? k;

	export async function refresh() {
		try {
			data = await brain.linkState();
		} catch {
			// ignore background refresh errors
		}
	}

	$effect(() => {
		void live.linkTick;
		refresh();
	});

	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			err = '';
			refresh();
			dialog.showModal();
		} else if (!open && dialog.open) {
			dialog.close();
		}
	});

	onMount(() => {
		refresh();
	});

	async function runAction(fn: () => Promise<unknown>, okMsg?: string) {
		if (busy) return;
		busy = true;
		err = '';
		try {
			await fn();
			await refresh();
			if (okMsg) ontoast?.(okMsg);
		} catch (e) {
			err = e instanceof Error ? e.message : 'Something went wrong';
		} finally {
			busy = false;
		}
	}
</script>

{#if pendingInvasion && me !== null}
	{@const invaded = pendingInvasion.target === me}
	<div class="inv-banner" role="alert">
		<HostCard
			line={invasionLine(
				{ invaded, who: invaded ? pendingInvasion.invaderHandle : pendingInvasion.targetHandle, map: pendingInvasion.map },
				live.hello?.me.side
			)}
		>
			{#snippet actions()}
				{#if invaded}
					<button type="button" class="pill primary" disabled={busy} onclick={() => runAction(() => brain.respondInvasion(pendingInvasion.id, true), 'Link cable plugged!')}>
						Accept Battle
					</button>
					<button type="button" class="pill" disabled={busy} onclick={() => runAction(() => brain.respondInvasion(pendingInvasion.id, false))}>
						Decline
					</button>
				{/if}
			{/snippet}
		</HostCard>
	</div>
{/if}

<!-- Seats as little pixel people: solid ones filled (or needed), faded ones open (or optional). -->
{#snippet people(solid: number, total: number, label: string)}
	<span class="people">
		<svg viewBox="0 0 {total * 8 - 2} 10" style:width="{(total * 8 - 2) * 1.8}px" shape-rendering="crispEdges" aria-hidden="true">
			{#each Array.from({ length: total }, (_, i) => i) as i (i)}
				<path class:open={i >= solid} transform="translate({i * 8} 0)" d="M2 0h2v1h1v2H4v1H2V3H1V1h1zM1 5h4v1h1v4H0V6h1z" />
			{/each}
		</svg>
		<span class="sr-only">{label}</span>
	</span>
{/snippet}

{#snippet ball(x: number, y: number, big: boolean)}
	<g transform="translate({x} {y})">
		{#if big}
			<path fill="#1b1b1f" d="M4 0h4v1h2v1h1v2h1v4h-1v2h-1v1H8v1H4v-1H2v-1H1V8H0V4h1V2h1V1h2z" />
			<path fill="#e04a3a" d="M4 1h4v1H4zM2 2h8v2H2zM1 4h3v1H1zM8 4h3v1H8z" />
			<path fill="#f4f1e8" d="M1 7h3v1H1zM8 7h3v1H8zM2 8h8v2H2zM4 10h4v1H4zM5 5h2v2H5z" />
		{:else}
			<path fill="#1b1b1f" d="M2 0h4v1h1v1h1v4H7v1H6v1H2V7H1V6H0V2h1V1h1z" />
			<path fill="#e04a3a" d="M2 1h4v1h1v1H1V2h1z" />
			<path fill="#f4f1e8" d="M1 5h6v1H6v1H2V6H1zM3 3h2v1H3z" />
		{/if}
	</g>
{/snippet}

<!-- Pixel icons for the counter's rooms (game things get pixel icons, the app's own line icons). -->
{#snippet kindIcon(kind: string)}
	<svg class="kind" viewBox="0 0 16 12" shape-rendering="crispEdges" aria-hidden="true">
		{#if kind === 'trade'}
			<path fill="var(--accent-tint)" d="M3 2h7v2H3zM10 0h1v6h-1zM11 1h1v4h-1zM12 2h1v2h-1z" />
			<path fill="currentColor" d="M6 7h7v2H6zM5 5h1v6H5zM4 6h1v4H4zM3 7h1v2H3z" />
		{:else if kind === 'battle'}
			{@render ball(2, 0, true)}
		{:else if kind === 'multi'}
			{@render ball(1, 4, false)}{@render ball(7, 0, false)}
		{:else}
			<path fill="#55555f" d="M6 0h4v1h2v1h1v2h1v4h-1v2h-1v1h-2v1H6v-1H4v-1H3V8H2V4h1V2h1V1h2z" />
			<path fill="#33333b" d="M6 2h4v1h1v1h1v4h-1v1h-1v1H6V9H5V8H4V4h1V3h1z" />
			<path fill="#9a9aa6" d="M5 2h2v1H5zM4 3h1v2H4z" />
			<path fill="var(--accent)" d="M6 4h4v4H6z" />
			<path fill="#1b1b1f" d="M7 5h2v2H7z" />
		{/if}
	</svg>
{/snippet}

<dialog bind:this={dialog} class="link-dialog hp-dialog" aria-labelledby="link-h" onclose={() => (open = false)}>
	<header class="head hp-head">
		<div class="title">
			<span class="badge" aria-hidden="true">
				<!-- A GBA link cable's plug, pixel art like the rooms' icons. -->
				<svg viewBox="0 0 16 16" shape-rendering="crispEdges">
					<path fill="#2a2733" d="M4 0h8v3h2v8h-1v1h-1v1H4v-1H3v-1H2V3h2z" />
					<path fill="#8a85a6" d="M7 13h2v3H7z" />
					<path fill="#d9d6e6" d="M5 1h6v2H5z" />
					<path fill="#9b96b5" d="M3 4h10v6h-1v1H4v-1H3z" />
					<path fill="#c9c5dc" d="M3 4h10v1H3z" />
					<path fill="#6c6785" d="M6 6h4v1H6zM6 8h4v1H6z" />
				</svg>
			</span>
			<h2 id="link-h">Cable Club</h2>
			{#if data.session}<span class="chip on">Linked</span>
			{:else if data.room}<span class="chip">Waiting</span>
			{:else if data.rooms.length}<span class="chip">{data.rooms.length} open</span>{/if}
		</div>
		<button type="button" class="hp-x" aria-label="Close" onclick={() => (open = false)}>×</button>
	</header>

	{#if err}<p class="err" role="alert">{err}</p>{/if}

	{#if data.session}
		<section class="live">
			<p class="state"><i class="led on"></i>{@render kindIcon(data.session.kind)}Linked · {nameOf(data.session.kind)}</p>
			<ul class="slots">
				{#each data.session.members as m (m.pib)}
					<li><span class="num">P{m.slot + 1}</span><b style:color={inkOf(m)}>{m.handle || `Pib #${m.pib}`}</b></li>
				{/each}
			</ul>
			<p class="hint">Go up to the Cable Club counter on any Pokémon Center's 2F together. Fast forward is off while linked.</p>
			<div class="btns">
				<button type="button" class="pill danger" disabled={busy} onclick={() => runAction(() => brain.unplugLink(), 'Cable unplugged')}>Unplug cable</button>
			</div>
		</section>
	{:else if data.room}
		{@const r = data.room}
		<section class="live">
			<p class="state"><i class="led wait"></i>{@render kindIcon(r.kind)}{nameOf(r.kind)} · waiting {@render people(r.members.length, r.maxPlayers, `${r.members.length} of ${r.maxPlayers} players`)}</p>
			<ul class="slots">
				{#each Array.from({ length: r.maxPlayers }, (_, i) => r.members[i]) as m, i (i)}
					<li class:empty={!m}>
						<span class="num">P{i + 1}</span>
						{#if m}<b style:color={inkOf(m)}>{m.handle || `Pib #${m.pib}`}</b>{#if m.pib === r.host}<span class="role">host</span>{/if}
						{:else}<span class="role">open seat</span>{/if}
					</li>
				{/each}
			</ul>
			<div class="btns">
				{#if r.host === me}
					<button type="button" class="pill primary" disabled={busy || r.members.length < 2} onclick={() => runAction(() => brain.startLinkRoom(), 'Link cable plugged!')}>
						Plug cable
					</button>
				{/if}
				<button type="button" class="pill" disabled={busy} onclick={() => runAction(() => brain.leaveLinkRoom())}>Leave</button>
			</div>
		</section>
	{:else}
		{#if data.rooms.length}
			<h3>Waiting for you</h3>
			<ul class="menu">
				{#each data.rooms as r (r.id)}
					{@const full = r.members.length >= r.maxPlayers}
					<li>
						<button type="button" disabled={busy || full} onclick={() => runAction(() => brain.joinLinkRoom(r.id))}>
							{@render kindIcon(r.kind)}
							<span class="text">
								<span class="name">{nameOf(r.kind)}</span>
								<span class="who">{r.members.map((m) => m.handle || `#${m.pib}`).join(', ')}</span>
							</span>
							{@render people(r.members.length, r.maxPlayers, `${r.members.length} of ${r.maxPlayers} players`)}
							<span class="go">{full ? 'Full' : 'Join'}</span>
						</button>
					</li>
				{/each}
			</ul>
		{/if}
		<h3>Open a room</h3>
		<ul class="menu">
			{#each KINDS as k (k.kind)}
				<li>
					<button type="button" disabled={busy} onclick={() => runAction(() => brain.createLinkRoom(k.kind, k.max))}>
						{@render kindIcon(k.kind)}
						<span class="text">
							<span class="name">{k.name}</span>
							<span class="who">{k.line}</span>
						</span>
						{@render people(k.min, k.max, k.min === k.max ? `${k.max} players` : `${k.min} to ${k.max} players`)}
					</button>
				</li>
			{/each}
		</ul>
	{/if}
</dialog>

<style>
	/* The invasion prompt: the host's compact panel (HostCard), top centre over everything. */
	.inv-banner {
		position: fixed;
		top: max(12px, env(safe-area-inset-top));
		left: 50%;
		translate: -50% 0;
		z-index: 60;
		width: min(440px, calc(100vw - 24px));
	}
	.link-dialog {
		width: min(480px, calc(100vw - 24px));
		max-height: 85dvh;
		padding: 18px 20px 20px;
	}
	.head {
		align-items: center;
		margin-bottom: 4px;
	}
	.title {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.badge {
		flex: none;
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		border-radius: 12px;
		background: color-mix(in srgb, var(--accent) 16%, transparent);
		border: 1px solid color-mix(in srgb, var(--accent) 35%, transparent);
	}
	.badge svg {
		width: 28px;
		height: 28px;
	}
	/* The title in the game's voice: pixel letters with the GBA font's drop shadow. */
	.head h2 {
		margin: 0;
		font-family: var(--font-pixel);
		font-size: 1.25rem;
		font-weight: 400;
		letter-spacing: 0.03em;
		line-height: 1.2;
		text-shadow: 2px 2px 0 color-mix(in srgb, var(--accent) 45%, transparent);
	}
	.chip {
		padding: 3px 9px;
		border-radius: 999px;
		font-size: 0.74rem;
		font-weight: 600;
		color: var(--accent-tint);
		background: color-mix(in srgb, var(--accent) 14%, transparent);
		border: 1px solid color-mix(in srgb, var(--accent) 35%, transparent);
	}
	.chip.on {
		color: #fff;
		background: var(--accent);
		border-color: transparent;
	}
	h3 {
		margin: 16px 0 4px;
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--text-2);
	}
	.err {
		margin: 8px 0;
		padding: 8px 10px;
		border-radius: 8px;
		background: rgba(209, 73, 91, 0.2);
		border: 1px solid #d1495b;
		font-size: 0.85rem;
	}
	/* The counter's menu: rows with dividers, the game's ▶ cursor on the one under the pointer or focus. */
	.menu {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.menu li + li {
		border-top: 1px solid var(--border);
	}
	.menu button {
		width: 100%;
		display: grid;
		grid-template-columns: 12px 32px 1fr auto auto;
		align-items: center;
		column-gap: 12px;
		padding: 12px 6px 12px 2px;
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.menu button::before {
		content: '▶';
		font-size: 0.7rem;
		color: var(--accent-tint);
		opacity: 0;
	}
	.menu button:not(:disabled):hover::before,
	.menu button:focus-visible::before {
		opacity: 1;
	}
	.menu button:focus-visible {
		outline: 2px solid var(--accent);
		outline-offset: -2px;
		border-radius: 6px;
	}
	.menu button:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.people {
		display: inline-flex;
		align-items: center;
		color: var(--text-2);
	}
	.people svg {
		height: 18px;
		fill: currentColor;
	}
	.people .open {
		opacity: 0.3;
	}
	.kind {
		width: 32px;
		height: 24px;
		align-self: center;
		image-rendering: pixelated;
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	.name {
		font-size: 0.95rem;
		font-weight: 600;
	}
	.who {
		font-size: 0.8rem;
		line-height: 1.35;
		color: var(--text-2);
	}
	.num {
		font-family: var(--font-pixel);
		font-size: 0.72rem;
		color: var(--text-2);
	}
	.go {
		font-size: 0.8rem;
		font-weight: 600;
		color: var(--accent-tint);
	}
	.live {
		margin-top: 10px;
	}
	.state .kind {
		width: 24px;
		height: 18px;
	}
	.state {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 0 0 8px;
		font-weight: 600;
	}
	.led {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--text-2);
	}
	.led.on {
		background: var(--accent);
		box-shadow: 0 0 6px var(--accent);
	}
	.led.wait {
		background: var(--accent);
		animation: led 1.6s ease-in-out infinite;
	}
	@keyframes led {
		50% {
			opacity: 0.25;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.led.wait {
			animation: none;
		}
	}
	.slots {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.slots li {
		display: flex;
		align-items: baseline;
		gap: 10px;
		padding: 8px 4px;
		font-size: 0.88rem;
	}
	.slots li + li {
		border-top: 1px solid var(--border);
	}
	.slots li.empty {
		opacity: 0.55;
	}
	.role,
	.hint {
		font-size: 0.8rem;
		color: var(--text-2);
	}
	.hint {
		margin: 10px 0 0;
	}
	.btns {
		display: flex;
		gap: 8px;
		margin-top: 14px;
	}
	.pill {
		padding: 6px 12px;
		border-radius: 999px;
		border: 1px solid var(--line, rgba(255, 255, 255, 0.2));
		background: rgba(255, 255, 255, 0.08);
		color: inherit;
		font-size: 0.82rem;
		cursor: pointer;
	}
	.pill.primary {
		background: var(--accent, #2e8b57);
		border-color: transparent;
		color: #fff;
	}
	.pill.danger {
		background: #b8333a;
		border-color: transparent;
		color: #fff;
	}
	.pill:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
</style>
