// The phone handheld (UX pass, chunk 2): a coarse pointer, under 768px wide (portrait) or under 501px
// tall (landscape). CSS repeats this query (media queries take no variables); JS reads it only to
// know where chat shows, never to size anything.
export const HANDHELD = '(pointer: coarse) and (max-width: 767px), (pointer: coarse) and (max-height: 500px)';

// What /play lends the layout's menu while it is mounted: on a phone, Sound and Fullscreen live there,
// and the landscape pad has its own Menu button. The layout sets openMenu.
export const handheld = $state<{
	openMenu: () => void;
	play: { muted: boolean; toggleMute: () => void; fullscreen: () => void } | null;
}>({ openMenu: () => {}, play: null });
