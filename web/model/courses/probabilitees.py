# The emblem of probability: two dice, one ivory and one red, as they fell.
#   blender --background --python web/model/courses/probabilitees.py
import math, os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from emblem import Emblem
from mathutils import Euler, Vector

e = Emblem("probabilitees")
ivory = e.material("ivory", "#f6ecd2", rough=0.6, sub=0.2)
red = e.material("red", "#d0583f", rough=0.5)
dark = e.material("dark", "#4b3427", rough=0.8)

G = 0.27  # from the middle of a face to its pips, for a die of side 1
PIPS = {
    1: [(0, 0)], 2: [(-G, G), (G, -G)], 3: [(-G, G), (0, 0), (G, -G)],
    4: [(-G, -G), (-G, G), (G, -G), (G, G)], 5: [(-G, -G), (-G, G), (0, 0), (G, -G), (G, G)],
    6: [(-G, -G), (-G, 0), (-G, G), (G, -G), (G, 0), (G, G)],
}


def die(name, mat, ink, at, side, rot, front, right, top):
    """front, right, top: the numbers seen; the opposite faces make 7 with them."""
    rot = [math.radians(a) for a in rot]
    e.box(name, mat, at, (side,) * 3, rot, round=0.17 * side)
    R = Euler(rot).to_matrix()
    X, Y, Z = Vector((1, 0, 0)), Vector((0, 1, 0)), Vector((0, 0, 1))
    for n, out, u, v in ((front, -Y, X, Z), (7 - front, Y, X, Z), (right, X, Y, Z), (7 - right, -X, Y, Z), (top, Z, X, Y), (7 - top, -Z, X, Y)):
        for i, (a, b) in enumerate(PIPS[n]):
            r = 0.15 if n == 1 else 0.105
            radii = [side * (0.02 if abs(c) > 0.5 else r) for c in out]
            e.blob(f"{name}-{n}-{i}", ink, Vector(at) + R @ (out * 0.5 + u * a + v * b) * side, radii, rot, seg=(20, 10))


# both stand on the same ground, seen from a little above
die("big", ivory, dark, (-0.6, 0.35, 0.95), 1.9, (0, 0, -36), 5, 3, 1)
die("small", red, ivory, (0.95, -0.65, 0.65), 1.3, (0, 0, -62), 2, 4, 6)

e.export(turn=(27, 0, 0))
