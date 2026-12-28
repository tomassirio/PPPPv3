<script lang="ts">
	// Cinder or Reef, full body and alive (hosts/HostStage).
	import HostStage from './hosts/HostStage.svelte';
	import SungNotes from './SungNotes.svelte';
	import type { Mouth } from './hosts/motion.ts';
	import type { Host, Mood } from './report.ts';

	let {
		host,
		mood = 'happy',
		speaking = false,
		said,
		mouth
	}: {
		host: Host;
		mood?: Mood;
		speaking?: boolean;
		said?: string; // what is typed of the line so far, for the lips
		mouth?: () => Mouth; // while singing
	} = $props();
</script>

<div aria-hidden="true"><HostStage {host} {mood} {speaking} {said} {mouth} />{#if mouth}<SungNotes {host} />{/if}</div>

<style>
	div {
		position: relative;
	}
</style>
