import type { Game, Side } from './api.ts';
import { gameName, sideName } from './names.ts';

/** One stop of the first day tour: the screen it goes to, and what it lights up there (the first
 * selector on screen: the rail on a desktop, the top bar on a phone; none, the page is the thing). */
export type Step = { title: string; text: string; href: string; spot: string[]; whatNow?: boolean };

const rail = (href: string) => `.rail > a:not(.p3)[href="${href}"]`;

/** The tour for a Pib of side playing game; a Rookie's last stop adds Help me and their mentors. */
export function steps(side: Side, game: Game, rookie: boolean): Step[] {
	const team = sideName[side];
	return [
		{
			title: `You are ${team}`,
			text: `This is your own ${gameName[game]}, on a Game Boy in our server. What you do in it counts for ${team} in the zone you are in.`,
			href: '/play',
			spot: [rail('/play'), '.top .chip[data-side]']
		},
		{
			title: 'The turf map',
			text: 'Hoenn in zones. Catches, trainers and badges push your side’s points where you play; every night the side with more points holds the zone. The rules are one tap away, under the map.',
			href: '/turf',
			spot: [rail('/turf'), '.top .mini-war']
		},
		{
			title: 'Your team',
			text: `Who plays for ${team}, how strong each side is and what your side earned lately. Watch a teammate play from here.`,
			href: '/team',
			spot: [rail('/team')]
		},
		{
			title: 'Scores',
			text: 'Your Trainer Score: badges, Pokédex, party and achievements. It counts on its own, whatever the turf does.',
			href: '/scoreboard',
			spot: [rail('/scoreboard')]
		},
		{
			title: 'Hall',
			text: 'Seasons won, records and the server’s firsts.',
			href: '/hall',
			spot: [rail('/hall')]
		},
		{
			title: 'Dex',
			text: 'Everyone’s Pokédex together: who caught what first, and where each one lives in your game.',
			href: '/dex',
			spot: [rail('/dex')]
		},
		{
			title: 'Alerts',
			text: 'Zones your side lost, mentions, messages and achievements land here. The bell counts the new ones.',
			href: '/alerts',
			spot: [rail('/alerts'), '.top .mob-bell']
		},
		{
			title: 'Chat',
			text: 'Team is your side only, Everyone is the whole server, and @handle pings someone.',
			href: '/play',
			spot: ['.dock-tabs', '.x-chat']
		},
		{
			title: 'What now?',
			text: rookie
				? 'Your next story step, always here; stuck a while and it opens by itself. Help me asks your side to point the way on your screen, and your mentors can send you gifts.'
				: 'Your next story step, any time: it is in your menu.',
			href: '/play',
			spot: ['.whatnow'],
			whatNow: true
		}
	];
}
