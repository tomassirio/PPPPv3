<script lang="ts">
	import { untrack } from 'svelte';
	import * as brain from '#lib/api.ts';
	import { ask } from '#lib/confirm.ts';
	import { live } from '#lib/live.svelte.ts';
	import { action, all, badgeCounts, boxCount, gameTitle, perBox, playTime, region, ribbons, statNames, steps, title } from '#lib/veterans.ts';
	import RibbonMark from '#lib/RibbonMark.svelte';

	// Veterans (the canvas's Johto box): what PPPPv1 and v2 left behind, for those who played them. A
	// tab per old save (AAAA's Red for v1's players; a v2 veteran's own Gold, Silver or Crystal): the
	// old trainer card, the steps that unlock its rewards with your progress, its PC a box at a time
	// (locked ones show dimmed, a tease), and the chosen Pokémon as it will arrive, with Withdraw.
	let view = $state<brain.VeteransView | null>();
	let tab = $state(0);
	let box = $state<number | null>(null); // null: the first box with Pokémon in it
	let picked = $state<number | null>(null);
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
	// A withdrawal on its way: read again every 5 s until it lands, should a live message be missed
	// (the socket reconnecting, the tab asleep).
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
	const count = $derived(src ? all(src).filter((m) => !m.egg).length : 0);

	function show(i: number) {
		tab = i;
		box = null;
		picked = null;
		error = '';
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

<main>
	<header class="top">
		<div>
			<p class="label">VETERANS</p>
			<h1>From the old games</h1>
		</div>
		<p class="muted lede">What you left in PPPPv1 and PPPPv2, opened by what you do in v3.</p>
	</header>

	{#if view === null}
		<p class="down">The Veterans page did not load.</p>
	{:else if view && view.sources.length === 0}
		<p class="muted">Nothing from the old games waits for you here.</p>
	{:else if view && src}
		{#if view.sources.length > 1}
			<div class="seg tabs" role="tablist" aria-label="Old saves">
				{#each view.sources as s, i (s.id)}
					<button role="tab" aria-selected={tab === i} onclick={() => show(i)}>{title(s)}</button>
				{/each}
			</div>
		{/if}

		<div class="sheet" data-game={src.game}>
			<section class="tcard" aria-label="The old trainer card">
				<div class="who">
					<p class="label">{src.source === 'v1' ? 'PPPPV1 · THE SHARED RED' : 'PPPPV2 · YOUR SAVE'}</p>
					<h2 class="tname">{src.trainer}</h2>
					<p class="game">{gameTitle(src)} <span class="muted">· {region(src)}</span></p>
				</div>
				<dl class="facts">
					{#each badgeCounts(src) as b (b.label)}
						<div>
							<dt>{b.label}</dt>
							<dd><b class="num">{b.n}</b><small>/{b.of}</small></dd>
							<span class="pips" aria-hidden="true">{#each Array(b.of) as _, i (i)}<i class:on={i < b.n}></i>{/each}</span>
						</div>
					{/each}
					<div><dt>Pokédex</dt><dd><b class="num">{src.caught}</b><small>&nbsp;caught · {src.seen} seen</small></dd></div>
					<div><dt>Pokémon</dt><dd><b class="num">{count}</b><small>&nbsp;in party and PC</small></dd></div>
					{#if src.minutes !== null}<div><dt>Play time</dt><dd><b class="num">{playTime(src.minutes)}</b></dd></div>{/if}
				</dl>
			</section>

			<ol class="steps" aria-label="What unlocks the rewards">
				{#each stepList as st, i (st.need)}
					<li class="step" class:open={st.open}>
						<span class="mark">{@render lock(st.open)}</span>
						<div class="step-body">
							<p class="label">STEP {i + 1} · {st.open ? 'UNLOCKED' : 'LOCKED'}</p>
							<h3>{st.how}</h3>
							{#if st.part !== null}<div class="bar" role="img" aria-label={st.line}><i style:width="{st.part * 100}%"></i></div>{/if}
							<p class="line">{st.line}</p>
							<ul class="rewards" aria-label="Rewards">
								{#each st.rewards as r (r)}<li>{r}</li>{/each}
							</ul>
						</div>
					</li>
				{/each}
			</ol>

			<div class="body">
				<section class="pc" class:locked={!src.mons.open} aria-label="{src.trainer}'s PC">
					<div class="pc-head">
						<span class="label">{src.trainer.toUpperCase()}'S PC</span>
						{#if !src.mons.open}<span class="lockchip">{@render lock(false)}LOCKED</span>{/if}
					</div>
					<div class="party">
						<span class="label">PARTY</span>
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
							<small>Box {at + 1} of {boxes.length} · {shown.length}/{perBox}</small>
						</div>
						<button class="arrow" aria-label="Next box" onclick={() => turn(1)}>▶</button>
					</div>
					<div class="grid">
						{#each Array(perBox) as _, i (i)}
							{#if shown[i]}{@render tile(shown[i])}{:else}<span class="slot empty"></span>{/if}
						{/each}
					</div>
				</section>

				<aside class="detail" aria-live="polite">
					{#if mon}
						<div class="portrait" class:shiny={mon.shiny}>
							{#if mon.egg}{@render egg(80)}{:else}<img src={brain.dexSprite(mon.dex)} alt="" width="96" height="96" />{/if}
							{#if !src.mons.open}<span class="corner">{@render lock(false)}</span>{/if}
						</div>
						<h3>{mon.egg ? 'Egg' : mon.name || mon.species}{#if mon.shiny}<span class="star" title="Shiny"> ★</span>{/if}</h3>
						<p class="muted sub">
							{mon.egg ? `${mon.species} egg` : mon.species}{mon.gender ? ` · ${mon.gender === 'm' ? '♂' : '♀'}` : ''}{#if mon.state}{' · '}<span class="st {mon.state}">{stateWord[mon.state]}</span>{/if}
						</p>
						{#if mon.egg}
							<p class="muted">Eggs stay behind in {region(src)}: only hatched Pokémon come over.</p>
						{:else}
							<p class="arrive">In {region(src)} <b>Lv {mon.level}</b> <span aria-hidden="true">→</span> arrives <b>Lv {mon.level}</b></p>
							<dl class="info">
								<dt>Moves</dt>
								<dd><ul class="moves">{#each mon.moves ?? [] as mv, i (i)}<li>{mv}</li>{/each}</ul></dd>
								<dt>Item</dt><dd>{mon.item || 'None'}</dd>
								<dt>Nature</dt><dd>{mon.nature}</dd>
								<dt>OT</dt><dd>{mon.ot}</dd>
							</dl>
							{#if mon.ribbon}
								<div class="ribbon">
									<RibbonMark source={src.source} size={64} />
									<div>
										<p class="label">RIBBON</p>
										<b>{ribbons[src.source].name}</b>
										<p class="muted">“{ribbons[src.source].line}”</p>
									</div>
								</div>
							{/if}
							<div class="stats" aria-label="IVs and EVs">
								{#each statNames as s, i (s)}<span><small>{s}</small><b class="num">{mon.ivs[i]}</b><small class="ev">{mon.evs[i]}</small></span>{/each}
							</div>
							<p class="muted tiny">IVs, with EVs below.</p>
						{/if}
						{#if act?.can}
							<button class="primary go" disabled={busy} onclick={withdraw}>{act.label}</button>
						{:else if !src.mons.open && monsStep}
							<section class="unlock" aria-label="How to unlock">
								<div class="unlock-head">
									<span class="lockbadge">{@render lock(false)}LOCKED</span>
									<span class="label">TO BRING {mon.egg ? 'THEM' : (mon.name || mon.species).toUpperCase()} OVER</span>
								</div>
								<h4>{monsStep.how}</h4>
								{#if monsStep.part !== null}<div class="bar big" role="img" aria-label={monsStep.line}><i style:width="{monsStep.part * 100}%"></i></div>{/if}
								<p class="line">{monsStep.line}</p>
								<p class="label get">YOU'LL GET</p>
								<ul class="rewards">
									{#each monsStep.rewards as r (r)}<li>{r}</li>{/each}
								</ul>
							</section>
						{:else if act}
							<p class="state-badge">{act.label}</p>
						{/if}
						{#if error}<p class="down small">{error}</p>{/if}
					{/if}
				</aside>
			</div>
		</div>
	{/if}
</main>

{#snippet tile(m: brain.VetMon)}
	<button class="slot" class:on={mon?.id === m.id} class:gone={m.state === 'hoenn'} aria-label={m.egg ? 'Egg' : `${m.name || m.species}, level ${m.level}`} aria-pressed={mon?.id === m.id} onclick={() => (picked = m.id)}>
		{#if m.egg}{@render egg(30)}{:else}<img src={brain.dexSprite(m.dex)} alt="" width="40" height="40" loading="lazy" />{/if}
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
	main {
		padding-bottom: 2rem;
	}
	.top {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		justify-content: space-between;
		gap: 0.5rem 1.5rem;
		margin-bottom: 1rem;
	}
	.top p {
		margin: 0 0 0.3rem;
	}
	.lede {
		max-width: 28rem;
	}
	.tabs {
		margin-bottom: 1rem;
		max-width: 100%;
		overflow-x: auto;
	}
	/* Each game its colour: Red's red, Gold's gold, Silver's silver, Crystal's ice blue. */
	.sheet {
		--g: #e05a4e;
	}
	.sheet[data-game='gold'] {
		--g: #d9a63a;
	}
	.sheet[data-game='silver'] {
		--g: #aeb9c2;
	}
	.sheet[data-game='crystal'] {
		--g: #5cc6e6;
	}

	/* The old trainer card. */
	.tcard {
		display: grid;
		grid-template-columns: minmax(12rem, auto) 1fr;
		gap: 1rem 2rem;
		align-items: center;
		padding: 1.1rem 1.25rem;
		border-radius: 14px;
		border: 1px solid color-mix(in srgb, var(--g) 40%, var(--border));
		background:
			linear-gradient(100deg, color-mix(in srgb, var(--g) 16%, transparent), transparent 55%),
			repeating-linear-gradient(-45deg, transparent 0 10px, rgb(255 255 255 / 0.015) 10px 20px),
			var(--panel);
		box-shadow: inset 4px 0 0 var(--g);
	}
	.who p {
		margin: 0;
	}
	.tname {
		margin: 0.2rem 0;
		font-family: var(--font-pixel);
		font-size: 1.9rem;
		font-weight: 400;
		letter-spacing: 0.02em;
		color: color-mix(in srgb, var(--g) 55%, #fff);
	}
	.game {
		font-weight: 600;
	}
	.facts {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem 1.75rem;
		margin: 0;
	}
	.facts dt {
		font-family: var(--font-label);
		font-size: 0.68rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.facts dd {
		margin: 0.15rem 0 0;
		font-size: 1.15rem;
	}
	.facts small {
		font-size: 0.78rem;
		color: var(--muted);
	}
	.pips {
		display: flex;
		gap: 3px;
		margin-top: 4px;
	}
	.pips i {
		width: 8px;
		height: 8px;
		border-radius: 2px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.pips i.on {
		background: var(--g);
		border-color: transparent;
	}
	@media (max-width: 640px) {
		.tcard {
			grid-template-columns: 1fr;
		}
	}

	/* The steps. */
	.steps {
		list-style: none;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(17rem, 1fr));
		gap: 0.75rem;
		margin: 0.9rem 0 0;
		padding: 0;
	}
	.step {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 0.9rem;
		padding: 1.1rem 1.2rem;
		border-radius: 12px;
		background: var(--raised);
		border: 1px solid var(--border);
	}
	.step.open {
		border-color: color-mix(in srgb, var(--ok) 50%, transparent);
		background: color-mix(in srgb, var(--ok) 7%, var(--raised));
	}
	.mark {
		display: grid;
		place-items: center;
		width: 42px;
		height: 42px;
		border-radius: 50%;
		color: var(--muted);
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.open .mark {
		color: var(--ok);
		border-color: color-mix(in srgb, var(--ok) 50%, transparent);
	}
	.mark :global(.lock) {
		width: 20px;
		height: 20px;
	}
	.step-body p,
	.step-body h3 {
		margin: 0;
	}
	.step .label {
		font-size: 0.7rem;
	}
	.open .label {
		color: var(--ok);
	}
	.step h3 {
		margin-top: 0.25rem;
		font-size: 1.12rem;
	}
	.bar {
		height: 8px;
		margin: 0.65rem 0 0.35rem;
		border-radius: 4px;
		background: var(--sunk);
		overflow: hidden;
	}
	.bar i {
		display: block;
		height: 100%;
		border-radius: 3px;
		background: linear-gradient(90deg, color-mix(in srgb, var(--g) 70%, #000), var(--g));
	}
	.open .bar i {
		background: var(--ok);
	}
	.line {
		font-size: 0.9rem;
		font-weight: 600;
		color: var(--text);
	}
	.rewards {
		list-style: none;
		margin: 0.55rem 0 0;
		padding: 0.5rem 0 0;
		border-top: 1px dashed var(--border);
		display: grid;
		gap: 0.2rem;
		font-size: 0.82rem;
	}
	.rewards li::before {
		content: '◆ ';
		color: var(--g);
	}

	.body {
		display: grid;
		grid-template-columns: minmax(0, 36rem) minmax(17rem, 1fr);
		gap: 1rem;
		align-items: start;
		margin-top: 1rem;
	}
	@media (max-width: 820px) {
		.body {
			grid-template-columns: 1fr;
		}
	}

	/* The PC: a framed box, the party above, one box at a time. */
	.pc {
		padding: 0.75rem;
		border-radius: 14px;
		border: 2px solid color-mix(in srgb, var(--g) 55%, var(--border));
		background: var(--sunk);
		box-shadow: 0 10px 30px -18px color-mix(in srgb, var(--g) 60%, transparent);
	}
	.pc-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin: -0.75rem -0.75rem 0.75rem;
		padding: 0.45rem 0.85rem;
		border-radius: 12px 12px 0 0;
		background: color-mix(in srgb, var(--g) 22%, var(--raised));
	}
	.pc-head .label {
		color: var(--text);
	}
	.lockchip {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
		font-family: var(--font-label);
		font-size: 0.68rem;
		color: var(--text-2);
	}
	.party {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.45rem 0.55rem;
		border-radius: 10px;
		background: var(--panel);
		border: 1px solid var(--border);
	}
	.party .row {
		flex: 1;
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: 0.35rem;
	}
	.boxnav {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		margin: 0.75rem 0 0.5rem;
	}
	.arrow {
		min-width: 44px;
		color: var(--g);
	}
	.boxname {
		display: grid;
		justify-items: center;
		flex: 1;
		padding: 0.35rem;
		border-radius: 9px;
		background: color-mix(in srgb, var(--g) 18%, var(--panel));
		border: 1px solid color-mix(in srgb, var(--g) 35%, transparent);
	}
	.boxname b {
		color: var(--text);
		font-size: 0.85rem;
	}
	.boxname small {
		font-size: 0.72rem;
		color: var(--muted);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: 0.35rem;
		padding: 0.5rem;
		border-radius: 10px;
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
		aspect-ratio: 1;
		min-height: 0;
		padding: 0;
		border-radius: 9px;
		background: rgb(0 0 0 / 0.18);
		border: 1px solid transparent;
	}
	.slot.empty {
		border: 1px dashed var(--border);
		background: rgb(255 255 255 / 0.025);
	}
	button.slot:hover:not(:disabled) {
		background: color-mix(in srgb, var(--g) 14%, transparent);
		border-color: color-mix(in srgb, var(--g) 40%, transparent);
	}
	button.slot.on {
		background: color-mix(in srgb, var(--g) 22%, transparent);
		border-color: var(--g);
	}
	.slot img {
		width: 80%;
		height: auto;
		image-rendering: pixelated;
	}
	.slot.gone img {
		opacity: 0.35;
	}
	.locked .slot img,
	.locked .slot :global(.egg) {
		filter: grayscale(0.7) brightness(0.7);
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

	/* The chosen Pokémon. */
	.detail {
		padding: 1rem;
		border-radius: 14px;
		background: var(--raised);
		border: 1px solid var(--border);
	}
	.portrait {
		position: relative;
		display: grid;
		place-items: center;
		height: 128px;
		border-radius: 12px;
		background:
			radial-gradient(circle at 50% 60%, color-mix(in srgb, var(--g) 28%, transparent), transparent 62%),
			var(--sunk);
	}
	.portrait.shiny {
		background:
			radial-gradient(circle at 50% 60%, color-mix(in srgb, var(--gold) 35%, transparent), transparent 62%),
			var(--sunk);
	}
	.portrait img {
		image-rendering: pixelated;
	}
	.corner {
		position: absolute;
		top: 8px;
		right: 8px;
		color: var(--muted);
	}
	.detail h3 {
		margin: 0.75rem 0 0;
		font-size: 1.15rem;
	}
	.sub {
		margin: 0.15rem 0 0;
		font-size: 0.85rem;
	}
	.st.hoenn {
		color: var(--ok);
	}
	.st.waiting {
		color: var(--gold);
	}
	.st.full {
		color: var(--alert);
	}
	.star {
		color: var(--gold);
	}
	.arrive {
		margin: 0.7rem 0;
		padding: 0.45rem 0.6rem;
		border-radius: 8px;
		background: var(--sunk);
		font-size: 0.85rem;
	}
	.arrive b {
		color: color-mix(in srgb, var(--g) 50%, #fff);
	}
	.info {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: 0.4rem 0.85rem;
		margin: 0 0 0.75rem;
		font-size: 0.85rem;
	}
	.info dt {
		font-family: var(--font-label);
		font-size: 0.68rem;
		color: var(--muted);
		padding-top: 0.15rem;
	}
	.info dd {
		margin: 0;
	}
	.moves {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.25rem;
	}
	.moves li {
		padding: 0.15rem 0.4rem;
		border-radius: 6px;
		background: var(--sunk);
		border: 1px solid var(--border);
		font-size: 0.78rem;
	}
	.ribbon {
		display: flex;
		align-items: center;
		gap: 0.85rem;
		margin: 0 0 0.85rem;
		padding: 0.6rem 0.8rem;
		border-radius: 12px;
		background: linear-gradient(100deg, color-mix(in srgb, var(--g) 14%, var(--sunk)), var(--sunk));
		border: 1px solid color-mix(in srgb, var(--g) 30%, var(--border));
	}
	.ribbon p {
		margin: 0;
	}
	.ribbon b {
		display: block;
		font-size: 1rem;
	}
	.ribbon .muted {
		font-size: 0.82rem;
		font-style: italic;
	}
	/* Locked: an intentional state, not an error. */
	.unlock {
		margin-top: 0.25rem;
		padding: 0.9rem 1rem;
		border-radius: 12px;
		background: var(--sunk);
		border: 1px solid var(--border);
		border-left: 3px solid var(--g);
	}
	.unlock-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.lockbadge {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
		padding: 0.2rem 0.5rem;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.68rem;
		color: var(--text-2);
		background: var(--raised);
		border: 1px solid var(--border-strong);
	}
	.unlock .label {
		font-size: 0.66rem;
	}
	.unlock h4 {
		margin: 0.6rem 0 0;
		font-size: 1.05rem;
	}
	.bar.big {
		height: 10px;
		border-radius: 5px;
		background: var(--raised);
		box-shadow: inset 0 0 0 1px var(--border);
	}
	.unlock .get {
		margin: 0.7rem 0 0;
	}
	.unlock .rewards {
		margin-top: 0.3rem;
		padding-top: 0;
		border-top: 0;
	}
	.state-badge {
		margin: 0.25rem 0 0;
		padding: 0.55rem;
		border-radius: 10px;
		text-align: center;
		font-weight: 600;
		color: var(--text-2);
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(6, 1fr);
		gap: 0.25rem;
		text-align: center;
	}
	.stats span {
		display: grid;
		padding: 0.25rem 0;
		border-radius: 6px;
		background: var(--sunk);
	}
	.stats small {
		font-size: 0.62rem;
		color: var(--muted);
	}
	.stats .ev {
		font-size: 0.66rem;
	}
	.tiny {
		margin: 0.25rem 0 0.75rem;
		font-size: 0.7rem;
	}
	.go {
		width: 100%;
	}
	.small {
		font-size: 0.8rem;
	}
</style>
