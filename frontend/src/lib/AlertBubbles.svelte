<script lang="ts">
	// Every bubble on screen (canvas SlateNotifyDesk, SlateNotifyPhone): alerts, titles, server-first
	// catches, and on /play the earnings toasts and chat lines that pinged you. Two at most in total,
	// newest on top. A side mark, a title, one line, one action; an 8 s fuse along the bottom that hover
	// or focus holds (CSS: its animationend drops the bubble, so no timers to clear). Top right on a
	// desktop; on a phone over the top of the game, never over the pad.
	import { live } from './live.svelte.ts';
	import { icons } from './icons.ts';
	import type { Bubble } from './alerts.ts';

	const mark: Record<Bubble['kind'], string> = {
		dm: icons.chat,
		mention: icons.chat,
		line: icons.chat,
		flip: icons.turf,
		points: icons.turf,
		stain: icons.bell,
		title: icons.scores,
		achievement: icons.scores,
		help: icons.help,
		mentor: icons.gift,
		dex: icons.dex,
		gift: icons.gift,
		champion: icons.scores,
		tier: icons.scores
	};
</script>

<div class="bubbles" aria-live="polite">
	{#each live.bubbles as b (b.key)}
		<div class="bubble" role="status" data-side={b.side}>
			<div class="body">
				<span class="mark" aria-hidden="true">
					<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d={mark[b.kind]} /></svg>
				</span>
				<div class="words">
					<b>{b.title}</b>
					{#if b.line}<span>{b.line}</span>{/if}
				</div>
				<button type="button" class="x" aria-label="Dismiss" onclick={() => live.drop(b.key)}>
					<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><path d={icons.close} /></svg>
				</button>
			</div>
			{#if b.href && b.action}<a class="button primary act" href={b.href} onclick={() => live.drop(b.key)}>{b.action}</a>{/if}
			<span class="fuse" aria-hidden="true" onanimationend={() => live.drop(b.key)}></span>
		</div>
	{/each}
</div>

<style>
	.bubbles {
		position: fixed;
		top: 56px;
		right: 24px;
		z-index: 30;
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: min(380px, calc(100vw - 24px));
		pointer-events: none;
	}
	.bubble {
		pointer-events: auto;
		overflow: hidden;
		border-radius: 14px;
		background: var(--raised);
		border: 1px solid var(--border);
		box-shadow: 0 12px 28px rgb(0 0 0 / 0.5);
		animation: pop var(--in);
	}
	.body {
		display: flex;
		gap: 12px;
		padding: 12px 6px 12px 12px;
		align-items: flex-start;
	}
	.mark {
		flex-shrink: 0;
		width: 36px;
		height: 36px;
		box-sizing: border-box;
		border-radius: 9px;
		background: var(--accent-deep);
		border: 1px solid var(--accent);
		color: var(--accent-tint);
		display: inline-flex;
		align-items: center;
		justify-content: center;
	}
	.words {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		overflow-wrap: anywhere;
	}
	.words b {
		font-size: 15px;
	}
	.words span {
		font-size: 13px;
		color: var(--text-2);
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.x {
		flex-shrink: 0;
		width: 36px;
		min-height: 36px;
		margin-top: -4px;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--text-2);
	}
	.act {
		margin: 0 12px 12px 60px;
	}
	.fuse {
		display: block;
		height: 3px;
		background: var(--accent);
		transform-origin: left;
		animation: fuse 8s linear both;
	}
	.bubble:hover .fuse,
	.bubble:focus-within .fuse {
		animation-play-state: paused;
	}
	@keyframes fuse {
		to {
			transform: scaleX(0);
		}
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(-8px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bubble {
			animation: none;
		}
	}
	/* A phone: under the top bar, which on /play is the top of the game. */
	@media (max-width: 767px) {
		.bubbles {
			top: 62px;
			right: 12px;
		}
	}
	/* A landscape phone: over the top of the game in the middle, never over the pad's columns. */
	@media (pointer: coarse) and (max-height: 500px) {
		.bubbles {
			top: 8px;
			left: 50%;
			right: auto;
			translate: -50% 0;
			width: min(380px, 50vw);
		}
	}
</style>
