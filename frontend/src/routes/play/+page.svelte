<script lang="ts">
	import { onMount } from 'svelte';
	import { playSocket, today as fetchToday, type Today } from '#lib/api.ts';
	import { Frames, W, H } from '#lib/screen.ts';
	import { tintOf } from '#lib/tint.ts';
	import type { Side } from '#lib/api.ts';
	import { Speaker } from '#lib/audio.ts';
	import { listenKeyboard, listenGamepads, type Button } from '#lib/input.ts';

	let canvas: HTMLCanvasElement;
	let status = $state<'connecting' | 'playing' | 'restarting' | 'closed'>('connecting');
	let error = $state('');
	let ws: WebSocket | undefined;
	const speaker = new Speaker();

	let toasts = $state<{ id: number; text: string }[]>([]);
	let today = $state<Today | null>(null);
	let toastId = 0;
	let tint = $state<Side | null>(null);
	let tintColour = $state<Side>('magma'); // the last one: a fade-out keeps its colour

	const loadToday = () => fetchToday().then((t) => (today = t), () => {});
	function toast(text: string) {
		const id = ++toastId;
		toasts.push({ id, text });
		setTimeout(() => (toasts = toasts.filter((t) => t.id !== id)), 4000);
		loadToday();
	}

	function press(b: Button, down: boolean) {
		speaker.start(); // sound may start only from a gesture
		if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ b, d: down }));
	}

	function connect() {
		const ctx = canvas.getContext('2d')!;
		const image = ctx.createImageData(W, H);
		const frames = new Frames();
		let chain = Promise.resolve(); // frames are deltas: decode strictly in order
		status = 'connecting';
		error = '';
		ws = playSocket();
		ws.binaryType = 'arraybuffer';
		ws.onmessage = (e) => {
			if (typeof e.data === 'string') {
				let m;
				try {
					m = JSON.parse(e.data) ?? {};
				} catch {
					return; // not ours: ignore, never break the socket
				}
				if (m.status === 'restarting') status = 'restarting';
				if (m.toast) toast(m.toast);
				const t = tintOf(m);
				if (t !== undefined) {
					tint = t;
					if (t) tintColour = t;
				}
				return;
			}
			const msg = new Uint8Array(e.data);
			if (msg[0] === 0x56 /* V */) {
				status = 'playing';
				chain = chain
					.then(() => frames.apply(msg.subarray(1)))
					.then((px) => {
						image.data.set(px);
						ctx.putImageData(image, 0, 0);
					});
			} else if (msg[0] === 0x41 /* A */) {
				speaker.push(e.data.slice(1));
			}
		};
		ws.onclose = (e) => {
			status = 'closed';
			error = e.code === 1006 ? 'Lost the connection.' : e.reason || 'The Game Boy went away.';
		};
	}

	onMount(() => {
		connect();
		loadToday();
		const offKeys = listenKeyboard(press);
		const offPads = listenGamepads(press);
		return () => {
			offKeys();
			offPads();
			ws?.close();
			speaker.close();
		};
	});

	// On-screen pad: each button follows its own pointer, so several can be held at once.
	function hold(b: Button) {
		return (el: HTMLElement) => {
			const down = (e: PointerEvent) => {
				e.preventDefault();
				el.setPointerCapture(e.pointerId);
				press(b, true);
			};
			const up = () => press(b, false);
			el.addEventListener('pointerdown', down);
			el.addEventListener('pointerup', up);
			el.addEventListener('pointercancel', up);
			return () => {
				el.removeEventListener('pointerdown', down);
				el.removeEventListener('pointerup', up);
				el.removeEventListener('pointercancel', up);
			};
		};
	}
</script>

<div class="play">
	<div class="screen">
		<canvas bind:this={canvas} width={W} height={H}></canvas>
		<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
		{#if status !== 'playing'}
			<div class="overlay">
				{#if status === 'connecting'}Turning it on…
				{:else if status === 'restarting'}Restarting…
				{:else}
					<p>{error}</p>
					<button onclick={connect}>Reconnect</button>
				{/if}
			</div>
		{/if}
		<div class="toasts" aria-live="polite">
			{#each toasts as t (t.id)}<p>{t.text}</p>{/each}
		</div>
		{#if today}<p class="today">{Math.round(today.used)} of {today.cap} today</p>{/if}
	</div>

	<div class="pad" aria-label="Game Boy buttons">
		<div class="shoulders">
			<button {@attach hold('l')}>L</button>
			<button {@attach hold('r')}>R</button>
		</div>
		<div class="dpad">
			<button class="up" {@attach hold('up')} aria-label="Up">▲</button>
			<button class="left" {@attach hold('left')} aria-label="Left">◀</button>
			<button class="right" {@attach hold('right')} aria-label="Right">▶</button>
			<button class="down" {@attach hold('down')} aria-label="Down">▼</button>
		</div>
		<div class="ab">
			<button class="b" {@attach hold('b')}>B</button>
			<button class="a" {@attach hold('a')}>A</button>
		</div>
		<div class="menu">
			<button {@attach hold('select')}>Select</button>
			<button {@attach hold('start')}>Start</button>
		</div>
	</div>

	<p class="help muted">Arrows · X = A · Z = B · Enter = Start · Backspace = Select · A/S = L/R · or a gamepad. <a href="/">Home</a></p>
</div>

<style>
	.play {
		display: flex;
		flex-direction: column;
		align-items: center;
		min-height: 100svh;
		min-height: 100dvh;
		padding: 1rem;
		box-sizing: border-box;
		gap: 1rem;
	}
	.screen {
		--tint-strength: 0.18; /* how strongly the holder's colour washes over the game */
		position: relative;
		/* As wide as fits, keeping 3:2 and leaving room for the help line (or the pad on phones). */
		width: min(100%, calc((100dvh - 6rem) * 1.5));
	}
	canvas {
		display: block;
		width: 100%;
		image-rendering: pixelated;
		background: #000;
		border-radius: 4px;
	}
	/* The holder's colour over the game (turf war): under the overlay, toasts and today counter. */
	.tint {
		position: absolute;
		inset: 0;
		border-radius: 4px;
		pointer-events: none;
		mix-blend-mode: color;
		opacity: 0;
		transition: opacity 1s;
	}
	.tint.magma {
		background: var(--magma);
	}
	.tint.aqua {
		background: var(--aqua);
	}
	.tint.on {
		opacity: var(--tint-strength);
	}
	@media (prefers-reduced-motion: reduce) {
		.tint {
			transition: none;
		}
	}
	.overlay {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 0.5rem;
		background: rgb(0 0 0 / 0.6);
		font-family: var(--font-display);
	}
	.toasts {
		position: absolute;
		top: 1.75rem; /* under the today counter */
		right: 0.5rem;
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 0.25rem;
		pointer-events: none;
	}
	.toasts p {
		margin: 0;
		padding: 0.25rem 0.6rem;
		background: rgb(0 0 0 / 0.75);
		border-radius: 4px;
		font-family: var(--font-display);
	}
	.today {
		/* over the screen's corner: takes no height, so the screen-size budgets stay right */
		position: absolute;
		top: 0.25rem;
		right: 0.25rem;
		margin: 0;
		padding: 0.1rem 0.4rem;
		font-size: 0.75rem;
		color: #fff;
		background: rgb(0 0 0 / 0.5);
		border-radius: 4px;
		pointer-events: none;
	}
	.pad {
		display: none;
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
	}
	.pad button {
		min-width: 44px;
		min-height: 44px;
		padding: 0;
	}
	@media (pointer: coarse) {
		.screen {
			width: min(100%, calc((100dvh - 20rem) * 1.5));
		}
		.help {
			display: none;
		}
		.pad {
			display: grid;
			grid-template: 'sh sh' auto 'dpad ab' auto 'menu menu' auto / 1fr 1fr;
			gap: 1rem;
			width: 100%;
			max-width: 26rem;
		}
	}
	.shoulders {
		grid-area: sh;
		display: flex;
		justify-content: space-between;
	}
	.shoulders button {
		width: 5rem;
	}
	.dpad {
		grid-area: dpad;
		display: grid;
		grid-template: '. up .' 'left . right' '. down .' / 3.5rem 3.5rem 3.5rem;
		grid-auto-rows: 3.5rem;
	}
	.dpad .up {
		grid-area: up;
	}
	.dpad .left {
		grid-area: left;
	}
	.dpad .right {
		grid-area: right;
	}
	.dpad .down {
		grid-area: down;
	}
	.ab {
		grid-area: ab;
		display: flex;
		gap: 1rem;
		align-items: center;
		justify-content: flex-end;
	}
	.ab button {
		width: 4.5rem;
		height: 4.5rem;
		border-radius: 50%;
	}
	.ab .b {
		margin-top: 2.5rem;
	}
	.menu {
		grid-area: menu;
		display: flex;
		justify-content: center;
		gap: 1rem;
	}
	.help {
		font-size: 0.85rem;
		text-align: center;
	}
</style>
