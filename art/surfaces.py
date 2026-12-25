"""Makes the surfaces of the viewer: pictures that repeat without a seam. The ground is
lit a little from where the sun stands.

    pip install numpy pillow
    python art/surfaces.py viewer/surfaces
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


# --- What covers the models: how light, which way it leans (two), how rough --------

S = 256
layers = []


def small(a):
    return a.reshape(S, 2, S, 2).mean((1, 3))


def layer(light, h, deep, rough):
    gx = (np.roll(h, -1, 1) - np.roll(h, 1, 1)) * deep
    gy = (np.roll(h, -1, 0) - np.roll(h, 1, 0)) * deep
    n = np.sqrt(gx ** 2 + gy ** 2 + 1)
    out = [light, .5 - gx / n / 2, .5 + gy / n / 2, np.broadcast_to(rough, light.shape)]
    layers.append(np.clip(np.dstack([small(p) for p in out]) * 255, 0, 255).astype(np.uint8))


def bricks(across, down, gap, shift=.5, worn=.12):
    """How far from the joints, and a number for each."""
    y, x = np.mgrid[0:N, 0:N] / N
    warp = (mid - .5) * worn / down
    row = np.floor((y + warp) * down)
    u = (x + warp) * across + (row % 2) * shift
    v = (y + warp) * down
    col = np.floor(u) % across
    e = np.minimum(np.minimum(u % 1, 1 - u % 1) * (down / across), np.minimum(v % 1, 1 - v % 1))
    own = rng.random((down, across))[(row % down).astype(int), col.astype(int)]
    return np.clip(e / gap, 0, 1), own, v % 1


stain = cloud(2, 40, 1.1)
grit = cloud(20, 256, .5)
layer(.72 + (stain - .5) * .5 + (grit - .5) * .2, grit, 1.2, .9)                               # plain
e, own, v = bricks(10, 12, .10, .5, .05)
layer((.45 + own * .4 + (stain - .5) * .35) * (.45 + .55 * e) * (.75 + .3 * v), v * 6 * e + grit, .55, .8)    # tiles
e, own, v = bricks(5, 9, .13, .5, .22)
layer((.55 + own * .3 + (stain - .5) * .45 + (grit - .5) * .25) * (.4 + .6 * e), np.sqrt(e) * 5 + grit * 2.5, .5, .92)      # stone
e, own, v = bricks(1, 10, .08, .37, .03)
g_ = np.fft.ifft2(np.fft.fft2(rng.standard_normal((N, N))) * np.exp(-(fx / 5) ** 2 - (fy / 90) ** 2)).real
g_ = np.clip(g_ / g_.std() / 5 + .5, 0, 1)
layer((.5 + own * .3 + (g_ - .5) * .7) * (.4 + .6 * e), e * 3 + g_ * 2.5, .6, .85)                   # wood
e, own, v = bricks(8, 16, .16, .5, .1)
layer((.5 + own * .35 + (stain - .5) * .4) * (.5 + .5 * e) + (1 - e) * .1, e * 2 + grit, .6, .9)         # brick
g_ = np.fft.ifft2(np.fft.fft2(rng.standard_normal((N, N))) * np.exp(-(fx / 90) ** 2 - (fy / 7) ** 2)).real
g_ = np.clip(g_ / g_.std() / 5 + .5, 0, 1)
layer(.62 + (g_ - .5) * 1.1 + (stain - .5) * .3, g_ * 4, .8, 1)                                  # thatch
layer(.62 + (ledge - .5) * .9 + (grit - .5) * .5, ledge * 14 + grit * 2, .6, .95)                      # rock
layer(.8 + (stain - .5) * .45 + (grit - .5) * .08, grit + stain * 2, .5, .95)                         # plaster
g_ = np.fft.ifft2(np.fft.fft2(rng.standard_normal((N, N))) * np.exp(-(fx / 20) ** 2 - (fy / 80) ** 2)).real
g_ = np.clip(g_ / g_.std() / 5 + .5, 0, 1)
layer(.68 + (g_ - .5) * .5 + (stain - .5) * .4, g_ * 2, .7, .95)                                 # fur
layer(.75 + (stain - .5) * .4 + (grit - .5) * .15, grit, .3, .35 + stain * .3)                       # metal
y, x = np.mgrid[0:N, 0:N] / N
weave = np.sin(x * 2 * np.pi * 64) * np.sin(y * 2 * np.pi * 64) * .5 + .5
layer(.72 + (stain - .5) * .35 + (weave - .5) * .1, weave + stain * 8, .3, .95)                         # cloth
Image.fromarray(np.vstack(layers)).save(os.path.join(sys.argv[1], "covers.png"))

# --- Leaves: a clump on the left, a branch of needles on the right ---------------------

from PIL import ImageDraw
Z = 1024
im = Image.new("RGBA", (Z * 2, Z), (90, 90, 90, 0))
d = ImageDraw.Draw(im)
for k in range(620):  # round at the edge, with single leaves standing out
    r = Z * .40 * rng.random() ** .5 * (1 + (rng.random() < .12) * .16)
    a = rng.random() * 2 * np.pi
    c = np.array([Z / 2 + np.cos(a) * r, Z / 2 + np.sin(a) * r])
    w = a + rng.normal(0, .8)
    along, side = np.array([np.cos(w), np.sin(w)]), np.array([-np.sin(w), np.cos(w)])
    L = Z * rng.uniform(.038, .062)
    light = 70 + 145 * k / 620 + rng.normal(0, 26)
    tip = [c + along * L * t + side * s * L * .55 * np.sin(np.pi * (t * .5 + .5)) ** .8 for t, s in [(-1, 0), (-.5, 1), (0, 1.1), (.5, .8), (1, 0), (.5, -.8), (0, -1.1), (-.5, -1)]]
    d.polygon([tuple(p) for p in tip], fill=(int(np.clip(light, 40, 250)),) * 3 + (255,))
X = Z + Z / 2
d.line([(X, 0), (X, Z * .95)], fill=(95, 80, 66, 255), width=14)
for k in range(15):  # twigs, from the trunk outwards
    y0 = Z * (.02 + .9 * k / 15)
    reach = Z * .46 * (1 - (k / 15) ** 2.2) * (.55 + .45 * min(1, k / 5)) + 12
    for s in (-1, 1):
        end = (X + s * reach, y0 + reach * .62)
        d.line([(X, y0), end], fill=(92, 80, 68, 255), width=6)
        n = int(reach / 9)
        for j in range(n):
            t = (j + rng.random()) / n
            p = (X + s * reach * t, y0 + reach * .62 * t)
            for q in (-1, 1):
                w = np.arctan2(.62, s) + q * rng.uniform(.45, .95)
                L = Z * .05 * rng.uniform(.8, 1.2)
                g = int(np.clip(95 + 110 * t + rng.normal(0, 25), 40, 250))
                d.line([p, (p[0] + np.cos(w) * L, p[1] + np.sin(w) * L)], fill=(g, g, g, 255), width=9)
im = im.resize((512, 256), Image.LANCZOS)
im.save(os.path.join(sys.argv[1], "leaves.png"))

# --- Blades: a tuft of grass on the left, a row of corn on the right, which repeats ------------

Z = 1024
im = Image.new("RGBA", (Z * 2, Z), (120, 120, 120, 0))
d = ImageDraw.Draw(im)
for k in range(90):
    x = Z / 2 + rng.normal(0, Z * .11)
    lean = (x - Z / 2) * rng.uniform(.6, 1.7) + rng.normal(0, 60)
    high = Z * rng.uniform(.45, .93) * (1 - abs(x - Z / 2) / Z)
    g = int(np.clip(130 + 80 * k / 90 + rng.normal(0, 18), 60, 250))
    left, right = [], []
    for j in range(9):
        t = j / 8
        px, py, w = x + lean * t * t, Z - high * t * (1 - .12 * t), 13 * (1 - t) ** .7
        left.append((px - w, py)); right.append((px + w, py))
    d.polygon(left + right[::-1], fill=(g, g, g, 255))
for k in range(64):
    x = Z + (k + rng.random()) / 64 * Z
    top = Z * rng.uniform(.06, .50)
    g = int(np.clip(125 + 85 * rng.random(), 60, 250))
    lean = rng.normal(0, 22)
    for shift in (-Z, 0, Z):  # so that its ends meet
        if Z - 60 < x + shift < 2 * Z + 60:
            at = x + shift
            d.line([(max(at, Z), Z), (max(at + lean, Z), top + 120)], fill=(int(g * .75),) * 3 + (255,), width=11)
            for j in range(9):
                y0 = top + j * 17
                for s in (-1, 1):
                    c = np.array([at + lean + s * 9, y0])
                    if c[0] - 14 > Z: d.ellipse([c[0] - 9, c[1] - 14, c[0] + 9, c[1] + 14], fill=(int(np.clip(g + rng.normal(15, 14), 60, 255)),) * 3 + (255,))
im.resize((512, 256), Image.LANCZOS).save(os.path.join(sys.argv[1], "blades.png"))
