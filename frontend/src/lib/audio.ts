// The console's sound: s16le mono at 32768 Hz, fed to an AudioWorklet (static/audio-worklet.js)
// that keeps a small buffer against network jitter.

export const SAMPLE_RATE = 32768;

export class Speaker {
	private ctx?: AudioContext;
	private node?: AudioWorkletNode;

	/** Browsers allow sound only after a user gesture: call it from one (any press). */
	async start() {
		if (this.ctx) return this.ctx.resume();
		this.ctx = new AudioContext({ sampleRate: SAMPLE_RATE, latencyHint: 'interactive' });
		await this.ctx.audioWorklet.addModule('/audio-worklet.js');
		this.node = new AudioWorkletNode(this.ctx, 'pcm', { outputChannelCount: [1] });
		this.node.connect(this.ctx.destination);
	}

	push(pcm: ArrayBuffer) {
		this.node?.port.postMessage(pcm, [pcm]);
	}

	close() {
		this.ctx?.close();
	}
}
