<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	import { onMount, untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { Invasion, LinkInvite, LinkKind, LinkState, Person } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';
	import { invasionLine, inviteLine } from '#lib/hostline.ts';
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

	// Playing with someone picked from their name (a teammate's tag, their trainer card): the dialog
	// opens on the rooms to invite them to, or on inviting them into the room you are in.
	let target = $state<{ pib: number; handle: string } | null>(null);
	export function offer(p: { pib: number; handle: string }) {
		target = p.pib === me ? null : p;
		open = true;
	}
	$effect(() => {
		if (!open) target = null;
	});

	// Inviting into your room: the online Pibs not in it, and who you already asked (per room).
	let picking = $state(false);
	let everyone = $state<Person[]>([]);
	let asked = $state<{ room: string; pibs: number[] }>({ room: '', pibs: [] });
	const askedNow = $derived(asked.room === data.room?.id ? asked.pibs : []);
	const candidates = $derived(
		everyone.filter((p) => p.online && p.pib !== me && !data.room?.members.some((m) => m.pib === p.pib))
	);
	async function pick() {
		picking = !picking;
		if (picking) everyone = await brain.people().catch(() => []);
	}
	async function invite(p: { pib: number; handle: string }) {
		await runAction(() => brain.inviteToRoom(p.pib), `Invited ${p.handle}`);
		if (!err && data.room) asked = { room: data.room.id, pibs: [...askedNow, p.pib] };
	}
	// A room for the picked Pib, and the invite into it; a refused invite takes the room back.
	async function openWith(kind: LinkKind, max: number) {
		const t = target;
		if (!t) return;
		await runAction(async () => {
			await brain.createLinkRoom(kind, max);
			try {
				await brain.inviteToRoom(t.pib);
			} catch (e) {
				await brain.leaveLinkRoom().catch(() => {});
				throw e;
			}
		}, `Invited ${t.handle} to a ${nameOf(kind)}`);
		if (!err) target = null;
	}

	// Invites to you: a card each (the oldest first), until answered or a minute passes.
	const invites = $derived<LinkInvite[]>(data.invites ?? []);
	$effect(() => {
		if (!invites.length) return;
		const next = Math.min(...invites.map((i) => Date.parse(i.expiresAt))) - Date.now();
		const t = setTimeout(refresh, Math.max(0, next) + 250);
		return () => clearTimeout(t);
	});
	async function answer(i: LinkInvite, accept: boolean) {
		await runAction(() => brain.respondInvite(i.id, accept), accept ? `Joined ${i.fromHandle}'s ${nameOf(i.kind)}` : undefined);
		if (accept && !err) open = true;
	}
	// Answers to the invites you sent (only those arriving while this page is open).
	let seenReply = untrack(() => live.inviteReply?.n ?? 0);
	$effect(() => {
		const r = live.inviteReply;
		if (!r || r.n <= seenReply) return;
		seenReply = r.n;
		const who = r.invite.toHandle || 'They';
		ontoast?.(r.accepted ? `${who} joined your ${nameOf(r.invite.kind)}` : `${who} said no to your ${nameOf(r.invite.kind)}`);
	});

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

<div class="banners">
{#each invites.slice(0, 1) as i (i.id)}
	<div role="alert">
		<HostCard line={inviteLine({ from: i.fromHandle, room: nameOf(i.kind), seats: i.seats, max: i.maxPlayers }, live.hello?.me.side)}>
			{#snippet actions()}
				<button type="button" class="pill primary" disabled={busy} onclick={() => answer(i, true)}>Join</button>
				<button type="button" class="pill" disabled={busy} onclick={() => answer(i, false)}>Decline</button>
			{/snippet}
		</HostCard>
	</div>
{/each}
{#if pendingInvasion && me !== null}
	{@const invaded = pendingInvasion.target === me}
	<div role="alert">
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
</div>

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
			<h2 id="link-h"><i class="ball" aria-hidden="true"></i>Cable Club</h2>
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
				{#if r.members.length < r.maxPlayers}
					{#if target && !r.members.some((m) => m.pib === target?.pib)}
						{@const t = target}
						<button type="button" class="pill primary" disabled={busy || askedNow.includes(t.pib)} onclick={() => invite(t)}>
							{askedNow.includes(t.pib) ? `Invited ${t.handle}` : `Invite ${t.handle}`}
						</button>
					{/if}
					<button type="button" class="pill" aria-expanded={picking} onclick={pick}>Invite…</button>
				{/if}
				<button type="button" class="pill" disabled={busy} onclick={() => runAction(() => brain.leaveLinkRoom())}>Leave</button>
			</div>
			{#if picking && r.members.length < r.maxPlayers}
				<h3>Online now</h3>
				{#if candidates.length === 0}
					<p class="hint">Nobody else is online right now.</p>
				{:else}
					<ul class="pick">
						{#each candidates as p (p.pib)}
							{@const sent = askedNow.includes(p.pib)}
							<li>
								<b style:color={inkOf({ pib: p.pib, side: p.side })}>{p.handle}</b>
								<button type="button" class="pill" disabled={busy || sent} onclick={() => invite({ pib: p.pib, handle: p.handle })}>
									{sent ? 'Invited' : 'Invite'}
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			{/if}
		</section>
	{:else if target}
		{@const t = target}
		<h3>Invite {t.handle} to</h3>
		<ul class="menu">
			{#each KINDS as k (k.kind)}
				<li>
					<button type="button" disabled={busy} onclick={() => openWith(k.kind, k.max)}>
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
		<p class="hint">They get a minute to answer. <button type="button" class="link" onclick={() => (target = null)}>Show every room</button></p>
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
	/* Invites and the invasion prompt: the host's compact panel (HostCard), top centre over everything. */
	.banners {
		position: fixed;
		top: max(12px, env(safe-area-inset-top));
		left: 50%;
		translate: -50% 0;
		z-index: 60;
		width: min(440px, calc(100vw - 24px));
		display: flex;
		flex-direction: column;
		gap: 8px;
		pointer-events: none;
	}
	.banners > * {
		pointer-events: auto;
	}
	.pick {
		list-style: none;
		margin: 0;
		padding: 0;
		max-height: 220px;
		overflow-y: auto;
	}
	.pick li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		padding: 7px 4px;
	}
	.pick li + li {
		border-top: 1px solid var(--border);
	}
	.link {
		padding: 0;
		border: 0;
		background: none;
		color: var(--accent-tint);
		font: inherit;
		text-decoration: underline;
		cursor: pointer;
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
	/* The title as the sign over a Pokémon Center's 2F counter: a plate with a red top edge and a Poké Ball. */
	.head h2 {
		display: flex;
		align-items: center;
		gap: 10px;
		margin: 0;
		padding: 8px 14px;
		border-radius: 8px;
		border-top: 4px solid #e04a3a;
		background: linear-gradient(color-mix(in srgb, var(--text) 7%, var(--panel)), var(--sunk));
		font-size: 0.95rem;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.22em;
		line-height: 1.2;
	}
	.ball {
		flex: none;
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: linear-gradient(#e04a3a 45%, #1b1b1f 45% 55%, #f4f1e8 55%);
		box-shadow: 0 0 0 1.5px #1b1b1f;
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
