<script lang="ts">
	// Your party's first Pokémon walking behind you, as Pikachu does in Yellow: drawn over the game on the
	// frame's camera, so it steps as you do. On /play (game set) it answers A or a tap by its friendship.
	//
	// ponytail: it is over the picture, so a treetop or a roof you walk under does not cover it; and you cover
	// it by your standing outline, a pixel or two off mid-step.
	import { onDestroy } from 'svelte';
	import BuddySprite from './BuddySprite.svelte';
	import { emotesURL, spriteSheet, type Game, type Progress } from './api.ts';
	import { BEHIND, BIG, buddyScale, faces, facing, follow, looksAt, mood, stands, steps, type Mood, type Trail } from './buddy.ts';
	import { effects } from './calm.svelte.ts';
	import { camShift, popupClip, type Scene } from './ground.ts';
	import { frameOf, ME_X, ME_Y, SCREEN_H, SCREEN_W, TILE } from './ghosts.ts';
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

	// Talked to, it turns to you, or its back on you.
	const face = $derived.by(() => {
		if (!trail) return 'down';
		if (!said) return scene.cam ? faces(trail, scene.cam) : 'down';
		const at = looksAt(trail.tx, trail.ty, trail.x, trail.y);
		return said.does === 'sulks' ? BEHIND[at] : at;
	});
	const mon = $derived(party?.find((m) => m.dex === dex && !m.egg && m.hp > 0));
	let said = $state<(Mood & { n: number }) | null>(null);
	let times = 0;
	let timer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(timer));

	function answer() {
		if (!box || !game) return;
		said = { ...mood(scene.here?.you.friendship ?? 0, mon?.nick || 'It', times), n: ++times };
		if (said.does !== 'sulks') music.cry(game, dex);
		clearTimeout(timer);
		timer = setTimeout(() => (said = null), 3000);
	}
	/** A was pressed: it answers if you face it. */
	export function talk() {
		if (trail && box && facing(trail, scene.here?.you.facing)) answer();
	}
	// You walked on, or it went in: it is done talking.
	$effect(() => {
		if (!box || (scene.cam?.dx || scene.cam?.dy)) said = null;
	});
</script>

<div class="layer" style:clip-path={popupClip(scene.cam)}>
	{#if box}
		<div class="mask" class:behind style:--you={behind ? outline : undefined}>
			<div class="buddy" style:left="{(box.x / SCREEN_W) * 100}%" style:top="{(box.y / SCREEN_H) * 100}%">
				<div class="stands">
					{#key said?.n}
						<div class="mon {effects.calm ? '' : (said?.does ?? '')}"><BuddySprite {dex} shiny={scene.here?.you.shiny} {face} step={!effects.calm && !!trail && !!scene.cam && steps(trail, scene.cam)} /></div>
					{/key}
				</div>
				{#if game}<button type="button" aria-label={mon?.nick || 'Your Pokémon'} onmousedown={(e) => e.preventDefault()} onclick={answer}></button>{/if}
				{#if said}
					{#key said.n}
						<div class="says" style:bottom="{saysBottom}%" role="status">
							{#if said.emote !== null}
								<span class="emotes" aria-hidden="true">{#each { length: said.many }, i (i)}<i style:background-image="url({emotesURL})" style:background-position="{said.emote * 50}% 0" style:--i={i}></i>{/each}</span>
							{/if}
							<p>{said.line}</p>
						</div>
					{/key}
				{/if}
			</div>
		</div>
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
		width: 100%;
		height: 100%;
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
	p {
		margin: 0;
		padding: calc(2 * var(--px)) calc(4 * var(--px));
		border-radius: calc(4 * var(--px));
		background: rgb(13 14 23 / 0.9);
		color: #fff;
		font-size: calc(7 * var(--px));
		line-height: 1.3;
		text-align: center;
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
	@keyframes pop {
		from {
			opacity: 0;
			translate: 0 40%;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.mon,
		.emotes i {
			animation: none;
		}
	}
</style>
