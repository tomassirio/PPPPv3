<script lang="ts">
	import { inkOf } from '#lib/tones.svelte.ts';
	import DynMark from '#lib/DynMark.svelte';
	import Ink, { inkSwap } from '#lib/Ink.svelte';
	import { onMount, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ask } from '#lib/confirm.ts';
	import * as brain from '#lib/api.ts';
	import { type Ghost, type Side } from '#lib/api.ts';
	import { W, H, streamBadge } from '#lib/screen.ts';
	import { playSession } from '#lib/console.svelte.ts';
	import { music } from '#lib/music.svelte.ts';
	import { listenKeyboard, listenGamepads, type Button } from '#lib/input.ts';
	import { codeToButton, loadPrefs, resolveShell, savePrefs, SHELLS, shellVars, type Plastic, type Prefs, type ShellGroup, type ShellId } from '#lib/prefs.ts';
	import Casing from '#lib/Casing.svelte';
	import LensLogo from '#lib/LensLogo.svelte';
	import WarInk from '#lib/WarInk.svelte';
	import WarNum from '#lib/WarNum.svelte';
	import { war } from '#lib/war.svelte.ts';
	import Pad from '#lib/Pad.svelte';
	import { gameName, initials, sideName } from '#lib/names.ts';
	import BubbleNotice from '#lib/BubbleNotice.svelte';
	import { alertHref, badge as countBadge, giftsWaitingLine } from '#lib/alerts.ts';
	import { HANDHELD, LANDSCAPE, handheld } from '#lib/handheld.svelte.ts';
	import { icons } from '#lib/icons.ts';
	import { alertNews, bubbleOf, chatAt, zoneNews, type ChatEvent } from '#lib/chat.ts';
	import { heldBy, holderChip, mapShare, stoodIn, verdict } from '#lib/turf.ts';
	import TierUp from '#lib/TierUp.svelte';
	import { ladder, rankOf, tierUp, type TierUp as Climb } from '#lib/tiers.ts';
	import Buddy from '#lib/Buddy.svelte';
	import Ghosts from '#lib/Ghosts.svelte';
	import { live } from '#lib/live.svelte.ts';
	import NuzBadge from '#lib/NuzBadge.svelte';
	import WhatNow from '#lib/WhatNow.svelte';
	import ZoneStrip from '#lib/ZoneStrip.svelte';
	import Earned from '#lib/Earned.svelte';
	import TeamCard from '#lib/TeamCard.svelte';
	import HelpMarks from '#lib/HelpMarks.svelte';
	import BattleAdvice from '#lib/BattleAdvice.svelte';
	import BattleFoe from '#lib/BattleFoe.svelte';
	import MoveLearning from '#lib/MoveLearning.svelte';
	import GameOver from '#lib/GameOver.svelte';
	import { guide, toggleGuide } from '#lib/whatnow.svelte.ts';
	import { opensItself } from '#lib/whatnow.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { onTile } from '#lib/ground.ts';
	import { buzz, tickable } from '#lib/haptics.ts';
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
	import { flip } from 'svelte/animate';
	import { effects } from '#lib/calm.svelte.ts';
	import { areaLine } from '#lib/nuzlocke.ts';
	import MonVitals from '#lib/MonVitals.svelte';
	import MonStats from '#lib/MonStats.svelte';
	import { ailment, hpClass, hpPct, monKeys } from '#lib/party.ts';
	import PlaySide from '#lib/PlaySide.svelte';
	import { fold, folds } from '#lib/folds.svelte.ts';
	import LinkPanel from '#lib/LinkPanel.svelte';
	import InvasionIntro, { type Fighter } from '#lib/InvasionIntro.svelte';

	let canvas: HTMLCanvasElement;
	// A USOABDNTT game over: the Game over sequence over the screen, then the layout sends the tab on.
	let dying = $state(false);
	$effect(() => {
		if (!live.gameOver) return;
		live.gameOver = false;
		dying = true;
		releaseAll();
		playSession.disconnect(false);
	});
	const status = $derived(playSession.status);
	let quiet = $state(0); // ms since last video or audio, every second
	const badge = $derived(dying ? null : streamBadge(status, quiet));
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
	const closed = $derived(playSession.closed);
	const speaker = playSession.speaker;
	let prefs = $state<Prefs>(loadPrefs());

	function toggleMute() {
		prefs = { ...prefs, muted: !prefs.muted };
		savePrefs(prefs);
		if (!prefs.muted) {
			speaker.start();
			music.unlock();
		}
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

	let run = $state<brain.Run | null>(playSession.run);
	// USOABDNTT: the Here card's area line. The brain pushes it on change (live.nuzlocke); the start is read once.
	let nuzStart = $state<brain.AreaStatus | null>(null);
	$effect(() => {
		if (me.mode === 'nuzlocke') brain.nuzlocke().then((v) => (nuzStart = v?.run.active && !v.run.clearedAt ? v.status : null), () => {});
	});
	const nuz = $derived(me.mode === 'nuzlocke' ? (live.nuzlocke?.status ?? nuzStart) : null);
	const shellStyle = $derived(resolveShell(prefs.shell, prefs.plastic, run?.side ?? null));
	let progress = $state<brain.Progress | null>(null);
	let turf = $state<brain.Turf | null>(null);
	let scores = $state<brain.ScoreRow[]>([]);
	let activity = $state<brain.Alert[]>([]);
	let now = $state(Date.now());
	let chatUnread = $state(0);
	// On a phone the cards leave /play and chat opens in a bottom sheet from the pad (UX pass chunk 2).
	const phone = new MediaQuery(HANDHELD);
	const land = new MediaQuery(LANDSCAPE); // the handheld lies on its side: the GBA, not the SP
	let askDock = $state<HTMLElement>(); // where the Cable Club's invites and invasions show on a desktop (Asks)
	let chatSheet: HTMLDialogElement | undefined = $state();
	let sheetOpen = $state(false);
	function openChat() {
		sheetOpen = true;
		chatUnread = 0;
		if (!chatSheet?.open) chatSheet?.showModal();
	}
	// The chat panel is in sight: what comes is read.
	const chatOpen = $derived(!folds.chat && !phone.current);
	$effect(() => {
		if (chatOpen) chatUnread = 0;
	});
	// An alert's link (/play?chat=…) opens the chat panel (on a phone, the sheet) where it points.
	const chatLink = $derived(chatAt(page.url.searchParams));
	$effect(() => {
		if (!chatLink) return;
		untrack(() => fold('chat', false));
		chatUnread = 0;
		if (untrack(() => phone.current)) openChat();
	});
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
	// The folded chat's bar: the newest line you can see.
	let lastLine = $state<brain.Line | null>(null);
	const newer = (l: brain.Line | undefined) => l && (!lastLine || l.id > lastLine.id) && (lastLine = l);

	const mePib = $derived(live.hello?.me.pib ?? null);
	const myRow = $derived(mePib !== null ? (scores.find((r) => r.pib === mePib) ?? null) : null);
	// The tier-up moment: once per grade a run reaches (the brain keeps what it showed, run.tierSeen);
	// marked once it has played 1.5 s (or is closed), so a reload after that never plays it twice.
	// Several at once: the highest step plays. A report that is on goes first.
	const tier = $state<{ climb: Climb | null; mark?: ReturnType<typeof setTimeout> }>({ climb: null });
	$effect(() => {
		const t = run && myRow && !tier.climb && !music.onShow ? tierUp(run.tierSeen, myRow.grade) : null;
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
	let standing = $state<{ zone: string; off: boolean } | null>(playSession.standing);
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
	let zoneName = $state(playSession.zoneName);
	const locationLabel = $derived(
		(standing && !standing.off && zoneName) || myRow?.where.zone || (live.here?.map ? live.here.map.replace(/_/g, ' ') : run ? `Team ${run.side === 'magma' ? 'Magma' : 'Aqua'}` : 'Hoenn')
	);
	// Nowhere yet: the title screen, or the professor still asking who you are.
	const nowhere = $derived(!standing && !myRow?.where.zone && !live.here?.map);
	// After the name, as the zone sign in the game: who holds where the Pib stands.
	// Phones: the strip under the pad changes kind under a wave of ink, as the dynamic panel does.
	// foe2: a double's two living foes (the chip splits), its own kind so the change gets a wave.
	const stripKind = $derived(guide.open ? 'whatnow' : live.learn ? 'learn' : live.foe ? ((live.foe.foes?.length ?? 0) > 1 ? 'foe2' : 'foe') : link.session ? 'link' : 'here');
	const strip = inkSwap(() => stripKind);
	const stripHolder = $derived(hereZone && !standing?.off ? holderChip(hereZone).side : null);
	const stripTint = $derived(
		({ whatnow: 'var(--accent)', learn: 'var(--gold)', foe: '#8d7a6b', foe2: '#8d7a6b', link: '#4f8df5' } as Record<string, string>)[stripKind] ??
			(stripHolder ? `var(--${stripHolder})` : 'var(--border-strong)')
	);
	const heldHere = $derived(hereZone && !standing?.off ? heldBy(hereZone) : null);

	const loadNames = () => brain.dex().then((d) => (species = d.species), () => {});
	// A species the Pokédex hides until a report shows it held (a gift just landed) asks again each poll.
	// ponytail: the whole list every 30 s while one stays unnamed; a per-species name call if that weighs.
	const loadProgress = () =>
		brain.progress().then((p) => {
			progress = p;
			asked = true;
			pulseBrain();
			if (names.length && p?.party.some((m) => !m.egg && !names[m.dex - 1])) loadNames();
		}, () => {});
	const party = $derived(live.party ?? progress?.party ?? []);
	const partyKeys = $derived(monKeys(party));
	let asked = $state(false); // progress was read, if there is any
	const fresh = $derived(asked && party.length === 0);
	let statsOf = $state<string | null>(null); // the Pokémon whose stats are open (MonStats)
	function showStats(i: number) {
		releaseAll(); // a key held down now would never be let go: the window takes the keyboard
		statsOf = monKeys(party.filter((m) => !m.egg))[party.slice(0, i).filter((m) => !m.egg).length];
	}
	const isOut = (m: brain.Progress['party'][number] | null) => m?.personality !== undefined && !!live.foe?.out?.includes(m.personality);
	const isHover = (m: brain.Progress['party'][number] | null) => !!live.hover && m?.personality === live.hover;
	// The phone strip's six. Not inline in its #each: Svelte then never updated a row whose key stayed.
	const slots = $derived(Array.from({ length: 6 }, (_, i) => party[i] ?? null));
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
	const loadAlerts = () => brain.alerts().then((a) => (activity = a.alerts), () => {});
	$effect(() => {
		if (live.ring) untrack(loadAlerts); // an alert just came: the log shows it now
	});
	// The chat log's events: zones that changed hands at the latest tick, the bell's news, gifts landed.
	let zoneEvents = $state<ChatEvent[]>([]);
	const nextTick = $derived(turf?.nextTick);
	$effect(() => {
		if (nextTick) brain.report().then((r) => (zoneEvents = r ? zoneNews(r) : []), () => {});
	});
	const events = $derived([...zoneEvents, ...alertNews(activity, alertHref), ...live.landed]);
	const loadWorld = () => {
		now = Date.now();
		brain.turf().then((t) => (turf = t), () => {});
		brain.scoreboard('', 'score').then((s) => (scores = s), () => {});
		loadCard();
		loadAlerts();
		if (standing) loadShare(standing.zone);
	};
	// Points you win: Earned crosses the strip (the title bar on a desktop, a sum on a phone's side), those within one
	// moment added up. Time spent in a zone pays a little every few minutes: that only pops over the bar's logo.
	let earned = $state<{ points: number; source: string; zone: string; key: number } | null>(null);
	let turfPulse = $state<{ sum: number; key: number } | null>(null);
	let earnedOff: ReturnType<typeof setTimeout> | undefined;
	let lastEarned = live.earned?.n; // before this page: not news
	$effect(() => {
		const e = live.earned;
		if (!e || e.n === lastEarned) return;
		lastEarned = e.n;
		untrack(() => {
			turfPulse = { sum: (turfPulse?.sum ?? 0) + e.points, key: e.n };
			if (e.source !== 'presence') {
				earned = { points: (earned?.points ?? 0) + e.points, source: e.source, zone: e.zone, key: earned?.key ?? e.n };
				clearTimeout(earnedOff);
				earnedOff = setTimeout(() => (earned = null), 3000);
				buzz(40);
			}
			pointsLanded();
		});
	});
	onMount(() => () => clearTimeout(earnedOff));
	// untracked: effects say things too, and must not run again when the stack moves
	const say = (title: string) => untrack(() => live.bubble({ kind: 'note', title, line: '', action: '', href: null }));
	// The Here card reads its zone again.
	function pointsLanded() {
		brain.turf().then((t) => (turf = t), () => {});
		if (standing) loadShare(standing.zone);
	}
	function toast(text: string) {
		say(text);
		pointsLanded();
	}

	function send(b: Button, down: boolean) {
		if (playSession.send(b, down)) {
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
	$effect(() => {
		const line = giftsLine;
		if (line) say(line);
	});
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

	let buddy = $state<ReturnType<typeof Buddy>>();
	const holdA = new HoldA(
		() => !!(live.here?.you.ow && live.here.you.free) && !adjacentEnemy && !invadePrompt,
		() => {
			releaseAll(); // release all held buttons so nothing stays stuck behind the composer
			buzz(30); // longer than a button's
			composing = true;
		}
	);
	function noteLeft() {
		composing = false;
		toast('Note left');
	}

	function press(b: Button, down: boolean) {
		speaker.start(); // sound may start only from a gesture
		music.unlock();
		if (!down) {
			holdA.press(b, false);
			return send(b, false); // a release always reaches the game: nothing stays held behind the box or the composer
		}
		if (dying) return;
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
		if (b === 'a') buddy?.talk(); // facing it; the game gets its A too: that tile has nothing else to say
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
		if (dying || (on && inInvasionBattle)) return;
		fast = on;
		globalThis.localStorage?.setItem(FAST_KEY, on ? '1' : '0');
		speaker.start();
		playSession.setFast(on);
	}
	$effect(() => {
		speaker.setFastEffects(prefs.fastEffects);
		speaker.setFastMusic(fast && !inInvasionBattle && prefs.fastMusic);
	});
	$effect(() => {
		void [music.duckPlay, music.onShow];
		playSession.syncDuck();
	});

	function connect() {
		if (!run) return;
		fast = wantFast();
		inInvasionBattle = false;
		invasionLeftOverworld = false;
		clearInvasionIntro();
		playSession.ensureConnected(run, fast, true);
	}

	onMount(() => {
		let gone = false;
		fast = wantFast();
		playSession.attach(canvas, {
			onPulse: pulseBrain,
			onToast: toast,
			onStanding: (s, name) => {
				standing = s;
				zoneName = name;
			},
			isDying: () => dying
		});
		if (playSession.run) {
			run = playSession.run;
			playSession.ensureConnected(playSession.run, fast, false);
		}
		loadNames();
		loadProgress();
		loadWorld();
		brain.chatHistory('log').then((p) => newer(p[0]), () => {});
		const offChat = live.listen((m) => {
			if (m.t === 'line') {
				newer(m);
				const meId = live.hello?.me.pib;
				if (meId !== undefined && bubbleOf(m, meId) === 'edge') {
					const dm = m.ch === 'dm';
					const where = m.ch === 'dm' ? 'DM' : m.ch === 'team' ? 'Team' : m.ch === 'all' ? 'Everyone' : 'nearby';
					live.bubble({
						kind: 'line',
						lineId: m.id,
						side: m.from.side,
						title: `${m.from.handle} · ${where}`,
						line: m.text,
						action: 'Reply',
						href: alertHref({ kind: dm ? 'dm' : 'mention', ref: dm ? `dm:${m.from.pib}` : `${m.ch}:${m.id}` })
					});
				}
			} else if (m.id === lastLine?.id) lastLine = null; // ponytail: a deleted newest line leaves the bar without it until the next one
			if (m.t === 'line' && !(sheetOpen || chatOpen)) chatUnread++;
		});
		const syncPrefs = () => (prefs = loadPrefs());
		addEventListener('storage', syncPrefs);
		addEventListener('pppp:audio-prefs', syncPrefs);
		brain.me().then((p) => (admin = p?.role === 'admin'), () => {});
		// No run yet: there is no Game Boy to play; pick a side first. Connect only once there is one.
		brain.run().then((r) => {
			if (gone) return;
			if (r) {
				run = r;
				playSession.ensureConnected(r, fast, false);
			} else {
				playSession.disconnect();
				goto('/start', { replaceState: true });
			}
		}, () => {
			if (!gone && !playSession.ready) {
				playSession.status = 'closed';
				playSession.closed = { title: 'Lost the connection', line: 'Check your network, then reconnect.' };
			}
		});
		const stale = setInterval(() => {
			now = Date.now();
			quiet = now - playSession.lastData;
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
			if (status === 'closed' && run && !dying) connect();
		};
		const onOnline = () => {
			if (!document.hidden && status === 'closed' && run && !dying) connect();
		};
		document.addEventListener('visibilitychange', onVisible);
		addEventListener('blur', releaseAll);
		addEventListener('online', onOnline);
		// Keys and gamepads press the pad's buttons too, so a phone with a keyboard sees what it presses.
		const shown = (b: Button, down: boolean) => {
			held[b] = down;
			press(b, down);
		};
		const offKeys = listenKeyboard((b, down) => (composing && down) || shown(b, down), codeToButton(prefs.keymap)); // the composer reads the keyboard itself
		const space = (e: KeyboardEvent) => {
			if (e.code !== 'Space' || composing || e.metaKey || e.ctrlKey || e.altKey || (e.target as Element).closest?.('a, input, dialog, button:not(.pad button)')) return;
			e.preventDefault();
			if (!e.repeat) setFast(!fast);
		};
		addEventListener('keydown', space);
		const offPads = listenGamepads(shown, prefs.padmap);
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
			removeEventListener('storage', syncPrefs);
			removeEventListener('pppp:audio-prefs', syncPrefs);
			offKeys();
			removeEventListener('keydown', space);
			offPads();
			playSession.detach();
		};
	});

	// On-screen pad: tracks held buttons for tactile feedback; each action button follows its own
	// pointer so several can be held at once, while the D-pad supports sliding your thumb across
	// directions without lifting (with subtle angular hysteresis so 45° slides don't chatter).
	let held = $state<Partial<Record<Button, boolean>>>({});
	function releaseAll() {
		for (const b of Object.keys(held) as Button[]) {
			if (held[b]) {
				held[b] = false;
				press(b, false);
			}
		}
	}
	/** The finger stays the button's wherever it slides. On an iPhone the switch over it (tickable) has the finger, and must keep it to tick. */
	function take(el: HTMLElement, e: PointerEvent) {
		if (e.target instanceof HTMLInputElement) return;
		e.preventDefault();
		el.setPointerCapture(e.pointerId);
	}
	function hold(b: Button) {
		return (el: HTMLElement) => {
			let pid: number | null = null;
			const bare = tickable(el);
			const down = (e: PointerEvent) => {
				if (pid !== null) return;
				pid = e.pointerId;
				take(el, e);
				held[b] = true;
				buzz();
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
				bare();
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
		const bare = tickable(el);
		const setDir = (next: typeof active) => {
			if (next === active) return;
			if (active) {
				held[active] = false;
				press(active, false);
			}
			active = next;
			if (active) {
				held[active] = true;
				buzz();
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
			if (pid !== null) return;
			pid = e.pointerId;
			take(el, e);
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
			bare();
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
		if (me.mode === 'nuzlocke') guide.open = false; // not theirs
		else if (opensItself(me.mode, live.whatNow, guide.closed)) guide.open = true;
	});

</script>

{#snippet icon(d: string, size = 20)}
	<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

{#snippet gain()}
	{#if turfPulse}{#key turfPulse.key}<span class="turf-pulse num" onanimationend={() => (turfPulse = null)}>+{turfPulse.sum.toFixed(1)}</span>{/key}{/if}
{/snippet}

<!-- The bar's name plate; points you just earned pop over it. -->
{#snippet lens()}
	<span class="lens" class:hit={turfPulse && !earned}><LensLogo word="PPPP" />{#if !earned}{@render gain()}{/if}</span>
{/snippet}

{#snippet helpButton()}
	<button type="button" class="m-btn help-btn" class:asking={helpOpen} aria-pressed={helpOpen} title={helpOpen ? 'Teammates can tap and draw on your screen. Done ends it.' : 'Ask your side for help: they can draw on your screen'} onclick={toggleHelp}>
		{#if helpOpen}<i aria-hidden="true"></i>Asking for help · <b>Done</b>{:else}Help me{/if}
	</button>
{/snippet}

<main class="play">
	<!-- Column 1: Game stage (one bar with the place and the controls, the screen, the party; phones: the pad) -->
	<section
		class="stage-col"
		class:shell-clear={shellStyle.clear}
		style={shellVars(shellStyle)}
		aria-label="Game"
	>
		{#if land.current}<Casing shell={shellStyle} live={status === 'playing' && !badge} ping={brainPing} />{/if}
		<header class="loc-bar">
			{#if earned && run && !phone.current}{#key earned.key}<Earned {...earned} side={run.side} small />{/key}{/if}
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
			{@render lens()}
			{#if me.mode === 'rookie'}
				<button type="button" class="m-btn" class:on={guide.open} aria-pressed={guide.open} onclick={() => toggleGuide(live.whatNow?.step)}>
					{@render icon(icons.help, 16)}What now
				</button>
				{@render helpButton()}
			{/if}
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
		</header>

		<div class="monitor-card" class:framed={!phone.current} class:composing>
			<!-- Landscape: the whole bezel is the war bar, its front running behind the screen. -->
			<div class="land-war" aria-hidden="true">
				<WarInk edge={9} cell={3} quiet />
				{#if war.moment}{#key war.moment.n}<span class="land-glow" data-kind={war.moment.kind} data-mine={war.moment.side} class:big={war.moment.lead}></span>{/key}{/if}
			</div>
			<!-- Landscape-only slim HUD bar integrated into the top of the dark GBA lens bezel: dynamic encounter/nuzlocke left, live party right -->
			<div class="land-hud">
				<span class="lh-mid">
					{#if live.learn}
						<MoveLearning mode="chip" />
					{:else if live.foe}
						<BattleFoe mode="chip" />
					{:else if link.session}
						<button type="button" class="lh-nuz link-chip" onclick={() => (linkOpen = true)}><span class="nuz-badge">Linked</span><span class="s-text">{linkedWith}</span></button>
					{:else if nuz?.kind}
						<a class="lh-nuz" href="/nuzlocke" aria-label="Nuzlocke: {areaLine(nuz)}"><NuzBadge status={nuz} small /></a>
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
						{#each party as mon, i (partyKeys[i])}
							{@const pct = hpPct(mon)}
							<li class:fainted={ailment(mon) === 'FNT'} class:out={isOut(mon)} class:hov={isHover(mon)} animate:flip={{ duration: effects.calm ? 0 : 400 }} title="{mon.egg ? 'Egg' : `${names[mon.dex - 1] || `No. ${mon.dex}`} Lv ${mon.level} (${pct}% HP)${ailment(mon) && `, ${ailment(mon)}`}`}">
								{#if mon.egg}<span class="egg" aria-hidden="true"></span>
								{:else}
									{#key `${names[mon.dex - 1]}-${mon.shiny}`}<img src={brain.dexSprite(mon.dex, mon.shiny)} alt={names[mon.dex - 1] || `No. ${mon.dex}`} width="20" height="20" />{/key}
									<span class="lp-hp"><span class={hpClass(mon)} style:width="{pct}%"></span></span>
									<button type="button" class="mon-hit" aria-label="{names[mon.dex - 1] || `No. ${mon.dex}`}: stats" onclick={() => showStats(i)}></button>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</div>
			<!-- Stacking inside .screen bottom up: canvas, the ground (turf borders, prints, stains, note glows), your Pokémon, ghosts, chat bubbles,
			     the box, the composer, fast badge, what the page said, overlay, today. Keep it. -->
			<div class="screen" class:dying bind:this={screenEl}>
				<canvas bind:this={canvas} width={W} height={H}></canvas>
				{#if prefs.overlays.borders}<Borders />{/if}
				{#if prefs.overlays.prints}<Prints />{/if}
				{#if prefs.overlays.stains}<StainMarks />{/if}
				{#if prefs.overlays.notes}<NoteGlows />{/if}
				{#if prefs.overlays.buddy}<Buddy bind:this={buddy} game={run?.game} party={live.party ?? progress?.party} />{/if}
				{#if prefs.overlays.ghosts}<Ghosts oninvade={promptInvadeGhost} buddies={prefs.overlays.buddy} />{/if}
				<HelpMarks marks={live.marks.filter(live.fresh)} done={(k) => live.unmark(k)} />
				{#if prefs.overlays.ghosts && prefs.overlays.bubbles}<Bubbles />{/if}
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
				{#if !phone.current}
					<div class="said" class:above-box={boxOpen} aria-live="polite">
						{#each live.bubbles.filter((b) => b.kind === 'note') as b (b.key)}<BubbleNotice {b} />{/each}
					</div>
				{/if}
				{#if invasionIntro}
					<InvasionIntro invader={invasionIntro.invader} target={invasionIntro.target} mode={invasionIntro.mode} />
				{/if}
				{#if status !== 'playing' && !dying}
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
				<!-- The war, either side of the logo; its bar is the tube in the rim below. -->
				<a class="lh-war num" class:hit={war.moment} href="/turf" aria-label="Hoenn war{war.pct ? `: Magma ${war.pct.magma}%, Aqua ${war.pct.aqua}%` : ''}">
					{#if war.pct}<WarNum side="magma" value={war.pct.magma} pixel />{/if}
					<span class="gba-lens-logo" aria-hidden="true"><LensLogo /></span>
					{#if war.pct}<WarNum side="aqua" value={war.pct.aqua} pixel />{/if}
				</a>
				{#if turfPulse}<span class="lh-gain">{@render gain()}</span>{/if}
			</div>

			<LinkPanel bind:this={linkPanel} bind:open={linkOpen} bind:state={link} ontoast={toast} dock={askDock ?? live.noticeDock} />

			<!-- Phones (portrait): slim toolbar right under the GBA screen (LIVE & brain ping live on the SP LEDs). -->
			<div class="mob-bar" class:rookie={me.mode === 'rookie'} class:guided={me.mode === 'experienced'}>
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
				{#if !helpOpen}
					<button type="button" class="mb-ico" aria-label="Restart Game Boy" disabled={resetting || status !== 'playing'} onclick={resetGameboy}>{@render icon(icons.restart, 16)}</button>
				{/if}
				{#if me.mode === 'experienced'}
					<button type="button" class="m-btn info-mini" class:on={guide.open} aria-label="What now?" aria-pressed={guide.open} onclick={() => toggleGuide(live.whatNow?.step)}>?</button>
				{/if}
				{#if me.mode === 'rookie'}
					{#if !helpOpen}<button type="button" class="m-btn info-mini" class:on={guide.open} aria-label="What now?" aria-pressed={guide.open} onclick={() => toggleGuide(live.whatNow?.step)}>?</button>{/if}
					{@render helpButton()}
				{/if}
				<span class="grow"></span>
				{#if !badge && !helpOpen}{@render lens()}<span class="grow"></span>{/if}
				<button
					type="button"
					class="mb-ico"
					class:on={!!link.session || !!link.room}
					aria-label={link.session ? 'Cable Club, linked' : link.room ? 'Cable Club, waiting in your room' : `Cable Club${roomsOpen ? `, ${roomsOpen} open` : ''}`}
					onclick={() => (linkOpen = true)}
				>
					{@render icon(icons.link, 16)}{#if !link.session && !link.room && roomsOpen}<b class="mb-dot">{roomsOpen}</b>{/if}
				</button>
				<button type="button" class="mb-ico mb-chat" aria-label="Chat{chatUnread ? `, ${chatUnread} unread` : ''}" onclick={openChat}>
					{@render icon(icons.chat, 16)}{#if chatUnread}<b class="mb-dot">{countBadge(chatUnread)}</b>{/if}
				</button>
				<button type="button" class="mb-ico" class:on={!prefs.muted} aria-pressed={!prefs.muted} aria-label="Sound" onclick={toggleMute}>
					{@render icon(prefs.muted ? icons.soundOff : icons.sound, 16)}
				</button>
			</div>

			<!-- Phones in portrait: 6-slot Party tray above the pad (plus Rookie advice when open). -->
			<div class="strip">
				<BattleAdvice />
				{#if helpErr}<p class="help-err" role="status">{helpErr}</p>{/if}
				<ul class="s-party" aria-label="Party">
					{#each slots as mon, i (partyKeys[i] ?? i)}
						{@const tier = !mon || mon.egg ? '' : species[mon.dex - 1]?.tier}
						<li class={mon ? (tier ? `tier-card tier-${tier}` : '') : 's-empty'} class:out={isOut(mon)} class:hov={isHover(mon)} aria-hidden={!mon} animate:flip={{ duration: effects.calm ? 0 : 400 }}>
							{#if mon}
								{#if mon.egg}<span class="egg" role="img" aria-label="Egg"></span>
								{:else}
									{#if tier === 'S+' || tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
									{#if tier}<span class="tier-tag tier-{tier}" title="{tier} tier">{tier}</span>{/if}
									{#key `${names[mon.dex - 1]}-${mon.shiny}`}<img src={brain.dexSprite(mon.dex, mon.shiny)} alt={names[mon.dex - 1] || `No. ${mon.dex}`} width="40" height="40" />{/key}
									<small class="num">Lv {mon.level}</small>
									<MonVitals {mon} />
									<button type="button" class="mon-hit" aria-label="{names[mon.dex - 1] || `No. ${mon.dex}`}: stats" onclick={() => showStats(i)}></button>
								{/if}
							{:else}<i></i>{/if}
						</li>
					{/each}
				</ul>
			</div>
		</div>

		<!-- Desktop: the party, live from your game (phones keep it on the trainer card). -->
		<section class="party-row" aria-label="Party">
			<Party {party} {species} row out={live.foe?.out} hover={live.hover} onpick={showStats} empty={progress || live.party ? 'No Pokémon yet.' : 'Waiting for your game…'} />
		</section>

		<!-- Phones: the buttons (desktops play on the keyboard). -->
		{#if phone.current}<Pad shell={shellStyle} gba={land.current} {held} {hold} dpad={dpadTouch} live={status === 'playing' && !badge} state={badge ?? undefined} ping={brainPing} picking={shellPicker} onlight={toggleShellPicker} />{/if}

		<!-- Portrait: What now?, Move learning or Enemy Pokémon encounter bar replaces the Nuzlocke/Turf zone bar below the gamepad so the pad never shifts. -->
		{#if guide.open || live.learn || live.foe || link.session || turf}
			<div class="below-pad">
				<div class="strip" style:--tint={stripTint}>
					{#key strip.shown === 'here' ? `here:${hereZone?.id}` : strip.shown}
						<div class="strip-land" class:back={stripKind === 'here'}>
							{#if strip.shown === 'whatnow'}
								<WhatNow />
							{:else if strip.shown === 'learn' && live.learn}
								<MoveLearning mode="chip" />
							{:else if strip.shown.startsWith('foe') && live.foe}
								<BattleFoe mode="chip" />
							{:else if strip.shown === 'link' && link.session}
								<button type="button" class="s-row s-nuz link-chip" onclick={() => (linkOpen = true)}>
									<span class="nuz-badge">Linked</span>
									<span class="s-text">{linkedWith}</span>
								</button>
							{:else if nowhere && run}
								<TeamCard {run} {fresh} />
							{:else}
								<ZoneStrip zone={hereZone} label={locationLabel} off={standing?.off} tick={turf?.nextTick} {now} {nuz}>
									{#snippet faces()}
										{#if live.here && live.here.pibs.length > 0}
											<span class="faces" aria-hidden="true">
												{#each live.here.pibs.slice(0, 3) as g (g.pib)}<span class="face" data-side={g.side} style:color={inkOf(g)}>{initials(g.handle)}</span>{/each}
											</span>
										{/if}
									{/snippet}
								</ZoneStrip>
							{/if}
						</div>
					{/key}
					<Ink sweep={strip.sweep} back={stripKind === 'here'}>
						{#snippet mark()}<DynMark kind={stripKind === 'foe2' ? 'foe' : stripKind} holder={stripHolder} small />{/snippet}
					</Ink>
					{#if earned && run && !land.current}{#key earned.key}<Earned {...earned} side={run.side} />{/key}{/if}
				</div>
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
			<button type="button" class="x-restart" aria-label="Restart Game Boy" disabled={resetting || status !== 'playing'} onclick={resetGameboy}>{@render icon(icons.restart, 15)}</button>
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

	<!-- Column 2: the folding panels (phones have the strip, the chip and the chat sheet instead). -->
	{#if !phone.current}
		<PlaySide
			{turf}
			{standing}
			{run}
			{share}
			{fresh}
			{nuz}
			{now}
			session={link.session ?? null}
			{linkedWith}
			{mePib}
			onlink={() => (linkOpen = true)}
			onunplug={unplug}
			row={myRow}
			{card}
			{progress}
			{scores}
			{chatLink}
			{events}
			{lastLine}
			unread={chatUnread}
			bind:askDock
		/>
	{/if}

	<!-- Phones: chat as a bottom sheet over the game (canvas SlateChatPhone). Esc and the backdrop close it. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
	<dialog class="chat-sheet hp-dialog" bind:this={chatSheet} aria-label="Chat" onclose={() => (sheetOpen = false)} onclick={(e) => e.target === chatSheet && chatSheet.close()}>
		<button type="button" class="sheet-x" aria-label="Close chat" onclick={() => chatSheet?.close()}>{@render icon(icons.close)}</button>
		{#if sheetOpen}<Chat at={chatLink} {events} />{/if}
	</dialog>
	<BattleFoe mode="window" /><!-- phones: the chip's card, outside the strip (it clips) -->
	<MoveLearning mode="window" />
	<MonStats {party} bind:pick={statsOf} linked={!!link.session} />
	<!-- 1-tap Shell Edition + Solid/Atomic modal (outside .pad so it stays dead-center and never clips) -->
	{#if shellPicker}
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
		<div class="shell-backdrop" onclick={(e) => e.target === e.currentTarget && (shellPicker = false)}>
			<div class="framed shell-pop" role="dialog" aria-label="Shell edition and finish">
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
	/* A thumb held on the pad must never start a selection or Chrome's tap-to-search sheet (PPPPv2). */
	:global(body:has(.pad)) {
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
	}
	:global(body:has(.pad) :is(input, textarea, [contenteditable])) {
		user-select: text;
		-webkit-user-select: text;
	}
	.play {
		max-width: none;
		margin: 0;
		width: 100%;
		padding: 12px 16px;
		display: grid;
		/* The game takes the width its height allows (3:2), at most 60%; the panels the rest, at least 486px (PlaySide stacks chat and standings under 480). */
		--h: 15rem; /* the nav, the bar over the game, the party row and the gaps */
		grid-template-columns: minmax(0, min(60%, 100% - 500px, (100dvh - var(--h)) * 1.5 + 22px)) minmax(0, 1fr);
		gap: 14px;
		align-items: stretch;
		height: calc(100dvh - 49px); /* the top bar and its line */
		box-sizing: border-box;
	}

	/* Column 1: the game */
	.stage-col {
		container-type: inline-size;
		--w: 22px;
		min-width: 0;
		min-height: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-start;
		gap: 10px;
	}
	.loc-bar,
	.monitor-card,
	.party-row {
		flex-shrink: 0;
	}
	.loc-bar {
		position: relative;
		width: 100%;
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 6px;
		padding: 6px 8px 6px 12px;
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

	.party-row {
		width: 100%;
		container-type: inline-size;
	}
	/* Recessed monitor card */
	.monitor-card {
		width: 100%;
		padding: 10px;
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
	.loc-bar > .m-btn:not(.ico) {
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
	.loc-bar .help-err {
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
		color: var(--cream);
		border-radius: 4px;
	}
	.overlay p {
		margin: 0;
	}
	.t {
		font-weight: 700;
		color: var(--cream);
	}
	.s {
		font-size: 0.85rem;
		color: color-mix(in srgb, var(--cream) 76%, transparent);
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
	/* The answer to what you just did: at the foot of the game on a desktop (a phone has it in the top bar). */
	.said {
		position: absolute;
		bottom: 10px;
		left: 50%;
		translate: -50% 0;
		z-index: 7;
		width: max-content;
		max-width: min(420px, calc(100% - 20px));
		pointer-events: none;
	}
	.said.above-box {
		bottom: auto;
		top: 34px;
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

	.nuz-line {
		margin: 0;
		font-size: 0.8rem;
		font-weight: 600;
		color: var(--accent);
	}

	.grow {
		flex: 1;
	}
	.small {
		font-size: 0.78rem;
	}
	.lens {
		position: relative;
		display: inline-grid;
		align-items: center;
		justify-items: center;
		margin-right: 6px;
	}
	.lens > :global(*) {
		grid-area: 1 / 1;
	}
	.lens :global(svg) {
		transition: opacity 0.2s;
	}
	.lens.hit :global(svg) {
		opacity: 0.15;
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
	.egg {
		width: 22px;
		height: 28px;
		margin: 0 9px;
		border-radius: 50% 50% 45% 45% / 60% 60% 40% 40%;
		background: #eee8d5;
	}

	/* Column 3: Tabbed Multiplayer Dock */

	/* Mobile handheld controller deck.
	   Portrait = Game Boy Advance SP (AGS-001) clamshell deck;
	   Landscape = Original Game Boy Advance (AGB-001).
	   Supports both Solid (satin anodized metallic + dark graphite buttons) and Atomic Clear (translucent polycarbonate + visible PCB & speaker cone + frosted buttons). */
	.gba-lens-logo {
		display: none;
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
	/* Below 1280px: 2 columns; below 1024px: single column with Game + Pad on top. */
	@media (max-width: 1279px) {
		.play {
			height: auto;
			grid-template-columns: minmax(0, 1fr) 360px;
		}
	}
	@media (max-width: 1023px) {
		.play {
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
		}
	}
	/* The phone handheld (UX pass chunk 2; HANDHELD in handheld.svelte.ts; canvas SlatePlayPhone): one
	   screen, the layout gives /play the rest of 100dvh under its slim top bar. The monitor card is a
	   size container: the game takes what the toolbar and the pad leave, nothing measured in JS. */
	.mob-bar,
	.strip,
	.below-pad,
	.land-hud,
	.land-war,
	.land-foot,
	.extras,
	.chat-sheet {
		display: none;
	}
	@media (max-width: 767px), (pointer: coarse) and (max-width: 1024px), (max-height: 500px) and (max-width: 960px) {
		.play {
			flex: 1;
			min-height: 0;
			height: auto;
			display: flex;
			padding: 0;
			overscroll-behavior: none;
		}
		.loc-bar,
		.party-row {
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
		/* In the middle of what the buttons leave. */
		.mob-bar .lens {
			margin: 0;
		}
		.mob-bar.guided .mb-pill span {
			display: none;
		}
		@media (max-width: 345px) {
			.mob-bar .lens {
				display: none;
			}
		}
		.rookie :is(.mb-pill span, .lens :global(svg)) {
			display: none;
		}
		.mob-bar .m-btn {
			min-height: 30px;
			padding: 0 8px;
			white-space: nowrap;
			font-size: 0.72rem;
		}
		.mob-bar .info-mini {
			width: 26px;
			padding: 0;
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
		.grow {
			flex: 1;
		}
		.faces {
			display: inline-flex;
		}
		.face {
			width: 20px;
			height: 20px;
			margin-left: -6px;
			box-sizing: border-box;
			border-radius: 50%;
			display: grid;
			place-items: center;
			font-size: 8px;
			font-weight: 700;
			background: var(--accent-deep);
			border: 2px solid var(--accent);
			color: var(--accent-tint);
		}
		.face:first-child {
			margin-left: 0;
		}
		/* The strip takes what the game and the toolbar leave. Its rows wrap into a second column, out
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
			anchor-name: --party-tray; /* an installed app's notices lie over it (Notices) */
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
		/* One height for the zone, the foe and a move to learn, so the pad never shifts. */
		.below-pad {
			display: grid;
			grid-template-columns: minmax(0, 1fr);
			grid-auto-rows: minmax(58px, auto);
			width: 100%;
			box-sizing: border-box;
			padding: 2px 10px max(8px, env(safe-area-inset-bottom));
			flex-shrink: 0;
		}
		.below-pad .strip {
			position: relative;
			display: grid;
			overflow: hidden;
			border-radius: 12px;
		}
		.strip-land {
			--way: 1;
			display: grid;
			animation: strip-land 0.45s cubic-bezier(0.2, 1.15, 0.35, 1) backwards 80ms;
		}
		.strip-land.back {
			--way: -1;
		}
		@keyframes strip-land {
			from {
				opacity: 0;
				transform: translateX(calc(var(--way) * -24px));
			}
		}
		@media (prefers-reduced-motion: reduce) {
			.strip-land {
				animation: none;
			}
		}
		.below-pad :global(:is(.foe-chip, .learn-chip)) {
			border-radius: 12px;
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
		.s-party li.out {
			outline: 2px solid var(--accent);
			outline-offset: 1px;
			translate: 0 -2px;
		}
		.s-party li {
			transition:
				translate 0.3s cubic-bezier(0.22, 1, 0.36, 1),
				background-color 0.15s;
			--crit: 0.68rem;
			--star: 74px;
			--crit-over: visible;
			position: relative;
			/* A status takes the level's place, as in the game's own party menu: the sprite stays clear. */
			--tag-left: 50%;
			--tag-shift: -50%;
			--tag-bottom: 11px;
			--tag-size: 0.58rem;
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
		/* Under the game's own cursor, in the battle's party screen. */
		.s-party li.hov {
			background: var(--cream);
			color: var(--black);
			translate: 0 -5px;
		}
		:is(.s-party, .land-party) li.out img {
			animation: sent-out 0.5s cubic-bezier(0.2, 1.4, 0.4, 1);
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
		.s-party img {
			width: 34px;
			height: 34px;
		}
		.s-party li:has(:global(.tag)) small {
			visibility: hidden;
		}
		.s-party .egg {
			margin: 6px 0;
		}
		.s-party li :global(.hp) {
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
		.s-text {
			flex: 1;
			min-width: 0;
			overflow: hidden;
			text-overflow: ellipsis;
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
	/* Short phones: the buttons come first. The zone card keeps one line, then the party goes (the trainer
	   card has it), then the game shrinks a little. */
	@media (max-width: 767px) and (orientation: portrait) and (max-height: 760px) {
		.below-pad {
			grid-auto-rows: 44px;
		}
	}
	@media (max-width: 767px) and (orientation: portrait) and (max-height: 700px) {
		.s-party {
			display: none;
		}
	}
	@media (max-width: 767px) and (orientation: portrait) and (max-height: 600px) {
		.screen {
			width: min(100%, 33dvh * 1.5);
		}
	}
	@container (max-width: 400px) {
		.lh-war .gba-lens-logo {
			display: none;
		}
		.land-foot .lh-war {
			gap: 44px;
		}
	}
	@keyframes land-glow {
		0%,
		100% {
			opacity: 0;
		}
		18%,
		45% {
			opacity: 1;
		}
	}
	@keyframes land-gloom {
		0%,
		100% {
			opacity: 0;
		}
		25%,
		65% {
			opacity: 0.9;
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
			padding: 0;
		}
		.stage-col {
			--btn-top: var(--shell-btn-top, #474a54);
			--btn-face: var(--shell-btn-face, #2c2f38);
			--btn-edge: rgb(0 0 0 / 0.44);
			--btn-ink: rgb(255 255 255 / 0.84);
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
		}
		.stage-col.shell-clear {
			--btn-top: color-mix(in srgb, var(--shell-body, var(--accent)) 72%, rgb(255 255 255 / 0.34));
			--btn-face: color-mix(in srgb, var(--shell-body, var(--accent)) 56%, #0c1420);
			--btn-edge: color-mix(in srgb, var(--shell-shade, var(--accent-shade)) 86%, #000);
			--btn-ink: rgb(255 255 255 / 0.92);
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
			margin-bottom: auto;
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
			max-width: 330px;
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
		.lh-gain {
			justify-self: end;
		}
		.land-foot {
			margin-top: auto; /* on the rim, however tall the lens is */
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
		.lh-war {
			justify-self: center;
			display: flex;
			align-items: center;
			gap: 9px;
			font-size: 16px;
			text-decoration: none;
		}
		/* The change leaps inwards, over the logo, which gives it room. */
		.lh-war :global(.wn) {
			--fx: 42px;
			--punch: 1.12;
			--fy: 0px;
		}
		.lh-war :global(.wn[data-side='aqua']) {
			--fx: -42px;
		}
		/* No logo to fly over: up, into the bezel. */
		@container (max-width: 400px) {
			.lh-war :global(.wn[data-side]) {
				--fx: 0px;
				--fy: -22px;
			}
		}
		.lh-war .gba-lens-logo {
			transition: opacity 0.2s;
		}
		.lh-war.hit .gba-lens-logo {
			opacity: 0.12;
		}
		/* The bezel is the bar; a moment spills on the shell, never on the game. */
		.land-war {
			--war-h: 100%;
			display: block;
			position: absolute;
			inset: 0;
			z-index: -1;
			border-radius: inherit;
		}
		.land-war :global(.track) {
			border-radius: inherit;
		}
		.land-war::after {
			content: '';
			position: absolute;
			inset: 0;
			border-radius: inherit;
			box-shadow:
				inset 0 0 0 1.5px rgb(0 0 0 / 0.55),
				inset 0 2px 7px rgb(0 0 0 / 0.6);
		}
		.land-glow {
			position: absolute;
			inset: 0;
			border-radius: inherit;
			--mine: #ffd08a; /* hotter than the sides' own colours: a Magma shell is Magma orange */
			box-shadow: 0 0 26px 8px var(--mine);
			animation: land-glow 1.4s ease-out 180ms both;
		}
		.land-glow[data-mine='aqua'] {
			--mine: #b8f3ff;
		}
		.land-glow.big {
			box-shadow: 0 0 42px 16px var(--mine);
		}
		.land-glow[data-kind='loss'] {
			box-shadow: 0 0 34px 12px #000;
			animation: land-gloom 2.7s ease-in-out both;
		}
		/* On ink, everything the bezel says stands on its own dark plate. */
		.lh-mid > :global(*),
		.land-party,
		.lh-loc,
		.lh-war {
			padding: 1px 7px;
			border-radius: 6px;
			background: rgb(5 8 13 / 0.68);
		}
		.lh-mid > :global(*) {
			box-sizing: border-box;
		}
		.lh-loc {
			justify-self: start;
		}
		.screen {
			border-radius: 3px;
			box-shadow:
				0 0 0 2px #05070b,
				0 0 12px 3px rgb(0 0 0 / 0.75);
		}
		.gba-lens-logo {
			display: flex;
			align-items: center;
			justify-content: center;
			opacity: 0.72;
			pointer-events: none;
			filter: drop-shadow(0 1px 1px rgb(0 0 0 / 0.85));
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
			position: relative;
			display: flex;
			flex-direction: column;
			align-items: center;
			width: 22px;
		}
		.land-party li {
			border-radius: 4px;
			transition:
				translate 0.2s,
				background-color 0.15s;
		}
		.land-party li.out {
			box-shadow: 0 0 0 1.5px var(--accent);
		}
		.land-party li.hov {
			background: var(--cream);
			translate: 0 2px;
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
			transition: width 0.6s ease-out;
		}
		.land-party .fainted img {
			filter: grayscale(1);
			opacity: 0.45;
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
		.screen {
			width: min(100cqw, (100cqh - 52px) * 1.5);
		}
		/* Hide all portrait-only & SP-only elements with high specificity so nothing leaks into landscape */
		.mob-bar,
		.strip,
		.below-pad,
		.s-party {
			display: none;
		}
		/* Bottom-left: clean recessed micro-dock (Menu, Chat, Fast 4×, Restart, Shell/Atomic) */
		.extras {
			grid-area: bl;
			position: relative;
			z-index: 2;
			display: inline-flex;
			justify-self: center;
			align-items: center;
			gap: 3px;
			padding: 4px;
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
	/* The poster round the handheld: the tool bar and its open button. The pad and its casing stay. */
	.mob-bar {
		background: var(--black);
		border-bottom: 0;
		color: var(--cream);
	}
	.mob-bar .mb-ico {
		color: var(--cream);
	}
	.mob-bar .mb-pill {
		border: 0;
		border-radius: 0;
		background: #2b1d28;
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	.mob-bar .mb-pill.on {
		background: var(--cream);
		color: var(--black);
	}
</style>
