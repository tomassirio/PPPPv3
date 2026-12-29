<script lang="ts">
	import { goto } from '$app/navigation';
	import * as brain from '#lib/api.ts';
	import { parallax } from '#lib/parallax.svelte.ts';
	import type { Game, Side } from '#lib/api.ts';
	import { gameName, sideName } from '#lib/names.ts';
	import HostFullBody from '#lib/HostFullBody.svelte';
	import { sings } from '#lib/hover.svelte.ts';
	import { music } from '#lib/music.svelte.ts';
	import { hostOf, SIGNOFFS } from '#lib/report.ts';
	import { VoiceSynth } from '#lib/voice.ts';
	import { clearPendingStart, gameOpen, loadPendingStart, savePendingStart, sideOf } from '#lib/sides.ts';
	import Cartridge from '#lib/Cartridge.svelte';

	const voice = new VoiceSynth();
	const prev = loadPendingStart();
	let game = $state<Game | undefined>(prev?.game);
	let chosen = $state<Side | undefined>(prev?.game === 'emerald' ? prev.side : undefined);
	let error = $state('');

	// One run per Pib, for good once a mode is picked: a Pib who has one plays it (run.repick: may still change it); after a USOABDNTT game over, the next run
	// starts from the Game over screen (same game and side).
	const load = () =>
		Promise.all([brain.sides(), brain.games(), brain.run(), brain.endedRun()]).then(async ([sides, games, run, ended]) => {
			if (run?.repick && !game) {
				game = run.game;
				if (run.game === 'emerald') chosen = run.side;
			}
			if (run && !run.repick) {
				clearPendingStart();
				await goto('/play');
			} else if (ended) {
				clearPendingStart();
				await goto('/gameover', { replaceState: true });
			} else if (game && (!games.includes(game) || !gameOpen(game, sides))) {
				game = chosen = undefined;
				clearPendingStart();
			} else if (game === 'emerald' && chosen && !sides[chosen].open) {
				chosen = undefined;
			}
			music.readyCarts(games);
			return [sides, games] as const;
		});
	let choices = $state(load());
	const side = $derived(game ? sideOf(game, chosen) : undefined);
	// Each cartridge stands on the land it fights for, Emerald on the seam between them.
	const order: Game[] = ['sapphire', 'emerald', 'ruby'];
	const teams: Side[] = ['magma', 'aqua'];
	const home: Record<Side, string> = { magma: '×1.15 land', aqua: '×1.3 sea' };
	const lands: Record<Side, string> = { magma: brain.publicScene('lavaridge', 'magma'), aqua: brain.publicScene('sootopolis', 'aqua') };
	const mood = (s: Side) => (!side ? 'happy' : side === s ? 'hyped' : 'salty');

	function pick(g: Game, open: Record<Side, brain.SideState>, s?: Side) {
		const was = side;
		if (!s || game !== g) music.cry(g); // changing Emerald's side is not picking it again
		game = g;
		if (s) chosen = s;
		else if (g === 'emerald' && !(chosen && open[chosen].open)) chosen = teams.find((t) => open[t].open && !open[t === 'magma' ? 'aqua' : 'magma'].open);
		if (side && side !== was) voice.shout(hostOf[side], side === 'magma' ? 'Oh yeah' : 'All right'); // your team's host is glad
	}

	// The seam: a jagged line down the screen (across it on an upright phone), --front along it and --o px
	// off it. Layers cut by the same line, a few px apart, are its ink.
	const jag = Array.from({ length: 19 }, (_, i) => (i % 2 ? 1 : -1) * (7 + ((i * 7919) % 13)));
	const cut = (tall: boolean) => {
		const pts = jag.map((j, i) => {
			const u = i / (jag.length - 1);
			const v = `calc(var(--front) + ${((0.5 - u) * (tall ? 7 : 14)).toFixed(2)}% + ${tall ? j * 0.6 : j}px + var(--o, 0px))`;
			const l = `${(u * 100).toFixed(2)}%`;
			return tall ? `${l} ${v}` : `${v} ${l}`;
		});
		return `polygon(${pts.join()},100% 100%,${tall ? '0% 100%' : '100% 0%'})`;
	};
	const wide = cut(false);
	const tall = cut(true);

	async function go() {
		if (!game || !side) return;
		error = '';
		music.startCart(game);
		voice.shout(hostOf[side], SIGNOFFS[Math.floor(Math.random() * SIGNOFFS.length)][side === 'magma' ? 0 : 1]);
		savePendingStart({ game, side });
		await goto('/mode');
	}
</script>

<svelte:head><title>Choose your side · PPPPv3</title></svelte:head>

<main data-side={side}>
	<div class="field" aria-hidden="true" {@attach parallax}>
		<div class="land magma"><img class="leans" src={lands.magma} alt="" onerror={(e) => (e.currentTarget as HTMLElement).remove()} /></div>
		{#each ['ink', 'hot', 'cream', 'cold'] as c (c)}<div class="cut {c}" style:--wide={wide} style:--tall={tall}></div>{/each}
		<div class="cut land aqua" style:--wide={wide} style:--tall={tall}>
			<img class="leans" src={lands.aqua} alt="" onerror={(e) => (e.currentTarget as HTMLElement).remove()} />
		</div>
		<div class="host cinder" {@attach sings('cinder')}><HostFullBody host="cinder" mood={mood('magma')} mouth={music.onAir ? () => music.mouthOf('cinder') : undefined} /></div>
		<div class="host reef" {@attach sings('reef')}><HostFullBody host="reef" mood={mood('aqua')} mouth={music.onAir ? () => music.mouthOf('reef') : undefined} /></div>
	</div>

	{#await choices}
		<p class="note" role="status">Loading cartridges…</p>
	{:then [sides, games]}
		<h1>Choose your side</h1>
		{#if games.length === 0}
			<p class="note">No cartridges yet: ask an admin.</p>
		{:else}
			<div class="carts" class:chosen={!!game}>
				{#each order.filter((g) => games.includes(g)) as g (g)}
					{@const s = sideOf(g)}
					{@const open = gameOpen(g, sides)}
					<div class="slot {g}" class:picked={game === g}>
						<button
							class="cart"
							aria-pressed={game === g}
							aria-label="{gameName[g]}{s ? `, ${sideName[s]}` : ''}{open ? '' : ', full'}"
							disabled={!open}
							onclick={() => pick(g, sides)}
						>
							<Cartridge game={g} picked={game === g} disabled={!open} />
							{#if !open}<span class="full" aria-hidden="true">Full</span>{/if}
						</button>
						{#if s}
							<p class="team" data-side={s}><img src="/ui/{s}-emblem.svg" alt="" /><b>{sideName[s]}</b><span>{home[s]}</span></p>
						{:else}
							<div class="either" class:ask={game === g && !side} role="group" aria-label="Emerald's side">
								{#each teams as t (t)}
									<button
										data-side={t}
										aria-pressed={game === g && side === t}
										aria-label="{gameName[g]}, {sideName[t]}{sides[t].open ? '' : ', full'}"
										disabled={!sides[t].open}
										onclick={() => pick(g, sides, t)}
									>
										<img src="/ui/{t}-emblem.svg" alt="" /><b>{sides[t].open ? sideName[t].replace('Team ', '') : 'Full'}</b>
									</button>
								{/each}
							</div>
						{/if}
					</div>
				{/each}
			</div>
			<div class="go">
				<button class="launch" data-side={side} disabled={!side} onclick={go}>
					{#if game && side}
						<img src="/ui/{side}-emblem.svg" alt="" />Start {gameName[game]}<span aria-hidden="true">→</span>
					{:else}
						{game ? 'Magma or Aqua?' : 'Pick a cartridge'}
					{/if}
				</button>
				{#if error}<p class="note" role="alert">{error}</p>{/if}
			</div>
		{/if}
	{:catch e}
		<p class="note" role="alert">{e.message}</p>
	{/await}
</main>

<style>
	/* A poster, as the sign-in's front line: the same in both themes. */
	@property --front {
		syntax: '<percentage>';
		inherits: true;
		initial-value: 50%;
	}
	main {
		--cream: #fff8ee;
		--black: #14090f;
		--poster: 'Dela Gothic One', var(--font-display);
		--cart: clamp(190px, min(21vw, 46dvh), 350px);
		--front: 50%;
		--tile: max(2.8vw, 5dvh);
		box-sizing: border-box;
		max-width: none;
		height: calc(100svh - 47px - max(0px, env(safe-area-inset-top) - 8px));
		height: calc(100dvh - 47px - max(0px, env(safe-area-inset-top) - 8px));
		margin: 0;
		padding: 0 max(1rem, env(safe-area-inset-right)) max(1.25rem, env(safe-area-inset-bottom)) max(1rem, env(safe-area-inset-left));
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: space-evenly;
		color: var(--cream);
		transition: --front 700ms cubic-bezier(0.2, 1.5, 0.4, 1);
	}
	/* The picked side takes ground. */
	main[data-side='magma'] {
		--front: 63%;
	}
	main[data-side='aqua'] {
		--front: 37%;
	}
	h1,
	p {
		margin: 0;
	}

	.field {
		--lean: 14px;
		position: fixed;
		inset: 0;
		overflow: hidden;
		background: var(--black);
		pointer-events: none;
	}
	.field::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(#14090fd9, transparent 22%, transparent 70%, #14090fb3);
	}
	.land,
	.cut {
		position: absolute;
		inset: 0;
	}
	.cut {
		clip-path: var(--wide);
	}
	.ink {
		--o: -20px;
		background: var(--black);
	}
	.hot {
		--o: -13px;
		background: #ff6a35;
	}
	.cream {
		--o: -5px;
		background: var(--cream);
	}
	.cold {
		--o: 4px;
		background: #35c4ff;
	}
	.land.magma {
		background: #7a2417;
	}
	.land.aqua {
		--o: 12px;
		background: #0d4a86;
	}
	.land img {
		position: absolute;
		top: 52%;
		width: calc(var(--w) * var(--tile));
		max-width: none;
		image-rendering: pixelated;
		transform: translate(-50%, -50%);
	}
	.land.magma img {
		--w: 52; /* the picture in tiles: the town and its border */
		left: 28%;
		filter: saturate(1.15) contrast(1.1) brightness(0.8);
	}
	.land.aqua img {
		--w: 92;
		left: 74%;
		filter: saturate(1.1) contrast(1.05) brightness(0.72);
	}
	.land::after {
		content: '';
		position: absolute;
		inset: 0;
		mix-blend-mode: hard-light;
	}
	.land.magma::after {
		background:
			radial-gradient(90% 80% at 8% 105%, #ff5a1fcc, transparent 62%),
			linear-gradient(200deg, #3a0a0ecc, #c9301899 60%, #ff7a2a88);
	}
	.land.aqua::after {
		background:
			radial-gradient(90% 80% at 95% 105%, #1cc8ffbb, transparent 60%),
			linear-gradient(160deg, #04142ecc, #0a4f9a99 60%, #139be088);
	}
	.land {
		transition: filter 400ms ease;
	}
	main[data-side='aqua'] .land.magma,
	main[data-side='magma'] .land.aqua {
		filter: saturate(0.45) brightness(0.55);
	}

	.host {
		position: absolute;
		bottom: -17dvh;
		height: 66dvh;
		aspect-ratio: 210 / 280;
		transition:
			translate 500ms cubic-bezier(0.2, 1.3, 0.4, 1),
			scale 500ms cubic-bezier(0.2, 1.3, 0.4, 1),
			filter 400ms ease;
	}
	.cinder {
		left: -3vw;
		transform-origin: 0 100%;
	}
	.reef {
		right: -3vw;
		transform-origin: 100% 100%;
	}
	main[data-side='magma'] .cinder,
	main[data-side='aqua'] .reef {
		scale: 1.1;
	}
	main[data-side='magma'] .reef {
		translate: 14% 8%;
		filter: brightness(0.55);
	}
	main[data-side='aqua'] .cinder {
		translate: -14% 8%;
		filter: brightness(0.55);
	}

	h1,
	.carts,
	.go,
	.note {
		position: relative;
	}
	/* Lettered as the wordmark is on the sign-in. */
	h1,
	.team b,
	.either b,
	.full,
	.launch {
		font-family: var(--poster);
		font-weight: 400;
	}
	h1 {
		transform: rotate(-2deg) skewX(-8deg);
		font-size: clamp(1.7rem, min(5.4vw, 10dvh), 4.8rem);
		line-height: 1;
		letter-spacing: -0.03em;
		text-align: center;
		paint-order: stroke fill;
		-webkit-text-stroke: 0.2em var(--black);
		text-shadow: 0.04em 0.12em 0 var(--black);
	}
	.note {
		padding: 0.8rem 1.1rem;
		border-radius: 14px;
		background: var(--black);
		font-weight: 700;
	}

	.carts {
		display: grid;
		grid-template-columns: repeat(3, var(--cart));
		justify-content: center;
		gap: clamp(1rem, 4.5vw, 5.5rem);
	}
	.slot {
		display: grid;
		grid-template-columns: 100%;
		justify-items: center;
		align-content: start;
		gap: clamp(0.5rem, 2.4dvh, 1.4rem);
		width: var(--cart);
	}
	.cart {
		position: relative;
		width: 100%;
		padding: 0;
		border: 0;
		background: none;
		box-shadow: none;
		transition: filter 220ms ease;
	}
	.cart:is(:hover, :active):not(:disabled) {
		background: none;
		transform: none;
	}
	.cart:disabled {
		opacity: 1;
	}
	.chosen .slot:not(.picked) .cart:not(:hover, :disabled) {
		filter: brightness(0.6) saturate(0.7);
	}
	.cart:disabled :global(.cart3d) {
		filter: grayscale(0.9) brightness(0.5);
	}
	.cart:focus-visible,
	.either button:focus-visible,
	.launch:focus-visible {
		outline: 3px solid var(--cream);
		outline-offset: 5px;
		border-radius: 16px;
	}
	.full {
		position: absolute;
		left: 50%;
		top: 50%;
		transform: translate(-50%, -50%) rotate(-9deg) skewX(-8deg);
		padding: 0.15em 0.55em 0.2em;
		background: var(--cream);
		color: var(--black);
		font-size: calc(var(--cart) * 0.13);
		line-height: 1.1;
	}

	.team,
	.either {
		position: relative; /* over the picked cartridge's glow */
		z-index: 1;
	}
	.team,
	.either button {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 44px;
		box-sizing: border-box;
		border: 0;
		border-radius: 12px;
		background: var(--black);
		color: var(--cream);
		font-size: 1rem;
		line-height: 1;
		white-space: nowrap;
	}
	.team {
		padding: 0 0.95rem 0 0.6rem;
	}
	.team img,
	.either img {
		width: 28px;
		height: 28px;
	}
	.team span {
		color: var(--accent);
		font-size: 0.82rem;
		font-weight: 800;
	}
	.picked .team,
	.either button[aria-pressed='true'],
	.either button[aria-pressed='true']:hover {
		background: var(--accent);
		color: var(--black);
	}
	.picked .team img,
	.either button[aria-pressed='true'] img {
		filter: drop-shadow(0 0 1.5px var(--black)) drop-shadow(0 0 1.5px var(--black));
	}
	.picked .team span {
		color: inherit;
	}
	.either {
		display: flex;
		gap: 0.4rem;
	}
	.either button {
		padding: 0 0.85rem 0 0.55rem;
		box-shadow: none;
		cursor: pointer;
	}
	.either button:hover:not(:disabled) {
		background: color-mix(in srgb, var(--accent) 45%, var(--black));
	}
	.either button:disabled {
		opacity: 1;
		color: #a3979a;
		cursor: not-allowed;
	}
	.either button:disabled img {
		filter: grayscale(1) brightness(0.6);
	}
	.either.ask button:not(:disabled) {
		animation: ask 700ms ease-in-out infinite alternate;
	}
	.either.ask button + button {
		animation-delay: -700ms;
	}
	@keyframes ask {
		to {
			transform: translateY(-5px);
			background: color-mix(in srgb, var(--accent) 60%, var(--black));
		}
	}

	.go {
		display: grid;
		justify-items: center;
		gap: 0.6rem;
	}
	.launch {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 0.7rem;
		min-width: 20rem;
		height: 62px;
		padding: 0 2rem;
		border: 0;
		border-radius: 16px;
		background: var(--accent);
		color: var(--black);
		font-size: 1.35rem;
		letter-spacing: -0.02em;
		box-shadow: 0 6px 0 var(--black);
		cursor: pointer;
		transition:
			transform 120ms ease,
			box-shadow 120ms ease;
	}
	.launch img {
		width: 34px;
		height: 34px;
		filter: drop-shadow(0 0 2px var(--black)) drop-shadow(0 0 2px var(--black));
	}
	.launch:hover:not(:disabled) {
		background: var(--accent-tint);
		transform: translateY(-2px);
		box-shadow: 0 8px 0 var(--black);
	}
	.launch:active:not(:disabled) {
		transform: translateY(5px);
		box-shadow: 0 1px 0 var(--black);
	}
	.launch:disabled {
		opacity: 1;
		background: var(--black);
		color: var(--cream);
		box-shadow: none;
		cursor: default;
	}

	/* Upright: Magma on top, Aqua below. Each cartridge leans to one side, its host on the other. */
	@media (orientation: portrait) {
		main {
			--cart: min(54vw, 25dvh);
			--tile: max(5.5vw, 2.7dvh);
			--front: 50%;
			padding-bottom: max(0.9rem, env(safe-area-inset-bottom));
			justify-content: space-between;
		}
		main[data-side='magma'] {
			--front: 60%;
		}
		main[data-side='aqua'] {
			--front: 40%;
		}
		.cut {
			clip-path: var(--tall);
		}
		.ink {
			--o: -14px;
		}
		.hot {
			--o: -9px;
		}
		.cream {
			--o: -3px;
		}
		.cold {
			--o: 3px;
		}
		.land.aqua {
			--o: 8px;
		}
		.land img {
			left: 50%;
		}
		.land.magma img {
			top: 27%;
		}
		.land.aqua img {
			top: 76%;
		}
		.host {
			height: 40dvh;
		}
		.cinder {
			left: auto;
			right: -12vw;
			top: 9dvh;
			bottom: auto;
			transform-origin: 100% 0;
		}
		.reef {
			right: auto;
			left: -12vw;
			bottom: 2dvh;
			transform-origin: 0 100%;
		}
		main[data-side='magma'] .reef {
			translate: -14% 6%;
		}
		main[data-side='aqua'] .cinder {
			translate: 14% -6%;
		}
		h1 {
			font-size: min(8vw, 2.2rem);
		}
		.carts {
			grid-template-columns: 1fr;
			width: 100%;
			gap: 0;
			flex: 1;
			align-content: space-evenly;
		}
		.slot {
			gap: 0.45rem;
		}
		.sapphire {
			justify-self: start;
		}
		.emerald {
			justify-self: center;
		}
		.ruby {
			justify-self: end;
		}
		.team,
		.either button {
			min-height: 40px;
			font-size: 0.86rem;
		}
		.team img,
		.either img {
			width: 24px;
			height: 24px;
		}
		.team span {
			font-size: 0.74rem;
		}
		.go,
		.launch {
			width: 100%;
			min-width: 0;
		}
		.launch {
			height: 54px;
			font-size: 1.15rem;
		}
	}
	@media (max-width: 1000px) and (max-height: 720px) {
		.team span {
			display: none;
		}
	}
	/* Sideways phones. */
	@media (max-height: 500px) {
		main {
			--cart: min(23vw, 42dvh);
			padding-bottom: max(0.6rem, env(safe-area-inset-bottom));
		}
		h1 {
			font-size: 1.5rem;
		}
		.team,
		.either button {
			min-height: 36px;
			font-size: 0.78rem;
		}
		.team img,
		.either img {
			width: 22px;
			height: 22px;
		}
		.either button {
			padding: 0 0.55rem 0 0.35rem;
			gap: 0.3rem;
		}
		.launch {
			height: 44px;
			font-size: 1rem;
			box-shadow: 0 4px 0 var(--black);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		main,
		.land,
		.host,
		.either.ask button:not(:disabled) {
			animation: none;
			transition: none;
		}
	}
</style>
