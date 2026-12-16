<script lang="ts">
	// Settings: the Pib's handle, what @mentions and name tags use (social spec, "Handles").
	import * as brain from '#lib/api.ts';
	import { live } from '#lib/live.svelte.ts';

	let handle = $state('');
	let saved = $state('');
	let error = $state('');
	brain.me().then((p) => p && (handle = saved = p.handle), () => {});

	async function save(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		try {
			const p = await brain.setHandle(handle);
			handle = saved = p.handle;
			if (live.hello) live.hello.me.handle = p.handle; // mentions of the new handle light up at once
		} catch (err) {
			error = (err as Error).message;
		}
	}
</script>

<form class="handle" onsubmit={save}>
	<label for="handle"><h2>Handle</h2></label>
	<p class="muted">How others @mention you and the tag over your ghost. 2 to 16 letters, digits or _.</p>
	<div class="row">
		<span class="at">@</span>
		<input id="handle" bind:value={handle} required minlength="2" maxlength="16" pattern="[A-Za-z0-9_]+" autocomplete="off" autocorrect="off" autocapitalize="characters" enterkeyhint="done" spellcheck="false" />
		<button class="primary" disabled={handle === saved}>Save</button>
	</div>
	{#if error}<p class="down" role="alert">{error}</p>{/if}
</form>

<style>
	.handle {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.handle p {
		margin: 0;
		font-size: 0.85rem;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.at {
		font-family: var(--font-label);
		color: var(--muted);
	}
	input {
		flex: 1;
		min-width: 0;
		max-width: 12rem;
		height: 44px;
		box-sizing: border-box;
		padding: 0 12px;
		border-radius: 12px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font: inherit;
		font-size: 16px;
		text-transform: uppercase;
	}
</style>
