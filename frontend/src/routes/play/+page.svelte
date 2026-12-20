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
	import { codeToButton, formatKeyCode, keysOnStart, loadPrefs, resolveShell, savePrefs, SHELLS, type Plastic, type Prefs, type ShellGroup, type ShellId } from '#lib/prefs.ts';
	import ShellDecals from '#lib/ShellDecals.svelte';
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
	import MoveLearning from '#lib/MoveLearning.svelte';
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
	import LinkCard from '#lib/LinkCard.svelte';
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
	// Yellow SP LED: blinks briefly on every ping / packet exchanged with the brain.
	let brainPing = $state(false);
	let pingTimer: ReturnType<typeof setTimeout> | undefined;
	function pulseBrain() {
		brainPing = true;
		clearTimeout(pingTimer);
		pingTimer = setTimeout(() => (brainPing = false), 140);
	}
	$effect(() => {
		if (live.brainTick) untrack(pulseBrain);
	});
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
	let shellPicker = $state(false);
	let shellTab = $state<ShellGroup>('classic');
	function toggleShellPicker() {
		if (!shellPicker) {
			const cur = SHELLS.find((s) => s.id === prefs.shell);
			if (cur) shellTab = cur.group;
		}
		shellPicker = !shellPicker;
	}
	function setShell(shell: ShellId) {
		prefs = { ...prefs, shell };
		savePrefs(prefs);
	}
	function setPlastic(plastic: Plastic) {
		prefs = { ...prefs, plastic };
		savePrefs(prefs);
	}
	const SHELL_GROUPS: { id: ShellGroup; label: string }[] = [
		{ id: 'classic', label: 'Classic' },
		{ id: 'pokemon', label: 'Pokémon' },
		{ id: 'special', label: 'Special' }
	];
	const visibleShells = $derived(SHELLS.filter((s) => s.group === shellTab));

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
	let linkOpen = $state(false);
	// The lobby as LinkPanel last read it: the Cable Club button shows rooms waiting, your room, or the live link.
	let link = $state<brain.LinkState>({ rooms: [] });
	let linkPanel: LinkPanel | undefined = $state();
	const linkedWith = $derived(
		link.session?.members.filter((m) => m.pib !== mePib).map((m) => m.handle || `Pib #${m.pib}`).join(', ') ?? ''
	);
	async function unplug() {
		try {
			await brain.unplugLink();
			toast('Cable unplugged');
		} catch (e) {
			toast(e instanceof Error ? e.message : 'Could not unplug');
		}
		await linkPanel?.refresh();
	}
	// /play?link=<pib>&name=<name> (a trainer card's "Invite to the Cable Club"): the Cable Club opens on them.
	$effect(() => {
		const pib = Number(page.url.searchParams.get('link'));
		if (!linkPanel || !pib) return;
		untrack(() => linkPanel?.offer({ pib, handle: page.url.searchParams.get('name') || 'them' }));
		goto('/play', { replace: true });
	});
	const roomsOpen = $derived(link.rooms.filter((r) => r.members.length < r.maxPlayers).length);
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

	const loadToday = () =>
		fetchToday().then((t) => {
			today = t;
			pulseBrain();
		}, () => {});
	const loadNames = () => brain.dex().then((d) => (species = d.species), () => {});
	// A species the Pokédex hides until a report shows it held (a gift just landed) asks again each poll.
	// ponytail: the whole list every 30 s while one stays unnamed; a per-species name call if that weighs.
	const loadProgress = () =>
		brain.progress().then((p) => {
			progress = p;
			pulseBrain();
			if (names.length && p?.party.some((m) => !m.egg && !names[m.dex - 1])) loadNames();
		}, () => {});
	const party = $derived(live.party ?? progress?.party ?? []);
	$effect(() => {
		if (names.length && party.some((m) => !m.egg && !names[m.dex - 1])) untrack(loadNames);
	});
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
		if (ws?.readyState === WebSocket.OPEN) {
			ws.send(JSON.stringify({ b, d: down }));
			pulseBrain();
		}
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
		// Linked: everyone is off to the Cable Club, and a partner on your tile is no target.
		if (!you?.ow || !you.free || !run || link.session) return null;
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
		// A teammate's tag opens the Cable Club on them: you invade rivals, you link with friends.
		if (run && g.side === run.side) return linkPanel?.offer({ pib: g.pib, handle: g.handle });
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
				pulseBrain();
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
			clearTimeout(pingTimer);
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
	// On a phone, Sound, Cable Club, and Restart live in the layout's menu.
	$effect(() => {
		handheld.play = {
			muted: prefs.muted,
			toggleMute,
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
	<section
		class="stage-col"
		class:shell-clear={shellStyle.clear}
		class:shell-dual={!!shellStyle.body2}
		style:--shell-body={shellStyle.body}
		style:--shell-body2={shellStyle.body2}
		style:--shell-shade={shellStyle.shade}
		style:--shell-btn-top={shellStyle.btnTop}
		style:--shell-btn-face={shellStyle.btnFace}
		style:--shell-ab-top={shellStyle.abTop}
		style:--shell-ab-face={shellStyle.abFace}
		aria-label="Game"
	>
		<!-- Landscape Atomic Clear only: dedicated AGB-001 left/right wing PCB internals (never stretched). -->
		<svg class="gba-mold" viewBox="0 0 840 390" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
			<!-- Left & right internal PCB wing boards -->
			<rect x="14" y="44" width="156" height="314" rx="22" fill="currentColor" opacity="0.16" />
			<rect x="670" y="44" width="156" height="314" rx="22" fill="currentColor" opacity="0.16" />
			<!-- Circular translucent screw bosses at the 4 outer corners -->
			<g fill="none" stroke="currentColor" stroke-width="2" opacity="0.52">
				<circle cx="34" cy="64" r="6" /><circle cx="34" cy="64" r="2" fill="currentColor" />
				<circle cx="806" cy="64" r="6" /><circle cx="806" cy="64" r="2" fill="currentColor" />
				<circle cx="34" cy="336" r="6" /><circle cx="34" cy="336" r="2" fill="currentColor" />
				<circle cx="806" cy="336" r="6" /><circle cx="806" cy="336" r="2" fill="currentColor" />
			</g>
			<!-- Internal chips, button contact pads & dark circular speaker cone on lower-right wing -->
			<rect x="38" y="256" width="54" height="32" rx="4" fill="currentColor" opacity="0.24" />
			<rect x="748" y="84" width="46" height="28" rx="4" fill="currentColor" opacity="0.22" />
			<circle cx="752" cy="264" r="28" fill="currentColor" opacity="0.44" />
			<circle cx="752" cy="264" r="18" fill="none" stroke="currentColor" stroke-width="2" opacity="0.3" />
			<!-- Subtle internal PCB traces & via dots on both wings -->
			<g fill="none" stroke="currentColor" stroke-width="1.2" opacity="0.26">
				<path d="M24 106 H66 L80 120 M24 236 H74 L92 254 M92 288 V324 M102 288 V324" />
				<path d="M816 126 H764 L748 142 M816 218 H768 M710 288 H740 M724 300 V332" />
			</g>
			<g fill="currentColor" opacity="0.36">
				<circle cx="118" cy="274" r="2.2" /><circle cx="128" cy="274" r="2.2" /><circle cx="138" cy="274" r="2.2" />
				<circle cx="702" cy="112" r="2.2" /><circle cx="712" cy="112" r="2.2" /><circle cx="722" cy="112" r="2.2" />
			</g>
		</svg>
		{#if shellStyle.sticker}<ShellDecals sticker={shellStyle.sticker} mode="gba" clear={shellStyle.clear} />{/if}
		<!-- Landscape GBA right-shoulder LEDs (above A/B next to the screen bezel): green = Live, yellow = Brain ping -->
		<span class="gba-leds" aria-hidden="true">
			<span class="gba-led-lbl">POWER</span>
			<i class="led-live" class:on={status === 'playing' && !badge}></i>
			<i class="led-ping" class:on={brainPing}></i>
		</span>
		<!-- Landscape GBA right-wing 5 diagonal speaker slits below B/A -->
		<span class="gba-speaker" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i></span>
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
				<span class="today-turf">Turf today <b class="num">{Math.round(today.used)}</b></span>
			{/if}
		</header>

		<div class="monitor-card" class:composing>
			<!-- Landscape-only slim HUD bar integrated into the top of the dark GBA lens bezel: dynamic encounter/nuzlocke left, live party right -->
			<div class="land-hud">
				<span class="lh-mid">
					{#if live.learn}
						<MoveLearning mode="chip" />
					{:else if live.foe}
						<BattleFoe mode="chip" />
					{:else if link.session}
						<button type="button" class="lh-nuz link-chip" onclick={() => (linkOpen = true)}><span class="nuz-badge">Linked</span><span class="s-text">{linkedWith}</span></button>
					{:else if nuzText}
						<a class="lh-nuz" href="/nuzlocke"><span class="nuz-badge">Nuzlocke</span><span class="s-text" data-kind={nuz?.kind}>{nuzText}</span></a>
					{:else if hereZone}
						{@const chip = holderChip(hereZone)}
						{@const v = verdict(hereZone)}
						<a class="lh-nuz" href="/turf/{hereZone.id}">
							{#if chip.side}<span class="emb lh-emb" data-side={chip.side} role="img" aria-label={chip.text}></span>{/if}
							<span class="s-text">{v.short}</span>
						</a>
					{/if}
				</span>
				{#if party.length}
					<ul class="land-party" aria-label="Party">
						{#each party as mon, i (i)}
							{@const pct = mon.maxHp ? Math.round((mon.hp / mon.maxHp) * 100) : 0}
							<li title="{mon.egg ? 'Egg' : `${names[mon.dex - 1] || `No. ${mon.dex}`} Lv ${mon.level} (${pct}% HP)`}">
								{#if mon.egg}<span class="egg" aria-hidden="true"></span>
								{:else}
									{#key names[mon.dex - 1]}<img src={brain.dexSprite(mon.dex)} alt={names[mon.dex - 1] || `No. ${mon.dex}`} width="20" height="20" />{/key}
									<span class="lp-hp"><span class={hpClass(mon.hp, mon.maxHp)} style:width="{pct}%"></span></span>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</div>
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
				{#if inInvasionBattle}<span class="fast" aria-label="2× PvP speed">▶▶ 2× PvP</span>{/if}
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
			<div class="land-foot">
				<span class="lh-loc">
					<span class="loc-pin">{@render icon(icons.pin, 12)}</span>
					<b class="info-place" data-side={heldHere?.side ?? undefined}>{locationLabel}</b>
					{#if heldHere?.side}<span class="emb lh-emb" data-side={heldHere.side} role="img" aria-label={heldHere.text}></span>{/if}
				</span>
				<span class="gba-lens-logo" aria-hidden="true">
					<svg viewBox="0 0 218 18" height="13" fill="none" xmlns="http://www.w3.org/2000/svg">
						<defs>
							<linearGradient id="gba-foil" x1="0" y1="0" x2="0" y2="1">
								<stop offset="0%" stop-color="#f3f6fb" />
								<stop offset="48%" stop-color="#aeb7c4" />
								<stop offset="100%" stop-color="#d8dfe9" />
							</linearGradient>
						</defs>
						<text x="100" y="14.4" text-anchor="end" class="gba-word">PIBTENDO</text>
						<g stroke="url(#gba-foil)" stroke-width="1.75" stroke-linecap="butt" stroke-linejoin="round">
							<!-- A -->
							<path d="M107 14.3 L113.5 6.4 L120 14.3 M109.8 11.7 H117.2" />
							<!-- D -->
							<path d="M124 6.5 H131.2 C134.8 6.5 136 8 136 10.4 C136 12.8 134.8 14.3 131.2 14.3 H124 Z" />
							<!-- V -->
							<path d="M139.2 6.3 L145.4 14.2 L151.6 6.3" />
							<!-- A -->
							<path d="M153.8 14.3 L160.3 6.4 L166.8 14.3 M156.6 11.7 H164" />
							<!-- N -->
							<path d="M170.8 14.5 V6.6 L181.6 14.1 V6.2" />
							<!-- C -->
							<path d="M196.4 6.5 H189.6 C186.6 6.5 185.8 8 185.8 10.4 C185.8 12.8 186.6 14.3 189.6 14.3 H196.4" />
							<!-- E -->
							<path d="M210.4 6.5 H200.6 V14.3 H210.4 M200.6 10.4 H208.6" />
						</g>
					</svg>
				</span>
				{#if today}
					<span class="lh-turf turf-today" class:pulsing={!!turfPulse}>
						{#if turfPulse}{#key turfPulse.key}<span class="turf-pulse num" onanimationend={() => (turfPulse = null)}>{turfPulse.delta}</span>{/key}{/if}
						<b class="num">{Math.round(today.used)}</b>
					</span>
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
					class="m-btn ico cable"
					class:linked={!!link.session}
					class:waiting={!link.session && !!link.room}
					aria-label={link.session ? 'Cable Club, linked' : link.room ? 'Cable Club, waiting in your room' : `Cable Club${roomsOpen ? `, ${roomsOpen} open` : ''}`}
					title={link.session ? 'Cable Club · linked' : link.room ? 'Cable Club · waiting' : 'Cable Club'}
					onclick={() => (linkOpen = true)}
				>
					{@render icon(icons.link, 16)}
					{#if link.session || link.room}<i class="led"></i>
					{:else if roomsOpen}<b class="cable-n">{roomsOpen}</b>{/if}
				</button>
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
				<button
					type="button"
					class="m-btn ico restart"
					aria-label="Restart Game Boy"
					title={resetting ? 'Restarting…' : 'Restart Game Boy'}
					disabled={resetting || status !== 'playing'}
					onclick={resetGameboy}
				>{@render icon(icons.restart, 16)}</button>
				{#if helpErr}<p class="help-err" role="status">{helpErr}</p>{/if}
			</div>

			<LinkPanel bind:this={linkPanel} bind:open={linkOpen} bind:state={link} ontoast={toast} />

			<!-- Phones (portrait): slim toolbar right under the GBA screen (LIVE & brain ping live on the SP LEDs). -->
			<div class="mob-bar">
				{#if badge}<span class="mob-warn" role="status"><i></i>{badge}</span>{/if}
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
				<button
					type="button"
					class="mb-ico"
					class:on={!!link.session || !!link.room}
					aria-label={link.session ? 'Cable Club, linked' : link.room ? 'Cable Club, waiting in your room' : `Cable Club${roomsOpen ? `, ${roomsOpen} open` : ''}`}
					onclick={() => (linkOpen = true)}
				>
					{@render icon(icons.link, 16)}{#if !link.session && !link.room && roomsOpen}<b class="mb-dot">{roomsOpen}</b>{/if}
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
				{#if me.mode === 'rookie'}
					<button type="button" class="m-btn info-mini" class:on={guide.open} aria-label="What now?" aria-pressed={guide.open} onclick={() => toggleGuide(live.whatNow?.step)}>?</button>
					{@render helpButton()}
				{/if}
				{#if live.here && live.here.pibs.length > 0}
					<span class="faces" aria-hidden="true">
						{#each live.here.pibs.slice(0, 3) as g (g.pib)}<span class="face" data-side={g.side} style:color={inkOf(g)}>{initials(g.handle)}</span>{/each}
					</span>
				{/if}
				{#if today}
					<span class="info-dim turf-today" class:pulsing={!!turfPulse}>
						{#if turfPulse}{#key turfPulse.key}<span class="turf-pulse num" onanimationend={() => (turfPulse = null)}>{turfPulse.delta}</span>{/key}{/if}
						<b class="num">{Math.round(today.used)}</b>
					</span>
				{/if}
			</div>

			<!-- Phones in portrait: 6-slot Party tray above the pad (plus Rookie advice / WhatNow when open). -->
			<div class="strip">
				<BattleAdvice />
				{#if helpErr}<p class="help-err" role="status">{helpErr}</p>{/if}
				{#if guide.open}<WhatNow />{/if}
				{#if party.length}
					<ul class="s-party" aria-label="Party">
						{#each Array.from({ length: 6 }, (_, i) => party[i] ?? null) as mon, i (i)}
							{#if mon}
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
							{:else}
								<li class="s-empty" aria-hidden="true"><i></i></li>
							{/if}
						{/each}
					</ul>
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
			<Party {party} {species} empty={progress || live.party ? 'No Pokémon yet.' : 'Waiting for your game…'} />
		</section>

		<div
			class="pad"
			class:clear={shellStyle.clear}
			class:dual={!!shellStyle.body2}
			style:--shell-body={shellStyle.body}
			style:--shell-body2={shellStyle.body2}
			style:--shell-shade={shellStyle.shade}
			style:--shell-btn-top={shellStyle.btnTop}
			style:--shell-btn-face={shellStyle.btnFace}
			style:--shell-ab-top={shellStyle.abTop}
			style:--shell-ab-face={shellStyle.abFace}
			role="group"
			aria-label="Mobile handheld buttons"
		>
			<!-- Atomic Clear mode only: realistic translucent GBA SP internal motherboard. -->
			<svg class="pad-mold" viewBox="0 0 360 280" preserveAspectRatio="none" aria-hidden="true">
				<!-- Internal PCB board edge & dark green/navy circuit substrate -->
				<rect x="10" y="38" width="340" height="232" rx="14" fill="currentColor" opacity="0.16" />
				<!-- Corner translucent screw bosses -->
				<g fill="none" stroke="currentColor" stroke-width="2" opacity="0.55">
					<circle cx="22" cy="54" r="5" /><circle cx="22" cy="54" r="1.8" fill="currentColor" />
					<circle cx="338" cy="54" r="5" /><circle cx="338" cy="54" r="1.8" fill="currentColor" />
					<circle cx="22" cy="254" r="5" /><circle cx="22" cy="254" r="1.8" fill="currentColor" />
					<circle cx="338" cy="254" r="5" /><circle cx="338" cy="254" r="1.8" fill="currentColor" />
					<circle cx="110" cy="232" r="4" /><circle cx="250" cy="232" r="4" />
				</g>
				<!-- Internal IC chips, battery housing & ribbon connectors -->
				<rect x="206" y="46" width="84" height="18" rx="3" fill="currentColor" opacity="0.22" />
				<rect x="34" y="198" width="44" height="32" rx="3" fill="currentColor" opacity="0.28" />
				<rect x="276" y="192" width="48" height="38" rx="3" fill="currentColor" opacity="0.26" />
				<rect x="168" y="122" width="24" height="20" rx="2" fill="currentColor" opacity="0.22" />
				<!-- Subtle internal PCB traces & solder via dots -->
				<g fill="none" stroke="currentColor" stroke-width="1" opacity="0.26">
					<path d="M22 86 H68 L82 100 M338 92 H290 L276 106 M78 214 H136 M224 214 H276" />
					<path d="M56 230 V252 M64 230 V252 M296 230 V252 M304 230 V252" />
				</g>
				<g fill="currentColor" opacity="0.35">
					<circle cx="88" cy="192" r="2" /><circle cx="96" cy="192" r="2" /><circle cx="104" cy="192" r="2" />
					<circle cx="256" cy="188" r="2" /><circle cx="264" cy="188" r="2" /><circle cx="272" cy="188" r="2" />
				</g>
			</svg>
			{#if shellStyle.sticker}<ShellDecals sticker={shellStyle.sticker} mode="sp" clear={shellStyle.clear} />{/if}

			<!-- GBA SP 3D barrel hinge with L / R shoulder bumpers at the outer edges -->
			<div class="shoulders">
				<button class:held={held.l} {@attach hold('l')}>L</button>
				<span class="sp-hinge" aria-hidden="true"><i></i><i></i></span>
				<button class:held={held.r} {@attach hold('r')}>R</button>
			</div>

			<!-- Right-edge SP LED slits: green = LIVE stream, yellow = ping towards the brain -->
			<span class="sp-leds" role="status" aria-label={status === 'playing' && !badge ? 'Live' : (badge ?? 'Offline')}>
				<i class="led-live" class:on={status === 'playing' && !badge} title="Live"></i>
				<i class="led-ping" class:on={brainPing} title="Brain ping"></i>
			</span>

			<!-- Iconic SP top-center circular light button → 1-tap Shell & Solid/Atomic switcher (like PPPPv2!) -->
			<button
				type="button"
				class="sp-light"
				class:open={shellPicker}
				aria-label="Shell colour and Atomic/Solid finish"
				aria-expanded={shellPicker}
				onclick={toggleShellPicker}
			>
				<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true">
					<circle cx="12" cy="12" r="4" /><path d="M12 2v3M12 19v3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M2 12h3M19 12h3M4.9 19.1L7 17M17 7l2.1-2.1" />
				</svg>
			</button>

			<!-- Upper row: SP circular recessed D-pad dish (left) + angled oval B/A dish (right) -->
			<div class="dpad" {@attach dpadTouch}>
				<div class="dpad-cross">
					<button class="up" class:held={held.up} aria-label="Up">
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M18 15l-6-6-6 6" /></svg>
					</button>
					<button class="left" class:held={held.left} aria-label="Left">
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 18l-6-6 6-6" /></svg>
					</button>
					<button class="right" class:held={held.right} aria-label="Right">
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 18l6-6-6-6" /></svg>
					</button>
					<button class="down" class:held={held.down} aria-label="Down">
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 9l6 6 6-6" /></svg>
					</button>
				</div>
			</div>
			<div class="ab">
				<button class="b" class:held={held.b} {@attach hold('b')}>B</button>
				<button class="a" class:held={held.a} {@attach hold('a')}>A</button>
			</div>

			<!-- Middle-center BELOW D-pad & A/B: authentic 16-hole circular GBA SP speaker grille -->
			<div class="sp-speaker" aria-hidden="true">
				<i></i><i></i><i></i><i></i>
				<i></i><i></i><i></i><i></i>
				<i></i><i></i><i></i><i></i>
				<i></i><i></i><i></i><i></i>
			</div>

			<!-- Bottom-center BELOW speaker: authentic circular SP SELECT & START buttons with engraved labels above -->
			<div class="menu">
				<div class="sp-sys">
					<span class="sp-lbl" aria-hidden="true">SELECT</span>
					<button class:held={held.select} aria-label="Select" {@attach hold('select')}></button>
				</div>
				<div class="sp-sys">
					<span class="sp-lbl" aria-hidden="true">START</span>
					<button class:held={held.start} aria-label="Start" {@attach hold('start')}></button>
				</div>
			</div>
		</div>

		<!-- Portrait: Move learning or Enemy Pokémon encounter bar replaces the Nuzlocke/Turf zone bar below the gamepad so the pad never shifts. -->
		{#if live.learn || live.foe || link.session || nuzText || hereZone}
			<div class="below-pad">
				{#if live.learn}
					<MoveLearning mode="chip" />
				{:else if live.foe}
					<BattleFoe mode="chip" />
				{:else if link.session}
					<button type="button" class="s-row s-nuz link-chip" onclick={() => (linkOpen = true)}>
						<span class="nuz-badge">Linked</span>
						<span class="s-text">{linkedWith}</span>
					</button>
				{:else if nuzText}
					<a class="s-row s-nuz" href="/nuzlocke">
						<span class="nuz-badge">Nuzlocke</span>
						<span class="s-text nuz-line" data-kind={nuz?.kind}>{nuzText}</span>
					</a>
				{:else if hereZone}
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
			</div>
		{/if}
		<!-- Phones: landscape-only recessed system micro-dock (bottom-left, balancing SELECT/START on bottom-right). -->
		<div class="extras">
			<button type="button" class="x-menu" aria-label="Menu" onclick={() => handheld.openMenu()}>{@render icon(icons.menu, 15)}</button>
			<button type="button" class="x-chat" aria-label="Chat{chatUnread ? `, ${chatUnread} unread` : ''}" onclick={openChat}>
				{@render icon(icons.chat, 15)}{#if chatUnread}<b class="count">{countBadge(chatUnread)}</b>{/if}
			</button>
			<button
				type="button"
				class="x-fast"
				class:blurred={inInvasionBattle}
				disabled={inInvasionBattle}
				aria-label="Fast forward 4×"
				aria-pressed={fast}
				onclick={() => setFast(!fast)}
			>
				{@render icon(icons.fast, 15)}
			</button>
			<button
				type="button"
				class="x-shell"
				class:open={shellPicker}
				aria-label="Shell colour and Atomic/Solid finish"
				aria-expanded={shellPicker}
				onclick={toggleShellPicker}
			>
				<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true">
					<circle cx="12" cy="12" r="4" /><path d="M12 2v3M12 19v3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M2 12h3M19 12h3M4.9 19.1L7 17M17 7l2.1-2.1" />
				</svg>
			</button>
		</div>
	</section>

	<!-- Column 2: Here + Your Run -->
	<section class="mid-col" aria-label="Here and Your Run">
		<!-- Move learning takes priority; otherwise a battle shows the foe card and a Rookie's advice. -->
		{#if live.learn}
			<MoveLearning mode="card" />
		{:else}
			{#if live.foe}<BattleFoe mode="card" />{/if}
			<BattleAdvice />
		{/if}
		<WhatNow />
		<!-- The dynamic panel: move learning, then a battle's foe, then a link session, else where you are. -->
		{#if !live.learn && !live.foe}
			{#if link.session}
				<LinkCard session={link.session} me={mePib} {now} onopen={() => (linkOpen = true)} onunplug={unplug} />
			{:else}
				<HereCard {turf} {standing} {run} {share} nuz={nuzText} nuzKind={nuz?.kind} {now} />
			{/if}
		{/if}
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
	<MoveLearning mode="window" />
	<!-- 1-tap Shell Edition + Solid/Atomic modal (outside .pad so it stays dead-center and never clips) -->
	{#if shellPicker}
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<div class="shell-backdrop" onclick={(e) => e.target === e.currentTarget && (shellPicker = false)}>
			<div class="shell-pop" role="dialog" aria-label="Shell edition and finish">
				<div class="sp-pop-row">
					<span class="sp-pop-title">Edition</span>
					<div class="sp-finish" role="group" aria-label="Plastic finish">
						<button type="button" aria-pressed={prefs.plastic === 'solid'} onclick={() => setPlastic('solid')}>Solid</button>
						<button type="button" aria-pressed={prefs.plastic === 'clear'} onclick={() => setPlastic('clear')}>Atomic</button>
					</div>
					<button type="button" class="sp-pop-x" aria-label="Close shell picker" onclick={() => (shellPicker = false)}>×</button>
				</div>
				<div class="sp-tabs" role="tablist" aria-label="Edition categories">
					{#each SHELL_GROUPS as g (g.id)}
						<button type="button" role="tab" aria-selected={shellTab === g.id} onclick={() => (shellTab = g.id)}>{g.label}</button>
					{/each}
				</div>
				<div class="sp-swatches" role="group" aria-label="Shell edition">
					{#each visibleShells as s (s.id)}
						{@const bg = s.id === 'team' ? 'var(--accent)' : s.body2 ? `linear-gradient(135deg, ${s.body} 50%, ${s.body2} 50%)` : s.body}
						<button
							type="button"
							class="sp-sw"
							class:on={prefs.shell === s.id}
							aria-label={s.label}
							aria-pressed={prefs.shell === s.id}
							onclick={() => setShell(s.id)}
						>
							<span class="sp-sw-dot" style:background={bg}>{#if s.sticker}<i></i>{/if}</span>
							<span class="sp-sw-lbl">{s.short}</span>
						</button>
					{/each}
				</div>
			</div>
		</div>
	{/if}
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
	/* Cable Club: a blue cable button (blue so it reads as the cable, not a side); a count of rooms
	   waiting, or a dot: pulsing while you wait in a room, lit while linked. Restart: red, it reboots. */
	.m-btn.cable {
		--cable: #4f8df5;
		position: relative;
		color: var(--cable);
		border-color: color-mix(in srgb, var(--cable) 50%, var(--border));
		background: color-mix(in srgb, var(--cable) 14%, var(--panel));
	}
	.m-btn.cable:hover {
		color: #fff;
		border-color: var(--cable);
		background: color-mix(in srgb, var(--cable) 30%, var(--panel));
	}
	.m-btn.cable.linked {
		color: #fff;
		border-color: transparent;
		background: var(--cable);
	}
	.cable-n,
	.m-btn.cable .led {
		position: absolute;
		top: -6px;
		right: -6px;
	}
	.cable-n {
		min-width: 16px;
		height: 16px;
		padding: 0 4px;
		border-radius: 999px;
		display: grid;
		place-items: center;
		font-family: var(--font-pixel);
		font-size: 0.62rem;
		font-weight: 400;
		color: #fff;
		background: var(--cable);
		box-shadow: 0 0 0 2px var(--bg, #111);
	}
	.m-btn.cable .led {
		top: -3px;
		right: -3px;
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #7fe07f;
		box-shadow: 0 0 0 2px var(--bg, #111);
	}
	.m-btn.cable.waiting .led {
		background: var(--cable);
		animation: help-pulse 1.6s ease-in-out infinite;
	}
	@media (prefers-reduced-motion: reduce) {
		.m-btn.cable.waiting .led {
			animation: none;
		}
	}
	/* The link session in the phone and landscape strips: the Nuzlocke row's look, in the cable's blue. */
	.link-chip {
		border: 0;
		background: none;
		font: inherit;
		color: inherit;
		text-align: left;
		cursor: pointer;
	}
	.link-chip .nuz-badge {
		color: #fff;
		background: #4f8df5;
		border-color: transparent;
	}
	.m-btn.restart {
		color: #fff;
		border-color: transparent;
		background: #c8414b;
	}
	.m-btn.restart:hover:not(:disabled) {
		color: #fff;
		background: #dc4f59;
	}
	.m-btn.restart:disabled {
		opacity: 0.5;
		cursor: not-allowed;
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

	/* Mobile handheld controller deck.
	   Portrait = Game Boy Advance SP (AGS-001) clamshell deck;
	   Landscape = Original Game Boy Advance (AGB-001).
	   Supports both Solid (satin anodized metallic + dark graphite buttons) and Atomic Clear (translucent polycarbonate + visible PCB & speaker cone + frosted buttons). */
	.gba-lens-logo,
	.gba-mold,
	.gba-leds,
	.gba-speaker {
		display: none;
	}
	.pad {
		--btn-top: var(--shell-btn-top, #3c3a40);
		--btn-face: var(--shell-btn-face, #242327);
		--btn-edge: rgb(0 0 0 / 0.42);
		--btn-ink: rgb(255 255 255 / 0.78);
		--dish-bg: linear-gradient(155deg, rgb(0 0 0 / 0.16) 0%, rgb(0 0 0 / 0.04) 55%, rgb(255 255 255 / 0.14) 100%);
		--dish-shadow: inset 0 2px 6px rgb(0 0 0 / 0.28), inset 0 -1px 1px rgb(255 255 255 / 0.26);
		--dish-border: rgb(0 0 0 / 0.14);
		position: relative;
		overflow: hidden;
		display: none;
		width: calc(100% - 16px);
		max-width: 26rem;
		box-sizing: border-box;
		padding: 0 14px 12px;
		gap: 4px;
		grid-template:
			'sh sh' auto
			'light light' auto
			'dpad ab' auto
			'spk spk' auto
			'menu menu' auto
			/ 1fr 1fr;
		border-radius: 14px 14px 24px 24px;
		background:
			radial-gradient(ellipse 95% 42% at 24% 8%, rgb(255 255 255 / 0.26), transparent 64%),
			linear-gradient(
				145deg,
				color-mix(in srgb, var(--shell-body, var(--accent)) 90%, #fff) 0%,
				var(--shell-body, var(--accent)) 44%,
				color-mix(in srgb, var(--shell-body, var(--accent)) 82%, var(--shell-shade, var(--accent-shade))) 100%
			);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.44),
			inset 1px 0 0 rgb(255 255 255 / 0.16),
			inset -1px 0 0 rgb(0 0 0 / 0.18),
			inset 0 -5px 0 color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 88%, #000),
			0 14px 32px -14px rgb(0 0 0 / 0.72);
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
	}
	.pad.dual:not(.clear) {
		background:
			radial-gradient(ellipse 95% 42% at 24% 8%, rgb(255 255 255 / 0.24), transparent 64%),
			linear-gradient(125deg, var(--shell-body, var(--accent)) 0%, var(--shell-body, var(--accent)) 46%, var(--shell-body2, var(--shell-body)) 54%, var(--shell-body2, var(--shell-body)) 100%);
	}
	.pad.clear {
		--btn-top: color-mix(in srgb, var(--shell-body, var(--accent)) 72%, rgb(255 255 255 / 0.34));
		--btn-face: color-mix(in srgb, var(--shell-body, var(--accent)) 56%, #0c1420);
		--btn-edge: color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 86%, #000);
		--btn-ink: rgb(255 255 255 / 0.88);
		--dish-bg: linear-gradient(155deg, rgb(255 255 255 / 0.14) 0%, rgb(0 0 0 / 0.14) 100%);
		--dish-shadow:
			inset 0 2px 7px rgb(0 0 0 / 0.38),
			0 0 0 1.5px color-mix(in srgb, var(--shell-body, var(--accent)) 46%, rgb(255 255 255 / 0.36));
		--dish-border: color-mix(in srgb, var(--shell-body, var(--accent)) 52%, rgb(255 255 255 / 0.52));
		background:
			radial-gradient(ellipse 92% 46% at 50% 6%, rgb(255 255 255 / 0.28), transparent 64%),
			linear-gradient(
				165deg,
				color-mix(in srgb, var(--shell-body, var(--accent)) 74%, #101b28) 0%,
				color-mix(in srgb, var(--shell-body, var(--accent)) 60%, #09101a) 55%,
				color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 72%, #080d16) 100%
			);
		box-shadow:
			inset 0 0 0 1.5px color-mix(in srgb, var(--shell-body, var(--accent)) 56%, rgb(255 255 255 / 0.56)),
			inset 0 2px 12px rgb(255 255 255 / 0.18),
			inset 0 -5px 0 color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 78%, #000),
			0 14px 32px -14px rgb(0 0 0 / 0.78);
	}
	.pad.clear.dual {
		background:
			radial-gradient(ellipse 92% 46% at 50% 6%, rgb(255 255 255 / 0.26), transparent 64%),
			linear-gradient(
				125deg,
				color-mix(in srgb, var(--shell-body, var(--accent)) 72%, #0c1420) 0%,
				color-mix(in srgb, var(--shell-body, var(--accent)) 64%, #0a111c) 46%,
				color-mix(in srgb, var(--shell-body2, var(--shell-body)) 66%, #0a111c) 54%,
				color-mix(in srgb, var(--shell-body2, var(--shell-body)) 72%, #080d16) 100%
			);
	}
	.pad-mold {
		display: none;
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		color: #040912;
		pointer-events: none;
	}
	.pad.clear .pad-mold {
		display: block;
		opacity: 0.68;
	}
	.pad button {
		position: relative;
		z-index: 1;
		min-width: 44px;
		min-height: 44px;
		padding: 0;
		border: 0;
		transition: transform 55ms ease, filter 55ms ease, background 55ms ease, box-shadow 55ms ease;
	}
	.pad button.held {
		transform: translateY(2px) scale(0.95);
		filter: brightness(1.1);
	}
	/* GBA SP 3D cylindrical barrel hinge with two hinge seams and curved outer L/R triggers */
	.shoulders {
		position: relative;
		z-index: 2;
		grid-area: sh;
		display: grid;
		grid-template-columns: 74px 1fr 74px;
		align-items: stretch;
		margin: 0 -14px;
		height: 28px;
		background: linear-gradient(
			180deg,
			color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 42%, rgb(0 0 0 / 0.24)) 0%,
			color-mix(in srgb, var(--shell-body, var(--accent)) 74%, #fff) 32%,
			var(--shell-body, var(--accent)) 58%,
			color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 86%, #000) 100%
		);
		border-bottom: 1px solid rgb(0 0 0 / 0.34);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.36),
			0 2px 4px rgb(0 0 0 / 0.26);
	}
	.pad.clear .shoulders {
		background: linear-gradient(
			180deg,
			rgb(0 0 0 / 0.42) 0%,
			color-mix(in srgb, var(--shell-body, var(--accent)) 56%, rgb(255 255 255 / 0.36)) 30%,
			color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 76%, #050a14) 68%,
			rgb(0 0 0 / 0.56) 100%
		);
	}
	.sp-hinge {
		position: relative;
		display: block;
		height: 100%;
	}
	.sp-hinge i {
		position: absolute;
		top: 0;
		bottom: 0;
		width: 2px;
		background: rgb(0 0 0 / 0.38);
		box-shadow: 1px 0 0 rgb(255 255 255 / 0.24);
	}
	.sp-hinge i:first-child {
		left: 50%;
		translate: -50% 0;
	}
	.sp-hinge i:last-child {
		left: 90%;
	}
	.shoulders button {
		width: 74px;
		min-height: 28px;
		height: 28px;
		background: linear-gradient(180deg, #43444b 0%, #27282e 78%, #1c1d22 100%);
		color: rgb(255 255 255 / 0.84);
		text-shadow: 0 -1px 0 rgb(0 0 0 / 0.5);
		font-family: var(--font-display);
		font-size: 11px;
		font-weight: 800;
		letter-spacing: 0.08em;
		border-right: 1px solid rgb(0 0 0 / 0.36);
		border-radius: 14px 0 10px 0;
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.26),
			inset 0 -2px 3px rgb(0 0 0 / 0.36);
	}
	.shoulders button::after {
		content: '';
		position: absolute;
		inset: -6px 0 -10px;
	}
	.shoulders button:last-child {
		border-right: 0;
		border-left: 1px solid rgb(0 0 0 / 0.36);
		border-radius: 0 14px 0 10px;
	}
	.pad.clear .shoulders button {
		background: linear-gradient(
			180deg,
			color-mix(in srgb, var(--shell-body, var(--accent)) 60%, rgb(255 255 255 / 0.32)) 0%,
			color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 76%, #0c1420) 100%
		);
		color: rgb(255 255 255 / 0.9);
		box-shadow:
			inset 0 1px 0 rgb(255 255 255 / 0.44),
			inset 0 -2px 3px rgb(0 0 0 / 0.34);
	}
	.shoulders button.held {
		transform: translateY(1px);
		filter: brightness(0.86);
		box-shadow: inset 0 2px 5px rgb(0 0 0 / 0.5);
	}
	/* Right-edge SP LED slits: green = live stream, yellow = brain ping activity */
	.sp-leds {
		position: absolute;
		top: 38px;
		right: 0;
		z-index: 2;
		display: flex;
		flex-direction: column;
		gap: 5px;
		pointer-events: none;
	}
	.sp-leds i {
		width: 7px;
		height: 3.5px;
		border-radius: 2px 0 0 2px;
		background: rgb(0 0 0 / 0.38);
		box-shadow: inset 0 1px 1px rgb(0 0 0 / 0.45);
		transition: background 90ms ease, box-shadow 90ms ease;
	}
	.sp-leds .led-live.on {
		background: #4ade80;
		box-shadow: 0 0 7px rgb(74 222 128 / 0.9), 0 0 2px #fff;
	}
	.sp-leds .led-ping.on {
		background: #facc15;
		box-shadow: 0 0 8px rgb(250 204 21 / 0.95), 0 0 2px #fff;
	}
	/* Iconic SP top-center circular brightness button -> 1-tap Shell & Solid/Atomic picker */
	.pad .sp-light {
		grid-area: light;
		justify-self: center;
		align-self: center;
		width: 22px;
		height: 22px;
		min-width: 22px;
		min-height: 22px;
		box-sizing: border-box;
		margin-top: 2px;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		background: radial-gradient(circle at 35% 30%, var(--btn-top) 0%, var(--btn-face) 100%);
		color: var(--btn-ink);
		border: 1px solid var(--btn-edge);
		box-shadow:
			0 0 0 4px rgb(0 0 0 / 0.14),
			0 0 0 5px rgb(255 255 255 / 0.18),
			inset 0 1px 0 rgb(255 255 255 / 0.24),
			0 2px 2px rgb(0 0 0 / 0.3);
	}
	.pad .sp-light svg {
		display: block;
		flex-shrink: 0;
	}
	.pad.clear .sp-light {
		box-shadow:
			0 0 0 4px color-mix(in srgb, var(--shell-body, var(--accent)) 45%, rgb(0 0 0 / 0.25)),
			0 0 0 5.5px color-mix(in srgb, var(--shell-body, var(--accent)) 48%, rgb(255 255 255 / 0.55)),
			inset 0 1px 0 rgb(255 255 255 / 0.42),
			0 2px 3px rgb(0 0 0 / 0.34);
	}
	.pad .sp-light::after {
		content: '';
		position: absolute;
		inset: -11px;
		border-radius: 50%;
	}
	.pad .sp-light.open {
		color: #fff;
		box-shadow:
			0 0 0 4px color-mix(in srgb, var(--accent) 45%, rgb(0 0 0 / 0.2)),
			0 0 0 6px rgb(255 255 255 / 0.65),
			inset 0 1px 2px rgb(0 0 0 / 0.35);
	}
	/* Deep circular sculpted SP D-pad dish + single-piece seamless molded cross */
	.dpad {
		--dpad-mid: color-mix(in srgb, var(--btn-top) 48%, var(--btn-face));
		position: relative;
		z-index: 1;
		grid-area: dpad;
		align-self: center;
		justify-self: center;
		display: grid;
		place-items: center;
		touch-action: none;
		padding: 8px;
		border-radius: 50%;
		background: var(--dish-bg);
		border: 1px solid var(--dish-border);
		box-shadow: var(--dish-shadow);
	}
	.dpad-cross {
		display: grid;
		grid-template: '. up .' 'left mid right' '. down .' / 44px 44px 44px;
		grid-auto-rows: 44px;
		transition: transform 65ms ease;
		filter:
			drop-shadow(0 0 1px var(--btn-edge))
			drop-shadow(0 3px 0 rgb(0 0 0 / 0.34));
	}
	.pad.clear .dpad-cross {
		filter:
			drop-shadow(0 0 1px color-mix(in srgb, var(--shell-body, var(--accent)) 45%, rgb(255 255 255 / 0.45)))
			drop-shadow(0 0 1px rgb(0 0 0 / 0.45))
			drop-shadow(0 3px 0 rgb(0 0 0 / 0.38));
	}
	.dpad-cross:has(.up.held) {
		transform: perspective(180px) rotateX(8deg);
	}
	.dpad-cross:has(.down.held) {
		transform: perspective(180px) rotateX(-8deg);
	}
	.dpad-cross:has(.left.held) {
		transform: perspective(180px) rotateY(-8deg);
	}
	.dpad-cross:has(.right.held) {
		transform: perspective(180px) rotateY(8deg);
	}
	.dpad-cross::before {
		content: '';
		grid-area: mid;
		background:
			radial-gradient(circle at 50% 52%, rgb(0 0 0 / 0.24) 0%, rgb(0 0 0 / 0.08) 46%, transparent 62%),
			var(--dpad-mid);
	}
	.dpad button {
		min-width: 44px;
		min-height: 44px;
		background: var(--dpad-mid);
		color: var(--btn-ink);
		display: grid;
		place-items: center;
		border: 0;
		border-radius: 0;
		box-shadow: none;
	}
	.dpad button.held {
		color: #fff;
		filter: brightness(0.92);
		transform: none;
	}
	.dpad .up {
		grid-area: up;
		border-radius: 7px 7px 0 0;
		background: linear-gradient(180deg, var(--btn-top) 0%, var(--dpad-mid) 100%);
		box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.26);
	}
	.dpad .left {
		grid-area: left;
		border-radius: 7px 0 0 7px;
		box-shadow: inset 1px 1px 0 rgb(255 255 255 / 0.16);
	}
	.dpad .right {
		grid-area: right;
		border-radius: 0 7px 7px 0;
		box-shadow: inset -1px 1px 0 rgb(255 255 255 / 0.12);
	}
	.dpad .down {
		grid-area: down;
		border-radius: 0 0 7px 7px;
		background: linear-gradient(180deg, var(--dpad-mid) 0%, var(--btn-face) 100%);
	}
	/* Deep sculpted angled oval B / A dish (signature GBA SP contour) */
	.ab {
		position: relative;
		z-index: 1;
		grid-area: ab;
		align-self: center;
		justify-self: center;
		display: flex;
		gap: 14px;
		align-items: center;
		justify-content: center;
		padding: 9px 11px;
		border-radius: 999px;
		background: var(--dish-bg);
		border: 1px solid var(--dish-border);
		box-shadow: var(--dish-shadow);
		transform: rotate(-22deg);
	}
	.ab button {
		width: 56px;
		height: 56px;
		border-radius: 50%;
		background:
			radial-gradient(circle at 36% 28%, rgb(255 255 255 / 0.22), transparent 56%),
			linear-gradient(180deg, var(--shell-ab-top, var(--btn-top)) 0%, var(--shell-ab-face, var(--btn-face)) 100%);
		color: var(--btn-ink);
		text-shadow: 0 1px 1px rgb(0 0 0 / 0.42);
		font-family: var(--font-display);
		font-size: 18px;
		font-weight: 800;
		transform: rotate(22deg);
		border: 1px solid var(--btn-edge);
		box-shadow:
			0 3px 0 rgb(0 0 0 / 0.34),
			0 5px 8px -2px rgb(0 0 0 / 0.32),
			inset 0 1.5px 1px rgb(255 255 255 / 0.28);
	}
	.pad.clear .ab button {
		box-shadow:
			0 0 0 1.5px color-mix(in srgb, var(--shell-body, var(--accent)) 45%, rgb(255 255 255 / 0.34)),
			0 3px 0 rgb(0 0 0 / 0.38),
			inset 0 2px 3px rgb(255 255 255 / 0.36);
	}
	.ab button.held {
		transform: rotate(22deg) translateY(2px) scale(0.95);
		box-shadow:
			0 1px 0 rgb(0 0 0 / 0.34),
			inset 0 3px 6px rgb(0 0 0 / 0.45);
	}
	/* Middle-center BELOW D-pad & A/B: authentic 16-hole circular SP speaker grille */
	.sp-speaker {
		position: relative;
		z-index: 1;
		grid-area: spk;
		justify-self: center;
		align-self: center;
		margin-top: -18px;
		transform: translateY(-16px);
		display: grid;
		grid-template-columns: repeat(4, 3.5px);
		gap: 5.5px;
		padding: 6px;
		border-radius: 50%;
		pointer-events: none;
	}
	/* Atomic Clear only: dark round internal speaker magnet aligned dead-center behind the 16 holes */
	.pad.clear .sp-speaker::before {
		content: '';
		position: absolute;
		inset: -12px;
		border-radius: 50%;
		background:
			radial-gradient(circle at 50% 50%, rgb(6 11 18 / 0.56) 0%, rgb(8 14 24 / 0.48) 62%, rgb(255 255 255 / 0.14) 64%, rgb(8 14 24 / 0.54) 70%, transparent 72%);
		z-index: -1;
	}
	.sp-speaker i {
		width: 3.5px;
		height: 3.5px;
		border-radius: 50%;
		background: rgb(0 0 0 / 0.56);
		box-shadow: 0 1px 0 rgb(255 255 255 / 0.24);
	}
	.sp-speaker i:nth-child(1),
	.sp-speaker i:nth-child(4),
	.sp-speaker i:nth-child(13),
	.sp-speaker i:nth-child(16) {
		visibility: hidden;
	}
	/* Bottom-center BELOW speaker: engraved SELECT/START above two small circular SP buttons in dimples */
	.menu {
		position: relative;
		z-index: 1;
		grid-area: menu;
		display: flex;
		justify-content: center;
		gap: 24px;
		margin-top: -2px;
		margin-bottom: 14px;
		transform: translateY(-14px);
	}
	.sp-sys {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 7px;
	}
	.sp-lbl {
		font-family: var(--font-display);
		font-size: 8.5px;
		font-weight: 800;
		letter-spacing: 0.08em;
		color: rgb(0 0 0 / 0.46);
		text-shadow: 0 1px 0 rgb(255 255 255 / 0.28);
		pointer-events: none;
	}
	.pad.clear .sp-lbl {
		color: rgb(255 255 255 / 0.58);
		text-shadow: 0 1px 2px rgb(0 0 0 / 0.55);
	}
	.pad .menu button {
		width: 24px;
		height: 24px;
		min-width: 24px;
		min-height: 24px;
		border-radius: 50%;
		background: radial-gradient(circle at 36% 30%, var(--btn-top) 0%, var(--btn-face) 100%);
		border: 1px solid var(--btn-edge);
		box-shadow:
			0 0 0 5px rgb(0 0 0 / 0.14),
			0 0 0 6px rgb(255 255 255 / 0.16),
			0 2px 2px rgb(0 0 0 / 0.34),
			inset 0 1px 0 rgb(255 255 255 / 0.24);
	}
	.pad.clear .menu button {
		box-shadow:
			0 0 0 5px color-mix(in srgb, var(--shell-body, var(--accent)) 40%, rgb(0 0 0 / 0.26)),
			0 0 0 6.5px color-mix(in srgb, var(--shell-body, var(--accent)) 52%, rgb(255 255 255 / 0.52)),
			0 2px 3px rgb(0 0 0 / 0.38),
			inset 0 1px 1px rgb(255 255 255 / 0.38);
	}
	/* Expand touch hit target of small circular SP SELECT/START buttons to >=44x44px */
	.pad .menu button::after {
		content: '';
		position: absolute;
		inset: -10px;
		border-radius: 50%;
	}
	.pad .menu button.held {
		transform: translateY(1px) scale(0.92);
		background: color-mix(in srgb, var(--btn-face) 74%, #000);
	}
	/* 1-tap Shell Edition + Solid/Atomic modal (triggered by SP light button or landscape shell button) */
	.shell-backdrop {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: grid;
		place-items: end center;
		padding: 12px 12px max(14px, env(safe-area-inset-bottom));
		background: rgb(5 8 12 / 0.42);
		box-sizing: border-box;
	}
	.shell-pop {
		width: min(352px, 100%);
		max-height: min(410px, calc(100dvh - 28px));
		padding: 12px;
		box-sizing: border-box;
		border-radius: 16px;
		background: rgb(14 19 28 / 0.96);
		border: 1px solid rgb(255 255 255 / 0.16);
		box-shadow: 0 20px 48px rgb(0 0 0 / 0.72);
		backdrop-filter: blur(14px);
		-webkit-backdrop-filter: blur(14px);
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.sp-pop-row {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-shrink: 0;
	}
	.sp-pop-title {
		font-family: var(--font-display);
		font-size: 11px;
		font-weight: 800;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: rgb(255 255 255 / 0.72);
	}
	.sp-finish {
		flex: 1;
		display: grid;
		grid-template-columns: 1fr 1fr;
		padding: 2px;
		border-radius: 8px;
		background: rgb(255 255 255 / 0.08);
	}
	.sp-finish button {
		min-width: 0;
		min-height: 30px;
		padding: 0 8px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: rgb(255 255 255 / 0.72);
		font-size: 11.5px;
		font-weight: 700;
	}
	.sp-finish button[aria-pressed='true'] {
		background: #fff;
		color: #11161f;
		box-shadow: 0 1px 3px rgb(0 0 0 / 0.35);
	}
	.sp-pop-x {
		width: 30px;
		height: 30px;
		min-width: 30px;
		min-height: 30px;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: rgb(255 255 255 / 0.1);
		color: rgb(255 255 255 / 0.85);
		font-size: 17px;
		line-height: 1;
		display: grid;
		place-items: center;
	}
	.sp-tabs {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 4px;
		padding: 2px;
		border-radius: 8px;
		background: rgb(255 255 255 / 0.06);
		flex-shrink: 0;
	}
	.sp-tabs button {
		min-width: 0;
		min-height: 28px;
		padding: 0 6px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: rgb(255 255 255 / 0.66);
		font-size: 11.5px;
		font-weight: 700;
	}
	.sp-tabs button[aria-selected='true'] {
		background: rgb(255 255 255 / 0.18);
		color: #fff;
	}
	.sp-swatches {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 7px;
		overflow-y: auto;
		scrollbar-width: none;
		padding: 1px;
		touch-action: pan-y;
	}
	.sp-swatches::-webkit-scrollbar {
		display: none;
	}
	.sp-sw {
		box-sizing: border-box;
		min-width: 0;
		height: auto;
		min-height: 62px;
		padding: 8px 4px 7px;
		border-radius: 10px;
		background: rgb(255 255 255 / 0.05);
		border: 1.5px solid transparent;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 5px;
		color: rgb(255 255 255 / 0.84);
	}
	.sp-sw.on {
		background: rgb(255 255 255 / 0.14);
		border-color: #fff;
		color: #fff;
	}
	.sp-sw-dot {
		box-sizing: border-box;
		position: relative;
		width: 28px;
		height: 28px;
		border-radius: 50%;
		border: 2px solid rgb(255 255 255 / 0.3);
		box-shadow: inset 0 2px 4px rgb(255 255 255 / 0.3), 0 2px 4px rgb(0 0 0 / 0.45);
		flex-shrink: 0;
	}
	.sp-sw-dot i {
		position: absolute;
		right: -2px;
		bottom: -2px;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: #facc15;
		border: 1.5px solid #0e131c;
		box-sizing: border-box;
	}
	.sp-sw-lbl {
		flex-shrink: 0;
		font-size: 10.5px;
		font-weight: 700;
		line-height: 1.25;
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	@media (max-height: 740px) and (max-width: 767px) {
		.dpad {
			padding: 6px;
		}
		.dpad-cross {
			grid-template-columns: 40px 40px 40px;
			grid-auto-rows: 40px;
		}
		.dpad button {
			min-width: 40px;
			min-height: 40px;
		}
		.ab {
			padding: 7px 9px;
			gap: 11px;
		}
		.ab button {
			width: 50px;
			height: 50px;
			font-size: 16px;
		}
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
	.below-pad,
	.land-hud,
	.land-foot,
	.extras,
	.chat-sheet {
		display: none;
	}
	@media (max-width: 767px), (pointer: coarse) and (max-width: 1024px), (max-height: 500px) and (max-width: 960px) {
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
			padding: 0;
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
			gap: 6px;
			overflow: hidden;
		}
		.monitor-card {
			flex: 0 0 auto;
			width: 100%;
			padding: 0;
			gap: 0;
			background: none;
			border: 0;
			box-shadow: none;
		}
		.screen {
			min-width: 0;
			width: min(100%, 42dvh * 1.5);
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
		.mob-warn {
			display: inline-flex;
			align-items: center;
			gap: 5px;
			font-size: 0.7rem;
			font-weight: 700;
			letter-spacing: 0.05em;
			color: #facc15;
			margin-right: 2px;
		}
		.mob-warn i {
			width: 7px;
			height: 7px;
			border-radius: 50%;
			background: #facc15;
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
			height: 36px;
			flex-shrink: 0;
			box-sizing: border-box;
			padding: 0 10px;
			display: flex;
			align-items: center;
			gap: 6px;
			font-size: 0.8rem;
			border-bottom: 1px solid var(--rule);
			white-space: nowrap;
		}
		.info-row .m-btn {
			min-height: 26px;
			padding: 0 8px;
			font-size: 0.72rem;
		}
		.info-row .info-mini {
			width: 26px;
			padding: 0;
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
			flex: 0 0 auto;
			width: 100%;
			box-sizing: border-box;
			padding: 4px 10px 2px;
			display: flex;
			flex-direction: column;
			gap: 6px;
		}
		.s-party {
			width: 100%;
			box-sizing: border-box;
			list-style: none;
			margin: 0;
			padding: 4px 0 0;
			display: grid;
			grid-template-columns: repeat(6, minmax(0, 1fr));
			gap: 5px;
			flex-shrink: 0;
		}
		.below-pad {
			display: block;
			width: 100%;
			box-sizing: border-box;
			padding: 2px 10px max(8px, env(safe-area-inset-bottom));
			flex-shrink: 0;
		}
		.s-party li.s-empty {
			background: color-mix(in srgb, var(--sunk) 55%, transparent);
			border: 1px dashed color-mix(in srgb, var(--border) 70%, transparent);
			justify-content: center;
			min-height: 60px;
		}
		.s-party li.s-empty i {
			width: 16px;
			height: 16px;
			border-radius: 50%;
			border: 1.5px solid color-mix(in srgb, var(--border-strong) 65%, transparent);
			opacity: 0.45;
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
			flex: 1;
			min-height: 0;
			width: calc(100% - 16px);
			max-width: 26rem;
			border-radius: 14px 14px 24px 24px;
			align-content: space-between;
			gap: 4px;
			padding: 0 14px 12px;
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

	/* Landscape (Original Game Boy Advance AGB-001): rounded ergonomic shell in Solid or Atomic Clear,
	   sculpted curved L/R triggers at top corners, dark glossy screen lens bezel with PIBTENDO ADVANCE,
	   dedicated right-wing POWER/PING LEDs & 5 diagonal speaker slits, seamless D-pad left, separate
	   circular B/A sockets right, pill SELECT/START bottom-right, recessed 4-button micro-dock bottom-left. */
	@media (max-height: 500px) and (max-width: 960px) {
		.play {
			--info: 0px;
			padding: 0;
		}
		.stage-col {
			--btn-top: var(--shell-btn-top, #474a54);
			--btn-face: var(--shell-btn-face, #2c2f38);
			--btn-edge: rgb(0 0 0 / 0.44);
			--btn-ink: rgb(255 255 255 / 0.84);
			--dish-bg: linear-gradient(155deg, rgb(0 0 0 / 0.16) 0%, rgb(0 0 0 / 0.04) 55%, rgb(255 255 255 / 0.14) 100%);
			--dish-shadow: inset 0 2px 6px rgb(0 0 0 / 0.28), inset 0 -1px 1px rgb(255 255 255 / 0.24);
			--dish-border: rgb(0 0 0 / 0.14);
			--gba-well: rgb(0 0 0 / 0.16);
			--gba-well-rim: rgb(255 255 255 / 0.18);
			position: relative;
			overflow: hidden;
			display: grid;
			grid-template:
				'l game r' auto
				'dpad game ab' minmax(0, 1fr)
				'bl game br' auto
				/ 10.5rem minmax(0, 1fr) 10.5rem;
			gap: 4px 10px;
			align-items: center;
			padding: 0 10px max(8px, env(safe-area-inset-bottom)) 10px;
			box-sizing: border-box;
			border-radius: 22px;
			background:
				radial-gradient(ellipse 85% 42% at 50% 4%, rgb(255 255 255 / 0.24), transparent 64%),
				linear-gradient(
					155deg,
					color-mix(in srgb, var(--shell-body, var(--accent)) 90%, #fff) 0%,
					var(--shell-body, var(--accent)) 44%,
					color-mix(in srgb, var(--shell-body, var(--accent)) 82%, var(--shell-shade, var(--accent-shade))) 100%
				);
			box-shadow:
				inset 0 1px 0 rgb(255 255 255 / 0.44),
				inset 0 -5px 0 color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 88%, #000);
		}
		.stage-col.shell-dual:not(.shell-clear) {
			background:
				radial-gradient(ellipse 85% 42% at 50% 4%, rgb(255 255 255 / 0.24), transparent 64%),
				linear-gradient(90deg, var(--shell-body, var(--accent)) 0%, var(--shell-body, var(--accent)) 48%, var(--shell-body2, var(--shell-body)) 52%, var(--shell-body2, var(--shell-body)) 100%);
		}
		.stage-col.shell-clear {
			--btn-top: color-mix(in srgb, var(--shell-body, var(--accent)) 72%, rgb(255 255 255 / 0.34));
			--btn-face: color-mix(in srgb, var(--shell-body, var(--accent)) 56%, #0c1420);
			--btn-edge: color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 86%, #000);
			--btn-ink: rgb(255 255 255 / 0.92);
			--dish-bg: linear-gradient(155deg, rgb(255 255 255 / 0.14) 0%, rgb(0 0 0 / 0.14) 100%);
			--dish-shadow:
				inset 0 2px 7px rgb(0 0 0 / 0.38),
				0 0 0 1.5px color-mix(in srgb, var(--shell-body, var(--accent)) 46%, rgb(255 255 255 / 0.36));
			--dish-border: color-mix(in srgb, var(--shell-body, var(--accent)) 52%, rgb(255 255 255 / 0.52));
			--gba-well: color-mix(in srgb, var(--shell-body, var(--accent)) 44%, rgb(0 0 0 / 0.3));
			--gba-well-rim: color-mix(in srgb, var(--shell-body, var(--accent)) 50%, rgb(255 255 255 / 0.48));
			background:
				radial-gradient(ellipse 90% 48% at 50% 4%, rgb(255 255 255 / 0.24), transparent 64%),
				linear-gradient(
					165deg,
					color-mix(in srgb, var(--shell-body, var(--accent)) 74%, #101b28) 0%,
					color-mix(in srgb, var(--shell-body, var(--accent)) 60%, #09101a) 55%,
					color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 74%, #070d16) 100%
				);
			box-shadow:
				inset 0 0 0 1.5px color-mix(in srgb, var(--shell-body, var(--accent)) 56%, rgb(255 255 255 / 0.56)),
				inset 0 2px 12px rgb(255 255 255 / 0.16),
				inset 0 -5px 0 color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 78%, #000);
		}
		.stage-col.shell-clear.shell-dual {
			background:
				radial-gradient(ellipse 90% 48% at 50% 4%, rgb(255 255 255 / 0.24), transparent 64%),
				linear-gradient(
					90deg,
					color-mix(in srgb, var(--shell-body, var(--accent)) 72%, #0c1420) 0%,
					color-mix(in srgb, var(--shell-body, var(--accent)) 62%, #0a111c) 48%,
					color-mix(in srgb, var(--shell-body2, var(--shell-body)) 64%, #0a111c) 52%,
					color-mix(in srgb, var(--shell-body2, var(--shell-body)) 72%, #070d16) 100%
				);
		}
		.stage-col.shell-clear .gba-mold {
			display: block;
			position: absolute;
			inset: 0;
			width: 100%;
			height: 100%;
			color: #040912;
			opacity: 0.68;
			pointer-events: none;
			z-index: 0;
		}
		/* AGB-001 upper-right POWER (green = Live) + PING (yellow = Brain ping) LEDs */
		.gba-leds {
			position: absolute;
			top: 46px;
			right: 18px;
			z-index: 2;
			display: inline-flex;
			align-items: center;
			gap: 5px;
			pointer-events: none;
		}
		.gba-led-lbl {
			font-family: var(--font-display);
			font-size: 7.5px;
			font-weight: 800;
			letter-spacing: 0.1em;
			color: rgb(0 0 0 / 0.44);
			text-shadow: 0 1px 0 rgb(255 255 255 / 0.24);
		}
		.stage-col.shell-clear .gba-led-lbl {
			color: rgb(255 255 255 / 0.5);
			text-shadow: 0 1px 2px rgb(0 0 0 / 0.5);
		}
		.gba-leds i {
			width: 6px;
			height: 6px;
			border-radius: 50%;
			background: rgb(0 0 0 / 0.36);
			box-shadow: inset 0 1px 1px rgb(0 0 0 / 0.5);
			transition: background 90ms ease, box-shadow 90ms ease;
		}
		.gba-leds .led-live.on {
			background: #4ade80;
			box-shadow: 0 0 7px rgb(74 222 128 / 0.9), 0 0 2px #fff;
		}
		.gba-leds .led-ping.on {
			background: #facc15;
			box-shadow: 0 0 8px rgb(250 204 21 / 0.95), 0 0 2px #fff;
		}
		/* AGB-001 signature 5 diagonal speaker slits on the lower-right wing */
		.gba-speaker {
			position: absolute;
			right: 22px;
			bottom: 82px;
			z-index: 1;
			display: flex;
			gap: 5px;
			transform: rotate(-28deg);
			pointer-events: none;
		}
		.gba-speaker i {
			width: 3px;
			height: 22px;
			border-radius: 999px;
			background: rgb(0 0 0 / 0.46);
			box-shadow: 1px 0 0 rgb(255 255 255 / 0.18);
		}
		.gba-speaker i:nth-child(1),
		.gba-speaker i:nth-child(5) {
			height: 15px;
			align-self: center;
		}
		.gba-speaker i:nth-child(2),
		.gba-speaker i:nth-child(4) {
			height: 19px;
			align-self: center;
		}
		.monitor-card {
			position: relative;
			z-index: 2;
			grid-area: game;
			align-self: stretch;
			min-height: 0;
			container-type: size;
			justify-content: space-between;
			margin: 5px 0 3px;
			background: linear-gradient(180deg, #1b2028 0%, #0b0e13 24%, #090c10 100%);
			border-radius: 14px 14px 18px 18px;
			padding: 4px 8px 3px;
			border: 1.5px solid rgb(0 0 0 / 0.62);
			box-shadow:
				inset 0 1px 0 rgb(255 255 255 / 0.14),
				inset 0 2px 12px rgb(0 0 0 / 0.85),
				0 1px 0 rgb(255 255 255 / 0.26);
		}
		.monitor-card.composing {
			z-index: 40;
		}
		.land-hud {
			width: min(100cqw, (100cqh - 52px) * 1.5);
			height: 22px;
			flex-shrink: 0;
			display: flex;
			align-items: center;
			gap: 8px;
			padding: 0 2px;
			box-sizing: border-box;
			font-size: 0.7rem;
			color: var(--text-2);
			white-space: nowrap;
		}
		.lh-loc {
			display: inline-flex;
			align-items: center;
			gap: 4px;
			min-width: 0;
			flex-shrink: 1;
		}
		.lh-emb {
			--s: 14px;
		}
		.lh-mid {
			flex: 1;
			min-width: 0;
			display: flex;
			align-items: center;
			justify-content: flex-start;
		}
		.lh-mid :global(.foe-chip) {
			min-height: 20px;
			max-width: 240px;
			padding: 1px 8px 1px 2px;
			gap: 5px;
			font-size: 0.68rem;
		}
		.lh-mid :global(.foe-chip .sprite) {
			--s: 18px !important;
		}
		.lh-nuz {
			display: inline-flex;
			align-items: center;
			gap: 5px;
			min-width: 0;
			max-width: 100%;
			color: var(--text-2);
			text-decoration: none;
			font-size: 0.68rem;
		}
		.lh-nuz .nuz-badge {
			font-size: 0.56rem;
			padding: 0 4px;
		}
		.lh-turf {
			justify-self: end;
			flex-shrink: 0;
			font-size: 0.7rem;
			color: var(--text-2);
		}
		.lh-turf b {
			color: var(--text);
		}
		.land-foot {
			width: min(100cqw, (100cqh - 52px) * 1.5);
			height: 22px;
			flex-shrink: 0;
			display: grid;
			grid-template-columns: 1fr auto 1fr;
			align-items: center;
			gap: 8px;
			padding: 0 2px;
			box-sizing: border-box;
			font-size: 0.7rem;
			color: var(--text-2);
			white-space: nowrap;
		}
		.gba-lens-logo {
			justify-self: center;
			display: flex;
			align-items: center;
			justify-content: center;
			opacity: 0.72;
			pointer-events: none;
			filter: drop-shadow(0 1px 1px rgb(0 0 0 / 0.85));
		}
		.gba-lens-logo svg {
			display: block;
			height: 11px;
			width: auto;
		}
		.land-party {
			list-style: none;
			margin: 0;
			padding: 0;
			display: flex;
			align-items: center;
			gap: 4px;
		}
		.land-party li {
			display: flex;
			flex-direction: column;
			align-items: center;
			width: 22px;
		}
		.land-party img {
			width: 18px;
			height: 18px;
			image-rendering: pixelated;
			display: block;
		}
		.land-party .lp-hp {
			width: 100%;
			height: 2.5px;
			border-radius: 999px;
			background: rgb(255 255 255 / 0.14);
			overflow: hidden;
		}
		.land-party .lp-hp span {
			display: block;
			height: 100%;
			border-radius: 999px;
		}
		.land-party .lp-hp .ok {
			background: var(--hp-ok);
		}
		.land-party .lp-hp .mid {
			background: var(--hp-mid);
		}
		.land-party .lp-hp .low {
			background: var(--hp-low);
		}
		.gba-word {
			fill: url(#gba-foil);
			font-family: var(--font-display);
			font-size: 14.2px;
			font-weight: 900;
			font-style: italic;
			letter-spacing: 0.03em;
		}
		.screen {
			width: min(100cqw, (100cqh - 52px) * 1.5);
		}
		/* Hide all portrait-only & SP-only elements with high specificity so nothing leaks into landscape */
		.mob-bar,
		.info-row,
		.strip,
		.below-pad,
		.s-party,
		.pad .sp-hinge,
		.pad .sp-leds,
		.pad .sp-light,
		.pad .sp-speaker,
		.pad .pad-mold,
		.pad.clear .pad-mold {
			display: none;
		}
		.pad,
		.shoulders {
			display: contents;
		}
		/* Sculpted AGB-001 curved shoulder bumpers flush at top-left & top-right corners */
		.shoulders button {
			z-index: 2;
			width: auto;
			height: 34px;
			min-height: 34px;
			margin: 0;
			background: linear-gradient(180deg, #e1e5ec 0%, #b8bfc9 64%, #9da4b0 100%);
			color: #2b3039;
			text-shadow: 0 1px 0 rgb(255 255 255 / 0.65);
			border: 1px solid rgb(0 0 0 / 0.24);
			border-top: 0;
			box-shadow:
				inset 0 1px 0 rgb(255 255 255 / 0.78),
				0 3px 5px rgb(0 0 0 / 0.24);
		}
		.pad.clear .shoulders button {
			background: linear-gradient(
				180deg,
				color-mix(in srgb, var(--shell-body, var(--accent)) 36%, rgb(242 248 255 / 0.66)) 0%,
				color-mix(in srgb, var(--shell-body, var(--accent)) 54%, rgb(156 174 204 / 0.44)) 100%
			);
			color: rgb(255 255 255 / 0.94);
			text-shadow: 0 1px 2px rgb(0 0 0 / 0.45);
			border-color: color-mix(in srgb, var(--shell-body, var(--accent)) 45%, rgb(255 255 255 / 0.48));
		}
		.shoulders button::after {
			inset: 0 0 -10px;
		}
		.shoulders button:first-child {
			grid-area: l;
			margin-left: -10px;
			border-left: 0;
			border-radius: 22px 6px 18px 4px;
		}
		.shoulders button:last-child {
			grid-area: r;
			margin-right: -10px;
			border-right: 0;
			border-radius: 6px 22px 4px 18px;
		}
		/* Tight AGB-001 circular recess around our seamless 1-piece rocking cross */
		.dpad {
			grid-area: dpad;
			justify-self: center;
			padding: 6px;
			z-index: 2;
		}
		.dpad-cross {
			grid-template-columns: 44px 44px 44px;
			grid-auto-rows: 44px;
		}
		.pad .dpad button {
			min-width: 44px;
			min-height: 44px;
		}
		/* Authentic Original GBA B & A: separate circular recessed sockets (no SP oval dish!) */
		.ab {
			grid-area: ab;
			justify-self: center;
			align-self: center;
			margin-top: -12px;
			gap: 18px;
			padding: 0;
			background: none;
			border: 0;
			box-shadow: none;
			transform: rotate(-14deg);
			z-index: 2;
		}
		.ab button {
			width: 56px;
			height: 56px;
			transform: rotate(14deg);
			box-shadow:
				0 0 0 5px var(--gba-well),
				0 0 0 6.5px var(--gba-well-rim),
				0 3px 0 rgb(0 0 0 / 0.34),
				inset 0 1.5px 1px rgb(255 255 255 / 0.3);
		}
		.pad.clear .ab button {
			box-shadow:
				0 0 0 5px var(--gba-well),
				0 0 0 6.5px var(--gba-well-rim),
				0 3px 0 rgb(0 0 0 / 0.38),
				inset 0 2px 3px rgb(255 255 255 / 0.38);
		}
		.ab button.held {
			transform: rotate(14deg) translateY(2px) scale(0.95);
			box-shadow:
				0 0 0 5px var(--gba-well),
				0 0 0 6.5px var(--gba-well-rim),
				0 1px 0 rgb(0 0 0 / 0.34),
				inset 0 3px 6px rgb(0 0 0 / 0.45);
		}
		/* Bottom-right: authentic AGB-001 sculpted rubber pill capsules for SELECT & START (centered inside the NES plate) */
		.menu {
			grid-area: br;
			display: flex;
			justify-content: center;
			gap: 18px;
			margin-top: 0;
			margin-bottom: 0;
			transform: translate(-5px, -21px);
			z-index: 2;
		}
		.sp-sys {
			gap: 7px;
		}
		.pad .menu button {
			width: 44px;
			height: 15px;
			min-width: 44px;
			min-height: 15px;
			border-radius: 999px;
			background: linear-gradient(180deg, var(--btn-top) 0%, var(--btn-face) 100%);
			box-shadow:
				0 0 0 3px var(--gba-well),
				0 0 0 4px var(--gba-well-rim),
				0 2px 2px rgb(0 0 0 / 0.34),
				inset 0 1px 0 rgb(255 255 255 / 0.28);
		}
		.pad.clear .menu button {
			box-shadow:
				0 0 0 3px var(--gba-well),
				0 0 0 4px var(--gba-well-rim),
				0 2px 3px rgb(0 0 0 / 0.38),
				inset 0 1px 1px rgb(255 255 255 / 0.4);
		}
		.pad .menu button::after {
			inset: -14px -4px;
			border-radius: 999px;
		}
		/* Bottom-left: clean recessed 4-button micro-dock (Menu, Chat, Fast 4×, Shell/Atomic) */
		.extras {
			grid-area: bl;
			position: relative;
			z-index: 2;
			display: inline-flex;
			justify-self: center;
			align-items: center;
			gap: 5px;
			padding: 4px 6px;
			border-radius: 999px;
			transform: translateY(-21px);
			background: rgb(0 0 0 / 0.18);
			border: 1px solid rgb(255 255 255 / 0.14);
			box-shadow: inset 0 2px 5px rgb(0 0 0 / 0.26);
		}
		.extras .x-menu {
			display: inline-flex;
		}
		.extras button {
			position: relative;
			width: 31px;
			height: 31px;
			min-height: 31px;
			padding: 0;
			border-radius: 50%;
			justify-content: center;
			background: linear-gradient(180deg, var(--btn-top) 0%, var(--btn-face) 100%);
			border: 1px solid var(--btn-edge);
			color: var(--btn-ink);
			box-shadow:
				inset 0 1px 0 rgb(255 255 255 / 0.24),
				0 2px 0 rgb(0 0 0 / 0.28);
		}
		.extras .x-shell.open {
			color: #fff;
			border-color: rgb(255 255 255 / 0.72);
			box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 55%, transparent);
		}
		.x-fast[aria-pressed='true'] {
			transform: translateY(1.5px) scale(0.93);
			background: linear-gradient(180deg, color-mix(in srgb, var(--btn-face) 78%, #000) 0%, var(--btn-face) 100%);
			border-color: rgb(0 0 0 / 0.55);
			color: #fff;
			box-shadow:
				inset 0 3px 6px rgb(0 0 0 / 0.65),
				inset 0 -1px 0 rgb(255 255 255 / 0.14);
		}
		/* In landscape, center the shell picker dead-center with 5 columns so all editions fit cleanly without cut-off rows */
		.shell-backdrop {
			place-items: center;
			padding: 10px;
		}
		.shell-pop {
			width: min(440px, calc(100vw - 32px));
			max-height: calc(100dvh - 20px);
			padding: 10px 12px;
			gap: 8px;
		}
		.sp-swatches {
			grid-template-columns: repeat(5, minmax(0, 1fr));
			gap: 6px;
		}
		.sp-sw {
			min-height: 58px;
			padding: 6px 4px;
			gap: 4px;
		}
		.sp-sw-dot {
			width: 26px;
			height: 26px;
		}
		.chat-sheet[open] {
			height: 90svh;
			height: 90dvh;
		}
		.x-chat .count {
			position: absolute;
			top: -5px;
			right: -5px;
			min-width: 18px;
			height: 18px;
			font-size: 10px;
		}
	}
</style>
