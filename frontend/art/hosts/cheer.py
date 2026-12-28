# the cheer (catchphrase, season won): arms up and a leg kicked, built from the finished layers of the other poses
import json
from pathlib import Path
import numpy as np, cv2
from PIL import Image, ImageDraw
W = Path(__file__).parent / 'work'
L2 = json.load(open(W / 'layers2.json'))
OFF, SIZE = 300, 1700  # room round the drawing: a raised arm reaches past it


def layer(pose, name):
    """A finished layer on the big sheet, colours premultiplied."""
    l = next(l for l in L2[pose] if l['n'] == name)
    a = np.zeros((SIZE, SIZE, 4), np.float32)
    im = np.asarray(Image.open(W / f'fin/{pose}-{name}.png').convert('RGBA'), np.float32) / 255
    a[l['y'] + OFF:l['y'] + OFF + im.shape[0], l['x'] + OFF:l['x'] + OFF + im.shape[1]] = im
    a[..., :3] *= a[..., 3:]
    return a


def warp(a, frm, to, deg=0, s=1, flip=1):
    """Turned (clockwise) and scaled about `frm`, which lands on `to`."""
    t = np.radians(deg)
    m = np.array([[np.cos(t), -np.sin(t)], [np.sin(t), np.cos(t)]]) @ np.diag([s * flip, s])
    f, g = np.array(frm) + OFF, np.array(to) + OFF
    return np.clip(cv2.warpAffine(a, np.float32(np.c_[m, g - m @ f]), (SIZE, SIZE), flags=cv2.INTER_AREA if s < 0.7 else cv2.INTER_CUBIC), 0, 1)


def mask(points):
    m = Image.new('L', (SIZE * 2, SIZE * 2), 0)
    ImageDraw.Draw(m).polygon([((x + OFF) * 2, (y + OFF) * 2) for x, y in points], fill=255)
    return np.asarray(m.resize((SIZE, SIZE), Image.BOX), np.float32)[..., None] / 255


def over(*layers):
    out = np.zeros_like(layers[0])
    for a in layers:
        out = a + out * (1 - a[..., 3:])
    return out


def like(pose, name, **more):
    """A layer of another pose as it is, or with what `more` says."""
    return dict(next(l for l in L2[pose] if l['n'] == name), **more)


def save(pose, name, a, **meta):
    a = np.clip(a, 0, 1)
    ys, xs = np.where(a[..., 3] > 1 / 255)
    x0, y0, x1, y1 = xs.min() - 3, ys.min() - 3, xs.max() + 4, ys.max() + 4
    c = a[y0:y1, x0:x1].copy()
    c[..., :3] /= np.maximum(c[..., 3:], 1e-6)
    Image.fromarray((np.clip(c, 0, 1) * 255).round().astype(np.uint8)).save(W / f'fin/{pose}-{name}.png')
    return dict(meta, n=name, x=int(x0 - OFF), y=int(y0 - OFF), w=int(x1 - x0), h=int(y1 - y0))


def reuse(pose, frm, name):
    return save(pose, name, layer(frm, name), **{k: v for k, v in like(frm, name).items() if k not in 'nxywh'})


def ink(a, points, w=2.6, col=(58, 20, 26)):
    """A line of ink through the points."""
    m = Image.new('L', (SIZE * 4, SIZE * 4), 0)
    ImageDraw.Draw(m).line([((x + OFF) * 4, (y + OFF) * 4) for x, y in points], fill=255, width=round(w * 4), joint='curve')
    k = np.asarray(m.resize((SIZE, SIZE), Image.BOX), np.float32)[..., None] / 255
    return over(a, np.concatenate([k * np.array(col, np.float32) / 255, k], -1))


def fill(points, col):
    k = mask(points)
    return np.concatenate([k * np.array(col, np.float32) / 255, k], -1)


# Cinder: the finger straight up, mic at the mouth, one leg kicked out
C = 'cinder-cheer'
body = layer('cinder-shocked', 'body')
KNEE = (339, 772)  # the inner side of the knee, so that no gap opens there
leg = warp(body * mask([(300, 756), (470, 740), (560, 1100), (300, 1100)]), KNEE, (346, 773), -34)
body = body * (1 - mask([(300, 770), (339, 770), (352, 781), (370, 784), (386, 778), (396, 764), (470, 764), (560, 1100), (300, 1100)]))
side = [(446, 333), (426, 342), (409, 354), (397, 369), (390, 387)]
body = over(body, fill([(360, 274), (404, 280), (436, 300), *side, (376, 387), (362, 368), (362, 330)], (214, 76, 70)), fill([*side, (381, 387), (384, 366), (396, 346), (412, 326), (440, 322)], (163, 53, 56)))
body = ink(body, side, 3)
arm = layer('cinder-hyped', 'arm') * mask([(498, 251), (512, 226), (512, 0), (800, 0), (800, 400), (528, 400), (521, 343), (506, 330), (498, 314), (495, 296), (486, 276)])
L2[C] = [reuse(C, 'cinder-shocked', n) for n in ('hairL', 'hemL', 'hemR', 'mic')]
L2[C] += [
    save(C, 'body', body, z=0, head=0, kind='body'),
    save(C, 'leg', leg, z=-0.5, head=0, kind='fix'),
    save(C, 'arm', warp(arm, (505, 290), (398, 300), -20, 0.95), z=2, head=0, kind='arm', p=[392, 312], r0=16, r1=90),
]

# Reef: both arms thrown up in the same sign, one leg kicked back
R = 'reef-cheer'
NAVY = (22, 34, 56)
body = layer('reef-hyped', 'body')
left = [(247, 262), (250, 285), (249, 310), (245, 335), (238, 356), (232, 380)]
right = [(418, 262), (423, 285), (425, 312), (424, 340), (420, 364)]
body = body * (1 - mask([(233, 236), *left, (150, 380), (150, 236)])) * (1 - mask([*right, (470, 364), (470, 262)]))
body = ink(ink(body, left, 2.8, NAVY), right, 2.8, NAVY)
arm = layer('reef-hyped', 'arm') * mask([(0, 100), (229, 100), (229, 236), (240, 235.5), (251, 243), (261, 259), (266.5, 283), (267, 301), (262, 320), (254, 335), (245, 346), (239, 349), (234, 344), (232, 338), (226, 341), (205, 353), (0, 353)])
L2[R] = [reuse(R, 'reef-hyped', n) for n in ('leg', 'hemL', 'hemR', 'pend', 'tails')]
L2[R] += [
    save(R, 'body', body, z=0, head=0, kind='body'),
    save(R, 'arm', warp(arm, (262, 285), (254, 274), 50, 1.12), z=2, head=0, kind='arm', p=[258, 285], r0=15, r1=85),
    save(R, 'arm2', warp(arm, (262, 285), (415, 278), -47, 1.02, -1), z=2, head=0, kind='arm2', p=[414, 288], r0=15, r1=85),
]
json.dump(L2, open(W / 'layers2.json', 'w'))
