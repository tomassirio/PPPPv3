<script lang="ts">
	// Trainer card: a poster of the trainer (picture, name, grade and score) over tabs. Beside every tab,
	// their badges and recent points; Overview is the party on the grass and the score in six columns.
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
		{@const sideWord = sideName[c.side].replace('Team ', '')}
		<div class="card" data-side={c.side}>
			<section class="hero" aria-label="Trainer card">
				<div class="portrait">
					{#if isMine}
						<button type="button" class="avatar" aria-label="Change your picture" title="Change your picture" onclick={() => editor?.edit('picture')}><Avatar name={c.name} picture={me?.picture ?? c.picture} /></button>
						<button type="button" class="sprite-figure" style:background-image="url({brain.spriteSheet(c.game, activeSprite)})" aria-label="Change your character" title="Change your character" onclick={() => editor?.edit('character')}></button>
					{:else}
						<span class="avatar"><Avatar name={c.name} picture={c.picture} /></span>
						<span class="sprite-figure" style:background-image="url({brain.spriteSheet(c.game, activeSprite)})" title="In-game sprite" aria-hidden="true"></span>
					{/if}
				</div>

				<div class="who">
					<div class="name" style:--len={Math.max(c.name.length, 5)}><h1 class="poster-title">{c.name}</h1></div>
					<p class="tags">
						<span class="tag">{#if c.traitor}<b class="traitor" title="Switched sides">Traitor</b>, {/if}{c.title.startsWith(`${sideWord} `) ? c.title : `${sideWord} ${c.title}`}, {gameName[c.game]}</span>
						<span class="tag rank" aria-label="Rank {c.rank}">#{c.rank}</span>
						<VetTag tag={c.veteran} />
					</p>
					<div class="line">
						{#if isMine}
							<button type="button" class="edit" onclick={() => editor?.edit('picture')}>Edit</button>
						{:else if me}
							<a class="edit" href="/play?link={c.pib}&name={encodeURIComponent(c.name)}">Invite to the Cable Club</a>
						{/if}
						<span class="tag">{whereLine(c.where, now)}</span>
						{#each rarest(achs) as a (a.id)}<span class="tag feat" style:--tier={achievementColour[a.tier]} title={a.hint}>{a.name}</span>{/each}
					</div>
				</div>

				<div class="total">
					<div class="grade">
						<TierGem grade={c.grade} size={112} />
						<p><b>{c.score}</b><span class="tag">of 1000</span></p>
					</div>
					{#snippet steps()}
						<ol class="ladder" aria-label="Grades: {c.grade} of {ladder.length}">
							{#each ladder as t, i (t.grade)}<li class:off={i > rankOf(c.grade)} title="{t.name} · {t.grade}"><TierGem grade={t.grade} size={30} still /></li>{/each}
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
					{#if next}<span class="tag flat">{next.line}</span>{/if}
				</div>
			</section>

			<div class="deck">
			<div class="left frame-room">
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
				<ol class="party" aria-label="Active party, {c.party.length} of 6">
					{#each Array(6) as _, i (i)}
						{@const m = c.party[i]}
						<li>
							{#if m}
								<a class="tier-{m.tier}" href="/dex?n={m.dex}">
									<img src={brain.dexSprite(m.dex)} alt="" width="64" height="64" loading="lazy" />
									<b>{names[m.dex - 1] || `No. ${m.dex}`}</b>
									<small>Lv {m.level}</small>
									<span class="tier-tag tier-{m.tier}" title="{m.tier} tier · {tierName[m.tier]}">{m.tier}</span>
								</a>
							{:else}<span class="empty" role="img" aria-label="Empty"></span>{/if}
						</li>
					{/each}
				</ol>
				<ul class="parts" aria-label="Score, {c.score} of 1000">
					{#each bars(c.parts) as b (b.key)}
						<li>
							<i class={b.key} style:height="{b.max ? Math.min(100, (b.value / b.max) * 100) : 0}%" aria-hidden="true"></i>
							<b>{b.value}</b><small>of {b.max}</small>
							<span>{b.label}</span>
						</li>
					{/each}
				</ul>
				{#if tips.length}
					<ul class="tips">
						{#each tips as a (a.key)}
							<li class="paper" data-side={c.side}><b>{a.label}</b><span>{a.hint}</span><strong>+{a.left}</strong></li>
						{/each}
					</ul>
				{/if}
			{:else if tab === 'records' && c.records?.length}
				<section class="recs tab-panel" id="records">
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
				<section class="achs tab-panel" id="achievements">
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
				<section class="graves-col tab-panel" id="graveyard">
					<h2>Graveyard <small class="label">{graves.length} FAINTED</small></h2>
					<Graveyard {graves} />
				</section>
			{/if}
			</div>

			<aside class="right">
				<ul class="badges" aria-label="Badges: {c.badges} of 8 won">
					{#each badgeList(c.badgeFlags) as got, i (i)}
						<li title="{badgeNames[i]} Badge{got ? ' (won)' : ' (not yet)'}">
							<Badge n={i + 1} earned={got} size={34} />
							<span class="sr">{badgeNames[i]}{got ? ', won' : ', not yet'}</span>
						</li>
					{/each}
				</ul>
				<dl class="stats">
					{#if c.hallOfFame}<div class="hof"><dt>Hall of Fame</dt><dd>★</dd></div>{/if}
					<div><dt>Dex</dt><dd>{c.dex}</dd></div>
					<div><dt>Turf</dt><dd>{c.turf.toFixed(0)}</dd></div>
					<div><dt>This week</dt><dd>+{c.week}</dd></div>
				</dl>
				<section class="recent" aria-label="Recent points">
					{#each byDay(recent, now) as d (d.label)}
						<h2>{d.label}<b>+{d.total}</b></h2>
						<ul>
							{#each d.items as p (p.id)}
								<li>
									<b>+{p.points}</b>
									<span>
										{#if (p.source === 'badge' || p.source === 'first_badge') && p.ref >= 1 && p.ref <= 8}<Badge n={p.ref} size={16} /> {/if}{p.name ? `${sourceLabel(p.source)}${p.source === 'mentor' ? ' · ' : ': '}${p.name}` : sourceLabel(p.source)}
									</span>
									<small>{time(p.at)}</small>
								</li>
							{/each}
						</ul>
					{/each}
					{#if more}<button class="older" onclick={older} disabled={loading}>{loading ? 'Loading…' : 'Load older'}</button>{/if}
					{#if error}<p class="down" role="alert">{error.message}</p>{/if}
				</section>
			</aside>
			</div>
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
		--slant: polygon(9px 0, 100% 0, calc(100% - 9px) 100%, 0 100%);
		display: flex;
		flex-direction: column;
		height: calc(100dvh - 48px);
		max-width: 1640px;
		box-sizing: border-box;
		overflow: hidden;
		padding: 0.9rem 1.6rem 1.2rem 2rem;
	}
	.card {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	p,
	dl,
	dd {
		margin: 0;
	}
	ul,
	ol {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	h2 {
		margin: 0 0 0.75rem;
		font-size: 1rem;
	}
	.edit-early {
		align-self: center;
		margin-top: 0.85rem;
	}

	/* The poster: picture bursting out, the name across, the grade and the score. */
	.hero {
		flex: none;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 1.6rem;
	}
	.portrait {
		--burst: polygon(50% 0, 61% 14%, 78% 7%, 81% 25%, 98% 30%, 90% 47%, 100% 62%, 83% 69%, 82% 88%, 64% 84%, 52% 100%, 40% 85%, 21% 91%, 19% 73%, 1% 67%, 11% 50%, 0 34%, 18% 28%, 21% 9%, 39% 15%);
		position: relative;
		width: clamp(8.5rem, 30dvh, 17rem);
		aspect-ratio: 1;
		display: grid;
		place-items: center;
		rotate: -4deg;
	}
	.portrait::before,
	.portrait::after {
		content: '';
		position: absolute;
		inset: 0;
		background: var(--cream);
		clip-path: var(--burst);
	}
	.portrait::after {
		inset: 4%;
		background: radial-gradient(circle, var(--accent), var(--accent-shade) 72%);
	}
	.avatar {
		position: relative;
		z-index: 1;
		width: 56%;
		aspect-ratio: 1;
		display: grid;
		place-items: center;
		border-radius: 50%;
		background: var(--accent);
		color: var(--accent-ink);
		font: 400 2.4rem/1 var(--poster);
	}
	.sprite-figure {
		position: absolute;
		z-index: 1;
		right: 6%;
		bottom: 2%;
		width: 48px;
		height: 96px;
		background-color: transparent;
		background-repeat: no-repeat;
		background-size: 900% 100%;
		background-position: 0 0;
		image-rendering: pixelated;
		filter: drop-shadow(0 3px 0 var(--black));
	}
	/* Yours: each opens its part of Edit. */
	.portrait button {
		min-height: 0;
		padding: 0;
		border: 0;
	}
	.portrait button:hover {
		filter: brightness(1.12);
	}
	.who {
		min-width: 0;
		display: grid;
		gap: 0.7rem;
	}
	.name {
		container-type: inline-size;
	}
	/* As big as the name lets it: Dela's capitals are about 0.8em wide. */
	.hero h1.poster-title {
		--title: min(8.4rem, 17dvh, calc(100cqw / (var(--len) * 0.86)));
		margin: 0.1em 0 0;
	}
	.tags,
	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.tags {
		rotate: -4deg;
		transform-origin: left center;
	}
	.tag {
		width: fit-content;
		padding: 0.45rem 0.75rem;
		background: var(--black);
		color: var(--cream);
		font-weight: 800;
		font-size: 0.88rem;
	}
	.rank {
		background: #ffd24a;
		color: var(--black);
	}
	.feat {
		box-shadow: inset 4px 0 0 var(--tier);
	}
	.traitor {
		color: #ffd24a;
	}
	.edit {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 1.3rem;
		border: 0;
		border-radius: 0;
		background: var(--cream);
		color: var(--black);
		font-weight: 800;
		font-size: 0.92rem;
		text-decoration: none;
		clip-path: var(--slant);
	}
	.edit:hover:not(:disabled) {
		background: var(--accent);
	}
	.edit:focus-visible {
		outline-offset: -4px;
	}
	.total {
		display: grid;
		justify-items: start;
		gap: 0.5rem;
	}
	.grade {
		display: flex;
		align-items: center;
		gap: 1.1rem;
	}
	.grade b {
		display: block;
		font: 400 clamp(3rem, 12dvh, 6.2rem) / 1 var(--poster);
		letter-spacing: -0.03em;
		-webkit-text-stroke: 0.2em var(--black);
		paint-order: stroke fill;
	}
	.grade .tag {
		display: block;
		rotate: -3deg;
	}
	.ladder {
		display: flex;
		gap: 9px;
		background: linear-gradient(var(--black), var(--black)) center / 100% 8px no-repeat;
	}
	.ladder-btn {
		padding: 2px 0;
		border: 0;
		background: none;
	}
	.ladder-btn:hover .ladder {
		filter: brightness(1.18);
	}
	.ladder li {
		line-height: 0;
	}
	.ladder .off {
		filter: grayscale(0.9) brightness(0.55);
	}
	.flat {
		font-size: 0.8rem;
		padding: 0.3rem 0.6rem;
	}

	.deck {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(19rem, 28rem);
		gap: 1.6rem;
	}
	.left,
	.right {
		min-width: 0;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
	}
	.left {
		overflow-y: auto;
		scrollbar-width: thin;
	}
	.tab-bar {
		flex: none;
		align-self: flex-start;
		max-width: 100%;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.tab-bar button {
		min-height: 44px;
		padding: 0 1.3rem;
		white-space: nowrap;
	}
	.tab-pill {
		margin-left: 0.3rem;
	}
	.tab-panel {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
	}

	/* The party on the grass, a plot each. */
	.party {
		flex: none;
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: 8px;
	}
	.party li {
		height: clamp(7.6rem, 19dvh, 10.5rem);
	}
	.party li:nth-child(3n + 1) {
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	.party li:nth-child(3n + 2) {
		clip-path: polygon(1% 0, 99% 5px, 100% calc(100% - 5px), 0 100%);
	}
	.party li:nth-child(3n) {
		clip-path: polygon(0 0, 98.8% 4px, 100% 100%, 1.2% calc(100% - 5px));
	}
	.party :is(a, .empty) {
		position: relative;
		height: 100%;
		box-sizing: border-box;
		display: grid;
		justify-items: center;
		align-content: center;
		gap: 2px;
		padding: 0.4rem 0.5rem;
		background: #9bd977;
		color: var(--black);
		text-decoration: none;
	}
	.party a:hover {
		background: #b4e894;
	}
	.party a:focus-visible {
		outline-offset: -4px;
	}
	.party .empty {
		background: color-mix(in srgb, var(--black) 72%, var(--accent-shade));
	}
	.party .empty::after {
		content: '';
		width: 40px;
		height: 40px;
		border: 3px dashed color-mix(in srgb, var(--cream) 45%, transparent);
		border-radius: 50%;
	}
	.party img {
		width: auto;
		height: clamp(3.4rem, 10dvh, 5.4rem);
		image-rendering: pixelated;
	}
	.party b {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font: 400 1.05rem/1.2 var(--poster);
	}
	.party small {
		font-weight: 800;
	}
	.party .tier-tag {
		position: absolute;
		right: 10px;
		top: 10px;
	}

	/* The score, six columns filling up. */
	.parts {
		flex: 1;
		min-height: 9.5rem;
		display: grid;
		grid-template-columns: repeat(6, minmax(0, 1fr));
		gap: 8px;
	}
	.parts li {
		position: relative;
		display: grid;
		align-content: start;
		gap: 2px;
		padding: 0.8rem 0.9rem;
		overflow: hidden;
		background: var(--black);
		color: var(--cream);
		clip-path: var(--slant);
	}
	.parts i {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
	}
	.parts :is(b, small) {
		position: relative;
		justify-self: start;
		padding: 0 0.3rem;
		background: var(--black);
	}
	.parts b {
		font: 400 1.8rem/1.1 var(--poster);
	}
	.parts small {
		font-weight: 700;
	}
	.parts span {
		position: absolute;
		left: 0.6rem;
		bottom: 0.7rem;
		padding: 0.25rem 0.45rem;
		background: var(--black);
		font-weight: 800;
		font-size: 0.86rem;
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
	.tips {
		flex: none;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
	}
	.tips li {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		column-gap: 0.8rem;
		padding: 0.6rem 1.2rem;
		background: var(--cream);
		clip-path: polygon(1% 0, 99% 5px, 100% calc(100% - 5px), 0 100%);
		font-size: 0.84rem;
	}
	.tips b {
		font: 400 1.05rem/1.2 var(--poster);
	}
	.tips span {
		grid-row: 2;
	}
	.tips strong {
		grid-row: 1 / 3;
		grid-column: 2;
		font: 400 1.6rem/1 var(--poster);
		color: var(--accent-tint);
	}

	.badges,
	.stats {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.4rem;
		padding: 0.8rem 1.4rem;
		background: var(--black);
		clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
	}
	.stats {
		clip-path: var(--slant);
		padding-block: 0.6rem;
	}
	.stats div {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
	}
	.stats dt {
		font-weight: 700;
		font-size: 0.85rem;
	}
	.stats dd {
		font: 400 1.35rem/1 var(--poster);
	}
	.stats .hof {
		color: #ffd24a;
	}
	.recent {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		scrollbar-width: thin;
	}
	.recent h2 {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		margin: 0 0 7px;
		padding: 0.55rem 1.1rem;
		background: var(--black);
		font: 400 1.15rem/1 var(--poster);
	}
	.recent h2 b {
		font-weight: 400;
		font-size: 1.4rem;
		color: #9be7ae;
	}
	.recent ul {
		display: grid;
		gap: 6px;
		margin-bottom: 0.9rem;
	}
	.recent li {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		min-height: 42px;
		padding-right: 1.1rem;
		background: var(--black);
		clip-path: var(--slant);
		font-weight: 600;
		font-size: 0.9rem;
	}
	.recent li > b {
		align-self: stretch;
		flex: none;
		width: 4.8rem;
		display: grid;
		place-items: center;
		background: var(--accent);
		color: var(--black);
		font: 400 1.1rem/1 var(--poster);
	}
	.recent li > span {
		flex: 1;
		min-width: 0;
	}
	.recent small {
		color: var(--muted);
	}
	.older {
		width: 100%;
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

	/* Records, Achievements & Graveyard tabs as poster slabs */
	.recs,
	.achs,
	.graves-col {
		background: none;
		padding: 0;
		border: 0;
	}
	:is(.recs, .achs, .graves-col) h2 {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		margin: 0 0 0.65rem;
		padding: 0.55rem 1rem;
		background: var(--black);
		color: var(--cream);
		font: 400 1.25rem/1 var(--poster);
		clip-path: var(--slant);
	}
	.recs h2 a {
		padding: 0.25rem 0.65rem;
		background: var(--accent);
		color: var(--black);
		font-size: 0.72rem;
		font-weight: 800;
		text-decoration: none;
		clip-path: polygon(5px 0, 100% 0, calc(100% - 5px) 100%, 0 100%);
	}
	.rec-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(11.5rem, 1fr));
		gap: 7px;
	}
	.rec-grid li {
		display: flex;
		flex-direction: column;
		gap: 3px;
		padding: 0.75rem 0.9rem;
		background: var(--black);
		color: var(--cream);
		border-left: 4px solid var(--border-strong);
		clip-path: polygon(0 4px, 100% 0, 98.5% 98%, 1% 100%);
		min-width: 0;
	}
	.rec-grid li.set {
		border-left-color: var(--accent);
	}
	.rec-grid b {
		font: 400 1.55rem/1.05 var(--poster);
		color: color-mix(in srgb, var(--cream) 72%, transparent);
	}
	.rec-grid .set b {
		color: var(--accent-tint);
	}
	.rec-grid .top {
		background: var(--cream);
		color: var(--black);
		border-left-color: var(--gold);
	}
	.rec-grid .top b {
		color: var(--black);
	}
	.rec-grid .top small {
		color: #5b4853;
	}
	.rec-grid small {
		font-size: 0.74rem;
		color: color-mix(in srgb, var(--cream) 72%, transparent);
	}
	.achs h3 {
		width: fit-content;
		margin: 0.9rem 0 0.45rem;
		padding: 0.25rem 0.75rem;
		background: var(--black);
		color: var(--cream);
		font-size: 0.72rem;
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
	}
	.achs h3:first-of-type {
		margin-top: 0;
	}
	.ach-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(15.5rem, 1fr));
		gap: 7px;
	}
	.ach-grid li {
		display: flex;
		gap: 0.7rem;
		align-items: stretch;
		padding: 0;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(0 4px, 100% 0, 98.5% 98%, 1% 100%);
		overflow: hidden;
	}
	.ach-grid li.got {
		border-right: 4px solid var(--tier);
	}
	.ach-grid .medal {
		flex: none;
		width: 40px;
		display: grid;
		place-items: center;
		background: color-mix(in srgb, var(--cream) 10%, var(--black));
		color: color-mix(in srgb, var(--cream) 45%, transparent);
		font-size: 1rem;
	}
	.ach-grid .got .medal {
		background: var(--tier);
		color: var(--black);
	}
	.ach-grid li:not(.got) b {
		color: color-mix(in srgb, var(--cream) 76%, transparent);
	}
	.ach-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 0.6rem 0.85rem 0.65rem 0;
	}
	.ach-text b {
		font-weight: 800;
	}
	.ach-text small {
		color: color-mix(in srgb, var(--cream) 72%, transparent);
	}
	.ach-text small:last-of-type {
		text-transform: capitalize;
		font-size: 0.74rem;
	}
	.bar {
		height: 5px;
		margin-top: 5px;
		background: rgb(255 255 255 / 0.14);
		overflow: hidden;
	}
	.bar i {
		display: block;
		height: 100%;
		background: var(--tier, var(--accent));
	}

	@media (max-width: 1150px) {
		.hero {
			grid-template-columns: auto minmax(0, 1fr);
		}
		.total {
			grid-column: 1 / -1;
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			gap: 0.6rem 1.4rem;
		}
	}
	@media (max-width: 1150px), (max-height: 740px) {
		main {
			height: auto;
			overflow: visible;
		}
		.left,
		.recent,
		.tab-panel {
			overflow-y: visible;
		}
	}
	@media (max-width: 1023px) {
		.deck {
			grid-template-columns: minmax(0, 1fr);
		}
	}
	@media (max-width: 767px) and (min-height: 501px) {
		main {
			padding: 0.65rem max(0.65rem, env(safe-area-inset-right)) max(1.5rem, env(safe-area-inset-bottom)) max(0.65rem, env(safe-area-inset-left));
		}
		.hero {
			gap: 0.8rem 0.6rem;
		}
		.portrait {
			width: 8.6rem;
		}
		.sprite-figure {
			width: 32px;
			height: 64px;
		}
		.who {
			display: contents;
		}
		.portrait {
			grid-row: 1 / 3;
		}
		.name {
			align-self: end;
		}
		.tags {
			align-self: start;
		}
		.line {
			grid-column: 1 / -1;
		}
		.tag {
			font-size: 0.8rem;
			padding: 0.4rem 0.6rem;
		}
		.total {
			padding: 0.8rem 1.2rem;
			background: var(--black);
			clip-path: polygon(0 6px, 100% 0, 98.6% 100%, 1% calc(100% - 4px));
		}
		.grade b {
			font-size: 2.8rem;
		}
		.grade > :global(:first-child) {
			zoom: 0.62;
		}
		.tab-bar {
			width: 100%;
			flex-wrap: wrap;
			overflow: visible;
			gap: 4px;
		}
		.tab-bar button {
			min-height: 38px;
			padding: 0 0.65rem;
			font-size: 0.78rem;
		}
		.party,
		.parts {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 6px;
		}
		.parts li {
			min-height: 7rem;
		}
		.tips {
			grid-template-columns: minmax(0, 1fr);
		}
		.badges {
			padding-inline: 1rem;
		}
	}
	/* A phone on its side: compact single-row hero so the party & tabs appear on the first screen. */
	@media (max-height: 500px) and (max-width: 960px) {
		main {
			gap: 0.55rem;
			padding: 0.45rem max(0.8rem, env(safe-area-inset-right)) max(1rem, env(safe-area-inset-bottom)) max(0.8rem, env(safe-area-inset-left));
		}
		.card {
			gap: 0.6rem;
		}
		.hero {
			grid-template-columns: auto minmax(0, 1fr) auto;
			align-items: center;
			gap: 0.4rem 0.9rem;
		}
		.portrait {
			width: 5.2rem;
		}
		.sprite-figure {
			width: 24px;
			height: 48px;
		}
		.name h1 {
			--title: 1.55rem;
			margin: 0.1rem 0;
		}
		.tag {
			padding: 0.22rem 0.5rem;
			font-size: 0.72rem;
		}
		.total {
			grid-column: auto;
			flex-direction: column;
			align-items: flex-end;
			gap: 0.25rem;
		}
		.grade {
			gap: 0.45rem;
		}
		.grade > :global(:first-child) {
			zoom: 0.48;
		}
		.grade b {
			font-size: 2rem;
		}
		.ladder,
		.ladder-btn,
		.total .flat {
			display: none;
		}
		.deck {
			grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr);
			gap: 0.75rem;
		}
		.tab-bar {
			width: 100%;
			flex-wrap: wrap;
			overflow: visible;
			gap: 4px;
		}
		.tab-bar button {
			min-height: 34px;
			padding: 0 0.6rem;
			font-size: 0.76rem;
		}
		.party {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	@media (max-width: 520px) {
		.rec-grid,
		.ach-grid {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
