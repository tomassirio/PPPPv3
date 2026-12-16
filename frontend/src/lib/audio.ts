// The console's sound: s16le mono at 32768 Hz, fed to an AudioWorklet (static/audio-worklet.js)
// that keeps a small buffer against network jitter.

export const SAMPLE_RATE = 32768;

export class Speaker {
	private ctx?: AudioContext;
	private node?: AudioWorkletNode;
	private gain?: GainNode;
	private starting?: Promise<void>;
	private muted = false;
	private volume = 0.85;
	private onVisibility = () => {
		if (!document.hidden && this.ctx && this.ctx.state !== 'running') {
			this.ctx.resume().catch(() => {});
		}
	};

	/** Browsers allow sound only after a user gesture: call it from one (any press). */
	start(): Promise<void> {
		if (this.ctx) {
			if (this.ctx.state !== 'running') return this.ctx.resume().catch(() => {});
			return this.starting ?? Promise.resolve();
		}
		// Create and resume synchronously inside the user gesture so iOS Safari keeps activation
		// across the async addModule() load. Fall back to default sample rate if 32768 is rejected.
		let ctx: AudioContext;
		try {
			ctx = new AudioContext({ sampleRate: SAMPLE_RATE, latencyHint: 'interactive' });
		} catch {
			ctx = new AudioContext({ latencyHint: 'interactive' });
		}
		this.ctx = ctx;
		ctx.resume().catch(() => {});
		if (typeof document !== 'undefined') {
			document.addEventListener('visibilitychange', this.onVisibility);
		}
		this.starting = ctx.audioWorklet
			.addModule('/audio-worklet.js')
			.then(() => {
				if (this.ctx !== ctx) return;
				this.node = new AudioWorkletNode(ctx, 'pcm', { outputChannelCount: [1] });
				this.gain = ctx.createGain();
				this.applyGain();
				this.node.connect(this.gain);
				this.gain.connect(ctx.destination);
				if (ctx.state !== 'running') ctx.resume().catch(() => {});
			})
			.catch(() => {
				if (this.ctx === ctx) {
					this.ctx = undefined;
					this.starting = undefined;
					ctx.close().catch(() => {});
				}
			});
		return this.starting;
	}

	setMuted(muted: boolean) {
		this.muted = muted;
		this.applyGain();
	}

	setVolume(volume: number) {
		this.volume = Math.min(1, Math.max(0, volume));
		this.applyGain();
	}

	private applyGain() {
		if (this.gain) this.gain.gain.value = this.muted ? 0 : this.volume;
	}

	push(pcm: ArrayBuffer) {
		this.node?.port.postMessage(pcm, [pcm]);
	}

	close() {
		if (typeof document !== 'undefined') {
			document.removeEventListener('visibilitychange', this.onVisibility);
		}
		const ctx = this.ctx;
		this.ctx = undefined;
		this.node = undefined;
		this.gain = undefined;
		this.starting = undefined;
		ctx?.close().catch(() => {});
	}
}
