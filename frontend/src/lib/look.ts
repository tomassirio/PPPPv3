import { frameURL } from './api.ts';
import { setCalmCss } from './effects-css.ts';
import type { Prefs } from './prefs.ts';

/** Puts the look on the page: data-theme (auto resolved by the system's), data-effects (auto/calm/low
 * plus CSS media rewriting for calm/low), and the window frame on every .win (data-frame, --frame).
 * app.html's script sets the theme and effects attribute before the first paint too. */
export function applyLook(p: Pick<Prefs, 'theme' | 'frame' | 'effects'>, root: HTMLElement = document.documentElement): void {
	const light = p.theme === 'light' || (p.theme === 'auto' && matchMedia('(prefers-color-scheme: light)').matches);
	root.dataset.theme = light ? 'light' : 'dark';
	root.dataset.effects = p.effects;
	setCalmCss(p.effects !== 'auto');
	root.ownerDocument?.querySelector('meta[name="theme-color"]')?.setAttribute('content', light ? '#f3f0e7' : '#11161a');
	if (p.frame) {
		root.dataset.frame = String(p.frame);
		root.style.setProperty('--frame', `url('${frameURL(p.frame)}')`);
	} else {
		delete root.dataset.frame;
		root.style.removeProperty('--frame');
	}
}
