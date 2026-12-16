<script lang="ts">
	// Record broken (canvas MotionDesk): you just took #1 of a record. The stopwatch rattles, gold rays
	// turn behind it, the value stamps down; 3.4 s over the page, never taking a click. Meanwhile the
	// host says it in a toast (a `record` bubble) with Open card, readable after the stamp fades. The
	// browser remembers each record's rank (localStorage); the first look only remembers.
	// ponytail: your card every 5 minutes, not a push; a live `record` message makes it instant (and
	// gives others their bubble) once the brain says when a #1 changes hands.
	import { trainer, type PibRecord } from '#lib/api.ts';
	import { newRecords, remember, remembered } from '#lib/motion.ts';
	import { recordValue } from '#lib/score.ts';
	import { live } from '#lib/live.svelte.ts';
	import { untrack } from 'svelte';

	let { pib }: { pib: number } = $props();
	const KEY = 'pppp.records.seen';
	let queue = $state<PibRecord[]>([]);
	const shown = $derived(queue[0]);
	$effect(() => {
		const r = shown;
		const href = `/trainer/${pib}`;
		// untracked: the bubble stack is read inside, and this runs once per record shown
		if (r) untrack(() => live.bubble({ kind: 'record', title: `New record: ${r.name}, ${recordValue(r.id, r.value)}`, line: '', action: 'Open card', href }));
	});

	$effect(() => {
		const me = pib;
		const look = () =>
			trainer(me).then((c) => {
				const seen = remembered<Record<string, Record<string, number>>>(KEY, {});
				const mine = seen[me];
				if (mine) queue = [...queue, ...newRecords(mine, c.records)];
				remember(KEY, { ...seen, [me]: Object.fromEntries(c.records.map((r) => [r.id, r.rank])) });
			}, () => {});
		look();
		const t = setInterval(look, 5 * 60_000);
		return () => clearInterval(t);
	});
</script>

{#if shown}
	{#key shown}
		<div class="moment" role="status" onanimationend={(e) => e.target === e.currentTarget && (queue = queue.slice(1))}>
			<div class="stage">
				<span class="rays" aria-hidden="true"></span>
				<svg class="watch" viewBox="0 0 16 16" shape-rendering="crispEdges" aria-hidden="true">
					<path fill="#2b2410" d="M6 0h4v1H9v1h2v1h1v1h1v1h1v6h-1v1h-1v1h-1v1H9v1H7v-1H5v-1H4v-1H3v-1H2V5h1V4h1V3h1V2h2V1H6zM12 2h2v2h-1V3h-1z" />
					<path fill="#f2c94c" d="M7 3h2v1h2v1h1v2h1v2h-1v2h-1v1H9v1H7v-1H5v-1H4V9H3V7h1V5h1V4h2z" />
					<path fill="#fff6d8" d="M7 4h2v1h1v1h1v4h-1v1H9v1H7v-1H6v-1H5V6h1V5h1z" />
					<path fill="#2b2410" d="M7 5h1v3h2v1H7z" />
				</svg>
				<span class="stamp"><b>NEW RECORD {recordValue(shown.id, shown.value)}</b><small>{shown.name}</small></span>
			</div>
		</div>
	{/key}
{/if}

<style>
	.moment {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: grid;
		place-items: center;
		pointer-events: none;
		animation: hold 3.4s linear both;
	}
	.stage {
		position: relative;
		display: grid;
		place-items: center;
		width: 260px;
		height: 220px;
	}
	.rays {
		position: absolute;
		inset: 0;
		border-radius: 50%;
		background: repeating-conic-gradient(rgb(242 201 76 / 0.35) 0 12deg, transparent 12deg 30deg);
		mask: radial-gradient(closest-side, #000 55%, transparent);
		animation: rays 3.4s ease-out both;
	}
	.watch {
		position: relative;
		width: 96px;
		height: 96px;
		filter: drop-shadow(0 6px 18px rgb(0 0 0 / 0.5));
		animation: shake 3.4s ease-out both;
	}
	.stamp {
		position: absolute;
		bottom: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		max-width: calc(100vw - 24px);
		box-sizing: border-box;
		padding: 6px 14px;
		border-radius: 8px;
		background: var(--gold);
		color: #2b2410;
		text-align: center;
		box-shadow: 0 6px 24px rgb(0 0 0 / 0.45);
		animation: stamp 3.4s ease-out both;
	}
	.stamp b {
		font-family: var(--font-pixel);
		font-weight: 400;
		font-size: clamp(14px, 4.5vw, 18px);
	}
	.stamp small {
		font-size: 12px;
		font-weight: 600;
	}
	@keyframes hold {
		to {
			visibility: hidden;
		}
	}
	@keyframes shake {
		0%,
		22%,
		100% {
			transform: rotate(0);
		}
		4% {
			transform: rotate(-12deg);
		}
		8% {
			transform: rotate(10deg);
		}
		12% {
			transform: rotate(-8deg);
		}
		16% {
			transform: rotate(6deg);
		}
		90% {
			opacity: 1;
		}
		100% {
			opacity: 0;
		}
	}
	@keyframes rays {
		0%,
		18% {
			opacity: 0;
			transform: scale(0.3) rotate(0);
		}
		30% {
			opacity: 1;
			transform: scale(1) rotate(30deg);
		}
		80% {
			opacity: 1;
			transform: scale(1.1) rotate(90deg);
		}
		100% {
			opacity: 0;
			transform: scale(1.1) rotate(110deg);
		}
	}
	@keyframes stamp {
		0%,
		22% {
			opacity: 0;
			transform: scale(2.4);
		}
		30% {
			opacity: 1;
			transform: scale(0.92);
		}
		34%,
		85% {
			opacity: 1;
			transform: scale(1);
		}
		100% {
			opacity: 0;
		}
	}
	@keyframes fade {
		0%,
		100% {
			opacity: 0;
		}
		12%,
		85% {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.rays,
		.watch,
		.stamp {
			animation: none;
		}
		.stage {
			animation: fade 3.4s ease-out both;
		}
	}
</style>
