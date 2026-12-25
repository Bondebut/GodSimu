"""Makes the ground of the viewer: pictures that repeat without a seam, lit from
the same side as the models.

    pip install numpy pillow
    python art/ground.py viewer/art/real/ground
"""
import os, sys
import numpy as np
from PIL import Image

N = 512
rng = np.random.default_rng(5)
fx = np.fft.fftfreq(N)[None, :] * N
fy = np.fft.fftfreq(N)[:, None] * N
F = np.hypot(fx, fy)


def cloud(low, high, fall=1.0):
    """Noise between two frequencies, from 0 to 1. It repeats by its nature."""
    s = np.where((F >= low) & (F <= high), 1 / np.maximum(F, 1) ** fall, 0)
    a = np.fft.ifft2(np.fft.fft2(rng.standard_normal((N, N))) * s).real
    a = (a - a.mean()) / a.std()
    return np.clip(a / 5 + .5, 0, 1)


def lit(h, much):
    """How the sun falls on a height, coming from low x and high y."""
    gx = np.roll(h, -1, 1) - np.roll(h, 1, 1)
    gy = np.roll(h, -1, 0) - np.roll(h, 1, 0)
    return np.clip(1 + much * (gx * .5 - gy * .86), .35, 1.7)


def blend(stops, t):
    t = np.clip(t, 0, 1) * (len(stops) - 1)
    c = np.array(stops, float)
    i = np.minimum(t.astype(int), len(stops) - 2)
    f = (t - i)[..., None]
    return c[i] * (1 - f) + c[i + 1] * f


def cells(count, squash=1.0):
    """Distance to the nearest and the second nearest of some points, and which is nearest."""
    p = rng.random((count, 2)) * N
    y, x = np.mgrid[0:N, 0:N]
    one, two, who = np.full((N, N), 1e9), np.full((N, N), 1e9), np.zeros((N, N), int)
    for k, (px, py) in enumerate(p):
        dx = np.abs(x - px); dx = np.minimum(dx, N - dx)
        dy = np.abs(y - py); dy = np.minimum(dy, N - dy) * squash
        d = np.hypot(dx, dy)
        near = d < one
        two = np.where(near, one, np.minimum(two, d))
        one = np.where(near, d, one)
        who = np.where(near, k, who)
    return one, two, who


def save(name, c, alpha=None):
    c = np.clip(c, 0, 255).astype(np.uint8)
    if alpha is not None:
        c = np.dstack([c, np.clip(alpha * 255, 0, 255).astype(np.uint8)])
    Image.fromarray(c).save(os.path.join(sys.argv[1], name + ".png"))


os.makedirs(sys.argv[1], exist_ok=True)
fine, mid, big = cloud(60, 256, .4), cloud(12, 90, .9), cloud(2, 14, 1.0)

h = fine * .6 + mid
save("grass", blend([(58, 66, 26), (84, 95, 40), (106, 114, 52), (138, 136, 72)], .5 + (mid - .5) * 1.1 + (fine - .5) * .9 + (big - .5) * .5) * lit(h, 1.5)[..., None])

h = cloud(30, 256, .5) + mid * .8
save("forest", blend([(34, 37, 18), (54, 56, 27), (76, 68, 38), (96, 82, 50)], .45 + (h - .9) * .9 + (big - .5) * .6) * lit(h, 1.6)[..., None])

one, two, who = cells(70)
crack = np.clip((two - one) / 9, 0, 1)
ledge = cloud(3, 200, 1.35)
h = ledge * 5 + crack * .5 + fine * .25
save("rock", blend([(70, 65, 58), (104, 98, 89), (128, 121, 111), (152, 145, 133)], .5 + (ledge - .5) * 1.3 + (mid - .5) * .6 + (rng.random(70)[who] - .5) * .25) * lit(h, 1.2)[..., None] * (.72 + .28 * crack)[..., None])

h = cloud(20, 256, .6)
save("soil", blend([(74, 54, 36), (98, 74, 50), (120, 94, 65), (140, 113, 82)], .5 + (h - .5) * 1.0 + (big - .5) * .8) * lit(h, 1.6)[..., None])

y, x = np.mgrid[0:N, 0:N] / N
dune = np.sin((y * 14 + x * 3 + (big - .5) * 2.2) * 2 * np.pi) * .5 + .5
h = dune * .5 + fine * .2
save("sand", blend([(160, 128, 84), (188, 156, 106), (208, 178, 128)], .5 + (mid - .5) * .7 + (dune - .5) * .3) * lit(h, 1.6)[..., None])

one, two, who = cells(420)
gap = np.clip((two - one) / 4, 0, 1)
h = np.sqrt(gap) * .8 + fine * .2
save("cobble", blend([(98, 88, 74), (130, 119, 101), (158, 147, 127)], rng.random(420)[who] * .8 + (big - .5) * .6 + .1) * lit(h, .9)[..., None] * (.5 + .5 * gap)[..., None])

# Four kinds of noise, for edges, patches, ripples and the lie of the land.
save("noise", np.dstack([cloud(2, 60, 1.2), cloud(1, 6, .8), cloud(8, 120, .9)]) * 255, cloud(1, 24, 1.6))
