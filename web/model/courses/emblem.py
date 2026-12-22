# What every course emblem is made with: simple closed shapes, each with a named material, exported to
# <name>.glb next to this file, to be put in the folder of the
# course as icon.glb. The page (web/assets/emblem/emblem.js) reads the colours from the
# file and draws it with the cel pipeline of the mascot, so a .glb is all a course needs.
#
# Z is up and the viewer is at -Y, as for Aristotle. What is seen at rest is the emblem as exported:
# turn it with `turn` in export(). Its size does not matter, the page frames it.
import bpy, bmesh, math, os
from mathutils import Euler, Matrix, Vector

HERE = os.path.dirname(os.path.abspath(__file__))


def _lin(c):
    return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4


class Emblem:
    def __init__(self, name):
        bpy.ops.wm.read_factory_settings(use_empty=True)
        self.name = name
        self.root = bpy.data.objects.new("Emblem", None)
        bpy.context.scene.collection.objects.link(self.root)

    def material(self, name, color, rough=0.7, metal=0.0, sub=0.0, unlit=False):
        """color is "#rrggbb"; sub is the warm rim where the shadow begins (skin 1, paper 0.2)."""
        m = bpy.data.materials.new(name)
        m.use_nodes = True
        b = next(n for n in m.node_tree.nodes if n.type == "BSDF_PRINCIPLED")
        rgb = [_lin(int(color[i:i + 2], 16) / 255) for i in (1, 3, 5)]
        b.inputs["Base Color"].default_value = (*rgb, 1)
        b.inputs["Roughness"].default_value = rough
        b.inputs["Metallic"].default_value = metal
        m["sub"], m["unlit"] = float(sub), int(unlit)
        return m

    def _add(self, name, mat, bm):
        bmesh.ops.recalc_face_normals(bm, faces=list(bm.faces))
        me = bpy.data.meshes.new(name)
        bm.to_mesh(me)
        bm.free()
        me.materials.append(mat)
        me.shade_smooth()
        me.set_sharp_from_angle(angle=math.radians(40))
        ob = bpy.data.objects.new(name, me)
        bpy.context.scene.collection.objects.link(ob)
        ob.parent = self.root
        return ob

    def blob(self, name, mat, at, radii, rot=(0, 0, 0), seg=(40, 24)):
        """An ellipsoid."""
        bm = bmesh.new()
        M = Matrix.Translation(Vector(at)) @ Euler(rot).to_matrix().to_4x4() @ Matrix.Diagonal((*radii, 1))
        bmesh.ops.create_uvsphere(bm, u_segments=seg[0], v_segments=seg[1], radius=1, matrix=M)
        return self._add(name, mat, bm)

    def box(self, name, mat, at, size, rot=(0, 0, 0), round=0.1):
        """A box with round edges."""
        bm = bmesh.new()
        bmesh.ops.create_cube(bm, size=1, matrix=Matrix.Diagonal((*size, 1)))
        bmesh.ops.bevel(bm, geom=list(bm.edges), offset=round, segments=5, profile=0.5, affect="EDGES")
        bm.transform(Matrix.Translation(Vector(at)) @ Euler(rot).to_matrix().to_4x4())
        return self._add(name, mat, bm)

    def turned(self, name, mat, profile, sides=72, closed=False):
        """A shape turned about the X axis. profile: [(x, radius), ...]; closed joins its two ends (a ring)."""
        bm = bmesh.new()
        rows = []
        for x, r in profile:
            n = 1 if r < 1e-6 else sides
            rows.append([bm.verts.new((x, r * math.cos(2 * math.pi * i / sides), r * math.sin(2 * math.pi * i / sides))) for i in range(n)])
        for a, b in list(zip(rows, rows[1:])) + ([(rows[-1], rows[0])] if closed else []):
            for i in range(sides):
                j = (i + 1) % sides
                quad = [a[i % len(a)], a[j % len(a)], b[j % len(b)], b[i % len(b)]]
                bm.faces.new(list(dict.fromkeys(quad)))
        return self._add(name, mat, bm)

    def export(self, turn=(0, 0, 0)):
        """turn: how the emblem is held at rest, in degrees about X, Y and Z."""
        self.root.rotation_euler = [math.radians(a) for a in turn]
        out = os.path.join(HERE, self.name + ".glb")
        bpy.ops.export_scene.gltf(filepath=out, export_format="GLB", export_extras=True, export_texcoords=False,
                                  export_animations=False, export_yup=True)
        bpy.ops.wm.save_as_mainfile(filepath=os.path.join(HERE, self.name + ".blend"))
        print("emblem ->", out, os.path.getsize(out), "bytes")

    def preview(self):
        """After export: <name>.png as the page frames it at rest, and <name>-dos.png from behind. The
        colours and the light are close to those of the page, which adds the outline and flat shadows."""
        scene = bpy.context.scene
        bpy.context.view_layer.update()
        pts = [o.matrix_world @ v.co for o in scene.objects if o.type == "MESH" for v in o.data.vertices]
        mid = Vector([(min(p[i] for p in pts) + max(p[i] for p in pts)) / 2 for i in range(3)])
        far = 22 * max((p - mid).length for p in pts) / 2.68  # the camera of emblem.js
        cam = bpy.data.objects.new("Camera", bpy.data.cameras.new("Camera"))
        cam.data.angle = math.radians(14.3)
        cam.data.clip_end = far * 3
        sun = bpy.data.objects.new("Sun", bpy.data.lights.new("Sun", "SUN"))
        sun.data.energy = 2.6
        for o in (cam, sun):
            scene.collection.objects.link(o)
        scene.camera = cam
        scene.world = bpy.data.worlds.new("World")
        scene.world.use_nodes = True
        scene.world.node_tree.nodes["Background"].inputs[0].default_value = (0.85, 0.75, 0.8, 1)
        scene.world.node_tree.nodes["Background"].inputs[1].default_value = 0.45
        scene.render.engine = "CYCLES"  # on the processor: a server has no screen
        scene.cycles.device = "CPU"
        scene.cycles.samples = 24
        scene.cycles.use_denoising = False
        scene.view_settings.view_transform = "Standard"
        scene.render.film_transparent = False
        scene.render.resolution_x = scene.render.resolution_y = 448
        for suffix, a in (("", 0), ("-dos", math.pi)):
            R = Matrix.Rotation(a, 3, "Z")
            cam.location = mid + R @ Vector((0, -far, 0))
            cam.rotation_euler = (R @ Euler((math.pi / 2, 0, 0)).to_matrix()).to_euler()
            sun.rotation_euler = (R @ Vector((0.55, 0.55, -0.7))).to_track_quat("-Z", "Y").to_euler()
            scene.render.filepath = os.path.join(HERE, self.name + suffix + ".png")
            bpy.ops.render.render(write_still=True)
