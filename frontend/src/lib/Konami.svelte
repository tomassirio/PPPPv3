<script lang="ts">
	// ↑ ↑ ↓ ↓ ← → ← → B A, anywhere while signed in (8f): a Rare Candy into the PC, once per Pib (the
	// brain keeps it: an ev:player event). Typed again after that, a wink.
	import { onMount } from 'svelte';
	import * as brain from './api.ts';
	import { live } from './live.svelte.ts';
	import { giftCard } from './alerts.ts';
	import { KONAMI_DONE, konamiStep } from './konami.ts';
	import { loadPrefs } from './prefs.ts';

	onMount(() => {
		let n = 0;
		const onKey = (e: KeyboardEvent) => {
			if (e.repeat || (e.target as Element).closest?.('input, textarea')) return;
			const { keymap } = loadPrefs();
			n = konamiStep(n, e.code, keymap);
			if (n < KONAMI_DONE) return;
			n = 0;
			brain.konami().then(
				(g) => live.bubble({ kind: 'gift', ...giftCard({ item: g.name, qty: g.qty }, false), title: `↑↑↓↓←→←→BA: ${g.qty}× ${g.name}` }),
				(err) => {
					if (err instanceof brain.ApiError && err.status === 409)
						live.bubble({ kind: 'gift', title: 'Nice try', line: 'The code pays once. 30 lives were never a thing here.', action: '', href: null });
					else if (err instanceof brain.ApiError && err.status === 404)
						live.bubble({ kind: 'gift', title: 'No game to send it to', line: 'Start a run, then try the code again.', action: '', href: null });
				}
			);
		};
		addEventListener('keydown', onKey);
		return () => removeEventListener('keydown', onKey);
	});
</script>
