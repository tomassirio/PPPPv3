// Which of /play's side panels are folded to their bar, kept in this browser.
export type PanelId = 'dyn' | 'run' | 'chat' | 'rank';
const KEY = 'pppp:folded';

function load(): Partial<Record<PanelId, boolean>> {
	try {
		return JSON.parse(globalThis.localStorage?.getItem(KEY) ?? '') ?? {};
	} catch {
		return {}; // nothing kept, or not ours
	}
}

export const folds = $state(load());

export function fold(id: PanelId, shut: boolean) {
	folds[id] = shut;
	try {
		localStorage.setItem(KEY, JSON.stringify(folds));
	} catch {
		// privacy mode: folded until the reload
	}
}
