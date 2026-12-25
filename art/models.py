"""Models everything that stands on the land and writes it out for the viewer.

    pip install bpy numpy
    python art/models.py viewer/models [name ...]

One unit is one tile, x goes along the rows of the map, y against its columns, and z
up. Every model is one mesh: what is solid first, then its leaves if it has any. A
corner carries its colour, which of the surfaces made by art/surfaces.py covers it,
and how open it lies to the sky.
"""
import json, math, os, random, struct, sys
import numpy as np
import bpy, bmesh
from mathutils import Vector, Matrix, Euler
from mathutils.bvhtree import BVHTree

# The layers of the surfaces, in the order of art/surfaces.py.
LAYERS = ["plain", "tiles", "stone", "wood", "brick", "thatch", "rock", "plaster", "fur", "metal", "cloth"]
MODELS = {}
MATS = {}


def model(make):
    MODELS[make.__name__] = make
    return make


# --- Materials ----------------------------------------------------------------

def rgb(code):
    """What the eye sees as this colour, in the amount of light."""
    c = [int(code[i:i + 2], 16) / 255 for i in (0, 2, 4)]
    return [v / 12.92 if v <= 0.04045 else ((v + 0.055) / 1.055) ** 2.4 for v in c]


def mat(kind, color, other=None, scale=1.0, rough=0.85, glow=0.0, metal=0.0):
    """The colour lies between the two that are given, and the surface varies it."""
    key = "|".join(map(str, (kind, color, other, scale, glow, metal)))
    if key not in MATS:
        a, z = rgb(color), rgb(other or color)
        MATS[key] = dict(kind="metal" if metal else kind, color=[(p * 1.5 + q * .5) / 2 for p, q in zip(a, z)], scale=scale, glow=min(glow, 1.0))
        MATS[key]["name"] = key
    m = bpy.data.materials.get(key[:60])
    if not m:
        m = bpy.data.materials.new(key[:60])
        m["key"] = key
    return m


def stone(c="bdb5a8", o="9a9288", s=1.0): return mat("stone", c, o, s)
def wood(c="946c46", o="704e32", s=1.0): return mat("wood", c, o, s)
def tiles(c="a4553a", o="7c3a28", s=1.0): return mat("tiles", c, o, s, 0.75)
def plaster(c="d9cbb0", o="b8a688"): return mat("plaster", c, o)
def dark(): return mat("plain", "1c1814", "120f0c")
def glass(): return mat("plain", "6f93a8", "4d6d80", 1, 0.15)
def iron(): return mat("plain", "4a4a4c", "2c2c2e", 1, 0.45, 0, 0.8)
def gold(): return mat("plain", "d8a63c", "a87a22", 1, 0.3, 0, 1.0)


# --- Shapes -------------------------------------------------------------------

def mesh(faces, material, smooth=False):
    """Every face gets a texture as large as it is, with its rows level."""
    me = bpy.data.meshes.new("m")
    verts, index = [], []
    for f in faces:
        index.append(list(range(len(verts), len(verts) + len(f))))
        verts += [tuple(v) for v in f]
    me.from_pydata(verts, [], index)
    me.update()
    uv = me.uv_layers.new()
    for p in me.polygons:
        n = p.normal
        u = Vector((-n.y, n.x, 0))
        u = u.normalized() if u.length > 1e-3 else Vector((1, 0, 0))
        v = n.cross(u)
        for l in p.loop_indices:
            at = me.vertices[me.loops[l].vertex_index].co
            uv.data[l].uv = (at.dot(u) + 10, at.dot(v) + 10)
    o = bpy.data.objects.new("o", me)
    me.materials.append(material)
    bpy.context.collection.objects.link(o)
    if smooth:
        bm = bmesh.new(); bm.from_mesh(me)
        bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-5)
        bm.to_mesh(me); bm.free()
        for p in me.polygons:
            p.use_smooth = True
    return o


def turned(points, at, turn):
    c, s = math.cos(turn), math.sin(turn)
    return [Vector((at[0] + p[0] * c - p[1] * s, at[1] + p[0] * s + p[1] * c, at[2] + p[2])) for p in points]


def box(at, size, material, turn=0.0, taper=1.0):
    """at: the middle of its floor."""
    x, y, z = size[0] / 2, size[1] / 2, size[2]
    t = taper
    p = turned([(-x, -y, 0), (x, -y, 0), (x, y, 0), (-x, y, 0), (-x * t, -y * t, z), (x * t, -y * t, z), (x * t, y * t, z), (-x * t, y * t, z)], at, turn)
    return mesh([[p[i] for i in f] for f in ((0, 1, 5, 4), (1, 2, 6, 5), (2, 3, 7, 6), (3, 0, 4, 7), (4, 5, 6, 7), (3, 2, 1, 0))], material)


def gable(at, size, rise, material, wall, turn=0.0, over=0.03, thick=0.014):
    """A roof with its ridge along x, and the walls that close it at both ends."""
    x, y = size[0] / 2, size[1] / 2
    ends = turned([(-x, -y, 0), (-x, y, 0), (-x, 0, rise), (x, -y, 0), (x, y, 0), (x, 0, rise)], at, turn)
    mesh([[ends[1], ends[0], ends[2]], [ends[3], ends[4], ends[5]]], wall)
    drop = over * rise / y
    X, Y = x + over, y + over
    up = [(-X, -Y, -drop), (X, -Y, -drop), (X, 0, rise), (-X, 0, rise), (X, Y, -drop), (-X, Y, -drop)]
    hi = turned([(a, b, c + thick) for a, b, c in up], at, turn)
    lo = turned(up, at, turn)
    mesh([[hi[0], hi[1], hi[2], hi[3]], [hi[3], hi[2], hi[4], hi[5]]], material)
    edge = wood("4d3826", "38281a")
    mesh([[lo[0], lo[1], hi[1], hi[0]], [lo[4], lo[5], hi[5], hi[4]], [lo[1], lo[2], hi[2], hi[1]], [lo[2], lo[4], hi[4], hi[2]],
          [lo[3], lo[0], hi[0], hi[3]], [lo[5], lo[3], hi[3], hi[5]], [lo[3], lo[2], lo[1], lo[0]], [lo[5], lo[4], lo[2], lo[3]]], edge)
    a, b = Vector(hi[3]), Vector(hi[2])
    beam(a, b, 0.012, material)


def hip(at, size, rise, material, turn=0.0, over=0.04, ridge=0.0):
    x, y, r = size[0] / 2 + over, size[1] / 2 + over, ridge / 2
    p = turned([(-x, -y, 0), (x, -y, 0), (x, y, 0), (-x, y, 0), (-r, 0, rise), (r, 0, rise)], at, turn)
    faces = [[p[0], p[1], p[5], p[4]] if r else [p[0], p[1], p[4]], [p[1], p[2], p[5]], [p[2], p[3], p[4], p[5]] if r else [p[2], p[3], p[4]], [p[3], p[0], p[4]]]
    mesh(faces, material)
    mesh([[p[3], p[2], p[1], p[0]]], wood("4d3826", "38281a"))
    for a, b in ((0, 4), (1, 5), (2, 5), (3, 4)):
        beam(p[a], p[b], 0.010, material)


def round_(at, radius, height, material, top=None, sides=20, smooth=True, cap=True):
    top = radius if top is None else top
    ring = [(math.cos(i * math.tau / sides), math.sin(i * math.tau / sides)) for i in range(sides)]
    a = [Vector((at[0] + c * radius, at[1] + s * radius, at[2])) for c, s in ring]
    b = [Vector((at[0] + c * max(top, 1e-4), at[1] + s * max(top, 1e-4), at[2] + height)) for c, s in ring]
    o = mesh([[a[i], a[(i + 1) % sides], b[(i + 1) % sides], b[i]] for i in range(sides)], material)
    # Stones go around it rather than starting anew on every side.
    o["own_uv"] = True
    uv = o.data.uv_layers[0]
    for i, p in enumerate(o.data.polygons):
        w = math.tau * radius / sides
        for l, c in zip(p.loop_indices, ((i * w, 0), (i * w + w, 0), (i * w + w, height), (i * w, height))):
            uv.data[l].uv = (c[0] + 10, c[1] + 10)
        p.use_smooth = smooth
    if cap:
        mesh([b], material)
    return o


def beam(a, b, thick, material):
    a, b = Vector(a), Vector(b)
    way = b - a
    if way.length < 1e-4:
        return
    side = way.cross(Vector((0, 0, 1)))
    side = (side if side.length > 1e-4 else Vector((1, 0, 0))).normalized() * thick / 2
    up = side.cross(way).normalized() * thick / 2
    p = [e + s for e in (a, b) for s in (-side - up, side - up, side + up, -side + up)]
    return mesh([[p[i] for i in f] for f in ((0, 1, 5, 4), (1, 2, 6, 5), (2, 3, 7, 6), (3, 0, 4, 7), (3, 2, 1, 0), (4, 5, 6, 7))], material)


def ball(at, size, material, detail=3, rough=0.0, seed=0, turn=(0, 0, 0)):
    bpy.ops.mesh.primitive_ico_sphere_add(subdivisions=detail, radius=1)
    o = bpy.context.object
    o.data.materials.append(material)
    if rough:
        rnd = random.Random(seed)
        shift = Vector((rnd.random() * 90, rnd.random() * 90, rnd.random() * 90))
        from mathutils import noise
        for v in o.data.vertices:
            v.co *= 1 + rough * noise.fractal(v.co * 1.3 + shift, 0.8, 2.1, 5)
    else:
        for p in o.data.polygons:
            p.use_smooth = True
    size = (size,) * 3 if isinstance(size, (int, float)) else size
    o.matrix_world = Matrix.Translation(at) @ Euler(turn).to_matrix().to_4x4() @ Matrix.Diagonal((*size, 1))
    return o


def boulder(at, size, seed, c="8f897e", o="5c574f"):
    return ball(at, size, mat("rock", c, o), 3 if size > .1 else 1, 0.45, seed)


def opening(at, size, face, material, frame=None):
    """A door or window on a wall that looks to -y ("y") or to +x ("x")."""
    w, h = size
    d = 0.008
    f = frame or wood("5a4330", "3d2c1e")
    s = (w, d, h) if face == "y" else (d, w, h)
    S = (w + .022, d * .7, h + .02) if face == "y" else (d * .7, w + .022, h + .02)
    box((at[0], at[1], at[2] - .01), S, f)
    box(at, s, material)


def timbers(at, size, turn=0.0, posts=3, c="80603f"):
    """Beams on the outside of a plastered wall."""
    x, y, z = size[0] / 2 + .003, size[1] / 2 + .003, size[2]
    m = wood(c, "62482f")
    def line(a, b): beam(*turned([a, b], at, turn), 0.016, m)
    for k in range(posts + 1):
        u = -x + 2 * x * k / posts
        for side in (-y, y): line((u, side, 0), (u, side, z))
    for v in (-y, 0, y):
        for side in (-x, x): line((side, v, 0), (side, v, z))
    for h in (0.01, z * .55, z - .008):
        for s in (-1, 1): line((-x, s * y, h), (x, s * y, h)); line((s * x, -y, h), (s * x, y, h))
    for side in (-y, y): line((-x, side, 0), (-x + 2 * x / posts, side, z * .55)); line((x, side, 0), (x - 2 * x / posts, side, z * .55))


def barrel(at, r=0.03, c="8a6238"):
    round_(at, r * .85, r * 1.2, wood(c), r, 12); round_((at[0], at[1], at[2] + r * 1.2), r, r * 1.2, wood(c), r * .85, 12)
    round_((at[0], at[1], at[2] + r * .5), r * .98, r * .25, iron(), None, 12, True, False)
    round_((at[0], at[1], at[2] + r * 1.8), r * .98, r * .25, iron(), None, 12, True, False)


def crate(at, s=0.06, turn=0.3): box(at, (s, s, s), wood("9b7750", "7a5a38"), turn)


def logs(at, n=4, long=0.26, r=0.026, along="x"):
    m = wood("6e5038", "4e3725"); end = mat("plain", "c9a06c", "a87f4e")
    for row in range(n):
        for k in range(n - row):
            off, z = (k - (n - row - 1) / 2) * 2 * r, r + row * r * 1.75
            a = Vector((at[0], at[1] + off, at[2] + z)) if along == "x" else Vector((at[0] + off, at[1], at[2] + z))
            d = Vector((long / 2, 0, 0)) if along == "x" else Vector((0, long / 2, 0))
            bpy.ops.mesh.primitive_cylinder_add(radius=r, depth=long, vertices=12, location=a, rotation=(0, math.pi / 2, 0) if along == "x" else (math.pi / 2, 0, 0))
            o = bpy.context.object; o.data.materials.append(m); o.data.materials.append(end)
            for p in o.data.polygons:
                if len(p.vertices) > 4: p.material_index = 1


def fence(points, h=0.07):
    m = wood("7d6143", "59422c")
    for a, b in zip(points, points[1:]):
        a, b = Vector((*a, 0)), Vector((*b, 0))
        n = max(1, round((b - a).length / .09))
        for k in range(n + 1):
            p = a.lerp(b, k / n); beam(p, p + Vector((0, 0, h)), .014, m)
        for z in (h * .45, h * .85):
            beam(a + Vector((0, 0, z)), b + Vector((0, 0, z)), .009, m)


def bush(at, r, seed, c="4c6b2c", o="33501f"):
    leaves([(Vector(at) + Vector((0, 0, r * .6)), Vector((r, r, r * .75)))], int(900 * (r / .08) ** 2 * .35), .016, c, o, seed)


def smoke_stack(at, s, h, material=None):
    box(at, (s, s, h), material or mat("brick", "8a5a48", "68402f"))
    box((at[0], at[1], at[2] + h), (s * 1.25, s * 1.25, s * .3), stone("7d766a", "5d574d"))
    box((at[0], at[1], at[2] + h + s * .3), (s * .6, s * .6, .004), dark())


# --- Leaves -------------------------------------------------------------------

def cards(places, needles, c, o, middle, reach):
    """Flat pictures of leaves. places: [spot, the way it faces, its up, half its width,
    half its height]. They are lit as one round crown."""
    faces, normals = [], []
    for at, n, up, w, h in places:
        side = up.cross(n).normalized() * w
        faces.append([at - side - up * h, at + side - up * h, at + side + up * h, at - side + up * h])
        normals.append([((p - middle).normalized() * .8 + Vector((0, 0, .35))).normalized() for p in faces[-1]])
    o_ = mesh(faces, mat("needles" if needles else "leaf", c, o))
    o_["round"] = [v for f in normals for n in f for v in n]
    o_["depth"] = [min(1.0, .35 + .65 * ((p - middle).length / reach) ** 1.5) for f in faces for p in f]
    return o_


def core(puffs, needles=False, sides=9, rings=5, share=.86):
    """What fills a crown, so that nobody looks through it: a lumpy ball in every puff."""
    faces, normals, depth = [], [], []
    for at, r, open_ in puffs:
        def spot(a, b):
            up = math.pi * b / rings
            lump = 1 + .10 * math.sin(a * 3 + at.x * 40) * math.sin(up * 2 + at.y * 40)
            return Vector((math.cos(a) * math.sin(up), math.sin(a) * math.sin(up), math.cos(up))) * lump
        for b in range(rings):
            for a in range(sides):
                q = [spot(math.tau * u / sides, v) for u, v in ((a, b + 1), (a + 1, b + 1), (a + 1, b), (a, b))]
                faces.append([at + Vector((p.x * r.x, p.y * r.y, p.z * r.z)) * share for p in q])
                for p in q:
                    normals.append(p.normalized())
                    depth.append(open_ * (.42 + .40 * (p.z * .5 + .5)))
    o = mesh(faces, mat("needles" if needles else "leaf", "ffffff"))
    o["round"] = [v for n in normals for v in n]
    o["depth"] = depth
    o["core"] = 1


def tufts(puffs, count, size, c, o, seed):
    """Tufts of leaves all over round puffs, each puff lit as the ball it is. puffs: [middle,
    its radii, how open it lies]. count: of tufts."""
    rnd = random.Random(seed)
    faces, normals, depth = [], [], []
    whole = sum((p[1].x * p[1].z for p in puffs), 0)
    for at, r, open_ in puffs:
        n_ = max(4, round(count * r.x * r.z / whole))
        for k in range(n_):  # evenly over the ball, but few below
            z = 1 - 1.62 * (k + .5) / n_
            a = k * 2.39996 + rnd.uniform(-.3, .3)
            flat = math.sqrt(max(0, 1 - z * z))
            d = Vector((math.cos(a) * flat, math.sin(a) * flat, z))
            spot = at + Vector((d.x * r.x, d.y * r.y, d.z * r.z)) * rnd.uniform(.86, 1.02)
            n = (d + Vector((rnd.gauss(0, .38), rnd.gauss(0, .38), rnd.gauss(0, .38)))).normalized()
            up = n.cross(Vector((rnd.gauss(0, 1), rnd.gauss(0, 1), rnd.gauss(0, 1)))).normalized()
            s = size * rnd.uniform(.8, 1.25)
            side = up.cross(n).normalized() * s
            up = up * s
            f = [spot - side - up, spot + side - up, spot + side + up, spot - side + up]
            faces.append(f)
            for p in f:
                way = p - at
                normals.append((Vector((way.x / r.x, way.y / r.y, way.z / r.z)).normalized() + d * .5).normalized())
                depth.append(min(1, open_ * (.62 + .42 * (d.z * .5 + .5))))
    m = mesh(faces, mat("leaf", c, o))
    m["round"] = [v for n in normals for v in n]
    m["depth"] = depth


def broadleaf(seed, wide=1.0, tall=1.0, far=False):
    """A trunk that forks, under a crown of large round puffs."""
    rnd = random.Random(seed)
    bark = mat("rock", "7d6650", "54432f", .3)
    round_((0, 0, 0), .036, .22, bark, .02, 5 if far else 8, True, False)
    puffs = [(Vector((0, 0, .37 * tall)), Vector((.15 * wide, .15 * wide, .14)), .8)]
    for k in range(6):  # around the middle
        a = k * math.tau / 6 + rnd.uniform(-.3, .3)
        out, r = .135 * wide * rnd.uniform(.85, 1.15), rnd.uniform(.078, .108)
        puffs.append((Vector((math.cos(a) * out, math.sin(a) * out, (.27 + rnd.uniform(-.03, .06)) * tall)), Vector((r * wide, r * wide, r * .86)), .82))
    for k in range(4):  # and above
        a = k * math.tau / 4 + rnd.uniform(-.4, .4)
        out, r = .075 * wide * rnd.uniform(.8, 1.2), rnd.uniform(.075, .1)
        puffs.append((Vector((math.cos(a) * out, math.sin(a) * out, (.42 + rnd.uniform(-.02, .05)) * tall)), Vector((r * wide, r * wide, r * .9)), 1.0))
    if not far:
        for p in puffs[1:7]: beam((0, 0, .12), p[0], .014, bark)
    core(puffs, False, 6 if far else 9, 3 if far else 5)
    tufts(puffs, 64 if far else 430, .060 if far else .031, "ffffff", "ffffff", seed)


def leaves(blobs, count, size, c, o, seed, flat=0.0, scale=1.0):
    """The leaves of something small. count: of single leaves."""
    puffs = [(b[0], b[1], 1.0) for b in blobs]
    tufts(puffs, max(8, count // 14), max(size * 2.2, .012), c, o, seed)


def conifer(seed, tall=1.0, far=False):
    """Tiers of drooping boughs, each darker underneath."""
    rnd = random.Random(seed)
    round_((0, 0, 0), .026, .72 * tall, mat("rock", "70593f", "493727", .3), .003, 4 if far else 7, True, False)
    out, heights = [], []
    layers = 6 if far else 12
    for k in range(layers):
        f = k / (layers - 1)
        z = (.17 + .6 * f) * tall
        reach = (.205 * (1 - f) ** .9 + .032) * rnd.uniform(.92, 1.08)
        n = 5 if far else round(7 * (1 - f) + 5)
        for j in range(n):
            a = j * math.tau / n + k * .9 + rnd.uniform(-.2, .2)
            way = Vector((math.cos(a), math.sin(a), -.62)).normalized()
            side = Vector((-math.sin(a), math.cos(a), 0))
            long = reach * rnd.uniform(.9, 1.12)
            out.append((Vector((0, 0, z)) + way * long * .5, side.cross(way).normalized(), way, long * (.75 if far else .5), long * .56))
    for a in (0, 1.57):  # the tip
        out.append((Vector((0, 0, .77 * tall)), Vector((math.cos(a), math.sin(a), 0)), Vector((0, 0, -1)), .035, .07))
    o = cards(out, True, "ffffff", "ffffff", Vector((0, 0, .3 * tall)), .3 * tall)
    normals, depth = [], []  # as if it were one cone, open at the ends of its boughs
    for at, n, up, w, h in out:
        side = up.cross(n).normalized() * w
        for p in (at - side - up * h, at + side - up * h, at + side + up * h, at - side + up * h):
            flat = Vector((p.x, p.y, 0))
            normals += list((flat.normalized() * .85 + Vector((0, 0, .5))).normalized())
            wide = .215 * (1 - min(1, max(0, p.z / tall - .12) / .68)) + .03
            depth.append(min(1, .30 + .75 * min(1, flat.length / wide) ** 1.3))
    o["round"], o["depth"] = normals, depth
    tiers = 3 if far else 5
    for k in range(tiers):
        f = k / tiers
        r = .13 * (1 - f) + .012
        core([(Vector((0, 0, (.2 + .56 * f) * tall)), Vector((r, r, .13 * tall)), .55)], True, 6, 3, 1)


@model
def oak_1(): broadleaf(1)
@model
def oak_2(): broadleaf(14, 1.12, .94)
@model
def pine_1(): conifer(1)
@model
def oak_1_far(): broadleaf(1, far=True)
@model
def oak_2_far(): broadleaf(14, 1.12, .94, far=True)
@model
def pine_1_far(): conifer(1, far=True)


# --- Houses -------------------------------------------------------------------

def swept(at, size, rise, material, wall, turn=0.0, over=.024, thick=.013):
    """A steep roof whose foot flares out over the wall, its ridge along x before the turn."""
    w, d = size[0] / 2, size[1] / 2
    line = [(0, rise), (d * .55, rise * .40), (d, 0), (d + over, -rise * .13)]  # from the ridge down
    faces = []
    for s in (-1, 1):
        for (y0, z0), (y1, z1) in zip(line, line[1:]):
            top = [(-w - over, s * y0, z0 + thick), (w + over, s * y0, z0 + thick), (w + over, s * y1, z1 + thick), (-w - over, s * y1, z1 + thick)]
            faces.append(top if s < 0 else top[::-1])
            low = [(x, y, z - thick) for x, y, z in top]
            faces.append(low[::-1] if s < 0 else low)
            for a, b in ((0, 3), (1, 2)):
                e = [top[a], low[a], low[b], top[b]]
                faces.append(e if (s < 0) == (a == 0) else e[::-1])
        y, z = s * line[-1][0], line[-1][1]
        e = [(-w - over, y, z), (w + over, y, z), (w + over, y, z + thick), (-w - over, y, z + thick)]
        faces.append(e if s < 0 else e[::-1])
    mesh([turned(f, at, turn) for f in faces], material)
    ends = []
    for s in (-1, 1):
        f = [(s * w, -d, 0), (s * w, d, 0), (s * w, d * .55, rise * .40), (s * w, 0, rise), (s * w, -d * .55, rise * .40)]
        ends.append(f if s > 0 else f[::-1])
    mesh([turned(f, at, turn) for f in ends], wall)
    ridge = turned([(-w - over, 0, rise + thick), (w + over, 0, rise + thick)], at, turn)
    beam(ridge[0], ridge[1], .012, material)


def lit_window(at, size, face, shutters):
    """A window with a warm light behind it, between shutters."""
    opening(at, size, face, mat("plain", "e9b765", "c98a3a", 1, .4, .22), wood("8a6238", "6b4a2a"))
    x, y, z = at
    for s in (-1, 1):
        off = s * (size[0] / 2 + .009)
        if face == "y": box((x + off, y - .003, z), (.011, .005, size[1]), shutters)
        else: box((x, y + off, z), (.005, .011, size[1]), shutters)


def cottage(roof, wall, along, seed, annex=False, floors=1, shutters="4f7a68"):
    turn = 0 if along == "x" else math.pi / 2
    w, d, h = .205, .145, .072
    paint = wood(shutters, shutters)
    def size(grow=0): return (w + grow, d + grow) if along == "x" else (d + grow, w + grow)
    box((0, 0, 0), (*size(.014), .02), stone("a59d8c", "7e7665", .6))
    z = .018
    for k in range(floors):  # each stands out a little over the one below
        grow = .014 * k
        box((0, 0, z), (*size(grow), h), stone("b5ab97", "8f8672", .7) if floors > 1 and k == 0 else wall)
        if floors == 1 or k > 0: timbers((0, 0, z), (*size(grow), h), 0, 3 if along == "x" else 2, "8a6442")
        z += h
    grow = .014 * (floors - 1)
    swept((0, 0, z), (w + grow, d + grow), .115, roof, wall, turn)
    fx, fy = size()[0] / 2, -size()[1] / 2
    door = wood("8a5a34", "6b4326")
    top = z - h + .026
    if along == "x":
        opening((-.035, fy, .018), (.032, .055), "y", door)
        box((-.035, fy - .014, .076), (.052, .03, .006), roof, 0)
        lit_window((.045, fy, .04), (.026, .026), "y", paint)
        lit_window((fx, 0, .04), (.026, .026), "x", paint)
        if floors > 1:
            for x in (-.05, .05): lit_window((x, fy - grow / 2, top), (.024, .026), "y", paint)
            lit_window((fx + grow / 2, 0, top), (.024, .026), "x", paint)
    else:
        opening((fx, .035, .018), (.032, .055), "x", door)
        box((fx + .014, .035, .076), (.03, .052, .006), roof, 0)
        lit_window((fx, -.045, .04), (.026, .026), "x", paint)
        lit_window((0, fy, .04), (.026, .026), "y", paint)
        if floors > 1:
            for y in (-.05, .05): lit_window((fx + grow / 2, y, top), (.024, .026), "x", paint)
            lit_window((0, fy - grow / 2, top), (.024, .026), "y", paint)
    for s in (-1, 1):  # and on the sides that look away
        if along == "x":
            lit_window((s * .05, -fy, .04), (.026, .026), "y", paint)
            if floors > 1: lit_window((s * .05, -fy + grow / 2, top), (.024, .026), "y", paint)
        else:
            lit_window((-fx, s * .045, .04), (.026, .026), "x", paint)
            if floors > 1: lit_window((-fx - grow / 2, s * .05, top), (.024, .026), "x", paint)
    c = (-.055, .03) if along == "x" else (-.03, .055)
    smoke_stack((*c, z + .03), .026, .085, stone("a0978a", "787064", .5))
    if annex:
        p = (-.135, 0) if along == "x" else (0, .135)
        box((*p, 0), (.075, .1, .05), wood("a07a52", "7d5c3b")); hip((*p, .05), (.075, .1), .038, mat("thatch", "c9ab69", "94793f"), 0, .012)
    bush((size()[0] / 2 + .02, -size()[1] / 2 - .012, 0), .024, seed, "7da03f", "567a2a")
    bush((-size()[0] / 2 - .016, -size()[1] / 2 + .01, 0), .018, seed + 9, "8aa844", "5f8030")
    if seed % 2: barrel((-size()[0] / 2 + .02, -size()[1] / 2 - .025, 0), .012)

@model
def house_1(): cottage(tiles("d07f58", "b8623f", 1.0), plaster("f0e2c6", "d8c39b"), "x", 1, floors=2)
@model
def house_2(): cottage(tiles("d99064", "c07248", 1.0), plaster("ecd9b4", "cfb585"), "x", 2, True, shutters="a5503c")
@model
def house_3(): cottage(tiles("c97050", "ae573a", 1.0), plaster("f3e8d2", "dccbaa"), "y", 3, floors=2, shutters="47708c")
@model
def house_4(): cottage(tiles("7f9c78", "66835f", 1.0), plaster("ead6ae", "cdb283"), "x", 4)
@model
def house_5(): cottage(tiles("7487a8", "5c6f92", 1.0), stone("b9ae99", "8f8571", .7), "y", 5, True, shutters="b08a3c")


# --- Buildings ----------------------------------------------------------------

@model
def town_hall():
    s, p = stone(), plaster("ddd3bd", "bcae90")
    blue = tiles("5f83b4", "48699a")
    box((0, .03, 0), (.72, .5, .05), s)
    box((0, .03, .05), (.68, .46, .2), p); timbers((0, .03, .05), (.68, .46, .2), 0, 6)
    gable((0, .03, .25), (.68, .46), .24, blue, p)
    box((.12, -.2, .05), (.2, .12, .2), p); gable((.12, -.2, .25), (.12, .2), .13, blue, p, math.pi / 2, .02)
    opening((.12, -.26, .05), (.08, .13), "y", wood("56381f", "3c2715"), stone("8a8375", "68624f", .5))
    for x in (-.26, -.15, -.05, .28): opening((x, -.2, .12), (.05, .075), "y", glass())
    for y in (-.1, .03, .16): opening((.34, y, .12), (.05, .075), "x", glass())
    box((-.17, .03, .3), (.17, .17, .36), stone("b1a894", "8b8371")); hip((-.17, .03, .66), (.17, .17), .22, blue, 0, .025)
    opening((-.17, -.055, .52), (.06, .08), "y", dark()); opening((-.085, .03, .52), (.06, .08), "x", dark())
    beam((-.17, .03, .86), (-.17, .03, .98), .009, gold()); ball((-.17, .03, .88), .016, gold())
    for k in range(3): box((.12, -.28 - k * .025, 0), (.14, .03, .045 - k * .014), s)
    bush((-.3, -.27, 0), .045, 3); bush((-.18, -.28, 0), .038, 4)


@model
def temple():
    m, w = mat("stone", "cfc8b8", "aca491", 1.6), mat("plain", "d6d0c2", "b3ab99")
    for k in range(3): box((0, 0, k * .025), (.84 - k * .06, .66 - k * .06, .026), m)
    box((0, .02, .075), (.5, .34, .28), m)
    for x in range(6):
        for y in (-.24, .24):
            c = (-.325 + x * .13, y)
            round_((*c, .075), .026, .27, w, .021, 14); box((*c, .335), (.062, .062, .018), w); box((*c, .072), (.062, .062, .014), w)
    for y in (-.08, .08):
        for x in (-.325, .325): round_((x, y, .075), .026, .27, w, .021, 14); box((x, y, .335), (.062, .062, .018), w)
    box((0, 0, .352), (.76, .58, .04), w)
    gable((0, 0, .392), (.74, .56), .17, tiles("8b78b4", "705e9a"), w, 0, .03)
    opening((.25, 0, .077), (.1, .2), "x", gold()); opening((0, -.15, .077), (.1, .2), "y", dark())
    ball((.4, 0, .6), .035, gold()); beam((.4, 0, .5), (.4, 0, .6), .012, gold())
    for x, y in ((.36, -.36), (-.38, -.36)):
        round_((x, y, 0), .03, .06, w, .024, 12); round_((x, y, .06), .022, .025, mat("plain", "ffb347", "ff7a1a", 1, .5, 1.6), .004, 8)


@model
def school():
    p, r = plaster("d8cdb6", "b5a78b"), tiles("5f8f8c", "497573")
    box((0, .04, 0), (.7, .4, .04), stone()); box((0, .04, .04), (.66, .36, .19), p); timbers((0, .04, .04), (.66, .36, .19), 0, 6, "4d3a2a")
    hip((0, .04, .23), (.66, .36), .19, r, 0, .045, .34)
    box((-.0, .04, .36), (.11, .11, .14), plaster()); hip((0, .04, .5), (.11, .11), .12, r, 0, .02); ball((0, .04, .63), .013, gold())
    opening((0, -.015, .4), (.04, .06), "y", dark()); opening((.055, .04, .4), (.04, .06), "x", dark())
    for x in (-.26, -.15, .15, .26): opening((x, -.14, .1), (.055, .07), "y", glass())
    for y in (-.06, .12): opening((.33, y, .1), (.055, .07), "x", glass())
    opening((0, -.14, .042), (.07, .12), "y", wood("6a4526", "4c3019"))
    fence([(-.42, -.3), (-.08, -.3)]); fence([(.08, -.3), (.42, -.3), (.42, .1)])
    bush((-.32, -.2, 0), .04, 7); bush((.27, -.21, 0), .036, 8)


@model
def barracks():
    s, r = stone("a0937c", "7b705d"), tiles("8c3f33", "672b23")
    box((-.05, .16, 0), (.72, .32, .24), s); gable((-.05, .16, .24), (.72, .32), .18, r, s)
    for x in (-.32, -.18, .1, .22): opening((x, 0, .12), (.035, .07), "y", dark())
    opening((-.04, 0, .0), (.09, .13), "y", wood("4c321d", "352213"))
    box((.36, .2, 0), (.17, .17, .44), s)
    for a in (-.065, 0, .065):
        for b in (-.065, 0, .065):
            if a or b: box((.36 + a, .2 + b, .44), (.04, .04, .035), s)
    opening((.36, .115, .28), (.03, .07), "y", dark()); opening((.445, .2, .28), (.03, .07), "x", dark())
    beam((.36, .2, .44), (.36, .2, .74), .011, wood())
    mesh([[(.36, .2, .73), (.36, .2, .62), (.45, .15, .6), (.52, .13, .64), (.52, .13, .73), (.44, .16, .72)], [(.36, .2, .73), (.44, .16, .72), (.52, .13, .73), (.52, .13, .64), (.45, .15, .6), (.36, .2, .62)]], mat("plain", "a83a2c", "7c261c"))
    fence([(-.44, -.05), (-.44, -.42), (.44, -.42), (.44, -.02)], .09)
    for x in (-.25, -.05):  # what they practise on
        beam((x, -.25, 0), (x, -.25, .15), .016, wood()); beam((x - .05, -.25, .11), (x + .05, -.25, .11), .014, wood()); round_((x, -.25, .05), .024, .075, mat("thatch", "b99c5c", "8a7140"), .026, 10); ball((x, -.25, .15), .02, mat("thatch", "b99c5c", "8a7140"), 2)
    for k in range(6): beam((.2 + k * .022, -.2, 0), (.2 + k * .022, -.14, .2), .007, wood("8d6b48")); round_((.2 + k * .022, -.138, .2), .007, .03, iron(), .001, 6)
    beam((.18, -.165, .12), (.34, -.165, .12), .012, wood())


@model
def walls():
    s, t = stone("a59d8c", "7f7868"), stone("aba392", "857d6c")
    def tower(x, y, h=.42, r=.105):
        round_((x, y, 0), r * 1.1, .05, t, r, 24); round_((x, y, .04), r, h, t, r * .97, 24); round_((x, y, .04 + h), r * 1.14, .05, t, None, 24)
        for k in range(9):
            a = k * math.tau / 9; box((x + math.cos(a) * r * 1.02, y + math.sin(a) * r * 1.02, .09 + h), (.04, .04, .04), t, a)
        opening((x, y - r, .2), (.018, .06), "y", dark()); opening((x + r, y, .26), (.018, .06), "x", dark())
    def wall(a, b):
        a, b = Vector((*a, 0)), Vector((*b, 0)); w = b - a; turn = math.atan2(w.y, w.x)
        box((a + b) / 2, (w.length, .08, .26), s, turn)
        n = int(w.length / .07)
        for k in range(n): box(tuple(a.lerp(b, (k + .5) / n) + Vector((0, 0, .26)) - Vector((-math.sin(turn), math.cos(turn), 0)) * .028), (.038, .024, .035), s, turn)
    P = ((-.38, -.38), (.38, -.38), (.38, .38), (-.38, .38))
    wall(P[3], P[2]); wall(P[0], P[3]); wall(P[0], P[1]); wall(P[1], P[2])
    for p in P: tower(*p)
    for x in (-.115, .115): tower(x, -.4, .34, .062)
    box((0, -.38, 0), (.16, .12, .36), s); opening((0, -.44, 0), (.1, .19), "y", wood("4a3220", "332114", .8), stone("8a8375", "68624f", .5))
    box((0, .08, 0), (.3, .26, .32), s); hip((0, .08, .32), (.3, .26), .2, tiles("5b5f66", "42454b"), 0, .025)
    opening((0, -.05, .16), (.04, .08), "y", glass()); opening((.15, .08, .16), (.04, .08), "x", glass())


@model
def sawmill():
    w = wood("8a6846", "684c31"); r = wood("6b5a48", "4c3f32", 1.4)
    box((-.12, .12, 0), (.46, .34, .2), w); gable((-.12, .12, .2), (.46, .34), .17, r, w)
    opening((-.1, -.05, 0), (.13, .15), "y", dark()); opening((.11, .12, .08), (.06, .06), "x", dark())
    for x, y in ((.16, -.04), (.42, -.04), (.42, .28), (.16, .28)): beam((x, y, 0), (x, y, .17), .02, wood())
    mesh([[(.1, -.08, .23), (.46, -.08, .165), (.46, .32, .165), (.1, .32, .23)]], r)
    bpy.ops.mesh.primitive_cylinder_add(radius=.075, depth=.006, vertices=40, location=(.29, .1, .1), rotation=(math.pi / 2, 0, 0)); bpy.context.object.data.materials.append(mat("plain", "b8bcc0", "8d9196", 1, .3, 0, .9))
    box((.29, .1, 0), (.24, .1, .07), wood("9b7a52", "7a5c3a"))
    logs((-.18, -.27, 0), 4, .34, .028); logs((.28, -.26, 0), 3, .24, .028)
    for k in range(6): box((-.42, .1, k * .013), (.08, .3, .011), wood("c39b64", "a37c48"), .02 * (k % 3 - 1))


@model
def granary():
    m, th = plaster("d8c49a", "b39c70"), mat("thatch", "b59a5e", "7d673a")
    for x, y, h in ((-.2, .18, .34), (.2, .16, .38), (0, -.18, .3)):
        for k in range(8):
            a = k * math.tau / 8; box((x + math.cos(a) * .12, y + math.sin(a) * .12, 0), (.03, .03, .04), stone())
        round_((x, y, .04), .155, h, m, .15, 28)
        for z in (.1, .2, .3):
            if z < h: round_((x, y, .04 + z), .158, .012, wood("6e5038"), None, 28, True, False)
        round_((x, y, .03 + h), .2, .2, th, .012, 28)
        opening((x + .02, y - .152, .12), (.055, .08), "y", wood("5b3f28", "432d1c"))
    for k, p in enumerate(((.26, -.24), (.33, -.19), (.31, -.28), (-.3, -.22))): ball((*p, .03), (.035, .03, .038), mat("plain", "c0a673", "97804f"), 3)
    ball((.3, -.235, .07), (.032, .035, .03), mat("plain", "c0a673", "97804f"), 3)


@model
def market():
    for x, y, c, turn in ((-.22, .2, "b0493a", 0), (.22, .2, "4a6d94", 0), (-.24, -.18, "c79a3e", 0), (.2, -.18, "5f8a55", 0)):
        for a in (-.13, .13):
            for b in (-.1, .1): beam((x + a, y + b, 0), (x + a, y + b, .2 if b > 0 else .17), .012, wood())
        n = 8
        for k in range(n):  # a striped cloth
            u, v = x - .16 + .32 * k / n, x - .16 + .32 * (k + 1) / n
            m = mat("plain", c if k % 2 else "e2d8c3")
            mesh([[(u, y - .15, .155), (v, y - .15, .155), (v, y, .25), (u, y, .25)], [(u, y, .25), (v, y, .25), (v, y + .14, .19), (u, y + .14, .19)], [(u, y - .15, .13), (v, y - .15, .13), (v, y - .15, .155), (u, y - .15, .155)]], m)
        box((x, y - .07, 0), (.26, .09, .075), wood("8d6b48", "6a4e33"))
        rnd = random.Random(c)
        for k in range(26): ball((x + rnd.uniform(-.115, .115), y - .07 + rnd.uniform(-.035, .035), .083), .0115, mat("plain", rnd.choice(["c0392b", "d9932f", "7f9e3a", "b86a35", "d8c06a"])), 1)
    for p in ((-.02, .05), (.03, .09), (.0, -.3), (.4, 0)): crate((*p, 0), .055, p[0] * 9)
    for p in ((-.42, .02), (-.4, -.04), (.03, -.02)): barrel((*p, 0), .027)


def forge(roof, wall, seed):
    box((0, .08, 0), (.52, .4, .2), wall); hip((0, .08, .2), (.52, .4), .2, roof, 0, .045, .16)
    opening((-.1, -.12, 0), (.15, .15), "y", mat("plain", "ff5a12", "b83206", .8, .6, .7), stone("6a655d", "4b4741", .5))
    opening((.14, -.12, .07), (.06, .07), "y", glass()); opening((.26, .1, .07), (.07, .07), "x", glass())


@model
def smithy():
    forge(tiles("55565c", "3b3c41"), stone("8c857a", "69635a"), 1)
    smoke_stack((-.16, .17, .2), .085, .36, stone("7d766a", "5b564c"))
    round_((-.1, -.29, 0), .034, .06, wood("6e5038"), None, 14); box((-.1, -.29, .06), (.075, .032, .03), iron())
    barrel((.12, -.24, 0), .032); logs((.33, -.16, 0), 3, .18, .02, "y")
    for k in range(3): beam((.2 + k * .025, -.16, 0), (.2 + k * .025, -.13, .14), .008, iron())


@model
def smelter():
    b = mat("brick", "8f5a45", "6b3e2e", 1.2)
    round_((-.14, .1, 0), .24, .3, b, .15, 28); round_((-.14, .1, .3), .15, .3, b, .085, 28); round_((-.14, .1, .6), .1, .035, stone(), None, 24)
    opening((-.14, -.12, .02), (.12, .13), "y", mat("plain", "ff6a18", "c03a06", .8, .6, .8), stone("6a655d", "4b4741", .5))
    box((.24, .14, 0), (.32, .3, .17), stone("8a8174", "67604f")); gable((.24, .14, .17), (.32, .3), .13, tiles("55504c", "3b3734"), stone())
    opening((.4, .14, 0), (.09, .12), "x", dark())
    for k in range(9): boulder((.14 + (k % 4) * .055, -.25 - (k % 3) * .035, .02), .035, k, "4c4540", "2a2623")
    for k in range(7): boulder((-.36 + (k % 3) * .05, -.22 - (k % 2) * .05, .02), .036, k + 20, "a06a45", "6e452c")


@model
def kiln():
    b = mat("brick", "a5654a", "7d4632", 1.2)
    for k in range(9):
        a, c = k / 9 * math.pi / 2, (k + 1) / 9 * math.pi / 2
        round_((-.1, .06, .12 + math.sin(a) * .24), .26 * math.cos(a), .24 * (math.sin(c) - math.sin(a)), b, .26 * math.cos(c), 30, True, k == 8)
    round_((-.1, .06, 0), .27, .125, b, .26, 30); round_((-.1, .06, .34), .055, .2, b, .045, 18)
    opening((-.1, -.2, .0), (.12, .13), "y", mat("plain", "ff6214", "b83606", .8, .6, .75), stone("6a655d", "4b4741", .5))
    logs((.3, .14, 0), 4, .22, .024, "y")
    for k in range(4): box((.27, -.2, k * .028), (.17, .1, .026), mat("brick", "b06a4c", "8a4c36"), .05 * (k % 2))
    for k, p in enumerate(((.06, -.31), (.12, -.33), (.1, -.27), (-.32, -.24))): round_((*p, 0), .018, .03, mat("plain", "b8744f", "8d5436"), .028, 14); round_((*p, .03), .028, .025, mat("plain", "b8744f", "8d5436"), .014, 14)


@model
def vineyard():
    for r in range(5):
        y = -.38 + r * .125
        for k in range(8):
            x = -.42 + k * .12
            if r > 2 and x > .02: continue
            beam((x, y, 0), (x, y, .1), .009, wood())
        end = -.0 if r > 2 else .42
        n = int((end + .42) / .05)
        leaves([(Vector((-.42 + (end + .42) * (k + .5) / n, y, .075)), Vector((.035, .024, .04))) for k in range(n)], n * 110, .0125, "6c7f38", "47592a", r)
        rnd = random.Random(r)
        for k in range(n * 3): ball((rnd.uniform(-.42, end), y - .024, rnd.uniform(.04, .08)), .0075, mat("plain", "5a2e55", "37193a"), 1)
    p = plaster()
    box((.24, .24, 0), (.32, .28, .18), p); timbers((.24, .24, 0), (.32, .28, .18)); gable((.24, .24, .18), (.32, .28), .15, tiles("7a4650", "5a313a"), p)
    opening((.24, .1, 0), (.09, .12), "y", wood("5b3f28", "432d1c")); opening((.4, .24, .08), (.05, .06), "x", glass())
    for q in ((.08, .1), (.05, .16)): barrel((*q, 0), .032)


@model
def quarry():
    s = mat("rock", "a29c90", "6c675e")
    for k in range(3):  # cut steps
        a = .42 - k * .1
        for x, y, w, d in ((0, a, 2 * a, .1), (-a, 0, .1, 2 * a)): box((x, y, 0), (w + .1, d, .24 - k * .075), stone("a9a396", "837d71", 3.0))
    for k in range(10):
        rnd = random.Random(k); boulder((rnd.uniform(-.45, -.3) if k % 2 else rnd.uniform(-.4, .4), rnd.uniform(-.3, .4) if k % 2 else .43, .2), rnd.uniform(.06, .1), k, "a29c90", "6c675e")
    for p in ((.12, -.12, 0), (.22, -.05, 0), (.17, -.09, .075), (-.05, -.28, 0), (.33, -.22, 0)): box(p, (.1, .075, .072), mat("rock", "c2bcae", "9c9588"), p[0] * 2)
    beam((.3, .22, 0), (.24, .1, .42), .024, wood()); beam((.18, .22, 0), (.24, .1, .42), .024, wood()); beam((.24, .24, .2), (.24, -.04, .47), .02, wood()); beam((.24, -.04, .47), (.24, -.04, .16), .005, wood("b8a27a")); box((.24, -.04, .1), (.075, .06, .06), mat("rock", "c2bcae", "9c9588"))
    for k in range(14):
        rnd = random.Random(k + 50); boulder((rnd.uniform(-.25, .45), rnd.uniform(-.42, -.2), .008), rnd.uniform(.012, .028), k + 50, "a9a396", "7a7468")


@model
def mine():
    for k, (x, y, z, r) in enumerate(((-.05, .24, .1, .34), (.24, .22, .06, .24), (-.32, .2, .05, .24), (-.05, .3, .32, .2), (.12, .34, .22, .22), (.4, .3, .02, .16), (-.4, .05, .0, .14))): boulder((x, y, z), r, k + 3, "857f75", "524d46")
    box((.0, -.02, 0), (.2, .16, .22), dark())
    w = wood("7d5d3f", "573f29")
    for x in (-.11, .11): beam((x, -.11, 0), (x, -.11, .23), .035, w)
    beam((-.15, -.11, .24), (.15, -.11, .24), .04, w); mesh([[(-.095, -.105, 0), (.095, -.105, 0), (.095, -.105, .22), (-.095, -.105, .22)]], dark())
    for x in (-.035, .035): beam((x, -.1, .008), (x, -.44, .008), .009, iron())
    for k in range(8): beam((-.06, -.13 - k * .042, .003), (.06, -.13 - k * .042, .003), .015, w)
    box((0, -.3, .03), (.09, .12, .06), iron(), 0, 1.15)
    for k in range(6): boulder((-.02 + (k % 3) * .022, -.33 + (k // 3) * .045, .095), .025, k + 9, "a0633c", "6b3e24")
    for k in range(9): boulder((.2 + (k % 4) * .05, -.22 - (k % 3) * .045, .02), .038, k + 30, "a0633c", "6b3e24")
    box((-.28, -.26, 0), (.13, .1, .09), wood()); hip((-.28, -.26, .09), (.13, .1), .06, wood("6b5a48", "4c3f32"), 0, .02)


@model
def shrine():
    s = mat("rock", "aaa79e", "6f6d66")
    for k in range(8):
        a = k * math.tau / 8 + .2; h = .2 + .05 * ((k * 7) % 3)
        o = ball((math.cos(a) * .36, math.sin(a) * .36, h * .42), (.05, .038, h * .62), s, 2, .3, k + 60, (.05 * (k % 3 - 1), .06, a))
    for k in range(2): round_((0, 0, k * .035), .16 - k * .04, .036, stone(), None, 24)
    ball((0, 0, .32), (.055, .045, .3), s, 2, .22, 77)
    ball((.0, -.044, .4), .022, mat("plain", "ffe08a", "ffc04a", 1, .5, 1.6), 3)
    for k in range(5): a = k * 1.3; bush((math.cos(a) * .26, math.sin(a) * .26, 0), .024, k, "6d8038", "48602a")


# --- Animals ------------------------------------------------------------------

def beast(coat, belly, socks, tall, long, neck, head, tail, horns=None, thick=1.0, ears=.03, snout=.5, spots=False):
    """Looks to the right of the picture, which is where x and y grow together. Drawn round,
    with a large head and large eyes. neck and head: how far forward and how high they end."""
    d = Vector((1, 1, 0)).normalized(); side = Vector((-d.y, d.x, 0))
    f, pale, low, ink = mat("plain", coat), mat("plain", belly), mat("plain", socks), mat("plain", "2c2028")
    def at(a, z, s=0.0): return d * a + side * s + Vector((0, 0, z))
    def egg(p, a, b, c, m, up=0.0, n=3):
        o = ball((0, 0, 0), 1, m, n); o.data.update()
        for v in o.data.vertices:
            x, y, z = v.co; v.co = d * (x * a * math.cos(up) - z * c * math.sin(up)) + side * (y * b) + Vector((0, 0, x * a * math.sin(up) + z * c * math.cos(up)))
        o.matrix_world = Matrix.Translation(p); return o
    r = .036 * thick
    egg(at(0, tall), long * .50, r * 1.02, r * 1.16, f, .06); egg(at(.004, tall - r * .34), long * .44, r * .86, r * .90, pale, .06)
    for a, s_ in ((-long * .32, .019), (-long * .30, -.019), (long * .30, .019), (long * .32, -.019)):
        s_ *= thick; bent([at(a, tall - .006, s_), at(a + (.010 if a < 0 else .002), tall * .48, s_), at(a, .020, s_)], r * .50, .0100 * thick, f, 8); bent([at(a, .026, s_), at(a, .012, s_), at(a + .003, .004, s_)], .0112 * thick, .0125 * thick, low, 8)
    n0, n1, h = at(long * .30, tall + .004), at(*neck), at(*head); on = (h - n1).normalized(); up = math.atan2(on.z, on.dot(d))
    bent([n0, n0.lerp(n1, .5) + d * .004, n1], r * .92, r * .56, f, 10)
    R = r * .84; egg(n1 + d * .006, R * 1.12, R, R * 1.02, f, up * .4)
    egg(n1.lerp(h, snout) + Vector((0, 0, -R * .20)), R * .84, R * .56, R * .52, pale, up); ball(n1.lerp(h, snout) + on * R * .80 + Vector((0, 0, -R * .06)), R * .20, ink, 2)
    for s_ in (-1, 1):
        e = n1 + d * (.006 + R * .62) + side * s_ * R * .72 + Vector((0, 0, R * .22)); ball(e, (R * .17, R * .17, R * .27), ink, 2); ball(e + side * s_ * R * .10 + d * R * .06 + Vector((0, 0, R * .10)), R * .075, mat("plain", "ffffff"), 1)
        b = n1 + side * s_ * R * .62 + Vector((0, 0, R * .72)) - d * R * .2; bent([b, b + side * s_ * ears * .42 + Vector((0, 0, ears * .55)), b + side * s_ * ears * .62 + Vector((0, 0, ears * 1.15))], R * .30, .001, f, 7)
        if horns == "straight": b = n1 + side * s_ * R * .34 + Vector((0, 0, R * .8)); bent([b, b + side * s_ * .010 + d * -.014 + Vector((0, 0, .040)), b + side * s_ * .012 + d * -.022 + Vector((0, 0, .085))], .0062, .0012, mat("plain", "5a4438"), 7)
        elif horns:
            m = mat("plain", "e2c89a"); b = n1 + side * s_ * R * .36 + Vector((0, 0, R * .8)); p = [b, b + side * s_ * .030 + d * -.012 + Vector((0, 0, .034)), b + side * s_ * .040 + d * .004 + Vector((0, 0, .078))]
            bent(p, .0066, .002, m, 7); bent([p[1], p[1] + d * .020 + Vector((0, 0, .012)), p[1] + d * .028 + Vector((0, 0, .032))], .0050, .0015, m, 6); bent([p[1].lerp(p[2], .5), p[1].lerp(p[2], .5) + d * .018 + Vector((0, 0, .008)), p[1].lerp(p[2], .5) + d * .024 + Vector((0, 0, .024))], .0044, .0015, m, 6)
    t0 = at(-long * .46, tall + .010); bent([t0, t0 - d * tail[0] * .5 + Vector((0, 0, tail[1] * .25 + .006)), t0 - d * tail[0] + Vector((0, 0, tail[1]))], .012 * thick, .004 if tail[0] > .03 else .008, f if tail[0] > .03 else pale, 8)
    if spots:
        for k in range(7):
            for s_ in (-1, 1): a = (-.34 + .11 * k) * long; q = .55 + .25 * (k % 2); ball(at(a, tall + r * 1.10 * q, s_ * r * math.sqrt(max(0, 1 - q * q)) * .92), (.0052, .0052, .0040), mat("plain", "fbeed2"), 1)

@model
def deer(): beast("c98d52", "f3e0bd", "7a5238", .108, .15, (.088, .185), (.126, .176), (.018, .014), True, spots=True)
@model
def deer_graze(): beast("c98d52", "f3e0bd", "7a5238", .108, .15, (.112, .068), (.138, .034), (.018, .014), None, spots=True)
@model
def wolf(): beast("8f939d", "e6e8ee", "6c7080", .078, .14, (.090, .108), (.130, .098), (.062, -.018), None, .98, .034, .62)


# --- Shapes for what others build ----------------------------------------------

def lathe(at, profile, material, sides=20, smooth=True):
    """profile: [radius, height] from the bottom to the top."""
    for (r0, z0), (r1, z1) in zip(profile, profile[1:]):
        ring = [(math.cos(i * math.tau / sides), math.sin(i * math.tau / sides)) for i in range(sides)]
        long = math.hypot(r1 - r0, z1 - z0)
        faces = []
        for i in range(sides):
            c, d = ring[i], ring[(i + 1) % sides]
            f = [(at[0] + c[0] * r0, at[1] + c[1] * r0, at[2] + z0), (at[0] + d[0] * r0, at[1] + d[1] * r0, at[2] + z0),
                 (at[0] + d[0] * r1, at[1] + d[1] * r1, at[2] + z1), (at[0] + c[0] * r1, at[1] + c[1] * r1, at[2] + z1)]
            faces.append([Vector(p) for p in f])
        o = mesh(faces, material)
        o["own_uv"] = True
        uv = o.data.uv_layers[0]
        w = math.tau * max(r0, r1) / sides
        up = sum(math.hypot(b[0] - a[0], b[1] - a[1]) for a, b in zip(profile, profile[1:]) if b[1] <= z0 + 1e-6)
        for i, p in enumerate(o.data.polygons):
            for l, q in zip(p.loop_indices, ((i * w, up), (i * w + w, up), (i * w + w, up + long), (i * w, up + long))):
                uv.data[l].uv = q
            p.use_smooth = smooth
        o["lathe"] = [z0, r0, z1, r1]


def dome(at, r, h, material, sides=20, steps=7, share=1.0):
    lathe(at, [(r * math.cos(k / steps * math.pi / 2 * share), h * math.sin(k / steps * math.pi / 2 * share)) for k in range(steps + 1)], material, sides)


def bent(points, r0, r1, material, sides=7):
    """A horn, a branch or a tail through some points."""
    P = [Vector(p) for p in points]
    path = []
    for i in range(len(P) - 1):  # rounded
        a, b, c, d = P[max(i - 1, 0)], P[i], P[i + 1], P[min(i + 2, len(P) - 1)]
        for k in range(4):
            t = k / 4
            path.append(.5 * ((2 * b) + (c - a) * t + (2 * a - 5 * b + 4 * c - d) * t * t + (3 * b - a - 3 * c + d) * t ** 3))
    path.append(P[-1])
    rings = []
    for i, p in enumerate(path):
        way = (path[min(i + 1, len(path) - 1)] - path[max(i - 1, 0)]).normalized()
        u = way.cross(Vector((.3, .9, .2))).normalized()
        v = way.cross(u)
        r = r0 + (r1 - r0) * i / (len(path) - 1)
        rings.append([p + (u * math.cos(k * math.tau / sides) + v * math.sin(k * math.tau / sides)) * r for k in range(sides)])
    mesh([[a[k], a[(k + 1) % sides], b[(k + 1) % sides], b[k]] for a, b in zip(rings, rings[1:]) for k in range(sides)], material, True)


def bone(): return mat("plaster", "dfd3b4", "b7a67e")
def warm(): return mat("plain", "ffb648", "ff8a22", 1, .6, .8)
def moss(at, r, seed): bush(at, r, seed, "5f7d38", "3f5a26")


# --- Elves: living wood, white walls and leaf-green roofs ------------------------

def elf_roof(at, r, h, c="5a7f45", o="3b5a2f"):
    lathe(at, [(r * 1.12, -.012), (r * 1.1, .0), (r * .72, h * .2), (r * .42, h * .45), (r * .2, h * .72), (0.004, h)], tiles(c, o, .7), 18)
    ball((at[0], at[1], at[2] + h), .009, gold(), 1)

def elf_house(k):
    w = plaster("fbf5e4", "e2d8bc")
    r = (.1, .088, .095)[k]
    round_((0, 0, 0), r * 1.05, .02, stone("9a9684", "6f6c5c", .6), None, 18)
    round_((0, 0, .02), r, .1, w, r * .92, 18)
    for a in range(6): beam((math.cos(a * 1.047) * r, math.sin(a * 1.047) * r, .015), (math.cos(a * 1.047) * r * .95, math.sin(a * 1.047) * r * .95, .125), .011, wood("7d6243", "57432c"))
    elf_roof((0, 0, .11), r * 1.35, .17 + .02 * k, *(("7cbf72", "5a9c5c"), ("e6a3bd", "cc7f9f"), ("5fb8a4", "419684"))[k])
    lathe((0, 0, .112), [(r * 1.50, -.004), (r * 1.54, .006), (r * 1.46, .014)], gold(), 18)
    opening((.0, -r * .98, .02), (.036, .065), "y", wood("8a5e38", "664226")); ball((r * .98, -.01, .075), .014, warm(), 2)
    if k == 1: round_((.1, .07, 0), .045, .07, w, .042, 14); elf_roof((.1, .07, .07), .062, .1)
    moss((-r, -.05, 0), .024, k); moss((r * .7, .09, 0), .02, k + 9)

@model
def elf_house_1(): elf_house(0)
@model
def elf_house_2(): elf_house(1)
@model
def elf_house_3(): elf_house(2)

@model
def elf_market():
    for x, y, c in ((-.22, .2, "7fa67c"), (.24, .18, "b98aa6"), (.0, -.2, "86a9c4"), (-.32, -.2, "c8b36a")):
        for k in range(5): a = k * math.tau / 5; beam((x + math.cos(a) * .12, y + math.sin(a) * .12, 0), (x + math.cos(a) * .12, y + math.sin(a) * .12, .17), .012, wood("8a6d4b", "5f492f"))
        lathe((x, y, .16), [(.17, 0), (.1, .05), (.045, .11), (.003, .2)], mat("fur", c), 14)
        round_((x, y, 0), .085, .07, wood("8d6b48", "6a4e33"), .09, 14)
        rnd = random.Random(c)
        for k in range(16): ball((x + rnd.uniform(-.06, .06), y + rnd.uniform(-.06, .06), .077), .012, mat("plain", rnd.choice(["b8432f", "d08e35", "7f9e3a", "8a5a9a"])), 1)
    moss((.35, -.25, 0), .04, 3)

@model
def elf_town_hall():
    bark = mat("rock", "77604a", "4e3d2d", .4)
    round_((0, .12, 0), .13, .5, bark, .075, 14)
    for k in range(6): a = k * 1.05; bent([(math.cos(a) * .08, .12 + math.sin(a) * .08, .12), (math.cos(a) * .17, .12 + math.sin(a) * .17, .05), (math.cos(a) * .3, .12 + math.sin(a) * .3, -.01)], .045, .01, bark)
    blobs = []
    for k in range(9):
        a = k * 2.4; r = .3 if k else 0; p = Vector((math.cos(a) * r, .12 + math.sin(a) * r, .62 + .09 * (k % 3) + (.16 if not k else 0)))
        bent([(0, .12, .4), (p.x * .5, .12 + (p.y - .12) * .5, .55), tuple(p)], .04, .012, bark); blobs.append((p, Vector((.19, .19, .13))))
    leaves(blobs, 9000, .022, "648540", "456528", 5)
    for x, y, r in ((.02, -.2, .15), (-.3, -.02, .1), (.3, .0, .1)):
        round_((x, y, 0), r, .15, plaster("ddd6c0", "b9b190"), r * .94, 20); elf_roof((x, y, .14), r * 1.35, r * 1.7, "3f6f5c", "2a4e40")
    opening((.02, -.35, 0), (.07, .12), "y", wood("6a4a2c", "4a321c")); opening((-.3, -.118, .02), (.04, .08), "y", warm()); opening((.3, -.098, .02), (.04, .08), "y", warm())
    for x, y, z in ((-.2, -.05, .45), (.23, -.02, .48), (.1, -.1, .5), (-.05, .33, .47)): beam((x, y, z), (x, y, z + .09), .003, wood()); ball((x, y, z), .017, warm(), 2)

@model
def elf_temple():
    m = mat("stone", "d3cdb9", "b0a98f", 1.4)
    for k in range(2): round_((0, 0, k * .03), .4 - k * .04, .03, m, None, 28)
    round_((0, 0, .06), .2, .26, m, .19, 24); elf_roof((0, 0, .3), .3, .5, "4d7d50", "315735")
    for k in range(4):
        a = k * math.pi / 2 + math.pi / 4; x, y = math.cos(a) * .33, math.sin(a) * .33
        round_((x, y, .05), .05, .26, m, .045, 14); elf_roof((x, y, .3), .075, .24, "4d7d50", "315735")
    opening((0, -.2, .06), (.09, .17), "y", dark(), gold()); ball((0, -.215, .285), .03, warm(), 2)
    for k in range(6): moss((math.cos(k * 1.05) * .42, math.sin(k * 1.05) * .42, 0), .035, k)


# --- Dwarves: hewn stone, slate and fire --------------------------------------------

def dw(): return stone("b0b2b8", "85888f", 1.25)
def slate(): return tiles("667286", "4a5364", .9)

def dwarf_house(k):
    roof = (tiles("4f7fb0", "35608e", .9), tiles("cf8344", "a8602c", .9), tiles("3f9a94", "2a7672", .9))[k]
    w, d, h = ((.2, .17, .1), (.22, .15, .09), (.17, .19, .12))[k]
    box((0, 0, 0), (w + .02, d + .02, .025), stone("6f727a", "4d5057")); box((0, 0, .02), (w, d, h), dw(), 0, .94)
    lathe((0, 0, 0), [(.0001, 0), (.0002, .0001)], dw(), 3)
    box((0, 0, .012 + h), (w * .99, d * .99, .012), gold()); hip((0, 0, .024 + h), (w * .94, d * .94), .075, roof, 0, .015, .08)
    smoke_stack((-w * .28, d * .2, h), .042, .11, dw())
    ball((-w * .28, d * .2, h + .125), .012, warm(), 1)
    opening((0, -d / 2 + .001, .02), (.045, .06), "y", wood("5a3c22", "3d2815"), iron()); opening((w / 2 - .002, 0, .055), (.035, .03), "x", warm())

@model
def dwarf_house_1(): dwarf_house(0)
@model
def dwarf_house_2(): dwarf_house(1)
@model
def dwarf_house_3(): dwarf_house(2)

@model
def dwarf_market():
    for x, y, c in ((-.22, .19, "8f3f36"), (.22, .19, "b08a3a"), (-.22, -.19, "4c648c"), (.22, -.19, "6f7a4a")):
        for a in (-.12, .12):
            for b in (-.1, .1): box((x + a, y + b, 0), (.035, .035, .17), dw())
        hip((x, y, .17), (.28, .24), .07, mat("tiles", c, None, .8), 0, .01, .12); box((x, y - .06, 0), (.22, .1, .08), dw())
        rnd = random.Random(c)
        for k in range(14): ball((x + rnd.uniform(-.09, .09), y - .06 + rnd.uniform(-.035, .035), .087), .012, rnd.choice([gold(), iron(), mat("plain", "5b8fb0", None, 1, .2), mat("plain", "a03a4a", None, 1, .2)]), 1)
    barrel((0, 0, 0), .04); barrel((.07, .04, 0), .035)

@model
def dwarf_town_hall():
    s = dw()
    box((0, 0, 0), (.8, .66, .06), stone("6f727a", "4d5057", 1.4)); box((0, .02, .06), (.6, .46, .3), s, 0, .95); box((0, .02, .345), (.615, .475, .02), gold()); hip((0, .02, .362), (.57, .44), .12, tiles("4f7fb0", "35608e", .9), 0, .03, .2)
    box((0, .02, .4), (.2, .2, .16), s); hip((0, .02, .56), (.2, .2), .14, tiles("e0a63c", "b87f24"), 0, .02)
    for x in (-.32, .32):
        for y in (-.24, .28): box((x, y, .02), (.13, .13, .54), s, 0, .92); box((x, y, .56), (.15, .15, .035), gold()); hip((x, y, .595), (.12, .12), .10, tiles("4f7fb0", "35608e", .9), 0, .01); ball((x, y, .70), .016, gold(), 2)
    opening((0, -.215, .06), (.13, .19), "y", warm(), iron()); 
    for x in (-.17, .17): opening((x, -.21, .17), (.045, .08), "y", warm(), iron())
    for y in (-.08, .12): opening((.3, y, .17), (.045, .08), "x", warm(), iron())
    for k in range(3): box((0, -.33 - k * .03, 0), (.2, .035, .05 - k * .016), s)
    for x in (-.12, .12): beam((x, -.32, .0), (x, -.32, .13), .014, iron()); ball((x, -.32, .14), .022, warm(), 2)

@model
def dwarf_temple():
    s = dw()
    for k in range(5): box((0, 0, k * .085), (.84 - k * .16, .84 - k * .16, .073), s, 0, .97); box((0, 0, k * .085 + .072), (.835 - k * .16, .835 - k * .16, .013), gold() if k % 2 == 0 else tiles("4f7fb0", "35608e"))
    for x, f in ((-.18, "y"), (.18, "y")): opening((x, -.415, .0), (.1, .075), f, warm(), iron())
    opening((0, -.42, 0), (.13, .08), "y", dark(), iron())
    for k in range(9): box((0, -.4 + k * .035, .0), (.14, .036, .03 + k * .04), stone("a3a6ad", "7a7d86"))
    ball((0, 0, .53), (.075, .075, .13), mat("plain", "ffa040", "ff6a1a", 1, .2, .8), 1); 
    for k in range(4): a = k * math.pi / 2 + .78; bent([(math.cos(a) * .13, math.sin(a) * .13, .42), (math.cos(a) * .15, math.sin(a) * .15, .52), (math.cos(a) * .07, math.sin(a) * .07, .66)], .018, .008, iron())


# --- Orcs: hides, bones and stakes ----------------------------------------------------

def hide(c="8a4a34", o="5e3022"): return mat("fur", c, o)

def orc_tent(at, r, h, c, o, seed, door=True):
    n = 11
    rnd = random.Random(seed)
    ring = [(at[0] + math.cos((k + .5) * math.tau / n) * r * rnd.uniform(.95, 1.05), at[1] + math.sin((k + .5) * math.tau / n) * r * rnd.uniform(.95, 1.05), at[2]) for k in range(n)]
    top = (at[0], at[1], at[2] + h)
    mid_ = [(at[0] + (p[0] - at[0]) * .42, at[1] + (p[1] - at[1]) * .42, at[2] + h * .5) for p in ring]
    a, b, tip = [Vector(p) for p in ring], [Vector(p) for p in mid_], [Vector((top[0] + (p[0] - at[0]) * .08, top[1] + (p[1] - at[1]) * .08, top[2])) for p in ring]
    mesh([[a[k], a[(k + 1) % n], b[(k + 1) % n], b[k]] for k in range(n)], hide(c, o)); mesh([[b[k], b[(k + 1) % n], tip[(k + 1) % n], tip[k]] for k in range(n)], hide(c, o))
    for k in range(0, n, 2): w = (a[k] - Vector(top)).normalized(); beam(a[k] + Vector((0, 0, .0)), Vector(top) - w * h * .22, .012, wood("7d6143", "59422c"))
    for k in range(n): beam(b[k] * 1.0, b[(k + 1) % n], .014, bone())
    if door: y = at[1] - r * .93; mesh([[(at[0] - r * .3, y - .012, at[2]), (at[0] + r * .3, y - .012, at[2]), (at[0] + .0, at[1] - r * .47, at[2] + h * .5)]], dark())

def orc_house(k):
    c = (("c97256", "b04528"), ("d6a46a", "bb7a34"), ("b8503c", "8e3628"))[k]
    orc_tent((0, 0, 0), .115 + .008 * k, .2 + .015 * k, *c, k)
    if k != 1:
        for s in (-1, 1): bent([(s * .1, -.11, 0), (s * .125, -.13, .06), (s * .09, -.14, .12)], .012, .002, bone(), 5)
    else: boulder((.12, -.1, .01), .025, 3); boulder((.15, -.07, .01), .02, 4)

@model
def orc_house_1(): orc_house(0)
@model
def orc_house_2(): orc_house(1)
@model
def orc_house_3(): orc_house(2)

@model
def orc_market():
    for x, y, c, t in ((-.22, .18, "c97256", .1), (.23, .2, "d6a46a", -.1), (.0, -.2, "b65a4e", .05)):
        for a in (-.13, .13):
            for b in (-.11, .11): bent([(x + a, y + b, 0), (x + a * 1.12, y + b * 1.12, .1), (x + a * .95, y + b * .95, .21)], .014, .008, bone(), 5)
        mesh([[(x - .17, y - .15, .17), (x + .17, y - .15, .19), (x + .17, y + .15, .22), (x - .17, y + .15, .24)], [(x - .17, y + .15, .236), (x + .17, y + .15, .216), (x + .17, y - .15, .186), (x - .17, y - .15, .166)]], hide(c))
        logs((x, y - .02, 0), 2, .24, .03); rnd = random.Random(c)
        for k in range(8): ball((x + rnd.uniform(-.1, .1), y + rnd.uniform(-.06, .04), .1), (.022, .016, .014), mat("plain", rnd.choice(["8c3b2e", "a8653c", "6e3a30", "c9b48a"])), 1)
    round_((-.3, -.22, 0), .05, .06, iron(), .06, 12)

@model
def orc_town_hall():
    orc_tent((0, .06, 0), .32, .52, "c4614a", "9c4634", 2)
    for k in range(26):
        a = k * math.tau / 26
        if abs(a - 4.712) < .22: continue
        p = Vector((math.cos(a) * .44, math.sin(a) * .44, 0)); h = .2 + .03 * ((k * 7) % 4); round_(p, .025, h, wood("a27850", "7a5636"), .023, 7, True, False); round_((p.x, p.y, h), .023, .05, wood("9a7850", "705434"), .001, 7, True, False)
    for s in (-1, 1): bent([(s * .07, -.42, 0), (s * .19, -.45, .16), (s * .15, -.47, .32), (s * .04, -.48, .4)], .032, .004, bone())
    beam((0, .06, .5), (0, .06, .8), .012, wood()); mesh([[(0, .06, .79), (.17, .04, .75), (0, .06, .67)], [(0, .06, .67), (.17, .04, .75), (0, .06, .79)]], mat("fur", "a8281e"))
    for s in (-1, 1): beam((s * .2, -.44, 0), (s * .2, -.44, .2), .014, wood()); ball((s * .2, -.44, .215), .026, warm(), 1)

@model
def orc_temple():
    for k in range(3): round_((0, 0, k * .035), .3 - k * .06, .036, stone("c08a64", "966444"), None, 12)
    for k in range(6):
        a = k * math.tau / 6 + .26; c, s = math.cos(a), math.sin(a)
        bent([(c * .36, s * .36, 0), (c * .46, s * .46, .22), (c * .4, s * .4, .45), (c * .2, s * .2, .62)], .042, .006, bone())
    round_((0, 0, .1), .1, .05, iron(), .14, 16)
    for k in range(7): a = k * .9; r = .06 if k else 0; ball((math.cos(a) * r, math.sin(a) * r, .2 + .05 * (k % 3)), (.045, .045, .12 if k else .2), warm() if k % 2 else mat("plain", "ff6a1a", "e03c0a", 1, .5, .8), 1)
    for k in range(5): a = k * 1.25 + .6; ball((math.cos(a) * .3, math.sin(a) * .3, .03), (.03, .036, .032), bone(), 2)


# --- Lizardfolk: rounded teal roofs over the water, on stilts --------------------------

def liz(at, r, h, c="2f7a72", o="1f5650"):
    lathe(at, [(r * 1.02, -.02), (r * 1.08, .01), (r * .98, h * .35), (r * .76, h * .68), (r * .42, h * .92), (.003, h)], mat("tiles", c, o, .8), 20)
    lathe((at[0], at[1], at[2]), [(r * 1.045, h * .16), (r * 1.03, h * .24)], bone(), 20)

def lizardfolk_house(k):
    r = (.105, .095, .1)[k]
    for a in range(5): p = (math.cos(a * 1.257) * r * .85, math.sin(a * 1.257) * r * .85); round_((*p, 0), .011, .08, wood("6a5138", "473523"), None, 6, True, False)
    round_((0, 0, .065), r * 1.25, .014, wood("94754e", "6c5334"), None, 14, False); round_((0, 0, .078), r * .88, .07, mat("wood", "b29468", "866c46"), None, 16)
    liz((0, 0, .15), r * 1.15, .1 + .015 * k, *(("2f7a72", "1f5650"), ("3a7f5c", "265840"), ("2f6a80", "1f4a5a"))[k])
    opening((0, -r * .89, .08), (.035, .055), "y", dark()); mesh([[(-.025, -r * 1.2, .07), (-.02, -r * 2.1, 0), (.02, -r * 2.1, 0), (.025, -r * 1.2, .07)]], wood("94754e", "6c5334"))

@model
def lizardfolk_house_1(): lizardfolk_house(0)
@model
def lizardfolk_house_2(): lizardfolk_house(1)
@model
def lizardfolk_house_3(): lizardfolk_house(2)

@model
def lizardfolk_market():
    for x, y, c in ((-.22, .18, "2f7a72"), (.24, .2, "c08434"), (.02, -.2, "a8483a")):
        n = 9
        for k in range(n):  # a boat for a counter
            t0, t1 = k / n * 2 - 1, (k + 1) / n * 2 - 1; w = lambda t: .1 * (1 - t * t) ** .6; z = lambda t: .1 + .09 * t * t
            for s in (-1, 1): q = [(x + t0 * .24, y + s * w(t0), z(t0)), (x + t1 * .24, y + s * w(t1), z(t1)), (x + t1 * .22, y + s * w(t1) * .4, .01), (x + t0 * .22, y + s * w(t0) * .4, .01)]; mesh([[Vector(p) for p in q], [Vector(p) for p in q[::-1]]], wood("8a6a45", "60482d"))
        box((x, y, .07), (.3, .13, .012), wood("a5855a", "7c603c")); round_((x, y, .05), .011, .2, wood(), None, 6); liz((x, y, .22), .16, .08, c, None)
        rnd = random.Random(c)
        for k in range(12): ball((x + rnd.uniform(-.13, .13), y + rnd.uniform(-.05, .05), .09), (.02, .01, .009), mat("plain", rnd.choice(["8fb0b8", "b8c6c8", "c98a5a", "5f8f9a"]), None, 1, .3), 1)

@model
def lizardfolk_town_hall():
    for k in range(10): a = k * .628; round_((math.cos(a) * .36, math.sin(a) * .36, -.05), .02, .16, wood("6a5138", "473523"), None, 7, True, False)
    round_((0, 0, .1), .42, .025, wood("94754e", "6c5334"), None, 20, False); round_((0, 0, .12), .3, .15, mat("wood", "b29468", "866c46"), None, 24)
    liz((0, 0, .28), .37, .18); round_((0, 0, .42), .15, .1, mat("wood", "b29468", "866c46"), None, 18); liz((0, 0, .52), .19, .16)
    bent([(0, 0, .66), (.03, -.03, .76), (.12, -.08, .8), (.17, -.12, .74)], .022, .004, mat("plain", "c8593a", "93391f"))
    opening((0, -.302, .125), (.09, .13), "y", dark()); 
    for a in (-.9, -.45, .45, .9): x, y = math.sin(a) * .302, -math.cos(a) * .302; ball((x, y, .2), .022, warm(), 1)
    mesh([[(-.06, -.4, .12), (-.05, -.6, -.02), (.05, -.6, -.02), (.06, -.4, .12)]], wood("94754e", "6c5334"))
    for k in range(9): a = k * .698 + .35; beam((math.cos(a) * .4, math.sin(a) * .4, .12), (math.cos(a) * .4, math.sin(a) * .4, .19), .01, wood())

@model
def lizardfolk_temple():
    s = stone("c2ad7e", "97845a", 1.5)
    for k in range(4): box((0, 0, k * .09), (.82 - k * .17, .82 - k * .17, .09), s, 0, .96)
    for k in range(11): box((0, -.43 + k * .028, 0), (.13, .029, .02 + k * .034), stone("d8c698", "b09c6c"))
    round_((0, 0, .36), .14, .1, s, None, 16); liz((0, 0, .46), .17, .17); ball((0, 0, .66), .04, warm(), 2)
    for sx in (-1, 1): mesh([[(sx * .2, -.42, .0), (sx * .24, -.42, .0), (sx * .24, -.2, .28), (sx * .2, -.2, .28)][::sx]], mat("plain", "4fa3ae", "2f7f8c", 1, .1))
    for p in ((.38, -.4), (-.38, -.4)): bent([(p[0], p[1], 0), (p[0], p[1] - .02, .1), (p[0], p[1] - .06, .15), (p[0], p[1] - .02, .19)], .025, .01, mat("rock", "6f9a86", "4a6c5c", .4))


# --- Insectoids: hives of wax and clay --------------------------------------------------

def hive(at, r, h, seed, c="bd8a3a", o="8a5e22"):
    n = 9
    for k in range(n):  # rolls laid one on the other
        t0, t1 = k / n, (k + 1) / n
        R = lambda t: r * math.sqrt(max(0, 1 - t ** 2.3)) * (1 + .1 * math.sin(t * 5))
        zm = (t0 + t1) / 2
        lathe(at, [(R(t0), h * t0), (R(zm) + .05 * r, h * zm), (max(R(t1), .003), h * t1)], mat("plaster", c, o), 16)

def cell(at, s, face, m):
    d = .006; pts = [(math.cos(k * math.tau / 6) * s, math.sin(k * math.tau / 6) * s) for k in range(6)]
    for g, mm in ((1.35, mat("plain", "6e4a1c", "4a300f")), (1, m)):
        o = d * (1 if g > 1 else 1.6)
        mesh([[Vector((at[0] + p[0] * g, at[1] - o, at[2] + p[1] * g)) if face == "y" else Vector((at[0] + o, at[1] + p[0] * g, at[2] + p[1] * g)) for p in pts]], mm)

def insectoid_house(k):
    r = (.1, .092, .105)[k]; h = (.19, .22, .17)[k]
    hive((0, 0, 0), r, h, k, *(("bd8a3a", "8a5e22"), ("b07c34", "7d5320"), ("c49a50", "936a2c"))[k])
    cell((0, -r * 1.05, .045), .027, "y", dark()); cell((r * .99, .0, h * .5), .018, "x", warm()); cell((-.04, -r * .93, h * .56), .013, "y", warm())
    if k == 1: hive((.1, .07, 0), .06, .12, 4)

@model
def insectoid_house_1(): insectoid_house(0)
@model
def insectoid_house_2(): insectoid_house(1)
@model
def insectoid_house_3(): insectoid_house(2)

@model
def insectoid_market():
    for x, y, c in ((-.22, .18, "bd8a3a"), (.22, .2, "8a639a"), (.0, -.19, "b07c34"), (-.33, -.2, "7a8a4a")):
        dome((x, y, 0), .16, .19, mat("plaster", c), 16); ball((x, y - .1, .06), (.1, .07, .07), dark(), 2)
        rnd = random.Random(c)
        for k in range(9): cell((x + rnd.uniform(-.07, .07), y - .175, .02 + (k % 3) * .028), .015, "y", warm() if k % 2 else mat("plain", "d8902c", "a8641a", 1, .3))

@model
def insectoid_town_hall():
    for x, y, r, h in ((-.24, .16, .19, .5), (.22, .18, .18, .46), (.0, -.12, .25, .4), (.02, .2, .15, .62)): hive((x, y, 0), r, h, 1)
    cell((0, -.385, .08), .065, "y", dark())
    for x, z in ((-.12, .2), (0, .24), (.12, .2)): cell((x, -.365, z), .026, "y", warm())
    for y, z in ((.15, .2), (.22, .32), (-.1, .15)): cell((.41 if y > 0 else .26, y, z), .026, "x", warm())
    for s in (-1, 1): bent([(.02, .2, .6), (.02 + s * .03, .2, .72), (.02 + s * .12, .18, .8), (.02 + s * .2, .16, .76)], .014, .008, mat("plain", "5a3a1a", "3a240e")); ball((.02 + s * .2, .16, .76), .022, mat("plain", "5a3a1a", "3a240e"), 2)

@model
def insectoid_temple():
    hive((0, 0, 0), .27, .7, 2, "cf9c44", "996a28"); hive((-.3, .06, 0), .13, .36, 3); hive((.3, .06, 0), .13, .36, 4); hive((0, .33, 0), .12, .4, 5)
    cell((0, -.285, .08), .06, "y", dark()); cell((0, -.265, .34), .055, "y", mat("plain", "b070e8", "8a4ac8", 1, .3, .7)); cell((-.3, -.08, .12), .028, "y", dark()); cell((.3, -.08, .12), .028, "y", dark())
    for s in (-1, 1): cell((s * .13, -.24, .2), .03, "y", warm())


# --- The other buildings ------------------------------------------------------------------

@model
def harbour():
    w = wood("8d7354", "64503a")
    for k in range(9): box((-.08, -.4 + k * .1, .07), (.5, .094, .016), w)
    for x in (-.3, .14):
        for y in (-.4, -.1, .2, .42): round_((x, y, -.3), .02, .44, wood("6a5138", "473523"), None, 8)
    box((-.18, .24, .085), (.28, .28, .15), plaster()); timbers((-.18, .24, .085), (.28, .28, .15)); hip((-.18, .24, .235), (.28, .28), .13, tiles(), 0, .03, .1)
    opening((-.18, .1, .085), (.07, .1), "y", wood("5b3f28", "432d1c")); 
    for p in ((-.26, -.12), (-.2, -.16), (.05, -.3)): crate((*p, .085), .06, p[0] * 7)
    for p in ((.04, .1), (.08, .05)): barrel((*p, .085), .03)
    n = 12  # a boat
    X, Y = .33, .02
    for k in range(n):
        t0, t1 = k / n * 2 - 1, (k + 1) / n * 2 - 1; wd = lambda t: .085 * (1 - abs(t) ** 2.4) ** .7; z = lambda t: .04 + .06 * abs(t) ** 3
        for s in (-1, 1): q = [Vector((X + s * wd(t0), Y + t0 * .34, z(t0))), Vector((X + s * wd(t1), Y + t1 * .34, z(t1))), Vector((X + s * wd(t1) * .45, Y + t1 * .3, -.09)), Vector((X + s * wd(t0) * .45, Y + t0 * .3, -.09))]; mesh([q, q[::-1]], wood("7a5232", "523520"))
    box((X, Y, .0), (.12, .5, .01), wood("a5855a", "7c603c")); beam((X, Y, -.02), (X, Y, .62), .014, wood()); beam((X, Y - .28, .1), (X, Y + .02, .1), .01, wood())
    sail = [(X, Y + .01, .6), (X + .05, Y - .13, .34), (X, Y - .27, .11), (X, Y + .01, .11)]
    mesh([[Vector(p) for p in sail], [Vector(p) for p in sail[::-1]]], mat("fur", "ddd2b6", "b8ab8a"))

@model
def spice_garden():
    for r in range(6):
        y = -.4 + r * .13
        end = -.02 if r > 3 else .42
        n = int((end + .42) / .075)
        for k in range(n):
            x = -.42 + (k + .5) * .075; bush((x, y, 0), .03, r * 20 + k, "8a8a3a", "5f6428"); 
            for j in range(3): ball((x + (j - 1) * .018, y - .018, .035 + .008 * (j % 2)), .009, mat("plain", "c23a22", "8f2412"), 1)
    p = plaster("d8b888", "b08f60"); box((.24, .25, 0), (.3, .28, .17), p); hip((.24, .25, .17), (.3, .28), .13, tiles("b8763a", "895226"), 0, .035); opening((.24, .11, 0), (.075, .11), "y", wood("5b3f28", "432d1c")); opening((.39, .25, .07), (.05, .05), "x", glass())
    for k in range(3): beam((.05, .16 + k * .07, 0), (.05, .16 + k * .07, .12), .01, wood())
    beam((.05, .16, .12), (.05, .3, .12), .008, wood()); 
    for k in range(5): ball((.05, .17 + k * .03, .095), (.01, .01, .025), mat("plain", "a82f1c"), 1)

@model
def fur_lodge():
    w = wood("7a5638", "523823", 1.3)
    for k in range(5):  # logs laid on each other
        z = .02 + k * .042
        for y in (-.17, .23): bent([(-.36, y, z), (0, y, z), (.36, y, z)], .024, .024, w, 6)
        for x in (-.3, .3): bent([(x, -.23, z + .02), (x, .03, z + .02), (x, .29, z + .02)], .024, .024, w, 6)
    box((0, .03, 0), (.58, .38, .22), dark()); gable((0, .03, .21), (.62, .42), .22, mat("thatch", "8f8468", "655c46"), w, 0, .05)
    opening((.0, -.195, 0), (.1, .15), "y", dark(), w); smoke_stack((-.18, .1, .28), .07, .16, stone())
    for x in (-.4, -.16): beam((x, -.36, 0), (x, -.36, .19), .015, wood())
    beam((-.42, -.36, .18), (-.14, -.36, .18), .012, wood())
    for k, c in enumerate(("8a5a38", "b09a78", "5f4a38")): x = -.36 + k * .08; q = [Vector((x - .03, -.365, .18)), Vector((x + .03, -.365, .18)), Vector((x + .036, -.37, .06)), Vector((x, -.37, .03)), Vector((x - .036, -.37, .06))]; mesh([q, q[::-1]], mat("fur", c))
    logs((.3, -.3, 0), 3, .2, .025)

@model
def works():
    b = mat("brick", "8c4a3a", "643226"); box((.05, .05, 0), (.7, .56, .26), b)
    for k in range(3): y = -.13 + k * .187; mesh([[(-.31, y - .09, .26), (.41, y - .09, .26), (.41, y + .097, .36), (-.31, y + .097, .36)]], tiles("4c5058", "33363d")); mesh([[(.41, y - .09, .26), (.41, y + .097, .26), (.41, y + .097, .36)], [(-.31, y - .09, .26), (-.31, y + .097, .36), (-.31, y + .097, .26)]], b); mesh([[(.41, y + .097, .26), (-.31, y + .097, .26), (-.31, y + .097, .36), (.41, y + .097, .36)]], glass())
    for x in (-.22, -.05): round_((x, .24, .2), .055, .55, b, .042, 14); round_((x, .24, .75), .052, .03, stone(), None, 14)
    for x in (-.2, -.05, .28): opening((x, -.23, .1), (.08, .09), "y", warm(), iron())
    opening((.12, -.23, 0), (.12, .16), "y", wood("4c321d", "352213"), iron())
    round_((.41, .05, .0), .001, .001, iron())
    for k in range(12): a = k * math.tau / 12; box((.425, .05 + math.cos(a) * .1, .12 + math.sin(a) * .1 - .012), (.025, .026, .026), iron(), 0)
    bent([(.425, .05 + .09 * math.cos(k * .785), .12 + .09 * math.sin(k * .785)) for k in range(9)], .013, .013, iron(), 6)
    for k in range(4): a = k * math.pi / 4; beam((.425, .05 + math.cos(a) * .09, .12 + math.sin(a) * .09), (.425, .05 - math.cos(a) * .09, .12 - math.sin(a) * .09), .012, iron())
    for p in ((-.3, -.32), (-.22, -.34), (.34, -.33)): crate((*p, 0), .07, p[0] * 5)
    for k in range(7): boulder((-.1 + k % 4 * .05, -.36 + k // 4 * .05, .02), .032, k, "3f3a36", "221f1c")

@model
def tower():
    s = stone("7d7790", "57526a", 1.1)
    round_((0, 0, 0), .24, .06, s, .22, 24); round_((0, 0, .06), .17, .72, s, .13, 24); round_((0, 0, .76), .18, .06, s, .19, 24); round_((0, 0, .82), .15, .1, s, None, 24)
    lathe((0, 0, .92), [(.21, 0), (.13, .09), (.06, .22), (.004, .36)], tiles("4a4378", "302b54", .8), 20); ball((0, 0, 1.31), .038, mat("plain", "8fe8ff", "4ac8f0", 1, .2, .8), 2)
    for k in range(6): a = k * 1.047; opening((math.cos(a) * .001, -.152 + .0, .84), (.045, .06), "y", mat("plain", "7fdcf4", "4ab8d8", 1, .3, .6)) if k == 0 else None
    for y, z in ((-.158, .3), (-.146, .52)): opening((0, y, z), (.04, .08), "y", mat("plain", "7fdcf4", "4ab8d8", 1, .3, .6))
    opening((.153, 0, .4), (.04, .08), "x", mat("plain", "7fdcf4", "4ab8d8", 1, .3, .6)); opening((0, -.225, 0), (.08, .13), "y", wood("4c321d", "352213"), s)
    for k in range(5): a = k * 1.257; boulder((math.cos(a) * .36, math.sin(a) * .36, .02), .04, k, "7d7790", "57526a")

@model
def monument():
    m = mat("stone", "cfc6ae", "a89f86", 1.5)
    for k in range(4): box((0, 0, k * .04), (.8 - k * .14, .8 - k * .14, .04), m)
    box((0, 0, .16), (.24, .24, .1), m); box((0, 0, .26), (.17, .17, .62), mat("plaster", "d8bd78", "b08f48"), 0, .62); hip((0, 0, .88), (.105, .105), .12, gold(), 0, 0)
    ball((0, -.07, .6), .035, gold(), 2)
    for x in (-.32, .32):
        for y in (-.32, .32): round_((x, y, .04), .035, .07, iron(), .05, 10); ball((x, y, .12), (.03, .03, .045), warm(), 1)


# --- Wonders ------------------------------------------------------------------------------

@model
def world_tree():
    bark = mat("rock", "76604a", "4a3a2b", .6)
    lathe((0, 0, 0), [(.3, -.02), (.21, .08), (.165, .25), (.15, .55), (.17, .8)], bark, 18)
    for k in range(9): a = k * .698 + .2; bent([(math.cos(a) * .15, math.sin(a) * .15, .2), (math.cos(a) * .32, math.sin(a) * .32, .06), (math.cos(a) * .55, math.sin(a) * .55, .03), (math.cos(a + .2) * .72, math.sin(a + .2) * .72, -.04)], .07, .015, bark)
    blobs = [(Vector((0, 0, 1.75)), Vector((.42, .42, .28)))]
    for k in range(16):
        a = k * 2.4; r = .3 + .42 * (k % 4) / 3; z = 1.2 + .34 * (1 - r) + .1 * (k % 3); p = Vector((math.cos(a) * r, math.sin(a) * r, z))
        bent([(0, 0, .65), (p.x * .4, p.y * .4, .95), tuple(p)], .06, .015, bark); blobs.append((p, Vector((.3, .3, .2))))
    leaves(blobs, 26000, .032, "5d8a3e", "3d6428", 3)
    for k in range(22): a = k * 2.4; r = .25 + .5 * (k % 5) / 4; ball((math.cos(a) * r, math.sin(a) * r, 1.02 + .07 * (k % 4)), .025, warm(), 1)
    opening((0, -.215, .03), (.1, .17), "y", warm(), wood())

@model
def lighthouse():
    for k in range(14): a = k * .449; boulder((math.cos(a) * .33, math.sin(a) * .33, .02), .11, k, "8a857a", "5d5950")
    round_((0, 0, 0), .3, .12, stone("9a9486", "6f6a5e", 1.5), .27, 24)
    R = lambda z: .17 - .062 * z / 1.05
    for k in range(5): z = k * .21; round_((0, 0, .12 + z), R(z), .21, plaster("a63d2e", "7c2a1f") if k % 2 else plaster("e2dccb", "bfb7a0"), R(z + .21), 28, True, False)
    round_((0, 0, 1.17), .16, .03, iron(), None, 24); round_((0, 0, 1.2), .085, .15, mat("plain", "ffe9a8", "ffcf5a", 1, .2, .9), None, 16)
    for k in range(8): a = k * .785; beam((math.cos(a) * .095, math.sin(a) * .095, 1.2), (math.cos(a) * .095, math.sin(a) * .095, 1.35), .01, iron()); beam((math.cos(a) * .15, math.sin(a) * .15, 1.2), (math.cos(a) * .15, math.sin(a) * .15, 1.26), .007, iron())
    dome((0, 0, 1.35), .12, .1, tiles("3f5f86", "2b4260", .6), 18); ball((0, 0, 1.47), .02, gold(), 2); opening((0, -.295, .0), (.09, .15), "y", wood("4c321d", "352213"))
    box((.3, .12, .05), (.22, .2, .13), plaster()); gable((.3, .12, .18), (.22, .2), .1, tiles(), plaster())

@model
def world_forge():
    s = stone("5f626c", "3f424a", 1.5)
    for k in range(2): round_((0, 0, k * .06), .48 - k * .06, .06, s, None, 10, False)
    for k in range(5):
        a = k * math.tau / 5 + math.pi / 2; x, y = math.cos(a) * .36, math.sin(a) * .36
        box((x, y, .1), (.13, .13, .82), s, a, .8); box((x, y, .92), (.14, .14, .04), iron(), a); ball((x, y, 1.0), (.045, .045, .075), warm(), 2)
    round_((0, 0, .12), .2, .14, s, .24, 20); round_((0, 0, .25), .2, .012, mat("plain", "ff7a1c", "f04808", 1, .4, .9), None, 20)
    box((0, 0, .26), (.14, .11, .12), iron(), .3, .7); box((0, 0, .38), (.34, .14, .09), iron(), .3); ball((.2, .06, .425), (.09, .045, .035), iron(), 2)
    for k in range(5): a = k * math.tau / 5 + math.pi / 2 + .628; box((math.cos(a) * .3, math.sin(a) * .3, .115), (.3, .035, .01), mat("plain", "ff7a1c", "f04808", 1, .4, .9), a)
    beam((.05, -.1, .5), (-.12, -.25, .8), .03, wood()); box((-.13, -.26, .78), (.14, .1, .1), iron(), .6)

@model
def great_library():
    m, w = mat("stone", "cdc3aa", "a79d84", 1.6), mat("plaster", "d6cdb6", "b3a98f")
    for k in range(3): box((0, 0, k * .035), (.96 - k * .07, .96 - k * .07, .036), m)
    box((0, 0, .105), (.6, .6, .4), m)
    for s in range(4):
        for k in range(7):
            p = Vector((-.36 + k * .12, -.36, 0)); a = s * math.pi / 2; x, y = p.x * math.cos(a) - p.y * math.sin(a), p.x * math.sin(a) + p.y * math.cos(a)
            if k < 6: round_((x, y, .105), .027, .36, w, .022, 10)
    box((0, 0, .465), (.82, .82, .05), w); box((0, 0, .515), (.74, .74, .035), m); round_((0, 0, .55), .28, .13, m, None, 28)
    for k in range(12): a = k * .5236; round_((math.cos(a) * .29, math.sin(a) * .29, .55), .015, .12, w, None, 8)
    dome((0, 0, .68), .3, .27, mat("tiles", "3f7a80", "285459"), 28); round_((0, 0, .94), .05, .07, w, None, 12); dome((0, 0, 1.01), .055, .05, gold(), 12, 4); ball((0, 0, 1.08), .02, gold(), 2)
    opening((0, -.302, .105), (.13, .26), "y", wood("4c321d", "352213"), gold()); 
    for k in range(3): box((0, -.5 - k * .03, 0), (.3, .031, .08 - k * .025), m)

@model
def sky_garden():
    s = stone("c0a878", "94805a", 1.5)
    n = 5
    for k in range(n):
        w = .96 - k * .18; z = k * .2; box((0, 0, z), (w, w, .2), s, 0, .98)
        for e in range(4):
            for j in range(3 if k < 3 else 2):
                a = e * math.pi / 2; q = (j - 1) * w * .3 if k < 3 else (j - .5) * w * .4; px, py = q, -w / 2 + .045; x, y = px * math.cos(a) - py * math.sin(a), px * math.sin(a) + py * math.cos(a)
                bush((x, y, z + .19), .055, k * 40 + e * 5 + j, "5f8a3c", "3f6228")
                if (j + k) % 2: ball((x, y, z + .27), .016, mat("plain", "d87a94", "b0506c"), 1)
                leaves([(Vector((x * 1.06, y * 1.06, z + .12)), Vector((.03, .03, .07)))], 160, .013, "6f9444", "4a6c2c", j)
    for sgn in (-1, 1):
        for k in range(n - 1): y = -(.96 - k * .18) / 2 - .004; z = k * .2; mesh([[(sgn * .13 - .025, y, z), (sgn * .13 + .025, y, z), (sgn * .13 + .025, y + .01, z + .2), (sgn * .13 - .025, y + .01, z + .2)]], mat("plain", "a8d8e4", "6fb4c8", 1, .1))
    for k in range(20): box((0, -.5 + k * .022, 0), (.12, .023, .03 + k * .048), stone("d3c096", "a8946a"))
    bark = mat("rock", "76604a", "4a3a2b", .4); round_((0, 0, 1.0), .05, .3, bark, .03, 10)
    blobs = [(Vector((math.cos(k * 2.4) * .15 * (k > 0), math.sin(k * 2.4) * .15 * (k > 0), 1.36 + .05 * (k % 3))), Vector((.15, .15, .1))) for k in range(6)]; leaves(blobs, 5000, .02, "c08a9a", "8a9a50", 9)

@model
def cathedral():
    m, r = mat("stone", "cfc6b4", "a69c88", 1.3), tiles("5f4f86", "42365f", .9)
    box((0, .1, 0), (.36, .8, .42), m); gable((0, .1, .42), (.8, .36), .24, r, m, math.pi / 2, .025)
    box((0, .16, 0), (.8, .26, .36), m); gable((0, .16, .36), (.8, .26), .19, r, m, 0, .02)
    for s in (-1, 1):
        x = s * .19; box((x, -.32, 0), (.17, .17, .78), m, 0, .96); lathe((x, -.32, .78), [(.115, 0), (.07, .16), (.03, .34), (.003, .5)], r, 8, False); ball((x, -.32, 1.29), .018, gold(), 2)
        for z in (.2, .42, .6): opening((x, -.405, z), (.05, .11), "y", glass(), m)
        for z in (.42, .6): opening((x + .08, -.32, z), (.05, .11), "x", glass(), m)
        for y in (.0, .34, .46):
            opening((s * .182, y, .14), (.05, .17), "x", mat("plain", "7f9fe0", "8a4ac0", 1, .2, .35), m) if s > 0 else None
            bent([(s * .3, y + .05, 0), (s * .3, y + .05, .2), (s * .2, y + .05, .36)], .022, .014, m, 6)
    box((0, .16, .5), (.2, .2, .34), m); lathe((0, .16, .84), [(.145, 0), (.08, .2), (.035, .42), (.003, .66)], r, 8, False); ball((0, .16, 1.51), .024, gold(), 2)
    opening((0, -.303, 0), (.12, .2), "y", wood("4c321d", "352213"), m); round_((0, 0, 0), .001, .001, m); ball((0, -.31, .32), (.065, .012, .065), mat("plain", "9ab8f0", "c070d0", 1, .2, .45), 2); box((0, -.27, 0), (.22, .06, .5), m)


# --- What is left of towns ------------------------------------------------------------------

def old(): return stone("a8a08a", "7a735f", 1.6)

@model
def ruin_wall():
    s = old()
    for x, w, h in ((-.33, .14, .38), (-.19, .14, .3), (-.05, .14, .34), (.09, .14, .18), (.23, .12, .08)): box((x, .2, 0), (w, .09, h), s, 0, .97)
    for y, h in ((.1, .3), (-.03, .2), (-.16, .1)): box((-.36, y, 0), (.09, .13, h), s, 0, .97)
    opening((-.12, .155, .1), (.07, .13), "y", dark(), s)
    for k in range(9): rnd = random.Random(k); box((rnd.uniform(-.2, .38), rnd.uniform(-.35, .08), -.01), (.08, .06, .05), s, rnd.random() * 3)
    for k in range(5): moss((-.3 + k * .15, .13 - .05 * (k % 2), 0), .035, k)

@model
def ruin_columns():
    s, w = old(), mat("plaster", "bdb59d", "8e8670")
    round_((0, 0, -.01), .4, .04, s, .38, 16)
    for k, h in enumerate((.5, .2, .46, .1, .3, .14)):
        a = k * 1.047; x, y = math.cos(a) * .28, math.sin(a) * .28; box((x, y, .03), (.1, .1, .03), s, a); round_((x, y, .06), .036, h, w, .031, 12)
        if h > .4: box((x, y, .06 + h), (.09, .09, .03), s, a)
    bent([(-.1, -.12, .06), (.02, -.05, .065), (.14, .0, .07)], .034, .034, w, 10)
    for k in range(6): moss((math.cos(k * 1.1) * .36, math.sin(k * 1.1) * .36, .02), .035, k)

@model
def ruin_stones():
    s = old()
    for k in range(12): rnd = random.Random(k + 5); box((rnd.uniform(-.38, .38), rnd.uniform(-.38, .38), -.015), (rnd.uniform(.07, .15), rnd.uniform(.06, .1), rnd.uniform(.04, .14)), s, rnd.random() * 3, .95)
    for x, y, w, d in ((0, .3, .5, .06), (-.3, 0, .06, .5)): box((x, y, 0), (w, d, .05), s)
    box((.1, .1, 0), (.12, .12, .26), s, .2, .92)
    for k in range(6): moss((math.cos(k * 1.1) * .3, math.sin(k * 1.1) * .25, 0), .04, k + 3)

@model
def ruin_monument():
    s = old()
    for k in range(3): box((0, 0, k * .05 - .01), (.86 - k * .18, .86 - k * .18, .05), s)
    box((0, 0, .14), (.28, .28, .55), s, .06, .74)
    for k in range(5): a = k * 1.3; box((math.cos(a) * .05, math.sin(a) * .05, .66), (.09, .08, .05 + .03 * (k % 3)), s, a)
    opening((0, -.135, .25), (.06, .09), "y", gold(), s); opening((.13, 0, .4), (.05, .08), "x", gold(), s)
    for k in range(10): rnd = random.Random(k + 9); box((rnd.uniform(-.42, .42), rnd.uniform(-.44, -.25), -.01), (.1, .07, .06), s, rnd.random() * 3)
    for k in range(7): moss((math.cos(k * .9) * .4, math.sin(k * .9) * .4, 0), .045, k + 3)
    leaves([(Vector((-.1, -.13, .3)), Vector((.04, .02, .16)))], 500, .012, "5f7d38", "3f5a26", 4)


# --- Soldiers. What is made of cloth takes the colour of their god. ----------------------------

@model
def tent():
    c = mat("cloth", "ffffff", "e8e0d0"); w = mat("fur", "cfc2a0", "a89a78"); n = 10; r, h = .27, .4
    ring = [Vector((math.cos((k + .5) * math.tau / n) * r, math.sin((k + .5) * math.tau / n) * r, 0)) for k in range(n)]
    a = [p * .93 + Vector((0, 0, .1)) for p in ring]; b = [p * .4 + Vector((0, 0, h * .66)) for p in ring]; t = Vector((0, 0, h))
    mesh([[ring[k], ring[(k + 1) % n], a[(k + 1) % n], a[k]] for k in range(n)], w); mesh([[a[k], a[(k + 1) % n], b[(k + 1) % n], b[k]] for k in range(n)], w); mesh([[b[k], b[(k + 1) % n], t] for k in range(n)], c)
    for k in range(n): beam(a[k], a[(k + 1) % n], .014, c)
    mesh([[(-.07, -r * .97, 0), (.07, -r * .97, 0), (0, -r * .6, .21)]], dark()); beam((0, 0, h - .02), (0, 0, h + .07), .012, wood())

@model
def soldier():
    """Drawn small and round, with a head as large as the body."""
    c, skin, st, dark = mat("cloth", "ffffff"), mat("plain", "f0c9a4", "e0b08a"), mat("metal", "dcdde2", "c0c2ca"), mat("plain", "2e2430")
    for s in (-1, 1):
        bent([(s * .017, 0, .068), (s * .019, -.002, .036), (s * .019, 0, .008)], .015, .012, mat("plain", "6a5648"), 7); ball((s * .019, -.009, .009), (.014, .022, .011), st, 2)
        ball((s * .040, 0, .124), (.020, .020, .015), st, 2); bent([(s * .036, 0, .118), (s * .049, -.012, .096), (s * .043, -.034, .090)], .011, .010, c, 7); ball((s * .043, -.037, .090), .011, skin, 2)
        ball((s * .0155, -.0375, .163), (.0055, .003, .0095), dark, 2)
    lathe((0, 0, .058), [(.046, 0), (.034, .024), (.031, .045), (.026, .070), (.010, .078)], c, 14); lathe((0, 0, .088), [(.032, 0), (.037, .020), (.030, .040), (.012, .047)], st, 12)
    ball((0, -.002, .167), (.040, .038, .036), skin, 3)
    dome((0, .002, .170), .0445, .045, st, 14, 6); bent([(-.044, -.004, .172), (-.030, -.033, .184), (0, -.045, .188), (.030, -.033, .184), (.044, -.004, .172)], .006, .006, gold(), 6)
    bent([(0, -.018, .214), (0, .008, .238), (0, .036, .226), (0, .054, .190)], .008, .013, c, 7)
    beam((.043, -.046, 0), (.043, -.046, .27), .008, wood()); round_((.043, -.046, .265), .013, .045, st, .001, 6); ball((.043, -.046, .265), .010, gold(), 1)
    ball((-.046, -.046, .094), (.034, .008, .040), gold(), 2); ball((-.046, -.050, .094), (.029, .008, .034), c, 2); ball((-.046, -.058, .094), .010, gold(), 1)

@model
def flag():
    beam((0, 0, 0), (0, 0, .8), .014, wood("9a7f58", "6e5a3c")); ball((0, 0, .81), .016, gold(), 2)
    n = 9; f = []
    for k in range(n): x0, x1 = k / n * .42, (k + 1) / n * .42; f += [[Vector((x0, 0, .5 + .015 * k)), Vector((x1, 0, .5 + .015 * (k + 1))), Vector((x1, 0, .78)), Vector((x0, 0, .78))]]
    mesh(f, mat("cloth", "ffffff")); mesh([q[::-1] for q in f], mat("cloth", "ffffff"))

@model
def sword():
    s = mat("plain", "c8ccd2", "9aa0a8", 1, .2, 0, 1); 
    for side in (-1, 1): mesh([[(-.022, 0, .16), (0, side * .006, .16), (0, side * .004, .62), (-.018, 0, .6)][::-side], [(0, side * .006, .16), (.022, 0, .16), (.018, 0, .6), (0, side * .004, .62)][::-side], [(-.018, 0, .6), (0, side * .004, .62), (0, 0, .69)][::-side], [(0, side * .004, .62), (.018, 0, .6), (0, 0, .69)][::-side]], s)
    beam((-.075, 0, .155), (.075, 0, .155), .018, gold()); round_((0, 0, .05), .012, .1, wood("5a3c22"), None, 8); ball((0, 0, .04), .018, gold(), 2)


# --- What grows and lives between the houses ------------------------------------------

def upright(places, c, row=False):
    """Pictures of grass or corn that stand up. places: [middle of the foot, the way along,
    half its width, its height, a lean]."""
    faces, normals = [], []
    for at, along, w, h, lean in places:
        at, along = Vector(at), Vector(along).normalized() * w
        top = Vector((lean[0], lean[1], h))
        faces.append([at - along, at + along, at + along + top, at - along + top])
        normals += [(0, 0, 1)] * 4
    o = mesh(faces, mat("needles" if row else "leaf", c))
    o["round"] = [v for n in normals for v in n]
    o["depth"] = [v for _ in faces for v in (.35, .35, 1, 1)]
    o["foot"] = 1

@model
def corn():
    """A tile of it, in rows along x."""
    rnd = random.Random(2)
    upright([((0, -.5 + (k + .5) / 13, 0), (1, rnd.uniform(-.015, .015), 0), .5, rnd.uniform(.058, .07), (0, rnd.uniform(-.02, .03))) for k in range(13)], "ffffff", True)

def tussocks(seed, flowers):
    rnd = random.Random(seed)
    upright([((rnd.uniform(-.48, .48), rnd.uniform(-.48, .48), -.004), (rnd.gauss(0, 1), rnd.gauss(0, 1), 0), rnd.uniform(.028, .045), rnd.uniform(.035, .06), (rnd.uniform(-.01, .01), rnd.uniform(-.01, .01))) for _ in range(26)], "9aa650")
    for _ in range(9 if flowers else 0):
        x, y = rnd.gauss(.1, .16), rnd.gauss(0, .16)
        ball((x, y, .03), .0065, mat("plain", rnd.choice(["f6efe0", "f2c53d", "d9566b", "8f7bd6"])), 1)

@model
def meadow_1(): tussocks(1, False)
@model
def meadow_2(): tussocks(2, True)
@model
def meadow_3():
    bush((.12, .1, 0), .055, 4, "7da03f", "567a2a"); bush((.2, .04, 0), .04, 5, "8aa844", "5f8030")
@model
def meadow_4():
    tussocks(4, True)
    boulder((-.1, .12, .01), .045, 3, "a8a294", "7d776a"); boulder((-.03, .16, .005), .026, 4, "a8a294", "7d776a")

def person(skirt, hair, hat=None):
    """In cloth of any colour, with a large head."""
    c, skin, h, dark = mat("cloth", "ffffff"), mat("plain", "f3cda8", "e2b48e"), mat("plain", hair), mat("plain", "33262e")
    lathe((0, 0, .006), [(.021 if skirt else .015, 0), (.0145, .020), (.0135, .032), (.006, .038)], c, 9)
    for s in (-1, 1):
        ball((s * .008, -.004, .004), (.006, .009, .005), mat("plain", "5a4234"), 1); bent([(s * .012, 0, .037), (s * .019, -.003, .027), (s * .016, -.010, .021)], .0052, .0042, c, 5)
        ball((s * .0066, -.0158, .0570), (.0024, .0014, .0040), dark, 1)
    ball((0, 0, .058), (.0172, .0165, .0160), skin, 2); dome((0, .0022, .0590), .0190, .0185, h, 10, 4)
    if skirt: ball((0, .017, .050), (.013, .008, .018), h, 1)
    if hat: round_((0, 0, .066), .030, .002, mat("thatch", hat), None, 12); dome((0, 0, .067), .0175, .014, mat("thatch", hat), 10, 3)

@model
def person_1(): person(False, "4a3222", "d9bb74")
@model
def person_2(): person(True, "7a4a28")

@model
def boat():
    """Its bow towards x."""
    w = wood("9a6b3f", "6f4a2a")
    n = 8
    ribs = []
    for k in range(n + 1):
        t = k / n * 2 - 1
        half = .055 * (1 - abs(t) ** 2.4) ** .6 + .002
        up = .02 * t * t
        ribs.append([(t * .17, -half, .045 + up), (t * .165, -half * .6, .005 + up), (t * .16, 0, -.012 + up), (t * .165, half * .6, .005 + up), (t * .17, half, .045 + up)])
    skin_ = [[ribs[k][j], ribs[k][j + 1], ribs[k + 1][j + 1], ribs[k + 1][j]] for k in range(n) for j in range(4)]
    mesh(skin_, w); mesh([f[::-1] for f in skin_], w)
    box((0, 0, .012), (.2, .06, .006), w); box((-.05, 0, .035), (.02, .09, .005), w); box((.08, 0, .035), (.02, .07, .005), w)
    beam((.02, 0, .01), (.02, 0, .27), .009, w); beam((.03, -.075, .235), (.03, .075, .235), .007, w)
    f = []
    for k in range(6):
        y0, y1 = -.07 + .14 * k / 6, -.07 + .14 * (k + 1) / 6
        b = lambda y: .035 * (1 - (y / .08) ** 2)
        for z0, z1, s0, s1 in ((.23, .16, 0, 1), (.16, .085, 1, .3)):
            f.append([(.032 + b(y0) * s0, y0, z0), (.032 + b(y0) * s1, y0, z1), (.032 + b(y1) * s1, y1, z1), (.032 + b(y1) * s0, y1, z0)])
    sail = mat("cloth", "fff6e2")
    mesh(f, sail); mesh([q[::-1] for q in f], sail)
    barrel((-.1, 0, .018), .014); crate((-.02, .012, .018), .025)

@model
def bird():
    """Flying towards x with its wings half up."""
    c = mat("plain", "f4f2ec", "d5d2c8", 1, .8, .25)
    f = [[(.03, 0, .004), (-.012, 0, .004), (-.022, .075, .03), (-.008, .07, .028)], [(.03, 0, .004), (-.008, -.07, .028), (-.022, -.075, .03), (-.012, 0, .004)]]
    mesh(f, c); mesh([q[::-1] for q in f], c); ball((0, 0, 0), (.04, .008, .007), c, 1)


# --- Other animals ----------------------------------------------------------------------------

@model
def antelope(): beast("dcae7c", "fbeccb", "8a5a34", .116, .145, (.084, .192), (.120, .184), (.020, .010), "straight", .92)
@model
def antelope_graze(): beast("dcae7c", "fbeccb", "8a5a34", .116, .145, (.112, .068), (.136, .034), (.020, .010), "straight", .92)
@model
def reindeer(): beast("9a8478", "f0e8de", "5e4c46", .108, .16, (.094, .162), (.136, .150), (.016, .012), True, 1.12)
@model
def reindeer_graze(): beast("9a8478", "f0e8de", "5e4c46", .108, .16, (.114, .068), (.142, .034), (.016, .012), True, 1.12)
@model
def snow_wolf(): beast("e8eefa", "ffffff", "b9c6e0", .080, .145, (.094, .112), (.134, .102), (.066, -.016), None, 1.04, .034, .62)
@model
def lion():
    beast("e6bd84", "fbe6b4", "c99a62", .096, .165, (.098, .132), (.134, .122), (.085, .010), None, 1.16, .016)
    d = Vector((1, 1, 0)).normalized(); s = Vector((-d.y, d.x, 0)); f = mat("plain", "a86f4c")
    for ring, (back, r, n) in enumerate(((.086, .038, 12), (.070, .044, 12), (.054, .036, 10))):
        for k in range(n): a = (k + .5 * (ring % 2)) * math.tau / n; ball(d * back + s * math.cos(a) * r + Vector((0, 0, .130 + math.sin(a) * r)), (.017, .017, .018), f, 2)
    ball(d * -.166 + Vector((0, 0, .118)), .016, f, 2)


# --- Gods, in parts. Everything is cloth, so that each part can have its own colour. 1.8 units
# high, looking to -y. ------------------------------------------------------------------------

def C(o="d8d8d8"): return mat("cloth", "ffffff", o)

def sculpt(o, change):
    for v in o.data.vertices: v.co = change(v.co.copy())
    for p in o.data.polygons: p.use_smooth = True

def bump(p, at, r): return math.exp(-((p - Vector(at)).length / r) ** 2)

def torso(rows, folds=0.0, seed=0, sides=40, material=None):
    """rows: [height, half width, half depth, forward]."""
    rings = []
    for z, w, d, f in rows:
        t = max(0, (1.0 - z)) * folds
        rings.append([Vector((math.cos(a) * w * (1 + t * .09 * math.sin(a * 11 + seed + z * 1.5)), -f + math.sin(a) * d * (1 + t * .09 * math.sin(a * 11 + seed + z * 1.5)), z)) for a in (k * math.tau / sides for k in range(sides))])
    mesh([[a[k], a[(k + 1) % sides], b[(k + 1) % sides], b[k]] for a, b in zip(rings, rings[1:]) for k in range(sides)], material or C(), True)


def hand(at, palm, s, big=1.22):
    """Long fingers, a little apart and a little bent. palm: which way they point, across and up."""
    at = Vector(at); on = Vector((0, palm[0], palm[1])).normalized(); bend = Vector((0, -on.z, on.y)) * (1 if s > 0 else -1); go = lambda x, a, b=0: at + (Vector((x, 0, 0)) + on * a + bend * b) * big
    o = ball((0, 0, 0), (.0205, .012, .027), C(), 3); o.matrix_world = Matrix.Translation(go(0, .014)) @ on.to_track_quat("Z", "Y").to_matrix().to_4x4() @ Matrix.Scale(big, 4) @ o.matrix_world
    for k, long in enumerate((.040, .049, .046, .036)):
        x = (k - 1.5) * .0098 * -s; bent([go(x, .024), go(x * 1.25, .030 + long * .5, .003 + .002 * k), go(x * 1.40, .030 + long, .012 + .004 * k)], .0056 * big, .0034 * big, C(), 7)
    bent([go(-s * .012, .006), go(-s * .027, .020, .006), go(-s * .033, .040, .012)], .0066 * big, .0040 * big, C(), 7)

def panel(g, m, reps, base, flip=False):
    """Cloth with an outside and a lining. The viewer reads from its own coordinates where on the
    cloth it is: along the hem in repeats, and from the top (base) to the hem (base + 1)."""
    rows, n = len(g) - 1, len(g[0]) - 1
    for lining in (False, True):
        q, st = [], []
        for i in range(rows):
            for k in range(n):
                c = [(i, k), (i + 1, k), (i + 1, k + 1), (i, k + 1)]
                if lining != flip: c = c[::-1]
                q.append([g[a][b] for a, b in c]); st += [(b / n * reps, base + a / rows * .999 + (10 if lining else 0)) for a, b in c]
        o = mesh(q, m, True); o["own_uv"] = True
        for l, v in zip(o.data.uv_layers[0].data, st): l.uv = v

ARMS = {1: [(.150, 0, 1.405), (.215, -.02, 1.24), (.235, -.13, 1.16), (.225, -.255, 1.245)], -1: [(-.150, 0, 1.405), (-.215, .01, 1.22), (-.245, .0, 1.07), (-.270, -.06, .95)]}

def pleated(z0, z1, r0, r1, pleats, deep, m, rows=9, sides=144, back=0.0, start=0.0, over=1.0):
    """A skirt that flares out, in folds that deepen towards the hem."""
    rings = []
    for i in range(rows + 1):
        t = start + (1 - start) * i / rows; z = z0 + (z1 - z0) * t; r = (r0 + (r1 - r0) * t ** .8) * over
        ring = []
        for k in range(sides):
            a = math.tau * k / sides; f = 1 + deep * t * (abs(((a * pleats / math.tau) % 1) * 2 - 1) - .5) * 2
            ring.append(Vector((math.cos(a) * r * f, math.sin(a) * r * f * .86, z - back * t * max(0, math.sin(a)))))
        rings.append(ring)
    if start: mesh([[a[k], a[(k + 1) % sides], b[(k + 1) % sides], b[k]][::-1] for a, b in zip(rings, rings[1:]) for k in range(sides)], m, True)
    else: panel([r + r[:1] for r in rings], m, pleats, 20)

def cape(z0, z1, w0, w1, y0, y1, m, n=26, rows=12):
    g = []
    for i in range(rows + 1):
        t = i / rows; row = []
        for k in range(n + 1):
            u = k / n * 2 - 1
            row.append(Vector((u * (w0 + (w1 - w0) * t ** .8), y0 + (y1 - y0) * t ** 1.3 - .05 * u * u * (1 - t) + .035 * t * math.sin(u * 9 + 1), z0 + (z1 - z0) * t + .10 * t * (1 - abs(u)) * -1 + .05 * t)))
        g.append(row)
    panel(g, m, 14, 22, True)
    return g

@model
def god_robe_f():
    """What is of the god's own colour: a bodice, a short pleated skirt, boots and a long cape."""
    torso([(.96, .116, .088, 0), (1.01, .098, .076, .002), (1.06, .096, .076, .004), (1.13, .112, .090, .012), (1.21, .138, .114, .026), (1.27, .142, .116, .026), (1.33, .138, .094, .012), (1.38, .126, .070, .004), (1.41, .088, .056, .002), (1.435, .040, .040, .001)])
    pleated(1.0, .70, .118, .300, 14, .10, C("dcdcdc"), back=.05)
    cape(1.40, .13, .10, .40, .085, .34, C("c4c4c4")); boots("f", C())
    for s in (-1, 1):
        ball((s * .152, 0, 1.385), (.052, .050, .040), C(), 3)

@model
def god_robe_f_second():
    pleated(.995, .655, .110, .285, 18, .09, mat("cloth", "ffffff", "f4f4f4"), back=.05)
    torso([(1.04, .050, .092, .012), (1.12, .058, .104, .026), (1.21, .070, .128, .036), (1.27, .072, .130, .036), (1.33, .070, .110, .022), (1.39, .062, .080, .010), (1.455, .044, .048, .002)])
    for s in (-1, 1):  # sleeves that open like bells
        a = [Vector(p) for p in ARMS[s]]
        bent([a[0].lerp(a[1], .62), a[1], a[1].lerp(a[2], .55), a[2], a[2].lerp(a[3], .62)], .040, .060, mat("cloth", "ffffff", "f4f4f4"), 18)

@model
def god_robe_f_trim():
    epaulette(.166, 1.404, .048)
    ring = lambda z, w, d, r, y=0: bent([(math.cos(k * .2618) * w, math.sin(k * .2618) * d - y, z) for k in range(25)], r, r, C(), 6)
    pleated(1.0, .70, .118, .300, 14, .10, C(), 2, back=.05, start=.91, over=1.012)
    ring(1.0, .108, .086, .013); ring(1.03, .101, .081, .007); ring(1.452, .046, .050, .008)
    ball((0, -.105, 1.005), (.030, .016, .030), C(), 3); ball((0, -.150, 1.235), (.022, .012, .028), C(), 3)
    for s in (-1, 1):
        ring2 = lambda z, r, w: bent([(s * .063 + math.cos(k * .3927) * r, -.008 + math.sin(k * .3927) * r, z) for k in range(17)], w, w, C(), 6)
        ring2(.115, .038, .006)
        bent([(s * .02, -.105, 1.36), (s * .06, -.135, 1.28), (s * .085, -.125, 1.18), (s * .03, -.098, 1.06)], .006, .005, C(), 6)
        bent([(s * .05, -.112, .99), (s * .075, -.18, .88), (s * .10, -.262, .735)], .011, .017, C(), 6)  # bands down the skirt
        a = [Vector(p) for p in ARMS[s]]; c = a[2].lerp(a[3], .62); on = (a[3] - a[2]).normalized(); u = on.cross(Vector((1, 0, 0))).normalized(); v = on.cross(u)
        bent([c + (u * math.cos(k * .3927) + v * math.sin(k * .3927)) * .061 for k in range(17)], .008, .008, C(), 6)
    n = 24; edge = []
    for k in range(n + 1):
        u = k / n * 2 - 1; edge.append(Vector((u * .40, .34 + .035 * math.sin(u * 9 + 1), .13 - .10 * (1 - abs(u)) + .05)))
    bent(edge, .011, .011, C(), 6); round_band("f", .40, .066, .009, C())

@model
def god_robe_f_skin(): bare("f")

# --- Outfits: each has its own colour, a second one, trimmings and what is bare --------

LEGS = {"f": (.062, .046), "m": (.074, .056)}
ARMS_M = {1: [(.178, 0, 1.40), (.250, -.01, 1.21), (.275, -.12, 1.10), (.262, -.245, 1.165)], -1: [(-.178, 0, 1.40), (-.250, .01, 1.20), (-.278, -.0, 1.03), (-.292, -.05, .90)]}
def arms(who): return ARMS if who == "f" else ARMS_M

def shoulders(who):
    """The neck runs out into the shoulders."""
    w = 1 if who == "f" else 1.18
    torso([(z, a * w, d * (1 if z < 1.41 else w), y * .8) for z, a, d, y in ((1.31, .126, .090, .014), (1.33, .128, .086, .012), (1.375, .118, .062, .004), (1.40, .092, .050, .002), (1.42, .058, .042, .001), (1.445, .037, .036, 0), (1.50, .031, .032, 0), (1.56, .031, .032, 0))])

def leg(rows, m, sides=20):
    """Both legs, from rows of [height, aside, forward, half width, half depth]."""
    for s in (-1, 1):
        rings = [[Vector((s * x + math.cos(k * math.tau / sides) * w, -f + math.sin(k * math.tau / sides) * d, z)) for k in range(sides)] for z, x, f, w, d in rows[::-1]]
        mesh([[a[k], a[(k + 1) % sides], b[(k + 1) % sides], b[k]] for a, b in zip(rings, rings[1:]) for k in range(sides)], m, True)

def bare(who, legs=True, high=.84):
    """Neck, arms and hands, and the legs above the boots."""
    x, thick = LEGS[who]; big = 1 if who == "f" else 1.28
    shoulders(who)
    if legs: leg([(high, x * .95, 0, .074, .080), (.74, x * .98, .008, .068, .076), (.62, x, .012, .058, .064), (.52, x, .014, .049, .053), (.46, x, .016, .046, .049), (.38, x, .010, .046, .048)], C())
    for s in (-1, 1):
        a = arms(who)[s]; bent(a, .036 * big, .021 * big, C(), 12)
        hand(a[3], (-.35, .95) if s > 0 else (-.3, -.95), s)

def boots(who, m, top=.40, wide=1.0):
    """Close at the ankle and full at the calf, with a heel and a top that turns out."""
    x, thick = LEGS[who]; k = thick / .046 * wide
    rows = [(z, x * 1.02, f, w * k, d * k) for z, f, w, d in ((.44, .012, .050, .053), (.38, .010, .050, .053), (.31, -.002, .052, .057), (.24, -.006, .050, .056), (.16, -.002, .040, .045), (.10, .002, .034, .040), (.05, .004, .035, .043), (.012, .004, .034, .042)) if z < top - .012]
    leg([(top, x * 1.02, .014, .064 * k, .068 * k), (top - .010, x * 1.02, .014, .058 * k, .062 * k)] + rows, m)
    for s in (-1, 1):
        o = ball((0, 0, 0), 1, m, 3); at = Vector((s * x * 1.06, -.052, .008)); sculpt(o, lambda p: Vector((p.x * .037 * k * (1 - .22 * max(0, -p.y)), p.y * .088, max(-.15, p.z) * (.040 + .016 * p.y)))); o.matrix_world = Matrix.Translation(at)
        box((s * x * 1.04, .026, -.004), (.046 * k, .044, .026), m, 0, .9)

def round_band(who, z, r, w, m, dy=-.012):
    """Round the top of a boot, and from there a line down the shin to the foot."""
    x, thick = LEGS[who]; k = max(thick / .046, r / .0633)
    for s in (-1, 1):
        bent([(s * x * 1.02 + math.cos(k_ * .3927) * r, dy + math.sin(k_ * .3927) * r * 1.05, z) for k_ in range(17)], w, w, m, 6)
        if z > .32: bent([(s * x * 1.02, dy - r * 1.06, z), (s * x * 1.02, -.057 * k, .33), (s * x * 1.02, -.052 * k, .24), (s * x * 1.03, -.047 * k, .14), (s * x * 1.05, -.060, .062)], .0075, .0045, m, 6); jewel((s * x * 1.02, dy - r * 1.08, z - .006), .016)

def band(z, w, d, r, m, y=0): bent([(math.cos(k * .2618) * w, math.sin(k * .2618) * d - y, z) for k in range(25)], r, r, m, 6)

def cuff(who, along, r, w, m):
    for s in (-1, 1):
        a = [Vector(p) for p in arms(who)[s]]; c = a[2].lerp(a[3], along); on = (a[3] - a[2]).normalized(); u = on.cross(Vector((1, 0, 0))).normalized(); v = on.cross(u)
        bent([c + (u * math.cos(k * .3927) + v * math.sin(k * .3927)) * r for k in range(17)], w, w, m, 6)

def sleeve(who, r0, r1, m, start=0.0, end=.62):
    for s in (-1, 1):
        a = [Vector(p) for p in arms(who)[s]]
        bent([a[0].lerp(a[1], start), a[0].lerp(a[1], .62), a[1], a[1].lerp(a[2], .55), a[2], a[2].lerp(a[3], end)], r0, r1, m, 18)

CHEST_M = [(.94, .124, .094, 0), (1.0, .118, .088, 0), (1.08, .124, .092, .002), (1.2, .152, .112, .012), (1.29, .172, .122, .018), (1.36, .176, .108, .010), (1.405, .150, .076, .004), (1.435, .085, .055, .002)]
CHEST_F = [(.96, .116, .088, 0), (1.01, .098, .076, .002), (1.06, .096, .076, .004), (1.13, .112, .090, .012), (1.21, .138, .114, .026), (1.27, .142, .116, .026), (1.33, .138, .094, .012), (1.38, .126, .070, .004), (1.41, .088, .056, .002), (1.435, .040, .040, .001)]
def chest(who, m, over=1.0, low=0, high=9):
    torso([(z, w * over, d * over, y) for z, w, d, y in (CHEST_F if who == "f" else CHEST_M) if low <= z <= high], 0, 0, 40, m)

def trousers(m, end=.42):
    leg([(.97, .050, 0, .062, .078), (.88, .064, .002, .076, .086), (.76, .073, .008, .074, .082), (.62, .077, .012, .064, .070), (.52, .077, .014, .056, .060), (end, .077, .012, .054, .058)], m)

def coat(z0, z1, r0, r1, gap, m, flat=.80, folds=7, start=0.0, over=1.0, rows=10, n=60, edge=None):
    """The lower part of a long coat, open in front. With edge it is only a strip along its border."""
    def at(t, u):
        a = -math.pi / 2 + gap * (1 + .5 * t) + (math.tau - 2 * gap * (1 + .5 * t)) * u
        r = (r0 + (r1 - r0) * t ** .85) * over * (1 + .05 * t * math.sin(u * math.tau * folds))
        return Vector((math.cos(a) * r, math.sin(a) * r * flat, z0 + (z1 - z0) * t - .05 * t * math.sin(u * math.pi)))
    if edge:
        for u in (0, 1): bent([at(i / rows, u) for i in range(rows + 1)], edge, edge, m, 6)
        bent([at(1, k / n) for k in range(n + 1)], edge, edge, m, 6)
        return
    g = [[at(start + (1 - start) * i / rows, k / n) for k in range(n + 1)] for i in range(rows + 1)]
    panel(g, m, 14, 22)

def cape_edge(z0=1.40, z1=.13, w1=.40, y1=.34):
    n = 24; edge = []
    for k in range(n + 1): u = k / n * 2 - 1; edge.append(Vector((u * w1, y1 + .035 * math.sin(u * 9 + 1), z1 - .10 * (1 - abs(u)) + .05)))
    bent(edge, .011, .011, C(), 6)

def buttons(x, y, z0, z1, n=4):
    """Two rows, with a cord from one to the other."""
    for k in range(n):
        t = k / (n - 1); z = z0 + (z1 - z0) * t; w = x * (1 - .25 * t); d = y + .030 * t * t
        for s in (-1, 1): ball((s * w, d, z), (.0095, .006, .0095), C(), 2)
        bent([(-w, d - .002, z), (0, d - .008, z - .012), (w, d - .002, z)], .0032, .0032, C(), 5)

def epaulette(x, z, r):
    """A plate that falls over the shoulder, with a fringe."""
    for s in (-1, 1):
        for k in range(2): ball((s * (x + k * .012), -.004, z - k * .016), (r * (1 + .10 * k), r * (.98 + .08 * k), r * .36), C("ffffff" if k else "d0d0d0"), 3, 0, 0, (0, s * .38, 0))
        for k in range(11):
            a = (k - 5) * .30; c = Vector((s * (x + .010 + math.cos(a) * r * 1.02), -.004 + math.sin(a) * r * 1.02, z - .020 - math.cos(a) * r * .38)); bent([c, c + Vector((s * .010, 0, -.020)), c + Vector((s * .010, 0, -.044))], .0055, .0065, C("d8d8d8"), 5)

def jewel(p, r): ball(p, (r, r * .55, r * 1.2), C(), 3)

WHITE = lambda: mat("cloth", "ffffff", "f4f4f4")
STEEL = lambda: mat("metal", "ffffff")

@model
def god_robe_m():
    """A long coat over dark trousers, with a cape from one shoulder to the other."""
    chest("m", C()); coat(1.0, .30, .124, .30, .52, C()); boots("m", C("bcbcbc"), .44); sleeve("m", .056, .068, C(), 0, .45)
    cape(1.41, .12, .13, .40, .10, .36, C("c4c4c4"))
@model
def god_robe_m_second():
    trousers(C("c4bcc8"))
    torso([(.98, .070, .106, .014), (1.12, .070, .118, .020), (1.22, .076, .134, .026), (1.30, .076, .136, .028), (1.37, .070, .118, .020), (1.41, .068, .088, .010), (1.44, .062, .064, .004), (1.475, .058, .058, .002)], 0, 0, 40, WHITE())
    sleeve("m", .040, .056, WHITE(), .9, .72)
@model
def god_robe_m_trim():
    epaulette(.200, 1.420, .064); buttons(.052, -.140, 1.33, 1.08); band(1.0, .128, .100, .015, C()); jewel((0, -.112, 1.0), .034); band(1.472, .060, .060, .008, C()); jewel((0, -.075, 1.43), .020)
    coat(1.0, .30, .124, .30, .52, C(), edge=.010); cuff("m", .45, .068, .010, C()); cape_edge(1.41, .12, .40, .36); round_band("m", .44, .080, .010, C())
    for s in (-1, 1):
        bent([(s * .075, -.080, 1.42), (s * .082, -.118, 1.34), (s * .078, -.128, 1.22), (s * .068, -.100, 1.02)], .009, .009, C(), 6)
@model
def god_robe_m_skin(): bare("m", False)

@model
def god_armour_f():
    """A breastplate, plates at the hips, and steel to above the knee."""
    m = STEEL(); chest("f", m, 1.05, 1.05); boots("f", m, .50, 1.10)
    for s in (-1, 1):
        for k in range(3): ball((s * (.158 + k * .017), 0, 1.402 - k * .040), (.066 - k * .007, .066 - k * .005, .034), m, 3)
        a = [Vector(p) for p in ARMS[s]]; bent([a[1].lerp(a[2], .15), a[2], a[2].lerp(a[3], .80)], .050, .038, m, 14); ball(a[1].lerp(a[2], .1), .050, m, 2)
        ball((s * .063, -.055, .505), (.048, .034, .058), m, 3)
    for k in range(9):
        a = -math.pi / 2 + (k - 4) * .44
        if k == 4: continue
        ball((math.cos(a) * .155, math.sin(a) * .135, .90), (.062, .030, .118), m, 3, 0, 0, (0, 0, a + math.pi / 2))
@model
def god_armour_f_second():
    pleated(1.02, .68, .110, .285, 16, .10, C(), back=.05); chest("f", C(), 1.0, 0, 1.13); cape(1.40, .13, .10, .40, .085, .34, C("c4c4c4"))
    sleeve("f", .044, .040, WHITE(), .30, .05)
@model
def god_armour_f_trim():
    pleated(1.02, .68, .110, .285, 16, .10, C(), 2, back=.05, start=.91, over=1.012); band(1.045, .106, .086, .013, C()); jewel((0, -.100, 1.045), .030)
    band(1.445, .044, .046, .009, C()); jewel((0, -.146, 1.27), .030); cape_edge(); round_band("f", .50, .070, .010, C()); cuff("f", .80, .042, .008, C())
    for s in (-1, 1):
        bent([(s * .015, -.150, 1.29), (s * .065, -.150, 1.33), (s * .125, -.095, 1.36)], .010, .005, C(), 6); bent([(s * .015, -.148, 1.24), (s * .06, -.140, 1.18), (s * .095, -.090, 1.10)], .008, .004, C(), 6)
        bent([(s * .100, -.055, 1.395), (s * .160, -.068, 1.410), (s * .222, -.030, 1.395)], .010, .008, C(), 6)
@model
def god_armour_f_skin(): bare("f")

@model
def god_armour_m():
    m = STEEL(); chest("m", m, 1.07, 1.0); boots("m", m, .52, 1.14)
    for s in (-1, 1):
        for k in range(3): ball((s * (.212 + k * .022), 0, 1.415 - k * .050), (.092 - k * .010, .090 - k * .008, .045), m, 3)
        a = [Vector(p) for p in ARMS_M[s]]; bent([a[1].lerp(a[2], .10), a[2], a[2].lerp(a[3], .80)], .066, .050, m, 14); ball(a[1].lerp(a[2], .05), .062, m, 2)
        ball((s * .078, -.060, .52), (.062, .042, .070), m, 3)
        bent([(s * .076, -.004, .84), (s * .080, -.010, .66)], .094, .080, m, 16)
    for k in range(9): a = -math.pi / 2 + (k - 4) * .42; ball((math.cos(a) * .165, math.sin(a) * .138, .90), (.066, .032, .112), m, 3, 0, 0, (0, 0, a + math.pi / 2))
@model
def god_armour_m_second():
    trousers(C("9a94a2")); sleeve("m", .058, .052, C("9a94a2"), 0, .05); cape(1.42, .10, .14, .44, .11, .38, C())
    f = [[(-.062, -.150, .98), (.062, -.150, .98), (.085, -.205, .56), (0, -.215, .49), (-.085, -.205, .56)]]; mesh(f, C()); mesh([x[::-1] for x in f], C())
@model
def god_armour_m_trim():
    band(.995, .136, .106, .016, C()); jewel((0, -.120, .995), .036); band(1.445, .062, .060, .012, C()); jewel((0, -.158, 1.30), .036); cape_edge(1.42, .10, .44, .38); cuff("m", .80, .054, .010, C()); round_band("m", .53, .088, .012, C())
    bent([(-.062, -.151, .98), (-.085, -.206, .56), (0, -.216, .49), (.085, -.206, .56), (.062, -.151, .98)], .008, .008, C(), 6)
    for s in (-1, 1):
        bent([(s * .03, -.155, 1.32), (s * .09, -.150, 1.36), (s * .155, -.095, 1.385)], .012, .006, C(), 6); bent([(s * .02, -.146, 1.25), (s * .07, -.138, 1.16), (s * .115, -.095, 1.05)], .009, .005, C(), 6)
        bent([(s * .130, -.070, 1.415), (s * .212, -.093, 1.430), (s * .300, -.040, 1.405)], .012, .010, C(), 6)
@model
def god_armour_m_skin(): bare("m", False)

def leaf_rows(rows, long, wide, m):
    """Rings of pointed leaves, each ring over the next: (height, reach across, reach deep, how many, how far they stand out)."""
    f, st = [], []
    for j, (z, w, d, n, lean) in enumerate(rows):
        for k in range(n):
            a = (k + .5 * (j % 2)) * math.tau / n; c, s = math.cos(a), math.sin(a)
            p = Vector((c * w, s * d, z)); out_ = Vector((c, s, 0)).normalized(); side = Vector((-s, c, 0)); L = long * (1 + .10 * math.sin(k * 2.4 + j))
            on = (Vector((0, 0, -1)) + out_ * lean).normalized(); up = side.cross(on)
            if up.dot(out_) < 0: up = -up
            mid = [p, p + on * L * .45 + up * .018, p + on * L + up * .006]
            for e in (-1, 1): f.append([mid[0] + side * e * wide * .30, mid[0], mid[1], mid[1] + side * e * wide * .5]); f.append([mid[1] + side * e * wide * .5, mid[1], mid[2]]); st += [(.3, 40), (0, 40), (0, 40.45), (.5, 40.45), (.5, 40.45), (0, 40.45), (0, 40.99)]
    for back in (False, True):
        o = mesh([x[::-1] for x in f] if back else f, m); o["own_uv"] = True; at = 0; uv = []
        for x in f: some = st[at:at + len(x)]; at += len(x); uv += some[::-1] if back else some
        for l, v in zip(o.data.uv_layers[0].data, uv): l.uv = v

@model
def god_leaves_f():
    """A dress of leaves, as if the wood itself had sewn it."""
    chest("f", C("b4b4b4"), 1.0, 0, 1.34)
    leaf_rows([(1.02, .100, .080, 14, .62), (.97, .128, .102, 16, .66), (.91, .162, .130, 18, .70), (.85, .195, .160, 20, .70)][::-1], .185, .085, C("d0d0d0"))
    leaf_rows([(1.375, .134, .092, 14, .30), (1.31, .150, .146, 16, .05)], .085, .050, C("e4e4e4"))
    cape(1.38, .30, .10, .34, .085, .30, C("8c8c8c")); boots("f", C("9c9c9c"), .34, .96)
@model
def god_leaves_f_second():
    pleated(1.0, .70, .108, .250, 12, .08, WHITE(), back=.03); sleeve("f", .040, .064, WHITE(), .70, .55)
@model
def god_leaves_f_trim():
    for k in range(12): a = k * math.tau / 12; ball((math.cos(a) * .106, math.sin(a) * .086, 1.02 + .008 * (k % 2)), .021, C(), 2)
    for s in (-1, 1):
        for k in range(5): a = k * math.tau / 5; ball((s * .150 + math.cos(a) * .026, -.030 + math.sin(a) * .010, 1.410 + math.sin(a) * .024), (.019, .012, .019), C(), 2)
    cuff("f", .55, .065, .008, C()); round_band("f", .34, .064, .010, C())
@model
def god_leaves_f_skin(): bare("f")

@model
def god_leaves_m():
    chest("m", C("b0b0b0")); boots("m", C("8c8c8c"), .46)
    leaf_rows([(1.0, .124, .096, 14, .46), (.93, .150, .118, 16, .46), (.84, .180, .145, 18, .44), (.74, .208, .170, 20, .40)][::-1], .22, .100, C("d0d0d0"))
    leaf_rows([(1.42, .150, .078, 14, .50), (1.36, .185, .110, 16, .30)][::-1], .13, .080, C("e4e4e4")); cape(1.41, .20, .13, .38, .10, .34, C("8c8c8c"))
@model
def god_leaves_m_second():
    trousers(C("c8b8a4")); sleeve("m", .050, .046, WHITE(), 0, .10)
@model
def god_leaves_m_trim():
    band(1.0, .130, .102, .014, C()); jewel((0, -.112, 1.0), .032); round_band("m", .46, .080, .010, C()); cuff("m", .30, .046, .010, C())
    jewel((0, -.120, 1.37), .024)
@model
def god_leaves_m_skin(): bare("m", False)

H = Vector((0, 0, 1.655))
def head(jaw=1.0, brow=1.0, nose=1.0):
    """Smooth, with a small chin. The features are painted on by the viewer."""
    o = ball((0, 0, 0), 1, C("c8c8c8"), 5)
    def shape(p):
        x, y, z = p; r = Vector((x * .083, y * .09, z * .108))
        if z < 0: r.x *= 1 - .50 * (-z) ** 1.9 / jaw; r.y *= 1 - .10 * (-z) ** 2
        if y < 0:
            r.y *= .93
            r.y -= .009 * nose * math.exp(-(x / .10) ** 2 - ((z + .20) / .09) ** 2)
            r.y += .004 * math.exp(-((abs(x) - .42) / .22) ** 2 - ((z - .02) / .2) ** 2)
            r.y -= .006 * brow * math.exp(-(x / .5) ** 2 - ((z + .72) / .22) ** 2)
        return r
    sculpt(o, shape); o.matrix_world = Matrix.Translation(H)
def ears():
    for s in (-1, 1): ball(H + Vector((s * .079, .008, -.002)), (.012, .022, .032), C(), 2, 0, 0, (0, s * .2, s * .35))
@model
def god_head(): head(); ears()
@model
def god_head_elf():
    head(.92, .7, .9)
    for s in (-1, 1): bent([H + Vector((s * .074, .0, -.012)), H + Vector((s * .1, .018, .02)), H + Vector((s * .135, .05, .075))], .018, .002, C(), 8)
@model
def god_head_orc():
    head(1.7, 2.2, 1.2)
    for s in (-1, 1): bent([H + Vector((s * .074, .0, -.01)), H + Vector((s * .11, .02, .01)), H + Vector((s * .14, .04, .02))], .02, .003, C(), 8)
@model
def god_head_lizard():
    """Dragon-blooded: fins for ears, and scales over the brow and the cheeks."""
    head(1.05, .9, .5); m = C("8c8c8c")
    for s in (-1, 1):
        for k in range(3): bent([H + Vector((s * .072, .004, -.002 - k * .014)), H + Vector((s * (.118 + .012 * (1 - k)), .032, .034 - k * .034)), H + Vector((s * (.150 - k * .014), .056, .066 - k * .052))], .014, .002, m, 6)
        for x, z in ((.058, -.050), (.066, -.030), (.069, -.012), (.050, -.064)): ball(H + Vector((s * x, -.083 * math.sqrt(max(0, 1 - (x / .083) ** 2)) + .004, z)), (.0075, .005, .0062), m, 1)
    for k in range(5): ball(H + Vector(((k - 2) * .013, -.080 + .002 * abs(k - 2), .056 + .006 * (k % 2))), (.0068, .004, .0072), m, 1)
@model
def god_head_insect():
    head(.86, .6, .5)
    for s in (-1, 1): bent([H + Vector((s * .070, -.010, -.060)), H + Vector((s * .062, -.052, -.082)), H + Vector((s * .036, -.082, -.092))], .012, .003, C("6c6c6c"), 7)
def lock(points, wide, thick, middle=None, steps=9):
    """A flat strand of hair that ends in a point, its edge towards the middle of the head."""
    P = [Vector(p) for p in points]
    Q = [P[0]] + P + [P[-1]]
    line = []
    for i in range(1, len(Q) - 2):
        for k in range(steps):
            t = k / steps; a, b, c, d = Q[i - 1:i + 3]
            line.append(.5 * ((2 * b) + (c - a) * t + (2 * a - 5 * b + 4 * c - d) * t * t + (3 * b - a - 3 * c + d) * t ** 3))
    line.append(P[-1])
    middle = Vector(middle or H)
    rings = []
    for i, p in enumerate(line):
        t = i / (len(line) - 1)
        on = (line[min(i + 1, len(line) - 1)] - line[max(i - 1, 0)]).normalized()
        out = p - middle; out = (out - on * out.dot(on)).normalized()
        side = on.cross(out)
        w = wide * min(1, .55 + t * 2.2) * (1 - t ** 3.2) + .0006
        d = thick * (1 - t ** 2.4) + .0004
        rings.append([p + side * w * a + out * d * b for a, b in ((1, 0), (.55, .8), (0, 1.15), (-.55, .8), (-1, 0), (0, -.6))])
    n = 6
    mesh([[a[k], a[(k + 1) % n], b[(k + 1) % n], b[k]][::-1] for a, b in zip(rings, rings[1:]) for k in range(n)], mat("cloth", "ffffff", "e8e8e8"), True)

def scalp():
    o = ball((0, 0, 0), 1, mat("cloth", "ffffff", "e8e8e8"), 4)
    def shape(p):
        r = Vector((p.x * .091, p.y * .102 + .006, p.z * .118 + .004))
        if p.y < -.1 and p.z < .45: r *= .72  # leaves the face free
        if p.z < -.45: r *= .8
        return r
    sculpt(o, shape); o.matrix_world = Matrix.Translation(H)

@model
def god_hair():
    """A cap of thick locks: a fringe in points, longer beside the face."""
    scalp()
    at = lambda x, y, z: H + Vector((x, y, z))
    for x0, x1, z1, w in ((-.012, -.004, .020, .019), (.018, .030, .012, .020), (-.040, -.036, .006, .020), (.045, .058, -.004, .019), (-.062, -.066, -.012, .018), (.004, .012, .034, .015), (-.026, -.018, .030, .015)):
        lock([at(x0 * .5, .0, .122), at(x0 * 1.1, -.075, .100), at((x0 + x1) * .56, -.103, .055), at(x1, -.094, z1)], w, .009)
    for s in (-1, 1):
        lock([at(s * .03, -.01, .118), at(s * .078, -.055, .075), at(s * .092, -.066, -.01), at(s * .080, -.074, -.105)], .019, .010)
        lock([at(s * .03, .01, .118), at(s * .088, -.025, .07), at(s * .104, -.028, -.02), at(s * .098, -.036, -.085)], .021, .011)
    for k in range(9):  # the back of the head
        a = math.pi * k / 8; c, d = math.cos(a), math.sin(a)
        lock([at(c * .02, .01, .122), at(c * .088, d * .09 + .008, .07), at(c * .105, d * .112 + .01, -.01), at(c * .115, d * .135 + .012, -.095 - .02 * (k % 2))], .031, .013)
    lock([at(.0, .0, .112), at(.012, -.022, .140), at(.034, -.052, .146), at(.050, -.078, .128)], .010, .005)  # one that never lies flat

@model
def god_hair_m():
    """Short and wild: swept to one side in front, standing out behind."""
    scalp()
    at = lambda x, y, z: H + Vector((x, y, z))
    for x0, x1, z1, w in ((.030, -.030, .022, .021), (.038, .002, .014, .020), (.044, .034, .010, .020), (.050, .060, .004, .019), (.010, -.054, .012, .021), (-.010, -.074, .000, .018), (-.030, -.084, .006, .020)):
        lock([at(x0 * .8, .0, .116), at(x0 * 1.0, -.075, .122), at((x0 + x1) * .5, -.112, .080), at(x1, -.102, z1)], w, .012)
    for s in (-1, 1):
        lock([at(s * .04, -.0, .112), at(s * .092, -.045, .080), at(s * .098, -.058, .010), at(s * .090, -.070, -.050)], .019, .011)
        lock([at(s * .04, .01, .112), at(s * .100, -.01, .070), at(s * .112, -.01, .000), at(s * .122, -.02, -.050)], .023, .012)
    rnd = random.Random(4)
    for row, (z, r, n) in enumerate(((.085, .060, 6), (.050, .088, 8), (-.005, .098, 9), (-.05, .088, 8))):
        for k in range(n):
            a = math.pi * (k + .5 * (row % 2)) / (n - .5); c, d = math.cos(a), math.sin(a); L = rnd.uniform(.055, .085)
            lock([at(c * r * .7, d * r * .7 + .01, z + .035), at(c * r * 1.08, d * r * 1.05 + .012, z + .012), at(c * (r + L * .75), d * (r + L * .75) + .014, z - .035 + .02 * (row < 2))], .030, .015, None, 6)

@model
def god_hair_long():
    at = lambda x, y, z: H + Vector((x, y, z))
    for k in range(13):
        a = math.pi * k / 12; c, d = math.cos(a), math.sin(a); w = math.sin(k * 2.3) * .03
        lock([at(c * .085, d * .085 + .01, .03), at(c * .125, d * .125 + .02, -.13), at(c * .135 + w * .5, d * .13 + .055, -.32), at(c * .175 + w, d * .11 + .11, -.50 - .10 * d - .03 * (k % 2))], .036, .015, at(0, 0, -.15), 10)
@model
def god_beard():
    at = lambda x, y, z: H + Vector((x, y, z))
    for k in range(11):
        x = (k - 5) / 5; lock([at(x * .070, -.030 - .040 * (1 - x * x), -.030 - .035 * (1 - x * x)), at(x * .078, -.075 - .035 * (1 - x * x), -.105), at(x * .064, -.095 - .02 * (1 - x * x), -.175), at(x * .030, -.098, -.235 + .07 * abs(x))], .024, .013, at(0, .05, -.10))
    for s in (-1, 1): lock([at(0, -.090, -.050), at(s * .028, -.102, -.053), at(s * .055, -.092, -.080), at(s * .074, -.080, -.120)], .012, .010, at(0, .05, -.06))
@model
def god_ears_beast():
    """Tall ears with a tuft."""
    m = mat("cloth", "ffffff", "e8e8e8"); at = lambda x, y, z: H + Vector((x, y, z))
    for s in (-1, 1):
        for dx, w, h in ((0, .034, .235), (.012, .024, .205), (-.012, .024, .200)): lock([at(s * (.050 + dx), .012, .080), at(s * (.070 + dx * 1.6), .010, .135), at(s * (.088 + dx * 1.4), .008, .185), at(s * (.098 + dx), .004, h)], w, .014, at(s * .05, .3, .1))
@model
def god_crest():
    """Horns that sweep back, and spines where others have hair."""
    scalp(); at = lambda x, y, z: H + Vector((x, y, z))
    for s in (-1, 1):
        for k in range(4): lock([at(s * .045, -.01 + k * .016, .105 - k * .02), at(s * .096, .01 + k * .022, .070 - k * .030), at(s * .118, .060 + k * .022, .020 - k * .036), at(s * (.112 - k * .012), .125 + k * .006, -.020 - k * .040)], .026, .014)
        lock([at(s * .030, -.060, .098), at(s * .080, -.058, .066), at(s * .092, -.050, .0), at(s * .086, -.058, -.060)], .018, .010)
    for k in range(6): lock([at(0, -.066 + k * .034, .104 + .012 * math.sin(k * .6)), at(0, -.030 + k * .036, .145 - k * .014), at(0, .030 + k * .032, .172 - k * .034), at(0, .080 + k * .024, .165 - k * .052)], .022, .016)
    for x in (-.040, -.014, .014, .040): lock([at(x * .7, -.02, .118), at(x, -.080, .098), at(x * 1.15, -.098, .062)], .018, .008)
@model
def god_horns():
    at = lambda x, y, z: H + Vector((x, y, z))
    for s in (-1, 1): bent([at(s * .052, -.045, .088), at(s * .088, -.010, .145), at(s * .100, .060, .185), at(s * .088, .130, .180), at(s * .080, .170, .205)], .021, .003, C(), 9)
@model
def god_feelers():
    """A shell for a cap, in plates, and two feelers."""
    scalp(); at = lambda x, y, z: H + Vector((x, y, z))
    for s in (-1, 1):
        bent([at(s * .026, -.062, .105), at(s * .050, -.105, .185), at(s * .105, -.120, .225), at(s * .165, -.095, .200)], .009, .006, C(), 7); ball(at(s * .168, -.092, .197), .017, C(), 2)
        lock([at(s * .020, -.050, .118), at(s * .072, -.082, .078), at(s * .092, -.062, .0), at(s * .072, -.074, -.085)], .030, .012)
        for k in range(4): lock([at(s * .012, .010, .120 - k * .030), at(s * .085, .035, .088 - k * .036), at(s * .128, .068, .020 - k * .042), at(s * .120, .092, -.050 - k * .042)], .046, .018)
    lock([at(0, .02, .128), at(0, -.070, .114), at(0, -.108, .066), at(0, -.102, .040)], .030, .012)
    for k in range(4): lock([at(0, .055, .112 - k * .036), at(0, .118, .070 - k * .044), at(0, .142, .0 - k * .048), at(0, .150, -.060 - k * .050)], .062, .020)
@model
def god_tusks():
    for s in (-1, 1): bent([H + Vector((s * .020, -.074, -.073)), H + Vector((s * .023, -.085, -.066)), H + Vector((s * .024, -.084, -.046))], .0062, .001, C(), 6)

def emblem(draw):
    """Behind the head, in the plane of the shoulders."""
    c = H + Vector((0, .13, .0)); draw(lambda x, z: c + Vector((x, 0, z)))
@model
def god_symbol_sun():
    def d(at):
        [bent([at(math.cos(k * .1309) * r, math.sin(k * .1309) * r) for k in range(49)], w, w, C(), 6) for r, w in ((.2, .009), (.218, .0035))]
        for k in range(12): a = k * .5236; r = .33 if k % 2 == 0 else .285; bent([at(math.cos(a) * .225, math.sin(a) * .225), at(math.cos(a) * r, math.sin(a) * r)], .012, .002, C(), 6)
    emblem(d)
@model
def god_symbol_moon():
    def d(at):
        n = 40; a = [math.radians(-222 + k * 264 / n) for k in range(n + 1)]; w = [.082 * math.sin(math.pi * k / n) ** .8 for k in range(n + 1)]
        o = [at(math.cos(x) * .30, math.sin(x) * .30) for x in a]; i = [at(math.cos(x) * (.30 - y), math.sin(x) * (.30 - y)) for x, y in zip(a, w)]
        for k in range(n): q = [o[k], o[k + 1], i[k + 1], i[k]]; mesh([q, q[::-1]], C())
        bent([at(math.cos(x) * .335, math.sin(x) * .335) for x in a[3:-3]], .0035, .0035, C(), 6)
        for x, z, r in ((0, .30, .034), (-.085, .275, .018), (.085, .275, .018)): star(at, x, z, r)
    emblem(d)
def star(at, x, z, r):
    p = [at(x + math.cos(k * math.pi / 4 + math.pi / 2) * r * (1 if k % 2 == 0 else .30), z + math.sin(k * math.pi / 4 + math.pi / 2) * r * (1 if k % 2 == 0 else .30)) for k in range(8)]
    mesh([p, p[::-1]], C())
@model
def god_symbol_tree():
    def d(at):
        for k in range(7): a = k * math.pi / 6; bent([at(math.cos(a) * .12, math.sin(a) * .12), at(math.cos(a + .1) * .2, math.sin(a + .1) * .2), at(math.cos(a) * .28, math.sin(a) * .28)], .012, .006, C(), 6); ball(at(math.cos(a) * .3, math.sin(a) * .3), (.034, .01, .034), C(), 2)
    emblem(d)
@model
def god_symbol_wave():
    def d(at):
        for r in range(3): 
            for s in (-1, 1):
                p = [(s * k * .045, .13 - r * .10 + .026 * math.sin(k * 1.15 + r)) for k in range(8 - r)]; x, z = p[-1]
                p += [(x + s * .040 * math.sin(q) + 0, z + .034 - .040 * math.cos(q)) for q in (.7, 1.5, 2.4, 3.3, 4.2)] + [(x - s * .004, z + .030)]  # each ends in a curl
                bent([at(*q) for q in p], .019 - .003 * r, .003, C(), 7)
    emblem(d)
@model
def god_symbol_flame():
    def d(at):
        for k in range(9): a = k * math.pi / 8; r = .33 if k % 2 else .27; bent([at(math.cos(a) * .15, math.sin(a) * .15), at(math.cos(a + .12) * .22, math.sin(a + .12) * .22), at(math.cos(a) * r, math.sin(a) * r)], .034, .002, C(), 7)
    emblem(d)
@model
def god_symbol_peak():
    def d(at):
        for p, w in (([(-.36, -.02), (-.24, .13), (-.18, .07), (-.10, .20), (0, .34), (.10, .20), (.18, .07), (.24, .13), (.36, -.02)], .011), ([(-.30, -.02), (-.17, .10), (-.09, .13), (0, .265), (.09, .13), (.17, .10), (.30, -.02)], .005)):
            for a, b in zip(p, p[1:]): bent([at(*a), at(*b)], w, w, C(), 6); ball(at(*b), w, C(), 1)
        bent([at(math.cos(k * .1309) * .42, .02 + math.sin(k * .1309) * .42) for k in range(1, 24)], .0035, .0035, C(), 6)
        star(at, 0, .40, .045); star(at, -.20, .27, .020); star(at, .20, .27, .020)
    emblem(d)

GEMS = {"robe_f": [(0, -.121, 1.005, .021), (0, -.162, 1.235, .015)], "robe_m": [(0, -.129, 1.0, .024), (0, -.085, 1.43, .013)],
        "armour_f": [(0, -.114, 1.045, .021), (0, -.161, 1.27, .021)], "armour_m": [(0, -.138, .995, .025), (0, -.176, 1.30, .025)], "leaves_f": [(0, -.140, 1.33, .018)], "leaves_m": [(0, -.128, 1.0, .022), (0, -.132, 1.37, .016)]}
def gems(key):
    for x, y, z, r in GEMS[key]:
        n = 8; ring = lambda q, d: [Vector((x + math.cos((k + .5) * math.tau / n) * r * q, y - d, z + math.sin((k + .5) * math.tau / n) * r * q * 1.2)) for k in range(n)]
        a, b = ring(1, -.004), ring(.62, r * .45); mesh([[a[k], a[(k + 1) % n], b[(k + 1) % n], b[k]] for k in range(n)] + [b], C())
@model
def god_gems_robe_f(): gems("robe_f")
@model
def god_gems_robe_m(): gems("robe_m")
@model
def god_gems_armour_f(): gems("armour_f")
@model
def god_gems_armour_m(): gems("armour_m")
@model
def god_gems_leaves_f(): gems("leaves_f")
@model
def god_gems_leaves_m(): gems("leaves_m")
@model
def god_light():
    """What floats over the open hand."""
    ball((0, 0, 0), .030, C(), 3)
    for tilt, r in ((.45, .058), (-.7, .070)):
        bent([(math.cos(k * .2618) * r, math.sin(k * .2618) * r * math.cos(tilt), math.sin(k * .2618) * r * math.sin(tilt)) for k in range(25)], .0022, .0022, C(), 5)
    for k in range(6):
        a = k * 2.4; ball((math.cos(a) * (.05 + .008 * k), math.sin(a) * .04, .035 + k * .020), (.0050, .0050, .0085), C(), 1)


# --- Files --------------------------------------------------------------------

def shade(points, normals, faces, tree, rays):
    """How much of the sky each corner sees."""
    out = np.ones(len(points))
    if tree is None:
        return out
    known = {}
    for i, (p, n, face) in enumerate(zip(points, normals, faces)):
        p = p + (face - p) * .22  # not right in the corner, where a beam may stand
        key = tuple(np.round(p, 3)) + tuple(np.round(n, 1))
        if key not in known:
            n = Vector(n)
            at, seen, whole = Vector(p) + n * .014, 0.0, 0.0
            for d in rays:
                w = d.dot(n)
                if w <= .05: continue
                whole += w
                far = tree.ray_cast(at, d, .5)[3]
                ground = at.z / -d.z if d.z < 0 else 9
                if far is None and ground > .5: seen += w
                elif far is not None and far < ground: seen += w * (far / .5) ** .7 * .8
                else: seen += w * min(1, .35 + ground)
            known[key] = seen / max(whole, 1e-6)
        out[i] = .3 + .7 * known[key]
    return out


def write(name, out):
    """Puts the whole scene in one file of two parts, solid and leafy."""
    bpy.context.view_layer.update()
    solid, leafy = [], []
    whole, faces = [], []
    for o in bpy.context.scene.objects:
        me = o.data
        m = o.matrix_world
        turn = m.to_3x3().inverted().transposed()
        flip = m.determinant() < 0
        base = len(whole)
        whole += [m @ v.co for v in me.vertices]
        me.calc_loop_triangles()
        info = [MATS[k["key"]] for k in me.materials]
        leaf = info[0]["kind"] in ("leaf", "needles")
        if not leaf:
            faces += [[base + v for v in p.vertices] for p in me.polygons]
        uv = me.uv_layers[0].data if me.uv_layers and not o.get("plain_uv") and len(me.uv_layers) else None
        corners = me.corner_normals
        round_n, depth = o.get("round"), o.get("depth")
        for t in me.loop_triangles:
            i = info[t.material_index]
            fn = (turn @ t.normal).normalized()
            u = Vector((-fn.y, fn.x, 0))
            u = u.normalized() if u.length > 1e-3 else Vector((1, 0, 0))
            v = fn.cross(u)
            loops = t.loops[::-1] if flip else t.loops
            for l in loops:
                p = m @ me.vertices[me.loops[l].vertex_index].co
                if leaf:
                    n = Vector(round_n[l * 3:l * 3 + 3])
                    q = l % 4
                    st = ((.0 if q in (0, 3) else .5) + (.5 if i["kind"] == "needles" else 0), 1.0 if q < 2 else 0.0)
                    if o.get("foot"): st = ((0 if q in (0, 3) else .5) + (.5 if i["kind"] == "needles" else 0), 1.0 if q < 2 else 0.0)
                    if o.get("core"): st = (-.75 if i["kind"] == "needles" else -.25, .5)  # no picture
                    leafy.append((*p, *n, *u, 1, *st, 0, depth[l], *i["color"], 1))
                else:
                    n = (turn @ corners[l].vector).normalized()
                    own = o.get("own_uv")
                    st = uv[l].uv if own else (p.dot(u), p.dot(v))
                    solid.append((*p, *n, *u, 1, st[0] / i["scale"], st[1] / i["scale"], LAYERS.index(i["kind"]) + .5, 1, *i["color"], 1 - i["glow"]))
    rnd = random.Random(3)
    rays = [Vector((rnd.gauss(0, 1), rnd.gauss(0, 1), rnd.gauss(0, 1))).normalized() for _ in range(40)]
    tree = BVHTree.FromPolygons(whole, faces) if faces else None
    parts, named = [], []
    for rows in (solid, leafy):
        if not rows: continue
        a = np.array(rows, float)
        if rows is solid:
            middle = np.repeat(a[:, :3].reshape(-1, 3, 3).mean(1), 3, 0)
            a[:, 13] = shade(a[:, :3], a[:, 3:6], middle, tree, rays)
        a[:, 6:10] = 0  # the viewer works the tangents out
        a[:, :3] = np.round(a[:, :3], 4)
        a[:, 3:] = np.round(a[:, 3:], 3)
        some, index = np.unique(a, axis=0, return_inverse=True)
        parts.append((some, index.reshape(-1)))
        named.append("solid" if rows is solid else "leafy")
    def turned_(v): return np.stack([v[:, 0], v[:, 2], -v[:, 1]], 1)
    blob, views, access, prims = b"", [], [], []
    def put(data, kind, code, target, bounds=False):
        nonlocal blob
        raw = data.tobytes()
        views.append(dict(buffer=0, byteOffset=len(blob), byteLength=len(raw), target=target))
        blob += raw + b"\0" * (-len(raw) % 4)
        a = dict(bufferView=len(views) - 1, componentType=code, count=len(data), type=kind)
        if bounds: a.update(min=data.min(0).tolist(), max=data.max(0).tolist())
        if code == 5123 and kind == "VEC4": a["normalized"] = True
        access.append(a)
        return len(access) - 1
    for k, (a, index) in enumerate(parts):
        f = lambda x: x.astype("<f4")
        at = dict(POSITION=put(f(turned_(a[:, :3])), "VEC3", 5126, 34962, True), NORMAL=put(f(turned_(a[:, 3:6])), "VEC3", 5126, 34962),
                  TEXCOORD_0=put(f(a[:, 10:12]), "VEC2", 5126, 34962),
                  TEXCOORD_1=put(f(a[:, 12:14]), "VEC2", 5126, 34962), COLOR_0=put(np.round(np.clip(a[:, 14:18], 0, 1) * 65535).astype("<u2"), "VEC4", 5123, 34962))
        prims.append(dict(attributes=at, indices=put(index.astype("<u2"), "SCALAR", 5123, 34963) if len(a) < 65535 else put(index.astype("<u4"), "SCALAR", 5125, 34963), material=k))
    doc = dict(asset=dict(version="2.0"), scene=0, scenes=[dict(nodes=[0])], nodes=[dict(mesh=0, name=name)], meshes=[dict(name=name, primitives=prims)],
               materials=[dict(name=n) for n in named], buffers=[dict(byteLength=len(blob))], bufferViews=views, accessors=access)
    text = json.dumps(doc, separators=(",", ":")).encode()
    text += b" " * (-len(text) % 4)
    with open(os.path.join(out, name + ".glb"), "wb") as f_:
        f_.write(struct.pack("<4sII", b"glTF", 2, 28 + len(text) + len(blob)) + struct.pack("<I4s", len(text), b"JSON") + text + struct.pack("<I4s", len(blob), b"BIN\0") + blob)
    return sum(len(i) for _, i in parts) // 3


if __name__ == "__main__":
    out = os.path.abspath(sys.argv[1]); os.makedirs(out, exist_ok=True)
    for name in sys.argv[2:] or MODELS:
        bpy.ops.wm.read_factory_settings(use_empty=True)
        MODELS[name]()
        print(name, write(name, out))
