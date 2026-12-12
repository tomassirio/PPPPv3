import type { Mode, WhatNow } from './api.ts';

// opensItself: What now? opens on its own only for a Rookie the brain calls stuck, and not again on
// a step they closed it on.
export const opensItself = (mode: Mode | '' | undefined, w: WhatNow | null, closed: string) =>
	mode === 'rookie' && !!w?.stuck && w.step !== closed;
