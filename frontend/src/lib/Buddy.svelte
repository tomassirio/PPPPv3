<script lang="ts">
	// Your party's first Pokémon walking behind you, as Pikachu does in Yellow: drawn over the game on the
	// frame's camera, so it steps as you do. On /play (game set) it answers A or a tap by its friendship.
	//
	// ponytail: it is over the picture, so a treetop or a roof you walk under does not cover it; and you cover
	// it by your standing outline, a pixel or two off mid-step.
	import { onDestroy, untrack } from 'svelte';
	import BuddySprite from './BuddySprite.svelte';
	import { emotesURL, spriteSheet, type Game, type Progress } from './api.ts';
	import { BEHIND, BIG, buddyScale, faces, facing, follow, glance, idleInterval, looksAt, mood, shadowWidth, stands, statusCue, steps, type Mood, type Trail } from './buddy.ts';
	import { effects } from './calm.svelte.ts';
	import { camShift, popupClip, type Scene } from './ground.ts';
	import { frameOf, ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE, type Facing } from './ghosts.ts';
	import { live } from './live.svelte.ts';
	import { music } from './music.svelte.ts';

	let { scene = live, game, party }: { scene?: Scene; game?: Game; party?: Progress['party'] } = $props();

	let last: Trail | null = null; // follow() of the same camera is the same trail, so a derived may keep it
	const trail = $derived(scene.cam ? (last = follow(last, scene.cam)) : null);
	const dex = $derived(scene.here?.you.buddy ?? 0);
	/** Its 64x64 box on the screen, feet on its tile, in GBA pixels. */
	const box = $derived.by(() => {
		const cam = scene.cam;
		const at = cam && trail && dex && scene.here?.you.free ? stands(trail, cam) : null;
		if (!cam || !at) return null;
		const s = camShift(cam);
		return { x: ME_X + at.x - s.x - 24, y: ME_Y + at.y - s.y - 48 };
	});
	// Behind you unless it is further down: your outline, standing, is cut out of it.
	const you = $derived.by(() => {
		const y = scene.here?.you;
		const way = (['down', 'up', 'left', 'right'] as const)[(y?.facing || 1) - 1];
		return y?.game && y.sprite ? { sheet: spriteSheet(y.game, y.sprite), ...frameOf(way, false, 0) } : null;
	});
	const sheet = $derived(you?.sheet);
	let art = $state.raw<HTMLImageElement | null>(null);
	$effect(() => {
		if (!sheet) return;
		const img = new Image();
		img.onload = () => (art = img);
		img.src = sheet;
	});
	const frame = $derived(you?.frame ?? 0);
	const flip = $derived(you?.flip ?? false);
	const outline = $derived.by(() => {
		if (!art) return '';
		const s = 2;
		const c = document.createElement('canvas');
		[c.width, c.height] = [SCREEN_W * s, SCREEN_H * s];
		const g = c.getContext('2d')!;
		g.imageSmoothingEnabled = false;
		g.fillStyle = '#000';
		g.fillRect(0, 0, c.width, c.height);
		g.globalCompositeOperation = 'destination-out';
		if (flip) g.setTransform(-1, 0, 0, 1, (ME_X + 16) * s, (ME_Y - TILE) * s);
		else g.setTransform(1, 0, 0, 1, ME_X * s, (ME_Y - TILE) * s);
		g.drawImage(art, frame * 16, 0, 16, 32, 0, 0, 16 * s, 32 * s);
		return `url(${c.toDataURL()})`;
	});
	const behind = $derived(!!box && !!outline && box.y <= ME_Y - 48);
	const saysBottom = $derived.by(() => {
		const top = BIG.has(dex) ? 85 : Math.round(50 * buddyScale(dex));
		return box && box.y < ME_Y - 48 ? Math.min(50, top) : top;
	});

	const mon = $derived(party?.find((m) => m.dex === dex && !m.egg && m.hp > 0));
	const cue = $derived(statusCue(mon));
	const moving = $derived(!!trail && !!scene.cam && (scene.cam.dx !== 0 || scene.cam.dy !== 0) && (trail.fx !== trail.tx || trail.fy !== trail.ty));

	// HeartGold-style idle animation: gentle 2-frame bob in place when standing still, brisk step-synced cadence when moving.
	const rate = $derived(idleInterval(cue));
	let idleStep = $state(false);
	$effect(() => {
		if (effects.calm || !box || moving || rate <= 0) {
			idleStep = false;
			return;
		}
		const t = setInterval(() => (idleStep = !idleStep), rate);
		return () => clearInterval(t);
	});
	const step = $derived(!effects.calm && (moving ? !!trail && !!scene.cam && steps(trail, scene.cam) : idleStep));

	// Poké Ball pop-out entrance when appearing from a door/battle or switching lead Pokémon.
	let prevOut = 0;
	let popping = $state(false);
	let popKey = $state(0);
	let popTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		const cur = box ? dex : 0;
		const was = prevOut;
		prevOut = cur;
		if (cur && cur !== was && !effects.calm) {
			untrack(() => {
				popKey++;
				popping = true;
				clearTimeout(popTimer);
				popTimer = setTimeout(() => (popping = false), 380);
			});
		}
	});

	// Spontaneous idle life while standing still: occasional sideways glance, little hop, or heart emote.
	let idleGlance = $state<Facing | null>(null);
	let idleHop = $state(false);
	let idleEmote = $state<0 | 1 | 2 | null>(null);
	let idleN = 0;
	$effect(() => {
		if (effects.calm || !box || moving || said || cue === 'frz' || cue === 'slp') {
			idleGlance = null;
			idleHop = false;
			idleEmote = null;
			return;
		}
		let clear: ReturnType<typeof setTimeout> | undefined;
		const t = setInterval(() => {
			clearTimeout(clear);
			idleGlance = null;
			idleHop = false;
			idleEmote = null;
			const pick = idleN++ % 3;
			const friendship = scene.here?.you.friendship ?? 0;
			if (pick === 1 && cue !== 'low' && friendship >= 100) {
				idleHop = true;
				clear = setTimeout(() => (idleHop = false), 400);
			} else if (pick === 2 && cue !== 'low' && friendship >= 150) {
				idleEmote = 2;
				clear = setTimeout(() => (idleEmote = null), 1700);
			} else if (trail && scene.cam) {
				idleGlance = glance(faces(trail, scene.cam), idleN);
				clear = setTimeout(() => (idleGlance = null), 1400);
			}
		}, 12_000);
		return () => {
			clearInterval(t);
			clearTimeout(clear);
		};
	});

	// Talked to, it turns to you, or its back on you.
	const face = $derived.by(() => {
		if (!trail) return 'down';
		if (said) {
			const at = looksAt(trail.tx, trail.ty, trail.x, trail.y);
			return said.does === 'sulks' ? BEHIND[at] : at;
		}
		if (idleGlance) return idleGlance;
		return scene.cam ? faces(trail, scene.cam) : 'down';
	});

	let said = $state<(Mood & { n: number }) | null>(null);
	let typed = $state(0);
	let times = 0;
	let timer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => {
		clearTimeout(timer);
		clearTimeout(popTimer);
	});

	// Typewriter reveal for the GBA dialogue box (instant under reduced motion).
	$effect(() => {
		const s = said;
		if (!s) {
			typed = 0;
			return;
		}
		if (effects.calm) {
			typed = s.line.length;
			return;
		}
		typed = 0;
		const t = setInterval(() => {
			if (typed >= s.line.length) {
				clearInterval(t);
				return;
			}
			typed++;
		}, 22);
		return () => clearInterval(t);
	});

	function answer() {
		if (!box || !game) return;
		idleGlance = null;
		idleHop = false;
		idleEmote = null;
		said = {
			...mood(scene.here?.you.friendship ?? 0, mon?.nick || 'It', times, {
				cue,
				shiny: scene.here?.you.shiny,
				map: scene.here?.map
			}),
			n: ++times
		};
		if (said.does !== 'sulks') music.cry(game, dex);
		clearTimeout(timer);
		timer = setTimeout(() => (said = null), 4200);
	}
	/** A was pressed: it answers if you face it. */
	export function talk() {
		if (trail && box && facing(trail, scene.here?.you.facing)) answer();
	}
	// You walked on, or it went in: it is done talking.
	$effect(() => {
		if (!box || (scene.cam?.dx || scene.cam?.dy)) said = null;
	});
	const monAnim = $derived(effects.calm ? '' : said ? said.does : popping ? 'popping' : idleHop ? 'one-hop' : '');
</script>

<div class="layer" style:clip-path={popupClip(scene.cam)}>
	{#if box}
		<div class="mask" class:behind style:--you={behind ? outline : undefined}>
			<div class="buddy" style:left="{(box.x / SCREEN_W) * 100}%" style:top="{(box.y / SCREEN_H) * 100}%">
				<div class="stands">
					<span class="shadow" class:lift={step || idleHop || popping || said?.does === 'hops' || said?.does === 'dances'} style:width="{shadowWidth(dex)}%"></span>
					{#if popping}{#key popKey}<span class="flash" aria-hidden="true"></span>{/key}{/if}
					{#key `${said?.n ?? 0}-${popKey}`}
						<div class="mon {monAnim}"><BuddySprite {dex} shiny={scene.here?.you.shiny} {face} {step} bob={step} frozen={cue === 'frz'} shadow={false} /></div>
					{/key}
				</div>
				{#if game}<button type="button" aria-label={mon?.nick || 'Your Pokémon'} onmousedown={(e) => e.preventDefault()} onclick={answer}></button>{/if}
				{#if said}
					{#if said.emote !== null}
						{#key said.n}
							<div class="says" style:bottom="{saysBottom}%" aria-hidden="true">
								<span class="emotes">{#each { length: said.many }, i (i)}<i style:background-image="url({emotesURL})" style:background-position="{said.emote * 50}% 0" style:--i={i}></i>{/each}</span>
							</div>
						{/key}
					{/if}
				{:else if idleEmote !== null}
					<div class="says" style:bottom="{saysBottom}%" aria-hidden="true">
						<span class="emotes"><i style:background-image="url({emotesURL})" style:background-position="{idleEmote * 50}% 0" style:--i={0}></i></span>
					</div>
				{:else if cue && cue !== 'frz' && !effects.calm}
					<div class="cue {cue}" style:bottom="{saysBottom}%" aria-hidden="true">
						{#if cue === 'slp'}<i>Z</i><i>z</i>
						{:else if cue === 'psn'}<i></i><i></i>
						{:else}<i></i>{/if}
					</div>
				{/if}
			</div>
		</div>
		{#if said}
			{#key said.n}
				<button type="button" class="dialog" onmousedown={(e) => e.preventDefault()} onclick={() => (said = null)}>
					<span class="dialog-text" role="status">{said.line.slice(0, typed)}</span>
					{#if typed >= said.line.length}<i class="caret" aria-hidden="true"></i>{/if}
				</button>
			{/key}
		{/if}
	{/if}
</div>

<style>
	.layer {
		--px: calc(100cqw / 240);
		position: absolute;
		inset: 0;
		container-type: size;
		overflow: hidden;
		border-radius: 4px;
		pointer-events: none;
	}
	.mask {
		position: absolute;
		inset: 0;
	}
	.buddy {
		position: absolute;
		width: calc(64 / 240 * 100%);
		height: calc(64 / 160 * 100%);
	}
	.stands,
	.mon {
		position: relative;
		width: 100%;
		height: 100%;
	}
	.shadow {
		position: absolute;
		left: 50%;
		bottom: calc(1 / 64 * 100%);
		height: calc(5 / 64 * 100%);
		translate: -50% 0;
		border-radius: 50%;
		background: rgb(16 20 28 / 0.34);
		transition: scale 0.12s ease-out;
	}
	.shadow.lift {
		scale: 0.88;
	}
	.flash {
		position: absolute;
		left: 50%;
		bottom: calc(4 / 64 * 100%);
		width: calc(28 * var(--px));
		height: calc(28 * var(--px));
		translate: -50% 0;
		border-radius: 50%;
		background: radial-gradient(circle, rgb(255 255 255 / 0.95) 0%, rgb(255 232 150 / 0.7) 45%, transparent 72%);
		animation: ball-flash 0.34s ease-out forwards;
	}
	.behind {
		mask-image: var(--you);
		-webkit-mask-image: var(--you);
		mask-size: 100% 100%;
		-webkit-mask-size: 100% 100%;
		mask-repeat: no-repeat;
		-webkit-mask-repeat: no-repeat;
	}
	.buddy button,
	.buddy button:is(:hover, :active, :focus) {
		position: absolute;
		inset: 45% 22% 0;
		padding: 0;
		border: 0;
		background: none;
		box-shadow: none;
		transform: none;
		cursor: pointer;
		pointer-events: auto;
	}
	.says {
		position: absolute;
		left: 50%;
		display: grid;
		justify-items: center;
		gap: var(--px);
		width: max-content;
		max-width: calc(120 * var(--px));
		translate: -50% 0;
	}
	.emotes {
		display: flex;
		order: 1;
	}
	.emotes i {
		width: calc(16 * var(--px));
		height: calc(16 * var(--px));
		background-size: 300% 100%;
		image-rendering: pixelated;
		animation: pop 0.25s cubic-bezier(0.2, 1.8, 0.4, 1) calc(var(--i) * 0.15s) backwards;
	}
	/* Authentic GBA Hoenn dialogue box anchored at the bottom of the screen. */
	.dialog,
	.dialog:is(:hover, :active, :focus) {
		position: absolute;
		left: calc(6 * var(--px));
		right: calc(6 * var(--px));
		bottom: calc(5 * var(--px));
		min-height: calc(34 * var(--px));
		padding: calc(5 * var(--px)) calc(14 * var(--px)) calc(5 * var(--px)) calc(8 * var(--px));
		box-sizing: border-box;
		display: flex;
		align-items: center;
		border: calc(1.5 * var(--px)) solid #384050;
		border-radius: calc(4 * var(--px));
		background: #f8f8f0;
		box-shadow:
			inset 0 0 0 calc(2 * var(--px)) #5ea698,
			inset 0 0 0 calc(3 * var(--px)) #d8e8e2,
			0 calc(2 * var(--px)) calc(6 * var(--px)) rgb(0 0 0 / 0.45);
		color: #2e3440;
		font-family: var(--font-body);
		font-size: calc(8.2 * var(--px));
		font-weight: 700;
		line-height: 1.32;
		text-align: left;
		text-shadow: 0 calc(0.8 * var(--px)) 0 #d0d4dc;
		cursor: pointer;
		pointer-events: auto;
		transform: none;
		animation: dialog-in 0.14s ease-out backwards;
	}
	.dialog-text {
		display: block;
	}
	.caret {
		position: absolute;
		right: calc(6 * var(--px));
		bottom: calc(5 * var(--px));
		width: calc(6 * var(--px));
		height: calc(4.5 * var(--px));
		background: #d94136;
		clip-path: polygon(0 0, 100% 0, 50% 100%);
		animation: caret-bob 0.65s steps(2) infinite;
	}
	/* Subtle status & low-HP cues floating above the Pokémon. */
	.cue {
		position: absolute;
		left: 50%;
		translate: -50% 0;
		pointer-events: none;
	}
	.cue.slp i {
		position: absolute;
		left: calc(2 * var(--px));
		bottom: 0;
		font: 800 calc(6 * var(--px)) / 1 var(--font-pixel, monospace);
		color: #e8f1ff;
		text-shadow: 0 var(--px) 0 #1e2a45;
		animation: drift 2.2s ease-out infinite;
	}
	.cue.slp i:nth-child(2) {
		left: calc(6 * var(--px));
		font-size: calc(4.5 * var(--px));
		animation-delay: 1.1s;
	}
	.cue.psn i {
		position: absolute;
		left: calc(-3 * var(--px));
		bottom: 0;
		width: calc(4 * var(--px));
		height: calc(4 * var(--px));
		border-radius: 50%;
		background: #b85cf6;
		box-shadow: 0 0 0 var(--px) #3b1359;
		animation: drift 1.8s ease-out infinite;
	}
	.cue.psn i:nth-child(2) {
		left: calc(3 * var(--px));
		width: calc(3 * var(--px));
		height: calc(3 * var(--px));
		animation-delay: 0.9s;
	}
	.cue.brn i {
		position: absolute;
		left: 0;
		bottom: 0;
		width: calc(4 * var(--px));
		height: calc(5 * var(--px));
		border-radius: 50% 50% 50% 50% / 65% 65% 35% 35%;
		background: #ff7b29;
		box-shadow: 0 0 calc(2 * var(--px)) #ffd04a;
		animation: drift 1.4s ease-out infinite;
	}
	.cue.par i {
		position: absolute;
		left: calc(5 * var(--px));
		bottom: calc(-4 * var(--px));
		width: calc(4 * var(--px));
		height: calc(6 * var(--px));
		background: #ffe047;
		clip-path: polygon(55% 0, 100% 0, 45% 48%, 95% 48%, 15% 100%, 40% 56%, 0 56%);
		animation: blink-cue 1.5s steps(2) infinite;
	}
	.cue.low i {
		position: absolute;
		left: calc(7 * var(--px));
		bottom: calc(-5 * var(--px));
		width: calc(3.5 * var(--px));
		height: calc(5 * var(--px));
		border-radius: 50% 50% 50% 50% / 65% 65% 35% 35%;
		background: #7cd4ff;
		box-shadow: 0 0 0 calc(0.6 * var(--px)) #1b3d5c;
		animation: sweat 1.8s ease-in-out infinite;
	}
	.popping {
		transform-origin: 50% 100%;
		animation: pop-out 0.36s cubic-bezier(0.2, 1.35, 0.4, 1) backwards;
	}
	.one-hop {
		animation: hop 0.36s ease-out 1;
	}
	.hops {
		animation: hop 0.35s ease-out 2;
	}
	.dances {
		animation: hop 0.3s ease-out 5;
	}
	@keyframes hop {
		50% {
			translate: 0 -11%;
		}
	}
	@keyframes pop-out {
		0% {
			scale: 0.45;
			translate: 0 -8%;
			filter: brightness(2.2);
		}
		65% {
			scale: 1.05;
			translate: 0 -3%;
			filter: brightness(1.1);
		}
		100% {
			scale: 1;
			translate: 0 0;
			filter: none;
		}
	}
	@keyframes ball-flash {
		0% {
			opacity: 0.95;
			scale: 0.35;
		}
		100% {
			opacity: 0;
			scale: 1.35;
		}
	}
	@keyframes pop {
		from {
			opacity: 0;
			translate: 0 40%;
		}
	}
	@keyframes dialog-in {
		from {
			opacity: 0;
			translate: 0 calc(4 * var(--px));
		}
	}
	@keyframes caret-bob {
		0%,
		100% {
			translate: 0 0;
		}
		50% {
			translate: 0 calc(1.5 * var(--px));
		}
	}
	@keyframes drift {
		0% {
			opacity: 0;
			translate: 0 0;
		}
		20% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			translate: calc(2 * var(--px)) calc(-10 * var(--px));
		}
	}
	@keyframes blink-cue {
		0%,
		100% {
			opacity: 0;
		}
		50% {
			opacity: 1;
		}
	}
	@keyframes sweat {
		0%,
		100% {
			opacity: 0;
			translate: 0 0;
		}
		30% {
			opacity: 1;
			translate: 0 0;
		}
		80% {
			opacity: 0.9;
			translate: 0 calc(3 * var(--px));
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.mon,
		.emotes i,
		.flash,
		.cue i,
		.dialog,
		.caret {
			animation: none;
		}
	}
</style>
