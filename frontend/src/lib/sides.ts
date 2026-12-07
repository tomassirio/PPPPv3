import type { Game, Side, SideState } from './api.ts';

/** Ruby always fights for Magma, Sapphire for Aqua; Emerald for the side its player picks. */
export const sideOf = (game: Game, chosen?: Side): Side | undefined =>
	game === 'ruby' ? 'magma' : game === 'sapphire' ? 'aqua' : chosen;

/** Whether a new Pib can start game: its side is open (Emerald: either side is). */
export const gameOpen = (game: Game, sides: Record<Side, SideState>): boolean => {
	const s = sideOf(game);
	return s ? sides[s].open : sides.magma.open || sides.aqua.open;
};

/** What a closed side's game says instead (same text as the brain's 409). */
export const fullText = (s: Side) =>
	s === 'magma' ? 'Magma is full: play Sapphire, or Emerald as Aqua' : 'Aqua is full: play Ruby, or Emerald as Magma';
