// The console's sound: s16le mono at 32768 Hz, fed to an AudioWorklet (static/audio-worklet.js)
// that keeps a small buffer against network jitter.

export const SAMPLE_RATE = 32768;

export class Speaker {
	private ctx?: AudioContext;
	private node?: AudioWorkletNode;
	private gain?: GainNode;
	private muted = false;
	private volume = 0.85;

	/** Browsers allow sound only after a user gesture: call it from one (any press). */
	async start() {
		if (this.ctx) return this.ctx.resume();
		this.ctx = new AudioContext({ sampleRate: SAMPLE_RATE, latencyHint: 'interactive' });
		await this.ctx.audioWorklet.addModule('/audio-worklet.js');
		this.node = new AudioWorkletNode(this.ctx, 'pcm', { outputChannelCount: [1] });
		this.gain = this.ctx.createGain();
		this.applyGain();
		this.node.connect(this.gain);
		this.gain.connect(this.ctx.destination);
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
		this.ctx?.close();
	}
}
