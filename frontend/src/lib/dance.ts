// Which of their three dances Cinder and Reef do to a song: towns, routes and all that is calm sway; battles, and the
// trainers who start one, bounce; the great moments (the title, victories, evolutions, legends waking, the Hall of
// Fame) go large. By the games' song numbers (pret's songs.h): the same up to 456, then Emerald's are its own.
import type { Game, Mode } from './api.ts';
import type { Mood } from './report.ts';

export type Dance = 'sway' | 'bounce' | 'anthem';

const set = (...songs: (number | [number, number])[]) => new Set(songs.flatMap((s) => (typeof s === 'number' ? [s] : Array.from({ length: s[1] - s[0] + 1 }, (_, i) => s[0] + i))));

const BATTLE = set(358, 379, 380, 385, 397, 407, [415, 417], 419, 421, 423, 430, 441, 442, [449, 451], 454);
const BATTLE_RS = set([457, 467]);
// the Battle Frontier's floors, every VS_ song, and FireRed's that Emerald carries
const BATTLE_E = set(458, 463, 465, [467, 472], [474, 483], 489, 495, [508, 511], 527, [551, 555]);
const EPIC = set([352, 355], 371, 376, 377, 386, 388, 412, 413, 414, 422, 424, 429, 436, 438, 439, 443, 444, 446, 447, 455, 456);
const EPIC_E = set(461, 462, 464, 466, 490, 498, 502, 507, [522, 524]);

export function danceOf(game: Game | '', song: number): Dance {
	const emerald = game === 'emerald';
	if (BATTLE.has(song) || (emerald ? BATTLE_E : BATTLE_RS).has(song)) return 'bounce';
	return EPIC.has(song) || (emerald && EPIC_E.has(song)) ? 'anthem' : 'sway';
}

/** The theme's, by its arrangement: soft, grand, hard. */
export const themeDance: Record<Mode, Dance> = { rookie: 'sway', experienced: 'anthem', nuzlocke: 'bounce' };

/** The drawing each is danced in. */
export const danceMood: Record<Dance, Mood> = { sway: 'happy', bounce: 'hyped', anthem: 'cheer' };

/** A beat a body can keep: a song's, doubled or halved until it is between 0.42 and 0.84 seconds. */
export function bodyBeat(sec: number | undefined): number {
	let beat = sec && sec > 0 ? sec : 0.5;
	while (beat < 0.42) beat *= 2;
	while (beat >= 0.84) beat /= 2;
	return beat;
}
