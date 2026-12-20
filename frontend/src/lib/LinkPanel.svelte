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
	const KINDS: { kind: LinkKind; name: string; players: string; max: number; line: string }[] = [
		{ kind: 'trade', name: 'Trade', players: '2P', max: 2, line: 'Swap Pokémon at the Trade Center.' },
		{ kind: 'battle', name: 'Single Battle', players: '2P', max: 2, line: 'One on one in the Colosseum.' },
		{ kind: 'multi', name: 'Multi Battle', players: '4P', max: 4, line: 'Two on two, a partner each.' },
		{ kind: 'mix', name: 'Record Corner', players: '2–4P', max: 4, line: 'Mix records: news, TV, secret bases.' }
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

<dialog bind:this={dialog} class="link-dialog hp-dialog" aria-labelledby="link-h" onclose={() => (open = false)}>
	<header class="head hp-head">
		<h2 id="link-h">Cable Club</h2>
		<button type="button" class="hp-x" aria-label="Close" onclick={() => (open = false)}>×</button>
	</header>

	{#if err}<p class="err" role="alert">{err}</p>{/if}

	{#if data.session}
		<section class="live">
			<p class="state"><i class="led on"></i>Linked · {nameOf(data.session.kind)}</p>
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
			<p class="state"><i class="led wait"></i>{nameOf(r.kind)} · waiting <span class="num">{r.members.length}/{r.maxPlayers}</span></p>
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
							<span class="name">{nameOf(r.kind)}</span>
							<span class="who">{r.members.map((m) => m.handle || `#${m.pib}`).join(', ')}</span>
							<span class="num">{r.members.length}/{r.maxPlayers}</span>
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
						<span class="name">{k.name}</span>
						<span class="who">{k.line}</span>
						<span class="num">{k.players}</span>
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
		margin-bottom: 6px;
	}
	.head h2 {
		margin: 0;
		font-size: 1.05rem;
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
		grid-template-columns: 14px auto 1fr auto auto;
		align-items: baseline;
		column-gap: 8px;
		padding: 11px 4px;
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
	.name {
		font-weight: 600;
	}
	.who {
		font-size: 0.8rem;
		color: var(--text-2);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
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
