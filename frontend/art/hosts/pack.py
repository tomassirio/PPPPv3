# packs the finished layers for the app: WebP parts, rig.json, and the stills (full body and bust)
import json, shutil
from pathlib import Path
from PIL import Image
HERE = Path(__file__).parent
W, OUT = HERE / 'work', HERE.parent.parent / 'src/lib/hosts/art'
LAYERS, FACES = json.load(open(W / 'layers2.json')), json.load(open(W / 'face.json'))
# the stage every pose stands on, in drawing pixels: hip at the middle, feet on `foot`, `pad` of air on each side
BOX = dict(w=840, h=1120, foot=1095, pad=0.12)
# pose: body drawing, face drawing, face shift, eyes patch, resting mouth patch (None: as drawn)
POSES = {
    'cinder-happy': ('cinder-happy', 'cinder-happy', 0, None, 'closed'),
    'cinder-hyped': ('cinder-hyped', 'cinder-hyped', 0, None, None),
    'cinder-salty': ('cinder-salty', 'cinder-salty', 0, None, None),
    'cinder-smug': ('cinder-smug', 'cinder-happy', 0, 'smug', 'smirk'),
    'cinder-shocked': ('cinder-shocked', 'cinder-happy', 0, 'shock', 'gasp'),
    'reef-happy': ('reef-happy', 'reef-hyped', 0, None, 'closed'),
    'reef-hyped': ('reef-hyped', 'reef-hyped', 0, None, None),
    'reef-salty': ('reef-salty', 'reef-salty', 0, None, None),
    'reef-smug': ('reef-smug', 'reef-happy', -69, None, None),
    'reef-shocked': ('reef-shocked', 'reef-hyped', 0, 'shock', 'gasp'),
    'cinder-cheer': ('cinder-cheer', 'cinder-happy', 0, 'joy', None),
    'reef-cheer': ('reef-cheer', 'reef-hyped', 0, 'joy', None),
}
# joints of each drawing
STAND = {
    'cinder-hyped': dict(neck=[385, 318], hip=[440, 540], feet=[[100, 1000], [705, 900]]),
    'cinder-happy': dict(neck=[278, 290], hip=[265, 520], feet=[[140, 990], [425, 1010]]),
    'cinder-salty': dict(neck=[285, 310], hip=[310, 540], feet=[[185, 1010], [500, 1010]]),
    'cinder-cheer': dict(neck=[278, 290], hip=[265, 520], feet=[[145, 1000]]),
    'reef-hyped': dict(neck=[340, 235], hip=[345, 540], feet=[[145, 1010]]),
    'reef-happy': dict(neck=[335, 235], hip=[345, 540], feet=[[180, 1010], [430, 980]]),
    'reef-salty': dict(neck=[270, 235], hip=[275, 540], feet=[[110, 1010], [360, 980]]),
}
SAME = {'cinder-smug': 'cinder-happy', 'cinder-shocked': 'cinder-happy', 'reef-shocked': 'reef-happy', 'reef-smug': 'reef-salty', 'reef-cheer': 'reef-hyped'}
KEEP = ('x', 'y', 'w', 'h', 'z', 'head', 'kind', 'p', 'r0', 'r1', 'ry')

shutil.rmtree(OUT, ignore_errors=True)
OUT.mkdir(parents=True)


def ship(path):
    """The part under a flat name, stored once however many poses use it."""
    name = Path(path).with_suffix('').name + '.webp'
    if not (OUT / name).exists():
        Image.open(W / path).save(OUT / name, quality=90, method=6, exact=True)
    return name


def outline(im, r):
    """The cream sticker edge the engine draws, for the stills."""
    from PIL import ImageChops, ImageFilter
    a = im.getchannel('A')
    edge = a.filter(ImageFilter.MaxFilter(2 * r + 1)).filter(ImageFilter.GaussianBlur(1))
    base = Image.new('RGBA', im.size, (255, 248, 238, 255))
    base.putalpha(ImageChops.lighter(edge, a))
    base.alpha_composite(im)
    return base


rig = dict(box=BOX, poses={})
for key, (body, face, dx, eyes, rest) in POSES.items():
    own = {l['n'] for l in LAYERS[body]}
    take = [(l, body, 0) for l in LAYERS[body]] + [(l, face, dx) for l in LAYERS[face] if l['n'] in ('head', 'lock') and l['n'] not in own]
    take.sort(key=lambda t: t[0]['z'])
    parts = []
    for l, src, shift in take:
        part = dict(src=ship(f"fin/{src}-{l['n']}.png"), **{k: l[k] for k in KEEP if k in l})
        part['x'] += shift
        if 'p' in part:
            part['p'] = [part['p'][0] + shift, part['p'][1]]
        parts.append(part)
    patches = {n: dict(p, src=ship(p['src']), x=p['x'] + dx) for n, p in FACES[face].items()}
    stand = STAND[SAME.get(body, body)]
    rig['poses'][key] = dict(**stand, eyes=eyes, rest=rest, layers=parts, face=patches)

    # stills, on the same stage as the engine draws, pad included
    pad = BOX['pad']
    size = (round(BOX['w'] * (1 + 2 * pad)), round(BOX['h'] * (1 + 2 * pad)))
    feet = max(f[1] for f in stand['feet']) + 50
    ox, oy = round(size[0] / 2 - stand['hip'][0]), round(BOX['foot'] + BOX['h'] * pad - feet)
    im = Image.new('RGBA', size)
    def put(p):
        # pasted on a clear sheet first: a part may reach past the stage's edge
        c = Image.new('RGBA', size)
        c.paste(Image.open(OUT / p['src']).convert('RGBA'), (round(p['x']) + ox, round(p['y']) + oy))
        im.alpha_composite(c)
    for p in parts:
        put(p)
        if p['kind'] == 'head':
            for n in (rest, eyes):
                if n:
                    put(patches[n])
    full = outline(im, 5)
    full.resize((size[0] // 2, size[1] // 2), Image.LANCZOS).save(OUT / f'still-{key}.webp', quality=86, method=6)
    cx, cy = stand['neck'][0] + ox, stand['neck'][1] + oy
    full.crop((cx - 210, cy - 330, cx + 210, cy + 90)).resize((296, 296), Image.LANCZOS).save(OUT / f'bust-{key}.webp', quality=86, method=6)

json.dump(rig, open(OUT / 'rig.json', 'w'), separators=(',', ':'))
print(len(list(OUT.iterdir())), 'files,', sum(f.stat().st_size for f in OUT.iterdir()) // 1024, 'KB')
