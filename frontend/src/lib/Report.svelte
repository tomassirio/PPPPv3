<script lang="ts">
	// The daily report (4c): a centered broadcast modal over a blurred backdrop where Cinder (Magma)
	// and Reef (Aqua) read last night's tick, then hand over the day's reward. The bubble is a
	// button: a tap, a click, Space or Enter advances (a native dialog: the game's keys ignore it).
	// Skip is always there; Claim on the last line, after a Grand Champion's four pack buttons (4d).
	// Height from CSS dvh, never JS.
	import { tick } from 'svelte';
	import { claimReward, pickPack, reportSprite, type Report } from './api.ts';
	import { claimError, formatLine, hostName, lines, moodOf, segmentLabel, type Host, type Mood, type Token } from './report.ts';
	import { giftCard } from './alerts.ts';
	import { live } from './live.svelte.ts';
	import { loadPrefs } from './prefs.ts';
	import { VoiceSynth } from './voice.ts';
	import HostPortrait from './HostPortrait.svelte';
	import HostFullBody from './HostFullBody.svelte';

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
	let shown = $state(0);
	let claiming = $state(false);
	let failed = $state(''); // the last claim's error: shown, and Claim becomes Try again
	let picked = $state(''); // the pack picked here; a picked pack leaves the next report
	let picking = $state(false);
	let dialog: HTMLDialogElement | undefined = $state();
	const initPrefs = loadPrefs();
	let muted = $state(initPrefs.muted);
	const voice = new VoiceSynth(initPrefs.muted, initPrefs.volume);
	let fanfared = false;

	const line = $derived(said[i]);
	const speakerMood = $derived(moodOf(line, line.host));
	const tokens = $derived(formatLine(line.text));
	const last = $derived(i === said.length - 1);
	const typing = $derived(shown < line.text.length);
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

	// Slice formatted tokens to the current typewriter position and tag each word with a stable
	// stagger index so kinetic text animations can follow the speaker's emotion cleanly.
	type AnimChunk = { kind: Token['kind']; parts: { text: string; wi: number }[] };
	const visibleChunks = $derived.by((): AnimChunk[] => {
		let left = shown;
		let wi = 0;
		const out: AnimChunk[] = [];
		for (const tok of tokens) {
			if (left <= 0) break;
			const slice = tok.text.length <= left ? tok.text : tok.text.slice(0, left);
			left -= slice.length;
			const parts = slice.split(/(\s+)/).filter(Boolean).map((text) => ({
				text,
				wi: /^\s+$/.test(text) ? -1 : wi++
			}));
			out.push({ kind: tok.kind, parts });
		}
		return out;
	});

	const moodCadence: Record<Mood, number> = {
		hyped: 19,
		shocked: 16,
		happy: 25,
		smug: 31,
		salty: 35
	};

	$effect(() => {
		dialog?.showModal();
		voice.unlock();
		if (finale && !fanfared) fanfared = playFanfare();
		return () => voice.close();
	});

	function unlockAudio() {
		voice.unlock();
		if (finale && !fanfared) {
			window.setTimeout(() => {
				if (!fanfared) fanfared = playFanfare();
			}, 30);
		}
	}

	function toggleMute() {
		muted = !muted;
		voice.setMuted(muted);
		if (!muted) voice.unlock();
	}

	// Typewriter reveal per line synced to Undertale/Animal Crossing voice blips; instant under reduced motion.
	$effect(() => {
		const text = line.text;
		const host = line.host;
		const duet = line.duet;
		const both = Boolean(line.both);
		const mood = moodOf(line, host);
		const total = text.length;
		if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			shown = total;
			return;
		}
		shown = 0;
		let step = 0;
		const id = window.setInterval(() => {
			const cur = shown;
			const nextShown = Math.min(total, cur + 2);
			const ch = text[cur] ?? text[nextShown - 1] ?? '';
			shown = nextShown;
			step++;
			if (step % 2 === 1 && ch) {
				if (duet) voice.speakChar(cur <= duet[0].length ? 'cinder' : 'reef', mood, ch);
				else if (both) voice.speakBoth(mood, ch);
				else voice.speakChar(host, mood, ch);
			}
			if (shown >= total) window.clearInterval(id);
		}, moodCadence[mood]);
		return () => window.clearInterval(id);
	});

	function close() {
		dialog?.close();
	}

	function advance() {
		unlockAudio();
		if (typing) {
			shown = line.text.length;
			return;
		}
		if (!last) i = Math.min(i + 1, said.length - 1);
	}

	function next() {
		unlockAudio();
		i = Math.min(i + 1, said.length - 1);
	}

	function prev() {
		unlockAudio();
		i = Math.max(i - 1, 0);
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

{#snippet portrait(host: Host)}
	{@const active = Boolean(line.both) || line.host === host}
	{@const side = host === 'cinder' ? 'magma' : 'aqua'}
	<div class="host" class:on={active} data-side={side}>
		<div class="frame">
			<HostPortrait {host} mood={moodOf(line, host)} {active} speaking={active && typing} />
		</div>
		<span class="host-tag"><b>{hostName[host]}</b></span>
	</div>
{/snippet}

<dialog
	class="report"
	class:finale-mode={Boolean(finale)}
	class:grand-mode={grand}
	bind:this={dialog}
	aria-label={grand ? 'Grand Championship finale' : finale ? `Season ${finale.season.n} finale` : "Today's report"}
	onclose={onclose}
	onpointerdown={unlockAudio}
	onkeydown={unlockAudio}
>
	<div class="card" class:finale={Boolean(finale)} class:grand={grand} data-host={line.both ? 'both' : line.host}>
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

		<header>
			<div class="head-left">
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
				{:else}
					<span class="label">Hoenn tonight</span>
					{#if seasonInfo}
						<span class="season-pill">S{seasonInfo.n} · Day {seasonInfo.day}/{seasonInfo.totalDays}</span>
					{/if}
				{/if}
				<span class="seg-pill" data-seg={line.segment}>{segmentLabel[line.segment]}</span>
			</div>
			<div class="head-actions">
				<button
					type="button"
					class="icon-btn"
					aria-label={muted ? 'Unmute host voices' : 'Mute host voices'}
					aria-pressed={muted}
					title={muted ? 'Unmute voices' : 'Mute voices'}
					onclick={toggleMute}
				>
					{muted ? '🔇' : '🔊'}
				</button>
				<button type="button" class="skip" onclick={close}>Skip</button>
			</div>
		</header>

		<div class="progress" role="tablist" aria-label="Report progress">
			{#each said as _, idx (idx)}
				<button
					type="button"
					class="pip"
					class:done={idx < i}
					class:now={idx === i}
					aria-label="Line {idx + 1} of {said.length}"
					aria-current={idx === i ? 'step' : undefined}
					onclick={() => {
						unlockAudio();
						i = idx;
					}}
				></button>
			{/each}
		</div>

		{#if finale && finaleBars}
			<!-- Remarkable Full-Stage Season Finale Broadcast: Full-body Cinder & Reef + Center Showcase -->
			<div class="finale-stage">
				<div class="stage-host" class:on={Boolean(line.both) || line.host === 'cinder'} data-side="magma">
					<HostFullBody
						host="cinder"
						mood={moodOf(line, 'cinder')}
						active={Boolean(line.both) || line.host === 'cinder'}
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
						active={Boolean(line.both) || line.host === 'reef'}
						speaking={(Boolean(line.both) || line.host === 'reef') && typing}
					/>
					<span class="host-tag"><b>Reef</b></span>
				</div>
			</div>
		{:else}
			<div class="hosts" class:with-mystery={onTeaser && Boolean(seasonInfo?.prizeSpecies)}>
				{@render portrait('cinder')}
				{#if onTeaser && seasonInfo?.prizeSpecies}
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
				{@render portrait('reef')}
			</div>
		{/if}

		<!-- svelte-ignore a11y_autofocus -->
		<button
			type="button"
			class="say"
			data-host={line.both ? 'both' : line.host}
			data-mood={speakerMood}
			autofocus
			disabled={last && !typing}
			onclick={advance}
		>
			<span class="pointer" aria-hidden="true"></span>
			<span class="say-head">
				{#if line.both}
					<b class="both-names"><span class="n-cinder">Cinder</span> &amp; <span class="n-reef">Reef</span></b>
				{:else}
					<b>{hostName[line.host]}</b>
				{/if}
			</span>
			{#if line.duet}
				{@const cText = line.duet[0].slice(0, shown)}
				{@const rText = shown > line.duet[0].length + 1 ? line.duet[1].slice(0, shown - line.duet[0].length - 1) : ''}
				<span class="duet-signoff say-text" data-mood={speakerMood}>
					<span class="duet-cinder">
						{#each cText.split(/(\s+)/).filter(Boolean) as word, wi (wi)}
							{#if /^\s+$/.test(word)}{word}{:else}<span class="w" style:--wi={wi}>{word}</span>{/if}
						{/each}
					</span>
					{#if rText}
						<span class="duet-reef">
							{#each rText.split(/(\s+)/).filter(Boolean) as word, wi (wi)}
								{#if /^\s+$/.test(word)}{word}{:else}<span class="w" style:--wi={wi + 4}>{word}</span>{/if}
							{/each}
						</span>
					{/if}
				</span>
			{:else}
				<span class="say-text" data-mood={speakerMood}>
					{#each visibleChunks as chunk, ci (ci)}
						{#if chunk.kind === 'plain'}
							{#each chunk.parts as p, pi (pi)}
								{#if p.wi < 0}{p.text}{:else}<span class="w" style:--wi={p.wi}>{p.text}</span>{/if}
							{/each}
						{:else}
							<span class="tok tok-{chunk.kind}">
								{#each chunk.parts as p, pi (pi)}
									{#if p.wi < 0}{p.text}{:else}<span class="w" style:--wi={p.wi}>{p.text}</span>{/if}
								{/each}
							</span>
						{/if}
					{/each}
				</span>
			{/if}
			{#if line.hint && !typing}
				<span class="say-hint">“{line.hint}”</span>
			{/if}
			{#if !last || typing}<small class="hint" aria-hidden="true">{typing ? 'Tap to finish' : 'Tap or Space ▼'}</small>{/if}
		</button>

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

		<footer>
			<span class="dots" aria-hidden="true">{i + 1} / {said.length}</span>
			{#if i > 0}
				<button type="button" class="button nav-btn" aria-label="Previous line" onclick={prev}>‹ Back</button>
			{/if}
			{#if line.href}<a class="button" href={line.href} onclick={close}>Open map</a>{/if}
			{#if last}
				{#if report.reward.claimed}
					<button type="button" class="button" onclick={close} {@attach focus}>Claimed · Done</button>
				{:else}
					<button type="button" class="button primary" aria-disabled={claiming} onclick={claim} {@attach focus}>{failed ? 'Try again' : 'Claim reward'}</button>
				{/if}
			{:else}
				<button type="button" class="button nav-btn" onclick={next}>Next →</button>
			{/if}
		</footer>
		{#if failed}<p class="failed" role="alert">{failed}</p>{/if}
	</div>
</dialog>

<style>
	.report {
		margin: 0;
		padding: 12px;
		box-sizing: border-box;
		width: 100vw;
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		border: 0;
		background: transparent;
		color: var(--text);
	}
	.report[open] {
		display: grid;
		place-items: center;
	}
	.report::backdrop {
		background: rgb(6 10 14 / 0.62);
		backdrop-filter: blur(12px) saturate(0.8);
		-webkit-backdrop-filter: blur(12px) saturate(0.8);
	}

	.card {
		position: relative;
		box-sizing: border-box;
		width: min(560px, 100%);
		max-height: calc(100dvh - 24px);
		overflow-y: auto;
		padding: 18px 20px max(18px, env(safe-area-inset-bottom));
		border-radius: 20px;
		background:
			radial-gradient(ellipse 90% 45% at 50% 0%, color-mix(in srgb, var(--host-c) 14%, transparent), transparent 70%),
			var(--panel);
		border: 1px solid color-mix(in srgb, var(--host-c) 45%, var(--border-strong));
		box-shadow:
			0 28px 70px -18px rgb(0 0 0 / 0.85),
			0 0 0 1px rgb(255 255 255 / 0.04) inset;
		display: flex;
		flex-direction: column;
		gap: 14px;
		animation: pop var(--in);
		--host-c: var(--magma);
	}
	.card[data-host='reef'] {
		--host-c: var(--aqua);
	}
	.card.finale {
		width: min(760px, 100%);
		background:
			radial-gradient(ellipse 100% 55% at 50% -8%, rgb(242 184 75 / 0.26), transparent 68%),
			radial-gradient(ellipse 65% 40% at 15% 45%, rgb(255 90 54 / 0.14), transparent 72%),
			radial-gradient(ellipse 65% 40% at 85% 45%, rgb(34 199 255 / 0.14), transparent 72%),
			var(--panel);
		border: 2px solid color-mix(in srgb, var(--gold) 78%, #fff);
		box-shadow:
			0 32px 84px -16px rgb(0 0 0 / 0.92),
			0 0 48px -12px rgb(242 184 75 / 0.5),
			0 0 0 1px rgb(255 224 125 / 0.3) inset;
	}
	.card.grand {
		width: min(860px, 100%);
		background:
			radial-gradient(ellipse 110% 60% at 50% -10%, rgb(253 224 71 / 0.34), transparent 62%),
			radial-gradient(ellipse 75% 48% at 15% 40%, rgb(255 90 54 / 0.22), transparent 68%),
			radial-gradient(ellipse 75% 48% at 85% 40%, rgb(56 189 248 / 0.22), transparent 68%),
			radial-gradient(ellipse 80% 45% at 50% 105%, rgb(168 85 247 / 0.24), transparent 70%),
			linear-gradient(180deg, #161426 0%, #0e131d 100%);
		border: 2.5px solid #fde047;
		box-shadow:
			0 38px 100px -12px rgb(0 0 0 / 0.96),
			0 0 68px -10px rgb(253 224 71 / 0.62),
			0 0 0 4px rgb(242 184 75 / 0.18),
			0 0 0 1px rgb(255 245 190 / 0.48) inset;
	}
	.report.finale-mode::backdrop {
		background: radial-gradient(circle at 50% 35%, rgb(38 28 10 / 0.72), rgb(6 10 14 / 0.82));
		backdrop-filter: blur(14px) saturate(1.1);
		-webkit-backdrop-filter: blur(14px) saturate(1.1);
	}
	.report.grand-mode::backdrop {
		background:
			radial-gradient(circle at 50% 25%, rgb(92 58 14 / 0.72), rgb(18 10 34 / 0.84) 55%, rgb(5 7 12 / 0.92));
		backdrop-filter: blur(18px) saturate(1.3);
		-webkit-backdrop-filter: blur(18px) saturate(1.3);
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
	.card > :not(.confetti) {
		position: relative;
		z-index: 1;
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

	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(10px) scale(0.97);
		}
	}

	header,
	footer {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	header {
		justify-content: space-between;
	}
	.head-left,
	.head-actions {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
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
	.icon-btn {
		min-width: 36px;
		min-height: 36px;
		padding: 0 8px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		font-size: 0.92rem;
		display: grid;
		place-items: center;
		cursor: pointer;
	}
	.icon-btn[aria-pressed='true'] {
		opacity: 0.65;
	}

	.season-pill {
		padding: 2px 8px;
		border-radius: 999px;
		font-family: var(--font-label);
		font-size: 0.7rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		background: color-mix(in srgb, var(--gold) 14%, var(--sunk));
		border: 1px solid color-mix(in srgb, var(--gold) 45%, var(--border));
		color: var(--gold);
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
		font-size: 0.72rem;
		background: var(--panel);
		border: 1px solid var(--border-strong);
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
	.hosts.with-mystery {
		grid-template-columns: minmax(0, 1fr) minmax(130px, 168px) minmax(0, 1fr);
		align-items: center;
	}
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
	.seg-pill {
		padding: 2px 9px;
		border-radius: 999px;
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.02em;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		color: var(--text-2);
	}
	.seg-pill[data-seg='reward'],
	.seg-pill[data-seg='finale'],
	.seg-pill[data-seg='prize'],
	.seg-pill[data-seg='season'] {
		color: var(--gold);
		border-color: color-mix(in srgb, var(--gold) 45%, var(--border));
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
	}
	.skip {
		min-height: 36px;
		padding: 0 13px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
		font-size: 0.8rem;
	}

	.progress {
		display: flex;
		gap: 5px;
	}
	.pip {
		flex: 1;
		height: 5px;
		min-height: 0;
		padding: 0;
		border: 0;
		border-radius: 999px;
		background: var(--border);
		cursor: pointer;
		transition: background 150ms ease;
	}
	.pip.done {
		background: color-mix(in srgb, var(--host-c) 55%, var(--border));
	}
	.pip.now {
		background: var(--host-c);
	}

	.hosts {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		padding: 4px 0 0;
	}
	.host {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		opacity: 0.52;
		transform: translateY(5px) scale(0.94);
		transition: opacity 220ms ease, transform 240ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.host.on {
		opacity: 1;
		transform: translateY(0) scale(1.03);
	}
	.frame {
		width: clamp(104px, 28vw, 146px);
		aspect-ratio: 1;
		border-radius: 20px;
		padding: 6px;
		box-sizing: border-box;
		background:
			radial-gradient(circle at 50% 60%, color-mix(in srgb, var(--accent) 22%, transparent), transparent 72%),
			var(--sunk);
		border: 1.5px solid var(--border);
		display: grid;
		place-items: center;
		transition: border-color var(--in), box-shadow var(--in);
	}
	.host.on .frame {
		border-color: color-mix(in srgb, var(--accent) 85%, #ffffff);
		box-shadow:
			4px 5px 0 color-mix(in srgb, var(--accent) 45%, #0c0d12),
			0 12px 28px -12px color-mix(in srgb, var(--accent) 65%, transparent);
		transform: rotate(-1.5deg);
	}
	.host[data-side='aqua'].on .frame {
		transform: rotate(1.5deg);
	}
	.host-tag {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.host.on .host-tag b {
		color: var(--accent-tint);
	}

	.say {
		position: relative;
		width: 100%;
		min-height: 112px;
		margin-top: 4px;
		padding: 14px 16px 26px;
		border-radius: 14px;
		border: 1.5px solid color-mix(in srgb, var(--host-c) 75%, var(--border));
		background: var(--sunk);
		color: var(--text);
		text-align: left;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: flex-start;
		gap: 6px;
		font-size: 1.02rem;
		line-height: 1.55;
		cursor: pointer;
	}
	.pointer {
		position: absolute;
		top: -8px;
		left: 25%;
		width: 14px;
		height: 14px;
		background: var(--sunk);
		border-top: 1.5px solid color-mix(in srgb, var(--host-c) 75%, var(--border));
		border-left: 1.5px solid color-mix(in srgb, var(--host-c) 75%, var(--border));
		transform: translateX(-50%) rotate(45deg);
		transition: left 240ms cubic-bezier(0.22, 1, 0.36, 1), border-color var(--in);
	}
	.say[data-host='reef'] .pointer {
		left: 75%;
	}
	.say[data-host='both'] {
		border-color: color-mix(in srgb, var(--gold) 75%, var(--border));
		background:
			linear-gradient(135deg, rgb(255 90 54 / 0.12), transparent 45%, rgb(34 199 255 / 0.12)),
			var(--sunk);
		box-shadow: 0 0 24px -8px rgb(242 184 75 / 0.45);
	}
	.say[data-host='both'] .pointer {
		left: 50%;
		border-top-color: color-mix(in srgb, var(--gold) 75%, var(--border));
		border-left-color: color-mix(in srgb, var(--gold) 75%, var(--border));
	}
	.say:disabled {
		cursor: default;
		opacity: 1;
	}
	.say-head {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}
	.say-head b {
		font-family: var(--font-label);
		font-size: 0.76rem;
		color: var(--magma-tint);
	}
	.say[data-host='reef'] .say-head b {
		color: var(--aqua-tint);
	}
	.say-head b.both-names {
		color: var(--gold);
	}
	.say-head b.both-names .n-cinder {
		color: var(--magma-tint);
	}
	.say-head b.both-names .n-reef {
		color: var(--aqua-tint);
	}
	.say-text {
		color: var(--text-2);
	}
	.duet-signoff {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: center;
		gap: 0.25rem 0.65rem;
		width: 100%;
		padding: 6px 4px 2px;
		font-family: var(--font-label);
		font-size: clamp(1.18rem, 3vw, 1.48rem);
		font-weight: 900;
		letter-spacing: 0.02em;
		line-height: 1.3;
		text-align: center;
	}
	.duet-cinder {
		color: var(--magma-tint);
		text-shadow: 0 2px 14px rgb(255 90 54 / 0.45);
	}
	.duet-reef {
		color: var(--aqua-tint);
		text-shadow: 0 2px 14px rgb(34 199 255 / 0.45);
	}
	.say[data-host='both'] .say-head {
		align-self: center;
	}
	.say-hint {
		display: block;
		margin-top: 6px;
		font-style: italic;
		font-size: 0.96rem;
		line-height: 1.45;
		color: #fde68a;
		text-shadow: 0 0 18px rgb(242 184 75 / 0.25);
		animation: hint-reveal 320ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	@keyframes hint-reveal {
		from {
			opacity: 0;
			transform: translateY(4px);
		}
		to {
			opacity: 1;
			transform: translateY(0);
		}
	}
	.say-text .w {
		display: inline-block;
		will-change: transform;
	}
	/* Emotion-driven kinetic dialogue animations (Undertale / Animal Crossing style) */
	.say-text[data-mood='happy'] .w {
		animation: txt-happy-in 240ms cubic-bezier(0.22, 1, 0.36, 1) both;
	}
	.say-text[data-mood='hyped'] .w {
		animation:
			txt-happy-in 220ms cubic-bezier(0.34, 1.56, 0.64, 1) both,
			txt-hyped-wave 1.15s ease-in-out calc(var(--wi, 0) * 55ms) infinite;
	}
	.say-text[data-mood='salty'] .w {
		animation: txt-salty-rumble 210ms steps(2) calc(var(--wi, 0) * 35ms) infinite;
	}
	.say-text[data-mood='shocked'] .w {
		animation:
			txt-shock-in 220ms cubic-bezier(0.22, 1, 0.36, 1) both,
			txt-shock-shake 260ms ease-in-out calc(var(--wi, 0) * 28ms) 3;
	}
	.say-text[data-mood='smug'] .w {
		animation: txt-smug-sway 2.1s ease-in-out calc(var(--wi, 0) * 70ms) infinite;
	}
	@keyframes txt-happy-in {
		from {
			opacity: 0.4;
			transform: translateY(4px) scale(0.95);
		}
		to {
			opacity: 1;
			transform: translateY(0) scale(1);
		}
	}
	@keyframes txt-hyped-wave {
		0%,
		100% {
			transform: translateY(0) scale(1);
		}
		45% {
			transform: translateY(-3.5px) scale(1.03);
		}
	}
	@keyframes txt-salty-rumble {
		0% {
			transform: translate(0, 0);
		}
		25% {
			transform: translate(-0.8px, 0.5px);
		}
		50% {
			transform: translate(0.7px, -0.5px);
		}
		75% {
			transform: translate(-0.5px, -0.6px);
		}
		100% {
			transform: translate(0.6px, 0.4px);
		}
	}
	@keyframes txt-shock-in {
		0% {
			opacity: 0.2;
			transform: scale(1.24) translateY(-3px);
		}
		65% {
			opacity: 1;
			transform: scale(0.96) translateY(1px);
		}
		100% {
			opacity: 1;
			transform: scale(1) translateY(0);
		}
	}
	@keyframes txt-shock-shake {
		0%,
		100% {
			transform: translateX(0);
		}
		30% {
			transform: translateX(-1.6px) rotate(-0.8deg);
		}
		70% {
			transform: translateX(1.6px) rotate(0.8deg);
		}
	}
	@keyframes txt-smug-sway {
		0%,
		100% {
			transform: translateY(0) rotate(0deg);
		}
		35% {
			transform: translateY(-1.8px) rotate(-0.9deg);
		}
		70% {
			transform: translateY(0.8px) rotate(0.8deg);
		}
	}
	.tok {
		font-weight: 700;
		border-radius: 4px;
		padding: 0 2px;
	}
	.tok-magma {
		color: var(--magma-tint);
		background: color-mix(in srgb, var(--magma) 16%, transparent);
	}
	.tok-aqua {
		color: var(--aqua-tint);
		background: color-mix(in srgb, var(--aqua) 16%, transparent);
	}
	.tok-gold {
		color: var(--gold);
		background: color-mix(in srgb, var(--gold) 15%, transparent);
	}
	.tok-up {
		color: var(--ok);
		background: color-mix(in srgb, var(--ok) 15%, transparent);
	}
	.tok-down {
		color: var(--alert);
		background: color-mix(in srgb, var(--alert) 15%, transparent);
	}
	.tok-num {
		color: var(--text);
		font-variant-numeric: tabular-nums;
	}
	.hint {
		position: absolute;
		right: 14px;
		bottom: 8px;
		font-size: 0.72rem;
		color: var(--muted);
		animation: nudge 900ms ease-in-out infinite alternate;
	}
	@keyframes nudge {
		to {
			transform: translateY(2px);
		}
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

	footer {
		justify-content: flex-end;
		flex-wrap: wrap;
		min-height: 44px;
	}
	.dots {
		margin-right: auto;
		font-size: 0.78rem;
		font-variant-numeric: tabular-nums;
		color: var(--muted);
	}
	.nav-btn {
		padding: 0 12px;
	}
	.failed {
		margin: 0;
		color: var(--alert);
		font-size: 0.85rem;
		font-weight: 600;
	}

	@media (max-width: 767px) {
		.card {
			padding: 14px 14px max(14px, env(safe-area-inset-bottom));
			border-radius: 16px;
			gap: 12px;
		}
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
			max-width: 126px;
			justify-self: center;
		}
		.hosts.with-mystery {
			grid-template-columns: 1fr 1fr;
		}
		.mystery-spotlight {
			grid-column: 1 / -1;
			order: -1;
		}
		.say {
			min-height: 98px;
			font-size: 0.96rem;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.card,
		.hint,
		.spark,
		.event-badge,
		.shiny-prize::after,
		.prize-sprite,
		.master-ball,
		.mystery-spotlight,
		.mystery-rays,
		.mystery-sil,
		.say-text .w,
		.crest-burst,
		.crown {
			animation: none;
		}
		.confetti {
			display: none;
		}
	}
</style>
