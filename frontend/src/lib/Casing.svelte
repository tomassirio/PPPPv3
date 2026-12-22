<script lang="ts">
	// The original GBA's shell, behind everything in its parent: the landscape handheld of /play and of
	// Settings. Its buttons are Pad's (gba).
	import ShellDecals from './ShellDecals.svelte';
	import { shellVars, type ResolvedShell } from './prefs.ts';

	let { shell, live = true, ping = false }: { shell: ResolvedShell; live?: boolean; ping?: boolean } = $props();
</script>

<div class="casing" class:clear={shell.clear} class:dual={!!shell.body2} style={shellVars(shell)} aria-hidden="true">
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
	{#if shell.sticker}<ShellDecals sticker={shell.sticker} mode="gba" clear={shell.clear} />{/if}
	<!-- Landscape GBA right-shoulder LEDs (above A/B next to the screen bezel): green = Live, yellow = Brain ping -->
	<span class="gba-leds" aria-hidden="true">
		<span class="gba-led-lbl">POWER</span>
		<i class="led-live" class:on={live}></i>
		<i class="led-ping" class:on={ping}></i>
	</span>
	<!-- Landscape GBA right-wing 5 diagonal speaker slits below B/A -->
	<span class="gba-speaker" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i></span>
</div>

<style>
	.casing {
		position: absolute;
		inset: 0;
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
	.casing.dual:not(.clear) {
		background:
			radial-gradient(ellipse 85% 42% at 50% 4%, rgb(255 255 255 / 0.24), transparent 64%),
			linear-gradient(90deg, var(--shell-body, var(--accent)) 0%, var(--shell-body, var(--accent)) 48%, var(--shell-body2, var(--shell-body)) 52%, var(--shell-body2, var(--shell-body)) 100%);
	}
	.casing.clear {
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
	.casing.clear.dual {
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
	.gba-mold {
		display: none;
	}
	.casing.clear .gba-mold {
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
	.casing.clear .gba-led-lbl {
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
</style>
