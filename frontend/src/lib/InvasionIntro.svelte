<script lang="ts">
	// Cinematic Gen-3 / arcade VS showdown overlay shown inside .screen while the GBA link
	// handshake (or Secret Base AI setup) runs, hiding the black transition screen.
	import * as brain from '#lib/api.ts';

	export type Fighter = {
		handle: string;
		side: brain.Side | '';
		game: brain.Game;
		gender: brain.Gender;
		sprite?: string;
		party: brain.Progress['party'];
	};

	let {
		invader,
		target,
		mode
	}: {
		invader: Fighter;
		target: Fighter;
		mode: 'pvp' | 'ai';
	} = $props();

	const leadOf = (party: brain.Progress['party']) => party.find((m) => !m.egg && m.dex > 0) ?? null;
	const invLead = $derived(leadOf(invader.party));
	const tgtLead = $derived(leadOf(target.party));
	const sideLabel = (s: brain.Side | '') => (s === 'magma' ? 'TEAM MAGMA' : s === 'aqua' ? 'TEAM AQUA' : 'TRAINER');
</script>

<div
	class="invasion-intro"
	class:ai={mode === 'ai'}
	data-left={invader.side || 'magma'}
	data-right={target.side || 'aqua'}
	role="status"
	aria-live="assertive"
>
	<!-- Diagonal rival-team backdrop halves -->
	<div class="half half-l" aria-hidden="true"></div>
	<div class="half half-r" aria-hidden="true"></div>

	<!-- Animated racing speed-lines -->
	<div class="speed-lines" aria-hidden="true">
		<span></span><span></span><span></span><span></span><span></span><span></span>
	</div>

	<!-- Glowing diagonal rift down the middle -->
	<div class="rift" aria-hidden="true"></div>

	<!-- Initial impact flash -->
	<div class="flash" aria-hidden="true"></div>

	<!-- Top banner -->
	<header class="top-bar">
		<span class="mode-pill">
			{mode === 'ai' ? 'AI GHOST INVASION' : 'LIVE PvP INVASION'}
		</span>
	</header>

	<!-- Center showdown stage -->
	<div class="stage">
		<!-- Left fighter: Invader -->
		<div class="fighter left" data-side={invader.side || 'magma'}>
			<div class="portrait">
				<div class="halo" aria-hidden="true"></div>
				{#if invLead}
					<img class="lead" src={brain.dexSprite(invLead.dex, invLead.shiny)} alt="" width="64" height="64" />
				{/if}
				<span
					class="trainer"
					style:background-image="url({brain.spriteSheet(invader.game, invader.sprite || invader.gender)})"
					aria-hidden="true"
				></span>
			</div>
			<div class="plate">
				<span class="team">{sideLabel(invader.side)}</span>
				<strong class="handle">{invader.handle}</strong>
			</div>
			<ul class="party-strip" aria-label="{invader.handle}'s party">
				{#each { length: 6 }, i (i)}
					{@const mon = invader.party[i]}
					<li class:filled={!!mon} style:--i={i}>
						{#if mon && !mon.egg && mon.dex > 0}
							<img src={brain.dexSprite(mon.dex, mon.shiny)} alt="" width="28" height="28" />
							<span class="lv">{mon.level}{#if mon.shiny}<i class="star">★</i>{/if}</span>
						{:else if mon?.egg}
							<span class="egg-dot" aria-hidden="true"></span>
						{:else}
							<span class="empty-ball" aria-hidden="true"></span>
						{/if}
					</li>
				{/each}
			</ul>
		</div>

		<!-- Center VS impact emblem -->
		<div class="vs-wrap" aria-hidden="true">
			<div class="vs-ring"></div>
			<span class="vs-text">VS</span>
		</div>

		<!-- Right fighter: Target -->
		<div class="fighter right" data-side={target.side || 'aqua'}>
			<div class="portrait">
				<div class="halo" aria-hidden="true"></div>
				{#if tgtLead}
					<img class="lead mirror" src={brain.dexSprite(tgtLead.dex, tgtLead.shiny)} alt="" width="64" height="64" />
				{/if}
				<span
					class="trainer mirror"
					style:background-image="url({brain.spriteSheet(target.game, target.sprite || target.gender)})"
					aria-hidden="true"
				></span>
			</div>
			<div class="plate">
				<span class="team">{mode === 'ai' ? 'AI GHOST' : sideLabel(target.side)}</span>
				<strong class="handle">{target.handle}</strong>
			</div>
			<ul class="party-strip" aria-label="{target.handle}'s party">
				{#each { length: 6 }, i (i)}
					{@const mon = target.party[i]}
					<li class:filled={!!mon} style:--i={i}>
						{#if mon && !mon.egg && mon.dex > 0}
							<img src={brain.dexSprite(mon.dex, mon.shiny)} alt="" width="28" height="28" />
							<span class="lv">{mon.level}{#if mon.shiny}<i class="star">★</i>{/if}</span>
						{:else if mon?.egg}
							<span class="egg-dot" aria-hidden="true"></span>
						{:else}
							<span class="empty-ball" aria-hidden="true"></span>
						{/if}
					</li>
				{/each}
			</ul>
		</div>
	</div>

	<!-- Bottom link-sync bar -->
	<footer class="foot">
		<span class="sub">{mode === 'ai' ? 'Summoning Secret Base Ghost…' : 'Linking Game Boys…'}</span>
		<div class="bar"><i class="fill"></i></div>
	</footer>
</div>

<style>
	.invasion-intro {
		--l-a: #e84828;
		--l-b: #7c180b;
		--r-a: #2b90e8;
		--r-b: #0b336b;
		--dur: 4s;
		position: absolute;
		inset: 0;
		z-index: 8;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
		background: #07080f;
		animation:
			inv-stage var(--dur) cubic-bezier(0.22, 1, 0.36, 1) forwards,
			inv-shake 0.42s 0.04s ease-out;
	}
	.invasion-intro[data-left='aqua'] {
		--l-a: #2b90e8;
		--l-b: #0b336b;
	}
	.invasion-intro[data-right='magma'] {
		--r-a: #e84828;
		--r-b: #7c180b;
	}
	.invasion-intro.ai {
		--dur: 1.9s;
		--r-a: #9333ea;
		--r-b: #2e1065;
	}

	/* Diagonal rival-team halves */
	.half {
		position: absolute;
		inset: 0;
		z-index: 0;
	}
	.half-l {
		clip-path: polygon(0 0, 56% 0, 44% 100%, 0 100%);
		background:
			radial-gradient(circle at 26% 48%, color-mix(in srgb, var(--l-a) 55%, transparent), transparent 64%),
			linear-gradient(135deg, var(--l-b) 0%, #0b0d17 92%);
		animation: inv-half-l 0.48s cubic-bezier(0.16, 1, 0.3, 1) both;
	}
	.half-r {
		clip-path: polygon(56% 0, 100% 0, 100% 100%, 44% 100%);
		background:
			radial-gradient(circle at 74% 48%, color-mix(in srgb, var(--r-a) 55%, transparent), transparent 64%),
			linear-gradient(315deg, var(--r-b) 0%, #0b0d17 92%);
		animation: inv-half-r 0.48s cubic-bezier(0.16, 1, 0.3, 1) both;
	}

	/* Glowing diagonal rift */
	.rift {
		position: absolute;
		top: -15%;
		bottom: -15%;
		left: 50%;
		width: 0.7cqw;
		min-width: 2px;
		z-index: 1;
		transform: translateX(-50%) rotate(11deg);
		background: linear-gradient(180deg, transparent, #fde68a 20%, #fff 50%, #fde68a 80%, transparent);
		box-shadow:
			0 0 14px #fbbf24,
			0 0 28px rgba(255, 255, 255, 0.65);
		animation: inv-rift 0.55s 0.08s cubic-bezier(0.16, 1, 0.3, 1) both;
	}

	/* Racing diagonal speed-lines */
	.speed-lines {
		position: absolute;
		inset: -14% -10%;
		z-index: 1;
		display: flex;
		flex-direction: column;
		justify-content: space-around;
		transform: rotate(-8deg);
		opacity: 0.16;
	}
	.speed-lines span {
		display: block;
		height: 8%;
		background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.9), transparent);
		animation: inv-bar 0.7s cubic-bezier(0.16, 1, 0.3, 1) forwards;
	}
	.speed-lines span:nth-child(even) {
		animation-name: inv-bar-rev;
	}

	.flash {
		position: absolute;
		inset: 0;
		z-index: 9;
		background: #fff;
		opacity: 0;
		animation: inv-flash 0.5s ease-out forwards;
	}

	/* Top mode pill */
	.top-bar {
		position: relative;
		z-index: 3;
		display: flex;
		justify-content: center;
		padding-top: 2.2cqw;
	}
	.mode-pill {
		font-family: var(--font-label);
		font-size: clamp(8px, 2cqw, 12px);
		font-weight: 800;
		letter-spacing: 0.2em;
		padding: 0.6cqw 2.4cqw;
		border-radius: 999px;
		color: #fff;
		background: linear-gradient(90deg, var(--l-a), #11131e 50%, var(--r-a));
		border: 1px solid rgba(255, 255, 255, 0.35);
		box-shadow: 0 4px 18px rgba(0, 0, 0, 0.55);
		animation: inv-pop 0.42s 0.1s cubic-bezier(0.16, 1, 0.3, 1) both;
	}

	/* Main showdown row */
	.stage {
		position: relative;
		z-index: 3;
		flex: 1;
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		padding: 0 2.5cqw;
		gap: 1cqw;
	}

	.fighter {
		--c: #e84828;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1.4cqw;
		min-width: 0;
	}
	.fighter[data-side='aqua'] {
		--c: #38bdf8;
	}
	.invasion-intro.ai .fighter.right {
		--c: #c084fc;
	}
	.fighter.left {
		animation: inv-slide-l 0.52s 0.12s cubic-bezier(0.16, 1, 0.3, 1) both;
	}
	.fighter.right {
		animation: inv-slide-r 0.52s 0.12s cubic-bezier(0.16, 1, 0.3, 1) both;
	}

	/* Trainer + Lead Pokémon composite portrait */
	.portrait {
		position: relative;
		width: 32cqw;
		height: 22cqw;
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.halo {
		position: absolute;
		inset: 12% 14% 4%;
		border-radius: 50%;
		background: radial-gradient(circle, color-mix(in srgb, var(--c) 65%, transparent) 0%, transparent 72%);
		filter: blur(4px);
		animation: inv-halo 1.6s ease-in-out infinite;
	}
	.lead {
		position: absolute;
		bottom: 0;
		width: 21cqw;
		height: 21cqw;
		object-fit: contain;
		image-rendering: pixelated;
		filter: drop-shadow(0 0 8px color-mix(in srgb, var(--c) 80%, transparent)) drop-shadow(0 4px 6px rgba(0, 0, 0, 0.75));
		animation: inv-bob 1.5s ease-in-out infinite;
	}
	.fighter.left .lead {
		left: 1cqw;
	}
	.fighter.right .lead {
		right: 1cqw;
	}
	.trainer {
		position: relative;
		z-index: 2;
		width: 9.5cqw;
		height: 19cqw;
		background-size: 900% 100%;
		background-position: 0 0;
		background-repeat: no-repeat;
		image-rendering: pixelated;
		filter: drop-shadow(0 0 6px rgba(255, 255, 255, 0.55)) drop-shadow(0 4px 5px rgba(0, 0, 0, 0.85));
		animation: inv-bob 1.5s 0.25s ease-in-out infinite;
	}
	.fighter.left .trainer {
		margin-left: 11cqw;
	}
	.fighter.right .trainer {
		margin-right: 11cqw;
	}
	.mirror {
		transform: scaleX(-1);
	}

	/* Nameplate */
	.plate {
		display: flex;
		flex-direction: column;
		align-items: center;
		max-width: 100%;
		padding: 0.7cqw 2.4cqw;
		border-radius: 6px;
		background: rgba(8, 10, 18, 0.78);
		border: 1px solid color-mix(in srgb, var(--c) 65%, rgba(255, 255, 255, 0.2));
		box-shadow: 0 4px 14px rgba(0, 0, 0, 0.55);
	}
	.team {
		font-family: var(--font-label);
		font-size: clamp(7px, 1.5cqw, 10px);
		font-weight: 800;
		letter-spacing: 0.16em;
		color: var(--c);
		line-height: 1.1;
	}
	.handle {
		font-size: clamp(12px, 3.2cqw, 22px);
		font-weight: 900;
		letter-spacing: 0.04em;
		color: #fff;
		text-shadow: 0 2px 8px rgba(0, 0, 0, 0.8);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		max-width: 34cqw;
		line-height: 1.15;
	}

	/* 6-slot cascading party strip */
	.party-strip {
		list-style: none;
		margin: 0;
		padding: 0.8cqw 1cqw;
		display: grid;
		grid-template-columns: repeat(6, 1fr);
		gap: 0.8cqw;
		width: 39cqw;
		border-radius: 7px;
		background: rgba(6, 8, 15, 0.72);
		border: 1px solid rgba(255, 255, 255, 0.14);
	}
	.party-strip li {
		position: relative;
		aspect-ratio: 1;
		border-radius: 5px;
		background: rgba(255, 255, 255, 0.05);
		border: 1px solid rgba(255, 255, 255, 0.08);
		display: grid;
		place-items: center;
		overflow: hidden;
		animation: inv-slot 0.35s calc(0.38s + var(--i) * 65ms) cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}
	.party-strip li.filled {
		background: radial-gradient(circle at 50% 45%, color-mix(in srgb, var(--c) 32%, transparent), rgba(10, 12, 22, 0.85));
		border-color: color-mix(in srgb, var(--c) 55%, rgba(255, 255, 255, 0.2));
	}
	.party-strip img {
		width: 118%;
		height: 118%;
		object-fit: contain;
		image-rendering: pixelated;
		transform: translateY(-6%);
	}
	.party-strip .lv {
		position: absolute;
		right: 1px;
		bottom: 0;
		font-family: var(--font-label);
		font-size: clamp(6px, 1.35cqw, 9px);
		font-weight: 800;
		color: #fff;
		text-shadow:
			0 1px 2px #000,
			0 0 3px #000;
		line-height: 1;
	}
	.party-strip .star {
		color: #facc15;
		font-style: normal;
	}
	.empty-ball {
		width: 42%;
		height: 42%;
		border-radius: 50%;
		border: 1.5px solid rgba(255, 255, 255, 0.18);
		opacity: 0.45;
	}
	.egg-dot {
		width: 44%;
		height: 56%;
		border-radius: 50% 50% 45% 45% / 60% 60% 40% 40%;
		background: #eee8d5;
	}

	/* Center VS emblem */
	.vs-wrap {
		position: relative;
		display: grid;
		place-items: center;
		width: 11cqw;
		height: 11cqw;
	}
	.vs-ring {
		position: absolute;
		inset: -15%;
		border-radius: 50%;
		border: 2px solid #fde68a;
		opacity: 0;
		animation: inv-ring 0.8s 0.26s ease-out forwards;
	}
	.vs-text {
		font-family: var(--font-label);
		font-size: clamp(18px, 6.2cqw, 40px);
		font-weight: 900;
		font-style: italic;
		color: #fbbf24;
		-webkit-text-stroke: 1px #78350f;
		text-shadow:
			0 0 24px rgba(251, 191, 36, 0.85),
			0 3px 0 rgba(0, 0, 0, 0.85);
		animation: inv-vs-pop 0.55s 0.22s cubic-bezier(0.34, 1.56, 0.64, 1) both;
	}

	/* Bottom progress footer */
	.foot {
		position: relative;
		z-index: 3;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.9cqw;
		padding: 0 8cqw 2.4cqw;
	}
	.sub {
		font-family: var(--font-label);
		font-size: clamp(8px, 1.8cqw, 11px);
		font-weight: 700;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		color: rgba(255, 255, 255, 0.86);
		text-shadow: 0 2px 6px rgba(0, 0, 0, 0.8);
	}
	.bar {
		width: 100%;
		height: 0.9cqw;
		min-height: 3px;
		border-radius: 999px;
		background: rgba(255, 255, 255, 0.16);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		background: linear-gradient(90deg, var(--l-a), #fde68a, var(--r-a));
		box-shadow: 0 0 10px rgba(253, 230, 138, 0.75);
		transform-origin: left;
		animation: inv-fill var(--dur) linear forwards;
	}

	@keyframes inv-stage {
		0% {
			opacity: 0;
		}
		6% {
			opacity: 1;
		}
		88% {
			opacity: 1;
		}
		100% {
			opacity: 0;
		}
	}
	@keyframes inv-shake {
		0%,
		100% {
			transform: translate(0, 0);
		}
		20% {
			transform: translate(-3px, 2px);
		}
		40% {
			transform: translate(3px, -2px);
		}
		60% {
			transform: translate(-2px, -1px);
		}
		80% {
			transform: translate(2px, 1px);
		}
	}
	@keyframes inv-half-l {
		from {
			transform: translateX(-28%);
		}
		to {
			transform: translateX(0);
		}
	}
	@keyframes inv-half-r {
		from {
			transform: translateX(28%);
		}
		to {
			transform: translateX(0);
		}
	}
	@keyframes inv-rift {
		from {
			opacity: 0;
			transform: translateX(-50%) rotate(11deg) scaleY(0.1);
		}
		to {
			opacity: 1;
			transform: translateX(-50%) rotate(11deg) scaleY(1);
		}
	}
	@keyframes inv-flash {
		0% {
			opacity: 0.95;
		}
		100% {
			opacity: 0;
		}
	}
	@keyframes inv-bar {
		0% {
			transform: translateX(-100%);
		}
		100% {
			transform: translateX(100%);
		}
	}
	@keyframes inv-bar-rev {
		0% {
			transform: translateX(100%);
		}
		100% {
			transform: translateX(-100%);
		}
	}
	@keyframes inv-pop {
		from {
			opacity: 0;
			transform: scale(0.7) translateY(-6px);
		}
		to {
			opacity: 1;
			transform: scale(1) translateY(0);
		}
	}
	@keyframes inv-slide-l {
		from {
			opacity: 0;
			transform: translateX(-44px) scale(0.92);
		}
		to {
			opacity: 1;
			transform: translateX(0) scale(1);
		}
	}
	@keyframes inv-slide-r {
		from {
			opacity: 0;
			transform: translateX(44px) scale(0.92);
		}
		to {
			opacity: 1;
			transform: translateX(0) scale(1);
		}
	}
	@keyframes inv-vs-pop {
		from {
			opacity: 0;
			transform: scale(2.8) rotate(-14deg);
		}
		to {
			opacity: 1;
			transform: scale(1) rotate(0);
		}
	}
	@keyframes inv-ring {
		0% {
			opacity: 0.95;
			transform: scale(0.5);
		}
		100% {
			opacity: 0;
			transform: scale(2.4);
		}
	}
	@keyframes inv-slot {
		from {
			opacity: 0;
			transform: scale(0.4) translateY(6px);
		}
		to {
			opacity: 1;
			transform: scale(1) translateY(0);
		}
	}
	@keyframes inv-bob {
		0%,
		100% {
			translate: 0 0;
		}
		50% {
			translate: 0 -2px;
		}
	}
	@keyframes inv-halo {
		0%,
		100% {
			opacity: 0.7;
			transform: scale(0.95);
		}
		50% {
			opacity: 1;
			transform: scale(1.06);
		}
	}
	@keyframes inv-fill {
		from {
			transform: scaleX(0);
		}
		to {
			transform: scaleX(1);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.invasion-intro,
		.half-l,
		.half-r,
		.rift,
		.speed-lines span,
		.flash,
		.mode-pill,
		.fighter,
		.halo,
		.lead,
		.trainer,
		.party-strip li,
		.vs-ring,
		.vs-text {
			animation: none;
		}
	}
</style>
