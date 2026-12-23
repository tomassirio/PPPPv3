<script lang="ts">
	// Trainer ID card: collectible faction-tinted hero card (with sprite, rank, badges & key stats),
	// 2-column lower deck (2x3 party + score breakdown on the left, recent points timeline on the right),
	// plus records & achievements below.
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import Avatar from '#lib/Avatar.svelte';
	import VetTag from '#lib/VetTag.svelte';
	import Empty from '#lib/Empty.svelte';
	import Badge from '#lib/Badge.svelte';
	import EditYou from '#lib/EditYou.svelte';
	import Graveyard from '#lib/Graveyard.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import YourTiers from '#lib/YourTiers.svelte';
	import { ladder, rankOf } from '#lib/tiers.ts';
	import { icons } from '#lib/icons.ts';
	import {
		achievementColour,
		achievementGroups,
		advice,
		badgeList,
		badgeNames,
		bars,
		byDay,
		nextTitle,
		progressOf,
		rarest,
		recordValue,
		sourceLabel,
		tierName,
		whereLine
	} from '#lib/score.ts';

	let card = $state<brain.TrainerCard | null>(null);
	let me = $state<brain.Pib | null>(null);
	let error = $state<{ status: number; message: string } | null>(null);
	let recent = $state<brain.Award[]>([]);
	let more = $state(false);
	let loading = $state(false);
	let graves = $state<brain.Grave[]>([]);
	let achs = $state<brain.Achievement[]>([]);
	let tab = $state<'overview' | 'records' | 'achievements' | 'graveyard'>('overview');
	let tiersOpen = $state(false);
	let editor = $state<EditYou>();
	let run = $state<brain.Run | null>(null); // for a card that is not there yet
	let names = $state<string[]>([]);
	brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});
	brain.me().then((p) => (me = p), () => {});
	brain.run().then((r) => (run = r), () => {});
	const now = Date.now();

	$effect(() => {
		const pib = Number(page.params.pib);
		card = null;
		error = null;
		tab = 'overview';
		achs = [];
		graves = [];
		brain.graveyard(pib).then((g) => (graves = g), () => {});
		brain.achievements(pib).then((a) => (achs = a), () => {});
		brain.trainer(pib).then(
			(c) => {
				card = c;
				recent = c.recent;
				more = c.recent.length === 20;
			},
			(e) => (error = { status: e instanceof brain.ApiError ? e.status : 0, message: e.message })
		);
	});

	async function older() {
		if (!card || loading) return;
		loading = true;
		try {
			const page = await brain.trainerPoints(card.pib, recent.at(-1)?.id ?? 0);
			recent = [...recent, ...page];
			more = page.length === 20;
		} catch (e) {
			error = { status: 0, message: (e as Error).message };
		} finally {
			loading = false;
		}
	}

	const day = (at: string) => new Date(at).toLocaleDateString([], { day: 'numeric', month: 'short' });
	const time = (at: string) => new Date(at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
	const isMine = $derived(!!me && me.id === Number(page.params.pib));
</script>

<svelte:head><title>{card ? `${card.name} · ` : ''}Trainer card · PPPPv3</title></svelte:head>

<main>
	{#if error && !card}
		{#if error.status === 404}
			<Empty icon={icons.scores} title="No trainer card yet" line="It appears with the first report from the game." label="Back to Play" href="/play" />
			{#if isMine}<button type="button" class="edit-early" onclick={() => editor?.edit('picture')}>Edit your picture and handle</button>{/if}
		{:else}
			<p class="down" role="alert">{error.message}</p>
		{/if}
	{:else if card}
		{@const c = card}
		{@const next = nextTitle(c.score, c.title, c.hallOfFame)}
		{@const tips = advice(c.parts, c.badges, c.hallOfFame)}
		{@const activeSprite = c.sprite || (isMine ? me?.sprite : '') || 'brendan'}
		{@const got = achs.filter((a) => a.at).length}
		<div class="card" data-side={c.side}>
			<!-- Hero Collectible Trainer ID Card -->
			<section class="win id-card" aria-label="Trainer ID Card">
				<div class="id-ribbon">
					<span class="label">HOENN TRAINER CARD</span>
					<span class="ribbon-meta">
						<span class="emb side-ico" data-side={c.side} role="img" aria-label={sideName[c.side]}></span>
						<span>{gameName[c.game]}</span>
						<span class="rank-pill num">#{c.rank}</span>
					</span>
				</div>

				<div class="id-main">
					<div class="identity">
						<div class="portrait-wrap">
							{#if isMine}
								<button type="button" class="avatar" aria-label="Change your picture" title="Change your picture" onclick={() => editor?.edit('picture')}><Avatar name={c.name} picture={me?.picture ?? c.picture} /></button>
								<button type="button" class="sprite-figure" style:background-image="url({brain.spriteSheet(c.game, activeSprite)})" aria-label="Change your character" title="Change your character" onclick={() => editor?.edit('character')}></button>
							{:else}
								<span class="avatar"><Avatar name={c.name} picture={c.picture} /></span>
								<span class="sprite-figure" style:background-image="url({brain.spriteSheet(c.game, activeSprite)})" title="In-game sprite" aria-hidden="true"></span>
							{/if}
						</div>

						<div class="name">
							<div class="name-row">
								<h1>{c.name}<VetTag tag={c.veteran} /></h1>
								{#if isMine}
									<button type="button" class="edit-sprite" onclick={() => editor?.edit('picture')}>Edit</button>
								{:else if me}
									<a class="edit-sprite" href="/play?link={c.pib}&name={encodeURIComponent(c.name)}">Invite to the Cable Club</a>
								{/if}
							</div>
							<p class="title-line">
								{#if c.traitor}<b class="traitor" title="Switched sides">Traitor</b> · {/if}{c.title}
							</p>
							<small class="muted where">{whereLine(c.where, now)}</small>
							{#if rarest(achs).length}
								<ul class="pills" aria-label="Rarest achievements">
									{#each rarest(achs) as a (a.id)}<li style:--tier={achievementColour[a.tier]} title={a.hint}>{a.name}</li>{/each}
								</ul>
							{/if}
						</div>
					</div>

					<div class="total">
						<div class="tier">
							<TierGem grade={c.grade} size={74} />
							<div class="score-col">
								<span class="label score-lbl">SCORE</span>
								<span class="score-val"><b class="num">{c.score}</b><small class="muted"> / 1000</small></span>
								{#if next}<small class="next-mini muted">{next.line}</small>{/if}
							</div>
						</div>
						{#snippet steps()}
							<ol class="ladder" aria-label="Grades: {c.grade} of {ladder.length}">
								{#each ladder as t, i (t.grade)}<li class:off={i > rankOf(c.grade)} title="{t.name} · {t.grade}"><TierGem grade={t.grade} size={22} still /></li>{/each}
							</ol>
						{/snippet}
						{#if isMine}
							<button type="button" class="ladder-btn" aria-label="Your tiers: grade {c.grade}, dates and replays" onclick={() => (tiersOpen = true)}>
								{@render steps()}
							</button>
							<YourTiers bind:open={tiersOpen} grade={c.grade} score={c.score} side={c.side} dates={c.tiers} />
						{:else}
							{@render steps()}
						{/if}
					</div>
				</div>

				<!-- Integrated Badge Case + Compact Stat Strip -->
				<div class="id-foot">
					<div class="badge-case" aria-label="Badges: {c.badges} of 8 won">
						<span class="label case-lbl">
							BADGES <b class="num">{c.badges}/8</b>
							{#if c.hallOfFame}<span class="hof-chip">★ HALL OF FAME</span>{/if}
						</span>
						<ul class="badge-tray">
							{#each badgeList(c.badgeFlags) as got, i (i)}
								<li class:got title="{badgeNames[i]} Badge{got ? ' (won)' : ' (not yet)'}">
									<Badge n={i + 1} earned={got} size={28} />
									<span class="sr">{badgeNames[i]}{got ? ', won' : ', not yet'}</span>
								</li>
							{/each}
						</ul>
					</div>

					<dl class="id-stats">
						<div><dt>DEX</dt><dd class="num">{c.dex}</dd></div>
						<div><dt>TURF</dt><dd class="num">{c.turf.toFixed(0)}</dd></div>
						<div><dt>THIS WEEK</dt><dd class="num week-val">+{c.week}</dd></div>
					</dl>
				</div>
			</section>

			<!-- Tab Bar -->
			<div class="seg tab-bar" role="tablist" aria-label="Trainer sections">
				<button type="button" role="tab" aria-selected={tab === 'overview'} onclick={() => (tab = 'overview')}>
					Overview
				</button>
				{#if c.records?.length}
					<button type="button" role="tab" aria-selected={tab === 'records'} onclick={() => (tab = 'records')}>
						Records
					</button>
				{/if}
				{#if achs.length}
					<button type="button" role="tab" aria-selected={tab === 'achievements'} onclick={() => (tab = 'achievements')}>
						Achievements <span class="tab-pill num">{got}/{achs.length}</span>
					</button>
				{/if}
				{#if graves.length}
					<button type="button" role="tab" aria-selected={tab === 'graveyard'} onclick={() => (tab = 'graveyard')}>
						Graveyard <span class="tab-pill num">{graves.length}</span>
					</button>
				{/if}
			</div>

			{#if tab === 'overview'}
				<!-- Lower 2-Column Body -->
				<div class="body">
					<div class="left frame-room">
						<section class="win party-section">
							<div class="sec-head">
								<h2>Active party</h2>
								<span class="label muted">{c.party.length} / 6</span>
							</div>
							{#if c.party.length}
								<ul class="party-grid">
									{#each c.party as m, i (i)}
										<li>
											<a class="tier-card tier-{m.tier}" href="/dex?n={m.dex}">
												{#if m.tier === 'S+' || m.tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
												<img class="pi" src={brain.dexSprite(m.dex)} alt="" width="48" height="48" loading="lazy" />
												<span class="mon-info">
													<b>{names[m.dex - 1] || `No. ${m.dex}`}</b>
													<small class="muted">Lv {m.level}</small>
												</span>
												<span class="tier-tag tier-{m.tier}" title="{m.tier} tier · {tierName[m.tier]}">{m.tier}</span>
											</a>
										</li>
									{/each}
								</ul>
							{:else}
								<p class="muted">No Pokémon yet.</p>
							{/if}
						</section>

						<section class="win parts-card">
							<div class="sec-head">
								<h2>Score breakdown</h2>
								<span class="num muted">{c.score} / 1000 pts</span>
							</div>
							<ul class="cat-grid">
								{#each bars(c.parts) as b (b.key)}
									{@const pct = b.max ? Math.min(100, (b.value / b.max) * 100) : 0}
									<li>
										<div class="cat-top">
											<span class="cat-name"><i class={b.key}></i>{b.label}</span>
											<span class="num cat-num"><b>{b.value}</b><span class="muted">/{b.max}</span></span>
										</div>
										<div class="cat-track" aria-hidden="true">
											<span class={b.key} style:width="{pct}%"></span>
										</div>
									</li>
								{/each}
							</ul>
							{#if tips.length}
								<div class="advice">
									{#each tips as a (a.key)}
										<div>
											<p><b>{a.label}</b> <span class="muted">· {a.left} pts left</span></p>
											<p class="muted">{a.hint}</p>
										</div>
									{/each}
								</div>
							{/if}
						</section>
					</div>

					<aside class="right">
						<section class="win recent-col">
							<h2>Recent points</h2>
							<div class="recent-scroll">
								{#each byDay(recent, now) as d (d.label)}
									<h3 class="label">{d.label.toUpperCase()} <span class="day-tot">+{d.total}</span></h3>
									<ul class="recent">
										{#each d.items as p (p.id)}
											<li>
												<b class="num">+{p.points}</b>
												<span>
													{#if (p.source === 'badge' || p.source === 'first_badge') && p.ref >= 1 && p.ref <= 8}<Badge n={p.ref} size={16} /> {/if}{p.name ? `${sourceLabel(p.source)}${p.source === 'mentor' ? ' · ' : ': '}${p.name}` : sourceLabel(p.source)}
												</span>
												<small class="muted num">{time(p.at)}</small>
											</li>
										{/each}
									</ul>
								{:else}
									<p class="muted">None yet.</p>
								{/each}
								{#if more}<button class="older" onclick={older} disabled={loading}>{loading ? 'Loading…' : 'Load older'}</button>{/if}
								{#if error}<p class="down" role="alert">{error.message}</p>{/if}
							</div>
						</section>
					</aside>
				</div>
			{:else if tab === 'records' && c.records?.length}
				<section class="win edge recs tab-panel" id="records">
					<h2>Records <a class="label" href="/scoreboard?view=records">BOARDS</a></h2>
					<ul class="rec-grid">
						{#each c.records as r (r.id)}
							<li class:set={r.at} class:top={r.rank === 1}>
								<small class="muted">{r.name}</small>
								<b class="num">{r.at ? recordValue(r.id, r.value) : '—'}</b>
								<small class="muted">{r.at ? `#${r.rank} · ${day(r.at)}` : r.low ? 'Not reached yet' : 'Not set yet'}</small>
							</li>
						{/each}
					</ul>
				</section>
			{:else if tab === 'achievements' && achs.length}
				<section class="win edge achs tab-panel" id="achievements">
					<h2>Achievements <small class="label">{got} OF {achs.length}</small></h2>
					{#each achievementGroups(achs) as g (g.group)}
						<h3 class="label">{g.group.toUpperCase()} <span class="muted">{g.got}/{g.items.length}</span></h3>
						<ul class="ach-grid">
							{#each g.items as a (a.id)}
								{@const p = progressOf(a)}
								<li class:got={a.at} style:--tier={achievementColour[a.tier]}>
									<span class="medal" aria-hidden="true">★</span>
									<span class="ach-text">
										<b>{a.name}</b>
										<small class="muted">{a.hint}</small>
										<small class="muted">{[a.tier, a.at ? day(a.at) : p, `${a.pibs} ${a.pibs === 1 ? 'Pib' : 'Pibs'}`].filter(Boolean).join(' · ')}</small>
										{#if p}<span class="bar" aria-hidden="true"><i style:width="{(100 * a.have) / a.goal}%"></i></span>{/if}
									</span>
									<span class="sr">{a.at ? ', unlocked' : ', locked'}</span>
								</li>
							{/each}
						</ul>
					{/each}
				</section>
			{:else if tab === 'graveyard' && graves.length}
				<section class="win edge graves-col tab-panel" id="graveyard">
					<h2>Graveyard <small class="label">{graves.length} FAINTED</small></h2>
					<Graveyard {graves} />
				</section>
			{/if}
		</div>
	{/if}
	{#if isMine && me}
		<EditYou
			bind:this={editor}
			pib={me}
			game={card?.game ?? run?.game}
			side={card?.side ?? run?.side}
			sprite={card?.sprite ?? me.sprite ?? ''}
			onpib={(p) => (me = p)}
			onsprite={(sprite) => {
				if (card) card = { ...card, sprite };
				if (me) me = { ...me, sprite };
			}}
		/>
	{/if}
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		height: calc(100dvh - 48px);
		overflow: hidden;
		padding: 1rem 1.5rem;
	}
	.card {
		height: 100%;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
	}
	p {
		margin: 0;
	}
	h2 {
		margin: 0 0 0.75rem;
		font-size: 1rem;
	}
	.sec-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.75rem;
		margin-bottom: 0.75rem;
	}
	.sec-head h2 {
		margin: 0;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	/* Collectible Hero Trainer ID Card */
	.id-card {
		flex: none;
		position: relative;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		padding: 1rem 1.25rem;
		border-color: color-mix(in srgb, var(--accent) 42%, var(--border));
		background:
			radial-gradient(ellipse 60% 110% at 6% 12%, color-mix(in srgb, var(--accent) 18%, transparent), transparent 65%),
			radial-gradient(ellipse 50% 90% at 96% 88%, color-mix(in srgb, var(--accent) 10%, transparent), transparent 60%),
			var(--panel);
		box-shadow: inset 0 1px 0 color-mix(in srgb, var(--accent-tint) 18%, transparent);
	}
	.id-ribbon {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
		padding-bottom: 0.55rem;
		border-bottom: 1px solid color-mix(in srgb, var(--accent) 22%, var(--rule));
		font-size: 0.82rem;
	}
	.id-ribbon .label {
		color: var(--muted);
		letter-spacing: 0.08em;
	}
	.ribbon-meta {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		color: var(--text-2);
	}
	.rank-pill {
		padding: 0.1rem 0.5rem;
		border-radius: 999px;
		background: var(--accent-soft);
		color: var(--accent-tint);
		font-weight: 700;
		font-size: 0.78rem;
	}
	.id-main {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 1.25rem 1.75rem;
	}
	.identity {
		display: flex;
		align-items: center;
		gap: 1.1rem;
		flex: 1;
		min-width: 17rem;
	}
	.portrait-wrap {
		position: relative;
		display: flex;
		align-items: flex-end;
		gap: 0.35rem;
		flex-shrink: 0;
	}
	.avatar {
		width: 68px;
		height: 68px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--accent-ink);
		font-weight: 700;
		font-size: 1.4rem;
		box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 45%, transparent);
	}
	.sprite-figure {
		width: 32px;
		height: 64px;
		background-repeat: no-repeat;
		background-size: 900% 100%;
		background-position: 0 0;
		image-rendering: pixelated;
		filter: drop-shadow(0 3px 4px rgba(0, 0, 0, 0.45));
	}
	/* Yours: each opens its part of Edit. */
	.portrait-wrap button {
		min-height: 0;
		padding: 0;
		border: 0;
	}
	button.sprite-figure {
		background-color: transparent;
	}
	.portrait-wrap button:hover {
		filter: brightness(1.12);
	}
	.edit-early {
		align-self: center;
		margin-top: 0.85rem;
	}
	.name {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.name-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.6rem;
	}
	.name h1 {
		margin: 0;
		line-height: 1.1;
	}
	.edit-sprite {
		font: inherit;
		font-size: 0.74rem;
		font-weight: 600;
		padding: 0.2rem 0.6rem;
		min-height: 26px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: color-mix(in srgb, var(--sunk) 85%, transparent);
		color: var(--text-2);
		cursor: pointer;
	}
	a.edit-sprite {
		display: inline-flex;
		align-items: center;
		text-decoration: none;
	}
	.edit-sprite:hover {
		border-color: var(--accent);
		color: var(--text);
	}
	.title-line {
		color: var(--accent-tint);
		font-weight: 600;
		font-size: 0.94rem;
	}
	.where {
		font-size: 0.82rem;
	}
	.total {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 0.45rem;
	}
	.tier {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.score-col {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
	}
	.score-lbl {
		font-size: 0.65rem;
		color: var(--muted);
	}
	.score-val b {
		font-size: 2.5rem;
		line-height: 1;
		color: var(--accent-tint);
	}
	.next-mini {
		margin-top: 3px;
		font-size: 0.76rem;
	}
	.ladder {
		list-style: none;
		margin: 2px 0 0;
		padding: 0;
		display: flex;
		gap: 4px;
	}
	.ladder-btn {
		padding: 2px 4px;
		border: 0;
		background: none;
		cursor: pointer;
		border-radius: 8px;
	}
	.ladder-btn:hover .ladder {
		filter: brightness(1.18);
	}
	.ladder li {
		line-height: 0;
	}
	.ladder .off {
		opacity: 0.42;
		filter: grayscale(0.85);
	}

	/* Integrated Badge Case & Inline Stats */
	.id-foot {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.85rem 1.5rem;
		padding-top: 0.65rem;
		border-top: 1px solid color-mix(in srgb, var(--accent) 20%, var(--rule));
	}
	.badge-case {
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
	}
	.case-lbl {
		font-size: 0.68rem;
		color: var(--muted);
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
	}
	.case-lbl b {
		color: var(--text);
	}
	.hof-chip {
		padding: 0.08rem 0.45rem;
		border-radius: 999px;
		background: color-mix(in srgb, var(--gold) 20%, transparent);
		color: var(--gold);
	}
	.badge-tray {
		display: flex;
		flex-wrap: wrap;
		gap: 0.45rem;
	}
	.badge-tray li {
		width: 40px;
		height: 40px;
		border-radius: 10px;
		display: grid;
		place-items: center;
		background: var(--sunk);
		border: 1px solid var(--border);
		transition: transform var(--in), border-color var(--in);
	}
	.badge-tray li.got {
		border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
		background: color-mix(in srgb, var(--accent) 10%, var(--sunk));
	}
	.badge-tray li:hover {
		transform: translateY(-2px);
	}
	.id-stats {
		display: flex;
		align-items: center;
		gap: 0;
		margin: 0;
	}
	.id-stats div {
		padding: 0 1.15rem;
		border-left: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		align-items: flex-end;
	}
	.id-stats div:first-child {
		padding-left: 0;
		border-left: 0;
	}
	.id-stats dt {
		font-family: var(--font-label);
		font-size: 0.64rem;
		color: var(--muted);
		letter-spacing: 0.06em;
	}
	.id-stats dd {
		margin: 2px 0 0;
		font-size: 1.35rem;
		font-weight: 700;
	}
	.id-stats .week-val {
		color: var(--ok);
	}

	/* Tab Bar & Scrollable Lower Deck */
	.tab-bar {
		flex: none;
		align-self: flex-start;
		margin: 0;
	}
	.tab-pill {
		margin-left: 0.35rem;
		padding: 0 0.42rem;
		border-radius: 999px;
		font-size: 0.72rem;
		background: var(--sunk);
		color: var(--text-2);
	}
	.tab-panel {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
	}

	/* Lower 2-Column Body */
	.body {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1fr) 360px;
		gap: 1rem;
		align-items: stretch;
	}
	.left,
	.right {
		height: 100%;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.85rem;
		min-width: 0;
	}
	.left {
		overflow-y: auto;
		padding-right: 0.2rem;
	}
	.recent-col {
		flex: 1;
		height: 100%;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.recent-col h2 {
		flex: none;
	}
	.recent-scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding-right: 0.2rem;
	}

	/* 2x3 Active Party Grid */
	.party-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.65rem;
	}
	.party-grid a {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.55rem;
		padding: 0.55rem 0.65rem;
		border-radius: 12px;
		border: 1px solid var(--border);
		background: var(--sunk);
		color: var(--text);
		text-decoration: none;
		transition: transform var(--in), border-color var(--in);
	}
	.party-grid a:hover {
		transform: translateY(-2px);
		border-color: var(--border-strong);
	}
	.party-grid img {
		width: 46px;
		height: 46px;
		flex-shrink: 0;
		image-rendering: pixelated;
	}
	.mon-info {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 1px;
	}
	.mon-info b {
		font-size: 0.9rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.mon-info small {
		font-size: 0.76rem;
	}

	/* Individual Score Breakdown Meters */
	.parts-card {
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
	}
	.cat-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 0.65rem;
	}
	.cat-grid li {
		display: flex;
		flex-direction: column;
		gap: 6px;
		padding: 0.65rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.cat-top {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.4rem;
		font-size: 0.82rem;
	}
	.cat-name {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--text-2);
	}
	.cat-name i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		flex-shrink: 0;
	}
	.cat-num {
		font-size: 0.8rem;
	}
	.cat-track {
		height: 5px;
		border-radius: 999px;
		background: var(--surface);
		overflow: hidden;
	}
	.cat-track span {
		display: block;
		height: 100%;
		border-radius: 999px;
		min-width: 0;
	}
	.story {
		background: var(--accent);
	}
	.pokedex {
		background: #7fd18b;
	}
	.team {
		background: #f2c94c;
	}
	.keyItems {
		background: #7fb5e6;
	}
	.side {
		background: #b48cff;
	}
	.rarities {
		background: #ff7ac6;
	}
	.advice {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.65rem;
	}
	.advice div {
		padding: 0.65rem 0.85rem;
		border-radius: 10px;
		background: color-mix(in srgb, var(--accent) 6%, var(--sunk));
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 3px;
		font-size: 0.84rem;
	}

	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
	h3 {
		margin: 0.85rem 0 0.3rem;
		font-weight: 400;
		font-size: 0.72rem;
	}
	h3 .day-tot {
		color: var(--accent-tint);
		margin-left: 0.35rem;
	}
	.recent li {
		display: grid;
		grid-template-columns: 3rem 1fr auto;
		align-items: baseline;
		gap: 0.6rem;
		padding: 0.45rem 0;
		border-top: 1px solid var(--rule);
		font-size: 0.86rem;
	}
	.recent b {
		color: var(--accent-tint);
	}
	.older {
		margin-top: 0.75rem;
		width: 100%;
	}
	.pills {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem;
		margin-top: 0.35rem;
	}
	.pills li {
		padding: 0.1rem 0.6rem;
		border-radius: 999px;
		border: 1px solid var(--tier);
		color: var(--tier);
		font-size: 0.76rem;
		font-weight: 600;
	}

	/* Records & Achievements */
	.recs h2 a {
		margin-left: 0.5rem;
		color: var(--accent-tint);
		text-decoration: none;
	}
	.rec-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(11rem, 1fr));
		gap: 0.6rem;
	}
	.rec-grid li {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 0.6rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
		min-width: 0;
	}
	.rec-grid b {
		font-size: 1.2rem;
		color: var(--text-2);
	}
	.rec-grid .set b {
		color: var(--accent-tint);
	}
	.rec-grid .top {
		border-color: var(--gold);
	}
	.rec-grid small {
		font-size: 0.75rem;
	}
	.achs h3 {
		margin-top: 1rem;
	}
	.achs h3:first-of-type {
		margin-top: 0;
	}
	.ach-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
		gap: 0.6rem;
	}
	.ach-grid li {
		display: flex;
		gap: 0.65rem;
		align-items: flex-start;
		padding: 0.65rem 0.75rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.ach-grid li.got {
		border-color: var(--tier);
	}
	.ach-grid .medal {
		flex: none;
		width: 32px;
		height: 32px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: var(--surface);
		color: var(--muted);
		font-size: 0.75rem;
	}
	.ach-grid .got .medal {
		background: var(--tier);
		color: var(--bg);
	}
	.ach-grid li:not(.got) b {
		color: var(--text-2);
	}
	.ach-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.ach-text small:last-of-type {
		text-transform: capitalize;
		font-size: 0.75rem;
	}
	.bar {
		height: 4px;
		margin-top: 4px;
		border-radius: 999px;
		background: var(--surface);
		overflow: hidden;
	}
	.bar i {
		display: block;
		height: 100%;
		background: var(--text-2);
	}

	/* Sprite Picker Modal */

	@media (max-width: 1023px) {
		main {
			height: auto;
			overflow: visible;
			padding: 1.25rem 1.25rem 2rem;
		}
		.card,
		.body,
		.left,
		.right,
		.recent-col,
		.tab-panel {
			height: auto;
			flex: none;
		}
		.body {
			grid-template-columns: minmax(0, 1fr);
			align-items: start;
		}
		.left,
		.recent-scroll,
		.tab-panel {
			overflow-y: visible;
			padding-right: 0;
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		main {
			padding: 0.65rem max(0.75rem, env(safe-area-inset-right)) max(1.5rem, env(safe-area-inset-bottom)) max(0.75rem, env(safe-area-inset-left));
		}
		.party-grid,
		.cat-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.advice {
			grid-template-columns: minmax(0, 1fr);
		}
		.total {
			align-items: flex-start;
		}
		.score-col {
			align-items: flex-start;
		}
		.id-stats {
			width: 100%;
			justify-content: space-between;
		}
		.id-stats div {
			align-items: flex-start;
			padding: 0;
			border-left: 0;
		}
		.rec-grid,
		.ach-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 0.45rem;
		}
	}
	@media (max-height: 500px) and (max-width: 960px) {
		main {
			padding: 0.5rem max(0.8rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		.body {
			grid-template-columns: minmax(0, 1.15fr) minmax(0, 0.85fr);
			gap: 0.75rem;
		}
	}
	@media (max-width: 520px) {
		.rec-grid,
		.ach-grid {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	.side-ico {
		--s: 18px;
	}
</style>
