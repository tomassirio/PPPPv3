<script lang="ts" module>
	// The rosette's pleats: n wedges around (32, 26), every other one lit; tips at r 25, dips at r 21.
	const n = 20;
	const at = (r: number, a: number) => `${(32 + r * Math.cos(a)).toFixed(2)},${(26 + r * Math.sin(a)).toFixed(2)}`;
	const edge = Array.from({ length: 2 * n }, (_, i) => at(i % 2 ? 21.5 : 25, (i * Math.PI) / n - Math.PI / 2)).join(' ');
	const wedges = Array.from({ length: n }, (_, i) => {
		const a = (2 * i * Math.PI) / n - Math.PI / 2;
		return `32,26 ${at(25, a)} ${at(21.5, a + Math.PI / n)}`;
	});
</script>

<script lang="ts">
	// The PPPPv1 and PPPPv2 Ribbons as the site draws them (our own vector art, never the game's): a
	// pleated rosette in the ribbon's colour around a gold ring, a dark medal with I or II, two
	// notched tails. v1 red, v2 blue.
	let { source, size = 64 }: { source: 'v1' | 'v2'; size?: number } = $props();
	const id = $props.id();
	const c = $derived(source === 'v1' ? { hi: '#ff8a6e', mid: '#e0483c', lo: '#9e2a22' } : { hi: '#8cc4ff', mid: '#3f86e8', lo: '#1f4d9c' });
</script>

<svg class="ribbon-mark" width={size} height={size} viewBox="0 0 64 64" role="img" aria-label="{source === 'v1' ? 'PPPPv1' : 'PPPPv2'} Ribbon">
	<defs>
		<linearGradient id="{id}-r" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color={c.hi} />
			<stop offset="0.55" stop-color={c.mid} />
			<stop offset="1" stop-color={c.lo} />
		</linearGradient>
		<linearGradient id="{id}-g" x1="0.2" y1="0" x2="0.8" y2="1">
			<stop offset="0" stop-color="#fff2b0" />
			<stop offset="0.45" stop-color="#f2c14e" />
			<stop offset="1" stop-color="#a8741c" />
		</linearGradient>
		<radialGradient id="{id}-m" cx="0.38" cy="0.32" r="0.8">
			<stop offset="0" stop-color="#3a4150" />
			<stop offset="1" stop-color="#11141b" />
		</radialGradient>
	</defs>
	<g stroke={c.lo} stroke-width="1.2" stroke-linejoin="round">
		<path d="M23 36 L32 41 L25 62 L20.5 56.5 L13.5 61 Z" fill="url(#{id}-r)" />
		<path d="M41 36 L32 41 L39 62 L43.5 56.5 L50.5 61 Z" fill="url(#{id}-r)" />
		<polygon points={edge} fill="url(#{id}-r)" />
	</g>
	{#each wedges as w, i (i)}<polygon points={w} fill="#fff" opacity="0.16" />{/each}
	<circle cx="32" cy="26" r="16" fill="url(#{id}-g)" stroke="#7a5212" stroke-width="1" />
	<circle cx="32" cy="26" r="12" fill="url(#{id}-m)" stroke="#5c3f0c" stroke-width="1" />
	<g fill="url(#{id}-g)">
		{#if source === 'v1'}
			<path d="M28 19h8v2.4h-2.4v9.2H36V33h-8v-2.4h2.4v-9.2H28z" />
		{:else}
			<path d="M23.5 19h17v2.4h-2.6v9.2h2.6V33h-17v-2.4h2.6v-9.2h-2.6zM29.4 21.4v9.2h5.2v-9.2z" fill-rule="evenodd" />
		{/if}
	</g>
	<ellipse cx="26" cy="18" rx="6" ry="3" fill="#fff" opacity="0.12" transform="rotate(-30 26 18)" />
</svg>

<style>
	.ribbon-mark {
		flex: none;
		filter: drop-shadow(0 2px 6px rgb(0 0 0 / 0.45));
	}
</style>
