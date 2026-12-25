"""Models what stands on the land and renders each thing to a picture for the viewer.

    pip install bpy pillow
    python art/models.py viewer/art/real [name ...]

One unit is one tile. The camera looks at the ground as the map does, two to one, and
every picture is three times as large as it is on the map at normal size. A shadow
falls to the right and a little away. `sprites.json` tells where the spot that
stands on the middle of the tile lies in each picture.
"""
import json, math, os, random, sys
import bpy, bmesh
from mathutils import Vector, Matrix, Euler
from PIL import Image

SHARP = 3
ASIDE = .08  # how far right of the tile the picture looks, for the shadow
PIXELS = 64 / math.sqrt(2) * SHARP  # to a unit
MODELS = {}
MATS = {}


def model(size=(1.9, 1.8), low=0.55, samples=48):
    """size: of the picture in units. low: the share of the height above the middle of the tile."""
    def keep(make):
        MODELS[make.__name__] = (make, size, low, samples)
        return make
    return keep


# --- Materials ----------------------------------------------------------------

def rgb(code):
    c = [int(code[i:i + 2], 16) / 255 for i in (0, 2, 4)]
    return tuple((v / 12.92 if v <= 0.04045 else ((v + 0.055) / 1.055) ** 2.4) for v in c) + (1,)


def mat(kind, color, other=None, scale=1.0, rough=0.85, glow=0.0, metal=0.0):
    key = (kind, color, other, scale, rough, glow, metal)
    if key in MATS:
        return MATS[key]
    m = bpy.data.materials.new(kind + color)
    m.use_nodes = True
    t = m.node_tree
    N, L = t.nodes, t.links
    b = N["Principled BSDF"]
    b.inputs["Roughness"].default_value = rough
    b.inputs["Metallic"].default_value = metal
    a, z = rgb(color), rgb(other or color)
    if not other:
        z = tuple(v * 0.55 for v in a[:3]) + (1,)
    where = N.new("ShaderNodeTexCoord")
    noise = N.new("ShaderNodeTexNoise")
    noise.inputs["Detail"].default_value = 6
    noise.inputs["Roughness"].default_value = 0.65
    L.new(where.outputs["Object"], noise.inputs["Vector"])
    grime = N.new("ShaderNodeMapRange")
    grime.inputs["From Min"].default_value, grime.inputs["From Max"].default_value = 0.32, 0.68
    L.new(noise.outputs["Fac"], grime.inputs["Value"])
    bump = N.new("ShaderNodeBump")
    if kind in ("tiles", "stone", "wood", "brick"):
        noise.inputs["Scale"].default_value = 9
        brick = N.new("ShaderNodeTexBrick")
        wide, high, gap = {"tiles": (.05, .036, .1), "stone": (.085, .045, .06), "wood": (.6, .035, .07), "brick": (.05, .022, .06)}[kind]
        brick.inputs["Scale"].default_value = 1
        brick.inputs["Brick Width"].default_value = wide * scale
        brick.inputs["Row Height"].default_value = high * scale
        brick.inputs["Mortar Size"].default_value = high * gap * scale
        brick.inputs["Mortar Smooth"].default_value = 0.6
        brick.inputs["Color1"].default_value = a
        brick.inputs["Color2"].default_value = z
        brick.inputs["Mortar"].default_value = tuple(v * 0.28 for v in z[:3]) + (1,)
        L.new(where.outputs["UV"], brick.inputs["Vector"])
        mix = N.new("ShaderNodeMixRGB")
        mix.blend_type = "MULTIPLY"
        mix.inputs["Fac"].default_value = 0.75
        L.new(brick.outputs["Color"], mix.inputs[1])
        ramp = N.new("ShaderNodeValToRGB")
        ramp.color_ramp.elements[0].color = (.42, .4, .36, 1)
        ramp.color_ramp.elements[1].color = (1.0, 1.0, 1.0, 1)
        L.new(grime.outputs[0], ramp.inputs[0])
        L.new(ramp.outputs[0], mix.inputs[2])
        L.new(mix.outputs[0], b.inputs["Base Color"])
        bump.invert = True
        bump.inputs["Strength"].default_value = 0.9
        bump.inputs["Distance"].default_value = 0.012
        L.new(brick.outputs["Fac"], bump.inputs["Height"])
    else:
        noise.inputs["Scale"].default_value = {"thatch": 40, "rock": 7, "leaf": 5, "fur": 12}.get(kind, 14) * scale
        mix = N.new("ShaderNodeMixRGB")
        mix.inputs[1].default_value, mix.inputs[2].default_value = z, a
        L.new(grime.outputs[0], mix.inputs["Fac"])
        out = mix
        if kind == "leaf":  # every leaf its own shade
            info = N.new("ShaderNodeNewGeometry")
            shade = N.new("ShaderNodeHueSaturation")
            to = N.new("ShaderNodeMapRange")
            to.inputs["To Min"].default_value, to.inputs["To Max"].default_value = 0.55, 1.45
            L.new(info.outputs["Random Per Island"], to.inputs["Value"])
            L.new(to.outputs[0], shade.inputs["Value"])
            L.new(mix.outputs[0], shade.inputs["Color"])
            out = shade
            b.inputs["Transmission Weight"].default_value = 0
            b.inputs["Subsurface Weight"].default_value = 0
        L.new(out.outputs[0], b.inputs["Base Color"])
        bump.inputs["Strength"].default_value = {"rock": 1.0, "thatch": 0.9, "plaster": 0.25}.get(kind, 0.4)
        bump.inputs["Distance"].default_value = {"rock": 0.05}.get(kind, 0.012)
        L.new(noise.outputs["Fac"], bump.inputs["Height"])
    if kind != "leaf":
        L.new(bump.outputs[0], b.inputs["Normal"])
    if glow:
        b.inputs["Emission Color"].default_value = a
        b.inputs["Emission Strength"].default_value = glow
    MATS[key] = m
    return m


def stone(c="a39b8b", o="7d766a", s=1.0): return mat("stone", c, o, s)
def wood(c="7a5a3c", o="5b412a", s=1.0): return mat("wood", c, o, s)
def tiles(c="a4553a", o="7c3a28", s=1.0): return mat("tiles", c, o, s, 0.75)
def plaster(c="d9cbb0", o="b8a688"): return mat("plaster", c, o)
def dark(): return mat("plain", "1c1814", "120f0c")
def glass(): return mat("plain", "3b4a55", "26323b", 1, 0.15)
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
    return ball(at, size, mat("rock", c, o), 4, 0.45, seed)


def opening(at, size, face, material, frame=None):
    """A door or window on a wall that looks to -y ("y") or to +x ("x")."""
    w, h = size
    d = 0.008
    f = frame or wood("5a4330", "3d2c1e")
    s = (w, d, h) if face == "y" else (d, w, h)
    S = (w + .022, d * .7, h + .02) if face == "y" else (d * .7, w + .022, h + .02)
    box((at[0], at[1], at[2] - .01), S, f)
    box(at, s, material)


def timbers(at, size, turn=0.0, posts=3, c="57402c"):
    """Beams on the outside of a plastered wall."""
    x, y, z = size[0] / 2 + .003, size[1] / 2 + .003, size[2]
    m = wood(c, "3f2d1e")
    def line(a, b): beam(*turned([a, b], at, turn), 0.016, m)
    for k in range(posts + 1):
        u = -x + 2 * x * k / posts
        line((u, -y, 0), (u, -y, z))
    for v in (-y, 0, y):
        line((x, v, 0), (x, v, z))
    for h in (0.01, z * .55, z - .008):
        line((-x, -y, h), (x, -y, h)); line((x, -y, h), (x, y, h))
    line((-x, -y, 0), (-x + 2 * x / posts, -y, z * .55)); line((x, -y, 0), (x - 2 * x / posts, -y, z * .55))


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


def yard(size=.86, c="8f7a58", o="6d6a3e", seed=1):
    """Trodden ground that fades into the grass."""
    m = mat("plain", c, o)
    key = "yard%s%s" % (c, seed)
    if key not in MATS:
        m = m.copy(); MATS[key] = m
        t = m.node_tree; N, L = t.nodes, t.links
        b = N["Principled BSDF"]
        w = N.new("ShaderNodeTexCoord"); n = N.new("ShaderNodeTexNoise"); n.inputs["Scale"].default_value = 7; n.inputs["Detail"].default_value = 5
        g = N.new("ShaderNodeVectorMath"); g.operation = "LENGTH"
        L.new(w.outputs["Object"], g.inputs[0]); L.new(w.outputs["Object"], n.inputs["Vector"])
        a = N.new("ShaderNodeMath"); a.operation = "MULTIPLY_ADD"; a.inputs[1].default_value = -1 / (size / 2); a.inputs[2].default_value = 1.05
        L.new(g.outputs["Value"], a.inputs[0])
        s = N.new("ShaderNodeMath"); s.operation = "MULTIPLY_ADD"; s.inputs[1].default_value = 1.6; s.inputs[2].default_value = -.8
        L.new(n.outputs["Fac"], s.inputs[0])
        p = N.new("ShaderNodeMath"); p.operation = "ADD"; L.new(a.outputs[0], p.inputs[0]); L.new(s.outputs[0], p.inputs[1])
        r = N.new("ShaderNodeMapRange"); r.inputs["From Min"].default_value = .05; r.inputs["From Max"].default_value = .5
        L.new(p.outputs[0], r.inputs["Value"]); L.new(r.outputs[0], b.inputs["Alpha"])
    h = .75
    mesh([[(-h, -h, .002), (h, -h, .002), (h, h, .002), (-h, h, .002)]], MATS[key])


# --- Leaves -------------------------------------------------------------------

def leaves(blobs, count, size, c, o, seed, flat=0.0, scale=1.0):
    """Leaves on the outside of clumps, facing outwards more or less."""
    rnd = random.Random(seed)
    area = [b[1].x * b[1].z for b in blobs]
    faces = []
    for middle, radius in rnd.choices(blobs, area, k=count):
        d = Vector((rnd.gauss(0, 1), rnd.gauss(0, 1), rnd.gauss(0, 1))).normalized()
        if d.z < -.5: d.z *= -.5
        at = middle + Vector((d.x * radius.x, d.y * radius.y, d.z * radius.z)) * (rnd.random() ** .35)
        n = (d + Vector((rnd.gauss(0, .45), rnd.gauss(0, .45), rnd.gauss(.25, .45)))).normalized()
        u = n.cross(Vector((rnd.gauss(0, 1), rnd.gauss(0, 1), rnd.gauss(0, 1)))).normalized()
        v = n.cross(u)
        s = size * rnd.uniform(.6, 1.3)
        faces.append([at - u * s, at - v * s * .6, at + u * s, at + v * s * .6])
    return mesh(faces, mat("leaf", c, o, scale))


def broadleaf(seed, c, o, wide=1.0, tall=1.0):
    rnd = random.Random(seed)
    bark = mat("plain", "5d4a38", "3b2e22")
    round_((0, 0, 0), .032, .2, bark, .02, 10)
    blobs = []
    for k in range(16):  # widest a third of the way up
        up = k / 15
        a = k * 2.4 + rnd.random()
        r = (.17 * (1 - up) ** .6 + .01) * wide * rnd.uniform(.75, 1.15)
        z = (.17 + .33 * up) * tall
        s = rnd.uniform(.07, .1) * (1.1 - .25 * up)
        p = Vector((math.cos(a) * r, math.sin(a) * r, z))
        beam((0, 0, .12), p, .012, bark)
        blobs.append((p, Vector((s * wide, s * wide, s * .85))))
    leaves(blobs, 7500, .0125, c, o, seed)


def conifer(seed, c="3d5a33", o="253d24", tall=1.0):
    rnd = random.Random(seed)
    round_((0, 0, 0), .028, .75 * tall, mat("plain", "57412f", "38291d"), .004, 8)
    faces = []
    layers = 17
    for k in range(layers):
        f = k / (layers - 1)
        z = (.12 + .66 * f) * tall
        reach = (.2 * (1 - f) ** .85 + .014) * rnd.uniform(.85, 1.1)
        n = int(17 * (1 - f) + 6)
        for j in range(n):
            a = j * math.tau / n + rnd.uniform(-.25, .25)
            out, side = Vector((math.cos(a), math.sin(a), 0)), Vector((-math.sin(a), math.cos(a), 0))
            long = reach * rnd.uniform(.75, 1.1)
            for step in range(9):
                t = (step + .5) / 9
                at = out * long * t + Vector((0, 0, z - .11 * long / .2 * t * t * .8))
                for e in (-1, 1):
                    w = .036 * (1.15 - t) + .008
                    tip = at + side * e * w * rnd.uniform(.8, 1.2) + out * w * .8 + Vector((0, 0, -.012 + rnd.uniform(-.006, .006)))
                    faces.append([at - out * .008, at + out * .010, tip])
    mesh(faces, mat("leaf", c, o))


TREE = dict(size=(1.4, 1.15), low=.72, samples=64)
@model(**TREE)
def oak_1(): broadleaf(1, "5f7a34", "3d5723")
@model(**TREE)
def oak_2(): broadleaf(2, "6b8339", "465f27", 1.12, .92)
@model(**TREE)
def oak_3(): broadleaf(3, "557238", "365022", .9, 1.12)
@model(**TREE)
def oak_4(): broadleaf(14, "768a3e", "4f652a", 1.0, 1.0)
@model(**TREE)
def pine_1(): conifer(1)
@model(**TREE)
def pine_2(): conifer(2, "46623a", "2b4428", .88)
@model(**TREE)
def pine_3(): conifer(3, "385430", "223822", 1.08)


# --- Houses -------------------------------------------------------------------

HOUSE = dict(size=(.75, .62), low=.6, samples=64)
def cottage(roof, wall, along, seed, annex=False):
    turn = 0 if along == "x" else math.pi / 2
    w, d, h = .2, .135, .085
    size = (w, d) if along == "x" else (d, w)
    box((0, 0, 0), (size[0] + .012, size[1] + .012, .018), stone("8a8375", "68624f", .6))
    box((0, 0, .015), (*size, h), wall)
    timbers((0, 0, .015), (*size, h), 0, 3 if along == "x" else 2)
    gable((0, 0, .015 + h), (w, d), .088, roof, wall, turn, .022)
    fx, fy = size[0] / 2, -size[1] / 2
    door = wood("5b3f28", "432d1c")
    if along == "x":
        opening((-.03, fy, .017), (.032, .058), "y", door); opening((.05, fy, .045), (.03, .026), "y", glass())
        opening((fx, 0, .045), (.03, .026), "x", glass())
    else:
        opening((fx, .03, .017), (.032, .058), "x", door); opening((fx, -.05, .045), (.03, .026), "x", glass())
        opening((0, fy, .05), (.028, .026), "y", glass())
    c = (-.05, .025) if along == "x" else (-.025, .05)
    smoke_stack((*c, .13), .026, .065, stone("8d8577", "6a6458", .5))
    if annex:
        box((-.0, .0, 0), (.001, .001, .001), wall)
        p = (-.13, -.0) if along == "x" else (0, .13)
        box((*p, 0), (.08, .1, .05), wood("866546", "654930")); hip((*p, .05), (.08, .1), .035, mat("thatch", "a58d58", "76623a"), 0, .012)
    rnd = random.Random(seed)
    bush((size[0] / 2 + .025, -size[1] / 2 + .02, 0), .022, seed)
    if seed % 2: barrel((-size[0] / 2 + .02, -size[1] / 2 - .025, 0), .012)

@model(**HOUSE)
def house_1(): cottage(tiles("a85a3e", "84402b", .75), plaster(), "x", 1)
@model(**HOUSE)
def house_2(): cottage(tiles("98503a", "743726", .75), plaster("d2c09c", "ab9672"), "x", 2, True)
@model(**HOUSE)
def house_3(): cottage(tiles("b06a48", "8a4a30", .75), plaster("ddd2bd", "bdaf92"), "y", 3)
@model(**HOUSE)
def house_4(): cottage(mat("thatch", "a8905c", "6f5c37"), plaster("cbb894", "a5916c"), "x", 4)
@model(**HOUSE)
def house_5(): cottage(tiles("8f5240", "6b3a2c", .75), stone("a39a88", "7f7767", .7), "y", 5, True)


# --- Buildings ----------------------------------------------------------------

@model()
def town_hall():
    yard(.95, "9a8f7c", "7d735f", 9)
    s, p = stone(), plaster("ddd3bd", "bcae90")
    blue = tiles("4d6480", "36485f")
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


@model()
def temple():
    yard(1.0, "b3aa98", "8d8471", 3)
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
    gable((0, 0, .392), (.74, .56), .17, tiles("6f5a7d", "514060"), w, 0, .03)
    opening((.25, 0, .077), (.1, .2), "x", gold()); opening((0, -.15, .077), (.1, .2), "y", dark())
    ball((.4, 0, .6), .035, gold()); beam((.4, 0, .5), (.4, 0, .6), .012, gold())
    for x, y in ((.36, -.36), (-.38, -.36)):
        round_((x, y, 0), .03, .06, w, .024, 12); round_((x, y, .06), .022, .025, mat("plain", "ffb347", "ff7a1a", 1, .5, 1.6), .004, 8)


@model()
def school():
    yard(.95, "8f7f60", "6d6a3e", 5)
    p, r = plaster("d8cdb6", "b5a78b"), tiles("4d6f6c", "365250")
    box((0, .04, 0), (.7, .4, .04), stone()); box((0, .04, .04), (.66, .36, .19), p); timbers((0, .04, .04), (.66, .36, .19), 0, 6, "4d3a2a")
    hip((0, .04, .23), (.66, .36), .19, r, 0, .045, .34)
    box((-.0, .04, .36), (.11, .11, .14), plaster()); hip((0, .04, .5), (.11, .11), .12, r, 0, .02); ball((0, .04, .63), .013, gold())
    opening((0, -.015, .4), (.04, .06), "y", dark()); opening((.055, .04, .4), (.04, .06), "x", dark())
    for x in (-.26, -.15, .15, .26): opening((x, -.14, .1), (.055, .07), "y", glass())
    for y in (-.06, .12): opening((.33, y, .1), (.055, .07), "x", glass())
    opening((0, -.14, .042), (.07, .12), "y", wood("6a4526", "4c3019"))
    fence([(-.42, -.3), (-.08, -.3)]); fence([(.08, -.3), (.42, -.3), (.42, .1)])
    bush((-.32, -.2, 0), .04, 7); bush((.27, -.21, 0), .036, 8)


@model()
def barracks():
    yard(1.05, "a08a62", "7c6a48", 6)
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


@model((2.0, 1.9), .55)
def walls():
    yard(1.05, "8d836f", "6d6a3e", 8)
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


@model()
def sawmill():
    yard(1.0, "a08357", "7a6841", 10)
    w = wood("8a6846", "684c31"); r = wood("6b5a48", "4c3f32", 1.4)
    box((-.12, .12, 0), (.46, .34, .2), w); gable((-.12, .12, .2), (.46, .34), .17, r, w)
    opening((-.1, -.05, 0), (.13, .15), "y", dark()); opening((.11, .12, .08), (.06, .06), "x", dark())
    for x, y in ((.16, -.04), (.42, -.04), (.42, .28), (.16, .28)): beam((x, y, 0), (x, y, .17), .02, wood())
    mesh([[(.1, -.08, .23), (.46, -.08, .165), (.46, .32, .165), (.1, .32, .23)]], r)
    bpy.ops.mesh.primitive_cylinder_add(radius=.075, depth=.006, vertices=40, location=(.29, .1, .1), rotation=(math.pi / 2, 0, 0)); bpy.context.object.data.materials.append(mat("plain", "b8bcc0", "8d9196", 1, .3, 0, .9))
    box((.29, .1, 0), (.24, .1, .07), wood("9b7a52", "7a5c3a"))
    logs((-.18, -.27, 0), 4, .34, .028); logs((.28, -.26, 0), 3, .24, .028)
    for k in range(6): box((-.42, .1, k * .013), (.08, .3, .011), wood("c39b64", "a37c48"), .02 * (k % 3 - 1))


@model()
def granary():
    yard(.95, "a08c62", "7a6f45", 11)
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


@model()
def market():
    yard(1.1, "a89a82", "7f7359", 12)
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


@model()
def smithy():
    yard(1.0, "7d7060", "5c5a3e", 13)
    forge(tiles("55565c", "3b3c41"), stone("8c857a", "69635a"), 1)
    smoke_stack((-.16, .17, .2), .085, .36, stone("7d766a", "5b564c"))
    round_((-.1, -.29, 0), .034, .06, wood("6e5038"), None, 14); box((-.1, -.29, .06), (.075, .032, .03), iron())
    barrel((.12, -.24, 0), .032); logs((.33, -.16, 0), 3, .18, .02, "y")
    for k in range(3): beam((.2 + k * .025, -.16, 0), (.2 + k * .025, -.13, .14), .008, iron())


@model()
def smelter():
    yard(1.0, "76695a", "5a5340", 14)
    b = mat("brick", "8f5a45", "6b3e2e", 1.2)
    round_((-.14, .1, 0), .24, .3, b, .15, 28); round_((-.14, .1, .3), .15, .3, b, .085, 28); round_((-.14, .1, .6), .1, .035, stone(), None, 24)
    opening((-.14, -.12, .02), (.12, .13), "y", mat("plain", "ff6a18", "c03a06", .8, .6, .8), stone("6a655d", "4b4741", .5))
    box((.24, .14, 0), (.32, .3, .17), stone("8a8174", "67604f")); gable((.24, .14, .17), (.32, .3), .13, tiles("55504c", "3b3734"), stone())
    opening((.4, .14, 0), (.09, .12), "x", dark())
    for k in range(9): boulder((.14 + (k % 4) * .055, -.25 - (k % 3) * .035, .02), .035, k, "4c4540", "2a2623")
    for k in range(7): boulder((-.36 + (k % 3) * .05, -.22 - (k % 2) * .05, .02), .036, k + 20, "a06a45", "6e452c")


@model()
def kiln():
    yard(1.0, "93775a", "6d6a3e", 15)
    b = mat("brick", "a5654a", "7d4632", 1.2)
    for k in range(9):
        a, c = k / 9 * math.pi / 2, (k + 1) / 9 * math.pi / 2
        round_((-.1, .06, .12 + math.sin(a) * .24), .26 * math.cos(a), .24 * (math.sin(c) - math.sin(a)), b, .26 * math.cos(c), 30, True, k == 8)
    round_((-.1, .06, 0), .27, .125, b, .26, 30); round_((-.1, .06, .34), .055, .2, b, .045, 18)
    opening((-.1, -.2, .0), (.12, .13), "y", mat("plain", "ff6214", "b83606", .8, .6, .75), stone("6a655d", "4b4741", .5))
    logs((.3, .14, 0), 4, .22, .024, "y")
    for k in range(4): box((.27, -.2, k * .028), (.17, .1, .026), mat("brick", "b06a4c", "8a4c36"), .05 * (k % 2))
    for k, p in enumerate(((.06, -.31), (.12, -.33), (.1, -.27), (-.32, -.24))): round_((*p, 0), .018, .03, mat("plain", "b8744f", "8d5436"), .028, 14); round_((*p, .03), .028, .025, mat("plain", "b8744f", "8d5436"), .014, 14)


@model()
def vineyard():
    yard(1.1, "7f6344", "6a5a38", 16)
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


@model()
def quarry():
    yard(1.2, "9c968a", "79746a", 17)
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


@model()
def mine():
    yard(1.1, "847a6c", "66604f", 18)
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


@model()
def shrine():
    s = mat("rock", "aaa79e", "6f6d66")
    yard(1.05, "8d8a72", "68703e", 19)
    for k in range(8):
        a = k * math.tau / 8 + .2; h = .2 + .05 * ((k * 7) % 3)
        o = ball((math.cos(a) * .36, math.sin(a) * .36, h * .42), (.05, .038, h * .62), s, 4, .3, k + 60, (.05 * (k % 3 - 1), .06, a))
    for k in range(2): round_((0, 0, k * .035), .16 - k * .04, .036, stone(), None, 24)
    ball((0, 0, .32), (.055, .045, .3), s, 4, .22, 77)
    ball((.0, -.044, .4), .022, mat("plain", "ffe08a", "ffc04a", 1, .5, 1.6), 3)
    for k in range(5): a = k * 1.3; bush((math.cos(a) * .26, math.sin(a) * .26, 0), .024, k, "6d8038", "48602a")


# --- Animals ------------------------------------------------------------------

BEAST = dict(size=(.62, .5), low=.62, samples=64)
def beast(body, belly, legs, tall, long, neck, head, tail, antlers=False, thick=1.0, ears=.03):
    """Looks to the right of the picture, which is where x and y grow together."""
    parts, d = [], Vector((1, 1, 0)).normalized()
    side = Vector((-d.y, d.x, 0))
    f = mat("fur", body, belly)
    def at(a, z, s=0.0): return d * a + side * s + Vector((0, 0, z))
    def limb(a, b, r, q, m=f):
        n = 7
        for k in range(n + 1):
            t = k / n; ball(a.lerp(b, t), r + (q - r) * t, m, 2)
    r = .034 * thick
    ang = (0, 0, math.pi / 4)
    ball(at(-long * .28, tall), (r * 1.55, r * 1.05, r * 1.2), f, 3, 0, 0, ang); ball(at(0, tall), (r * 1.9, r * .98, r * 1.1), f, 3, 0, 0, ang); ball(at(long * .28, tall + .003), (r * 1.4, r * 1.02, r * 1.3), f, 3, 0, 0, ang)
    lm = mat("fur", legs, belly)
    for a, s, sw in ((-long * .4, .017, -.012), (-long * .36, -.017, .016), (long * .36, .017, .012), (long * .4, -.017, -.01)):
        k = at(a + sw * .5, tall * .5, s); limb(at(a, tall - .008, s), k, r * .5, .0085, f); limb(k, at(a + sw, 0.004, s), .0085, .0065, lm)
    n0, n1 = at(long * .42, tall + .012), at(*neck); limb(n0, n1, r * .8, r * .45)
    h = at(*head); limb(n1, h, r * .52, r * .24)
    for s in (-1, 1): ball(n1 + side * s * .016 + Vector((0, 0, .018)), (.006, .006, ears * .5), f, 2)
    limb(at(-long * .5, tall + .012), at(-long * .5 - tail[0], tall + tail[1]), .011, .006, f)
    if antlers:
        m = mat("plain", "9c8259", "6f5a3a")
        for s in (-1, 1):
            b = n1 + Vector((0, 0, .015)); p = [b, b + side * s * .03 + d * -.012 + Vector((0, 0, .035)), b + side * s * .045 + d * .002 + Vector((0, 0, .075))]
            beam(p[0], p[1], .006, m); beam(p[1], p[2], .005, m); beam(p[1], p[1] + d * .03 + Vector((0, 0, .024)), .005, m); beam(p[2] * .4 + p[1] * .6, p[2] * .4 + p[1] * .6 + d * .026 + Vector((0, 0, .02)), .0045, m)

@model(**BEAST)
def deer(): beast("a5774b", "7a5433", "6e4e34", .115, .15, (.095, .19), (.135, .183), (.012, -.012), True)
@model(**BEAST)
def deer_graze(): beast("a5774b", "7a5433", "6e4e34", .115, .15, (.12, .06), (.145, .022), (.012, -.012))
@model(**BEAST)
def wolf(): beast("5c5752", "38342f", "4a443e", .082, .14, (.095, .108), (.137, .098), (.05, -.04), False, .95, .026)


# --- Pictures -----------------------------------------------------------------

def clear():
    bpy.ops.wm.read_factory_settings(use_empty=True)
    MATS.clear()


def light():
    s = bpy.context.scene
    w = bpy.data.worlds.new("w"); s.world = w; w.use_nodes = True
    w.node_tree.nodes["Background"].inputs[0].default_value = (.62, .76, 1, 1); w.node_tree.nodes["Background"].inputs[1].default_value = .95
    sun = bpy.data.lights.new("sun", "SUN"); sun.energy = 4.6; sun.angle = math.radians(1.6); sun.color = (1, .92, .78)
    o = bpy.data.objects.new("sun", sun); bpy.context.collection.objects.link(o)
    o.rotation_euler = Vector((.36, .62, -1.0)).to_track_quat("-Z", "Y").to_euler()


def render(name, out):
    make, size, low, samples = MODELS[name]
    clear(); light(); make()
    s = bpy.context.scene
    bpy.ops.mesh.primitive_plane_add(size=8); bpy.context.object.is_shadow_catcher = True
    cam = bpy.data.cameras.new("c"); cam.type = "ORTHO"
    o = bpy.data.objects.new("c", cam); bpy.context.collection.objects.link(o); s.camera = o
    way = Vector((math.cos(math.radians(30)) / math.sqrt(2), -math.cos(math.radians(30)) / math.sqrt(2), .5))
    W, H = round(size[0] * PIXELS / 2) * 2, round(size[1] * PIXELS / 2) * 2
    cam.ortho_scale = max(W, H) / PIXELS
    o.rotation_euler = way.to_track_quat("Z", "Y").to_euler()
    up = o.rotation_euler.to_matrix() @ Vector((0, 1, 0))
    across = o.rotation_euler.to_matrix() @ Vector((1, 0, 0))
    o.location = way * 10 + up * (low - .5) * H / PIXELS + across * ASIDE * W / PIXELS
    cam.clip_end = 40
    s.render.engine = "CYCLES"; s.cycles.samples = samples; s.cycles.use_denoising = True; s.cycles.max_bounces = 4
    s.render.film_transparent = True; s.render.resolution_x, s.render.resolution_y = W, H; s.render.resolution_percentage = 100
    s.view_settings.view_transform = "AgX"; s.view_settings.look = "AgX - Medium High Contrast"; s.view_settings.exposure = .25
    s.render.image_settings.file_format = "PNG"; s.render.image_settings.color_mode = "RGBA"
    s.render.filepath = os.path.join(out, name + ".png")
    bpy.ops.render.render(write_still=True)
    im = Image.open(s.render.filepath).convert("RGBA")
    im.putalpha(im.getchannel("A").point(lambda a: max(0, a - 12) * 255 // 243))  # so that it can be cut close
    cut = im.getchannel("A").getbbox()
    im.crop(cut).save(s.render.filepath)
    return [round(W * (.5 - ASIDE) - cut[0], 1), round(H * low - cut[1], 1)]


if __name__ == "__main__":
    out = os.path.abspath(sys.argv[1]); os.makedirs(out, exist_ok=True)
    book = os.path.join(out, "sprites.json")
    feet = {}
    for name in sys.argv[2:] or MODELS:
        feet[name] = render(name, out)
    old = json.load(open(book)) if os.path.exists(book) else {}
    json.dump({**old, **feet}, open(book, "w"), indent="\t", sort_keys=True)
