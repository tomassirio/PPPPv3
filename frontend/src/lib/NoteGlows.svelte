<script lang="ts" module>
	import { underYou } from '#lib/ground.ts';
</script>

<script lang="ts">
	// Notes on the ground, under the ghosts (social spec, "On the screen"): a glow on each note's tile,
	// public notes in --contested, team notes in their side's colour, pulsing. On the frame's camera,
	// so a glow stays on its tile while you walk; hidden while the overworld is not running.
	import { live } from '#lib/live.svelte.ts';
	import { type Scene, camOn, popupClip, tileAt } from '#lib/ground.ts';

	/** Whose ground: /play's own by default, a watched Pib's on a watch screen. */
	let { scene = live }: { scene?: Scene } = $props();
	import { SCREEN_H, SCREEN_W } from '#lib/ghosts.ts';

	const cam = $derived(camOn(scene.cam, scene.here));
	const glows = $derived.by(() => {
		if (!cam) return [];
		return (scene.ground.notes ?? []).flatMap((n) => {
			const t = tileAt(n.x, n.y, cam);
			return t ? [{ id: n.id, ...t, side: n.scope === 'team' ? n.side : undefined }] : [];
		});
	});
</script>

<div class="layer" style:clip-path={popupClip(cam)} aria-hidden="true">
	{#each glows as g (g.id)}
		<span class="glow" class:under={underYou(g)} data-side={g.side} style:left="{(g.x / SCREEN_W) * 100}%" style:top="{(g.y / SCREEN_H) * 100}%">
			<svg viewBox="0 0 16 16" shape-rendering="crispEdges">
				<path class="ring" d="M5 4h6v1H5zM3 5h2v1H3zm8 0h2v1h-2zM2 6h1v1H2zm11 0h1v1h-1zM1 7h1v3H1zm13 0h1v3h-1zM2 10h1v1H2zm11 0h1v1h-1zM3 11h2v1H3zm8 0h2v1h-2zM5 12h6v1H5z" />
				<path class="script" d="M4 7h3v1H4zm5 0h1v1H9zm2 0h1v2h-1zM6 8h4v1H6zM4 9h1v1H4zm3 0h1v1H7zm2 0h1v1H9zM5 6h1v1H5zm5 4h2v1h-2z" />
				<path class="core" d="M7 8h2v1H7z" />
			</svg>
			<i class="ember"></i><i class="ember"></i><i class="ember"></i>
		</span>
	{/each}
</div>

<style>
	.layer {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	/* A rune lying on the ground (souls-marks spec; public notes rune gold, not --contested): a ring with script in it,
	   16x16 GBA px, over a soft glow that breathes, with embers rising off it. */
	.glow {
		--c: var(--rune);
		--rune: #ff9d2e;
		position: absolute;
		width: calc(16 / 240 * 100%);
		height: calc(16 / 160 * 100%);
	}
	.glow.under {
		opacity: 0.45;
	}
	.glow[data-side] {
		--c: var(--accent);
	}
	.glow::before {
		content: '';
		position: absolute;
		inset: 5% -40% -10%;
		border-radius: 50%;
		background: radial-gradient(closest-side, color-mix(in srgb, var(--c) 55%, transparent) 35%, color-mix(in srgb, var(--c) 30%, transparent) 65%, transparent);
		animation: breathe 2.4s ease-in-out infinite alternate;
	}
	.glow svg {
		position: relative;
		display: block;
		width: 100%;
		height: 100%;
		filter: drop-shadow(0 0 calc(0.5 * var(--px)) color-mix(in srgb, var(--c) 60%, #000)) drop-shadow(0 0 calc(1.5 * var(--px)) var(--c));
	}
	.glow .ring {
		fill: var(--c);
	}
	.glow .script {
		fill: color-mix(in srgb, var(--c) 20%, #fff3d6);
	}
	.glow .core {
		fill: #fff3d6;
	}
	.ember {
		position: absolute;
		bottom: 35%;
		width: var(--px);
		height: var(--px);
		background: color-mix(in srgb, var(--c) 50%, #fff3d6);
		box-shadow: 0 0 calc(1.5 * var(--px)) var(--c);
		opacity: 0;
		animation: ember 2.7s ease-out infinite;
	}
	.ember:nth-of-type(1) {
		left: 30%;
	}
	.ember:nth-of-type(2) {
		left: 55%;
		animation-delay: 0.9s;
	}
	.ember:nth-of-type(3) {
		left: 72%;
		animation-delay: 1.8s;
	}
	@keyframes breathe {
		from {
			opacity: 0.45;
			scale: 0.9;
		}
		to {
			opacity: 1;
			scale: 1.05;
		}
	}
	@keyframes ember {
		0% {
			opacity: 0;
			transform: none;
		}
		20% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translate(calc(1 * var(--px)), calc(-12 * var(--px)));
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.glow::before {
			animation: none;
			opacity: 0.8;
		}
		.ember {
			display: none;
		}
	}
</style>
