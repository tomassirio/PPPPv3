// The walking Pokémon out of a HeartGold or SoulSilver .nds: cut in the browser, for the game is 128 MB and
// they are 5. Pure but for the file it reads, so node --test checks it.

/** Where both games keep every character's walking sprites. */
const SPRITES = ['a', '0', '8', '1'];

/** The file at path in an .nds; null when it has none there. */
export async function cut(rom: Blob, path = SPRITES): Promise<Blob | null> {
	const read = async (at: number, n: number) => new DataView(await rom.slice(at, at + n).arrayBuffer());
	if (rom.size < 0x50) return null;
	const head = await read(0x40, 16); // the name table's place and size, then the file table's
	const names = await read(head.getUint32(0, true), head.getUint32(4, true));
	const files = await read(head.getUint32(8, true), head.getUint32(12, true));
	try {
		let dir = 0;
		for (const [i, want] of path.entries()) {
			let at = names.getUint32(8 * dir, true);
			let file = names.getUint16(8 * dir + 4, true);
			for (let found = false; !found; ) {
				const kind = names.getUint8(at++); // 0 ends a folder; the high bit is a folder in it
				if (!kind) return null;
				const n = kind & 127;
				const name = String.fromCharCode(...new Uint8Array(names.buffer, at, n));
				at += n;
				if (kind & 128) {
					found = name === want && i < path.length - 1;
					if (found) dir = names.getUint16(at, true) & 0xfff;
					at += 2;
				} else {
					if (name === want && i === path.length - 1) return rom.slice(files.getUint32(8 * file, true), files.getUint32(8 * file + 4, true));
					file++;
				}
			}
		}
	} catch (e) {
		if (!(e instanceof RangeError)) throw e; // past a table's end: not an .nds
	}
	return null;
}
