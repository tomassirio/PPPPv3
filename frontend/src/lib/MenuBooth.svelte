<script lang="ts">
	// The foot of the menu is Cinder's and Reef's stage, in the reports' look: their colours meet at a torn seam, which
	// is the duet's balance; the side's own host stands in front, and rings spread behind whoever sings. Everything is
	// sized from the height the links leave over.
	import HostStage from './hosts/HostStage.svelte';
	import { danceMood } from './dance.ts';
	import { music } from './music.svelte.ts';
	import type { HostBalance } from './choir.ts';
	import { hostName, seam, type Host, type Mood } from './report.ts';

	let { front, mix }: { front: Host; mix: HostBalance } = $props();

	const sings = $derived({ cinder: music.cinderSinging, reef: music.reefSinging });
	// The one in front keeps their hands in, or they would cover the other's face; Reef's anthem arms go past it.
	const moodOf = (h: Host): Mood => {
		const mood = music.onAir ? danceMood[music.dance] : 'happy';
		if (h !== front || (h === 'reef' && mood === 'cheer')) return mood;
		return h === 'reef' ? 'smug' : 'happy';
	};
	const order = $derived<Host[]>(front === 'cinder' ? ['reef', 'cinder'] : ['cinder', 'reef']);

	// The panel's torn edge is drawn by the panel, outside its box: it learns here where the stage and the desk begin,
	// so that their colours run on to the tear.
	function edge(el: HTMLElement) {
		const panel = el.parentElement!;
		const seen = new ResizeObserver(() => {
			const h = el.offsetHeight;
			const desk = el.offsetTop + h - 30;
			const apart = getComputedStyle(el).position === 'absolute';
			panel.style.setProperty('--stage-at', apart ? '100%' : `${h > 78 ? el.offsetTop + h * 0.17 : desk}px`);
			panel.style.setProperty('--desk-at', apart ? '100%' : `${desk}px`);
		});
		seen.observe(el);
		seen.observe(panel);
		return () => seen.disconnect();
	}
</script>

<div class="booth" aria-hidden="true" {@attach edge} style:--cut="{seam({ magma: mix.cinder, aqua: mix.reef })}%">
	<div class="ground"><i></i></div>
	<div class="room">
		{#each order as h (h)}
			<div class="host {h}" class:front={h === front} class:on={sings[h]}>
				<HostStage host={h} mood={moodOf(h)} mouth={sings[h] ? () => music.mouthOf(h) : undefined} dancing={music.onAir} />
			</div>
		{/each}
	</div>
	<div class="desk">
		<b class="cinder">{hostName.cinder}</b>
		<b class="air" class:on={music.onAir}>On air</b>
		<b class="reef">{hostName.reef}</b>
	</div>
</div>

<style>
	.booth {
		container-type: size;
		position: relative;
		z-index: 1;
		flex: 1 1 0;
		min-height: 30px;
		max-height: 250px;
		margin-top: auto;
		pointer-events: none;
	}
	.ground {
		position: absolute;
		inset: 16cqh 0 0;
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, #0f3f73;
		clip-path: polygon(0 9%, 31% 3%, 33% 8%, 64% 1%, 67% 6%, 100% 0, 100% 100%, 0 100%);
	}
	.ground i {
		position: absolute;
		inset: 0;
		background: radial-gradient(#14090f38 1.4px, transparent 1.8px) 0 0 / 11px 11px, #c8412b;
		clip-path: polygon(0 0, calc(var(--cut) + 9%) 0, calc(var(--cut) + 3%) 34%, calc(var(--cut) + 8%) 37%, calc(var(--cut) - 5%) 100%, 0 100%);
		transition: clip-path 0.7s cubic-bezier(0.3, 1.35, 0.5, 1);
	}
	/* Their heads rise over the stage's edge; the desk and the panel's sides cut the rest. */
	.room {
		position: absolute;
		inset: 0;
		clip-path: inset(-20px 0 0);
	}
	.host {
		position: absolute;
		top: 17cqh;
		width: 118cqh;
		translate: -50% 0;
	}
	.host.front {
		top: 2cqh;
		width: 158cqh;
	}
	.host.cinder {
		left: 25%;
	}
	.host.reef {
		left: 76%;
	}
	.host.cinder.front {
		left: 33%;
	}
	.host.reef.front {
		left: 69%;
	}
	.host::before {
		content: '';
		position: absolute;
		left: 50%;
		top: 14%;
		width: 86%;
		aspect-ratio: 1;
		translate: -50% -34%;
		border-radius: 50%;
		background: repeating-radial-gradient(circle, transparent 0 15px, rgb(255 248 238 / 0.3) 16px 21px, transparent 22px);
		mask: radial-gradient(circle closest-side, #000 55%, transparent);
		opacity: 0;
		transition: opacity 250ms;
	}
	.host.on::before {
		opacity: 1;
		animation: ring 0.62s ease-out infinite alternate;
	}
	@keyframes ring {
		from {
			scale: 0.9;
		}
	}
	.desk {
		position: absolute;
		inset: auto 0 0;
		height: 30px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 14px;
		background: #14090f;
		font: 400 12px / 1.3 var(--poster);
		color: #fff8ee;
	}
	.desk b {
		padding: 2px 9px 4px;
		font-weight: 400;
	}
	.desk .cinder,
	.desk .reef {
		margin-bottom: 14px;
		box-shadow: 0 0 0 2px #fff8ee;
		rotate: -3deg;
		background: #c8412b;
	}
	.desk .reef {
		background: #1673c4;
		rotate: 2deg;
	}
	.air {
		font-size: 10px;
		text-transform: uppercase;
		color: rgb(255 248 238 / 0.42);
		transition: 200ms;
	}
	.air.on {
		background: #e63946;
		color: #fff8ee;
	}
	/* No room for faces: the names alone. */
	@container (max-height: 78px) {
		.ground,
		.room {
			display: none;
		}
		.desk b {
			margin: 0;
		}
	}
	/* A phone on its side: the free corner beside the name. */
	@media (max-height: 500px) and (max-width: 960px) {
		.booth {
			position: absolute;
			left: 196px;
			bottom: 0;
			width: 172px;
			height: 160px;
		}
		.air {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.host.on::before {
			animation: none;
		}
		.ground i {
			transition: none;
		}
	}
</style>
