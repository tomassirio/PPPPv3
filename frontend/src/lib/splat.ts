// What a side menu does when something in it is picked: the option takes the press and springs back, its icon hops,
// and the side's ink splashes where the finger was. The splash is on the page, so it outlives a menu that closes.
import { effects } from './calm.svelte.ts';

const SPRING = 'cubic-bezier(0.2, 1.6, 0.4, 1)';

export function splat(item: Element, e: MouseEvent) {
	if (effects.calm) return;
	item.animate([{ scale: 1 }, { scale: '0.93 0.84', offset: 0.25 }, { scale: '1.05 1.08', offset: 0.6 }, { scale: 1 }], { duration: 380, easing: 'ease-out' });
	item.querySelector('svg, img')?.animate([{ transform: 'none' }, { transform: 'translateY(-5px) rotate(-14deg) scale(1.25)', offset: 0.4 }, { transform: 'none' }], { duration: 420, easing: SPRING });

	const box = item.getBoundingClientRect();
	const keys = !e.clientX && !e.clientY; // Enter: from its middle
	document.querySelector('.ink-splat')?.remove(); // one: it has a name in the page's move (Seam)
	const ink = document.createElement('i');
	ink.className = 'ink-splat';
	ink.ariaHidden = 'true';
	ink.style.left = `${keys ? box.left + box.width / 2 : e.clientX}px`;
	ink.style.top = `${keys ? box.top + box.height / 2 : e.clientY}px`;
	ink.style.setProperty('--ink', getComputedStyle(item).getPropertyValue('--accent')); // the menu's side, not the page's
	ink.style.rotate = `${Math.random() * 360}deg`;
	document.body.append(ink);
	const burst = ink.animate(
		[
			{ scale: 0.1, opacity: 0.9, easing: 'cubic-bezier(0.1, 0.9, 0.3, 1)' },
			{ scale: 1, opacity: 0.9, offset: 0.4 },
			{ scale: 1.12, opacity: 0 }
		],
		560
	);
	burst.onfinish = () => ink.remove();
}
