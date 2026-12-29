<script lang="ts">
	// Moving between screens: one land, the war seam is the edge of the next place. The browser's view
	// transition holds the last screen; this picks the way, measures, and lends it the seam. The bars
	// have names of their own (view-transition-name), so they stay put.
	import { goto, onNavigate } from '$app/navigation';
	import * as brain from './api.ts';
	import { effects } from './calm.svelte.ts';
	import { ground, way } from './place.ts';

	let { side = null }: { side?: brain.Side | null } = $props();

	const still = () => effects.calm;
	const waitAtMost = (ms: number, p: Promise<unknown>) => Promise.race([p, new Promise((r) => setTimeout(r, ms))]);

	// The drag: the next place comes in behind the seam under the finger, and the screen you leave gives way
	// a third as fast. Letting go hands both, where they are, to the move below; or they go back.
	let seam: HTMLElement;
	let peek: HTMLElement;
	let next = $state<string | null>(null); // the screen the finger pulls in
	let dx = 0;
	let back: ReturnType<typeof setTimeout> | undefined;
	const nextPlace = $derived(next && ground(next));
	const leaving = () => [...document.querySelectorAll<HTMLElement>('.content > .place, .content > main')];
	const SEAM = 58;
	const AWAY = 0.34;
	function put(x: number, w: number, ease = '') {
		const right = next !== null && way(location.pathname, next) === 'r';
		for (const el of leaving()) {
			el.style.transition = ease;
			el.style.translate = `${x * AWAY}px`;
		}
		seam.style.transition = peek.style.transition = ease;
		seam.style.translate = `${right ? w + x : x - SEAM}px`;
		peek.style.translate = `${right ? w + x + SEAM : x - w - SEAM}px`;
	}
	function clear() {
		clearTimeout(back);
		back = undefined;
		dx = 0;
		next = null;
		delete document.documentElement.dataset.drag;
		for (const el of [...leaving(), seam, peek]) el.style.translate = el.style.transition = '';
	}
	/** The finger is x px along on its way to the screen at to. */
	export function drag(to: string, x: number) {
		if (back) clear();
		next = to;
		dx = x;
		document.documentElement.dataset.drag = way(location.pathname, to) ?? 'r';
		put(x, innerWidth);
	}
	/** The finger let go: on to the next screen, or back. */
	export function drop(go: boolean) {
		if (!next) return;
		if (go) return void goto(next).catch(() => drop(false));
		put(0, innerWidth, still() ? '' : 'translate 280ms cubic-bezier(0.2, 0.7, 0.2, 1)');
		back = setTimeout(clear, 290);
	}

	let moves = 0;
	onNavigate((nav) => {
		const dir = nav.from && nav.to && way(nav.from.url.pathname, nav.to.url.pathname);
		const box = document.querySelector('.content')?.getBoundingClientRect();
		const plain =
			!dir ||
			!box ||
			!document.startViewTransition ||
			still() ||
			(nav.type === 'popstate' && nav.event.hasUAVisualTransition); // the phone's own back swipe already moved it
		if (plain) return void nav.complete.finally(clear);
		const root = document.documentElement;
		const n = ++moves;
		const y = scrollY;
		const x = Math.abs(dx);
		const w = box.width;
		const s = dir === 'r' ? 1 : -1;
		root.dataset.go = dir;
		const set = (name: string, v: string) => root.style.setProperty(name, v);
		set('--go-x', `${box.left}px`);
		set('--go-in', `${s * (w + SEAM - x)}px`);
		set('--go-out', `${-s * AWAY * (w - x)}px`);
		set('--seam-from', `${dir === 'r' ? w - x : x - SEAM}px`);
		set('--seam-to', `${dir === 'r' ? -SEAM : w}px`);
		// From under a finger it is already on its way: no slow start, and only the time the rest takes.
		if (x) set('--go', `${Math.round(200 + 200 * (1 - x / w))}ms cubic-bezier(0.2, 0.7, 0.2, 1)`);
		return new Promise<void>((resolve) => {
			const move = document.startViewTransition(async () => {
				resolve();
				await nav.complete.catch(() => {});
				// The next screen comes in full: its answers were asked for when the finger landed (ahead.ts).
				await waitAtMost(250, brain.landed());
				await new Promise((r) => setTimeout(r)); // and are on the page
				clear();
				set('--go-y', `${scrollY - y}px`); // the last screen stays where it was scrolled to
				root.dataset.seam = '';
			});
			move.ready.catch(() => {}); // skipped: a newer move, or a hidden page
			move.finished.finally(() => {
				if (n !== moves) return;
				delete root.dataset.go;
				delete root.dataset.seam;
				root.style.removeProperty('--go');
			});
		});
	});
</script>

<div
	class="peek parallax"
	bind:this={peek}
	style:--scene={nextPlace ? `linear-gradient(rgb(20 9 15 / 0.66) 0 0), url(${brain.zoneScene(nextPlace, side)})` : null}
	aria-hidden="true"
></div>
<div class="seam" bind:this={seam} aria-hidden="true"><i></i><i></i><i></i><i></i></div>

<style>
	.seam {
		display: none;
		position: fixed;
		inset: 0 auto 0 var(--go-x);
		width: 58px;
		pointer-events: none;
	}
	/* Under the bars, over the page. */
	:global(:root[data-drag]) :is(.seam, .peek) {
		display: block;
		z-index: 20;
	}
	:global(:root[data-drag]) .seam {
		inset: 0 auto 0 0;
	}
	:global(:root[data-drag='l']) .seam i {
		scale: -1 1;
	}
	.peek {
		display: none;
		position: fixed;
		inset: var(--bar) 0 0;
		background: var(--bg);
		pointer-events: none;
	}
	:global(:root[data-seam]) .seam {
		display: block;
		view-transition-name: seam;
	}
	:global(:root[data-go='l']) .seam i {
		scale: -1 1;
	}
	i {
		--e: 0px;
		position: absolute;
		inset: 0;
		background: var(--black);
		clip-path: polygon(
			calc(var(--e) + 14px) 0,
			calc(var(--e) + 2px) 9%,
			calc(var(--e) + 17px) 17%,
			var(--e) 29%,
			calc(var(--e) + 13px) 38%,
			calc(var(--e) + 3px) 47%,
			calc(var(--e) + 18px) 58%,
			calc(var(--e) + 1px) 69%,
			calc(var(--e) + 15px) 79%,
			calc(var(--e) + 4px) 90%,
			calc(var(--e) + 16px) 100%,
			100% 100%,
			100% 0
		);
	}
	i:nth-child(2) {
		--e: 13px;
		background: var(--cream);
	}
	i:nth-child(3) {
		--e: 24px;
		background: var(--accent);
	}
	i:nth-child(4) {
		--e: 34px;
	}

	/* Names only while moving: a name makes a stacking context. */
	:global {
		:root[data-go] {
			.content {
				view-transition-name: place;
				background: var(--bg);
			}
			.rail-pop {
				view-transition-name: rail;
			}
			.rail-cue {
				view-transition-name: rail-cue;
			}
			.top {
				view-transition-name: top;
			}
			.war-strip {
				view-transition-name: war;
			}
			.mob-tabs {
				view-transition-name: tabs;
			}
			.more-sheet {
				view-transition-name: more;
			}
			.more-scrim {
				view-transition-name: more-scrim;
			}
			.ink-splat {
				view-transition-name: ink-splat;
			}
		}
		:root[data-go]::view-transition {
			pointer-events: none;
		}
		:root[data-go]::view-transition-group(*) {
			animation: none;
			z-index: 3;
		}
		:root[data-go]::view-transition-group(root) {
			z-index: 0;
		}
		:root[data-go]::view-transition-group(place) {
			z-index: 1;
			overflow: clip;
		}
		:root[data-go]::view-transition-group(seam) {
			z-index: 2;
		}
		/* The menu, sliding away over the move it started. */
		:root[data-go]::view-transition-group(more-scrim) {
			z-index: 2;
		}
		:root[data-go]::view-transition-group(more) {
			z-index: 4;
		}
		/* The splash of the pick that began it (splat.ts), over that menu. */
		:root[data-go]::view-transition-group(ink-splat) {
			z-index: 5;
		}
		/* What stays put is simply the new one. */
		:root[data-go]::view-transition-old(*) {
			animation: none;
			opacity: 0;
			mix-blend-mode: normal;
		}
		:root[data-go]::view-transition-new(*) {
			animation: none;
			mix-blend-mode: normal;
		}
		:root[data-go]::view-transition-old(place) {
			opacity: 1;
			animation: place-out var(--go) both;
		}
		:root[data-go]::view-transition-new(place) {
			animation: place-in var(--go) both;
		}
		:root[data-go]::view-transition-new(seam) {
			animation: seam var(--go) both;
		}
		/* /play has no tabs: they leave and come back in the same move. */
		:root[data-go]::view-transition-old(tabs):only-child {
			opacity: 1;
			animation: tabs-out var(--go) both;
		}
		:root[data-go]::view-transition-new(tabs):only-child {
			animation: tabs-in var(--go) both;
		}
		:root {
			--go: 440ms cubic-bezier(0.32, 0.02, 0.12, 1);
		}
		@keyframes place-in {
			from {
				translate: var(--go-in) 0;
			}
		}
		@keyframes place-out {
			from {
				translate: 0 var(--go-y, 0px);
			}
			to {
				translate: var(--go-out) var(--go-y, 0px);
			}
		}
		@keyframes seam {
			from {
				translate: var(--seam-from) 0;
			}
			to {
				translate: var(--seam-to) 0;
			}
		}
		@keyframes tabs-out {
			to {
				translate: 0 100%;
			}
		}
		@keyframes tabs-in {
			from {
				translate: 0 100%;
			}
		}
	}
</style>
