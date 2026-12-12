import type { Mode } from './api.ts';

// The play modes, lowest first, for /mode and Settings. A Pib only moves down the list's order
// (Nuzlocke to Experienced to Rookie), never up. Nuzlocke's rules come later. turf multiplies the
// turf points a Pib earns (pibs.Rate on the server), points its Points (pibs.PointsRate); neither
// touches the Trainer Score.
export const modes: { id: Mode; name: string; start: string; text: string; turf: number; points: number }[] = [
	{ id: 'rookie', name: 'Rookie', start: 'Start as a Rookie', turf: 0.75, points: 1, text: 'What now? shows up when you are stuck, and battle advice beside the screen.' },
	{ id: 'experienced', name: 'Experienced', start: 'Start as Experienced', turf: 1, points: 1, text: 'Just the game. What now? and advice are in the menu if you want them.' },
	{
		id: 'nuzlocke',
		name: 'Ultra Super Omega Archi Big-D Never Taxi Trainer',
		start: 'Start as a Never Taxi Trainer',
		turf: 1.6,
		points: 1.6,
		text: 'Nuzlocke: one catch per area, and a Pokémon that faints is gone for good. Fly, legendaries and mythicals are fine. The rules arrive soon; until then it plays like Experienced.'
	}
];

// rates is how a mode's card and Settings show its rates.
export const rates = (m: { turf: number; points: number }) => `Turf ×${m.turf} · Points ×${m.points}`;

// rank orders the modes; a Pib may switch to one of the same or a lower rank.
export const rank = (mode: Mode | '' | undefined) => modes.findIndex((m) => m.id === mode);
