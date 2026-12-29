<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { parallax } from '#lib/parallax.svelte.ts';
	import type { Mode } from '#lib/api.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { modes } from '#lib/modes.ts';
	import HostFullBody from '#lib/HostFullBody.svelte';
	import { danceMood } from '#lib/dance.ts';
	import { sings } from '#lib/hover.svelte.ts';
	import { music } from '#lib/music.svelte.ts';
	import type { Host } from '#lib/report.ts';
	import { championLine } from '#lib/nuzlocke.ts';
	import { clearPendingStart, loadPendingStart } from '#lib/sides.ts';

	// Right after the side pick (deferred pendingStart), or after a Nuzlocke game over's Start over (existing run).
	let run = $state<brain.Run | null>(null);
	let pending = $state(loadPendingStart());
	let busy = $state(false);
	const canChangeRom = $derived(run ? !!run.repick : !!pending);

	brain.run().then(
		async (r) => {
			if (r) {
				run = r;
				if (r.repick) return; // a pending pick may still change its cartridge
				pending = null;
				clearPendingStart();
				return;
			}
			if (pending) return;
			await goto((await brain.endedRun()) ? '/gameover' : '/start', { replaceState: true });
		},
		() => {}
	);

	let picked = $state<Mode>('experienced');
	$effect(() => {
		music.mode = picked; // softer for Rookie, harder for Nuzlocke
		return () => (music.mode = 'experienced');
	});
	let error = $state('');

	const pickedMode = $derived(modes.find((m) => m.id === picked) ?? modes[1]);
	const pickedIdx = $derived(modes.findIndex((m) => m.id === picked));

	function stepMode(dir: -1 | 1) {
		const next = pickedIdx + dir;
		if (next >= 0 && next < modes.length) picked = modes[next].id;
	}

	// Horizontal swipe on phones cycles Rookie ↔ Experienced ↔ Nuzlocke.
	function swipeModes(el: HTMLElement) {
		let touchX = 0;
		let touchY = 0;
		const onStart = (e: TouchEvent) => {
			if (e.touches.length !== 1) return;
			touchX = e.touches[0].clientX;
			touchY = e.touches[0].clientY;
		};
		const onEnd = (e: TouchEvent) => {
			if (!touchX || e.changedTouches.length !== 1) return;
			const dx = e.changedTouches[0].clientX - touchX;
			const dy = e.changedTouches[0].clientY - touchY;
			touchX = 0;
			if (Math.abs(dx) > 48 && Math.abs(dx) > Math.abs(dy) * 1.4) {
				stepMode(dx < 0 ? 1 : -1);
			}
		};
		el.addEventListener('touchstart', onStart, { passive: true });
		el.addEventListener('touchend', onEnd, { passive: true });
		return () => {
			el.removeEventListener('touchstart', onStart);
			el.removeEventListener('touchend', onEnd);
		};
	}

	async function go() {
		if (!picked || busy) return;
		error = '';
		busy = true;
		try {
			if (pending) await brain.startRun(pending.side, pending.game); // the same pick twice is the same run
			me.mode = (await brain.setMode(picked)).mode;
			clearPendingStart();
			await goto('/play');
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Choose mode · PPPPv3</title></svelte:head>

{#snippet host(h: Host)}
	<div class="host {h}" {@attach sings(h)}><HostFullBody host={h} mood={music.onAir ? danceMood[music.dance] : 'happy'} mouth={music.onAir ? () => music.mouthOf(h) : undefined} /></div>
{/snippet}

<main data-mode={picked} {@attach swipeModes}>
	<h1>How do you want to start?</h1>
	<div class="panels" role="radiogroup" aria-label="Play mode" {@attach parallax}>
		{#each modes as m (m.id)}
			<button type="button" class="panel" data-mode={m.id} role="radio" aria-checked={picked === m.id} onclick={() => (picked = m.id)}>
				<img class="art leans" src="/modes/{m.id}.webp" alt="" width="1200" height="903" draggable="false" />
				<span class="words">
					<span class="title">
						<span class="name">{m.name}</span>
						{#if m.subtitle}<span class="sub">{m.subtitle}</span>{/if}
						<span class="tag">{m.tag}</span>
						<span class="rates">
							<span><b>×{m.turf}</b> turf</span>
							{#if m.points !== 1}<span><b>×{m.points}</b> Points</span>{/if}
						</span>
					</span>
					<span class="features">
						{#each m.features as f, i (f.title)}
							<span class="feature" class:rule={f.rule} style:--i={i}>
								<img src={brain.noteItemIcon(f.item)} alt="" width="24" height="24" onerror={(e) => (e.currentTarget as HTMLElement).remove()} />
								<span><b>{f.title}</b><small>{f.text}</small></span>
							</span>
						{/each}
					</span>
				</span>
			</button>
		{/each}
	</div>

	<div class="controls">
		{#if championLine(run)}<p class="note">{championLine(run)}</p>{/if}
		{#if error}<p class="note" role="alert">{error}</p>{/if}
		<div class="tabs" role="group" aria-label="Play mode">
			{#each modes as m (m.id)}
				<button type="button" data-mode={m.id} aria-pressed={picked === m.id} onclick={() => (picked = m.id)}>{m.short}<small>×{m.turf}</small></button>
			{/each}
		</div>
		<div class="act">
			{@render host('cinder')}
			{#if canChangeRom}
				<a class="back" href="/start" aria-label="Change ROM">
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M19 12H5m7 7-7-7 7-7" /></svg>
					<span>Change ROM</span>
				</a>
			{/if}
			<button type="button" class="launch" disabled={busy} onclick={go}>{pickedMode.start}</button>
			{@render host('reef')}
		</div>
	</div>
</main>

<style>
	/* A poster, as /start and the sign-in: the same in both themes. Each mode has its ink. */
	[data-mode='rookie'] {
		--mc: #34d399;
	}
	[data-mode='experienced'] {
		--mc: #38b6ff;
	}
	[data-mode='nuzlocke'] {
		--mc: #ffb020;
	}
	main {
		--cream: #fff8ee;
		--black: #14090f;
		--poster: 'Dela Gothic One', var(--font-display);
		--slant: 6vw;
		max-width: none;
		height: calc(100svh - 47px - max(0px, env(safe-area-inset-top) - 8px));
		height: calc(100dvh - 47px - max(0px, env(safe-area-inset-top) - 8px));
		margin: 0;
		padding: 0;
		color: var(--cream);
	}
	h1,
	p {
		margin: 0;
	}
	h1,
	.name,
	.sub,
	.rates b,
	.launch,
	.back,
	.tabs button {
		font-family: var(--poster);
		font-weight: 400;
	}
	h1 {
		position: relative;
		z-index: 1;
		width: max-content;
		margin: 0.4rem auto 0;
		transform: rotate(-2deg) skewX(-8deg);
		font-size: clamp(1.5rem, min(3.4vw, 7dvh), 3.4rem);
		line-height: 1;
		letter-spacing: -0.03em;
		paint-order: stroke fill;
		-webkit-text-stroke: 0.2em var(--black);
		text-shadow: 0.04em 0.12em 0 var(--black);
		pointer-events: none;
	}

	/* Three slanted panels, a cream cut between them; the picked one opens. */
	.panels {
		--lean: 14px;
		position: fixed;
		inset: 0;
		display: flex;
		overflow: hidden;
		background: var(--cream);
	}
	.panel {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		display: block;
		padding: 0;
		overflow: hidden;
		border: 0;
		border-radius: 0;
		background: var(--black);
		box-shadow: none;
		color: var(--cream);
		text-align: left;
		cursor: pointer;
		clip-path: polygon(var(--slant) 0, 100% 0, calc(100% - var(--slant)) 100%, 0 100%);
		transition: flex-grow 480ms cubic-bezier(0.2, 1.2, 0.4, 1);
	}
	.panel:is(:hover, :active):not(:disabled) {
		background: var(--black);
		transform: none;
	}
	.panel + .panel {
		margin-left: calc(10px - var(--slant));
	}
	.panel:first-child {
		clip-path: polygon(0 0, 100% 0, calc(100% - var(--slant)) 100%, 0 100%);
	}
	.panel:last-child {
		clip-path: polygon(var(--slant) 0, 100% 0, 100% 100%, 0 100%);
	}
	.panel[aria-checked='true'] {
		flex-grow: 2.7;
		cursor: default;
	}
	.panel:focus-visible {
		outline: none;
	}
	.panel:focus-visible .name {
		text-decoration: underline;
	}
	.art {
		position: absolute;
		inset: calc(-1 * var(--lean)); /* room to lean (parallax.ts) */
		width: calc(100% + 2 * var(--lean));
		height: calc(100% + 2 * var(--lean));
		max-width: none;
		object-fit: cover;
		filter: saturate(0.5) brightness(0.55);
		transition:
			filter 300ms ease,
			translate 300ms ease-out;
	}
	.panel:hover .art {
		filter: saturate(0.9) brightness(0.8);
	}
	.panel[aria-checked='true'] .art {
		filter: none;
	}
	.panel[data-mode='nuzlocke'][aria-checked='true'] .art {
		filter: contrast(1.12) saturate(0.95) brightness(0.9);
	}
	[data-mode='rookie'] .art {
		object-position: 34% 50%;
	}
	[data-mode='experienced'] .art {
		object-position: 42% 50%;
	}
	[data-mode='nuzlocke'] .art {
		object-position: 22% 50%;
	}
	/* The mode's ink at its feet, dark enough to read on. */
	.panel::after {
		content: '';
		position: absolute;
		inset: 0;
		background:
			linear-gradient(#14090fcc, transparent 20%),
			linear-gradient(to top, var(--black) 12%, #14090fd9 36%, color-mix(in srgb, var(--mc) 30%, transparent) 58%, transparent 74%);
	}
	.words {
		position: absolute;
		z-index: 1;
		inset: auto 0 0;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		padding: 0 calc(var(--slant) + 1vw) 118px 3.4vw;
		text-shadow: 0 0 4px var(--black), 0 1px 10px var(--black);
	}
	.panel + .panel .words {
		padding-left: 4.8vw;
	}
	.panel:last-child .words {
		padding-right: 2.5vw;
	}
	.title {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
	}
	/* Rookie's joke is at the bottom of the picture: heads in holes, Red's and Dodrio's. The title takes the
	   sky, the picture moves up, and the dark stays under the holes. */
	.panel[data-mode='rookie'][aria-checked='true'] .words {
		inset: 0;
		justify-content: space-between;
		padding-top: calc(60px + max(0px, env(safe-area-inset-top) - 8px));
	}
	[data-mode='rookie'] .art {
		transform: translateY(-15%);
	}
	.panel[data-mode='rookie']::after {
		background:
			linear-gradient(#14090fcc, transparent 20%),
			linear-gradient(to top, var(--black) 15%, #14090fd9 23%, transparent 33%);
	}
	.name {
		transform-origin: 0 100%;
		transform: rotate(-2deg) skewX(-6deg);
		color: var(--mc);
		font-size: 1.75vw;
		line-height: 1.02;
		letter-spacing: -0.03em;
		text-wrap: balance;
		paint-order: stroke fill;
		-webkit-text-stroke: 0.2em var(--black);
	}
	.panel[aria-checked='true'] .name {
		font-size: min(5.2vw, 10dvh);
	}
	.panel[data-mode='nuzlocke'][aria-checked='true'] .name {
		font-size: min(2.9vw, 5.8dvh);
	}
	.sub {
		margin-top: 0.7rem;
		padding: 0.2em 0.6em 0.25em;
		background: var(--cream);
		color: var(--black);
		font-size: clamp(0.8rem, 1.15vw, 1.3rem);
		line-height: 1.1;
		text-shadow: none;
		transform: skewX(-8deg);
	}
	.tag {
		margin-top: 0.8rem;
		font-size: 1rem;
		font-weight: 600;
	}
	.rates {
		display: flex;
		gap: 1.3rem;
		margin-top: 0.6rem;
		font-size: 0.95rem;
		font-weight: 700;
	}
	.rates b {
		margin-right: 0.15rem;
		color: var(--mc);
		font-size: 1.7rem;
		line-height: 1;
		letter-spacing: -0.03em;
	}
	.panel:not([aria-checked='true']) :is(.tag, .features) {
		display: none;
	}

	.features {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.5rem;
		width: 100%;
		margin-top: 0.9rem;
	}
	.feature {
		display: flex;
		align-items: center;
		gap: 0.65rem;
		min-width: 0;
		padding: 0.5rem 0.7rem;
		border-radius: 12px;
		background: var(--black);
		box-shadow: inset 0 0 0 2px color-mix(in srgb, var(--mc) 55%, transparent);
		animation: pop 340ms calc(90ms + var(--i) * 45ms) cubic-bezier(0.2, 1.6, 0.4, 1) backwards;
	}
	.feature.rule {
		background: #b3261a;
		box-shadow: none;
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(14px) scale(0.86);
		}
	}
	.feature img {
		flex: none;
		width: 48px;
		height: 48px;
		margin: -6px;
		image-rendering: pixelated;
		filter: drop-shadow(0 2px 0 #0008);
	}
	.feature span {
		display: grid;
		gap: 1px;
		min-width: 0;
	}
	.feature b {
		font-size: 0.98rem;
		font-weight: 800;
		line-height: 1.15;
	}
	.feature small {
		color: #fff8eecc;
		font-size: 0.82rem;
		line-height: 1.2;
	}

	/* The hosts sing on, either side of the buttons and under the words: the screen's edge cuts them at the waist. */
	.host {
		--tall: 210px;
		position: relative;
		width: calc(var(--tall) * 0.75);
		height: 62px;
		pointer-events: none;
	}
	.host > :global(*) {
		position: absolute;
		top: -26px;
		height: var(--tall);
		width: 100%;
	}

	.controls {
		position: fixed;
		z-index: 2;
		inset: auto 0 0;
		display: grid;
		justify-items: center;
		gap: 0.6rem;
		padding: 0 max(1rem, env(safe-area-inset-right)) max(1.5rem, env(safe-area-inset-bottom)) max(1rem, env(safe-area-inset-left));
		pointer-events: none;
	}
	.controls > * {
		pointer-events: auto;
	}
	.note {
		padding: 0.5rem 0.9rem;
		border-radius: 12px;
		background: var(--cream);
		color: var(--black);
		font-weight: 700;
	}
	.tabs {
		display: none;
	}
	.act {
		display: flex;
		gap: 0.7rem;
	}
	.back,
	.launch {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.6rem;
		box-sizing: border-box;
		height: 62px;
		border: 0;
		border-radius: 16px;
		line-height: 1.05;
		letter-spacing: -0.02em;
		text-decoration: none;
		transition:
			transform 120ms ease,
			box-shadow 120ms ease,
			background-color 240ms ease;
	}
	.back {
		padding: 0 1.3rem;
		background: var(--black);
		color: var(--cream);
		font-size: 1rem;
		box-shadow: inset 0 0 0 2px #fff8ee40;
	}
	.back:hover {
		background: #33202a;
	}
	.launch {
		min-width: 19rem;
		padding: 0 1.8rem;
		background: var(--mc);
		color: var(--black);
		font-size: 1.25rem;
		box-shadow: 0 6px 0 var(--black);
		cursor: pointer;
	}
	.launch:hover:not(:disabled) {
		background: color-mix(in srgb, var(--mc) 80%, white);
		transform: translateY(-2px);
		box-shadow: 0 8px 0 var(--black);
	}
	.launch:active:not(:disabled) {
		transform: translateY(5px);
		box-shadow: 0 1px 0 var(--black);
	}
	.back:focus-visible,
	.launch:focus-visible,
	.tabs button:focus-visible {
		outline: 3px solid var(--cream);
		outline-offset: 3px;
	}

	/* Upright: one scene at a time. The pictures share a coast, so a pick crossfades the trainer in place. */
	@media (orientation: portrait) {
		.host {
			display: none; /* no room, and no hover */
		}
		h1 {
			position: absolute;
			width: 1px;
			height: 1px;
			overflow: hidden;
			clip-path: inset(50%);
		}
		.panels {
			display: block;
			background: var(--black);
		}
		.panel,
		.panel + .panel,
		.panel:is(:first-child, :last-child) {
			position: absolute;
			inset: 0;
			width: 100%;
			margin: 0;
			clip-path: none;
			background: none;
			opacity: 0;
			visibility: hidden;
			transition:
				opacity 420ms ease,
				visibility 420ms;
		}
		.panel[aria-checked='true'] {
			opacity: 1;
			visibility: visible;
		}
		.art {
			height: 62dvh;
		}
		[data-mode='rookie'] .art {
			object-position: 24% 50%;
			transform: none;
		}
		.panel::after {
			background:
				linear-gradient(#14090fcc, transparent 16%),
				linear-gradient(to top, var(--black) 40%, #14090fb3 54%, color-mix(in srgb, var(--mc) 25%, transparent) 66%, transparent 78%);
		}
		.panel[data-mode='rookie']::after {
			background:
				linear-gradient(#14090fcc, transparent 16%),
				linear-gradient(to top, var(--black) 38%, #14090f99 42%, transparent 47%);
		}
		.words,
		.panel + .panel .words {
			padding: 0 max(1rem, env(safe-area-inset-right)) calc(136px + max(0.85rem, env(safe-area-inset-bottom))) max(1rem, env(safe-area-inset-left));
		}
		.panel[aria-checked='true'] .name {
			font-size: min(11.5vw, 5rem);
		}
		.panel[data-mode='nuzlocke'][aria-checked='true'] .name {
			font-size: min(6.7vw, 3.4rem);
		}
		.sub {
			font-size: 0.95rem;
		}
		.tag {
			margin-top: 0.5rem;
			font-size: 0.92rem;
		}
		.rates {
			margin-top: 0.4rem;
			font-size: 0.85rem;
		}
		.rates b {
			font-size: 1.45rem;
		}
		.features {
			grid-template-columns: 1fr 1fr;
			gap: 0.35rem;
			margin-top: 0.6rem;
		}
		.feature {
			gap: 0.45rem;
			padding: 0.32rem 0.45rem;
			border-radius: 10px;
		}
		.feature:last-child:nth-child(odd) {
			grid-column: 1 / -1;
		}
		.feature img {
			width: 24px;
			height: 24px;
			margin: 0;
		}
		.feature b {
			font-size: 0.8rem;
		}
		.feature small {
			font-size: 0.69rem;
		}
		.controls {
			gap: 0.5rem;
			padding-bottom: max(0.85rem, env(safe-area-inset-bottom));
			justify-items: stretch;
		}
		.tabs {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 0.35rem;
		}
		.tabs button {
			display: grid;
			justify-items: center;
			gap: 2px;
			min-height: 48px;
			padding: 0.3rem 0;
			border: 0;
			border-radius: 12px;
			background: #33202a;
			box-shadow: none;
			color: var(--cream);
			font-size: 0.78rem;
			letter-spacing: -0.02em;
			line-height: 1.1;
		}
		.tabs small {
			font-family: var(--font-body);
			font-size: 0.7rem;
			font-weight: 700;
			opacity: 0.8;
		}
		.tabs button[aria-pressed='true'] {
			background: var(--mc);
			color: var(--black);
		}
		.back,
		.launch {
			height: 54px;
		}
		.back {
			padding: 0 0.9rem;
			font-size: 0.8rem;
		}
		.launch {
			flex: 1;
			min-width: 0;
			padding: 0 0.8rem;
			font-size: 1rem;
			box-shadow: none;
		}
	}
	/* Laptops: lower words, so the trainer keeps their face. */
	@media (orientation: landscape) and (max-height: 820px) {
		.host {
			--tall: 170px;
		}
		.host > :global(*) {
			top: -8px;
		}
		.words {
			padding-bottom: 96px;
		}
		.panel[data-mode='nuzlocke'][aria-checked='true'] .name {
			font-size: min(2.6vw, 5dvh);
		}
		.panel[data-mode='rookie'][aria-checked='true'] .name {
			font-size: min(4vw, 7dvh);
		}
		.panel[data-mode='rookie'] .tag,
		.panel[data-mode='nuzlocke'] :is(.tag, small) {
			display: none;
		}
		.feature {
			padding-block: 0.25rem;
		}
		.controls {
			padding-bottom: 1rem;
		}
	}
	@media (orientation: portrait) and (max-height: 600px) {
		.tag {
			display: none;
		}
		.panel[data-mode='nuzlocke'][aria-checked='true'] .name {
			font-size: 5.8vw;
		}
		.tabs button {
			font-size: 0.68rem;
		}
	}
	/* Small phones: titles say enough. */
	@media (orientation: portrait) and (max-height: 740px), (max-height: 560px) {
		.feature small {
			display: none;
		}
	}
	@media (max-width: 350px) {
		.back span {
			display: none;
		}
	}
	/* Sideways phones. */
	@media (orientation: landscape) and (max-height: 560px) {
		h1 {
			margin-top: -2rem;
			font-size: 1.15rem;
		}
		.words {
			padding-bottom: 66px;
		}
		.name {
			font-size: 1.6vw;
		}
		.tag {
			font-size: 0.8rem;
			margin-top: 0.3rem;
		}
		.sub {
			margin-top: 0.35rem;
			font-size: 0.72rem;
		}
		.rates {
			gap: 0.8rem;
			margin-top: 0.2rem;
			font-size: 0.75rem;
		}
		.rates b {
			font-size: 1.1rem;
		}
		.features {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 0.25rem;
			margin-top: 0.35rem;
		}
		.feature {
			gap: 0.3rem;
			padding: 0.2rem 0.35rem;
			border-radius: 8px;
		}
		.feature img {
			width: 24px;
			height: 24px;
			margin: -2px;
		}
		.feature b {
			font-size: 0.66rem;
		}
		.controls {
			padding-bottom: max(0.6rem, env(safe-area-inset-bottom));
		}
		.back,
		.launch {
			height: 44px;
			font-size: 0.85rem;
			border-radius: 12px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.panel,
		.panel:is(:first-child, :last-child),
		.art,
		.feature {
			animation: none;
			transition: none;
		}
	}
</style>
