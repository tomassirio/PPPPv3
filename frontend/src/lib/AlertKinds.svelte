<script module lang="ts">
	const groups: [string, [string, string][]][] = [
		['The war', [['flip', 'Zones your side lost']]],
		[
			'People',
			[
				['mention', 'Mentions and team pings'],
				['dm', 'Direct messages'],
				['help', 'A pupil calls for help'],
				['stain', 'Reactions to your bloodstains']
			]
		],
		[
			'You',
			[
				['achievement', 'Achievements'],
				['mentor', 'Mentor gifts']
			]
		]
	];
	/** How many kinds there are (Settings shows how many are on). */
	export const KINDS = groups.reduce((n, [, kinds]) => n + kinds.length, 0);
</script>

<script lang="ts">
	// Settings' alert kinds (8e): each kind on or off for the
	// bell, its bubbles and the email digest. The Pib's, on every device (ev:player).
	import * as brain from './api.ts';
	import Switch from './Switch.svelte';

	let { pib, onerror }: { pib: brain.Pib; onerror: (message: string) => void } = $props();
	let off = $derived(pib.alertsOff ?? []); // written over while a change is on its way

	async function toggle(kind: string, on: boolean) {
		const before = off;
		off = on ? off.filter((k) => k !== kind) : [...off, kind];
		try {
			off = (await brain.setAlertsOff(off)).alertsOff;
		} catch (err) {
			off = before;
			onerror((err as Error).message);
		}
	}
</script>

{#each groups as [title, kinds] (title)}
	<section aria-label={title}>
		<h3>{title}</h3>
		{#each kinds as [kind, label] (kind)}<Switch {label} checked={!off.includes(kind)} onchange={(on) => toggle(kind, on)} />{/each}
	</section>
{/each}

<style>
	section {
		display: grid;
		grid-template-columns: 9.5rem minmax(0, 1fr);
		gap: 7px 1rem;
	}
	h3 {
		margin: 0.35em 0 0 0.1em;
		rotate: -3deg;
		transform-origin: left center;
		font: 400 1.9rem/1.1 var(--poster);
		letter-spacing: -0.03em;
		-webkit-text-stroke: 0.2em var(--black);
		paint-order: stroke fill;
		white-space: nowrap;
	}
	section > :global(label) {
		grid-column: 2;
	}
	@media (max-width: 767px) {
		section {
			grid-template-columns: minmax(0, 1fr);
		}
		section > :global(label) {
			grid-column: 1;
		}
	}
</style>
