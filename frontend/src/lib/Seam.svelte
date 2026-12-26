<script lang="ts">
	// Moving between screens: one land, the war seam is the edge of the next place. The browser's view
	// transition holds the last screen; this picks the way, measures, and lends it the seam. The bars
	// have names of their own (view-transition-name), so they stay put.
	import { onNavigate } from '$app/navigation';
	import { way } from './place.ts';

	let moves = 0;
	onNavigate((nav) => {
		const dir = nav.from && nav.to && way(nav.from.url.pathname, nav.to.url.pathname);
		if (!dir || !document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		if (nav.type === 'popstate' && nav.event.hasUAVisualTransition) return; // the phone's own back swipe already moved it
		const root = document.documentElement;
		const box = document.querySelector('.content')?.getBoundingClientRect();
		if (!box) return;
		const n = ++moves;
		const y = scrollY;
		root.dataset.go = dir;
		root.style.setProperty('--go-x', `${box.left}px`);
		root.style.setProperty('--go-w', `${box.width}px`);
		return new Promise<void>((resolve) => {
			const move = document.startViewTransition(async () => {
				resolve();
				await nav.complete.catch(() => {});
				root.style.setProperty('--go-y', `${scrollY - y}px`); // the last screen stays where it was scrolled to
				root.dataset.seam = '';
			});
			move.ready.catch(() => {}); // skipped: a newer move, or a hidden page
			move.finished.finally(() => {
				if (n !== moves) return;
				delete root.dataset.go;
				delete root.dataset.seam;
			});
		});
	});
</script>

<div class="seam" aria-hidden="true"><i></i><i></i><i></i><i></i></div>

<style>
	.seam {
		display: none;
		position: fixed;
		inset: 0 auto 0 var(--go-x);
		width: 58px;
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
			.rail-col {
				view-transition-name: rail;
			}
			.playing .rail-col {
				view-transition-name: rail-slim; /* two rails: one leaves, the other comes */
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
		:root[data-go]::view-transition-old(rail):only-child,
		:root[data-go]::view-transition-old(rail-slim):only-child {
			opacity: 1;
			animation: rail-out var(--go) both;
		}
		:root[data-go]::view-transition-new(rail):only-child,
		:root[data-go]::view-transition-new(rail-slim):only-child {
			animation: rail-in var(--go) both;
		}
		:root {
			--go: 440ms cubic-bezier(0.32, 0.02, 0.12, 1);
			--go-in: calc(var(--go-w) + 58px);
			--go-out: -34%;
			--seam-from: var(--go-w);
			--seam-to: -58px;
		}
		:root[data-go='l'] {
			--go-in: calc(var(--go-w) * -1 - 58px);
			--go-out: 34%;
			--seam-from: -58px;
			--seam-to: var(--go-w);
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
		@keyframes rail-out {
			to {
				translate: -110% 0;
			}
		}
		@keyframes rail-in {
			from {
				translate: -110% 0;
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
