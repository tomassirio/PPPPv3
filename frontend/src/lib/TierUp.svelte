<script lang="ts">
	// The tier-up moment (trainer tiers, the approved mockup's animation B): your run's card flips to the
	// new gem, the Emerald window rises with "You are now …!" typed, and Cinder and Reef cheer. Up to B
	// it is short; B → A cracks the diamond and pours gold, A → S circles a phoenix trail into the ruby,
	// S → S+ takes the whole screen: 202 lights, a flash, the brilliant, POKÉMON MASTER. Click, Esc or
	// A ▸ closes it; reduced motion is a calm fade to the last frame. Transform and opacity only (the
	// crack lines draw with a dash offset); everything runs once or a few times, then holds.
	import HostFullBody from './HostFullBody.svelte';
	import TierGem from './TierGem.svelte';
	import { ladder, rankOf, tierUp, within, type Grade } from './tiers.ts';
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
	const next = $derived(ladder[rankOf(to) + 1]);
	const sideName = $derived(side === 'magma' ? 'Magma' : 'Aqua');
	const an = (name: string) => (/^[AEIOU]/.test(name) ? 'an' : 'a');
	const line = $derived(next ? `${next.name} at ${next.at} · ${Math.max(0, next.at - score)} to go` : 'Top of the ladder');
	const climbed = $derived(chain.length > 2 ? chain.join(' → ') : '');
	const reduced = typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
	const talker = $derived(side === 'magma' ? 'cinder' : 'reef');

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
	const letters = [...'POKÉMON MASTER'].map((ch, j) => ({ ch: ch === ' ' ? '\u00a0' : ch, delay: (3.7 + j * 0.09).toFixed(2) }));
	const party = ['#e85d3f', '#38b6ff', '#ffd166', '#ff957a', '#82d4ff'];
	const confetti = Array.from({ length: 40 }, (_, j) => `left: ${(j * 97) % 100}%; animation-delay: ${(4.4 + (j % 10) * 0.18).toFixed(2)}s; background: ${party[j % 5]}`);
	const cf = [
		['12%', '#e85d3f', 0],
		['24%', '#f2c14e', 0.3],
		['37%', '#38b6ff', 0.7],
		['51%', '#edebe3', 0.15],
		['63%', '#e85d3f', 0.9],
		['76%', '#38b6ff', 0.45],
		['88%', '#f2c14e', 1.1]
	] as const;

	let root = $state<HTMLButtonElement>();
	$effect(() => {
		root?.focus({ preventScroll: true });
	});
	const key = (e: KeyboardEvent) => {
		if (e.key === 'Escape') {
			e.preventDefault();
			onclose();
		}
	};
</script>

{#snippet face(g: Grade, cls: string)}
	{@const t = ladder[rankOf(g)]}
	<span class="face {cls}"
		><TierGem grade={g} size={72} still /><span class="nums"><span class="sc num">{score}</span><span class="tt">{sideName} {t.name}</span></span></span
	>
{/snippet}

{#snippet host(h: 'cinder' | 'reef', where: string, delay: number, big: boolean)}
	<span class={big ? 'host2' : 'host'} style="{where}; --hd: {delay}s"
		><span class="body"><HostFullBody host={h} mood="hyped" active speaking={h === talker} /></span><span class="px name" data-host={h}
			>{h === 'cinder' ? 'Cinder' : 'Reef'}</span
		></span
	>
{/snippet}

{#if mode === 'master'}
	<button
		class="mo"
		class:rm={reduced}
		bind:this={root}
		onclick={onclose}
		onkeydown={key}
		aria-label="You are now a Pokémon Master. Click or press Escape to close."
	>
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
		<span class="msub">{sideName} Pokémon Master · Hall of Fame and the Hoenn Dex{#if climbed}<br />{climbed}{/if}</span>
		{#each confetti as c, j (j)}<span class="cf2" style={c}></span>{/each}
		<span class="mwrap"
			><span class="mwin">
				{@render host('cinder', 'left: 10px', 0, true)}
				{@render host('reef', 'right: 10px', 0.15, true)}
				<span class="mwin-text">You are now a Pokémon Master!</span><span class="px">A ▸</span>
			</span></span
		>
		<span class="mhint px">Click or Esc to close</span>
	</button>
{:else}
	<button class="shell" bind:this={root} onclick={onclose} onkeydown={key} aria-label="You are now {an(t1.name)} {t1.name}. Click or press Escape to close.">
		<span class="backdrop"></span>
		<span class="stage opt-{mode === 'short' ? 'b' : mode}" class:rm={reduced} style="--w1: {within(score, to)}%">
			<span class="cam">
				<span class="head">
					<span class="flip">{@render face(from, 'front')}{@render face(to, 'back')}</span>
					<span class="track"><span class="fill bar-old"></span><span class="fill bar-new"></span></span>
					<span class="line">{line}</span>
				</span>
				<span class="fx scrim"></span>
				{#if mode === 'champ'}
					<span class="fx mom">
						<span class="fx raysg"></span>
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
						<span class="fx shock"></span>
					</span>
				{:else if mode === 'legend'}
					<span class="fx mom">
						<span class="fx orbit"></span>
						<span class="gold"><TierGem grade={from} size={96} still /><span class="halo"></span></span>
						{#each embers as e, j (j)}<span class="fx emb" style={e}></span>{/each}
						<span class="fx flashr"></span>
						<span class="gnew"><TierGem grade={to} size={96} /><span class="glare"></span></span>
					</span>
					{#each sparks as e, j (j)}<span class="fx spk" style={e}></span>{/each}
				{/if}
				{#each cf as [left, colour, d] (left)}<span class="fx cf" style="left: {left}; background: {colour}; --d: {d}s"></span>{/each}
				{@render host('cinder', 'left: 18px', 0, false)}
				{@render host('reef', 'right: 18px', 0.25, false)}
				<span class="emw">
					{#if mode === 'short'}
						<span class="slot">
							<span class="oldp"
								><TierGem grade={from} size={64} still /><svg class="crack" viewBox="0 0 64 64" aria-hidden="true"
									><path d="M30 4 L35 20 L27 30 L37 42 L31 60 M35 20 L48 24 M27 30 L14 33 M37 42 L50 50" fill="none" stroke="#fff" stroke-width="2.2" stroke-linejoin="bevel" /></svg
								></span
							>
							<span class="newp"><TierGem grade={to} size={64} /></span>
							<span class="dust"></span>
						</span>
					{/if}
					<span class="words">
						<span class="typed">You are now {an(t1.name)} {t1.name}!</span>
						<span class="sub">{sideName} {t1.name} · {t1.stone} · {t1.grade}{#if climbed}<br />Climbed {climbed}{/if}</span>
					</span>
					<span class="px a">A ▸</span>
				</span>
			</span>
		</span>
		<span class="hint px">Click or Esc to close</span>
	</button>
{/if}

<style>
	/* The shell: a full-screen button, the stage centred on a dimmed page. */
	.shell,
	.mo {
		position: fixed;
		inset: 0;
		z-index: 1000;
		border: 0;
		padding: 0;
		margin: 0;
		width: 100%;
		height: 100%;
		background: transparent;
		cursor: pointer;
		color: #fff;
		font: inherit;
		overflow: hidden;
		text-align: center;
	}
	.shell:focus,
	.mo:focus {
		outline: none;
	}
	.shell {
		display: grid;
		place-items: center;
	}
	.shell span,
	.mo span {
		display: block;
	}
	.backdrop {
		position: absolute;
		inset: 0;
		background: rgb(4 6 8 / 0.72);
		opacity: 0;
		animation: in 0.3s forwards;
	}
	.hint,
	.mhint {
		position: absolute;
		top: 16px;
		right: 18px;
		font-size: 11px;
		color: #939e98;
		opacity: 0;
		animation: in 0.4s 0.6s forwards;
	}
	.px {
		font-family: var(--font-pixel);
		font-weight: 400;
		letter-spacing: 0.02em;
	}
	.num {
		font-variant-numeric: tabular-nums;
	}

	/* The stage (the mockup's .stage and its timings). */
	.stage {
		position: relative;
		width: min(460px, calc(100vw - 24px));
		height: 440px;
		border-radius: 14px;
		background: #1a2228;
		border: 1px solid #2c3840;
		overflow: hidden;
		text-align: left;
		color: #edebe3;
		box-shadow: 0 24px 60px rgb(0 0 0 / 0.55);
		animation: rise 0.35s cubic-bezier(0.2, 1.3, 0.4, 1) both;
		--cfd: 2s;
		--hb: 0.7s;
		--wd: 0.5s;
		--td: 1.9s;
		--sd: 2.9s;
	}
	.opt-champ {
		--cfd: 2.6s;
		--hb: 2.5s;
		--wd: 2.3s;
		--td: 2.8s;
		--sd: 3.8s;
	}
	.opt-legend {
		--cfd: 3s;
		--hb: 3s;
		--wd: 2.8s;
		--td: 3.3s;
		--sd: 4.3s;
	}
	.cam {
		position: absolute;
		inset: 0;
	}
	.head {
		padding: 26px 22px 0;
	}
	.head > * + * {
		margin-top: 16px;
	}
	.flip {
		display: grid;
	}
	.face {
		grid-area: 1 / 1;
		display: flex !important;
		gap: 18px;
		align-items: center;
	}
	.nums {
		display: flex !important;
		flex-direction: column;
		gap: 6px;
	}
	.sc {
		font-size: 32px;
		font-weight: 800;
		line-height: 1;
	}
	.tt {
		font-weight: 700;
		font-size: 15px;
	}
	.back {
		opacity: 0;
	}
	.track {
		position: relative;
		height: 10px;
		border-radius: 999px;
		background: #141b20;
		box-shadow: inset 0 0 0 1px #2c3840;
		overflow: hidden;
	}
	.fill {
		position: absolute;
		left: 0;
		top: 0;
		bottom: 0;
		border-radius: 999px;
		background: linear-gradient(90deg, var(--accent-shade), var(--accent) 70%, var(--accent-tint));
	}
	.bar-old {
		width: 100%;
	}
	.bar-new {
		width: var(--w1);
		opacity: 0;
	}
	.line {
		font-size: 13px;
		color: #c6cec9;
	}
	.fx {
		position: absolute;
		pointer-events: none;
	}
	.scrim {
		inset: 0;
		background: rgb(8 11 13 / 0.62);
		opacity: 0;
		animation: in 0.3s 0.4s forwards;
	}
	.opt-champ .scrim {
		background: rgb(8 11 13 / 0.78);
		animation-delay: 0s;
	}
	.opt-legend .scrim {
		background: rgb(6 4 4 / 0.88);
		animation-delay: 0s;
	}
	.opt-b .front {
		animation: out 0.35s 0.2s forwards;
	}
	.opt-b .back {
		animation: in 0.35s 0.3s forwards;
	}
	.opt-champ .front,
	.opt-legend .front {
		animation: out 0.3s 1.6s forwards;
	}
	.opt-champ .back,
	.opt-legend .back {
		animation: in 0.3s 1.7s forwards;
	}
	.bar-old {
		animation: out 0.3s 0.3s forwards;
	}
	.bar-new {
		animation: in 0.4s 0.5s both;
	}

	/* The Emerald window. */
	.emw {
		position: absolute;
		left: 12px;
		right: 12px;
		bottom: 12px;
		display: flex !important;
		gap: 16px;
		align-items: center;
		background: #f8f8f4;
		color: #22262b;
		border: 4px solid #2b3f52;
		border-radius: 6px;
		box-shadow:
			inset 0 0 0 3px #f8f8f4,
			inset 0 0 0 6px #7fb2d6,
			0 12px 30px rgb(0 0 0 / 0.55);
		padding: 14px 12px 14px 18px;
		animation: rise 0.45s var(--wd) cubic-bezier(0.2, 1.3, 0.4, 1) both;
	}
	.words {
		flex: 1;
		min-width: 0;
		display: flex !important;
		flex-direction: column;
		gap: 6px;
	}
	.typed {
		font-weight: 800;
		font-size: 16px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: clip;
		clip-path: inset(0 100% 0 0);
		animation: type 1.1s steps(26) var(--td) forwards;
	}
	.sub {
		font-size: 13px;
		color: #3a4047;
		opacity: 0;
		animation: in 0.3s var(--sd) forwards;
	}
	.a {
		font-size: 14px;
		min-width: 44px;
		min-height: 44px;
		display: grid !important;
		place-items: center;
	}
	.slot {
		position: relative;
		width: 64px;
		height: 64px;
		flex: none;
	}
	.slot > * {
		position: absolute;
		inset: 0;
	}
	.oldp {
		animation: crackfall 0.5s 1.35s ease-in forwards;
	}
	.crack {
		position: absolute;
		inset: 0;
		opacity: 0;
		animation: in 0.08s 1.05s forwards;
	}
	.newp {
		opacity: 0;
		animation: drop 0.55s 1.75s cubic-bezier(0.3, 1.5, 0.5, 1) forwards;
	}
	.dust {
		inset: -10px !important;
		border-radius: 50%;
		border: 3px solid #7fb2d6;
		opacity: 0;
		animation: dust 0.5s 2.1s ease-out;
	}

	/* Cinder and Reef. */
	.host,
	.host2 {
		position: absolute;
		display: grid !important;
		justify-items: center;
		gap: 2px;
	}
	.host {
		bottom: 114px;
		opacity: 0;
		animation:
			rise 0.4s calc(var(--hb) + var(--hd, 0s)) both,
			bob 0.5s calc(var(--hb) + 0.4s + var(--hd, 0s)) ease-in-out 12 alternate;
	}
	.body {
		width: 60px;
		height: 80px;
	}
	.host2 .body {
		width: 66px;
		height: 88px;
	}
	.body :global(svg) {
		width: 100%;
		height: 100%;
	}
	.name {
		font-size: 10px;
	}
	.name[data-host='cinder'] {
		color: #ff957a;
	}
	.name[data-host='reef'] {
		color: #82d4ff;
	}
	.cf {
		top: 0;
		width: 6px;
		height: 6px;
		opacity: 0;
		animation: fall 1.8s calc(var(--cfd) + var(--d, 0s)) ease-in 4;
	}

	/* The centre of the big moments. */
	.mom {
		left: 50%;
		top: 20px;
		width: 104px;
		height: 104px;
		margin-left: -52px;
		display: grid !important;
		place-items: center;
	}
	.mom > * {
		grid-area: 1 / 1;
	}
	.gold {
		position: relative;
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
	.gnew {
		position: relative;
		opacity: 0;
	}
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
		inset: -60%;
		opacity: 0;
		background: repeating-conic-gradient(#ffd166 0 6deg, transparent 6deg 20deg);
		mask: radial-gradient(circle, #000 15%, transparent 62%);
		animation: raysIn 1.8s 1.05s ease-out forwards;
	}
	.opt-champ .gnew {
		animation: gemIn 0.6s 1.75s cubic-bezier(0.3, 1.5, 0.5, 1) forwards;
	}
	.shock {
		inset: 0;
		border-radius: 50%;
		border: 3px solid #ffd166;
		box-shadow: 0 0 18px #ffd166;
		opacity: 0;
		animation: shock 0.9s 1.8s ease-out;
	}
	.orbit {
		inset: -28px;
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
		left: 50%;
		top: 50%;
		width: 5px;
		height: 5px;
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
		inset: -40%;
		border-radius: 50%;
		opacity: 0;
		background: radial-gradient(circle, #fff1c2, #e0452a 35%, transparent 65%);
		animation: flash 0.6s 1.85s;
	}
	.opt-legend .cam {
		animation: bump 0.45s 2s;
	}
	.spk {
		top: -12px;
		width: 3px;
		height: 9px;
		border-radius: 2px;
		opacity: 0;
		animation: spark 1.3s ease-in 2;
	}

	/* S → S+: the whole screen. */
	.mo > * {
		position: absolute;
		pointer-events: none;
	}
	.mobg {
		inset: 0;
		background: #040506;
		opacity: 0;
		animation: to96 0.9s forwards;
	}
	.mc {
		left: 50%;
		top: 40%;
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
		top: calc(40% + 110px);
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
	.msub {
		left: 16px;
		right: 16px;
		top: calc(40% + 110px + clamp(40px, 9vw, 70px));
		font:
			600 15px / 1.4 Inter,
			sans-serif;
		color: #c6cec9;
		opacity: 0;
		animation: in 0.5s 5.1s forwards;
	}
	.mwrap {
		left: 0;
		right: 0;
		bottom: 22px;
		display: flex !important;
		justify-content: center;
	}
	.mwin {
		position: relative;
		width: min(480px, calc(100% - 32px));
		display: flex !important;
		gap: 14px;
		align-items: center;
		background: #f8f8f4;
		color: #22262b;
		border: 4px solid #2b3f52;
		border-radius: 6px;
		box-shadow:
			inset 0 0 0 3px #f8f8f4,
			inset 0 0 0 6px #7fb2d6;
		padding: 14px 16px;
		text-align: left;
		opacity: 0;
		animation: rise 0.5s 4.4s cubic-bezier(0.2, 1.3, 0.4, 1) forwards;
	}
	.mwin-text {
		flex: 1;
		font-weight: 800;
		font-size: 16px;
	}
	.host2 {
		bottom: 100%;
		margin-bottom: 6px;
		opacity: 0;
		animation:
			rise 0.4s calc(4.6s + var(--hd, 0s)) forwards,
			bob 0.45s calc(5s + var(--hd, 0s)) ease-in-out 12 alternate;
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
	.rm .crack,
	.rm .dust,
	.rm .raysg,
	.rm .shock,
	.rm .orbit,
	.rm .emb,
	.rm .flashr,
	.rm .spk,
	.rm .dot,
	.rm .mflash,
	.rm .mburst,
	.rm .mring,
	.rm .mruby,
	.rm .cf2,
	.rm .cracks,
	.rm .halo,
	.rm .glare {
		display: none !important;
	}
	.rm *,
	.rm {
		animation-duration: 0.01s !important;
		animation-delay: 0s !important;
		animation-iteration-count: 1 !important;
	}
	.rm .front,
	.rm .back,
	.rm .emw,
	.rm .scrim,
	.rm .bar-old,
	.rm .bar-new,
	.rm .oldp,
	.rm .newp,
	.rm .sub,
	.rm .gold,
	.rm .gnew,
	.rm .mobg,
	.rm .mgem,
	.rm .ml,
	.rm .msub,
	.rm .mwin,
	.rm .host2,
	.rm .host,
	.rm .mhint {
		animation-duration: 0.6s !important;
		animation-delay: 0.3s !important;
		animation-timing-function: ease !important;
	}
	.rm .oldp,
	.rm .gold {
		animation-name: out !important;
	}
	.rm .newp,
	.rm .gnew,
	.rm .mgem,
	.rm .ml,
	.rm .host,
	.rm .host2,
	.rm .mwin {
		animation-name: in !important;
	}
	.rm .typed {
		clip-path: none;
		animation: none !important;
	}
	.rm .gnew,
	.rm .newp,
	.rm .mgem {
		animation-delay: 0.6s !important;
	}
	.rm .mgem {
		transform: translate(-50%, -50%);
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
