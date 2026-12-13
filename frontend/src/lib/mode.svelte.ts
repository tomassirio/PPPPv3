import type { Mode } from './api.ts';

// The signed-in Pib's play mode, shared so the layout's redirect and chip see a pick at once.
// undefined while loading or signed out; '' until picked on /mode. areaHints: Never Taxi's area line
// on /play (the Nuzlocke page's setting).
export const me = $state<{ mode: Mode | '' | undefined; areaHints: boolean }>({ mode: undefined, areaHints: true });
