<script lang="ts">
	// The hosts' scenes in the broadcast panel (HostDialogue): the welcome ends on the tour question
	// (tour, or skip: on to the season), the season briefing on the two-colour catchphrase sign-off
	// and Let's play. Displays a compact visual dossier / season intel strip so players can scan
	// their team, cartridge, mode, and live turf standings at a glance.
	import type { Game, Mode, Side } from './api.ts';
	import { gameName, sideName } from './names.ts';
	import { loadPrefs } from './prefs.ts';
	import { VoiceSynth } from './voice.ts';
	import { cartridge, faceOf, formatWelcome, type Line, type SeasonFacts } from './welcome.ts';
	import { mapShare } from './turf.ts';
	import HostDialogue from './HostDialogue.svelte';
	import WarBar from './WarBar.svelte';
	import Odometer from './Odometer.svelte';

	let {
		lines,
		chips = [],
		season = '',
		ask = false,
		profile = null,
		facts = null,
		onend
	}: {
		lines: Line[];
		chips?: string[];
		season?: string;
		ask?: boolean;
		profile?: { side: Side; game: Game; mode: Mode | '' } | null;
		facts?: SeasonFacts | null;
		onend: (answer: 'tour' | 'skip' | 'done') => void;
	} = $props();

	let i = $state(0);
	let dialog: HTMLDialogElement | undefined = $state();
	const prefs = loadPrefs();
	let muted = $state(prefs.muted);
	const voice = new VoiceSynth(prefs.muted, prefs.volume);
	let answer: 'tour' | 'skip' | 'done' = 'done'; // Esc and Skip end it

	const line = $derived(lines[Math.min(i, lines.length - 1)]);
	const asking = $derived(ask && i === lines.length - 1);
	const topic = $derived(asking ? 'The tour' : line.panel === 'season' ? season || 'Your first day' : 'Welcome');

	const modeMeta: Record<Mode, { label: string; note: string }> = {
		rookie: { label: 'Rookie', note: 'Guided' },
		experienced: { label: 'Experienced', note: 'Standard' },
		nuzlocke: { label: 'Nuzlocke', note: '×1.6 Turf' }
	};

	const seasonBars = $derived.by(() => {
		const t = facts?.turf;
		if (!t) return null;
		const m = t.held.magma;
		const a = t.held.aqua;
		const share = mapShare(t.share);
		return {
			m,
			a,
			mPct: share.magma,
			aPct: share.aqua
		};
	});

	// Animate the Splatoon ink bar surging in when the Season Briefing opens.
	const still = typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;
	let barFill = $state<{ m: number; a: number }>({ m: 0, a: 0 });
	let barSplash = $state<{ sides: Side[]; n: number }>({ sides: [], n: 0 });
	$effect(() => {
		const target = seasonBars;
		if (!target) return;
		if (still) {
			barFill = { m: target.mPct, a: target.aPct };
			return;
		}
		barFill = { m: 0, a: 0 };
		const id = setTimeout(() => {
			barFill = { m: target.mPct, a: target.aPct };
			const sides: Side[] = [];
			if (target.mPct > 0) sides.push('magma');
			if (target.aPct > 0) sides.push('aqua');
			if (sides.length) barSplash = { sides, n: barSplash.n + 1 };
		}, 240);
		return () => clearTimeout(id);
	});

	function end(a: typeof answer) {
		answer = a;
		dialog?.close();
	}
	// Whatever ends the scene gets the focus: a disabled bubble drops it to the page, where the game's keys listen.
	const focus = (el: HTMLElement) => el.focus();
</script>

{#snippet between()}
	{#if line.panel === 'hello' && profile}
		<div class="intel-strip" aria-label="Your run setup">
			<div class="intel-cell" data-tone={profile.side}>
				<img class="intel-ico emblem" src="/ui/{profile.side}-emblem.svg" alt="" width="28" height="28" aria-hidden="true" />
				<div class="intel-body">
					<span class="intel-k">Your Side</span>
					<strong class="intel-v">{sideName[profile.side]}</strong>
				</div>
			</div>
			<div class="intel-cell" data-tone={profile.game === 'ruby' ? 'magma' : profile.game === 'sapphire' ? 'aqua' : 'gold'}>
				<img class="intel-ico cart" src="/cartridges/{profile.game}.png" alt="" width="28" height="28" aria-hidden="true" />
				<div class="intel-body">
					<span class="intel-k">Cartridge</span>
					<strong class="intel-v">{gameName[profile.game]} <small>{cartridge[profile.game].mascot}</small></strong>
				</div>
			</div>
			{#if profile.mode}
				<div class="intel-cell" data-tone="gold">
					<img class="intel-ico mode-ico" src="/modes/{profile.mode}.webp" alt="" width="28" height="28" aria-hidden="true" />
					<div class="intel-body">
						<span class="intel-k">Mode</span>
						<strong class="intel-v">{modeMeta[profile.mode].label} <small>{modeMeta[profile.mode].note}</small></strong>
					</div>
				</div>
			{/if}
		</div>
	{:else if line.panel === 'season' && facts && seasonBars}
		<div class="season-strip" aria-label="Live turf standings: Magma {seasonBars.m} zones ({seasonBars.mPct}%), Aqua {seasonBars.a} zones ({seasonBars.aPct}%)">
			<div class="standings-row">
				<span class="s-side magma">
					<b>Magma <Odometer value={barFill.m} gain={false} />%</b>
					<small>{seasonBars.m} {seasonBars.m === 1 ? 'zone' : 'zones'}</small>
				</span>
				<span class="s-bar">
					<WarBar magma={barFill.m} aqua={barFill.a} splash={barSplash} />
				</span>
				<span class="s-side aqua">
					<b><Odometer value={barFill.a} gain={false} />% Aqua</b>
					<small>{seasonBars.a} {seasonBars.a === 1 ? 'zone' : 'zones'}</small>
				</span>
			</div>
			{#if facts.team && facts.team.roster.length > 0}
				{@const h = facts.team.handicap[facts.side]}
				<div class="standings-meta">
					<span>{facts.team.roster.length} {facts.team.roster.length === 1 ? 'Pib' : 'Pibs'} on {sideName[facts.side]}</span>
					{#if h > 1.005}
						<span class="bonus-pill">Underdog bonus ×{h.toFixed(2)}</span>
					{/if}
				</div>
			{/if}
		</div>
	{/if}
{/snippet}

{#snippet actions(last: boolean)}
	{#if last}
		{#if ask}
			<button type="button" class="button" onclick={() => end('skip')}>Skip the tour</button>
			<button type="button" class="button primary" onclick={() => end('tour')} {@attach focus}>Show me around</button>
		{:else}
			<button type="button" class="button primary" onclick={() => end('done')} {@attach focus}>Let's play</button>
		{/if}
	{/if}
{/snippet}

<HostDialogue
	{lines}
	side={profile?.side ?? facts?.side}
	moodOf={faceOf}
	{voice}
	bind:muted
	bind:i
	bind:dialog
	format={formatWelcome}
	label={ask ? 'Welcome to PPPPv3' : 'Your first season'}
	eyebrow="Welcome to Hoenn"
	{chips}
	{topic}
	gold={line.panel === 'season' || asking}
	between={(line.panel === 'hello' && profile) || (line.panel === 'season' && facts && seasonBars) ? between : undefined}
	{actions}
	onclose={() => onend(answer)}
/>

<style>
	.intel-strip {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(132px, 1fr));
		gap: 8px;
		animation: strip-in 340ms cubic-bezier(0.22, 1, 0.36, 1) 120ms both;
	}
	@keyframes strip-in {
		from {
			opacity: 0;
			transform: translateY(6px);
		}
	}
	.intel-cell {
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 7px 10px;
		border-radius: 12px;
		background: color-mix(in srgb, var(--sunk) 86%, #091019);
		border: 1px solid var(--border);
		min-width: 0;
		--tone: var(--gold);
	}
	.intel-ico {
		flex-shrink: 0;
		width: 28px;
		height: 28px;
		object-fit: contain;
	}
	.intel-ico.emblem {
		filter: drop-shadow(0 2px 6px color-mix(in srgb, var(--tone) 45%, transparent));
	}
	.intel-ico.cart {
		filter: drop-shadow(0 2px 6px rgb(0 0 0 / 0.55));
	}
	.intel-ico.mode-ico {
		object-fit: cover;
		border-radius: 7px;
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
	}
	.intel-body {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	.intel-cell[data-tone='magma'] {
		--tone: var(--magma);
		border-color: color-mix(in srgb, var(--magma) 34%, var(--border));
	}
	.intel-cell[data-tone='aqua'] {
		--tone: var(--aqua);
		border-color: color-mix(in srgb, var(--aqua) 34%, var(--border));
	}
	.intel-cell[data-tone='gold'] {
		--tone: var(--gold);
		border-color: color-mix(in srgb, var(--gold) 32%, var(--border));
	}
	.intel-k {
		font-family: var(--font-label);
		font-size: 0.62rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.intel-v {
		font-size: 0.82rem;
		font-weight: 700;
		color: color-mix(in srgb, var(--tone) 55%, var(--text));
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.intel-v small {
		font-weight: 600;
		font-size: 0.72rem;
		color: var(--muted);
	}

	.season-strip {
		display: flex;
		flex-direction: column;
		gap: 6px;
		padding: 9px 12px;
		border-radius: 12px;
		background: color-mix(in srgb, var(--sunk) 86%, #091019);
		border: 1px solid color-mix(in srgb, var(--gold) 28%, var(--border));
		animation: strip-in 320ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	.standings-row {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 12px;
	}
	.s-bar {
		--war-h: 13px;
	}
	.s-side {
		display: flex;
		flex-direction: column;
		line-height: 1.15;
		font-family: var(--font-label);
		font-size: 0.78rem;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.s-side small {
		font-family: var(--font-body, inherit);
		font-size: 0.68rem;
		font-weight: 600;
		color: var(--muted);
	}
	.s-side.magma {
		color: var(--magma-tint);
	}
	.s-side.aqua {
		align-items: flex-end;
		color: var(--aqua-tint);
	}
	.standings-meta {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		font-size: 0.74rem;
		color: var(--muted);
	}
	.bonus-pill {
		padding: 1px 7px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.66rem;
		font-weight: 700;
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 14%, transparent);
		border: 1px solid color-mix(in srgb, var(--gold) 40%, transparent);
	}
	@media (prefers-reduced-motion: reduce) {
		.intel-strip,
		.season-strip {
			animation: none;
		}
	}
</style>
