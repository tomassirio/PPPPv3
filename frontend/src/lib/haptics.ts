// A short buzz under the finger. Android's browsers have navigator.vibrate, but Chrome drops it, and still says true,
// while the phone is on silent (its VibrationManagerAndroid.java): a page cannot get round that. iOS has none, but a switch checkbox
// ticks there when it is flipped (17.4 on). From 26.5
// only a finger's own tap on a real one ticks: tickable lays one over a button.
let flip: HTMLLabelElement | undefined;

/** Many phones' motors do not even start on a pulse shorter than this. */
export const TICK_MS = 25;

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

/** On an iPhone, lays an unseen switch over a button, so a tap on it ticks: the finger lands on the switch, and its
 * events rise to the button. Elsewhere nothing. Returns what takes it away. */
export function tickable(el: HTMLElement): () => void {
	if (typeof navigator.vibrate === 'function' || !('switch' in HTMLInputElement.prototype) || !matchMedia('(pointer: coarse)').matches) return () => {};
	const box = document.createElement('input');
	box.type = 'checkbox';
	box.setAttribute('switch', '');
	box.tabIndex = -1;
	box.ariaHidden = 'true';
	box.style.cssText = 'position:absolute;inset:0;z-index:1;width:100%;height:100%;margin:0;opacity:0;touch-action:none;-webkit-tap-highlight-color:transparent';
	box.onchange = () => box.blur(); // a keyboard's keys stay the game's
	if (getComputedStyle(el).position === 'static') el.style.position = 'relative';
	el.append(box);
	return () => box.remove();
}
