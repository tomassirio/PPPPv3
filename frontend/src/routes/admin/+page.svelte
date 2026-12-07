<script lang="ts">
	import * as brain from '#lib/api.ts';
	import type { AccessRequest, Cartridge } from '#lib/api.ts';
	import { gameName } from '#lib/names.ts';

	let requests = $state<AccessRequest[]>([]);
	let carts = $state<Cartridge[]>([]);
	let error = $state('');
	let uploading = $state(false);

	const fail = (e: unknown) => (error = (e as Error).message);
	brain.accessRequests().then((r) => (requests = r), fail);
	brain.cartridges().then((c) => (carts = c), fail);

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

	<p><a href="/">Back</a></p>
</main>

<style>
	ul {
		list-style: none;
		padding: 0;
	}
	li {
		display: flex;
		gap: 1rem;
		align-items: center;
		padding: 0.75rem 0;
		border-top: 1px solid var(--rule);
	}
	li > span {
		flex: 1;
	}
	input[type='file'] {
		display: none;
	}
</style>
