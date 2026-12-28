<script lang="ts" generics="K extends string">
	// A screen's rules as a lesson by Cinder and Reef: HostShow in chapters, on squared paper, with a board between them
	// for each rule's picture (pic; it moves with the chapter's lines: beat). onother leaves the screen, and the lesson.
	import { untrack, type Snippet } from 'svelte';
	import type { Side } from './api.ts';
	import { songs, type ShowLine } from './report.ts';
	import { chips, type Chapter, type Line } from './rulestalk.ts';
	import HostShow from './HostShow.svelte';

	let {
		told,
		side,
		label,
		pic,
		other,
		onother,
		onclose
	}: { told: Chapter<K>[]; side: Side; label: string; pic: Snippet<[K, number]>; other?: string; onother?: () => void; onclose: () => void } = $props();

	type Page = ShowLine & Line & { view: Chapter<K>; beat: number };
	// As it was when the lesson began: the map's poll never starts a line over.
	const lines = untrack(() => told).flatMap((c): Page[] => c.lines.map((l, beat) => ({ ...l, beat, chapter: c.head, view: c, set: { at: 'both', seam: [50, 50], ground: 'blank' } })));
</script>

<HostShow {lines} {side} {label} chip={label} moodOf={(l, h) => (h === l.host ? l.mood : 'happy')} format={chips} song={() => songs.daily} end="Got it" {other} onother={() => onother?.()} {onclose}>
	{#snippet view(l, calm)}
		<div class="board" class:calm>
			<h2>{l.view.head}</h2>
			<div class="pic">{@render pic(l.view.key, l.beat)}</div>
		</div>
	{/snippet}
</HostShow>

<style>
	.board {
		--text: #fff8ee;
		--text-2: #fff8eee0;
		--muted: #fff8eebd;
		box-sizing: border-box;
		height: 100%;
		display: flex;
		flex-direction: column;
		border: 9px solid #b4703a;
		outline: 4px solid #14090f;
		background: radial-gradient(ellipse at 50% 35%, #2c5a4b, #17342b);
		color: var(--text);
		animation: up 0.42s cubic-bezier(0.2, 1.5, 0.4, 1) both;
	}
	@keyframes up {
		from {
			opacity: 0;
			transform: translateY(5cqh) rotate(-3deg);
		}
	}
	h2 {
		margin: 0;
		padding: 2.6cqh 3cqw 1cqh;
		font: 400 min(8cqw, 9.5cqh) / 1.05 var(--poster);
		text-align: center;
		color: #f2c14e;
	}
	/* The pictures are drawn small, for 330 by 170 px, and scaled whole. */
	.pic {
		--fit: min(tan(atan2(94cqw, 330px)), tan(atan2(76cqh, 170px)));
		--pic: 78cqh;
		flex: 1;
		min-height: 0;
		display: grid;
		place-items: center;
		overflow: hidden;
	}
	.calm,
	.calm :global(*) {
		animation: none !important;
		transition: none !important;
	}
</style>
