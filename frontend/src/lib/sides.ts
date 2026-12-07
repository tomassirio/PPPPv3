import type { Game, Side, SideState } from './api.ts';

/** Ruby always fights for Magma, Sapphire for Aqua; Emerald for the side its player picks. */
export const sideOf = (game: Game, chosen?: Side): Side | undefined =>
	game === 'ruby' ? 'magma' : game === 'sapphire' ? 'aqua' : chosen;

/** Whether game can be picked: its side is allowed (Emerald: any side is, or the current one). */
export const gameOpen = (game: Game, sides: Record<Side, SideState>, current?: Side): boolean => {
	const s = sideOf(game);
	return s ? sideAllowed(s, sides, current) : !!current || sides.magma.open || sides.aqua.open;
};

/** Joining side s is allowed when it is open, or it is the side the Pib already fights for. */
export const sideAllowed = (s: Side, sides: Record<Side, SideState>, current?: Side): boolean =>
	s === current || sides[s].open;

/** What a closed side's game says instead (same text as the brain's 409). */
export const fullText = (s: Side) =>
	s === 'magma' ? 'Magma is full: play Sapphire, or Emerald as Aqua' : 'Aqua is full: play Ruby, or Emerald as Magma';
