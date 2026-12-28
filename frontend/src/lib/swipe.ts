/** Swipes el away with a finger, sideways or up: far enough or fast enough and it flies off, then gone
 * runs; else it springs back. A tap still reaches what is inside. calm: no flight. */
export const swipe = (gone: () => void, calm: () => boolean) => (el: HTMLElement) => {
	let from: { id: number; x: number; y: number; at: number } | null = null;
	let by = { x: 0, y: 0 };
	const down = (e: PointerEvent) => {
		if (e.pointerType !== 'mouse' && !from) from = { id: e.pointerId, x: e.clientX, y: e.clientY, at: e.timeStamp };
	};
	const move = (e: PointerEvent) => {
		if (from?.id !== e.pointerId) return;
		by = travel(e.clientX - from.x, e.clientY - from.y);
		const far = Math.hypot(by.x, by.y);
		if (far > 8) el.setPointerCapture(e.pointerId); // a drag now, not a tap
		el.style.translate = `${by.x}px ${by.y}px`;
		el.style.opacity = String(1 - Math.min(0.6, far / 200));
	};
	const up = (e: PointerEvent) => {
		if (from?.id !== e.pointerId) return;
		const far = Math.hypot(by.x, by.y);
		const go = e.type === 'pointerup' && leaves(by, e.timeStamp - from.at);
		from = null;
		if (go && calm()) return gone();
		if (go) {
			const k = Math.max(1, 360 / far);
			el.animate({ translate: `${by.x * k}px ${by.y * k}px`, opacity: 0 }, { duration: 160, easing: 'ease-out', fill: 'forwards' }).finished.then(gone, gone);
			return;
		}
		by = { x: 0, y: 0 };
		el.style.translate = el.style.opacity = '';
	};
	el.style.touchAction = 'none';
	el.addEventListener('pointerdown', down);
	el.addEventListener('pointermove', move);
	el.addEventListener('pointerup', up);
	el.addEventListener('pointercancel', up);
};

/** How far a swipe moves the notice: along one axis, and vertically only up. */
export const travel = (x: number, y: number) => (Math.abs(x) > Math.abs(y) ? { x, y: 0 } : { x: 0, y: Math.min(0, y) });

/** Whether a swipe let go at by after ms takes the notice with it: past 56 px sideways, or a quick flick;
 * up, 16 px do: at the top of the screen a finger has no more room. */
export const leaves = (by: { x: number; y: number }, ms: number) => {
	const far = Math.abs(by.x);
	return by.y < -16 || far > 56 || (far > 16 && far / Math.max(1, ms) > 0.4);
};
