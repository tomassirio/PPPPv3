<script lang="ts">
	// An admin action that needs input: a dialog, at the bottom of the screen on phones. Mounted means open.
	// tall: it holds a list or a text (FitList), so it takes a height.
	import type { Snippet } from 'svelte';

	let { title, tall = false, onclose, children }: { title: string; tall?: boolean; onclose: () => void; children: Snippet } = $props();
	const open = (el: HTMLDialogElement) => el.showModal();
</script>

<!-- A click on the backdrop lands on the dialog itself. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog class="hp-dialog sheet" class:tall {@attach open} aria-label={title} {onclose} onclick={(e) => e.target === e.currentTarget && e.currentTarget.close()}>
	<div class="in">
		<header>
			<h2>{title}</h2>
			<button type="button" aria-label="Close" onclick={(e) => e.currentTarget.closest('dialog')?.close()}>×</button>
		</header>
		{@render children()}
	</div>
</dialog>

<style>
	.sheet {
		width: min(560px, 100vw - 32px);
		max-height: calc(100dvh - 32px);
		margin: auto;
		padding: 0;
		overflow: hidden;
	}
	.tall {
		width: min(760px, 100vw - 32px);
		height: min(640px, 100dvh - 32px);
	}
	.in {
		box-sizing: border-box;
		height: 100%;
		padding: 16px 18px 18px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	h2 {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 1.05rem;
	}
	header button {
		flex: none;
		width: 44px;
		padding: 0;
		font-size: 1.2rem;
	}
	@media (max-width: 767px) and (min-height: 501px) {
		.sheet {
			width: 100%;
			max-width: 100%;
			margin: auto 0 0;
			border-radius: 18px 18px 0 0;
		}
		.tall {
			height: 86dvh;
		}
		.in {
			padding-bottom: calc(18px + env(safe-area-inset-bottom));
		}
	}
	@media (max-height: 500px) {
		.sheet {
			max-height: 100dvh;
		}
		.tall {
			height: 100dvh;
		}
		.in {
			padding: 8px 14px 10px;
			gap: 8px;
		}
	}
	h2::first-letter {
		text-transform: uppercase;
	}
</style>
