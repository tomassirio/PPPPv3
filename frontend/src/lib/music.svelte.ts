// Shared live music continuity state bridging /play's live console audio and the menus' Cinder & Reef choir.
// Tracks the current Gen 3 song and exact playback clock so moving into any menu continues seamlessly
// without restarting, respects mute/volume/voice settings live, and exposes singing state for host animations.

import { cryURL, monCryURL, musicURL, type Game, type Mode, type Side } from './api.ts';
import { Speaker } from './audio.ts';
import { hostBalance, MenuChoir, type MenuSoundKind, type SongScore } from './choir.ts';
import { danceOf, themeDance, type Dance } from './dance.ts';
import type { Mouth } from './hosts/motion.ts';
import { defaultPrefs, loadPrefs, savePrefs, volumeOf } from './prefs.ts';
import type { Host } from './report.ts';
import { SOLO, THEME, themeBalance, ThemePlayer } from './theme.ts';
import { voicesOn } from './voice.ts';

/** How long the game or the choir takes to fade when a report opens, and the report's song when it closes. */
export const SHOW_FADE_SEC = 1.4;

const LEVEL_UP = 367; // the games' level-up fanfare, the same number in all three

const SESSION_KEY = 'ppppv3:song:v1';
const THEME_KEY = 'ppppv3:theme-at:v1'; // where the theme was: Google's sign-in reloads the page

function themeAt(): number {
	try {
		return Number(sessionStorage.getItem(THEME_KEY)) || 0;
	} catch {
		return 0;
	}
}

interface StoredSong {
	game: Game;
	song: number;
	offset: number;
}

function readStored(): StoredSong | null {
	if (typeof sessionStorage === 'undefined') return null;
	try {
		const raw = sessionStorage.getItem(SESSION_KEY);
		if (!raw) return null;
		const parsed = JSON.parse(raw) as Partial<StoredSong>;
		if (
			(parsed.game === 'ruby' || parsed.game === 'sapphire' || parsed.game === 'emerald') &&
			typeof parsed.song === 'number' &&
			parsed.song > 0 &&
			typeof parsed.offset === 'number' &&
			Number.isFinite(parsed.offset)
		) {
			return { game: parsed.game, song: parsed.song, offset: Math.max(0, parsed.offset) };
		}
	} catch {
		// ignore storage errors
	}
	return null;
}

function writeStored(entry: StoredSong | null) {
	if (typeof sessionStorage === 'undefined') return;
	try {
		if (!entry) sessionStorage.removeItem(SESSION_KEY);
		else sessionStorage.setItem(SESSION_KEY, JSON.stringify(entry));
	} catch {
		// ignore storage errors
	}
}

class MusicController {
	game = $state<Game | ''>('');
	song = $state(0);
	muted = $state(false);
	volume = $state(0.85);
	voices = $state(true);
	hidden = $state(false);

	/** The browser lets sound out: not before the first press. */
	awake = $state(false);
	/** This screen plays the theme (sign-in, the cartridge pick, the mode pick). */
	themed = $state(false);
	/** The mode being looked at on /mode: the theme's arrangement. */
	mode = $state<Mode>('experienced');
	/** The host pointed at on those screens (hover.svelte.ts). */
	solo = $state<Host | null>(null);

	/** True when the menu choir is actively singing over /play (e.g. mobile side menu open), ducking live GBA audio. */
	duckPlay = $state(false);
	/** The duet is on, rests included. */
	onAir = $state(false);
	reefSinging = $state(false);
	cinderSinging = $state(false);

	/** A report is on: its own music plays, the game's and the choir's do not. */
	onShow = $state(false);

	private show?: Speaker;
	private showGame: Game = 'sapphire';
	private cue?: ReturnType<typeof setTimeout>;
	private cued = false; // this report's first song has begun
	private held = false; // the show is over, its song goes on (the tour)

	private wantOverPlay = false;
	private baseOffsetSec = 0;
	private gameAnchor = 0; // performance.now() while /play is actively advancing this song
	private menuAnchor = 0; // performance.now() while menus are advancing this song
	private activeKey = ''; // the game's song the choir sings
	private themeOn = false;
	private themeSong?: SongScore; // what of the theme the choir sings
	private choir: MenuChoir;
	private theme = new ThemePlayer((awake) => (this.awake = awake));

	constructor() {
		this.choir = new MenuChoir((act) => {
			this.duckPlay = act.ready && this.wantOverPlay;
			this.onAir = act.ready;
			this.reefSinging = act.reef;
			this.cinderSinging = act.cinder;
		});

		const stored = readStored();
		if (stored) {
			this.game = stored.game;
			this.song = stored.song;
			this.baseOffsetSec = stored.offset;
		}
		this.syncPrefs();

		if (typeof window !== 'undefined') {
			window.addEventListener('pppp:audio-prefs', () => this.syncPrefs());
			window.addEventListener('storage', () => this.syncPrefs());
			const wake = () => {
				this.choir.unlock();
				this.theme.unlock();
				void this.show?.start();
			};
			// touchend: a swipe opens the menu too, and the browser may cancel its pointer
			for (const e of ['pointerup', 'touchend']) window.addEventListener(e, wake, { passive: true });
			window.addEventListener('keydown', wake, { passive: true });
			window.addEventListener('pagehide', () => this.keepTheme());
		}
		if (typeof document !== 'undefined') {
			this.hidden = document.hidden;
			document.addEventListener('visibilitychange', () => {
				this.hidden = document.hidden;
				this.mixShow();
			});
		}
	}

	syncPrefs() {
		const p = loadPrefs();
		this.muted = p.muted;
		this.volume = volumeOf(p, 'menus');
		this.voices = voicesOn();
		this.choir.setVolume(this.volume);
		this.mixShow();
	}

	/** The report's song sits under the hosts' voices, and goes with them or with the game's sound. */
	private mixShow() {
		this.show?.setVolume(this.volume * 0.5);
		this.show?.setMuted(this.muted || !this.voices || this.hidden);
	}

	/** A show opens: what was playing fades out. Its songs come from your cartridge. Returns what ends it.
	 * ponytail: one show at a time; a second one takes over, and the first stays silent. */
	startShow(side: Side): () => void {
		this.endShow();
		this.held = false;
		this.onShow = true;
		this.cued = false;
		this.showGame = this.game || (side === 'magma' ? 'ruby' : 'sapphire');
		const show = (this.show = new Speaker());
		show.setFastMusic(true); // rendered songs, no console
		this.mixShow();
		void show.start();
		return () => {
			if (this.show === show && !this.held) this.endShow();
		};
	}

	/** The show's song goes on after it closes, in place of the game's, until releaseShow: the welcome's, through the tour. */
	holdShow() {
		this.held = this.onShow;
	}
	releaseShow() {
		if (!this.held) return; // nothing held, or another show took over
		this.held = false;
		this.endShow();
	}

	/** The report's song. The first comes in while what was playing goes out; 0 cuts it at once; a later one
	 * lets the winner's fanfare sound first. */
	cueShow(song: number) {
		clearTimeout(this.cue);
		const show = this.show;
		if (!show) return;
		const first = !this.cued;
		this.cued = true;
		show.fadeIn = first ? 1.8 : 0.3;
		const play = () => show.setSong(song ? this.showGame : '', song);
		if (song) this.cue = setTimeout(play, first ? 350 : 900);
		else play();
	}

	private endShow() {
		clearTimeout(this.cue);
		const show = this.show;
		this.show = undefined;
		this.onShow = false;
		show?.setDucked(true, SHOW_FADE_SEC);
		if (show) setTimeout(() => show.close(), SHOW_FADE_SEC * 1000 + 50);
	}

	unlock() {
		this.choir.unlock();
	}

	/** Plays a short tactile turf-paint menu-transition sound when sound is enabled. */
	playMenuSound(kind: MenuSoundKind, tintSide?: Side | null) {
		if (this.muted || this.volume <= 0 || this.hidden) return;
		this.choir.setVolume(this.volume);
		this.choir.playMenuSound(kind, tintSide);
	}

	/** Called by /play whenever the running console reports its current BGM song ID (and optional exact ms offset). */
	setGameSong(game: Game | '', song: number, offsetMs?: number) {
		if (!game || song <= 0) {
			this.game = '';
			this.song = 0;
			this.baseOffsetSec = 0;
			this.gameAnchor = 0;
			this.menuAnchor = 0;
			this.activeKey = '';
			this.choir.stop(true);
			writeStored(null);
			return;
		}

		const exactSec = typeof offsetMs === 'number' && Number.isFinite(offsetMs) && offsetMs >= 0 ? offsetMs / 1000 : null;
		if (this.game === game && this.song === song) {
			if (exactSec !== null) this.baseOffsetSec = exactSec;
			this.gameAnchor = performance.now();
			this.menuAnchor = 0;
			writeStored({ game, song, offset: this.baseOffsetSec });
			void this.choir.prefetch(game, song);
			return;
		}

		this.game = game;
		this.song = song;
		this.baseOffsetSec = exactSec ?? 0;
		this.gameAnchor = performance.now();
		this.menuAnchor = 0;
		writeStored({ game, song, offset: this.baseOffsetSec });
		void this.choir.prefetch(game, song);
	}

	/** Called when leaving /play for the menus: snapshots exact gameplay position so Cinder & Reef pick up seamlessly. */
	leavePlay() {
		if (!this.game || this.song <= 0) return;
		if (this.gameAnchor > 0) {
			this.baseOffsetSec += Math.max(0, (performance.now() - this.gameAnchor) / 1000);
			this.gameAnchor = 0;
		}
		this.menuAnchor = performance.now();
		writeStored({ game: this.game, song: this.song, offset: this.baseOffsetSec });
	}

	private currentOffsetSec(): number {
		if (this.gameAnchor > 0) {
			return this.baseOffsetSec + Math.max(0, (performance.now() - this.gameAnchor) / 1000);
		}
		if (this.menuAnchor > 0) {
			return this.baseOffsetSec + Math.max(0, (performance.now() - this.menuAnchor) / 1000);
		}
		return this.baseOffsetSec;
	}

	/** The mouth of the note a host is singing right now. */
	mouthOf(host: Host): Mouth {
		return this.choir.mouthOf(host);
	}

	/** How the hosts dance to what they sing. */
	get dance(): Dance {
		return this.themed ? themeDance[this.mode] : danceOf(this.game, this.song);
	}
	/** Where the song is, in beats; null when nobody sings. */
	beatNow(): number | null {
		return this.choir.beatNow();
	}

	/** When the note a host is singing right now began, by the choir's clock; 0 between notes. */
	noteOf(host: Host): number {
		return this.choir.noteOf(host);
	}

	private keepTheme() {
		if (!this.themeOn) return;
		try {
			sessionStorage.setItem(THEME_KEY, String(this.theme.position()));
		} catch {
			// private mode: from the top
		}
	}

	private stopTheme() {
		if (!this.themeOn) return;
		this.keepTheme();
		this.theme.stop();
		this.choir.stop(true);
		this.themeOn = false;
	}

	/** Turns sound on or off, everywhere: Settings' Mute. */
	setSound(on: boolean) {
		const p = loadPrefs();
		savePrefs({
			...p,
			muted: !on,
			volume: on && p.volume <= 0 ? defaultPrefs().volume : p.volume,
			volumes: on && p.volumes.menus <= 0 ? { ...p.volumes, menus: 1 } : p.volumes
		});
		if (on) this.theme.unlock();
	}

	/** The theme, in place of a game's song, on the screens before the game. `sung`: by Cinder and Reef, if their
	 * voices are on, over the orchestra; else it plays the tune itself, until a host is pointed at: they sing it alone. */
	syncTheme(sung: boolean) {
		this.themed = true;
		this.duckPlay = this.wantOverPlay = false;
		if (this.muted || this.volume <= 0 || this.hidden) return this.stopTheme();
		const { solo } = this;
		const sing = (sung || solo !== null) && this.voices;
		const from = this.themeOn ? 0 : themeAt();
		if (!this.themeOn) this.choir.stop(true); // a game's song
		this.activeKey = '';
		this.themeOn = true;
		void this.theme.play(from, this.mode, sing, this.volume, sung);
		if (!sing) {
			if (this.choir.isPlaying()) this.choir.stop(true);
			return;
		}
		this.choir.setVolume(this.volume);
		this.choir.setDucked(false);
		this.choir.setBalance(themeBalance(this.mode, solo));
		const song = sung || !solo ? THEME : SOLO[solo];
		if (this.choir.isPlaying() && this.themeSong === song) return;
		this.themeSong = song;
		this.choir.sing(song, () => this.theme.position());
	}

	/** The cartridge pick's sounds, fetched before they are asked for. */
	readyCarts(games: Game[]) {
		this.theme.ready(games.flatMap((g) => [cryURL(g), musicURL(g, LEVEL_UP)]));
	}
	/** A cartridge is picked: the legendary on its box cries. Or a Pokémon does, by its number. */
	cry(game: Game, dex?: number) {
		if (!this.muted && this.volume > 0) void this.theme.once(dex ? monCryURL(game, dex) : cryURL(game), this.volume * 0.5);
	}
	/** And started: its game's level-up fanfare. */
	startCart(game: Game) {
		if (!this.muted && this.volume > 0) void this.theme.once(musicURL(game, LEVEL_UP), this.volume);
	}

	/** Synchronizes menu choir playback, volume, ducking and Reef/Cinder balance from the layout. */
	syncMenu(opts: {
		inMenus: boolean;
		overPlay: boolean;
		side: Side | null;
		distance: number;
		ducked: boolean;
	}) {
		this.themed = false;
		this.stopTheme();
		const canSing =
			opts.inMenus &&
			!this.onShow &&
			this.game !== '' &&
			this.song > 0 &&
			!this.muted &&
			this.volume > 0 &&
			this.voices &&
			!this.hidden;

		this.wantOverPlay = canSing && opts.overPlay;
		if (!this.wantOverPlay) this.duckPlay = false;
		this.choir.setVolume(this.volume);
		this.choir.setDucked(opts.ducked);
		this.choir.setBalance(hostBalance(opts.side, opts.distance));

		if (!canSing) {
			this.duckPlay = false;
			if (this.choir.isPlaying()) {
				// Preserve continuous menu offset if muted/hidden temporarily while staying in menus.
				if (this.menuAnchor > 0) {
					this.baseOffsetSec += Math.max(0, (performance.now() - this.menuAnchor) / 1000);
					this.menuAnchor = 0;
				}
				this.choir.stop(true, this.onShow ? SHOW_FADE_SEC : undefined);
				this.activeKey = '';
			}
			return;
		}

		const key = `${this.game}:${this.song}`;
		if (this.activeKey === key && this.choir.isPlaying()) return;

		if (this.gameAnchor === 0 && this.menuAnchor === 0) {
			this.menuAnchor = performance.now();
		}
		this.activeKey = key;
		this.choir.start(this.game as Game, this.song, () => this.currentOffsetSec());
	}
}

export const music = new MusicController();
