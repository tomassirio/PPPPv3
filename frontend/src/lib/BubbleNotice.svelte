<script lang="ts">
	// A bubble of the live store as a notice.
	import { lasts, type Bubble } from './alerts.ts';
	import { noticeIcon, noticeLine } from './hostline.ts';
	import { live } from './live.svelte.ts';
	import Notice from './Notice.svelte';

	let { b }: { b: Bubble } = $props();
	const l = $derived(noticeLine(b, live.hello?.me.side));
</script>

<Notice icon={noticeIcon(b)} line={l} small={l.small} secs={lasts(b)} bare={b.kind === 'note'} href={b.href} action={b.action} ongone={() => live.drop(b.key)} />
