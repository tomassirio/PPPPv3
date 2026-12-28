<script lang="ts">
	// The hosts' welcome as a show (HostShow): it ends on the tour question.
	import type { Side } from './api.ts';
	import { songs } from './report.ts';
	import { faceOf, formatWelcome, type Line } from './welcome.ts';
	import HostShow from './HostShow.svelte';
	import ReportView from './ReportView.svelte';

	let {
		lines,
		side,
		chip,
		onend
	}: { lines: Line[]; side: Side; chip: string; onend: (answer: 'tour' | 'skip' | 'done') => void } = $props();

	let answer: 'tour' | 'skip' | 'done' = 'done'; // Esc and Skip end it
	const say = (a: typeof answer) => (close: () => void) => {
		answer = a;
		close();
	};
</script>

<HostShow
	{lines}
	{side}
	label="Welcome to PPPPv3"
	{chip}
	moodOf={faceOf}
	format={formatWelcome}
	song={() => songs.daily}
	end="Show me around"
	onend={say('tour')}
	other="Skip the tour"
	onother={say('skip')}
	onclose={() => onend(answer)}
>
	{#snippet view(line, calm)}<ReportView view={line.view} onpick={() => {}} {calm} />{/snippet}
</HostShow>
