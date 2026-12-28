// Pure tilt math for parallax.svelte.ts: keeps node --test free of Svelte runes.

const clamp = (n: number) => Math.max(-1, Math.min(1, n));
/** Degrees from how the phone is held to the full lean. */
const FULL = 18;

/** The tilt in the screen's own axes: beta and gamma are the phone's, angle is screen.orientation's. */
export function axes(beta: number, gamma: number, angle: number): [x: number, y: number] {
	if (angle === 90) return [beta, -gamma];
	if (angle === 180) return [-gamma, -beta];
	if (angle === 270) return [-beta, gamma];
	return [gamma, beta];
}

/** Reads tilts as leans from how you hold the phone: that middle follows you slowly, so lying down is no lean. */
export function tilts() {
	let mid: [number, number] | null = null;
	let was = 0;
	return (beta: number, gamma: number, angle: number): [number, number] => {
		const now = axes(beta, gamma, angle);
		// Turned, or past upright, where the angles jump: start again from here.
		if (!mid || angle !== was || Math.abs(now[0] - mid[0]) > 60 || Math.abs(now[1] - mid[1]) > 60) mid = now;
		was = angle;
		mid = [mid[0] + (now[0] - mid[0]) * 0.005, mid[1] + (now[1] - mid[1]) * 0.005];
		return [clamp((now[0] - mid[0]) / FULL), clamp((now[1] - mid[1]) / FULL)];
	};
}
