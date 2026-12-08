// Decodes the console's frames (backend/internal/emu/encode.go): [key flag] + raw deflate of the
// RGB555 XOR against the previous frame (against black on a key frame).

export const W = 240;
export const H = 160;

export class Frames {
	private screen = new Uint16Array(W * H);
	readonly rgba = new Uint8ClampedArray(W * H * 4);

	/** Applies one frame and returns the picture. Frames must be applied in the order they came. */
	async apply(msg: Uint8Array): Promise<Uint8ClampedArray> {
		const raw = new Uint16Array(await inflate(msg.subarray(1)));
		if (msg[0] === 1) this.screen.fill(0);
		const s = this.screen;
		const px = this.rgba;
		for (let i = 0; i < s.length; i++) {
			const c = (s[i] ^= raw[i]);
			const r = c & 31,
				g = (c >> 5) & 31,
				b = (c >> 10) & 31;
			px[4 * i] = (r << 3) | (r >> 2);
			px[4 * i + 1] = (g << 3) | (g >> 2);
			px[4 * i + 2] = (b << 3) | (b >> 2);
			px[4 * i + 3] = 255;
		}
		return px;
	}
}

async function inflate(b: Uint8Array): Promise<ArrayBuffer> {
	const stream = new Blob([b as BlobPart]).stream().pipeThrough(new DecompressionStream('deflate-raw'));
	return new Response(stream).arrayBuffer();
}

export type Status = 'connecting' | 'playing' | 'restarting' | 'closed';
/** Quiet this long while playing (no video or audio, which comes every frame) and the stream is stale. */
export const STALE_MS = 3000;
/** The badge under the game: nothing while the stream flows, else what is wrong with it. */
export function streamBadge(status: Status, quietMs: number): string | null {
	if (status === 'playing') return quietMs > STALE_MS ? 'STALLED' : null;
	return { connecting: 'CONNECTING', restarting: 'RESTARTING', closed: 'OFFLINE' }[status];
}
