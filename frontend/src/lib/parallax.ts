// A screen's background leans a little: away from the mouse, or with a tilted phone. The attachment only
// sets --px and --py (-1 to 1) on its element; the CSS (poster.css .parallax) says what moves and how far.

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

// iPhones only tell the tilt after you allow it, and only ask from a tap. A no is kept: asked once.
type Asks = { requestPermission?: () => Promise<'granted' | 'denied'> };
let asked = false;
function ask() {
	const o = (globalThis.DeviceOrientationEvent ?? {}) as Asks;
	if (asked || !o.requestPermission || localStorage.getItem('tilt') === 'no') return;
	asked = true;
	o.requestPermission().then(
		(a) => a === 'denied' && localStorage.setItem('tilt', 'no'),
		() => (asked = false) // not from a tap after all
	);
}

export function parallax(el: HTMLElement) {
	if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;
	const put = (x: number, y: number) => {
		el.style.setProperty('--px', x.toFixed(3));
		el.style.setProperty('--py', y.toFixed(3));
	};
	const mouse = (e: PointerEvent) => {
		if (e.pointerType === 'mouse') put(1 - (2 * e.clientX) / innerWidth, 1 - (2 * e.clientY) / innerHeight);
	};
	const read = tilts();
	const tilt = (e: DeviceOrientationEvent) => {
		if (e.beta !== null && e.gamma !== null) put(...read(e.beta, e.gamma, screen.orientation?.angle ?? 0));
	};
	addEventListener('pointermove', mouse);
	addEventListener('deviceorientation', tilt);
	addEventListener('click', ask);
	return () => {
		removeEventListener('pointermove', mouse);
		removeEventListener('deviceorientation', tilt);
		removeEventListener('click', ask);
	};
}
