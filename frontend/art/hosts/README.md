# Cinder and Reef, cut for animation

`drawings/` holds the six drawings, cut out of their backgrounds. `./run.sh` turns them into `src/lib/hosts/art`:

1. `cut.py` cuts each drawing into layers along its ink and paints in what each layer hid.
2. `touch.py` finishes by hand: bangs strand by strand, the shoe that taps, clothes behind the hair, and the smug and
   shocked bodies, which are built from the other drawings.
3. `cheer.py` builds the cheering bodies from the finished layers of the other poses.
4. `facepaint.py` redraws blinks, mouths and the smug, shocked and joyful eyes.
5. `pack.py` writes the WebP parts, `rig.json` (what goes where and bends how) and the stills.

The polygons are traced on these exact drawings: a new drawing needs new polygons. A loose layer (hair, bangs, hems)
must hold only itself. If a bang carries a piece of shirt, the shirt swings with it.
