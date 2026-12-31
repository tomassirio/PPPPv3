// Every call to the brain, by name. No URL is written anywhere else in the frontend (the brain's
// own table is backend/internal/app/routes.go).

export type WhatNow = { t: 'whatnow'; step: string; text: string; stuck: boolean };
export type Mode = 'rookie' | 'experienced' | 'nuzlocke';
/** Battle advice (a Rookie's, /ws/live): mult 0 to 4, -1 for a move without power. */
export type Hit = { move: string; foe: string; type: string; mult: number; label: string; best?: boolean };
export type Foe = { name: string; types: string[] };
/** The foe card (backend guide.FoeCard): the Pokémon a Pib is fighting, wild or a trainer's. */
export type MoveCategory = 'physical' | 'special' | 'status';
export type DexBadge = 'dupe' | 'team-new' | 'new' | 'caught';
export type FoeMove = { name: string; type: string; category?: MoveCategory; power: number; accuracy: number; pp: number; maxPp: number };
export type FoeMon = {
	personality: number;
	dex: number;
	name: string;
	gender?: string;
	level: number;
	tier?: Tier;
	types: string[];
	shiny?: boolean;
	item?: string;
	hp: number;
	maxHp: number;
	status?: string;
	/** HP, Attack, Defense, Speed, Sp. Atk, Sp. Def; ivs in the same order. */
	stats: number[];
	ivs: number[];
	ivTotal: number;
	stars: number;
	nature: { name: string; up?: string; down?: string };
	ability: string;
	hiddenPower: { type: string; power: number };
	moves: FoeMove[];
	/** 0-255; your own only (partyCards). */
	friendship?: number;
	dexBadge?: DexBadge;
};
export type FoeCard = { t: 'foe'; on: boolean; wild?: boolean; /** Wally's tutorial: he fights, you watch. */ wally?: boolean; foes?: FoeMon[]; /** The last critical hit since the choice of action, on a foe or your own: n goes up with each. */ crit?: { personality: number; n: number }; /** The personality of each of your own in the battle. */ out?: number[] };
/** The move-learning companion card (backend guide.LearnCard): live while teaching a move. */
export type LearnMove = {
	id: number;
	name: string;
	type: string;
	category: MoveCategory;
	power: number;
	accuracy: number;
	pp: number;
	maxPp: number;
	stab?: boolean;
	description?: string;
};
export type LearnMon = {
	dex: number;
	species: string;
	nick?: string;
	level: number;
	types: string[];
};
export type LearnCard = {
	t: 'learn';
	on: boolean;
	phase?: 'asking' | 'choosing';
	cursor: number;
	mon?: LearnMon;
	newMove?: LearnMove;
	moves?: LearnMove[];
};
export type Advice = { t: 'battle'; on: boolean; foes?: Foe[]; mons?: { name: string; moves: Hit[] }[]; double?: boolean; catch?: string };
export type Pib = {
	id: number;
	email: string;
	name: string;
	/** What everyone sees: photo, or a Pokémon. */
	picture?: string;
	/** Their Google picture; none: always a Pokémon. */
	photo?: string;
	sprite?: string;
	role: 'pib' | 'admin';
	origin?: 'google' | 'dev' | 'seed';
	defectedAt?: string;
	/** For @mentions and name tags: 2 to 16 letters, digits or _, unique ignoring case. */
	handle: string;
	/** Set while an admin's mute runs. */
	mutedUntil?: string;
	emailAlerts: boolean;
	/** Rookie mode: '' until picked on /mode. */
	mode: Mode | '';
	/** Battle advice for a Rookie; on by default. */
	advice: boolean;
	/** Saw or skipped the first day tour (any device). */
	toured: boolean;
	/** '' (photo, else a Pokémon of their own), 'mon:<dex>' (one they picked) or 'spinda' (the drawn one). */
	avatar: string;
	/** Alert kinds turned off in Settings: never stored nor pushed. */
	alertsOff: string[];
	/** Invited alpha tester: may pass the Coming Soon launch gate without admin rights. */
	earlyAccess?: boolean;
};
export type Status = { version: string; postgres: string; redis: string };
export type AccessRequest = { email: string; name: string; picture?: string; createdAt: string };
export type Game = 'ruby' | 'sapphire' | 'emerald';
export type Side = 'magma' | 'aqua';
export type Run = {
	id: number;
	game: Game;
	side: Side;
	active: boolean;
	startedAt: string;
	tone: number;
	/** A USOABDNTT game over. */
	endedAt?: string;
	endReason?: 'nuzlocke';
	/** Entered the Hall of Fame, in this mode: it sets the rates from then on. */
	clearedAt?: string;
	clearedMode?: Mode;
	/** The grade whose tier-up moment this run has shown (absent: none, F). */
	tierSeen?: string;
	/** GET /run only: no mode picked and nothing played, so startRun may still change the cartridge. */
	repick?: boolean;
};
/** A USOABDNTT Pokémon key: personality and original trainer. */
export type MonKey = { personality: number; otid: number };
/** A region map section and its box on hoenn.ts' grid. */
export type Section = { id: number; name: string; x: number; y: number; w: number; h: number };
/** The area the player is in (/play's Nuzlocke panel); here: its section, wild Pokémon or not (the Nuzlocke page's pin). */
export type AreaStatus = { here?: Section; kind: '' | 'free' | 'encounter' | 'used' | 'shiny' | 'static' | 'dupe' | 'noballs'; species?: string };
/** A fainted USOABDNTT Pokémon. */
export type Grave = { key: MonKey; cause: 'fainted'; nickname: string; species: number; speciesName: string; level: number; area: string; at: string };
/** An area with wild Pokémon (a region map section, its box on hoenn.ts' grid) and its encounter: species 0 not met yet. */
export type AreaRow = Section & {
	species?: number;
	speciesName?: string;
	caught?: boolean;
	/** The caught one's nickname, when known; dead: it fainted. */
	nickname?: string;
	dead?: boolean;
	/** Shinies caught here (the shiny clause: free). */
	shinies?: { species: number; speciesName: string; nickname: string }[];
};
/** GET /api/v1/nuzlocke: the run (endedAt on a game over), the panel, the Graveyard, how far an ended run got, every area, who is alive where. */
export type NuzlockeView = {
	run: Run;
	status: AreaStatus;
	graves: Grave[];
	far?: { badges: number; dexOwned: number; playSeconds: number };
	areas: AreaRow[];
	/** Known after a report since the brain started. */
	alive?: { party: number; pc: number; daycare: number };
};
/** The live "nuzlocke" message: the area status for the Here card, or on false take it down. died: the Graveyard grew; newGame: a new game started the run's Nuzlocke over. */
export type NuzlockePanel = { t: 'nuzlocke'; on: boolean; status: AreaStatus; died?: boolean; newGame?: boolean };
/** One active run's name tone (GET /api/v1/tones, and the live "tone" message when a run starts). */
export type Tone = { pib: number; handle: string; name: string; side: Side; tone: number };
export type SideState = { strength: number; open: boolean };
/** A party Pokémon's status as the game's box shows it. */
export type PartyStatus = 'SLP' | 'PSN' | 'BRN' | 'FRZ' | 'PAR';
export type Progress = {
	trainer: string;
	badges: number;
	dexSeen: number;
	dexOwned: number;
	playSeconds: number;
	/** species is the game's internal index; dex the National Dex number. */
	/** personality: the same Pokémon again when the party is reordered. nick: the name the game shows (the species' own, in capitals, when none was given); ball: the item id it was caught in (1 Master .. 12 Premier). */
	party: { species: number; dex: number; level: number; hp: number; maxHp: number; egg: boolean; shiny?: boolean; nick?: string; ball?: number; status?: PartyStatus; personality?: number }[];
	updatedAt: string;
};
export type Console = {
	pibId: number;
	name: string;
	runId: number;
	game: Game;
	state: 'running' | 'paused' | 'starting';
	viewers: number;
	since: string; // zero time while starting
	crashes: number; // in the last minute
	worker: string; // the worker it runs on (its hostname)
};
export type Snapshot = {
	stamp: number;
	time: string;
	size: number;
	reason?: string;
	tier?: 'recent' | 'hourly' | 'daily' | 'pinned';
};
/** heartgold: not a game to play, the walking Pokémon cut from it. */
export type Cartridge = { id: number; game: Game | 'heartgold'; revision: string; sha1: string; uploadedAt: string };

/** A zone on the turf map. share is always Magma's share (0–1). */
export type Zone = {
	id: string;
	name: string;
	sea: boolean;
	magma: number;
	aqua: number;
	share: number;
	holder: Side | null;
	contested: boolean;
	/** Its weight in this season's map share: its base (1, 2, 3 or 5), or 10 for a ×10 zone. */
	weight: number;
	/** Its weight in any season: 1, 2, 3 or 5. */
	baseWeight: number;
	/** One of this season's ×10 zones. */
	jackpot?: boolean;
	/** The zone if the count ran now (the turf map's ink); only GET /api/v1/turf has it. */
	count?: { magma: number; aqua: number; holder: Side | null };
	/** Counts in a row its holder has held it (0 with none); only GET /api/v1/turf has it. */
	nights?: number;
};
/** A closed season (4d). share: each side's map share (0–1) at its close; winner '' a draw; grand: the
 * cycle's Grand Champion at its last season ('both' on a tie, '' at any other). */
export type Season = {
	n: number;
	cycle: number;
	pos: number;
	from: string;
	to: string;
	share: Record<Side, number>;
	winner: Side | '';
	grand: Side | 'both' | '';
	prized: boolean;
	nextCycle?: boolean;
};
export type Turf = {
	zones: Zone[];
	held: Record<Side, number>;
	/** Map share: the zone weight each side holds ÷ 82 (0–1); the rest is nobody's. */
	share: Record<Side, number>;
	/** The map share if the tick ran now (the war bar's): today's points counted, holders by the tick's rule. */
	live: Record<Side, number>;
	/** Weeks won; with seasons on, seasons won. */
	weeks: { magma: number; aqua: number; draw: number };
	nextTick: string;
	/** The season running (Season 1 before it opens); null with seasons off. */
	season: { n: number; from: string; to: string } | null;
	/** Closed seasons, the latest first. */
	champions: Season[];
};
/** An earning in a zone's Live or the team's activity; zone is '' for a dark Pib in the team's. */
export type Earning = { id: number; zone: string; pib: number; name: string; side: Side; source: string; points: number; at: string };
/** Your week for your side: points added, zone ids you helped tip, points per day from the week's start. */
export type YourWeek = { added: number; tipped: string[]; days: number[] };
export type SourceShare = { source: string; count: number; points: number };
/** Your and your side's points in a zone since the tick, this week, and this season. */
export type Shares = {
	you: number;
	side: number;
	weekYou: number;
	weekSide: number;
	seasonYou: number;
	seasonBreakdown?: SourceShare[];
};
export type ZoneDetail = {
	zone: Zone;
	days: { tick: string; share: number; holder: Side | null }[];
	top: { pib: number; name: string; side: Side; points: number }[];
	feed: Earning[];
};
export type Team = {
	side: Side;
	roster: { pib: number; name: string; picture?: string; game: Game; strength: number; active: boolean; defector: boolean }[];
	strength: Record<Side, number>;
	handicap: Record<Side, number>;
	closed: Record<Side, boolean>;
};
export type Today = { used: number };
/** The turf war's rules as the brain plays them (GET /api/v1/turf/rules); modes: a mode's rate,
 * 'cleared:<mode>' after the game clear in it. example: a trainer beaten in your home zone, now. */
export type Rules = {
	points: { catch: number; trainer: number; badge: number; blackout: number; invasion: number; ghost: number };
	presenceBase: number;
	presenceLevel: number;
	presenceEvery: number;
	/** Presence's base points a day, per zone; nothing else is capped. */
	presenceCap: number;
	/** Emerald: a Team Aqua or Magma trainer's base × this, your own team's (sparring) then the other's. */
	teams: [number, number];
	decay: number;
	contested: [number, number];
	home: Record<Side, number>;
	handicapMin: number;
	handicapMax: number;
	handicap: Record<Side, number>;
	activeDays: number;
	activeWindow: number;
	closedAt: number;
	modes: Record<string, number>;
	tick: string;
	tz: string;
	seasons: boolean;
	seasonTicks: number;
	seasonCycle: number;
	/** The season's total weight: what the map share divides by (×10 zones included). */
	mapWeight: number;
	/** The zones worth more than 1 this season (×10 ones included). */
	weights: { name: string; weight: number }[] | null;
	/** A ×10 zone's weight (10), and how many each new season gets (0: none). */
	jackpot: number;
	jackpots: number;
	example: { side: Side; zone: string; sea: boolean; base: number; home: number; handicap: number; rate: number; points: number };
};
export type Tier = 'S+' | 'M' | 'S' | 'A' | 'B' | 'C' | 'D' | 'E' | 'F';
export type ScoreSort = 'score' | 'week' | 'badges' | 'dex' | 'turf';
/** A scoreboard row. title has the side ("Magma Ace Trainer"); where.zone is empty off the turf. */
export type ScoreRow = {
	rank: number;
	pib: number;
	name: string;
	handle: string;
	picture?: string;
	sprite?: string;
	side: Side;
	/** Played PPPPv1 or PPPPv2: the tag. */
	veteran?: VetTag;
	/** Switched sides (the Defector tag): the Traitor title. */
	traitor?: boolean;
	title: string;
	grade: string;
	score: number;
	points: number;
	/** Points this week. */
	week: number;
	badges: number;
	dex: number;
	turf: number;
	playSeconds: number;
	party: { dex: number; level: number; tier: Tier }[];
	where: { zone?: string; online: boolean; at: string };
};
export type Parts = { story: number; pokedex: number; team: number; keyItems: number; side: number; rarities: number };
export type TrainerCard = ScoreRow & {
	game: Game;
	parts: Parts;
	hallOfFame: boolean;
	badgeFlags: number;
	recent: Award[];
	/** Every record as the Pib holds it, ranked among everyone. */
	records: PibRecord[];
	/** When the card's run reached each grade; one reached before dates were kept is missing. */
	tiers?: Record<string, string>;
};
export type RecordId = 'playtime' | 'owned' | 'catches' | 'shinies' | 'toplevel' | 'tower' | 'trainers' | 'ribbons' | 'badges8' | 'champion' | 'turf' | 'streak';
/** A record (4e): low ones are speed records (seconds on the play clock), lower is better. */
export type RecordKind = { id: RecordId; name: string; low: boolean };
/** A record as one Pib holds it: at null (rank 0) until set; rank among everyone. */
export type PibRecord = RecordKind & { value: number; at: string | null; rank: number };
export type RecordRow = { rank: number; pib: number; name: string; handle: string; picture?: string; side: Side; value: number; at: string };
/** One record's board: the top 50, and your row (me) when it is below them. */
export type RecordBoard = { record: RecordKind; rows: RecordRow[]; me: RecordRow | null };
export type HallWho = { pib: number; name: string; side: Side; points?: number };
/** The Hall of Fame, newest first. A season's prize is '' when it paid none; its podium is the
 * winner's top three turf earners (none in a draw). */
export type Hall = {
	seasons: (Season & { prize: string; podium: HallWho[] })[];
	grands: { season: number; cycle: number; side: Side | 'both'; at: string; picks: (HallWho & { pack: string; at: string })[] }[];
	firsts: { what: string; hint: string; pib: number; name: string; side: Side | ''; at: string }[];
	holders: { id: RecordId; record: string; low: boolean; pib: number; name: string; side: Side; value: number; at: string }[];
};
export type AchievementTier = 'bronze' | 'silver' | 'gold';
/** An achievement as one Pib has it: have toward goal (1 for a yes/no one), at null while locked,
 * pibs how many Pibs unlocked it. */
export type Achievement = {
	id: string;
	name: string;
	hint: string;
	tier: AchievementTier;
	group: 'Journey' | 'Collector' | 'Battler' | 'Turf' | 'Habits';
	goal: number;
	have: number;
	at: string | null;
	pibs: number;
};
/** A Points award; name: an achievement's. */
export type Award = { id: number; source: string; ref: number; points: number; at: string; name?: string };
/** A Pib in the Pokédex; at is null "before records". */
export type DexWho = { pib: number; name: string; side: Side; at: string | null };
/** One species in the Pokédex grid. name is "" until a Pib has seen it; hoenn is 0 outside the Hoenn Dex. */
export type DexEntry = {
	n: number;
	hoenn: number;
	name: string;
	tier: Tier | '';
	points: number;
	seen: Record<Side, number>;
	caught: Record<Side, number>;
	firstSeen: DexWho | null;
	firstCaught: DexWho | null;
	mine: 'caught' | 'seen' | '';
};
export type Dex = { species: DexEntry[]; leaders: { pib: number; name: string; side: Side; firsts: number }[] };
/** Where a species lives wild: "Route 119 · Grass · Lv 12–14 · 12%". */
export type DexSlot = { place: string; method: string; min: number; max: number; rate: number };
/** A species' card. where is null while no Pib has seen it; a game with no slots: evolve, trade or an event. */
export type DexCard = DexEntry & {
	owners: Record<Side, DexWho[]>;
	where: { game: Game; only: boolean; slots: DexSlot[] }[] | null;
};
/** /ws/live "dex_first": a Pib caught a species first on the server (sent to everyone). */
export type DexFirst = { t: 'dex_first'; pib: number; name: string; side: Side; species: number; speciesName: string };
export type Gender = 'brendan' | 'may';
export type SpriteChoice = {
	id: string;
	name: string;
	category: string;
};
/** Another Pib on your map (/ws/live "here"). */
export type Ghost = {
	pib: number;
	handle: string;
	side: Side;
	game: Game;
	gender: Gender;
	sprite?: string;
	x: number;
	y: number;
	free?: boolean;
	cooldownUntil?: string;
	/** The Pokémon walking behind them, and its tile. */
	buddy?: { dex: number; shiny?: boolean; x: number; y: number };
};
/** Who is on your map (you.facing: 1 down, 2 up, 3 left, 4 right; buddy: the Pokémon behind you): map is "" on a map with no key (a link room), where nobody shows. */
export type Here = { t: 'here'; map: string; you: { x: number; y: number; ow: boolean; free: boolean; group: number; num: number; facing?: number; buddy?: number; friendship?: number; shiny?: boolean; game?: Game; sprite?: string }; pibs: Ghost[] };
/** The live socket's first message. Later plans add unread alerts. */
export type Hello = {
	t: 'hello';
	me: { pib: number; handle: string; side: Side | null; game?: Game | null; mutedUntil: string | null };
	limits: { chatMaxLen: number };
};
export type Channel = 'team' | 'all' | 'dm' | 'say';
/** A chat line (/ws/live "line", and history). mentions: the Pibs it pinged (live lines only). */
export type Line = {
	t: 'line';
	id: number;
	ch: Channel;
	from: { pib: number; handle: string; side?: Side };
	to: { pib: number; handle: string } | null;
	text: string;
	mentions: number[];
	at: string;
	/** The server posted it (a gold achievement): from is who it is about, the text says it all. */
	system?: boolean;
};
/** /ws/live "del": a line was deleted. */
export type Del = { t: 'del'; id: number };
/** A Pib as chat lists them: the @ list, DMs, the admin's mute list. */
export type Person = { pib: number; handle: string; name: string; picture?: string; side?: Side; online: boolean; mutedUntil?: string };
export type Conversation = { with: Person; last: Line };
/** A refusal that ends: muted (403) or too fast (429). */
export class WaitError extends Error {
	readonly status: number;
	readonly until: string;
	constructor(message: string, status: number, until: string) {
		super(message);
		this.status = status;
		this.until = until;
	}
}
/** A bell alert: a DM, a mention, a zone your side lost, a reaction to your stain, an achievement
 * (ref "<pib>:<id>"). Also pushed live as {t: 'alert', ...}. */
export type Alert = { id: number; kind: 'dm' | 'mention' | 'flip' | 'stain' | 'achievement' | 'help' | 'mentor' | 'champion' | 'tier'; text: string; ref: string; at: string; read: boolean };
export type Alerts = { alerts: Alert[]; unread: number };
/** The daily report (4c): the latest tick as you read it. A zone's share is Magma's (0–1). */
export type ReportZone = { id: string; name: string; share: number };
export type ReportWho = { pib: number; name: string; side: Side; points?: number };
export type Grant = { item: number; name: string; qty: number };
/** A season's prize: a Pokémon (species, National Dex, at level) or an item (a draw's Master Ball). */
export type Prize = { species?: number; level?: number; item?: number; name: string };
export type PackMon = { species: number; name: string };
/** A Grand Champion pack: Pokémon picked together. */
export type Pack = { id: string; name: string; mons: PackMon[] };
/** A calendar day's reward: its grant, the streak bonus (every 7th tick claimed in a row), and a
 * season's prize paid with it. */
export type Reward = Grant & { day: number; bonus: Grant | null; streak: number; claimed: boolean; prize: Prize | null };
/** The running season at a report's tick, with Day 1's mystery prize hint. */
export type SeasonInfo = {
	n: number;
	pos: number;
	day: number;
	totalDays: number;
	from: string;
	to: string;
	prized: boolean;
	prizeSpecies?: number;
	prizeHint?: string;
	/** The season's ×10 zones, by name. */
	jackpots?: string[];
};
/** The first report after a season closed opens with it: the final shares, the MVPs, your prize. */
export type Finale = { season: Season; mvp: Partial<Record<Side, ReportWho>>; prize: Prize | null; earlier: Prize[] | null };
export type Report = {
	tick: string;
	side: Side;
	war: {
		score: Record<Side, number>;
		flips: { zone: string; name: string; from: Side | ''; to: Side | '' }[];
		closest: ReportZone | null;
		weekLeader: Side | '';
		/** Each side's map share (0–1, by zone weight) after the tick and after the one before: the gauge. */
		share?: Record<Side, number>;
		prevShare?: Record<Side, number>;
	};
	/** null: you earned nothing at the tick. rankDelta: places up since your last claim; title: new since then. */
	you: { points: number; tipped: string[]; rank: number; rankDelta: number; title: string } | null;
	crowd: {
		mvp: Partial<Record<Side, ReportWho>>;
		firsts: (ReportWho & { species: number; speciesName: string })[];
		newcomers: ReportWho[];
	};
	/** tint: zones each side colours in the games (held, not contested). */
	forecast: { tint: Record<Side, number>; atRisk: ReportZone[]; needYou: ReportZone[] };
	reward: Reward;
	season?: SeasonInfo | null;
	finale: Finale | null;
	/** A Grand Champion pack waiting for you to pick it. */
	pack: { season: number; packs: Pack[] } | null;
};
/** /ws/live "gift": a claimed reward landed in your PC, or (full) waits for room there. A Pokémon
 * (a season's prize) has a level and lands in the PC's boxes. */
/** from: the mentor who sent it; none for the daily report's. */
export type GiftNews = { t: 'gift'; item: string; qty: number; level?: number; full?: boolean; from?: string };
/** /ws/live "gifts_waiting": n gifts wait for you to be free on the overworld (no menu, script or PC). */
export type GiftsWaiting = { t: 'gifts_waiting'; n: number };
/** A note on a tile, as you read it. text is one or two lines, split by "\n". */
export type NoteView = {
	id: number;
	x: number;
	y: number;
	scope: 'public' | 'team';
	side: Side;
	handle: string;
	text: string;
	at: string;
	goods: number;
	good: boolean; // you found it good
	mine: boolean;
};
export type Face = 'like' | 'love' | 'haha' | 'wow' | 'sad' | 'angry';
/** A bloodstain on your map: mine_face is your face ('' if none), mine: you blacked out there. */
export type StainView = {
	id: string;
	x: number;
	y: number;
	handle: string;
	at: string;
	replay: boolean;
	reactions: Partial<Record<Face, number>>;
	mine_face: Face | '';
	mine: boolean;
	/** A USOABDNTT party wipe: the fallen (National Dex), over when it ended the run. */
	wipe?: { over?: boolean; fallen: { nickname: string; species: number; level: number }[] };
};
/** A print in the game: a Pib of side passed (x, y) going dir by gait, at (unix ms). Never your own. */
export type Step = { x: number; y: number; side: Side; dir: 'up' | 'down' | 'left' | 'right'; gait: 'walk' | 'run' | 'bike' | 'mach' | 'jump'; pib: number; at: number };
/** What lies on your map (/ws/live "ground"): each layer sends its own part under the same map; a
 * part missing from a message is unchanged. */
/** One map's turf border: which map (group, num) and where its top left tile falls in the map you
 * stand on (mx, my); whose colour; where the drawn part falls (x, y) and its size in tiles; a 1-bit
 * PNG (base64; white where the line is, 16 px a tile). The map you stand on is at 0, 0; its connected
 * maps' near bands come along in their own zone's colour, and an unheld one as a part with no look
 * and no picture (only its place, for re-anchoring as you cross into it). */
export type BorderPart = { group: number; num: number; mx: number; my: number; look: Side | ''; x: number; y: number; w: number; h: number; png?: string };
export type Ground = { map: string; notes?: NoteView[]; stains?: StainView[]; steps?: Step[]; borders?: BorderPart[] | null };
/** The composer's lists (the ROM's are empty until a cartridge is uploaded). */
export type NoteWords = { phrases: string[]; conjunctions: string[]; words: Record<string, string[]>; moveTypes: string[] };
/** A note to leave: indexes into phrases and conjunctions, words by name. */
export type NoteDraft = {
	phrase: number;
	cat: string;
	word: string;
	conj?: number;
	phrase2?: number;
	cat2?: string;
	word2?: string;
	scope: 'public' | 'team';
};
export class ApiError extends Error {
	readonly status: number;
	constructor(message: string, status: number) {
		super(message);
		this.status = status;
	}
}

/** Answers asked for ahead of a move (ahead.ts). The next screen's first call takes its one, once, and only while
 * it is new: any later call goes to the brain. */
const kept = new Map<string, { at: number; answer: Promise<unknown> }>();
const flying = new Set<Promise<unknown>>();
let keeping = false;
/** Every GET that ask makes is kept for the screen about to open. */
export function early(ask: () => void) {
	keeping = true;
	ask();
	keeping = false;
}
/** When everything asked for early is here (or has failed). */
export const landed = () => Promise.allSettled(flying);

async function api<T>(method: string, path: string, body?: unknown, nullOn: number[] = []): Promise<T> {
	if (method !== 'GET') {
		kept.clear(); // what was asked before a change may be wrong after it
		return call(method, path, body, nullOn);
	}
	const had = kept.get(path);
	const fresh = had && Date.now() - had.at < 5000;
	if (!keeping) {
		kept.delete(path);
		return fresh ? (had.answer as Promise<T>) : call(method, path, body, nullOn);
	}
	if (fresh) return undefined as T;
	const answer = call<T>(method, path, body, nullOn);
	kept.set(path, { at: Date.now(), answer });
	flying.add(answer);
	answer.catch(() => {}).finally(() => flying.delete(answer)); // whoever takes it hears of the failure
	return undefined as T;
}

/** Calls the brain; throws the server's {"error"} message on a non-2xx answer, or gives null for
 * the statuses in nullOn. A Blob body is sent as is, anything else as JSON. */
async function call<T>(method: string, path: string, body?: unknown, nullOn: number[] = []): Promise<T> {
	const init: RequestInit = { method };
	if (body instanceof Blob) init.body = body;
	else if (body !== undefined) {
		init.body = JSON.stringify(body);
		init.headers = { 'Content-Type': 'application/json' };
	}
	const r = await fetch(path, init);
	if (nullOn.includes(r.status)) return null as T;
	if (!r.ok) {
		const e = await r.json().catch(() => null);
		if (e?.until) throw new WaitError(e.error, r.status, e.until);
		throw new ApiError(e?.error ?? `HTTP ${r.status}`, r.status);
	}
	return r.status === 204 ? (undefined as T) : r.json();
}

// Signing in: the browser goes to these itself (redirects and the cookie).
export const googleSignIn = '/api/v1/auth/google';
export const devSignIn = '/api/v1/auth/dev'; // GET ?email=&admin=true; 404 unless PPPP_DEV_LOGIN

export const status = () => api<Status>('GET', '/api/v1/status');
/** The launch gate: while closed, only admins get past the Coming soon page. launch_at: when it opens by itself. */
export type Gate = { closed: boolean; launch_at: string | null };
export const gate = () => api<Gate>('GET', '/api/v1/gate');
export type PulseZone = { id: string; name: string; holder?: Side; contested?: boolean };
/** The war in brief for the signed-out stage; zeroed while the launch gate is closed. */
export type Pulse = { magma: number; aqua: number; zones?: PulseZone[]; players?: Partial<Record<Side, PulsePlayer[]>> };
/** A Pib as strangers see them, on their tile of a zone. */
export type PulsePlayer = { handle: string; game: Game; sprite: string; zone: string; x: number; y: number; party?: number[] };
export const pulse = () => api<Pulse>('GET', '/api/v1/pulse');
export const SCENE_MARGIN = 16;
/** A zone's whole map as a PNG in a side's look, SCENE_MARGIN tiles of border round it; open to all. */
export const publicScene = (id: string, look: Side | '' = '') =>
	`/api/v1/public/scenes/${encodeURIComponent(id)}${look ? `?look=${look}` : ''}`;
/** A character's sheet (see spriteSheet), open to all. */
export const publicSheet = (p: PulsePlayer) => `/api/v1/public/sprites/${p.game}/${encodeURIComponent(p.sprite)}.png`;
export const publicMon = (dex: number) => `/api/v1/public/mons/${dex}.png`;
export const signInOptions = () => api<{ google: boolean; dev: boolean }>('GET', '/api/v1/auth/options');
export const signOut = () => api<void>('POST', '/api/v1/auth/logout');
/** The signed-in Pib, or null. */
export const me = () => api<Pib | null>('GET', '/api/v1/me', undefined, [401]);

export const sides = () => api<Record<Side, SideState>>('GET', '/api/v1/sides');
export const games = () => api<Game[]>('GET', '/api/v1/games');
/** The Pib's run, or null before they pick a side. */
export const run = () => api<Run | null>('GET', '/api/v1/run', undefined, [401, 404]);
/** The Pib's game as last read, or null before the first read. */
/** Your own party's stat cards, read from the running game (eggs left out). */
export const partyCards = () => api<FoeMon[]>('GET', '/api/v1/party');
/** Sends one of your party out in the battle on your screen; 409 when the game would not let you pick now. */
export const sendOut = (personality: number) => api<void>('POST', '/api/v1/battle/switch', { personality });
export const progress = () => api<Progress | null>('GET', '/api/v1/progress', undefined, [401, 404]);
/** The tier-up moment up to grade was shown (only raises): the run after. */
export const seenTier = (grade: string) => api<Run>('POST', '/api/v1/run/tier-seen', { grade });
export const startRun = (side: Side | undefined, game: Game) => api<Run>('POST', '/api/v1/run', { side: side ?? '', game });
/** The run that ended (a USOABDNTT game over), while there is no other; null otherwise. */
export const endedRun = () => api<Run | null>('GET', '/api/v1/run/ended', undefined, [404]);
/** After a game over: a new run, same game and side, a fresh save. */
export const startOver = () => api<Run>('POST', '/api/v1/run/again');
export const nuzlocke = () => api<NuzlockeView | null>('GET', '/api/v1/nuzlocke', undefined, [404]);
export const graveyard = (pib: number) => api<Grave[]>('GET', `/api/v1/trainers/${pib}/graveyard`);

export const tones = () => api<Tone[]>('GET', '/api/v1/tones');

export const turf = () => api<Turf>('GET', '/api/v1/turf');
/** Your points in a zone since the tick, and your side's there. */
export const zoneToday = (id: string) => api<Shares>('GET', `/api/v1/turf/zones/${encodeURIComponent(id)}/today`);
/** 50 Live lines of a zone before earning id before, newest first. */
export const zoneFeed = (id: string, before: number) => api<Earning[]>('GET', `/api/v1/turf/zones/${encodeURIComponent(id)}/feed?before=${before}`);
/** Your side's earnings, 50 before earning id before (0: the newest), newest first. */
export const teamFeed = (before = 0) => api<Earning[]>('GET', `/api/v1/team/feed?before=${before}`);
export const yourWeek = () => api<YourWeek>('GET', '/api/v1/turf/week');
export const zone = (id: string) => api<ZoneDetail>('GET', `/api/v1/turf/zones/${encodeURIComponent(id)}`);
export const team = () => api<Team>('GET', '/api/v1/team');
export const scoreboard = (side: Side | '' = '', sort: ScoreSort = 'score') =>
	api<ScoreRow[]>('GET', `/api/v1/scoreboard?side=${side}&sort=${sort}`);
/** A Pib's trainer card; 404 before their first report. */
export const trainer = (pib: number) => api<TrainerCard>('GET', `/api/v1/trainers/${pib}`);
/** Every achievement as that Pib has it. */
export const achievements = (pib: number) => api<Achievement[]>('GET', `/api/v1/achievements?pib=${pib}`);
/** A record's board, everyone's or one side's. */
export const recordBoard = (id: RecordId, side: Side | '' = '') => api<RecordBoard>('GET', `/api/v1/records/board?id=${id}&side=${side}`);
/** The Hall of Fame. */
export const hall = () => api<Hall>('GET', '/api/v1/hall');
/** 20 of a trainer's Recent points before award id before, newest first. */
export const trainerPoints = (pib: number, before: number) => api<Award[]>('GET', `/api/v1/trainers/${pib}/points?before=${before}`);
/** The Pibs' Pokédex: every species, National order. */
export const dex = () => api<Dex>('GET', '/api/v1/dex');
/** One species' card by National Dex number. */
export const dexCard = (n: number) => api<DexCard>('GET', `/api/v1/dex/${n}`);
/** A species' front sprite (64x64 PNG), drawn from a cartridge by the brain. */
export const dexSprite = (n: number, shiny = false) => (shiny ? `/api/v1/dex/sprite/${n}.png?shiny=1` : `/api/v1/dex/sprite/${n}.png`);
/** The sprite, or its silhouette while no Pib has seen the species (the note composer's grid). */
export const dexShadow = (n: number) => `/api/v1/dex/shadow/${n}.png`;
/** Front sprite for seasonal prize, Grand Champion pack, and cartridge cover legendaries. */
export const reportSprite = (n: number) => `/api/v1/report/sprite/${n}.png`;
/** Gym badge n (1 Stone .. 8 Rain), 16x16, drawn from a cartridge: Badge.svelte shows it. */
// ?v: bump when the art changes, browsers keep a badge a day.
export const badgeArt = (n: number) => `/api/v1/badge/${n}.png?v=2`;
/** One of Mt. Pyre's gravestones, off a cartridge. */
export const gravestone = '/api/v1/turf/stone.png';
/** A species' party menu icon: two frames of 32x32 side by side. */
export const dexIcon = (n: number) => `/api/v1/dex/icon/${n}.png`;
/** The region map (PNG, 8px a map section of hoenn.ts' grid), drawn from a cartridge by the brain; 404 before one is uploaded. */
export const regionMap = '/api/v1/turf/region.png';
/** A screen of the zone as the games draw it (PNG, 240x160), tinted when a side holds it; 404 likewise. */
export const zoneScene = (id: string, look: Side | null) => `/api/v1/turf/scenes/${encodeURIComponent(id)}${look ? `?look=${look}` : ''}`;
/** Base points the Pib earned since the last daily tick. */
export const today = () => api<Today>('GET', '/api/v1/turf/today');
export const rules = () => api<Rules>('GET', '/api/v1/turf/rules');
/** The latest tick's report, or null before the first tick (or a run). preview (dev tools only):
 * "?day=7&streak=7", the reward as if it were that calendar day. */
export const report = (preview = '') => api<Report | null>('GET', `/api/v1/report${preview}`, undefined, [404]);
/** Claims the report's reward into your PC's queue; 409 once claimed. */
export const claimReward = (preview = '') => api<Reward>('POST', `/api/v1/report/claim${preview}`);
/** Picks your Grand Champion pack (4d): its Pokémon into your PC's queue. 409 once picked. */
export const pickPack = (pack: string) => api<Pack>('POST', '/api/v1/report/pack', { pack });
/** Admin: forgets your claim of the latest tick, so the report plays again. */
export const resetReport = () => api<void>('DELETE', '/api/v1/admin/report');
/** Admin: advances one daily tick immediately. */
export const advanceTick = () => api<{ tick: string }>('POST', '/api/v1/admin/tick');
/** Admin: resets ticks, seasons, and claims back to Season 1 Day 1. */
export const resetSeason = () => api<{ tick: string }>('POST', '/api/v1/admin/season/reset');
/** 50 lines of a channel before line id before (0: the newest), newest first; with: the other Pib of a DM. */
export const chatHistory = (ch: 'log' | 'team' | 'all' | 'dm', before = 0, withPib = 0) =>
	api<Line[]>('GET', `/api/v1/chat?ch=${ch}&before=${before}${ch === 'dm' ? `&with=${withPib}` : ''}`);
export const chatDMs = () => api<Conversation[]>('GET', '/api/v1/chat/dms');
/** Sends a line; to is a DM's receiver by handle. Throws WaitError when muted or too fast. */
export const postLine = (ch: Channel, to: string, text: string) => api<Line>('POST', '/api/v1/chat', { ch, to, text });
export const deleteLine = (id: number) => api<void>('DELETE', `/api/v1/chat/${id}`);
export const people = () => api<Person[]>('GET', '/api/v1/people');
/** 400 malformed, 409 taken. */
export const setHandle = (handle: string) => api<Pib>('PUT', '/api/v1/me/handle', { handle });
export const setSprite = (sprite: string) => api<Pib>('PUT', '/api/v1/me/sprite', { sprite });
export const setMode = (mode: Mode) => api<Pib>('PUT', '/api/v1/me/mode', { mode });
export const setAdvice = (on: boolean) => api<Pib>('PUT', '/api/v1/me/advice', { on });
/** The first day tour seen or skipped. */
export const toured = () => api<Pib>('PUT', '/api/v1/me/tour');
export const mutePib = (pib: number, length: '10m' | '1h' | '24h' | '0') => api<Pib>('POST', `/api/v1/admin/pibs/${pib}/mute`, { for: length });
/** One event in the admin's activity timeline for a Pib. */
export type HistoryCategory = 'milestones' | 'admin' | 'delivery' | 'link' | 'social' | 'heartbeat' | 'other';
export type HistoryEvent = {
	id: string;
	topic: string;
	category?: HistoryCategory;
	kind: string;
	at: string;
	pib?: number;
	run?: number;
	summary: string;
	data?: unknown;
};
export type HistoryFilter = {
	category?: '' | 'milestones' | 'admin' | 'delivery' | 'link' | 'social';
	topic?: string;
	kind?: string;
	heartbeats?: boolean;
	from?: string;
	to?: string;
	page?: number;
	pageSize?: number;
};
export type HistoryPage = {
	events: HistoryEvent[];
	topics: string[];
	total: number;
	page: number;
	pageSize: number;
	totalPages: number;
};
const query = (q: Record<string, string | number | boolean | undefined>) => {
	const entries: [string, string][] = [];
	for (const [k, v] of Object.entries(q)) {
		if (v === undefined || v === '') continue;
		if (typeof v === 'boolean') {
			entries.push([k, v ? '1' : '0']);
		} else {
			entries.push([k, String(v)]);
		}
	}
	const p = new URLSearchParams(entries);
	return p.size ? `?${p}` : '';
};
/** A Pib's events across topics, newest first, filtered & paginated. */
export const pibEvents = (pib: number, f: HistoryFilter = {}) =>
	api<HistoryPage>('GET', `/api/v1/admin/pibs/${pib}/events${query(f)}`);
/** A Pib's rows in every projection table as a replay up to at (ISO; now when missing), or up to event id, rebuilds them. */
export const pibState = (pib: number, at?: string, id?: string) =>
	api<{ at: string; tables: Record<string, Record<string, unknown>[]> }>('GET', `/api/v1/admin/pibs/${pib}/state${query({ at, id })}`);
export const accessRequests = () => api<AccessRequest[]>('GET', '/api/v1/admin/access-requests');
export const decideAccess = (email: string, verdict: 'approve' | 'deny') =>
	api<void>('POST', `/api/v1/admin/access-requests/${encodeURIComponent(email)}/${verdict}`);
export const cartridges = () => api<Cartridge[]>('GET', '/api/v1/admin/cartridges');
export const uploadCartridge = (rom: File) => api<Cartridge>('POST', '/api/v1/admin/cartridges', rom);
export const consoles = () => api<Console[]>('GET', '/api/v1/admin/consoles');
export const restartConsole = (pib: number) => api<void>('POST', `/api/v1/admin/consoles/${pib}/restart`);
/** Power-cycles the signed-in user's own Game Boy (keeps the .sav battery save intact). */
export const resetConsole = () => api<void>('POST', '/api/v1/console/reset');
/** States of the Pib's current run, newest first (the newest is what boots). */
export const snapshots = (pib: number) => api<Snapshot[]>('GET', `/api/v1/admin/consoles/${pib}/snapshots`);
/** Ends the Pib's console and boots it next from this state. */
export const restoreSnapshot = (pib: number, stamp: number) =>
	api<void>('POST', `/api/v1/admin/consoles/${pib}/snapshots/${stamp}/restore`);

/** A state now (the resume point); 404 not running. */
export const saveConsole = (pib: number) => api<void>('POST', `/api/v1/admin/consoles/${pib}/save`);
/** Parks the Game Boy (a state first): the player is dropped and plays again from there. */
export const closeConsole = (pib: number) => api<void>('POST', `/api/v1/admin/consoles/${pib}/close`);
/** The current run's .sav as a download (a link: the browser saves it). */
export const savUrl = (pib: number) => `/api/v1/admin/consoles/${pib}/save.sav`;
/** A linked worker: load is the 1-minute load average (-1 off Linux). */
export type WorkerInfo = { name: string; cores: number; load: number; consoles: number };
export const workers = () => api<WorkerInfo[]>('GET', '/api/v1/admin/workers');
/** A side's balance: open is the side guard (15 % stronger closes it to new Pibs). */
export type SideBalance = { pibs: number; online: number; playing: number; strength: number; open: boolean; handicap: number; share: number; held: number };
export const balance = () => api<Record<Side, SideBalance>>('GET', '/api/v1/admin/balance');
export type GiftItem = { item: number; name: string };
export const giftItems = () => api<GiftItem[]>('GET', '/api/v1/admin/gifts');
/** A Mystery Gift to one Pib or every Pib with a run: an item (qty) or a Pokémon (species, level). */
export type MysteryGift = ({ pib: number } | { all: true }) & ({ item: number; qty: number } | { species: number; level: number });
export const sendMystery = (g: MysteryGift) => api<{ sent: number }>('POST', '/api/v1/admin/gifts', g);
export const clearSystemLines = () => api<{ cleared: number }>('DELETE', '/api/v1/admin/chat/system');
export type AdminOrigin = 'google' | 'dev' | 'seed';
export type AdminPlayer = {
	pib: number;
	handle: string;
	name: string;
	email: string;
	role: 'pib' | 'admin';
	origin: AdminOrigin;
	earlyAccess?: boolean;
	side?: Side;
	game?: Game;
	mode?: Mode;
	online: boolean;
	mutedUntil?: string;
	lastSeenAt?: string;
	score: number;
	grade?: string;
	points: number;
	turf: number;
	badges: number;
};
export type AdminPlayerCounts = { all: number; online: number; muted: number; real: number; bots: number; dev: number };
export type AdminPlayersPage = {
	items: AdminPlayer[];
	total: number;
	page: number;
	pageSize: number;
	totalPages: number;
	counts: AdminPlayerCounts;
};
export type AdminPlayersQuery = {
	q?: string;
	origin?: '' | AdminOrigin;
	filter?: '' | 'online' | 'magma' | 'aqua' | 'muted' | 'alpha';
	sort?: 'default' | 'score' | 'points' | 'turf' | 'handle' | 'lastSeen';
	dir?: 'asc' | 'desc';
	page?: number;
	pageSize?: number;
};
export const adminMeta = () => api<{ devTools: boolean }>('GET', '/api/v1/admin/meta');
export const adminPibs = (f: AdminPlayersQuery = {}) => api<AdminPlayersPage>('GET', `/api/v1/admin/pibs${query(f)}`);
export const adminPib = (pib: number) => api<Pib>('GET', `/api/v1/admin/pibs/${pib}`);
/** Pre-creates a Pib by email and optionally grants alpha access past the Coming Soon gate. */
export const invitePib = (email: string, earlyAccess = true) => api<Pib>('POST', '/api/v1/admin/pibs/invite', { email, earlyAccess });
/** Grants or revokes alpha access past the Coming Soon launch gate. */
export const setEarlyAccess = (pib: number, on: boolean) => api<Pib>('POST', `/api/v1/admin/pibs/${pib}/early-access`, { on });
/** 409 into USOABDNTT: only a new run may be one. */
export const setPibMode = (pib: number, mode: Mode) => api<Pib>('POST', `/api/v1/admin/pibs/${pib}/mode`, { mode });

/** Deletes the Pib's progress: they pick a cartridge again. 404 without a run. */
export const startPibOver = (pib: number) => api<void>('POST', `/api/v1/admin/pibs/${pib}/start-over`);

/** The bell: newest first, older than before (an alert id) when given, with the unread count. */
export const alerts = (before?: number) => api<Alerts>('GET', `/api/v1/alerts${before ? `?before=${before}` : ''}`);
/** Marks every alert up to upTo read. */
export const readAlerts = (upTo: number) => api<void>('POST', '/api/v1/alerts/read', { upTo });
/** Turns the email digest of unread alerts on or off. */
export const setEmailAlerts = (on: boolean) => api<void>('PUT', '/api/v1/me/email-alerts', { on });
/** Push notifications: the site's key, and this browser's subscription kept or forgotten. */
export const pushKey = () => api<{ key: string }>('GET', '/api/v1/push');
export const addPush = (sub: PushSubscriptionJSON) => api<void>('POST', '/api/v1/push', sub);
export const dropPush = (endpoint: string) => api<void>('DELETE', '/api/v1/push', { endpoint });
/** The alert kinds to turn off; the rest on. */
export const setAlertsOff = (off: string[]) => api<Pib>('PUT', '/api/v1/me/alerts', { off });
/** Any species' sprite, seen or not: a player's picture. */
export const avatarURL = (n: number) => `/api/v1/avatars/${n}.png`;
export const setAvatar = (avatar: Pib['avatar']) => api<Pib>('PUT', '/api/v1/me/avatar', { avatar });
/** Window frame n (1–20), cut from a cartridge: a 24x24 PNG for a border-image. */
export const frameURL = (n: number) => `/api/v1/frames/${n}?v=2`;

/** 1×-speed WAV of a song (music, effect or fanfare) rendered from the server's cartridge for 4× fast-forward mode. */
export const musicURL = (game: Game, song: number) => `/api/v1/music/${encodeURIComponent(game)}/${song}?v=5`;
/** A cry off a cartridge; without cry, the legendary's on its box. */
export const cryURL = (game: Game, cry?: number) => `/api/v1/cries/${encodeURIComponent(game)}${cry === undefined ? '' : `/${cry}`}?v=1`;
/** A Pokémon's cry, by its number. */
export const monCryURL = (game: Game, dex: number) => `/api/v1/cries/${encodeURIComponent(game)}/mon/${dex}`;
/** A Pokémon walking: 64x64 frames, two steps each up, down, left, right; shiny below. */
export const followerURL = (dex: number) => `/api/v1/followers/${dex}.png`;
/** The games' emotes, 16x16 each in a row: ?, !, a heart. */
export const emotesURL = '/api/v1/emotes.png';
export const musicScoreURL = (game: Game, song: number) => `/api/v1/music/${encodeURIComponent(game)}/${song}/score?v=3`;
/** The Konami code's gift into the PC: once ever (409 after, 404 without a run). */
export const konami = () => api<{ item: number; name: string; qty: number }>('POST', '/api/v1/konami');

/** The Pib's own console: binary [kind][payload] out ('V' video, 'A' audio), {"b","d"} in. utc: minutes east of UTC, so
 * the game's clock opens at your time. */
export const playSocket = () => new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws/play?utc=${-new Date().getTimezoneOffset()}`);
/** The site-wide live socket: out only, text {"t": ...} (hello, here, line, del, alert, ground, title, dex_first). */
export const liveSocket = () => new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws/live`);
export const noteWords = () => api<NoteWords>('GET', '/api/v1/notes/words');
/** An item word's bag icon, 24x24 (Emerald's; 404 when the lists come from Ruby or Sapphire). */
export const noteItemIcon = (name: string) => `/api/v1/notes/item/${encodeURIComponent(name)}.png`;
/** Leaves a note where the brain last saw you stand free: 409 "stand somewhere first" or a taken tile. */
export const leaveNote = (d: NoteDraft) => api<NoteView>('POST', '/api/v1/notes', d);
export const goodNote = (id: number) => api<void>('POST', `/api/v1/notes/${id}/good`);
export const removeNote = (id: number) => api<void>('DELETE', `/api/v1/notes/${id}`);
/** A game's character sprite sheet: 9 frames of 16x32 in a row, cut from the cartridge by the brain. */
export const spriteSheet = (game: Game, id: string) => `/api/v1/sprites/${game}/${encodeURIComponent(id)}.png`;
export const spriteChoices = (game: Game) => api<SpriteChoice[]>('GET', `/api/v1/sprites/${game}/choices`);

export const react = (stain: string, face: Face) => api<void>('PUT', `/api/v1/stains/${encodeURIComponent(stain)}/reaction`, { face });
export const unreact = (stain: string) => api<void>('DELETE', `/api/v1/stains/${encodeURIComponent(stain)}/reaction`);
export const removeStain = (stain: string) => api<void>('DELETE', `/api/v1/stains/${encodeURIComponent(stain)}`);
/** A stain's replay GIF; n makes a new URL so it plays again from the start. */
export const replayGif = (stain: string, n = 0) => `/api/v1/stains/${encodeURIComponent(stain)}/replay.gif?n=${n}`;
/** The other side's zones seen in the footprints window: zone id → when. */
export const footprints = () => api<Record<string, string>>('GET', '/api/v1/footprints');
/** Hides you from footprints for an hour; once a day (a 429 says when again). */

/** A screen on /watch: a teammate, or today's spy target (spy). Online: their player has it open. */
export type WatchTile = { pib: number; handle: string; side: Side; game: Game; online: boolean; lastSeen: string | null; spy: boolean; help: string | null };
/** A watched Pib's side panel: party, the zone they stand in, and since the latest tick. */
export type Intel = {
	progress: Progress | null;
	/** bit n-1 = badge n */
	badgeFlags: number;
	score: { score: number; rank: number; title: string } | null;
	/** holder: who holds the zone in the war (null: nobody). */
	zone: { id: string; name: string; holder: Side | null; contested: boolean } | null;
	today: { catches: number[]; badges: number[]; tipped: string[] };
};
/** Your teammates (you left out), then your side's spy target of the day. */
export const watchWall = () => api<WatchTile[]>('GET', '/api/v1/watch');
/** 403 for a Pib you may not watch. */
export const watchIntel = (pib: number) => api<Intel>('GET', `/api/v1/watch/${pib}/intel`);
/** The last frame kept when their player left (404 before one); n makes a new URL after a new one. */
export const watchLast = (pib: number, n = 0) => `/api/v1/watch/${pib}/last.png?n=${n}`;
/** A read-only stream: binary 'V' frames as /ws/play sends them, nothing else. Closes 4404 when
 * nobody plays that console, 4403 when the tick picks another spy target. */
export const watchSocket = (pib: number) => new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws/watch/${pib}`);

/** A Rookie's open request for help (Help me): it ends at until, or when they tap Done. */
export type HelpRequest = { pib: number; handle: string; side: Side; zone: string; until: string };
/** A mark on a Rookie's screen: points 0–1 across and down; a tap has one, a line 2 to 64. */
export type Mark = { kind: 'tap' | 'line'; points: [number, number][] };
/** A mark as it is shown: who made it, and a key unique in the tab. */
export type ShownMark = Mark & { key: number; at?: number; from: { pib: number; handle: string; side: Side } };
/** Your open request, or null. */
export const myHelp = () => api<HelpRequest | null>('GET', '/api/v1/help');
/** 403 not a Rookie; 409 no run, or a WaitError with when you may ask again. */
export const askHelp = () => api<HelpRequest>('POST', '/api/v1/help');
export const doneHelp = () => api<void>('DELETE', '/api/v1/help');
/** A tap or line on pib's screen while they ask: 403, 404 (not asking), 429. */
export const sendMark = (pib: number, m: Mark) => api<void>('POST', `/api/v1/help/${pib}/marks`, m);

/** A gift of the mentors' list: once, at most once per pupil; used, sent to your pupil already. */
export type MentorGift = { id: string; name: string; qty: number; why: string; once?: boolean; used: boolean };
/** A gift you sent: waiting for your pupil to play, their PC was full, or in their PC. */
export type SentGift = { id: number; what: string; to: string; at: string; state: 'waiting' | 'full' | 'delivered' };
export type Mentee = { pib: number; name: string; handle: string };
/** The Mentor panel (can '' : you can mentor) or a Rookie's mentors. rookies: each Rookie of your side
 * by pib, '' if you may be their mentor, 'full' with 2 mentors, 'switched' until switchAt. */
export type MentorView = {
	can: string;
	pupil: Mentee | null;
	switchAt: string | null;
	sent: number;
	perWeek: number;
	gifts: MentorGift[];
	week: SentGift[];
	bonus: number;
	mentors: Mentee[];
	rookies: Record<number, '' | 'full' | 'switched'>;
};
export const mentor = () => api<MentorView>('GET', '/api/v1/mentor');

/** Veterans: a Pokémon of an old save. state: '' to take, 'waiting' on its way into your PC,
 * 'full' your PC had no room, 'hoenn' brought over. ivs, evs: HP, Atk, Def, Spe, SpA, SpD. */
export type VetMon = {
	id: number;
	egg?: boolean;
	dex: number;
	species: string;
	name?: string;
	level?: number;
	shiny?: boolean;
	gender?: 'm' | 'f';
	nature?: string;
	item?: string;
	moves?: string[];
	ot?: string;
	ivs: number[];
	evs: number[];
	ribbon?: string;
	state?: '' | 'waiting' | 'full' | 'hoenn';
};
/** The veterans' tag: PPPPv1, PPPPv2 with the title and grade of the v2 Trainer Score (when imported). */
export type VetTag = { v1?: boolean; v2?: boolean; title?: string; grade?: string };
/** What opens a reward: Beat the Elite Four, 21 in a row at the Battle Tower, the Hoenn Pokédex. */
export type VetNeed = 'hall_of_fame' | 'tower21' | 'hoenn_dex';
export type VetLock = { open: boolean; at?: string; need: VetNeed; how: string };
/** Your run's way toward them, from its latest report. tower: best streak; hoenn: caught of 200. */
export type VetProgress = { badges: number; hallOfFame: boolean; tower: number; hoenn: number };
/** A collection: v1's Red (everyone's) or your v2 save. dexAt: when its Pokédex reached your game. */
export type VetSource = {
	id: number;
	source: 'v1' | 'v2';
	game: 'red' | 'gold' | 'silver' | 'crystal';
	trainer: string;
	/** bit n-1 = badge n (Gold/Silver/Crystal: Johto's 8, then Kanto's); null: not read. */
	badges: number | null;
	/** Play time; null: not read. */
	minutes: number | null;
	mons: VetLock;
	dex: VetLock;
	seen: number;
	caught: number;
	dexAt: string | null;
	party: VetMon[];
	boxes: VetMon[][];
};
export type VeteransView = { v1: boolean; v2: boolean; progress: VetProgress | null; sources: VetSource[] };
export const veterans = () => api<VeteransView>('GET', '/api/v1/veterans');
export const withdrawVet = (mon: number) => api<VeteransView>('POST', '/api/v1/veterans/withdraw', { mon });
export const pickPupil = (pib: number) => api<MentorView>('POST', '/api/v1/mentor/pupil', { pib });
/** Only a gift id of the list: the brain knows each one's item and count. */
export const sendGift = (gift: string) => api<MentorView>('POST', '/api/v1/mentor/gifts', { gift });
export const dropMentor = (pib: number) => api<void>('DELETE', `/api/v1/mentor/mentors/${pib}`);

// Cable Club (2–4 player cross-pod GBA link) and Dark Souls-style overworld invasions
export type LinkKind = 'trade' | 'battle' | 'multi' | 'mix';
export type LinkMember = { pib: number; handle: string; side: Side | ''; slot: number };
export type LinkRoom = { id: string; kind: LinkKind; host: number; maxPlayers: number; members: LinkMember[]; createdAt: string };
export type LinkSession = { id: number; kind: string; members: LinkMember[]; startedAt: string };
export type Invasion = {
	id: string;
	invader: number;
	invaderHandle: string;
	invaderSide: Side | '';
	invaderGame?: Game;
	invaderGender?: Gender;
	invaderSprite?: string;
	invaderParty?: Progress['party'];
	target: number;
	targetHandle: string;
	targetSide: Side | '';
	targetGame?: Game;
	targetGender?: Gender;
	targetSprite?: string;
	targetParty?: Progress['party'];
	map: string;
	mode: 'pvp' | 'ai' | 'live' | 'ghost';
	status: 'pending' | 'active' | 'declined' | 'expired';
	sessionId?: number;
	expiresAt: string;
};
/** An invite into someone's waiting room; it lapses after a minute. */
export type LinkInvite = {
	id: string;
	room: string;
	kind: LinkKind;
	seats: number;
	maxPlayers: number;
	from: number;
	fromHandle: string;
	fromSide: Side | '';
	to: number;
	toHandle: string;
	expiresAt: string;
};
export type LinkState = { rooms: LinkRoom[]; room?: LinkRoom; session?: LinkSession; invasion?: Invasion; invites?: LinkInvite[]; unready?: Record<string, string> };

export const linkState = () => api<LinkState>('GET', '/api/v1/link');
export const createLinkRoom = (kind: LinkKind, maxPlayers: number) => api<LinkRoom>('POST', '/api/v1/link/rooms', { kind, maxPlayers });
export const joinLinkRoom = (id: string) => api<LinkRoom>('POST', `/api/v1/link/rooms/${encodeURIComponent(id)}/join`);
export const leaveLinkRoom = () => api<void>('POST', '/api/v1/link/leave');
export const startLinkRoom = () => api<LinkSession>('POST', '/api/v1/link/start');
export const unplugLink = () => api<void>('POST', '/api/v1/link/unplug');
export const inviteToRoom = (to: number) => api<LinkInvite>('POST', '/api/v1/link/invites', { to });
export const respondInvite = (id: string, accept: boolean) =>
	api<LinkRoom | undefined>('POST', `/api/v1/link/invites/${encodeURIComponent(id)}`, { accept });
export const invadePib = (target: number, mode: 'live' | 'ghost' = 'live') => api<Invasion>('POST', '/api/v1/link/invade', { target, mode });
export const respondInvasion = (id: string, accept: boolean) =>
	api<Invasion>('POST', `/api/v1/link/invasions/${encodeURIComponent(id)}`, { accept });
/** Admin: resets the 1-hour PvP invasion cooldown for one Pib (or everyone when omitted). */
export const resetInvasionCooldown = (pib?: number) =>
	api<void>('DELETE', pib ? `/api/v1/admin/link/cooldowns?pib=${pib}` : '/api/v1/admin/link/cooldowns');
