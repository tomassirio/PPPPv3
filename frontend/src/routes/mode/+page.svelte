<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import type { Mode } from '#lib/api.ts';
	import { me } from '#lib/mode.svelte.ts';
	import { modes } from '#lib/modes.ts';
	import { championLine } from '#lib/nuzlocke.ts';

	// Right after the side pick, and after a Nuzlocke game over's Start over.
	let run = $state<brain.Run | null>(null);
	brain.run().then(
		async (r) => void ((run = r) || goto((await brain.endedRun()) ? '/gameover' : '/start', { replaceState: true })),
		() => {}
	);

	let picked = $state<Mode>();
	let track = $state<HTMLElement>();
	let at = $state(0);
	let error = $state('');

	const tone = (r: number) => (r < 1 ? 'lo' : r > 1 ? 'hi' : '');
	const meta: Record<Mode, { badge: string; foot: string }> = {
		rookie: { badge: 'GUIDED', foot: 'Relaxed pace · Lowest tier' },
		experienced: { badge: 'CLASSIC', foot: 'Can step down to Rookie later' },
		nuzlocke: { badge: 'HARDCORE · ×1.6', foot: 'Can step down anytime in Settings' }
	};
	const pickedMode = $derived(modes.find((m) => m.id === picked));

	async function go() {
		if (!picked) return;
		error = '';
		try {
			me.mode = (await brain.setMode(picked)).mode;
			await goto('/play');
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<svelte:head><title>Choose mode · PPPPv3</title></svelte:head>

<main>
	<header class="intro">
		<h1>How do you want to start?</h1>
		<p class="muted">
			Turf weight scales how much your moves swing map control; Points scale your weekly points. Neither changes Trainer Score.
		</p>
	</header>

	{#if championLine(run)}<p class="champion">{championLine(run)}</p>{/if}

	<div
		class="modes"
		class:has-pick={!!picked}
		role="radiogroup"
		aria-label="Play mode"
		bind:this={track}
		onscroll={() => {
			if (!track) return;
			const step = (track.firstElementChild as HTMLElement | null)?.offsetWidth || track.clientWidth;
			at = Math.round(track.scrollLeft / step);
		}}
	>
		{#each modes as m (m.id)}
			{@const active = picked === m.id}
			<button
				type="button"
				class="mode"
				data-mode={m.id}
				role="radio"
				aria-checked={active}
				onclick={() => (picked = m.id)}
			>
				<span class="art-wrap">
					<img src="/modes/{m.id}.webp" alt="" width="1200" height="903" draggable="false" />
					<span class="badge label">{meta[m.id].badge}</span>
					{#if active}<span class="tick" aria-hidden="true">✓</span>{/if}
				</span>

				<span class="card-body">
					<span class="head">
						<span class="name">{m.name}</span>
						{#if m.subtitle}<span class="subtitle">{m.subtitle}</span>{/if}
						<span class="tag">{m.tag}</span>
					</span>

					<span class="stats">
						<span class="stat {tone(m.turf)}"><b>×{m.turf}</b><small>Turf weight</small></span>
						<span class="stat {tone(m.points)}"><b>×{m.points}</b><small>Weekly pts</small></span>
					</span>

					<span class="perks">
						{#if m.rules}
							{#each m.rules as r (r)}<span class="rule">{r}</span>{/each}
						{/if}
						{#each m.perks as p (p)}<span class="perk">{p}</span>{/each}
					</span>

					<span class="card-foot">
						<span>{meta[m.id].foot}</span>
					</span>
				</span>
			</button>
		{/each}
	</div>

	<div class="dots">
		{#each modes as m, i (m.id)}
			<button
				type="button"
				aria-label={m.name}
				aria-current={at === i}
				onclick={() => track?.children[i].scrollIntoView({ behavior: 'smooth', block: 'nearest', inline: 'center' })}
			></button>
		{/each}
	</div>

	<div class="cta-wrap">
		<button type="button" class="launch-btn" class:ready={!!picked} data-mode={picked} disabled={!picked} onclick={go}>
			{#if pickedMode}
				<span>{pickedMode.start}</span>
				<span class="arrow" aria-hidden="true">→</span>
			{:else}
				<span>Select a mode to begin</span>
			{/if}
		</button>
		{#if error}<p class="down" role="alert">{error}</p>{/if}
		<p class="step-note muted">
			You can step down later in Settings, never back up:
			<b>Nuzlocke → Experienced → Rookie</b>
		</p>
	</div>
</main>

<style>
	main {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 1.1rem;
		min-height: calc(100svh - 56px);
		min-height: calc(100dvh - 56px);
		padding: 1rem 1.5rem 1.4rem;
		text-align: center;
	}
	h1,
	p {
		margin: 0;
	}
	.intro {
		display: grid;
		gap: 0.35rem;
		max-width: 39rem;
	}
	.intro h1 {
		font-size: clamp(1.65rem, 2.8vw, 2.25rem);
		font-weight: 800;
		letter-spacing: -0.02em;
	}
	.intro p {
		font-size: 0.88rem;
		line-height: 1.45;
	}
	.champion {
		padding: 0.3rem 0.75rem;
		border-radius: 999px;
		border: 1px solid color-mix(in srgb, var(--gold) 50%, transparent);
		background: color-mix(in srgb, var(--gold) 12%, var(--sunk));
		color: var(--gold);
		font-size: 0.82rem;
		font-weight: 600;
	}

	/* Per-mode color identities */
	[data-mode='rookie'] {
		--mc: #34d399;
		--mc-tint: #86efac;
		--mc-shade: #0f7653;
		--mc-ink: #042016;
	}
	[data-mode='experienced'] {
		--mc: #38b6ff;
		--mc-tint: #8ad6ff;
		--mc-shade: #1266a8;
		--mc-ink: #041929;
	}
	[data-mode='nuzlocke'] {
		--mc: #f59e0b;
		--mc-tint: #fcd34d;
		--mc-shade: #b45309;
		--mc-ink: #241202;
	}

	.modes {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 21.5rem));
		gap: 1.1rem;
		width: 100%;
		justify-content: center;
		align-items: stretch;
	}
	.mode {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: stretch;
		justify-content: flex-start;
		padding: 0;
		overflow: hidden;
		text-align: left;
		cursor: pointer;
		background:
			radial-gradient(ellipse 90% 45% at 50% 45%, color-mix(in srgb, var(--mc) 9%, transparent), transparent 72%),
			var(--panel);
		border: 1.5px solid var(--border);
		border-radius: 16px;
		transition:
			transform 200ms cubic-bezier(0.22, 1, 0.36, 1),
			border-color 180ms ease,
			box-shadow 200ms ease,
			opacity 180ms ease;
	}
	.mode:hover:not(:disabled) {
		transform: translateY(-4px);
		border-color: color-mix(in srgb, var(--mc) 65%, var(--border));
		box-shadow: 0 14px 32px -14px color-mix(in srgb, var(--mc) 42%, rgb(0 0 0 / 0.65));
		background:
			radial-gradient(ellipse 95% 50% at 50% 45%, color-mix(in srgb, var(--mc) 14%, transparent), transparent 72%),
			var(--panel);
	}
	.mode:active:not(:disabled) {
		transform: translateY(-1px);
	}
	.mode:focus:not(:focus-visible) {
		outline: none;
	}
	.mode:focus-visible {
		outline: 2px solid var(--mc);
		outline-offset: 4px;
	}
	.modes.has-pick .mode:not([aria-checked='true']) {
		opacity: 0.76;
	}
	.modes.has-pick .mode:not([aria-checked='true']):hover {
		opacity: 1;
	}
	.mode[aria-checked='true'],
	.mode[aria-checked='true']:hover:not(:disabled) {
		transform: translateY(-6px);
		border-color: var(--mc);
		box-shadow:
			0 0 0 1px var(--mc),
			0 18px 40px -12px color-mix(in srgb, var(--mc) 60%, transparent);
		opacity: 1;
	}

	/* Art container with seamless bottom fade + floating badge */
	.art-wrap {
		position: relative;
		display: block;
		width: 100%;
		aspect-ratio: 16 / 10;
		overflow: hidden;
		background: var(--sunk);
	}
	.art-wrap::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(
			to bottom,
			rgb(0 0 0 / 0.12) 0%,
			transparent 45%,
			color-mix(in srgb, var(--panel) 95%, transparent) 100%
		);
		pointer-events: none;
	}
	.art-wrap img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
		transition: transform 360ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.mode:hover .art-wrap img,
	.mode[aria-checked='true'] .art-wrap img {
		transform: scale(1.045);
	}
	.badge {
		position: absolute;
		top: 0.65rem;
		left: 0.7rem;
		z-index: 2;
		padding: 0.2rem 0.55rem;
		border-radius: 999px;
		font-size: 0.62rem;
		letter-spacing: 0.08em;
		color: var(--mc-tint);
		background: rgb(11 15 19 / 0.82);
		border: 1px solid color-mix(in srgb, var(--mc) 55%, transparent);
		backdrop-filter: blur(4px);
	}
	.tick {
		position: absolute;
		top: 0.6rem;
		right: 0.65rem;
		z-index: 2;
		display: grid;
		place-items: center;
		width: 1.85rem;
		height: 1.85rem;
		border-radius: 50%;
		background: var(--mc);
		color: var(--mc-ink);
		font-weight: 900;
		font-size: 0.95rem;
		box-shadow: 0 4px 12px rgb(0 0 0 / 0.45);
	}

	/* Card content */
	.card-body {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 0.65rem;
		padding: 0.4rem 1.15rem 1rem;
	}
	.head {
		display: flex;
		flex-direction: column;
		gap: 0.2rem;
	}
	.name {
		font-size: 1.25rem;
		font-weight: 800;
		letter-spacing: -0.02em;
		color: var(--text);
	}
	.mode[aria-checked='true'] .name {
		color: var(--mc-tint);
	}
	.subtitle {
		font-size: 0.7rem;
		color: var(--mc-tint);
		font-weight: 600;
		line-height: 1.25;
		opacity: 0.9;
	}
	.tag {
		font-size: 0.84rem;
		color: var(--muted);
		line-height: 1.3;
	}

	/* Multiplier tiles */
	.stats {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
	}
	.stat {
		display: flex;
		flex-direction: column;
		gap: 1px;
		padding: 0.45rem 0.65rem;
		border-radius: 10px;
		background: var(--sunk);
		border: 1px solid var(--border);
	}
	.stat b {
		font-size: 1.12rem;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		color: var(--text);
	}
	.stat small {
		font-size: 0.66rem;
		font-family: var(--font-label);
		color: var(--muted);
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	.stat.lo b {
		color: var(--text-2);
	}
	.stat.hi {
		border-color: color-mix(in srgb, var(--mc) 38%, var(--border));
		background: color-mix(in srgb, var(--mc) 10%, var(--sunk));
	}
	.stat.hi b {
		color: var(--mc-tint);
	}

	/* Perks & Rules list */
	.perks {
		display: flex;
		flex-direction: column;
		gap: 0.34rem;
		font-size: 0.8rem;
		line-height: 1.35;
		color: var(--text-2);
	}
	.perk,
	.rule {
		position: relative;
		padding-left: 1.15rem;
	}
	.perk::before {
		content: '✓';
		position: absolute;
		left: 0;
		color: var(--ok);
		font-weight: 800;
	}
	.rule::before {
		content: '•';
		position: absolute;
		left: 0.15rem;
		color: var(--alert);
		font-weight: 900;
	}

	/* Anchored footer inside every card to balance heights */
	.card-foot {
		margin-top: auto;
		padding-top: 0.6rem;
		border-top: 1px solid var(--rule);
		font-size: 0.74rem;
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	/* Mobile carousel dots */
	.dots {
		display: none;
		gap: 0.45rem;
	}
	.dots button {
		width: 8px;
		height: 8px;
		min-height: 0;
		padding: 14px 6px;
		margin: -14px -6px;
		box-sizing: content-box;
		background-clip: content-box;
		border-radius: 999px;
		border: 0;
		background-color: var(--border-strong);
		transition: width 160ms ease, background-color 160ms ease;
	}
	.dots button[aria-current='true'] {
		width: 22px;
		background-color: var(--accent);
	}

	/* Beveled Launch CTA */
	.cta-wrap {
		display: grid;
		justify-items: center;
		gap: 0.55rem;
	}
	.launch-btn {
		position: relative;
		overflow: hidden;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.55rem;
		height: 52px;
		min-width: 18rem;
		padding: 0 1.85rem;
		border-radius: 14px;
		border: 1px solid var(--border);
		background: var(--raised);
		color: var(--muted);
		font-size: 1rem;
		font-weight: 700;
		letter-spacing: -0.01em;
		transition:
			transform 140ms cubic-bezier(0.22, 1, 0.36, 1),
			box-shadow 180ms ease;
	}
	.launch-btn.ready {
		border-color: color-mix(in srgb, var(--mc-tint) 65%, var(--mc));
		background: linear-gradient(
			180deg,
			color-mix(in srgb, var(--mc-tint) 32%, var(--mc)) 0%,
			var(--mc) 55%,
			var(--mc-shade) 100%
		);
		color: var(--mc-ink);
		box-shadow:
			0 0 0 1px color-mix(in srgb, var(--mc) 45%, transparent),
			0 10px 30px -8px color-mix(in srgb, var(--mc) 75%, transparent),
			inset 0 1px 0 rgb(255 255 255 / 0.42);
		cursor: pointer;
	}
	.launch-btn.ready::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(115deg, transparent 32%, rgb(255 255 255 / 0.28) 50%, transparent 68%);
		transform: translateX(-110%);
		transition: transform 520ms ease;
		pointer-events: none;
	}
	.launch-btn.ready:hover {
		transform: translateY(-2px);
		box-shadow:
			0 0 0 1px color-mix(in srgb, var(--mc-tint) 70%, var(--mc)),
			0 14px 36px -6px color-mix(in srgb, var(--mc) 85%, transparent),
			inset 0 1px 0 rgb(255 255 255 / 0.55);
	}
	.launch-btn.ready:hover::after {
		transform: translateX(110%);
	}
	.launch-btn.ready:active {
		transform: translateY(1px);
	}
	.launch-btn:disabled {
		opacity: 0.72;
		cursor: not-allowed;
		box-shadow: none;
	}
	.arrow {
		transition: transform 150ms ease;
	}
	.launch-btn.ready:hover .arrow {
		transform: translateX(3px);
	}
	.step-note {
		font-size: 0.78rem;
	}
	.step-note b {
		color: var(--text-2);
		font-weight: 600;
	}

	@media (max-width: 960px) {
		.modes {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: 0.75rem;
		}
		.card-body {
			padding: 0.4rem 0.9rem 0.9rem;
		}
	}
	@media (max-width: 767px) {
		main {
			min-height: 0;
			justify-content: flex-start;
			padding: 1rem 0 2rem;
		}
		.intro,
		.cta-wrap {
			padding-inline: 1rem;
			width: 100%;
			box-sizing: border-box;
		}
		.modes {
			display: flex;
			overflow-x: auto;
			scroll-snap-type: x mandatory;
			gap: 0.85rem;
			padding: 0.5rem 1rem 0.75rem;
			justify-content: flex-start;
			scrollbar-width: none;
		}
		.modes::-webkit-scrollbar {
			display: none;
		}
		.mode {
			flex: 0 0 calc(100vw - 2.5rem);
			max-width: 22rem;
			scroll-snap-align: center;
		}
		.dots {
			display: flex;
		}
		.launch-btn {
			width: 100%;
			min-width: 0;
		}
	}
</style>
