<script lang="ts">
	// An empty state (canvas SlateNotifyDesk): an icon, a title, one line, one button (a link, or an
	// action when onclick is given).
	let { icon, title, line, label, href = '', onclick }: { icon: string; title: string; line: string; label: string; href?: string; onclick?: () => void } =
		$props();
</script>

<section class="framed empty" aria-label={title}>
	<svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={icon} /></svg>
	<b>{title}</b>
	<p>{line}</p>
	{#if onclick}<button type="button" class="primary" {onclick}>{label}</button>{:else}<a class="button primary" {href}>{label}</a>{/if}
</section>

<style>
	.empty {
		box-sizing: border-box;
		padding: 28px 24px;
		border-radius: 14px;
		border: 1px dashed var(--border);
		display: flex;
		flex-direction: column;
		align-items: center;
		text-align: center;
		gap: 8px;
		color: var(--text);
	}
	svg {
		color: var(--muted);
	}
	b {
		font-size: 18px;
	}
	p {
		margin: 0;
		max-width: 280px;
		font-size: 14px;
		color: var(--text-2);
	}
	.primary {
		margin-top: 6px;
	}
</style>
