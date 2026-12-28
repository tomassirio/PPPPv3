// A screen's background leans a little: away from the mouse, or with a tilted phone. The attachment only
// sets --px and --py (-1 to 1) on its element; the CSS (poster.css .parallax) says what moves and how far.
// Pure tilt math lives in parallax.ts so node --test can run it without Svelte runes.
import { effects } from './calm.svelte.ts';
import { tilts } from './parallax.ts';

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
	if (effects.calm) {
		el.style.removeProperty('--px');
		el.style.removeProperty('--py');
		return;
	}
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
