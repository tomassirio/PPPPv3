/** Swipes el away with a finger: sideways, or up (or down, for what sits at the bottom). Past 56 px it
 * leaves and gone runs; short of it, it springs back. A tap still reaches the buttons inside. */
export const swipe = (gone: () => void, way: 'up' | 'down') => (el: HTMLElement) => {
	let from: { id: number; x: number; y: number } | null = null;
	let by = { x: 0, y: 0 };
	const down = (e: PointerEvent) => {
		if (e.pointerType !== 'mouse' && !from) from = { id: e.pointerId, x: e.clientX, y: e.clientY };
	};
	const move = (e: PointerEvent) => {
		if (from?.id !== e.pointerId) return;
		by = travel(e.clientX - from.x, e.clientY - from.y, way);
		if (Math.hypot(by.x, by.y) > 8) el.setPointerCapture(e.pointerId); // a drag now, not a tap
		el.style.translate = `${by.x}px ${by.y}px`;
		el.style.opacity = String(1 - Math.min(0.6, Math.hypot(by.x, by.y) / 200));
	};
	const up = (e: PointerEvent) => {
		if (from?.id !== e.pointerId) return;
		from = null;
		if (e.type === 'pointerup' && Math.hypot(by.x, by.y) > 56) return gone();
		by = { x: 0, y: 0 };
		el.style.translate = el.style.opacity = '';
	};
	el.style.touchAction = 'none';
	el.addEventListener('pointerdown', down);
	el.addEventListener('pointermove', move);
	el.addEventListener('pointerup', up);
	el.addEventListener('pointercancel', up);
};

/** How far a swipe moves the card: along one axis, and vertically only the way it leaves. */
export const travel = (x: number, y: number, way: 'up' | 'down') =>
	Math.abs(x) > Math.abs(y) ? { x, y: 0 } : { x: 0, y: way === 'up' ? Math.min(0, y) : Math.max(0, y) };
