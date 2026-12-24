import type { Mode } from './api.ts';

// The play modes, lowest first, for /mode and Settings. A Pib only moves down the list's order
// (Nuzlocke to Experienced to Rookie), never up; a game over clears the mode. turf multiplies the
// turf points a Pib earns (pibs.Rate on the server), points its Points (pibs.PointsRate); neither
// touches the Trainer Score. After the game clear the rates change (nuzlocke.ts ratesOf).
export type Feature = {
	/** The game item whose picture stands for it. */
	item: string;
	title: string;
	text: string;
	/** A rule the game enforces, not a help. */
	rule?: boolean;
};
const whatNow = (text: string): Feature => ({ item: 'Town Map', title: 'What now?', text });
const mentor: Feature = { item: 'Exp. Share', title: 'Mentor a Rookie', text: 'Send your pupil 3 gifts a week' };
const champion = (text: string): Feature => ({ item: 'Nugget', title: 'Beat the Champion', text });

export const modes: { id: Mode; name: string; short: string; start: string; subtitle?: string; tag: string; features: Feature[]; turf: number; points: number }[] = [
	{
		id: 'rookie',
		name: 'Rookie',
		short: 'Rookie',
		start: 'Start as a Rookie',
		tag: 'New to Pokémon, or a long time away.',
		features: [
			whatNow('Your next step, when you are stuck'),
			{ item: 'Devon Scope', title: 'Battle advice', text: 'Your best move, beside the screen' },
			{ item: 'Soothe Bell', title: 'Help me', text: 'Teammates point and draw on your screen' },
			{ item: 'Exp. Share', title: 'Mentors', text: 'Up to 2, with gifts for your PC' },
			champion('Turf ×1 after')
		],
		turf: 0.75,
		points: 1
	},
	{
		id: 'experienced',
		name: 'Experienced',
		short: 'Experienced',
		start: 'Start as Experienced',
		tag: 'You know your way around Hoenn.',
		features: [
			{ item: 'Mach Bike', title: 'Just the game', text: 'Nothing pops up' },
			whatNow('In the menu, if you want it'),
			mentor,
			champion('Turf ×1.2 after')
		],
		turf: 1,
		points: 1
	},
	{
		id: 'nuzlocke',
		name: 'Ultra Super Omega Archi Big-D Never Taxi Trainer',
		short: 'Nuzlocke',
		start: 'Start as a Never Taxi Trainer',
		subtitle: 'Nuzlocke',
		tag: 'Pain, on purpose.',
		features: [
			{ item: 'Ultra Ball', title: 'One catch per area', text: 'The first wild Pokémon you meet', rule: true },
			{ item: 'Spell Tag', title: 'Fainted is gone', text: 'Off to your Graveyard', rule: true },
			{ item: 'Soothe Bell', title: 'Name them all', text: 'Every Pokémon gets a nickname', rule: true },
			{ item: 'Escape Rope', title: 'None left, game over', text: 'Start again, in any mode', rule: true },
			{ item: 'Repeat Ball', title: 'Dupes don\'t count', text: 'Skip families you already caught' },
			{ item: 'Star Piece', title: 'Always free', text: 'Shinies, gifts and legendaries' },
			whatNow('In the menu, if you want it'),
			mentor,
			champion('Rules end: turf ×1.6, Points ×1')
		],
		turf: 1.6,
		points: 1.6
	}
];

/** What Settings asks before a step down: it is for good. A Champion's rates no longer follow the mode. */
export function stepDown(from: Mode, to: Mode, champion = false): { title: string; body: string } {
	const [a, b] = [from, to].map((id) => modes.find((m) => m.id === id)!);
	const drops = [
		a.turf !== b.turf && `Your turf points go from ×${a.turf} to ×${b.turf}.`,
		a.points !== b.points && `Your weekly points go from ×${a.points} to ×${b.points}.`
	];
	return {
		title: `Leave ${a.short} for ${b.short}?`,
		body: [...(champion ? [] : [from === 'nuzlocke' && 'The Nuzlocke rules end.', ...drops]), "You can't come back up."].filter(Boolean).join(' ')
	};
}

// rank orders the modes; a Pib may switch to one of the same or a lower rank.
export const rank = (mode: Mode | '' | undefined) => modes.findIndex((m) => m.id === mode);

// Pages a Pib without a mode may stay on.
const pickFree = ['/', '/pending', '/start', '/mode', '/gameover'];

/** Where a signed-in Pib belongs instead of path, or null to stay: after a USOABDNTT game over
 * (ended: no active run, an ended one) the Game over screen, until Start over; without a mode, /mode.
 * Admin pages are never detoured (the brain refuses them to non-admins).
 * mode undefined: not known yet; ended undefined: still asking the brain, so no detour through /mode. */
export function belongs(path: string, s: { mode: Mode | '' | undefined; ended: boolean | undefined }): string | null {
	// Admin pages work without a run: an admin adds the cartridges before anyone can pick a side.
	if (path === '/admin' || path.startsWith('/admin/')) return null;
	if (s.ended) return path === '/gameover' || path === '/' || path === '/pending' ? null : '/gameover';
	if (s.mode !== '' || s.ended === undefined || pickFree.includes(path)) return null;
	return '/mode';
}
