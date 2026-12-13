<script lang="ts" module>
	const outline =
		'M4 25 Q4 15 14 15 H35 L43.5 6 Q45.5 4 48.5 4 H151.5 Q154.5 4 156.5 6 L165 15 H186 Q196 15 196 25 V36 ' +
		'A5 5 0 0 0 196 46 V128 Q196 134 190 134 H10 Q4 134 4 128 V46 A5 5 0 0 0 4 36 Z';
</script>

<script lang="ts">
	import type { Game } from './api.ts';
	import { gameName } from './names.ts';

	// A handheld cartridge drawn by us: translucent gem shell, our own pixel gem on the label.
	// No logos, box art or game graphics. The picker styles it from outside (lift, glow via --glow).
	let { game }: { game: Game } = $props();
	// The gem, 7×6 pixels: h shine, l light, c gem colour, d deep.
	const gem = ['.lllll.', 'lhlcccd', 'lccccdd', '.cccdd.', '..cdd..', '...d...'];
	const px = gem.flatMap((row, y) => [...row].flatMap((k, x) => (k === '.' ? [] : [{ k, x, y }])));
	const id = $props.id();
</script>

<svg class="gba {game}" viewBox="0 0 200 136" aria-hidden="true">
	<defs>
		<linearGradient id="{id}-shell" x1="0" y1="0" x2="0.35" y2="1">
			<stop offset="0" style="stop-color: var(--hi)" />
			<stop offset="0.35" style="stop-color: var(--c)" />
			<stop offset="1" style="stop-color: var(--d)" />
		</linearGradient>
		<linearGradient id="{id}-label" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" style="stop-color: var(--d)" />
			<stop offset="1" stop-color="#0b0e12" />
		</linearGradient>
		<radialGradient id="{id}-halo" cx="0.5" cy="0.4" r="0.5">
			<stop offset="0" style="stop-color: var(--c)" stop-opacity="0.75" />
			<stop offset="1" style="stop-color: var(--c)" stop-opacity="0" />
		</radialGradient>
		<linearGradient id="{id}-shine" x1="0" y1="0" x2="1" y2="0">
			<stop offset="0" stop-color="#fff" stop-opacity="0.38" />
			<stop offset="1" stop-color="#fff" stop-opacity="0" />
		</linearGradient>
		<clipPath id="{id}-clip"><path d={outline} /></clipPath>
	</defs>
	<!-- shell: top ridge, grip notches on both sides -->
	<path d={outline} fill="url(#{id}-shell)" fill-opacity="0.9" />
	<g clip-path="url(#{id}-clip)">
		<!-- the board and its contacts, seen through the shell -->
		<rect x="16" y="104" width="168" height="40" rx="3" fill="#06241a" opacity="0.45" />
		{#each { length: 20 } as _, i}
			<rect x={27 + i * 7.5} y="121" width="4" height="12" rx="1" fill="#f2c14e" opacity="0.55" />
		{/each}
		<!-- grip ridges on the top -->
		{#each [7, 10] as y}
			<rect x="62" {y} width="76" height="1.2" rx="0.6" fill="#000" opacity="0.25" />
		{/each}
		<polygon points="-10,0 78,0 22,136 -10,136" fill="url(#{id}-shine)" opacity="0.55" />
	</g>
	<path d={outline} fill="none" style="stroke: var(--d)" stroke-width="2" />
	<path d="M14 15 H35 L43.5 6 Q45.5 4 48.5 4 H151.5 Q154.5 4 156.5 6 L165 15 H186" fill="none" stroke="#fff" stroke-opacity="0.45" stroke-width="1.2" />
	<!-- label, in its recess -->
	<rect x="19" y="21" width="162" height="88" rx="5" style="fill: var(--d)" opacity="0.8" />
	<rect x="22" y="24" width="156" height="82" rx="3" fill="url(#{id}-label)" />
	<rect x="22" y="24" width="156" height="7" style="fill: var(--c)" opacity="0.9" />
	{#each { length: 12 } as _, i}
		<rect x={26 + i * 13} y="26.5" width="6" height="2" fill="#fff" opacity="0.35" />
	{/each}
	<ellipse cx="100" cy="56" rx="50" ry="28" fill="url(#{id}-halo)" />
	<g transform="translate(75.5 35)">
		{#each px as p (`${p.x},${p.y}`)}
			<rect class={p.k} x={p.x * 7} y={p.y * 7} width="7.2" height="7.2" />
		{/each}
	</g>
	<text x="100" y="98" text-anchor="middle">{gameName[game].toUpperCase()}</text>
</svg>

<style>
	.gba {
		display: block;
		width: 100%;
		height: auto;
		overflow: visible;
	}
	.ruby {
		--c: #d92a3f;
		--hi: #ff8f8f;
		--d: #5e0b16;
		--glow: #ff4a5e;
	}
	.sapphire {
		--c: #2b63e6;
		--hi: #9cc4ff;
		--d: #0c2462;
		--glow: #4d8dff;
	}
	.emerald {
		--c: #1ba34f;
		--hi: #8ff0ae;
		--d: #06491f;
		--glow: #34d672;
	}
	.h {
		fill: #fff;
	}
	.l {
		fill: var(--hi);
	}
	.c {
		fill: var(--c);
	}
	.d {
		fill: var(--d);
	}
	text {
		font-family: var(--font-pixel);
		font-size: 16px;
		letter-spacing: 1px;
		fill: #fff;
	}
</style>
