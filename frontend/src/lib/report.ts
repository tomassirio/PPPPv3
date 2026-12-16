// The daily report's pure logic (4c): the facts read aloud by two hosts, Cinder (Magma) and Reef
// (Aqua), as speech bubbles. Templates per segment; the variant is picked by the tick's hash, so a
// tick always reads the same and each day differs. A segment with no data says nothing. The host
// whose side held fewer zones after the tick is salty. The first report after a season closed (4d)
// opens with its finale, where the season's loser is the salty one.
import { mapShare } from './turf.ts';
import type { Grant, Prize, Report, Reward, Side } from './api.ts';

export type Host = 'cinder' | 'reef';
export type Segment = 'season' | 'finale' | 'prize' | 'war' | 'you' | 'crowd' | 'forecast' | 'reward' | 'signoff';
/** One bubble: who says it (or both hosts together), whether they are salty, and where its link goes. */
/** What the hosts' panel needs of a line: who says it (both: together; duet: the two-colour
 * sign-off), the text, and an optional quoted hint under it. */
export type Spoken = { host: Host; text: string; both?: boolean; duet?: [string, string]; hint?: string };

export type Said = {
	host: Host;
	both?: boolean;
	duet?: [string, string];
	segment: Segment;
	text: string;
	hint?: string;
	salty: boolean;
	href?: string;
};

export const SIGNOFFS: [string, string][] = [
	["Don't get burned,", "don't get washed!"],
	['Stay scorching,', 'stay surging!'],
	["Don't get toasted,", "don't get soaked!"],
	['Keep the heat up,', 'ride the tide out!'],
	['Spark it up,', 'make a splash!']
];

export const hostOf: Record<Side, Host> = { magma: 'cinder', aqua: 'reef' };
export const hostName: Record<Host, string> = { cinder: 'Cinder', reef: 'Reef' };
const sideWord: Record<Side, string> = { magma: 'Magma', aqua: 'Aqua' };
const other = (s: Side): Side => (s === 'magma' ? 'aqua' : 'magma');

/** FNV-1a of s: the same tick, the same number. */
export function hash(s: string): number {
	let h = 0x811c9dc5;
	for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 0x01000193) >>> 0;
	return h;
}

/** The side that lost the night: fewer zones held after the tick; null on a tie. */
export function loser(r: Pick<Report, 'war'>): Side | null {
	const { magma, aqua } = r.war.score;
	return magma === aqua ? null : magma < aqua ? 'magma' : 'aqua';
}

/** "Route 101", "Route 101 and Route 102", "Route 101, Route 102 and 3 more". */
export function list(names: string[]): string {
	if (names.length <= 1) return names[0] ?? '';
	if (names.length > 3) return `${names.slice(0, 2).join(', ')} and ${names.length - 2} more`;
	return `${names.slice(0, -1).join(', ')} and ${names.at(-1)}`;
}

/** "3× Great Ball". */
export const grantText = (g: Grant) => `${g.qty}× ${g.name}`;

/** The reward's line: the calendar day, the bonus when due. */
export function rewardText(w: Reward): string {
	const bonus = w.bonus ? `, plus a ${w.streak}-tick streak bonus: ${grantText(w.bonus)}` : '';
	return `Day ${w.day} of your calendar: ${grantText(w)}${bonus}.`;
}

/** "Mew Lv 5", "a Master Ball". */
export const prizeText = (p: Prize) => (p.species ? `${p.name} Lv ${p.level}` : `a ${p.name}`);

const pct = (share: number, side: Side) => Math.round((side === 'magma' ? share : 1 - share) * 100);

/** The report as bubbles, in order: the season's finale (when one just closed), the war, your day,
 * the crowd, the forecast, the reward. */
export function lines(r: Report): Said[] {
	const h = hash(r.tick);
	const pick = <T>(xs: T[], salt: number) => xs[(h + salt) % xs.length];
	const lost = loser(r);
	const out: Said[] = [];
	const say = (side: Side, segment: Segment, text: string, href?: string) =>
		out.push({ host: hostOf[side], segment, text, salty: side === lost, ...(href ? { href } : {}) });
	const signoff = () => {
		const duet = pick(SIGNOFFS, 19);
		out.push({
			host: hostOf[r.side],
			both: true,
			duet,
			segment: 'signoff',
			text: `${duet[0]} ${duet[1]}`,
			salty: false
		});
	};
	const { magma, aqua } = r.war.score;
	const lead: Side = lost ? other(lost) : 'magma';

	// 0. The finale: a theatrical one-time championship broadcast (6–8 beats) with full-body hosts,
	// shiny prize showcase, and the final reward claim.
	const f = r.finale;
	if (f) {
		const s = f.season;
		const won = s.winner || null;
		const sayF = (side: Side, text: string, segment: Segment = 'finale') =>
			out.push({ host: hostOf[side], segment, text, salty: won !== null && side !== won });
		const first: Side = won ?? 'magma';
		const m = Math.round(s.share.magma * 100);
		const a = Math.round(s.share.aqua * 100);
		sayF(first, pick([`Season ${s.n} is over! The final map: Magma ${m}%, Aqua ${a}%.`, `That's Season ${s.n}! Final map share: Magma ${m}%, Aqua ${a}%.`], 6));
		const mvps = (['magma', 'aqua'] as Side[]).flatMap((x) => {
			const w = f.mvp[x];
			return w ? [`${w.name} for ${sideWord[x]} (${w.points})`] : [];
		});
		if (mvps.length) sayF(other(first), `Season MVPs: ${list(mvps)}.`);
		if (won) {
			sayF(won, pick([`${sideWord[won]} takes Season ${s.n}!`, `Season ${s.n} belongs to ${sideWord[won]}!`], 7));
			if (s.grand && !s.nextCycle) {
				sayF(other(won), pick([`Hmph. Five seasons, and you actually pulled it off…`, `Fine. Take the Hall of Fame. We won't forget this.`], 8));
			} else {
				sayF(other(won), pick([`Hmph. Enjoy the crown while it lasts.`, `Fine. Season ${s.n + 1} is ours.`], 8));
			}
		} else {
			sayF('magma', `A draw! Nobody takes Season ${s.n}.`);
			sayF('aqua', s.prized ? 'Dead even. A Master Ball for everyone who fought.' : 'Dead even. The map is all we fought for this time.');
		}
		if (s.grand === 'both') sayF(first, 'And that closes the cycle: Magma and Aqua share the Grand Champion crown!');
		else if (s.grand) sayF(s.grand, `And that closes the cycle: ${sideWord[s.grand]} is Grand Champion!`);
		if (f.prize || f.earlier?.length) {
			const parts = [
				f.prize ? `Your Season ${s.n} prize: ${prizeText(f.prize)}!` : '',
				f.earlier?.length ? `Plus from seasons you missed: ${f.earlier.map(prizeText).join(', ')}.` : ''
			].filter(Boolean);
			out.push({ host: hostOf[r.side], segment: 'prize', text: parts.join(' '), salty: false });
		}
		const closing =
			s.grand && !s.nextCycle
				? r.pack
					? 'Grand Champion pick: choose your legendary pack below — welcome to the Hall of Fame!'
					: 'Five seasons, one unforgettable war. See you in the Hall of Fame, Pibs!'
				: [
						r.pack ? 'Grand Champion pick: choose one pack below.' : '',
						`Season ${s.n + 1} starts now: the map is empty!`
					]
						.filter(Boolean)
						.join(' ');
		sayF(r.side, closing);
		say(r.side, 'reward', rewardText(r.reward));
		signoff();
		return out;
	}

	// 0b. Day 1 of any season: a special Season Kickoff broadcast — the map was just reset so there
	// is no previous day to recap! Fresh-map hype, rival banter, mystery prize silhouette, and supply drop.
	if (r.season && r.season.day === 1) {
		const s = r.season;
		const yours = r.side;
		const rival = other(yours);
		out.push({
			host: hostOf[yours],
			segment: 'season',
			text: pick(
				[
					`Welcome to Season ${s.n}! Hoenn is wiped clean — ${s.totalDays} days on the clock, and every zone is up for grabs!`,
					`Season ${s.n} starts right now! The map is completely empty — ${s.totalDays} days to paint Hoenn in our colours!`
				],
				11
			),
			salty: false
		});
		// The season's ×10 zones ride on the rival's line: the kickoff stays short.
		const jp = s.jackpots ?? [];
		const jackpots = jp.length ? ` And ${list(jp)} ${jp.length === 1 ? 'counts' : 'count'} ×10 on the map this season!` : '';
		out.push({
			host: hostOf[rival],
			segment: 'season',
			text:
				pick(
					[
						`Zero zones held, zero excuses! First team to lock down the gym towns sets the pace for Season ${s.n}!`,
						`Fresh board, fresh battle! Don't blink — ${sideWord[rival]} is gunning for the map from minute one!`
					],
					12
				) + jackpots,
			salty: false
		});
		if (s.prized && s.prizeHint) {
			out.push({
				host: hostOf[yours],
				segment: 'prize',
				text: `And what's on the line? Win Season ${s.n} to claim a mystery legend!`,
				hint: s.prizeHint,
				salty: false
			});
		}
		out.push({
			host: hostOf[yours],
			segment: 'reward',
			text: `Opening day supplies — ${rewardText(r.reward)}`,
			salty: false,
			href: '/turf'
		});
		signoff();
		return out;
	}

	// 1. The war: the leader's host reads the count, the other answers with the flips.
	const week = r.war.weekLeader ? ` ${sideWord[r.war.weekLeader]} leads the week.` : '';
	say(lead, 'war', pick([
		`Last night's count is in: Magma ${magma}, Aqua ${aqua}!${week}`,
		`The tick just dropped! Magma holds ${magma} zones, Aqua ${aqua}!${week}`,
		`Hoenn scoreboard tonight: ${magma} zones Magma, ${aqua} Aqua!${week}`
	], 1));
	const theirs = other(lead);
	const lostZones = r.war.flips.filter((f) => f.from === theirs).map((f) => f.name);
	const gained = r.war.flips.filter((f) => f.to === theirs).map((f) => f.name);
	const c = r.war.closest;
	const closest = c ? ` Closest call: ${c.name}, ${pct(c.share, 'magma')}–${pct(c.share, 'aqua')}.` : '';
	if (lost === theirs && lostZones.length)
		say(theirs, 'war', pick([`Hmph! We lost ${list(lostZones)}. Enjoy it while it lasts!`, `${list(lostZones)}… gone?! Don't get comfortable over there.`], 2) + closest);
	else if (gained.length) say(theirs, 'war', pick([`Boom — we snagged ${list(gained)}!`, `${list(gained)} flies our colours now!`], 2) + closest);
	else if (r.war.flips.length) say(theirs, 'war', `${list(r.war.flips.map((f) => f.name))} changed hands.${closest}`);
	else if (c) say(theirs, 'war', `No zone changed hands.${closest}`);

	// 2. The crowd: MVPs + first catches/newcomers combined into one quick shoutout.
	const mvp = (['magma', 'aqua'] as Side[]).flatMap((s) => {
		const m = r.crowd.mvp[s];
		return m ? [`${m.name} for ${sideWord[s]} (${m.points})`] : [];
	});
	const news = [
		...r.crowd.firsts.map((f) => `${f.name} caught the server's first ${f.speciesName || `No. ${f.species}`}`),
		...(r.crowd.newcomers.length ? [`welcome ${list(r.crowd.newcomers.map((n) => `${n.name} (${sideWord[n.side]})`))}`] : [])
	];
	const crowdParts: string[] = [];
	if (mvp.length) crowdParts.push(pick([`MVPs of the night: ${list(mvp)}.`, `Tip of the hat to ${list(mvp)}.`], 5));
	if (news.length) {
		const s = list(news);
		crowdParts.push(s[0].toUpperCase() + s.slice(1) + '.');
	}
	if (crowdParts.length) say(pick(['magma', 'aqua'] as Side[], 4), 'crowd', crowdParts.join(' '));

	// 3. Your day & forecast combined for your side (one snappy personal briefing with map link).
	const y = r.you;
	const { magma: redZones, aqua: blueZones } = r.forecast.tint;
	const risk = r.forecast.atRisk[0];
	const need = r.forecast.needYou[0];
	const fcHref = need ? `/turf/${need.id}` : risk ? `/turf/${risk.id}` : undefined;
	const sky = redZones || blueZones ? `Today Hoenn shows Magma red in ${redZones} zones, Aqua blue in ${blueZones}.` : '';
	const ask = need ? ` ${need.name} needs you.` : risk ? ` Hold ${risk.name}: it's close.` : '';
	const fcText = (sky + ask).trim();
	if (y) {
		const tipped = y.tipped.length ? ` and helped tip ${list(y.tipped)}` : '';
		const rank = y.rankDelta > 0 ? ` Up ${y.rankDelta} to #${y.rank}.` : y.rankDelta < 0 ? ` Down ${-y.rankDelta} to #${y.rank}.` : '';
		const title = y.title ? ` And look at you: ${y.title}!` : '';
		const youText = pick([`You put in ${y.points} points${tipped}.`, `Your day: ${y.points} points${tipped}.`], 3) + rank + title;
		say(r.side, 'you', fcText ? `${youText} ${fcText}` : youText, fcHref);
	} else if (fcText) {
		say(r.side, 'forecast', fcText, fcHref);
	}

	// 4. The reward (with an unpicked Grand Champion pack reminder folded into the same bubble).
	const packNote = r.pack ? ' Your Grand Champion pack is waiting: pick one below.' : '';
	say(r.side, 'reward', rewardText(r.reward) + packNote);
	signoff();
	return out;
}

/** What the report says when a claim fails: '' for a 409 (claimed already, another tab: nothing to
 * pay twice); the brain's error for any other status; no status is a network error. */
export function claimError(e: unknown): string {
	const status = (e as { status?: unknown } | null)?.status;
	if (status === 409) return '';
	if (typeof status === 'number') return `The claim failed: ${(e as Error).message}. Try again.`;
	return 'No connection, the claim did not go through. Try again.';
}

export type TokenKind = 'plain' | 'magma' | 'aqua' | 'gold' | 'up' | 'down' | 'num';
export type Token = { kind: TokenKind; text: string };
export type Mood = 'happy' | 'hyped' | 'smug' | 'salty' | 'shocked';

/** Milliseconds per typing tick (two characters) in each mood: hyped and shocked rush, smug and salty drawl. */
export const moodCadence: Record<Mood, number> = { hyped: 19, shocked: 16, happy: 25, smug: 31, salty: 35 };

/** Facial expression for either host on a given line — both the speaker and the reacting co-host. */
export function moodOf(line: Said, host: Host): Mood {
	if (line.both) return 'hyped';
	if (host === line.host) {
		if (line.salty) {
			if (/\bgone\b|\blost\b|A draw!/i.test(line.text)) return 'shocked';
			return 'salty';
		}
		if (line.segment === 'reward' || line.segment === 'finale' || line.segment === 'prize' || line.segment === 'season') return 'hyped';
		if (line.segment === 'war') return 'smug';
		if (line.segment === 'you' && /\bDown \d+/.test(line.text)) return 'shocked';
		return 'happy';
	}
	// Co-host reacts in the background!
	if (line.salty) return 'smug';
	if (line.segment === 'war' || line.segment === 'finale') return 'salty';
	return 'happy';
}

export const segmentLabel: Record<Segment, string> = {
	season: 'Season kickoff',
	finale: 'Season finale',
	prize: 'Season prize',
	war: 'Turf war',
	you: 'Your day',
	crowd: 'Hoenn crowd',
	forecast: 'Forecast',
	reward: 'Daily reward',
	signoff: 'Sign-off'
};

// Ordered patterns for rich formatting in daily report bubbles; concatenating all tokens reproduces
// the exact original text with zero HTML injection.
const FORMAT_RE = new RegExp(
	[
		'(?<up>\\bUp \\d+ to #\\d+)',
		'(?<down>\\bDown \\d+ to #\\d+)',
		'(?<magma>\\bMagma(?: (?:holds )?\\d+%?| red)?)',
		'(?<aqua>\\bAqua(?: \\d+%?| blue)?)',
		'(?<gold>\\bGrand Champion\\b|\\bSeason \\d+\\b|\\bDay \\d+\\b|\\b\\d+-tick streak bonus\\b|\\b\\d+× [^.,]+|\\bMaster Ball\\b|×10\\b|\\bLv \\d+\\b)',
		'(?<num>\\b\\d+(?:\\.\\d+)? (?:points|zones)\\b|\\b\\d+–\\d+\\b|#\\d+\\b|\\(\\d+(?:\\.\\d+)?\\))'
	].join('|'),
	'g'
);

/** The tokens cut at the typewriter's position, each word with a stagger index (wi, counted across
 * tokens; -1 for spaces) for the kinetic text. */
export type Chunk = { kind: TokenKind; parts: { text: string; wi: number }[] };
export function revealed(tokens: Token[], shown: number): Chunk[] {
	let left = shown;
	let wi = 0;
	const out: Chunk[] = [];
	for (const tok of tokens) {
		if (left <= 0) break;
		const slice = tok.text.length <= left ? tok.text : tok.text.slice(0, left);
		left -= slice.length;
		const parts = slice.split(/(\s+)/).filter(Boolean).map((text) => ({ text, wi: /^\s+$/.test(text) ? -1 : wi++ }));
		out.push({ kind: tok.kind, parts });
	}
	return out;
}

/** Splits a report line into styled tokens so key numbers, sides, rank changes and rewards pop. */
export function formatLine(text: string): Token[] {
	const out: Token[] = [];
	let pos = 0;
	for (const m of text.matchAll(FORMAT_RE)) {
		const at = m.index ?? 0;
		if (at > pos) out.push({ kind: 'plain', text: text.slice(pos, at) });
		const g = m.groups!;
		const kind: TokenKind = g.up ? 'up' : g.down ? 'down' : g.magma ? 'magma' : g.aqua ? 'aqua' : g.gold ? 'gold' : 'num';
		out.push({ kind, text: m[0] });
		pos = at + m[0].length;
	}
	if (pos < text.length) out.push({ kind: 'plain', text: text.slice(pos) });
	return out;
}

/** The turf war step's gauge: the map share (whole percents) after the tick before (from) and after
 * this one (to), the zones each side holds, and the sides whose share grew (they splash). null when
 * the brain sent no shares (an older brain, the admin's scenarios without them). */
export function gauge(r: Pick<Report, 'war'>): { from: Record<Side, number>; to: Record<Side, number>; zones: Record<Side, number>; grew: Side[] } | null {
	const { share, prevShare, score } = r.war;
	if (!share) return null;
	const pct = (s: Record<Side, number>) => {
		const m = mapShare(s);
		return { magma: m.magma, aqua: m.aqua };
	};
	const to = pct(share);
	const from = prevShare ? pct(prevShare) : { magma: 0, aqua: 0 };
	return { from, to, zones: score, grew: (['magma', 'aqua'] as const).filter((s) => to[s] > from[s]) };
}
