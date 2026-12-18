// Story-beat host reactions when a Pib clears an evil-team milestone from guide/steps.yaml:
// Ruby (Aqua) and Sapphire (Magma) celebrate sabotaging the rival team; Emerald wildcards get
// rival cheers on the other team's ops and comedy "friendly fire" spin when busting their own.
import type { Game, Side } from './api.ts';
import type { Mood } from './report.ts';

export type StoryBeat = { title: string; line: string; chip: string; mood: Mood };

type Foe = Side | 'both';

/** Which team is the antagonist of this step in game, or null for non-team milestones. */
function stepFoe(step: string, game: Game): Foe | null {
	const rs: Side = game === 'ruby' ? 'magma' : 'aqua';
	switch (step) {
		case 'deliver-goods':
			return game === 'emerald' ? 'aqua' : rs;
		case 'meteor-falls':
			return game === 'emerald' ? 'magma' : rs;
		case 'mt-chimney':
			return game === 'emerald' ? 'magma' : rs;
		case 'weather-institute':
			return game === 'emerald' ? 'aqua' : rs;
		case 'mt-pyre':
			return game === 'emerald' ? 'both' : rs;
		case 'magma-hideout':
			return game === 'emerald' ? 'magma' : null;
		case 'slateport-harbor':
			return game === 'emerald' ? 'aqua' : rs;
		case 'villain-hideout':
			return game === 'emerald' ? 'aqua' : rs;
		case 'space-center':
			return game === 'emerald' ? 'magma' : null;
		case 'seafloor-cavern':
			return game === 'emerald' ? 'aqua' : rs;
		default:
			return null;
	}
}

const rivalTitle: Record<Side, Record<string, [string, string]>> = {
	aqua: {
		'deliver-goods': ['Magma bounced from the Oceanic Museum — Archie sends his regards!', 'Sabotaged Magma op for Team Aqua.'],
		'meteor-falls': ['Backed Archie up at Meteor Falls and sent Magma packing!', 'Team Aqua held the line.'],
		'mt-chimney': ['You threw Maxie right off Mt. Chimney! Coolest move in Hoenn.', 'Sabotaged Magma op for Team Aqua.'],
		'weather-institute': ['Cleared Magma out of the Weather Institute — smooth sailing!', 'Forecast: 100% Team Aqua.'],
		'mt-pyre': ['Magma grabbed the Red Orb at Mt. Pyre. Stay on their tail!', 'Archie is already tracking them.'],
		'magma-hideout': ['You raided Magma Hideout solo?! Legend of the seven seas!', 'Wildcard op for Team Aqua.'],
		'slateport-harbor': ['Magma jacked the sub at Slateport — time to crash their cove!', 'Team Aqua on pursuit.'],
		'villain-hideout': ['Wrecked Magma Hideout in Lilycove! The crew is cheering!', 'Sabotaged Magma Hideout for Team Aqua.'],
		'space-center': ['Stopped Maxie cold at the Mossdeep Space Center — gnarly!', 'Wildcard op for Team Aqua.'],
		'seafloor-cavern': ['Beat Maxie at the bottom of Seafloor Cavern! Huge wave!', 'Team Aqua owns the deep.']
	},
	magma: {
		'deliver-goods': ['Sent Aqua packing at the Oceanic Museum — Maxie approves!', 'Sabotaged Aqua op for Team Magma.'],
		'meteor-falls': ['Backed Maxie up at Meteor Falls and scorched Aqua!', 'Team Magma held the ground.'],
		'mt-chimney': ['You blasted Archie off Mt. Chimney! Now THAT is volcanic!', 'Sabotaged Aqua op for Team Magma.'],
		'weather-institute': ['Torched Aqua right out of the Weather Institute!', 'Forecast: sunny with a chance of Magma.'],
		'mt-pyre': ['Aqua swiped the Blue Orb at Mt. Pyre — hunt them down!', 'Maxie wants it back.'],
		'slateport-harbor': ['Aqua stole the sub at Slateport — burn down their hideout!', 'Team Magma on pursuit.'],
		'villain-hideout': ['Raided Aqua Hideout in Lilycove! They never saw the heat coming!', 'Sabotaged Aqua Hideout for Team Magma.'],
		'seafloor-cavern': ['Crushed Archie in Seafloor Cavern! Hoenn is heating up!', 'Team Magma owns the bedrock.']
	}
};

const friendlyFireTitle: Record<Side, Record<string, [string, string]>> = {
	magma: {
		'meteor-falls': ['Uh… live-fire drill at Meteor Falls! Keep those extremists in line, wildcard.', 'Friendly fire in Emerald — turf still counts for Magma.'],
		'mt-chimney': ['Maxie totally meant to lose at Mt. Chimney! Just a volcanic sparring match!', 'Friendly fire in Emerald — Reef is taking notes.'],
		'magma-hideout': ['You raided our OWN Jagged Pass hideout?! Good thing you are our wildcard…', 'Friendly fire — Maxie says "nice form."'],
		'space-center': ['Okay, raiding the Space Center was a bit much — fair play stopping Maxie.', 'Wildcard keeping Team Magma honest.']
	},
	aqua: {
		'deliver-goods': ['Busted our own crew at the Oceanic Museum? Wildcards keep it spicy!', 'Friendly fire in Emerald — turf still counts for Aqua.'],
		'weather-institute': ['Kicked our own grunts out of the Weather Institute — Archie needed a chill pill anyway.', 'Friendly fire in Emerald — Cinder is laughing.'],
		'slateport-harbor': ['Yeah, stealing Captain Stern’s sub was wild even for us. Stay on it, wildcard.', 'Friendly fire — keeping Team Aqua in check.'],
		'villain-hideout': ['You crashed Aqua Hideout?! Look, call it an unannounced security audit.', 'Friendly fire — Archie says "solid hustle."'],
		'seafloor-cavern': ['Had to bonk Archie at Seafloor Cavern — somebody had to keep Hoenn dry enough to surf!', 'Wildcard keeping Team Aqua honest.']
	}
};

/** Host reaction when a Pib finishes an evil-team story step; null for non-team steps. */
export function storyBeat(step: string, game: Game, side: Side): StoryBeat | null {
	const foe = stepFoe(step, game);
	if (!foe) return null;
	if (foe === 'both') {
		return side === 'magma'
			? {
					title: 'Both bosses grabbed Orbs at Mt. Pyre — wildcard, go knock some sense into them!',
					line: 'Emerald story beat · fighting for Team Magma.',
					chip: 'Wildcard',
					mood: 'shocked'
				}
			: {
					title: 'Maxie AND Archie both raided Mt. Pyre — wildcard, time to calm these waters!',
					line: 'Emerald story beat · fighting for Team Aqua.',
					chip: 'Wildcard',
					mood: 'shocked'
				};
	}
	if (foe === side) {
		const hit = friendlyFireTitle[side][step];
		if (!hit) return null;
		return { title: hit[0], line: hit[1], chip: 'Friendly fire', mood: 'smug' };
	}
	const hit = rivalTitle[side][step];
	if (!hit) return null;
	return { title: hit[0], line: hit[1], chip: 'Team ops', mood: 'hyped' };
}
