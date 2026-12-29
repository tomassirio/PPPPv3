<script lang="ts">
	// The hosts' welcome as a show (HostShow): it ends on the tour question. bye: their goodbye after it, which asks nothing.
	import type { Side } from './api.ts';
	import { songs } from './report.ts';
	import { closing, faceOf, formatWelcome, type Line } from './welcome.ts';
	import HostShow from './HostShow.svelte';
	import ReportView from './ReportView.svelte';

	let {
		lines,
		side,
		chip,
		bye = false,
		onend
	}: { lines: Line[]; side: Side; chip: string; bye?: boolean; onend: (answer: 'tour' | 'skip' | 'done') => void } = $props();

	// A season's end told in it has the finale's songs.
	const won = $derived(lines.findIndex((l) => l.set.party));
	const song = (i: number) => (!closing.includes(lines[i].view.kind) ? songs.daily : won >= 0 && i >= won ? songs.won : songs.count);

	let answer: 'tour' | 'skip' | 'done' = 'done'; // Esc and Skip end it
	const say = (a: typeof answer) => (close: () => void) => {
		answer = a;
		close();
	};
</script>

<HostShow
	{lines}
	{side}
	label={bye ? 'Enjoy PPPPv3' : 'Welcome to PPPPv3'}
	{chip}
	moodOf={faceOf}
	format={formatWelcome}
	{song}
	tease={(l) => (l.view.kind === 'won' ? [`Season ${l.view.n}`, 'goes to'] : [])}
	onreveal={(v) => v.grandFanfare()}
	end={bye ? "Let's play" : 'Show me around'}
	onend={say(bye ? 'done' : 'tour')}
	other={bye ? undefined : 'Skip the tour'}
	onother={say('skip')}
	onclose={() => onend(answer)}
>
	{#snippet view(line, calm)}<ReportView view={line.view} onpick={() => {}} {calm} />{/snippet}
</HostShow>
