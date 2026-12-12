// Help me's pure bits: a pointer on a screen as a point (0–1 across and down), and a stroke cut to a
// mark the brain takes (a tap, or a line of at most 64 points). Pure, so node --test checks it.
import type { Mark } from './api.ts';

export type Point = [number, number];

/** Where (x, y) falls in box, 0–1 both ways, clamped to it and rounded to 3 decimals. */
export function pointIn(x: number, y: number, box: { left: number; top: number; width: number; height: number }): Point {
	const f = (v: number) => Math.round(Math.min(1, Math.max(0, v)) * 1000) / 1000;
	return [f((x - box.left) / box.width), f((y - box.top) / box.height)];
}

/** At most max points of a stroke, evenly picked, the first and last always kept. */
export function simplify(points: Point[], max = 64): Point[] {
	if (points.length <= max) return points;
	return Array.from({ length: max }, (_, i) => points[Math.round((i * (points.length - 1)) / (max - 1))]);
}

/** A stroke as a mark: a tap where it began when it never went 2% of the screen away, else a line. */
export function markOf(points: Point[]): Mark {
	const [x0, y0] = points[0];
	const moved = points.some(([x, y]) => Math.hypot(x - x0, y - y0) > 0.02);
	return moved ? { kind: 'line', points: simplify(points) } : { kind: 'tap', points: [points[0]] };
}
