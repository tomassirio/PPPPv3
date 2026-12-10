<script lang="ts">
	// A Hoenn gym badge as the trainer card draws it (/api/v1/badge/{n}.png, cut from a cartridge):
	// earned in full, not yet greyed and faint. size: CSS pixels, a multiple of 16 keeps it crisp.
	import { badgeArt } from '#lib/api.ts';
	import { badgeNames } from '#lib/score.ts';

	let { n, earned = true, size = 32 }: { n: number; earned?: boolean; size?: number } = $props();
	const name = $derived(`${badgeNames[n - 1]} Badge`);
</script>

<img class="badge" class:not={!earned} src={badgeArt(n)} alt={earned ? name : `${name}, not yet`} title={earned ? name : `${name}: not yet`} width={size} height={size} />

<style>
	.badge {
		display: inline-block;
		flex: none;
		vertical-align: middle;
		image-rendering: pixelated;
	}
	.not {
		filter: grayscale(1);
		opacity: 0.3;
	}
</style>
