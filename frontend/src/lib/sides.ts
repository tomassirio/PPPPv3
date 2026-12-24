import type { Game, Side, SideState } from './api.ts';

/** Ruby always fights for Aqua, Sapphire for Magma; Emerald for the side its player picks. */
export const sideOf = (game: Game, chosen?: Side): Side | undefined =>
	game === 'ruby' ? 'aqua' : game === 'sapphire' ? 'magma' : chosen;

/** Whether game can be picked: its side is open (Emerald: either side is). */
export const gameOpen = (game: Game, sides: Record<Side, SideState>): boolean => {
	const s = sideOf(game);
	return s ? sides[s].open : sides.magma.open || sides.aqua.open;
};

/** What a closed side's game says instead (same text as the brain's 409). */
export const fullText = (s: Side) =>
	s === 'magma' ? 'Magma is full: play Ruby, or Emerald as Aqua' : 'Aqua is full: play Sapphire, or Emerald as Magma';

const PENDING_KEY = 'pppp.pendingStart';

export interface PendingStart {
	game: Game;
	side: Side;
}

/** Pending cartridge/side selection carried from /start to /mode before committing startRun. */
export function loadPendingStart(): PendingStart | null {
	if (typeof sessionStorage === 'undefined') return null;
	try {
		const raw = sessionStorage.getItem(PENDING_KEY);
		if (!raw) return null;
		const parsed = JSON.parse(raw) as Partial<PendingStart>;
		if (
			(parsed.game === 'ruby' || parsed.game === 'sapphire' || parsed.game === 'emerald') &&
			(parsed.side === 'magma' || parsed.side === 'aqua')
		) {
			return { game: parsed.game, side: parsed.side };
		}
	} catch {
		// ignore malformed storage
	}
	return null;
}

export function savePendingStart(pick: PendingStart): void {
	if (typeof sessionStorage === 'undefined') return;
	try {
		sessionStorage.setItem(PENDING_KEY, JSON.stringify(pick));
	} catch {
		// ignore storage quota errors
	}
}

export function clearPendingStart(): void {
	if (typeof sessionStorage === 'undefined') return;
	try {
		sessionStorage.removeItem(PENDING_KEY);
	} catch {
		// ignore
	}
}
