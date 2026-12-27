/** The screens in menu order (and left to right along the tabs). Not here (sign-in, /start, admin): no move. */
const places = ['play', 'nuzlocke', 'turf', 'team', 'scoreboard', 'hall', 'dex', 'veterans', 'alerts', 'settings', 'trainer'];
const at = (path: string) => places.indexOf(path.split('/')[1]);

/** Which side the next screen comes from, or null: the same place, or one that is not in Hoenn. */
export function way(from: string, to: string): 'l' | 'r' | null {
	const a = at(from);
	const b = at(to);
	if (a < 0 || b < 0 || a === b) return null;
	return b > a ? 'r' : 'l';
}

/** The zone each screen stands in (gen3.Zones' ids): the grass for the Dex, the water round Mt Pyre for Nuzlocke. */
const grounds: Record<string, string> = {
	turf: 'mossdeep', nuzlocke: 'route-122', gameover: 'route-122', scoreboard: 'ever-grande', dex: 'route-119', hall: 'ever-grande',
	veterans: 'oldale', alerts: 'slateport', settings: 'littleroot', trainer: 'littleroot', team: 'lavaridge'
};
/** The zone behind a screen, or null where the poster's look stops: /play, /start, admin. A zone's page stands in it. */
export function ground(path: string): string | null {
	const [, first, second] = path.split('/');
	if (first === 'turf' && second && second !== 'rules') return second;
	return grounds[first] ?? null;
}

/** Whether a drag let go at dx (of w, at v px a ms) goes through: far enough, or a flick the same way. */
export function goes(dx: number, w: number, v: number): boolean {
	if (v * dx < 0 && Math.abs(v) > 0.3) return false; // flicked back
	return Math.abs(dx) > w * 0.4 || (Math.abs(dx) > 24 && Math.abs(v) > 0.4);
}
