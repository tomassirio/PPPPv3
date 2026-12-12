import type { Mode } from './api.ts';

// The play modes, lowest first, for /mode and Settings. A Pib only moves down the list's order
// (Nuzlocke to Experienced to Rookie), never up. Nuzlocke's rules come later. turf multiplies the
// turf points a Pib earns (pibs.Rate on the server), points its Points (pibs.PointsRate); neither
// touches the Trainer Score.
export const modes: { id: Mode; name: string; start: string; tag: string; perks: string[]; turf: number; points: number }[] = [
	{
		id: 'rookie',
		name: 'Rookie',
		start: 'Start as a Rookie',
		tag: 'New to Pokémon, or a long time away.',
		perks: ['What now? shows up when you are stuck', 'Battle advice beside the screen'],
		turf: 0.75,
		points: 1
	},
	{
		id: 'experienced',
		name: 'Experienced',
		start: 'Start as Experienced',
		tag: 'You know your way around Hoenn.',
		perks: ['Just the game', 'What now? and advice wait in the menu'],
		turf: 1,
		points: 1
	},
	{
		id: 'nuzlocke',
		name: 'Ultra Super Omega Archi Big-D Never Taxi Trainer',
		start: 'Start as a Never Taxi Trainer',
		tag: 'A Nuzlocke. Pain, on purpose.',
		perks: [
			'One catch per area',
			'A Pokémon that faints is gone for good',
			'Fly, legendaries and mythicals are fine',
			'Rules arrive soon: until then it plays like Experienced'
		],
		turf: 1.6,
		points: 1.6
	}
];

// rates is how Settings shows a mode's rates.
export const rates = (m: { turf: number; points: number }) => `Turf ×${m.turf} · Points ×${m.points}`;

// rank orders the modes; a Pib may switch to one of the same or a lower rank.
export const rank = (mode: Mode | '' | undefined) => modes.findIndex((m) => m.id === mode);
