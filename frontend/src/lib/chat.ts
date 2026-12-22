// Chat on the client (social spec, "Chat"): the slash commands, mention highlighting, the @ list and
// which lines bubble. Pure, so node --test checks it; the server re-checks everything.

import type { Alert, Line, Report, Side } from './api.ts';

export type Channel = 'team' | 'all' | 'dm' | 'say';
/** What the composer sends: POST /api/v1/chat {ch, to, text}. to is a DM's receiver by handle. */
export type Outgoing = { ch: Channel; to: string; text: string };

/** Turns what the Pib typed into a line. /all, /team, /say and /dm @handle pick the channel; without
 * one the line goes to the open tab's channel (ch, and to for a DM). */
export function parseCommand(input: string, ch: Channel, to = ''): Outgoing | { error: string } {
	const s = input.trim();
	const m = /^\/(\w+)\s*([\s\S]*)$/.exec(s);
	if (!m) return s ? { ch, to: ch === 'dm' ? to : '', text: s } : { error: 'Say something' };
	const [, cmd, rest] = m;
	let out: Outgoing;
	if (cmd === 'all' || cmd === 'team' || cmd === 'say') out = { ch: cmd, to: '', text: rest.trim() };
	else if (cmd === 'dm') {
		const d = /^@?([A-Za-z0-9_]{2,16})(?:\s+([\s\S]*))?$/.exec(rest);
		if (!d) return { error: 'Use /dm @handle your message' };
		out = { ch: 'dm', to: d[1], text: (d[2] ?? '').trim() };
	} else return { error: `No /${cmd}: try /all, /team, /say or /dm @handle` };
	return out.text ? out : { error: 'Say something' };
}

/** Who will read the line as typed so far: the channel its command picks, else ch (and to). */
export function aim(input: string, ch: Channel, to = ''): { ch: Channel; to: string } {
	const m = /^\s*\/(all|team|say)(?=\s|$)/.exec(input);
	if (m) return { ch: m[1] as Channel, to: '' };
	const d = /^\s*\/dm\s+@?([A-Za-z0-9_]{2,16})(?=\s)/.exec(input);
	return d ? { ch: 'dm', to: d[1] } : { ch, to: ch === 'dm' ? to : '' };
}

/** input with its channel command (and a DM's handle) taken off. */
export const bare = (input: string) => input.replace(/^\s*\/(?:(?:all|team|say)(?=\s|$)|dm\s+@?[A-Za-z0-9_]{2,16}(?=\s))\s*/, '');

/** News in the chat log that nobody said: a zone taken, a call for help. key: unique in the log; side:
 * its mark's; twin: how a system line that says the same ends (the log shows the line, not both). */
export type ChatEvent = { key: string; at: string; text: string; side?: Side; href: string | null; twin?: string };

/** The zones that changed hands at the report's tick: one line per side, its first three by name. */
export function zoneNews(r: { tick: string; war: Pick<Report['war'], 'flips'> }): ChatEvent[] {
	return (['magma', 'aqua'] as const).flatMap((side) => {
		const took = r.war.flips.filter((f) => f.to === side);
		if (!took.length) return [];
		const names = took.slice(0, 3).map((f) => f.name);
		const rest = took.length - names.length;
		const list = rest ? `${names.join(', ')} and ${rest} more` : names.join(', ').replace(/, ([^,]*)$/, ' and $1');
		return [{ key: `flip:${r.tick}:${side}`, at: r.tick, text: `${side === 'magma' ? 'Magma' : 'Aqua'} took ${list}`, side, href: took.length === 1 ? `/turf/${took[0].zone}` : '/turf' }];
	});
}

/** The bell's alerts that belong in the log: calls for help, mentors and achievements. The rest are
 * already lines (DMs, mentions), said by zoneNews (flips), or yours alone (reactions, tier-ups). */
export const alertNews = (alerts: Alert[], hrefOf: (a: Alert) => string | null): ChatEvent[] =>
	alerts
		.filter((a) => a.kind === 'help' || a.kind === 'mentor' || a.kind === 'achievement' || a.kind === 'stain' || a.kind === 'champion')
		.map((a) => ({
			key: `alert:${a.id}`,
			at: a.at,
			text: a.text,
			href: hrefOf(a),
			...(a.kind === 'achievement' && { twin: ` unlocked ${a.text.split(' unlocked ')[0]}!` })
		}));

export type Item = { line: Line; event?: undefined } | { event: ChatEvent; line?: undefined };
/** The log, newest first: lines (newest first, as the brain pages them) and events by time. While older
 * lines may exist (more), an event from before the oldest one waits for its page. */
export function timeline(lines: Line[], events: ChatEvent[], more: boolean): Item[] {
	const oldest = more && lines.length ? Date.parse(lines[lines.length - 1].at) : -Infinity;
	const said = (e: ChatEvent) =>
		!!e.twin && lines.some((l) => l.system && l.text.endsWith(e.twin!) && Math.abs(Date.parse(l.at) - Date.parse(e.at)) < 60_000);
	const news = events.filter((e) => Date.parse(e.at) >= oldest && !said(e)).sort((a, b) => Date.parse(b.at) - Date.parse(a.at));
	const out: Item[] = [];
	for (const line of lines) {
		while (news.length && Date.parse(news[0].at) > Date.parse(line.at)) out.push({ event: news.shift()! });
		out.push({ line });
	}
	return [...out, ...news.map((event) => ({ event }))];
}

/** A line's text in pieces, the @mentions marked (as the server reads them: @ and 2 to 16 letters,
 * digits or _, alone in their word). */
export function segments(text: string): { text: string; at: boolean }[] {
	const out: { text: string; at: boolean }[] = [];
	const re = /(?<![A-Za-z0-9_@])@[A-Za-z0-9_]{2,16}(?![A-Za-z0-9_@])/g;
	let last = 0;
	for (const m of text.matchAll(re)) {
		if (m.index > last) out.push({ text: text.slice(last, m.index), at: false });
		out.push({ text: m[0], at: true });
		last = m.index + m[0].length;
	}
	if (last < text.length) out.push({ text: text.slice(last), at: false });
	return out;
}

type Me = { handle: string; side: string | null };
/** Whether a line names you: @you, @all, or @team from your side. Highlighting only; whether it
 * pinged you (the mass-mention limit) is the server's line.mentions. */
export function namesMe(text: string, fromSide: string | undefined | null, me: Me): boolean {
	return segments(text).some(({ text: t, at }) => {
		if (!at) return false;
		const h = t.slice(1).toLowerCase();
		return h === me.handle.toLowerCase() || h === 'all' || (h === 'team' && !!me.side && fromSide === me.side);
	});
}

type Who = { handle: string };
/** The @ list for what is typed: when the last word is @ and the start of a handle, the Pibs whose
 * handle starts with it (and team, all), at most 6. */
export function completions<P extends Who>(input: string, people: P[]): (P | { handle: 'team' | 'all' })[] {
	const m = /(?:^|\s)@([A-Za-z0-9_]{0,16})$/.exec(input);
	if (!m) return [];
	const start = m[1].toLowerCase();
	const mass = (['team', 'all'] as const).filter((h) => h.startsWith(start)).map((handle) => ({ handle }));
	return [...people.filter((p) => p.handle.toLowerCase().startsWith(start)), ...mass].slice(0, 6);
}

/** input with its last word replaced by @handle and a space. */
export function complete(input: string, handle: string): string {
	return input.replace(/@[A-Za-z0-9_]{0,16}$/, `@${handle} `);
}

type LineLike = { ch: Channel; from: { pib: number }; to: { pib: number } | null; mentions: number[] };
/** Where a live line shows on /play besides the panel: "edge" for a DM to you or a line that pinged
 * you (the edge bubbles), "ghost" for anything else said by someone else (a bubble over their ghost,
 * if they have one on your map), null for your own. */
export function bubbleOf(l: LineLike, me: number): 'edge' | 'ghost' | null {
	if (l.from.pib === me) return null;
	if ((l.ch === 'dm' && l.to?.pib === me) || l.mentions.includes(me)) return 'edge';
	return l.ch === 'dm' ? null : 'ghost';
}

/** Where a link opens the chat: /play?chat=team|all|dm, with= a DM's Pib, line= the line to show. */
export type ChatAt = { tab: 'team' | 'all' | 'dm'; with: number; line: number };
export function chatAt(q: Pick<URLSearchParams, 'get'>): ChatAt | null {
	const tab = q.get('chat');
	if (tab !== 'team' && tab !== 'all' && tab !== 'dm') return null;
	return { tab, with: Number(q.get('with')) || 0, line: Number(q.get('line')) || 0 };
}
