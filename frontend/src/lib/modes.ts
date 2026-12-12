import type { Mode } from './api.ts';

// The play modes, lowest first, for /mode and Settings. A Pib only moves down the list's order
// (Nuzlocke to Experienced to Rookie), never up. Nuzlocke's rules come later. rate multiplies
// the turf points and Points a Pib earns (pibs.Rate on the server), never the Trainer Score.
export const modes: { id: Mode; name: string; start: string; text: string; rate: number }[] = [
	{ id: 'rookie', name: 'Rookie', start: 'Start as a Rookie', rate: 0.75, text: 'What now? shows up when you are stuck, and battle advice beside the screen.' },
	{ id: 'experienced', name: 'Experienced', start: 'Start as Experienced', rate: 1, text: 'Just the game. What now? and advice are in the menu if you want them.' },
	{
		id: 'nuzlocke',
		name: 'Ultra Super Omega Archi Big-D Never Taxi Trainer',
		start: 'Start as a Never Taxi Trainer',
		rate: 1.6,
		text: 'Nuzlocke: one catch per area, and a Pokémon that faints is gone for good. Fly, legendaries and mythicals are fine. The rules arrive soon; until then it plays like Experienced.'
	}
];

// rank orders the modes; a Pib may switch to one of the same or a lower rank.
export const rank = (mode: Mode | '' | undefined) => modes.findIndex((m) => m.id === mode);
