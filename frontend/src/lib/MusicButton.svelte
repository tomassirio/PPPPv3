<script lang="ts">
	// The sign-in screen's sound, on or off. It says off until the browser lets sound out, and the first press
	// opens it: so a press goes by what the button said as it began, not what that press just woke.
	import { icons } from './icons.ts';
	import { music } from './music.svelte.ts';
	import { setVoices, voicesOn } from './voice.ts';

	const on = $derived(music.awake && !music.muted && music.volume > 0);
	// Coming in with the music on is coming in with sound: the hosts are heard too, whatever was muted before.
	$effect(() => {
		if (on && !voicesOn()) setVoices(true);
	});
	let was: boolean | undefined;
	const press = () => (was = on);
	function toggle() {
		music.setSound(!(was ?? on));
		was = undefined;
	}
</script>

<button type="button" aria-label="Music" aria-pressed={on} onpointerdown={press} onkeydown={press} onclick={toggle}>
	<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={on ? icons.sound : icons.soundOff} /></svg>
</button>

<style>
	button {
		position: absolute;
		z-index: 4;
		right: max(20px, env(safe-area-inset-right));
		bottom: max(20px, env(safe-area-inset-bottom));
		display: grid;
		place-items: center;
		width: 48px;
		height: 48px;
		padding: 0;
		border: 3px solid var(--black);
		border-radius: 50%;
		background: var(--cream);
		color: var(--black);
		cursor: pointer;
	}
	/* Upright, the sign-in form has the foot of the screen, and the score the other corner. */
	@media (orientation: portrait) {
		button {
			inset: max(16px, env(safe-area-inset-top)) auto auto max(16px, env(safe-area-inset-left));
		}
	}
	/* Over the app's own hover: the poster keeps its colours. */
	button:hover:not(:disabled) {
		border-color: var(--black);
		background: var(--cream);
	}
	button:focus-visible {
		outline: 3px solid var(--cream);
		outline-offset: 3px;
	}
</style>
