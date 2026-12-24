// Portrait-mobile zoom & pan state for Hoenn maps (1× full-region overview by default,
// 2× toggle or pinch-to-zoom up to 2.5× with native 2D scroll panning).
const PORTRAIT = '(max-width: 767px) and (min-height: 501px)';

export function isPortraitPhone(): boolean {
	return typeof matchMedia === 'function' && matchMedia(PORTRAIT).matches;
}

export class MapZoom {
	level = $state(1);
	scroller = $state<HTMLDivElement>();

	get zoomed(): boolean {
		return this.level > 1.01;
	}

	/** Scroll the map container so normalized grid coords (fx, fy in 0..1) sit at the centre. */
	centre(fx: number, fy: number, smooth = true) {
		const el = this.scroller;
		if (!el) return;
		const maxX = el.scrollWidth - el.clientWidth;
		const maxY = el.scrollHeight - el.clientHeight;
		if (maxX <= 0 && maxY <= 0) return;
		const left = Math.max(0, Math.min(fx * el.scrollWidth - el.clientWidth / 2, maxX));
		const top = Math.max(0, Math.min(fy * el.scrollHeight - el.clientHeight / 2, maxY));
		el.scrollTo({ left, top, behavior: smooth ? 'smooth' : 'auto' });
	}

	/** Toggle between 1× overview and 2× detail view, centring on (fx, fy) when zooming in. */
	toggle(fx = 0.5, fy = 0.5) {
		if (this.zoomed) {
			this.level = 1;
			this.scroller?.scrollTo({ left: 0, top: 0, behavior: 'auto' });
		} else {
			this.level = 2;
			requestAnimationFrame(() => this.centre(fx, fy, false));
		}
	}

	/** Zoom to at least `min` (if on portrait phone) and centre on (fx, fy). */
	focus(fx: number, fy: number, min = 2, smooth = true) {
		if (!isPortraitPhone()) return;
		const changed = this.level < min;
		if (changed) this.level = min;
		requestAnimationFrame(() => this.centre(fx, fy, !changed && smooth));
	}

	reset() {
		this.level = 1;
	}

	/** Svelte {@attach} handler: enables two-finger pinch-to-zoom on portrait phones without interfering with 1-finger scroll. */
	pinch = (el: HTMLDivElement) => {
		this.scroller = el;
		let active = false;
		let d0 = 0;
		let z0 = 1;
		let anchorX = 0.5;
		let anchorY = 0.5;

		const dist = (a: Touch, b: Touch) => Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY);

		const onStart = (e: TouchEvent) => {
			if (e.touches.length !== 2 || !isPortraitPhone()) return;
			active = true;
			d0 = Math.max(1, dist(e.touches[0], e.touches[1]));
			z0 = this.level;
			const r = el.getBoundingClientRect();
			const midX = (e.touches[0].clientX + e.touches[1].clientX) / 2 - r.left;
			const midY = (e.touches[0].clientY + e.touches[1].clientY) / 2 - r.top;
			anchorX = el.scrollWidth ? (el.scrollLeft + midX) / el.scrollWidth : 0.5;
			anchorY = el.scrollHeight ? (el.scrollTop + midY) / el.scrollHeight : 0.5;
		};

		const onMove = (e: TouchEvent) => {
			if (!active || e.touches.length !== 2) return;
			e.preventDefault();
			const next = Math.max(1, Math.min(2.5, Math.round(z0 * (dist(e.touches[0], e.touches[1]) / d0) * 100) / 100));
			if (next === this.level) return;
			const r = el.getBoundingClientRect();
			const midX = (e.touches[0].clientX + e.touches[1].clientX) / 2 - r.left;
			const midY = (e.touches[0].clientY + e.touches[1].clientY) / 2 - r.top;
			this.level = next;
			requestAnimationFrame(() => {
				el.scrollLeft = Math.max(0, anchorX * el.scrollWidth - midX);
				el.scrollTop = Math.max(0, anchorY * el.scrollHeight - midY);
			});
		};

		const onEnd = (e: TouchEvent) => {
			if (!active || e.touches.length >= 2) return;
			active = false;
			if (this.level < 1.12) {
				this.level = 1;
				el.scrollLeft = 0;
				el.scrollTop = 0;
			}
		};

		const onResize = () => {
			if (!isPortraitPhone() && this.level !== 1) this.level = 1;
		};

		el.addEventListener('touchstart', onStart, { passive: true });
		el.addEventListener('touchmove', onMove, { passive: false });
		el.addEventListener('touchend', onEnd, { passive: true });
		el.addEventListener('touchcancel', onEnd, { passive: true });
		window.addEventListener('resize', onResize);

		return () => {
			el.removeEventListener('touchstart', onStart);
			el.removeEventListener('touchmove', onMove);
			el.removeEventListener('touchend', onEnd);
			el.removeEventListener('touchcancel', onEnd);
			window.removeEventListener('resize', onResize);
			if (this.scroller === el) this.scroller = undefined;
		};
	};
}
