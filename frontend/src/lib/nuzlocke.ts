import type { AreaStatus, Mode, Run } from './api.ts';

// Never Taxi (Nuzlocke) words for /play, the Graveyard and the Game over screen, and the rates after
// the game clear. The brain enforces the rules; this only says them.

/** The area panel's line: what the area the player is in allows. */
export function areaLine(s: AreaStatus): string {
	switch (s.kind) {
		case 'free':
			return 'First encounter available';
		case 'encounter':
			return `This ${s.species} is your encounter here`;
		case 'used':
			return `Used: ${s.species}`;
		case 'shiny':
			return "Shiny: catch it, it's free";
		case 'static':
			return "A special Pokémon: catch it, it's free";
		case 'dupe':
			return `You already have ${s.species}'s family: this one doesn't count`;
	}
	return '';
}

// The characters the naming screen offers (gen3.EncodeName on the brain).
const allowed = /^[A-Za-z0-9 .,'!?\-/♂♀]+$/;

/** Why a typed nickname is refused; '' when it is fine. */
export function nameError(name: string, species: string): string {
	const n = name.trim();
	if (!n) return 'Type a name.';
	if ([...n].length > 10) return 'Ten characters at most.';
	if (!allowed.test(n)) return "Letters, digits, spaces and . , ' ! ? - / only.";
	if (n.toLowerCase() === species.toLowerCase()) return 'Give it a name of its own.';
	return '';
}

/** Play time as the game shows it: 12:05. */
export function playTime(seconds: number): string {
	const h = Math.floor(seconds / 3600);
	const m = Math.floor((seconds % 3600) / 60);
	return `${h}:${String(m).padStart(2, '0')}`;
}

/** A Pib's rates, as pibs.Rate and pibs.PointsRate: by mode, or after the game clear by the mode it was cleared in. */
export function ratesOf(mode: Mode | '', cleared?: Mode | ''): { turf: number; points: number } {
	if (cleared === 'nuzlocke') return { turf: 1.6, points: 1 };
	if (cleared === 'experienced') return { turf: 1.2, points: 1 };
	if (cleared === 'rookie') return { turf: 1, points: 1 };
	if (mode === 'rookie') return { turf: 0.75, points: 1 };
	if (mode === 'nuzlocke') return { turf: 1.6, points: 1.6 };
	return { turf: 1, points: 1 };
}

/** The line Settings and /mode show a Champion; '' before the game clear. */
export function championLine(run: Pick<Run, 'clearedAt' | 'clearedMode'> | null | undefined): string {
	if (!run?.clearedAt) return '';
	const r = ratesOf('', run.clearedMode ?? 'experienced');
	const rates = `Turf ×${r.turf} · Points ×${r.points}`;
	return run.clearedMode === 'nuzlocke' ? `Champion: Nuzlocke rules are over. ${rates}` : `Champion: ${rates}`;
}
