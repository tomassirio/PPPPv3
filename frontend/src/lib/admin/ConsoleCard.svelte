<script lang="ts">
	// One running console for the admin: state, worker, viewers, Save now, .sav download,
	// Restart, Close, and paginated GFS snapshots to restore.
	import * as brain from '#lib/api.ts';
	import type { Console, Snapshot } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { gameName } from '#lib/names.ts';
	import SnapshotsPanel from '#lib/admin/SnapshotsPanel.svelte';

	let {
		c,
		open = false,
		onchange,
		onnote,
		onerror
	}: {
		c: Console;
		open?: boolean;
		onchange: () => void;
		onnote: (m: string) => void;
		onerror: (e: unknown) => void;
	} = $props();

	let snaps = $state<Snapshot[] | null>(null);
	let loadingSnaps = $state(false);
	const who = $derived(c.name || `Pib ${c.pibId}`);
	const upSince = $derived(c.state === 'starting' ? 'Starting…' : new Date(c.since).toLocaleString());

	async function loadSnaps() {
		loadingSnaps = true;
		try {
			snaps = await brain.snapshots(c.pibId);
		} catch (e) {
			onerror(e);
		} finally {
			loadingSnaps = false;
		}
	}

	async function act(fn: () => Promise<unknown>, done: string) {
		try {
			await fn();
			onnote(done);
			onchange();
			if (snaps !== null) await loadSnaps();
		} catch (e) {
			onerror(e);
		}
	}

	function toggle(e: Event & { currentTarget: HTMLDetailsElement }) {
		if (e.currentTarget.open && snaps === null) loadSnaps();
	}

	async function close() {
		if (!(await ask({ title: `Close ${who}'s Game Boy?`, body: 'A state is written first; they are dropped and play again from it.', ok: 'Close it', danger: true }))) return;
		act(() => brain.closeConsole(c.pibId), `Closed ${who}'s Game Boy.`);
	}
</script>

<li class="console-item">
	<div class="console-top">
		<div class="row-main">
			<a href="/admin/pibs/{c.pibId}"><strong>{who}</strong></a>
			<span class="game-tag" data-game={c.game}>{gameName[c.game] ?? c.game}</span>
			<span class="status-tag" class:ok={c.state === 'running'} class:warn={c.state === 'paused'} class:danger={c.crashes > 0}>{c.state}</span>
			{#if c.worker}<span class="status-tag">{c.worker}</span>{/if}
			{#if c.crashes}<span class="status-tag danger">{c.crashes} crash{c.crashes > 1 ? 'es' : ''}</span>{/if}
		</div>
		<div class="row-actions">
			<span class="muted meta-txt">{c.viewers} viewer{c.viewers === 1 ? '' : 's'} · up since {upSince}</span>
			<button type="button" disabled={c.state === 'starting'} onclick={() => act(() => brain.saveConsole(c.pibId), `Saved ${who}'s Game Boy.`)}>Save now</button>
			<a class="button" href={brain.savUrl(c.pibId)} download>.sav</a>
			<button type="button" onclick={() => act(() => brain.restartConsole(c.pibId), `Restarted ${who}'s console.`)} disabled={c.state === 'starting'}>Restart</button>
			<button type="button" class="btn-danger" onclick={close}>Close</button>
		</div>
	</div>

	<details class="snaps" {open} ontoggle={toggle}>
		<summary>
			Snapshots
			{#if snaps !== null}<span class="badge">{snaps.length}</span>{/if}
		</summary>
		<div class="snaps-body">
			<SnapshotsPanel
				pib={c.pibId}
				{who}
				{snaps}
				loading={loadingSnaps}
				onrestored={() => {
					onchange();
					loadSnaps();
				}}
				{onnote}
				{onerror}
			/>
		</div>
	</details>
</li>
