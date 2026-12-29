<script lang="ts">
	// PIBTENDO ADVANCE, printed on the GBA's screen lens; PPPP ADVANCE on /play's bars.
	let { word = 'PIBTENDO' }: { word?: 'PIBTENDO' | 'PPPP' } = $props();
	const id = $props.id(); // each its own foil: a gradient inside a hidden svg paints nobody else's
</script>

<svg viewBox={word === 'PPPP' ? '46 0 172 18' : '0 0 218 18'} style:--foil="url(#foil-{id})" role="img" aria-label="{word} ADVANCE" height="13" fill="none" xmlns="http://www.w3.org/2000/svg">
	<defs>
		<linearGradient id="foil-{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0%" stop-color="#f3f6fb" />
			<stop offset="48%" stop-color="#aeb7c4" />
			<stop offset="100%" stop-color="#d8dfe9" />
		</linearGradient>
	</defs>
	<text x="100" y="14.4" text-anchor="end" class="gba-word">{word}</text>
	<g style:stroke="var(--foil)" stroke-width="1.75" stroke-linecap="butt" stroke-linejoin="round">
		<!-- A -->
		<path d="M107 14.3 L113.5 6.4 L120 14.3 M109.8 11.7 H117.2" />
		<!-- D -->
		<path d="M124 6.5 H131.2 C134.8 6.5 136 8 136 10.4 C136 12.8 134.8 14.3 131.2 14.3 H124 Z" />
		<!-- V -->
		<path d="M139.2 6.3 L145.4 14.2 L151.6 6.3" />
		<!-- A -->
		<path d="M153.8 14.3 L160.3 6.4 L166.8 14.3 M156.6 11.7 H164" />
		<!-- N -->
		<path d="M170.8 14.5 V6.6 L181.6 14.1 V6.2" />
		<!-- C -->
		<path d="M196.4 6.5 H189.6 C186.6 6.5 185.8 8 185.8 10.4 C185.8 12.8 186.6 14.3 189.6 14.3 H196.4" />
		<!-- E -->
		<path d="M210.4 6.5 H200.6 V14.3 H210.4 M200.6 10.4 H208.6" />
	</g>
</svg>

<style>
	svg {
		display: block;
		height: 11px;
		width: auto;
	}
	.gba-word {
		fill: var(--foil);
		font-family: var(--font-display);
		font-size: 14.2px;
		font-weight: 900;
		font-style: italic;
		letter-spacing: 0.03em;
	}
</style>
