// The welcome and the first day tour, shared by the layout (which starts it once, for a Pib who has
// not toured) and Settings (Show the tour again). phase: the hosts' welcome, the tour, the hosts'
// season briefing, or nothing; step: the index into tour.ts's steps; again: started from Settings;
// skipped: the tour was declined (the briefing says where it waits).
export type Phase = 'welcome' | 'tour' | 'season' | null;

export const tour = $state({ phase: null as Phase, step: 0, started: false, again: false, skipped: false });

export function startWelcome(again = false) {
	tour.step = 0;
	tour.again = again;
	tour.skipped = false;
	tour.started = true;
	tour.phase = 'welcome';
}
