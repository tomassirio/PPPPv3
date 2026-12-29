// The welcome and the first day tour, shared by the layout (which starts it once, for a Pib who has
// not toured) and Settings (Show the tour again). phase: the hosts' welcome, the tour, their goodbye, or nothing;
// step: the index into tour.ts's steps; again: started from Settings.
export type Phase = 'welcome' | 'tour' | 'bye' | null;

export const tour = $state({ phase: null as Phase, step: 0, started: false, again: false });

export function startWelcome(again = false) {
	tour.step = 0;
	tour.again = again;
	tour.started = true;
	tour.phase = 'welcome';
}
