import type { Report } from './api.ts';

export type Scenario = {
	id: string;
	group: 'day1' | 'daily' | 'finale';
	label: string;
	detail: string;
	report: Report;
};

const base = (over: Partial<Report> = {}): Report => ({
	tick: '2026-04-12T00:00:00Z',
	side: 'magma',
	war: {
		score: { magma: 14, aqua: 10 },
		flips: [{ zone: 'slateport', name: 'Slateport City', from: 'aqua', to: 'magma' }],
		closest: { id: 'route-110', name: 'Route 110', share: 0.49 },
		weekLeader: 'magma',
		share: { magma: 0.31, aqua: 0.22 },
		prevShare: { magma: 0.27, aqua: 0.24 }
	},
	you: {
		points: 185,
		tipped: ['Slateport City'],
		rank: 3,
		rankDelta: 2,
		title: ''
	},
	crowd: {
		mvp: {
			magma: { pib: 1, name: 'May', side: 'magma', points: 420 },
			aqua: { pib: 2, name: 'Brendan', side: 'aqua', points: 390 }
		},
		firsts: [{ pib: 1, name: 'May', side: 'magma', species: 258, speciesName: 'Mudkip' }],
		newcomers: []
	},
	forecast: {
		tint: { magma: 3, aqua: 1 },
		atRisk: [{ id: 'mauville', name: 'Mauville City', share: 0.52 }],
		needYou: [{ id: 'route-110', name: 'Route 110', share: 0.49 }]
	},
	reward: {
		day: 3,
		item: 3,
		name: 'Ultra Ball',
		qty: 3,
		streak: 3,
		bonus: null,
		claimed: false,
		prize: null
	},
	finale: null,
	pack: null,
	...over
});

export const scenarios: Scenario[] = [
	// Day 1 silhouette teasers (all 5 seasonal prizes)
	{
		id: 'day1-mew',
		group: 'day1',
		label: 'Season 1 · Day 1 (Mew)',
		detail: 'Silhouette + mystery teaser',
		report: base({
			season: {
				n: 1,
				pos: 1,
				day: 1,
				totalDays: 7,
				from: '2026-04-12T00:00:00Z',
				to: '2026-04-19T00:00:00Z',
				prized: true,
				prizeSpecies: 151,
				prizeHint: "Nowhere on the map… until it decides to find you.",
				jackpots: ['Route 110', 'Lilycove City']
			}
		})
	},
	{
		id: 'day1-celebi',
		group: 'day1',
		label: 'Season 2 · Day 1 (Celebi)',
		detail: 'Silhouette + mystery teaser',
		report: base({
			side: 'aqua',
			season: {
				n: 2,
				pos: 2,
				day: 1,
				totalDays: 7,
				from: '2026-04-19T00:00:00Z',
				to: '2026-04-26T00:00:00Z',
				prized: true,
				prizeSpecies: 251,
				prizeHint: 'Hard to catch something that was already here yesterday.'
			}
		})
	},
	{
		id: 'day1-jirachi',
		group: 'day1',
		label: 'Season 3 · Day 1 (Jirachi)',
		detail: 'Silhouette + mystery teaser',
		report: base({
			season: {
				n: 3,
				pos: 3,
				day: 1,
				totalDays: 7,
				from: '2026-04-26T00:00:00Z',
				to: '2026-05-03T00:00:00Z',
				prized: true,
				prizeSpecies: 385,
				prizeHint: 'Sleeps longer than a Snorlax — only wakes when the sky is right.'
			}
		})
	},
	{
		id: 'day1-deoxys',
		group: 'day1',
		label: 'Season 4 · Day 1 (Deoxys)',
		detail: 'Silhouette + mystery teaser',
		report: base({
			side: 'aqua',
			season: {
				n: 4,
				pos: 4,
				day: 1,
				totalDays: 7,
				from: '2026-05-03T00:00:00Z',
				to: '2026-05-10T00:00:00Z',
				prized: true,
				prizeSpecies: 386,
				prizeHint: "Definitely not from around here — and it never keeps the same shape twice."
			}
		})
	},
	{
		id: 'day1-mewtwo',
		group: 'day1',
		label: 'Season 5 · Day 1 (Mewtwo)',
		detail: 'Silhouette + mystery teaser',
		report: base({
			season: {
				n: 5,
				pos: 5,
				day: 1,
				totalDays: 7,
				from: '2026-05-10T00:00:00Z',
				to: '2026-05-17T00:00:00Z',
				prized: true,
				prizeSpecies: 150,
				prizeHint: "Not born in the wild — and it didn't ask to be here."
			}
		})
	},

	// Daily reports (short 4-5 bubbles)
	{
		id: 'daily-magma',
		group: 'daily',
		label: 'Daily · Magma Surge',
		detail: 'Mid-season Day 4, Magma ahead',
		report: base({
			season: {
				n: 1,
				pos: 1,
				day: 4,
				totalDays: 7,
				from: '2026-04-12T00:00:00Z',
				to: '2026-04-19T00:00:00Z',
				prized: true
			}
		})
	},
	{
		id: 'daily-aqua',
		group: 'daily',
		label: 'Daily · Aqua Surge',
		detail: 'New trainer, a week straight',
		report: base({
			side: 'aqua',
			war: {
				score: { magma: 9, aqua: 16 },
				flips: [{ zone: 'lilycove', name: 'Lilycove City', from: 'magma', to: 'aqua' }],
				closest: { id: 'mt-chimney', name: 'Mt. Chimney', share: 0.51 },
				weekLeader: 'aqua',
				share: { magma: 0.2, aqua: 0.36 },
				prevShare: { magma: 0.23, aqua: 0.3 }
			},
			you: { points: 95, tipped: [], rank: 2, rankDelta: -1, title: '' },
			crowd: { mvp: {}, firsts: [], newcomers: [{ pib: 3, name: 'Wally', side: 'aqua' }] },
			reward: { day: 7, item: 3, name: 'Ultra Ball', qty: 3, streak: 7, bonus: { item: 26, name: 'Rare Candy', qty: 1 }, claimed: false, prize: null },
			forecast: {
				tint: { magma: 1, aqua: 4 },
				atRisk: [{ id: 'route-119', name: 'Route 119', share: 0.48 }],
				needYou: [{ id: 'mt-chimney', name: 'Mt. Chimney', share: 0.51 }]
			},
			season: {
				n: 2,
				pos: 2,
				day: 5,
				totalDays: 7,
				from: '2026-04-19T00:00:00Z',
				to: '2026-04-26T00:00:00Z',
				prized: true
			}
		})
	},

	{
		id: 'daily-tie',
		group: 'daily',
		label: 'Daily · Tie',
		detail: 'Nobody ahead, a new title',
		report: base({
			war: { score: { magma: 12, aqua: 12 }, flips: [], closest: { id: 'route-110', name: 'Route 110', share: 0.5 }, weekLeader: '' },
			you: { points: 60.5, tipped: [], rank: 8, rankDelta: 0, title: 'Turf Ace' },
			crowd: { mvp: { magma: { pib: 1, name: 'May', side: 'magma', points: 420 } }, firsts: [], newcomers: [] },
			forecast: { tint: { magma: 2, aqua: 2 }, atRisk: [{ id: 'mauville', name: 'Mauville City', share: 0.52 }], needYou: [] },
			season: { n: 1, pos: 1, day: 6, totalDays: 7, from: '2026-04-12T00:00:00Z', to: '2026-04-19T00:00:00Z', prized: true }
		})
	},

	// Season finales
	{
		id: 'finale-magma-mew',
		group: 'finale',
		label: 'Finale · Magma Wins (Mew)',
		detail: 'Shiny Mew',
		report: base({
			side: 'magma',
			finale: {
				season: {
					n: 1,
					cycle: 1,
					pos: 1,
					from: '2026-04-05T00:00:00Z',
					to: '2026-04-12T00:00:00Z',
					winner: 'magma',
					grand: '',
					share: { magma: 0.62, aqua: 0.38 },
					prized: true
				},
				mvp: {
					magma: { pib: 1, name: 'May', side: 'magma', points: 1420 },
					aqua: { pib: 2, name: 'Brendan', side: 'aqua', points: 1180 }
				},
				prize: { species: 151, name: 'Mew', level: 5 },
				earlier: null
			}
		})
	},
	{
		id: 'finale-aqua-celebi',
		group: 'finale',
		label: 'Finale · Aqua Wins (Celebi)',
		detail: 'Shiny Celebi',
		report: base({
			side: 'aqua',
			finale: {
				season: {
					n: 2,
					cycle: 1,
					pos: 2,
					from: '2026-04-12T00:00:00Z',
					to: '2026-04-19T00:00:00Z',
					winner: 'aqua',
					grand: '',
					share: { magma: 0.41, aqua: 0.59 },
					prized: true
				},
				mvp: {
					magma: { pib: 1, name: 'May', side: 'magma', points: 1120 },
					aqua: { pib: 2, name: 'Brendan', side: 'aqua', points: 1540 }
				},
				prize: { species: 251, name: 'Celebi', level: 5 },
				earlier: [{ species: 151, name: 'Mew', level: 5 }]
			}
		})
	},
	{
		id: 'finale-draw',
		group: 'finale',
		label: 'Finale · Dead Heat Draw',
		detail: 'Master Ball',
		report: base({
			side: 'magma',
			finale: {
				season: {
					n: 3,
					cycle: 1,
					pos: 3,
					from: '2026-04-19T00:00:00Z',
					to: '2026-04-26T00:00:00Z',
					winner: '',
					grand: '',
					share: { magma: 0.5, aqua: 0.5 },
					prized: true
				},
				mvp: {
					magma: { pib: 1, name: 'May', side: 'magma', points: 1290 },
					aqua: { pib: 2, name: 'Brendan', side: 'aqua', points: 1290 }
				},
				prize: { item: 1, name: 'Master Ball' },
				earlier: null
			}
		})
	},
	{
		id: 'finale-grand',
		group: 'finale',
		label: 'Grand Championship (Mewtwo + Packs)',
		detail: 'Pack picker',
		report: base({
			side: 'magma',
			finale: {
				season: {
					n: 5,
					cycle: 1,
					pos: 5,
					from: '2026-05-03T00:00:00Z',
					to: '2026-05-10T00:00:00Z',
					winner: 'magma',
					share: { magma: 0.58, aqua: 0.42 },
					prized: true,
					grand: 'magma'
				},
				mvp: {
					magma: { pib: 1, name: 'May', side: 'magma', points: 1850 },
					aqua: { pib: 2, name: 'Brendan', side: 'aqua', points: 1620 }
				},
				prize: { species: 150, name: 'Mewtwo', level: 5 },
				earlier: null
			},
			pack: {
				season: 5,
				packs: [
					{ id: 'birds', name: 'Gen 1 birds', mons: [{ species: 144, name: 'Articuno' }, { species: 145, name: 'Zapdos' }, { species: 146, name: 'Moltres' }] },
					{ id: 'towers', name: 'Lugia + Ho-Oh', mons: [{ species: 249, name: 'Lugia' }, { species: 250, name: 'Ho-Oh' }] },
					{ id: 'dogs', name: 'The dogs', mons: [{ species: 243, name: 'Raikou' }, { species: 244, name: 'Entei' }, { species: 245, name: 'Suicune' }] },
					{ id: 'eon', name: 'Latios + Latias', mons: [{ species: 381, name: 'Latios' }, { species: 380, name: 'Latias' }] }
				]
			}
		})
	},
	{
		id: 'finale-shared',
		group: 'finale',
		label: 'Grand Championship · Shared',
		detail: 'Both sides share the crown',
		report: base({
			side: 'aqua',
			finale: {
				season: {
					n: 5,
					cycle: 1,
					pos: 5,
					from: '2026-05-03T00:00:00Z',
					to: '2026-05-10T00:00:00Z',
					winner: 'aqua',
					share: { magma: 0.46, aqua: 0.54 },
					prized: true,
					grand: 'both'
				},
				mvp: {
					magma: { pib: 1, name: 'May', side: 'magma', points: 1610 },
					aqua: { pib: 2, name: 'Brendan', side: 'aqua', points: 1700 }
				},
				prize: { species: 150, name: 'Mewtwo', level: 5 },
				earlier: null
			}
		})
	}
];
