<script lang="ts">
	// The daily report (4c): Cinder (Magma) and Reef (Aqua) read last night's tick in the hosts' panel
	// (HostDialogue), then hand over the day's reward. Skip is always there; Claim on the last line,
	// after a Grand Champion's four pack buttons (4d); a season finale gets the full-body stage.
	import { tick } from 'svelte';
	import { claimReward, pickPack, reportSprite, type Report } from './api.ts';
	import { claimError, gauge, lines, moodOf, segmentLabel } from './report.ts';
	import { giftCard } from './alerts.ts';
	import { live } from './live.svelte.ts';
	import { VoiceSynth } from './voice.ts';
	import HostFullBody from './HostFullBody.svelte';
	import HostDialogue from './HostDialogue.svelte';
	import ReportGauge from './ReportGauge.svelte';

	let {
		report,
		preview = '',
		demo = false,
		onclose
	}: { report: Report; preview?: string; demo?: boolean; onclose: () => void } = $props();

	const said = $derived(lines(report));
	const finale = $derived(report.finale);
	const grand = $derived(Boolean(finale?.season.grand));
	const seasonInfo = $derived(report.season ?? null);
	let i = $state(0);
	let claiming = $state(false);
	let failed = $state(''); // the last claim's error: shown, and Claim becomes Try again
	let picked = $state(''); // the pack picked here; a picked pack leaves the next report
	let picking = $state(false);
	let dialog: HTMLDialogElement | undefined = $state();
	const voice = new VoiceSynth();
	let muted = $state(voice.isMuted());
	let fanfared = false;

	const line = $derived(said[i]);
	const war = $derived(gauge(report)); // tonight's count as the war bar, on the turf war step
	const last = $derived(i === said.length - 1);
	const onPrize = $derived(Boolean(finale?.prize) && line.segment === 'prize');
	const onTeaser = $derived(
		!finale && Boolean(seasonInfo && seasonInfo.day === 1 && seasonInfo.prizeSpecies) && line.segment === 'prize'
	);
	const isKickoff = $derived(!finale && Boolean(seasonInfo && seasonInfo.day === 1));

	const finaleBars = $derived.by(() => {
		if (!finale) return null;
		const m = Math.round(finale.season.share.magma * 100);
		const a = Math.round(finale.season.share.aqua * 100);
		const total = Math.max(1, m + a);
		return { m, a, mPct: Math.round((m / total) * 100), aPct: Math.round((a / total) * 100) };
	});

	// Confetti particles for the one-time Season Finale broadcast (pure CSS, respects reduced motion).
	const confetti = [
		{ x: 7, d: 0, dur: 4.4, c: '#ff5a36' },
		{ x: 18, d: 1.1, dur: 5.0, c: '#f2b84b' },
		{ x: 30, d: 0.5, dur: 4.2, c: '#22c7ff' },
		{ x: 43, d: 1.8, dur: 4.8, c: '#ffe07d' },
		{ x: 56, d: 0.3, dur: 4.5, c: '#ff7b54' },
		{ x: 68, d: 1.4, dur: 5.1, c: '#38bdf8' },
		{ x: 80, d: 0.8, dur: 4.3, c: '#f2b84b' },
		{ x: 92, d: 1.6, dur: 4.9, c: '#ff5a36' }
	];

	const grandConfetti = [
		...confetti,
		{ x: 13, d: 0.4, dur: 3.9, c: '#fff3b0' },
		{ x: 24, d: 1.7, dur: 4.6, c: '#c084fc' },
		{ x: 36, d: 0.9, dur: 4.1, c: '#fde047' },
		{ x: 49, d: 0.1, dur: 3.8, c: '#ffffff' },
		{ x: 62, d: 1.5, dur: 4.4, c: '#f472b6' },
		{ x: 74, d: 0.6, dur: 4.0, c: '#fde047' },
		{ x: 86, d: 1.2, dur: 4.7, c: '#38bdf8' },
		{ x: 96, d: 0.2, dur: 4.2, c: '#fff3b0' }
	];
	const playFanfare = () => (grand ? voice.grandFanfare() : voice.fanfare());

	$effect(() => {
		if (dialog && finale && !fanfared) fanfared = playFanfare(); // HostDialogue has opened it
	});

	function unlockAudio() {
		if (finale && !fanfared) {
			window.setTimeout(() => {
				if (!fanfared) fanfared = playFanfare();
			}, 30);
		}
	}

	function close() {
		dialog?.close();
	}

	// Focus on whatever ends the report: a disabled bubble drops focus to the body, where the game's
	// keys listen (input.ts ignores only keys inside the dialog).
	const focus = (el: HTMLElement) => el.focus();

	async function claim() {
		if (claiming) return; // not disabled: that too would drop focus to the game
		if (demo) {
			close();
			return;
		}
		claiming = true;
		try {
			const w = await claimReward(preview);
			live.bubble({ kind: 'gift', ...giftCard({ item: w.name, qty: w.qty }, false) });
			if (w.bonus) live.bubble({ kind: 'gift', ...giftCard({ item: w.bonus.name, qty: w.bonus.qty }, false) });
			if (w.prize) live.bubble({ kind: 'gift', ...giftCard({ item: w.prize.name, qty: 1, level: w.prize.level }, false) });
		} catch (e) {
			if ((failed = claimError(e))) { // 409: claimed already (another tab), nothing to pay twice: it closes
				claiming = false;
				return;
			}
		}
		close();
	}

	async function pick(id: string) {
		if (picking) return;
		if (demo) {
			picked = id;
			return;
		}
		picking = true;
		try {
			const p = await pickPack(id);
			picked = p.id;
			for (const m of p.mons) live.bubble({ kind: 'gift', ...giftCard({ item: m.name, qty: 1, level: 5 }, false) });
		} catch {
			picked = id; // 409: picked already (another tab)
		}
		picking = false;
		await tick(); // the pack buttons are gone: focus the footer's button, not the body (the game's keys)
		dialog?.querySelector<HTMLElement>('footer .button')?.focus();
	}
</script>

{#snippet badge()}
	{#if finale}
		<span class="event-badge" class:royal={grand}>
			<span aria-hidden="true">{grand ? '👑' : '★'}</span>
			{grand ? 'Grand Championship' : `Season ${finale.season.n} Finale`}
			<span aria-hidden="true">{grand ? '👑' : '★'}</span>
		</span>
	{:else if isKickoff && seasonInfo}
		<span class="event-badge">
			<span aria-hidden="true">✦</span>
			Season {seasonInfo.n} Kickoff
			<span aria-hidden="true">✦</span>
		</span>
	{/if}
{/snippet}

{#snippet decor()}
	{#if finale}
		<div class="confetti" aria-hidden="true">
			{#each grand ? grandConfetti : confetti as p, ci (ci)}
				<span class="spark" style:--x="{p.x}%" style:--d="{p.d}s" style:--dur="{p.dur}s" style:--c={p.c}></span>
			{/each}
		</div>
	{/if}

	{#if grand}
		<div class="grand-ribbon" aria-hidden="true">
			<span>✦</span>
			<b>PPPPv3 · Hall of Fame Coronation</b>
			<span>✦</span>
		</div>
	{/if}
{/snippet}

{#snippet stage(_: unknown, typing: boolean)}
	{#if finale && finaleBars}
		<div class="finale-stage">
			<div class="stage-host" class:on={Boolean(line.both) || line.host === 'cinder'} data-side="magma">
				<HostFullBody
					host="cinder"
					mood={moodOf(line, 'cinder')}
					speaking={(Boolean(line.both) || line.host === 'cinder') && typing}
				/>
				<span class="host-tag"><b>Cinder</b></span>
			</div>

			<div class="stage-center">
				{#if onPrize && finale.prize}
					<div class="shiny-prize">
						<span class="prize-eyebrow">★ Season {finale.season.n} Prize ★</span>
						<div class="prize-sprite-wrap">
							{#if finale.prize.species}
								<img
									class="prize-sprite"
									src={reportSprite(finale.prize.species)}
									alt={finale.prize.name}
									width="96"
									height="96"
								/>
							{:else}
								<svg class="master-ball" viewBox="0 0 64 64" width="80" height="80" aria-hidden="true">
									<circle cx="32" cy="32" r="28" fill="#f7f7fb" stroke="#1b1426" stroke-width="4" />
									<path d="M4 32 A28 28 0 0 1 60 32 Z" fill="#7c3aed" stroke="#1b1426" stroke-width="4" />
									<circle cx="19" cy="18" r="6" fill="#ec4899" />
									<circle cx="45" cy="18" r="6" fill="#ec4899" />
									<path d="M25 22 L28 13 L32 19 L36 13 L39 22" fill="none" stroke="#fff" stroke-width="2.8" stroke-linecap="round" stroke-linejoin="round" />
									<line x1="4" y1="32" x2="60" y2="32" stroke="#1b1426" stroke-width="5" />
									<circle cx="32" cy="32" r="9" fill="#fff" stroke="#1b1426" stroke-width="4" />
									<circle cx="32" cy="32" r="4" fill="#fde047" />
								</svg>
							{/if}
						</div>
						<strong class="prize-name">{finale.prize.name}</strong>
						{#if finale.prize.level}
							<span class="prize-lv">Lv {finale.prize.level} · Shiny Showcase</span>
						{:else}
							<span class="prize-lv">Draw Reward</span>
						{/if}
					</div>
				{:else if grand}
					<div class="grand-crest" data-winner={finale.season.grand}>
						<div class="crest-burst" aria-hidden="true"></div>
						<span class="crest-eyebrow">Series Finale · 5 Seasons Complete</span>
						<div class="crest-icons" aria-hidden="true">
							<span class="crown">👑</span>
							<span class="trophy grand-trophy">🏆</span>
						</div>
						<strong class="grand-headline">
							{#if finale.season.grand === 'both'}
								Magma &amp; Aqua
							{:else if finale.season.grand === 'magma'}
								Team Magma
							{:else}
								Team Aqua
							{/if}
						</strong>
						<span class="grand-sub">Grand Champions of Hoenn</span>
						<div class="season-medals" aria-label="Five seasons completed">
							{#each [1, 2, 3, 4, 5] as sn (sn)}
								<span class="medal" class:final={sn === 5}>S{sn}</span>
							{/each}
						</div>
						<div class="finale-bar" aria-label="Final map share: Magma {finaleBars.m}%, Aqua {finaleBars.a}%">
							<span class="bar-side magma">{finaleBars.m}%</span>
							<div class="bar-track">
								<div class="bar-fill magma" style:width="{finaleBars.mPct}%"></div>
								<div class="bar-fill aqua" style:width="{finaleBars.aPct}%"></div>
							</div>
							<span class="bar-side aqua">{finaleBars.a}%</span>
						</div>
					</div>
				{:else}
					<div class="finale-banner" data-winner={finale.season.winner || 'draw'}>
						<span class="trophy big" aria-hidden="true">🏆</span>
						<strong class="finale-title">
							{#if finale.season.grand === 'both'}
								Shared Grand Champions!
							{:else if finale.season.grand}
								{finale.season.grand === 'magma' ? 'Team Magma' : 'Team Aqua'} · Grand Champion!
							{:else if finale.season.winner}
								{finale.season.winner === 'magma' ? 'Team Magma' : 'Team Aqua'} wins Season {finale.season.n}
							{:else}
								Season {finale.season.n} · Dead Heat Draw
							{/if}
						</strong>
						<div class="finale-bar" aria-label="Final map share: Magma {finaleBars.m}%, Aqua {finaleBars.a}%">
							<span class="bar-side magma">{finaleBars.m}%</span>
							<div class="bar-track">
								<div class="bar-fill magma" style:width="{finaleBars.mPct}%"></div>
								<div class="bar-fill aqua" style:width="{finaleBars.aPct}%"></div>
							</div>
							<span class="bar-side aqua">{finaleBars.a}%</span>
						</div>
					</div>
				{/if}
			</div>

			<div class="stage-host" class:on={Boolean(line.both) || line.host === 'reef'} data-side="aqua">
				<HostFullBody
					host="reef"
					mood={moodOf(line, 'reef')}
					speaking={(Boolean(line.both) || line.host === 'reef') && typing}
				/>
				<span class="host-tag"><b>Reef</b></span>
			</div>
		</div>
	{/if}
{/snippet}

{#snippet center()}
	{#if seasonInfo?.prizeSpecies}
		<div class="mystery-spotlight">
			<div class="mystery-aura" aria-hidden="true"></div>
			<div class="mystery-rays" aria-hidden="true"></div>
			<img
				class="mystery-sil"
				src={reportSprite(seasonInfo.prizeSpecies)}
				alt="Mystery Season {seasonInfo.n} prize silhouette"
				width="104"
				height="104"
			/>
			<span class="mystery-q" aria-hidden="true">?</span>
			<span class="mystery-label">Who's that Pokémon?</span>
		</div>
	{/if}
{/snippet}

{#snippet between()}
	{#if war && line.segment === 'war'}<ReportGauge {...war} />{/if}
	{#if line.facts?.length}
		<ul class="facts" aria-label="The numbers">
			{#each line.facts as x (x.text)}<li data-side={x.side} data-tone={x.tone}>{x.text}</li>{/each}
		</ul>
	{/if}
{/snippet}

{#snippet below()}
	{#if last && report.pack && !picked}
		<div class="packs" class:grand-packs={grand} role="group" aria-label="Grand Champion packs: pick one">
			{#each report.pack.packs as p (p.id)}
				<button type="button" class="pack" data-side={report.side} aria-disabled={picking} onclick={() => pick(p.id)}>
					<div class="pack-sprites" aria-hidden="true">
						{#each p.mons as m (m.species)}
							<img src={reportSprite(m.species)} alt="" width="44" height="44" />
						{/each}
					</div>
					<b>{p.name}</b>
					<small>{p.mons.map((m) => m.name).join(' · ')} · Lv 5</small>
				</button>
			{/each}
		</div>
	{/if}
{/snippet}

{#snippet actions(end: boolean)}
	{#if line.href}<a class="button" href={line.href} onclick={close}>Open map</a>{/if}
	{#if end}
		{#if report.reward.claimed}
			<button type="button" class="button" onclick={close} {@attach focus}>Claimed · Done</button>
		{:else}
			<button type="button" class="button primary" aria-disabled={claiming} onclick={claim} {@attach focus}>{failed ? 'Try again' : 'Claim reward'}</button>
		{/if}
	{/if}
{/snippet}

{#snippet after()}
	{#if failed}<p class="failed" role="alert">{failed}</p>{/if}
{/snippet}

<HostDialogue
	lines={said}
	side={report.side}
	{moodOf}
	{voice}
	bind:muted
	bind:i
	bind:dialog
	label={grand ? 'Grand Championship finale' : finale ? `Season ${finale.season.n} finale` : "Today's report"}
	eyebrow="Hoenn tonight"
	chips={seasonInfo ? [`S${seasonInfo.n} · Day ${seasonInfo.day}/${seasonInfo.totalDays}`] : []}
	topic={segmentLabel[line.segment]}
	gold={['reward', 'finale', 'prize', 'season'].includes(line.segment)}
	variant={grand ? 'grand' : finale ? 'finale' : ''}
	badge={finale || isKickoff ? badge : undefined}
	{decor}
	stage={finale ? stage : undefined}
	center={onTeaser && seasonInfo?.prizeSpecies ? center : undefined}
	{between}
	{below}
	{actions}
	{after}
	onunlock={unlockAudio}
	{onclose}
/>

<style>
	/* The night's numbers, beside the words. */
	.facts {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 0.4rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.facts li {
		padding: 0.25rem 0.7rem;
		border: 1px solid var(--border-strong);
		border-radius: 999px;
		background: var(--sunk);
		font-size: 0.82rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	.facts [data-side] {
		border-color: color-mix(in srgb, var(--accent) 55%, transparent);
		color: var(--accent-tint);
	}
	.facts [data-tone='gold'] {
		border-color: color-mix(in srgb, var(--gold) 55%, transparent);
		color: var(--gold);
	}
	.facts [data-tone='up'] {
		color: var(--ok);
	}
	.facts [data-tone='down'] {
		color: var(--magma-tint);
	}
	.grand-ribbon {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 10px;
		margin: -6px -6px 0;
		padding: 6px 14px;
		border-radius: 12px;
		background: linear-gradient(90deg, transparent, rgb(253 224 71 / 0.22) 25%, rgb(253 224 71 / 0.3) 50%, rgb(253 224 71 / 0.22) 75%, transparent);
		border-top: 1px solid rgb(253 224 71 / 0.35);
		border-bottom: 1px solid rgb(253 224 71 / 0.35);
		color: #fef08a;
		font-family: var(--font-label);
		font-size: 0.72rem;
		letter-spacing: 0.14em;
		text-transform: uppercase;
	}

	.confetti {
		position: absolute;
		inset: 0;
		overflow: hidden;
		border-radius: inherit;
		pointer-events: none;
		z-index: 0;
	}
	.spark {
		position: absolute;
		top: -12px;
		left: var(--x);
		width: 8px;
		height: 12px;
		border-radius: 2px;
		background: var(--c);
		opacity: 0;
		animation: fall var(--dur) linear var(--d) infinite;
	}
	@keyframes fall {
		0% {
			transform: translateY(0) rotate(0deg) scale(0.9);
			opacity: 0;
		}
		10% {
			opacity: 0.78;
		}
		85% {
			opacity: 0.55;
		}
		100% {
			transform: translateY(420px) rotate(320deg) scale(0.8);
			opacity: 0;
		}
	}

	.event-badge {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 3px 11px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.72rem;
		font-weight: 800;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: #211504;
		background: linear-gradient(110deg, #f2b84b 0%, #fff0b8 48%, #f2b84b 100%);
		background-size: 200% 100%;
		box-shadow: 0 3px 14px -4px rgb(242 184 75 / 0.75);
		animation: sheen 3.2s ease-in-out infinite;
	}
	@keyframes sheen {
		0%,
		100% {
			background-position: 0% 50%;
		}
		50% {
			background-position: 100% 50%;
		}
	}
	.finale-stage {
		display: grid;
		grid-template-columns: minmax(136px, 184px) minmax(0, 1fr) minmax(136px, 184px);
		align-items: end;
		gap: 10px;
		padding: 12px 10px 6px;
		border-radius: 18px;
		background:
			radial-gradient(ellipse 46% 65% at 18% 10%, rgb(255 90 54 / 0.2), transparent 70%),
			radial-gradient(ellipse 46% 65% at 82% 10%, rgb(34 199 255 / 0.2), transparent 70%),
			radial-gradient(ellipse 70% 45% at 50% 100%, rgb(242 184 75 / 0.16), transparent 70%),
			color-mix(in srgb, var(--sunk) 84%, #090d14);
		border: 1px solid color-mix(in srgb, var(--gold) 36%, var(--border-strong));
	}
	.stage-host {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		opacity: 0.72;
		transform: scale(0.95);
		transition:
			opacity 180ms ease,
			transform 220ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	.stage-host.on {
		opacity: 1;
		transform: scale(1.03);
	}
	.host-tag {
		display: inline-flex;
		align-items: baseline;
		gap: 5px;
		padding: 2px 9px;
		border-radius: 999px;
		font-size: 0.8rem;
		color: var(--muted);
		background: var(--panel);
		border: 1px solid var(--border-strong);
	}
	/* Above the confetti (the panel's own parts are, in HostDialogue). */
	.grand-ribbon,
	.finale-stage,
	.packs,
	.failed {
		position: relative;
		z-index: 1;
	}
	.stage-host[data-side='magma'] .host-tag b {
		color: var(--magma-tint);
	}
	.stage-host[data-side='aqua'] .host-tag b {
		color: var(--aqua-tint);
	}
	.stage-center {
		align-self: center;
		display: flex;
		flex-direction: column;
		justify-content: center;
	}

	/* Shiny holographic prize showcase */
	.shiny-prize {
		position: relative;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		padding: 16px 14px;
		border-radius: 16px;
		text-align: center;
		background:
			radial-gradient(circle at 50% 35%, rgb(255 244 184 / 0.25), transparent 62%),
			linear-gradient(145deg, rgb(242 184 75 / 0.22), rgb(168 85 247 / 0.16) 52%, rgb(56 189 248 / 0.2));
		border: 2px solid color-mix(in srgb, var(--gold) 82%, #fff);
		box-shadow:
			0 12px 34px -10px rgb(242 184 75 / 0.55),
			0 0 24px -6px rgb(255 232 140 / 0.45) inset;
	}
	.shiny-prize::after {
		content: '';
		position: absolute;
		inset: -40% -80%;
		background: linear-gradient(
			115deg,
			transparent 38%,
			rgb(255 255 255 / 0.32) 48%,
			rgb(255 234 150 / 0.45) 52%,
			transparent 62%
		);
		animation: holo 3.4s ease-in-out infinite;
		pointer-events: none;
	}
	@keyframes holo {
		0% {
			transform: translateX(-45%);
		}
		50%,
		100% {
			transform: translateX(45%);
		}
	}
	.prize-eyebrow {
		font-family: var(--font-label);
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #ffe999;
	}
	.prize-sprite-wrap {
		position: relative;
		width: 104px;
		height: 104px;
		display: grid;
		place-items: center;
		border-radius: 50%;
		background: radial-gradient(circle, rgb(255 240 165 / 0.35), transparent 72%);
	}
	.prize-sprite,
	.master-ball {
		image-rendering: pixelated;
		filter: drop-shadow(0 0 14px rgb(255 224 102 / 0.85)) drop-shadow(0 6px 10px rgb(0 0 0 / 0.5));
		animation: prize-float 2.4s ease-in-out infinite;
	}
	@keyframes prize-float {
		0%,
		100% {
			transform: translateY(0) scale(1);
		}
		50% {
			transform: translateY(-6px) scale(1.06);
		}
	}
	.prize-name {
		font-size: 1.2rem;
		font-weight: 800;
		letter-spacing: 0.01em;
		color: #fff6cc;
		text-shadow: 0 2px 10px rgb(242 184 75 / 0.6);
	}
	.prize-lv {
		padding: 2px 10px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		color: #211504;
		background: linear-gradient(90deg, #f2b84b, #fff0b8);
	}

	/* Day 1 "Who's That Pokémon?" open-stage spotlight between Cinder & Reef (no nested card!) */
	.mystery-spotlight {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
		padding: 4px 0;
		animation: mystery-pop 280ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	@keyframes mystery-pop {
		from {
			opacity: 0;
			transform: scale(0.75) translateY(8px);
		}
		to {
			opacity: 1;
			transform: scale(1) translateY(0);
		}
	}
	.mystery-aura {
		position: absolute;
		width: 148px;
		height: 148px;
		border-radius: 50%;
		background: radial-gradient(circle, rgb(253 224 71 / 0.38) 0%, rgb(245 158 11 / 0.14) 48%, transparent 72%);
		pointer-events: none;
	}
	.mystery-rays {
		position: absolute;
		width: 144px;
		height: 144px;
		border-radius: 50%;
		background: repeating-conic-gradient(
			from 0deg,
			rgb(253 224 71 / 0.14) 0deg 14deg,
			transparent 14deg 28deg
		);
		mask-image: radial-gradient(circle, #000 18%, transparent 70%);
		-webkit-mask-image: radial-gradient(circle, #000 18%, transparent 70%);
		animation: spin-burst 20s linear infinite;
		pointer-events: none;
	}
	.mystery-sil {
		position: relative;
		z-index: 1;
		image-rendering: pixelated;
		filter: brightness(0) drop-shadow(0 0 14px rgb(253 224 71 / 0.92)) drop-shadow(0 8px 12px rgb(0 0 0 / 0.65));
		animation: prize-float 2.6s ease-in-out infinite;
	}
	.mystery-q {
		position: absolute;
		z-index: 2;
		top: 6px;
		right: 16px;
		font-family: var(--font-label);
		font-weight: 900;
		font-size: 1.4rem;
		line-height: 1;
		color: #fde047;
		text-shadow: 0 2px 10px rgb(0 0 0 / 0.9), 0 0 12px rgb(253 224 71 / 0.8);
	}
	.mystery-label {
		position: relative;
		z-index: 1;
		font-family: var(--font-label);
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #fef08a;
		text-align: center;
		text-shadow: 0 2px 10px rgb(0 0 0 / 0.85);
	}

	.event-badge.royal {
		background: linear-gradient(110deg, #f59e0b 0%, #fef08a 35%, #ffffff 50%, #fef08a 65%, #f59e0b 100%);
		background-size: 220% 100%;
		box-shadow:
			0 4px 18px -3px rgb(253 224 71 / 0.9),
			0 0 0 1px rgb(255 255 255 / 0.5) inset;
	}
	.grand-crest {
		position: relative;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		align-items: center;
		text-align: center;
		gap: 8px;
		padding: 18px 16px 14px;
		border-radius: 16px;
		background:
			radial-gradient(circle at 50% 30%, rgb(253 224 71 / 0.28), transparent 60%),
			linear-gradient(160deg, rgb(34 24 58 / 0.94), rgb(18 22 38 / 0.96));
		border: 2px solid color-mix(in srgb, #fde047 85%, #fff);
		box-shadow:
			0 16px 42px -12px rgb(253 224 71 / 0.55),
			0 0 28px -8px rgb(168 85 247 / 0.45) inset;
	}
	.crest-burst {
		position: absolute;
		inset: -60%;
		background: repeating-conic-gradient(
			from 0deg,
			rgb(253 224 71 / 0.09) 0deg 12deg,
			transparent 12deg 24deg
		);
		animation: spin-burst 26s linear infinite;
		pointer-events: none;
	}
	@keyframes spin-burst {
		to {
			transform: rotate(360deg);
		}
	}
	.grand-crest > :not(.crest-burst) {
		position: relative;
		z-index: 1;
	}
	.crest-eyebrow {
		font-family: var(--font-label);
		font-size: 0.66rem;
		font-weight: 800;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: #fde68a;
	}
	.crest-icons {
		display: flex;
		flex-direction: column;
		align-items: center;
		line-height: 1;
		margin-top: 2px;
	}
	.crown {
		font-size: 1.55rem;
		margin-bottom: -4px;
		filter: drop-shadow(0 0 12px rgb(253 224 71 / 0.9));
		animation: prize-float 2.2s ease-in-out infinite;
	}
	.grand-trophy {
		font-size: 2.35rem;
		filter: drop-shadow(0 4px 16px rgb(253 224 71 / 0.85));
	}
	.grand-headline {
		font-family: var(--font-label);
		font-size: 1.4rem;
		font-weight: 900;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		background: linear-gradient(180deg, #ffffff 0%, #fef08a 45%, #f59e0b 100%);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		filter: drop-shadow(0 2px 10px rgb(245 158 11 / 0.45));
	}
	.grand-sub {
		font-size: 0.78rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #e9d5ff;
	}
	.season-medals {
		display: flex;
		gap: 6px;
		margin: 2px 0;
	}
	.medal {
		padding: 2px 8px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.68rem;
		font-weight: 800;
		color: #fde68a;
		background: rgb(253 224 71 / 0.14);
		border: 1px solid rgb(253 224 71 / 0.45);
	}
	.medal.final {
		color: #211504;
		background: linear-gradient(90deg, #f59e0b, #fef08a);
		border-color: #fff;
		box-shadow: 0 0 10px rgb(253 224 71 / 0.7);
	}

	.finale-banner {
		display: flex;
		flex-direction: column;
		align-items: center;
		text-align: center;
		gap: 10px;
		padding: 16px 14px;
		border-radius: 14px;
		background:
			linear-gradient(135deg, rgb(242 184 75 / 0.16), rgb(255 90 54 / 0.08) 50%, rgb(34 199 255 / 0.12));
		border: 1px solid color-mix(in srgb, var(--gold) 50%, var(--border-strong));
	}
	.trophy {
		font-size: 1.15rem;
		filter: drop-shadow(0 2px 6px rgb(242 184 75 / 0.6));
	}
	.trophy.big {
		font-size: 2rem;
	}
	.finale-title {
		font-family: var(--font-label);
		font-size: 0.94rem;
		letter-spacing: 0.02em;
		color: var(--gold);
	}
	.finale-bar {
		width: 100%;
		display: grid;
		grid-template-columns: auto 1fr auto;
		align-items: center;
		gap: 8px;
	}
	.bar-side {
		font-size: 0.78rem;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
	}
	.bar-side.magma {
		color: var(--magma-tint);
	}
	.bar-side.aqua {
		color: var(--aqua-tint);
	}
	.bar-track {
		height: 10px;
		border-radius: 999px;
		overflow: hidden;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		display: flex;
	}
	.bar-fill.magma {
		background: linear-gradient(90deg, #ff7b54, #e53e3e);
	}
	.bar-fill.aqua {
		background: linear-gradient(90deg, #0095d9, #38d6ff);
	}
	.packs {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(165px, 1fr));
		gap: 10px;
	}
	.pack {
		min-height: 86px;
		padding: 12px 12px 10px;
		border-radius: 14px;
		border: 2px solid var(--accent);
		background: color-mix(in srgb, var(--accent) 14%, var(--raised));
		color: var(--text);
		text-align: center;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		cursor: pointer;
		transition:
			transform 150ms cubic-bezier(0.34, 1.56, 0.64, 1),
			border-color 150ms ease,
			box-shadow 150ms ease;
	}
	.grand-packs .pack {
		border-color: color-mix(in srgb, #fde047 68%, var(--accent));
		background:
			radial-gradient(circle at 50% 25%, rgb(253 224 71 / 0.16), transparent 65%),
			color-mix(in srgb, var(--accent) 14%, #151828);
	}
	.pack:hover {
		transform: translateY(-3px);
		border-color: #fde047;
		box-shadow: 0 10px 24px -8px rgb(253 224 71 / 0.45);
	}
	.pack-sprites {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 2px;
		min-height: 44px;
	}
	.pack-sprites img {
		image-rendering: pixelated;
		filter: drop-shadow(0 3px 6px rgb(0 0 0 / 0.6));
	}
	.pack b {
		font-family: var(--font-label);
		font-size: 12px;
		color: #fef08a;
	}
	.pack small {
		font-size: 0.74rem;
		color: var(--text-2);
	}

	.failed {
		margin: 0;
		color: var(--alert);
		font-size: 0.85rem;
		font-weight: 600;
	}

	@media (max-width: 767px) {
		.finale-stage {
			grid-template-columns: 1fr 1fr;
			gap: 8px;
			padding: 10px 8px 8px;
		}
		.stage-center {
			grid-column: 1 / -1;
			order: -1;
		}
		.stage-host {
			width: 100%;
			max-width: 126px;
			justify-self: center;
		}
		.mystery-spotlight {
			grid-column: 1 / -1;
			order: -1;
		}
	}
	/* A phone on its side: the hosts, their line and Next on one screen. */
	@media (max-height: 500px) {
		.finale-stage {
			padding-block: 8px;
		}
		.stage-host {
			width: 96px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.spark,
		.event-badge,
		.shiny-prize::after,
		.prize-sprite,
		.master-ball,
		.mystery-spotlight,
		.mystery-rays,
		.mystery-sil,
		.crest-burst,
		.crown {
			animation: none;
		}
		.confetti {
			display: none;
		}
	}
</style>
