<script lang="ts">
	// Settings' theme and window frame on every page (8e): applied at load, when the system's scheme
	// changes (Auto) and when another tab saves them. No markup.
	import { onMount } from 'svelte';
	import { loadPrefs } from './prefs.ts';
	import { applyLook } from './look.ts';

	onMount(() => {
		const apply = () => applyLook(loadPrefs());
		apply();
		const scheme = matchMedia('(prefers-color-scheme: light)');
		scheme.addEventListener('change', apply);
		addEventListener('storage', apply);
		addEventListener('pppp:audio-prefs', apply);
		return () => {
			scheme.removeEventListener('change', apply);
			removeEventListener('storage', apply);
			removeEventListener('pppp:audio-prefs', apply);
		};
	});
</script>
