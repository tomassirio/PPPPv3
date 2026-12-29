// What's new (Settings): the player-visible changes, newest first. Add an entry in the PR that ships
// something a player would notice; leave out what only admins or the code see. Settings shows the
// newest and marks it New until opened (seen: its date, in this browser).

export type News = { date: string; lines: string[] };

export const whatsNew: News[] = [
	{
		date: '2026-12-30',
		lines: [
			'Notifications on your phone, with the app closed: Settings, Alerts.',
			'In a fight, open one of your party and send it out from there. The party follows the game’s own cursor.',
			'Cinder and Reef go for it in a fight, and the menu says which song they sing.',
			'Buttons tick under your thumb on an iPhone.',
			'Clearer labels on wild Pokémon, a new Nuzlocke badge, and Wally borrows your party without a fuss.'
		]
	},
	{
		date: '2026-12-29',
		lines: [
			'Both maps are the game’s own Hoenn now, with grunts, trainers and Pokémon walking on it.',
			'Turf: grunts patrol what their side holds, they face off where it is close, and Maxie or Archie comes for what falls tonight.',
			'Nuzlocke: your catch walks where you caught it, a gravestone stands where it fell, a shadow where one got away.'
		]
	},
	{
		date: '2026-12-28',
		lines: [
			'Cinder and Reef are redrawn, and they move: six moods, and they sing along with the menu.',
			'The daily report, the season finale and your tier-ups are a show now: full screen, with Cinder and Reef up front.',
			'Notifications, redone: one slim slab that stays off your game, counts down, and leaves with a swipe.'
		]
	},
	{
		date: '2026-12-27',
		lines: [
			'On a phone, screens and the menu follow your finger.',
			'Nuzlocke: the graves stand on the map of Hoenn.',
			'Scores: a real podium, in Dark and in Light.',
			'Veterans is in the menu for everyone.'
		]
	},
	{
		date: '2026-12-27',
		lines: [
			'Every screen is a place in Hoenn now: zones, your trainer card, Veterans and Settings too.',
			'Sign out sits beside your picture in the sidebar.'
		]
	},
	{
		date: '2026-12-22',
		lines: [
			'Tap a Pokémon in your party for its stats: IVs, nature, ability, friendship and moves.',
			'Settings, redone: your phone shell as it really looks, your keys drawn on the buttons, and a question before you step down a mode.',
			'Window frames dress every page, in the dark theme too.',
			'No photo? You now have a Pokémon as your picture. Pick any on your trainer card.',
			'The daily report, rewritten: your night first, and Cinder and Reef arguing instead of reading numbers.',
			'Cinder and Reef talk out loud everywhere, alerts included. Their voices have their own switch in Settings, under Sound.',
			'Team: where your side needs you, the week\'s top three, and a TV wall to watch teammates play.'
		]
	},
	{
		date: '2026-12-14',
		lines: [
			'Settings: 20 window frames from the game, a light theme, your controller rebindable, alerts you can turn off one kind at a time.',
			'A Spinda avatar with spots nobody else has.',
			'Switched sides? Your card says Traitor now.',
			'Veterans: rewards for PPPPv1 and PPPPv2 players.'
		]
	},
	{
		date: '2026-12-13',
		lines: [
			'USOABDNTT plays by Nuzlocke rules, enforced by the game.',
			'Mentors can send gifts to their Rookies.',
			'Confirmations in the app instead of the browser’s, and fast mode stays on when you come back.'
		]
	},
	{
		date: '2026-12-12',
		lines: [
			'Play modes: Rookie, Experienced and USOABDNTT.',
			'For Rookies: What now?, battle advice and Help me.',
			'Every name in its own shade of red or blue.'
		]
	},
	{
		date: '2026-12-11',
		lines: ['Cable Club across consoles: trades and link battles.', 'Map invasions.', 'Custom trainer sprites.']
	},
	{
		date: '2026-12-10',
		lines: ['Achievements, records and the Hall of Fame.', 'Team watch and the daily spy.', 'Seasons with prizes.']
	}
];

/** An entry's date, short: "22 Dec". */
export const newsDay = (date: string) => new Date(date + 'T12:00:00').toLocaleDateString([], { day: 'numeric', month: 'short' });

const SEEN = 'ppppv3:news-seen';

/** Whether the newest entry is new to this browser. */
export const unseen = (store: Pick<Storage, 'getItem'> | undefined = globalThis.localStorage) =>
	!!whatsNew[0] && store?.getItem(SEEN) !== whatsNew[0].date;

export const markSeen = (store: Pick<Storage, 'setItem'> | undefined = globalThis.localStorage) => {
	try {
		if (whatsNew[0]) store?.setItem(SEEN, whatsNew[0].date);
	} catch {
		// privacy mode: it stays New
	}
};
