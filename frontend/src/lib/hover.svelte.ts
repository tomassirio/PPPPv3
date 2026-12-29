// Pointing at Cinder or Reef on the screens before the game: they take the song (music.solo). By where the pointer
// is, not by what is under it, so the hosts never take a press from the cartridges and panels around them. A finger
// has no hover: a tap on a host starts them, another stops them.
import { music } from './music.svelte.ts';
import type { Host } from './report.ts';

type Box = { left: number; top: number; width: number; height: number };

/** Whether a point is on the host drawn in this box: its sides are empty. */
export function onHost(b: Box, x: number, y: number): boolean {
	const u = (x - b.left) / b.width;
	const v = (y - b.top) / b.height;
	return u > 0.18 && u < 0.82 && v > 0.04 && v < 1;
}

export const sings = (host: Host) => (el: HTMLElement) => {
	const off = () => {
		if (music.solo === host) music.solo = null;
	};
	const move = (e: PointerEvent) => {
		if (e.pointerType === 'touch') return;
		// one at a time: the other one waits until the pointer has left this one
		if (!onHost(el.getBoundingClientRect(), e.clientX, e.clientY)) off();
		else music.solo ??= host;
	};
	const tap = (e: MouseEvent) => {
		if ((e as PointerEvent).pointerType !== 'touch' || (e.target as Element).closest('a, button:not([role="radio"]), input')) return;
		if (onHost(el.getBoundingClientRect(), e.clientX, e.clientY)) music.solo = music.solo === host ? null : host;
	};
	window.addEventListener('pointermove', move, { passive: true });
	window.addEventListener('click', tap);
	document.documentElement.addEventListener('pointerleave', off);
	return () => {
		window.removeEventListener('pointermove', move);
		window.removeEventListener('click', tap);
		document.documentElement.removeEventListener('pointerleave', off);
		off();
	};
};
