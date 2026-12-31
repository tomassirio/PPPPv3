// Official Pokédex heights (decimetres, National Dex 1–386) and the 5 rendering height categories
// for walking follower Pokémon.

/** Official height in decimetres (0.1 m) for National Dex 1..386 (index = dex - 1). */
export const HEIGHTS: readonly number[] = [
	// Gen 1 (#1–151)
	7, 10, 20, 6, 11, 17, 5, 10, 16, 3,
	7, 11, 3, 6, 10, 3, 11, 15, 3, 7,
	3, 12, 20, 35, 4, 8, 6, 10, 4, 8,
	13, 5, 9, 14, 6, 13, 6, 11, 5, 10,
	8, 16, 5, 8, 12, 3, 10, 10, 15, 2,
	7, 4, 10, 8, 17, 5, 10, 7, 19, 6,
	10, 13, 9, 13, 15, 8, 15, 16, 7, 10,
	17, 9, 16, 4, 10, 14, 10, 17, 12, 16,
	3, 10, 8, 14, 18, 11, 17, 9, 12, 3,
	15, 13, 16, 15, 88, 10, 16, 4, 13, 5,
	12, 4, 20, 4, 10, 15, 14, 12, 6, 12,
	10, 19, 11, 10, 22, 4, 12, 6, 13, 8,
	11, 13, 15, 14, 11, 13, 15, 14, 9, 65,
	25, 3, 3, 10, 8, 9, 8, 4, 10, 5,
	13, 18, 21, 17, 16, 20, 18, 40, 22, 20,
	4,
	// Gen 2 (#152–251)
	9, 12, 18, 5, 9, 17, 6, 11, 23,
	8, 18, 7, 16, 10, 14, 5, 11, 18, 5,
	12, 3, 3, 3, 3, 6, 2, 15, 6, 8,
	14, 4, 4, 8, 12, 11, 4, 6, 8, 8,
	3, 8, 12, 4, 14, 9, 10, 5, 20, 7,
	5, 13, 15, 6, 12, 15, 11, 92, 6, 14,
	5, 18, 6, 15, 9, 6, 18, 7, 8, 4,
	11, 6, 6, 9, 9, 21, 17, 6, 14, 18,
	5, 11, 6, 14, 12, 7, 14, 4, 6, 7,
	12, 15, 19, 21, 20, 6, 12, 20, 52, 38,
	6,
	// Gen 3 (#252–386)
	5, 9, 17, 4, 9, 19, 4, 7, 15,
	5, 10, 4, 5, 3, 6, 10, 7, 12, 5,
	12, 15, 5, 10, 13, 3, 7, 6, 12, 4,
	8, 16, 5, 8, 4, 12, 8, 14, 20, 5,
	8, 8, 6, 10, 15, 10, 23, 2, 10, 6,
	11, 5, 6, 4, 9, 21, 6, 13, 6, 15,
	4, 4, 7, 6, 3, 4, 17, 8, 18, 20,
	145, 7, 19, 5, 7, 9, 11, 7, 11, 20,
	4, 13, 4, 11, 13, 27, 10, 12, 4, 9,
	6, 11, 5, 15, 10, 15, 7, 15, 6, 62,
	3, 10, 6, 11, 8, 16, 20, 6, 12, 6,
	7, 15, 8, 11, 14, 4, 17, 18, 10, 6,
	6, 11, 15, 6, 12, 16, 17, 18, 19, 14,
	20, 45, 35, 70, 3, 17
];

/** Five height tiers: 0 tiny (≤0.5 m), 1 small (0.6–0.9 m), 2 medium (1.0–1.4 m), 3 large (1.5–2.1 m), 4 huge (≥2.2 m). */
export type HeightTier = 0 | 1 | 2 | 3 | 4;

/** Upper bound in decimetres for tiers 0..3; anything taller is tier 4. */
const CUTS = [5, 9, 14, 21] as const;

/** Render scale for each height tier on 32x32 follower sprites (anchored at bottom-center, tuned to keep 1px outlines crisp). */
export const TIER_SCALES: readonly [number, number, number, number, number] = [0.82, 0.91, 1, 1.12, 1.26];

/** Ground shadow width in GBA pixels (out of a 64px cell) for each height tier. */
const SHADOW_PX: readonly [number, number, number, number, number] = [12, 14, 16, 19, 23];

/** The ones drawn 64 pixels tall in HeartGold's sheet; the rest are 32: Steelix, Lugia, Ho-Oh, Wailord, the weather trio. */
export const BIG = new Set([208, 249, 250, 321, 382, 383, 384]);

/** Height category (0..4) for National Dex species dex; defaults to medium (2) if unknown. */
export function heightTier(dex: number): HeightTier {
	const h = HEIGHTS[dex - 1];
	if (h === undefined) return 2;
	if (h <= CUTS[0]) return 0;
	if (h <= CUTS[1]) return 1;
	if (h <= CUTS[2]) return 2;
	if (h <= CUTS[3]) return 3;
	return 4;
}

/** CSS render scale for National Dex species dex. BIG sprites are already 64x64 (2x normal), so they stay at 1. */
export function buddyScale(dex: number): number {
	return BIG.has(dex) ? 1 : TIER_SCALES[heightTier(dex)];
}

/** Ground shadow width as a percentage of the 64x64 follower cell. */
export function shadowWidth(dex: number): number {
	const px = BIG.has(dex) ? 34 : SHADOW_PX[heightTier(dex)];
	return (px / 64) * 100;
}
