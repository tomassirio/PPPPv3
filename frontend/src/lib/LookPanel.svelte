<script lang="ts">
	// Settings' Look: the theme and the window frame every page's panels wear (the game's 20, cut from a
	// cartridge by the brain). Both show at once, on this page too. This browser's.
	import { frameURL } from './api.ts';
	import { EFFECTS_MODES, FRAMES, THEMES, type EffectsMode, type Prefs, type Theme } from './prefs.ts';

	let { prefs, onchange }: { prefs: Prefs; onchange: (next: Prefs) => void } = $props();
	const names: Record<Theme, string> = { auto: 'Auto', light: 'Light', dark: 'Dark' };
	const effectInfo: Record<EffectsMode, { label: string; note: string }> = {
		auto: { label: 'Auto', note: 'As your device asks' },
		calm: { label: 'Calm', note: 'Motion and tilt off' },
		low: { label: 'Low resources', note: 'No motion, blur or 3D' }
	};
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
				{#each t === 'auto' ? ['dark', 'light'] : [t] as k (k)}
					<span class="page" class:day={k === 'light'}><i></i><i></i><i></i></span>
				{/each}
			</span>
			<b>{names[t]}</b>
		</button>
	{/each}
</div>

<h3>Effects</h3>
<div class="effects" role="radiogroup" aria-label="Effects">
	{#each EFFECTS_MODES as mode (mode)}
		<button type="button" role="radio" aria-checked={prefs.effects === mode} onclick={() => onchange({ ...prefs, effects: mode })}>
			<b>{effectInfo[mode].label}</b>
			<small>{effectInfo[mode].note}</small>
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
		margin: 0.4rem 0 0;
		font: 400 2rem/1.1 var(--poster);
		-webkit-text-stroke: 0.2em var(--black);
		paint-order: stroke fill;
	}
	p {
		width: fit-content;
		padding: 0.5rem 0.8rem;
		background: var(--black);
		color: var(--cream);
	}
	.themes {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 17rem));
		gap: 1.4rem;
	}
	.themes button {
		display: block;
		height: auto;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: none;
		text-align: left;
	}
	.themes b {
		position: relative;
		display: inline-block;
		margin: -1.2rem 0 0 0.9rem;
		padding: 0.4rem 1rem 0.55rem;
		rotate: -3deg;
		background: var(--black);
		color: var(--cream);
		font: 400 1.7rem/1 var(--poster);
	}
	.themes [aria-checked='true'] b {
		background: var(--cream);
		color: var(--black);
	}
	/* Each theme's slabs on this very place, whatever the page wears now; Auto is torn between the two. */
	.mini {
		position: relative;
		display: block;
		aspect-ratio: 27 / 19;
		overflow: hidden;
		border: 6px solid var(--black);
		background: linear-gradient(90deg, var(--magma) 52%, var(--aqua) 0) top / 100% 10% no-repeat, var(--accent-shade);
	}
	.themes [aria-checked='true'] .mini {
		border-color: var(--cream);
	}
	.page {
		position: absolute;
		inset: 10% 0 0;
	}
	.page + .page {
		clip-path: polygon(52% 0, 100% 0, 100% 100%, 47% 100%, 54% 74%, 45% 50%, 55% 26%);
	}
	.page i {
		position: absolute;
		left: 9%;
		right: 14%;
		top: 18%;
		height: 17%;
		background: var(--black);
		clip-path: polygon(0 12%, 100% 0, 98% 100%, 1% 90%);
	}
	.page i:nth-child(2) {
		left: 13%;
		right: 9%;
		top: 43%;
	}
	.page i:nth-child(3) {
		top: 68%;
		right: 20%;
	}
	.day i {
		background: var(--cream);
	}
	.effects {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 17rem));
		gap: 0.9rem 1.2rem;
	}
	.effects button {
		display: grid;
		align-content: center;
		justify-content: start;
		gap: 0.25rem;
		min-height: 76px;
		padding: 0.75rem 1.15rem 0.85rem;
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(0 5px, 100% 0, 98.8% 100%, 1% calc(100% - 4px));
		text-align: left;
		cursor: pointer;
	}
	.effects button:hover {
		background: var(--raised);
	}
	.effects button:focus-visible {
		outline-offset: -4px;
	}
	.effects button[aria-checked='true'] {
		background: var(--cream);
		color: var(--black);
	}
	.effects b {
		font: 400 1.45rem/1.05 var(--poster);
		letter-spacing: -0.02em;
	}
	.effects small {
		font-size: 0.82rem;
		font-weight: 700;
		color: var(--accent-tint);
	}
	.effects button[aria-checked='true'] small {
		color: #3b2f38;
	}
	.frames {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(6.2rem, 1fr));
		gap: 0.6rem;
	}
	.frames button {
		padding: 9px;
		border: 0;
		border-radius: 0;
		background: none;
	}
	.frames button[aria-checked='true'] {
		background: var(--cream);
		clip-path: polygon(0 5px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	.frames button:focus-visible {
		outline-offset: -4px;
	}
	.frames span {
		width: 100%;
		height: 68px;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border: 16px solid transparent;
		border-image: none 8 / 16px round;
		background: var(--black);
		color: var(--cream);
		font: 400 1rem/1 var(--poster);
		image-rendering: pixelated;
	}
	.frames .none {
		border: 3px dashed color-mix(in srgb, var(--cream) 45%, transparent);
	}
	@media (max-width: 767px) {
		.themes {
			gap: 0.5rem;
		}
		.themes b {
			margin-left: 0.3rem;
			padding-inline: 0.6rem;
			font-size: 1.15rem;
		}
		.effects {
			grid-template-columns: minmax(0, 1fr);
			gap: 0.55rem;
		}
		.effects button {
			min-height: 58px;
		}
		.frames {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
</style>
