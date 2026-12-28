<script lang="ts">
	// The way into a screen's rules, told by the hosts: a book in the same corner of every screen that has rules.
	// Its parent is `position: relative` and keeps the corner free.
	let { onclick }: { onclick: () => void } = $props();
</script>

<button type="button" class="rules-btn" aria-label="Rules" {onclick}>
	<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
		<path d="M12 6.5C10 5 7 4.5 3 4.5V18c4 0 7 .5 9 2 2-1.5 5-2 9-2V4.5c-4 0-7 .5-9 2ZM12 6.5V20" />
	</svg>
	<span>Rules</span>
</button>

<style>
	button {
		position: absolute;
		z-index: 6;
		top: 1.2rem;
		right: 1.75rem;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		min-width: 46px;
		height: 46px;
		padding: 0 20px;
		border: 0;
		border-radius: 0;
		background: #14090f;
		color: #fff8ee;
		font: 400 16px / 1 var(--poster);
		cursor: pointer;
		clip-path: polygon(7px 0, 100% 0, calc(100% - 7px) 100%, 0 100%);
	}
	button:hover {
		background: #3a2430;
	}
	button:focus-visible {
		outline: 3px solid #f2c14e;
		outline-offset: -7px; /* the slant would cut it */
	}
	@media (max-width: 999px), (max-height: 500px) {
		button {
			top: 0.9rem;
			right: max(0.75rem, env(safe-area-inset-right));
			padding: 0;
		}
		span {
			display: none;
		}
	}
	@media (max-height: 500px) {
		button {
			top: 0.35rem;
			height: 40px;
		}
	}
</style>
