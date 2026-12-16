<script lang="ts">
	// Settings' Look (canvas SettingsDesk "Look and sound", 8e): the window frame every .win wears (the
	// game's 20, cut from a cartridge by the brain; None is the plain card) and the theme. This browser's.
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

<h2>Look</h2>
<div class="row">
	<span>Window frame <small class="muted">{prefs.frame ? `Frame ${prefs.frame}` : 'None'}</small></span>
	{#if frames === false}
		<p class="muted hint">The frames come from the game: they appear once a cartridge is uploaded.</p>
	{:else}
		<div class="frames" role="radiogroup" aria-label="Window frame">
			<button type="button" role="radio" class="none" aria-checked={prefs.frame === 0} aria-label="No frame" onclick={() => onchange({ ...prefs, frame: 0 })}></button>
			{#each Array.from({ length: FRAMES }, (_, i) => i + 1) as n (n)}
				<button
					type="button"
					role="radio"
					aria-checked={prefs.frame === n}
					aria-label="Frame {n}"
					style:border-image-source="url('{frameURL(n)}')"
					onclick={() => onchange({ ...prefs, frame: n })}
				></button>
			{/each}
		</div>
	{/if}
</div>
<div class="row line">
	<span>Theme</span>
	<div class="seg" role="radiogroup" aria-label="Theme">
		{#each THEMES as t (t)}
			<button type="button" role="radio" aria-checked={prefs.theme === t} onclick={() => onchange({ ...prefs, theme: t })}>{names[t]}</button>
		{/each}
	</div>
</div>

<style>
	.row {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		font-size: 0.9rem;
	}
	.line {
		flex-direction: row;
		align-items: center;
		justify-content: space-between;
	}
	.hint {
		margin: 0;
		font-size: 0.85rem;
	}
	.frames {
		display: grid;
		grid-template-columns: repeat(auto-fill, 36px);
		gap: 6px;
	}
	.frames button {
		width: 36px;
		height: 36px;
		min-height: 36px;
		padding: 0;
		border: 12px solid transparent;
		border-image-slice: 8 fill;
		border-image-width: 12px;
		border-image-repeat: round;
		border-radius: 0;
		background: transparent;
		image-rendering: pixelated;
	}
	.frames .none {
		border: 1px dashed var(--border-strong);
		border-radius: 6px;
	}
	.frames button[aria-checked='true'] {
		outline: 2px solid var(--text);
		outline-offset: 2px;
	}
	.seg {
		display: inline-flex;
		padding: 3px;
		border-radius: 10px;
		background: var(--bg);
	}
	.seg button {
		min-height: 30px;
		padding: 0 0.75rem;
		border: 0;
		border-radius: 8px;
		background: transparent;
		color: var(--muted);
		font-size: 0.8rem;
	}
	.seg button[aria-checked='true'] {
		background: var(--text);
		color: var(--bg);
	}
	@media (pointer: coarse) {
		.frames {
			grid-template-columns: repeat(auto-fill, 44px);
			gap: 8px;
		}
		.frames button {
			width: 44px;
			height: 44px;
			min-height: 44px;
		}
		.seg button {
			min-height: 44px;
			padding: 0 0.95rem;
		}
	}
</style>
