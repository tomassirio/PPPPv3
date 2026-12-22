import type { Mode } from './api.ts';

// The play modes, lowest first, for /mode and Settings. A Pib only moves down the list's order
// (Nuzlocke to Experienced to Rookie), never up; a game over clears the mode. turf multiplies the
// turf points a Pib earns (pibs.Rate on the server), points its Points (pibs.PointsRate); neither
// touches the Trainer Score. After the game clear the rates change (nuzlocke.ts ratesOf).
export const modes: { id: Mode; name: string; short: string; start: string; subtitle?: string; tag: string; perks: string[]; rules?: string[]; turf: number; points: number }[] = [
	{
		id: 'rookie',
		name: 'Rookie',
		short: 'Rookie',
		start: 'Start as a Rookie',
		tag: 'New to Pokémon, or a long time away.',
		perks: ['What now? shows up when you are stuck', 'Battle advice beside the screen'],
		turf: 0.75,
		points: 1
	},
	{
		id: 'experienced',
		name: 'Experienced',
		short: 'Experienced',
		start: 'Start as Experienced',
		tag: 'You know your way around Hoenn.',
		perks: ['Just the game', 'What now? and advice wait in the menu', 'Beat the Champion: turf ×1.2 after'],
		turf: 1,
		points: 1
	},
	{
		id: 'nuzlocke',
		name: 'Nuzlocke',
		short: 'Nuzlocke',
		start: 'Start a Nuzlocke',
		subtitle: 'Ultra Super Omega Archi Big-D Never Taxi Trainer',
		tag: 'Pain, on purpose.',
		perks: [
			'Shinies, gifts and legendaries are free; Fly is fine',
			'Beat the Champion and the rules end (Points ×1 after)'
		],
		rules: [
			'One catch per area: the first wild Pokémon you meet there',
			'A Pokémon that faints is gone for good',
			'Every Pokémon gets a nickname',
			'No Pokémon left: game over, start again in any mode'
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
		title: `Leave ${a.name} for ${b.name}?`,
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
