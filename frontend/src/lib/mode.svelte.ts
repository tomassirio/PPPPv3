import type { Mode } from './api.ts';

// The signed-in Pib's play mode, shared so the layout's redirect and chip see a pick at once.
// undefined while loading or signed out; '' until picked on /mode. areaHints: Never Taxi's area line
// on /play (the Nuzlocke page's setting). ended: a Never Taxi game over waits on the Game over screen
// (no active run, an ended one); undefined while the layout asks.
export const me = $state<{ mode: Mode | '' | undefined; areaHints: boolean; ended: boolean | undefined }>({ mode: undefined, areaHints: true, ended: undefined });
