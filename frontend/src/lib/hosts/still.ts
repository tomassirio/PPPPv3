// The hosts' drawings as the build serves them.
import type { Host, Mood } from '../report.ts';

// no-inline: the many small mouths and blinks must not end up as text inside the JS
const urls = import.meta.glob<string>('./art/*.webp', { eager: true, query: '?url&no-inline', import: 'default' });
export const art = (name: string) => urls[`./art/${name}`];

export const moods: Mood[] = ['happy', 'hyped', 'smug', 'salty', 'shocked', 'cheer'];

/** A host in a mood, not moving: the whole figure, or head and shoulders. */
export const still = (host: Host, mood: Mood, bust = false) => art(`${bust ? 'bust' : 'still'}-${host}-${mood}.webp`);
