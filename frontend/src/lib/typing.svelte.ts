// A host's line typed out with natural punctuation rhythm and expressive voice blips (including the
// excited dual-formant catchphrase voice + unison cheer for duets). Reduced motion shows the whole
// line immediately and stays silent.
import { moodCadence, type Host, type Mood } from './report.ts';
import type { VoiceSynth } from './voice.ts';

export type Spoken = { text: string; host: Host; mood: Mood; both?: boolean; duet?: [string, string] };

/** Natural speech pacing per character: sentence stops and commas breathe like real dialogue. */
export function charDelay(base: number, ch: string, isDuet = false): number {
	const unit = isDuet ? Math.max(15, Math.round(base * 0.95)) : base;
	if (/[.!?…]/.test(ch)) return Math.round(unit * 6.2);
	if (/[,;:—–]/.test(ch)) return Math.round(unit * 3.4);
	if (ch === ' ') return Math.round(unit * 0.7);
	return unit;
}

/** Call while a component starts: t.shown follows line(), restarting whenever it changes; t.finish()
 * shows the rest at once. */
export function typewriter(voice: VoiceSynth | (() => VoiceSynth), line: () => Spoken) {
	const t = $state({ shown: 0, total: 0 });
	$effect(() => {
		const v = typeof voice === 'function' ? voice() : voice;
		const { text, host, mood, both, duet } = line();
		t.total = text.length;
		if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			t.shown = text.length;
			return;
		}
		t.shown = 0;
		let step = 0;
		let timer: ReturnType<typeof setTimeout> | undefined;
		let cancelled = false;
		const base = moodCadence[mood];

		const tick = () => {
			if (cancelled) return;
			const cur = t.shown;
			if (cur >= text.length) return;
			// Advance 1 char on duets and punctuation so beats & catchphrases land crisply, 2 chars otherwise.
			const curCh = text[cur] ?? '';
			const nextCh = text[cur + 1] ?? '';
			const stepSize = duet || /[.!?…,;:—–]/.test(curCh) || /[.!?…,;:—–]/.test(nextCh) ? 1 : 2;
			const nextShown = Math.min(text.length, cur + stepSize);
			const ch = text[nextShown - 1] ?? curCh;
			t.shown = nextShown;
			step++;

			if (duet) {
				const splitAt = duet[0].length;
				if (step % 2 === 1 || ch === '!') {
					if (cur <= splitAt) {
						const prog = splitAt > 0 ? cur / splitAt : 1;
						v.speakCatchphrase('cinder', ch, prog);
					} else {
						const rLen = Math.max(1, duet[1].length);
						const prog = (cur - splitAt - 1) / rLen;
						v.speakCatchphrase('reef', ch, prog);
					}
				}
				if (nextShown >= text.length) {
					v.catchphraseCheer();
					return;
				}
			} else if (step % 2 === 1 && ch) {
				if (both) v.speakBoth(mood, ch);
				else v.speakChar(host, mood, ch);
			}

			if (nextShown < text.length) {
				timer = setTimeout(tick, charDelay(base, ch, Boolean(duet)));
			}
		};

		timer = setTimeout(tick, Math.min(base, 24));
		return () => {
			cancelled = true;
			if (timer) clearTimeout(timer);
		};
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
