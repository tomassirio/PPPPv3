<script lang="ts">
	// The tier-up moment (trainer tiers) in the daily report's panel (HostDialogue): the header says
	// "Tier up" with the climb and the side, the Pib's side's host announces, the other gives an aside,
	// both sign off in two colours, Nice! closes. Between the portraits the gem changes as the approved
	// mockup's animation B had it: up to B it cracks and drops, B → A cracks the diamond and pours gold,
	// A → S circles a phoenix trail into the ruby; S → S+ first takes the whole screen (202 lights, the
	// ruby spinning, a flash, rings, POKÉMON MASTER) and then dissolves into the panel. Skip, Esc or
	// Nice! close it; reduced motion is a calm fade. Transform and opacity only, everything runs once or
	// a few times, then holds.
	import HostDialogue from './HostDialogue.svelte';
	import TierGem from './TierGem.svelte';
	import { loadPrefs } from './prefs.ts';
	import { VoiceSynth } from './voice.ts';
	import { formatTier, ladder, rankOf, tierFace, tierLines, tierUp, type Grade } from './tiers.ts';
	import type { Side } from './api.ts';

	let {
		from,
		to,
		score,
		side,
		chain = [],
		onclose
	}: { from: Grade; to: Grade; score: number; side: Side; chain?: Grade[]; onclose: () => void } = $props();

	const mode = $derived(tierUp(from, to)?.moment ?? 'short');
	const t1 = $derived(ladder[rankOf(to)]);
	const sideName = $derived(side === 'magma' ? 'Magma' : 'Aqua');
	const lines = $derived(tierLines(side, to, score, chain));
	const reduced = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;

	let i = $state(0);
	let dialog: HTMLDialogElement | undefined = $state();
	const prefs = loadPrefs();
	let muted = $state(prefs.muted);
	const voice = new VoiceSynth(prefs.muted, prefs.volume);
	const focus = (el: HTMLElement) => el.focus();
	// S → S+'s page-wide lights centre on the gem in the panel: where it sits, measured once the panel
	// has popped in (and again on a resize).
	let at = $state<{ x: number; y: number } | null>(null);
	function spot(el: HTMLElement) {
		const read = () => {
			const r = el.getBoundingClientRect();
			at = { x: r.left + r.width / 2, y: r.top + r.height / 2 };
		};
		read();
		const t = setTimeout(read, 350);
		addEventListener('resize', read);
		return () => {
			clearTimeout(t);
			removeEventListener('resize', read);
		};
	}

	// The mockup's particles, fixed so every play is the same.
	const gold = ['#ffd166', '#ff6b3d', '#fff1c2'];
	const embers = Array.from({ length: 12 }, (_, j) => {
		const a = (j / 12) * Math.PI * 2;
		return `--dx: ${Math.round(Math.cos(a) * 72)}px; --dy: ${Math.round(Math.sin(a) * 72)}px; animation-delay: ${(1.25 + j * 0.04).toFixed(2)}s; background: ${gold[j % 3]}`;
	});
	const sparks = Array.from({ length: 16 }, (_, j) => `left: ${(j * 61) % 100}%; animation-delay: ${(2.1 + (j % 8) * 0.12).toFixed(2)}s; background: ${gold[j % 3]}`);
	const lights = ['#e85d3f', '#38b6ff', '#ffd166', '#ffffff'];
	const dots = Array.from({ length: 202 }, (_, j) => {
		const a = j * 2.39996;
		const r = 48 + ((j * 37) % 40);
		const c = lights[j % 4];
		return `--x: ${(Math.cos(a) * r).toFixed(1)}vmax; --y: ${(Math.sin(a) * r).toFixed(1)}vmax; animation-delay: ${(1 + ((j % 101) / 101) * 1.5).toFixed(2)}s; background: ${c}; color: ${c}`;
	});
	const letters = [...'POKÉMON MASTER'].map((ch, j) => ({ ch: ch === ' ' ? ' ' : ch, delay: (3.7 + j * 0.09).toFixed(2) }));
	const party = ['#e85d3f', '#38b6ff', '#ffd166', '#ff957a', '#82d4ff'];
	const confetti = Array.from({ length: 40 }, (_, j) => `left: ${(j * 97) % 100}%; animation-delay: ${(4.4 + (j % 10) * 0.18).toFixed(2)}s; background: ${party[j % 5]}`);
	const cf = [
		['8%', '#e85d3f', 0],
		['22%', '#f2c14e', 0.3],
		['36%', '#38b6ff', 0.7],
		['50%', '#edebe3', 0.15],
		['64%', '#e85d3f', 0.9],
		['78%', '#38b6ff', 0.45],
		['92%', '#f2c14e', 1.1]
	] as const;
</script>

{#snippet decor()}
	<span class="fall opt-{mode}" class:rm={reduced} aria-hidden="true">
		{#each cf as [left, colour, d] (left)}<span class="cf" style="left: {left}; background: {colour}; --d: {d}s"></span>{/each}
		{#if mode === 'legend'}{#each sparks as e, j (j)}<span class="spk" style={e}></span>{/each}{/if}
	</span>
	{#if mode === 'master'}
		<!-- The showpiece: over the whole page, the panel under it, then gone. -->
		<span class="mo" class:rm={reduced} aria-hidden="true" style:--gx={at ? `${at.x}px` : '50%'} style:--gy={at ? `${at.y}px` : '40%'}>
			<span class="mobg"></span>
			<span class="mc">
				{#each dots as d, j (j)}<span class="dot" style={d}></span>{/each}
				<span class="mburst"></span>
				<span class="mruby"><span class="spin"><TierGem grade="S" size={120} still /><span class="glare"></span></span></span>
				<span class="mring"></span><span class="mring late"></span>
				<span class="mgem"><TierGem grade="S+" size={168} /></span>
			</span>
			<span class="mflash"></span>
			<span class="mtitle">{#each letters as l, j (j)}<span class="ml" style:animation-delay="{l.delay}s">{l.ch}</span>{/each}</span>
			{#each confetti as c, j (j)}<span class="cf2" style={c}></span>{/each}
		</span>
	{/if}
{/snippet}

{#snippet center()}
	<div class="gemstage opt-{mode}" class:rm={reduced}>
		<span class="mom" {@attach spot}>
			{#if mode === 'short'}
				<span class="oldp"
					><TierGem grade={from} size={96} still /><svg class="crack" viewBox="0 0 64 64" aria-hidden="true"
						><path d="M30 4 L35 20 L27 30 L37 42 L31 60 M35 20 L48 24 M27 30 L14 33 M37 42 L50 50" fill="none" stroke="#fff" stroke-width="2.2" stroke-linejoin="bevel" /></svg
					></span
				>
				<span class="gnew"><TierGem grade={to} size={96} /></span>
				<span class="dust"></span>
			{:else if mode === 'champ'}
				<span class="raysg"></span>
				<span class="gold"
					><TierGem grade={from} size={96} still /><svg class="cracks" viewBox="0 0 40 40" aria-hidden="true"
						><path
							d="M20 5 L22 14 L17 19 L23 25 L19 35 M22 14 L31 12 M17 19 L8 21 M23 25 L32 30"
							fill="none"
							stroke="#fff3bf"
							stroke-width="1.4"
							stroke-linecap="round"
							stroke-linejoin="round"
						/></svg
					><span class="halo"></span></span
				>
				<span class="gnew"><TierGem grade={to} size={96} /></span>
				<span class="shock"></span>
			{:else if mode === 'legend'}
				<span class="orbit"></span>
				<span class="gold"><TierGem grade={from} size={96} still /><span class="halo"></span></span>
				{#each embers as e, j (j)}<span class="emb" style={e}></span>{/each}
				<span class="flashr"></span>
				<span class="gnew"><TierGem grade={to} size={96} /><span class="glare"></span></span>
			{:else}
				<span class="gnew"><TierGem grade={to} size={96} /></span>
			{/if}
		</span>
		<span class="what"><b class="num">{score}</b> {t1.stone} · {t1.grade}</span>
	</div>
{/snippet}

{#snippet actions(last: boolean)}
	{#if last}<button type="button" class="button primary" onclick={() => dialog?.close()} {@attach focus}>Nice!</button>{/if}
{/snippet}

<HostDialogue
	{lines}
	{side}
	moodOf={tierFace}
	{voice}
	bind:muted
	bind:i
	bind:dialog
	format={formatTier}
	label="Tier up: you are now {sideName} {t1.name}"
	eyebrow="Tier up"
	chips={[`${from} → ${to}`, sideName]}
	topic={t1.name}
	gold={rankOf(to) >= 5}
	variant={mode === 'short' ? '' : 'finale'}
	{decor}
	{center}
	{actions}
	{onclose}
/>

<style>
	.num {
		font-variant-numeric: tabular-nums;
	}
	span {
		display: block;
	}

	/* Confetti (and A → S's sparks) inside the panel, behind its words. */
	.fall {
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: inherit;
		pointer-events: none;
		z-index: 0;
		--cfd: 2s;
	}
	.fall.opt-champ {
		--cfd: 2.6s;
	}
	.fall.opt-legend {
		--cfd: 3s;
	}
	.fall.opt-master {
		--cfd: 6s;
	}
	.cf,
	.spk {
		position: absolute;
		top: -12px;
		opacity: 0;
	}
	.cf {
		width: 6px;
		height: 6px;
		animation: fall 1.8s calc(var(--cfd) + var(--d, 0s)) ease-in 4;
	}
	.spk {
		width: 3px;
		height: 9px;
		border-radius: 2px;
		animation: spark 1.3s ease-in 2;
	}

	/* The gem between the portraits. */
	.gemstage {
		display: grid;
		justify-items: center;
		gap: 8px;
	}
	/* On a phone the panel's two-column hosts row puts the gem on its own row above the portraits, centred. */
	@media (max-width: 767px) {
		.gemstage {
			grid-column: 1 / -1;
			grid-row: 1;
			padding: 18px 0 4px;
		}
	}
	.mom {
		position: relative;
		width: 120px;
		height: 120px;
		display: grid;
		place-items: center;
	}
	.mom > * {
		grid-area: 1 / 1;
	}
	/* The effects round the gem never size the stage: centred on it, as wide as they need. */
	.raysg,
	.shock,
	.orbit,
	.flashr,
	.dust,
	.emb {
		position: absolute;
		left: 50%;
		top: 50%;
		margin: calc(var(--fx) / -2) 0 0 calc(var(--fx) / -2);
		width: var(--fx);
		height: var(--fx);
	}
	.raysg {
		--fx: 220px;
	}
	.shock {
		--fx: 104px;
	}
	.orbit {
		--fx: 160px;
	}
	.flashr {
		--fx: 190px;
	}
	.dust {
		--fx: 110px;
	}
	.emb {
		--fx: 5px;
	}
	.what {
		font-size: 0.82rem;
		color: var(--text-2);
		white-space: nowrap;
	}
	.what b {
		color: var(--text);
		font-size: 1rem;
	}
	.gold,
	.oldp,
	.gnew {
		position: relative;
	}
	.gnew {
		opacity: 0;
	}
	.halo,
	.glare {
		position: absolute;
		inset: -10%;
		border-radius: 50%;
		opacity: 0;
		pointer-events: none;
	}
	.halo {
		background: radial-gradient(closest-side, #fff8dc, rgb(255 209 102 / 0.85) 45%, rgb(255 209 102 / 0) 100%);
	}
	.glare {
		background: radial-gradient(closest-side, #fff, rgb(255 255 255 / 0.7) 50%, rgb(255 255 255 / 0) 100%);
	}

	/* Up to B: the old gem cracks and falls, the new one drops in. */
	.crack {
		position: absolute;
		inset: 0;
		width: 96px;
		height: 96px;
		opacity: 0;
		animation: in 0.08s 1.05s forwards;
	}
	.oldp {
		animation: crackfall 0.5s 1.35s ease-in forwards;
	}
	.opt-short .gnew {
		animation: drop 0.55s 1.75s cubic-bezier(0.3, 1.5, 0.5, 1) forwards;
	}
	.dust {
		border-radius: 50%;
		border: 3px solid var(--accent-tint);
		opacity: 0;
		animation: dust 0.5s 2.1s ease-out;
	}

	/* B → A: the diamond cracks, gold pours out. */
	.cracks {
		position: absolute;
		inset: 0;
		width: 96px;
		height: 96px;
	}
	.cracks path {
		stroke-dasharray: 40;
		stroke-dashoffset: 40;
		animation: draw 0.55s 0.5s ease-out forwards;
	}
	.opt-champ .gold {
		animation:
			shakeS 0.45s 0.45s,
			out 0.2s 1.5s forwards;
	}
	.opt-champ .halo {
		animation: in 0.45s 1.05s forwards;
	}
	.raysg {
		opacity: 0;
		background: repeating-conic-gradient(#ffd166 0 6deg, transparent 6deg 20deg);
		mask: radial-gradient(circle, #000 15%, transparent 62%);
		animation: raysIn 1.8s 1.05s ease-out forwards;
	}
	.opt-champ .gnew {
		animation: gemIn 0.6s 1.75s cubic-bezier(0.3, 1.5, 0.5, 1) forwards;
	}
	.shock {
		border-radius: 50%;
		border: 3px solid #ffd166;
		box-shadow: 0 0 18px #ffd166;
		opacity: 0;
		animation: shock 0.9s 1.8s ease-out;
	}

	/* A → S: a phoenix trail circles, embers gather into the ruby. */
	.orbit {
		border-radius: 50%;
		opacity: 0;
		background: conic-gradient(transparent 0 55%, #9e1c12 70%, #e0452a 82%, #f7a531 92%, #fff1c2 99%, transparent 100%);
		mask: radial-gradient(farthest-side, transparent calc(100% - 8px), #000 calc(100% - 7px));
		animation: orbit 1.7s 0.45s cubic-bezier(0.45, 0, 0.55, 1) forwards;
	}
	.opt-legend .gold {
		animation: emberOut 0.7s 1.2s forwards;
	}
	.opt-legend .halo {
		animation: in 0.7s 1.2s forwards;
	}
	.emb {
		border-radius: 1px;
		opacity: 0;
		animation: converge 0.6s both;
	}
	.opt-legend .gnew {
		animation: gemForm 0.7s 1.9s cubic-bezier(0.3, 1.6, 0.5, 1) forwards;
	}
	.opt-legend .gnew .glare {
		animation: glareOut 0.7s 1.9s forwards;
	}
	.flashr {
		border-radius: 50%;
		opacity: 0;
		background: radial-gradient(circle, #fff1c2, #e0452a 35%, transparent 65%);
		animation: flash 0.6s 1.85s;
	}
	.opt-master .gnew {
		animation: gemIn 0.6s 5.6s cubic-bezier(0.3, 1.5, 0.5, 1) forwards;
	}

	/* S → S+: the whole screen, over the panel, until it dissolves into it. */
	.mo {
		position: fixed;
		inset: 0;
		z-index: 5;
		pointer-events: none;
		overflow: hidden;
		text-align: center;
		animation: out 0.7s 5.6s forwards;
	}
	.mo > * {
		position: absolute;
	}
	.mobg {
		inset: 0;
		background: #040506;
		opacity: 0;
		animation: to96 0.9s forwards;
	}
	.mc {
		left: var(--gx);
		top: var(--gy);
		width: 0;
		height: 0;
	}
	.mc > * {
		position: absolute;
		left: 0;
		top: 0;
		transform: translate(-50%, -50%);
	}
	.dot {
		width: 4px;
		height: 4px;
		border-radius: 50%;
		opacity: 0;
		animation: gather 1.4s ease-in both;
		box-shadow: 0 0 6px currentColor;
	}
	.mruby {
		perspective: 600px;
		opacity: 0;
		animation:
			in 0.4s 0.4s forwards,
			out 0.1s 2.9s forwards;
	}
	.spin {
		position: relative;
		animation: liftSpin 2s 1s cubic-bezier(0.6, 0, 1, 1) forwards;
	}
	.mruby .glare {
		animation: in 2s 1s cubic-bezier(0.6, 0, 1, 1) forwards;
	}
	.mflash {
		inset: 0;
		background: #fff;
		opacity: 0;
		animation: flash 0.7s 2.9s;
	}
	.mburst {
		width: 520px;
		height: 520px;
		opacity: 0;
		background: repeating-conic-gradient(rgb(255 209 102 / 0.5) 0 5deg, transparent 5deg 18deg);
		mask: radial-gradient(circle, #000 10%, transparent 60%);
		animation: burst 2.4s 3s ease-out forwards;
	}
	.mgem {
		opacity: 0;
		animation: reveal 1s 3s cubic-bezier(0.2, 1.4, 0.4, 1) forwards;
	}
	.mring {
		width: 1400px;
		height: 1400px;
		border-radius: 50%;
		border: 14px solid rgb(255 209 102 / 0.85);
		opacity: 0;
		will-change: transform, opacity;
		animation: expand 2.8s 3.2s ease-out forwards;
	}
	.mring.late {
		animation-delay: 3.7s;
	}
	.mtitle {
		left: 0;
		right: 0;
		top: calc(var(--gy) + 100px);
		font:
			800 clamp(26px, 6.5vw, 52px) / 1.1 Inter,
			sans-serif;
		letter-spacing: 0.08em;
		white-space: nowrap;
	}
	.mo .ml {
		display: inline-block;
		opacity: 0;
		background: linear-gradient(#fffbe6, #ffd166 55%, #c98e10);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		animation: letterIn 0.4s both;
	}
	.cf2 {
		top: -14px;
		width: 7px;
		height: 10px;
		opacity: 0;
		animation: fallv 2.8s ease-in 3;
	}

	/* Reduced motion: no particles, every step a calm fade to its last frame. */
	.rm .cf,
	.rm .spk,
	.rm .crack,
	.rm .dust,
	.rm .raysg,
	.rm .shock,
	.rm .orbit,
	.rm .emb,
	.rm .flashr,
	.rm .cracks,
	.rm .halo,
	.rm .glare,
	.mo.rm {
		display: none !important;
	}
	.rm * {
		animation-duration: 0.6s !important;
		animation-delay: 0.3s !important;
		animation-iteration-count: 1 !important;
		animation-timing-function: ease !important;
	}
	.rm .oldp,
	.rm .gold {
		animation-name: out !important;
	}
	.rm .gnew {
		animation-name: in !important;
		animation-delay: 0.6s !important;
	}

	@keyframes out {
		to {
			opacity: 0;
		}
	}
	@keyframes in {
		to {
			opacity: 1;
		}
	}
	@keyframes to96 {
		to {
			opacity: 0.96;
		}
	}
	@keyframes rise {
		from {
			transform: translateY(40px);
			opacity: 0;
		}
		to {
			transform: none;
			opacity: 1;
		}
	}
	@keyframes bob {
		from {
			opacity: 1;
			transform: none;
		}
		to {
			opacity: 1;
			transform: translateY(-7px);
		}
	}
	@keyframes fall {
		0% {
			transform: translateY(-10px) rotate(0);
			opacity: 1;
		}
		100% {
			transform: translateY(220px) rotate(320deg);
			opacity: 0;
		}
	}
	@keyframes type {
		to {
			clip-path: inset(0 0 0 0);
		}
	}
	@keyframes crackfall {
		to {
			transform: translateY(30px) rotate(14deg) scale(0.8);
			opacity: 0;
		}
	}
	@keyframes drop {
		0% {
			transform: translateY(-90px) scale(1.3);
			opacity: 0;
		}
		40% {
			opacity: 1;
		}
		100% {
			transform: none;
			opacity: 1;
		}
	}
	@keyframes dust {
		0% {
			opacity: 0.9;
			transform: scale(0.6);
		}
		100% {
			opacity: 0;
			transform: scale(1.5);
		}
	}
	@keyframes draw {
		to {
			stroke-dashoffset: 0;
		}
	}
	@keyframes shakeS {
		20% {
			transform: translate(-2px, 1px) rotate(-2deg);
		}
		40% {
			transform: translate(2px, -1px) rotate(2deg);
		}
		60% {
			transform: translate(-1px, 0);
		}
		80% {
			transform: translate(1px, 1px);
		}
	}
	@keyframes raysIn {
		0% {
			opacity: 0;
			transform: scale(0.6) rotate(0);
		}
		25% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: scale(1.5) rotate(50deg);
		}
	}
	@keyframes gemIn {
		0% {
			opacity: 0;
			transform: scale(0.3);
		}
		100% {
			opacity: 1;
			transform: none;
		}
	}
	@keyframes shock {
		0% {
			opacity: 1;
			transform: scale(0.5);
		}
		100% {
			opacity: 0;
			transform: scale(3.4);
		}
	}
	@keyframes orbit {
		0% {
			opacity: 0;
			transform: rotate(0);
		}
		12% {
			opacity: 1;
		}
		85% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: rotate(1000deg);
		}
	}
	@keyframes emberOut {
		to {
			opacity: 0;
			transform: scale(0.55);
		}
	}
	@keyframes converge {
		0% {
			opacity: 0;
			transform: translate(var(--dx), var(--dy));
		}
		25% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translate(0, 0);
		}
	}
	@keyframes gemForm {
		0% {
			opacity: 0;
			transform: scale(0.2);
		}
		100% {
			opacity: 1;
			transform: none;
		}
	}
	@keyframes glareOut {
		0% {
			opacity: 1;
		}
		100% {
			opacity: 0;
		}
	}
	@keyframes flash {
		0%,
		100% {
			opacity: 0;
		}
		25% {
			opacity: 1;
		}
	}
	@keyframes bump {
		15% {
			transform: translate(-7px, 4px);
		}
		35% {
			transform: translate(6px, -4px);
		}
		55% {
			transform: translate(-3px, 2px);
		}
		75% {
			transform: translate(2px, -1px);
		}
	}
	@keyframes spark {
		0% {
			opacity: 1;
			transform: translateY(0);
		}
		100% {
			opacity: 0;
			transform: translateY(360px);
		}
	}
	@keyframes gather {
		0% {
			opacity: 0;
			transform: translate(var(--x), var(--y));
		}
		20% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translate(-50%, -50%);
		}
	}
	@keyframes liftSpin {
		0% {
			transform: translateY(0) rotateY(0);
		}
		100% {
			transform: translateY(-18px) rotateY(1800deg);
		}
	}
	@keyframes burst {
		0% {
			opacity: 0;
			transform: translate(-50%, -50%) scale(0.4) rotate(0);
		}
		20% {
			opacity: 1;
		}
		100% {
			opacity: 0.35;
			transform: translate(-50%, -50%) scale(1) rotate(40deg);
		}
	}
	@keyframes reveal {
		0% {
			opacity: 0;
			transform: translate(-50%, -50%) scale(0.5);
		}
		100% {
			opacity: 1;
			transform: translate(-50%, -50%) scale(1);
		}
	}
	@keyframes expand {
		0% {
			opacity: 1;
			transform: translate(-50%, -50%) scale(0.11);
		}
		100% {
			opacity: 0;
			transform: translate(-50%, -50%) scale(1.7);
		}
	}
	@keyframes letterIn {
		0% {
			opacity: 0;
			transform: translateY(16px) scale(1.4);
		}
		100% {
			opacity: 1;
			transform: none;
		}
	}
	@keyframes fallv {
		0% {
			opacity: 1;
			transform: translateY(0) rotate(0);
		}
		100% {
			opacity: 0.9;
			transform: translateY(105vh) rotate(540deg);
		}
	}
</style>
