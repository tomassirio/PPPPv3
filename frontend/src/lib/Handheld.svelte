<script lang="ts">
	// The phone's handheld as Settings shows it: the very Pad, Casing and decals /play draws, laid out at a
	// phone's size and scaled to the space it gets. sp: held upright; gba: on its side. pad: only the SP's
	// buttons. children go on the screen, over the picture.
	import type { Snippet } from 'svelte';
	import Casing from './Casing.svelte';
	import LensLogo from './LensLogo.svelte';
	import Pad from './Pad.svelte';
	import { zoneScene } from './api.ts';
	import type { BindableButton, ResolvedShell } from './prefs.ts';

	let {
		shell,
		form,
		keys,
		asking,
		onpick,
		children
	}: {
		shell: ResolvedShell;
		form: 'sp' | 'gba' | 'pad';
		keys?: Record<BindableButton, string>;
		asking?: BindableButton | null;
		onpick?: (b: BindableButton) => void;
		children?: Snippet;
	} = $props();
</script>

{#snippet screen()}
	<div class="screen">
		<img src={zoneScene('littleroot', null)} alt="" onerror={(e) => ((e.currentTarget as HTMLElement).hidden = true)} />
		{#if children}<div class="over">{@render children()}</div>{/if}
	</div>
{/snippet}

<div class="fit {form}">
	<div class="body">
		{#if form === 'gba'}
			<Casing {shell} />
			<div class="lens">{@render screen()}<LensLogo /></div>
		{:else if form === 'sp'}
			{@render screen()}
		{/if}
		<Pad {shell} gba={form === 'gba'} {keys} {asking} {onpick} />
	</div>
</div>

<style>
	.fit {
		--w: 390px;
		--h: 606px;
		position: relative;
		width: 100%;
		aspect-ratio: 390 / 606;
		container-type: inline-size;
	}
	.fit.pad {
		--h: 330px;
		aspect-ratio: 390 / 330;
	}
	.fit.gba {
		--w: 844px;
		--h: 390px;
		aspect-ratio: 844 / 390;
	}
	.body {
		position: absolute;
		top: 0;
		left: 0;
		box-sizing: border-box;
		width: var(--w);
		height: var(--h);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		transform-origin: 0 0;
		transform: scale(tan(atan2(100cqw, var(--w)))); /* the width it gets over a phone's, as a number */
	}
	/* /play's own grid on its side (.stage-col). */
	.gba .body {
		display: grid;
		grid-template:
			'l game r' auto
			'dpad game ab' minmax(0, 1fr)
			'bl game br' auto
			/ 10.5rem minmax(0, 1fr) 10.5rem;
		gap: 4px 10px;
		padding: 0 10px 8px;
		overflow: hidden;
		border-radius: 22px;
	}
	.lens {
		position: relative;
		grid-area: game;
		align-self: stretch;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 9px;
		margin: 5px 0 3px;
		background: linear-gradient(180deg, #1b2028 0%, #0b0e13 24%, #090c10 100%);
		border-radius: 14px 14px 18px 18px;
		border: 1.5px solid rgb(0 0 0 / 0.62);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.14),
			inset 0 2px 12px rgb(0 0 0 / 0.85),
			0 1px 0 rgb(255 255 255 / 0.26);
	}
	.screen {
		position: relative;
		width: 390px;
		height: 260px;
		flex: none;
		background: #0b1016;
		overflow: hidden;
	}
	.lens .screen {
		width: 456px;
		height: 304px;
	}
	.screen img {
		display: block;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
	}
	.over {
		position: absolute;
		inset: 0;
		display: grid;
		place-content: center;
		justify-items: center;
		gap: 6px;
		padding: 1rem;
		text-align: center;
		background: rgb(8 12 18 / 0.78);
		color: #edebe3;
	}
</style>
