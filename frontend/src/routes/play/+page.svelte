<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { playSocket, today as fetchToday, type Today, type Side } from '#lib/api.ts';
	import { Frames, W, H } from '#lib/screen.ts';
	import { tintOf } from '#lib/tint.ts';
	import { Speaker } from '#lib/audio.ts';
	import { listenKeyboard, listenGamepads, type Button } from '#lib/input.ts';
	import { gameName, played, sideName } from '#lib/names.ts';
	import Ghosts from '#lib/Ghosts.svelte';
	import { live } from '#lib/live.svelte.ts';
	import { onTile } from '#lib/ground.ts';
	import { HoldA } from '#lib/hold.ts';
	import NoteGlows from '#lib/NoteGlows.svelte';
	import Prints from '#lib/Prints.svelte';
	import StainMarks from '#lib/StainMarks.svelte';
	import StainEntry from '#lib/StainEntry.svelte';
	import GroundBox from '#lib/GroundBox.svelte';
	import NoteEntry from '#lib/NoteEntry.svelte';
	import Composer from '#lib/Composer.svelte';
	import Chat from '#lib/Chat.svelte';
	import Bubbles from '#lib/Bubbles.svelte';

	let canvas: HTMLCanvasElement;
	let status = $state<'connecting' | 'playing' | 'restarting' | 'closed'>('connecting');
	let closed = $state({ title: '', line: '' });
	let ws: WebSocket | undefined;
	const speaker = new Speaker();

	let toasts = $state<{ id: number; text: string }[]>([]);
	let today = $state<Today | null>(null);
	let run = $state<brain.Run | null>(null);
	let progress = $state<brain.Progress | null>(null);
	let toastId = 0;
	let tint = $state<Side | null>(null);
	let tintColour = $state<Side>('magma'); // the last one: a fade-out keeps its colour
	const badgeNames = ['Stone', 'Knuckle', 'Dynamo', 'Heat', 'Balance', 'Feather', 'Mind', 'Rain'];

	const loadToday = () => fetchToday().then((t) => (today = t), () => {});
	const loadProgress = () => brain.progress().then((p) => (progress = p), () => {});
	// A toast stays 8 s (its bubble's animation; hovering holds it) and leaves when the animation ends.
	function toast(text: string) {
		toasts.push({ id: ++toastId, text });
		loadToday();
	}
	const drop = (id: number) => (toasts = toasts.filter((t) => t.id !== id));

	function send(b: Button, down: boolean) {
		if (ws?.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ b, d: down }));
	}

	// Notes (social spec, "The box", "The composer"): what lies on your tile shows in the box, which R
	// focuses; holding A while free opens the composer, which takes every key until it closes.
	let composing = $state(false);
	let composer: Composer | undefined = $state();
	let box: GroundBox | undefined = $state();
	let boxFocus = $state(false);
	let admin = $state(false);
	const you = $derived(live.here?.you);
	const notesHere = $derived(you ? onTile(live.ground.notes, you).toSorted((a, b) => +(a.scope === 'team') - +(b.scope === 'team')) : []);
	const stainsHere = $derived(you ? onTile(live.ground.stains, you) : []);
	const boxOpen = $derived(!!you?.ow && !!you.free && !composing && notesHere.length + stainsHere.length > 0);
	$effect(() => {
		if (!boxOpen) boxFocus = false; // walking off the tile closes it
	});
	const holdA = new HoldA(
		() => !!(live.here?.you.ow && live.here.you.free),
		() => {
			send('a', false); // the game sees A let go and gets no keys until the composer closes
			composing = true;
		}
	);
	function noteLeft() {
		composing = false;
		toast('Note left');
	}

	function press(b: Button, down: boolean) {
		speaker.start(); // sound may start only from a gesture
		if (!down) {
			holdA.press(b, false);
			return send(b, false); // a release always reaches the game: nothing stays held behind the box or the composer
		}
		if (composing) return void composer?.button(b);
		if (boxFocus) return void box?.button(b);
		if (b === 'r' && boxOpen) return void (boxFocus = true); // R does nothing in Hoenn's overworld
		holdA.press(b, true);
		send(b, true);
	}

	// Space toggles fast mode (the console runs 4 frames a tick); it is always off on a fresh socket.
	let fast = $state(false);
	function setFast(on: boolean) {
		fast = on;
		speaker.start();
		send('fast', on);
	}

	function connect() {
		fast = false;
		const ctx = canvas.getContext('2d')!;
		const image = ctx.createImageData(W, H);
		const frames = new Frames();
		let chain = Promise.resolve(); // frames are deltas: decode strictly in order
		status = 'connecting';
		tint = null;
		ws = playSocket();
		ws.binaryType = 'arraybuffer';
		ws.onopen = () => ws?.send(JSON.stringify({ b: 'fast', d: false })); // the worker keeps keys across sockets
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
			fast = false;
			status = 'closed';
			closed =
				e.code === 1006
					? { title: 'Lost the connection', line: 'Check your network, then reconnect.' }
					: { title: 'Your Game Boy went away', line: e.reason };
		};
	}

	onMount(() => {
		let gone = false;
		loadToday();
		loadProgress();
		brain.me().then((p) => (admin = p?.role === 'admin'), () => {});
		// No run yet: there is no Game Boy to play; pick a side first. Connect only once there is one.
		brain.run().then((r) => {
			if (gone) return;
			if (r) {
				run = r;
				connect();
			} else goto('/start', { replaceState: true });
		}, () => {
			if (!gone) {
				status = 'closed';
				closed = { title: 'Lost the connection', line: 'Check your network, then reconnect.' };
			}
		});
		const poll = setInterval(loadProgress, 30_000);
		const offKeys = listenKeyboard((b, down) => (composing && down) || press(b, down)); // the composer reads the keyboard itself
		const space = (e: KeyboardEvent) => {
			if (e.code !== 'Space' || composing || e.metaKey || e.ctrlKey || e.altKey || (e.target as Element).closest?.('a, input, dialog, button:not(.pad button)')) return;
			e.preventDefault();
			if (!e.repeat) setFast(!fast);
		};
		addEventListener('keydown', space);
		const offPads = listenGamepads(press);
		return () => {
			gone = true;
			clearInterval(poll);
			offKeys();
			removeEventListener('keydown', space);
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

<main class="play">
	<div class="stage">
		<div class="gba">
			<span class="deco deco-dpad" aria-hidden="true"></span>
			<div class="bezel">
				<!-- Stacking inside .screen bottom up: canvas, turf tint, the ground (prints, stains, note glows), ghosts, chat bubbles,
				     the box, the composer, fast badge, overlay, toasts, today. Keep it. -->
				<div class="screen">
					<canvas bind:this={canvas} width={W} height={H}></canvas>
					<div class="tint {tintColour}" class:on={tint !== null} aria-hidden="true"></div>
					<Prints />
					<StainMarks />
					<NoteGlows />
					<Ghosts />
					<Bubbles />
					{#if boxOpen}
						<GroundBox bind:this={box} bind:focused={boxFocus}>
							{#each notesHere as n (n.id)}<NoteEntry note={n} {admin} />{/each}
							{#each stainsHere as s (s.id)}<StainEntry stain={s} {admin} />{/each}
						</GroundBox>
					{/if}
					{#if composing}<Composer bind:this={composer} onclose={() => (composing = false)} onleft={noteLeft} />{/if}
					{#if fast}<span class="fast" aria-label="Fast mode">▶▶ 4×</span>{/if}
					{#if status !== 'playing'}
						<div class="overlay">
							{#if status === 'connecting'}<p class="t">Turning it on…</p>
							{:else if status === 'restarting'}<p class="t">Restarting…</p>
							{:else}
								<p class="t">{closed.title}</p>
								{#if closed.line}<p class="s">{closed.line}</p>{/if}
								<button class="light pill" onclick={connect}>Reconnect</button>
							{/if}
						</div>
					{/if}
					<div class="toasts" aria-live="polite">
						{#each toasts as t (t.id)}
							{@const m = /^(\+\S+) (.*)$/.exec(t.text)}
							<p class="bubble" onanimationend={(e) => e.target === e.currentTarget && drop(t.id)}>
								{#if run}<img class="pi" src="/ui/{run.side}-16.png" alt="" width="32" height="32" />{/if}
								{#if m}<span><b class="num">{m[1]}</b> {m[2]}</span>{:else}<span>{t.text}</span>{/if}
								<span class="fuse"></span>
							</p>
						{/each}
					</div>
					{#if today}<p class="today">{Math.round(today.used)} of {today.cap} today</p>{/if}
				</div>
			</div>
			<span class="deco deco-ab" aria-hidden="true"><span></span><span></span></span>
		</div>

		<div class="pad" role="group" aria-label="Game Boy buttons">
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
				<button {@attach hold('select')}>SELECT</button>
				<button {@attach hold('start')}>START</button>
			</div>
		</div>

		<p class="help muted">Arrows · Z = A · X = B · Enter = Start · Backspace = Select · A/S = L/R · Space = fast · hold Z = leave a note · S = pick in a note box · or a gamepad</p>
	</div>

	<aside class="side">
		<Chat />
		{#if progress}
			<div class="trainer">
				<span class="ring" style:--b={progress.badges}><span class="num">{progress.badges}</span></span>
				<div>
					<b>{progress.trainer}</b>
					{#if run}<small>{sideName[run.side]} · {gameName[run.game]}</small>{/if}
				</div>
			</div>
			<section>
				<div class="head"><h2>Hoenn badges</h2><span class="num">{progress.badges} / 8</span></div>
				<!-- ponytail: lights the first N; the save's badge flags say which, add them to progress when that matters. -->
				<div class="badges">
					{#each badgeNames as name, i (name)}<span class:got={i < progress.badges} title="{name} Badge"></span>{/each}
				</div>
			</section>
			<section class="stats">
				<div><span class="num big">{progress.dexOwned}</span><small>Pokédex caught</small></div>
				<div><span class="num big">{progress.dexSeen}</span><small>seen</small></div>
				<div><span class="num big">{played(progress.playSeconds)}</span><small>play time</small></div>
			</section>
			<section>
				<h2>Party</h2>
				<!-- ponytail: species numbers, not names or sprites; a species table comes with the Dex item. -->
				{#each progress.party as p, i (i)}
					<div class="mon">
						<span class="num">{p.egg ? 'Egg' : `#${p.species}`}</span>
						<span>{p.egg ? '' : `Lv ${p.level}`}</span>
						<span class="hp"><span style:width="{p.maxHp ? (p.hp / p.maxHp) * 100 : 0}%"></span></span>
					</div>
				{:else}
					<p class="muted">Nobody yet.</p>
				{/each}
			</section>
		{:else}
			<p class="muted">Your trainer card shows up after the game is first read.</p>
		{/if}
	</aside>
</main>

<style>
	.play {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 380px;
		gap: 24px;
		align-items: start;
	}
	.stage {
		/* The screen is sized from this box (cqi), so a scrollbar or the rail can never push the page wider.
		   --w: the Game Boy's width around the screen; --h: the height the page spends on everything else. */
		container-type: inline-size;
		--w: 328px; /* gba padding 64 + gaps 64 + drawn d-pad 84 + drawn A/B 84 + bezel 32 */
		--h: 12rem;
		min-width: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1rem;
	}

	/* The Game Boy, in the Pib's team colour. */
	.gba {
		display: flex;
		align-items: center;
		gap: 2rem;
		padding: 1.5rem 2rem;
		border-radius: 60px 60px 110px 110px / 50px 50px 120px 120px;
		background: var(--accent);
		box-shadow: inset 0 -10px 0 var(--accent-shade);
	}
	.bezel {
		padding: 1rem;
		border-radius: 14px;
		background: var(--raised);
	}
	.deco-dpad {
		flex-shrink: 0;
		width: 84px;
		height: 84px;
		background:
			linear-gradient(var(--raised) 0 0) center / 28px 100% no-repeat,
			linear-gradient(var(--raised) 0 0) center / 100% 28px no-repeat;
	}
	.deco-ab {
		display: flex;
		flex-direction: column;
		gap: 14px;
		transform: rotate(-20deg);
	}
	.deco-ab span {
		width: 50px;
		height: 50px;
		border-radius: 50%;
		background: var(--raised);
	}
	.deco-ab span:first-child {
		margin-left: 34px;
	}
	.screen {
		--tint-strength: 0.18; /* how strongly the holder's colour washes over the game */
		position: relative;
		container-type: inline-size; /* the box and the composer size their text from it (cqw) */
		/* 3:2, as wide as the space beside the rail and the side panel allows, never taller than the window. */
		width: min(calc(100cqi - var(--w)), calc((100dvh - var(--h)) * 1.5));
		min-width: 240px;
	}
	canvas {
		display: block;
		width: 100%;
		image-rendering: pixelated;
		background: #000;
		border-radius: 4px;
	}
	/* The holder's colour over the game (turf war): under the fast badge, overlay, toasts and today counter. */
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
		gap: 0.75rem;
		padding: 1rem;
		text-align: center;
		background: rgb(6 7 12 / 0.88);
		border-radius: 4px;
	}
	.overlay p {
		margin: 0;
	}
	.t {
		font-weight: 700;
	}
	.s {
		font-size: 0.85rem;
		color: var(--muted);
	}

	/* Toasts: bubbles that pop from their tail corner, a fuse burning down over 8 s; hover holds them. */
	.toasts {
		position: absolute;
		top: 1.75rem; /* under the today counter */
		right: 0.5rem;
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 0.4rem;
		pointer-events: none;
	}
	.bubble {
		position: relative;
		overflow: hidden;
		margin: 0;
		padding: 6px 12px 9px 8px;
		display: flex;
		align-items: center;
		gap: 8px;
		border: 2px solid var(--accent-tint);
		border-radius: 14px 14px 4px 14px;
		background: rgb(13 14 23 / 0.94);
		font-size: 0.85rem;
		pointer-events: auto;
		transform-origin: top right;
		animation: bubble 8s both;
	}
	.bubble b {
		color: var(--accent-tint);
	}
	.fuse {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		height: 3px;
		background: var(--accent-tint);
		transform-origin: left;
		animation: fuse 8s linear both;
	}
	.bubble:hover,
	.bubble:hover .fuse {
		animation-play-state: paused;
	}
	@keyframes bubble {
		0% {
			opacity: 0;
			transform: translateY(-12px) scale(0.7);
			animation-timing-function: cubic-bezier(0.34, 1.56, 0.64, 1);
		}
		3% {
			opacity: 1;
			transform: none;
		}
		94% {
			opacity: 1;
			transform: none;
			animation-timing-function: ease-in;
		}
		100% {
			opacity: 0;
			transform: translateX(40px);
		}
	}
	@keyframes fuse {
		to {
			transform: scaleX(0);
		}
	}
	@keyframes fade {
		0%,
		100% {
			opacity: 0;
		}
		3%,
		94% {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bubble {
			animation-name: fade;
		}
		.fuse {
			animation: none;
		}
	}
	.today {
		/* over the screen's corner: takes no height, so the screen-size budgets stay right */
		position: absolute;
		top: 0.25rem;
		right: 0.25rem;
		margin: 0;
		padding: 0.1rem 0.4rem;
		font-family: var(--font-num);
		font-size: 0.75rem;
		color: #fff;
		background: rgb(0 0 0 / 0.5);
		border-radius: 4px;
		pointer-events: none;
	}
	.fast {
		position: absolute;
		top: 6px;
		right: 8px;
		padding: 2px 8px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.6);
		color: #fff;
		font-size: 0.75rem;
		font-weight: 700;
		pointer-events: none;
	}
	.help {
		font-size: 0.85rem;
		text-align: center;
	}

	/* Side panel: the trainer card and the run, from the game's last read. */
	.side {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.side p {
		margin: 0;
	}
	.trainer {
		padding: 16px;
		border-radius: 16px;
		display: flex;
		align-items: center;
		gap: 14px;
		background: var(--accent-deep);
	}
	.trainer b {
		display: block;
		font-size: 1.05rem;
	}
	.trainer small {
		font-size: 0.8rem;
		color: var(--accent-tint);
	}
	.ring {
		width: 64px;
		height: 64px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: conic-gradient(var(--accent) calc(var(--b) / 8 * 100%), color-mix(in srgb, var(--accent) 20%, var(--accent-deep)) 0);
	}
	.ring span {
		width: 50px;
		height: 50px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent-deep);
		font-size: 1.1rem;
	}
	section {
		padding-top: 14px;
		border-top: 1px solid var(--rule);
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
	}
	.badges {
		display: grid;
		grid-template-columns: repeat(8, minmax(0, 1fr));
		gap: 6px;
	}
	.badges span {
		height: 34px;
		border-radius: 10px;
		background: var(--bg);
		box-shadow: inset 0 0 0 2px var(--border);
	}
	.badges .got {
		background: var(--accent);
		box-shadow: inset 0 0 0 2px rgb(255 255 255 / 0.5);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.stats small {
		display: block;
		font-size: 0.75rem;
		color: var(--muted);
	}
	.big {
		font-size: 26px;
	}
	.mon {
		display: grid;
		grid-template-columns: 4rem 3.5rem 1fr;
		align-items: center;
		gap: 10px;
		font-size: 0.85rem;
	}
	.hp {
		height: 6px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--border);
	}
	.hp span {
		display: block;
		height: 100%;
		background: var(--ok);
	}

	/* Phone pad, in the team colour. */
	.pad {
		display: none;
		width: 100%;
		max-width: 26rem;
		box-sizing: border-box;
		padding: 0 1rem 1.25rem;
		gap: 1rem;
		grid-template: 'sh sh' auto 'dpad ab' auto 'menu menu' auto / 1fr 1fr;
		border-radius: 22px 22px 34px 34px;
		background: var(--accent);
		box-shadow: inset 0 -6px 0 var(--accent-shade);
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
	}
	.pad button {
		min-width: 44px;
		min-height: 44px;
		padding: 0;
		border: 0;
	}
	.shoulders {
		grid-area: sh;
		display: flex;
		justify-content: space-between;
		margin: 0 -1rem;
	}
	.shoulders button {
		width: 110px;
		background: var(--accent-shade);
		color: var(--accent-ink);
		font-family: var(--font-display);
		border-radius: 22px 12px 12px 12px;
	}
	.shoulders button:last-child {
		border-radius: 12px 22px 12px 12px;
	}
	.dpad {
		grid-area: dpad;
		align-self: center;
		display: grid;
		grid-template: '. up .' 'left mid right' '. down .' / 44px 44px 44px;
		grid-auto-rows: 44px;
	}
	.dpad::before {
		content: '';
		grid-area: mid;
		background: var(--raised);
	}
	.dpad button {
		background: var(--raised);
		color: var(--muted);
		font-size: 0.7rem;
	}
	.dpad .up {
		grid-area: up;
		border-radius: 6px 6px 0 0;
	}
	.dpad .left {
		grid-area: left;
		border-radius: 6px 0 0 6px;
	}
	.dpad .right {
		grid-area: right;
		border-radius: 0 6px 6px 0;
	}
	.dpad .down {
		grid-area: down;
		border-radius: 0 0 6px 6px;
	}
	.ab {
		grid-area: ab;
		display: flex;
		gap: 1rem;
		align-items: center;
		justify-content: flex-end;
		transform: rotate(-20deg);
	}
	.ab button {
		width: 62px;
		height: 62px;
		border-radius: 50%;
		background: var(--raised);
		color: var(--accent-tint);
		font-family: var(--font-display);
		font-size: 18px;
	}
	.ab .b {
		margin-top: 2.5rem;
	}
	.menu {
		grid-area: menu;
		display: flex;
		justify-content: center;
		gap: 22px;
	}
	.menu button {
		padding: 0 14px;
		border-radius: 999px;
		background: var(--accent-shade);
		color: var(--accent-ink);
		font-size: 11px;
		font-weight: 700;
	}

	/* Below 1440px (the screen would drop under 540px beside the panel): the side panel goes under the Game Boy and the drawn buttons go. */
	@media (max-width: 1439px) {
		.play {
			grid-template-columns: minmax(0, 1fr);
		}
		.deco {
			display: none;
		}
		.gba {
			padding: 1rem;
		}
		.stage {
			--w: 4rem; /* gba padding 32 + bezel 32 */
			--h: 10rem;
		}
	}
	@media (max-width: 767px) {
		.gba {
			padding: 8px;
			border-radius: 16px 16px 10px 10px;
			box-shadow: inset 0 -5px 0 var(--accent-shade);
		}
		.bezel {
			padding: 0;
		}
		/* main loses its padding to 8px: top bar 56 + main 16 + gba 16 = 88px above and around the screen */
		.play {
			padding: 8px;
		}
		.stage {
			--w: 1rem; /* gba padding 16, no bezel */
			--h: 8.5rem;
		}
	}
	/* Touch: the pad under the screen, which leaves it less height. */
	@media (pointer: coarse) {
		.help {
			display: none;
		}
		.pad {
			display: grid;
		}
		.stage {
			--h: 26rem;
		}
	}
	@media (pointer: coarse) and (max-width: 767px) {
		/* Phone: top bar 56 + main 16 + gba 16 + gap 8 + pad ~260 = ~356px; 23rem leaves slack, so no scroll to reach the pad. */
		.stage {
			gap: 8px;
		}
		.pad {
			gap: 10px;
			padding-bottom: 12px;
		}
		.stage {
			--h: 23rem;
		}
	}
</style>
