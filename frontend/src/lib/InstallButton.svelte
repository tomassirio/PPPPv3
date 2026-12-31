<script lang="ts" module>
	// Chrome says once that it can install: before this loads (app.html keeps it) or after.
	type InstallEvent = Event & { prompt(): Promise<{ outcome: 'accepted' | 'dismissed' }> };
	let offer = $state.raw<InstallEvent | null>(null);
	let done = $state(false);
	if (typeof window !== 'undefined') {
		offer = (window as { installOffer?: InstallEvent }).installOffer ?? null;
		addEventListener('beforeinstallprompt', (e) => {
			offer = e as InstallEvent;
		});
		addEventListener('appinstalled', () => {
			done = true;
			offer = null;
		});
	}
</script>

<script lang="ts">
	// The sign-in screen on a phone: put the game on the home screen, in one press or by the steps.
	import { MediaQuery } from 'svelte/reactivity';
	import { effects } from './calm.svelte.ts';
	import { icons } from './icons.ts';
	import { installWay } from './install.ts';

	const touch = new MediaQuery('(pointer: coarse)');
	const app = new MediaQuery('(display-mode: fullscreen), (display-mode: standalone)');
	const iosApp = 'standalone' in navigator && navigator.standalone === true;
	const way = $derived(installWay({ touch: touch.current, installed: app.current || iosApp || done, canPrompt: !!offer, ua: navigator.userAgent, touchPoints: navigator.maxTouchPoints }));

	async function install() {
		if (!offer) return; // the steps: popovertarget opens them
		const e = offer;
		try {
			if ((await e.prompt()).outcome === 'accepted') done = true;
		} finally {
			offer = null; // it asks only once: after a no, the steps
		}
	}
</script>

{#snippet icon(d: string, width = 2.4)}
	<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width={width} stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

{#if way}
	<button type="button" class:hops={!effects.calm} aria-label="Install the app" popovertarget={offer ? undefined : 'install-steps'} onclick={install}>
		<svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<path d="M7 2h10a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2z" />
			<path class="arrow" d="M12 6v9M8.5 11.5L12 15l3.5-3.5" />
			<path d="M10 18.8h4" />
		</svg>
	</button>
	<div class="steps" id="install-steps" popover="auto" role="dialog" aria-label="Install the app">
		<ol>
			{#if way === 'share'}
				<li>{@render icon('M12 15V3M8 6.5L12 3l4 3.5M8 10H5v11h14V10h-3')} Share</li>
			{:else}
				<li>{@render icon('M12 5h.01M12 12h.01M12 19h.01', 4.5)} Browser menu</li>
			{/if}
			<li>{@render icon('M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM12 8v8M8 12h8')} Add to Home Screen</li>
		</ol>
		<button type="button" class="close" aria-label="Close" popovertarget="install-steps" popovertargetaction="hide">{@render icon(icons.close)}</button>
	</div>
{/if}

<style>
	/* Beside the Music button, wherever that stands (MusicButton). */
	button {
		position: absolute;
		z-index: 4;
		right: calc(max(20px, env(safe-area-inset-right)) + 60px);
		bottom: max(20px, env(safe-area-inset-bottom));
		display: grid;
		place-items: center;
		width: 48px;
		height: 48px;
		padding: 0;
		border: 3px solid var(--black);
		border-radius: 50%;
		background: var(--cream);
		color: var(--black);
		cursor: pointer;
	}
	.steps {
		position: fixed;
		inset: auto max(20px, env(safe-area-inset-right)) calc(max(20px, env(safe-area-inset-bottom)) + 60px) auto;
		margin: 0;
		padding: 16px 56px 16px 18px;
		border: 3px solid var(--cream);
		border-radius: 18px;
		background: var(--black);
		color: var(--cream);
		font: 800 15px/1.2 var(--font-body);
	}
	@media (orientation: portrait) {
		button {
			inset: max(16px, env(safe-area-inset-top)) auto auto calc(max(16px, env(safe-area-inset-left)) + 60px);
		}
		.steps {
			inset: calc(max(16px, env(safe-area-inset-top)) + 60px) auto auto max(16px, env(safe-area-inset-left));
		}
	}
	ol {
		display: grid;
		gap: 14px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	li svg {
		flex: none;
		color: #ffd24a;
	}
	.close {
		inset: 4px 4px auto auto;
		width: 44px;
		height: 44px;
		border: 0;
		background: none;
		color: var(--cream);
	}
	/* Over the app's own hover: the poster keeps its colours. */
	button:not(.close):hover:not(:disabled) {
		border-color: var(--black);
		background: var(--cream);
	}
	button:focus-visible {
		outline: 3px solid var(--cream);
		outline-offset: 3px;
	}
	.hops {
		animation: hop 4s 1.5s infinite;
	}
	.hops .arrow {
		animation: drop 4s 1.5s infinite;
	}
	@keyframes hop {
		0%,
		24%,
		100% {
			transform: none;
		}
		6% {
			transform: translateY(-9px) rotate(-7deg);
		}
		12% {
			transform: scale(1.1, 0.9);
		}
		18% {
			transform: translateY(-4px) rotate(5deg);
		}
	}
	@keyframes drop {
		0%,
		30%,
		100% {
			transform: none;
			opacity: 1;
		}
		8% {
			transform: translateY(5px);
			opacity: 0;
		}
		9% {
			transform: translateY(-8px);
			opacity: 0;
		}
		18% {
			transform: none;
			opacity: 1;
		}
	}
</style>
