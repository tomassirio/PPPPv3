// Ring buffer player for the console's PCM (src/lib/audio.ts). Starts once ~60 ms are buffered,
// plays silence on underrun, and drops the oldest audio past ~250 ms so latency never builds up.
const START = 2048, MAX = 8192;

class PCM extends AudioWorkletProcessor {
	constructor() {
		super();
		this.buf = new Float32Array(32768);
		this.r = 0;
		this.w = 0;
		this.playing = false;
		this.port.onmessage = (e) => {
			const s = new Int16Array(e.data);
			for (let i = 0; i < s.length; i++) {
				this.buf[this.w] = s[i] / 32768;
				this.w = (this.w + 1) % this.buf.length;
			}
			if (this.size() > MAX) this.r = (this.w - START + this.buf.length) % this.buf.length;
		};
	}
	size() {
		return (this.w - this.r + this.buf.length) % this.buf.length;
	}
	process(_, outputs) {
		const out = outputs[0][0];
		if (!this.playing && this.size() >= START) this.playing = true;
		for (let i = 0; i < out.length; i++) {
			if (this.playing && this.size() > 0) {
				out[i] = this.buf[this.r];
				this.r = (this.r + 1) % this.buf.length;
			} else {
				out[i] = 0;
				this.playing = false;
			}
		}
		return true;
	}
}
registerProcessor('pcm', PCM);
