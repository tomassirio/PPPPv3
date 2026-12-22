<script lang="ts">
	// Settings' Look: the theme and the window frame every page's panels wear (the game's 20, cut from a
	// cartridge by the brain). Both show at once, on this page too. This browser's.
	import { frameURL } from './api.ts';
	import { FRAMES, THEMES, type Prefs, type Theme } from './prefs.ts';

	let { prefs, onchange }: { prefs: Prefs; onchange: (next: Prefs) => void } = $props();
	const names: Record<Theme, string> = { auto: 'Auto', light: 'Light', dark: 'Dark' };
	let frames = $state<boolean | null>(null); // null: asking; false: no cartridge to cut them from
	const probe = new Image();
	probe.onload = () => (frames = true);
	probe.onerror = () => (frames = false);
	probe.src = frameURL(1);
</script>

<h3>Theme</h3>
<div class="themes" role="radiogroup" aria-label="Theme">
	{#each THEMES as t (t)}
		<button type="button" role="radio" aria-checked={prefs.theme === t} onclick={() => onchange({ ...prefs, theme: t })}>
			<span class="mini" aria-hidden="true">
				{#each t === 'auto' ? ['light', 'dark'] : [t] as k (k)}
					<span class="page {k}"><i class="rail"></i><i class="card"><i></i><i></i></i><i class="card"><i></i></i></span>
				{/each}
			</span>
			<b>{names[t]}</b>
		</button>
	{/each}
</div>

<h3>Window frame</h3>
{#if frames === false}
	<p class="muted">The frames come from the game: they appear once a cartridge is uploaded.</p>
{:else}
	<div class="frames" role="radiogroup" aria-label="Window frame">
		{#each Array.from({ length: FRAMES + 1 }, (_, n) => n) as n (n)}
			<button type="button" role="radio" aria-checked={prefs.frame === n} aria-label={n ? `Frame ${n}` : 'No frame'} onclick={() => onchange({ ...prefs, frame: n })}>
				<span class:none={!n} style:border-image-source={n ? `url('${frameURL(n)}')` : undefined}>{n || 'None'}</span>
			</button>
		{/each}
	</div>
{/if}

<style>
	h3,
	p {
		margin: 0;
	}
	h3 {
		font-size: 1rem;
	}
	.themes {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 13rem));
		gap: 0.9rem;
	}
	.themes button {
		display: grid;
		grid-template-columns: 100%;
		gap: 1px;
		padding: 0.6rem 0.6rem 0.55rem;
		background: var(--sunk);
		text-align: left;
	}
	.themes b {
		margin-top: 0.5rem;
	}
	button[aria-checked='true'] {
		border-color: var(--accent);
		box-shadow: 0 0 0 1px var(--accent);
	}
	.mini {
		width: 100%;
		aspect-ratio: 16 / 9;
		display: flex;
		overflow: hidden;
		border-radius: 7px;
		border: 1px solid var(--border-strong);
	}
	/* Each theme's own colours (app.css), whatever the page wears now. */
	.page {
		flex: 1;
		min-width: 0;
		display: grid;
		grid-template: 1fr / 9% 1.4fr 1fr;
		gap: 6%;
		padding-right: 5%;
		overflow: hidden;
		background: #11161a;
	}
	.page .rail {
		background: #0d1216;
	}
	.card {
		margin: 14% 0;
		padding: 12%;
		display: grid;
		align-content: start;
		gap: 5px;
		border-radius: 4px;
		background: #222c34;
	}
	.card i {
		height: 4px;
		border-radius: 2px;
		background: #edebe3;
	}
	.card i + i {
		width: 60%;
		background: var(--accent);
	}
	.light {
		background: #f3f0e7;
	}
	.light .rail {
		background: #e8e3d5;
	}
	.light .card {
		background: #fffdf7;
		box-shadow: 0 0 0 1px #d5cebd;
	}
	.light .card i {
		background: #1c2125;
	}
	.light .card i + i {
		background: var(--accent);
	}
	.frames {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(6.2rem, 1fr));
		gap: 0.6rem;
	}
	.frames button {
		padding: 9px;
		background: var(--bg);
	}
	.frames span {
		width: 100%;
		height: 52px;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border: 16px solid transparent;
		border-image: none 8 / 16px round;
		background: var(--panel);
		color: var(--text-2);
		font-size: 0.82rem;
		image-rendering: pixelated;
	}
	.frames .none {
		border: 1px solid var(--border);
		border-radius: 10px;
	}
	@media (max-width: 767px) {
		.themes {
			gap: 0.5rem;
		}
		.frames {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
</style>
