// What the signed-out stage (FrontLine) draws from the public pulse.
import type { Pulse, PulsePlayer, PulseZone, Side } from './api.ts';
import type { Mood } from './report.ts';
import { mapShare } from './turf.ts';

/** Towns that fill a wide screen: big maps, and known at a glance. */
export const LANDMARKS = ['lilycove', 'sootopolis', 'mossdeep', 'slateport', 'ever-grande'];

/** The town behind the seam: a contested landmark, or any. `pick` is 0..1. */
export function stageTown(zones: PulseZone[] | undefined, pick: number): string {
	const contested = LANDMARKS.filter((id) => zones?.some((z) => z.id === id && z.contested));
	const from = contested.length ? contested : LANDMARKS;
	return from[Math.floor(pick * from.length) % from.length];
}

/** Who stands on a side's land while none of its Pibs play: its boss with their legendary, on the volcano's slope or
 * a rock out at sea. In a game somebody plays, so its cartridge is there. */
export function boss(side: Side, p: Pulse): PulsePlayer {
	const game = [...(p.players?.magma ?? []), ...(p.players?.aqua ?? [])][0]?.game ?? 'emerald';
	return side === 'magma'
		? { handle: 'Maxie', game, sprite: 'maxie', zone: 'route-112', x: 17, y: 14, party: [383] }
		: { handle: 'Archie', game, sprite: 'archie', zone: 'route-128', x: 21, y: 21, party: [382] };
}

export type Front = {
	/** A war to show: false hides the percentages. */
	live: boolean;
	magma: number;
	aqua: number;
	/** Magma's part of the held land, -1 (all Aqua's) to 1 (all Magma's); full tilt at 75/25. */
	lean: number;
	cinder: Mood;
	reef: Mood;
};

export function frontLine(p: Pulse | null): Front {
	const held = p ? p.magma + p.aqua : 0;
	if (!p || held <= 0) return { live: false, magma: 0, aqua: 0, lean: 0, cinder: 'happy', reef: 'happy' };
	const { magma, aqua } = mapShare(p);
	const lead = magma - aqua;
	return {
		live: true,
		magma,
		aqua,
		lean: Math.max(-1, Math.min(1, (p.magma / held - 0.5) * 4)),
		cinder: lead >= 4 ? 'hyped' : lead <= -4 ? 'salty' : 'happy',
		reef: lead <= -4 ? 'hyped' : lead >= 4 ? 'salty' : 'happy'
	};
}
