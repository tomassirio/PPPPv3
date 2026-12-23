<script lang="ts">
	// The handheld's buttons, as /play has them on a phone and as Settings shows them (spec
	// 2026-12-22-settings): the SP's lower half, or with gba the original's wings, which dissolve into the
	// parent's grid (areas l, r, dpad, ab, br; Casing is the shell behind them). hold and dpad press them;
	// without hold it is a picture (still). keys writes each button's key on it and onpick makes them
	// pickable: Settings' Controls.
	import type { Attachment } from 'svelte/attachments';
	import ShellDecals from './ShellDecals.svelte';
	import { shellVars, type BindableButton, type ResolvedShell } from './prefs.ts';

	let {
		shell,
		gba = false,
		held = {},
		hold,
		dpad,
		live = true,
		state: offline = 'Offline',
		ping = false,
		picking = false,
		onlight,
		keys,
		asking = null,
		onpick
	}: {
		shell: ResolvedShell;
		gba?: boolean;
		held?: Partial<Record<BindableButton, boolean>>;
		hold?: (b: BindableButton) => Attachment<HTMLElement>;
		dpad?: Attachment<HTMLElement>;
		live?: boolean;
		state?: string;
		ping?: boolean;
		picking?: boolean;
		onlight?: () => void;
		keys?: Record<BindableButton, string>;
		asking?: BindableButton | null;
		onpick?: (b: BindableButton) => void;
	} = $props();
	const name = (b: BindableButton, label: string) => (keys ? `${label}: ${asking === b ? 'press a button' : keys[b]}` : label);
</script>

{#snippet key(b: BindableButton)}
	{#if keys}<kbd class="key">{asking === b ? '…' : keys[b]}</kbd>{/if}
{/snippet}

<div
	class="pad"
	class:clear={shell.clear}
	class:dual={!!shell.body2}
	class:nes={shell.sticker === 'nes'}
	style={shellVars(shell)}
	class:gba
	class:still={!hold}
	inert={!hold && !onpick}
	role="group"
	aria-label="Mobile handheld buttons"
	oncontextmenu={(e) => e.preventDefault()}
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
	{#if shell.sticker && !gba}<ShellDecals sticker={shell.sticker} mode="sp" clear={shell.clear} />{/if}

	<!-- GBA SP 3D barrel hinge with L / R shoulder bumpers at the outer edges -->
	<div class="shoulders">
		<button type="button" class:held={held.l} class:asking={asking === 'l'} aria-label={name('l', 'L')} onclick={() => onpick?.('l')} {@attach hold?.('l')}>L{@render key('l')}</button>
		<span class="sp-hinge" aria-hidden="true"><i></i><i></i></span>
		<button type="button" class:held={held.r} class:asking={asking === 'r'} aria-label={name('r', 'R')} onclick={() => onpick?.('r')} {@attach hold?.('r')}>R{@render key('r')}</button>
	</div>

	<!-- SP LEDs under the R button: green = LIVE stream, yellow = ping towards the brain -->
	<span class="sp-leds" role="status" aria-label={live ? 'Live' : offline}>
		<i class="led-live" class:on={live} title="Live"></i>
		<i class="led-ping" class:on={ping} title="Brain ping"></i>
	</span>

	<!-- Iconic SP top-center circular light button → 1-tap Shell & Solid/Atomic switcher (like PPPPv2!) -->
	<button
		type="button"
		class="sp-light"
		class:open={picking}
		aria-label="Shell colour and Atomic/Solid finish"
		aria-expanded={picking}
		tabindex={onlight ? 0 : -1}
		onclick={onlight}
	>
		<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true">
			<circle cx="12" cy="12" r="4" /><path d="M12 2v3M12 19v3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M2 12h3M19 12h3M4.9 19.1L7 17M17 7l2.1-2.1" />
		</svg>
	</button>

	<!-- Upper row: SP circular recessed D-pad dish (left) + angled oval B/A dish (right) -->
	<div class="dpad" {@attach dpad}>
		<div class="dpad-cross">
			<button type="button" class="up" class:held={held.up} class:asking={asking === 'up'} aria-label={name('up', 'Up')} onclick={() => onpick?.('up')}>
				{#if keys}{@render key('up')}{:else}<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M18 15l-6-6-6 6" /></svg>{/if}
			</button>
			<button type="button" class="left" class:held={held.left} class:asking={asking === 'left'} aria-label={name('left', 'Left')} onclick={() => onpick?.('left')}>
				{#if keys}{@render key('left')}{:else}<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 18l-6-6 6-6" /></svg>{/if}
			</button>
			<button type="button" class="right" class:held={held.right} class:asking={asking === 'right'} aria-label={name('right', 'Right')} onclick={() => onpick?.('right')}>
				{#if keys}{@render key('right')}{:else}<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 18l6-6-6-6" /></svg>{/if}
			</button>
			<button type="button" class="down" class:held={held.down} class:asking={asking === 'down'} aria-label={name('down', 'Down')} onclick={() => onpick?.('down')}>
				{#if keys}{@render key('down')}{:else}<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 9l6 6 6-6" /></svg>{/if}
			</button>
		</div>
	</div>
	<div class="ab">
		<button type="button" class="b" class:held={held.b} class:asking={asking === 'b'} aria-label={name('b', 'B')} onclick={() => onpick?.('b')} {@attach hold?.('b')}>B{@render key('b')}</button>
		<button type="button" class="a" class:held={held.a} class:asking={asking === 'a'} aria-label={name('a', 'A')} onclick={() => onpick?.('a')} {@attach hold?.('a')}>A{@render key('a')}</button>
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
			<button type="button" class:held={held.select} class:asking={asking === 'select'} aria-label={name('select', 'Select')} onclick={() => onpick?.('select')} {@attach hold?.('select')}>{@render key('select')}</button>
		</div>
		<div class="sp-sys">
			<span class="sp-lbl" aria-hidden="true">START</span>
			<button type="button" class:held={held.start} class:asking={asking === 'start'} aria-label={name('start', 'Start')} onclick={() => onpick?.('start')} {@attach hold?.('start')}>{@render key('start')}</button>
		</div>
	</div>
</div>

<style>
	/* Portrait = Game Boy Advance SP (AGS-001) clamshell deck; gba = original Game Boy Advance (AGB-001).
	   Solid (satin metal, graphite buttons) and Atomic Clear (translucent, the board shows). */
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
		display: grid;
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
	/* SP LEDs under the R button: green = live stream, yellow = brain ping activity */
	.sp-leds {
		position: absolute;
		top: 33px;
		right: 18px;
		z-index: 2;
		display: flex;
		gap: 6px;
		pointer-events: none;
	}
	.sp-leds i {
		width: 5px;
		height: 5px;
		border-radius: 50%;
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
		transform: perspective(160px) rotateX(11deg);
	}
	.dpad-cross:has(.down.held) {
		transform: perspective(160px) rotateX(-11deg);
	}
	.dpad-cross:has(.left.held) {
		transform: perspective(160px) rotateY(-11deg);
	}
	.dpad-cross:has(.right.held) {
		transform: perspective(160px) rotateY(11deg);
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
		filter: brightness(0.82);
		transform: none;
	}
	/* The pressed arm sinks: shade falls on its inner edge, the way the cross rocks on its pivot. */
	.dpad .up.held {
		box-shadow: inset 0 -6px 8px -4px rgb(0 0 0 / 0.4);
	}
	.dpad .down.held {
		box-shadow: inset 0 6px 8px -4px rgb(0 0 0 / 0.4);
	}
	.dpad .left.held {
		box-shadow: inset -6px 0 8px -4px rgb(0 0 0 / 0.4);
	}
	.dpad .right.held {
		box-shadow: inset 6px 0 8px -4px rgb(0 0 0 / 0.4);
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
	/* The NES pad's light plate, drawn here so it keeps to the buttons at any pad height. */
	.pad.nes .menu {
		justify-self: center;
		padding: 10px 18px 12px;
		border-radius: 8px;
		background: #c7cbd2;
		box-shadow: inset 0 0 0 4px #c7cbd2, inset 0 0 0 5px rgb(91 97 110 / 0.6);
	}
	.pad.nes.nes .sp-lbl {
		color: #3a3f49;
		text-shadow: none;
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
	@media (max-height: 740px) and (max-width: 767px) {
		:where(.pad:not(.still)) .dpad {
			padding: 6px;
		}
		:where(.pad:not(.still)) .dpad-cross {
			grid-template-columns: 40px 40px 40px;
			grid-auto-rows: 40px;
		}
		:where(.pad:not(.still)) .dpad button {
			min-width: 40px;
			min-height: 40px;
		}
		:where(.pad:not(.still)) .ab {
			padding: 7px 9px;
			gap: 11px;
		}
		:where(.pad:not(.still)) .ab button {
			width: 50px;
			height: 50px;
			font-size: 16px;
		}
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
	/* Short phones: the buttons come first. */
	@media (max-width: 767px) and (orientation: portrait) and (max-height: 760px) {
		:where(.pad:not(.still)) .sp-speaker {
			display: none;
		}
	}
	@media (max-width: 767px) and (orientation: portrait) and (max-height: 600px) {
		:where(:not(.still)).pad {
			grid-template:
				'sh sh' auto
				'light light' auto
				'dpad ab' auto
				'dpad menu' auto
				/ 1fr 1fr;
			padding-bottom: 6px;
		}
		:where(.pad:not(.still)) .menu {
			gap: 16px;
			margin: 0;
			transform: none;
		}
		:where(:not(.still)).pad.nes .menu {
			padding: 5px 14px 9px;
		}
	}

	/* The original GBA. :where keeps each rule as strong as its SP twin above: the order decides. */
	:where(.gba).pad {
		--gba-well: rgb(0 0 0 / 0.16);
		--gba-well-rim: rgb(255 255 255 / 0.18);
	}
	:where(.gba).pad.clear {
		--gba-well: color-mix(in srgb, var(--shell-body, var(--accent)) 44%, rgb(0 0 0 / 0.3));
		--gba-well-rim: color-mix(in srgb, var(--shell-body, var(--accent)) 50%, rgb(255 255 255 / 0.48));
	}
	:where(.gba).pad .sp-hinge,
	:where(.gba).pad .sp-leds,
	:where(.gba).pad .sp-light,
	:where(.gba).pad .sp-speaker,
	:where(.gba).pad .pad-mold,
	:where(.gba).pad.clear .pad-mold {
		display: none;
	}
	:where(.gba).pad,
	:where(.gba) .shoulders {
		display: contents;
	}
	/* Sculpted AGB-001 curved shoulder bumpers flush at top-left & top-right corners */
	:where(.gba) .shoulders button {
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
	:where(.gba).pad.clear .shoulders button {
		background: linear-gradient(
			180deg,
			color-mix(in srgb, var(--shell-body, var(--accent)) 36%, rgb(242 248 255 / 0.66)) 0%,
			color-mix(in srgb, var(--shell-body, var(--accent)) 54%, rgb(156 174 204 / 0.44)) 100%
		);
		color: rgb(255 255 255 / 0.94);
		text-shadow: 0 1px 2px rgb(0 0 0 / 0.45);
		border-color: color-mix(in srgb, var(--shell-body, var(--accent)) 45%, rgb(255 255 255 / 0.48));
	}
	:where(.gba) .shoulders button::after {
		inset: 0 0 -10px;
	}
	:where(.gba) .shoulders button:first-child {
		grid-area: l;
		margin-left: -10px;
		border-left: 0;
		border-radius: 22px 6px 18px 4px;
	}
	:where(.gba) .shoulders button:last-child {
		grid-area: r;
		margin-right: -10px;
		border-right: 0;
		border-radius: 6px 22px 4px 18px;
	}
	/* Tight AGB-001 circular recess around our seamless 1-piece rocking cross */
	:where(.gba) .dpad {
		grid-area: dpad;
		justify-self: center;
		padding: 6px;
		z-index: 2;
	}
	:where(.gba) .dpad-cross {
		grid-template-columns: 44px 44px 44px;
		grid-auto-rows: 44px;
	}
	:where(.gba).pad .dpad button {
		min-width: 44px;
		min-height: 44px;
	}
	/* Authentic Original GBA B & A: separate circular recessed sockets (no SP oval dish!) */
	:where(.gba) .ab {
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
	:where(.gba) .ab button {
		width: 56px;
		height: 56px;
		transform: rotate(14deg);
		box-shadow:
			0 0 0 5px var(--gba-well),
			0 0 0 6.5px var(--gba-well-rim),
			0 3px 0 rgb(0 0 0 / 0.34),
			inset 0 1.5px 1px rgb(255 255 255 / 0.3);
	}
	:where(.gba).pad.clear .ab button {
		box-shadow:
			0 0 0 5px var(--gba-well),
			0 0 0 6.5px var(--gba-well-rim),
			0 3px 0 rgb(0 0 0 / 0.38),
			inset 0 2px 3px rgb(255 255 255 / 0.38);
	}
	:where(.gba) .ab button.held {
		transform: rotate(14deg) translateY(2px) scale(0.95);
		box-shadow:
			0 0 0 5px var(--gba-well),
			0 0 0 6.5px var(--gba-well-rim),
			0 1px 0 rgb(0 0 0 / 0.34),
			inset 0 3px 6px rgb(0 0 0 / 0.45);
	}
	/* Bottom-right: authentic AGB-001 sculpted rubber pill capsules for SELECT & START (centered inside the NES plate) */
	:where(.gba) .menu {
		grid-area: br;
		display: flex;
		justify-content: center;
		gap: 18px;
		margin-top: 0;
		margin-bottom: 0;
		transform: translate(-5px, -21px);
		z-index: 2;
	}
	:where(.gba).pad.nes .menu {
		padding: 0;
		background: none;
		box-shadow: none;
	}
	:where(.gba).pad.nes.nes .sp-lbl {
		color: rgb(0 0 0 / 0.46);
	}
	:where(.gba).pad.nes.nes.clear .sp-lbl {
		color: rgb(255 255 255 / 0.58);
	}
	:where(.gba) .sp-sys {
		gap: 7px;
	}
	:where(.gba).pad .menu button {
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
	:where(.gba).pad.clear .menu button {
		box-shadow:
			0 0 0 3px var(--gba-well),
			0 0 0 4px var(--gba-well-rim),
			0 2px 3px rgb(0 0 0 / 0.38),
			inset 0 1px 1px rgb(255 255 255 / 0.4);
	}
	:where(.gba).pad .menu button::after {
		inset: -14px -4px;
		border-radius: 999px;
	}

	/* Settings' Controls: each button wears its key. */
	.key {
		padding: 1px 6px;
		border-radius: 5px;
		background: #fffdf7;
		color: #1c2125;
		font: 700 12px/1.4 var(--font-body);
		letter-spacing: 0;
		text-shadow: none;
		white-space: nowrap;
	}
	.shoulders .key {
		margin-left: 8px;
	}
	.ab button {
		flex-direction: column;
		gap: 0;
		line-height: 1.1;
	}
	.pad .menu .key {
		position: absolute;
		top: 50%;
		left: 50%;
		translate: -50% -50%;
	}
	.pad button.asking {
		outline: 3px solid var(--gold);
		outline-offset: 2px;
		z-index: 3;
	}
</style>
