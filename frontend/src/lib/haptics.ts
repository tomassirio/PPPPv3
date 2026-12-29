// A short buzz under the finger. Android's browsers have navigator.vibrate; iOS has none, but a switch checkbox
// ticks there when it is flipped (17.4 to 26.4: Apple closed it in 26.5, where nothing on the web can buzz).
let flip: HTMLLabelElement | undefined;

/** Many phones' motors do not even start on a pulse shorter than this. */
export const TICK_MS = 18;

export function buzz(ms = TICK_MS) {
	if (typeof navigator === 'undefined') return;
	if (typeof navigator.vibrate === 'function') return void navigator.vibrate(Math.max(TICK_MS, ms));
	if (!matchMedia('(pointer: coarse)').matches) return;
	if (!flip) {
		flip = document.createElement('label');
		flip.ariaHidden = 'true';
		flip.style.display = 'none';
		const box = document.createElement('input');
		box.type = 'checkbox';
		box.setAttribute('switch', '');
		flip.append(box);
		document.head.append(flip); // out of the page: its click reaches none of the page's own listeners
	}
	flip.click();
}
