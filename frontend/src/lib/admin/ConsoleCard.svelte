<script lang="ts">
	// One console for the admin: its state and worker, Save now, the .sav, Restart, Close the Game
	// Boy, and its snapshots to restore. The Consoles tab and a Pib's Game Boy tab share it.
	// Rendered inside .admin (admin.css).
	import * as brain from '#lib/api.ts';
	import type { Console, Snapshot } from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { gameName } from '#lib/names.ts';

	let { c, open = false, onchange, onnote, onerror }: { c: Console; open?: boolean; onchange: () => void; onnote: (m: string) => void; onerror: (e: unknown) => void } = $props();

	let snaps = $state<Snapshot[] | null>(null);
	const who = $derived(c.name || `Pib ${c.pibId}`);
	const upSince = $derived(c.state === 'starting' ? 'Starting…' : new Date(c.since).toLocaleString());

	async function act(fn: () => Promise<unknown>, done: string) {
		try {
			await fn();
			onnote(done);
			onchange();
			if (snaps) snaps = await brain.snapshots(c.pibId);
		} catch (e) {
			onerror(e);
		}
	}

	function toggle(e: Event & { currentTarget: HTMLDetailsElement }) {
		if (e.currentTarget.open) brain.snapshots(c.pibId).then((s) => (snaps = s), onerror);
	}

	async function close() {
		if (!(await ask({ title: `Close ${who}'s Game Boy?`, body: 'A state is written first; they are dropped and play again from it.', ok: 'Close it', danger: true }))) return;
		act(() => brain.closeConsole(c.pibId), `Closed ${who}'s Game Boy.`);
	}

	async function restore(s: Snapshot) {
		const when = new Date(s.time).toLocaleString();
		if (!(await ask({ title: `Restore ${who}?`, body: `Back to ${when}. Their console restarts; the state it is in now stays listed.`, ok: 'Restore', danger: true }))) return;
		act(() => brain.restoreSnapshot(c.pibId, s.stamp), `Restored ${who} to ${when}.`);
	}
</script>

<li class="console-item">
	<div class="console-top">
		<div class="row-main">
			<a href="/admin/pibs/{c.pibId}"><strong>{who}</strong></a>
			<span class="game-tag" data-game={c.game}>{gameName[c.game] ?? c.game}</span>
			<span class="status-tag" class:ok={c.state === 'running'} class:danger={c.crashes > 0}>{c.state}</span>
			{#if c.worker}<span class="status-tag">{c.worker}</span>{/if}
			{#if c.crashes}<span class="status-tag danger">{c.crashes} crash{c.crashes > 1 ? 'es' : ''}</span>{/if}
		</div>
		<div class="row-actions">
			<span class="muted meta-txt">{c.viewers} viewer{c.viewers === 1 ? '' : 's'} · {upSince}</span>
			<button type="button" disabled={c.state === 'starting'} onclick={() => act(() => brain.saveConsole(c.pibId), `Saved ${who}'s Game Boy.`)}>Save now</button>
			<a class="button" href={brain.savUrl(c.pibId)} download>.sav</a>
			<button type="button" onclick={() => act(() => brain.restartConsole(c.pibId), `Restarted ${who}'s console.`)} disabled={c.state === 'starting'}>Restart</button>
			<button type="button" class="btn-danger" onclick={close}>Close</button>
		</div>
	</div>

	<details class="snaps" {open} ontoggle={toggle}>
		<summary>Snapshots</summary>
		<ul class="snap-list">
			{#each snaps ?? [] as s, idx (s.stamp)}
				<li class="snap-row">
					<span>
						{new Date(s.time).toLocaleString()}
						{#if idx === 0}<span class="status-tag">boots next</span>{/if}
					</span>
					<span class="muted">{Math.round(s.size / 1024)} KB</span>
					<button type="button" onclick={() => restore(s)}>Restore</button>
				</li>
			{:else}
				<li class="muted">{snaps ? 'No snapshots found.' : 'Loading…'}</li>
			{/each}
		</ul>
	</details>
</li>
