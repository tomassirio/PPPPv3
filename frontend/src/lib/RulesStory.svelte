<script lang="ts">
	// The turf war told by Cinder and Reef (rulestalk.ts): eight chapters on a stage in the page, the
	// hosts at its sides, what they talk about on the screen between them, moving with each line (beat).
	// Typed and voiced as in the daily report; Next, the bubble, ←/→ and a swipe go on, a chapter's
	// button jumps. Game pictures are cut from a cartridge by the brain at runtime; the rest is ours.
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import type { Game, Rules, Side, Zone } from '#lib/api.ts';
	import Badge from '#lib/Badge.svelte';
	import HostFullBody from '#lib/HostFullBody.svelte';
	import KineticText from '#lib/KineticText.svelte';
	import { grid, W, H } from '#lib/hoenn.ts';
	import { centreOf } from '#lib/marks.ts';
	import { hostName, type Host } from '#lib/report.ts';
	import { jackpots, pct, x } from '#lib/rules.ts';
	import { chapters, chips } from '#lib/rulestalk.ts';
	import { typewriter } from '#lib/typing.svelte.ts';
	import { VoiceSynth } from '#lib/voice.ts';

	let { r, zones, game, side, ontry }: { r: Rules; zones: Zone[]; game: Game; side: Side | null; ontry: () => void } = $props();

	const holder = $derived(new Map(zones.map((z) => [z.id, z.holder])));
	let pic = $state(true); // the region map loaded
	let mon = $state(true); // the Pokémon's sprite loaded (only once some Pib has seen it)

	const told = $derived(chapters(r, zones, side));
	let step = $state(0);
	let beat = $state(0);
	const chapter = $derived(told[step]);
	const line = $derived(chapter.lines[Math.min(beat, chapter.lines.length - 1)]);
	const last = $derived(step === told.length - 1 && beat >= chapter.lines.length - 1);
	const first = $derived(step === 0 && beat === 0);

	const voice = new VoiceSynth();
	let muted = $state(voice.isMuted());
	// Primitives: the map's poll or an equal line again never restarts the typing.
	const text = $derived(line.text);
	const host = $derived(line.host);
	const mood = $derived(line.mood);
	const t = typewriter(voice, () => ({ text, host, mood }));

	function go(d: 1 | -1) {
		voice.unlock();
		if (d > 0 && !last) {
			if (beat < chapter.lines.length - 1) beat++;
			else [step, beat] = [step + 1, 0];
		} else if (d < 0 && !first) {
			if (beat) beat--;
			else [step, beat] = [step - 1, told[step - 1].lines.length - 1];
		}
	}
	const jump = (n: number) => (voice.unlock(), ([step, beat] = [n, 0]));
	const tap = () => (t.typing ? (voice.unlock(), t.finish()) : go(1));
	function mute() {
		muted = !muted;
		voice.setMuted(muted);
		if (!muted) voice.unlock();
	}
	let chapterBar: HTMLElement | undefined = $state();
	$effect(() => {
		const el = chapterBar?.children[step] as HTMLElement | undefined;
		untrack(() => el && chapterBar?.scrollTo({ left: el.offsetLeft - chapterBar.clientWidth / 2 + el.offsetWidth / 2, behavior: 'smooth' }));
	});

	let from = -1; // where a swipe began
	function onkey(e: KeyboardEvent) {
		if (e.target instanceof HTMLElement && e.target.closest('input, select, textarea, [role="tab"]')) return;
		if (e.key === 'ArrowRight') go(1);
		if (e.key === 'ArrowLeft') go(-1);
	}

	// Pixel art from rows of characters; each character a colour, '.' empty.
	const rects = (art: string[], pal: Record<string, string>) =>
		art.flatMap((row, y) => [...row].flatMap((c, x) => (pal[c] ? [{ x, y, fill: pal[c] }] : [])));
	const ball = rects(
		['....kkkk....', '..kkrrrrkk..', '.krrrrrrwrk.', '.krrrrrrrrk.', 'krrrrrrrrrrk', 'kkkkkwwkkkkk', 'kwwwkwwkwwwk', 'kwwwwkkwwwwk', '.kwwwwwwwwk.', '.kwwwwwwwwk.', '..kkwwwwkk..', '....kkkk....'],
		{ k: '#1b1b1b', r: '#e8433a', w: '#f4f1e8' }
	);
	// When a zone's cell lights up on the map: from the west, a little uneven.
	const wake = (cx: number, y: number) => cx * 34 + ((cx * 37 + y * 11) % 7) * 30;
</script>

{#snippet art(px: { x: number; y: number; fill: string }[], w: number, h: number, size: number, label: string)}
	<svg viewBox="0 0 {w} {h}" width={w * size} height={h * size} role="img" aria-label={label} shape-rendering="crispEdges">
		{#each px as p, i (i)}<rect x={p.x} y={p.y} width="1" height="1" fill={p.fill} />{/each}
	</svg>
{/snippet}

{#snippet walker(sprite: string, frame = 2, flip = false)}
	<i class="walker" class:flip style:background-image="url({brain.spriteSheet(game, sprite)})" style:background-position="{(frame / 8) * 100}% 0"></i>
{/snippet}

{#snippet stand(h: Host)}
	<div class="host" class:on={host === h} data-side={h === 'cinder' ? 'magma' : 'aqua'}>
		<HostFullBody host={h} mood={host === h ? mood : 'happy'} speaking={host === h && t.typing} said={host === h ? text.slice(0, t.shown) : undefined} />
		<b class="plate">{hostName[h]}</b>
	</div>
{/snippet}

<svelte:window onkeydown={onkey} />

<section class="story" aria-label="How the turf war works, told by Cinder and Reef">
	<nav class="chapters" aria-label="Chapters" bind:this={chapterBar}>
		{#each told as c, n (c.key)}
			<button type="button" class:done={n < step} aria-current={n === step ? 'step' : undefined} onclick={() => jump(n)}>{c.head}</button>
		{/each}
	</nav>

	<div
		class="framed edge stage"
		data-host={host}
		role="group"
		aria-label="{chapter.head}, chapter {step + 1} of {told.length}"
		onpointerdown={(e) => e.pointerType !== 'mouse' && (from = e.clientX)}
		onpointerup={(e) => {
			if (from >= 0 && Math.abs(e.clientX - from) > 50) go(e.clientX < from ? 1 : -1);
			from = -1;
		}}
		onpointercancel={() => (from = -1)}
	>
		<i class="beam" aria-hidden="true"></i>
		{@render stand('cinder')}
		<div class="screen" aria-hidden="true">
			<h2 class="head">{chapter.head}</h2>
			{#key step}
				<div class="pic" data-beat={beat}>
					{#if chapter.key === 'zones'}
						<div class="hoenn" class:pic-on={pic} style:--w={W} style:--h={H}>
							<img src={brain.regionMap} alt="" onerror={() => (pic = false)} />
							{#each grid as row, y (y)}
								{#each row as id, cx (cx)}
									<i class:z={!!id} data-side={(id && holder.get(id)) || undefined} style:--d="{wake(cx, y)}ms"></i>
								{/each}
							{/each}
							{#if beat > 0}
								{#each jackpots(zones) as z (z.id)}
									{@const c = centreOf(z.id)}
									{#if c}<b class="weight jackpot ten" style:left="{((c.x + 0.5) / W) * 100}%" style:top="{((c.y + 0.5) / H) * 100}%">×10</b>{/if}
								{/each}
							{/if}
						</div>
					{:else if chapter.key === 'points'}
						<div class="trio">
							<figure>
								<b class="fly">+{x(r.points.catch)}</b>
								<span class="catch" class:alone={!mon}>
									{#if mon}<img class="px" src={brain.dexSprite(263)} alt="" width="64" height="64" onerror={() => (mon = false)} />{/if}
									{@render art(ball, 12, 12, 5, 'Poké Ball')}
								</span>
								<figcaption>Catch</figcaption>
							</figure>
							<figure>
								<b class="fly">+{x(r.points.trainer)}</b>
								<span class="duel">{@render walker('brendan', 2, true)}<b>!</b>{@render walker('youngster')}</span>
								<figcaption>Trainer</figcaption>
							</figure>
							<figure>
								<b class="fly">+{x(r.points.badge)}</b>
								<span class="badge"><Badge n={1} size={64} /></span>
								<figcaption>Badge</figcaption>
							</figure>
						</div>
					{:else if chapter.key === 'count'}
						{@const tie = beat > 0}
						<div class="count">
							<span class="stack" data-side="magma"><i style:height="{tie ? 72 : 96}px"></i><b>{tie ? 9 : 12}</b></span>
							<span class="stack" data-side="aqua"><i style:height="72px"></i><b>9</b></span>
							<span class="arrow">→</span>
							{#key tie}<span class="tile" data-side={tie ? 'aqua' : 'magma'}><span class="emb" data-side={tie ? 'aqua' : 'magma'}></span><small>{tie ? 'Tie: Aqua held it' : 'Magma takes it'}</small></span>{/key}
						</div>
					{:else if chapter.key === 'colours'}
						<div class="town">
							{#each [null, 'magma', 'aqua'] as const as k (k)}
								<img src={brain.zoneScene('verdanturf', k)} alt="" class={k ?? 'own'} class:show={!k || (k === 'magma' ? beat === 0 : beat === 1)} />
							{/each}
							{@render walker('brendan', 0)}
						</div>
					{:else if chapter.key === 'fade'}
						<div class="fade">
							{#each [0, 1, 2, 3, 4] as n (n)}
								{@const v = 40 * r.decay ** n + (beat && n === 4 ? 10 : 0)}
								<span class:stomp={beat > 0 && n === 4}><b>{Math.round(v * 10) / 10}</b><i style:height="{(v / 40) * 110}px" style:--n={beat && n === 4 ? 0 : n}></i><small>{n ? `+${n}` : 'Tonight'}</small></span>
							{/each}
						</div>
					{:else if chapter.key === 'invasions'}
						<div class="duel big">
							<span class="in-l">{@render walker('magma_m', 2, true)}</span>
							<b class="vs">VS</b>
							<span class="in-r">{@render walker('aqua_m')}</span>
							<b class="fly late">+{x(r.points.invasion)}</b>
						</div>
					{:else if chapter.key === 'ghosts'}
						<div class="ghost">
							<b class="fly late">+{x(r.points.ghost)}</b>
							{@render walker(beat ? 'magma_f' : 'aqua_f', 0)}
							<span class="balls">{#each [0, 1, 2] as i (i)}{@render art(ball, 12, 12, 2, '')}{/each}</span>
							{#if beat}<b class="zzz">Z z z</b>{/if}
						</div>
					{:else}
						<div class="close">
							<div class="legends">
								<img class="px" src={brain.reportSprite(383)} alt="" width="96" height="96" />
								<img class="px flip" src={brain.reportSprite(382)} alt="" width="96" height="96" />
							</div>
							<div class="race"><i data-side="magma" style:--to="58%"></i><i data-side="aqua" style:--to="34%"></i></div>
							<p class="shares"><span class="ink" data-side="magma">Magma {pct(0.58)}</span><span class="ink" data-side="aqua">{pct(0.34)} Aqua</span></p>
						</div>
					{/if}
				</div>
			{/key}
		</div>
		{@render stand('reef')}
	</div>

	<p class="sr-only" aria-live="polite">{hostName[host]}: {text}</p>
	<div class="talk" data-host={host} data-side={host === 'cinder' ? 'magma' : 'aqua'}>
		<button type="button" class="framed say" aria-label={t.typing ? 'Show the whole line' : 'Next line'} disabled={last && !t.typing} onclick={tap}>
			<span class="pointer" aria-hidden="true"></span>
			<b class="who">{hostName[host]}</b>
			<span class="line" aria-hidden="true"><KineticText tokens={chips(text)} shown={t.shown} {mood} typing={t.typing} /><span class="rest">{text.slice(t.shown)}</span></span>
		</button>
		<div class="nav">
			<button type="button" class="mute" aria-pressed={muted} aria-label={muted ? 'Unmute host voices' : 'Mute host voices'} title={muted ? 'Unmute voices' : 'Mute voices'} onclick={mute}>
				<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M11 5 6 9H2v6h4l5 4Z" />{#if muted}<path d="m23 9-6 6M17 9l6 6" />{:else}<path d="M15.5 8.5a5 5 0 0 1 0 7M19 5a10 10 0 0 1 0 14" />{/if}
				</svg>
			</button>
			<button type="button" disabled={first} onclick={() => go(-1)}>Back</button>
			{#if last}
				<button type="button" onclick={ontry}>Try the calculator</button>
				<a class="button primary" href="/turf">To the map</a>
			{:else}
				<button type="button" class="primary" onclick={() => go(1)}>Next</button>
			{/if}
		</div>
	</div>
</section>

<style>
	.story {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		min-width: 0;
	}
	/* The eight chapters: where you are, and a way to jump. */
	.chapters {
		position: relative;
		display: flex;
		gap: 6px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.chapters button {
		flex: 1 0 auto;
		min-height: 34px;
		padding: 0 0.8rem;
		border-radius: 9px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--muted);
		font-size: 0.82rem;
		font-weight: 600;
		white-space: nowrap;
	}
	.chapters .done {
		color: var(--text-2);
		border-color: color-mix(in srgb, var(--accent) 35%, var(--border));
	}
	.chapters button:hover {
		color: var(--text);
	}
	.chapters [aria-current='step'] {
		background: var(--accent);
		border-color: var(--accent);
		color: var(--accent-ink);
	}

	/* The studio: a host each side, the screen between them, the light on who speaks. */
	.stage {
		--pic: clamp(230px, 100dvh - 400px, 540px); /* 400px: all else on the page, so it fits one screen */
		position: relative;
		display: grid;
		grid-template-columns: clamp(130px, 17%, 210px) minmax(0, 1fr) clamp(130px, 17%, 210px);
		align-items: end;
		gap: 1rem;
		padding: 1rem 1.25rem 0.75rem;
		border-radius: 18px;
		border: 1px solid var(--border);
		background:
			linear-gradient(0deg, rgb(255 255 255 / 0.05), transparent 22%),
			color-mix(in srgb, var(--panel) 80%, #070b12);
		overflow: hidden;
		touch-action: pan-y;
		user-select: none;
	}
	@media (min-width: 768px) {
		:global(:root[data-frame]) .stage {
			--pic: clamp(230px, 100dvh - 420px, 540px); /* and the frame */
		}
	}
	.beam {
		position: absolute;
		inset: -10% 0 0;
		background: radial-gradient(ellipse 30% 85% at 11% 30%, rgb(255 90 54 / 0.32), transparent 72%);
		pointer-events: none;
	}
	[data-host='reef'] .beam {
		background: radial-gradient(ellipse 30% 85% at 89% 30%, rgb(34 199 255 / 0.32), transparent 72%);
	}
	.host {
		position: relative;
		display: grid;
		justify-items: center;
		opacity: 0.5;
		transform: scale(0.93);
		transform-origin: 50% 100%;
		transition:
			opacity 240ms ease,
			transform 320ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	.host.on {
		opacity: 1;
		transform: none;
	}
	.plate {
		position: relative;
		margin-top: -6px;
		padding: 2px 14px;
		border-radius: 999px;
		background: var(--panel);
		border: 1px solid color-mix(in srgb, var(--accent) 60%, var(--border));
		color: var(--accent-tint);
		font-size: 0.85rem;
	}
	.screen {
		position: relative;
		align-self: stretch;
		border-radius: 14px;
		border: 3px solid #05080d;
		box-shadow:
			0 0 0 1px var(--border-strong),
			0 10px 40px -10px rgb(0 0 0 / 0.8);
		background: radial-gradient(ellipse at 50% 30%, #1c2733, #0c1219);
		color: var(--cream);
		--text: var(--cream);
		--text-2: color-mix(in srgb, var(--cream) 88%, transparent);
		--muted: color-mix(in srgb, var(--cream) 74%, transparent);
		overflow: hidden;
	}
	.head {
		position: absolute;
		z-index: 3;
		top: 10px;
		left: 12px;
		padding: 3px 12px;
		border-radius: 999px;
		background: rgb(8 13 20 / 0.82);
		color: var(--cream);
		font-size: 0.95rem;
	}
	.pic {
		--z: 1.6;
		height: var(--pic);
		display: grid;
		place-items: center;
		animation: show 320ms ease-out both;
	}
	@keyframes show {
		from {
			opacity: 0;
			transform: scale(1.04);
		}
	}
	/* The pictures are drawn small and zoomed whole: pixel art stays crisp. */
	.pic > :not(.hoenn, .town) {
		zoom: var(--z);
	}

	/* What they say, pointing at who says it; its height never changes with the line. */
	.talk {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: end;
		gap: 0.75rem 1rem;
	}
	.say {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-content: start;
		gap: 4px;
		min-height: 7rem;
		padding: 0.8rem 1.2rem;
		border-radius: 16px;
		border: 1.5px solid color-mix(in srgb, var(--accent) 75%, var(--border));
		background: var(--sunk);
		color: var(--text);
		text-align: left;
		white-space: normal;
		font-weight: 400;
	}
	.say:disabled {
		opacity: 1;
		cursor: default;
	}
	.pointer {
		position: absolute;
		top: -9px;
		left: 9%;
		width: 15px;
		height: 15px;
		background: var(--sunk);
		border: solid color-mix(in srgb, var(--accent) 75%, var(--border));
		border-width: 1.5px 0 0 1.5px;
		transform: rotate(45deg);
	}
	:global(:root[data-frame]) .pointer {
		display: none; /* a game window has none: the lit host is who speaks */
	}
	[data-host='reef'] .pointer {
		left: auto;
		right: 9%;
	}
	.who {
		color: var(--accent-tint);
		font-size: 0.85rem;
	}
	.line {
		font-size: 1.3rem;
		line-height: 1.5;
	}
	.rest {
		visibility: hidden;
	}
	.nav {
		display: flex;
		gap: 0.5rem;
	}
	.nav > * {
		min-height: 44px;
	}
	.mute {
		width: 44px;
		padding: 0;
		display: grid;
		place-items: center;
	}

	.px,
	.pic svg,
	.walker {
		image-rendering: pixelated;
	}
	figure {
		position: relative;
		margin: 0;
		display: grid;
		justify-items: center;
		gap: 0.4rem;
		animation: pop 420ms cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	figure:nth-child(2) {
		animation-delay: 550ms;
	}
	figure:nth-child(3) {
		animation-delay: 1100ms;
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(14px) scale(0.7);
		}
	}
	figcaption {
		font-size: 0.7rem;
		font-weight: 600;
		color: var(--text-2);
	}
	/* Points float up off what earned them. */
	.fly {
		position: absolute;
		z-index: 2;
		top: -4px;
		right: -6px;
		color: var(--gold);
		font-size: 1.05rem;
		text-shadow: 0 2px 4px #000;
		animation: fly 900ms 500ms ease-out both;
	}
	figure:nth-child(2) .fly {
		animation-delay: 1050ms;
	}
	figure:nth-child(3) .fly {
		animation-delay: 1600ms;
	}
	@keyframes fly {
		from {
			opacity: 0;
			transform: translateY(26px) scale(0.6);
		}
	}

	/* Zones: Hoenn wakes up cell by cell. */
	.hoenn {
		position: relative;
		width: min(100%, calc(var(--pic) * 28 / 15));
		aspect-ratio: var(--w) / var(--h);
		display: grid;
		grid-template-columns: repeat(var(--w), 1fr);
		grid-template-rows: repeat(var(--h), 1fr);
		overflow: hidden;
	}
	.hoenn img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		filter: saturate(0.6) brightness(0.65);
	}
	.hoenn:not(.pic-on) img {
		display: none;
	}
	.hoenn i {
		position: relative;
	}
	.hoenn i.z {
		outline: 1px solid rgb(255 255 255 / 0.2);
		outline-offset: -1px;
		background: rgb(255 255 255 / 0.12);
		animation: wake 520ms var(--d) ease-out both;
	}
	.hoenn i.z[data-side] {
		background: color-mix(in srgb, var(--accent) 66%, transparent);
	}
	@keyframes wake {
		0% {
			opacity: 0;
		}
		45% {
			opacity: 1;
			filter: brightness(2.2);
		}
	}
	.ten {
		position: absolute;
		translate: -50% -50%;
		font-size: 15px;
		padding: 2px 9px;
		animation: ten 700ms cubic-bezier(0.3, 1.7, 0.5, 1) both;
	}
	@keyframes ten {
		from {
			opacity: 0;
			transform: scale(3) rotate(-14deg);
		}
	}

	.trio {
		display: flex;
		align-items: end;
		gap: clamp(1rem, 4vw, 2.75rem);
	}
	.catch {
		position: relative;
		display: grid;
		place-items: end center;
		height: 110px;
	}
	.catch svg {
		position: absolute;
		right: -14px;
		bottom: 0;
	}
	.catch.alone svg {
		position: static;
	}
	.duel {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		height: 110px;
	}
	.duel > b:not(.fly) {
		color: var(--contested);
		font-family: var(--font-pixel);
		font-size: 1.3rem;
	}
	.walker {
		display: block;
		width: 48px;
		height: 96px;
		background-size: 900% 100%;
		background-repeat: no-repeat;
	}
	.flip {
		transform: scaleX(-1);
	}
	.badge {
		display: grid;
		place-items: center;
		height: 110px;
	}

	.count {
		display: flex;
		align-items: end;
		gap: 0.9rem;
	}
	.stack {
		display: grid;
		justify-items: center;
		gap: 4px;
	}
	.stack i {
		width: 38px;
		border-radius: 5px 5px 0 0;
		background: linear-gradient(var(--accent-tint), var(--accent));
		transition: height 500ms cubic-bezier(0.3, 1.4, 0.5, 1);
		animation: grow 900ms cubic-bezier(0.3, 1.2, 0.5, 1) both;
		transform-origin: bottom;
	}
	@keyframes grow {
		from {
			transform: scaleY(0);
		}
	}
	.stack b {
		color: var(--accent-tint);
	}
	.arrow {
		align-self: center;
		font-size: 1.6rem;
		color: var(--muted);
	}
	.tile {
		align-self: center;
		width: 112px;
		height: 104px;
		border-radius: 12px;
		display: grid;
		place-items: center;
		align-content: center;
		gap: 4px;
		background: color-mix(in srgb, var(--accent) 26%, var(--sunk));
		border: 2px solid var(--accent);
		animation: ten 600ms 700ms cubic-bezier(0.3, 1.5, 0.5, 1) both;
	}
	.tile small {
		font-size: 0.62rem;
		font-weight: 700;
	}

	/* Your colours: one town off the cartridge, washed over from the left by whoever holds it. */
	.town {
		position: relative;
		height: 100%;
		aspect-ratio: 3 / 2;
		overflow: hidden;
	}
	.town img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		image-rendering: pixelated;
		clip-path: inset(0 100% 0 0);
		transition: clip-path 900ms 350ms cubic-bezier(0.6, 0, 0.3, 1);
	}
	.town .show {
		clip-path: inset(0);
	}
	/* The player, on the screen's middle tile. */
	.town .walker {
		position: absolute;
		left: 46.67%;
		top: 40%;
		width: 6.67%;
		height: 20%;
	}
	.town .magma.show {
		animation: wash 1.1s 500ms cubic-bezier(0.6, 0, 0.3, 1) both;
	}
	@keyframes wash {
		from {
			clip-path: inset(0 100% 0 0);
		}
	}

	.fade {
		display: flex;
		align-items: end;
		gap: 12px;
		height: 160px;
	}
	.fade span {
		display: grid;
		justify-items: center;
		gap: 3px;
	}
	.fade i {
		width: 34px;
		border-radius: 5px 5px 0 0;
		background: color-mix(in srgb, var(--accent) calc(100% - var(--n) * 15%), var(--sunk));
		transform-origin: bottom;
		transition: height 450ms cubic-bezier(0.3, 1.6, 0.5, 1), background 300ms;
		animation: grow 500ms calc(var(--n) * 260ms) ease-out both;
	}
	.fade b,
	.fade small {
		font-size: 0.7rem;
	}
	.fade small {
		color: var(--muted);
	}
	.stomp b {
		color: var(--gold);
	}

	.big {
		gap: 1.25rem;
	}
	.in-l {
		animation: in-l 700ms cubic-bezier(0.2, 0.8, 0.3, 1) both;
	}
	.in-r {
		animation: in-r 700ms cubic-bezier(0.2, 0.8, 0.3, 1) both;
	}
	@keyframes in-l {
		from {
			transform: translateX(-140px);
		}
	}
	@keyframes in-r {
		from {
			transform: translateX(140px);
		}
	}
	.vs {
		animation: ten 500ms 700ms cubic-bezier(0.3, 1.7, 0.5, 1) both;
	}
	.late {
		animation-delay: 1500ms;
	}
	.ghost {
		position: relative;
		display: grid;
		justify-items: center;
		gap: 0.5rem;
	}
	.ghost .late {
		right: -34px;
	}
	.ghost .walker {
		opacity: 0.6;
		filter: grayscale(0.4) drop-shadow(0 0 6px #9fd8ff);
		animation: hover 2.2s ease-in-out infinite alternate;
	}
	@keyframes hover {
		to {
			transform: translateY(-9px);
			opacity: 0.85;
		}
	}
	.zzz {
		position: absolute;
		left: -34px;
		top: 6px;
		color: var(--text-2);
		font-family: var(--font-pixel);
		font-size: 0.8rem;
		animation: hover 1.4s ease-in-out infinite alternate;
	}
	.balls {
		display: flex;
		gap: 4px;
	}

	.close {
		width: 280px;
		display: grid;
		gap: 0.5rem;
	}
	.legends {
		display: flex;
		justify-content: space-between;
	}
	.race {
		position: relative;
		height: 14px;
		border-radius: 999px;
		background: var(--border);
		overflow: hidden;
	}
	.race i {
		position: absolute;
		inset: 0 auto 0 0;
		width: var(--to);
		background: linear-gradient(90deg, var(--accent), var(--accent-tint));
		animation: fill 1.4s 300ms cubic-bezier(0.3, 0.8, 0.3, 1) both;
	}
	.race [data-side='aqua'] {
		inset: 0 0 0 auto;
		background: linear-gradient(270deg, var(--accent), var(--accent-tint));
	}
	@keyframes fill {
		from {
			width: 0;
		}
	}
	.shares {
		margin: 0;
		display: flex;
		justify-content: space-between;
		font-size: 0.8rem;
		font-weight: 700;
	}

	@media (min-width: 1151px) and (min-height: 900px) {
		.pic {
			--z: 2;
		}
	}
	/* Phones: the screen on top, the hosts small at the bubble's shoulders. */
	@media (max-width: 767px) {
		.stage {
			--pic: clamp(150px, 23dvh, 200px);
			grid-template-columns: 1fr 1fr;
			gap: 0.5rem 1rem;
			padding: 0.6rem 0.6rem 0.3rem;
		}
		.screen {
			grid-row: 1;
			grid-column: 1 / -1;
		}
		.host {
			width: 80px;
			justify-self: center;
		}
		.pic {
			--z: 0.95;
		}
		.hoenn {
			width: min(100%, calc(var(--pic) * 28 / 15));
		}
		.beam {
			inset: 40% 0 0;
		}
		.talk {
			grid-template-columns: minmax(0, 1fr);
		}
		.pointer {
			left: 24%;
		}
		[data-host='reef'] .pointer {
			right: 24%;
		}
		.line {
			font-size: 1.08rem;
		}
		.say {
			min-height: 8.6rem;
		}
		.nav :is(.primary, a) {
			flex: 1;
			justify-content: center;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pic,
		.pic :global(*) {
			animation: none !important;
			transition: none !important;
		}
		.host {
			transition: none;
		}
	}
</style>
