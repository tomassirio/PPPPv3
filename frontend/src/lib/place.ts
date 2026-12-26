/** The screens left to right, as the tabs lie. Not here (sign-in, /start, admin): no move. */
const places = ['play', 'nuzlocke', 'turf', 'team', 'scoreboard', 'dex', 'hall', 'veterans', 'alerts', 'settings', 'trainer'];
const at = (path: string) => places.indexOf(path.split('/')[1]);

/** Which side the next screen comes from, or null: the same place, or one that is not in Hoenn. */
export function way(from: string, to: string): 'l' | 'r' | null {
	const a = at(from);
	const b = at(to);
	if (a < 0 || b < 0 || a === b) return null;
	return b > a ? 'r' : 'l';
}
