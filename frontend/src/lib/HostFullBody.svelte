<script lang="ts">
	// Cinder or Reef, full body and alive (hosts/HostStage).
	import HostStage from './hosts/HostStage.svelte';
	import type { Host, Mood } from './report.ts';

	let {
		host,
		mood = 'happy',
		speaking = false,
		said
	}: {
		host: Host;
		mood?: Mood;
		speaking?: boolean;
		said?: string; // what is typed of the line so far, for the lips
	} = $props();
</script>

<div aria-hidden="true"><HostStage {host} {mood} {speaking} {said} /></div>
