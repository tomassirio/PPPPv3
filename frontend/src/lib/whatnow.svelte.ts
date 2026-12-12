// The What now? panel, shared by /play and the layout's menus: open, and the step it was last closed
// on (kept per browser, so a stuck Rookie who closed it is not nagged again on every load).
const KEY = 'whatnow:closed';
const saved = () => (typeof localStorage === 'undefined' ? '' : (localStorage.getItem(KEY) ?? ''));

export const guide = $state({ open: false, closed: saved() });

// closeGuide is the one way to close it: whatever closes it, the step is remembered.
export function closeGuide(step: string | undefined) {
	guide.open = false;
	guide.closed = step ?? '';
	if (typeof localStorage !== 'undefined') localStorage.setItem(KEY, guide.closed);
}

export function toggleGuide(step: string | undefined) {
	if (guide.open) closeGuide(step);
	else guide.open = true;
}
