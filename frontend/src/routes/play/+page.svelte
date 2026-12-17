<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	import { onMount, untrack } from 'svelte';
	import Avatar from '#lib/Avatar.svelte';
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
	import { whereLine } from '#lib/score.ts';
	import { heldBy, holderChip, mapShare, stoodIn, verdict } from '#lib/turf.ts';
	import TierGem from '#lib/TierGem.svelte';
	import TierUp from '#lib/TierUp.svelte';
	import { ladder, rankOf, tierUp, type TierUp as Climb } from '#lib/tiers.ts';
	import Ghosts from '#lib/Ghosts.svelte';
	import { live } from '#lib/live.svelte.ts';
	import { areaLine } from '#lib/nuzlocke.ts';
	import WhatNow from '#lib/WhatNow.svelte';
	import HelpMarks from '#lib/HelpMarks.svelte';
	import BattleAdvice from '#lib/BattleAdvice.svelte';
	import BattleFoe from '#lib/BattleFoe.svelte';
	import GameOver from '#lib/GameOver.svelte';
	import { guide, toggleGuide } from '#lib/whatnow.svelte.ts';
	import { opensItself } from '#lib/whatnow.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { onTile } from '#lib/ground.ts';
	import { HoldA } from '#lib/hold.ts';
	import NoteGlows from '#lib/NoteGlows.svelte';
	import Borders from '#lib/Borders.svelte';
	import Prints from '#lib/Prints.svelte';
	import StainMarks from '#lib/StainMarks.svelte';
	import StainEntry from '#lib/StainEntry.svelte';
	import GroundBox from '#lib/GroundBox.svelte';
	import { replaying } from '#lib/StainMarks.svelte';
	import NoteEntry from '#lib/NoteEntry.svelte';
	import Composer from '#lib/Composer.svelte';
	import Chat from '#lib/Chat.svelte';
	import Bubbles from '#lib/Bubbles.svelte';
	import Party from '#lib/Party.svelte';
	import HereCard from '#lib/HereCard.svelte';
	import RunCard from '#lib/RunCard.svelte';
	import LinkPanel from '#lib/LinkPanel.svelte';
	import InvasionIntro, { type Fighter } from '#lib/InvasionIntro.svelte';

	let canvas: HTMLCanvasElement;
	// A USOABDNTT game over: the Game over sequence over the screen, then the layout sends the tab on.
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
		if (!prefs.muted) speaker.start();
		speaker.setMuted(prefs.muted);
	}

	let today = $state<Today | null>(null);
	let run = $state<brain.Run | null>(null);
	// USOABDNTT: the Here card's area line. The brain pushes it on change (live.nuzlocke); the start is read once.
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
	const DOCK_KEY = 'pppp:dockTab';
	type DockTab = 'scores' | 'activity' | 'chat';
	function loadDockTab(): DockTab {
		const v = globalThis.localStorage?.getItem(DOCK_KEY);
		return v === 'scores' || v === 'activity' || v === 'chat' ? v : 'chat';
	}
	let dockTab = $state<DockTab>(loadDockTab());
	let chatUnread = $state(0);
	function markActivityRead() {
		if (live.unread > 0) {
			live.unread = 0;
			if (activity.length) {
				brain.readAlerts(activity[0].id).catch(() => {});
				activity = activity.map((a) => (a.read ? a : { ...a, read: true }));
			} else {
				brain.alerts().then((p) => {
					activity = p.alerts.map((a) => ({ ...a, read: true }));
					if (p.alerts.length) brain.readAlerts(p.alerts[0].id).catch(() => {});
				}, () => {});
			}
		}
	}
	function setDockTab(next: DockTab) {
		dockTab = next;
		globalThis.localStorage?.setItem(DOCK_KEY, next);
		if (next === 'chat') chatUnread = 0;
		if (next === 'activity') markActivityRead();
	}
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
	let species = $state<brain.DexEntry[]>([]); // the Pokédex list, National order: names and tiers (the party)
	const names = $derived(species.map((e) => e.name));
	let card = $state<brain.TrainerCard | null>(null); // your trainer card: which badges, the Score's parts
	// The phone strip's chat row: the newest line you can see (team, everyone, then whatever comes live).
	let lastLine = $state<brain.Line | null>(null);
	const newer = (l: brain.Line | undefined) => l && (!lastLine || l.id > lastLine.id) && (lastLine = l);

	const mePib = $derived(live.hello?.me.pib ?? null);
	const myRow = $derived(mePib !== null ? (scores.find((r) => r.pib === mePib) ?? null) : null);
	// The tier-up moment: once per grade a run reaches (the brain keeps what it showed, run.tierSeen);
	// marked once it has played 1.5 s (or is closed), so a reload after that never plays it twice.
	// Several at once: the highest step plays.
	const tier = $state<{ climb: Climb | null; mark?: ReturnType<typeof setTimeout> }>({ climb: null });
	$effect(() => {
		const t = run && myRow && !tier.climb ? tierUp(run.tierSeen, myRow.grade) : null;
		if (!t) return;
		tier.climb = t;
		run = { ...run!, tierSeen: t.to };
		clearTimeout(tier.mark);
		tier.mark = setTimeout(() => markSeen(t.to), 1500);
	});
	const markSeen = (grade: string) => {
		clearTimeout(tier.mark);
		tier.mark = undefined;
		brain.seenTier(grade).catch(() => {});
	};
	function closeClimb() {
		if (tier.mark && tier.climb) markSeen(tier.climb.to);
		tier.climb = null;
	}
	// The bell's Replay (/play?tier=C): that step's moment again, for a grade this run has; nothing is written.
	const replayTo = $derived.by(() => {
		const g = page.url.searchParams.get('tier');
		return g && myRow && rankOf(g) > 0 && rankOf(g) <= rankOf(myRow.grade) && ladder[rankOf(g)].grade === g ? ladder[rankOf(g)] : null;
	});
	const endReplay = () => goto('/play', { replace: true });
	$effect(() => {
		if (live.titleTick) untrack(() => brain.scoreboard('', 'score').then((s) => (scores = s), () => {}));
	});
	// The Here card: the zone you stand in, from the play socket's look message. On a map of no zone
	// (inside a link room, the Battle Frontier) it keeps the last zone, marked off.
	let standing = $state<{ zone: string; off: boolean } | null>(null);
	let share = $state<brain.Shares | null>(null);
	const hereZone = $derived(turf && standing ? (turf.zones.find((z) => z.id === standing!.zone) ?? null) : null);
	const loadShare = (id: string) =>
		brain.zoneToday(id).then((s) => standing?.zone === id && (share = s), () => {});
	const standingZone = $derived(standing?.zone);
	$effect(() => {
		const id = standingZone;
		share = null;
		if (id) loadShare(id);
	});
	// The zone's name from the play socket's look message, which follows the map within a second; the
	// scoreboard's where (polled) only when the Pib stands on no zone.
	let zoneName = $state('');
	const locationLabel = $derived(
		(standing && !standing.off && zoneName) || myRow?.where.zone || (live.here?.map ? live.here.map.replace(/_/g, ' ') : 'Hoenn')
	);
	// After the name, as the zone sign in the game: who holds where the Pib stands.
	const heldHere = $derived(hereZone && !standing?.off ? heldBy(hereZone) : null);

	const loadToday = () => fetchToday().then((t) => (today = t), () => {});
	const loadNames = () => brain.dex().then((d) => (species = d.species), () => {});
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
	const loadCard = () => mePib !== null && brain.trainer(mePib).then((c) => (card = c), () => {});
	$effect(() => {
		if (mePib !== null) untrack(loadCard); // the hello may come after the first loadWorld
	});
	const loadWorld = () => {
		now = Date.now();
		brain.turf().then((t) => (turf = t), () => {});
		brain.scoreboard('', 'score').then((s) => (scores = s), () => {});
		loadCard();
		brain.alerts().then((a) => (activity = a.alerts), () => {});
		if (standing) loadShare(standing.zone);
	};
	// Earnings ("+1.5 Route 104"): on desktop a bubble (AlertBubbles); on phones an inline pulse next to
	// "Turf today" so routine point gains never cover the GBA screen.
	let turfPulse = $state<{ delta: string; key: number } | null>(null);
	let pulseKey = 0;
	function toast(text: string) {
		const m = /^(\+\S+) (.*)$/.exec(text);
		if (m && phone.current) {
			turfPulse = { delta: m[1], key: ++pulseKey };
		} else {
			live.bubble({ kind: 'points', title: m ? `${m[1]} points` : text, line: m?.[2] ?? '', action: '', href: null, side: run?.side });
		}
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
			releaseAll(); // release all held buttons so nothing stays stuck behind the composer
			if (typeof navigator !== 'undefined') navigator.vibrate?.(18);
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
				// The zone message ({"zone","name","look"}): where the Pib stands. The look itself is drawn
				// by the game (the turf tint in its palettes), no overlay here.
				if (typeof m.zone === 'string' && tintOf(m) !== undefined) {
					standing = stoodIn(standing, m.zone);
					if (m.zone && typeof m.name === 'string') zoneName = m.name;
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
			if (document.hidden) return;
			loadProgress();
			loadWorld();
		}, 30_000);
		// Keep the phone awake while playing, release stuck buttons on background/blur, and
		// auto-reconnect when returning from sleep or regaining network.
		let wakeLock: WakeLockSentinel | null = null;
		const requestWake = () => {
			if (document.hidden) return;
			navigator.wakeLock?.request('screen').then((s) => (wakeLock = s), () => {});
		};
		requestWake();
		const onVisible = () => {
			if (document.hidden) {
				releaseAll();
				wakeLock?.release().catch(() => {});
				wakeLock = null;
				return;
			}
			requestWake();
			if (status === 'closed' && run) connect();
		};
		const onOnline = () => {
			if (!document.hidden && status === 'closed' && run) connect();
		};
		document.addEventListener('visibilitychange', onVisible);
		addEventListener('blur', releaseAll);
		addEventListener('online', onOnline);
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
			document.removeEventListener('visibilitychange', onVisible);
			removeEventListener('blur', releaseAll);
			removeEventListener('online', onOnline);
			wakeLock?.release().catch(() => {});
			releaseAll();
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
	// directions without lifting (with subtle angular hysteresis so 45° slides don't chatter).
	let held = $state<Partial<Record<Button, boolean>>>({});
	function vibrate(ms: number) {
		if (typeof navigator !== 'undefined') navigator.vibrate?.(ms);
	}
	function releaseAll() {
		for (const b of Object.keys(held) as Button[]) {
			if (held[b]) {
				held[b] = false;
				press(b, false);
			}
		}
	}
	function hold(b: Button) {
		return (el: HTMLElement) => {
			let pid: number | null = null;
			const down = (e: PointerEvent) => {
				e.preventDefault();
				if (pid !== null) return;
				pid = e.pointerId;
				el.setPointerCapture(e.pointerId);
				held[b] = true;
				vibrate(8);
				press(b, true);
			};
			const up = (e: PointerEvent) => {
				if (e.pointerId !== pid) return;
				pid = null;
				if (!held[b]) return;
				held[b] = false;
				press(b, false);
			};
			el.addEventListener('pointerdown', down);
			el.addEventListener('pointerup', up);
			el.addEventListener('pointercancel', up);
			el.addEventListener('lostpointercapture', up);
			return () => {
				if (pid !== null && held[b]) {
					held[b] = false;
					press(b, false);
				}
				el.removeEventListener('pointerdown', down);
				el.removeEventListener('pointerup', up);
				el.removeEventListener('pointercancel', up);
				el.removeEventListener('lostpointercapture', up);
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
				vibrate(6);
				press(active, true);
			}
		};
		const dirAt = (e: PointerEvent): typeof active => {
			const r = el.getBoundingClientRect();
			const dx = e.clientX - (r.left + r.width / 2);
			const dy = e.clientY - (r.top + r.height / 2);
			if (Math.hypot(dx, dy) < r.width * 0.12) return null;
			const ax = Math.abs(dx),
				ay = Math.abs(dy);
			// Hysteresis near 45°: require the new axis to exceed the current one by 18% before switching.
			if (active === 'left' || active === 'right') {
				if (ay > ax * 1.18) return dy < 0 ? 'up' : 'down';
				return dx < 0 ? 'left' : 'right';
			}
			if (active === 'up' || active === 'down') {
				if (ax > ay * 1.18) return dx < 0 ? 'left' : 'right';
				return dy < 0 ? 'up' : 'down';
			}
			return ax > ay ? (dx < 0 ? 'left' : 'right') : dy < 0 ? 'up' : 'down';
		};
		const down = (e: PointerEvent) => {
			e.preventDefault();
			if (pid !== null) return;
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
		el.addEventListener('lostpointercapture', up);
		return () => {
			setDir(null);
			el.removeEventListener('pointerdown', down);
			el.removeEventListener('pointermove', move);
			el.removeEventListener('pointerup', up);
			el.removeEventListener('pointercancel', up);
			el.removeEventListener('lostpointercapture', up);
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
	// On a phone, Sound, Cable Club, Restart, and Fullscreen (when supported) live in the layout's menu.
	const canFullscreen = typeof document !== 'undefined' && !!document.fullscreenEnabled;
	$effect(() => {
		handheld.play = {
			muted: prefs.muted,
			toggleMute,
			fullscreen: toggleFullscreen,
			canFullscreen,
			openLink: () => (linkOpen = true),
			reset: resetGameboy,
			canReset: () => !resetting && status === 'playing'
		};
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
			<span class="loc-name" data-side={heldHere?.side ?? undefined}>{locationLabel}</span>
			{#if heldHere}<span class="loc-held" data-side={heldHere.side ?? undefined}>{heldHere.text}</span>{/if}
			{#if live.here && live.here.pibs.length > 0}<span class="muted">· {live.here.pibs.length} nearby</span>{/if}
			{#if badge}<span class="live-dot" role="status"><i></i>{badge}</span>{/if}
			<span class="grow"></span>
			{#if today}
				<span class="today-turf">Turf today <b class="num">{Math.round(today.used)}</b>/{today.cap}</span>
				<span class="today-track" role="img" aria-label="{Math.round(today.used)} of {today.cap} turf points today"><span style:width="{Math.min(100, (today.used / today.cap) * 100)}%"></span></span>
			{/if}
		</header>

		<div class="monitor-card">
			<!-- Stacking inside .screen bottom up: canvas, the ground (turf borders, prints, stains, note glows), ghosts, chat bubbles,
			     the box, the composer, fast badge, gifts waiting, overlay, today. Keep it. -->
			<div class="screen" class:dying bind:this={screenEl}>
				<canvas bind:this={canvas} width={W} height={H}></canvas>
				<Borders />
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
					<GroundBox bind:this={box} bind:focused={boxFocus} resting={replaying()}>
						{#each notesHere as n (n.id)}<NoteEntry note={n} {admin} />{/each}
						{#each stainsHere as s (s.id)}<StainEntry stain={s} {admin} />{/each}
					</GroundBox>
				{/if}
				{#if composing}<Composer bind:this={composer} keys={codeToButton(prefs.keymap)} onclose={() => (composing = false)} onleft={noteLeft} />{/if}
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
					title={inInvasionBattle ? '2× PvP speed' : 'Fast forward 4× (Space)'}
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

			<!-- Phones (portrait): PPPPv2-style slim toolbar right under the GBA screen (no bulky bottom row). -->
			<div class="mob-bar">
				<span class="mob-live" class:live={status === 'playing'} role="status"><i></i>{badge ?? 'LIVE'}</span>
				<button
					type="button"
					class="mb-pill"
					class:on={fast || inInvasionBattle}
					class:blurred={inInvasionBattle}
					disabled={inInvasionBattle}
					aria-pressed={fast}
					aria-label={inInvasionBattle ? '2× PvP speed' : 'Fast forward 4×'}
					onclick={() => setFast(!fast)}
				>{@render icon(icons.fast, 14)}<span>Fast</span></button>
				<button
					type="button"
					class="mb-pill"
					disabled={resetting || status !== 'playing'}
					aria-label="Restart Game Boy"
					onclick={resetGameboy}
				>{@render icon(icons.restart, 14)}<span>Reset</span></button>
				<span class="grow"></span>
				<button type="button" class="mb-ico" aria-label="Cable Club" onclick={() => (linkOpen = true)}>
					{@render icon(icons.link, 16)}
				</button>
				<button type="button" class="mb-ico" aria-label="Chat{chatUnread ? `, ${chatUnread} unread` : ''}" onclick={openChat}>
					{@render icon(icons.chat, 16)}{#if chatUnread}<b class="mb-dot">{countBadge(chatUnread)}</b>{/if}
				</button>
				<button type="button" class="mb-ico" class:on={!prefs.muted} aria-pressed={!prefs.muted} aria-label="Sound" onclick={toggleMute}>
					{@render icon(prefs.muted ? icons.soundOff : icons.sound, 16)}
				</button>
			</div>

			<!-- Phones (portrait): one slim row for where you are, team crest, and today's turf + inline pulse. -->
			<div class="info-row">
				<span class="loc-pin">{@render icon(icons.pin, 15)}</span>
				<b class="info-place" data-side={heldHere?.side ?? undefined}>{locationLabel}</b>
				{#if heldHere?.side}<span class="emb held-emb" data-side={heldHere.side} role="img" aria-label={heldHere.text}></span>{:else if heldHere}<span class="loc-held">{heldHere.text}</span>{/if}
				<span class="grow"></span>
				{#if live.here && live.here.pibs.length > 0}
					<span class="faces" aria-hidden="true">
						{#each live.here.pibs.slice(0, 3) as g (g.pib)}<span class="face" data-side={g.side} style:color={inkOf(g)}>{initials(g.handle)}</span>{/each}
					</span>
				{/if}
				{#if today}
					<span class="info-dim turf-today" class:pulsing={!!turfPulse}>
						{#if turfPulse}{#key turfPulse.key}<span class="turf-pulse num" onanimationend={() => (turfPulse = null)}>{turfPulse.delta}</span>{/key}{/if}
						Turf <b class="num">{Math.round(today.used)}/{today.cap}</b>
					</span>
				{/if}
			</div>

			<!-- Phones in portrait: the band between the info row and the pad. Party, Nuzlocke/Here, the newest chat
			     line; a row that does not fit wraps out of sight, the last first (CSS, nothing measured). -->
			<div class="strip">
				<BattleFoe mode="chip" />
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
							{@const tier = mon.egg ? '' : species[mon.dex - 1]?.tier}
							<li class={tier ? `tier-card tier-${tier}` : ''}>
								{#if mon.egg}<span class="egg" role="img" aria-label="Egg"></span>
								{:else}
									{#if tier === 'S+' || tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
									{#if tier}<span class="tier-tag tier-{tier}" title="{tier} tier">{tier}</span>{/if}
									{#key names[mon.dex - 1]}<img src={brain.dexSprite(mon.dex)} alt={names[mon.dex - 1] || `No. ${mon.dex}`} width="40" height="40" />{/key}
									<small class="num">Lv {mon.level}</small>
									<span class="hp" role="img" aria-label="HP {pct}%"><span class={hpClass(mon.hp, mon.maxHp)} style:width="{pct}%"></span></span>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
				{#if nuzText && !live.foe}
					<a class="s-row s-nuz" href="/nuzlocke">
						<span class="nuz-badge">Nuzlocke</span>
						<span class="s-text nuz-line" data-kind={nuz?.kind}>{nuzText}</span>
					</a>
				{/if}
				{#if hereZone && !live.foe}
					{@const chip = holderChip(hereZone)}
					{@const pct = Math.round(hereZone.share * 100)}
					{@const v = verdict(hereZone)}
					<a class="s-row" href="/turf/{hereZone.id}">
						{#if chip.side}<span class="emb row-emb" data-side={chip.side} role="img" aria-label={chip.text}></span>{:else}<span class="holder-mark" class:contested={chip.text === 'Contested'} role="img" aria-label={chip.text}></span>{/if}
						<b class="s-text">{v.short}</b>
						{#if hereZone.weight > 1}<span class="weight" data-side={chip.side} title="Counts as {hereZone.weight} zones in the map share">×{hereZone.weight}</span>{/if}
						{#if hereZone.magma + hereZone.aqua > 0}<span class="num s-pct"><span class="ink" data-side="magma">{pct}%</span> · <span class="ink" data-side="aqua">{100 - pct}%</span></span>{/if}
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
			<Party party={progress?.party ?? []} {species} empty={progress ? 'No Pokémon yet.' : 'Waiting for your game…'} />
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
				<span class="pad-brand" aria-hidden="true">Pibtendo</span>
				<button class:held={held.r} {@attach hold('r')}>R</button>
			</div>
			<div class="dpad" {@attach dpadTouch}>
				<button class="up" class:held={held.up} aria-label="Up">
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M18 15l-6-6-6 6" /></svg>
				</button>
				<button class="left" class:held={held.left} aria-label="Left">
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 18l-6-6 6-6" /></svg>
				</button>
				<button class="right" class:held={held.right} aria-label="Right">
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 18l6-6-6-6" /></svg>
				</button>
				<button class="down" class:held={held.down} aria-label="Down">
					<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 9l6 6 6-6" /></svg>
				</button>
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
		<!-- A battle: the foe card in the Here card's place, a Rookie's advice under it. -->
		{#if live.foe}<BattleFoe mode="card" />{/if}
		<BattleAdvice />
		<WhatNow />
		{#if !live.foe}<HereCard {turf} {standing} {run} {share} nuz={nuzText} nuzKind={nuz?.kind} {now} />{/if}
		<RunCard {run} row={myRow} {card} {progress} />
	</section>

	<!-- Column 3: Tabbed Multiplayer Dock (Scoreboard | Activity | Chat) -->
	<aside class="dock-col card" aria-label="Scoreboard, activity and chat">
		<div class="dock-tabs" role="tablist">
			<button type="button" role="tab" aria-selected={dockTab === 'scores'} onclick={() => setDockTab('scores')}>
				Scoreboard
			</button>
			<button type="button" role="tab" aria-selected={dockTab === 'activity'} onclick={() => setDockTab('activity')}>
				Activity{#if live.unread > 0}<span class="tab-badge">{live.unread > 99 ? '99+' : live.unread}</span>{/if}
			</button>
			<button
				type="button"
				role="tab"
				aria-selected={dockTab === 'chat'}
				onclick={() => setDockTab('chat')}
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
						<TierGem grade={row.grade} size={20} />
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
	<dialog class="chat-sheet hp-dialog" bind:this={chatSheet} aria-label="Chat" onclose={() => (sheetOpen = false)} onclick={(e) => e.target === chatSheet && chatSheet.close()}>
		<button type="button" class="sheet-x" aria-label="Close chat" onclick={() => chatSheet?.close()}>{@render icon(icons.close)}</button>
		{#if sheetOpen}<Chat at={chatLink} />{/if}
	</dialog>
	<BattleFoe mode="window" /><!-- phones: the chip's card, outside the strip (it clips) -->
</main>

{#if replayTo && myRow && run && !tier.climb}
	<TierUp from={ladder[rankOf(replayTo.grade) - 1].grade} to={replayTo.grade} score={replayTo.grade === myRow.grade ? myRow.score : replayTo.at} side={run.side} onclose={endReplay} />
{/if}
{#if tier.climb && myRow && run}
	<TierUp from={tier.climb.from} to={tier.climb.to} chain={tier.climb.chain} score={myRow.score} side={run.side} onclose={closeClimb} />
{/if}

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
		overflow-y: auto;
	}
	.loc-bar,
	.monitor-card,
	.keybar,
	.party-card {
		flex-shrink: 0;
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
	/* The holder's colour on the name and its mark, as the zone sign in the game. */
	.loc-name[data-side],
	.info-place[data-side],
	.loc-held[data-side] {
		color: var(--accent-tint);
	}
	.loc-held {
		flex-shrink: 0;
		font-size: 0.78rem;
		font-weight: 600;
		white-space: nowrap;
		color: var(--muted);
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
		position: relative;
		container-type: inline-size; /* the box and the composer size their text from it (cqw) */
		width: min(calc(100cqi - var(--w)), calc((100dvh - var(--h)) * 1.5));
		max-width: 100%;
		min-width: 240px;
		touch-action: none;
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
		min-width: 4.75rem; /* fixed so every row's tier gem lines up */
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

	/* Mobile handheld controller deck, PPPPv2-inspired tactile shell in the Pib's chosen shell colour & plastic. */
	.pad {
		display: none;
		width: calc(100% - 16px);
		max-width: 26rem;
		box-sizing: border-box;
		padding: 0 14px 14px;
		gap: 10px 8px;
		grid-template: 'sh sh' auto 'dpad ab' auto 'menu menu' auto / 1fr 1fr;
		border-radius: 20px 20px 32px 32px;
		background:
			radial-gradient(ellipse 90% 45% at 50% 0%, rgb(255 255 255 / 0.14), transparent 70%),
			var(--shell-body, var(--accent));
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.22),
			inset 0 -6px 0 var(--shell-shade, var(--accent-shade)),
			0 12px 28px -12px rgb(0 0 0 / 0.7);
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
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
		transition: transform 55ms ease, filter 55ms ease, background 55ms ease, box-shadow 55ms ease;
	}
	.pad button.held {
		transform: translateY(2px) scale(0.95);
		filter: brightness(1.16);
	}
	.shoulders {
		grid-area: sh;
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin: 0 -14px;
	}
	.pad-brand {
		padding: 2px 10px;
		border-radius: 999px;
		border: 1px solid rgb(0 0 0 / 0.22);
		background: rgb(0 0 0 / 0.12);
		color: rgb(255 255 255 / 0.62);
		font-family: var(--font-display);
		font-size: 10px;
		font-weight: 800;
		font-style: italic;
		letter-spacing: 0.04em;
	}
	.shoulders button {
		width: 98px;
		min-height: 40px;
		background: rgb(0 0 0 / 0.28);
		color: rgb(255 255 255 / 0.9);
		font-family: var(--font-display);
		font-size: 13px;
		font-weight: 800;
		letter-spacing: 0.04em;
		border-radius: 20px 0 14px 0;
		box-shadow: inset 0 -2px 0 rgb(0 0 0 / 0.25);
	}
	.shoulders button:last-child {
		border-radius: 0 20px 0 14px;
	}
	.shoulders button.held {
		background: rgb(0 0 0 / 0.45);
		box-shadow: inset 0 2px 4px rgb(0 0 0 / 0.4);
	}
	.dpad {
		position: relative;
		grid-area: dpad;
		align-self: center;
		justify-self: center;
		display: grid;
		grid-template: '. up .' 'left mid right' '. down .' / 48px 48px 48px;
		grid-auto-rows: 48px;
		touch-action: none;
		padding: 6px;
		border-radius: 50%;
		background: rgb(0 0 0 / 0.12);
		box-shadow: inset 0 2px 6px rgb(0 0 0 / 0.22);
	}
	.dpad::before {
		content: '';
		grid-area: mid;
		background: #2b1d19;
		box-shadow: inset 0 0 10px rgb(0 0 0 / 0.45);
	}
	.dpad button {
		background: #2b1d19;
		color: rgb(255 255 255 / 0.85);
		display: grid;
		place-items: center;
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.12),
			0 3px 0 rgb(0 0 0 / 0.35);
	}
	.dpad button.held {
		color: #fff;
		background: #1a110e;
		box-shadow: inset 0 2px 6px rgb(0 0 0 / 0.6);
	}
	.dpad .up {
		grid-area: up;
		border-radius: 10px 10px 0 0;
	}
	.dpad .left {
		grid-area: left;
		border-radius: 10px 0 0 10px;
	}
	.dpad .right {
		grid-area: right;
		border-radius: 0 10px 10px 0;
	}
	.dpad .down {
		grid-area: down;
		border-radius: 0 0 10px 10px;
	}
	.ab {
		grid-area: ab;
		display: flex;
		gap: 14px;
		align-items: center;
		justify-content: center;
		transform: rotate(-18deg);
	}
	.ab button {
		width: 64px;
		height: 64px;
		border-radius: 50%;
		background: linear-gradient(180deg, #ffe066 0%, #f0b829 100%);
		color: #1c1506;
		font-family: var(--font-pixel);
		font-size: 18px;
		font-weight: 700;
		box-shadow:
			0 0 0 4px rgb(0 0 0 / 0.16),
			0 4px 0 rgb(0 0 0 / 0.35),
			inset 0 2px 1px rgb(255 255 255 / 0.45);
	}
	.ab button.held {
		box-shadow:
			0 0 0 4px rgb(0 0 0 / 0.22),
			0 1px 0 rgb(0 0 0 / 0.35),
			inset 0 3px 6px rgb(0 0 0 / 0.35);
	}
	.ab .b {
		margin-top: 2.2rem;
	}
	.menu {
		grid-area: menu;
		display: flex;
		justify-content: center;
		gap: 18px;
	}
	.menu button {
		min-height: 36px;
		padding: 0 18px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.28);
		color: rgb(255 255 255 / 0.88);
		font-size: 11px;
		font-weight: 700;
		letter-spacing: 0.06em;
		box-shadow: inset 0 1px 2px rgb(0 0 0 / 0.3);
	}
	.menu button.held {
		background: rgb(0 0 0 / 0.46);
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
	/* The phone handheld (UX pass chunk 2; HANDHELD in handheld.svelte.ts; canvas SlatePlayPhone): one
	   screen, the layout gives /play the rest of 100dvh under its slim top bar. The monitor card is a
	   size container: the game takes what the info row and the pad leave, nothing measured in JS. */
	.mob-bar,
	.info-row,
	.strip,
	.extras,
	.chat-sheet {
		display: none;
	}
	@media (pointer: coarse) and (max-width: 1024px), (pointer: coarse) and (max-height: 500px) {
		.keybar {
			display: none;
		}
		.pad {
			display: grid;
		}
		.play {
			--info: 74px;
			flex: 1;
			min-height: 0;
			height: auto;
			display: flex;
			padding: 0 0 max(8px, env(safe-area-inset-bottom));
			overscroll-behavior: none;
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
			gap: 8px;
		}
		.monitor-card {
			flex: 1;
			min-height: 0;
			container-type: size;
			padding: 0;
			gap: 0;
			background: none;
			border: 0;
			box-shadow: none;
		}
		.screen {
			min-width: 0;
			width: min(100cqw, (100cqh - var(--info)) * 1.5);
		}
		.screen canvas {
			border-radius: 0;
		}
		.mob-bar {
			width: 100%;
			height: 40px;
			flex-shrink: 0;
			box-sizing: border-box;
			padding: 0 10px;
			display: flex;
			align-items: center;
			gap: 6px;
			background: var(--rail);
			border-bottom: 1px solid var(--border);
		}
		.mob-live {
			display: inline-flex;
			align-items: center;
			gap: 5px;
			font-size: 0.7rem;
			font-weight: 700;
			letter-spacing: 0.06em;
			color: var(--muted);
			margin-right: 2px;
		}
		.mob-live i {
			width: 7px;
			height: 7px;
			border-radius: 50%;
			background: #e5a93b;
		}
		.mob-live.live i {
			background: var(--alert);
			box-shadow: 0 0 6px var(--alert);
		}
		.mb-pill {
			min-height: 30px;
			padding: 0 9px;
			border-radius: 7px;
			background: var(--panel);
			border: 1px solid var(--border);
			color: var(--text-2);
			font-size: 0.75rem;
			font-weight: 700;
			gap: 4px;
		}
		.mb-pill.on {
			background: var(--text);
			color: var(--bg);
			border-color: transparent;
		}
		.mb-pill.blurred {
			filter: blur(2px);
			opacity: 0.45;
			pointer-events: none;
		}
		.mb-ico {
			position: relative;
			width: 36px;
			min-height: 34px;
			padding: 0;
			border: 0;
			border-radius: 8px;
			background: transparent;
			color: var(--text-2);
		}
		.mb-ico.on {
			color: var(--accent-tint);
		}
		.mb-dot {
			position: absolute;
			top: 2px;
			right: 1px;
			min-width: 16px;
			height: 16px;
			padding: 0 4px;
			border-radius: 999px;
			background: var(--accent);
			color: var(--accent-ink);
			font-size: 10px;
			line-height: 16px;
			text-align: center;
		}
		.info-row {
			width: 100%;
			height: 34px;
			flex-shrink: 0;
			box-sizing: border-box;
			padding: 0 12px;
			display: flex;
			align-items: center;
			gap: 6px;
			font-size: 0.8rem;
			border-bottom: 1px solid var(--rule);
			white-space: nowrap;
		}
		.held-emb {
			--s: 18px;
		}
		.row-emb {
			--s: 18px;
		}
		.turf-today {
			position: relative;
			display: inline-flex;
			align-items: center;
			gap: 5px;
			transition: color 180ms ease;
		}
		.turf-today.pulsing {
			color: var(--accent-tint);
		}
		.turf-pulse {
			display: inline-block;
			padding: 1px 6px;
			border-radius: 999px;
			background: var(--accent);
			color: var(--accent-ink);
			font-size: 0.72rem;
			font-weight: 800;
			animation: turf-pop 2.2s cubic-bezier(0.22, 1, 0.36, 1) forwards;
		}
		@keyframes turf-pop {
			0% {
				opacity: 0;
				transform: translateY(6px) scale(0.8);
			}
			15% {
				opacity: 1;
				transform: translateY(0) scale(1.06);
			}
			80% {
				opacity: 1;
				transform: translateY(0) scale(1);
			}
			100% {
				opacity: 0;
				transform: translateY(-6px) scale(0.95);
			}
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
			box-sizing: border-box;
			padding: 4px 10px 0;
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
			padding-top: 7px;
		}
		.s-party li {
			display: flex;
			flex-direction: column;
			align-items: center;
			gap: 1px;
			padding: 7px 4px 4px;
			border-radius: 9px;
			--frame-bg: var(--sunk);
			background: var(--sunk);
			border: 1px solid var(--border);
			font-size: 0.68rem;
			color: var(--text-2);
		}
		/* The tier letter sits on the slot's top edge, centred, above the sprite (the list leaves it room). */
		.s-party .tier-tag {
			top: -7px;
			right: auto;
			left: 50%;
			translate: -50% 0;
			min-width: 14px;
			height: 14px;
			padding: 0 3px;
			border-radius: 4px;
			font-size: 8px;
		}
		.s-verdict {
			flex: none;
			font-size: 0.78rem;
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
			min-height: 38px;
			box-sizing: border-box;
			padding: 0 12px;
			display: flex;
			align-items: center;
			gap: 8px;
			border-radius: 9px;
			background: var(--panel);
			border: 1px solid var(--border);
			color: var(--text);
			font: inherit;
			font-size: 0.8rem;
			text-align: left;
			text-decoration: none;
			white-space: nowrap;
		}
		.s-nuz {
			min-height: 34px;
			background: var(--sunk);
		}
		.nuz-badge {
			flex: none;
			padding: 1px 6px;
			border-radius: 5px;
			background: var(--panel);
			border: 1px solid var(--border);
			font-family: var(--font-label);
			font-size: 0.65rem;
			color: var(--muted);
			text-transform: uppercase;
		}
		.s-pct {
			flex: none;
			font-size: 0.78rem;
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
			gap: 10px 8px;
			padding-bottom: 12px;
		}
		/* The pad's own touch-action and user-select do not reach its buttons once it dissolves (landscape). */
		.pad button {
			touch-action: none;
			user-select: none;
			-webkit-user-select: none;
			-webkit-touch-callout: none;
			-webkit-tap-highlight-color: transparent;
		}
		/* Portrait uses .mob-bar directly under the GBA screen; .extras is landscape-only. */
		.extras {
			display: none;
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
			border-width: 1px 0 0; /* the host panel's frame (hp-dialog), as a bottom sheet */
			border-radius: 16px 16px 0 0;
			animation: rise var(--in);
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
			width: 40px;
			height: 40px;
			min-height: 40px;
			padding: 0;
			display: grid;
			place-items: center;
			border: 1px solid var(--border-strong);
			border-radius: 999px;
			background: var(--sunk);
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

	/* Landscape (canvas SlatePlayLand): the d-pad column, the game (100% height, no strip below!),
	   the A/B column; the pad and its rows dissolve into one grid; columns clear notch & home bar. */
	@media (pointer: coarse) and (max-height: 500px) {
		.play {
			--info: 0px;
			padding: 4px max(8px, env(safe-area-inset-right)) max(4px, env(safe-area-inset-bottom)) max(8px, env(safe-area-inset-left));
		}
		.stage-col {
			display: grid;
			grid-template: 'tl game tr' auto 'l game r' auto 'dpad game ab' minmax(0, 1fr) 'sel game st' auto / 9.25rem minmax(0, 1fr) 9.25rem;
			gap: 6px 10px;
			align-items: center;
		}
		.monitor-card {
			grid-area: game;
			align-self: stretch;
			justify-content: center;
		}
		.screen {
			width: min(100cqw, 100cqh * 1.5);
		}
		.mob-bar,
		.info-row,
		.strip,
		.pad-brand {
			display: none;
		}
		.pad,
		.shoulders,
		.menu,
		.extras {
			display: contents;
		}
		.shoulders button {
			width: auto;
			border-radius: 12px;
		}
		.shoulders button:last-child {
			border-radius: 12px;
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
			grid-template-columns: 44px 44px 44px;
			grid-auto-rows: 44px;
		}
		.pad .dpad button {
			min-width: 44px;
			min-height: 44px;
		}
		.ab {
			grid-area: ab;
			justify-self: center;
			gap: 10px;
			transform: rotate(-14deg);
		}
		.ab button {
			width: 56px;
			height: 56px;
		}
		.ab .b {
			margin-top: 1.35rem;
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
