<script lang="ts">
	// The hosts' scenes (2026-12-15-welcome-design.md) in the daily report's panel (HostDialogue):
	// the welcome ends on the tour question (tour, or skip: on to the season), the season briefing on
	// the two-colour sign-off and Let's play. Skip and Esc end it (done).
	import { loadPrefs } from './prefs.ts';
	import { VoiceSynth } from './voice.ts';
	import { faceOf, formatWelcome, type Line } from './welcome.ts';
	import HostDialogue from './HostDialogue.svelte';

	let {
		lines,
		chips = [],
		season = '',
		ask = false,
		onend
	}: { lines: Line[]; chips?: string[]; season?: string; ask?: boolean; onend: (answer: 'tour' | 'skip' | 'done') => void } = $props();

	let i = $state(0);
	let dialog: HTMLDialogElement | undefined = $state();
	const prefs = loadPrefs();
	let muted = $state(prefs.muted);
	const voice = new VoiceSynth(prefs.muted, prefs.volume);
	let answer: 'tour' | 'skip' | 'done' = 'done'; // Esc and Skip end it

	const line = $derived(lines[Math.min(i, lines.length - 1)]);
	const asking = $derived(ask && i === lines.length - 1);
	const topic = $derived(asking ? 'The tour' : line.panel === 'season' ? season || 'Your first day' : 'Welcome');

	function end(a: typeof answer) {
		answer = a;
		dialog?.close();
	}
	// Whatever ends the scene gets the focus: a disabled bubble drops it to the page, where the game's keys listen.
	const focus = (el: HTMLElement) => el.focus();
</script>

{#snippet actions(last: boolean)}
	{#if last}
		{#if ask}
			<button type="button" class="button" onclick={() => end('skip')}>Skip the tour</button>
			<button type="button" class="button primary" onclick={() => end('tour')} {@attach focus}>Show me around</button>
		{:else}
			<button type="button" class="button primary" onclick={() => end('done')} {@attach focus}>Let's play</button>
		{/if}
	{/if}
{/snippet}

<HostDialogue
	{lines}
	moodOf={faceOf}
	{voice}
	bind:muted
	bind:i
	bind:dialog
	format={formatWelcome}
	label={ask ? 'Welcome to PPPPv3' : 'Your first season'}
	eyebrow="Welcome to Hoenn"
	{chips}
	{topic}
	gold={line.panel === 'season' || asking}
	{actions}
	onclose={() => onend(answer)}
/>
