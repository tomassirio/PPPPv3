<script lang="ts">
	// Turf Broadcast signed-out arena: diagonal Magma vs Aqua clash, animated emblems, bold VS badge.
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<div class="splash">
	<div class="arena" aria-hidden="true">
		<div class="banner">
			<span class="b-tag magma-tag"><span>HOENN TURF WAR</span></span>
			<span class="live-dot">LIVE BROADCAST</span>
		</div>
		<div class="clash">
			<div class="fighter" data-side="magma">
				<span class="emb" data-side="magma"></span>
				<b>TEAM MAGMA</b>
				<small>LAND ×1.15 · RUBY</small>
			</div>
			<div class="vs-badge"><span>VS</span></div>
			<div class="fighter" data-side="aqua">
				<span class="emb" data-side="aqua"></span>
				<b>TEAM AQUA</b>
				<small>SEA ×1.30 · SAPPHIRE</small>
			</div>
		</div>
		<div class="ticker">
			<span>RUBY</span><i>•</i><span>SAPPHIRE</span><i>•</i><span>EMERALD</span><i>•</i><span>24/7 HOENN</span>
		</div>
	</div>
	<div class="copy">
		<span class="b-tag"><span>SEASON BROADCAST</span></span>
		<h1 class="wordmark" aria-label="PPPPv3">PPPP<span class="v">v</span><span class="three">3</span></h1>
		{@render children()}
	</div>
</div>

<style>
	.splash {
		min-height: 100svh;
		min-height: 100dvh;
		box-sizing: border-box;
		padding: 3rem 4rem;
		display: grid;
		grid-template-columns: minmax(0, 1.05fr) minmax(0, 1fr);
		align-items: center;
		gap: 4rem;
		background:
			radial-gradient(circle at 20% 20%, rgb(232 93 63 / 0.14), transparent 46%),
			radial-gradient(circle at 80% 80%, rgb(56 182 255 / 0.14), transparent 46%),
			var(--bg);
	}
	.arena {
		display: flex;
		flex-direction: column;
		gap: 1.25rem;
		padding: 1.5rem;
		border-radius: 16px;
		background: var(--panel);
		border: 1px solid var(--border);
		box-shadow: 0 24px 60px -24px rgba(0, 0, 0, 0.75);
	}
	.banner {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	.magma-tag {
		color: var(--magma-tint);
	}
	.live-dot {
		font-family: var(--font-label);
		font-size: 11px;
		color: var(--contested);
	}
	.clash {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		gap: 1rem;
		padding: 1.5rem 0.5rem;
		border-radius: 12px;
		background: linear-gradient(115deg, rgb(232 93 63 / 0.1) 0 49%, rgb(56 182 255 / 0.1) 51% 100%);
		border: 1px solid var(--border);
	}
	.fighter {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.5rem;
		text-align: center;
	}
	.fighter .emb {
		--s: 96px;
	}
	.fighter b {
		font-size: 0.95rem;
		font-weight: 700;
		letter-spacing: 0.02em;
	}
	.fighter b {
		color: var(--accent-tint);
	}
	.fighter small {
		font-family: var(--font-label);
		font-size: 10px;
		color: var(--muted);
	}
	.vs-badge {
		width: 48px;
		height: 48px;
		border-radius: 12px;
		display: grid;
		place-items: center;
		background: var(--sunk);
		border: 1px solid var(--border-strong);
		color: var(--gold);
		font-family: var(--font-pixel);
		font-size: 1rem;
	}
	.vs-badge span {
		display: inline;
	}
	.ticker {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 0.4rem 0.75rem;
		font-family: var(--font-label);
		font-size: 11px;
		color: var(--text-2);
	}
	.ticker i {
		font-style: normal;
		color: var(--muted);
	}
	.copy {
		min-width: 0;
		container-type: inline-size;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 1.5rem;
	}
	h1 {
		font-size: clamp(2.5rem, 16cqw, 5.5rem);
		line-height: 0.96;
	}
	@media (max-width: 960px) {
		.splash {
			grid-template-columns: minmax(0, 1fr);
			padding: max(2rem, env(safe-area-inset-top)) max(1.25rem, env(safe-area-inset-right)) max(2rem, env(safe-area-inset-bottom)) max(1.25rem, env(safe-area-inset-left));
			gap: 2rem;
		}
		.arena {
			order: 2;
			padding: 1.25rem;
		}
		.fighter .emb {
			--s: 64px;
		}
		.copy {
			width: 100%;
			align-items: center;
			text-align: center;
			gap: 1rem;
		}
	}
</style>
