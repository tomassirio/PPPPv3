// The phone/tablet handheld (UX pass, chunk 2): a coarse pointer, under 1025px wide (phones &
// portrait tablets) or under 501px tall (landscape phones). CSS repeats this query (media queries
// take no variables); JS reads it only to know where chat shows, never to size anything.
export const HANDHELD = '(max-width: 767px), (pointer: coarse) and (max-width: 1024px), (max-height: 500px) and (max-width: 960px)';

/** A phone on its side: the handheld is the original GBA. */
export const LANDSCAPE = '(max-height: 500px) and (max-width: 960px)';

// What /play lends the layout's menu while it is mounted: on a phone, Sound, Cable Club, and
// Restart live there, and the landscape pad has its own Menu button.
export const handheld = $state<{
	openMenu: () => void;
	/** Today's report again, from Alerts. */
	report: () => void;
	play: {
		muted: boolean;
		toggleMute: () => void;
		openLink: () => void;
		reset: () => void;
		canReset: () => boolean;
	} | null;
}>({ openMenu: () => {}, report: () => {}, play: null });
