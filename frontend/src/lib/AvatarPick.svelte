<script lang="ts">
	// Settings' avatar (8f): your Google picture (or initials) or a Spinda whose spots are yours alone,
	// drawn by the brain from your permanent id. Everyone sees it wherever your picture shows.
	import * as brain from './api.ts';
	import Avatar from './Avatar.svelte';

	let { pib, onchange, onerror }: { pib: brain.Pib; onchange: (p: brain.Pib) => void; onerror: (message: string) => void } = $props();

	async function pick(avatar: brain.Pib['avatar']) {
		try {
			onchange(await brain.setAvatar(avatar));
		} catch (err) {
			onerror((err as Error).message);
		}
	}
</script>

<div class="avatars" role="radiogroup" aria-label="Avatar">
	<span class="now"><Avatar name={pib.name} picture={pib.picture} alt="" /></span>
	<button type="button" role="radio" aria-checked={pib.avatar === ''} onclick={() => pick('')}>Photo</button>
	<button type="button" role="radio" aria-checked={pib.avatar === 'spinda'} onclick={() => pick('spinda')}>Spinda</button>
</div>

<style>
	.avatars {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.now {
		width: 44px;
		height: 44px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--raised);
		font-weight: 700;
		overflow: hidden;
		margin-right: 0.25rem;
	}
	button[aria-checked='true'] {
		border-color: var(--accent);
		box-shadow: inset 0 0 0 1px var(--accent);
	}
</style>
