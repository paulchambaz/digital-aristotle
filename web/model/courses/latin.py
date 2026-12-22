# The emblem of Latin: a volumen, rolled on its wooden rod and tied with a red ribbon.
#   blender --background --python web/model/courses/latin.py
import math, os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from emblem import Emblem

e = Emblem("latin")
paper = e.material("paper", "#f6ecd2", rough=0.9, sub=0.2)
ribbon = e.material("ribbon", "#d0583f", rough=0.5)
wood = e.material("wood", "#9a6238", rough=0.6)

L = 2.0  # half the length of the roll, whose radius is 1

# the roll, its edges just softened
e.turned("roll", paper, [(-L, 0), (-L, 0.985), (-L + 0.015, 1), (L - 0.015, 1), (L, 0.985), (L, 0)])
# the rod: at each end a disc, then a knob
for s, k in ((1, "R"), (-1, "L")):
    e.turned(f"disc-{k}", wood, [(s * (L - 0.05), 0), (s * (L - 0.05), 0.8), (s * (L + 0.145), 0.8), (s * (L + 0.165), 0.78), (s * (L + 0.165), 0)])
    e.blob(f"knob-{k}", wood, (s * (L + 0.26), 0, 0), (0.46, 0.56, 0.56))

# the ribbon: a flat band around the roll, and its bow in front
B = -0.08
e.turned("band", ribbon, [(B - 0.285, 0.98), (B - 0.285, 1.04), (B - 0.265, 1.06), (B + 0.265, 1.06), (B + 0.285, 1.04), (B + 0.285, 0.98)], closed=True)
e.blob("bow-L", ribbon, (B - 0.685, -1.085, -0.275), (0.62, 0.16, 0.418), (0, math.radians(-17), 0))
e.blob("bow-R", ribbon, (B + 0.66, -1.12, -0.26), (0.665, 0.23, 0.365), (0, math.radians(25), 0))
e.blob("knot", ribbon, (B + 0.04, -1.21, -0.45), (0.262, 0.262, 0.262))

e.export(turn=(1.2, -1.9, -34))
