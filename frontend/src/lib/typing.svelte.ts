// A host's line typed out with their voice blips at the daily report's cadence for the mood: the welcome scene and
// the tour card. Reduced motion shows the whole line at once and says nothing.
import { moodCadence, type Host, type Mood } from './report.ts';
import type { VoiceSynth } from './voice.ts';

export type Spoken = { text: string; host: Host; mood: Mood; both?: boolean };

/** Call while a component starts: t.shown follows line(), restarting whenever it changes; t.finish()
 * shows the rest at once. */
export function typewriter(voice: VoiceSynth, line: () => Spoken) {
	const t = $state({ shown: 0, total: 0 });
	$effect(() => {
		const { text, host, mood, both } = line();
		t.total = text.length;
		if (matchMedia('(prefers-reduced-motion: reduce)').matches) {
			t.shown = text.length;
			return;
		}
		t.shown = 0;
		let step = 0;
		const id = setInterval(() => {
			const ch = text[t.shown] ?? '';
			t.shown = Math.min(text.length, t.shown + 2);
			if (step++ % 2 === 0) {
				if (both) voice.speakBoth(mood, ch);
				else voice.speakChar(host, mood, ch);
			}
			if (t.shown >= text.length) clearInterval(id);
		}, moodCadence[mood]);
		return () => clearInterval(id);
	});
	return {
		get shown() {
			return t.shown;
		},
		get typing() {
			return t.shown < t.total;
		},
		finish() {
			t.shown = t.total;
		}
	};
}
