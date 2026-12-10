// Team watch's pure bits: how the live screens tile the wall.

/** The width of each of n live screens (3:2) on a wall that is a CSS size container, gap px apart:
 * the largest that fits both its width and its height, whatever the column count (CSS max over
 * every count of the min of the two limits). The wall wraps them; nothing is measured in JS. */
export function tileWidth(n: number, gap: number): string {
	const each = [];
	for (let c = 1; c <= Math.max(1, n); c++) {
		const r = Math.ceil(Math.max(1, n) / c);
		each.push(`min((100cqw - ${(c - 1) * gap}px) / ${c}, (100cqh - ${(r - 1) * gap}px) / ${r} * 1.5)`);
	}
	return `max(${each.join(', ')})`;
}
