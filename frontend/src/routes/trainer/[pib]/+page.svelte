<script lang="ts">
	// A trainer card (canvas SlateTrainerDesk, SlateTrainerPhone): the Score big with this week's
	// points beside it, four tiles, the parts with the next title and what to win next, then Party,
	// Badges (tabs on phones) and Recent points by day with Load older.
	import { page } from '$app/state';
	import * as brain from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import Avatar from '#lib/Avatar.svelte';
	import VetTag from '#lib/VetTag.svelte';
	import Empty from '#lib/Empty.svelte';
	import Badge from '#lib/Badge.svelte';
	import TrainerPicker from '#lib/TrainerPicker.svelte';
	import Graveyard from '#lib/Graveyard.svelte';
	import TierGem from '#lib/TierGem.svelte';
	import YourTiers from '#lib/YourTiers.svelte';
	import { ladder, rankOf } from '#lib/tiers.ts';
	import { icons } from '#lib/icons.ts';
	import { achievementColour, achievementGroups, advice, badgeList, badgeNames, bars, byDay, nextTitle, progressOf, rarest, recordValue, sourceLabel, tierName, whereLine } from '#lib/score.ts';

	let card = $state<brain.TrainerCard | null>(null);
	let me = $state<brain.Pib | null>(null);
	let error = $state<{ status: number; message: string } | null>(null);
	let recent = $state<brain.Award[]>([]);
	let more = $state(false);
	let loading = $state(false);
	let tab = $state<'party' | 'badges' | 'graves'>('party');
	let graves = $state<brain.Grave[]>([]); // a USOABDNTT run's fainted Pokémon
	let achs = $state<brain.Achievement[]>([]);
	let tiersOpen = $state(false); // your own card: the Your tiers dialog
	let names = $state<string[]>([]); // species names, National order: the Pokédex's
	brain.dex().then((d) => (names = d.species.map((e) => e.name)), () => {});
	brain.me().then((p) => (me = p), () => {});
	const now = Date.now();

	$effect(() => {
		const pib = Number(page.params.pib);
		card = null;
		error = null;
		achs = [];
		graves = [];
		brain.graveyard(pib).then((g) => (graves = g), () => {});
		brain.achievements(pib).then((a) => (achs = a), () => {}); // the card stands without them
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
</script>

<svelte:head><title>{card ? `${card.name} · ` : ''}Trainer card · PPPPv3</title></svelte:head>

<main>
	{#if error && !card}
		{#if error.status === 404}
			<Empty icon={icons.scores} title="No trainer card yet" line="It appears with the first report from the game." label="Back to Play" href="/play" />
		{:else}
			<p class="down" role="alert">{error.message}</p>
		{/if}
	{:else if card}
		{@const c = card}
		{@const next = nextTitle(c.score, c.title, c.hallOfFame)}
		<div class="card" data-side={c.side}>
			<header class="win">
				<span class="avatar"><Avatar name={c.name} picture={c.picture} /></span>
				<div class="name">
					<h1>{c.name}<VetTag tag={c.veteran} /></h1>
					<p>{sideName[c.side]} · {gameName[c.game]} · #{c.rank}</p>
					<p>{#if c.traitor}<b class="traitor" title="Switched sides">Traitor</b> · {/if}{c.title}</p>
					<small class="muted">{whereLine(c.where, now)}</small>
					{#if rarest(achs).length}
						<ul class="pills" aria-label="Rarest achievements">
							{#each rarest(achs) as a (a.id)}<li style:--tier={achievementColour[a.tier]} title={a.hint}>{a.name}</li>{/each}
						</ul>
					{/if}
				</div>
				<div class="total">
					<span class="tier"
						><TierGem grade={c.grade} size={72} /><span class="score-col"
							><span><b class="num">{c.score}</b><small class="muted"> / 1000</small></span><small class="num week">+{c.week} this week</small></span
						></span
					>
					{#snippet steps()}
						<ol class="ladder" aria-label="Grades: {c.grade} of {ladder.length}">
							{#each ladder as t, i (t.grade)}<li class:off={i > rankOf(c.grade)} title="{t.name} · {t.grade}"><TierGem grade={t.grade} size={22} still /></li>{/each}
						</ol>
					{/snippet}
					{#if me?.id === c.pib}
						<button type="button" class="ladder-btn" aria-label="Your tiers: grade {c.grade}, dates and replays" onclick={() => (tiersOpen = true)}>{@render steps()}</button>
						<YourTiers bind:open={tiersOpen} grade={c.grade} score={c.score} side={c.side} dates={c.tiers} />
					{:else}
						{@render steps()}
					{/if}
				</div>
			</header>

			<div class="tiles">
				{#each [[`${c.badges}`, 'BADGES'], [`${c.dex}`, 'DEX'], [c.turf.toFixed(0), 'TURF'], [`+${c.week}`, 'WEEK']] as [v, label] (label)}
					<div><b class="num" style:--n={v.length}>{v}</b><small class="label">{label}</small></div>
				{/each}
			</div>

			{#if me && me.id === c.pib}
				<TrainerPicker
					game={c.game}
					current={c.sprite ?? me.sprite ?? ''}
					onchange={(sprite) => {
						if (card) card = { ...card, sprite };
						if (me) me = { ...me, sprite };
					}}
				/>
			{/if}

			<section class="win parts-card">
				<div class="parts" role="img" aria-label="Score parts">
					{#each bars(c.parts) as b (b.key)}<span class={b.key} style:width="{b.width}%" title="{b.label} {b.value} of {b.max}"></span>{/each}
				</div>
				<ul class="legend">
					{#each bars(c.parts) as b (b.key)}<li><i class={b.key}></i>{b.label} <b class="num">{b.value}</b>/{b.max}</li>{/each}
				</ul>
				{#if next}<p class="next">Next: {next.line}</p>{/if}
				<div class="advice">
					{#each advice(c.parts, c.badges, c.hallOfFame) as a (a.key)}
						<div>
							<p><b>{a.label} {a.value}/{a.max}</b> <span class="muted">{a.left} left to win</span></p>
							<p class="muted">{a.hint}</p>
						</div>
					{/each}
				</div>
			</section>

			<div class="seg tabs" role="tablist" aria-label="Party, badges{graves.length ? ' or graveyard' : ' or'}">
				<button role="tab" aria-selected={tab === 'party'} onclick={() => (tab = 'party')}>Party</button>
				<button role="tab" aria-selected={tab === 'badges'} onclick={() => (tab = 'badges')}>Badges</button>
				{#if graves.length}<button role="tab" aria-selected={tab === 'graves'} onclick={() => (tab = 'graves')}>Graveyard</button>{/if}
			</div>

			<div class="cols" data-tab={tab}>
				<section class="win party-col">
					<h2>Party</h2>
					<ul class="party">
						{#each c.party as m, i (i)}
							<li>
								<a class="tier-card tier-{m.tier}" href="/dex?n={m.dex}">
									{#if m.tier === 'S+' || m.tier === 'M'}<i class="tier-ring" aria-hidden="true"></i>{/if}
									<img class="pi" src={brain.dexSprite(m.dex)} alt="" width="40" height="40" loading="lazy" />
									<span><b>{names[m.dex - 1] || `No. ${m.dex}`}</b><small class="muted">Lv {m.level}</small></span>
									<span class="tier-tag tier-{m.tier}" title="{m.tier} tier · {tierName[m.tier]}">{m.tier}</span>
								</a>
							</li>
						{:else}
							<li class="muted">No Pokémon yet.</li>
						{/each}
					</ul>
				</section>

				<section class="win badges-col">
					<h2>Badges <small class="label">{c.badges} OF 8</small></h2>
					<ul class="badges">
						{#each badgeList(c.badgeFlags) as got, i (i)}
							<li class:got><Badge n={i + 1} earned={got} size={32} />{badgeNames[i]}<span class="sr">{got ? ', won' : ', not yet'}</span></li>
						{/each}
					</ul>
					{#if c.hallOfFame}<p>In the Hall of Fame.</p>{/if}
				</section>

				<section class="win recent-col">
					<h2>Recent points</h2>
					{#each byDay(recent, now) as d (d.label)}
						<h3 class="label">{d.label.toUpperCase()} +{d.total}</h3>
						<ul class="recent">
							{#each d.items as p (p.id)}
								<li><b class="num">+{p.points}</b><span>{#if (p.source === 'badge' || p.source === 'first_badge') && p.ref >= 1 && p.ref <= 8}<Badge n={p.ref} size={16} /> {/if}{p.name ? `${sourceLabel(p.source)}${p.source === 'mentor' ? ' · ' : ': '}${p.name}` : sourceLabel(p.source)}</span><small class="muted num">{time(p.at)}</small></li>
							{/each}
						</ul>
					{:else}
						<p class="muted">None yet.</p>
					{/each}
					{#if more}<button class="older" onclick={older} disabled={loading}>{loading ? 'Loading…' : 'Load older'}</button>{/if}
					{#if error}<p class="down" role="alert">{error.message}</p>{/if}
				</section>

				{#if graves.length}
					<section class="win graves-col" id="graveyard">
						<h2>Graveyard <small class="label">{graves.length} FAINTED</small></h2>
						<Graveyard {graves} />
					</section>
				{/if}
			</div>

			{#if c.records?.length}
				<section class="win recs" id="records">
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
			{/if}

			{#if achs.length}
				{@const got = achs.filter((a) => a.at).length}
				<section class="win achs" id="achievements">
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
			{/if}
		</div>
	{/if}
</main>

<style>
	.card {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	p {
		margin: 0;
	}
	h2 {
		margin: 0 0 0.75rem;
		font-size: 1rem;
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1.25rem;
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
	}
	.name {
		flex: 1;
		min-width: 14rem;
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.name h1 {
		margin: 0;
	}
	.name p {
		color: var(--accent-tint);
	}
	.total {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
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
	.ladder {
		list-style: none;
		margin: 10px 0 0;
		padding: 0;
		display: flex;
		gap: 4px;
	}
	.ladder-btn {
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
		border-radius: 8px;
	}
	.ladder-btn:hover .ladder {
		filter: brightness(1.15);
	}
	.ladder li {
		line-height: 0;
	}
	.ladder .off {
		opacity: 0.25;
		filter: grayscale(1);
	}
	.total b {
		font-size: 2.75rem;
		color: var(--accent-tint);
	}
	.week {
		color: var(--text-2);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.tiles div {
		container-type: inline-size;
		padding: 0.8rem 1rem;
		border-radius: 12px;
		background: var(--panel);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
	}
	/* A long number ("+2455" on a phone's quarter tile) shrinks to fit its tile: n is its length. */
	.tiles b {
		font-size: min(1.4rem, calc(150cqi / var(--n)));
		white-space: nowrap;
	}
	.parts-card {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	.parts {
		display: flex;
		height: 14px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--surface);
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
	.legend {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.25rem;
		font-size: 0.85rem;
	}
	.legend i {
		display: inline-block;
		width: 10px;
		height: 10px;
		margin-right: 6px;
		border-radius: 50%;
	}
	.advice {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.75rem;
	}
	.advice div {
		padding: 0.75rem 0.9rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 0.88rem;
	}
	.tabs {
		display: none;
		align-self: flex-start;
	}
	.graves-col {
		grid-column: 1 / -1;
	}
	.cols {
		display: grid;
		grid-template-columns: 300px 260px minmax(0, 1fr);
		gap: 1rem;
		align-items: start;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.party a {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		padding: 0.2rem 0.6rem 0.2rem 0.2rem;
		border-radius: 9px;
		border: 1px solid var(--border);
		color: var(--text);
		text-decoration: none;
	}
	ul.party {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.party .tier-tag {
		position: static; /* a wide row: the letter at its end, not over the corner */
	}
	.party a > span:first-of-type {
		flex: 1;
		display: flex;
		flex-direction: column;
	}
	.party img {
		width: 40px;
		height: 40px;
	}
	h2 small {
		margin-left: 0.4rem;
	}
	.badges {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.5rem;
		margin-bottom: 0.75rem;
	}
	.badges li {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-size: 0.85rem;
		color: var(--muted);
	}
	.badges li.got {
		color: var(--text);
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
	h3 {
		margin: 0.75rem 0 0.25rem;
		font-weight: 400;
	}
	.recent li {
		display: grid;
		grid-template-columns: 3.25rem 1fr auto;
		gap: 0.75rem;
		padding: 0.45rem 0;
		border-top: 1px solid var(--rule);
	}
	.recent b {
		color: var(--accent-tint);
	}
	.older {
		margin-top: 0.75rem;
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
		font-size: 0.78rem;
		font-weight: 600;
	}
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
	@media (max-width: 1100px) {
		.cols {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.recent-col {
			grid-column: 1 / -1;
		}
	}
	@media (max-width: 767px) {
		.advice,
		.cols {
			grid-template-columns: minmax(0, 1fr);
		}
		.tabs {
			display: inline-flex;
		}
		.cols:not([data-tab='badges']) .badges-col,
		.cols:not([data-tab='party']) .party-col,
		.cols:not([data-tab='graves']) .graves-col {
			display: none;
		}
		.party-col h2,
		.badges-col h2,
		.graves-col h2 {
			display: none; /* the tabs name them */
		}
		.total b {
			font-size: 2.25rem;
		}
		.tiles {
			gap: 0.5rem;
		}
		.tiles div {
			padding: 0.6rem;
		}
		.rec-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 0.45rem;
		}
		.ach-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 0.45rem;
		}
		.ach-grid li {
			flex-direction: column;
			gap: 0.4rem;
			padding: 0.55rem 0.6rem;
		}
		.ach-grid .medal {
			width: 24px;
			height: 24px;
			font-size: 0.75rem;
		}
	}
</style>
