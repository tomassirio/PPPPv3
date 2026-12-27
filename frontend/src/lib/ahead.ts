import * as brain from './api.ts';

/** What each screen asks for first. Asked for when a finger lands on the way there, so the screen arrives full. */
const needs: Record<string, (side: brain.Side | null) => void> = {
	nuzlocke: () => void [brain.nuzlocke(), brain.progress(), brain.dex()],
	turf: (side) => void [brain.turf(), brain.rules(), brain.footprints(), side && brain.scoreboard(side, 'score')],
	team: (side) => void [brain.team(), brain.turf(), brain.me(), brain.rules(), brain.teamFeed(), side && brain.scoreboard(side, 'week')],
	scoreboard: () => void [brain.scoreboard('', 'score'), brain.me()],
	hall: () => void brain.hall(),
	dex: () => void brain.dex(),
	veterans: () => void brain.veterans(),
	alerts: () => void brain.alerts(),
	settings: () => void [brain.me(), brain.run()]
};
/** Asks for a screen's first answers early. A page inside a place (/turf/route-113) asks for itself. */
export function ahead(path: string, side: brain.Side | null) {
	const [, first, more] = path.split('/');
	if (!more && needs[first]) brain.early(() => needs[first](side));
}
