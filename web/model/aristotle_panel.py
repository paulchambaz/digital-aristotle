# A small panel for Aristotle's animations: View3D > sidebar (N) > "Aristotle".
# One button per animation. A reaction plays the way the page plays it, on top of the idle: `<name>_in`
# once (0.6 s blend in), `<name>_loop` three times, then `<name>_rest` (the idle with a mood), mixed in
# over 0.5 s.
#
# aristotle.py stores this file in the .blend (Text "aristotle_panel.py", Register on): if Blender
# does not run scripts on load, open it in the Text Editor and press Alt+P once.
import bpy

RIG = "Rig"
PREVIEW = "preview"       # the NLA tracks this panel makes, and removes
BLEND = 18                # frames: 0.6 s at 30 fps, like FADE_IN in mascot3d.js
SETTLE = 15               # frames: 0.5 s, like SETTLE in mascot3d.js
LOOPS = 1                 # like LOOPS in mascot3d.js
WITH_BOOK = {"read"}      # the reactions that keep the book (like WITH_BOOK in aristotle.py)


def rig():
    return bpy.data.objects.get(RIG)


def names():
    """The reactions: every action that ends with _loop."""
    return sorted(a.name[:-5] for a in bpy.data.actions if a.name.endswith("_loop"))


def clear(ad):
    for t in [t for t in ad.nla_tracks if t.name.startswith(PREVIEW)]:
        ad.nla_tracks.remove(t)


def strip(track, action, start, **kw):
    s = track.strips.new(action.name, int(start), action)
    try:
        s.action_slot = action.slots[0]
    except Exception:
        pass
    s.extrapolation = "NOTHING"
    for k, v in kw.items():
        setattr(s, k, v)
    return s


def show_only_preview(ad, on):
    """The tracks of the export are muted while a preview plays, and put back after."""
    for t in ad.nla_tracks:
        if not t.name.startswith(PREVIEW):
            t.mute = on if on else t.name != "idle"


def stop(context):
    if context.screen.is_animation_playing:
        bpy.ops.screen.animation_cancel(restore_frame=False)
    r = rig()
    if r is None:
        return
    if r.animation_data:
        clear(r.animation_data)
        show_only_preview(r.animation_data, False)
    for p in r.pose.bones:
        p.location, p.rotation_euler, p.scale = (0, 0, 0), (0, 0, 0), (1, 1, 1)
    context.scene.frame_start, context.scene.frame_end = 1, 121
    context.scene.frame_set(1)


class ARISTOTLE_OT_play(bpy.types.Operator):
    bl_idname = "aristotle.play"
    bl_label = "Play an animation of Aristotle"
    bl_options = {"REGISTER"}

    name: bpy.props.StringProperty()

    def execute(self, context):
        r = rig()
        if not r:
            self.report({"ERROR"}, f"no object called {RIG}")
            return {"CANCELLED"}
        stop(context)
        ad = r.animation_data or r.animation_data_create()
        acts = bpy.data.actions
        idle = acts.get("idle")
        length = lambda a: int(a.frame_range[1] - a.frame_range[0])
        intro, loop = acts.get(f"{self.name}_in"), acts.get(f"{self.name}_loop")
        if self.name != "idle" and not loop:
            self.report({"ERROR"}, f"no action {self.name}_loop")
            return {"CANCELLED"}
        rest = acts.get(f"{self.name}_rest")
        held = 1 + (length(intro) if intro else 0) + LOOPS * length(loop) if loop else 0   # where the loops end
        total = 121 if self.name == "idle" else held - SETTLE + (length(rest) if rest else SETTLE) + 1
        # the idle goes first, so that it is under the reaction
        if idle:
            under = ad.nla_tracks.new()
            under.name = PREVIEW + "_idle"
            strip(under, idle, 1, repeat=float(max(1, -(-total // 120) + 1)))
        if self.name != "idle":
            track = ad.nla_tracks.new()
            track.name = PREVIEW
            start = 1
            if intro:
                start = strip(track, intro, 1, blend_in=min(BLEND, length(intro))).frame_end
            looped = strip(track, loop, start, repeat=float(LOOPS))
            if not intro:
                looped.blend_in = BLEND
            if rest:
                top = ad.nla_tracks.new()
                top.name = PREVIEW + "_rest"
                strip(top, rest, held - SETTLE, blend_in=SETTLE)
        hide = acts.get("book_hide")
        if hide and self.name not in WITH_BOOK:      # the book goes in 3 frames, whatever the blend
            top = ad.nla_tracks.new()
            top.name = PREVIEW + "_book"
            strip(top, hide, 1, extrapolation="HOLD_FORWARD")
            show = acts.get("book_show")
            if show and rest:                        # and back in 3 frames when the rest begins
                back = ad.nla_tracks.new()
                back.name = PREVIEW + "_book_back"
                strip(back, show, held - SETTLE, extrapolation="HOLD_FORWARD")
        show_only_preview(ad, True)
        context.scene.frame_start, context.scene.frame_end = 1, total
        context.scene.frame_set(1)
        if not context.screen.is_animation_playing:
            bpy.ops.screen.animation_play()
        return {"FINISHED"}


class ARISTOTLE_OT_stop(bpy.types.Operator):
    bl_idname = "aristotle.stop"
    bl_label = "Stop and reset the pose"

    def execute(self, context):
        stop(context)
        return {"FINISHED"}


class ARISTOTLE_PT_animations(bpy.types.Panel):
    bl_label = "Animations"
    bl_idname = "ARISTOTLE_PT_animations"
    bl_space_type = "VIEW_3D"
    bl_region_type = "UI"
    bl_category = "Aristotle"

    @classmethod
    def poll(cls, context):
        return rig() is not None

    def draw(self, context):
        col = self.layout.column(align=True)
        col.operator("aristotle.play", text="idle", icon="PLAY").name = "idle"
        col.separator()
        for n in names():
            col.operator("aristotle.play", text=n, icon="PLAY").name = n
        col.separator()
        col.operator("aristotle.stop", text="Stop, repos", icon="SNAP_FACE")
        self.layout.label(text="Une réaction : _in une fois, puis _loop.")


CLASSES = (ARISTOTLE_OT_play, ARISTOTLE_OT_stop, ARISTOTLE_PT_animations)


def unregister():
    for c in reversed(CLASSES):
        try:
            bpy.utils.unregister_class(c)
        except Exception:
            pass


def register():
    unregister()
    for c in CLASSES:
        bpy.utils.register_class(c)


register()
