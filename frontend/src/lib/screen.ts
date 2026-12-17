// Decodes the console's frames (backend/internal/emu/encode.go): [key flag] + the camera + raw
// deflate of the RGB555 XOR against the previous frame (against black on a key frame).

export const W = 240;
export const H = 160;

/** The camera's bytes in a frame, after the key flag (emu.CamLen). */
export const CAM_LEN = 12;
/** What of the map a frame shows (gen3.Camera): map group and number, the camera's tile, how far
 * right and down of that tile the picture is in GBA pixels (mid-step, a screen shake), and the map
 * name popup's visible top-left rectangle in GBA pixels (pw, ph; 0 when none shows). */
export type Cam = { group: number; num: number; x: number; y: number; dx: number; dy: number; pw: number; ph: number };

/** The camera frame msg shows; null off the overworld (map group -1). */
export function camOf(msg: Uint8Array): Cam | null {
	const v = new DataView(msg.buffer, msg.byteOffset + 1, CAM_LEN);
	const group = v.getInt8(0);
	if (group < 0) return null;
	return {
		group,
		num: v.getInt8(1),
		x: v.getInt16(2, true),
		y: v.getInt16(4, true),
		dx: v.getInt16(6, true),
		dy: v.getInt16(8, true),
		pw: v.getUint8(10),
		ph: v.getUint8(11)
	};
}

export class Frames {
	private screen = new Uint16Array(W * H);
	readonly rgba = new Uint8ClampedArray(W * H * 4);

	/** Applies one frame and returns the picture. Frames must be applied in the order they came. */
	async apply(msg: Uint8Array): Promise<Uint8ClampedArray> {
		const raw = new Uint16Array(await inflate(msg.subarray(1 + CAM_LEN)));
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
