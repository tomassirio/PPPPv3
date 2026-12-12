import { tones, type Side, type Tone } from './api.ts';
import { tone } from './tones.ts';

// Everyone's name tone, loaded when the live socket opens and kept by its "tone" messages.
class ToneBook {
	#list = $state.raw<Tone[]>([]);
	#by = $derived.by(() => {
		const pib = new Map<number, Tone>(),
			handle = new Map<string, Tone>(),
			name = new Map<string, Tone>();
		for (const t of this.#list) {
			pib.set(t.pib, t);
			handle.set(t.handle.toLowerCase(), t);
			if (!name.has(t.name)) name.set(t.name, t);
		}
		return { pib, handle, name };
	});

	load() {
		tones().then((l) => (this.#list = l), () => {});
	}

	add(t: Tone) {
		this.#list = [...this.#list.filter((x) => x.pib !== t.pib), t];
	}

	/** The colour for a player's name: found by pib, else handle, else name; undefined when unknown. */
	inkOf(who: { pib?: number; handle?: string; name?: string; side?: Side | '' | null }): string | undefined {
		const t = (who.pib !== undefined && this.#by.pib.get(who.pib)) || (who.handle && this.#by.handle.get(who.handle.toLowerCase())) || (who.name && this.#by.name.get(who.name)) || undefined;
		return t && (!who.side || who.side === t.side) ? tone(t.side, t.tone) : undefined;
	}
}

export const toneBook = new ToneBook();
export const inkOf = (who: Parameters<ToneBook['inkOf']>[0]) => toneBook.inkOf(who);
