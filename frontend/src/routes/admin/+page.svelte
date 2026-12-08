<script lang="ts">
	import * as brain from '#lib/api.ts';
	import type { AccessRequest, Cartridge, Console, Person, Snapshot } from '#lib/api.ts';
	import { gameName } from '#lib/names.ts';

	let requests = $state<AccessRequest[]>([]);
	let carts = $state<Cartridge[]>([]);
	let error = $state('');
	let uploading = $state(false);
	let consoles = $state<Console[]>([]);
	let snaps = $state<Record<number, Snapshot[]>>({}); // by Pib, once its disclosure opened

	const fail = (e: unknown) => (error = (e as Error).message);
	brain.accessRequests().then((r) => (requests = r), fail);
	brain.cartridges().then((c) => (carts = c), fail);
	const loadConsoles = () => brain.consoles().then((c) => (consoles = c), fail);
	loadConsoles();
	let people = $state<Person[]>([]);
	brain.people().then((p) => (people = p), fail);

	// Mutes (PPPPv2's presets): a muted Pib reads and plays on, but sends no lines and leaves no notes.
	async function mute(p: Person, length: '10m' | '1h' | '24h' | '0') {
		try {
			await brain.mutePib(p.pib, length);
			people = await brain.people();
		} catch (e) {
			fail(e);
		}
	}

	async function restart(c: Console) {
		try {
			await brain.restartConsole(c.pibId);
			await loadConsoles();
		} catch (e) {
			fail(e);
		}
	}

	function openSnaps(pib: number, e: Event & { currentTarget: HTMLDetailsElement }) {
		if (e.currentTarget.open) brain.snapshots(pib).then((s) => (snaps[pib] = s), fail);
	}

	async function restore(c: Console, s: Snapshot) {
		if (!confirm(`Restore ${c.name || 'Pib ' + c.pibId} to ${new Date(s.time).toLocaleString()}? Their console restarts; the state it is in now stays listed.`)) return;
		try {
			await brain.restoreSnapshot(c.pibId, s.stamp);
			snaps[c.pibId] = await brain.snapshots(c.pibId);
			await loadConsoles();
		} catch (e) {
			fail(e);
		}
	}

	const upSince = (c: Console) => (c.state === 'starting' ? '' : new Date(c.since).toLocaleString());

	async function decide(email: string, verdict: 'approve' | 'deny') {
		try {
			await brain.decideAccess(email, verdict);
			requests = requests.filter((r) => r.email !== email);
		} catch (e) {
			fail(e);
		}
	}

	async function upload(e: Event & { currentTarget: HTMLInputElement }) {
		const input = e.currentTarget;
		error = '';
		uploading = true;
		try {
			for (const f of input.files ?? []) await brain.uploadCartridge(f);
			carts = await brain.cartridges();
		} catch (e) {
			fail(e);
		} finally {
			uploading = false;
			input.value = '';
		}
	}
</script>

<main>
	<h1>Admin</h1>
	{#if error}<p class="down">{error}</p>{/if}

	<h2>Access requests</h2>
	{#if requests.length === 0}<p class="muted">Nobody is waiting.</p>{/if}
	<ul>
		{#each requests as r (r.email)}
			<li>
				<span><b>{r.name}</b> <span class="muted">{r.email}</span></span>
				<button onclick={() => decide(r.email, 'approve')}>Let in</button>
				<button onclick={() => decide(r.email, 'deny')}>Deny</button>
			</li>
		{/each}
	</ul>

	<h2>Cartridges</h2>
	{#if carts.length === 0}<p class="muted">None yet.</p>{/if}
	<ul>
		{#each carts as c (c.id)}
			<li>
				<span><b>{gameName[c.game]}</b> {c.revision}</span>
				<code class="muted">{c.sha1.slice(0, 8)}</code>
			</li>
		{/each}
	</ul>
	<label class="button">
		{uploading ? 'Uploading…' : 'Upload ROMs (.gba)'}
		<input type="file" accept=".gba" multiple disabled={uploading} onchange={upload} />
	</label>

	<h2>Consoles</h2>
	{#if consoles.length === 0}<p class="muted">None running.</p>{:else}
		<div class="scroll">
			<table>
				<thead><tr><th>Pib</th><th>Game</th><th>State</th><th>Viewers</th><th>Up since</th><th></th></tr></thead>
				<tbody>
					{#each consoles as c (c.pibId)}
						<tr>
							<td><b>{c.name || c.pibId}</b></td>
							<td>{gameName[c.game] ?? c.game}</td>
							<td>{c.state}{#if c.crashes}<span class="down"> · {c.crashes} crash{c.crashes > 1 ? 'es' : ''}</span>{/if}</td>
							<td>{c.viewers}</td>
							<td class="muted">{upSince(c)}</td>
							<td><button onclick={() => restart(c)} disabled={c.state === 'starting'}>Restart</button></td>
						</tr>
						<tr>
							<td colspan="6">
								<details ontoggle={(e) => openSnaps(c.pibId, e)}>
									<summary>Snapshots</summary>
									<ul>
										{#each snaps[c.pibId] ?? [] as s, i (s.stamp)}
											<li>
												<span>{new Date(s.time).toLocaleString()}{#if i === 0} <span class="muted">(boots next)</span>{/if}</span>
												<span class="muted">{Math.round(s.size / 1024)} KB</span>
												<button onclick={() => restore(c, s)}>Restore</button>
											</li>
										{:else}
											<li class="muted">None.</li>
										{/each}
									</ul>
								</details>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
	<button onclick={loadConsoles}>Refresh</button>
	<h2>Pibs</h2>
	<div class="scroll">
		<ul class="people">
			{#each people as p (p.pib)}
				<li>
					<span><b>@{p.handle}</b> <span class="muted">{p.name}</span>
						{#if p.mutedUntil}<span class="down"> · muted until {new Date(p.mutedUntil).toLocaleString()}</span>{/if}</span>
					{#if p.mutedUntil}<button onclick={() => mute(p, '0')}>Unmute</button>
					{:else}
						<button onclick={() => mute(p, '10m')}>Mute 10 m</button>
						<button onclick={() => mute(p, '1h')}>1 h</button>
						<button onclick={() => mute(p, '24h')}>1 d</button>
					{/if}
				</li>
			{/each}
		</ul>
	</div>
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	h2 {
		margin-top: 1rem;
		font-size: 1rem;
		font-weight: 700;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
		padding: 0.75rem 1rem;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	li > span {
		flex: 1;
	}
	/* Phones: the wide tables scroll sideways inside their box, so Restart and Mute stay reachable. */
	.scroll {
		overflow-x: auto;
		overscroll-behavior-x: contain;
	}
	.people {
		min-width: max-content;
	}
	.people li {
		flex-wrap: nowrap;
		white-space: nowrap;
	}
	table {
		width: 100%;
		min-width: 34rem;
		border-collapse: collapse;
		background: var(--panel);
		border: 1px solid var(--border);
		border-radius: 12px;
		overflow: hidden;
	}
	th,
	td {
		white-space: nowrap;
		text-align: left;
		padding: 0.7rem 0.9rem;
	}
	th {
		font-family: var(--font-label);
		font-size: 0.7rem;
		text-transform: uppercase;
		color: var(--muted);
		background: var(--sunk);
		border-bottom: 1px solid var(--border);
	}
	tbody tr:nth-child(odd) td {
		border-top: 1px solid var(--rule);
	}
	input[type='file'] {
		display: none;
	}
</style>
