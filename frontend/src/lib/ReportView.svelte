<script lang="ts">
	// The one big thing on the report's screen while a line is said (report.ts View). Sized from its own box, which
	// Report.svelte places beside the hosts; poster letters as wide as their longest word allows, so any name fits.
	import { dexSprite, noteItemIcon, reportSprite, type Pack, type Side } from './api.ts';
	import { grantText, type View } from './report.ts';
	import { mapShare } from './turf.ts';
	import TierGem from './TierGem.svelte';

	let {
		view: v,
		late = false,
		packs = [],
		picked = '',
		onpick,
		calm
	}: { view: View; late?: boolean; packs?: Pack[]; picked?: string; onpick: (id: string) => void; calm: boolean } = $props();

	const sideName = { magma: 'Magma', aqua: 'Aqua' };

	/** width: percent of the box over the longest word; height: percent of the box for two lines, less for more. */
	function fit(text: string, height: number, width: number): string {
		const words = text.split(' ');
		const longest = Math.max(3, ...words.map((w) => w.length));
		let rows = 1;
		let used = 0;
		for (const w of words) {
			if (used && used + 1 + w.length > longest) {
				rows++;
				used = 0;
			}
			used += (used && 1) + w.length;
		}
		return `font-size:min(${(width / longest).toFixed(1)}cqw,calc(${(height / Math.max(1, rows / 2)).toFixed(1)}cqh*var(--grow,1)))`;
	}

	/** Counts up to n as it lands. */
	const count = (n: number, pre = '') => (el: HTMLElement) => {
		const show = (x: number) => (el.textContent = pre + x.toLocaleString('en-US', { maximumFractionDigits: 1 }));
		if (calm) return void show(n);
		const from = performance.now();
		let raf = 0;
		const step = (now: number) => {
			const k = Math.min(1, Math.max(0, (now - from) / 650));
			show(k < 1 ? Math.round(n * (1 - (1 - k) ** 3)) : n);
			if (k < 1) raf = requestAnimationFrame(step);
		};
		step(from);
		return () => cancelAnimationFrame(raf);
	};
	// A picture that does not come leaves its name alone, larger.
	const gone = (e: Event) => ((e.currentTarget as HTMLElement).hidden = true);
</script>

{#snippet big(text: string, height: number, width: number, like = text)}<div class="big" style={fit(like, height, width)}>{text}</div>{/snippet}
{#snippet letters(text: string, height: number, width: number)}
	<div class="big letters" style={fit(text, height, width)}>
		{#each text.split(' ') as word, w (w)}<span class="word">{#each word as c, x (x)}<span style:--n={w * 5 + x}>{c}</span>{/each}</span>{' '}{/each}
	</div>
{/snippet}
{#snippet pic(src: string, height: number, dark = false)}<img class:dark {src} alt="" style:height="{height}cqh" onerror={gone} />{/snippet}
{#snippet split(share: Record<Side, number>)}
	{@const { magma, aqua } = mapShare(share)}
	<div class="split"><b style:width="{magma + aqua ? (100 * magma) / (magma + aqua) : 50}%">{magma}%</b><b>{aqua}%</b></div>
{/snippet}

<div class="v" class:calm>
	{#if v.kind === 'you'}
		<div class="big" style="font-size:min({(132 / Math.max(4, String(v.points).length + 1)).toFixed(1)}cqw,46cqh)"><span {@attach count(v.points, '+')}></span></div>
		{#if v.rank}
			<div class="row">
				<span class="tag gold">Rank #{v.rank}</span>
				{#if v.delta}<span class="tag" class:ink={v.delta < 0}>{v.delta > 0 ? '▲' : '▼'} {Math.abs(v.delta)}</span>{/if}
			</div>
		{/if}
		{#if v.note}<span class="tag">{v.note}</span>{/if}
	{:else if v.kind === 'war'}
		<div class="duel">
			<div><div class="big"><span {@attach count(v.score.magma)}></span></div><small>zones</small></div>
			<i>vs</i>
			<div><div class="big"><span {@attach count(v.score.aqua)}></span></div><small>zones</small></div>
		</div>
		<div class="row late" class:shown={late}>
			{#each v.moved as m (m.text)}<span class="tag {m.side ?? ''}">{m.text}</span>{/each}
		</div>
	{:else if v.kind === 'first'}
		{@render pic(dexSprite(v.species), 42)}
		{@render big(v.who, 24, 122)}
		<span class="tag">First {v.name}</span>
	{:else if v.kind === 'hello'}
		{@render big(v.who, 34, 122)}
		<span class="tag ink">New {v.side ? `on ${sideName[v.side]}` : 'in Hoenn'}</span>
	{:else if v.kind === 'mvp'}
		{@render big(v.who, 36, 122)}
		{#if v.points}<span class="tag gold">{v.points.toLocaleString('en-US')} points</span>{/if}
	{:else if v.kind === 'zone'}
		<div class="sign">
			{@render big(v.name, 25, 104)}
			{@render split(v.share)}
		</div>
	{:else if v.kind === 'gift'}
		{@const two = v.items.length > 1}
		<div class="row wide">{#each v.items as x (x.item)}{@render pic(noteItemIcon(x.name), two ? 30 : 42)}{/each}</div>
		{#each v.items as x (x.item)}{@render big(grantText(x), two ? 15 : 21, two ? 85 : 104)}{/each}
		<span class="tag gold">Day {v.day}</span>
	{:else if v.kind === 'open'}
		{@render big(`Season ${v.n}`, 34, 124)}
		<span class="tag ink">{v.days} days</span>
	{:else if v.kind === 'ten'}
		<div class="big" style="font-size:min(44cqw,48cqh)">×10</div>
		<div class="row">{#each v.zones as z (z)}<span class="tag gold">{z}</span>{/each}</div>
	{:else if v.kind === 'tease'}
		{#if v.species}{@render pic(reportSprite(v.species), 52, true)}{/if}
		<p class="hint">{v.hint}</p>
	{:else if v.kind === 'over'}
		{@render big(`Season\u00a0${v.n}`, 30, 118)}
		<div class="sign">
			<div class="over">Final count</div>
			{@render split(v.share)}
		</div>
	{:else if v.kind === 'mvps'}
		{@const longest = v.who.map((w) => w.name).reduce((a, b) => (b.length > a.length ? b : a))}
		{#each v.who as w (w.side)}
			<div class="row">
				{@render big(w.name, 20, 84, longest)}
				{#if w.points}<span class="tag {w.side}">{w.points.toLocaleString('en-US')} points</span>{/if}
			</div>
		{/each}
	{:else if v.kind === 'won'}
		<svg class="cup" viewBox="0 0 120 112" aria-hidden="true">
			<path d="M28 14H8c0 26 9 40 27 43M92 14h20c0 26-9 40-27 43" fill="none" stroke="#14090f" stroke-width="15" /><path d="M28 14H8c0 26 9 40 27 43M92 14h20c0 26-9 40-27 43" fill="none" stroke="#f2c14e" stroke-width="7" />
			<path d="M26 4h68c0 40-8 58-26 65v14h16l6 24H30l6-24h16V69C34 62 26 44 26 4z" fill="#f2c14e" stroke="#14090f" stroke-width="5" stroke-linejoin="round" />
			<path d="m60 16 6 13 14 2-10 10 2 14-12-7-12 7 2-14-10-10 14-2z" fill="#14090f" />
		</svg>
		{@render letters(`${sideName[v.side]} wins`, 35, 112)}
		<span class="tag gold">Season {v.n} champions</span>
	{:else if v.kind === 'tier'}
		<div class="gem"><i></i><i></i><TierGem grade={v.grade} size={160} /></div>
		{@render letters(v.name, 28, 108)}
		<div class="row"><span class="tag ink">{v.stone}</span><span class="tag">{v.score.toLocaleString('en-US')} points</span></div>
	{:else if v.kind === 'drawn'}
		{@render big('Dead even', 33, 112)}
		{@render split({ magma: 0.5, aqua: 0.5 })}
	{:else if v.kind === 'grand'}
		<svg viewBox="0 0 120 70" aria-hidden="true"><path d="M8 64 2 16l27 20L60 3l31 33 27-20-6 48z" fill="#14090f" /><path d="M17 54h86" stroke="#f2c14e" stroke-width="6" /></svg>
		{@render big(v.side === 'both' ? 'Magma & Aqua' : sideName[v.side], 34, 96)}
		<span class="tag ink">Grand Champion{v.side === 'both' ? 's' : ''}</span>
	{:else if v.kind === 'prize'}
		{@const n = v.prizes.length}
		<div class="row wide">
			{#each v.prizes.slice(0, 3) as p, x (x)}
				<div class="burst">{@render pic(p.species ? reportSprite(p.species) : noteItemIcon(p.name), n > 1 ? 34 : 46)}</div>
			{/each}
		</div>
		{@render big(v.prizes.map((p) => p.name).join(n > 1 ? ', ' : ''), n > 1 ? 16 : 20, 80)}
		{#if n === 1 && v.prizes[0].level}<span class="tag ink">Lv {v.prizes[0].level}</span>{/if}
	{:else if v.kind === 'packs'}
		<div class="packs" role="group" aria-label="Grand Champion packs: pick one">
			{#each packs as p (p.id)}
				<button type="button" aria-pressed={picked === p.id} aria-disabled={Boolean(picked)} onclick={() => onpick(p.id)}>
					<span>{#each p.mons as m (m.species)}<img src={reportSprite(m.species)} alt="" onerror={gone} />{/each}</span>
					{p.name}
				</button>
			{/each}
		</div>
	{:else if v.kind === 'card'}
		{#if v.img}<img class="art" class:photo={v.img.endsWith('.webp')} src={v.img} alt="" onerror={gone} />{/if}
		{@render big(v.big, v.img ? 24 : 34, 118)}
		{#if v.tags.length}<div class="row">{#each v.tags as t (t.text)}<span class="tag {t.side ?? 'gold'}">{t.text}</span>{/each}</div>{/if}
	{:else if v.kind === 'pair'}
		<div class="duel two">{#each v.two as [n, of] (of)}<div><div class="big">{n}</div><small>{of}</small></div>{/each}</div>
	{:else if v.kind === 'farewell'}
		<div class="duet">{@render big('Hall of Fame', 24, 96)}{@render big('awaits', 24, 96)}</div>
	{:else}
		<div class="duet phrase">{@render big(v.duet[0], 24, 92)}{@render big(v.duet[1], 24, 92)}</div>
	{/if}
</div>

<style>
	.v {
		--ink: #14090f;
		--paper: #fff8ee;
		height: 100%;
		display: flex;
		flex-direction: column;
		justify-content: center;
		align-items: center;
		gap: 2.6cqh;
		text-align: center;
		font-family: var(--poster);
		line-height: 1;
	}
	.v:not(:has(img:not([hidden]))) {
		--grow: 1.5;
	}
	.v > * {
		animation: slam 0.42s cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}
	.v > :nth-child(2) {
		animation-delay: 0.12s;
	}
	.v > :nth-child(3) {
		animation-delay: 0.24s;
	}
	.v > :nth-child(4) {
		animation-delay: 0.36s;
	}
	@keyframes slam {
		from {
			opacity: 0;
			transform: scale(1.35) rotate(-4deg);
		}
	}
	.big {
		line-height: 0.98;
		text-shadow: var(--shadow, 0.045em 0.055em 0 var(--ink));
		rotate: -2deg;
	}
	/* Letter by letter, then a wave that does not stop. */
	.v > .letters {
		animation: none;
	}
	.word {
		display: inline-block;
		white-space: nowrap;
	}
	.word > span {
		display: inline-block;
		animation:
			letter 0.45s cubic-bezier(0.2, 1.6, 0.4, 1) calc(var(--n) * 65ms) both,
			wave 1.3s ease-in-out calc(0.9s + var(--n) * 90ms) infinite;
	}
	@keyframes letter {
		from {
			opacity: 0;
			transform: translateY(-0.7em) scale(2.1) rotate(-16deg);
		}
	}
	@keyframes wave {
		30% {
			translate: 0 -0.11em;
		}
		60% {
			translate: 0;
		}
	}
	.cup {
		height: 27cqh;
		animation: cup 1.6s ease-in-out 0.5s infinite alternate !important;
	}
	@keyframes cup {
		from {
			rotate: -5deg;
		}
		to {
			rotate: 5deg;
			translate: 0 -4%;
		}
	}
	/* The new stone lands with two rings going out of it. */
	.gem {
		position: relative;
		display: grid;
		place-items: center;
		filter: drop-shadow(5px 7px 0 var(--ink));
	}
	.gem :global(.gem) {
		--s: min(36cqh, 40cqw) !important;
	}
	.v > .gem {
		animation: land 0.7s cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}
	.gem > i {
		position: absolute;
		width: 100%;
		height: 100%;
		border: 8px solid var(--paper);
		border-radius: 50%;
		opacity: 0;
		animation: ring 0.9s ease-out 0.15s;
	}
	.gem > i + i {
		animation-delay: 0.38s;
	}
	@keyframes land {
		from {
			opacity: 0;
			transform: scale(2.6) rotate(-40deg);
		}
	}
	@keyframes ring {
		from {
			opacity: 1;
			scale: 0.5;
		}
		to {
			opacity: 0;
			scale: 3.2;
		}
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 8px 12px;
		justify-content: center;
		align-items: center;
	}
	.row.wide {
		gap: 7cqw;
	}
	.tag {
		padding: 0.35em 0.8em 0.45em;
		border: 0;
		border-radius: 0;
		background: var(--paper);
		color: var(--ink);
		font-size: clamp(15px, 4.6cqw, 27px);
		clip-path: polygon(2% 0, 100% 6%, 98% 100%, 0 94%);
	}
	.tag.magma {
		color: #b0331f;
	}
	.tag.aqua {
		color: #0f5599;
	}
	.tag.gold {
		background: #f2c14e;
	}
	.tag.ink {
		background: var(--ink);
		color: var(--paper);
	}
	.duel {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		gap: 3cqw;
		width: 100%;
	}
	.duel.two {
		grid-template-columns: 1fr 1fr;
	}
	.duel .big {
		font-size: min(27cqw, 50cqh);
	}
	.duel small {
		font: 800 clamp(15px, 4cqw, 22px) / 1 var(--font-body);
	}
	.duel i {
		font-style: normal;
		font-size: clamp(18px, 6cqw, 34px);
	}
	/* The answer's half: there from the start, so nothing moves when it lands. */
	.v > .late {
		visibility: hidden;
		animation: none;
	}
	.v > .late.shown {
		visibility: visible;
		animation: slam 0.42s cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}
	.late .tag {
		font-size: clamp(14px, 4cqw, 22px);
	}
	.sign {
		box-sizing: border-box;
		width: 100%;
		padding: 3.5cqh 5cqw 4cqh;
		background: var(--paper);
		color: var(--ink);
		clip-path: polygon(0 3%, 99% 0, 100% 97%, 1.5% 100%);
	}
	.sign .big {
		rotate: none;
		text-shadow: none;
	}
	.split {
		box-sizing: border-box;
		display: flex;
		width: 100%;
		height: clamp(38px, 12cqh, 58px);
		font-size: clamp(15px, 4.4cqw, 24px);
	}
	.sign .split {
		margin-top: 3cqh;
	}
	.v > .split {
		height: clamp(46px, 14cqh, 66px);
		border: 5px solid var(--paper);
		background: var(--paper);
	}
	.split b {
		display: grid;
		place-items: center;
		min-width: 3.2em;
		font-weight: 400;
		color: var(--paper);
	}
	.split b:first-child {
		margin-right: -5px;
		background: #c8412b;
		clip-path: polygon(0 0, 100% 0, calc(100% - 9px) 100%, 0 100%);
	}
	.split b:last-child {
		flex: 1;
		background: #1673c4;
		clip-path: polygon(9px 0, 100% 0, 100% 100%, 0 100%);
	}
	.over {
		font-size: clamp(18px, 7cqw, 40px);
	}
	img {
		image-rendering: pixelated;
		filter: drop-shadow(5px 6px 0 var(--ink));
	}
	.art {
		height: 44cqh;
		max-width: 90%;
		object-fit: contain;
		image-rendering: auto;
	}
	.photo {
		box-sizing: border-box;
		border: 5px solid var(--paper);
		rotate: -2deg;
	}
	img:global([hidden]) {
		display: none;
	}
	img.dark {
		filter: brightness(0);
	}
	.burst {
		position: relative;
		display: grid;
		place-items: center;
	}
	.burst:not(:has(img:not([hidden]))) {
		display: none;
	}
	.burst::before {
		content: '';
		position: absolute;
		z-index: -1;
		width: 150%;
		aspect-ratio: 1;
		background: #f2c14e;
		clip-path: polygon(50% 0, 58% 20%, 75% 7%, 73% 27%, 95% 25%, 81% 42%, 100% 50%, 81% 58%, 95% 75%, 73% 73%, 75% 93%, 58% 80%, 50% 100%, 42% 80%, 25% 93%, 27% 73%, 5% 75%, 19% 58%, 0 50%, 19% 42%, 5% 25%, 27% 27%, 25% 7%, 42% 20%);
	}
	.hint {
		margin: 0;
		max-width: 24ch;
		font: 800 clamp(16px, 4.6cqw, 25px) / 1.25 var(--font-body);
		text-wrap: balance;
	}
	svg {
		height: 21cqh;
	}
	.packs {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 10px;
		width: 100%;
	}
	.packs button {
		flex-direction: column;
		padding: 8px 6px 10px;
		border: 0;
		border-radius: 0;
		background: var(--paper);
		color: var(--ink);
		font: 400 clamp(13px, 3.4cqw, 18px) / 1.1 var(--poster);
		cursor: pointer;
		clip-path: polygon(1.5% 0, 100% 2%, 98.5% 100%, 0 98%);
	}
	.packs button:is(:hover, [aria-pressed='true']) {
		background: var(--ink);
		color: var(--paper);
	}
	.packs button:focus-visible {
		outline: 4px solid #c8412b;
		outline-offset: -6px;
	}
	.packs:has([aria-pressed='true']) [aria-pressed='false'] {
		opacity: 0.35;
		pointer-events: none;
	}
	.packs span {
		display: flex;
		justify-content: center;
		align-items: flex-end;
		height: min(23cqh, 96px);
	}
	.packs img {
		height: 100%;
		max-width: 36%;
		object-fit: contain;
		object-position: bottom;
		filter: none;
	}
	.duet {
		width: 100%;
		display: grid;
		gap: 3cqh;
	}
	.duet .big:first-child {
		text-align: left;
	}
	.duet .big:last-child {
		text-align: right;
	}
	.phrase .big {
		line-height: 1.08;
		-webkit-text-stroke: 0.13em var(--paper);
		paint-order: stroke fill;
		stroke-linejoin: round;
		text-shadow: 0.075em 0.09em 0 var(--ink);
	}
	.phrase .big:first-child {
		color: #d63a22;
	}
	.phrase .big:last-child {
		color: #1673c4;
	}
	.v.calm .word > span,
	.v.calm .gem > i,
	.v.calm > .cup {
		animation: none !important;
	}
	.v.calm > *,
	.v.calm > .late.shown {
		animation: none;
	}
</style>
