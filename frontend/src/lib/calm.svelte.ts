// Reactive effects state (Calm / Low resources) combining Settings' prefs.effects with the device's
// prefers-reduced-motion query. The single JS source of truth for reduced motion across the app.
import { loadPrefs, resolveEffects, type EffectsMode } from './prefs.ts';

class EffectsState {
	private mode = $state<EffectsMode>(loadPrefs().effects);
	private device = $state(false);

	constructor() {
		if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
			const mq = window.matchMedia('(prefers-reduced-motion: reduce)');
			this.device = mq.matches;
			mq.addEventListener('change', (e) => (this.device = e.matches));
			const sync = () => {
				this.mode = loadPrefs().effects;
			};
			window.addEventListener('pppp:audio-prefs', sync);
			window.addEventListener('storage', sync);
		}
	}

	get calm(): boolean {
		return resolveEffects(this.mode, this.device).calm;
	}

	get low(): boolean {
		return resolveEffects(this.mode, this.device).low;
	}
}

export const effects = new EffectsState();
