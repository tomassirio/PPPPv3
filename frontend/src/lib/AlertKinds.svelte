<script lang="ts">
	// Settings' alert kinds (canvas SlateSettingsPhone "4 · Alerts", 8e): each kind on or off for the
	// bell, its bubbles and the email digest. The Pib's, on every device (ev:player).
	import * as brain from './api.ts';

	let { pib, onerror }: { pib: brain.Pib; onerror: (message: string) => void } = $props();
	const kinds: [string, string][] = [
		['flip', 'Zones your side lost'],
		['mention', 'Mentions and team pings'],
		['dm', 'Direct messages'],
		['help', 'A pupil calls for help'],
		['mentor', 'Mentor gifts'],
		['achievement', 'Achievements'],
		['stain', 'Reactions to your bloodstains']
	];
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

{#each kinds as [kind, label] (kind)}
	<label class="check">
		<input type="checkbox" checked={!off.includes(kind)} onchange={(e) => toggle(kind, e.currentTarget.checked)} />
		{label}
	</label>
{/each}

<style>
	.check {
		min-height: 40px;
		display: flex;
		align-items: center;
		gap: 10px;
	}
	input {
		width: 20px;
		height: 20px;
		accent-color: var(--accent);
	}
</style>
