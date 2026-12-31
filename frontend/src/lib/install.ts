/** How this device puts the site on its home screen: the browser's own dialog, or by hand from Safari's
 *  Share or the browser's menu. Null: nothing to offer (a desktop, or already the installed app). */
export type InstallWay = 'prompt' | 'share' | 'menu';

export function installWay(d: { touch: boolean; installed: boolean; canPrompt: boolean; ua: string; touchPoints: number }): InstallWay | null {
	if (!d.touch) return null;
	// Before `installed`: a browser in full screen looks like the app, but only offers what is not installed.
	if (d.canPrompt) return 'prompt';
	if (d.installed) return null;
	// An iPad calls itself a Mac; no Mac has a touch screen.
	return /iPhone|iPad|iPod/.test(d.ua) || (/Macintosh/.test(d.ua) && d.touchPoints > 1) ? 'share' : 'menu';
}
