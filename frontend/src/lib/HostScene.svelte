<script lang="ts">
	// The hosts' first words to a new Pib, as a show (HostShow): the welcome ends on the tour question (the tour, or on to
	// the season), the season briefing on the catchphrase.
	import type { Side } from './api.ts';
	import { songs } from './report.ts';
	import { faceOf, formatWelcome, type Line } from './welcome.ts';
	import HostShow from './HostShow.svelte';
	import ReportView from './ReportView.svelte';

	let {
		lines,
		side,
		chip,
		ask = false,
		onend
	}: { lines: Line[]; side: Side; chip: string; ask?: boolean; onend: (answer: 'tour' | 'skip' | 'done') => void } = $props();

	let answer: 'tour' | 'skip' | 'done' = 'done'; // Esc and Skip end it
	const say = (a: typeof answer) => (close: () => void) => {
		answer = a;
		close();
	};
</script>

<HostShow
	{lines}
	{side}
	label={ask ? 'Welcome to PPPPv3' : 'Your first season'}
	{chip}
	moodOf={faceOf}
	format={formatWelcome}
	song={() => songs.daily}
	end={ask ? 'Show me around' : "Let's play"}
	onend={say(ask ? 'tour' : 'done')}
	other={ask ? 'Skip the tour' : undefined}
	onother={say('skip')}
	onclose={() => onend(answer)}
>
	{#snippet view(line, calm)}<ReportView view={line.view} onpick={() => {}} {calm} />{/snippet}
</HostShow>
