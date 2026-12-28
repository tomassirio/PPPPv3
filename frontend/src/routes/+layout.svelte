<script lang="ts">
	import '../app.css';
	import '../poster.css';
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { afterNavigate, goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { icons } from '#lib/icons.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import Avatar from '#lib/Avatar.svelte';
	import VetTag from '#lib/VetTag.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import { live } from '#lib/live.svelte.ts';
	import { badge } from '#lib/alerts.ts';
	import { countdown, mapShare, seasonBanner } from '#lib/turf.ts';
	import AlertBubbles from '#lib/AlertBubbles.svelte';
	import RecordBroken from '#lib/RecordBroken.svelte';
	import Report from '#lib/Report.svelte';
	import Confirm from '#lib/Confirm.svelte';
	import Seam from '#lib/Seam.svelte';
	import HostFullBody from '#lib/HostFullBody.svelte';
	import { ahead } from '#lib/ahead.ts';
	import { goes, ground } from '#lib/place.ts';
	import { cubicOut } from 'svelte/easing';
	import { MediaQuery } from 'svelte/reactivity';
	import ComingSoon from '#lib/ComingSoon.svelte';
	import { HANDHELD, handheld } from '#lib/handheld.svelte.ts';
	import { hostBalance, menuDistance } from '#lib/choir.ts';
	import { playSession } from '#lib/console.svelte.ts';
	import { music } from '#lib/music.svelte.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { belongs } from '#lib/modes.ts';
	import { guide } from '#lib/whatnow.svelte.ts';
	import Tour from '#lib/Tour.svelte';
	import HostScene from '#lib/HostScene.svelte';
	import { startWelcome, tour } from '#lib/tour.svelte.ts';
	import { seasonLines, welcomeLines, type SeasonFacts } from '#lib/welcome.ts';
	import { steps } from '#lib/tour.ts';
	import Look from '#lib/Look.svelte';
	import Konami from '#lib/Konami.svelte';
	import WarInk from '#lib/WarInk.svelte';
	import WarNum from '#lib/WarNum.svelte';
	import { war } from '#lib/war.svelte.ts';
	import { clearPendingStart } from '#lib/sides.ts';

	let { children } = $props();
	let pib = $state<brain.Pib | null>(); // undefined while loading: keep the shell, no flash
	let run = $state<brain.Run | null>(null);
	let turf = $state<brain.Turf | null>(null);
	let now = $state(Date.now());
	let version = $state('');
	let menu: HTMLDialogElement | undefined = $state();
	let moreOpen = $state(false);
	let moreSide = $state<'left' | 'right'>('left');
	/** Where the finger holds the menu, px from open (null: nobody holds it), and where it last let go. */
	let moreX = $state<number | null>(null);
	let moreFrom = 0;
	/** The sidebar's host: only where there is room under the names, and never beside the phone menu's own (one drawing's ids would break the other's). */
	const roomForHost = new MediaQuery('(min-width: 961px) and (min-height: 820px) and (pointer: fine)');
	const phone = new MediaQuery(HANDHELD);
	/** How far the menu goes to be out of sight: its panel and the torn edge (two columns on a phone on its side). */
	const moreW = () => (innerHeight <= 500 ? 450 : 290);
	/** The menu, its host and its scrim come and go from the menu's side; from under a finger, from where it let go. */
	function slide(el: HTMLElement, what: 'sheet' | 'scrim', { direction }: { direction?: 'in' | 'out' | 'both' } = {}) {
		const w = moreW();
		const end = moreSide === 'right' ? w : -w;
		const from = direction === 'out' ? moreFrom : 0;
		const held = direction === 'in' && moreX !== null;
		const quiet = held || matchMedia('(prefers-reduced-motion: reduce)').matches;
		return {
			duration: quiet ? 0 : 160 + 240 * (1 - Math.abs(from) / w),
			easing: direction === 'in' ? cubicOut : (t: number) => 1 - cubicOut(1 - t),
			css: (_: number, u: number) => {
				const x = from + (end - from) * u;
				return what === 'sheet' ? `translate: ${x}px 0` : `opacity: ${1 - Math.abs(x) / w}`;
			}
		};
	}
	let railOpen = $state(false);
	let railHover = $state(false);
	function onPointerMove(e: PointerEvent) {
		if (locked || e.pointerType !== 'mouse') return;
		if (window.innerWidth <= 767 || (window.innerHeight <= 500 && window.innerWidth <= 960)) return;
		if (e.clientX <= 24) {
			railHover = true;
		} else if (railHover && !meMenu?.open && e.clientX > 292) {
			railHover = false;
		}
	}
	function onMouseLeaveWindow(e: MouseEvent) {
		// Leaving off the right/top/bottom closes; flicking straight off the left edge (x <= 4) keeps it open.
		if (railHover && !meMenu?.open && e.clientX > 4) railHover = false;
	}
	function toggleMore(side: 'left' | 'right' = 'left') {
		const tint = side === 'right' ? otherSide : mySide;
		if (moreOpen && moreSide === side) {
			moreOpen = false;
			music.playMenuSound('close', tint);
			return;
		}
		openMore(side);
	}
	function openMore(side: 'left' | 'right') {
		const wasOpen = moreOpen;
		const tint = side === 'right' ? otherSide : mySide;
		moreSide = side;
		moreFrom = 0;
		moreOpen = true;
		if (!wasOpen) music.playMenuSound('open', tint);
		if (pib) brain.trainer(pib.id).then((c) => (myCard = c), () => {});
	}
	handheld.openMenu = () => toggleMore('left');

	// The phone's sideways drag: the next tab's place, or the menu past either end, follows the finger, and the
	// open menu goes back the way it came. Not over the D-pad, zoomed maps, sideways scrollers, inputs or dialogs.
	type Aim = { to: string } | { menu: 'open' | 'close' };
	let swipe: { x: number; y: number; aim: Aim | null; dir: number; last: { x: number; t: number }[] } | null = null;
	let seamDrag = $state<{ to: string; frac: number } | null>(null);
	let seam: ReturnType<typeof Seam> | undefined = $state();
	/** Something under the finger that wants the drag itself. */
	function taken(el: Element | null): boolean {
		for (let cur = el; cur && cur !== document.body; cur = cur.parentElement) {
			const css = getComputedStyle(cur);
			if (css.touchAction === 'none' || css.touchAction === 'pan-y') return true;
			if (cur.scrollWidth > cur.clientWidth + 4 && (css.overflowX === 'auto' || css.overflowX === 'scroll')) return true;
		}
		return false;
	}
	function onTouchStart(e: TouchEvent) {
		if (swipe?.aim) letGo(false); // a second finger
		swipe = null;
		if (locked || e.touches.length !== 1 || innerWidth > 1024) return;
		const { clientX: x, clientY: y } = e.touches[0];
		const raw = e.target;
		const target = raw instanceof Element ? raw : raw instanceof Node ? raw.parentElement : null;
		if (!moreOpen) {
			if (target?.closest('.dpad, .zoomed, [role="dialog"], dialog, input, textarea, select')) return;
			const edge = x <= 24 || x >= innerWidth - 24;
			if (!edge && (playing ? target?.closest('button, a, .shell-picker') : taken(target))) return;
		}
		swipe = { x, y, aim: null, dir: 0, last: [{ x, t: e.timeStamp }] };
	}
	/** What lies that way: dir 1 pulls in from the left, -1 from the right. */
	function aimAt(dir: number): Aim | null {
		if (moreOpen) return (moreSide === 'right') === dir > 0 ? { menu: 'close' } : null;
		const i = tabs.findIndex((it) => here(it.href));
		const to = i < 0 ? undefined : tabs[i - dir];
		return to ? { to: to.href } : { menu: 'open' };
	}
	function onTouchMove(e: TouchEvent) {
		if (!swipe) return;
		const { clientX, clientY } = e.touches[0];
		const dx = clientX - swipe.x;
		if (!swipe.aim) {
			const dy = Math.abs(clientY - swipe.y);
			if (Math.max(Math.abs(dx), dy) < 10) return;
			swipe.dir = Math.sign(dx);
			swipe.aim = Math.abs(dx) > dy * 1.3 ? aimAt(swipe.dir) : null;
			if (!swipe.aim) return void (swipe = null);
			swipe.x = clientX; // from here on it is under the finger
			if ('to' in swipe.aim) ahead(swipe.aim.to, run?.side ?? null);
			else if (swipe.aim.menu === 'open') {
				moreX = -swipe.dir * moreW();
				openMore(swipe.dir > 0 ? 'left' : 'right');
			}
			return;
		}
		swipe.last = [...swipe.last.filter((p) => e.timeStamp - p.t < 100), { x: clientX, t: e.timeStamp }];
		const x = swipe.dir > 0 ? Math.max(0, dx) : Math.min(0, dx);
		if ('to' in swipe.aim) {
			seamDrag = { to: swipe.aim.to, frac: Math.min(1, Math.abs(x) / Math.max(1, innerWidth)) };
			seam?.drag(swipe.aim.to, x);
		} else {
			moreX = swipe.aim.menu === 'close' ? x : swipe.dir * Math.min(0, Math.abs(x) - moreW()); // never past open
		}
	}
	function letGo(go: boolean) {
		const aim = swipe?.aim;
		swipe = null;
		seamDrag = null;
		if (!aim) return;
		if ('to' in aim) {
			if (go && aim.to === '/play') playSession.wakeAudio();
			return seam?.drop(go);
		}
		const nextOpen = (aim.menu === 'open') === go;
		const tint = moreSide === 'right' ? otherSide : mySide;
		if (nextOpen !== moreOpen) music.playMenuSound(nextOpen ? 'open' : 'close', tint);
		moreOpen = nextOpen;
		moreFrom = moreOpen ? 0 : (moreX ?? 0);
		moreX = null;
	}
	function onTouchEnd(e: TouchEvent) {
		if (!swipe?.aim) return void (swipe = null);
		const { clientX } = e.changedTouches[0];
		const first = swipe.last.find((p) => e.timeStamp - p.t < 100);
		const w = 'to' in swipe.aim ? innerWidth : moreW();
		letGo(goes(clientX - swipe.x, w, first ? (clientX - first.x) / Math.max(1, e.timeStamp - first.t) : 0));
	}
	/** A finger or the mouse going down on a link: the screen it leads to can start now. */
	function onLinkDown(e: PointerEvent) {
		const a = e.target instanceof Element ? e.target.closest<HTMLAnchorElement>('a[href^="/"]') : null;
		if (a && !here(a.pathname)) {
			ahead(a.pathname, run?.side ?? null);
			if (a.pathname === '/play') playSession.wakeAudio();
		}
	}
	function closeRailOutside(el: HTMLElement) {
		const off = (e: PointerEvent) => {
			if (railOpen && !el.contains(e.target as Node)) railOpen = false;
		};
		window.addEventListener('pointerdown', off);
		return () => window.removeEventListener('pointerdown', off);
	}

	brain.me().then(
		(p) => {
			pib = p;
			me.mode = p?.mode;
			if (p?.mode !== '') me.ended = false; // a mode: no game over waiting
			else brain.endedRun().then((r) => (me.ended = !!r), () => (me.ended = false));
		},
		() => (pib = null) // 403 "coming soon": nobody, here
	);
	// The launch gate: closed, and you are not an admin, every route is the Coming soon page. The brain
	// refuses the rest anyway; unknown (brain down) counts as open.
	let gate = $state<brain.Gate>();
	brain.gate().then((g) => (gate = g), () => (gate = { closed: false, launch_at: null }));
	const gated = $derived(!!gate?.closed && pib !== undefined && pib?.role !== 'admin');
	brain.status().then((s) => (version = s.version), () => {});
	// The run changes on /start: read it again on every page. An effect, not afterNavigate, which stays
	// silent when a hot reload mounts this layout again: the side's emblem was gone until the next page.
	$effect(() => {
		void page.url.pathname;
		brain.run().then((r) => (run = r), () => {});
	});
	afterNavigate(({ from, to }) => {
		const prevPath = from?.url.pathname;
		const nextPath = to?.url.pathname;
		if (prevPath && nextPath && !bare && !locked) {
			if (prevPath !== nextPath) {
				const list = phone.current ? tabHrefs : allNavHrefs;
				const prevD = menuDistance(prevPath, allNavHrefs, false, 'left', phone.current ? list : undefined);
				const nextD = menuDistance(nextPath, allNavHrefs, false, 'left', phone.current ? list : undefined);
				const forward = nextD >= prevD;
				music.playMenuSound(forward ? 'next' : 'prev', forward ? otherSide : mySide);
			} else if (from?.url.search !== to?.url.search) {
				// Sub-view switch (e.g. Settings sections ?s=mode -> ?s=sound): light mini turf-paint splatter.
				music.playMenuSound('sub', mySide);
			}
		}
		menu?.close();
		moreOpen = false;
		railOpen = false;
		railHover = false;
	});

	// Sign-in and the waiting page stand alone; every other page wears the shell.
	const bare = $derived(pib === null || page.url.pathname === '/' || page.url.pathname === '/pending');
	// Locked lifecycle routes: hide full nav rail so users aren't shown clickable links that bounce them back.
	const locked = $derived(page.url.pathname === '/start' || page.url.pathname === '/mode' || page.url.pathname === '/gameover');
	$effect(() => {
		if (gate === undefined || gate.closed) return; // the Coming soon page stays on any route
		if (pib === null && page.url.pathname !== '/' && page.url.pathname !== '/pending') goto('/', { replaceState: true });
	});
	// A game over waits on the Game over screen; no mode yet picks one first (/start sends here after
	// the side; /mode sends to /start without a run).
	$effect(() => {
		const to = gated ? null : belongs(page.url.pathname, me);
		if (to) goto(to, { replaceState: true });
	});
	// A USOABDNTT game over (the brain cleared the mode): every tab goes to the Game over screen, /play
	// after its Game over sequence (it sets me.ended itself).
	$effect(() => {
		if (!live.gameOver || page.url.pathname === '/play') return;
		live.gameOver = false;
		playSession.disconnect();
		me.mode = '';
		me.ended = true;
	});
	// An admin started this Pib over: a whole new load of /start, so nothing of the old game stays in memory.
	// An admin on an admin page (their own progress, say) stays there.
	$effect(() => {
		if (!live.startOver) return;
		live.startOver = false;
		playSession.disconnect();
		clearPendingStart();
		me.mode = '';
		me.ended = false;
		run = null;
		if (!pinned) location.replace('/start');
	});
	// One live socket per tab while signed in, plus the live Turf Broadcast bar.
	$effect(() => {
		if (!pib) return;
		live.start();
		const loadTurf = () => brain.turf().then((t) => (turf = t), () => {});
		loadTurf();
		const refresh = setInterval(loadTurf, 60_000);
		const tick = setInterval(() => (now = Date.now()), 30_000);
		return () => {
			live.stop();
			clearInterval(refresh);
			clearInterval(tick);
		};
	});
	// The daily report: once per tab, the first time the latest tick is unclaimed it plays by itself;
	// the menu's "Today's report" replays it. In a dev build, ?day=7&streak=7 on the page previews a
	// calendar day (the brain honours it only with PPPP_DEV_TOOLS).
	let daily = $state<brain.Report | null>(null);
	let showReport = $state(false);
	let reportChecked = false;
	const preview = $derived(
		import.meta.env.DEV && page.url.searchParams.has('day')
			? `?day=${page.url.searchParams.get('day')}&streak=${page.url.searchParams.get('streak') ?? 1}`
			: ''
	);
	function loadReport(auto: boolean) {
		menu?.close();
		moreOpen = false;
		if (meMenu) meMenu.open = false;
		brain.report(preview).then(
			(r) => {
				daily = r;
				// Skipped once, it waits in the menu until the next tick instead of playing on every load.
				showReport = !!r && (!auto || (!r.reward.claimed && localStorage.getItem('report-seen') !== String(r.tick)));
			},
			() => {}
		);
	}
	async function resetReport() {
		await brain.resetReport().catch(() => {});
		localStorage.removeItem('report-seen'); // a reset report plays by itself again
		loadReport(false);
	}
	$effect(() => {
		if (!pib || reportChecked) return;
		reportChecked = true;
		untrack(() => loadReport(true));
	});
	// The welcome: once per Pib (any device), on /play with a run and a mode, after the report. The
	// hosts greet, ask about the tour, then tell the season. Answering (or skipping) counts as seen.
	$effect(() => {
		if (pib && !pib.toured && run && me.mode && !showReport && !tour.started && page.url.pathname === '/play') startWelcome();
	});
	function welcomed(answer: 'tour' | 'skip' | 'done') {
		if (!tour.again && pib && !pib.toured) {
			pib.toured = true;
			brain.toured().catch(() => {}); // seen on this device anyway: tour.started holds it for the tab
		}
		tour.skipped = answer === 'skip';
		if (answer === 'tour') tour.phase = 'tour';
		else if (answer === 'skip') briefing();
		else tour.phase = null;
	}
	// The season briefing's facts, read when it starts; what fails to come is left out of it.
	let facts = $state<SeasonFacts | null>(null);
	async function briefing() {
		tour.phase = 'season';
		facts = null;
		const [t, team, rules] = await Promise.allSettled([brain.turf(), brain.team(), brain.rules()]);
		const ok = <T,>(r: PromiseSettledResult<T>) => (r.status === 'fulfilled' ? r.value : null);
		if (ok(t)) turf = ok(t);
		if (!run || tour.phase !== 'season') return;
		facts = { side: run.side, mode: me.mode ?? '', now: Date.now(), turf: ok(t), team: ok(team), rules: ok(rules), whatNow: live.whatNow?.text ?? null, skipped: tour.skipped && !tour.again };
	}
	const modeShort = { rookie: 'Rookie', experienced: 'Experienced', nuzlocke: 'Nuzlocke' };
	// The welcome panel's chip: the season, the Pib's game and mode (one chip, so phones keep a short header).
	const sceneChips = $derived(
		run ? [[turf?.season ? `S${turf.season.n}` : '', gameName[run.game], me.mode ? modeShort[me.mode] : ''].filter(Boolean).join(' · ')] : []
	);
	// The war bar is the live map share (season flow): the map if the tick ran now, Magma's ink from the
	// left, Aqua's from the right, nobody's between. The brain pushes it after points and ticks.
	$effect(() => {
		const l = live.ink.live;
		if (l) untrack(() => turf && (turf = { ...turf, live: l }));
	});
	const ms = $derived(
		turf ? mapShare(live.warPreview === null ? (turf.live ?? turf.share) : { magma: live.warPreview / 100, aqua: 1 - live.warPreview / 100 }) : null
	);
	// The bar shows war.pct: the same numbers, with a moment when they move (and none lost to a hidden tab).
	$effect(() => {
		const [next, side] = [ms, run?.side ?? null];
		if (next) untrack(() => war.see({ magma: next.magma, aqua: next.aqua }, side));
	});
	$effect(() => {
		document.addEventListener('visibilitychange', war.seen);
		return () => document.removeEventListener('visibilitychange', war.seen);
	});
	const shown = $derived(war.pct ?? ms);
	const warTitle = 'Map share if the tick ran now. Zones change hands at the tick.';
	// Nuzlocke: USOABDNTT Pibs only, after the Hall of Fame too (history); a game over clears the mode.
	const mainNav = $derived([
		{ href: '/play', label: 'Play', d: icons.play },
		...(me.mode === 'nuzlocke' ? [{ href: '/nuzlocke', label: 'Nuzlocke', d: icons.nuzlocke }] : []),
		{ href: '/turf', label: 'Turf', d: icons.turf },
		{ href: '/team', label: 'Team', d: icons.team },
		{ href: '/scoreboard', label: 'Scores', d: icons.scores },
		{ href: '/hall', label: 'Hall', d: icons.hall },
		{ href: '/dex', label: 'Dex', d: icons.dex },
		{ href: '/veterans', label: 'Veterans', d: icons.veterans }
	]);
	const alertsNav = { href: '/alerts', label: 'Alerts', d: icons.bell };
	/** In the avatar's menu on desktop, not on the rail. */
	const menuNav = $derived([
		{ href: '/settings', label: 'Settings', d: icons.settings },
		...(pib?.role === 'admin' ? [{ href: '/admin', label: 'Admin', d: icons.admin }] : [])
	]);
	// Remaining screens under mobile's More sheet (Play, Nuzlocke when active, Turf, Team, Scores, Dex sit on the bottom bar; Alerts on the top bell).
	const moreNav = $derived([
		{ href: '/hall', label: 'Hall', d: icons.hall },
		{ href: '/veterans', label: 'Veterans', d: icons.veterans },
		...menuNav
	]);
	/** The phone's bottom bar: what More does not have. */
	const tabs = $derived(mainNav.filter((it) => !moreNav.some((m) => m.href === it.href)));
	// /turf/littleroot lights Turf too.
	const here = (href: string) => page.url.pathname === href || page.url.pathname.startsWith(href + '/');
	const inMore = $derived(moreNav.some((it) => here(it.href)) || (!!pib && here(`/trainer/${pib.id}`)));
	/** The tab the marker is on (More is the last one); -1 on a screen no tab leads to. */
	const tabAt = $derived(moreOpen || inMore ? tabs.length : tabs.findIndex((it) => here(it.href)));
	// On a phone, /play is one screen: the war rides in the top bar (or nowhere, in landscape).
	const playing = $derived(page.url.pathname === '/play');
	// Side menu theme & host: left of the gamepad wears your team's color & host; reaching the far right end switches to the rival team & host.
	const mySide = $derived<brain.Side | null>(run?.side ?? null);
	const otherSide = $derived<brain.Side | null>(mySide === 'magma' ? 'aqua' : mySide === 'aqua' ? 'magma' : null);
	const moreThemeSide = $derived<brain.Side | null>(moreSide === 'right' ? otherSide : mySide);
	const myHost = $derived<'cinder' | 'reef'>(mySide === 'magma' ? 'cinder' : 'reef');
	const moreHost = $derived<'cinder' | 'reef'>(moreThemeSide === 'magma' ? 'cinder' : 'reef');

	// Cinder & Reef menu choir: continues the current GBA song in any menu (and when opening the mobile side menu over /play),
	// tilting Reef vs Cinder track volumes smoothly — including live under-the-thumb dragging on mobile!
	const allNavHrefs = $derived([...mainNav, alertsNav, ...menuNav].map((it) => it.href));
	const tabHrefs = $derived(tabs.map((it) => it.href));
	const choirDistance = $derived.by(() => {
		const mob = phone.current ? tabHrefs : undefined;
		const base = menuDistance(page.url.pathname, allNavHrefs, false, 'left', mob);
		if (moreOpen) {
			const target = moreSide === 'right' ? 1 : 0;
			const frac = moreX === null ? 1 : Math.max(0, Math.min(1, 1 - Math.abs(moreX) / moreW()));
			return base + (target - base) * frac;
		}
		if (seamDrag) {
			const target = menuDistance(seamDrag.to, allNavHrefs, false, 'left', mob);
			return base + (target - base) * seamDrag.frac;
		}
		return base;
	});
	const choirMix = $derived(hostBalance(mySide, choirDistance));
	const inMenus = $derived(!bare && !locked && !gated && (!playing || moreOpen || !playSession.ready));
	$effect(() => {
		music.syncMenu({
			inMenus,
			overPlay: playing && (moreOpen || !playSession.ready),
			side: mySide,
			distance: choirDistance,
			ducked: showReport || tour.phase !== null
		});
	});
	/** The zone this screen stands in: its scene goes behind it, and it wears the poster's look. */
	const place = $derived(locked && page.url.pathname !== '/gameover' ? null : ground(page.url.pathname));
	// Settings, the team and its watch, Nuzlocke, the turf map and its zones never scroll on desktop.
	// The admin screens never scroll anywhere, phones included.
	const pinned = $derived(here('/admin'));
	const fixed = $derived(
		pinned ||
			page.url.pathname === '/settings' ||
			page.url.pathname === '/team' ||
			page.url.pathname === '/team/watch' ||
			page.url.pathname === '/nuzlocke' ||
			page.url.pathname === '/turf' ||
			(page.url.pathname.startsWith('/turf/') && page.url.pathname !== '/turf/rules')
	);

	let meMenu: HTMLDetailsElement | undefined = $state();
	let myCard = $state<brain.TrainerCard | null>(null);
	const meToggled = () => {
		if (meMenu?.open && pib) brain.trainer(pib.id).then((c) => (myCard = c), () => {});
	};
	$effect(() => {
		const id = pib?.id;
		if (!id) {
			myCard = null;
			return;
		}
		if (railOpen || railHover || pinned) brain.trainer(id).then((c) => (myCard = c), () => {});
	});
	function closeOutside(el: HTMLElement) {
		const off = (e: PointerEvent) => {
			if (!el.contains(e.target as Node)) el.removeAttribute('open');
		};
		window.addEventListener('pointerdown', off);
		return () => window.removeEventListener('pointerdown', off);
	}
	afterNavigate(() => meMenu && (meMenu.open = false));

	async function signOut() {
		playSession.disconnect();
		await brain.signOut();
		clearPendingStart(); // the next Pib on this tab picks their own
		location.href = '/';
	}

	// Android Chrome WebAPKs (display: fullscreen) occasionally drop LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
	// on activity resume, leaving a solid black cutout letterbox at the top while Blink's cached
	// viewport-fit stays "cover". When resuming in fullscreen with a collapsed top inset, pulse
	// viewport-fit=auto → cover across two frames so Blink re-sends NotifyViewportFitChanged(kCover).
	onMount(() => {
		const fs = matchMedia('(display-mode: fullscreen)');
		const probe = document.createElement('div');
		probe.style.cssText = 'position:fixed;top:0;left:0;width:0;height:0;visibility:hidden;pointer-events:none;padding-top:env(safe-area-inset-top);padding-left:env(safe-area-inset-left);padding-right:env(safe-area-inset-right);';
		document.body.append(probe);
		let hadCutout = false;
		const insets = () => {
			const cs = getComputedStyle(probe);
			const top = parseFloat(cs.paddingTop) || 0;
			const side = Math.max(parseFloat(cs.paddingLeft) || 0, parseFloat(cs.paddingRight) || 0);
			if (top > 0 || side > 0) hadCutout = true;
			return { top, side };
		};
		insets();

		let busy = false;
		let timers: ReturnType<typeof setTimeout>[] = [];
		const nudgeCover = () => {
			if (busy || document.visibilityState !== 'visible' || !fs.matches) return;
			const { top, side } = insets();
			const portrait = window.innerHeight >= window.innerWidth;
			const inset = portrait ? top : side;
			const screenGap = portrait ? screen.height - window.innerHeight : screen.width - window.innerWidth;
			if (inset > 0 || (!hadCutout && screenGap < 20)) return;
			const meta = document.querySelector<HTMLMetaElement>('meta[name="viewport"]');
			if (!meta) return;
			const orig = meta.getAttribute('content') || 'width=device-width, initial-scale=1, viewport-fit=cover';
			if (!/viewport-fit\s*=\s*cover/i.test(orig)) return;
			busy = true;
			meta.setAttribute('content', orig.replace(/viewport-fit\s*=\s*cover/i, 'viewport-fit=auto'));
			requestAnimationFrame(() => {
				requestAnimationFrame(() => {
					meta.setAttribute('content', orig);
					busy = false;
				});
			});
		};
		const schedule = () => {
			for (const t of timers) clearTimeout(t);
			timers = [setTimeout(nudgeCover, 60), setTimeout(nudgeCover, 320)];
		};
		const onVis = () => {
			if (document.visibilityState === 'visible') schedule();
		};
		const onShow = (e: PageTransitionEvent) => {
			if (e.persisted) schedule();
		};
		document.addEventListener('visibilitychange', onVis);
		window.addEventListener('pageshow', onShow);
		window.addEventListener('focus', schedule);
		return () => {
			for (const t of timers) clearTimeout(t);
			document.removeEventListener('visibilitychange', onVis);
			window.removeEventListener('pageshow', onShow);
			window.removeEventListener('focus', schedule);
			probe.remove();
		};
	});
</script>

{#snippet icon(d: string)}
	<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path {d} /></svg>
{/snippet}

{#snippet railLinks(items: { href: string; label: string; d: string }[])}
	{#each items as it (it.href)}
		<a href={it.href} class:on={here(it.href)} aria-current={here(it.href) ? 'page' : undefined}>
			{#if it.href === '/alerts'}{@render bell()}{:else}{@render icon(it.d)}{/if}<span>{it.label}</span>
		</a>
	{/each}
{/snippet}

<!-- The bell (canvas MotionDesk): the badge pops with each live alert, the bell swings for a team one. -->
<!-- A war moment on the page's top edge, behind the bar: your colour spilling, or the light going out. -->
{#snippet wash()}
	{#if war.moment}{#key war.moment.n}<span class="wash" class:big={war.moment.lead} data-kind={war.moment.kind} data-mine={war.moment.side} aria-hidden="true"></span>{/key}{/if}
{/snippet}
{#snippet bell()}
	{#key live.swing}<span class="bell" class:swing={live.swing > 0}>{@render icon(icons.bell)}</span>{/key}
	{#if live.unread}{#key live.ring}<b class="badge" class:pop={live.ring > 0}>{badge(live.unread)}</b>{/key}{/if}
{/snippet}

{#snippet footMe(p: brain.Pib)}
	<a class="foot-me" style:--len={p.name.length} href="/trainer/{p.id}" onclick={() => (moreOpen = false)}><b>{p.name}</b>{#if myCard}<small>{myCard.title} · {myCard.score}</small>{/if}</a>
	<button type="button" class="foot-out" aria-label="Sign out" title="Sign out" onclick={signOut}>{@render icon(icons.signOut)}</button>
{/snippet}

{#snippet wordmark()}
	<span class="wordmark">PPPP<span class="v">v</span><span class="three">3</span></span>
{/snippet}

<svelte:window
	onkeydown={(e) => { if (e.key === 'Escape') { moreOpen = false; railOpen = false; railHover = false; } }}
	onpointermove={onPointerMove}
	ontouchstart={onTouchStart}
	ontouchmove={onTouchMove}
	ontouchend={onTouchEnd}
	ontouchcancel={() => letGo(false)}
	onpointerdown={onLinkDown}
/>
<svelte:document onmouseleave={onMouseLeaveWindow} />

<Confirm />
<Look />

{#if gate === undefined || (gate.closed && pib === undefined)}
	<!-- asking the brain: nothing yet -->
{:else if gated}
	<ComingSoon launchAt={gate.launch_at} />
{:else if bare}
	{@render children()}
{:else}
	<div class="shell" class:playing class:fixed class:pinned class:locked data-side={run?.side}>
		{#if !locked}
		<!-- Left-edge Poké Ball cue & slide-out themed poster sidebar (opens from any left-edge height/angle). -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div class="rail-col" class:open={railOpen || railHover || tour.phase === 'tour'} {@attach closeRailOutside} onmouseleave={() => (railOpen = false)}>
			<button
				type="button"
				class="rail-cue"
				aria-label="Open navigation menu"
				aria-expanded={railOpen || railHover}
				onclick={() => (railOpen = !railOpen)}
			>
				<svg class="pokeball-cue" width="26" height="44" viewBox="17 2 29 44" aria-hidden="true">
					<defs>
						<clipPath id="pb-cue-clip"><circle cx="24" cy="24" r="20" /></clipPath>
					</defs>
					<g clip-path="url(#pb-cue-clip)">
						<rect x="0" y="0" width="48" height="24" fill="#e63946" />
						<rect x="0" y="24" width="48" height="24" fill="#fff8ee" />
						<path d="M27 9 A15 15 0 0 1 39 19" fill="none" stroke="rgb(255 255 255 / 0.42)" stroke-width="2.6" stroke-linecap="round" />
						<rect x="0" y="21.5" width="48" height="5" fill="#14090f" />
					</g>
					<circle cx="24" cy="24" r="20" fill="none" stroke="#14090f" stroke-width="2.2" />
					<circle cx="24" cy="24" r="6.8" fill="#14090f" />
					<circle cx="24" cy="24" r="4.6" fill="#fff8ee" />
					<circle cx="24" cy="24" r="2.2" fill="var(--accent)" />
				</svg>
				{#if live.unread}<i class="cue-dot" aria-hidden="true"></i>{/if}
			</button>
			<div class="rail-pop" data-side={mySide}>
				<div class="sb-art" aria-hidden="true"><i class="sb-mote"></i><i class="sb-mote"></i><i class="sb-mote"></i><i class="sb-mote"></i><i class="sb-mote"></i></div>
				<nav class="rail" aria-label="Main">
					<a class="p3" href="/play" aria-label="PPPPv3">{@render wordmark()}</a>
					{@render railLinks([...mainNav, alertsNav, ...menuNav])}
				</nav>
				{#if run && roomForHost.current}<div class="menu-host" class:high={myHost === 'cinder'} aria-hidden="true"><HostFullBody host={myHost} active={railOpen || railHover || music.singing} speaking={myHost === 'cinder' ? music.cinderSinging : music.reefSinging} singing={myHost === 'cinder' ? music.cinderSinging : music.reefSinging} singLevel={myHost === 'cinder' ? choirMix.cinder : choirMix.reef} /></div>{/if}
				{#if run && music.singing}
					{@const total = choirMix.cinder + choirMix.reef || 1}
					{@const magmaPct = Math.round((choirMix.cinder / total) * 100)}
					<div class="duet-bar" aria-hidden="true" title="Cinder & Reef singing">
						<span class="duet-tag m" class:lead={choirMix.cinder >= choirMix.reef}>Cinder</span>
						<span class="duet-track"><i style:width="{magmaPct}%"></i></span>
						<span class="duet-tag a" class:lead={choirMix.reef > choirMix.cinder}>Reef</span>
					</div>
				{/if}
				{#if pib}
					<div class="rail-foot">
						<!-- The avatar menu: who you are, your card, Settings, Admin; sign out is beside it. Esc closes it. -->
						<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
						<details class="me-menu" bind:this={meMenu} {@attach closeOutside} ontoggle={meToggled} onkeydown={(e) => e.key === 'Escape' && meMenu && (meMenu.open = false)}>
							<summary class="avatar" class:on={menuNav.some((it) => here(it.href)) || (pib && here(`/trainer/${pib.id}`))} aria-label="Your menu"><Avatar name={pib.name} picture={live.picture || pib.picture} /></summary>
							<div class="framed edge menu">
								<div class="menu-head">
									<span class="avatar"><Avatar name={pib.name} picture={live.picture || pib.picture} /></span>
									<span><b>{pib.name}</b>{#if myCard}<small class="muted tiered"><TierGem grade={myCard.grade} size={16} />{myCard.title} · {myCard.score}</small>{#if myCard.veteran}<small class="vet-line"><VetTag tag={myCard.veteran} /></small>{/if}{/if}</span>
								</div>
								<a href="/trainer/{pib.id}">{@render icon(icons.scores)}Trainer card</a>
								<button onclick={() => loadReport(false)}>{@render icon(icons.report)}Today's report</button>
								{#if handheld.play && me.mode !== 'rookie'}
									<button
										class="whatnow-item"
										onclick={() => {
											guide.open = true;
											if (meMenu) meMenu.open = false;
										}}>{@render icon(icons.help)}What now?</button
									>
								{/if}
								{#if import.meta.env.DEV}<button onclick={resetReport}>{@render icon(icons.report)}Reset report (dev)</button>{/if}
							</div>
						</details>
						{@render footMe(pib)}
					</div>
				{/if}
			</div>
		</div>

		<header class="top" class:poster={!!place}>
			{@render wash()}
			<button type="button" class="top-team" aria-label="Menu" aria-expanded={moreOpen} onclick={() => toggleMore('left')}>
				{#if run}<span class="emb side-emb" data-side={run.side} aria-hidden="true"></span>{:else}<span class="top-p3" aria-hidden="true">P3</span>{/if}
			</button>
			<a class="brand" href="/play">{@render wordmark()}</a>
			<nav class="land-tabs" class:nuz={me.mode === 'nuzlocke'} aria-label="Primary navigation">
				<a href="/play" class:on={here('/play')} aria-current={here('/play') ? 'page' : undefined}>{@render icon(icons.play)}<span>Play</span></a>
				{#if me.mode === 'nuzlocke'}
					<a href="/nuzlocke" class:on={here('/nuzlocke')} aria-current={here('/nuzlocke') ? 'page' : undefined}>{@render icon(icons.nuzlocke)}<span>Nuzlocke</span></a>
				{/if}
				<a href="/turf" class:on={here('/turf')} aria-current={here('/turf') ? 'page' : undefined}>{@render icon(icons.turf)}<span>Turf</span></a>
				<a href="/team" class:on={here('/team')} aria-current={here('/team') ? 'page' : undefined}>{@render icon(icons.team)}<span>Team</span></a>
				<a href="/scoreboard" class:on={here('/scoreboard')} aria-current={here('/scoreboard') ? 'page' : undefined}>{@render icon(icons.scores)}<span>Scores</span></a>
				<a href="/dex" class:on={here('/dex')} aria-current={here('/dex') ? 'page' : undefined}>{@render icon(icons.dex)}<span>Dex</span></a>
			</nav>
			<span class="grow"></span>
			{#if turf && ms && shown}
				<a class="mini-war" data-kind={war.moment?.kind} data-big={war.moment?.lead || undefined} data-mine={war.moment?.side} data-lead={shown.magma >= 50 ? 'magma' : shown.aqua >= 50 ? 'aqua' : undefined} data-fight={Math.abs(Math.max(shown.magma, shown.aqua) - 50) < 3 ? '' : undefined} href="/turf" title={warTitle} aria-label="Hoenn war, map share if the tick ran now: {ms.text}">
					<span class="war-m num"><WarNum side="magma" value={shown.magma} pixel /></span>
					<span class="war-track"><WarInk edge={4} cell={2} /></span>
					<span class="war-a num"><WarNum side="aqua" value={shown.aqua} pixel /></span>
				</a>
				<span class="grow"></span>
			{/if}
			<a class="mob-bell" href="/alerts" aria-label="Alerts{live.unread ? `, ${live.unread} unread` : ''}">
				{@render bell()}
			</a>
		</header>

		<!-- Esc and the backdrop close it (native dialog); a click on the backdrop lands on the dialog itself. -->
		<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
		<dialog class="drawer" tabindex="-1" bind:this={menu} aria-label="Menu" onclick={(e) => e.target === menu && menu.close()}>
			<div class="drawer-in">
				<div class="drawer-head">
					{@render wordmark()}
					<button class="burger" aria-label="Close menu" onclick={() => menu?.close()}>{@render icon(icons.close)}</button>
				</div>
				{#if pib}
					{@const g = run?.game ?? myCard?.game}
					{@const s = run?.side ?? myCard?.side}
					<a class="me" href="/trainer/{pib.id}" onclick={() => menu?.close()}>
						<span class="avatar"><Avatar name={pib.name} picture={live.picture || pib.picture} /></span>
						<span class="me-info">
							<b class="me-name">{pib.name}</b>
							{#if g || s || myCard}
								<span class="me-sub">
									{#if s}<span class="me-side ink" data-side={s}><span class="emb me-emb" data-side={s} aria-hidden="true"></span>{sideName[s]}</span>{/if}
									{#if g}<span class="me-game" data-game={g}>{gameName[g]}</span>{/if}
									{#if myCard?.rank}<span class="muted">#{myCard.rank}</span>{/if}
								</span>
							{/if}
							{#if myCard}
								<span class="me-tier">
									<b class="num">{myCard.score}</b>
									<span class="muted me-title">{myCard.title}</span>
									<TierGem grade={myCard.grade} size={16} />
								</span>
							{/if}
						</span>
						<svg class="me-chev" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
					</a>
				{/if}
				<nav class="rows" aria-label="Main">
					{@render railLinks(mainNav.slice(0, me.mode === 'nuzlocke' ? 5 : 4))}
				</nav>
				<div class="drawer-sep" aria-hidden="true"></div>
				<nav class="rows" aria-label="More">
					{@render railLinks([...mainNav.slice(me.mode === 'nuzlocke' ? 5 : 4), alertsNav, ...menuNav])}
				</nav>
				<div class="drawer-sep" aria-hidden="true"></div>
				<div class="rows">
					<button onclick={() => loadReport(false)}>{@render icon(icons.report)}<span>Today's report</span></button>
					{#if import.meta.env.DEV}<button onclick={resetReport}>{@render icon(icons.report)}<span>Reset report</span></button>{/if}
					{#if handheld.play && me.mode !== 'rookie'}
						<button
							class="whatnow-item"
							onclick={() => {
								guide.open = true;
								menu?.close();
							}}>{@render icon(icons.help)}<span>What now?</span></button
						>
					{/if}
					{#if handheld.play}
						<button
							disabled={!handheld.play.canReset()}
							onclick={() => {
								menu?.close();
								handheld.play?.reset();
							}}>{@render icon(icons.restart)}<span>Restart Game Boy</span></button
						>
					{/if}
				</div>
				<span class="grow"></span>
				<footer class="drawer-foot">
					<button class="signout-btn" onclick={signOut}>{@render icon(icons.signOut)}<span>Sign out</span></button>
					<span class="muted ver">v{version}</span>
				</footer>
			</div>
		</dialog>
		{/if}

		<!-- Over the rail and the page: it never moves. -->
		{#if !locked && turf && ms && shown}
			<div class="war-strip">
				{@render wash()}
				<a class="war-field" data-kind={war.moment?.kind} data-big={war.moment?.lead || undefined} data-mine={war.moment?.side} href="/turf" title={warTitle} aria-label="Hoenn Turf War, map share if the tick ran now: {ms.text}">
					<span class="war-ink"><WarInk edge={10} cell={3} /></span>
					<span class="war-side num"><WarNum side="magma" value={shown.magma} emblem pixel /></span>
					<span class="war-label label season">{turf.season ? seasonBanner(turf.season, now) : 'Hoenn War'}</span>
					<span class="grow"></span>
					<span class="war-label label">{countdown(turf.nextTick, now)}</span>
					<span class="war-side num"><WarNum side="aqua" value={shown.aqua} emblem pixel /></span>
				</a>
			</div>
		{/if}

		<div class="content" class:poster={!!place}>
			{#if place}<div class="place" class:gb={here('/veterans')} style:background-image="url({brain.zoneScene(place, run?.side ?? null)})" aria-hidden="true"></div>{/if}
			{#if locked}
				<header class="locked-bar poster">
					{@render wordmark()}
					<span class="grow"></span>
					{#if pib}<button class="locked-out" onclick={signOut}>{@render icon(icons.signOut)}<span>Sign out</span></button>{/if}
				</header>
			{/if}
			{@render children()}
		</div>
		{#if !locked && moreOpen}
			<button type="button" class="more-scrim" aria-label="Close menu" style:opacity={moreX === null ? null : 1 - Math.abs(moreX) / moreW()} in:slide={'scrim'} out:slide={'scrim'} onclick={() => { moreOpen = false; music.playMenuSound('close', moreThemeSide); }}></button>
			<div class="more-sheet" class:right={moreSide === 'right'} class:held={moreX !== null} data-side={moreThemeSide} style:translate={moreX === null ? null : `${moreX}px 0`} in:slide={'sheet'} out:slide={'sheet'} role="dialog" aria-label="Menu">
				<div class="sb-art" aria-hidden="true"><i class="sb-mote"></i><i class="sb-mote"></i><i class="sb-mote"></i><i class="sb-mote"></i><i class="sb-mote"></i></div>
				{#if run}<div class="menu-host" class:high={moreHost === 'cinder'} aria-hidden="true" style:opacity={moreX === null ? null : 1 - Math.abs(moreX) / moreW()} in:slide|global={'scrim'} out:slide|global={'scrim'}><HostFullBody host={moreHost} active speaking={moreHost === 'cinder' ? music.cinderSinging : music.reefSinging} singing={moreHost === 'cinder' ? music.cinderSinging : music.reefSinging} singLevel={moreHost === 'cinder' ? choirMix.cinder : choirMix.reef} /></div>{/if}
				<nav class="rail" aria-label="All screens">
					<a class="p3" href="/play" aria-label="PPPPv3" onclick={() => (moreOpen = false)}>{@render wordmark()}</a>
					{#each [...mainNav, alertsNav, ...menuNav] as it (it.href)}
						<a href={it.href} class:on={here(it.href)} aria-current={here(it.href) ? 'page' : undefined} onclick={() => (moreOpen = false)}>
							{@render icon(it.d)}<span>{it.label}</span>{#if it.href === '/alerts' && live.unread}<b class="badge">{badge(live.unread)}</b>{/if}
						</a>
					{/each}
				</nav>
				<div class="more-play">
					{#if handheld.play}
						{#if me.mode !== 'rookie'}
							<button
								type="button"
								class="whatnow-item"
								onclick={() => {
									guide.open = true;
									moreOpen = false;
								}}>What now?</button
							>
						{/if}
						<button
							type="button"
							disabled={!handheld.play.canReset()}
							onclick={() => {
								moreOpen = false;
								handheld.play?.reset();
							}}>Restart</button
						>
					{/if}
					<button type="button" onclick={() => loadReport(false)}>Report</button>
					{#if import.meta.env.DEV}<button type="button" onclick={resetReport}>Reset report</button>{/if}
				</div>
				{#if pib}
					<div class="rail-foot">
						<a class="avatar" href="/trainer/{pib.id}" aria-label="Your trainer card" onclick={() => (moreOpen = false)}><Avatar name={pib.name} picture={live.picture || pib.picture} /></a>
						{@render footMe(pib)}
					</div>
				{/if}
			</div>
		{/if}
		{#if !locked && !playing}
			<nav class="mob-tabs" class:nuz={me.mode === 'nuzlocke'} style:--n={tabs.length + 1} style:--at={tabAt} aria-label="Primary mobile navigation">
				{#if tabAt >= 0}<i class="mark" aria-hidden="true"></i>{/if}
				{#each tabs as it (it.href)}
					<a href={it.href} class:on={tabAt < tabs.length && here(it.href)} aria-current={here(it.href) ? 'page' : undefined}>
						{@render icon(it.d)}<span>{it.label}</span>
					</a>
				{/each}
				<button type="button" class="tab-more" class:on={moreOpen || inMore} aria-expanded={moreOpen} aria-label="More screens" onclick={() => toggleMore('right')}>
					{@render icon(icons.more)}<span>More</span>
				</button>
			</nav>
		{/if}
		<Seam bind:this={seam} side={run?.side ?? null} />
		<AlertBubbles />
		{#if pib}<RecordBroken pib={pib.id} />{/if}
		<Konami />
		{#if showReport && daily}<Report report={daily} {preview} onclose={() => { showReport = false; localStorage.setItem('report-seen', String(daily?.tick)); }} />{/if}
		{#if run && tour.phase === 'welcome'}
			<HostScene
				lines={welcomeLines(run.side, run.game, me.mode ?? '', pib?.handle ?? '', steps(run.side, run.game, me.mode ?? '').length, tour.again)}
				chips={sceneChips}
				profile={{ side: run.side, game: run.game, mode: me.mode ?? '' }}
				ask
				onend={welcomed}
			/>
		{:else if run && tour.phase === 'tour'}
			<Tour side={run.side} game={run.game} mode={me.mode ?? ''} ondone={briefing} />
		{:else if run && tour.phase === 'season' && facts}
			<HostScene
				lines={seasonLines(facts)}
				chips={sceneChips}
				season={facts.turf?.season ? `Season ${facts.turf.season.n}` : ''}
				{facts}
				onend={() => (tour.phase = null)}
			/>
		{/if}
	</div>
{/if}

<style>
	.shell {
		min-height: 100svh;
		min-height: 100dvh;
		overflow-x: clip;
		display: grid;
		--bar: 47px;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr);
		background-image: radial-gradient(
			ellipse 70% 35% at 50% 0%,
			color-mix(in srgb, var(--accent) 6%, transparent),
			transparent 70%
		);
	}
	/* Row 1 is the war bar (the phone's top bar), and empty without one. */
	.content {
		grid-row: 2;
		min-width: 0;
		box-sizing: border-box;
		padding-left: var(--edge, 26px);
		display: flex;
		flex-direction: column;
	}
	/* Sideways is the drag between screens; a sideways scroller inside still scrolls. */
	@media (pointer: coarse) {
		.shell:not(.locked) .content {
			touch-action: pan-y pinch-zoom;
		}
	}
	.locked .content {
		grid-row: auto;
		padding-left: 0;
	}
	.grow {
		flex: 1;
	}
	/* The place: behind the page, still while it scrolls. No z-index: .content must not become a stacking
	   context, or a page's bottom sheet would end up under the tabs. Full-bleed across the left edge gutter. */
	.place {
		position: sticky;
		top: var(--bar);
		flex: none;
		width: calc(100% + var(--edge, 26px));
		margin-left: calc(-1 * var(--edge, 26px));
		height: calc(100dvh - var(--bar));
		margin-bottom: calc(var(--bar) - 100dvh);
		background: center / cover no-repeat;
		image-rendering: pixelated;
	}
	.place::after {
		content: '';
		position: absolute;
		inset: 0;
		background: color-mix(in srgb, var(--black) 66%, transparent);
	}
	/* Veterans stands in the old games: their four greens. */
	.place.gb {
		filter: grayscale(1) sepia(1) hue-rotate(40deg) saturate(2.4) brightness(1.1);
	}
	.place + :global(main) {
		position: relative;
	}
	.shell.locked {
		grid-template-columns: minmax(0, 1fr);
	}
	.locked-bar {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 44px;
		box-sizing: border-box;
		padding: max(8px, env(safe-area-inset-top)) max(16px, env(safe-area-inset-right)) 8px max(16px, env(safe-area-inset-left));
		border-bottom: 1px solid var(--rule);
		font-size: 1rem;
	}
	/* /start's and /mode's posters run up behind the bar, on any screen and in either theme. */
	.locked-bar.poster {
		position: relative;
		z-index: 1;
		border-bottom-color: transparent;
		color: #fff8ee;
	}
	.locked-bar.poster .locked-out {
		border-color: transparent;
		background: #14090f;
		color: #fff8ee;
	}
	.locked-out {
		min-height: 30px;
		padding: 0 10px;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--muted);
		font-size: 0.76rem;
		font-weight: 600;
		gap: 6px;
	}
	.locked-out :global(svg) {
		width: 14px;
		height: 14px;
	}
	.locked-out:hover {
		color: var(--text);
		border-color: var(--border-strong);
		background: var(--panel);
	}
	.shell.fixed {
		height: 100svh;
		height: 100dvh;
		overflow: hidden;
	}
	.fixed .content {
		min-height: 0;
	}
	/* Fixed-height desktop pages (/turf/[zone], /nuzlocke, /team/watch) stack and scroll naturally on tablets & phones. */
	@media (max-width: 1150px) {
		.shell.fixed {
			height: auto;
			overflow: visible;
		}
		.shell.fixed.pinned {
			height: 100svh;
			height: 100dvh;
			overflow: hidden;
		}
	}

	/* Left-edge hover trigger: opens from any height/angle along the left edge; Poké Ball sits clear of page bezels. */
	.rail-col {
		position: fixed;
		top: var(--bar);
		left: 0;
		bottom: 0;
		width: 24px;
		z-index: 25; /* hover drawer and account menu lie over the page, under the war bar and modals */
	}
	.rail-cue {
		position: absolute;
		top: 50%;
		left: 0;
		z-index: 1;
		translate: 0 -50%;
		width: 26px;
		height: 44px;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: transparent;
		display: grid;
		place-items: center start;
		cursor: pointer;
		filter: drop-shadow(2px 3px 8px rgb(0 0 0 / 0.42));
		transition: opacity 180ms ease, translate 180ms ease;
	}
	.rail-cue:hover:not(:disabled),
	.rail-cue:active:not(:disabled) {
		background: transparent;
		border-color: transparent;
	}
	.pokeball-cue {
		display: block;
		overflow: visible;
	}
	.cue-dot {
		position: absolute;
		top: 1px;
		right: 1px;
		z-index: 1;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--alert);
		box-shadow: 0 0 0 1.5px var(--black);
	}
	.rail-col:hover .rail-cue,
	.rail-col.open .rail-cue,
	.rail-col:has(.me-menu[open]) .rail-cue {
		opacity: 0;
		pointer-events: none;
	}
	/* Hoverable poster sidebar: adapts to the game's Dark/Light + Magma/Aqua theme with a two-layer torn edge. */
	.rail-pop,
	.more-sheet {
		--sb-bg: color-mix(in srgb, var(--accent-deep) 78%, var(--accent) 14%);
		--sb-ink: var(--cream);
		--sb-hover: color-mix(in srgb, var(--accent) 26%, transparent);
		--sb-on-bg: var(--cream);
		--sb-on-ink: var(--black);
		background:
			radial-gradient(ellipse 150% 42% at 0% 0%, color-mix(in srgb, var(--accent) 34%, transparent), transparent 74%),
			linear-gradient(160deg, color-mix(in srgb, var(--accent) 20%, transparent), transparent 58%, color-mix(in srgb, var(--accent-shade) 26%, transparent)),
			var(--sb-bg);
		filter: drop-shadow(6px 0 22px rgb(0 0 0 / 0.38));
		display: flex;
		flex-direction: column;
	}
	.more-sheet.right {
		background:
			radial-gradient(ellipse 150% 42% at 100% 0%, color-mix(in srgb, var(--accent) 34%, transparent), transparent 74%),
			linear-gradient(200deg, color-mix(in srgb, var(--accent) 20%, transparent), transparent 58%, color-mix(in srgb, var(--accent-shade) 26%, transparent)),
			var(--sb-bg);
	}
	.rail-pop {
		position: fixed;
		top: var(--bar);
		left: 0;
		bottom: 0;
		z-index: 2;
		width: 268px;
		translate: -118% 0;
		visibility: hidden;
		pointer-events: none;
		transition: translate var(--go), visibility 0s linear 440ms;
	}
	:global(:root[data-theme='light']) :is(.rail-pop, .more-sheet) {
		--sb-bg: color-mix(in srgb, var(--accent-deep) 80%, var(--accent) 12%);
		--sb-ink: var(--black);
		--sb-hover: color-mix(in srgb, var(--accent) 22%, transparent);
		--sb-on-bg: var(--black);
		--sb-on-ink: var(--cream);
		filter: drop-shadow(6px 0 22px rgb(20 9 15 / 0.18));
	}
	/* Subtle team texture behind nav links: faint comic halftone grain + oversized cropped team emblem watermark. */
	.sb-art {
		position: absolute;
		inset: 0;
		z-index: 0;
		overflow: hidden;
		pointer-events: none;
	}
	.sb-art::before {
		content: '';
		position: absolute;
		inset: 0;
		background-image: radial-gradient(circle, color-mix(in srgb, var(--accent) 48%, transparent) 1.2px, transparent 1.35px);
		background-size: 11px 11px;
		opacity: 0.24;
		mask-image: radial-gradient(ellipse 95% 40% at 15% 4%, #000 0%, transparent 72%),
			radial-gradient(ellipse 95% 42% at 88% 96%, #000 0%, transparent 74%);
		-webkit-mask-image: radial-gradient(ellipse 95% 40% at 15% 4%, #000 0%, transparent 72%),
			radial-gradient(ellipse 95% 42% at 88% 96%, #000 0%, transparent 74%);
	}
	.more-sheet.right .sb-art::before {
		mask-image: radial-gradient(ellipse 95% 40% at 85% 4%, #000 0%, transparent 72%),
			radial-gradient(ellipse 95% 42% at 12% 96%, #000 0%, transparent 74%);
		-webkit-mask-image: radial-gradient(ellipse 95% 40% at 85% 4%, #000 0%, transparent 72%),
			radial-gradient(ellipse 95% 42% at 12% 96%, #000 0%, transparent 74%);
	}
	.sb-art::after {
		content: '';
		position: absolute;
		right: -54px;
		bottom: 42px;
		width: 228px;
		height: 228px;
		background: var(--accent);
		opacity: 0.085;
		rotate: -12deg;
		mask: var(--sb-emb) center / contain no-repeat;
		-webkit-mask: var(--sb-emb) center / contain no-repeat;
	}
	.more-sheet.right .sb-art::after {
		right: auto;
		left: -54px;
		rotate: 12deg;
	}
	:is(.rail-pop, .more-sheet)[data-side='magma'] {
		--sb-emb: url('/ui/magma-emblem.svg');
	}
	:is(.rail-pop, .more-sheet)[data-side='aqua'] {
		--sb-emb: url('/ui/aqua-emblem.svg');
	}
	:global(:root[data-theme='light']) .sb-art::after {
		opacity: 0.11;
	}

	/* Ultra-faint ambient drift: warm rising embers on Magma, translucent sea bubbles on Aqua. */
	.sb-mote {
		position: absolute;
		bottom: -12px;
		left: var(--x, 20%);
		width: var(--s, 4px);
		height: var(--s, 4px);
		border-radius: 50%;
		opacity: 0;
		animation: sb-drift var(--dur, 8s) linear var(--delay, 0s) infinite;
	}
	.sb-mote:nth-child(1) { --x: 16%; --s: 4px; --dur: 7.4s; --delay: -1.2s; --dx: 8px; }
	.sb-mote:nth-child(2) { --x: 42%; --s: 3px; --dur: 9.2s; --delay: -4.8s; --dx: -10px; }
	.sb-mote:nth-child(3) { --x: 68%; --s: 5px; --dur: 8.1s; --delay: -2.6s; --dx: 12px; }
	.sb-mote:nth-child(4) { --x: 84%; --s: 3.5px; --dur: 10.4s; --delay: -7.1s; --dx: -8px; }
	.sb-mote:nth-child(5) { --x: 28%; --s: 4.5px; --dur: 8.8s; --delay: -5.9s; --dx: 9px; }
	:is(.rail-pop, .more-sheet)[data-side='magma'] .sb-mote {
		background: radial-gradient(circle, #ffd166 0%, #ff7a4d 58%, transparent 100%);
		box-shadow: 0 0 6px color-mix(in srgb, var(--magma) 65%, transparent);
		--peak: 0.34;
	}
	:is(.rail-pop, .more-sheet)[data-side='aqua'] .sb-mote {
		width: calc(var(--s, 4px) + 2px);
		height: calc(var(--s, 4px) + 2px);
		background: radial-gradient(circle at 32% 30%, rgb(255 255 255 / 0.55), color-mix(in srgb, var(--aqua) 28%, transparent) 65%, transparent 100%);
		box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--aqua-tint) 60%, transparent);
		--peak: 0.28;
	}
	@keyframes sb-drift {
		0% {
			translate: 0 0;
			opacity: 0;
			scale: 0.7;
		}
		15% {
			opacity: var(--peak, 0.28);
		}
		55% {
			translate: var(--dx, 8px) -45dvh;
			opacity: var(--peak, 0.28);
			scale: 1;
		}
		88% {
			opacity: calc(var(--peak, 0.28) * 0.6);
		}
		100% {
			translate: calc(var(--dx, 8px) * -0.5) -92dvh;
			opacity: 0;
			scale: 0.85;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.sb-mote {
			display: none;
		}
	}

	/* Team-shaped torn edges: sharp volcanic crags for Magma, smooth ocean-wave swells for Aqua. */
	:is(.rail-pop, .more-sheet)::before,
	:is(.rail-pop, .more-sheet)::after {
		content: '';
		position: absolute;
		inset: 0 -18px 0 auto;
		width: 19px;
		background: var(--accent);
		clip-path: polygon(0 0, 45% 0, 10% 12%, 90% 25%, 5% 41%, 70% 54%, 0 69%, 60% 83%, 15% 100%, 0 100%);
		pointer-events: none;
	}
	:is(.rail-pop, .more-sheet)[data-side='magma']::before,
	:is(.rail-pop, .more-sheet)[data-side='magma']::after {
		clip-path: polygon(0 0, 52% 0, 8% 10%, 95% 21%, 14% 34%, 84% 46%, 4% 59%, 90% 72%, 12% 86%, 64% 95%, 22% 100%, 0 100%);
	}
	:is(.rail-pop, .more-sheet)[data-side='aqua']::before,
	:is(.rail-pop, .more-sheet)[data-side='aqua']::after {
		clip-path: polygon(
			0 0, 40% 0, 62% 3%, 80% 6%, 86% 9%, 78% 12%, 56% 16%, 30% 20%, 16% 23%, 14% 26%,
			26% 29%, 50% 33%, 76% 37%, 88% 40%, 82% 43%, 60% 47%, 32% 51%, 16% 54%, 14% 57%,
			28% 61%, 54% 65%, 78% 69%, 88% 72%, 80% 75%, 58% 79%, 30% 83%, 16% 86%, 18% 89%,
			38% 93%, 62% 97%, 46% 100%, 0 100%
		);
	}
	:is(.rail-pop, .more-sheet)::after {
		inset: 0 -14px 0 auto;
		width: 15px;
		background: var(--sb-bg);
	}
	.rail-col:hover .rail-pop,
	.rail-col.open .rail-pop,
	.rail-col:has(.me-menu[open]) .rail-pop {
		translate: 0 0;
		visibility: visible;
		pointer-events: auto;
		transition: translate var(--go), visibility 0s;
	}
	.rail {
		flex: 1;
		min-height: 0;
		box-sizing: border-box;
		padding: 14px 8px 10px 14px;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: clamp(2px, 0.6dvh, 8px);
		overflow-y: auto;
		scrollbar-width: none;
	}
	.rail::-webkit-scrollbar {
		display: none;
	}
	/* The sign-in screen's lettering (FrontLine .mark). */
	.p3 {
		flex: none;
		margin: 8px 0 16px 6px;
		color: var(--cream);
		text-decoration: none;
	}
	.p3 .wordmark {
		display: inline-block;
		transform: rotate(-5deg) skewX(-8deg);
		font: 400 clamp(2.1rem, 6dvh, 2.9rem) / 0.9 var(--poster);
		letter-spacing: -0.045em;
		white-space: nowrap;
		paint-order: stroke fill;
		-webkit-text-stroke: 0.13em var(--black);
		text-shadow: 0.05em 0.09em 0 var(--black);
	}
	.p3 .v {
		color: #ff6a35;
	}
	.p3 .three {
		color: #35c4ff;
	}
	.p3:hover {
		filter: brightness(1.08);
	}
	.rail > a:not(.p3) {
		position: relative;
		flex: none;
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: 10px;
		width: auto;
		padding: 0.16em 0.6em 0.26em 0.4em;
		color: var(--sb-ink);
		font: 400 clamp(1.2rem, 3.1dvh, 1.8rem) / 1.1 var(--poster);
		letter-spacing: -0.03em;
		text-decoration: none;
		rotate: -5deg;
		transform-origin: left center;
		transition: color 120ms ease, background 120ms ease;
	}
	.rail > a:not(.p3) :global(svg) {
		width: clamp(18px, 2.5dvh, 22px);
		height: clamp(18px, 2.5dvh, 22px);
		flex-shrink: 0;
		stroke-width: 2.1;
	}
	.rail > a:not(.p3):hover {
		color: var(--sb-ink);
		background: var(--sb-hover);
	}
	.rail > a:nth-child(3n) {
		margin-left: 12px;
	}
	.rail > a:nth-child(3n + 1):not(.p3) {
		margin-left: 5px;
	}
	.rail > a.on:not(.p3) {
		color: var(--sb-on-ink);
		background: transparent;
		font-size: clamp(1.32rem, 3.4dvh, 1.92rem);
		z-index: 1;
	}
	.rail > a.on:not(.p3):hover {
		color: var(--sb-on-ink);
		background: transparent;
	}
	.rail > a.on:not(.p3)::before,
	.rail > a.on:not(.p3)::after {
		content: '';
		position: absolute;
		inset: 0;
		clip-path: polygon(0 6%, 100% 0, 95% 94%, 4% 100%);
		pointer-events: none;
	}
	.rail > a.on:not(.p3)::before {
		z-index: -2;
		translate: 4px 4px;
		background: color-mix(in srgb, var(--accent) 72%, var(--black));
	}
	.rail > a.on:not(.p3)::after {
		z-index: -1;
		background: var(--sb-on-bg);
	}
	.rail > a .badge {
		position: static;
		order: 1;
	}
	.rail-foot {
		flex-shrink: 0;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 8px 14px 18px 17px;
	}
	.avatar {
		width: 38px;
		height: 38px;
		flex-shrink: 0;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
		font-size: 12px;
		text-decoration: none;
	}
	.foot-me {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: 2px;
		color: var(--sb-ink);
		text-decoration: none;
	}
	/* A name is never cut: a long one is set smaller. 131px is what the panel leaves it. */
	.foot-me b {
		overflow-wrap: anywhere;
		font: 400 min(1.15rem, calc(131px / (var(--len) * 0.68))) / 1.2 var(--poster);
		letter-spacing: -0.02em;
	}
	.foot-me small {
		font-size: 0.75rem;
	}
	.foot-out {
		position: relative;
		z-index: 1;
		flex: none;
		width: 44px;
		min-height: 44px;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--sb-on-ink);
	}
	.foot-out::before,
	.foot-out::after {
		content: '';
		position: absolute;
		inset: 0;
		clip-path: polygon(6px 0, 100% 3px, calc(100% - 5px) 100%, 0 calc(100% - 3px));
		pointer-events: none;
	}
	.foot-out::before {
		z-index: -2;
		translate: 3px 3px;
		background: color-mix(in srgb, var(--accent) 68%, var(--black));
	}
	.foot-out::after {
		z-index: -1;
		background: var(--sb-on-bg);
		transition: background 120ms ease;
	}
	.foot-out:hover:not(:disabled) {
		background: transparent;
		color: var(--accent-ink);
	}
	.foot-out:hover:not(:disabled)::after {
		background: var(--accent);
	}
	.foot-out:focus-visible {
		outline-offset: -4px;
	}
	.me-menu {
		position: relative;
	}
	.me-menu summary {
		list-style: none;
		cursor: pointer;
	}
	.me-menu summary::-webkit-details-marker {
		display: none;
	}
	.menu {
		position: fixed;
		left: 288px; /* past the hover drawer's 268px + 18px torn edge */
		bottom: 14px;
		z-index: 4;
		width: 220px;
		padding: 6px;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border-strong);
		box-shadow: 0 12px 32px -8px rgb(0 0 0 / 0.6);
		display: flex;
		flex-direction: column;
	}
	.menu-head {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px;
	}
	.menu-head span:last-child {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.menu-head .tiered {
		display: flex;
		align-items: center;
		gap: 5px;
	}
	.menu-head small {
		font-size: 0.75rem;
	}
	.menu-head .vet-line {
		margin: 4px 0 0 -0.4rem; /* the tag brings its own left margin */
	}
	.menu a,
	.menu button {
		min-height: 40px;
		padding: 0 10px;
		border: 0;
		border-radius: 8px;
		background: transparent;
		display: flex;
		align-items: center;
		justify-content: flex-start;
		gap: 10px;
		color: var(--text);
		font-size: 0.875rem;
		text-decoration: none;
	}
	.menu a:hover,
	.menu button:hover {
		background: var(--raised);
	}
	.menu a[aria-current] {
		background: color-mix(in srgb, var(--accent) 16%, transparent);
		color: var(--accent-tint);
	}
	/* On your card, Settings or Admin: its place on the rail. */
	.rail-col summary.avatar.on {
		outline: 2px solid var(--accent-tint);
		outline-offset: 4px;
	}
	.rail-col .avatar {
		box-shadow:
			0 0 0 2px var(--sb-bg, var(--rail)),
			0 0 0 4px color-mix(in srgb, var(--accent) 75%, transparent);
	}
	.badge {
		position: absolute;
		top: 3px;
		right: 7px;
		min-width: 16px;
		height: 16px;
		padding: 0 4px;
		box-sizing: border-box;
		border-radius: 999px;
		background: var(--alert);
		color: #fff;
		font-size: 10px;
		line-height: 16px;
		text-align: center;
	}

	.bell {
		display: grid;
		transform-origin: 50% 10%;
	}
	.bell.swing {
		animation: swing 2.6s ease-out both;
	}
	.badge.pop {
		animation: pop 150ms cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	@keyframes swing {
		0%,
		32%,
		100% {
			transform: rotate(0);
		}
		4% {
			transform: rotate(16deg);
		}
		9% {
			transform: rotate(-14deg);
		}
		14% {
			transform: rotate(10deg);
		}
		19% {
			transform: rotate(-6deg);
		}
		24% {
			transform: rotate(3deg);
		}
	}
	@keyframes pop {
		0% {
			transform: scale(0);
		}
		60% {
			transform: scale(1.35);
		}
		100% {
			transform: scale(1);
		}
	}
	@keyframes fade-in {
		from {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bell.swing {
			animation: none;
		}
		.badge.pop {
			animation: fade-in 150ms ease-out both;
		}
	}

	/* Subtle Hoenn War status strip above content */
	.war-strip {
		position: sticky;
		top: 0;
		z-index: 30;
		grid-column: 1 / -1;
		height: var(--bar);
		box-sizing: border-box;
		border-bottom: 4px solid var(--black);
		background: var(--black);
	}
	.war-field {
		position: relative;
		display: flex;
		align-items: center;
		gap: 14px;
		height: 100%;
		padding: 0 12px;
		text-decoration: none;
		--emb: 28px;
	}
	.war-ink {
		--war-h: 40px; /* the plain bar's, without WebGL */
		position: absolute;
		inset: 0;
		z-index: -1;
		border-radius: inherit;
		box-shadow:
			0 0 0 1px var(--border-strong),
			0 4px 14px rgb(0 0 0 / 0.45);
	}
	.war-side {
		filter: drop-shadow(0 0 1px rgb(13 17 23 / 0.9)); /* the emblem off its own colour */
		display: inline-flex;
		font-size: 24px;
	}
	.war-side :global(.wn) {
		color: #fff;
	}
	/* The change leaps along the bar, towards the front. */
	.war-side :global(.wn[data-side='magma']) {
		--fx: 100px;
		--fy: 0px;
	}
	.war-side :global(.wn[data-side='aqua']) {
		--fx: -100px;
		--fy: 0px;
	}
	.war-label {
		padding: 3px 8px 4px;
		border-radius: 5px;
		background: rgb(13 17 23 / 0.82); /* the turf map's name tags */
		color: #e9edf3;
		white-space: nowrap;
		transition: opacity 0.25s;
	}
	.war-field[data-kind] .war-label {
		opacity: 0; /* the change leaps through here */
	}
	@media (max-width: 1000px) {
		.war-label.season {
			display: none;
		}
	}
	.war-field[data-kind='gain'] {
		animation: field-hit 620ms cubic-bezier(0.2, 0.9, 0.2, 1) 180ms both;
	}
	@keyframes field-hit {
		0%,
		100% {
			transform: translate(0, 0);
		}
		14% {
			transform: translate(5px, 2px);
		}
		30% {
			transform: translate(-4px, -1px);
		}
		48% {
			transform: translate(3px, 0);
		}
		70% {
			transform: translate(-2px, 0);
		}
	}
	.war-m {
		color: var(--magma-tint);
	}
	.war-a {
		color: var(--aqua-tint);
	}
	.war-track {
		display: block;
		width: 132px;
	}
	.war-m,
	.war-a {
		display: inline-flex;
		align-items: center;
		gap: 0.3em;
		line-height: 1.2;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}

	/* War moments round the bar (war.svelte.ts): the pill, the phone's lens, the page's top edge. */
	[data-mine='magma'] {
		--mine: var(--magma);
	}
	[data-mine='aqua'] {
		--mine: var(--aqua);
	}
	.wash {
		position: absolute;
		inset: 0 0 auto;
		z-index: -2; /* in the bar, under its content and its ink */
		height: 110px;
		mask: linear-gradient(90deg, transparent, #000 22% 78%, transparent);
		pointer-events: none;
	}
	.wash[data-kind='gain'] {
		background:
			radial-gradient(ellipse 50% 100% at 50% 0%, color-mix(in srgb, var(--mine) 85%, #fff) 0%, transparent 100%),
			linear-gradient(180deg, color-mix(in srgb, var(--mine) 60%, transparent), transparent 85%);
		animation: spill 1.5s cubic-bezier(0.15, 0.8, 0.3, 1) 220ms both;
	}
	.wash.big[data-kind='gain'] {
		animation-name: spill-big;
	}
	.wash[data-kind='loss'] {
		background: linear-gradient(180deg, rgb(0 0 0 / 0.92), rgb(0 0 0 / 0.5) 45%, transparent);
		animation: gloom 2.7s ease-in-out both;
	}
	@keyframes spill {
		0% {
			opacity: 0;
			transform: scaleX(0.12);
		}
		18% {
			opacity: 0.8;
		}
		100% {
			opacity: 0;
			transform: scaleX(1);
		}
	}
	@keyframes spill-big {
		0% {
			opacity: 0;
			transform: scaleX(0.12);
		}
		14%,
		45% {
			opacity: 1;
		}
		30% {
			opacity: 0.55;
			transform: scaleX(1);
		}
		100% {
			opacity: 0;
			transform: scaleX(1);
		}
	}
	@keyframes gloom {
		0%,
		100% {
			opacity: 0;
		}
		25%,
		65% {
			opacity: 1;
		}
	}
	@keyframes pill-out {
		0%,
		100% {
			filter: brightness(1);
		}
		20%,
		30%,
		62% {
			filter: brightness(0.6) saturate(0.5);
		}
		25%,
		36%,
		50% {
			filter: brightness(0.12) saturate(0);
		}
	}

	/* Mobile top bar & drawer */
	.top {
		display: none;
	}
	.brand {
		text-decoration: none;
		font-size: 1.05rem;
		flex-shrink: 0;
	}
	.land-tabs {
		display: none;
	}
	.burger,
	.top-team {
		width: 44px;
		height: 44px;
		min-height: 44px;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--text-2);
		display: grid;
		place-items: center;
		flex-shrink: 0;
		-webkit-tap-highlight-color: transparent;
	}
	.top-team:hover:not(:disabled),
	.top-team:active:not(:disabled) {
		background: transparent;
		border-color: transparent;
	}
	.top-p3 {
		width: 28px;
		height: 28px;
		border-radius: 8px;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-family: var(--font-pixel);
		font-size: 10px;
		font-weight: 700;
	}
	.mob-bell {
		position: relative;
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		color: var(--text-2);
		flex-shrink: 0;
	}
	.mini-war {
		display: none;
		min-width: 0;
	}
	.side-emb {
		--s: 28px;
	}
	.mob-tabs {
		display: none;
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.shell:not(.playing):not(.locked) .content {
			padding-bottom: calc(60px + env(safe-area-inset-bottom));
		}
		.mob-tabs {
			position: fixed;
			left: 0;
			right: 0;
			bottom: 0;
			z-index: 25;
			display: grid;
			grid-auto-flow: column;
			grid-auto-columns: minmax(0, 1fr);
			padding: 4px max(2px, env(safe-area-inset-right)) max(6px, env(safe-area-inset-bottom)) max(2px, env(safe-area-inset-left));
			background: var(--black);
		}
		/* The bar's torn edge: the side's colour, then the bar's black over it. */
		.mob-tabs::before,
		.mob-tabs::after {
			content: '';
			position: absolute;
			z-index: -1;
			inset: -9px 0 auto;
			height: 10px;
			background: var(--accent);
			clip-path: polygon(0 60%, 9% 10%, 21% 70%, 34% 20%, 47% 80%, 58% 0, 71% 60%, 83% 15%, 92% 70%, 100% 30%, 100% 100%, 0 100%);
		}
		.mob-tabs::after {
			inset-block-start: -6px;
			height: 7px;
			background: var(--black);
		}
		.mark {
			--w: calc((100% - 4px) / var(--n));
			position: absolute;
			top: 4px;
			left: 2px;
			width: var(--w);
			height: 48px;
			translate: calc(100% * var(--at)) 0;
			transition: translate var(--go);
		}
		.mark::before {
			content: '';
			position: absolute;
			inset: 0 2px;
			background: var(--cream);
			rotate: -3deg;
		}
		.mob-tabs a,
		.mob-tabs button {
			position: relative;
			min-height: 48px;
			padding: 4px 2px;
			border: 0;
			border-radius: 10px;
			background: transparent;
			display: flex;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			gap: 2px;
			color: var(--cream);
			font-size: 10px;
			font-weight: 600;
			text-decoration: none;
			transition: color var(--go);
		}
		.mob-tabs a span,
		.mob-tabs button span {
			max-width: 100%;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
		.mob-tabs.nuz a,
		.mob-tabs.nuz button {
			padding: 4px 1px;
			font-size: 9.5px;
			letter-spacing: -0.01em;
		}
		.mob-tabs button:hover:not(:disabled),
		.mob-tabs button:active:not(:disabled) {
			background: transparent;
			border-color: transparent;
		}
		.mob-tabs a.on,
		.mob-tabs button.on {
			color: var(--black);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.rail-pop,
		.rail-cue {
			transition: none;
		}
		.mark,
		.mob-tabs a,
		.mob-tabs button {
			transition: none;
		}
	}
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px) {
		.shell {
			--bar: calc(46px + env(safe-area-inset-top));
			--edge: 0px;
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto 1fr;
		}
		.rail-col {
			display: none;
		}
		.shell.locked {
			grid-template-rows: minmax(0, 1fr);
		}
		.shell.fixed {
			grid-template-rows: auto minmax(0, 1fr);
		}
		.top {
			position: sticky;
			top: 0;
			z-index: 25;
			min-height: 46px;
			box-sizing: border-box;
			padding: env(safe-area-inset-top) max(4px, env(safe-area-inset-right)) 0 max(4px, env(safe-area-inset-left));
			display: flex;
			align-items: center;
			gap: 6px;
			background: color-mix(in srgb, var(--bg) 86%, transparent);
			backdrop-filter: blur(8px);
			border-bottom: 1px solid var(--border);
		}
		.war-strip {
			display: none;
		}
		.mini-war {
			display: inline-flex;
			align-items: center;
			gap: 5px;
			font-size: 12px;
			text-decoration: none;
		}
		.mini-war .war-track {
			width: 64px;
			height: 14px;
			--war-h: 14px;
			border-radius: 999px;
			overflow: hidden;
			position: relative;
		}
		.mini-war .war-m,
		.mini-war .war-a {
			min-width: 2.35em;
		}
		.mini-war .war-m {
			justify-content: flex-end;
		}
		.mini-war .war-a {
			justify-content: flex-start;
		}
	}

	/* Portrait phones (all screens, including /play): Team emblem on left opens the poster menu,
	   full-width Hoenn war bar spans the middle, and notification bell sits on the right. */
	@media (max-width: 767px) and (min-height: 501px) {
		.top .brand {
			display: none;
		}
		.top .mob-bell .badge {
			top: max(2px, calc(50% - 17px));
			right: 4px;
		}
		.top .mini-war {
			position: absolute;
			top: env(safe-area-inset-top);
			bottom: 0;
			left: 50px;
			right: 50px;
		}
	}

	/* /play on a phone or touch tablet (UX pass chunk 2; HANDHELD in handheld.svelte.ts): one screen.
	   Portrait: Team emblem (menu), full war bar, bell. Landscape: no rail, no top bar; the pad has the menu. */
	@media (max-width: 767px), (pointer: coarse) and (max-width: 1024px), (max-height: 500px) and (max-width: 960px) {
		.shell.playing {
			--edge: 0px;
			height: 100svh;
			height: 100dvh;
			grid-template-rows: auto minmax(0, 1fr);
			overflow: hidden;
			overscroll-behavior: none;
		}
		.playing .rail-col {
			display: none;
		}
		.playing .top {
			position: sticky;
			top: 0;
			z-index: 25;
			min-height: 46px;
			box-sizing: border-box;
			padding: env(safe-area-inset-top) max(4px, env(safe-area-inset-right)) 0 max(4px, env(safe-area-inset-left));
			display: flex;
			align-items: center;
			gap: 6px;
			background: color-mix(in srgb, var(--bg) 86%, transparent);
			backdrop-filter: blur(8px);
			border-bottom: 1px solid var(--border);
		}
		.playing .wash {
			height: 100%; /* the game starts right under the bar */
		}
		.playing .war-strip,
		.playing .top .brand {
			display: none;
		}
		.mini-war {
			display: inline-flex;
			align-items: center;
			gap: 6px;
			font-size: 12px;
			text-decoration: none;
		}
		/* The whole width between the team button and the bell: a camera over the middle hides the
		   front line, not the bar (in fullscreen it sits in the lens socket below). */
		.playing .top .mini-war {
			position: absolute;
			top: env(safe-area-inset-top);
			bottom: 0;
			left: 50px;
			right: 50px;
		}
		.mini-war .war-track {
			width: 72px;
			height: 14px;
			--war-h: 14px;
			border-radius: 999px;
			overflow: hidden;
			position: relative;
		}
	}
	/* Upright: the desktop's bar in small. It takes the whole width, the numbers stand in its ends and the
	   change flies along it. */
	@media (min-height: 501px) and ((max-width: 767px) or ((pointer: coarse) and (max-width: 1024px))) {
		.shell .top .mini-war {
			isolation: isolate;
			justify-content: space-between;
			padding: 0 9px;
			font-size: 16px;
		}
		.top .mini-war .war-track {
			position: absolute;
			inset: calc(50% - 11px) 0 auto;
			z-index: -1;
			width: auto;
			height: 22px;
			--war-h: 22px;
			box-shadow:
				0 0 0 1px var(--border-strong),
				0 2px 8px rgb(0 0 0 / 0.45);
		}
		.top .mini-war :global(.wn) {
			--fx: clamp(40px, 12vw - 3px, 48px); /* between the number and the lens */
			--fy: 0px;
			--punch: 1.1;
			color: #fff;
		}
		.top .mini-war :global(.wn[data-side='aqua']) {
			--fx: clamp(-48px, 3px - 12vw, -40px);
		}
		.top .mini-war .war-m {
			justify-content: flex-start;
		}
		.top .mini-war .war-a {
			justify-content: flex-end;
		}
	}
	/* Fullscreen portrait: every screen's top bar sits under the front camera with the exact same
	   centred black lens socket at the halfway line — switching from /play never shifts the notch. */
	@media (display-mode: fullscreen) and (min-height: 501px) and ((max-width: 767px) or ((pointer: coarse) and (max-width: 1024px))) {
		/* The bar's row centres on the camera: the cutout's height is twice the camera's middle (Pixel 10
		   and other tall-cutout phones report >46px, so let --bar grow with the cutout rather than capping
		   at 46px). No cutout reported (inset 0: the camera is outside the page) keeps the whole 46px bar. */
		.shell {
			--bar: clamp(32px, max(env(safe-area-inset-top), calc(46px - env(safe-area-inset-top) * 100)), 84px);
		}
		.shell .top {
			padding-top: 0;
			min-height: var(--bar);
			height: var(--bar);
		}
		.shell .top .top-team,
		.shell .top .mob-bell {
			height: var(--bar);
			min-height: 0;
		}
		.shell .top .mini-war {
			top: 0;
			bottom: auto;
			height: var(--bar);
		}
		/* On the mini-war, the same distance from both edges; the track is pushed by the two percentages. */
		.top .mini-war::after {
			content: '';
			position: absolute;
			left: 50%;
			/* On the camera's middle (half the cutout), or the bar's when none is reported; free to hang
			   below the bar, as a punch-hole wider than the bar does. ponytail: --lens sized by eye for a
			   Pixel 10; tune it if a phone's hole shows around the socket. */
			top: max(calc(env(safe-area-inset-top) / 2), calc(23px - env(safe-area-inset-top) * 100));
			z-index: 4;
			width: var(--lens, 30px);
			height: var(--lens, 30px);
			translate: -50% -50%;
			border-radius: 50%;
			background: radial-gradient(circle at 35% 30%, #1d2533, #000 62%);
			box-shadow:
				0 0 0 2px color-mix(in srgb, var(--border-strong) 85%, #000),
				0 0 0 3.5px rgb(255 255 255 / 0.08),
				0 0 10px rgb(0 0 0 / 0.7);
			pointer-events: none;
		}
		/* A side at half the map or more: the lens rings in its colour. */
		.top .mini-war[data-lead]::after {
			box-shadow:
				0 0 0 2px var(--lead),
				0 0 0 3.5px color-mix(in srgb, var(--lead) 35%, transparent),
				0 0 12px color-mix(in srgb, var(--lead) 70%, transparent);
			transition: box-shadow 0.6s;
		}
		.mini-war[data-lead='magma'] {
			--lead: var(--magma);
		}
		.mini-war[data-lead='aqua'] {
			--lead: var(--aqua);
		}
		/* Within 3 points of half the map: the ring swings between the two sides. */
		.top .mini-war[data-fight]::after {
			animation: lens-fight 1.6s ease-in-out infinite alternate;
		}
	}
	/* War moments on the lens: a gain bursts a ring out of it (two for the lead), a loss puts it out. */
	@media (display-mode: fullscreen) and (min-height: 501px) and ((max-width: 767px) or ((pointer: coarse) and (max-width: 1024px))) {
		.top .mini-war[data-kind='gain']::before {
			content: '';
			position: absolute;
			left: 50%;
			top: max(calc(env(safe-area-inset-top) / 2), calc(23px - env(safe-area-inset-top) * 100));
			z-index: 3;
			width: var(--lens, 30px);
			height: var(--lens, 30px);
			translate: -50% -50%;
			border-radius: 50%;
			box-shadow:
				0 0 0 3px var(--mine),
				0 0 16px 5px var(--mine);
			pointer-events: none;
			animation: lens-burst 750ms cubic-bezier(0.1, 0.7, 0.3, 1) 230ms both;
		}
		/* The game starts right under the bar there: the ring stays in it. */
		.playing .top .mini-war[data-kind='gain']::before {
			--burst: 1.4;
			box-shadow:
				0 0 0 3px var(--mine),
				0 0 7px 3px var(--mine);
		}
		.top .mini-war[data-kind='gain'][data-big]::before {
			animation-iteration-count: 2;
		}
		.top .mini-war[data-kind='gain']::after {
			animation: lens-hit 800ms cubic-bezier(0.2, 0.9, 0.2, 1) 200ms both;
		}
		.top .mini-war[data-kind='loss']::after {
			animation: lens-cold 2.7s ease-in-out both;
		}
		.top .mini-war[data-kind='loss'][data-big]::after {
			animation-name: pill-out;
		}
	}
	@keyframes lens-burst {
		from {
			opacity: 1;
			scale: 1;
		}
		to {
			opacity: 0;
			scale: var(--burst, 2.3);
		}
	}
	@keyframes lens-hit {
		0%,
		100% {
			scale: 1;
		}
		16% {
			scale: 1.28;
		}
		38% {
			scale: 0.93;
		}
		60% {
			scale: 1.06;
		}
	}
	@keyframes lens-cold {
		0%,
		100% {
			filter: brightness(1);
		}
		25%,
		65% {
			filter: brightness(0.15) saturate(0);
		}
	}
	@keyframes lens-fight {
		from {
			box-shadow:
				0 0 0 2px var(--magma),
				0 0 0 3.5px color-mix(in srgb, var(--magma) 35%, transparent),
				0 0 12px color-mix(in srgb, var(--magma) 70%, transparent);
		}
		to {
			box-shadow:
				0 0 0 2px var(--aqua),
				0 0 0 3.5px color-mix(in srgb, var(--aqua) 35%, transparent),
				0 0 12px color-mix(in srgb, var(--aqua) 70%, transparent);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.mini-war[data-fight]::after,
		.mini-war[data-kind]::before,
		.mini-war[data-kind]::after,
		.war-field[data-kind] {
			animation: none !important;
		}
		.mini-war[data-kind]::before {
			opacity: 0;
		}
		.wash[data-kind] {
			animation: gloom 2s linear both !important;
		}
	}
	/* Landscape phones: slim 40px top bar with safe-area side padding, inline quick-nav tabs (since bottom
	   tabs hide in landscape) and a sleek inline war bar — no fake top-center camera lens (camera is on the side). */
	@media (max-height: 500px) and (max-width: 960px) {
		.whatnow-item {
			display: none;
		}
		.shell.playing {
			--bar: 0px;
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: minmax(0, 1fr);
		}
		.playing .content {
			grid-row: 1;
		}
		.playing .rail-col,
		.playing .top {
			display: none;
		}
		.shell:not(.playing) {
			--bar: 40px;
		}
		.shell:not(.playing) .top {
			min-height: 40px;
			padding: 0 max(8px, env(safe-area-inset-right)) 0 max(6px, env(safe-area-inset-left));
			gap: 4px;
		}
		.shell:not(.playing) .top .top-team {
			width: 38px;
			height: 38px;
			min-height: 38px;
		}
		.shell:not(.playing) .top .side-emb {
			--s: 24px;
		}
		.shell:not(.playing) .top .brand {
			font-size: 0.9rem;
			margin-right: 4px;
		}
		.shell:not(.playing) .top .land-tabs {
			display: inline-flex;
			align-items: center;
			gap: 2px;
			padding: 2px;
			border-radius: 9px;
			background: var(--sunk);
			border: 1px solid var(--border);
		}
		.shell:not(.playing) .top .land-tabs a {
			display: inline-flex;
			align-items: center;
			gap: 4px;
			height: 30px;
			padding: 0 8px;
			border-radius: 7px;
			color: var(--muted);
			font-size: 0.74rem;
			font-weight: 600;
			text-decoration: none;
			white-space: nowrap;
		}
		.shell:not(.playing) .top .land-tabs a :global(svg) {
			width: 16px;
			height: 16px;
			flex-shrink: 0;
		}
		.shell:not(.playing) .top .land-tabs a.on {
			background: color-mix(in srgb, var(--accent) 18%, var(--panel));
			color: var(--accent-tint);
		}
		.shell:not(.playing) .top .mini-war .war-track {
			width: 78px;
		}
		.shell:not(.playing) .top .mob-bell {
			width: 36px;
			height: 36px;
		}
		.shell:not(.playing) .top .mob-bell .badge {
			top: 3px;
			right: 3px;
		}
		.shell:not(.playing) .top .side-emb {
			--s: 24px;
			margin-inline: 2px 4px;
		}
	}
	@media (max-height: 500px) and (max-width: 860px) {
		.shell:not(.playing) .top .land-tabs.nuz a {
			padding: 0 7px;
		}
		.shell:not(.playing) .top .land-tabs.nuz a span {
			display: none;
		}
	}
	@media (max-height: 500px) and (max-width: 780px) {
		.shell:not(.playing) .top .land-tabs a {
			padding: 0 7px;
		}
		.shell:not(.playing) .top .land-tabs a span {
			display: none;
		}
		.shell:not(.playing) .top .mini-war .war-track {
			width: 56px;
		}
	}

	@media (display-mode: fullscreen) {
		.top {
			padding-top: 0;
		}
		.drawer-in {
			padding-top: 12px;
			padding-left: 14px;
		}
	}

	/* Drawer (PPPPv2-inspired sleek borderless list + rich Trainer profile card) */
	.drawer {
		margin: 0;
		padding: 0;
		width: min(304px, 84vw);
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		border: 0;
		border-right: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		outline: none;
		overflow-y: auto; /* a landscape phone is shorter than the menu */
	}
	.drawer[open] {
		animation: slide-in var(--in);
	}
	.drawer::backdrop {
		background: var(--scrim);
	}
	@keyframes slide-in {
		from {
			transform: translateX(-100%);
		}
	}
	@keyframes fade-in {
		from {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.drawer[open] {
			animation-name: fade-in;
		}
	}
	.drawer-in {
		box-sizing: border-box;
		min-height: 100%;
		padding: max(14px, env(safe-area-inset-top)) 14px max(14px, env(safe-area-inset-bottom)) max(14px, env(safe-area-inset-left));
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.drawer-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 4px;
		font-size: 18px;
	}
	.drawer-sep {
		height: 1px;
		margin: 2px 10px;
		background: var(--rule);
		flex-shrink: 0;
	}
	.me {
		padding: 11px 10px 11px 12px;
		border-radius: 14px;
		display: flex;
		align-items: center;
		gap: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
		color: inherit;
		text-decoration: none;
		transition: background 120ms ease, border-color 120ms ease;
	}
	.me:hover {
		background: var(--raised);
		border-color: var(--border-strong);
	}
	.me .avatar {
		width: 42px;
		height: 42px;
		font-size: 14px;
	}
	.me-info {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.me-name {
		font-size: 15px;
		line-height: 1.2;
		color: var(--text);
		overflow-wrap: anywhere;
	}
	.me-sub {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 6px;
		font-size: 12px;
		line-height: 1.25;
	}
	.me-side {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-weight: 600;
	}
	.me-emb {
		--s: 14px;
	}
	.me-game {
		font-weight: 700;
	}
	.me-game[data-game='ruby'] {
		color: #f87171;
	}
	.me-game[data-game='sapphire'] {
		color: #38bdf8;
	}
	.me-game[data-game='emerald'] {
		color: #4ade80;
	}
	.me-tier {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 5px;
		font-size: 12px;
		line-height: 1.25;
		margin-top: 1px;
	}
	.me-tier .num {
		color: var(--text);
	}
	.me-title {
		white-space: normal;
	}
	.me-chev {
		flex-shrink: 0;
		color: var(--muted);
	}
	.rows {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.rows a,
	.rows button {
		position: relative;
		min-height: 40px;
		padding: 0 12px;
		border-radius: 10px;
		border: 0;
		background: transparent;
		display: flex;
		align-items: center;
		gap: 12px;
		color: var(--text-2);
		text-decoration: none;
		font-size: 14px;
		font-weight: 600;
		min-width: 0;
		transition: background 120ms ease, color 120ms ease;
	}
	.rows a:hover,
	.rows button:hover:not(:disabled) {
		background: rgb(255 255 255 / 0.04);
		color: var(--text);
	}
	.rows a span,
	.rows button span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.rows a :global(svg),
	.rows button :global(svg) {
		flex-shrink: 0;
		width: 18px;
		height: 18px;
		opacity: 0.85;
	}
	.rows button {
		width: 100%;
		justify-content: flex-start;
	}
	.rows a.on {
		background: color-mix(in srgb, var(--accent) 16%, transparent);
		color: var(--accent-tint);
	}
	.rows a.on :global(svg) {
		opacity: 1;
	}
	.rows .badge {
		position: static;
		margin-left: auto;
	}
	.drawer-foot {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding-top: 8px;
		border-top: 1px solid var(--rule);
	}
	.signout-btn {
		min-height: 40px;
		padding: 0 12px;
		border: 0;
		border-radius: 10px;
		background: transparent;
		display: inline-flex;
		align-items: center;
		gap: 12px;
		color: var(--text-2);
		font-size: 14px;
		font-weight: 600;
	}
	.signout-btn:hover {
		background: rgb(255 255 255 / 0.04);
		color: var(--text);
	}
	.ver {
		font-size: 12px;
		padding-right: 8px;
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.drawer {
			width: min(460px, 78vw);
		}
		.drawer-in {
			padding: 10px 14px max(10px, env(safe-area-inset-bottom));
			gap: 6px;
		}
		.drawer-head .burger {
			width: 36px;
			height: 36px;
			min-height: 36px;
		}
		.me {
			padding: 8px 10px;
		}
		.me .avatar {
			width: 36px;
			height: 36px;
		}
		.rows {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 2px 4px;
		}
		.rows a,
		.rows button {
			min-height: 34px;
			padding: 0 9px;
			font-size: 13px;
			gap: 8px;
		}
		.rows .whatnow-item {
			display: none;
		}
		.drawer-foot {
			padding-top: 4px;
		}
		.signout-btn {
			min-height: 34px;
			font-size: 13px;
		}
	}

	/* Reef stands lower on the menu's edge (baritone); Cinder rides higher (higher tone). */
	.menu-host {
		position: absolute;
		z-index: 1; /* over the torn edge */
		left: 186px;
		bottom: 74px;
		width: 156px;
		pointer-events: none;
	}
	.menu-host.high {
		top: 78px;
		bottom: auto;
	}
	.rail-pop .rail {
		position: relative;
		z-index: 1;
		flex: 1;
	}
	.rail-foot {
		position: relative;
		z-index: 1;
	}
	/* Subtle desktop duet balance bar showing who currently leads the mic as you move from Play. */
	.duet-bar {
		position: relative;
		z-index: 1;
		display: flex;
		align-items: center;
		gap: 7px;
		padding: 4px 16px 2px 17px;
		font-size: 10px;
		font-weight: 800;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		user-select: none;
	}
	.duet-tag {
		opacity: 0.55;
		transition: opacity 220ms ease;
	}
	.duet-tag.lead {
		opacity: 1;
	}
	.duet-tag.m {
		color: var(--magma-tint);
	}
	.duet-tag.a {
		color: var(--aqua-tint);
	}
	.duet-track {
		flex: 1;
		height: 6px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--aqua);
		box-shadow: inset 0 0 0 1px rgb(0 0 0 / 0.35);
	}
	.duet-track i {
		display: block;
		height: 100%;
		background: var(--magma);
		transition: width 260ms ease;
	}
	/* The phone's menu is the sidebar: the same panel, dragged in from either side. */
	.more-scrim,
	.more-sheet {
		display: none;
	}
	@media (max-width: 767px), (max-height: 500px) and (max-width: 960px), (pointer: coarse) and (max-width: 1024px) {
		.more-scrim {
			display: block;
			position: fixed;
			inset: 0;
			z-index: 23;
			padding: 0;
			border: 0;
			border-radius: 0;
			background: var(--scrim);
			transition: opacity 280ms;
		}
		.more-scrim:is(:hover, :active):not(:disabled) {
			background: var(--scrim);
		}
		.more-sheet {
			position: fixed;
			top: var(--bar);
			bottom: calc(58px + env(safe-area-inset-bottom));
			left: 0;
			z-index: 24;
			display: flex;
			width: 268px;
			touch-action: pan-y;
			transition: translate 280ms cubic-bezier(0.2, 0.7, 0.2, 1);
		}
		.more-sheet.held {
			transition: none;
		}
		.shell.playing .more-sheet {
			bottom: 0;
			padding-bottom: env(safe-area-inset-bottom);
		}
		.more-sheet .rail {
			position: relative;
			z-index: 1;
			padding-left: max(14px, env(safe-area-inset-left));
		}
		.more-sheet .rail-foot {
			padding: 6px 14px 22px 17px; /* clear of the tabs' torn edge */
		}
		/* From the right: the edge and the host on its left, the words as they are. */
		.more-sheet.right {
			left: auto;
			right: 0;
		}
		.more-sheet.right::before {
			inset: 0 auto 0 -18px;
			scale: -1 1;
		}
		.more-sheet.right::after {
			inset: 0 auto 0 -14px;
			scale: -1 1;
		}
		.more-sheet.right .rail {
			padding-left: 20px;
		}
		.more-sheet .menu-host {
			bottom: 118px;
			left: 204px;
			width: min(156px, 23dvh);
		}
		.more-sheet .menu-host.high {
			top: 72px;
			bottom: auto;
		}
		.more-sheet.right .menu-host {
			left: -104px;
		}
		.more-play {
			position: relative;
			z-index: 1;
			display: flex;
			flex-wrap: wrap;
			gap: 6px;
			padding: 4px 12px 4px 17px;
		}
		.more-play button {
			min-height: 36px;
			padding: 0 12px;
			border: 0;
			border-radius: 0;
			background: color-mix(in srgb, var(--sb-ink) 14%, transparent);
			color: var(--sb-ink);
			font-size: 0.8rem;
			font-style: italic;
			font-weight: 800;
			clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		.more-sheet {
			bottom: 0;
			width: 428px;
		}
		.more-sheet .rail {
			display: grid;
			grid-template-columns: repeat(2, max-content);
			align-content: start;
			gap: 0 22px;
			padding-top: 6px;
		}
		.more-sheet .rail .p3 {
			grid-column: 1 / -1;
			margin: 8px 0 10px 6px;
		}
		.more-sheet .p3 .wordmark {
			font-size: 1.7rem;
		}
		.more-sheet .menu-host {
			left: 372px;
			bottom: 8px;
			width: 140px;
		}
		.more-sheet .menu-host.high {
			top: 12px;
			bottom: auto;
		}
		.more-sheet.right .menu-host {
			left: -98px;
		}
		.more-sheet .rail-foot {
			padding: 2px 14px max(6px, env(safe-area-inset-bottom)) 17px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.more-sheet,
		.more-scrim {
			transition: none;
		}
	}
</style>
