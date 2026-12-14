// The first day tour's state, shared by the layout (which starts it once, for a Pib who has not
// toured) and Settings (Show the tour again). step: the index into tour.ts's steps.
export const tour = $state({ open: false, step: 0, started: false });

export function startTour() {
	tour.step = 0;
	tour.open = tour.started = true;
}
