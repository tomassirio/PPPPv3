<script lang="ts">
	// Settings' Controls: the handheld with your keys, or your gamepad's buttons, on its buttons. Pick one,
	// then press the new key or button; a taken one swaps. Escape or the same button cancels. The left
	// stick always moves too. This browser's. Touch screens have no keyboard: the gamepad only.
	import { onMount } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import Handheld from './Handheld.svelte';
	import type { Side } from './api.ts';
	import { BUTTON_LABELS, BUTTON_ORDER, DEFAULT_KEYMAP, DEFAULT_PADMAP, formatKeyCode, padName, rebindButton, resolveShell, type BindableButton, type Prefs } from './prefs.ts';

	let { prefs, side, onchange }: { prefs: Prefs; side: Side | null; onchange: (next: Prefs) => void } = $props();
	const mouse = new MediaQuery('(pointer: fine)');
	const narrow = new MediaQuery('(max-width: 767px)');
	let wants = $state<'keys' | 'pad'>('keys');
	const view = $derived(mouse.current ? wants : 'pad');
	let pad = $state('');
	let asking = $state<BindableButton | null>(null);

	const arrows: Record<string, string> = { Up: '↑', Down: '↓', Left: '←', Right: '→' };
	const keys = $derived(
		Object.fromEntries(
			BUTTON_ORDER.map((b) => [b, view === 'keys' ? formatKeyCode(prefs.keymap[b]) : padName(prefs.padmap[b]).replace(/^D-pad (\w+)$/, (_, d) => arrows[d])])
		) as Record<BindableButton, string>
	);
	const pressed = () => {
		const g = navigator.getGamepads?.().find((g) => g && g.connected);
		return g ? g.buttons.flatMap((b, i) => (b.pressed ? [i] : [])) : [];
	};

	// Asking the gamepad: the first button pressed that was not held when it began.
	$effect(() => {
		const b = asking;
		if (!b || view !== 'pad') return;
		const held = new Set(pressed());
		let raf = requestAnimationFrame(function poll() {
			const now = pressed();
			const i = now.find((i) => !held.has(i));
			for (const h of [...held]) if (!now.includes(h)) held.delete(h);
			if (i !== undefined) {
				onchange({ ...prefs, padmap: rebindButton(prefs.padmap, b, i) });
				asking = null;
				return;
			}
			raf = requestAnimationFrame(poll);
		});
		return () => cancelAnimationFrame(raf);
	});

	onMount(() => {
		const scan = () => (pad = navigator.getGamepads?.().find((g) => g && g.connected)?.id ?? '');
		const onKey = (e: KeyboardEvent) => {
			if (!asking) return;
			if (e.code !== 'Escape' && view === 'pad') return;
			e.preventDefault();
			e.stopPropagation();
			if (e.code !== 'Escape') onchange({ ...prefs, keymap: rebindButton(prefs.keymap, asking, e.code) });
			asking = null;
		};
		scan();
		addEventListener('gamepadconnected', scan);
		addEventListener('gamepaddisconnected', scan);
		addEventListener('keydown', onKey, true);
		return () => {
			removeEventListener('gamepadconnected', scan);
			removeEventListener('gamepaddisconnected', scan);
			removeEventListener('keydown', onKey, true);
		};
	});

	function reset() {
		asking = null;
		onchange(view === 'keys' ? { ...prefs, keymap: { ...DEFAULT_KEYMAP } } : { ...prefs, padmap: { ...DEFAULT_PADMAP } });
	}
	const can = $derived(view === 'keys' || !!pad);
	const line = $derived(
		asking
			? `Press the new ${view === 'keys' ? 'key' : 'button'} for ${BUTTON_LABELS[asking]}`
			: can
				? 'Pick a button to change it'
				: 'Connect a controller and press any button on it'
	);
</script>

<div class="tools">
	{#if mouse.current}
		<div class="seg" role="tablist" aria-label="What you play with">
			<button type="button" role="tab" aria-selected={view === 'keys'} onclick={() => ((wants = 'keys'), (asking = null))}>Keyboard</button>
			<button type="button" role="tab" aria-selected={view === 'pad'} onclick={() => ((wants = 'pad'), (asking = null))}>Controller</button>
		</div>
	{/if}
	{#if view === 'pad' && pad}<span class="muted pad-name">{pad}</span>{/if}
	<button type="button" class="reset" onclick={reset}>Reset to defaults</button>
</div>
<div class="stage">
	<Handheld shell={resolveShell(prefs.shell, prefs.plastic, side)} form={narrow.current ? 'pad' : 'gba'} {keys} {asking} onpick={can ? (b) => (asking = asking === b ? null : b) : undefined}>
		<b class="line" class:hot={!!asking}>{line}</b>
		{#if asking}<span>Escape cancels</span>{/if}
	</Handheld>
</div>
{#if narrow.current}<p class="muted" aria-live="polite">{line}</p>{/if}

<style>
	.tools {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
	}
	.pad-name {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.85rem;
	}
	.reset {
		margin-left: auto;
		border: 0;
		border-radius: 0;
		padding: 0 1.3rem;
		background: var(--black);
		color: var(--cream);
		font-weight: 800;
		clip-path: polygon(7px 0, 100% 0, calc(100% - 7px) 100%, 0 100%);
	}
	.reset:hover:not(:disabled) {
		background: var(--raised);
	}
	.reset:focus-visible {
		outline-offset: -4px;
	}
	.stage {
		width: min(100%, 56rem, (100dvh - 17rem) * 2.164); /* the GBA's 844:390 in the height there is */
		align-self: center;
	}
	.line {
		font: 400 1.35rem/1.25 var(--poster);
	}
	.hot {
		color: #f2c14e;
	}
	p {
		margin: 0;
		padding: 0.6rem 1rem;
		background: var(--black);
		color: var(--cream);
		font-weight: 700;
		text-align: center;
	}
	@media (max-width: 767px) {
		.stage {
			width: min(100%, 390px);
		}
	}
</style>
