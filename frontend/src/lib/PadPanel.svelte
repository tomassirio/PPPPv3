<script lang="ts">
	// Settings' Controller (canvas SettingsDesk, 8e): which gamepad button plays each GBA button. Pick a
	// row, press a button on the pad; Escape or the row again cancels. The left stick always moves too.
	// This browser's (prefs.padmap), as the keys are.
	import { onMount } from 'svelte';
	import { BUTTON_LABELS, BUTTON_ORDER, DEFAULT_PADMAP, padName, rebindButton, type BindableButton, type Prefs } from './prefs.ts';

	let { prefs, onchange }: { prefs: Prefs; onchange: (next: Prefs) => void } = $props();
	let pad = $state('');
	let listening = $state<BindableButton | null>(null);

	const pressed = () => {
		const g = navigator.getGamepads?.().find((g) => g && g.connected);
		return g ? g.buttons.flatMap((b, i) => (b.pressed ? [i] : [])) : [];
	};

	// While listening: the first button pressed that was not held when listening began.
	$effect(() => {
		const b = listening;
		if (!b) return;
		const held = new Set(pressed());
		let raf = requestAnimationFrame(function poll() {
			const now = pressed();
			const i = now.find((i) => !held.has(i));
			for (const h of [...held]) if (!now.includes(h)) held.delete(h);
			if (i !== undefined) {
				onchange({ ...prefs, padmap: rebindButton(prefs.padmap, b, i) });
				listening = null;
				return;
			}
			raf = requestAnimationFrame(poll);
		});
		return () => cancelAnimationFrame(raf);
	});

	onMount(() => {
		const scan = () => (pad = navigator.getGamepads?.().find((g) => g && g.connected)?.id ?? '');
		const esc = (e: KeyboardEvent) => e.code === 'Escape' && (listening = null);
		scan();
		addEventListener('gamepadconnected', scan);
		addEventListener('gamepaddisconnected', scan);
		addEventListener('keydown', esc);
		return () => {
			removeEventListener('gamepadconnected', scan);
			removeEventListener('gamepaddisconnected', scan);
			removeEventListener('keydown', esc);
		};
	});
</script>

<div class="head">
	<h2>Controller {#if pad}<span class="muted">{pad}</span>{/if}</h2>
	<button type="button" class="reset" onclick={() => ((listening = null), onchange({ ...prefs, padmap: { ...DEFAULT_PADMAP } }))}>Reset defaults</button>
</div>
<div class="rows">
	{#each BUTTON_ORDER as b (b)}
		<button type="button" class="row" class:listening={listening === b} disabled={!pad} onclick={() => (listening = listening === b ? null : b)}>
			<span>{BUTTON_LABELS[b]}</span>
			<span class="muted">{listening === b ? 'Press a button…' : padName(prefs.padmap[b])}</span>
		</button>
	{/each}
</div>
<p class="muted hint">
	{pad ? 'Pick a row, then press the button on the controller. The left stick moves too.' : 'Connect a USB or Bluetooth controller and press a button to wake it, then rebind here.'}
</p>

<style>
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
	}
	h2 span {
		font-weight: 400;
		font-size: 0.85rem;
	}
	.reset {
		min-height: 34px;
		padding: 0 0.75rem;
		font-size: 0.8rem;
		color: var(--text-2);
	}
	.rows {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		column-gap: 1.5rem;
	}
	@media (max-width: 860px) {
		.rows {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	.row {
		justify-content: space-between;
		min-height: 36px;
		padding: 0 0.25rem;
		border: 0;
		border-bottom: 1px solid var(--rule);
		border-radius: 0;
		background: transparent;
		font-size: 0.85rem;
		font-weight: 500;
	}
	.row:disabled {
		cursor: default;
		opacity: 1;
	}
	.row.listening {
		color: var(--accent-tint);
		border-bottom-color: var(--accent);
	}
	.hint {
		margin: 0;
		font-size: 0.85rem;
	}
	@media (pointer: coarse) {
		.reset,
		.row {
			min-height: 44px;
		}
	}
</style>
