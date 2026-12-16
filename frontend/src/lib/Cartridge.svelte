<script lang="ts">
	import type { Game } from './api.ts';
	import { gameName } from './names.ts';

	// Interactive 3D GBA cartridge: real translucent cartridge art with layered 3D plastic thickness,
	// cursor-tracked perspective tilt, holographic foil glare, and floating animation on hover/pick.
	let {
		game,
		picked = false,
		disabled = false
	}: {
		game: Game;
		picked?: boolean;
		disabled?: boolean;
	} = $props();

	let hovering = $state(false);
	let rx = $state(0);
	let ry = $state(0);
	let gx = $state(50);
	let gy = $state(35);

	function onMove(e: PointerEvent) {
		if (disabled || e.pointerType !== 'mouse') return;
		const el = e.currentTarget as HTMLElement;
		const rect = el.getBoundingClientRect();
		const px = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
		const py = Math.max(0, Math.min(1, (e.clientY - rect.top) / rect.height));
		hovering = true;
		ry = (px - 0.5) * 32; // -16deg .. +16deg
		rx = (0.5 - py) * 24; // -12deg .. +12deg
		gx = Math.round(px * 100);
		gy = Math.round(py * 100);
	}

	function onLeave() {
		hovering = false;
		rx = 0;
		ry = 0;
		gx = 50;
		gy = 35;
	}

	const src = $derived(`/cartridges/${game}.png`);
</script>

<span
	class="cart3d {game}"
	role="presentation"
	class:hovering
	class:picked
	class:disabled
	style:--rx="{rx}deg"
	style:--ry="{ry}deg"
	style:--gx="{gx}%"
	style:--gy="{gy}%"
	onpointermove={onMove}
	onpointerleave={onLeave}
>
	<span class="body">
		<!-- Extruded 3D translucent plastic thickness layers -->
		<img class="layer back-3" {src} alt="" width="640" height="384" aria-hidden="true" draggable="false" />
		<img class="layer back-2" {src} alt="" width="640" height="384" aria-hidden="true" draggable="false" />
		<img class="layer back-1" {src} alt="" width="640" height="384" aria-hidden="true" draggable="false" />
		<!-- Main front cartridge face -->
		<img class="front" {src} alt="{gameName[game]} cartridge" width="640" height="384" draggable="false" />
		<!-- Dynamic holographic foil glare clipped to the cartridge silhouette -->
		<span class="glare" style:--mask="url({src})" aria-hidden="true"></span>
	</span>
</span>

<style>
	.cart3d {
		display: block;
		width: 100%;
		perspective: 920px;
		transform-style: preserve-3d;
	}
	.ruby {
		--glow: #ff3b52;
		--edge: #700c1a;
		--foil: #ff9aa6;
	}
	.sapphire {
		--glow: #3b82f6;
		--edge: #0c2666;
		--foil: #93c5fd;
	}
	.emerald {
		--glow: #22c55e;
		--edge: #064d21;
		--foil: #86efac;
	}

	.body {
		position: relative;
		display: block;
		width: 100%;
		transform-style: preserve-3d;
		will-change: transform;
		transform: rotateX(var(--rx, 0deg)) rotateY(var(--ry, 0deg)) translateZ(0);
		transition:
			transform 320ms cubic-bezier(0.22, 1, 0.36, 1),
			filter 240ms ease;
	}
	.cart3d.hovering:not(.disabled) .body {
		transform: rotateX(var(--rx)) rotateY(var(--ry)) translateY(-10px) scale(1.06) translateZ(18px);
		transition:
			transform 75ms linear,
			filter 200ms ease;
	}
	.cart3d.picked:not(.hovering):not(.disabled) .body {
		animation: cart-float 3.4s ease-in-out infinite;
	}
	@keyframes cart-float {
		0%,
		100% {
			transform: translateY(-12px) rotateX(6deg) rotateY(-8deg) scale(1.07);
		}
		50% {
			transform: translateY(-20px) rotateX(-4deg) rotateY(8deg) scale(1.08);
		}
	}

	.front,
	.layer {
		display: block;
		width: 100%;
		height: auto;
		user-select: none;
		pointer-events: none;
	}
	.layer {
		position: absolute;
		inset: 0;
		filter: brightness(0.42) saturate(1.35);
	}
	.back-1 {
		transform: translateZ(-3px);
		opacity: 0.92;
	}
	.back-2 {
		transform: translateZ(-6px);
		opacity: 0.85;
	}
	.back-3 {
		transform: translateZ(-10px);
		opacity: 0.78;
		filter: brightness(0.25) saturate(1.5) drop-shadow(0 16px 24px rgb(0 0 0 / 0.65));
	}
	.front {
		position: relative;
		transform: translateZ(1px);
		filter: drop-shadow(0 8px 16px rgb(0 0 0 / 0.55));
		transition: filter 220ms ease;
	}
	.cart3d.hovering:not(.disabled) .front {
		filter:
			drop-shadow(0 0 18px color-mix(in srgb, var(--glow) 60%, transparent))
			drop-shadow(0 16px 26px rgb(0 0 0 / 0.65));
	}
	.cart3d.picked:not(.disabled) .front {
		filter:
			drop-shadow(0 0 26px color-mix(in srgb, var(--glow) 80%, transparent))
			drop-shadow(0 18px 28px rgb(0 0 0 / 0.65));
	}

	/* Holographic foil sheen clipped precisely to the cartridge silhouette */
	.glare {
		position: absolute;
		inset: 0;
		transform: translateZ(2px);
		pointer-events: none;
		opacity: 0;
		-webkit-mask-image: var(--mask);
		-webkit-mask-size: 100% 100%;
		-webkit-mask-repeat: no-repeat;
		mask-image: var(--mask);
		mask-size: 100% 100%;
		mask-repeat: no-repeat;
		background:
			radial-gradient(circle 120px at var(--gx) var(--gy), rgb(255 255 255 / 0.52), transparent 65%),
			linear-gradient(
				120deg,
				transparent 20%,
				color-mix(in srgb, var(--foil) 35%, transparent) 42%,
				rgb(255 255 255 / 0.45) 50%,
				color-mix(in srgb, var(--foil) 30%, transparent) 58%,
				transparent 80%
			);
		background-size: 100% 100%, 240% 240%;
		background-position: center, var(--gx) var(--gy);
		mix-blend-mode: screen;
		transition: opacity 220ms ease;
	}
	.cart3d.hovering:not(.disabled) .glare {
		opacity: 0.9;
	}
	.cart3d.picked:not(.hovering):not(.disabled) .glare {
		opacity: 0.45;
		animation: foil-sweep 4.2s ease-in-out infinite;
	}
	@keyframes foil-sweep {
		0%,
		100% {
			background-position: center, 0% 0%;
		}
		50% {
			background-position: center, 100% 100%;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.cart3d.picked:not(.hovering):not(.disabled) .body,
		.cart3d.picked:not(.hovering):not(.disabled) .glare {
			animation: none;
		}
	}
</style>
