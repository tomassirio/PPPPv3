<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	import { onMount, untrack } from 'svelte';
	import Avatar from '#lib/Avatar.svelte';
	import Badge from '#lib/Badge.svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ask } from '#lib/confirm.ts';
	import * as brain from '#lib/api.ts';
	import { playSocket, today as fetchToday, type Ghost, type Today, type Side } from '#lib/api.ts';
	import { camOf, CAM_LEN, Frames, W, H, streamBadge, type Status } from '#lib/screen.ts';
	import { tintOf } from '#lib/tint.ts';
	import { Speaker } from '#lib/audio.ts';
	import { listenKeyboard, listenGamepads, type Button } from '#lib/input.ts';
	import { codeToButton, formatKeyCode, keysOnStart, loadPrefs, resolveShell, savePrefs, type Prefs } from '#lib/prefs.ts';
	import { gameName, initials, sideName } from '#lib/names.ts';
	import { ago, alertHref, badge as countBadge, giftsWaitingLine } from '#lib/alerts.ts';
	import { HANDHELD, handheld } from '#lib/handheld.svelte.ts';
	import { icons } from '#lib/icons.ts';
	import { chatAt } from '#lib/chat.ts';
	import { nextTitle, whereLine } from '#lib/score.ts';
	import { direction, earnsHere, holderChip, lead, mapShare, nearestAtRisk, sourceReason, stoodIn } from '#lib/turf.ts';
	import Ghosts from '#lib/Ghosts.svelte';
	import { live } from '#lib/live.svelte.ts';
	import { areaLine } from '#lib/nuzlocke.ts';
	import WhatNow from '#lib/WhatNow.svelte';
	import HelpMarks from '#lib/HelpMarks.svelte';
	import BattleAdvice from '#lib/BattleAdvice.svelte';
	import GameOver from '#lib/GameOver.svelte';
	import { guide, toggleGuide } from '#lib/whatnow.svelte.ts';
	import { opensItself } from '#lib/whatnow.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { onTile } from '#lib/ground.ts';
	import { HoldA } from '#lib/hold.ts';
	import NoteGlows from '#lib/NoteGlows.svelte';
	import Prints from '#lib/Prints.svelte';
	import StainMarks from '#lib/StainMarks.svelte';
	import StainEntry from '#lib/StainEntry.svelte';
	import Odometer from '#lib/Odometer.svelte';
	import GroundBox from '#lib/GroundBox.svelte';
	import NoteEntry from '#lib/NoteEntry.svelte';
	import Composer from '#lib/Composer.svelte';
	import Chat from '#lib/Chat.svelte';
	import Bubbles from '#lib/Bubbles.svelte';
	import Party from '#lib/Party.svelte';
	import LinkPanel from '#lib/LinkPanel.svelte';
	import InvasionIntro, { type Fighter } from '#lib/InvasionIntro.svelte';

	let canvas: HTMLCanvasElement;
	// A Never Taxi game over: the Game over sequence over the screen, then the layout sends the tab on.
	let dying = $state(false);
	$effect(() => {
		if (!live.gameOver) return;
		live.gameOver = false;
		dying = true;
	});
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

	let today = $state<Today | null>(null);
	let run = $state<brain.Run | null>(null);
	// Never Taxi: the Here card's area line. The brain pushes it on change (live.nuzlocke); the start is read once.
	let nuzStart = $state<brain.AreaStatus | null>(null);
	$effect(() => {
		if (me.mode === 'nuzlocke') brain.nuzlocke().then((v) => (nuzStart = v?.run.active && !v.run.clearedAt ? v.status : null), () => {});
	});
	const nuz = $derived(me.mode === 'nuzlocke' ? (live.nuzlocke?.status ?? nuzStart) : null);
	const nuzText = $derived(nuz ? areaLine(nuz) : '');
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
	let tint = $state<Side | null>(null);
	let tintColour = $state<Side>('magma'); // the last one: a fade-out keeps its colour
	// The key legend shows by itself for the first five sessions, then behind "Keys and controls".
	let keysOpen = $state(false);
	// The ⋯ menu under the screen: a <details>, closed on a pick or a click anywhere else.
	let moreEl = $state<HTMLDetailsElement>();
	const closeMore = () => moreEl?.removeAttribute('open');
	function closeOutside(el: HTMLElement) {
		const off = (e: PointerEvent) => {
			if (!el.contains(e.target as Node)) el.removeAttribute('open');
		};
		window.addEventListener('pointerdown', off);
		return () => window.removeEventListener('pointerdown', off);
	}
	let linkOpen = $state(false);
	let linkPanel: LinkPanel | undefined = $state();
	let names = $state<string[]>([]); // species names, National order: the Pokédex's (the Party card)
	// The phone strip's chat row: the newest line you can see (team, everyone, then whatever comes live).
	let lastLine = $state<brain.Line | null>(null);
	const newer = (l: brain.Line | undefined) => l && (!lastLine || l.id > lastLine.id) && (lastLine = l);

	const mePib = $derived(live.hello?.me.pib ?? null);
	const myRow = $derived(mePib !== null ? (scores.find((r) => r.pib === mePib) ?? null) : null);
	const next = $derived(myRow ? nextTitle(myRow.score, myRow.title) : null);
	// The Here card: the zone you stand in, from the play socket's look message. On a map of no zone
	// (inside a link room, the Battle Frontier) it keeps the last zone, marked off.
	let standing = $state<{ zone: string; off: boolean } | null>(null);
	let share = $state<brain.Shares | null>(null);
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
	const loadNames = () => brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});
	// A species the Pokédex hides until a report shows it held (a gift just landed) asks again each poll.
	// ponytail: the whole list every 30 s while one stays unnamed; a per-species name call if that weighs.
	const loadProgress = () =>
		brain.progress().then((p) => {
			progress = p;
			if (names.length && p?.party.some((m) => !m.egg && !names[m.dex - 1])) loadNames();
		}, () => {});
	$effect(() => {
		if (live.partyTick) untrack(loadProgress); // the brain changed the party: now, not at the next poll
	});
	const loadWorld = () => {
		now = Date.now();
		brain.turf().then((t) => (turf = t), () => {});
		brain.scoreboard('', 'score').then((s) => (scores = s), () => {});
		brain.alerts().then((a) => (activity = a.alerts), () => {});
		if (standing) loadShare(standing.zone);
	};
	// Earnings ("+1.5 Route 104") go on screen as a bubble (AlertBubbles), one at a time.
	function toast(text: string) {
		const m = /^(\+\S+) (.*)$/.exec(text);
		live.bubble({ kind: 'points', title: m ? `${m[1]} points` : text, line: m?.[2] ?? '', action: '', href: null, side: run?.side });
		loadToday();
		// points may have landed: the Here card reads its zone again
		brain.turf().then((t) => (turf = t), () => {});
		if (standing) loadShare(standing.zone);
	}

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
	const giftsLine = $derived(giftsWaitingLine(live.giftsWaiting, !!you?.free));
	const notesHere = $derived(you ? onTile(live.ground.notes, you).toSorted((a, b) => +(a.scope === 'team') - +(b.scope === 'team')) : []);
	const stainsHere = $derived(you ? onTile(live.ground.stains, you) : []);
	const boxOpen = $derived(!!you?.ow && !!you.free && !composing && notesHere.length + stainsHere.length > 0);
	$effect(() => {
		if (!boxOpen) boxFocus = false; // walking off the tile closes it
	});

	// Map invasion: adjacent (Manhattan distance <= 1) opposing-team Pib.
	// Free targets launch live PvP on both consoles; busy/offline ghosts fall back to PvAI.
	let invadePrompt = $state<Ghost | null>(null);
	let invading = $state(false);
	function cooldownLeft(g: Ghost | null): number {
		if (!g?.cooldownUntil) return 0;
		const ms = Date.parse(g.cooldownUntil) - now;
		return ms > 0 ? ms : 0;
	}
	function formatCooldown(ms: number): string {
		const total = Math.ceil(ms / 1000);
		const m = Math.floor(total / 60);
		const s = total % 60;
		if (m > 0) return `${m}m ${s.toString().padStart(2, '0')}s`;
		return `${s}s`;
	}
	const invadeTarget = $derived(
		invadePrompt ? (live.here?.pibs.find((p) => p.pib === invadePrompt!.pib) ?? invadePrompt) : null
	);
	const invadeCooldownMs = $derived(cooldownLeft(invadeTarget));
	const adjacentEnemy = $derived.by(() => {
		if (!you?.ow || !you.free || !run) return null;
		const pibs = live.here?.pibs ?? [];
		let best: Ghost | null = null;
		let bestDist = 2;
		for (const g of pibs) {
			if (g.side === run.side) continue;
			const d = Math.abs(g.x - you.x) + Math.abs(g.y - you.y);
			if (d <= 1 && d < bestDist) {
				best = g;
				bestDist = d;
			}
		}
		return best;
	});
	const adjacentCooldownMs = $derived(cooldownLeft(adjacentEnemy));
	let lastInvasionId = '';
	let inInvasionBattle = $state(false);
	let invasionLeftOverworld = $state(false);
	type InvasionIntroData = { invader: Fighter; target: Fighter; mode: 'pvp' | 'ai' };
	let invasionIntro = $state<InvasionIntroData | null>(null);
	let invasionIntroTimer: ReturnType<typeof setTimeout> | undefined;
	function clearInvasionIntro() {
		clearTimeout(invasionIntroTimer);
		invasionIntroTimer = undefined;
		invasionIntro = null;
	}
	function enterInvasionBattle(inv: brain.Invasion, fallbackTarget?: Ghost) {
		const mode: 'pvp' | 'ai' = inv.mode === 'ai' ? 'ai' : 'pvp';
		inInvasionBattle = true;
		invasionLeftOverworld = false;
		fast = false;
		send('fast', false);
		clearTimeout(invasionIntroTimer);
		invasionIntro = {
			mode,
			invader: {
				handle: inv.invaderHandle || progress?.trainer || 'Invader',
				side: inv.invaderSide || run?.side || 'magma',
				game: inv.invaderGame || run?.game || 'emerald',
				gender: inv.invaderGender || 'brendan',
				sprite: inv.invaderSprite || '',
				party: inv.invaderParty ?? (inv.invader === live.hello?.me.pib ? (progress?.party ?? []) : [])
			},
			target: {
				handle: inv.targetHandle || fallbackTarget?.handle || 'Opponent',
				side: inv.targetSide || fallbackTarget?.side || 'aqua',
				game: inv.targetGame || fallbackTarget?.game || 'emerald',
				gender: inv.targetGender || fallbackTarget?.gender || 'brendan',
				sprite: inv.targetSprite || fallbackTarget?.sprite || '',
				party: inv.targetParty ?? (inv.target === live.hello?.me.pib ? (progress?.party ?? []) : [])
			}
		};
		invasionIntroTimer = setTimeout(() => {
			invasionIntro = null;
			invasionIntroTimer = undefined;
		}, mode === 'ai' ? 1900 : 4000);
	}
	$effect(() => {
		const inv = live.invasion;
		if (inv && inv.status === 'active' && inv.id !== lastInvasionId) {
			lastInvasionId = inv.id;
			enterInvasionBattle(inv);
			if (inv.mode === 'ai') {
				toast(`AI Ghost Battle vs ${inv.targetHandle} (player busy/offline)`);
			} else {
				toast(`Live PvP Invasion: ${inv.invaderHandle} vs ${inv.targetHandle}!`);
			}
		}
	});
	$effect(() => {
		if (!inInvasionBattle) return;
		if (you && !you.ow) {
			invasionLeftOverworld = true;
		} else if (invasionLeftOverworld && you?.ow) {
			inInvasionBattle = false;
			invasionLeftOverworld = false;
		}
	});
	$effect(() => {
		if (invadePrompt && (!adjacentEnemy || adjacentEnemy.pib !== invadePrompt.pib)) {
			invadePrompt = null;
		}
	});
	function promptInvadeGhost(g: Ghost) {
		if (run && g.side === run.side) return toast('You can only invade players from the opposing team');
		if (!you?.ow || !you.free) return toast('Finish your dialogue or menu first');
		if (Math.abs(g.x - you.x) + Math.abs(g.y - you.y) > 1) return toast(`Move next to ${g.handle} (distance 1) and press A to invade`);
		invadePrompt = g;
	}
	async function confirmInvade() {
		const target = invadeTarget;
		if (!target || invading || cooldownLeft(target) > 0) return;
		invading = true;
		try {
			const inv = await brain.invadePib(target.pib);
			invadePrompt = null;
			lastInvasionId = inv.id;
			enterInvasionBattle(inv, target);
			if (inv.mode === 'ai') {
				toast(`AI Ghost Battle vs ${target.handle} (player busy/offline)`);
			} else {
				toast(`Live PvP Invasion vs ${target.handle}!`);
			}
		} catch (e) {
			invadePrompt = null;
			toast(e instanceof Error ? e.message : 'Could not start invasion');
		} finally {
			invading = false;
		}
	}

	const holdA = new HoldA(
		() => !!(live.here?.you.ow && live.here.you.free) && !adjacentEnemy && !invadePrompt,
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
		// A modal over the game (the daily report, the menu) takes no game keys: the keyboard's skip
		// it in input.ts; the pads come here.
		if (document.querySelector('dialog:modal')) return;
		if (invadePrompt) {
			if (b === 'a' && invadeCooldownMs <= 0) void confirmInvade();
			else if (b === 'b') invadePrompt = null;
			return;
		}
		if (boxFocus) return void box?.button(b);
		if (b === 'a' && adjacentEnemy) {
			invadePrompt = adjacentEnemy;
			return;
		}
		if (b === 'r' && boxOpen) return void (boxFocus = true); // R does nothing in Hoenn's overworld
		holdA.press(b, true);
		send(b, true);
	}

	// Space toggles fast mode (the console runs 4 frames a tick). Your choice outlives the page: a new
	// socket (another screen and back, a reload) starts the way you left it.
	const FAST_KEY = 'pppp:fast';
	const wantFast = () => globalThis.localStorage?.getItem(FAST_KEY) === '1';
	let fast = $state(false);
	function setFast(on: boolean) {
		if (on && inInvasionBattle) return;
		fast = on;
		globalThis.localStorage?.setItem(FAST_KEY, on ? '1' : '0');
		speaker.start();
		send('fast', on);
	}

	function connect() {
		fast = wantFast();
		inInvasionBattle = false;
		invasionLeftOverworld = false;
		clearInvasionIntro();
		const ctx = canvas.getContext('2d')!;
		const image = ctx.createImageData(W, H);
		const frames = new Frames();
		let chain = Promise.resolve(); // frames are deltas: decode strictly in order
		let camKey = ''; // the last frame's camera bytes: live.cam changes only when they do
		status = 'connecting';
		tint = null;
		ws = playSocket();
		ws.binaryType = 'arraybuffer';
		ws.onopen = () => ws?.send(JSON.stringify({ b: 'fast', d: fast })); // the worker keeps keys across sockets: say which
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
				const v = msg.subarray(1);
				chain = chain
					.then(() => frames.apply(v))
					.then((px) => {
						image.data.set(px);
						ctx.putImageData(image, 0, 0);
						const k = v.subarray(1, 1 + CAM_LEN).join();
						if (k !== camKey) {
							camKey = k;
							live.cam = camOf(v); // with the picture: the ground layers redraw in the same paint
						}
					});
			} else if (msg[0] === 0x41 /* A */) {
				speaker.push(e.data.slice(1));
			}
		};
		ws.onclose = (e) => {
			fast = false;
			live.cam = null;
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
		keysOpen = keysOnStart();
		loadNames();
		loadToday();
		loadProgress();
		loadWorld();
		for (const ch of ['team', 'all'] as const) brain.chatHistory(ch).then((p) => newer(p[0]), () => {});
		const offChat = live.listen((m) => {
			if (m.t === 'line') newer(m);
			else if (m.id === lastLine?.id) lastLine = null; // ponytail: a deleted newest line hides the row until the next one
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
		const stale = setInterval(() => {
			now = Date.now();
			quiet = now - lastData;
		}, 1000);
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
		const offPads = listenGamepads(press, prefs.padmap);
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

	// On-screen pad: tracks held buttons for tactile feedback; each action button follows its own
	// pointer so several can be held at once, while the D-pad supports sliding your thumb across
	// directions without lifting.
	let held = $state<Partial<Record<Button, boolean>>>({});
	function hold(b: Button) {
		return (el: HTMLElement) => {
			const down = (e: PointerEvent) => {
				e.preventDefault();
				el.setPointerCapture(e.pointerId);
				held[b] = true;
				press(b, true);
			};
			const up = () => {
				if (!held[b]) return;
				held[b] = false;
				press(b, false);
			};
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
	function dpadTouch(el: HTMLElement) {
		let active: 'up' | 'down' | 'left' | 'right' | null = null;
		let pid: number | null = null;
		const setDir = (next: typeof active) => {
			if (next === active) return;
			if (active) {
				held[active] = false;
				press(active, false);
			}
			active = next;
			if (active) {
				held[active] = true;
				press(active, true);
			}
		};
		const dirAt = (e: PointerEvent): typeof active => {
			const r = el.getBoundingClientRect();
			const dx = e.clientX - (r.left + r.width / 2);
			const dy = e.clientY - (r.top + r.height / 2);
			if (Math.hypot(dx, dy) < r.width * 0.12) return null;
			return Math.abs(dx) > Math.abs(dy) ? (dx < 0 ? 'left' : 'right') : dy < 0 ? 'up' : 'down';
		};
		const down = (e: PointerEvent) => {
			e.preventDefault();
			pid = e.pointerId;
			el.setPointerCapture(e.pointerId);
			setDir(dirAt(e));
		};
		const move = (e: PointerEvent) => {
			if (e.pointerId !== pid) return;
			setDir(dirAt(e));
		};
		const up = (e: PointerEvent) => {
			if (e.pointerId !== pid) return;
			pid = null;
			setDir(null);
		};
		el.addEventListener('pointerdown', down);
		el.addEventListener('pointermove', move);
		el.addEventListener('pointerup', up);
		el.addEventListener('pointercancel', up);
		return () => {
			setDir(null);
			el.removeEventListener('pointerdown', down);
			el.removeEventListener('pointermove', move);
			el.removeEventListener('pointerup', up);
			el.removeEventListener('pointercancel', up);
		};
	}
	let screenEl: HTMLDivElement | undefined = $state();
	let resetting = $state(false);
	async function resetGameboy() {
		if (resetting) return;
		if (!(await ask({ title: 'Restart your Game Boy?', body: 'Anything since your last in-game save is lost.', ok: 'Restart', danger: true }))) return;
		resetting = true;
		try {
			await brain.resetConsole();
			inInvasionBattle = false;
			invasionLeftOverworld = false;
			clearInvasionIntro();
			toast('Game Boy restarted');
		} catch (e) {
			toast(e instanceof Error ? e.message : 'Could not restart Game Boy');
		} finally {
			resetting = false;
		}
	}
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

	// Help me (spec 2026-12-12-help-me): a Rookie asks their side; while it is open, teammates watching
	// tap or draw on this screen (HelpMarks). The open request comes from the live socket.
	const helpOpen = $derived(!!live.hello && live.help[live.hello.me.pib] !== undefined);
	let helpErr = $state('');
	let helpErrT: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		if (me.mode === 'rookie') brain.myHelp().then((r) => r && live.asking(r.pib, r.until), () => {});
	});
	function toggleHelp() {
		clearTimeout(helpErrT);
		helpErr = '';
		const mine = live.hello?.me.pib;
		const call = helpOpen ? brain.doneHelp().then(() => mine && live.asking(mine, null)) : brain.askHelp().then((r) => live.asking(r.pib, r.until));
		call.catch((e) => {
			helpErr = e instanceof brain.WaitError ? `You can ask again in ${Math.max(1, Math.ceil((Date.parse(e.until) - Date.now()) / 60_000))} min.` : e.message;
			helpErrT = setTimeout(() => (helpErr = ''), 6000);
		});
	}

	// A stuck Rookie gets What now? opened once per step (PPPP_WHATNOW_STUCK of play on it).
	$effect(() => {
		if (opensItself(me.mode, live.whatNow, guide.closed)) guide.open = true;
	});

	function hpClass(hp: number, maxHp: number): string {
		if (!maxHp) return 'ok';
		const pct = (hp / maxHp) * 100;
		return pct > 50 ? 'ok' : pct > 20 ? 'mid' : 'low';
	}
</script>

{#snippet icon(d: string, size = 20)}
	<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

{#snippet helpButton()}
	<button type="button" class="m-btn help-btn" class:asking={helpOpen} aria-pressed={helpOpen} title={helpOpen ? 'Teammates can tap and draw on your screen. Done ends it.' : 'Ask your side for help: they can draw on your screen'} onclick={toggleHelp}>
		{#if helpOpen}<i aria-hidden="true"></i>Asking for help · <b>Done</b>{:else}Help me{/if}
	</button>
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
			{#if live.here && live.here.pibs.length > 0}<span class="muted">· {live.here.pibs.length} nearby</span>{/if}
			{#if badge}<span class="live-dot" role="status"><i></i>{badge}</span>{/if}
			<span class="grow"></span>
			{#if today}
				<span class="today-turf">Turf today <b class="num">{Math.round(today.used)}</b>/{today.cap}</span>
				<span class="today-track" role="img" aria-label="{Math.round(today.used)} of {today.cap} turf points today"><span style:width="{Math.min(100, (today.used / today.cap) * 100)}%"></span></span>
			{/if}
		</header>

		<div class="monitor-card">
			<!-- Stacking inside .screen bottom up: canvas, turf tint, the ground (prints, stains, note glows), ghosts, chat bubbles,
			     the box, the composer, fast badge, gifts waiting, overlay, today. Keep it. -->
			<div class="screen" class:dying bind:this={screenEl}>
				<canvas bind:this={canvas} width={W} height={H}></canvas>
				<div class="tint" data-side={tintColour} class:on={tint !== null} aria-hidden="true"></div>
				<Prints />
				<StainMarks />
				<NoteGlows />
				<Ghosts oninvade={promptInvadeGhost} />
				<HelpMarks marks={live.marks.filter(live.fresh)} done={(k) => live.unmark(k)} />
				<Bubbles />
				{#if dying}<GameOver ondone={() => ((me.mode = ''), (me.ended = true))} />{/if}
				{#if invadeTarget}
					<div class="invade-prompt" data-side={invadeTarget.side} role="alertdialog" aria-label="Invade {invadeTarget.handle}">
						<p class="ip-title">INVADE <b>{invadeTarget.handle}</b>?</p>
						<p class="ip-mode">
							{#if invadeCooldownMs > 0}
								ON COOLDOWN — available in {formatCooldown(invadeCooldownMs)}
							{:else if invadeTarget.free === false}
								AI GHOST BATTLE — player is busy/offline
							{:else}
								LIVE PvP BATTLE — real player
							{/if}
						</p>
						<div class="ip-actions">
							<button type="button" class="ip-go" disabled={invading || invadeCooldownMs > 0} onclick={confirmInvade}>
								{#if invadeCooldownMs > 0}
									COOLDOWN ({formatCooldown(invadeCooldownMs)})
								{:else}
									[A] {invading ? 'STARTING…' : 'INVADE'}
								{/if}
							</button>
							<button type="button" class="ip-cancel" disabled={invading} onclick={() => (invadePrompt = null)}>[B] CANCEL</button>
						</div>
					</div>
				{:else if adjacentEnemy && !composing && !boxFocus}
					<button
						type="button"
						class="invade-hint"
						class:above-box={boxOpen}
						class:cooldown={adjacentCooldownMs > 0}
						data-side={adjacentEnemy.side}
						onclick={() => (invadePrompt = adjacentEnemy)}
					>
						{#if adjacentCooldownMs > 0}
							{adjacentEnemy.handle} · COOLDOWN ({formatCooldown(adjacentCooldownMs)})
						{:else}
							[A] INVADE {adjacentEnemy.handle} ({adjacentEnemy.free === false ? 'AI GHOST' : 'LIVE PvP'})
						{/if}
					</button>
				{/if}
				{#if boxOpen}
					<GroundBox bind:this={box} bind:focused={boxFocus}>
						{#each notesHere as n (n.id)}<NoteEntry note={n} {admin} />{/each}
						{#each stainsHere as s (s.id)}<StainEntry stain={s} {admin} />{/each}
					</GroundBox>
				{/if}
				{#if composing}<Composer bind:this={composer} onclose={() => (composing = false)} onleft={noteLeft} />{/if}
				{#if inInvasionBattle}<span class="fast" aria-label="2× PvP speed">▶▶ 2× PvP</span>{:else if fast}<span class="fast" aria-label="Fast mode">▶▶ 4×</span>{/if}
				{#if giftsLine}<p class="gifts-waiting" role="status">{giftsLine}</p>{/if}
				{#if invasionIntro}
					<InvasionIntro invader={invasionIntro.invader} target={invasionIntro.target} mode={invasionIntro.mode} />
				{/if}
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
			</div>

			<div class="monitor-bar">
				{#if me.mode === 'rookie'}
					<button type="button" class="m-btn" class:on={guide.open} aria-pressed={guide.open} onclick={() => toggleGuide(live.whatNow?.step)}>
						{@render icon(icons.help, 16)}What now
					</button>
					{@render helpButton()}
				{/if}
				<span class="grow"></span>
				<button
					type="button"
					class="m-btn ico"
					class:on={fast || inInvasionBattle}
					class:blurred={inInvasionBattle}
					disabled={inInvasionBattle}
					aria-pressed={fast}
					aria-label={inInvasionBattle ? '2× PvP speed' : 'Fast forward 4×'}
					title={inInvasionBattle ? '2× PvP speed' : 'Fast forward 4× (Tab)'}
					onclick={() => setFast(!fast)}
				>{@render icon(icons.fast, 16)}</button>
				<button type="button" class="m-btn ico" class:on={!prefs.muted} aria-pressed={!prefs.muted} aria-label="Sound" title={prefs.muted ? 'Sound off' : 'Sound on'} onclick={toggleMute}>
					{@render icon(prefs.muted ? icons.soundOff : icons.sound, 16)}
				</button>
				<button type="button" class="m-btn ico" aria-label="Fullscreen" title="Fullscreen" onclick={toggleFullscreen}>{@render icon(icons.fullscreen, 16)}</button>
				<details class="more" bind:this={moreEl} {@attach closeOutside}>
					<summary class="m-btn ico" aria-label="More" title="More">⋯</summary>
					<div class="more-menu" role="menu">
						<button type="button" role="menuitem" onclick={() => { linkOpen = true; closeMore(); }}>Cable Club</button>
						<button type="button" role="menuitem" aria-expanded={keysOpen} aria-controls="play-keys" onclick={() => { keysOpen = !keysOpen; closeMore(); }}>
							{keysOpen ? 'Hide keys and controls' : 'Keys and controls'}
						</button>
						<button type="button" role="menuitem" class="danger" disabled={resetting || status !== 'playing'} onclick={() => { closeMore(); resetGameboy(); }}>
							{resetting ? 'Restarting…' : 'Restart Game Boy'}
						</button>
					</div>
				</details>
				{#if helpErr}<p class="help-err" role="status">{helpErr}</p>{/if}
			</div>

			<LinkPanel bind:this={linkPanel} bind:open={linkOpen} ontoast={toast} />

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
						{#each live.here.pibs.slice(0, 3) as g (g.pib)}<span class="face" data-side={g.side} style:color={inkOf(g)}>{initials(g.handle)}</span>{/each}
					</span>
					<span class="info-dim">{live.here.pibs.length} nearby</span>
				{/if}
				{#if today}<span class="info-dim">Turf today <b class="num">{Math.round(today.used)}/{today.cap}</b></span>{/if}
				{#if turf}
					{@const ms = mapShare(turf.share)}
					<span class="war-mini bar share" style:--m={ms.magma} style:--a={ms.aqua} role="img" aria-label="Hoenn war, map share: {ms.text}"></span>
				{/if}
			</div>

			<!-- Phones in portrait: the band between the info row and the pad. Party, Here, the newest chat
			     line; a row that does not fit wraps out of sight, the last first (CSS, nothing measured). -->
			<div class="strip">
				<BattleAdvice />
				{#if me.mode === 'rookie' || guide.open}
					<div class="s-guide">
						{#if me.mode === 'rookie'}
							<div class="s-btns">
								<button type="button" class="m-btn" class:on={guide.open} aria-label="What now?" aria-pressed={guide.open} onclick={() => toggleGuide(live.whatNow?.step)}>?</button>
								{@render helpButton()}
							</div>
							{#if helpErr}<p class="help-err" role="status">{helpErr}</p>{/if}
						{/if}
						<WhatNow />
					</div>
				{/if}
				{#if progress?.party.length}
					<ul class="s-party" aria-label="Party">
						{#each progress.party as mon, i (i)}
							{@const pct = mon.maxHp ? Math.round((mon.hp / mon.maxHp) * 100) : 0}
							<li>
								{#if mon.egg}<span class="egg" role="img" aria-label="Egg"></span>
								{:else}
									{#key names[mon.dex - 1]}<img src={brain.dexSprite(mon.dex)} alt={names[mon.dex - 1] || `No. ${mon.dex}`} width="40" height="40" />{/key}
									<small class="num">Lv {mon.level}</small>
									<span class="hp" role="img" aria-label="HP {pct}%"><span class={hpClass(mon.hp, mon.maxHp)} style:width="{pct}%"></span></span>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
				{#if hereZone}
					{@const chip = holderChip(hereZone)}
					{@const pct = Math.round(hereZone.share * 100)}
					<a class="s-row" href="/turf/{hereZone.id}">
						<span class="holder-mark" data-side={chip.side} class:contested={chip.text === 'Contested'} role="img" aria-label={chip.text}></span>
						<b class="s-text">{hereZone.name}</b>
						{#if nuzText}<span class="nuz-line" data-kind={nuz?.kind}>{nuzText}</span>{/if}
						{#if hereZone.weight > 1}<span class="weight" data-side={chip.side}>×{hereZone.weight} map share</span>{/if}
						{#if hereZone.magma + hereZone.aqua > 0}<span class="num"><span class="ink" data-side="magma">{pct}%</span> · <span class="ink" data-side="aqua">{100 - pct}%</span></span>{/if}
						<span class="info-dim">You <b class="num">{share ? `${share.you}/${share.side}` : '…'}</b></span>
					</a>
				{/if}
				{#if lastLine}
					<button type="button" class="s-row" onclick={openChat}>
						<span class="s-text"><b class="ink" data-side={lastLine.from.side} style:color={inkOf(lastLine.from)}>{lastLine.from.handle}:</b> {lastLine.text}</span>
					</button>
				{/if}
			</div>
		</div>

		<div class="keybar" id="play-keys" aria-label="Keyboard shortcuts" hidden={!keysOpen}>
			<span><kbd>{formatKeyCode(prefs.keymap.up)}{formatKeyCode(prefs.keymap.left)}{formatKeyCode(prefs.keymap.down)}{formatKeyCode(prefs.keymap.right)}</kbd> Move</span>
			<span><kbd>{formatKeyCode(prefs.keymap.a)}</kbd> A</span>
			<span><kbd>{formatKeyCode(prefs.keymap.b)}</kbd> B</span>
			<span><kbd>{formatKeyCode(prefs.keymap.start)}</kbd> Start</span>
			<span><kbd>Space</kbd> 4×</span>
			<span><kbd>Hold {formatKeyCode(prefs.keymap.a)}</kbd> Note</span>
			<a href="/settings">Change keys</a>
		</div>

		<!-- Desktop: the party, live from your game (phones keep it on the trainer card). -->
		<section class="card party-card" aria-labelledby="party-h">
			<div class="card-head">
				<h2 id="party-h" class="card-title">Party</h2>
				{#if run}<span class="muted small">{gameName[run.game]} · live from your game</span>{/if}
			</div>
			<Party party={progress?.party ?? []} {names} empty={progress ? 'No Pokémon yet.' : 'Waiting for your game…'} />
		</section>

		<div
			class="pad"
			class:clear={shellStyle.clear}
			style:--shell-body={shellStyle.body}
			style:--shell-shade={shellStyle.shade}
			role="group"
			aria-label="Mobile handheld buttons"
		>
			<div class="shoulders">
				<button class:held={held.l} {@attach hold('l')}>L</button>
				<button class:held={held.r} {@attach hold('r')}>R</button>
			</div>
			<div class="dpad" {@attach dpadTouch}>
				<button class="up" class:held={held.up} aria-label="Up">▲</button>
				<button class="left" class:held={held.left} aria-label="Left">◀</button>
				<button class="right" class:held={held.right} aria-label="Right">▶</button>
				<button class="down" class:held={held.down} aria-label="Down">▼</button>
			</div>
			<div class="ab">
				<button class="b" class:held={held.b} {@attach hold('b')}>B</button>
				<button class="a" class:held={held.a} {@attach hold('a')}>A</button>
			</div>
			<div class="menu">
				<button class:held={held.select} {@attach hold('select')}>SELECT</button>
				<button class:held={held.start} {@attach hold('start')}>START</button>
			</div>
		</div>
		<!-- Phones: beside the pad, outside it (keys typed on these stay theirs). Landscape adds the menu. -->
		<div class="extras">
			<button type="button" class="x-menu" aria-label="Menu" onclick={() => handheld.openMenu()}>{@render icon(icons.menu)}</button>
			<button type="button" class="x-chat" aria-label="Chat{chatUnread ? `, ${chatUnread} unread` : ''}" onclick={openChat}>
				{@render icon(icons.chat)}<span class="x-label">Chat</span>{#if chatUnread}<b class="count">{countBadge(chatUnread)}</b>{/if}
			</button>
			<button
				type="button"
				class="x-fast"
				class:blurred={inInvasionBattle}
				disabled={inInvasionBattle}
				aria-label="Fast forward"
				aria-pressed={fast}
				onclick={() => setFast(!fast)}
			>
				{@render icon(icons.fast)}<span class="x-label">FAST</span><small>4×</small>
			</button>
		</div>
	</section>

	<!-- Column 2: Here + Your Run -->
	<section class="mid-col" aria-label="Here and Your Run">
		<BattleAdvice />
		<WhatNow />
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
				{#if nuzText}<p class="nuz-line" data-kind={nuz?.kind}>{nuzText}</p>{/if}
				{#if hereZone.weight > 1}<p class="here-weight"><span class="weight" data-side={chip.side}>×{hereZone.weight} map share</span> worth {hereZone.weight} zones when the season closes</p>{/if}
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
					<span class="num">{#if share}<b><Odometer value={share.you} gain={false} /></b> <span class="muted">of <Odometer value={share.side} /></span>{:else}…{/if}</span>
				</div>
				<div class="here-row">
					<span>Your points this season</span>
					<span class="num">{#if share}<b>{share.seasonYou}</b>{:else}…{/if}</span>
				</div>
				{#if share?.seasonBreakdown?.length}
					<ul class="season-breakdown">
						{#each share.seasonBreakdown as b (b.source)}
							<li><span>{sourceReason(b.source, b.count)}</span><b class="num">+{b.points}</b></li>
						{/each}
					</ul>
				{/if}
				<ul class="earns">
					{#each earns.lines as e (e.label)}
						<li><span>{#if e.badge}<Badge n={e.badge} size={16} /> {/if}{e.label}</span><b class="num">{e.pts ? `+${e.pts}` : '—'}</b></li>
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
				{#if myRow}<a class="run-rank num" href="/scoreboard#me">#{myRow.rank}</a>{/if}
			</div>
			{#if myRow}
				<div class="run-score">
					<span class="big-num num">{myRow.score}</span>
					<span class="run-lines">
						<b>{myRow.title} · {myRow.grade}</b>
						<small class="num">+{myRow.week} this week</small>
					</span>
				</div>
				{#if next}
					<div class="score-track" role="img" aria-label="{myRow.score} of {next.at} to {next.name}">
						<span style:width="{Math.min(100, (myRow.score / next.at) * 100)}%"></span>
					</div>
					<p class="muted small next-title">{next.line}</p>
				{/if}
			{:else}
				<p class="muted">{progress ? `${progress.trainer}'s journey: the Score comes with the next report.` : 'Waiting for your game…'}</p>
			{/if}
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
				{#each myRow && myRow.rank > 6 ? [...scores.slice(0, 6), null, myRow] : scores.slice(0, 7) as row, i (row?.pib ?? `gap${i}`)}
					{#if !row}
						<p class="gap muted" aria-hidden="true">⋯</p>
					{:else}
					{@const isMe = row.pib === mePib}
					<a class="score-row" class:me={isMe} href="/trainer/{row.pib}" data-side={row.side}>
						<span class="s-rank r{row.rank <= 3 ? row.rank : 0}">{row.rank}</span>
						<span class="s-avatar"><Avatar name={row.name} picture={row.picture} /></span>
						<div class="s-info">
							<div class="s-name-row">
								<b class="s-name" style:color={inkOf(row)}>{row.name}</b>
								{#if isMe}<span class="you-pill">You</span>{/if}
							</div>
							<span class="s-where">
								<i class="dot" class:online={row.where.online}></i>
								{whereLine(row.where, now)}
							</span>
						</div>
						<div class="s-right">
							<span class="num s-pts">{row.score}</span>
							<small class="num s-week">+{row.week} this week</small>
						</div>
					</a>
					{/if}
				{:else}
					<p class="muted empty-note">No trainers on the board yet.</p>
				{/each}
			</div>
			<a class="dock-foot" href="/scoreboard">Full scoreboard →</a>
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
		--h: 22rem; /* the status row, the control row, the key legend and the Party card */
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
	.m-btn :global(svg) {
		flex: none;
	}
	.monitor-bar > .m-btn:not(.ico) {
		gap: 6px;
	}
	.m-btn.ico {
		width: 30px;
		padding: 0;
	}
	.more {
		position: relative;
	}
	.more summary {
		list-style: none;
		font-size: 1rem;
		line-height: 1;
	}
	.more summary::-webkit-details-marker {
		display: none;
	}
	.more[open] summary {
		color: var(--text);
		border-color: var(--border-strong);
	}
	.more-menu {
		position: absolute;
		right: 0;
		bottom: calc(100% + 6px);
		z-index: 20;
		display: grid;
		min-width: 190px;
		padding: 4px;
		border-radius: 9px;
		background: var(--panel);
		border: 1px solid var(--border-strong);
		box-shadow: 0 10px 30px rgb(0 0 0 / 0.45);
	}
	.more-menu button {
		padding: 8px 10px;
		border: 0;
		border-radius: 6px;
		background: none;
		color: var(--text-2);
		font: inherit;
		font-size: 0.8rem;
		text-align: left;
		justify-content: flex-start;
		cursor: pointer;
	}
	.more-menu button:hover:not(:disabled) {
		color: var(--text);
		background: color-mix(in srgb, var(--text) 8%, transparent);
	}
	.more-menu button:disabled {
		opacity: 0.5;
		cursor: default;
	}
	.more-menu .danger {
		color: var(--danger, #e06c6c);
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
	/* Help me: open, it pulses in the side's colour until the Rookie taps Done. */
	.help-btn.asking {
		gap: 6px;
		color: var(--text);
		border-color: var(--accent);
		background: color-mix(in srgb, var(--accent) 22%, var(--panel));
	}
	.help-btn i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--accent-tint);
		animation: help-pulse 1.4s ease-in-out infinite;
	}
	.monitor-bar .help-err {
		flex-basis: 100%;
	}
	@keyframes help-pulse {
		50% {
			opacity: 0.3;
		}
	}
	.help-err {
		margin: 0;
		font-size: 0.74rem;
		color: var(--alert);
	}
	.m-btn.blurred,
	.x-fast.blurred {
		filter: blur(2.5px);
		opacity: 0.45;
		pointer-events: none;
		cursor: not-allowed;
		transition: filter 0.2s ease, opacity 0.2s ease;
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
	.screen.dying {
		animation: shake 0.45s linear 1s;
	}
	@keyframes shake {
		0%,
		100% {
			translate: 0 0;
		}
		20% {
			translate: -6px 3px;
		}
		40% {
			translate: 5px -4px;
		}
		60% {
			translate: -4px -2px;
		}
		80% {
			translate: 3px 3px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.screen.dying {
			animation: none;
		}
	}
	.screen:fullscreen {
		width: 100vw;
		height: 100vh;
		display: grid;
		place-items: center;
		background: #000;
	}
	.invade-hint {
		position: absolute;
		left: 50%;
		bottom: 8px;
		translate: -50% 0;
		z-index: 6;
		padding: 5px 12px;
		border-radius: 999px;
		border: 1.5px solid var(--accent);
		background: color-mix(in srgb, var(--accent-deep) 92%, #000);
		color: var(--accent-tint);
		font-family: var(--font-label);
		font-size: 0.72rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		cursor: pointer;
		box-shadow: 0 4px 14px rgba(0, 0, 0, 0.45);
	}
	.invade-hint.above-box {
		bottom: auto;
		top: 8px;
	}
	.invade-hint.cooldown {
		border-color: var(--border-strong);
		background: rgba(15, 20, 30, 0.88);
		color: var(--muted);
	}
	.ip-go:disabled {
		opacity: 0.48;
		cursor: not-allowed;
	}
	.invade-prompt {
		position: absolute;
		left: 50%;
		bottom: 10px;
		translate: -50% 0;
		z-index: 7;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		padding: 10px 16px;
		border-radius: 10px;
		border: 2px solid var(--accent);
		background: color-mix(in srgb, var(--panel) 94%, #000);
		color: var(--text);
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.6);
		min-width: 210px;
	}
	.ip-title {
		margin: 0;
		font-family: var(--font-label);
		font-size: 0.8rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	.ip-mode {
		margin: 0;
		font-family: var(--font-label);
		font-size: 0.68rem;
		letter-spacing: 0.03em;
		color: var(--accent-tint);
		opacity: 0.9;
	}
	.ip-actions {
		display: flex;
		gap: 8px;
	}
	.ip-go,
	.ip-cancel {
		padding: 5px 10px;
		border-radius: 6px;
		font-family: var(--font-label);
		font-size: 0.7rem;
		font-weight: 700;
		cursor: pointer;
		border: 1px solid var(--border);
	}
	.ip-go {
		background: var(--accent);
		border-color: var(--accent);
		color: #fff;
	}
	.ip-cancel {
		background: var(--sunk);
		color: var(--text-2);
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
	/* The holder's colour over the game (turf war): under the fast badge, overlay and today counter. */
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
	.gifts-waiting {
		position: absolute;
		top: 6px;
		left: 50%;
		transform: translateX(-50%);
		width: max-content; /* left: 50% would wrap it at half the screen */
		max-width: calc(100% - 140px); /* clear of the fast badge */
		margin: 0;
		padding: 3px 10px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.6);
		color: #fff;
		font-size: 0.75rem;
		font-weight: 600;
		text-align: center;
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
	.here-weight {
		margin: 6px 0 0;
		font-size: 0.8rem;
		color: var(--text-2);
	}
	.here-card.off :is(.here-name, .split-nums span, .here-row, .here-row b, .season-breakdown li, .season-breakdown b, .earns li, .earns b) {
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
	.nuz-line {
		margin: 0;
		font-size: 0.8rem;
		font-weight: 600;
		color: var(--accent);
	}
	.nuz-line[data-kind='used'],
	.nuz-line[data-kind='encounter'],
	.nuz-line[data-kind='dupe'],
	.nuz-line[data-kind='noballs'] {
		color: var(--muted);
	}
	.nuz-line[data-kind='shiny'] {
		color: var(--gold);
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
	.season-breakdown {
		list-style: none;
		margin: -4px 0 2px;
		padding: 6px 8px;
		border-radius: 6px;
		background: var(--sunk);
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.season-breakdown li {
		display: flex;
		justify-content: space-between;
		gap: 8px;
		font-size: 0.78rem;
		color: var(--text-2);
	}
	.season-breakdown b {
		color: var(--text);
		font-weight: 600;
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
	.s-rank.r1 {
		background: linear-gradient(145deg, #f8d878, #c48e1a);
		color: #1a1202;
		border-color: #ffe89e;
	}
	.s-rank.r2 {
		background: linear-gradient(145deg, #e2e8f0, #94a3b8);
		color: #0f172a;
		border-color: #f1f5f9;
	}
	.s-rank.r3 {
		background: linear-gradient(145deg, #e09f6d, #9b592c);
		color: #1c0f06;
		border-color: #f1bd93;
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

	.grow {
		flex: 1;
	}
	.small {
		font-size: 0.78rem;
	}
	.today-turf {
		font-size: 0.8rem;
		color: var(--text-2);
		white-space: nowrap;
	}
	.today-turf b {
		color: var(--text);
	}
	.today-track {
		width: 72px;
		height: 6px;
		flex-shrink: 0;
		border-radius: 999px;
		background: var(--bg);
		overflow: hidden;
	}
	.today-track span {
		display: block;
		height: 100%;
		background: var(--accent);
	}
	.keybar[hidden] {
		display: none;
	}
	.keybar a {
		color: var(--accent-tint);
	}
	/* The Party card (desktop): three by two, sprite, name, level, HP. */
	.party-card {
		width: 100%;
		gap: 8px;
	}
	.party-card h2 {
		margin: 0;
	}
	.egg {
		width: 22px;
		height: 28px;
		margin: 0 9px;
		border-radius: 50% 50% 45% 45% / 60% 60% 40% 40%;
		background: #eee8d5;
	}
	/* The Run card: the Score big, the title, this week, the next title. */
	.run-rank {
		margin-left: auto;
		color: var(--accent-tint);
		text-decoration: none;
	}
	.run-score {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.big-num {
		font-size: 2.4rem;
		font-weight: 800;
		line-height: 1;
		color: var(--accent-tint);
	}
	.run-lines {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.run-lines b {
		font-size: 0.85rem;
	}
	.run-lines small {
		font-size: 0.75rem;
		color: var(--text-2);
	}
	.next-title {
		margin: 0;
	}
	.s-week {
		font-size: 0.68rem;
		color: var(--muted);
	}
	.score-list .gap {
		margin: 0;
		text-align: center;
		line-height: 1;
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
		transition: transform 60ms ease, filter 60ms ease, background 60ms ease, box-shadow 60ms ease;
	}
	.pad button.held {
		transform: scale(0.94);
		filter: brightness(1.22);
		box-shadow: inset 0 2px 6px rgb(0 0 0 / 0.45), 0 0 0 2px color-mix(in srgb, var(--accent-tint) 65%, transparent);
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
		touch-action: none;
	}
	.dpad::before {
		content: '';
		grid-area: mid;
		background: var(--raised);
	}
	.dpad button {
		background: var(--raised);
		color: var(--text-2);
		font-size: 0.78rem;
	}
	.dpad button.held {
		color: var(--accent-tint);
		background: color-mix(in srgb, var(--accent) 26%, var(--raised));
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
	@media (max-width: 1023px) {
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
	.strip,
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
		.party-card {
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
		/* The strip takes what the game and the info row leave. Its rows wrap into a second column, out
		   of sight, when they do not fit: chat goes first, then Here, then the party. */
		.strip {
			flex: 1;
			min-height: 0;
			width: 100%;
			display: flex;
			flex-flow: column wrap;
			align-content: flex-start;
			gap: 6px;
			overflow: hidden;
			overflow: clip; /* focus never scrolls a hidden row in */
			container-type: size;
		}
		/* The first row never wraps away: too short for it whole, it hides (59px, any row 44px). */
		@container (height < 59px) {
			.strip > :first-child {
				visibility: hidden;
			}
		}
		@container (height < 44px) {
			.strip > * {
				visibility: hidden;
			}
		}
		.strip > * {
			width: 100%;
			flex-shrink: 0;
		}
		.s-guide {
			display: flex;
			flex-direction: column;
			gap: 6px;
		}
		.s-btns {
			align-self: flex-start;
			display: flex;
			gap: 6px;
		}
		.s-party {
			list-style: none;
			margin: 0;
			padding: 0;
			display: grid;
			grid-template-columns: repeat(6, minmax(0, 1fr));
			gap: 4px;
		}
		.s-party li {
			display: flex;
			flex-direction: column;
			align-items: center;
			gap: 1px;
			padding: 2px 4px 4px;
			border-radius: 9px;
			background: var(--sunk);
			border: 1px solid var(--border);
			font-size: 0.68rem;
			color: var(--text-2);
		}
		.s-party img {
			width: 34px;
			height: 34px;
		}
		.s-party .egg {
			margin: 6px 0;
		}
		.s-party .hp {
			align-self: stretch;
		}
		.s-row {
			min-height: 44px;
			box-sizing: border-box;
			padding: 0 10px;
			display: flex;
			align-items: center;
			gap: 8px;
			border-radius: 9px;
			background: var(--panel);
			border: 1px solid var(--border);
			color: var(--text);
			font: inherit;
			font-size: 0.82rem;
			text-align: left;
			text-decoration: none;
			white-space: nowrap;
		}
		.s-text {
			flex: 1;
			min-width: 0;
			overflow: hidden;
			text-overflow: ellipsis;
		}
		.war-mini {
			display: none;
			width: 48px;
			height: 6px;
		}
		.pad {
			gap: 12px;
			padding-bottom: 14px;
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
			margin-top: 4px;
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
			grid-template: 'tl game tr' auto 'l game r' auto 'dpad game ab' minmax(0, 1fr) 'sel game st' auto / 8.5rem minmax(0, 1fr) 8.5rem;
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
		.strip,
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
			grid-template-columns: 42px 42px 42px;
			grid-auto-rows: 42px;
		}
		.pad .dpad button {
			min-width: 42px;
			min-height: 42px;
		}
		.ab {
			grid-area: ab;
			justify-self: center;
			gap: 0.75rem;
		}
		.ab button {
			width: 54px;
			height: 54px;
		}
		.ab .b {
			margin-top: 1.75rem;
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
