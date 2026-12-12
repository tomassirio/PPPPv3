<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	import { onMount } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { Ghost, Invasion, LinkKind, LinkState } from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';

	let { open = $bindable(false), ontoast }: { open: boolean; ontoast?: (msg: string) => void } = $props();

	let dialog: HTMLDialogElement | undefined = $state();
	let data = $state<LinkState>({ rooms: [] });
	let kind = $state<LinkKind>('battle');
	let maxPlayers = $state(4);
	let err = $state('');
	let busy = $state(false);

	const me = $derived(live.hello?.me.pib ?? null);
	const canInvade = $derived(!!(live.here?.you.ow && live.here?.you.free) && !data.session);
	const nearby = $derived(live.here?.pibs ?? []);
	const pendingInvasion = $derived<Invasion | null>(
		live.invasion?.status === 'pending' ? live.invasion : data.invasion?.status === 'pending' ? data.invasion : null
	);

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

	export function triggerInvade(g: Ghost) {
		return runAction(() => brain.invadePib(g.pib, 'live'), `Challenged ${g.handle} on the map`);
	}

	function kindLabel(k: string): string {
		switch (k) {
			case 'trade':
				return 'Trade (2p)';
			case 'battle':
				return '1v1 Battle (2p)';
			case 'multi':
				return 'Multi Battle (2–4p)';
			case 'mix':
				return 'Mix Records (2–4p)';
			case 'invasion':
				return 'Map Invasion';
			default:
				return k;
		}
	}
</script>

{#if pendingInvasion && me !== null}
	<div class="inv-banner" role="alert">
		{#if pendingInvasion.target === me}
			<p class="inv-title">
				<b>{pendingInvasion.invaderHandle || 'A trainer'}</b> invaded you on {pendingInvasion.map.replace(/_/g, ' ')}!
			</p>
			<div class="inv-actions">
				<button type="button" class="pill primary" disabled={busy} onclick={() => runAction(() => brain.respondInvasion(pendingInvasion.id, true), 'Link cable plugged!')}>
					Accept Battle
				</button>
				<button type="button" class="pill" disabled={busy} onclick={() => runAction(() => brain.respondInvasion(pendingInvasion.id, false))}>
					Decline
				</button>
			</div>
		{:else}
			<p class="inv-title">
				Invading <b>{pendingInvasion.targetHandle || 'trainer'}</b>… waiting for response
			</p>
		{/if}
	</div>
{/if}

<dialog bind:this={dialog} class="link-dialog" onclose={() => (open = false)}>
	<header class="head">
		<div>
			<h2>Cable Club &amp; Map Invasions</h2>
			<p class="sub">2–4 player GBA Link Cable across pods, or challenge a nearby ghost on your map.</p>
		</div>
		<button type="button" class="close" aria-label="Close" onclick={() => (open = false)}>×</button>
	</header>

	{#if err}<p class="err" role="alert">{err}</p>{/if}

	{#if data.session}
		<section class="card active">
			<div class="row">
				<b>Connected · {kindLabel(data.session.kind)}</b>
				<button type="button" class="pill danger" disabled={busy} onclick={() => runAction(() => brain.unplugLink(), 'Cable unplugged')}>
					Unplug Cable
				</button>
			</div>
			<p class="hint">Walk up to the Cable Club counter in any Pokémon Center (2F) together. Fast-forward is paused while linked.</p>
			<ul class="slots">
				{#each data.session.members as m (m.pib)}
					<li data-side={m.side}>
						<span class="slot-num">P{m.slot + 1}</span>
						<b style:color={inkOf(m)}>{m.handle || `Pib #${m.pib}`}</b>
						<span class="role">{m.slot === 0 ? 'Master' : 'Slave'}</span>
					</li>
				{/each}
			</ul>
		</section>
	{:else if data.room}
		<section class="card">
			<div class="row">
				<b>Your Room · {kindLabel(data.room.kind)} ({data.room.members.length}/{data.room.maxPlayers})</b>
				<div class="btns">
					{#if data.room.host === me}
						<button
							type="button"
							class="pill primary"
							disabled={busy || data.room.members.length < 2}
							onclick={() => runAction(() => brain.startLinkRoom(), 'Link cable plugged!')}
						>
							Plug Cable ({data.room.members.length}p)
						</button>
					{/if}
					<button type="button" class="pill" disabled={busy} onclick={() => runAction(() => brain.leaveLinkRoom())}>Leave</button>
				</div>
			</div>
			<ul class="slots">
				{#each data.room.members as m (m.pib)}
					<li data-side={m.side}>
						<span class="slot-num">P{m.slot + 1}</span>
						<b style:color={inkOf(m)}>{m.handle || `Pib #${m.pib}`}</b>
						<span class="role">{m.slot === 0 ? 'Host (Master)' : 'Ready'}</span>
					</li>
				{/each}
			</ul>
		</section>
	{:else}
		<section class="card">
			<h3>Open a Cable Club Room</h3>
			<div class="create-row">
				<select bind:value={kind} aria-label="Link mode">
					<option value="battle">1v1 Battle (2p)</option>
					<option value="trade">Trade (2p)</option>
					<option value="multi">Multi Battle (2–4p)</option>
					<option value="mix">Mix Records (2–4p)</option>
				</select>
				{#if kind === 'multi' || kind === 'mix'}
					<select bind:value={maxPlayers} aria-label="Max players">
						<option value={2}>2 players</option>
						<option value={3}>3 players</option>
						<option value={4}>4 players</option>
					</select>
				{/if}
				<button type="button" class="pill primary" disabled={busy} onclick={() => runAction(() => brain.createLinkRoom(kind, kind === 'multi' || kind === 'mix' ? maxPlayers : 2))}>
					Create Room
				</button>
			</div>
		</section>

		<section class="card">
			<h3>Open Rooms ({data.rooms.length})</h3>
			{#if data.rooms.length === 0}
				<p class="muted">No open rooms yet. Create one above to invite up to 4 Pibs.</p>
			{:else}
				<ul class="room-list">
					{#each data.rooms as r (r.id)}
						<li>
							<div>
								<b>{kindLabel(r.kind)}</b>
								<span class="muted">· {r.members.map((m) => m.handle || `#${m.pib}`).join(', ')} ({r.members.length}/{r.maxPlayers})</span>
							</div>
							<button type="button" class="pill" disabled={busy || r.members.length >= r.maxPlayers} onclick={() => runAction(() => brain.joinLinkRoom(r.id))}>
								Join
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}

	<section class="card">
		<h3>Nearby on this Map (Invasions)</h3>
		{#if nearby.length === 0}
			<p class="muted">No other Pibs are on your map right now. When you spot a ghost on a route, click their name tag or invade them here.</p>
		{:else}
			<ul class="room-list">
				{#each nearby as g (g.pib)}
					<li>
						<div>
							<b data-side={g.side} style:color={inkOf(g)}>{g.handle}</b>
							<span class="muted">· ({g.x}, {g.y})</span>
						</div>
						<button type="button" class="pill danger" disabled={busy || !canInvade} onclick={() => triggerInvade(g)}>
							Invade
						</button>
					</li>
				{/each}
			</ul>
			{#if !canInvade}
				<p class="hint">Both players must be standing free in the overworld (not in a menu, dialogue, battle, or safe zone).</p>
			{/if}
		{/if}
	</section>
</dialog>

<style>
	.inv-banner {
		position: fixed;
		top: 12px;
		left: 50%;
		translate: -50% 0;
		z-index: 60;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 14px;
		border-radius: 10px;
		background: color-mix(in srgb, var(--surface, #16181d) 94%, #9e2a2b);
		border: 1px solid #d1495b;
		color: var(--ink, #f5f5f5);
		box-shadow: 0 10px 28px rgba(0, 0, 0, 0.45);
	}
	.inv-title {
		margin: 0;
		font-size: 0.9rem;
	}
	.inv-actions {
		display: flex;
		gap: 8px;
	}
	.link-dialog {
		width: min(520px, calc(100vw - 24px));
		max-height: 85dvh;
		padding: 18px;
		border-radius: 14px;
		border: 1px solid var(--line, rgba(255, 255, 255, 0.14));
		background: var(--surface, #16181d);
		color: var(--ink, #f5f5f5);
	}
	.link-dialog::backdrop {
		background: rgba(0, 0, 0, 0.6);
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 12px;
		margin-bottom: 12px;
	}
	.head h2 {
		margin: 0;
		font-size: 1.05rem;
	}
	.sub {
		margin: 4px 0 0;
		font-size: 0.82rem;
		opacity: 0.72;
	}
	.close {
		background: none;
		border: 0;
		color: inherit;
		font-size: 1.4rem;
		line-height: 1;
		cursor: pointer;
	}
	.err {
		margin: 0 0 10px;
		padding: 8px 10px;
		border-radius: 8px;
		background: rgba(209, 73, 91, 0.2);
		border: 1px solid #d1495b;
		font-size: 0.85rem;
	}
	.card {
		padding: 12px;
		border-radius: 10px;
		border: 1px solid var(--line, rgba(255, 255, 255, 0.12));
		margin-bottom: 10px;
	}
	.card.active {
		border-color: var(--accent, #58b368);
	}
	.card h3 {
		margin: 0 0 8px;
		font-size: 0.88rem;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		opacity: 0.8;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.btns,
	.create-row {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
		align-items: center;
	}
	select {
		padding: 6px 10px;
		border-radius: 8px;
		border: 1px solid var(--line, rgba(255, 255, 255, 0.16));
		background: var(--bg, #101216);
		color: inherit;
	}
	.slots,
	.room-list {
		list-style: none;
		margin: 8px 0 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.slots li,
	.room-list li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding: 6px 8px;
		border-radius: 8px;
		background: rgba(255, 255, 255, 0.04);
		font-size: 0.86rem;
	}
	.slot-num {
		font-family: var(--font-label, monospace);
		font-size: 0.78rem;
		opacity: 0.75;
	}
	.role,
	.muted,
	.hint {
		font-size: 0.8rem;
		opacity: 0.72;
	}
	.hint {
		margin: 8px 0 0;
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
