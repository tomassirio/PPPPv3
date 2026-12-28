// Shared live music continuity state bridging /play's live console audio and the menus' Cinder & Reef choir.
// Tracks the current Gen 3 song and exact playback clock so moving into any menu continues seamlessly
// without restarting, respects mute/volume/voice settings live, and exposes singing state for host animations.

import type { Game, Side } from './api.ts';
import { hostBalance, MenuChoir, type MenuSoundKind } from './choir.ts';
import type { Mouth } from './hosts/motion.ts';
import { loadPrefs } from './prefs.ts';
import type { Host } from './report.ts';
import { voicesOn } from './voice.ts';

const SESSION_KEY = 'ppppv3:song:v1';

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

	/** True when the menu choir is actively singing over /play (e.g. mobile side menu open), ducking live GBA audio. */
	duckPlay = $state(false);
	singing = $state(false);
	reefSinging = $state(false);
	cinderSinging = $state(false);

	private wantOverPlay = false;
	private baseOffsetSec = 0;
	private gameAnchor = 0; // performance.now() while /play is actively advancing this song
	private menuAnchor = 0; // performance.now() while menus are advancing this song
	private activeKey = '';
	private choir: MenuChoir;

	constructor() {
		this.choir = new MenuChoir((act) => {
			this.duckPlay = act.ready && this.wantOverPlay;
			this.singing = act.singing;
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
			const wake = () => this.choir.unlock();
			window.addEventListener('pointerup', wake, { passive: true });
			window.addEventListener('keydown', wake, { passive: true });
		}
		if (typeof document !== 'undefined') {
			this.hidden = document.hidden;
			document.addEventListener('visibilitychange', () => {
				this.hidden = document.hidden;
			});
		}
	}

	syncPrefs() {
		const p = loadPrefs();
		this.muted = p.muted;
		this.volume = p.volume;
		this.voices = voicesOn();
		this.choir.setVolume(p.volume);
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

	/** Synchronizes menu choir playback, volume, ducking and Reef/Cinder balance from the layout. */
	syncMenu(opts: {
		inMenus: boolean;
		overPlay: boolean;
		side: Side | null;
		distance: number;
		ducked: boolean;
	}) {
		const canSing =
			opts.inMenus &&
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
				this.choir.stop(true);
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
