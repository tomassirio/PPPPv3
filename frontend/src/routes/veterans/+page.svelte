<script lang="ts">
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { effects } from '#lib/calm.svelte.ts';
	import { ask } from '#lib/confirm.ts';
	import { live } from '#lib/live.svelte.ts';
	import { action, all, badgeCounts, boxCount, gameTitle, perBox, playTime, region, ribbons, statNames, steps, title } from '#lib/veterans.ts';
	import RibbonMark from '#lib/RibbonMark.svelte';

	// Veterans (the canvas's Kanto): a Game Boy green place, the old saves as cartridges, the old PC. What PPPPv1 and v2 left behind, for those who played them.
	// Desktop (>= 900px): zero-scroll PC box with merged top bar (save switcher + inline stats +
	// compact unlock pill) and full-height 5x4 PC + Specimen Showcase split. Mobile (< 900px):
	// natural scroll with smooth scrollIntoView on tap.
	let view = $state<brain.VeteransView | null>();
	let tab = $state(0);
	let box = $state<number | null>(null); // null: the first box with Pokémon in it
	let picked = $state<number | null>(null);
	let detailEl: HTMLElement | undefined = $state();
	let busy = $state(false);
	let error = $state('');

	// The newest read wins: an answer that comes late (a withdrawal's, say) never undoes a newer one.
	let seq = 0;
	const take = (n: number) => (v: brain.VeteransView) => {
		if (n === seq) view = v;
	};
	const load = () => {
		const n = ++seq;
		brain.veterans().then(take(n), () => n === seq && view === undefined && (view = null));
	};
	load();
	$effect(() => {
		if (live.veteransTick) untrack(load); // a milestone, or a reward landed
	});
	// A withdrawal on its way: read again every 5 s until it lands, should a live message be missed.
	const waiting = $derived(view?.sources.some((s) => all(s).some((m) => m.state === 'waiting')) ?? false);
	$effect(() => {
		if (!waiting) return;
		const t = setInterval(load, 5000);
		return () => clearInterval(t);
	});

	const src = $derived(view?.sources[tab]);
	const boxes = $derived(src ? Array.from({ length: boxCount(src) }, (_, i) => src.boxes[i] ?? []) : []);
	const at = $derived(box ?? Math.max(0, boxes.findIndex((b) => b.length > 0)));
	const shown = $derived(boxes[at] ?? []);
	// The first Pokémon of the party until one is picked: the panel never stands empty.
	const mon = $derived(src ? (all(src).find((m) => m.id === picked) ?? src.party.find((m) => !m.egg) ?? all(src)[0]) : undefined);
	const act = $derived(mon && src ? action(mon, src.mons.open) : null);
	const stepList = $derived(src && view ? steps(src, view.progress) : []);
	const monsStep = $derived(src ? stepList.find((s) => s.need === src.mons.need) : undefined);
	const activeStep = $derived(stepList.find((s) => !s.open) ?? monsStep ?? stepList[0]);
	const allUnlocked = $derived(stepList.length > 0 && stepList.every((s) => s.open));
	const count = $derived(src ? all(src).filter((m) => !m.egg).length : 0);
	const badgeSummary = $derived(src ? badgeCounts(src).map((b) => b.n).join('+') : '');
	const shortHours = $derived(src && src.minutes !== null ? `${Math.floor(src.minutes / 60)}h` : '');

	function show(i: number) {
		tab = i;
		box = null;
		picked = null;
		error = '';
	}
	function pickMon(id: number) {
		picked = id;
		if (matchMedia('(max-width: 899px)').matches) {
			detailEl?.scrollIntoView({
				behavior: effects.calm ? 'auto' : 'smooth',
				block: 'nearest'
			});
		}
	}
	const turn = (by: number) => (box = (at + by + boxes.length) % boxes.length);

	async function withdraw() {
		if (!mon || !act?.can) return;
		const ok = await ask({
			title: `Bring ${mon.name || mon.species} to Hoenn?`,
			body: 'It goes into the first free slot of your PC, with its ribbon, next time you stand free in the game.',
			ok: 'Withdraw'
		});
		if (!ok) return;
		busy = true;
		error = '';
		const n = ++seq;
		brain
			.withdrawVet(mon.id)
			.then(take(n), (e: Error) => (error = e.message))
			.finally(() => (busy = false));
	}
	const stateWord = { waiting: 'On its way', full: 'PC full', hoenn: 'In Hoenn' } as const;
</script>

<svelte:head><title>Veterans · PPPPv3</title></svelte:head>

<main class="vet-page" data-game={src?.game}>
	{#if view === undefined}
		<header class="framed poster-head vet-bar empty-bar">
			<h1 class="poster-title">Veterans</h1>
			<span class="muted">Loading your old saves…</span>
		</header>
	{:else if view === null}
		<header class="framed poster-head vet-bar empty-bar">
			<h1 class="poster-title">Veterans</h1>
			<span class="down">The Veterans page did not load.</span>
		</header>
	{:else if view && view.sources.length === 0}
		<header class="framed poster-head vet-bar empty-bar">
			<h1 class="poster-title">Veterans</h1>
		</header>
		<!-- No old saves: the shelf, empty. -->
		<section class="shelf" aria-label="Old saves">
			<i></i><i></i><i></i>
			<b>No old saves</b>
		</section>
	{:else if view && src}
		<!-- Merged compact top bar: Title + Save Switcher + Inline Save Stats + Unlock Status Pill -->
		<header class="framed poster-head vet-bar">
			<div class="bar-left">
				<h1 class="poster-title">Veterans</h1>
				<p class="save-stats" aria-label="Old save summary">{src.trainer}: {[badgeSummary && `${badgeSummary} badges`, `${src.caught} caught`, `${count} here`, shortHours].filter(Boolean).join(', ')}</p>
			</div>

			<div class="carts" role="tablist" aria-label="Old saves">
				{#each view.sources as s, i (s.id)}
					<button role="tab" class="cart" data-game={s.game} aria-selected={tab === i} aria-label={title(s)} onclick={() => show(i)}>
						<span><b>{gameTitle(s).replace(/^Pokémon\s+/, '')}</b><small>{s.trainer}</small></span>
					</button>
				{/each}
			</div>

			{#if activeStep}
				<div class="unlock-pill" class:open={allUnlocked} title={activeStep.line}>
					{#if allUnlocked}
						<span class="pill-check" aria-hidden="true">✓</span>
						<div class="pill-copy">
							<b>Unlocked</b>
							<small>{activeStep.line}</small>
						</div>
					{:else}
						<span class="pill-lock">{@render lock(false)}</span>
						<div class="pill-copy">
							<div class="pill-line">
								<b>{activeStep.how}</b>
								<span class="pill-sep" aria-hidden="true">·</span>
								<small>{activeStep.line}</small>
							</div>
							{#if activeStep.part !== null}
								<div class="mini-bar" role="img" aria-label={activeStep.line}>
									<i style:width="{activeStep.part * 100}%"></i>
								</div>
							{/if}
						</div>
					{/if}
				</div>
			{/if}
		</header>

		<!-- Main PC Split filling remaining viewport height -->
		<div class="body">
			<section class="framed edge pc" class:locked={!src.mons.open} aria-label="{src.trainer}'s PC">
				<div class="pc-head">
					<span class="label">{src.trainer.toUpperCase()}'S PC</span>
					<span class="pc-region muted">{src.source === 'v1' ? 'PPPPv1 · Kanto' : 'PPPPv2 · Johto'}</span>
					{#if !src.mons.open}<span class="lockchip">{@render lock(false)}LOCKED</span>{/if}
				</div>

				<div class="party">
					<span class="label party-lbl">PARTY</span>
					<div class="row">
						{#each Array(6) as _, i (i)}
							{#if src.party[i]}{@render tile(src.party[i])}{:else}<span class="slot empty"></span>{/if}
						{/each}
					</div>
				</div>

				<div class="boxnav">
					<button class="arrow" aria-label="Previous box" onclick={() => turn(-1)}>◀</button>
					<div class="boxname">
						<b class="label">BOX {at + 1}</b>
						<small>Box {at + 1} of {boxes.length} · <span class="num">{shown.length}/{perBox}</span></small>
					</div>
					<button class="arrow" aria-label="Next box" onclick={() => turn(1)}>▶</button>
				</div>

				<div class="grid">
					{#each Array(perBox) as _, i (i)}
						{#if shown[i]}{@render tile(shown[i])}{:else}<span class="slot empty"></span>{/if}
					{/each}
				</div>
			</section>

			<aside class="paper detail" bind:this={detailEl} aria-live="polite">
				{#if mon}
					<div class="portrait" class:shiny={mon.shiny}>
						<div class="portrait-grid" aria-hidden="true"></div>
						{#if mon.egg}
							{@render egg(80)}
						{:else}
							<img src={brain.dexSprite(mon.dex)} alt="" width="96" height="96" />
						{/if}
						{#if !mon.egg}
							<span class="lv-badge num">Lv {mon.level}</span>
						{/if}
						{#if !src.mons.open}
							<span class="corner" title="Locked">{@render lock(false)}</span>
						{/if}
					</div>

					<div class="mon-head">
						<div>
							<h2>
								{mon.egg ? 'Egg' : mon.name || mon.species}{#if mon.shiny}<span class="star" title="Shiny"> ★</span>{/if}
							</h2>
							<p class="muted sub">
								{mon.egg ? `${mon.species} egg` : mon.species}{mon.gender ? ` · ${mon.gender === 'm' ? '♂' : '♀'}` : ''}
							</p>
						</div>
						{#if mon.state}
							<span class="state-chip {mon.state}">{stateWord[mon.state]}</span>
						{:else if !mon.egg}
							<span class="origin-chip">{region(src)}</span>
						{/if}
					</div>

					{#if mon.egg}
						<p class="muted egg-note">Eggs stay behind in {region(src)}: only hatched Pokémon come over.</p>
					{:else}
						<div class="moves-wrap">
							<span class="label">MOVES</span>
							<ul class="moves">
								{#each mon.moves ?? [] as mv, i (i)}<li>{mv}</li>{/each}
							</ul>
						</div>

						<dl class="meta-row">
							<div><dt>Item</dt><dd>{mon.item || 'None'}</dd></div>
							<div><dt>Nature</dt><dd>{mon.nature}</dd></div>
							<div><dt>OT</dt><dd>{mon.ot}</dd></div>
						</dl>

						{#if mon.ribbon}
							<div class="ribbon">
								<RibbonMark source={src.source} size={46} />
								<div class="ribbon-copy">
									<p class="label">RIBBON</p>
									<b>{ribbons[src.source].name}</b>
									<p class="muted">“{ribbons[src.source].line}”</p>
								</div>
							</div>
						{/if}

						<div class="stats-wrap">
							<div class="stats" aria-label="IVs and EVs">
								{#each statNames as s, i (s)}
									<span>
										<i aria-hidden="true"><i style:height="{Math.min(100, (mon.ivs[i] / 31) * 100)}%"></i></i>
										<small>{s}</small>
										<b class="num">{mon.ivs[i]}</b>
										<small class="ev">{mon.evs[i]}</small>
									</span>
								{/each}
							</div>
							<p class="muted tiny">IVs above · EVs below</p>
						</div>
					{/if}

					<div class="detail-foot">
						{#if act?.can}
							<button class="primary go" disabled={busy} onclick={withdraw}>{act.label}</button>
						{:else if !src.mons.open && monsStep}
							<section class="unlock" aria-label="How to unlock">
								<div class="unlock-top">
									<span class="lockbadge">{@render lock(false)}LOCKED</span>
									<h4>{monsStep.how}</h4>
								</div>
								{#if monsStep.part !== null}
									<div class="bar big" role="img" aria-label={monsStep.line}><i style:width="{monsStep.part * 100}%"></i></div>
								{/if}
								<p class="line">{monsStep.line}</p>
							</section>
						{:else if act}
							<p class="state-badge">{act.label}</p>
						{/if}
						{#if error}<p class="down small">{error}</p>{/if}
					</div>
				{/if}
			</aside>
		</div>
	{/if}
</main>

{#snippet tile(m: brain.VetMon)}
	<button
		class="slot"
		class:on={mon?.id === m.id}
		class:gone={m.state === 'hoenn'}
		aria-label={m.egg ? 'Egg' : `${m.name || m.species}, level ${m.level}`}
		aria-pressed={mon?.id === m.id}
		onclick={() => pickMon(m.id)}
	>
		{#if m.egg}
			{@render egg(28)}
		{:else}
			<img src={brain.dexSprite(m.dex)} alt="" width="40" height="40" loading="lazy" />
		{/if}
		{#if m.state}<i class="dot {m.state}" title={stateWord[m.state]}></i>{/if}
		{#if m.shiny}<i class="sh" title="Shiny">★</i>{/if}
	</button>
{/snippet}

{#snippet egg(size: number)}
	<svg class="egg" width={size} height={size} viewBox="0 0 16 16" aria-hidden="true">
		<path d="M8 1C5 1 3 5.5 3 9.5 3 13 5.2 15 8 15s5-2 5-5.5C13 5.5 11 1 8 1z" fill="#f4eedb" stroke="#2a2a2a" stroke-width="0.8" />
		<path d="M6 4h2v2H6zM9.5 8h2v2h-2zM5 10h2v2H5z" fill="#5fae5a" />
	</svg>
{/snippet}

{#snippet lock(open: boolean)}
	<svg class="lock" viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
		<path d={open ? 'M5 7V5a3 3 0 0 1 5.8-1' : 'M5 7V5a3 3 0 0 1 6 0v2'} fill="none" stroke="currentColor" stroke-width="1.6" />
		<rect x="3" y="7" width="10" height="7.5" rx="1.5" fill="currentColor" />
	</svg>
{/snippet}

<style>
	/* Four Game Boy greens, darkest to lightest. */
	.vet-page {
		--g1: #122c1c;
		--g2: #2c5832;
		--g3: #6c963c;
		--g4: #aac45c;
		--g5: #e6f0b4;
		--g: var(--g3);
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
		max-width: 1440px;
		padding-bottom: 2rem;
	}

	@media (min-width: 900px) and (min-height: 501px) {
		.vet-page {
			height: calc(100dvh - 48px);
			overflow: hidden;
			padding: 1rem 1.5rem;
			gap: 0.75rem;
		}
	}

	/* The name, then each old save as its cartridge. */
	.vet-bar {
		flex: none;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.6rem 1.6rem;
		padding: 0 0 0.4rem;
	}
	.vet-page h1 {
		--title: clamp(2rem, min(11vw, 100cqw / 6.8), min(6.2rem, 13dvh));
	}
	.bar-left {
		flex: 1;
		min-width: 0;
		container-type: inline-size;
	}
	.save-stats {
		width: fit-content;
		margin: 0;
		padding: 0.45rem 0.75rem;
		rotate: -4deg;
		transform-origin: left center;
		background: var(--black);
		color: var(--cream);
		font-weight: 800;
		font-size: 0.88rem;
	}
	.carts {
		display: flex;
		gap: 1.1rem;
		padding: 6px;
	}
	.cart {
		--c: #c8262b;
		width: 7.4rem;
		height: 8rem;
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: 0.45rem;
		padding: 0.6rem;
		rotate: -4deg;
		border: 4px solid var(--black);
		border-radius: 0;
		background: #6d7680;
		text-align: left;
	}
	.cart:nth-child(even) {
		rotate: 3deg;
	}
	.cart[data-game='gold'] {
		--c: #d9a63a;
	}
	.cart[data-game='silver'] {
		--c: #aeb9c2;
	}
	.cart[data-game='crystal'] {
		--c: #5cc6e6;
	}
	.cart::before {
		content: '';
		height: 9px;
		background: repeating-linear-gradient(90deg, rgb(20 9 15 / 0.45) 0 5px, transparent 5px 10px);
	}
	.cart span {
		flex: 1;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		padding: 0.45rem;
		background: var(--c);
		color: var(--black);
	}
	.cart[data-game='red'] span {
		color: var(--cream);
	}
	.cart b {
		font: 400 1.2rem/1 var(--poster);
		letter-spacing: -0.03em;
	}
	.cart:hover:not(:disabled) {
		background: #8b949e;
	}
	.cart[aria-selected='true'] {
		background: #d9d6cf;
		outline: 4px solid var(--cream);
	}

	/* Compact Unlock Status Pill */
	.unlock-pill {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		padding: 0.38rem 0.75rem;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		max-width: 100%;
	}
	.unlock-pill.open {
		border-color: color-mix(in srgb, var(--ok) 50%, transparent);
		background: color-mix(in srgb, var(--ok) 10%, var(--sunk));
	}
	.pill-lock {
		display: grid;
		place-items: center;
		color: var(--muted);
		flex: none;
	}
	.pill-check {
		display: grid;
		place-items: center;
		width: 20px;
		height: 20px;
		border-radius: 50%;
		background: var(--ok);
		color: #071909;
		font-size: 0.75rem;
		font-weight: 900;
		flex: none;
	}
	.pill-copy {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		min-width: 0;
	}
	.pill-line {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0.3rem;
		font-size: 0.78rem;
		line-height: 1.2;
	}
	.pill-copy b {
		color: var(--text);
		font-size: 0.78rem;
	}
	.unlock-pill.open .pill-copy b {
		color: var(--ok);
	}
	.pill-sep {
		color: var(--border-strong);
	}
	.pill-copy small {
		color: var(--muted);
		font-size: 0.74rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		max-width: 24ch;
	}
	.mini-bar {
		height: 4px;
		width: 100%;
		border-radius: 999px;
		background: var(--raised);
		overflow: hidden;
	}
	.mini-bar i {
		display: block;
		height: 100%;
		border-radius: 999px;
		background: linear-gradient(90deg, color-mix(in srgb, var(--g) 70%, #000), var(--g));
	}

	/* Main PC Split */
	.body {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1.15fr) minmax(0, 0.85fr);
		gap: 1rem;
	}
	@media (max-width: 899px) {
		.body {
			grid-template-columns: 1fr;
		}
	}

	/* Left: Framed PC Box */
	.pc {
		height: 100%;
		min-height: 0;
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		gap: 0.55rem;
		padding: 0.7rem;
		border: 2px solid color-mix(in srgb, var(--g) 55%, var(--border));
		background: var(--sunk);
		box-shadow: 0 10px 30px -18px color-mix(in srgb, var(--g) 60%, transparent);
		overflow: hidden;
	}
	.pc-head {
		flex: none;
		display: flex;
		align-items: center;
		gap: 0.6rem;
		margin: -0.7rem -0.7rem 0;
		padding: 0.42rem 0.85rem;
		background: color-mix(in srgb, var(--g) 20%, var(--raised));
		border-bottom: 1px solid color-mix(in srgb, var(--g) 28%, var(--border));
	}
	.pc-head .label {
		color: var(--text);
	}
	.pc-region {
		font-size: 0.74rem;
	}
	.lockchip {
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
		font-family: var(--font-label);
		font-size: 0.66rem;
		color: var(--text-2);
	}

	.party {
		flex: none;
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.35rem 0.5rem;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.party-lbl {
		font-size: 0.66rem;
	}
	.party .row {
		flex: 1;
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: 0.35rem;
	}

	.boxnav {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
	}
	.arrow {
		min-width: 40px;
		min-height: 34px;
		color: var(--g);
	}
	.boxname {
		display: flex;
		align-items: baseline;
		justify-content: center;
		gap: 0.6rem;
		flex: 1;
		padding: 0.32rem 0.6rem;
		background: color-mix(in srgb, var(--g) 16%, var(--panel));
		border: 1px solid color-mix(in srgb, var(--g) 35%, transparent);
	}
	.boxname b {
		color: var(--text);
		font-size: 0.8rem;
	}
	.boxname small {
		font-size: 0.74rem;
		color: var(--muted);
	}

	.grid {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		grid-template-rows: repeat(4, minmax(0, 1fr));
		gap: 0.35rem;
		padding: 0.45rem;
		background:
			repeating-linear-gradient(0deg, transparent 0 15px, color-mix(in srgb, var(--g) 7%, transparent) 15px 16px),
			repeating-linear-gradient(90deg, transparent 0 15px, color-mix(in srgb, var(--g) 7%, transparent) 15px 16px),
			color-mix(in srgb, var(--g) 6%, var(--panel));
		border: 1px solid var(--border);
	}
	.slot {
		position: relative;
		display: grid;
		place-items: center;
		min-height: 0;
		min-width: 0;
		padding: 0;
		background: rgb(0 0 0 / 0.2);
		border: 1px solid transparent;
		transition: background 120ms ease, border-color 120ms ease, transform 120ms ease;
	}
	@media (min-width: 900px) and (min-height: 501px) {
		.party .slot {
			height: 50px;
		}
		.grid .slot {
			height: 100%;
			width: 100%;
		}
	}
	@media (max-width: 899px), (max-height: 500px) and (max-width: 960px) {
		.pc {
			height: auto;
		}
		.grid {
			grid-template-rows: none;
		}
		.slot {
			aspect-ratio: 1;
		}
	}
	.slot.empty {
		border: 1px dashed color-mix(in srgb, var(--border) 80%, transparent);
		background: rgb(255 255 255 / 0.02);
	}
	button.slot:hover:not(:disabled) {
		background: color-mix(in srgb, var(--g) 16%, transparent);
		border-color: color-mix(in srgb, var(--g) 45%, transparent);
		transform: scale(1.03);
	}
	button.slot.on {
		background: color-mix(in srgb, var(--g) 24%, transparent);
		border-color: var(--g);
		box-shadow: 0 0 12px -4px color-mix(in srgb, var(--g) 75%, transparent);
	}
	.slot img {
		max-width: 76%;
		max-height: 82%;
		width: auto;
		height: auto;
		object-fit: contain;
		image-rendering: pixelated;
	}
	.slot.gone img {
		opacity: 0.35;
	}
	.locked .slot img,
	.locked .slot :global(.egg) {
		filter: grayscale(0.7) brightness(0.72);
	}
	.dot {
		position: absolute;
		right: 4px;
		bottom: 4px;
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--gold);
	}
	.dot.hoenn {
		background: var(--ok);
	}
	.dot.full {
		background: var(--alert);
	}
	.sh {
		position: absolute;
		left: 4px;
		top: 2px;
		font-style: normal;
		font-size: 0.7rem;
		color: var(--gold);
	}

	/* Right: Full-height Nostalgic Specimen Showcase */
	.detail {
		height: 100%;
		min-height: 0;
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		gap: 0.65rem;
		padding: 0.9rem;
		background: var(--raised);
		border: 1px solid color-mix(in srgb, var(--g) 30%, var(--border));
		overflow-y: auto;
		scrollbar-width: thin;
		scrollbar-color: var(--border-strong) transparent;
		scroll-margin-top: 4.5rem;
	}
	@media (max-width: 899px) {
		.detail {
			height: auto;
			overflow-y: visible;
		}
	}
	.portrait {
		position: relative;
		flex: none;
		display: grid;
		place-items: center;
		height: 118px;
		border: 1px solid color-mix(in srgb, var(--g) 25%, var(--border));
		background:
			radial-gradient(circle at 50% 56%, color-mix(in srgb, var(--g) 32%, transparent), transparent 64%),
			var(--sunk);
		overflow: hidden;
	}
	.portrait.shiny {
		border-color: color-mix(in srgb, var(--gold) 45%, var(--border));
		background:
			radial-gradient(circle at 50% 56%, color-mix(in srgb, var(--gold) 38%, transparent), transparent 64%),
			var(--sunk);
	}
	.portrait-grid {
		position: absolute;
		inset: 0;
		background:
			repeating-linear-gradient(0deg, transparent 0 11px, rgb(255 255 255 / 0.02) 11px 12px);
		pointer-events: none;
	}
	.portrait img {
		position: relative;
		image-rendering: pixelated;
		filter: drop-shadow(0 6px 10px rgb(0 0 0 / 0.5));
	}
	.lv-badge {
		position: absolute;
		left: 8px;
		bottom: 8px;
		padding: 0.14rem 0.5rem;
		border-radius: 999px;
		background: color-mix(in srgb, var(--panel) 88%, transparent);
		border: 1px solid color-mix(in srgb, var(--g) 40%, var(--border));
		color: color-mix(in srgb, var(--g) 55%, #fff);
		font-size: 0.74rem;
	}
	.corner {
		position: absolute;
		top: 8px;
		right: 8px;
		color: var(--muted);
	}

	.mon-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 0.5rem;
	}
	.mon-head h2 {
		margin: 0;
		font-size: 1.15rem;
		line-height: 1.15;
	}
	.sub {
		margin: 0.15rem 0 0;
		font-size: 0.82rem;
	}
	.star {
		color: var(--gold);
	}
	.state-chip,
	.origin-chip {
		flex: none;
		padding: 0.18rem 0.55rem;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		background: var(--sunk);
		border: 1px solid var(--border);
		color: var(--text-2);
	}
	.state-chip.hoenn {
		color: var(--ok);
		border-color: color-mix(in srgb, var(--ok) 45%, transparent);
	}
	.state-chip.waiting {
		color: var(--gold);
		border-color: color-mix(in srgb, var(--gold) 45%, transparent);
	}
	.state-chip.full {
		color: var(--alert);
		border-color: color-mix(in srgb, var(--alert) 45%, transparent);
	}
	.egg-note {
		font-size: 0.85rem;
		margin: 0;
	}

	.moves-wrap {
		display: flex;
		flex-direction: column;
		gap: 0.3rem;
	}
	.moves-wrap .label {
		font-size: 0.64rem;
	}
	.moves {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.3rem;
	}
	.moves li {
		padding: 0.25rem 0.5rem;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.78rem;
		font-weight: 600;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.meta-row {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.35rem;
		margin: 0;
	}
	.meta-row div {
		padding: 0.35rem 0.5rem;
		background: var(--sunk);
		border: 1px solid var(--border);
		min-width: 0;
	}
	.meta-row dt {
		font-family: var(--font-label);
		font-size: 0.6rem;
		text-transform: uppercase;
		color: var(--muted);
	}
	.meta-row dd {
		margin: 0.1rem 0 0;
		font-size: 0.8rem;
		font-weight: 600;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.ribbon {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		padding: 0.5rem 0.7rem;
		background: linear-gradient(100deg, color-mix(in srgb, var(--g) 15%, var(--sunk)), var(--sunk));
		border: 1px solid color-mix(in srgb, var(--g) 32%, var(--border));
	}
	.ribbon-copy {
		min-width: 0;
	}
	.ribbon p {
		margin: 0;
	}
	.ribbon .label {
		font-size: 0.6rem;
	}
	.ribbon b {
		display: block;
		font-size: 0.9rem;
	}
	.ribbon .muted {
		font-size: 0.76rem;
		font-style: italic;
	}

	.stats-wrap {
		display: flex;
		flex-direction: column;
		gap: 0.2rem;
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(6, 1fr);
		gap: 0.25rem;
		text-align: center;
	}
	.stats span {
		display: grid;
		padding: 0.22rem 0;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.stats small {
		font-size: 0.6rem;
		color: var(--muted);
	}
	.stats b {
		font-size: 0.82rem;
	}
	.stats .ev {
		font-size: 0.64rem;
	}
	.tiny {
		margin: 0;
		font-size: 0.68rem;
		text-align: right;
	}

	/* Detail Footer */
	.detail-foot {
		margin-top: auto;
		padding-top: 0.2rem;
	}
	.go {
		width: 100%;
	}
	.unlock {
		padding: 0.65rem 0.8rem;
		background: var(--sunk);
		border: 1px solid var(--border);
		border-left: 3px solid var(--g);
	}
	.unlock-top {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.45rem;
	}
	.lockbadge {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		padding: 0.14rem 0.45rem;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.62rem;
		color: var(--text-2);
		background: var(--raised);
		border: 1px solid var(--border-strong);
	}
	.unlock h4 {
		margin: 0;
		font-size: 0.88rem;
	}
	.bar.big {
		height: 7px;
		margin: 0.45rem 0 0.3rem;
		border-radius: 999px;
		background: var(--raised);
		overflow: hidden;
	}
	.bar.big i {
		display: block;
		height: 100%;
		border-radius: 999px;
		background: linear-gradient(90deg, color-mix(in srgb, var(--g) 70%, #000), var(--g));
	}
	.line {
		margin: 0;
		font-size: 0.78rem;
		color: var(--text-2);
	}
	.state-badge {
		margin: 0;
		padding: 0.5rem;
		text-align: center;
		font-weight: 600;
		font-size: 0.85rem;
		color: var(--text-2);
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.small {
		margin: 0.35rem 0 0;
		font-size: 0.78rem;
	}

	/* The old PC: dark on its own green, whatever the theme. */
	.vet-page .pc {
		--text: var(--g1);
		--text-2: var(--g1);
		--muted: var(--g2);
		--border: var(--g3);
		padding: 1rem;
		background: var(--g4);
		color: var(--g1);
		border: 6px solid var(--g1);
		box-shadow: inset 0 0 0 4px var(--g5), inset 0 0 0 8px var(--g2);
	}
	.pc-head {
		margin: 0;
		padding: 0.2rem 0.4rem;
		background: none;
		border: 0;
	}
	.party,
	.boxname,
	.grid {
		padding: 0;
		background: none;
		border: 0;
	}
	.boxname b {
		font: 400 1.3rem/1 var(--font-label);
	}
	.arrow {
		min-width: 46px;
		min-height: 44px;
		border: 0;
		border-radius: 0;
		background: var(--g1);
		color: var(--g5);
	}
	.arrow:hover:not(:disabled) {
		background: var(--g2);
	}
	.slot,
	.slot.empty {
		border: 2px solid var(--g3);
		border-radius: 0;
		background: transparent;
	}
	button.slot:hover:not(:disabled) {
		background: var(--g5);
		border-color: var(--g2);
	}
	button.slot.on {
		background: var(--g5);
		border: 4px solid var(--g1);
		box-shadow: none;
	}
	/* The box is a Game Boy's; the one you hold is in colour. */
	.slot img,
	.locked .slot img,
	.locked .slot :global(.egg) {
		filter: grayscale(1) sepia(1) hue-rotate(40deg) saturate(2.2) brightness(0.85);
	}
	.slot img {
		max-width: none;
		height: 80%;
	}
	.sh {
		color: var(--g1);
	}

	/* The one you picked: a cream slip. */
	.vet-page .detail {
		padding: 1rem 1.3rem;
		gap: 0.5rem;
		border: 0;
		background: var(--cream);
		color: var(--black);
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	.portrait {
		height: clamp(96px, 16dvh, 152px);
		border: 5px solid var(--g1);
		background: var(--g4);
	}
	.portrait.shiny {
		border-color: var(--g1);
		background: radial-gradient(circle, #ffd24a, var(--g4) 70%);
	}
	.portrait img {
		width: auto;
		height: 88%;
	}
	.lv-badge {
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
	}
	.corner {
		color: var(--g1);
	}
	.mon-head h2 {
		font: 400 1.9rem/1.05 var(--poster);
	}
	.star {
		color: #8a6200;
	}
	.moves li {
		padding: 0.55rem 0.9rem;
		border: 0;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	.state-chip,
	.origin-chip {
		border: 0;
		border-radius: 0;
		background: var(--black);
		color: var(--cream);
	}
	.state-chip.hoenn {
		color: #9be7ae;
	}
	.state-chip.waiting {
		color: #ffd24a;
	}
	.state-chip.full {
		color: #ff957a;
	}
	.stats span {
		padding: 0;
		border: 0;
		background: none;
	}
	.stats i {
		display: flex;
		align-items: flex-end;
		height: clamp(24px, 5.5dvh, 52px);
		background: var(--sunk);
	}
	.stats i i {
		width: 100%;
		background: var(--g2);
	}
	.stats b {
		font: 400 1.05rem/1.1 var(--poster);
	}
	.go {
		min-height: 50px;
		padding: 0 1.5rem;
		justify-content: flex-start;
		border: 0;
		border-radius: 0;
		background: #e8492a;
		color: var(--black);
		font: 400 1.5rem/1 var(--poster);
		clip-path: polygon(1% 0, 99% 5px, 100% calc(100% - 5px), 0 100%);
	}
	.unlock-pill,
	.unlock {
		border: 0;
		background: var(--black);
		color: var(--cream);
	}
	.unlock .line,
	.unlock-pill :is(b, small),
	.unlock-pill.open .pill-copy b {
		color: var(--cream);
	}
	.unlock h4 {
		font: 400 1.25rem/1.1 var(--poster);
	}
	:is(.mini-bar, .bar.big) {
		background: #4a3d45;
		border-radius: 0;
	}
	:is(.mini-bar, .bar.big) i {
		border-radius: 0;
		background: #ffd24a;
	}
	@media (max-width: 899px) {
		.bar-left {
			flex-basis: 100%;
		}
		.cart {
			width: 5.6rem;
			height: 6rem;
			padding: 0.4rem;
		}
		.cart b {
			font-size: 0.95rem;
		}
	}
	.shelf {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 8.5rem));
		justify-content: center;
		align-content: center;
		gap: clamp(10px, 2.5vw, 28px);
		min-height: 50dvh;
		padding: 1.2rem;
		text-align: center;
	}
	.shelf i {
		aspect-ratio: 0.92;
		border: 4px dashed var(--cream);
		opacity: 0.55;
		clip-path: polygon(8% 0, 92% 0, 100% 9%, 100% 100%, 0 100%, 0 9%);
		rotate: -3deg;
	}
	.shelf i:nth-child(2) {
		rotate: 2deg;
	}
	.shelf b {
		grid-column: 1 / -1;
		justify-self: center;
		padding: 0.4rem 1rem 0.55rem;
		background: var(--black);
		color: var(--cream);
		font: 400 1.15rem/1.2 var(--poster);
		rotate: -2deg;
	}
	/* Landscape phone: compact header strip so the Game Boy PC & card fill the first screen. */
	@media (max-height: 500px) and (max-width: 960px) {
		.vet-page {
			gap: 0.45rem;
			padding-bottom: 1rem;
		}
		.vet-bar {
			flex-wrap: nowrap;
			align-items: center;
			gap: 0.4rem 0.9rem;
			padding: 0;
		}
		.bar-left {
			flex-basis: auto;
			display: flex;
			align-items: center;
			gap: 0.65rem;
		}
		.vet-page h1 {
			--title: 1.45rem;
			margin: 0.1rem 0;
		}
		.save-stats {
			padding: 0.2rem 0.5rem;
			font-size: 0.72rem;
			rotate: -2deg;
		}
		.carts {
			gap: 0.5rem;
			padding: 2px;
		}
		.cart {
			width: auto;
			height: auto;
			flex-direction: row;
			align-items: center;
			padding: 0.25rem 0.45rem;
			border-width: 2px;
			rotate: -2deg;
		}
		.cart::before {
			display: none;
		}
		.cart span {
			flex-direction: row;
			align-items: baseline;
			gap: 0.35rem;
			padding: 0.2rem 0.4rem;
		}
		.cart b {
			font-size: 0.85rem;
		}
		.unlock-pill {
			padding: 0.25rem 0.5rem;
		}
		.body {
			grid-template-columns: minmax(0, 1.15fr) minmax(0, 0.85fr);
			gap: 0.65rem;
		}
	}
</style>
