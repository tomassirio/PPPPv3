<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { playSocket, today as fetchToday, type Today, type Side } from '#lib/api.ts';
	import { Frames, W, H, streamBadge, type Status } from '#lib/screen.ts';
	import { tintOf } from '#lib/tint.ts';
	import { Speaker } from '#lib/audio.ts';
	import { listenKeyboard, listenGamepads, type Button } from '#lib/input.ts';
	import { codeToButton, formatKeyCode, loadPrefs, resolveShell, savePrefs, type Prefs } from '#lib/prefs.ts';
	import { gameName, initials, played, sideName } from '#lib/names.ts';
	import { ago, alertHref, badge as countBadge, stack } from '#lib/alerts.ts';
	import { HANDHELD, handheld } from '#lib/handheld.svelte.ts';
	import { icons } from '#lib/icons.ts';
	import { chatAt } from '#lib/chat.ts';
	import { whereLine } from '#lib/score.ts';
	import { claimed, direction, earnsHere, holderChip, lead, nearestAtRisk, stoodIn } from '#lib/turf.ts';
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
	let status = $state<Status>('connecting');
	let lastData = Date.now(); // the last video or audio from the console
	let quiet = $state(0); // ms since then, every second
	const badge = $derived(streamBadge(status, quiet));
	let closed = $state({ title: '', line: '' });
	let ws: WebSocket | undefined;
	const speaker = new Speaker();
	let prefs = $state<Prefs>(loadPrefs());

	function toggleMute() {
		prefs = { ...prefs, muted: !prefs.muted };
		savePrefs(prefs);
		speaker.setMuted(prefs.muted);
	}

	let toasts = $state<{ id: number; text: string }[]>([]);
	let today = $state<Today | null>(null);
	let run = $state<brain.Run | null>(null);
	const shellStyle = $derived(resolveShell(prefs.shell, prefs.plastic, run?.side ?? null));
	let progress = $state<brain.Progress | null>(null);
	let turf = $state<brain.Turf | null>(null);
	let scores = $state<brain.ScoreRow[]>([]);
	let activity = $state<brain.Alert[]>([]);
	let now = $state(Date.now());
	let dockTab = $state<'scores' | 'activity' | 'chat'>('scores');
	let chatUnread = $state(0);
	// On a phone the cards leave /play and chat opens in a bottom sheet from the pad (UX pass chunk 2).
	const phone = new MediaQuery(HANDHELD);
	let chatSheet: HTMLDialogElement | undefined = $state();
	let sheetOpen = $state(false);
	function openChat() {
		sheetOpen = true;
		chatUnread = 0;
		if (!chatSheet?.open) chatSheet?.showModal();
	}
	// An alert's link (/play?chat=…) opens the chat dock (on a phone, the sheet) where it points.
	const chatLink = $derived(chatAt(page.url.searchParams));
	$effect(() => {
		if (!chatLink) return;
		dockTab = 'chat';
		chatUnread = 0;
		if (untrack(() => phone.current)) openChat();
	});
	let toastId = 0;
	let tint = $state<Side | null>(null);
	let tintColour = $state<Side>('magma'); // the last one: a fade-out keeps its colour
	const badgeNames = ['Stone', 'Knuckle', 'Dynamo', 'Heat', 'Balance', 'Feather', 'Mind', 'Rain'];

	const mePib = $derived(live.hello?.me.pib ?? null);
	const myRow = $derived(mePib !== null ? (scores.find((r) => r.pib === mePib) ?? null) : null);
	const nextAbove = $derived(myRow && myRow.rank > 1 ? (scores.find((r) => r.rank === myRow.rank - 1) ?? null) : null);
	// The Here card: the zone you stand in, from the play socket's look message. On a map of no zone
	// (inside a link room, the Battle Frontier) it keeps the last zone, marked off.
	let standing = $state<{ zone: string; off: boolean } | null>(null);
	let share = $state<{ you: number; side: number } | null>(null);
	const hereZone = $derived(turf && standing ? (turf.zones.find((z) => z.id === standing!.zone) ?? null) : null);
	const atRisk = $derived(turf && run ? nearestAtRisk(turf.zones, standing?.zone ?? null, run.side) : null);
	const loadShare = (id: string) =>
		brain.zoneToday(id).then((s) => standing?.zone === id && (share = s), () => {});
	const standingZone = $derived(standing?.zone);
	$effect(() => {
		const id = standingZone;
		share = null;
		if (id) loadShare(id);
	});
	const locationLabel = $derived(
		myRow?.where.zone || (live.here?.map ? live.here.map.replace(/_/g, ' ') : 'Hoenn')
	);

	const loadToday = () => fetchToday().then((t) => (today = t), () => {});
	const loadProgress = () => brain.progress().then((p) => (progress = p), () => {});
	const loadWorld = () => {
		now = Date.now();
		brain.turf().then((t) => (turf = t), () => {});
		brain.scoreboard('', 'score').then((s) => (scores = s), () => {});
		brain.alerts().then((a) => (activity = a.alerts), () => {});
	};
	// A toast stays 8 s (its bubble's animation; hovering holds it) and leaves when the animation ends.
	function toast(text: string) {
		toasts = stack(toasts, { id: ++toastId, text }); // two at most, newest on top
		loadToday();
		// points may have landed: the Here card reads its zone again
		brain.turf().then((t) => (turf = t), () => {});
		if (standing) loadShare(standing.zone);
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
				if (typeof m.zone === 'string' && t !== undefined) standing = stoodIn(standing, m.zone);
				if (t !== undefined) {
					tint = t;
					if (t) tintColour = t;
				}
				return;
			}
			const msg = new Uint8Array(e.data);
			lastData = Date.now();
			if (quiet) quiet = 0;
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
		speaker.setMuted(prefs.muted);
		speaker.setVolume(prefs.volume);
		loadToday();
		loadProgress();
		loadWorld();
		const offChat = live.listen((m) => {
			if (m.t === 'line' && !(sheetOpen || (dockTab === 'chat' && !phone.current))) chatUnread++;
		});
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
		const stale = setInterval(() => (quiet = Date.now() - lastData), 1000);
		const poll = setInterval(() => {
			loadProgress();
			loadWorld();
		}, 30_000);
		const offKeys = listenKeyboard((b, down) => (composing && down) || press(b, down), codeToButton(prefs.keymap)); // the composer reads the keyboard itself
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
			clearInterval(stale);
			offChat();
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
	let screenEl: HTMLDivElement | undefined = $state();
	function toggleFullscreen() {
		if (!screenEl) return;
		if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
		else screenEl.requestFullscreen?.().catch(() => {});
	}
	// On a phone, Sound and Fullscreen live in the layout's menu.
	$effect(() => {
		handheld.play = { muted: prefs.muted, toggleMute, fullscreen: toggleFullscreen };
		return () => (handheld.play = null);
	});

	const badgePaths = [
		'M12 2 20 8 18 20 6 20 4 8Z', // Stone
		'M5 10c0-3 3-5 7-5s7 2 7 5v5c0 3-3 5-7 5s-7-2-7-5Z', // Knuckle
		'M13 2 5 13h6l-1 9 9-12h-6Z', // Dynamo
		'M12 2c3 4 7 7 7 12a7 7 0 1 1-14 0c0-3 2-6 4-8 0 3 2 4 3 4 0-3-1-5 0-8Z', // Heat
		'M12 3 21 12 12 21 3 12Z', // Balance
		'M19 3C11 4 6 9 4 20c5-1 10-4 13-9-3 1-6 1-8 0 4-2 8-4 10-8Z', // Feather
		'M12 3c4 0 8 4 8 9s-4 9-8 9-8-4-8-9 4-9 8-9Zm0 4a5 5 0 1 0 0 10 5 5 0 0 0 0-10Z', // Mind
		'M12 2C9 7 5 11 5 15a7 7 0 0 0 14 0c0-4-4-8-7-13Z' // Rain
	];
	function hpClass(hp: number, maxHp: number): string {
		if (!maxHp) return 'ok';
		const pct = (hp / maxHp) * 100;
		return pct > 50 ? 'ok' : pct > 20 ? 'mid' : 'low';
	}
</script>

{#snippet icon(d: string, size = 20)}
	<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

<main class="play">
	<!-- Column 1: Game stage (location banner + recessed monitor with integrated bottom bar + compact keybar/pad) -->
	<section class="stage-col" aria-label="Game">
		<header class="loc-bar">
			<span class="loc-pin" aria-hidden="true">
				<svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
					<path d="M12 21s7-5.5 7-11a7 7 0 1 0-14 0c0 5.5 7 11 7 11Z" /><circle cx="12" cy="10" r="2.5" />
				</svg>
			</span>
			<span class="loc-name">{locationLabel}</span>
			{#if live.here && live.here.pibs.length > 0}
				<span class="nearby-pill">{live.here.pibs.length} nearby</span>
			{/if}
		</header>

		<div class="monitor-card">
			<!-- Stacking inside .screen bottom up: canvas, turf tint, the ground (prints, stains, note glows), ghosts, chat bubbles,
			     the box, the composer, fast badge, overlay, toasts, today. Keep it. -->
			<div class="screen" bind:this={screenEl}>
				<canvas bind:this={canvas} width={W} height={H}></canvas>
				<div class="tint" data-side={tintColour} class:on={tint !== null} aria-hidden="true"></div>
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

			<div class="monitor-bar">
				<div class="bar-left">
					{#if badge}<span class="live-dot" role="status"><i></i>{badge}</span>{/if}
					<button type="button" class="m-btn" class:on={fast} onclick={() => setFast(!fast)}>▶▶ 4× Fast</button>
				</div>
				<div class="bar-right">
					<button type="button" class="m-btn" class:on={!prefs.muted} onclick={toggleMute}>
						{prefs.muted ? 'Muted' : 'Sound'}
					</button>
					<button type="button" class="m-btn" onclick={toggleFullscreen}>Fullscreen</button>
					<a class="m-btn" href="/settings">Controls</a>
				</div>
			</div>

			<!-- Phones: one row for where you are, who is near and today's turf (the cards are gone). -->
			<div class="info-row">
				<span class="loc-pin">{@render icon(icons.pin, 16)}</span>
				<b class="info-place">{locationLabel}</b>
				{#if hereZone}
					{@const chip = holderChip(hereZone)}
					<span class="holder-mark" data-side={chip.side} class:contested={chip.text === 'Contested'} role="img" aria-label={chip.text}></span>
				{/if}
				{#if badge}<span class="live-dot" role="status"><i></i>{badge}</span>{/if}
				<span class="grow"></span>
				{#if live.here && live.here.pibs.length > 0}
					<span class="faces" aria-hidden="true">
						{#each live.here.pibs.slice(0, 3) as g (g.pib)}<span class="face" data-side={g.side}>{initials(g.handle)}</span>{/each}
					</span>
					<span class="info-dim">{live.here.pibs.length} nearby</span>
				{/if}
				{#if today}<span class="info-dim">Turf today <b class="num">{Math.round(today.used)}/{today.cap}</b></span>{/if}
				{#if turf}
					<span class="war-mini bar" style:--m={claimed(turf.held) ?? 50} role="img" aria-label="Hoenn war: Magma {turf.held.magma}, Aqua {turf.held.aqua}"></span>
				{/if}
			</div>
		</div>

		<div class="keybar" aria-label="Keyboard shortcuts">
			<span><kbd>{formatKeyCode(prefs.keymap.up)}{formatKeyCode(prefs.keymap.left)}{formatKeyCode(prefs.keymap.down)}{formatKeyCode(prefs.keymap.right)}</kbd> Move</span>
			<span><kbd>{formatKeyCode(prefs.keymap.a)}</kbd> A</span>
			<span><kbd>{formatKeyCode(prefs.keymap.b)}</kbd> B</span>
			<span><kbd>{formatKeyCode(prefs.keymap.start)}</kbd> Start</span>
			<span><kbd>Space</kbd> 4×</span>
			<span><kbd>Hold {formatKeyCode(prefs.keymap.a)}</kbd> Note</span>
		</div>

		<div
			class="pad"
			class:clear={shellStyle.clear}
			style:--shell-body={shellStyle.body}
			style:--shell-shade={shellStyle.shade}
			role="group"
			aria-label="Mobile handheld buttons"
		>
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
		<!-- Phones: beside the pad, outside it (keys typed on these stay theirs). Landscape adds the menu. -->
		<div class="extras">
			<button type="button" class="x-menu" aria-label="Menu" onclick={() => handheld.openMenu()}>{@render icon(icons.menu)}</button>
			<button type="button" class="x-chat" aria-label="Chat{chatUnread ? `, ${chatUnread} unread` : ''}" onclick={openChat}>
				{@render icon(icons.chat)}<span class="x-label">Chat</span>{#if chatUnread}<b class="count">{countBadge(chatUnread)}</b>{/if}
			</button>
			<button type="button" class="x-fast" aria-label="Fast forward" aria-pressed={fast} onclick={() => setFast(!fast)}>
				{@render icon(icons.fast)}<span class="x-label">FAST</span><small>4×</small>
			</button>
		</div>
	</section>

	<!-- Column 2: Here + Your Run -->
	<section class="mid-col" aria-label="Here and Your Run">
		<div class="card here-card" class:off={standing?.off}>
			<span class="label">HERE</span>
			{#if hereZone && run}
				{@const chip = holderChip(hereZone)}
				{@const pct = Math.round(hereZone.share * 100)}
				{@const earns = earnsHere(hereZone, run.side)}
				<div class="here-head">
					<a class="here-name" href="/turf/{hereZone.id}">{hereZone.name}</a>
					<span class="holder-chip" data-side={chip.side} class:contested={chip.text === 'Contested'}>{chip.text}</span>
				</div>
				{#if standing?.off}<p class="muted off-note">Not a turf zone · last in {hereZone.name}</p>{/if}
				{#if hereZone.magma + hereZone.aqua > 0}
					<div class="split-nums">
						<span class="ink" data-side="magma">Magma {pct}%</span>
						<span class="ink" data-side="aqua">{100 - pct}% Aqua</span>
					</div>
					<div class="split-bar" aria-hidden="true">
						<span class="m" style:width="{pct}%"></span>
						<span class="a" style:width="{100 - pct}%"></span>
					</div>
				{:else}
					<p class="muted">No points here yet: the first catch claims it.</p>
				{/if}
				<div class="here-row">
					<span>Your share today</span>
					<span class="num">{#if share}<b>{share.you}</b> <span class="muted">of {share.side}</span>{:else}…{/if}</span>
				</div>
				<ul class="earns">
					{#each earns.lines as e (e.label)}
						<li><span>{e.label}</span><b class="num">{e.pts ? `+${e.pts}` : '—'}</b></li>
					{/each}
					{#if earns.bonus}<li><span>{earns.bonus.label}: every point</span><b class="num ink" data-side={run.side}>{earns.bonus.mult}</b></li>{/if}
				</ul>
			{:else if standing?.off === true || (turf && !standing)}
				<p class="muted">{standing ? 'Not a turf zone' : 'Waiting for your game…'}</p>
			{:else}
				<p class="muted">Loading…</p>
			{/if}
			{#if atRisk}
				{@const l = lead(atRisk)}
				{@const dir = standing ? direction(standing.zone, atRisk.id) : ''}
				<div class="at-risk">
					<div>
						<span class="label">NEAREST AT RISK</span>
						<p><b>{atRisk.name}</b> · <span class="ink" data-side={l.side}>{l.text}</span>{dir ? ` · ${dir} of here` : ''}</p>
					</div>
					<a class="map-btn" href="/turf/{atRisk.id}">Map →</a>
				</div>
			{:else if turf}
				<div class="at-risk">
					<p class="muted">Nothing at risk near you.</p>
					<a class="map-btn" href="/turf">Map →</a>
				</div>
			{/if}
		</div>

		<div class="card run-card">
			<div class="card-head">
				<span class="card-title">YOUR RUN{#if run} · <span class="accent">{gameName[run.game]}</span>{/if}</span>
				{#if progress}<span class="trainer-tag">{progress.trainer}</span>{/if}
				{#if run}<span class="side-pill" data-side={run.side}>{sideName[run.side]}</span>{/if}
			</div>

			<div class="hero-box">
				<div class="hero-top">
					<div class="hero-pts">
						<span class="big-num num">{(myRow?.points ?? 0).toLocaleString()}</span>
						<small>points</small>
					</div>
					{#if myRow}
						<div class="hero-rank">
							<div class="rank-meta">
								<b>#{myRow.rank} of {scores.length}</b>
								<small>{nextAbove ? `${nextAbove.points - myRow.points} to #${nextAbove.rank}` : 'Leading Hoenn'}</small>
							</div>
							<span class="rank-medal r{myRow.rank <= 3 ? myRow.rank : 0}">{myRow.rank}</span>
						</div>
					{/if}
				</div>
				<div class="hero-bar-head">
					<span class="grade-chip">{myRow?.grade ?? '—'}</span>
					<span class="rank-title">{myRow?.title ?? (progress ? `${progress.trainer}'s journey` : 'Starting journey')}</span>
					<span class="num bar-cap">{myRow?.score ?? 0} / 1000</span>
				</div>
				<div class="score-track"><span style:width="{Math.min((myRow?.score ?? 0) / 10, 100)}%"></span></div>
			</div>

			<!-- ponytail: species numbers, not names or sprites; a species table comes with the Dex item. -->
			<div class="party-strip" aria-label="Party">
				{#each Array.from({ length: 6 }) as _, i (i)}
					{@const mon = progress?.party[i]}
					{#if mon}
						<div class="slot filled">
							<span class="slot-id num">{mon.egg ? 'Egg' : `#${mon.species}`}</span>
							<small>{mon.egg ? '' : `Lv ${mon.level}`}</small>
							<span class="hp"><span class={hpClass(mon.hp, mon.maxHp)} style:width="{mon.maxHp ? (mon.hp / mon.maxHp) * 100 : 0}%"></span></span>
						</div>
					{:else}
						<div class="slot empty" aria-hidden="true"></div>
					{/if}
				{/each}
			</div>

			<div class="meta-row">
				<span class="meta-label">Hoenn badges</span>
				<!-- ponytail: lights the first N; the save's badge flags say which, add them to progress when that matters. -->
				<div class="badges-inline">
					{#each badgeNames as name, i (name)}
						<span class:got={progress ? i < progress.badges : false} title="{name} Badge" aria-label="{name} Badge">
							<svg viewBox="0 0 24 24" aria-hidden="true"><path d={badgePaths[i]} fill="currentColor" /></svg>
						</span>
					{/each}
				</div>
			</div>

			<div class="meta-row">
				<span class="meta-label">Pokédex</span>
				<span class="num meta-val">{progress ? `${progress.dexOwned} caught · ${progress.dexSeen} seen` : '0 caught'}</span>
			</div>

			<div class="meta-row">
				<span class="meta-label">Time played</span>
				<span class="num meta-val">{progress ? played(progress.playSeconds) : '0m'}</span>
			</div>
		</div>
	</section>

	<!-- Column 3: Tabbed Multiplayer Dock (Scoreboard | Activity | Chat) -->
	<aside class="dock-col card" aria-label="Scoreboard, activity and chat">
		<div class="dock-tabs" role="tablist">
			<button type="button" role="tab" aria-selected={dockTab === 'scores'} onclick={() => (dockTab = 'scores')}>
				Scoreboard
			</button>
			<button type="button" role="tab" aria-selected={dockTab === 'activity'} onclick={() => (dockTab = 'activity')}>
				Activity{#if live.unread > 0}<span class="tab-badge">{live.unread > 99 ? '99+' : live.unread}</span>{/if}
			</button>
			<button
				type="button"
				role="tab"
				aria-selected={dockTab === 'chat'}
				onclick={() => {
					dockTab = 'chat';
					chatUnread = 0;
				}}
			>
				Chat{#if chatUnread > 0}<span class="tab-badge">{chatUnread > 99 ? '99+' : chatUnread}</span>{/if}
			</button>
		</div>

		<div class="dock-pane" class:pane-off={dockTab !== 'scores'}>
			<div class="score-list">
				{#each scores.slice(0, 12) as row (row.pib)}
					{@const isMe = row.pib === mePib}
					<a class="score-row" class:me={isMe} href="/trainer/{row.pib}" data-side={row.side}>
						<span class="s-rank r{row.rank <= 3 ? row.rank : 0}">{row.rank}</span>
						<span class="s-avatar">{initials(row.name)}</span>
						<div class="s-info">
							<div class="s-name-row">
								<b class="s-name">{row.name}</b>
								{#if isMe}<span class="you-pill">You</span>{/if}
							</div>
							<span class="s-where">
								<i class="dot" class:online={row.where.online}></i>
								{whereLine(row.where, now)}
							</span>
						</div>
						<div class="s-right">
							<span class="num s-pts">{row.points.toLocaleString()}</span>
							<span class="grade-chip sm">{row.grade}</span>
						</div>
					</a>
				{:else}
					<p class="muted empty-note">No trainers on the board yet.</p>
				{/each}
			</div>
			<a class="dock-foot" href="/scoreboard">Full scoreboard · all {scores.length} Pibs →</a>
		</div>

		<div class="dock-pane" class:pane-off={dockTab !== 'activity'}>
			<div class="act-list">
				{#each activity.slice(0, 15) as item (item.id)}
					<a class="act-row" class:unread={!item.read} href={alertHref(item) ?? '/alerts'}>
						<span class="act-kind {item.kind}">{item.kind}</span>
						<div class="act-body">
							<p>{item.text}</p>
							<small>{ago(item.at, now)} ago</small>
						</div>
					</a>
				{:else}
					<p class="muted empty-note">Hoenn is quiet right now.</p>
				{/each}
			</div>
			<a class="dock-foot" href="/alerts">All alerts →</a>
		</div>

		<div class="dock-pane chat-pane" class:pane-off={dockTab !== 'chat'}>
			<Chat at={chatLink} />
		</div>
	</aside>

	<!-- Phones: chat as a bottom sheet over the game (canvas SlateChatPhone). Esc and the backdrop close it. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
	<dialog class="chat-sheet" bind:this={chatSheet} aria-label="Chat" onclose={() => (sheetOpen = false)} onclick={(e) => e.target === chatSheet && chatSheet.close()}>
		<button type="button" class="sheet-x" aria-label="Close chat" onclick={() => chatSheet?.close()}>{@render icon(icons.close)}</button>
		{#if sheetOpen}<Chat at={chatLink} />{/if}
	</dialog>
</main>

<style>
	.play {
		max-width: none;
		margin: 0;
		width: 100%;
		padding: 12px 16px;
		display: grid;
		grid-template-columns: minmax(0, 1.35fr) minmax(300px, 0.85fr) minmax(310px, 0.9fr);
		gap: 14px;
		align-items: stretch;
		height: calc(100dvh - 48px);
		box-sizing: border-box;
	}

	/* Column 1: Game stage */
	.stage-col {
		container-type: inline-size;
		--w: 18px;
		--h: 11rem;
		min-width: 0;
		min-height: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-start;
		gap: 10px;
	}
	.loc-bar {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 8px 12px;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		box-sizing: border-box;
	}
	.loc-pin {
		color: var(--accent-tint);
		display: grid;
		place-items: center;
		flex-shrink: 0;
	}
	.loc-name {
		font-family: var(--font-pixel);
		font-size: 0.72rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--text);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.nearby-pill {
		margin-left: auto;
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.7rem;
		font-weight: 600;
		background: color-mix(in srgb, var(--accent) 18%, var(--sunk));
		color: var(--accent-tint);
		border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border));
	}

	/* Recessed monitor card with integrated bottom control bar (like V2) */
	.monitor-card {
		width: 100%;
		padding: 10px 10px 8px;
		border-radius: 14px;
		background: #0d1216;
		border: 1px solid var(--border-strong);
		box-shadow: 0 20px 50px -24px rgba(0, 0, 0, 0.85);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		box-sizing: border-box;
	}
	.screen {
		--tint-strength: 0.18; /* how strongly the holder's colour washes over the game */
		position: relative;
		container-type: inline-size; /* the box and the composer size their text from it (cqw) */
		width: min(calc(100cqi - var(--w)), calc((100dvh - var(--h)) * 1.5));
		max-width: 100%;
		min-width: 240px;
	}
	.monitor-bar {
		width: 100%;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding: 2px 2px 0;
		flex-wrap: wrap;
	}
	.bar-left,
	.bar-right {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.live-dot {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 0 8px;
		font-size: 0.68rem;
		font-weight: 700;
		letter-spacing: 0.06em;
		color: var(--muted);
	}
	.live-dot i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: #e5a93b;
	}
	.m-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-height: 28px;
		padding: 0 10px;
		border-radius: 7px;
		font-size: 0.74rem;
		font-weight: 600;
		color: var(--text-2);
		background: var(--panel);
		border: 1px solid var(--border);
		text-decoration: none;
		cursor: pointer;
	}
	.m-btn:hover {
		color: var(--text);
		border-color: var(--border-strong);
	}
	.m-btn.on {
		color: var(--text);
		border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
		background: color-mix(in srgb, var(--accent) 18%, var(--panel));
	}
	.keybar {
		width: 100%;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 6px 14px;
		padding: 7px 10px;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		font-size: 0.74rem;
		color: var(--muted);
		box-sizing: border-box;
	}
	.keybar span {
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}
	.keybar kbd {
		font-family: var(--font-label);
		font-size: 0.64rem;
		padding: 2px 5px;
		border-radius: 5px;
		background: var(--sunk);
		border: 1px solid var(--border);
		color: var(--text-2);
	}
	.screen:fullscreen {
		width: 100vw;
		height: 100vh;
		display: grid;
		place-items: center;
		background: #000;
	}
	.screen:fullscreen canvas {
		width: min(100vw, 150vh);
		height: auto;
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
	.tint {
		background: var(--accent);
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
		border: 1px solid color-mix(in srgb, var(--accent) 55%, var(--border));
		border-radius: 12px 12px 4px 12px;
		background: rgb(26 34 40 / 0.95);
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
	/* Column 2 (Hoenn Turf + Your Run) and Column 3 (Tabbed Multiplayer Dock) */
	.mid-col {
		display: flex;
		flex-direction: column;
		gap: 12px;
		min-height: 0;
		overflow-y: auto;
	}
	.card {
		padding: 13px 14px;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 11px;
		box-sizing: border-box;
	}
	.card-head {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.card-title {
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.card-title.accent,
	.card-title .accent {
		color: var(--accent-tint);
	}
	.card-link {
		margin-left: auto;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--accent-tint);
		text-decoration: none;
	}
	.card-link:hover {
		text-decoration: underline;
	}
	/* Off a turf zone: the last zone dimmed by colour, not opacity, so its text keeps AA contrast. */
	.here-card.off :is(.here-name, .split-nums span, .here-row, .here-row b, .earns li, .earns b) {
		color: var(--muted);
	}
	.here-card.off .split-bar {
		opacity: 0.5;
	}
	.off-note {
		margin: -6px 0 0;
		font-size: 0.78rem;
	}
	.here-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		margin-top: -6px;
	}
	.here-name {
		font-size: 1.25rem;
		font-weight: 700;
		color: var(--text);
		text-decoration: none;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.here-name:hover {
		text-decoration: underline;
	}
	.holder-chip {
		flex-shrink: 0;
		padding: 2px 10px;
		border-radius: 999px;
		font-size: 0.75rem;
		font-weight: 700;
		color: var(--text-2);
		border: 1px solid var(--border-strong);
	}
	.holder-chip[data-side] {
		color: var(--accent-tint);
		border-color: var(--accent);
		background: var(--accent-deep);
	}
	.holder-chip.contested {
		color: var(--contested);
		border-color: var(--contested);
		background: var(--contested-deep);
	}
	.split-nums {
		display: flex;
		justify-content: space-between;
		font-size: 0.85rem;
		font-weight: 700;
		margin-bottom: -6px;
	}
	.split-bar {
		height: 6px;
		border-radius: 999px;
		overflow: hidden;
		display: flex;
		background: var(--sunk);
	}
	.split-bar .m {
		background: var(--magma);
	}
	.split-bar .a {
		background: var(--aqua);
	}
	.here-row,
	.earns li {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font-size: 0.85rem;
		color: var(--text-2);
	}
	.here-row b,
	.earns b {
		color: var(--text);
	}
	.earns {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.at-risk {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		padding: 10px 12px;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.at-risk p {
		margin: 2px 0 0;
		font-size: 0.82rem;
		color: var(--text-2);
	}
	.at-risk b {
		color: var(--text);
	}
	.map-btn {
		flex-shrink: 0;
		padding: 6px 12px;
		border-radius: 8px;
		border: 1px solid var(--border-strong);
		background: var(--raised);
		color: var(--text);
		font-size: 0.8rem;
		font-weight: 600;
		text-decoration: none;
	}
	.map-btn:hover {
		border-color: var(--accent);
	}

	/* Your Run card (V2 heart) */
	.run-card {
		flex: 1;
	}
	.trainer-tag {
		margin-left: auto;
		font-size: 0.78rem;
		font-weight: 700;
		color: var(--text);
	}
	.side-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-size: 0.68rem;
		font-weight: 700;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.side-pill {
		color: var(--accent-tint);
		border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
	}
	.hero-box {
		padding: 12px 13px;
		border-radius: 11px;
		background: var(--sunk);
		border: 1px solid color-mix(in srgb, var(--accent) 32%, var(--border));
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.hero-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}
	.hero-pts {
		display: flex;
		flex-direction: column;
		line-height: 1.05;
	}
	.big-num {
		font-size: 1.65rem;
		font-weight: 800;
		color: var(--text);
	}
	.hero-pts small {
		font-size: 0.72rem;
		color: var(--muted);
	}
	.hero-rank {
		display: flex;
		align-items: center;
		gap: 9px;
	}
	.rank-meta {
		display: flex;
		flex-direction: column;
		text-align: right;
		line-height: 1.2;
	}
	.rank-meta b {
		font-size: 0.8rem;
		color: var(--text);
	}
	.rank-meta small {
		font-size: 0.7rem;
		color: var(--muted);
	}
	.rank-medal,
	.s-rank {
		width: 28px;
		height: 28px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-family: var(--font-num);
		font-size: 0.78rem;
		font-weight: 800;
		background: var(--panel);
		color: var(--muted);
		border: 1px solid var(--border);
	}
	.rank-medal.r1,
	.s-rank.r1 {
		background: linear-gradient(145deg, #f8d878, #c48e1a);
		color: #1a1202;
		border-color: #ffe89e;
	}
	.rank-medal.r2,
	.s-rank.r2 {
		background: linear-gradient(145deg, #e2e8f0, #94a3b8);
		color: #0f172a;
		border-color: #f1f5f9;
	}
	.rank-medal.r3,
	.s-rank.r3 {
		background: linear-gradient(145deg, #e09f6d, #9b592c);
		color: #1c0f06;
		border-color: #f1bd93;
	}
	.hero-bar-head {
		display: flex;
		align-items: center;
		gap: 7px;
		font-size: 0.76rem;
	}
	.grade-chip {
		padding: 1px 6px;
		border-radius: 5px;
		font-family: var(--font-num);
		font-size: 0.7rem;
		font-weight: 800;
		background: color-mix(in srgb, var(--accent) 20%, var(--panel));
		color: var(--accent-tint);
		border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border));
	}
	.grade-chip.sm {
		font-size: 0.64rem;
		padding: 0 5px;
	}
	.rank-title {
		font-weight: 600;
		color: var(--text);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.bar-cap {
		margin-left: auto;
		font-size: 0.72rem;
		color: var(--muted);
		flex-shrink: 0;
	}
	.score-track {
		height: 5px;
		border-radius: 999px;
		background: var(--bg);
		overflow: hidden;
	}
	.score-track span {
		display: block;
		height: 100%;
		background: var(--accent);
		border-radius: 999px;
	}

	/* 6-slot party strip */
	.party-strip {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	.slot {
		min-height: 44px;
		padding: 6px 8px;
		border-radius: 8px;
		background: var(--sunk);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: 4px;
		box-sizing: border-box;
	}
	.slot.empty {
		border-style: dashed;
		opacity: 0.45;
	}
	.slot-id {
		font-size: 0.78rem;
		font-weight: 700;
	}
	.slot small {
		font-size: 0.68rem;
		color: var(--muted);
	}
	.meta-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		font-size: 0.78rem;
	}
	.meta-label {
		color: var(--muted);
	}
	.meta-val {
		font-size: 0.8rem;
		color: var(--text);
	}
	.badges-inline {
		display: flex;
		gap: 4px;
	}
	.badges-inline span {
		width: 22px;
		height: 22px;
		border-radius: 6px;
		display: grid;
		place-items: center;
		background: var(--sunk);
		color: var(--muted);
		border: 1px solid var(--border);
	}
	.badges-inline span svg {
		width: 13px;
		height: 13px;
		opacity: 0.3;
	}
	.badges-inline .got {
		background: color-mix(in srgb, var(--accent) 22%, var(--sunk));
		color: var(--accent-tint);
		border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
	}
	.badges-inline .got svg {
		opacity: 1;
	}
	.hp {
		height: 4px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--bg);
	}
	.hp span {
		display: block;
		height: 100%;
	}
	.hp .ok {
		background: var(--hp-ok);
	}
	.hp .mid {
		background: var(--hp-mid);
	}
	.hp .low {
		background: var(--hp-low);
	}

	/* Column 3: Tabbed Multiplayer Dock */
	.dock-col {
		padding: 0;
		min-height: 0;
		overflow: hidden;
		gap: 0;
	}
	.dock-tabs {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		border-bottom: 1px solid var(--border);
		background: var(--sunk);
		flex-shrink: 0;
	}
	.dock-tabs button {
		min-height: 42px;
		border: 0;
		border-bottom: 2px solid transparent;
		border-radius: 0;
		background: transparent;
		color: var(--muted);
		font-size: 0.82rem;
		font-weight: 600;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		cursor: pointer;
	}
	.dock-tabs button:hover {
		color: var(--text);
	}
	.dock-tabs button[aria-selected='true'] {
		color: var(--accent-tint);
		border-bottom-color: var(--accent);
		background: var(--panel);
	}
	.tab-badge {
		padding: 0 6px;
		min-width: 18px;
		height: 18px;
		border-radius: 999px;
		background: #d94c38;
		color: #fff;
		font-size: 0.68rem;
		font-weight: 700;
		display: inline-grid;
		place-items: center;
	}
	.dock-pane {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		padding: 10px 12px 12px;
		gap: 10px;
	}
	.dock-pane.pane-off {
		display: none;
	}
	.chat-pane {
		padding: 0;
	}
	.chat-pane :global(.chat) {
		border: 0;
		border-radius: 0;
		height: 100%;
	}
	.score-list,
	.act-list {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 5px;
	}
	.score-row {
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 7px 9px;
		border-radius: 9px;
		text-decoration: none;
		color: var(--text);
		border: 1px solid transparent;
		transition: background 120ms ease, border-color 120ms ease;
	}
	.score-row:hover {
		background: var(--sunk);
	}
	.score-row.me {
		background: color-mix(in srgb, var(--accent) 12%, var(--sunk));
		border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
	}
	.s-avatar {
		width: 30px;
		height: 30px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-size: 0.72rem;
		font-weight: 800;
		background: var(--sunk);
		border: 2px solid var(--border);
	}
	.score-row[data-side] .s-avatar {
		border-color: var(--accent);
		color: var(--accent-tint);
	}
	.s-info {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 1px;
	}
	.s-name-row {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.s-name {
		font-size: 0.84rem;
		font-weight: 700;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.score-row[data-side] .s-name {
		color: var(--accent-tint);
	}
	.you-pill {
		padding: 0 5px;
		border-radius: 4px;
		font-size: 0.64rem;
		font-weight: 700;
		background: var(--accent);
		color: var(--accent-ink);
	}
	.s-where {
		display: flex;
		align-items: center;
		gap: 5px;
		font-size: 0.72rem;
		color: var(--muted);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--muted);
		opacity: 0.45;
		flex-shrink: 0;
	}
	.dot.online {
		background: #4ade80;
		opacity: 1;
		box-shadow: 0 0 6px #4ade80;
	}
	.s-right {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 2px;
		flex-shrink: 0;
	}
	.s-pts {
		font-size: 0.86rem;
		font-weight: 700;
		color: var(--text);
	}
	.act-row {
		display: flex;
		align-items: flex-start;
		gap: 8px;
		padding: 8px 9px;
		border-radius: 9px;
		background: var(--sunk);
		border: 1px solid var(--border);
		text-decoration: none;
		color: var(--text);
	}
	.act-row.unread {
		border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
	}
	.act-kind {
		padding: 2px 6px;
		border-radius: 5px;
		font-size: 0.64rem;
		font-weight: 700;
		text-transform: uppercase;
		background: var(--panel);
		color: var(--accent-tint);
		border: 1px solid var(--border);
		flex-shrink: 0;
	}
	.act-body p {
		margin: 0;
		font-size: 0.8rem;
		line-height: 1.35;
	}
	.act-body small {
		font-size: 0.7rem;
		color: var(--muted);
	}
	.dock-foot {
		display: block;
		text-align: center;
		padding: 8px 10px;
		border-radius: 9px;
		background: var(--sunk);
		border: 1px solid var(--border);
		color: var(--text-2);
		font-size: 0.78rem;
		font-weight: 600;
		text-decoration: none;
	}
	.dock-foot:hover {
		color: var(--text);
		border-color: var(--border-strong);
	}
	.empty-note {
		margin: 12px 0;
		text-align: center;
		font-size: 0.82rem;
	}

	/* Mobile handheld controller deck, styled in the Pib's chosen shell colour & plastic. */
	.pad {
		display: none;
		width: 100%;
		max-width: 26rem;
		box-sizing: border-box;
		padding: 0 1rem 1.25rem;
		gap: 1rem;
		grid-template: 'sh sh' auto 'dpad ab' auto 'menu menu' auto / 1fr 1fr;
		border-radius: 22px 22px 34px 34px;
		background: var(--shell-body, var(--accent));
		box-shadow: inset 0 -6px 0 var(--shell-shade, var(--accent-shade));
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
	}
	.pad.clear {
		background: color-mix(in srgb, var(--shell-body, var(--accent)) 74%, transparent);
		box-shadow:
			inset 0 0 0 2px color-mix(in srgb, var(--shell-body, var(--accent)) 88%, #fff),
			inset 0 -6px 0 color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 78%, transparent);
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

	/* Below 1280px: 2 columns; below 900px: single column with Game + Pad on top. */
	@media (max-width: 1279px) {
		.play {
			height: auto;
			grid-template-columns: minmax(0, 1fr) 340px;
		}
		.mid-col {
			grid-column: 1 / -1;
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			overflow: visible;
		}
		.dock-col {
			min-height: 30rem;
		}
		.stage-col {
			--w: 20px;
			--h: 12rem;
		}
	}
	@media (max-width: 900px) {
		.play {
			grid-template-columns: minmax(0, 1fr);
		}
		.mid-col {
			grid-column: auto;
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (max-width: 767px) {
		.monitor-card {
			padding: 6px;
			border-radius: 10px;
		}
		.play {
			padding: 8px;
		}
		.stage-col {
			--w: 16px;
			--h: 11rem;
		}
	}
	/* Touch: the pad under the screen, which leaves it less height. */
	@media (pointer: coarse) {
		.keybar {
			display: none;
		}
		.pad {
			display: grid;
		}
		.stage-col {
			--h: 26rem;
		}
	}

	/* The phone handheld (UX pass chunk 2; HANDHELD in handheld.svelte.ts; canvas SlatePlayPhone): one
	   screen, the layout gives /play the rest of 100dvh under its slim top bar. The monitor card is a
	   size container: the game takes what the info row and the pad leave, nothing measured in JS. */
	.info-row,
	.extras,
	.chat-sheet {
		display: none;
	}
	@media (pointer: coarse) and (max-width: 767px), (pointer: coarse) and (max-height: 500px) {
		.play {
			--info: 40px;
			flex: 1;
			min-height: 0;
			height: auto;
			display: flex;
			padding: 8px 8px max(8px, env(safe-area-inset-bottom));
		}
		.mid-col,
		.dock-col,
		.loc-bar,
		.monitor-bar,
		.today {
			display: none;
		}
		.stage-col {
			flex: 1;
			min-height: 0;
			gap: 10px;
		}
		.monitor-card {
			flex: 1;
			min-height: 0;
			container-type: size;
			padding: 0;
			gap: 4px;
			background: none;
			border: 0;
			box-shadow: none;
		}
		.screen {
			min-width: 0;
			width: min(100cqw, (100cqh - var(--info) - 4px) * 1.5);
		}
		.info-row {
			width: 100%;
			height: var(--info);
			flex-shrink: 0;
			box-sizing: border-box;
			padding: 0 8px;
			display: flex;
			align-items: center;
			gap: 8px;
			font-size: 0.82rem;
			border-bottom: 1px solid var(--rule);
			white-space: nowrap;
		}
		.info-place {
			min-width: 0;
			overflow: hidden;
			text-overflow: ellipsis;
		}
		.info-dim {
			color: var(--text-2);
		}
		.info-dim b {
			color: var(--text);
		}
		.holder-mark {
			flex-shrink: 0;
			width: 10px;
			height: 10px;
			border-radius: 3px;
			background: var(--nobody);
		}
		.holder-mark[data-side] {
			background: var(--accent);
		}
		.holder-mark.contested {
			background: var(--contested);
		}
		.grow {
			flex: 1;
		}
		.faces {
			display: inline-flex;
		}
		.face {
			width: 24px;
			height: 24px;
			margin-left: -6px;
			box-sizing: border-box;
			border-radius: 50%;
			display: grid;
			place-items: center;
			font-size: 9px;
			font-weight: 700;
			background: var(--accent-deep);
			border: 2px solid var(--accent);
			color: var(--accent-tint);
		}
		.face:first-child {
			margin-left: 0;
		}
		.war-mini {
			display: none;
			width: 48px;
			height: 6px;
		}
		.pad {
			gap: 10px;
			padding-bottom: 12px;
		}
		/* The pad's own touch-action and user-select do not reach its buttons once it dissolves (landscape). */
		.pad button {
			touch-action: none;
			user-select: none;
			-webkit-user-select: none;
		}
		.extras {
			width: 100%;
			max-width: 26rem;
			display: flex;
			justify-content: space-between;
		}
		.extras button {
			position: relative;
			min-height: 44px;
			padding: 0 14px;
			display: inline-flex;
			align-items: center;
			gap: 8px;
			border-radius: 9px;
			background: var(--panel);
			border: 1px solid var(--border);
			color: var(--text);
			font-size: 14px;
			font-weight: 600;
		}
		.extras small {
			font-size: 12px;
			color: var(--muted);
		}
		.x-fast[aria-pressed='true'] {
			background: var(--accent-soft);
			border-color: var(--accent);
			color: var(--accent-tint);
		}
		.extras .x-menu {
			display: none;
		}
		.count {
			min-width: 22px;
			height: 22px;
			padding: 0 6px;
			box-sizing: border-box;
			border-radius: 999px;
			background: var(--accent);
			color: var(--accent-ink);
			font-size: 12px;
			display: inline-grid;
			place-items: center;
		}
		/* The chat sheet, like the Dex card: the game stays in sight above it. */
		.chat-sheet[open] {
			display: flex;
			flex-direction: column;
			box-sizing: border-box;
			margin: auto 0 0;
			width: 100%;
			max-width: none;
			height: 65svh;
			height: 65dvh;
			max-height: none;
			padding: 0 0 env(safe-area-inset-bottom);
			border: 0;
			border-top: 1px solid var(--border-strong);
			border-radius: 16px 16px 0 0;
			background: var(--panel);
			color: var(--text);
			animation: rise var(--in);
		}
		.chat-sheet::backdrop {
			background: var(--scrim);
		}
		.chat-sheet :global(.chat) {
			border: 0;
			border-radius: 0;
			height: 100%;
		}
		.chat-sheet :global(.chat .head) {
			padding-right: 48px;
		}
		.sheet-x {
			position: absolute;
			top: 6px;
			right: 6px;
			width: 44px;
			height: 44px;
			min-height: 44px;
			padding: 0;
			display: grid;
			place-items: center;
			border: 0;
			background: transparent;
			color: var(--text-2);
		}
	}
	@keyframes rise {
		from {
			transform: translateY(100%);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.chat-sheet[open] {
			animation: none;
		}
	}

	/* Landscape (canvas SlatePlayLand): the d-pad column, the game, the A/B column; the pad and its
	   rows dissolve into one grid; the columns clear the notch and the home bar. */
	@media (pointer: coarse) and (max-height: 500px) {
		.play {
			--info: 26px;
			padding: 6px max(8px, env(safe-area-inset-right)) max(4px, env(safe-area-inset-bottom)) max(8px, env(safe-area-inset-left));
		}
		.stage-col {
			display: grid;
			grid-template: 'tl game tr' auto 'l game r' auto 'dpad game ab' minmax(0, 1fr) 'sel game st' auto / 8rem minmax(0, 1fr) 8rem;
			gap: 8px 10px;
			align-items: center;
		}
		.monitor-card {
			grid-area: game;
			align-self: stretch;
		}
		.info-row {
			justify-content: center;
			border-bottom: 0;
		}
		.info-row .grow,
		.faces {
			display: none;
		}
		.war-mini {
			display: block;
		}
		.pad,
		.shoulders,
		.menu,
		.extras {
			display: contents;
		}
		.shoulders button {
			width: auto;
		}
		.shoulders button:first-child {
			grid-area: l;
		}
		.shoulders button:last-child {
			grid-area: r;
		}
		.dpad {
			grid-area: dpad;
			justify-self: center;
			grid-template-columns: 38px 38px 38px;
			grid-auto-rows: 38px;
		}
		.pad .dpad button {
			min-width: 38px;
			min-height: 38px;
		}
		.ab {
			grid-area: ab;
			justify-self: center;
		}
		.ab button {
			width: 54px;
			height: 54px;
		}
		.menu button:first-child {
			grid-area: sel;
		}
		.menu button:last-child {
			grid-area: st;
		}
		.extras .x-menu {
			display: inline-flex;
			grid-area: tl;
			justify-self: start;
		}
		.x-chat {
			grid-area: tl;
			justify-self: end;
		}
		.x-chat .x-label {
			display: none;
		}
		.chat-sheet[open] {
			height: 90svh;
			height: 90dvh;
		}
		.x-fast {
			grid-area: tr;
			justify-content: center;
		}
		.extras :is(.x-menu, .x-chat) {
			width: 44px;
			padding: 0;
			justify-content: center;
		}
		.x-chat .count {
			position: absolute;
			top: -6px;
			right: -6px;
			min-width: 20px;
			height: 20px;
		}
	}
</style>
