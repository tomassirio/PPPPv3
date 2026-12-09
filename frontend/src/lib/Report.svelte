<script lang="ts">
	// The daily report (4c): a full-screen overlay where Cinder (Magma) and Marlin (Aqua) read last
	// night's tick, then hand over the day's reward. The bubble is a button: a tap, a click, Space or
	// Enter advances (a native dialog: the game's keys ignore it). Skip is always there; Claim on the
	// last line. Height from CSS dvh, never JS.
	import { claimReward, type Report } from './api.ts';
	import { hostName, lines, type Host } from './report.ts';
	import { giftCard } from './alerts.ts';
	import { live } from './live.svelte.ts';

	let { report, preview = '', onclose }: { report: Report; preview?: string; onclose: () => void } = $props();

	const said = $derived(lines(report));
	let i = $state(0);
	let claiming = $state(false);
	let dialog: HTMLDialogElement | undefined = $state();
	const line = $derived(said[i]);
	const last = $derived(i === said.length - 1);

	$effect(() => {
		dialog?.showModal();
	});

	function close() {
		dialog?.close();
	}

	// Focus on whatever ends the report: a disabled bubble drops focus to the body, where the game's
	// keys listen (input.ts ignores only keys inside the dialog).
	const focus = (el: HTMLElement) => el.focus();

	async function claim() {
		if (claiming) return; // not disabled: that too would drop focus to the game
		claiming = true;
		try {
			const w = await claimReward(preview);
			live.bubble({ kind: 'gift', ...giftCard({ item: w.name, qty: w.qty }, false) });
			if (w.bonus) live.bubble({ kind: 'gift', ...giftCard({ item: w.bonus.name, qty: w.bonus.qty }, false) });
		} catch {
			// 409: claimed already (another tab): nothing to pay twice
		}
		close();
	}

	// 10 × 10 pixel portraits, drawn here (no Nintendo art). A row per string; the salty face swaps
	// the mouth row for a frown.
	const colours: Record<string, string> = {
		R: '#e85d3f', r: '#9e3119', B: '#38b6ff', b: '#156e9e', S: '#f2c79b', k: '#1b1b1b', m: '#b5523b', w: '#edebe3'
	};
	const faces: Record<Host, string[]> = {
		cinder: ['..RRRRRR..', '.RRRRRRRR.', 'RRrrrrrrRR', 'RrSSSSSSrR', '.SSkSSkSS.', '.SSSSSSSS.', '.SSmmmmSS.', '..SSSSSS..', '.rRRSSRRr.', 'RRRRRRRRRR'],
		marlin: ['..........', '.bBBBBBBb.', 'bBwBBBBBBb', '.BSSSSSSB.', '.SSkSSkSS.', '.SSSSSSSS.', '.SSmmmmSS.', '..SSSSSS..', '.bwBSSBwb.', 'BBwBBBBwBB']
	};
	const frown = '.SmSSSSmS.';
	const pixels = (host: Host, salty: boolean) =>
		faces[host].flatMap((row, y) =>
			[...(salty && y === 6 ? frown : row)].flatMap((c, x) => (colours[c] ? [{ x, y, fill: colours[c] }] : []))
		);
</script>

{#snippet portrait(host: Host)}
	<svg class="face" class:on={line.host === host} viewBox="0 0 10 10" shape-rendering="crispEdges" role="img" aria-label={hostName[host]}>
		{#each pixels(host, line.host === host && line.salty) as p (`${p.x},${p.y}`)}<rect x={p.x} y={p.y} width="1" height="1" fill={p.fill} />{/each}
	</svg>
{/snippet}

<dialog class="report" bind:this={dialog} aria-label="Today's report" onclose={onclose}>
	<div class="stage">
		<header>
			<span class="label">Hoenn tonight</span>
			<button type="button" class="skip" onclick={close}>Skip</button>
		</header>
		<div class="hosts">
			{@render portrait('cinder')}
			{@render portrait('marlin')}
		</div>
		<!-- svelte-ignore a11y_autofocus -->
		<button type="button" class="say" data-host={line.host} autofocus disabled={last} onclick={() => (i = Math.min(i + 1, said.length - 1))}>
			<b>{hostName[line.host]}</b>
			<span>{line.text}</span>
			{#if !last}<small aria-hidden="true">▼</small>{/if}
		</button>
		<footer>
			{#if line.href}<a class="button" href={line.href} onclick={close}>Open the map</a>{/if}
			{#if last}
				{#if report.reward.claimed}
					<button type="button" class="button" onclick={close} {@attach focus}>Claimed. See you tomorrow</button>
				{:else}
					<button type="button" class="button primary" aria-disabled={claiming} onclick={claim} {@attach focus}>Claim</button>
				{/if}
			{/if}
			<span class="dots" aria-hidden="true">{i + 1} / {said.length}</span>
		</footer>
	</div>
</dialog>

<style>
	.report {
		margin: 0;
		padding: 0;
		width: 100vw;
		max-width: none;
		height: 100svh;
		height: 100dvh;
		max-height: none;
		border: 0;
		background: transparent;
		color: var(--text);
	}
	.report::backdrop {
		background: rgb(8 11 13 / 0.94);
	}
	.stage {
		box-sizing: border-box;
		height: 100%;
		max-width: 640px;
		margin: 0 auto;
		padding: 16px 16px max(16px, env(safe-area-inset-bottom));
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: 16px;
	}
	header,
	footer {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	header {
		margin-bottom: auto;
		justify-content: space-between;
	}
	.skip {
		min-height: 40px;
		padding: 0 14px;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		color: var(--text-2);
	}
	.hosts {
		display: flex;
		justify-content: space-between;
		align-items: flex-end;
	}
	.face {
		width: clamp(96px, 28vw, 160px);
		height: auto;
		opacity: 0.45;
		transform: translateY(6px);
		transition: opacity var(--in), transform var(--in);
	}
	.face.on {
		opacity: 1;
		transform: none;
	}
	.say {
		position: relative;
		min-height: 120px;
		padding: 16px 18px 22px;
		border-radius: 16px;
		border: 2px solid var(--magma);
		background: var(--raised);
		color: var(--text);
		text-align: left;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		justify-content: flex-start;
		gap: 6px;
		font-size: 1.05rem;
		line-height: 1.45;
		cursor: pointer;
	}
	.say[data-host='marlin'] {
		border-color: var(--aqua);
	}
	.say:disabled {
		cursor: default;
		opacity: 1;
	}
	.say b {
		font-family: var(--font-label);
		font-size: 12px;
		color: var(--magma-tint);
	}
	.say[data-host='marlin'] b {
		color: var(--aqua-tint);
	}
	.say small {
		position: absolute;
		right: 14px;
		bottom: 8px;
		color: var(--muted);
		animation: nudge 900ms ease-in-out infinite alternate;
	}
	@keyframes nudge {
		to {
			transform: translateY(3px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.say small {
			animation: none;
		}
	}
	footer {
		justify-content: flex-end;
		min-height: 44px;
	}
	.dots {
		margin-right: auto;
		order: -1;
		font-size: 12px;
		color: var(--muted);
	}
</style>
