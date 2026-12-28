<script lang="ts">
	// Cinder or Reef, head and shoulders: a still per mood that pops when the mood changes and nods while they speak.
	// ponytail: a picture, not the engine: at 46 to 148 px nobody reads lips. HostStage cropped to the bust if they do.
	import { moods, still } from './hosts/still.ts';
	import { hostName, type Host, type Mood } from './report.ts';

	let { host, mood, speaking }: { host: Host; mood: Mood; speaking: boolean } = $props();

	// all five are fetched ahead, so no mood is blank the first time it shows
	$effect(() => {
		for (const m of moods) new Image().src = still(host, m, true);
	});
</script>

{#key `${host}-${mood}`}<img class:speaking src={still(host, mood, true)} alt={hostName[host]} draggable="false" />{/key}

<style>
	img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: contain;
		border-radius: inherit;
		transform-origin: 50% 100%;
		animation: pop 320ms cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	.speaking {
		animation:
			pop 320ms cubic-bezier(0.34, 1.56, 0.64, 1),
			nod 420ms ease-in-out 320ms infinite alternate;
	}
	@keyframes pop {
		from {
			scale: 0.9 1.06;
		}
	}
	@keyframes nod {
		to {
			translate: 0 2%;
			rotate: 1.2deg;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		img,
		.speaking {
			animation: none;
		}
	}
</style>
