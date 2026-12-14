# Aristotle, v3: three heads tall, a toga, a big sculpted beard, and a real skeleton.
#
# Run it inside Blender (exec(open(path).read())): it rebuilds the "Aristotle" collection, saves
# aristotle.blend next to this file and exports ../assets/mascot/aristotle.glb. Z is up, the
# character faces -Y; "_L" is the character's left (+X), "_R" his right (-X), which is the arm that
# holds the book.
#
# One armature ("Rig"): deform bones (what the glb carries) and control bones (IK, eye target,
# book switches), which only live in the .blend. Every mesh is skinned to it, and the weights are
# made here, so nothing is painted by hand: rigid parts are 100% one bone, limbs are capsules with
# ball joints, the toga and the beard blend along their height.
#
# Controls, in pose mode (rotation mode is XYZ and the local X of each bone is the world X, so a
# bend is always a rotation of X):
#   head, neck, spine, chest, hips      eyes_ctl: where both eyes look
#   lid_L / lid_R: scale Y to blink                    brow_L / brow_R: move Z, rotate Y
#   upper_arm_* (Z: raise to the side, negative on _L, positive on _R), forearm_* (X: bend, negative),
#   hand_*, clavicle_* (shrug)
#   ik_foot_* + knee_pole_*: legs by IK (move them); thigh_* / shin_* work too if you unplug the IK
#   book_ctl: custom properties "open" (cover) and "page" (a leaf), 0 to 1, driving the book
import bpy, bmesh, math, random, os
from mathutils import Matrix, Vector, Euler

HERE = os.path.dirname(os.path.abspath(__file__)) if "__file__" in globals() else "/home/paul/dev/go/digital-aristotle/web/model"
BLEND = os.path.join(HERE, "aristotle.blend")
OUT = os.path.normpath(os.path.join(HERE, "../assets/mascot/aristotle.glb"))
rng = random.Random(7)

# ---- clean ------------------------------------------------------------------
if bpy.context.object and bpy.context.object.mode != "OBJECT":
    bpy.ops.object.mode_set(mode="OBJECT")
old = bpy.data.collections.get("Aristotle")
if old:
    for o in list(old.objects):
        bpy.data.objects.remove(o, do_unlink=True)
    bpy.data.collections.remove(old)
for a in list(bpy.data.actions):
    if a.name.startswith(("idle", "despair", "eureka", "proud", "think", "applause", "no_", "yes", "shock", "panic", "cheer", "facepalm", "dizzy", "laugh", "anger", "shy", "listen", "lecture", "shrug", "sleep", "read", "book_hide", "book_show")):
        bpy.data.actions.remove(a)
for coll in (bpy.data.meshes, bpy.data.armatures, bpy.data.materials, bpy.data.actions):
    for m in list(coll):
        if m.users == 0:
            coll.remove(m)
col = bpy.data.collections.new("Aristotle")
bpy.context.scene.collection.children.link(col)

# ---- materials ----------------------------------------------------------------
def lin(c):
    return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4

def hexcol(h):
    h = h.lstrip("#")
    return tuple(lin(int(h[i:i + 2], 16) / 255) for i in (0, 2, 4)) + (1.0,)

COLORS = {
    "skin": "#f4c9a8", "nose": "#f0a58e", "hair": "#efece6", "beard": "#f6f3ee", "brow": "#d9d4ca",
    "toga": "#f2e6cc", "toga2": "#e6d3a8", "trim": "#c9674b", "sandal": "#8a5a38", "book": "#d0583f", "page": "#f6ecd2",
    "eye": "#2f2420", "cheek": "#f08f86", "lip": "#d9786a",
}
MATS = {}
for name, h in COLORS.items():
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    b = next(n for n in m.node_tree.nodes if n.type == "BSDF_PRINCIPLED")
    b.inputs["Base Color"].default_value = hexcol(h)
    m.diffuse_color = hexcol(h)
    MATS[name] = m

# ---- the skeleton --------------------------------------------------------------------
# name: (parent, head, tail, deform). Positions are in the world, at rest.
BW, BH = 0.40, 0.30                      # the book: width (Y) and height (Z)
BC_ = Vector((-0.64, -0.02, 0.96))       # its centre, hanging from the right hand
HINGE = BC_ + Vector((0, 0, BH / 2))
SKULL = Vector((0, 0, 2.45))

B = {}
def bone(name, parent, head, tail, deform=True):
    B[name] = (parent, Vector(head), Vector(tail), deform)

bone("root", None, (0, 0, 0), (0, 0, 0.15), False)
bone("hips", "root", (0, 0, 0.78), (0, 0, 0.98))
bone("spine", "hips", (0, 0, 0.98), (0, 0, 1.42))
bone("chest", "spine", (0, 0, 1.42), (0, 0, 1.88))
bone("neck", "chest", (0, 0, 1.88), (0, 0, 2.0))
bone("head", "neck", (0, 0, 2.0), (0, 0, 2.95))
for s, k in ((1, "L"), (-1, "R")):
    # the eye turns about the centre of the skull, so that it stays on its surface
    d = (Vector((s * 0.24, -0.475, 2.48)) - SKULL).normalized()
    bone(f"eye_{k}", "head", SKULL, SKULL + d * 0.4)
    bone(f"lid_{k}", f"eye_{k}", (s * 0.24, -0.475, 2.48), (s * 0.24, -0.475, 2.58))
    bone(f"brow_{k}", "head", (s * 0.24, -0.46, 2.62), (s * 0.24, -0.46, 2.7))
    # arms: they hang a little away from the body and bend forward at the elbow
    sh = Vector((s * 0.5, 0, 1.75))
    el = sh + Vector((s * 0.07, -0.01, -0.22))
    wr = sh + Vector((s * 0.13, -0.03, -0.45))
    bone(f"clavicle_{k}", "chest", (s * 0.12, 0, 1.82), (s * 0.44, 0, 1.78))
    bone(f"upper_arm_{k}", f"clavicle_{k}", sh, el)
    bone(f"forearm_{k}", f"upper_arm_{k}", el, wr)
    bone(f"hand_{k}", f"forearm_{k}", wr, wr + Vector((s * 0.02, 0, -0.17)))
    # legs: a slight bend forward at the knee so that the IK knows which way it folds
    hip, kn, an = Vector((s * 0.2, 0, 0.8)), Vector((s * 0.2, -0.04, 0.42)), Vector((s * 0.2, 0.02, 0.15))
    bone(f"thigh_{k}", "hips", hip, kn)
    bone(f"shin_{k}", f"thigh_{k}", kn, an)
    bone(f"foot_{k}", f"shin_{k}", an, (s * 0.2, -0.28, 0.06))
    bone(f"ik_foot_{k}", "root", an, (s * 0.2, -0.28, 0.06), False)
    bone(f"knee_pole_{k}", "root", (s * 0.2, -0.9, 0.5), (s * 0.2, -0.9, 0.6), False)
bone("eyes_ctl", "head", (0, -1.8, 2.45), (0, -1.8, 2.57), False)   # on the head: the eyes turn with it, and only drift from there
for s, k in ((1, "L"), (-1, "R")):
    d = (Vector((s * 0.24, -0.475, 2.48)) - SKULL).normalized()
    bone(f"eye_tgt_{k}", "eyes_ctl", SKULL + d * 1.8, SKULL + d * 1.8 + Vector((0, 0, 0.1)), False)
# the book hangs from the right hand by its spine; the front cover and one leaf turn on the spine
bone("book", "hand_R", BC_, BC_ + Vector((0, 0, -0.15)))
bone("cover", "book", HINGE, HINGE + Vector((0, 0.2, 0)))
bone("page", "book", HINGE, HINGE + Vector((0, 0.2, 0)))
bone("book_ctl", "root", (-1.0, -0.3, 1.1), (-1.0, -0.3, 1.25), False)

# creation order: parents first
ORDER = []
def place(n):
    if n in ORDER:
        return
    if B[n][0]:
        place(B[n][0])
    ORDER.append(n)
for n in B:
    place(n)

arm = bpy.data.armatures.new("Rig")
rig = bpy.data.objects.new("Rig", arm)
col.objects.link(rig)
rig.show_in_front = True
arm.display_type = "OCTAHEDRAL"
bpy.context.view_layer.objects.active = rig
rig.select_set(True)
bpy.ops.object.mode_set(mode="EDIT")
for n in ORDER:
    parent, head, tail, deform = B[n]
    eb = arm.edit_bones.new(n)
    eb.head, eb.tail = head, tail
    eb.use_deform = deform
    if parent:
        eb.parent = arm.edit_bones[parent]
    # local X is the world X, so that a bend is a rotation of X on every bone
    y = (tail - head).normalized()
    x = Vector((1, 0, 0))
    z = x.cross(y)
    if z.length < 0.5:
        z = Vector((0, 0, 1))
    eb.align_roll(z.normalized())
bpy.ops.object.mode_set(mode="OBJECT")

# ---- mesh builders -----------------------------------------------------------------
def smooth(a, b, x):
    t = min(1.0, max(0.0, (x - a) / (b - a)))
    return t * t * (3 - 2 * t)

def ramp(z, stops):
    """stops: [(z, bone), ...] rising; between two stops the weight moves from one bone to the next."""
    if z <= stops[0][0]:
        return {stops[0][1]: 1.0}
    for (z0, b0), (z1, b1) in zip(stops, stops[1:]):
        if z0 <= z <= z1:
            if b0 == b1:
                return {b0: 1.0}
            t = (z - z0) / (z1 - z0)
            return {b0: 1 - t, b1: t}
    return {stops[-1][1]: 1.0}


class Part:
    """Geometry in world space, merged per material, skinned to one bone or by a weight function."""
    def __init__(self, group="body"):
        self.bm = {}
        self.group = group

    def _bm(self, mat):
        if mat not in self.bm:
            self.bm[mat] = bmesh.new()
        return self.bm[mat]

    def blob(self, mat, c, r, rot=(0, 0, 0), seg=(20, 12)):
        M = Matrix.Translation(Vector(c)) @ Euler(rot).to_matrix().to_4x4() @ Matrix.Diagonal((*r, 1.0))
        bmesh.ops.create_uvsphere(self._bm(mat), u_segments=seg[0], v_segments=seg[1], radius=1.0, matrix=M)

    def box(self, mat, c, s, rot=(0, 0, 0), bevel=0.02):
        bm = self._bm(mat)
        M = Matrix.Translation(Vector(c)) @ Euler(rot).to_matrix().to_4x4() @ Matrix.Diagonal((*s, 1.0))
        res = bmesh.ops.create_cube(bm, size=1.0, matrix=M)
        if bevel:
            edges = {e for v in res["verts"] for e in v.link_edges}
            bmesh.ops.bevel(bm, geom=list(edges), offset=bevel, segments=2, affect="EDGES")

    def lathe(self, mat, rings, sides=36, caps=True):
        """rings: list of (z, rx, ry) in world space, centred on x=y=0."""
        bm = self._bm(mat)
        rows = []
        for z, rx, ry in rings:
            rows.append([bm.verts.new(Vector((rx * math.cos(2 * math.pi * i / sides), ry * math.sin(2 * math.pi * i / sides), z)))
                         for i in range(sides)])
        for a, b in zip(rows, rows[1:]):
            for i in range(sides):
                j = (i + 1) % sides
                bm.faces.new((a[i], a[j], b[j], b[i]))
        for row, z in (((rows[0], rings[0][0]), (rows[-1], rings[-1][0])) if caps else ()):
            c = bm.verts.new(Vector((0, 0, z)))
            for i in range(sides):
                j = (i + 1) % sides
                bm.faces.new((row[j], row[i], c) if row is rows[0] else (row[i], row[j], c))
        bmesh.ops.recalc_face_normals(bm, faces=list(bm.faces))

    def limb(self, mat, p, q, r):
        """A capsule of even width between two world points."""
        p, q = Vector(p), Vector(q)
        d = q - p
        q4 = Vector((0, 0, 1)).rotation_difference(d.normalized()).to_matrix().to_4x4()
        M = Matrix.Translation((p + q) / 2) @ q4
        bmesh.ops.create_cone(self._bm(mat), cap_ends=True, segments=18, radius1=r, radius2=r * 0.92, depth=d.length, matrix=M)
        self.blob(mat, p, (r, r, r), seg=(18, 10))
        self.blob(mat, q, (r * 0.92,) * 3, seg=(18, 10))

    def finish(self, tag, weights, smooth_shade=True):
        """weights: a bone name, or a function (world position) -> {bone: weight}."""
        made = []
        for mat, bm in self.bm.items():
            me = bpy.data.meshes.new(f"{tag}-{mat}")
            bm.to_mesh(me)
            bm.free()
            if smooth_shade:
                me.shade_smooth()
            me.materials.append(MATS[mat])
            ob = bpy.data.objects.new(f"{tag}-{mat}", me)
            col.objects.link(ob)
            ob.parent = rig
            ob["group"] = self.group
            groups = {}
            for v in me.vertices:
                w = {weights: 1.0} if isinstance(weights, str) else weights(v.co)
                for b, x in w.items():
                    if x > 1e-4:
                        if b not in groups:
                            groups[b] = ob.vertex_groups.new(name=b)
                        groups[b].add([v.index], x, "REPLACE")
            md = ob.modifiers.new("Armature", "ARMATURE")
            md.object = rig
            made.append(ob)
        self.bm = {}
        return made

# ---- legs and sandals ----------------------------------------------------------------
for s, k in ((1, "L"), (-1, "R")):
    P = Part()
    P.limb("skin", B[f"thigh_{k}"][1], B[f"thigh_{k}"][2], 0.115)
    P.finish(f"thigh-{k}", f"thigh_{k}")
    P = Part()
    P.limb("skin", B[f"shin_{k}"][1], B[f"shin_{k}"][2], 0.1)
    P.finish(f"shin-{k}", f"shin_{k}")
    P = Part()
    P.blob("sandal", (s * 0.2, -0.07, 0.07), (0.15, 0.24, 0.075))
    P.finish(f"sandal-{k}", f"foot_{k}")

# ---- toga: a flared body, a hem, a cord, a drape over one shoulder -------------------------
def prof(z):
    pts = [(0.3, 0.58, 0.44), (0.45, 0.57, 0.45), (0.9, 0.47, 0.37), (1.45, 0.43, 0.33), (1.78, 0.42, 0.30),
           (1.95, 0.24, 0.21), (2.02, 0.16, 0.15)]
    for (z0, a0, b0), (z1, a1, b1) in zip(pts, pts[1:]):
        if z0 <= z <= z1:
            t = (z - z0) / (z1 - z0)
            return a0 + (a1 - a0) * t, b0 + (b1 - b0) * t
    return pts[-1][1:]

TOGA = [(0.3, "hips"), (0.85, "hips"), (1.15, "spine"), (1.35, "spine"), (1.55, "chest")]
def by_height(co):
    """The skirt follows the thighs a little (the nearer one more), so a raised knee does not poke through."""
    w = ramp(co.z, TOGA)
    leg = (1 - smooth(0.5, 1.0, co.z)) * 0.65
    if leg > 0:
        l = smooth(-0.35, 0.35, co.x)
        w = {b: x * (1 - leg) for b, x in w.items()}
        w["thigh_L"] = leg * l
        w["thigh_R"] = leg * (1 - l)
    return w

P = Part()
P.lathe("toga", [(z, *prof(z)) for z in (0.3, 0.45, 0.7, 0.9, 1.2, 1.45, 1.65, 1.78, 1.9, 1.98, 2.02)])
P.lathe("trim", [(z, prof(z)[0] * 1.02, prof(z)[1] * 1.02) for z in (0.3, 0.34, 0.38, 0.42)], caps=False)
P.lathe("trim", [(z, prof(z)[0] * 1.025, prof(z)[1] * 1.025) for z in (0.97, 1.0, 1.03)], caps=False)
P.blob("toga2", (-0.37, 0, 1.84), (0.17, 0.17, 0.12))
a, b = Vector((-0.3, 0, 1.9)), Vector((0.36, 0, 1.06))
for i in range(10):
    t = i / 9
    p = a + (b - a) * t
    rx, ry = prof(p.z)
    y = -ry * math.sqrt(max(0.0, 1 - (p.x / rx) ** 2)) - 0.015
    P.blob("toga2", (p.x, y, p.z), (0.15, 0.1, 0.15))
P.finish("toga", by_height)
P = Part()
P.blob("skin", (0, 0, 2.0), (0.15, 0.14, 0.13))
P.finish("neck", "neck")

# ---- arms (bare) and hands ---------------------------------------------------------------
for k in ("L", "R"):
    s = 1 if k == "L" else -1
    sh, el, wr = B[f"upper_arm_{k}"][1], B[f"forearm_{k}"][1], B[f"hand_{k}"][1]
    P = Part()
    P.blob("skin", sh, (0.12, 0.12, 0.12))
    P.limb("skin", sh, el, 0.105)
    P.finish(f"upper-arm-{k}", f"upper_arm_{k}")
    P = Part()
    P.limb("skin", el, wr, 0.1)
    P.finish(f"forearm-{k}", f"forearm_{k}")
    P = Part()
    P.blob("skin", wr + Vector((s * 0.02, 0, -0.07)), (0.14, 0.115, 0.15))
    P.finish(f"hand-{k}", f"hand_{k}")

# ---- the book: back cover, spine and pages stay; the front cover and one leaf turn --------------
P = Part()
P.box("book", BC_ + Vector((0.045, 0, 0)), (0.02, BW, BH), bevel=0.01)
P.box("book", BC_ + Vector((0, 0, BH / 2)), (0.11, BW, 0.03), bevel=0.012)
P.box("page", BC_ + Vector((0, 0, -0.005)), (0.07, BW - 0.03, BH - 0.03), bevel=0.006)
P.finish("book", "book", smooth_shade=False)
P = Part()
P.box("book", BC_ + Vector((-0.045, 0, 0)), (0.02, BW, BH), bevel=0.01)
P.finish("cover", "cover", smooth_shade=False)
P = Part()
P.box("page", BC_ + Vector((-0.03, 0, -0.005)), (0.012, BW - 0.04, BH - 0.04), bevel=0)
P.finish("page", "page", smooth_shade=False)

# ---- head -------------------------------------------------------------------------------------
HC = SKULL
SR = Vector((0.62, 0.52, 0.5))

def on_skull(c):
    return Vector(c) + HC

P = Part("head")
P.blob("skin", HC, SR, seg=(40, 24))
for s in (-1, 1):
    P.blob("skin", on_skull((s * 0.62, 0.0, -0.02)), (0.07, 0.06, 0.11))
P.blob("nose", on_skull((0, -0.5, -0.1)), (0.105, 0.1, 0.1))
for s in (-1, 1):
    P.blob("cheek", on_skull((s * 0.36, -0.42, -0.1)), (0.1, 0.02, 0.06), rot=(0, 0, s * 0.35))
P.finish("skull", "head")

# beard: one big mass with sculpted curls on the front and a moustache; it hides the mouth, which is not modelled.
BC = on_skull((0, -0.14, -0.3))
BR = Vector((0.54, 0.4, 0.34))
P = Part("head")
P.blob("beard", BC, BR, seg=(40, 24))
for ph in (-62, -31, 0, 31, 62):
    for ps in (-55, -26, 0):
        if ps == 0 and abs(ph) < 40:
            continue   # leave the mouth visible
        a_, e_ = math.radians(ph + rng.uniform(-4, 4)), math.radians(ps + rng.uniform(-4, 4))
        n = Vector((math.sin(a_) * math.cos(e_), -math.cos(a_) * math.cos(e_), math.sin(e_)))
        p = BC + Vector((n.x * BR.x, n.y * BR.y, n.z * BR.z)) * 1.0
        r = rng.uniform(0.2, 0.24)
        P.blob("beard", p, (r, r * 0.75, r * 0.9), rot=(0, rng.uniform(-0.5, 0.5), rng.uniform(0, 3)), seg=(16, 10))
P.blob("beard", BC + Vector((0, -0.12, -0.22)), (0.26, 0.17, 0.2), seg=(24, 14))
for s in (-1, 1):
    P.blob("beard", on_skull((s * 0.2, -0.54, -0.22)), (0.22, 0.075, 0.075), rot=(0, s * 0.4, 0), seg=(24, 12))
P.finish("beard", "head")

# hair: fluffy white curls around the back, the sides and the top, with a bare forehead
P = Part("head")
N = 240
for i in range(N):
    z = 1 - 2 * (i + 0.5) / N
    r_ = math.sqrt(1 - z * z)
    th = i * math.pi * (3 - math.sqrt(5))
    d = Vector((r_ * math.cos(th), r_ * math.sin(th), z))   # y>0 is the back of the head
    front = d.y < -0.05
    if d.z < -0.12:
        continue
    if front and abs(d.x) < 0.62 and d.z > -0.05:
        continue   # forehead stays bare
    if d.z < 0.1 and d.y < -0.3:
        continue
    p = on_skull((d.x * SR.x * 1.0, d.y * SR.y * 1.0, d.z * SR.z * 1.0))
    r = rng.uniform(0.075, 0.105)
    P.blob("hair", p, (r, r, r * 0.85), rot=(rng.uniform(0, 3), rng.uniform(0, 3), rng.uniform(0, 3)), seg=(14, 8))
for s in (-1, 1):
    for dz, dy, r in ((0.2, -0.08, 0.09), (0.02, 0.04, 0.085), (-0.12, 0.1, 0.075)):
        P.blob("hair", on_skull((s * 0.62, dy, dz)), (r, r, r))
P.finish("hair", "head")

# eyes: two small dark ovals on their own bones (blink = scale Y of the lid bone); thick brows above
for s, k in ((1, "L"), (-1, "R")):
    P = Part("head")
    P.blob("eye", on_skull((s * 0.24, -0.475, 0.03)), (0.05, 0.03, 0.072))
    P.finish(f"eye-{k}", f"lid_{k}")
    P = Part("head")
    P.blob("brow", on_skull((s * 0.24, -0.46, 0.17)), (0.15, 0.045, 0.055), rot=(0, s * 0.06, 0), seg=(16, 8))
    P.finish(f"brow-{k}", f"brow_{k}")

# ---- pose bones: modes, limits, IK, tracking, drivers -----------------------------------------
bpy.context.view_layer.objects.active = rig
bpy.ops.object.mode_set(mode="POSE")
pb = rig.pose.bones
for p in pb:
    p.rotation_mode = "XYZ"

def limit(name, x=None, y=None, z=None):
    c = pb[name].constraints.new("LIMIT_ROTATION")
    c.owner_space = "LOCAL"
    for ax, v in (("x", x), ("y", y), ("z", z)):
        if v is not None:
            setattr(c, f"use_limit_{ax}", True)
            setattr(c, f"min_{ax}", v[0])
            setattr(c, f"max_{ax}", v[1])

for k in ("L", "R"):
    limit(f"forearm_{k}", x=(-2.6, 0.05), y=(-1.4, 1.4), z=(0, 0))
    limit(f"shin_{k}", x=(-0.05, 2.5), y=(0, 0), z=(0, 0))
    limit(f"lid_{k}", x=(0, 0), y=(0, 0), z=(0, 0))
limit("neck", x=(-0.6, 1.0), y=(-0.8, 0.8), z=(-0.5, 0.5))
limit("head", x=(-0.8, 1.1), y=(-1.2, 1.2), z=(-0.6, 0.6))

for k in ("L", "R"):
    # eyes: damped track to their own target, which sits straight in front of them
    c = pb[f"eye_{k}"].constraints.new("DAMPED_TRACK")
    c.target, c.subtarget = rig, f"eye_tgt_{k}"
    # legs: two-bone IK on the shin, foot follows the control's orientation
    c = pb[f"shin_{k}"].constraints.new("IK")
    c.target, c.subtarget = rig, f"ik_foot_{k}"
    c.pole_target, c.pole_subtarget = rig, f"knee_pole_{k}"
    c.chain_count = 2
    c.pole_angle = math.radians(-90)
    c = pb[f"foot_{k}"].constraints.new("COPY_ROTATION")
    c.target, c.subtarget = rig, f"ik_foot_{k}"

# the pole angle that leaves the legs as they were built
bpy.context.view_layer.update()
rest = {n: (rig.matrix_world @ pb[n].head).copy() for n in ("shin_L", "shin_R", "foot_L", "foot_R")}
best = {}
for k in ("L", "R"):
    scores = []
    for deg in (-180, -90, 0, 90):
        pb[f"shin_{k}"].constraints["IK"].pole_angle = math.radians(deg)
        bpy.context.view_layer.update()
        err = (rig.matrix_world @ pb[f"shin_{k}"].head - rest[f"shin_{k}"]).length + (rig.matrix_world @ pb[f"foot_{k}"].head - rest[f"foot_{k}"]).length
        scores.append((err, deg))
    err, deg = min(scores)
    pb[f"shin_{k}"].constraints["IK"].pole_angle = math.radians(deg)
    best[k] = (deg, round(err, 5))
bpy.context.view_layer.update()
print("IK pole angle (deg, error):", best)

# the book: two switches on book_ctl drive the cover and one leaf
ctl = pb["book_ctl"]
for prop, bone_name, turns in (("open", "cover", 0.9 * math.pi), ("page", "page", 0.8 * math.pi)):
    ctl[prop] = 0.0
    ctl.id_properties_ui(prop).update(min=0.0, max=1.0, soft_min=0.0, soft_max=1.0, default=0.0)
    fc = pb[bone_name].driver_add("rotation_euler", 1)
    d = fc.driver
    d.type = "SCRIPTED"
    v = d.variables.new()
    v.name = "v"
    v.type = "SINGLE_PROP"
    v.targets[0].id = rig
    v.targets[0].data_path = f'pose.bones["book_ctl"]["{prop}"]'
    d.expression = f"v * {turns:.6f}"

# colours and layers for the animator
try:
    sets = {
        "Deform": [n for n in B if B[n][3]],
        "Controls": [n for n in B if not B[n][3]],
    }
    for label, names in sets.items():
        bc = arm.collections.new(label)
        for n in names:
            bc.assign(arm.bones[n])
    for n in B:
        if not B[n][3]:
            arm.bones[n].color.palette = "THEME04"
        elif n.startswith(("eye_", "lid_", "brow_")):
            arm.bones[n].color.palette = "THEME09"
    arm.collections["Deform"].is_visible = True
except Exception as e:
    print("bone colours skipped:", e)

bpy.ops.object.mode_set(mode="OBJECT")
for p in pb:
    p.location = (0, 0, 0)
    p.rotation_euler = (0, 0, 0)
    p.scale = (1, 1, 1)

# ---- idle: a breathing loop of 4 s at 30 fps, as an Action that is exported with the glb ---------
# Nothing in it, or in any reaction, is ever scaled. Blinks are not in it: the page adds them from time to time, on top of the clip.
sc = bpy.context.scene
sc.render.fps = 30
sc.frame_start, sc.frame_end = 1, 121
rig.animation_data_create()
idle = bpy.data.actions.new("idle")
idle.use_fake_user = True
rig.animation_data.action = idle

def loop(bone, prop, index, fn, rest=0.0):
    """Keys fn(t) for t in 0..1 (frames 1..121, every 15), so that the last frame is the first."""
    p = pb[bone]
    for f in range(1, 122, 15):
        t = (f - 1) / 120
        getattr(p, prop)[index] = rest + fn(t)
        p.keyframe_insert(data_path=prop, index=index, frame=f)

tau = 2 * math.pi
breath = lambda a: (lambda t: a * (1 - math.cos(tau * t)) / 2)     # 0 at the start, a at mid-loop
swing = lambda a, ph=0.0, n=1: (lambda t: a * math.sin(tau * n * t + ph))
IDLE = [   # (bone, property, index, function of t); a reaction's `_rest` keeps them and adds an offset
    ("chest", "rotation_euler", 0, breath(-0.025)),
    ("clavicle_L", "rotation_euler", 0, breath(0.03)),
    ("clavicle_R", "rotation_euler", 0, breath(0.03)),
    ("spine", "rotation_euler", 0, breath(-0.02)),
    ("chest", "rotation_euler", 1, swing(0.03, 0.5)),
    ("hips", "rotation_euler", 1, swing(-0.015, 0.5)),
    ("neck", "rotation_euler", 0, swing(0.01, 1.0)),
    ("head", "rotation_euler", 0, swing(0.03, 1.0)),
    ("head", "rotation_euler", 1, swing(0.07, 0.6)),
    ("head", "rotation_euler", 2, swing(0.02, 2.0)),
    ("upper_arm_L", "rotation_euler", 2, breath(-0.04)),
    ("upper_arm_R", "rotation_euler", 2, breath(0.04)),
    ("forearm_R", "rotation_euler", 0, breath(-0.05)),
    ("forearm_L", "rotation_euler", 0, breath(-0.03)),
    ("eyes_ctl", "location", 0, swing(0.03, 0.3)),
    ("eyes_ctl", "location", 2, swing(0.01, 1.0)),
]
for channel in IDLE:
    loop(*channel)
sc.frame_set(1)

# ---- reactions: each one is two actions, `<name>_in` (once) and `<name>_loop` (until the next message) ----
# The loop starts where the intro ends. Only the bones that matter are keyed; the page lays the
# reaction over the idle, and a blink (or half-closed lids) goes on top of it.
def reset_pose():
    for p in pb:
        p.location, p.rotation_euler, p.scale = (0, 0, 0), (0, 0, 0), (1, 1, 1)

def action(name):
    reset_pose()
    a = bpy.data.actions.new(name)
    a.use_fake_user = True
    rig.animation_data.action = a
    return a

def key(bone, prop, index, frames, base=0.0):
    """frames: {frame: value}; base is added (1.0 for a scale)."""
    p = pb[bone]
    for f, v in frames.items():
        getattr(p, prop)[index] = base + v
        p.keyframe_insert(data_path=prop, index=index, frame=f)

SIDES = (("L", -1), ("R", 1))   # the arm raised out to the side turns by -Z on _L and +Z on _R

# despair, very cartoon, and nothing is ever scaled. The whole spine curves into a hunch (hips, spine,
# chest, neck, head each take a share), the legs buckle (the hips drop and the IK, baked by the export,
# bends the knees with the feet planted), the shoulders sag and the arms hang straight down like
# weights: they are turned back by what the torso leans so that they stay vertical, then swing.
# The eyes look at the floor and the brows are as sad as they go.
SIDE = {"L": -1, "R": 1}                      # the arm raised out to the side turns by -Z on _L and +Z on _R
IN = (1, 10, 30, 48, 64, 80)                  # start, anticipation (up and back), collapse, rebound, settle, held
def intro(start, ant, final, over=1.05, T=IN):
    return dict(zip(T, (start, ant * 0.4, final * over, final * 0.96, final * 1.02, final)))
HOLD = dict(hips=0.12, spine=0.30, chest=0.40, neck=0.45, head=0.85, tilt=0.30, side=0.10, clav=-0.2, down=-0.09, eyes=-0.5, brow=0.8)
LEAN = HOLD["hips"] + HOLD["spine"] + HOLD["chest"]
ARM = -(LEAN + 0.4)                          # vertical, dragged forward

action("despair_in")
key("hips", "rotation_euler", 0, intro(0, -0.1, HOLD["hips"]))
key("hips", "location", 1, dict(zip(IN, (0, 0, HOLD["down"] * 0.3, HOLD["down"] * 1.1, HOLD["down"] * 1.0, HOLD["down"]))))   # slow at first: the knees fold fast near a straight leg
key("spine", "rotation_euler", 0, intro(0, -0.25, HOLD["spine"]))
key("spine", "rotation_euler", 2, intro(0, 0, HOLD["side"]))
key("chest", "rotation_euler", 0, intro(0, -0.3, HOLD["chest"]))
key("chest", "rotation_euler", 2, intro(0, 0, HOLD["side"] * 1.3))
key("neck", "rotation_euler", 0, intro(0, -0.3, HOLD["neck"]))
key("head", "rotation_euler", 0, intro(0, -0.5, HOLD["head"]))
key("head", "rotation_euler", 2, intro(0, 0, HOLD["tilt"]))
key("eyes_ctl", "location", 1, intro(0, 0.15, HOLD["eyes"]))
# a slow "no" of the head as it drops: it swells, then dies down to the size of the loop's sway.
# 28 frames a cycle, two whole cycles from frame 24, so that frame 80 is a rising zero like the loop's start.
NO = lambda f: (min(1, (f - 24) / 12) * 0.32 + max(0, min(1, (f - 36) / 44)) * (0.11 - 0.32)) * math.sin(tau * (f - 24) / 28)
key("head", "rotation_euler", 1, {f: (NO(f) if f >= 24 else 0.0) for f in [1, 10] + list(range(24, 81, 2))})
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, intro(0, 0.35, HOLD["clav"]))
    key(f"upper_arm_{k}", "rotation_euler", 0, dict(zip(IN, (0, 0.04, ARM * 0.7, ARM * 1.1, ARM * 0.97, ARM))))
    key(f"upper_arm_{k}", "rotation_euler", 2, dict(zip(IN, (0, o * 0.04, o * 0.3, o * 0.5, o * 0.38, o * 0.36))))
    key(f"forearm_{k}", "rotation_euler", 0, dict(zip(IN, (0, 0, -0.2, -0.4, -0.2, -0.15))))
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, -o * HOLD["brow"]))
    key(f"brow_{k}", "location", 1, dict(zip(IN, (0, 0.03, -0.06, -0.05, -0.05, -0.05))))

action("despair_loop")
# almost still: a slow breath, a tiny sway, the head loosening now and then, a very small sigh
bump = lambda t: math.exp(-(((t - 0.55) / 0.14) ** 2))
LOOP = tuple(range(1, 62, 2))                               # 2 s
at = lambda f: (f - 1) / 60
slow = lambda t, a, ph=0.0: a * math.sin(tau * t + ph)
breath = lambda t, a: a * (1 - math.cos(tau * t)) / 2
key("hips", "rotation_euler", 0, {f: HOLD["hips"] for f in LOOP})
key("hips", "rotation_euler", 1, {f: slow(at(f), 0.012) for f in LOOP})
key("hips", "location", 1, {f: HOLD["down"] + 0.012 * bump(at(f)) for f in LOOP})
key("spine", "rotation_euler", 0, {f: HOLD["spine"] - 0.015 * bump(at(f)) + breath(at(f), 0.008) for f in LOOP})
key("spine", "rotation_euler", 2, {f: HOLD["side"] + slow(at(f), 0.008) for f in LOOP})
key("chest", "rotation_euler", 0, {f: HOLD["chest"] - 0.03 * bump(at(f)) + breath(at(f), 0.015) for f in LOOP})
key("chest", "rotation_euler", 2, {f: HOLD["side"] * 1.3 + slow(at(f), 0.01) for f in LOOP})
key("neck", "rotation_euler", 0, {f: HOLD["neck"] - 0.02 * bump(at(f)) for f in LOOP})
key("head", "rotation_euler", 0, {f: HOLD["head"] - 0.04 * bump(at(f)) + breath(at(f), 0.01) for f in LOOP})
key("head", "rotation_euler", 1, {f: slow(at(f) * 2, 0.11) for f in LOOP})   # the "no" goes on, small
key("head", "rotation_euler", 2, {f: HOLD["tilt"] + slow(at(f), 0.015) for f in LOOP})
key("eyes_ctl", "location", 1, {f: HOLD["eyes"] for f in (1, 61)})
key("eyes_ctl", "location", 0, {f: slow(at(f), 0.04) for f in LOOP})
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, {f: HOLD["clav"] + 0.1 * bump(at(f)) + breath(at(f), 0.012) for f in LOOP})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: ARM + 0.03 * bump(at(f)) + o * slow(at(f), 0.02) for f in LOOP})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: o * (0.36 + 0.02 * bump(at(f))) for f in LOOP})
    key(f"forearm_{k}", "rotation_euler", 0, {f: -0.15 - slow(at(f), 0.02, 0.8) for f in LOOP})
    key(f"brow_{k}", "rotation_euler", 2, {f: -o * HOLD["brow"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: -0.05 for f in (1, 61)})

# <name>_rest: where a reaction settles after its loop. The idle (same breath, same sway) with a few
# offsets that keep a trace of the mood.
def rest(name, offsets):
    action(name + "_rest")
    done = set()
    for bone, prop, index, fn in IDLE:
        loop(bone, prop, index, fn, offsets.get((bone, prop, index), 0.0))
        done.add((bone, prop, index))
    for (bone, prop, index), off in offsets.items():
        if (bone, prop, index) not in done:
            loop(bone, prop, index, lambda t: 0.0, off)

# despair: the shoulders dropped a little, the arms a bit lower, the head slightly down, the gaze lowered
rest("despair", {("clavicle_L", "rotation_euler", 0): -0.18, ("clavicle_R", "rotation_euler", 0): -0.18,
        ("head", "rotation_euler", 0): 0.16, ("neck", "rotation_euler", 0): 0.06, ("spine", "rotation_euler", 0): 0.04,
        ("upper_arm_L", "rotation_euler", 0): -0.07, ("upper_arm_R", "rotation_euler", 0): -0.07,
        ("forearm_L", "rotation_euler", 0): -0.06, ("forearm_R", "rotation_euler", 0): -0.06,
        ("eyes_ctl", "location", 1): -0.15,
        ("brow_L", "rotation_euler", 2): 0.25, ("brow_R", "rotation_euler", 2): -0.25})

# eureka: "I found it!" The free arm (_L; _R holds the book) shoots straight up, the head lifts sharply,
# the chest out a little, the eyes wide and the brows up: not a celebration, a sudden idea. A quick start: 50 frames. No scaling anywhere.
EU = (1, 8, 18, 28, 40, 50)                      # start, crouch, burst, rebound, settle, held
UP = -2.3                                        # the arm, raised to the side then up, beside the head (negative on _L); the arm is short, straight up it would hide behind the hair
EH = dict(hips=-0.02, spine=-0.04, chest=-0.1, neck=-0.04, head=-0.08, eyes=0.12, brow=-0.08, browup=0.08, clav=0.0, fwd=-0.35)
action("eureka_in")
key("hips", "rotation_euler", 0, intro(0, 0.25, EH["hips"], 1.08, EU))
key("spine", "rotation_euler", 0, intro(0, 0.4, EH["spine"], 1.08, EU))
key("chest", "rotation_euler", 0, intro(0, 0.5, EH["chest"], 1.08, EU))
key("neck", "rotation_euler", 0, intro(0, 0.5, EH["neck"], 1.08, EU))
key("head", "rotation_euler", 0, intro(0, 0.7, EH["head"], 1.08, EU))
key("eyes_ctl", "location", 1, intro(0, -0.2, EH["eyes"], 1.08, EU))
key("clavicle_L", "rotation_euler", 0, intro(0, -0.2, EH["clav"], 1.08, EU))
key("clavicle_R", "rotation_euler", 0, intro(0, 0, 0.1, 1.08, EU))
key("upper_arm_L", "rotation_euler", 2, intro(0, 0.25, UP, 1.08, EU))
key("upper_arm_L", "rotation_euler", 0, intro(0, 0.2, EH["fwd"], 1.08, EU))   # a little forward, to clear the head
key("forearm_L", "rotation_euler", 0, dict(zip(EU, (0, -0.3, -0.05, -0.15, -0.1, -0.1))))
for k, o in SIDE.items():
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, o * EH["brow"], 1.08, EU))
    key(f"brow_{k}", "location", 1, intro(0, 0, EH["browup"], 1.08, EU))

action("eureka_loop")
# held high and proud: the head rocks a little, the arm trembles with delight
for bone, idx, base in (("hips", 0, EH["hips"]), ("spine", 0, EH["spine"]), ("neck", 0, EH["neck"])):
    key(bone, "rotation_euler", idx, {f: base for f in (1, 61)})
key("chest", "rotation_euler", 0, {f: EH["chest"] - breath(at(f), 0.02) for f in LOOP})
key("head", "rotation_euler", 0, {f: EH["head"] + slow(at(f) * 2, 0.015) for f in LOOP})
key("head", "rotation_euler", 1, {f: slow(at(f), 0.03) for f in LOOP})
key("head", "rotation_euler", 2, {f: slow(at(f), 0.025) for f in LOOP})
key("eyes_ctl", "location", 1, {f: EH["eyes"] for f in (1, 61)})
key("clavicle_L", "rotation_euler", 0, {f: EH["clav"] for f in (1, 61)})
key("clavicle_R", "rotation_euler", 0, {f: 0.1 for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 2, {f: UP + slow(at(f), 0.05) for f in LOOP})
key("upper_arm_L", "rotation_euler", 0, {f: EH["fwd"] + slow(at(f), 0.03) for f in LOOP})
key("forearm_L", "rotation_euler", 0, {f: -0.1 + slow(at(f) * 2, 0.05) for f in LOOP})
for k, o in SIDE.items():
    key(f"brow_{k}", "rotation_euler", 2, {f: o * EH["brow"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: EH["browup"] for f in (1, 61)})

# the arm comes down, the head stays a little high, the chest a little out
rest("eureka", {("clavicle_L", "rotation_euler", 0): 0.1, ("clavicle_R", "rotation_euler", 0): 0.08,
        ("head", "rotation_euler", 0): -0.1, ("neck", "rotation_euler", 0): -0.04, ("chest", "rotation_euler", 0): -0.06,
        ("eyes_ctl", "location", 1): 0.1})

# proud: arms folded across the chest, chest out, chin up. A slow start (64 frames) and, held, a gentle
# rock back and forth on the heels. The hands meet in front of the chest (the beard hides most of it).
PU = (1, 12, 28, 42, 54, 64)                     # start, breath in, rise, rebound, settle, held
PH = dict(hips=-0.03, spine=-0.05, chest=-0.12, neck=-0.08, head=-0.18, eyes=0.06, browup=0.04, arm=-0.7, twist=0.2, bend=-1.4, cross=0.6)
action("proud_in")
key("hips", "rotation_euler", 0, intro(0, 0.1, PH["hips"], 1.05, PU))
key("spine", "rotation_euler", 0, intro(0, 0.2, PH["spine"], 1.05, PU))
key("chest", "rotation_euler", 0, intro(0, 0.3, PH["chest"], 1.05, PU))
key("neck", "rotation_euler", 0, intro(0, 0.2, PH["neck"], 1.05, PU))
key("head", "rotation_euler", 0, intro(0, 0.3, PH["head"], 1.05, PU))
key("eyes_ctl", "location", 1, intro(0, 0, PH["eyes"], 1.05, PU))
for k, o in SIDE.items():
    s_ = -o                                      # +1 on _L, -1 on _R: toward the middle of the chest
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0.2, PH["arm"], 1.0, PU))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, 0, s_ * PH["twist"], 1.0, PU))
    key(f"forearm_{k}", "rotation_euler", 0, intro(0, -0.3, PH["bend"], 1.0, PU))
    key(f"forearm_{k}", "rotation_euler", 1, intro(0, 0, s_ * PH["cross"], 1.0, PU))
    key(f"brow_{k}", "location", 1, intro(0, 0, PH["browup"], 1.05, PU))

action("proud_loop")
rock = lambda t, a: a * math.sin(tau * t)
key("hips", "rotation_euler", 0, {f: PH["hips"] + rock(at(f), 0.03) for f in LOOP})
key("spine", "rotation_euler", 0, {f: PH["spine"] + rock(at(f), 0.01) for f in LOOP})
key("chest", "rotation_euler", 0, {f: PH["chest"] - breath(at(f), 0.015) - rock(at(f), 0.015) for f in LOOP})
key("neck", "rotation_euler", 0, {f: PH["neck"] for f in (1, 61)})
key("head", "rotation_euler", 0, {f: PH["head"] - rock(at(f), 0.02) for f in LOOP})
key("head", "rotation_euler", 2, {f: slow(at(f), 0.015) for f in LOOP})
key("eyes_ctl", "location", 1, {f: PH["eyes"] for f in (1, 61)})
for k, o in SIDE.items():
    s_ = -o
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: PH["arm"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * PH["twist"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: PH["bend"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * PH["cross"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: PH["browup"] for f in (1, 61)})

# the arms unfold; a straighter back, the head a little high
rest("proud", {("clavicle_L", "rotation_euler", 0): 0.05, ("clavicle_R", "rotation_euler", 0): 0.05,
        ("head", "rotation_euler", 0): -0.06, ("chest", "rotation_euler", 0): -0.05, ("neck", "rotation_euler", 0): -0.02})

# think: one arm folded in front of the belly, the other hand up against the beard, the head on one side,
# the gaze up and to the side. Held, the hand taps the beard now and then. Slow: 60 frames.
TH = (1, 10, 24, 36, 48, 60)                     # start, a breath, the hand rises, settle, settle, held
TK = dict(tilt=0.22, head=-0.08, eyes=0.3, gaze=0.12, up=-1.0, upz=0.0, bend=-1.0, cross=0.5,
          belly=-0.5, bellyz=-0.3, bellybend=-1.2, bellycross=-0.8)
action("think_in")
key("head", "rotation_euler", 2, intro(0, 0, TK["tilt"], 1.05, TH))
key("head", "rotation_euler", 0, intro(0, 0.1, TK["head"], 1.05, TH))
key("neck", "rotation_euler", 2, intro(0, 0, 0.06, 1.0, TH))
key("spine", "rotation_euler", 0, intro(0, 0, 0.04, 1.0, TH))
key("eyes_ctl", "location", 1, intro(0, 0, TK["eyes"], 1.0, TH))
key("eyes_ctl", "location", 0, intro(0, 0, TK["gaze"], 1.0, TH))
key("brow_L", "location", 1, intro(0, 0, 0.07, 1.0, TH))
key("brow_R", "location", 1, intro(0, 0, 0.02, 1.0, TH))
key("upper_arm_L", "rotation_euler", 0, intro(0, 0, TK["up"], 1.0, TH))
key("upper_arm_L", "rotation_euler", 2, intro(0, 0, TK["upz"], 1.0, TH))
key("forearm_L", "rotation_euler", 0, intro(0, 0, TK["bend"], 1.0, TH))
key("forearm_L", "rotation_euler", 1, intro(0, 0, TK["cross"], 1.0, TH))
key("upper_arm_R", "rotation_euler", 0, intro(0, 0, TK["belly"], 1.0, TH))
key("upper_arm_R", "rotation_euler", 2, intro(0, 0, TK["bellyz"], 1.0, TH))
key("forearm_R", "rotation_euler", 0, intro(0, 0, TK["bellybend"], 1.0, TH))
key("forearm_R", "rotation_euler", 1, intro(0, 0, TK["bellycross"], 1.0, TH))

action("think_loop")
tap = lambda t, a: a * (1 - math.cos(tau * 2 * t)) / 2      # two taps of the hand in the 2 s
key("head", "rotation_euler", 2, {f: TK["tilt"] + slow(at(f), 0.02) for f in LOOP})
key("head", "rotation_euler", 0, {f: TK["head"] - tap(at(f), 0.015) for f in LOOP})
key("neck", "rotation_euler", 2, {f: 0.06 for f in (1, 61)})
key("spine", "rotation_euler", 0, {f: 0.04 + breath(at(f), 0.008) for f in LOOP})
key("eyes_ctl", "location", 1, {f: TK["eyes"] for f in (1, 61)})
key("eyes_ctl", "location", 0, {f: TK["gaze"] + slow(at(f), 0.05) for f in LOOP})
key("brow_L", "location", 1, {f: 0.07 for f in (1, 61)})
key("brow_R", "location", 1, {f: 0.02 for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 0, {f: TK["up"] for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 2, {f: TK["upz"] for f in (1, 61)})
key("forearm_L", "rotation_euler", 0, {f: TK["bend"] + tap(at(f), 0.1) for f in LOOP})   # the bend relaxes: the hand leaves the beard and comes back
key("forearm_L", "rotation_euler", 1, {f: TK["cross"] for f in (1, 61)})
key("upper_arm_R", "rotation_euler", 0, {f: TK["belly"] for f in (1, 61)})
key("upper_arm_R", "rotation_euler", 2, {f: TK["bellyz"] for f in (1, 61)})
key("forearm_R", "rotation_euler", 0, {f: TK["bellybend"] for f in (1, 61)})
key("forearm_R", "rotation_euler", 1, {f: TK["bellycross"] for f in (1, 61)})

# the arms come down, the head stays a little on one side, the gaze a little up
rest("think", {("head", "rotation_euler", 2): 0.08, ("eyes_ctl", "location", 1): 0.06, ("eyes_ctl", "location", 0): 0.04})

# applause: both arms come in front of the chest, hands apart and ready, then clap, four times in the 2 s of
# the loop. The shoulders reach forward (clavicle Z) to bring the hands together: the arms alone are too
# short to meet in front of the torso. Quick start: 38 frames.
AP = (1, 6, 14, 22, 30, 38)                      # start, ready, in, settle, settle, held (hands apart, on the beat)
AH = dict(open=-0.15, shut=-0.4, arm=-0.9, upz=0.2, bend=-0.8, cross=0.8, head=-0.06, eyes=0.05, brow=0.06)
# the claps begin during the intro: from frame 8, one clap every 15 frames (like the loop), so that the
# intro ends with the hands apart, on the same beat as the loop starts
def over(points, extra, frames):
    """A sparse curve, drawn frame by frame, plus an extra term."""
    xs = sorted(points)
    def at_(f):
        for a, b in zip(xs, xs[1:]):
            if a <= f <= b:
                return points[a] + (points[b] - points[a]) * (f - a) / (b - a)
        return points[xs[-1]]
    return {f: at_(f) + extra(f) for f in frames}
BEAT = 8
clap_in = lambda f: 0.0 if f < BEAT else min(1, (f - BEAT) / 7) * (1 - math.cos(tau * (f - BEAT) / 15)) / 2
IN_FRAMES = range(1, AP[-1] + 1)
action("applause_in")
key("head", "rotation_euler", 0, over(intro(0, 0.05, AH["head"], 1.05, AP), lambda f: 0.03 * clap_in(f), IN_FRAMES))
key("chest", "rotation_euler", 0, over(intro(0, 0.1, -0.04, 1.05, AP), lambda f: 0.02 * clap_in(f), IN_FRAMES))
key("eyes_ctl", "location", 1, intro(0, 0, AH["eyes"], 1.0, AP))
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, over(intro(0, 0, s_ * AH["open"], 1.0, AP), lambda f: s_ * (AH["shut"] - AH["open"]) * clap_in(f), IN_FRAMES))
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0.1, AH["arm"], 1.0, AP))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, 0, s_ * AH["upz"], 1.0, AP))
    key(f"forearm_{k}", "rotation_euler", 0, intro(0, -0.2, AH["bend"], 1.0, AP))
    key(f"forearm_{k}", "rotation_euler", 1, intro(0, 0, s_ * AH["cross"], 1.0, AP))
    key(f"brow_{k}", "location", 1, intro(0, 0, AH["brow"], 1.0, AP))

action("applause_loop")
FRAMES = tuple(range(1, 62))
clap = lambda t: (1 - math.cos(tau * 4 * t)) / 2         # 0 hands apart, 1 hands together; 4 claps
key("head", "rotation_euler", 0, {f: AH["head"] + 0.03 * clap(at(f)) for f in FRAMES})
key("chest", "rotation_euler", 0, {f: -0.04 + 0.02 * clap(at(f)) for f in FRAMES})
key("eyes_ctl", "location", 1, {f: AH["eyes"] for f in (1, 61)})
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, {f: s_ * (AH["open"] + (AH["shut"] - AH["open"]) * clap(at(f))) for f in FRAMES})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: AH["arm"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * AH["upz"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: AH["bend"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * AH["cross"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: AH["brow"] for f in (1, 61)})

rest("applause", {("head", "rotation_euler", 0): -0.05, ("eyes_ctl", "location", 1): 0.04})

# no: both arms folded across the chest, forearms crossing at the middle (the right arm in front, the left behind, so that
# they cross without going through each other; the shoulders reach forward to meet), and the head shakes,
# hard: three shakes in the 2 s of the loop, the first one begins in the intro. 36 frames.
NP = (1, 5, 12, 20, 28, 36)                      # start, ready, cross, settle, settle, held
NO_ARMS = {"L": (-0.7, -0.9, 0.6, -1.0, 1.4), "R": (-0.7, -0.9, 0.6, -0.6, 1.1)}   # clavicle Z, arm X, arm Z, forearm X, forearm Y
SHAKE = 16                                       # the shake begins here; 20 frames a cycle, like the loop
shake = lambda f, a: 0.0 if f < SHAKE else min(1, (f - SHAKE) / 5) * a * math.sin(tau * (f - SHAKE) / 20)
NO_FRAMES = range(1, NP[-1] + 1)
NT = {"L": (1, 4, 9, 14, 20, 26), "R": NP}      # the left arm (behind) gets in place first, then the right one comes over it
action("no_in")
key("head", "rotation_euler", 1, {f: shake(f, 0.42) for f in NO_FRAMES})
key("neck", "rotation_euler", 1, {f: shake(f, 0.16) for f in NO_FRAMES})
key("chest", "rotation_euler", 1, {f: shake(f, -0.04) for f in NO_FRAMES})
key("head", "rotation_euler", 0, intro(0, 0, -0.08, 1.0, NP))
for k, o in SIDE.items():
    s_ = -o
    cz, ux, uz, fx, fy = NO_ARMS[k]
    T = NT[k]
    key(f"clavicle_{k}", "rotation_euler", 2, intro(0, 0, s_ * cz, 1.0, T))
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0, ux, 1.0, T))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, 0, s_ * uz, 1.0, T))
    key(f"forearm_{k}", "rotation_euler", 0, intro(0, 0, fx, 1.0, T))
    key(f"forearm_{k}", "rotation_euler", 1, intro(0, 0, s_ * fy, 1.0, T))
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, -o * 0.3, 1.0, NP))      # a frown

action("no_loop")
key("head", "rotation_euler", 1, {f: 0.42 * math.sin(tau * 3 * at(f)) for f in FRAMES})
key("neck", "rotation_euler", 1, {f: 0.16 * math.sin(tau * 3 * at(f)) for f in FRAMES})
key("chest", "rotation_euler", 1, {f: -0.04 * math.sin(tau * 3 * at(f)) for f in FRAMES})
key("head", "rotation_euler", 0, {f: -0.08 for f in (1, 61)})
for k, o in SIDE.items():
    s_ = -o
    cz, ux, uz, fx, fy = NO_ARMS[k]
    key(f"clavicle_{k}", "rotation_euler", 2, {f: s_ * cz for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: ux for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * uz for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: fx for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * fy for f in (1, 61)})
    key(f"brow_{k}", "rotation_euler", 2, {f: -o * 0.3 for f in (1, 61)})

# the arms drop, a little frown stays and the head is a little low: stubborn
rest("no", {("head", "rotation_euler", 0): 0.04, ("brow_L", "rotation_euler", 2): 0.12, ("brow_R", "rotation_euler", 2): -0.12})

# yes: both hands in front of the belly, elbows bent (the arms of the applause, hands apart), and the head
# nods with wild energy, the whole upper body going with it: four nods in the 2 s of the loop. The first nod
# begins in the intro, on the same beat as the claps of the applause.
yes_in = clap_in                                  # 0 up, 1 down; 0 again at the end of the intro
nod = lambda t: (1 - math.cos(tau * 4 * t)) / 2
YES = dict(head=0.32, neck=0.12, spine=0.06, chest=0.1, hips=0.02, bob=0.05, up=-0.05, brow=0.05, arm=-0.5)   # the hands low, at the belly, out of the beard when the head bows
action("yes_in")
key("head", "rotation_euler", 0, over(intro(0, 0, YES["up"], 1.0, AP), lambda f: YES["head"] * yes_in(f), IN_FRAMES))
key("neck", "rotation_euler", 0, {f: YES["neck"] * yes_in(f) for f in IN_FRAMES})
key("spine", "rotation_euler", 0, {f: YES["spine"] * yes_in(f) for f in IN_FRAMES})
key("chest", "rotation_euler", 0, {f: YES["chest"] * yes_in(f) for f in IN_FRAMES})
key("hips", "rotation_euler", 0, {f: YES["hips"] * yes_in(f) for f in IN_FRAMES})
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, intro(0, 0, s_ * AH["open"], 1.0, AP))
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0.1, YES["arm"], 1.0, AP))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, 0, s_ * AH["upz"], 1.0, AP))
    key(f"forearm_{k}", "rotation_euler", 0, over(intro(0, -0.2, AH["bend"], 1.0, AP), lambda f: YES["bob"] * yes_in(f), IN_FRAMES))
    key(f"forearm_{k}", "rotation_euler", 1, intro(0, 0, s_ * AH["cross"], 1.0, AP))
    key(f"brow_{k}", "location", 1, intro(0, 0, YES["brow"], 1.0, AP))

action("yes_loop")
key("head", "rotation_euler", 0, {f: YES["up"] + YES["head"] * nod(at(f)) for f in FRAMES})
key("neck", "rotation_euler", 0, {f: YES["neck"] * nod(at(f)) for f in FRAMES})
key("spine", "rotation_euler", 0, {f: YES["spine"] * nod(at(f)) for f in FRAMES})
key("chest", "rotation_euler", 0, {f: YES["chest"] * nod(at(f)) for f in FRAMES})
key("hips", "rotation_euler", 0, {f: YES["hips"] * nod(at(f)) for f in FRAMES})
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, {f: s_ * AH["open"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: YES["arm"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * AH["upz"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: AH["bend"] + YES["bob"] * nod(at(f)) for f in FRAMES})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * AH["cross"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: YES["brow"] for f in (1, 61)})

rest("yes", {("head", "rotation_euler", 0): 0.03, ("eyes_ctl", "location", 1): 0.03})

# shock: the upper body recoils, the arms fly out to the sides, the brows shoot up. Held, it trembles on the
# spot: ten fast little shakes in the 2 s of the loop. A very quick start: 32 frames, with an overshoot.
SP = (1, 4, 9, 16, 24, 32)                       # start, a flinch forward, the recoil, rebound, settle, held
SK = dict(hips=-0.03, spine=-0.06, chest=-0.1, neck=-0.05, head=-0.08, out=1.25, fwd=-0.2, bend=-0.35, clav=0.12, brow=0.11, fear=0.15, eyes=0.04)
action("shock_in")
key("hips", "rotation_euler", 0, intro(0, 0.1, SK["hips"], 1.15, SP))
key("spine", "rotation_euler", 0, intro(0, 0.15, SK["spine"], 1.15, SP))
key("chest", "rotation_euler", 0, intro(0, 0.2, SK["chest"], 1.15, SP))
key("neck", "rotation_euler", 0, intro(0, 0.2, SK["neck"], 1.15, SP))
key("head", "rotation_euler", 0, intro(0, 0.3, SK["head"], 1.15, SP))
key("eyes_ctl", "location", 1, intro(0, 0, SK["eyes"], 1.0, SP))
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, intro(0, 0, SK["clav"], 1.1, SP))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, 0.15 * o * -1, o * SK["out"], 1.08, SP))
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0, SK["fwd"], 1.0, SP))
    key(f"forearm_{k}", "rotation_euler", 0, intro(0, 0, SK["bend"], 1.1, SP))
    key(f"brow_{k}", "location", 1, intro(0, 0, SK["brow"], 1.1, SP))
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, o * SK["fear"], 1.0, SP))

action("shock_loop")
shiver = lambda t, a, ph=0.0: a * math.sin(tau * 10 * t + ph)
for bone, base in (("hips", SK["hips"]), ("spine", SK["spine"]), ("neck", SK["neck"])):
    key(bone, "rotation_euler", 0, {f: base for f in (1, 61)})
key("chest", "rotation_euler", 0, {f: SK["chest"] + shiver(at(f), 0.01, 0.0) for f in FRAMES})
key("head", "rotation_euler", 0, {f: SK["head"] for f in (1, 61)})
key("head", "rotation_euler", 1, {f: shiver(at(f), 0.03) for f in FRAMES})
key("eyes_ctl", "location", 1, {f: SK["eyes"] for f in (1, 61)})
key("eyes_ctl", "location", 0, {f: shiver(at(f), 0.03) for f in FRAMES})
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, {f: SK["clav"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: o * SK["out"] + shiver(at(f), 0.035, 1.0 * o) for f in FRAMES})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: SK["fwd"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: SK["bend"] + shiver(at(f), 0.04, 2.0 * o) for f in FRAMES})
    key(f"brow_{k}", "location", 1, {f: SK["brow"] for f in (1, 61)})
    key(f"brow_{k}", "rotation_euler", 2, {f: o * SK["fear"] for f in (1, 61)})

# the arms drop, the brows stay a little up, the gaze wide
rest("shock", {("brow_L", "location", 1): 0.03, ("brow_R", "location", 1): 0.03, ("head", "rotation_euler", 0): -0.03})

# panic: the arms go up to the height of the shoulders, elbows bent, and the forearms flap up and down, fast,
# six times in the 2 s of the loop, while the head whips left and right (five times). The flapping and the
# head begin in the intro (26 frames) and are on their beat when the loop starts.
PN = (1, 4, 9, 14, 20, 26)                       # start, flinch, rise, settle, settle, held
PK = dict(out=1.2, fwd=0.0, clav=0.15, bend=-0.8, flap=0.8, yaw=0.55, neck=0.15, brow=0.1, fear=0.2, lean=0.05)
flap_in = lambda f: 0.0 if f < 6 else min(1, (f - 6) / 5) * (1 - math.cos(tau * (f - 6) / 10)) / 2   # 20 frames, 2 flaps
look_in = lambda f: 0.0 if f < 2 else min(1, (f - 2) / 6) * math.sin(tau * (f - 2) / 12)              # 24 frames, 2 looks
PAN_FRAMES = range(1, PN[-1] + 1)
action("panic_in")
key("head", "rotation_euler", 1, {f: PK["yaw"] * look_in(f) for f in PAN_FRAMES})
key("neck", "rotation_euler", 1, {f: PK["neck"] * look_in(f) for f in PAN_FRAMES})
key("eyes_ctl", "location", 0, {f: 0.1 * look_in(f) for f in PAN_FRAMES})
key("spine", "rotation_euler", 0, intro(0, 0, PK["lean"], 1.0, PN))
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, intro(0, 0, PK["clav"], 1.1, PN))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, -0.1 * o, o * PK["out"], 1.05, PN))
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0, PK["fwd"], 1.0, PN))
    key(f"forearm_{k}", "rotation_euler", 0, over(intro(0, 0, PK["bend"], 1.0, PN), lambda f: -PK["flap"] * flap_in(f), PAN_FRAMES))
    key(f"brow_{k}", "location", 1, intro(0, 0, PK["brow"], 1.1, PN))
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, o * PK["fear"], 1.0, PN))

action("panic_loop")
flap = lambda t: (1 - math.cos(tau * 6 * t)) / 2
look = lambda t: math.sin(tau * 5 * t)
key("head", "rotation_euler", 1, {f: PK["yaw"] * look(at(f)) for f in FRAMES})
key("neck", "rotation_euler", 1, {f: PK["neck"] * look(at(f)) for f in FRAMES})
key("eyes_ctl", "location", 0, {f: 0.1 * look(at(f)) for f in FRAMES})
key("spine", "rotation_euler", 0, {f: PK["lean"] for f in (1, 61)})
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, {f: PK["clav"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: o * PK["out"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: PK["fwd"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: PK["bend"] - PK["flap"] * flap(at(f)) for f in FRAMES})
    key(f"brow_{k}", "location", 1, {f: PK["brow"] for f in (1, 61)})
    key(f"brow_{k}", "rotation_euler", 2, {f: o * PK["fear"] for f in (1, 61)})

# the arms drop, the eyes still a little wide, the head a little hunched
rest("panic", {("brow_L", "location", 1): 0.04, ("brow_R", "location", 1): 0.04, ("brow_L", "rotation_euler", 2): -0.08, ("brow_R", "rotation_euler", 2): 0.08, ("clavicle_L", "rotation_euler", 0): 0.06, ("clavicle_R", "rotation_euler", 0): 0.06})

# cheer: both arms thrown up in a V above the head, then waved from side to side like a supporter in a
# stadium: both arms lean the same way, twice in the 2 s of the loop. The first wave begins in the intro
# (38 frames) and is on its beat when the loop starts.
CH = (1, 6, 14, 22, 30, 38)                      # start, crouch, throw, rebound, settle, held
CK = dict(up=2.1, fwd=0.0, sway=0.28, chest=-0.1, head=-0.1, eyes=0.12, brow=0.08, roll=0.05)
sway_in = lambda f: 0.0 if f < 8 else min(1, (f - 8) / 8) * math.sin(tau * (f - 8) / 30)   # one wave in the intro
CH_FRAMES = range(1, CH[-1] + 1)
action("cheer_in")
key("chest", "rotation_euler", 0, intro(0, 0.4, CK["chest"], 1.1, CH))
key("head", "rotation_euler", 0, intro(0, 0.5, CK["head"], 1.1, CH))
key("spine", "rotation_euler", 0, intro(0, 0.3, -0.04, 1.1, CH))
key("hips", "rotation_euler", 0, intro(0, 0.2, 0.0, 1.0, CH))
key("chest", "rotation_euler", 2, {f: CK["roll"] * sway_in(f) for f in CH_FRAMES})
key("head", "rotation_euler", 2, {f: CK["roll"] * sway_in(f) for f in CH_FRAMES})
key("eyes_ctl", "location", 1, intro(0, 0, CK["eyes"], 1.0, CH))
for k, o in SIDE.items():
    key(f"upper_arm_{k}", "rotation_euler", 2, over(intro(0, -0.2 * o, o * CK["up"], 1.06, CH), lambda f: CK["sway"] * sway_in(f), CH_FRAMES))
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0, CK["fwd"], 1.0, CH))
    key(f"forearm_{k}", "rotation_euler", 0, intro(0, -0.3, -0.4, 1.0, CH))
    key(f"brow_{k}", "location", 1, intro(0, 0, CK["brow"], 1.0, CH))

action("cheer_loop")
wave = lambda t: math.sin(tau * 2 * t)
key("chest", "rotation_euler", 0, {f: CK["chest"] for f in (1, 61)})
key("head", "rotation_euler", 0, {f: CK["head"] for f in (1, 61)})
key("spine", "rotation_euler", 0, {f: -0.04 for f in (1, 61)})
key("chest", "rotation_euler", 2, {f: CK["roll"] * wave(at(f)) for f in FRAMES})
key("head", "rotation_euler", 2, {f: CK["roll"] * wave(at(f)) for f in FRAMES})
key("eyes_ctl", "location", 1, {f: CK["eyes"] for f in (1, 61)})
for k, o in SIDE.items():
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: o * CK["up"] + CK["sway"] * wave(at(f)) for f in FRAMES})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: CK["fwd"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: -0.4 for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: CK["brow"] for f in (1, 61)})

# the arms come down, the chest stays a little out, the head a little high
rest("cheer", {("chest", "rotation_euler", 0): -0.05, ("head", "rotation_euler", 0): -0.05, ("clavicle_L", "rotation_euler", 0): 0.05, ("clavicle_R", "rotation_euler", 0): 0.05})

# facepalm: "I can't believe it": the left hand goes up to the side of the head and the head leans into it,
# the elbow low and in front (the beard hangs over the chest and the arm is short: the elbow cannot go out or up
# without going through the beard, and the forehead is out of reach). Held, the whole upper body shakes slowly
# from side to side (hips, spine, chest, head together), so that the hand, carried by the arm, goes with the
# head and does not slide on it. The right arm hangs.
FP = (1, 4, 10, 18, 26, 34)                      # start, the hand rises, the hand is there, the head lands, settle, held
FK = dict(spine=0.05, chest=0.1, neck=0.12, head=0.18, ntilt=-0.24, htilt=-0.36,
          rarm=-0.2, rout=0.1, rclav=-0.1, yaw=0.05, brow=0.5, eyes=-0.2)
UPL = (-0.9, -0.4, -1.2, -1.0)                   # the left arm, held: arm X, arm Z, forearm X, forearm Y
ARM_IN = dict(zip(FP, (0, 0.35, 1.0, 1.0, 1.0, 1.0)))     # the hand: there at frame 10
ARRIVE = dict(zip(FP, (0, 0, 0.35, 1.0, 1.0, 1.0)))       # the body and the head: they land on the hand, no overshoot
fp_look = lambda f: 0.0 if f < 24 else min(1, (f - 24) / 5) * math.sin(tau * (f - 24) / 60)      # the shake begins in the intro
FP_FRAMES = range(1, FP[-1] + 1)
arrive = lambda v: {f: v * ARRIVE[f] for f in FP}
action("facepalm_in")
for bone in ("spine", "chest", "neck", "head"):
    key(bone, "rotation_euler", 0, arrive(FK[bone]))
key("neck", "rotation_euler", 2, arrive(FK["ntilt"]))
key("head", "rotation_euler", 2, arrive(FK["htilt"]))
for bone in ("hips", "spine", "chest", "head"):
    key(bone, "rotation_euler", 1, {f: FK["yaw"] * fp_look(f) for f in FP_FRAMES})
key("eyes_ctl", "location", 1, intro(0, 0, FK["eyes"], 1.0, FP))
key("upper_arm_L", "rotation_euler", 0, {f: UPL[0] * ARM_IN[f] for f in FP})
key("upper_arm_L", "rotation_euler", 2, {f: UPL[1] * ARM_IN[f] for f in FP})
key("forearm_L", "rotation_euler", 0, {f: UPL[2] * ARM_IN[f] for f in FP})
key("forearm_L", "rotation_euler", 1, {f: UPL[3] * ARM_IN[f] for f in FP})
key("upper_arm_R", "rotation_euler", 0, intro(0, 0, FK["rarm"], 1.0, FP))
key("upper_arm_R", "rotation_euler", 2, intro(0, 0, FK["rout"], 1.0, FP))
key("clavicle_R", "rotation_euler", 0, intro(0, 0, FK["rclav"], 1.0, FP))
for k, o in SIDE.items():
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, o * FK["brow"], 1.0, FP))

action("facepalm_loop")
slowlook = lambda t: math.sin(tau * (t + 10 / 60))   # the shake goes on from where the intro left it
for bone in ("spine", "neck"):
    key(bone, "rotation_euler", 0, {f: FK[bone] for f in (1, 61)})
key("chest", "rotation_euler", 0, {f: FK["chest"] - breath(at(f), 0.01) for f in LOOP})
key("head", "rotation_euler", 0, {f: FK["head"] for f in (1, 61)})
key("neck", "rotation_euler", 2, {f: FK["ntilt"] for f in (1, 61)})
key("head", "rotation_euler", 2, {f: FK["htilt"] for f in (1, 61)})
for bone in ("hips", "spine", "chest", "head"):
    key(bone, "rotation_euler", 1, {f: FK["yaw"] * slowlook(at(f)) for f in FRAMES})
key("eyes_ctl", "location", 1, {f: FK["eyes"] for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 0, {f: UPL[0] for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 2, {f: UPL[1] for f in (1, 61)})
key("forearm_L", "rotation_euler", 0, {f: UPL[2] for f in (1, 61)})
key("forearm_L", "rotation_euler", 1, {f: UPL[3] for f in (1, 61)})
key("upper_arm_R", "rotation_euler", 0, {f: FK["rarm"] + slow(at(f), 0.02) for f in LOOP})
key("upper_arm_R", "rotation_euler", 2, {f: FK["rout"] for f in (1, 61)})
key("clavicle_R", "rotation_euler", 0, {f: FK["rclav"] for f in (1, 61)})
for k, o in SIDE.items():
    key(f"brow_{k}", "rotation_euler", 2, {f: o * FK["brow"] for f in (1, 61)})

# the hand comes down, the head stays a little low and the brows a little sad
rest("facepalm", {("head", "rotation_euler", 0): 0.12, ("neck", "rotation_euler", 0): 0.05, ("clavicle_L", "rotation_euler", 0): -0.1, ("clavicle_R", "rotation_euler", 0): -0.1,
                  ("brow_L", "rotation_euler", 2): -0.2, ("brow_R", "rotation_euler", 2): 0.2, ("eyes_ctl", "location", 1): -0.1})

# dizzy: both hands go to the sides of the head, as if it ached, and the upper body draws slow, lopsided circles
# on the spot (the pitch and the roll are a quarter of a turn apart, and not of the same size, with a small
# wobble of the twist on top). Hips, spine, chest, neck and head lean together, so that the hands, carried by the
# arms, stay on the head. The circles begin in the intro (34 frames) and are on their phase when the loop starts.
DP = (1, 4, 10, 18, 26, 34)                      # start, the hands rise, the hands are there, settle, settle, held
DZ = dict(bow=0.25, pitch=0.12, roll=0.18, twist=0.03, brow=0.4, eyes=-0.1)
DARM = dict(ux=-0.6, uz=-1.6, fx=-0.8, fy=-1.4)  # the left arm; the right one is its mirror
DSHARE = dict(hips=0.2, spine=0.25, chest=0.25, neck=0.15, head=0.15)
dz_amp = lambda f: 0.0 if f < 12 else min(1, (f - 12) / 10)
dz_phase = lambda f: tau * (f - 34) / 60          # 0 at the end of the intro, which is where the loop starts
action("dizzy_in")
hand_in = dict(zip(DP, (0, 0.35, 1.0, 1.0, 1.0, 1.0)))
for bone, share in DSHARE.items():
    base = {"neck": DZ["bow"] * 0.1, "head": DZ["bow"] * 0.15}.get(bone, 0.0)
    key(bone, "rotation_euler", 0, {f: base * min(1, (f - 1) / 9) + share * DZ["pitch"] * dz_amp(f) * math.sin(dz_phase(f)) for f in range(1, 35)})
    key(bone, "rotation_euler", 2, {f: share * DZ["roll"] * dz_amp(f) * (math.cos(dz_phase(f))) for f in range(1, 35)})
    key(bone, "rotation_euler", 1, {f: share * DZ["twist"] * dz_amp(f) * math.sin(2 * dz_phase(f)) for f in range(1, 35)})
key("eyes_ctl", "location", 1, intro(0, 0, DZ["eyes"], 1.0, DP))
for k, o in SIDE.items():
    s_ = -o
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: DARM["ux"] * hand_in[f] for f in DP})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * DARM["uz"] * hand_in[f] for f in DP})
    key(f"forearm_{k}", "rotation_euler", 0, {f: DARM["fx"] * hand_in[f] for f in DP})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * DARM["fy"] * hand_in[f] for f in DP})
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, o * DZ["brow"], 1.0, DP))

action("dizzy_loop")
phase = lambda t: tau * t
for bone, share in DSHARE.items():
    base = {"neck": DZ["bow"] * 0.1, "head": DZ["bow"] * 0.15}.get(bone, 0.0)
    key(bone, "rotation_euler", 0, {f: base + share * DZ["pitch"] * math.sin(phase(at(f))) for f in FRAMES})
    key(bone, "rotation_euler", 2, {f: share * DZ["roll"] * math.cos(phase(at(f))) for f in FRAMES})
    key(bone, "rotation_euler", 1, {f: share * DZ["twist"] * math.sin(2 * phase(at(f))) for f in FRAMES})
key("eyes_ctl", "location", 1, {f: DZ["eyes"] for f in (1, 61)})
for k, o in SIDE.items():
    s_ = -o
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: DARM["ux"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * DARM["uz"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: DARM["fx"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * DARM["fy"] for f in (1, 61)})
    key(f"brow_{k}", "rotation_euler", 2, {f: o * DZ["brow"] for f in (1, 61)})

# the hands come down, the head stays a little low, the brows pained
rest("dizzy", {("head", "rotation_euler", 0): 0.08, ("brow_L", "rotation_euler", 2): -0.15, ("brow_R", "rotation_euler", 2): 0.15, ("eyes_ctl", "location", 1): -0.08})

# laugh: both hands on the belly, the head and the chest thrown back; then the shoulders jump, up and down, in
# short jerks (ten in the 2 s of the loop), the chest and the head nodding with every one. The jumps begin in the
# intro (38 frames), on the beat of the loop.
LP = (1, 5, 12, 20, 28, 38)                      # start, a breath in, the hands are there, rebound, settle, held
LK = dict(spine=-0.04, chest=-0.1, neck=-0.1, head=-0.22, jump=0.045, nod=0.03, chest_nod=0.02, brow=0.05)
LARM = dict(ux=-0.5, uz=0.4, fx=-0.8, fy=0.6)    # the left arm; the right one is its mirror
lj_amp = lambda f: 0.0 if f < 14 else min(1, (f - 14) / 6)
lj_in = lambda f: lj_amp(f) * (1 - math.cos(tau * (f - 14) / 6)) / 2      # 0 at the end of the intro, like the loop's first frame
LF = range(1, LP[-1] + 1)
action("laugh_in")
for bone in ("spine", "chest", "neck", "head"):
    key(bone, "rotation_euler", 0, over(intro(0, 0.2, LK[bone], 1.08, LP), (lambda f, b=bone: (LK["nod"] if b == "head" else LK["chest_nod"] if b == "chest" else 0.0) * lj_in(f)), LF))
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "location", 2, {f: LK["jump"] * lj_in(f) for f in LF})
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0, LARM["ux"], 1.0, LP))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, 0, s_ * LARM["uz"], 1.0, LP))
    key(f"forearm_{k}", "rotation_euler", 0, intro(0, 0, LARM["fx"], 1.0, LP))
    key(f"forearm_{k}", "rotation_euler", 1, intro(0, 0, s_ * LARM["fy"], 1.0, LP))
    key(f"brow_{k}", "location", 1, intro(0, 0, LK["brow"], 1.0, LP))

action("laugh_loop")
lj = lambda t: (1 - math.cos(tau * 10 * t)) / 2
for bone in ("spine", "neck"):
    key(bone, "rotation_euler", 0, {f: LK[bone] for f in (1, 61)})
key("chest", "rotation_euler", 0, {f: LK["chest"] + LK["chest_nod"] * lj(at(f)) for f in FRAMES})
key("head", "rotation_euler", 0, {f: LK["head"] + LK["nod"] * lj(at(f)) for f in FRAMES})
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "location", 2, {f: LK["jump"] * lj(at(f)) for f in FRAMES})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: LARM["ux"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * LARM["uz"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: LARM["fx"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * LARM["fy"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: LK["brow"] for f in (1, 61)})

# the hands come down, the head and the chest stay a little back, the brows a little up
rest("laugh", {("head", "rotation_euler", 0): -0.08, ("chest", "rotation_euler", 0): -0.04, ("brow_L", "location", 1): 0.03, ("brow_R", "location", 1): 0.03})

# anger: both fists on the hips, the elbows out, the body leaning forward, the brows down; then the right
# foot taps the floor on the spot, four times in the 2 s of the loop, hips and chest answering each stamp. The
# foot is the IK target `ik_foot_R` (blend only: the export bakes the legs): it lifts (its local Z points
# down, so negative) and drops. The first tap is in the intro (34 frames).
AN = (1, 4, 10, 18, 26, 34)                      # start, a breath, the hands are on the hips, settle, settle, held
AK = dict(hips=0.05, spine=0.1, chest=0.15, neck=0.1, head=0.1, brow=0.5, eyes=-0.1)
AARM = dict(ux=-0.3, uz=-0.6, fx=-1.5, fy=1.2)   # the left arm; the right one is its mirror
def stamp(p, lift=0.09, toe=0.25):
    """The foot in a 15 frame tap: up in 5 frames, a frame at the top, down in 2, then it rests."""
    up = 0.0 if p > 7 else (p / 5) ** 2 * (3 - 2 * p / 5) if p <= 5 else 1.0 if p == 6 else 0.4
    return lift * up, toe * up
def stamp_keys(frames, first):
    lifts = {}
    for f in frames:
        p = (f - first) % 15 if f >= first else None
        lifts[f] = stamp(p) if p is not None else (0.0, 0.0)
    return lifts
AF = range(1, AN[-1] + 1)
tap_in = stamp_keys(AF, 19)
action("anger_in")
for bone in ("hips", "spine", "chest", "neck", "head"):
    key(bone, "rotation_euler", 0, intro(0, -0.1, AK[bone], 1.05, AN))
key("eyes_ctl", "location", 1, intro(0, 0, AK["eyes"], 1.0, AN))
key("ik_foot_R", "location", 2, {f: -tap_in[f][0] for f in AF})
key("ik_foot_R", "rotation_euler", 0, {f: -tap_in[f][1] for f in AF})
for k, o in SIDE.items():
    s_ = -o
    key(f"upper_arm_{k}", "rotation_euler", 0, intro(0, 0, AARM["ux"], 1.0, AN))
    key(f"upper_arm_{k}", "rotation_euler", 2, intro(0, 0, s_ * AARM["uz"], 1.0, AN))
    key(f"forearm_{k}", "rotation_euler", 0, intro(0, 0, AARM["fx"], 1.0, AN))
    key(f"forearm_{k}", "rotation_euler", 1, intro(0, 0, s_ * AARM["fy"], 1.0, AN))
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, -o * AK["brow"], 1.0, AN))     # a frown

action("anger_loop")
tap_loop = stamp_keys(FRAMES, 1)
for bone in ("spine", "neck"):
    key(bone, "rotation_euler", 0, {f: AK[bone] for f in (1, 61)})
key("hips", "rotation_euler", 0, {f: AK["hips"] for f in (1, 61)})
key("chest", "rotation_euler", 0, {f: AK["chest"] - breath(at(f), 0.01) for f in LOOP})
key("head", "rotation_euler", 0, {f: AK["head"] for f in (1, 61)})
key("eyes_ctl", "location", 1, {f: AK["eyes"] for f in (1, 61)})
key("ik_foot_R", "location", 2, {f: -tap_loop[f][0] for f in FRAMES})
key("ik_foot_R", "rotation_euler", 0, {f: -tap_loop[f][1] for f in FRAMES})
for k, o in SIDE.items():
    s_ = -o
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: AARM["ux"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * AARM["uz"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: AARM["fx"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * AARM["fy"] for f in (1, 61)})
    key(f"brow_{k}", "rotation_euler", 2, {f: -o * AK["brow"] for f in (1, 61)})

# the hands come off the hips, the head stays a little low and the brows a little down
rest("anger", {("head", "rotation_euler", 0): 0.08, ("chest", "rotation_euler", 0): 0.04, ("brow_L", "rotation_euler", 2): 0.15, ("brow_R", "rotation_euler", 2): -0.15})

# shy: the hands joined in front, low, the shoulders drawn in (forward and a little up), the head bowed, the
# eyes lowered, the feet turned in; then he sways gently from one foot to the other: the hips shift and roll, the
# chest and the head answer, the foot that is not carrying him lifts a hair. The sway begins in the intro
# (34 frames) and is on its phase when the loop starts.
SY = (1, 4, 10, 18, 26, 34)                      # start, a breath, the hands are there, settle, settle, held
SH = dict(hips=0.02, spine=0.05, chest=0.1, neck=0.1, head=0.15, clav=-0.75, shrug=0.035, fx=-1.2, fy=0.8,
          toe=0.3, eyes=-0.35, brow=0.25, browup=0.02, sway=0.03, roll=0.035, tilt=0.05, lift=0.015)
sy_amp = lambda f: 0.0 if f < 14 else min(1, (f - 14) / 10)
sy_swing = lambda f: sy_amp(f) * math.sin(tau * (f - 34) / 60)     # 0 at the end of the intro, like the loop's first frame
sy_in = dict(zip(SY, (0, 0.3, 1.0, 1.0, 1.0, 1.0)))       # the hands
sy_feet = dict(zip(SY, (0, 0, 0.5, 1.0, 1.0, 1.0)))       # the feet turn in after the hands
SF = range(1, SY[-1] + 1)
action("shy_in")
for bone in ("hips", "spine", "chest", "neck", "head"):
    key(bone, "rotation_euler", 0, {f: SH[bone] * sy_in[f] for f in SY})
key("hips", "location", 0, {f: SH["sway"] * sy_swing(f) for f in SF})
key("hips", "rotation_euler", 2, {f: -SH["roll"] * sy_swing(f) for f in SF})
key("chest", "rotation_euler", 2, {f: 0.6 * SH["roll"] * sy_swing(f) for f in SF})
key("head", "rotation_euler", 2, {f: SH["tilt"] * sy_swing(f) for f in SF})
key("ik_foot_R", "rotation_euler", 2, {f: -SH["toe"] * sy_feet[f] for f in SY})
key("ik_foot_L", "rotation_euler", 2, {f: SH["toe"] * sy_feet[f] for f in SY})
key("ik_foot_R", "location", 2, {f: -SH["lift"] * max(0.0, -sy_swing(f)) for f in SF})
key("ik_foot_L", "location", 2, {f: -SH["lift"] * max(0.0, sy_swing(f)) for f in SF})
key("eyes_ctl", "location", 1, intro(0, 0, SH["eyes"], 1.0, SY))
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, {f: s_ * SH["clav"] * sy_in[f] for f in SY})
    key(f"clavicle_{k}", "location", 2, {f: SH["shrug"] * sy_in[f] for f in SY})
    key(f"forearm_{k}", "rotation_euler", 0, {f: SH["fx"] * sy_in[f] for f in SY})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * SH["fy"] * sy_in[f] for f in SY})
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, o * SH["brow"], 1.0, SY))     # a little sad
    key(f"brow_{k}", "location", 1, intro(0, 0, SH["browup"], 1.0, SY))

action("shy_loop")
swing = lambda t: math.sin(tau * t)
for bone in ("spine", "neck"):
    key(bone, "rotation_euler", 0, {f: SH[bone] for f in (1, 61)})
key("hips", "rotation_euler", 0, {f: SH["hips"] for f in (1, 61)})
key("chest", "rotation_euler", 0, {f: SH["chest"] - breath(at(f), 0.01) for f in LOOP})
key("head", "rotation_euler", 0, {f: SH["head"] for f in (1, 61)})
key("hips", "location", 0, {f: SH["sway"] * swing(at(f)) for f in FRAMES})
key("hips", "rotation_euler", 2, {f: -SH["roll"] * swing(at(f)) for f in FRAMES})
key("chest", "rotation_euler", 2, {f: 0.6 * SH["roll"] * swing(at(f)) for f in FRAMES})
key("head", "rotation_euler", 2, {f: SH["tilt"] * swing(at(f)) for f in FRAMES})
key("ik_foot_R", "rotation_euler", 2, {f: -SH["toe"] for f in (1, 61)})
key("ik_foot_L", "rotation_euler", 2, {f: SH["toe"] for f in (1, 61)})
key("ik_foot_R", "location", 2, {f: -SH["lift"] * max(0.0, -swing(at(f))) for f in FRAMES})
key("ik_foot_L", "location", 2, {f: -SH["lift"] * max(0.0, swing(at(f))) for f in FRAMES})
key("eyes_ctl", "location", 1, {f: SH["eyes"] for f in (1, 61)})
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, {f: s_ * SH["clav"] for f in (1, 61)})
    key(f"clavicle_{k}", "location", 2, {f: SH["shrug"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: SH["fx"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * SH["fy"] for f in (1, 61)})
    key(f"brow_{k}", "rotation_euler", 2, {f: o * SH["brow"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: SH["browup"] for f in (1, 61)})

# the hands come apart, the head stays a little low, the eyes a little down
rest("shy", {("head", "rotation_euler", 0): 0.1, ("neck", "rotation_euler", 0): 0.04, ("eyes_ctl", "location", 1): -0.12, ("brow_L", "rotation_euler", 2): -0.1, ("brow_R", "rotation_euler", 2): 0.1})

# listen: the head turns to show the left ear to the student (the eyes stay on him), the left hand is raised
# beside that ear, cupped, the elbow out. The hand goes out to the side first, then up to the ear (not through
# the beard). The head is not tilted, not bowed, the brows are up: attentive, not embarrassed (a tilted head and a
# hand on the face read as a facepalm). Held, he nods gently, twice in the 2 s, to make the student go on, the
# hand following a little. The first nod is in the intro (34 frames), on the beat of the loop.
LS = (1, 4, 10, 18, 26, 34)                      # start, the hand out, the hand at the ear, the head turns, settle, held
LK2 = dict(yaw=-0.4, tilt=-0.1, nod=0.06, eyes=0.05, gaze=0.4, gaze_z=0.0, browup=0.06, clav=-0.4)   # gaze: the eye target is moved a little to the side, so that both eyes turn the same way (about 12 degrees) toward the student; more than that and one eye (the far one) swings 40 degrees and breaks
LARM2 = {  # the left arm, key by key: the elbow wide out, the forearm folded up
    "ux": {1: 0, 4: 0, 10: -0.2, 18: -0.22, 26: -0.19, 34: -0.2},
    "uz": {1: 0, 4: -0.9, 10: -1.8, 18: -1.82, 26: -1.79, 34: -1.8},
    "fx": {1: 0, 4: -0.2, 10: -0.6, 18: -0.62, 26: -0.59, 34: -0.6},
    "fy": {1: 0, 4: 0.0, 10: -0.8, 18: -0.8, 26: -0.8, 34: -0.8},
}
ls_arrive = dict(zip(LS, (0, 0, 0.35, 1.0, 1.0, 1.0)))      # the head turns after the hand is up
ls_nod_in = lambda f: 0.0 if f < 18 else min(1, (f - 18) / 8) * (1 - math.cos(tau * (f - 4) / 30)) / 2     # 0 at the end of the intro
ls_nod = lambda t: (1 - math.cos(tau * 2 * t)) / 2
LFR = range(1, LS[-1] + 1)
action("listen_in")
key("neck", "rotation_euler", 1, {f: LK2["yaw"] * 0.4 * ls_arrive[f] for f in LS})
key("head", "rotation_euler", 1, {f: LK2["yaw"] * 0.6 * ls_arrive[f] for f in LS})
key("neck", "rotation_euler", 2, {f: LK2["tilt"] * 0.4 * ls_arrive[f] for f in LS})
key("head", "rotation_euler", 2, {f: LK2["tilt"] * 0.6 * ls_arrive[f] for f in LS})
key("head", "rotation_euler", 0, {f: LK2["nod"] * ls_nod_in(f) for f in LFR})
key("eyes_ctl", "location", 0, {f: LK2["gaze"] * ls_arrive[f] for f in LS})
key("eyes_ctl", "location", 2, {f: LK2["gaze_z"] * ls_arrive[f] for f in LS})
key("eyes_ctl", "location", 1, intro(0, 0, LK2["eyes"], 1.0, LS))
key("clavicle_L", "rotation_euler", 2, {1: 0, 4: LK2["clav"] * 0.3, 10: LK2["clav"], 18: LK2["clav"], 26: LK2["clav"], 34: LK2["clav"]})
key("upper_arm_L", "rotation_euler", 0, LARM2["ux"])
key("upper_arm_L", "rotation_euler", 2, LARM2["uz"])
key("forearm_L", "rotation_euler", 0, {f: v + (0.04 * ls_nod_in(f) if f in LFR else 0) for f, v in LARM2["fx"].items()})
key("forearm_L", "rotation_euler", 1, LARM2["fy"])
for k, o in SIDE.items():
    key(f"brow_{k}", "location", 1, intro(0, 0, LK2["browup"], 1.0, LS))

action("listen_loop")
key("neck", "rotation_euler", 1, {f: LK2["yaw"] * 0.4 for f in (1, 61)})
key("head", "rotation_euler", 1, {f: LK2["yaw"] * 0.6 for f in (1, 61)})
key("neck", "rotation_euler", 2, {f: LK2["tilt"] * 0.4 for f in (1, 61)})
key("head", "rotation_euler", 2, {f: LK2["tilt"] * 0.6 for f in (1, 61)})
key("head", "rotation_euler", 0, {f: LK2["nod"] * ls_nod(at(f)) for f in FRAMES})
key("chest", "rotation_euler", 0, {f: -breath(at(f), 0.01) for f in LOOP})
key("eyes_ctl", "location", 0, {f: LK2["gaze"] for f in (1, 61)})
key("eyes_ctl", "location", 2, {f: LK2["gaze_z"] for f in (1, 61)})
key("eyes_ctl", "location", 1, {f: LK2["eyes"] for f in (1, 61)})
key("clavicle_L", "rotation_euler", 2, {f: LK2["clav"] for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 0, {f: LARM2["ux"][34] for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 2, {f: LARM2["uz"][34] for f in (1, 61)})
key("forearm_L", "rotation_euler", 0, {f: LARM2["fx"][34] + 0.04 * ls_nod(at(f)) for f in FRAMES})
key("forearm_L", "rotation_euler", 1, {f: LARM2["fy"][34] for f in (1, 61)})
for k, o in SIDE.items():
    key(f"brow_{k}", "location", 1, {f: LK2["browup"] for f in (1, 61)})

# the hand comes down, the head looks back a little to the front, the brows stay a little up
rest("listen", {("head", "rotation_euler", 1): -0.06, ("brow_L", "location", 1): 0.02, ("brow_R", "location", 1): 0.02})

# lecture: the left arm raised, the elbow out and the forearm up, as if he raised a finger (the hand is round: a
# fist): "now listen to me". A serious face: the brows down, the chin up. Held, the arm goes up and down in
# rhythm, four times in the 2 s, the head and the chest nodding on every beat, to punctuate a long moralizing
# speech. The first beat is in the intro (36 frames), on the beat of the loop.
LC = (1, 4, 10, 18, 26, 36)                      # start, the arm out, the arm up, settle, settle, held
LC_K = dict(ux=-0.2, uz=-2.3, fx=-0.4, fy=-0.7, pump=0.3, nod=0.04, chest=-0.05, head=-0.08, brow=0.35, browdown=-0.03)
lc_amp = lambda f: 0.0 if f < 21 else min(1, (f - 21) / 5)
lc_beat_in = lambda f: lc_amp(f) * (1 - math.cos(tau * (f - 21) / 15)) / 2      # 0 at the end of the intro, like the loop's first frame
lc_beat = lambda t: (1 - math.cos(tau * 4 * t)) / 2
LCF = range(1, LC[-1] + 1)
LC_ARM = {"ux": {1: 0, 4: 0, 10: LC_K["ux"], 36: LC_K["ux"]}, "uz": {1: 0, 4: -0.9, 10: LC_K["uz"], 18: LC_K["uz"] * 1.02, 36: LC_K["uz"]},
          "fx": {1: 0, 4: -0.2, 10: LC_K["fx"], 36: LC_K["fx"]}, "fy": {1: 0, 4: 0, 10: LC_K["fy"], 36: LC_K["fy"]}}
action("lecture_in")
key("upper_arm_L", "rotation_euler", 0, over(LC_ARM["ux"], lambda f: 0.0, LCF))
key("upper_arm_L", "rotation_euler", 2, over(LC_ARM["uz"], lambda f: LC_K["pump"] * lc_beat_in(f), LCF))
key("forearm_L", "rotation_euler", 0, over(LC_ARM["fx"], lambda f: 0.0, LCF))
key("forearm_L", "rotation_euler", 1, over(LC_ARM["fy"], lambda f: 0.0, LCF))
key("chest", "rotation_euler", 0, over({1: 0, 10: LC_K["chest"], 36: LC_K["chest"]}, lambda f: -LC_K["nod"] * 0.5 * lc_beat_in(f), LCF))
key("head", "rotation_euler", 0, over({1: 0, 10: LC_K["head"], 36: LC_K["head"]}, lambda f: LC_K["nod"] * lc_beat_in(f), LCF))
key("eyes_ctl", "location", 1, intro(0, 0, 0.05, 1.0, LC))
for k, o in SIDE.items():
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, -o * LC_K["brow"], 1.0, LC))     # a frown (the left brow turns the other way from the right one)
    key(f"brow_{k}", "location", 1, intro(0, 0, LC_K["browdown"], 1.0, LC))

action("lecture_loop")
key("upper_arm_L", "rotation_euler", 0, {f: LC_K["ux"] for f in (1, 61)})
key("upper_arm_L", "rotation_euler", 2, {f: LC_K["uz"] + LC_K["pump"] * lc_beat(at(f)) for f in FRAMES})
key("forearm_L", "rotation_euler", 0, {f: LC_K["fx"] for f in (1, 61)})
key("forearm_L", "rotation_euler", 1, {f: LC_K["fy"] for f in (1, 61)})
key("chest", "rotation_euler", 0, {f: LC_K["chest"] - LC_K["nod"] * 0.5 * lc_beat(at(f)) for f in FRAMES})
key("head", "rotation_euler", 0, {f: LC_K["head"] + LC_K["nod"] * lc_beat(at(f)) for f in FRAMES})
key("eyes_ctl", "location", 1, {f: 0.05 for f in (1, 61)})
for k, o in SIDE.items():
    key(f"brow_{k}", "rotation_euler", 2, {f: -o * LC_K["brow"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: LC_K["browdown"] for f in (1, 61)})

# the arm comes down, the chin stays a little up, a serious look stays
rest("lecture", {("head", "rotation_euler", 0): -0.06, ("brow_L", "rotation_euler", 2): 0.12, ("brow_R", "rotation_euler", 2): -0.12})

# shrug: "no idea": the shoulders go up to the ears (the clavicles are lifted, not scaled), the forearms are spread
# out to the sides, palms up, the brows up and a little worried. Held, the head tilts to one side and then to the
# other, once in the 2 s, slowly. The first tilt begins in the intro (34 frames).
SG = (1, 4, 10, 18, 26, 34)                      # start, a breath in, shoulders and hands are there, settle, settle, held
SG_K = dict(up=0.12, ux=-0.2, uz=-0.7, fx=-1.3, fy=-0.6, tilt=0.15, ntilt=0.06, brow=0.06, worry=0.3, head=0.03)
sg_rise = dict(zip(SG, (0, 0.4, 1.1, 1.0, 1.0, 1.0)))    # the shoulders: a little too high, then they settle
sg_hands = dict(zip(SG, (0, 0.3, 1.0, 1.0, 1.0, 1.0)))
sg_amp = lambda f: 0.0 if f < 18 else min(1, (f - 18) / 8)
sg_tilt_in = lambda f: sg_amp(f) * math.sin(tau * (f - 34) / 60)       # 0 at the end of the intro, like the loop's first frame
SGF = range(1, SG[-1] + 1)
action("shrug_in")
key("head", "rotation_euler", 2, {f: SG_K["tilt"] * sg_tilt_in(f) for f in SGF})
key("neck", "rotation_euler", 2, {f: SG_K["ntilt"] * sg_tilt_in(f) for f in SGF})
key("head", "rotation_euler", 0, {f: SG_K["head"] * sg_hands[f] for f in SG})
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "location", 2, {f: SG_K["up"] * sg_rise[f] for f in SG})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: SG_K["ux"] * sg_hands[f] for f in SG})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * SG_K["uz"] * sg_hands[f] for f in SG})
    key(f"forearm_{k}", "rotation_euler", 0, {f: SG_K["fx"] * sg_hands[f] for f in SG})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * SG_K["fy"] * sg_hands[f] for f in SG})
    key(f"brow_{k}", "location", 1, intro(0, 0, SG_K["brow"], 1.0, SG))
    key(f"brow_{k}", "rotation_euler", 2, intro(0, 0, o * SG_K["worry"], 1.0, SG))      # inner ends up: worried

action("shrug_loop")
sg_tilt = lambda t: math.sin(tau * t)
key("head", "rotation_euler", 2, {f: SG_K["tilt"] * sg_tilt(at(f)) for f in FRAMES})
key("neck", "rotation_euler", 2, {f: SG_K["ntilt"] * sg_tilt(at(f)) for f in FRAMES})
key("head", "rotation_euler", 0, {f: SG_K["head"] for f in (1, 61)})
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "location", 2, {f: SG_K["up"] + 0.005 * math.sin(tau * 2 * at(f)) for f in FRAMES})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: SG_K["ux"] for f in (1, 61)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * SG_K["uz"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: SG_K["fx"] for f in (1, 61)})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * SG_K["fy"] for f in (1, 61)})
    key(f"brow_{k}", "location", 1, {f: SG_K["brow"] for f in (1, 61)})
    key(f"brow_{k}", "rotation_euler", 2, {f: o * SG_K["worry"] for f in (1, 61)})

# the shoulders drop, the brows stay a little up and worried
rest("shrug", {("brow_L", "location", 1): 0.03, ("brow_R", "location", 1): 0.03, ("brow_L", "rotation_euler", 2): -0.1, ("brow_R", "rotation_euler", 2): 0.1})

# sleep: the arms fall and hang, the head drops onto the chest, then he dozes standing up: the head sinks slowly
# and comes back up with a jerk, as if he woke with a start (the brows and the shoulders jump), over and over.
# The eyes are lowered (the lids are the page's, for the blink). Slow: the intro takes 2.6 s and the loop is one
# doze of 4 s (a 2.9 s sink, a 0.33 s lift, then he settles), and begins where the intro ends.
SLK = dict(rest=0.12, low=0.55, over=0.0, hips=0.03, spine=0.1, chest=0.15, neck=0.5, eyes=-0.45, brow=-0.03, jolt=0.05, shoulder=0.012, arm_ux=-0.3, arm_out=0.2, clav=-0.15)
SL_IN = 78                                       # frames of the intro
SL_N = 120                                       # frames of the loop (4 s): keyed 1 to 121
sl_ease = lambda x: (lambda t: t * t * (3 - 2 * t))(min(1, max(0, x)))
def sl_head_in(f):
    if f <= 16:
        return SLK["low"] * 1.08 * sl_ease((f - 1) / 15)                                  # the head drops
    if f <= 26:
        return SLK["low"] * (1.08 - 0.08 * sl_ease((f - 16) / 10))                        # and settles
    if f <= 50:
        return SLK["low"] + 0.04 * (f - 26) / 24                                          # a little lower, slowly
    if f <= 60:
        return (SLK["low"] + 0.04) + (SLK["over"] - SLK["low"] - 0.04) * sl_ease((f - 50) / 10)     # the jerk: up, in a third of a second
    return SLK["over"] + (SLK["rest"] - SLK["over"]) * sl_ease((f - 60) / 18)             # and settles where the loop starts
def sl_head_loop(f):
    if f <= 89:
        return SLK["rest"] + (SLK["low"] - SLK["rest"]) * ((f - 1) / 88) ** 1.7           # the slow sink
    if f <= 99:
        return SLK["low"] + (SLK["over"] - SLK["low"]) * sl_ease((f - 89) / 10)           # the jerk
    return SLK["over"] + (SLK["rest"] - SLK["over"]) * sl_ease((f - 99) / 22)             # settles to the start
sl_jolt_in = lambda f: sl_ease((f - 50) / 5) * (1 - sl_ease((f - 60) / 18)) if 50 <= f <= 78 else 0.0
sl_jolt_loop = lambda f: sl_ease((f - 89) / 5) * (1 - sl_ease((f - 99) / 22)) if f >= 89 else 0.0
SLF = range(1, SL_IN + 1)
SLL = range(1, SL_N + 2)
def sl_body(head):
    return dict(neck=SLK["neck"] * head, chest=SLK["chest"] + 0.25 * (head - SLK["rest"]), spine=SLK["spine"] + 0.12 * (head - SLK["rest"]))
action("sleep_in")
sl_arms = lambda f: sl_ease((f - 1) / 14)
key("head", "rotation_euler", 0, {f: sl_head_in(f) for f in SLF})
key("neck", "rotation_euler", 0, {f: sl_body(sl_head_in(f))["neck"] for f in SLF})
key("chest", "rotation_euler", 0, {f: sl_body(sl_head_in(f))["chest"] * min(1, f / 16) for f in SLF})
key("spine", "rotation_euler", 0, {f: sl_body(sl_head_in(f))["spine"] * min(1, f / 16) for f in SLF})
key("hips", "rotation_euler", 0, {f: SLK["hips"] * min(1, f / 16) for f in SLF})
key("eyes_ctl", "location", 1, {f: SLK["eyes"] * sl_ease((f - 1) / 14) for f in SLF})
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, {f: SLK["clav"] * sl_arms(f) for f in SLF})
    key(f"clavicle_{k}", "location", 2, {f: SLK["shoulder"] * sl_jolt_in(f) for f in SLF})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: SLK["arm_ux"] * sl_arms(f) for f in SLF})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: o * SLK["arm_out"] * sl_arms(f) for f in SLF})
    key(f"brow_{k}", "location", 1, {f: SLK["brow"] * sl_ease((f - 1) / 14) + SLK["jolt"] * sl_jolt_in(f) for f in SLF})

action("sleep_loop")
key("head", "rotation_euler", 0, {f: sl_head_loop(f) for f in SLL})
key("neck", "rotation_euler", 0, {f: sl_body(sl_head_loop(f))["neck"] for f in SLL})
key("chest", "rotation_euler", 0, {f: sl_body(sl_head_loop(f))["chest"] for f in SLL})
key("spine", "rotation_euler", 0, {f: sl_body(sl_head_loop(f))["spine"] for f in SLL})
key("hips", "rotation_euler", 0, {f: SLK["hips"] for f in (1, SL_N + 1)})
key("eyes_ctl", "location", 1, {f: SLK["eyes"] for f in (1, SL_N + 1)})
for k, o in SIDE.items():
    key(f"clavicle_{k}", "rotation_euler", 0, {f: SLK["clav"] for f in (1, SL_N + 1)})
    key(f"clavicle_{k}", "location", 2, {f: SLK["shoulder"] * sl_jolt_loop(f) for f in SLL})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: SLK["arm_ux"] for f in (1, SL_N + 1)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: o * SLK["arm_out"] for f in (1, SL_N + 1)})
    key(f"brow_{k}", "location", 1, {f: SLK["brow"] + SLK["jolt"] * sl_jolt_loop(f) for f in SLL})

# the head comes up and the arms come back, the eyes a little heavy
rest("sleep", {("head", "rotation_euler", 0): 0.05, ("eyes_ctl", "location", 1): -0.1, ("brow_L", "location", 1): -0.02, ("brow_R", "location", 1): -0.02})

# read: the only reaction that has the book. It comes out of the hand it hangs from and is held open in front of
# the belly, in both hands (below the beard, which hangs over the chest): the book is turned to face him, its top
# leaned toward his eyes, the spine on the side like a real book, so that the cover opens sideways (hinged at the
# top, it opened over the top, in front of the face). He reads, the head bowed, sweeping left and right (three lines in the
# 4 s of the loop, the eyes with the head), and once in the loop the left hand flicks and a leaf turns (the leaf
# goes back at once: it is the next one). The page and the cover are the keys `page` and `open` of book_ctl.
RD_IN = 50
RD_N = 120                                       # frames of the loop (4 s): keyed 1 to 121
RD = dict(cz=-0.45, ux=-0.3, uz=0.0, fx=-1.2, fy=0.4, book=(0.547, -2.425, -0.861), bookloc=(-0.033, 0.207, -0.169), bow=0.25, sweep=0.12, nsweep=0.04, gaze=0.12, eyes=-0.3, brow=0.2, flick=0.35)
rd_ph = lambda f, a, b: sl_ease((f - a) / (b - a))
def key_prop(name, frames):
    ctl = pb["book_ctl"]
    for f, v in frames.items():
        ctl[name] = float(v)      # a Python int here makes the property (and its curve) an integer: the page would jump instead of turning
        ctl.keyframe_insert(f'["{name}"]', frame=f)
    ctl[name] = 0.0
rd_sweep_in = lambda f: min(1, max(0, (f - 26) / 10)) * math.sin(tau * (f - RD_IN) / 40)     # 0 at the end of the intro, like the loop's first frame
RIF = range(1, RD_IN + 1)
RLF = range(1, RD_N + 2)
action("read_in")
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, {f: s_ * RD["cz"] * rd_ph(f, 1, 30) for f in RIF})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: RD["ux"] * rd_ph(f, 1, 30) for f in RIF})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * RD["uz"] * rd_ph(f, 1, 30) for f in RIF})
    key(f"forearm_{k}", "rotation_euler", 0, {f: RD["fx"] * rd_ph(f, 1, 30) for f in RIF})
    key(f"forearm_{k}", "rotation_euler", 1, {f: s_ * RD["fy"] * rd_ph(f, 1, 30) for f in RIF})
    key(f"brow_{k}", "rotation_euler", 2, {f: -o * RD["brow"] * rd_ph(f, 8, 30) for f in RIF})
# the book turns to its place by the shortest way: the angles are not blended one by one (that sent it round the
# long way, nearly a full turn) but the rotation is, as a quaternion, and written back as angles frame by frame
from mathutils import Euler, Quaternion
rd_target = Euler(RD["book"], "XYZ").to_quaternion()
rd_prev = Euler((0, 0, 0), "XYZ")
rd_book = {}
for f in RIF:
    rd_prev = Quaternion().slerp(rd_target, rd_ph(f, 6, 34)).to_euler("XYZ", rd_prev)
    rd_book[f] = rd_prev.copy()
for i in range(3):
    key("book", "rotation_euler", i, {f: rd_book[f][i] for f in RIF})
for i in range(3):
    key("book", "location", i, {f: RD["bookloc"][i] * rd_ph(f, 6, 34) for f in RIF})      # placed by hand in Blender: in front of the hands, tilted toward him
key("neck", "rotation_euler", 0, {f: RD["bow"] * 0.4 * rd_ph(f, 10, 40) for f in RIF})
key("head", "rotation_euler", 0, {f: RD["bow"] * 0.6 * rd_ph(f, 10, 40) for f in RIF})
key("neck", "rotation_euler", 1, {f: RD["nsweep"] * rd_sweep_in(f) for f in RIF})
key("head", "rotation_euler", 1, {f: RD["sweep"] * rd_sweep_in(f) for f in RIF})
key("eyes_ctl", "location", 0, {f: RD["gaze"] * rd_sweep_in(f) for f in RIF})
key("eyes_ctl", "location", 1, {f: RD["eyes"] * rd_ph(f, 8, 30) for f in RIF})
key("spine", "rotation_euler", 0, {f: 0.05 * rd_ph(f, 1, 30) for f in RIF})
key("chest", "rotation_euler", 0, {f: 0.1 * rd_ph(f, 1, 30) for f in RIF})
key_prop("open", {f: rd_ph(f, 24, 46) for f in RIF})

action("read_loop")
rd_flick = lambda f: 0.0 if f < 80 else rd_ph(f, 80, 85) * (1 - rd_ph(f, 88, 98))
rd_leaf = lambda f: 0.0 if f < 84 else (rd_ph(f, 84, 89) if f <= 100 else 1 - rd_ph(f, 100, 103))
for k, o in SIDE.items():
    s_ = -o
    key(f"clavicle_{k}", "rotation_euler", 2, {f: s_ * RD["cz"] for f in (1, RD_N + 1)})
    key(f"upper_arm_{k}", "rotation_euler", 0, {f: RD["ux"] for f in (1, RD_N + 1)})
    key(f"upper_arm_{k}", "rotation_euler", 2, {f: s_ * RD["uz"] for f in (1, RD_N + 1)})
    key(f"forearm_{k}", "rotation_euler", 0, {f: RD["fx"] for f in (1, RD_N + 1)})
    key(f"brow_{k}", "rotation_euler", 2, {f: -o * RD["brow"] for f in (1, RD_N + 1)})
key("forearm_R", "rotation_euler", 1, {f: -RD["fy"] for f in (1, RD_N + 1)})
key("forearm_L", "rotation_euler", 1, {f: RD["fy"] + RD["flick"] * rd_flick(f) for f in RLF})
for i in range(3):
    key("book", "rotation_euler", i, {f: rd_book[RD_IN][i] for f in (1, RD_N + 1)})
for i in range(3):
    key("book", "location", i, {f: RD["bookloc"][i] for f in (1, RD_N + 1)})
key("neck", "rotation_euler", 0, {f: RD["bow"] * 0.4 for f in (1, RD_N + 1)})
key("head", "rotation_euler", 0, {f: RD["bow"] * 0.6 for f in (1, RD_N + 1)})
key("neck", "rotation_euler", 1, {f: RD["nsweep"] * math.sin(tau * (f - 1) / 40) for f in RLF})
key("head", "rotation_euler", 1, {f: RD["sweep"] * math.sin(tau * (f - 1) / 40) for f in RLF})
key("eyes_ctl", "location", 0, {f: RD["gaze"] * math.sin(tau * (f - 1) / 40) for f in RLF})
key("eyes_ctl", "location", 1, {f: RD["eyes"] for f in (1, RD_N + 1)})
key("spine", "rotation_euler", 0, {f: 0.05 for f in (1, RD_N + 1)})
key("chest", "rotation_euler", 0, {f: 0.1 - breath((f - 1) / 120, 0.01) for f in RLF})
key_prop("open", {f: 1.0 for f in (1, RD_N + 1)})
key_prop("page", {f: rd_leaf(f) for f in RLF})

# the book closes and goes back to the hand, the head stays a little low
rest("read", {("head", "rotation_euler", 0): 0.1, ("eyes_ctl", "location", 1): -0.1})

REACTIONS = ("despair", "eureka", "proud", "think", "applause", "no", "yes", "shock", "panic", "cheer", "facepalm", "dizzy", "laugh", "anger", "shy", "listen", "lecture", "shrug", "sleep", "read")

# the book is part of the animation: a reaction that does not use it takes the `book` bone (cover and leaf
# are its children) down to nothing in 3 frames at its start; the `_rest` gives it back in 3 frames. A reaction
# that holds the book lists itself in WITH_BOOK. (mascot3d.js does not blend the scale of a clip with the
# idle: the book is gone as soon as the reaction starts; aristotle_panel.py does the same with `book_hide`.)
WITH_BOOK = {"read"}
GONE = 0.001
HIDE = 3                                          # frames
def book_keys(a, frames):
    rig.animation_data.action = a
    for i in range(3):
        for f, v in frames.items():
            pb["book"].scale[i] = v
            pb["book"].keyframe_insert("scale", index=i, frame=f)
    reset_pose()
for r in REACTIONS:
    if r in WITH_BOOK:
        continue
    for part in ("in", "loop", "rest"):
        a = bpy.data.actions[f"{r}_{part}"]
        a0, a1 = a.frame_range
        # _in takes the book away, _loop keeps it away, _rest gives it back in the 3 first frames
        keys = {"in": {a0: 1.0, a0 + HIDE: GONE, a1: GONE}, "loop": {a0: GONE, a1: GONE}, "rest": {a0: GONE, a0 + HIDE: 1.0, a1: 1.0}}
        book_keys(a, keys[part])
# for the panel: the same 3 frames each way, on tracks of their own
book_keys(action("book_hide"), {1: 1.0, 1 + HIDE: GONE})
book_keys(action("book_show"), {1: GONE, 1 + HIDE: 1.0})

# the cover and the leaf are driven by book_ctl: an action that does not key them would bake whatever value the
# property was left at (the end of `read`: the cover wide open), so every such action keys them shut
def action_curves(a):
    return a.fcurves if hasattr(a, "fcurves") else [fc for l in a.layers for st in l.strips for cb in st.channelbags for fc in cb.fcurves]
for a in [bpy.data.actions[n] for n in ("idle",) + tuple(f"{r}_{p}" for r in REACTIONS for p in ("in", "loop", "rest"))]:
    if any("book_ctl" in fc.data_path for fc in action_curves(a)):
        continue
    rig.animation_data.action = a
    a0, a1 = a.frame_range
    for name in ("open", "page"):
        for f in (a0, a1):
            pb["book_ctl"][name] = 0.0
            pb["book_ctl"].keyframe_insert(f'["{name}"]', frame=f)
    reset_pose()

# smooth curves: auto handles flatten nothing at the extremes, so the motion does not stop and start at each key
for n in [f"{r}_{p}" for r in REACTIONS for p in ("in", "loop", "rest")]:
    a = bpy.data.actions[n]
    fcs = a.fcurves if hasattr(a, "fcurves") else [fc for l in a.layers for st in l.strips for cb in st.channelbags for fc in cb.fcurves]
    for fc in fcs:
        if "book_ctl" in fc.data_path:               # the page and the cover are keyed every frame: leave them as they are
            continue
        if fc.data_path.endswith(".scale"):          # the book: straight, it must never overshoot below nothing
            for kp in fc.keyframe_points:
                kp.interpolation = "LINEAR"
            continue
        for kp in fc.keyframe_points:
            kp.interpolation = "BEZIER"
            kp.handle_left_type = kp.handle_right_type = "AUTO"
        fc.update()

# every action is a track of the NLA, which is what the glb export reads; the rig itself is left at rest
ad = rig.animation_data
for a in [bpy.data.actions[n] for n in ("idle",) + tuple(f"{r}_{p}" for r in REACTIONS for p in ("in", "loop", "rest"))]:
    tr = ad.nla_tracks.new()
    tr.name = a.name
    st = tr.strips.new(a.name, 1, a)
    try:
        st.action_slot = a.slots[0]
    except Exception as e:
        print("slot:", e)
ad.action = None
reset_pose()

# ---- the camera of the page (web/assets/mascot/stage.js), to see the animation as the site shows it ----
# three.js: PerspectiveCamera(fov 24 vertical) at (0, 2.7, 13) looking at (0, 2.3, 0), the model
# scaled so that it is 4.6 high with its feet on y=0, and turned 0.28 rad about the vertical by
# mascot3d.js. Here the model stays put and the camera orbits the other way. The page's box is 2:3.
zs = [v.co.z for o in col.objects if o.type == "MESH" for v in o.data.vertices]
z0, k = min(zs), 4.6 / (max(zs) - min(zs))
for n in ("Camera", "ThreeCam", "ThreeStage", "ThreeTarget"):
    o = bpy.data.objects.get(n)
    if o:
        bpy.data.objects.remove(o, do_unlink=True)
stage = bpy.data.objects.new("ThreeStage", None)
stage.rotation_euler = (0, 0, -0.28)
target = bpy.data.objects.new("ThreeTarget", None)
target.parent = stage
target.location = (0, 0, 2.3 / k + z0)
cdata = bpy.data.cameras.new("ThreeCam")
cdata.sensor_fit = "VERTICAL"
cdata.angle_y = math.radians(24)
cdata.clip_start, cdata.clip_end = 0.1, 200
cam = bpy.data.objects.new("ThreeCam", cdata)
cam.parent = stage
cam.location = (0, -13 / k, 2.7 / k + z0)
track = cam.constraints.new("TRACK_TO")
track.target, track.track_axis, track.up_axis = target, "TRACK_NEGATIVE_Z", "UP_Y"
for o in (stage, target, cam):
    bpy.context.scene.collection.objects.link(o)
sc.camera = cam
sc.render.resolution_x, sc.render.resolution_y, sc.render.resolution_percentage = 800, 1200, 100
# ---- the panel (aristotle_panel.py): stored in the .blend, and registered now ----
panel_src = open(os.path.join(HERE, "aristotle_panel.py")).read()
txt = bpy.data.texts.get("aristotle_panel.py") or bpy.data.texts.new("aristotle_panel.py")
txt.clear()
txt.write(panel_src)
txt.use_module = True      # registered when the file opens, if Blender runs scripts on load
exec(compile(panel_src, "aristotle_panel.py", "exec"), {"__name__": "aristotle_panel"})

# ---- save and export --------------------------------------------------------------------------
cube = bpy.data.objects.get("Cube")
if cube:
    bpy.data.objects.remove(cube, do_unlink=True)

bpy.ops.object.select_all(action="DESELECT")
for o in col.objects:
    o.select_set(True)
bpy.context.view_layer.objects.active = rig
bpy.ops.export_scene.gltf(filepath=OUT, export_format="GLB", use_selection=True, export_apply=False,
                          export_skins=True, export_def_bones=True, export_animations=True, export_animation_mode='NLA_TRACKS', export_force_sampling=True, export_anim_slide_to_zero=True,
                          export_extras=True, export_cameras=False, export_lights=False, export_yup=True,
                          export_normals=True)

# The export plays every track, which leaves the pose where the last one ended. Back to rest, with only
# the idle on (to see a reaction, solo its track in the NLA editor), then save.
for t in rig.animation_data.nla_tracks:
    t.mute = t.name != "idle"
reset_pose()
sc.frame_set(1)
bpy.ops.wm.save_as_mainfile(filepath=BLEND)
print("objects", len(col.objects), "->", OUT, "and", BLEND)
