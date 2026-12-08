<script lang="ts">
	// The signed-out page: Magma and Aqua split the background, our own console on the left (drawn in
	// CSS, the canvas's emblems on its screen: no game art), the wordmark and whatever the page says.
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<div class="splash">
	<div class="console" aria-hidden="true">
		<div class="lid">
			<div class="screen"><span class="emb magma"></span><span class="vs">VS</span><span class="emb aqua"></span></div>
			<span class="brand">PPPP ADVANCE SP</span>
		</div>
		<div class="hinge"></div>
		<div class="base">
			<span class="dpad"></span>
			<span class="ab"><span class="a"></span><span class="b"></span></span>
		</div>
	</div>
	<div class="copy">
		<h1 class="wordmark" aria-label="PPPPv3">PPPP<span class="v">v</span><span class="three">3</span></h1>
		{@render children()}
	</div>
</div>

<style>
	.splash {
		min-height: 100svh;
		min-height: 100dvh;
		box-sizing: border-box;
		padding: 4rem 6rem;
		display: flex;
		align-items: center;
		gap: 6rem;
		background: linear-gradient(115deg, var(--magma-deep) 0 49.8%, var(--aqua-deep) 50.2% 100%);
	}
	.console {
		width: 420px;
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	.lid,
	.base {
		width: 100%;
		box-sizing: border-box;
		background: var(--raised);
		box-shadow: inset 0 0 0 3px #2f3250;
	}
	.lid {
		padding: 26px;
		border-radius: 26px 26px 10px 10px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
	}
	.screen {
		width: 100%;
		aspect-ratio: 3 / 2;
		box-sizing: border-box;
		border: 12px solid #0a0b12;
		border-radius: 10px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 1.25rem;
		background: linear-gradient(115deg, var(--magma-deep) 0 50%, var(--aqua-deep) 50%);
	}
	.screen .emb {
		--s: 96px;
	}
	.vs {
		font-family: var(--font-label);
		font-size: 1.25rem;
	}
	.brand {
		font-family: var(--font-label);
		font-size: 12px;
		color: #6b6f8f;
	}
	.hinge {
		width: 105%;
		height: 18px;
		border-radius: 9px;
		background: #2f3250;
	}
	.base {
		height: 240px;
		padding: 34px 44px;
		border-radius: 10px 10px 28px 28px;
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.dpad {
		width: 108px;
		height: 108px;
		background:
			linear-gradient(#0a0b12 0 0) center / 36px 100% no-repeat,
			linear-gradient(#0a0b12 0 0) center / 100% 36px no-repeat;
	}
	.ab {
		display: flex;
		gap: 18px;
		transform: rotate(-20deg);
	}
	.ab span {
		width: 52px;
		height: 52px;
		border-radius: 50%;
	}
	.a {
		background: var(--magma);
		box-shadow: inset 0 -5px 0 var(--magma-shade);
	}
	.b {
		background: var(--aqua);
		box-shadow: inset 0 -5px 0 var(--aqua-shade);
	}
	.copy {
		flex: 1;
		min-width: 0;
		container-type: inline-size;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 1.75rem;
	}
	h1 {
		font-size: clamp(2rem, 20cqw, 7.5rem); /* the column, not the viewport: the console takes 420px of it */
		line-height: 0.9;
	}
	@media (max-width: 900px) {
		.splash {
			flex-direction: column;
			justify-content: flex-start;
			padding: 2.5rem 1.5rem 1.75rem;
			gap: 1.75rem;
			background: linear-gradient(160deg, var(--magma-deep) 0 48%, var(--aqua-deep) 52% 100%);
		}
		.console {
			order: 2;
			width: min(300px, 100%);
		}
		.lid {
			padding: 18px;
			border-radius: 22px 22px 8px 8px;
		}
		.screen .emb {
			--s: 64px;
		}
		.base {
			height: 150px;
			padding: 0 30px;
			border-radius: 8px 8px 24px 24px;
		}
		.dpad {
			width: 78px;
			height: 78px;
			background-size:
				26px 100%,
				100% 26px;
		}
		.ab span {
			width: 40px;
			height: 40px;
		}
		.copy {
			width: 100%;
			align-items: center;
			text-align: center;
			gap: 1rem;
		}
	}
</style>
