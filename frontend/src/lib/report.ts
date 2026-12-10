// The daily report's pure logic (4c): the facts read aloud by two hosts, Cinder (Magma) and Marlin
// (Aqua), as speech bubbles. Templates per segment; the variant is picked by the tick's hash, so a
// tick always reads the same and each day differs. A segment with no data says nothing. The host
// whose side held fewer zones after the tick is salty. The first report after a season closed (4d)
// opens with its finale, where the season's loser is the salty one.
import type { Grant, Prize, Report, Reward, Side } from './api.ts';

export type Host = 'cinder' | 'marlin';
export type Segment = 'finale' | 'war' | 'you' | 'crowd' | 'forecast' | 'reward';
/** One bubble: who says it, whether they are salty, and where its link goes (none: no link). */
export type Said = { host: Host; segment: Segment; text: string; salty: boolean; href?: string };

export const hostOf: Record<Side, Host> = { magma: 'cinder', aqua: 'marlin' };
export const hostName: Record<Host, string> = { cinder: 'Cinder', marlin: 'Marlin' };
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
	const { magma, aqua } = r.war.score;
	const lead: Side = lost ? other(lost) : 'magma';

	// 0. The finale: the final map shares and MVPs, the hosts crown the winner (the loser's host is
	// salty; a draw has its own lines), the cycle's Grand Champion, your prize, the next season.
	const f = r.finale;
	if (f) {
		const s = f.season;
		const won = s.winner || null;
		const sayF = (side: Side, text: string) =>
			out.push({ host: hostOf[side], segment: 'finale', text, salty: won !== null && side !== won });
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
			sayF(other(won), pick([`Hmph. Enjoy the crown while it lasts.`, `Fine. Season ${s.n + 1} is ours.`], 8));
		} else {
			sayF('magma', `A draw! Nobody takes Season ${s.n}.`);
			sayF('aqua', s.prized ? 'Dead even. A Master Ball for everyone who fought.' : 'Dead even. The map is all we fought for this time.');
		}
		if (s.grand === 'both') sayF(first, 'And that closes the cycle: Magma and Aqua share the Grand Champion crown!');
		else if (s.grand) sayF(s.grand, `And that closes the cycle: ${sideWord[s.grand]} is Grand Champion!`);
		if (f.prize) sayF(r.side, `Your prize: ${prizeText(f.prize)}.`);
		if (f.earlier?.length) sayF(r.side, `And from the seasons you missed: ${f.earlier.map(prizeText).join(', ')}.`);
		if (r.pack) sayF(r.side, 'Grand Champion pick: choose one pack below.');
		sayF(r.side, `Season ${s.n + 1} starts now: the map is empty.`);
	}

	// 1. The war: the leader's host reads the count, the other answers with the flips.
	const week = r.war.weekLeader ? ` ${sideWord[r.war.weekLeader]} leads the week.` : '';
	say(lead, 'war', pick([
		`Last night's count: Magma ${magma}, Aqua ${aqua}.${week}`,
		`The tick is in! Magma holds ${magma} zones, Aqua ${aqua}.${week}`,
		`Hoenn tonight: ${magma} zones Magma, ${aqua} Aqua.${week}`
	], 1));
	const theirs = other(lead);
	const lostZones = r.war.flips.filter((f) => f.from === theirs).map((f) => f.name);
	const gained = r.war.flips.filter((f) => f.to === theirs).map((f) => f.name);
	const c = r.war.closest;
	const closest = c ? ` Closest call: ${c.name}, ${pct(c.share, 'magma')}–${pct(c.share, 'aqua')}.` : '';
	if (lost === theirs && lostZones.length)
		say(theirs, 'war', pick([`Hmph. We lost ${list(lostZones)}. Enjoy it while it lasts.`, `${list(lostZones)}… gone. Don't get used to it.`], 2) + closest);
	else if (gained.length) say(theirs, 'war', pick([`And we took ${list(gained)}!`, `${list(gained)} flies our colours now.`], 2) + closest);
	else if (r.war.flips.length) say(theirs, 'war', `${list(r.war.flips.map((f) => f.name))} changed hands.${closest}`);
	else if (c) say(theirs, 'war', `No zone changed hands.${closest}`);

	// 2. Your day, read by your side's host.
	const y = r.you;
	if (y) {
		const tipped = y.tipped.length ? ` and helped tip ${list(y.tipped)}` : '';
		const rank = y.rankDelta > 0 ? ` Up ${y.rankDelta} to #${y.rank}.` : y.rankDelta < 0 ? ` Down ${-y.rankDelta} to #${y.rank}.` : '';
		const title = y.title ? ` And look at you: ${y.title}!` : '';
		say(r.side, 'you', pick([`You put in ${y.points} points${tipped}.`, `Your day: ${y.points} points${tipped}.`], 3) + rank + title);
	}

	// 3. The crowd: the MVPs, then server firsts and newcomers.
	const mvp = (['magma', 'aqua'] as Side[]).flatMap((s) => {
		const m = r.crowd.mvp[s];
		return m ? [`${m.name} for ${sideWord[s]} (${m.points})`] : [];
	});
	if (mvp.length) say(pick(['magma', 'aqua'] as Side[], 4), 'crowd', pick([`MVPs of the night: ${list(mvp)}.`, `Tip of the hat to ${list(mvp)}.`], 5));
	const news = [
		...r.crowd.firsts.map((f) => `${f.name} caught the server's first ${f.speciesName || `No. ${f.species}`}`),
		...(r.crowd.newcomers.length ? [`welcome ${list(r.crowd.newcomers.map((n) => `${n.name} (${sideWord[n.side]})`))}`] : [])
	];
	if (news.length) {
		const s = list(news);
		say(pick(['aqua', 'magma'] as Side[], 4), 'crowd', s[0].toUpperCase() + s.slice(1) + '.');
	}

	// 4. The forecast, for your side.
	const { sun, rain } = r.forecast.weather;
	const risk = r.forecast.atRisk[0];
	const need = r.forecast.needYou[0];
	const sky = sun || rain ? `Today: drought over ${sun} zones, rain over ${rain}.` : '';
	const ask = need ? ` ${need.name} needs you.` : risk ? ` Hold ${risk.name}: it's close.` : '';
	if (sky || ask) say(r.side, 'forecast', (sky + ask).trim(), need ? `/turf/${need.id}` : risk ? `/turf/${risk.id}` : undefined);

	// 5. The reward (an unpicked Grand Champion pack waits here after the finale is gone).
	if (r.pack && !f) say(r.side, 'reward', 'Your Grand Champion pack is waiting: pick one below.');
	say(r.side, 'reward', rewardText(r.reward));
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
