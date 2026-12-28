// The rules as Cinder and Reef tell them (RulesLesson.svelte), chapters of lines. The turf's: every number the
// brain's own (GET /api/v1/turf/rules), the ×10 zones from the live map. The Nuzlocke's: what the game enforces
// (2026-12-13-nuzlocke-design.md). Pure, tested.
import type { Rules, Side, Zone } from './api.ts';
import type { Host, Mood, Token } from './report.ts';
import { hostOf, list } from './report.ts';
import { ratesOf } from './nuzlocke.ts';
import { jackpots, x } from './rules.ts';

export type ChapterKey = 'zones' | 'points' | 'count' | 'colours' | 'fade' | 'invasions' | 'ghosts' | 'season';
export type Line = { host: Host; mood: Mood; text: string };
export type Chapter<K extends string = ChapterKey> = { key: K; head: string; lines: Line[] };

const cinder = (mood: Mood, text: string): Line => ({ host: 'cinder', mood, text });
const reef = (mood: Mood, text: string): Line => ({ host: 'reef', mood, text });

export function chapters(r: Rules, zones: Zone[], side: Side | null): Chapter[] {
	const ten = jackpots(zones).map((z) => z.name);
	const p = r.points;
	return [
		{
			key: 'zones',
			head: 'Zones',
			lines: [
				cinder('hyped', 'Every town, every route, every puddle in Hoenn is a zone. And they should ALL be Magma red!'),
				reef(
					'smug',
					ten.length
						? `Puddle? That's the ocean, dude. Psst: this season ${list(ten)} ${ten.length === 1 ? 'is' : 'are'} worth ×10.`
						: "Puddle? That's the ocean, dude. Psst: each season one or two zones are worth ×10."
				)
			]
		},
		{
			key: 'points',
			head: 'Points',
			lines: [
				cinder('hyped', `Catch something: +${x(p.catch)}. Beat a trainer: +${x(p.trainer)}. Win a badge: +${x(p.badge)}! All of it for your side, in the zone where you did it.`),
				reef('happy', 'Even just playing in a zone earns a little. Now that is my kind of rule.')
			]
		},
		{
			key: 'count',
			head: 'The nightly count',
			lines: [
				reef('happy', `Every night at ${r.tick} we count. The side with more points in a zone gets it. Easy.`),
				cinder('salty', "And a tie keeps whoever held it. So don't you DARE settle for a tie!")
			]
		},
		{
			key: 'colours',
			head: 'Your colours',
			lines: [
				cinder('smug', "Hold a zone and it turns Magma red in everyone's game. Roofs, ground, the lot. Gorgeous."),
				reef('happy', 'Or Aqua blue, way easier on the eyes. If it is contested or nobody holds it, it looks normal.')
			]
		},
		{
			key: 'fade',
			head: 'Fade',
			lines: [
				reef('happy', `Points fade a little every night, ×${x(r.decay)}. Like footprints on the beach...`),
				cinder('hyped', 'So KEEP STOMPING where you want to hold!')
			]
		},
		{
			key: 'invasions',
			head: 'Invasions',
			lines: [
				cinder('hyped', `See a Pib from the other side on your map? Walk up next to them, press A and FIGHT! Win the live battle: +${x(p.invasion)}.`),
				reef('smug', 'They can do that to you too. Heal your team, yeah?')
			]
		},
		{
			key: 'ghosts',
			head: 'Ghosts',
			lines: [
				reef('happy', `If they're busy or away, you fight their ghost: their own team, played by the game. Beat it: +${x(p.ghost)}.`),
				cinder('shocked', 'So somebody could be beating up MY team while I sleep?!'),
				reef('smug', 'Every night, dude.')
			]
		},
		{
			key: 'season',
			head: 'The season',
			lines: [
				r.seasons
					? cinder('hyped', `When the ${r.seasonTicks}-night season ends, the side holding most of the map WINS. Big towns count up to ×5, the ×10 zones the most.`)
					: cinder('hyped', "Sunday's count wins the week: the side holding most of the map!"),
				...(r.seasons ? [reef('happy', 'Then the tide comes in, the map is empty again, and we start over.')] : []),
				side === 'aqua'
					? reef('hyped', "Class is over. Let's go paint that map Aqua blue!")
					: side === 'magma'
						? cinder('hyped', 'Enough talk. Get out there and paint it Magma red!')
						: cinder('hyped', 'Enough talk. Pick a side and get out there!')
			]
		}
	];
}

export type NuzlockeKey = 'fainted' | 'area' | 'free' | 'names' | 'wipe' | 'ditto' | 'safe' | 'champion' | 'all';

export function nuzlockeChapters(side: Side): Chapter<NuzlockeKey>[] {
	const on = ratesOf('nuzlocke');
	const after = ratesOf('', 'nuzlocke');
	return [
		{
			key: 'fainted',
			head: 'Fainted is gone',
			lines: [
				cinder('shocked', 'Rule one, and it hurts: a Pokémon that faints is GONE. No revive. Straight to the Graveyard!'),
				reef('happy', 'So heal early and switch early. There is no second wave.')
			]
		},
		{
			key: 'area',
			head: 'One per area',
			lines: [
				cinder('hyped', 'In every area, only the FIRST wild Pokémon you meet can be yours. So throw that ball!'),
				reef('smug', 'It fled, it fainted, you ran? The area is spent all the same. It only starts once you have Poké Balls, though.')
			]
		},
		{
			key: 'free',
			head: 'Always free',
			lines: [
				reef('happy', "Met a family you already caught? That one doesn't count. The next new one does."),
				cinder('hyped', 'And a shiny is ALWAYS yours! Starters, gifts, fossils and legendaries use no area either.')
			]
		},
		{
			key: 'names',
			head: 'Name them all',
			lines: [cinder('happy', 'Every catch and every gift gets a nickname. Make it a good one!'), reef('salty', 'It makes the goodbyes so much worse, dude.')]
		},
		{
			key: 'wipe',
			head: 'Party wiped',
			lines: [reef('happy', 'Whole party down? Up to 6 from your PC step in, and you play on.'), cinder('shocked', 'Nobody left in the PC? GAME OVER. You start again, in any mode.')]
		},
		{
			key: 'ditto',
			head: 'The HM Ditto',
			lines: [
				reef('happy', 'You need HMs, not a spare teammate: a shiny Lv. 1 Ditto waits in your PC, in Box 1.'),
				cinder('smug', "Put it in your party and it uses the HMs you've unlocked. No EXP, and it can't die. Lucky thing!")
			]
		},
		{
			key: 'safe',
			head: 'Safe fights',
			lines: [cinder('hyped', 'Invasions, link battles and the Battle Frontier never kill. So go and FIGHT!'), reef('smug', 'The Youngster on the next route does.')]
		},
		{
			key: 'champion',
			head: 'The reward',
			lines: [
				cinder('hyped', `All that pain pays: your turf counts ×${x(on.turf)} and your Points ×${x(on.points)}!`),
				reef('happy', `Beat the Champion and the rules are over. Turf stays ×${x(after.turf)}, Points go back to ×${x(after.points)}.`)
			]
		},
		{
			key: 'all',
			head: 'All the rules',
			lines: [side === 'aqua' ? reef('happy', 'The whole thing on one board. Now go, and bring them all home.') : cinder('hyped', 'The whole thing on one board. Now go, and keep them ALL alive!')]
		}
	];
}

const RE = /(?<magma>\bMagma(?: red)?\b)|(?<aqua>\bAqua(?: blue)?\b)|(?<gold>[+×]\d+(?:\.\d+)?|\bpress A\b|\b\d\d:\d\d\b)/g;
/** A line's sides and numbers as chips; the tokens joined are the line. */
export function chips(text: string): Token[] {
	const out: Token[] = [];
	let at = 0;
	for (const m of text.matchAll(RE)) {
		if (m.index > at) out.push({ kind: 'plain', text: text.slice(at, m.index) });
		out.push({ kind: m.groups!.magma ? 'magma' : m.groups!.aqua ? 'aqua' : 'gold', text: m[0] });
		at = m.index + m[0].length;
	}
	if (at < text.length) out.push({ kind: 'plain', text: text.slice(at) });
	return out;
}

/** The host of side on what a move pays there (the calculator), by its home bonus and size. */
export function quip(side: Side, total: number, sea: boolean): Line {
	const host = hostOf[side];
	const home = side === 'magma' ? !sea : sea;
	if (total >= 5) return { host, mood: 'hyped', text: side === 'magma' ? `+${x(total)}?! THAT is how you take a zone!` : `+${x(total)}, whoa. That is a big wave.` };
	if (home) return { host, mood: 'smug', text: side === 'magma' ? 'Solid ground, solid bonus. Home turf!' : 'Feel that? Sea bonus. Home turf, dude.' };
	return { host, mood: 'salty', text: side === 'magma' ? 'All that WATER and no home bonus. Ugh. Still counts!' : 'Dry land, no home bonus. Still counts, though.' };
}
