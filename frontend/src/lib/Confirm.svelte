<script lang="ts">
	// The one confirm dialog (see confirm.ts). Native <dialog>: focus trap and Esc come free.
	import { host, type Question } from './confirm.ts';

	let el: HTMLDialogElement | undefined = $state();
	let q = $state.raw<Question | null>(null);
	host.show = (next) => {
		q = next ? next : q; // keep the text while it closes
		if (next) queueMicrotask(() => el?.showModal());
	};
</script>

<!-- A click on the backdrop lands on the dialog itself. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog bind:this={el} class="confirm" aria-labelledby="confirm-title" onclose={() => host.open?.done(false)} onclick={(e) => e.target === el && el.close()}>
	{#if q}
		<h2 id="confirm-title">{q.title}</h2>
		{#if q.body}<p>{q.body}</p>{/if}
		<div class="actions">
			<!-- svelte-ignore a11y_autofocus -->
			<button autofocus={q.danger} onclick={() => el?.close()}>{q.cancel ?? 'Cancel'}</button>
			<!-- svelte-ignore a11y_autofocus -->
			<button
				class={q.danger ? 'danger' : 'primary'}
				autofocus={!q.danger}
				onclick={() => {
					host.open?.done(true);
					el?.close();
				}}>{q.ok ?? 'OK'}</button
			>
		</div>
	{/if}
</dialog>

<style>
	.confirm {
		width: min(420px, 100vw - 32px);
		box-sizing: border-box;
		margin: auto;
		padding: 20px;
		border: 1px solid var(--border-strong);
		border-radius: 14px;
		background: var(--panel);
		color: var(--text);
		box-shadow: 0 18px 48px -12px rgb(0 0 0 / 0.7);
	}
	.confirm[open] {
		animation: pop 160ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.confirm::backdrop {
		background: var(--scrim);
		backdrop-filter: blur(3px);
	}
	.confirm[open]::backdrop {
		animation: fade 160ms ease;
	}
	h2 {
		margin: 0;
		font-size: 1.1rem;
	}
	p {
		margin: 8px 0 0;
		color: var(--text-2);
		font-size: 0.9rem;
		line-height: 1.45;
	}
	.actions {
		margin-top: 20px;
		display: flex;
		justify-content: flex-end;
		gap: 10px;
	}
	.danger {
		background: var(--magma);
		color: var(--magma-ink);
		border-color: transparent;
		font-weight: 700;
	}
	.danger:hover:not(:disabled) {
		background: var(--magma-tint);
		border-color: transparent;
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: scale(0.96);
		}
	}
	@keyframes fade {
		from {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.confirm[open] {
			animation-name: fade;
		}
	}
</style>
