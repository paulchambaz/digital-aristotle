// Aristotle, modelled in Blender (web/model/aristotle.py, aristotle.blend) and exported with his
// skeleton to aristotle.glb. The look comes from the cel pipeline (celpipeline.js), a port of the
// cel shader of trpg: a material only says what it is (albedo, roughness, subsurface); the shadows,
// the bands, the highlight and the warm rim are the pipeline's. The file's materials are swapped by
// name, and the page poses the deform bones (head, eyes, lids, brows, arms, legs, book...).
import * as T from './three.module.min.js';
import { GLTFLoader } from './GLTFLoader.js';
import { celMaterial } from './celpipeline.js';

const cel = (albedo, o = {}) => celMaterial({ albedo, ...o });

// one entry per material of the Blender file
const PALETTE = {
  skin: cel('#f4c9a8', { rough: 0.55, sub: 1.0 }),
  nose: cel('#f0a58e', { rough: 0.55, sub: 1.0 }),
  hair: cel('#efece6', { rough: 0.95, sub: 0.3 }),
  beard: cel('#f6f3ee', { rough: 0.95, sub: 0.3 }),
  brow: cel('#d9d4ca', { rough: 0.5, sub: 0.3 }),
  toga: cel('#f2e6cc', { rough: 0.8, sub: 0.2 }),
  toga2: cel('#e6d3a8', { rough: 0.8, sub: 0.2 }),
  trim: cel('#c9674b', { rough: 0.7 }),
  sandal: cel('#8a5a38', { rough: 0.8 }),
  book: cel('#d0583f', { rough: 0.5 }),
  page: cel('#f6ecd2', { rough: 0.9 }),
  eye: cel('#2f2420', { unlit: true }),
  cheek: cel('#f08f86', { unlit: true }),
  lip: cel('#d9786a', { unlit: true }),
};

const HEIGHT = 4.6; // the model is about 3.1 high; the stage frames 4.6

// Loads the model and returns the character, its bones and a pose. `part` is 'full', 'head' (the
// head with its hair and beard) or 'body' (all but the head), so the two can be used apart.
//
// The pose is a handful of numbers (all 0 at rest), turned into bone rotations by apply():
//   blink 0..1   lookX, lookY -1..1   brow -1..1   browTilt -1..1
//   nod, turn, tilt -1..1 (head)   wave 0..1 (right hand up)   elbowL, elbowR 0..1   shrug 0..1
//   step -1..1 (one leg forward, the other back)   open 0..1 (the book's cover)   read 0..1 (a leaf)
// Breathing, the sway and the eyes drifting are the `idle` clip of the file, not the pose.
export async function loadAristotle(url = new URL('./aristotle.glb', import.meta.url).href, { part = 'full' } = {}) {
  const { scene, animations } = await new GLTFLoader().loadAsync(url);
  const root = scene.getObjectByName('Rig') ?? scene;

  root.traverse((o) => {
    if (!o.isMesh) return;
    o.material = PALETTE[o.material?.name] ?? PALETTE.toga;
    o.geometry.deleteAttribute('uv');
    o.frustumCulled = false; // a skinned mesh is posed on the GPU: its box is the box at rest
  });

  const box = new T.Box3().setFromObject(root);
  const k = HEIGHT / (box.max.y - box.min.y);
  root.scale.setScalar(k);
  root.position.y -= box.min.y * k;
  root.updateMatrixWorld(true);

  // ---- bones: each one remembers its rest, so that a pose is "a turn, in the model's axes, about the joint"
  const bones = {};
  root.traverse((o) => {
    if (!o.isBone) return;
    const wp = o.parent.getWorldQuaternion(new T.Quaternion());
    bones[o.name] = { node: o, q: o.quaternion.clone(), p: o.position.clone(), wp, wpInv: wp.clone().invert() };
  });
  const D = new T.Quaternion();
  const E = new T.Euler();
  const V = new T.Vector3();
  const Q = new T.Quaternion();
  const A = { x: new T.Vector3(1, 0, 0), y: new T.Vector3(0, 1, 0), z: new T.Vector3(0, 0, 1) };

  // ---- the clips of the file, sampled by hand (not played by a mixer), so that every frame starts from
  // the clips and the pose is laid on top of them, never on top of the previous frame. A clip keeps the
  // tracks that leave the rest: the exporter writes every bone in every clip.
  //   idle                      the loop that always runs: breathing, a little sway, the eyes drifting
  //   <name>_in, _loop, _rest   a reaction: the intro once, the loop a few times, then the rest until the next message
  const clips = {};
  for (const a of animations) {
    const tracks = [];
    for (const t of a.tracks) {
      const at = t.name.lastIndexOf('.');
      const b = bones[t.name.slice(0, at)];
      const prop = t.name.slice(at + 1);
      if (!b || !['quaternion', 'position', 'scale'].includes(prop)) continue;
      const n = prop === 'quaternion' ? 4 : 3;
      const rest = prop === 'quaternion' ? b.q.toArray() : prop === 'position' ? b.p.toArray() : [1, 1, 1];
      let off = false;
      for (let i = 0; i < t.values.length && !off; i += n) {
        const dot = prop === 'quaternion' ? Math.abs(rest.reduce((s, r, c) => s + r * t.values[i + c], 0)) : 0;
        off = prop === 'quaternion' ? dot < 1 - 1e-6 : rest.some((r, c) => Math.abs(r - t.values[i + c]) > 1e-4);
      }
      if (off) tracks.push({ node: b.node, prop, lerp: t.createInterpolant() });
    }
    clips[a.name] = { duration: a.duration, tracks, wraps: a.name.endsWith('_rest') };
  }
  const sample = (clip, t, weight) => {
    for (const { node, prop, lerp } of clip.tracks) {
      const v = lerp.evaluate(clip.wraps && prop !== 'scale' ? t % clip.duration : Math.min(t, clip.duration));
      if (prop === 'scale') { if (weight > 1e-3) node.scale.fromArray(v); } // not blended: the book is gone as soon as a reaction starts
      else if (weight >= 1) node[prop].fromArray(v);
      else if (prop === 'quaternion') node.quaternion.slerp(Q.fromArray(v), weight);
      else node[prop].lerp(V.fromArray(v), weight);
    }
  };

  let clock = 0;
  // A reaction is a sequence: `_in` once, `_loop` LOOPS times (the reaction held), then `_rest`, which
  // is almost the idle, until the next message. Between the last loop and the rest the two are mixed
  // over SETTLE seconds. A reaction without `_rest` goes back to the idle the same way.
  const LOOPS = 1;
  const SETTLE = 0.5;
  const FADE_IN = 0.6; // from the idle to the start of the reaction
  const FADE_OUT = 0.7; // from the reaction to the idle, when told to stop
  const ease = (x) => { const t = Math.min(1, Math.max(0, x)); return t * t * (3 - 2 * t); };
  let reaction = null; // { name, start (where the sequence begins), born (where the fade in begins), stopped }

  // play('despair') starts a reaction; any other name (or '') lets the current one fade out.
  // settled: begin at the rest (the page opens on an answer that already reacted).
  function play(name, settled = false) {
    if (clips[`${name}_loop`]) {
      const len = (c) => clips[`${name}_${c}`]?.duration ?? 0;
      const held = len('in') + LOOPS * len('loop') + SETTLE;
      reaction = { name, start: settled ? clock - held : clock, born: clock, stopped: 0 };
    } else if (reaction && !reaction.stopped) reaction.stopped = clock;
  }

  // the clip `layer` laid on the pose, with `weight`; a bone it does not move stays as it is
  function lay(layer, weight) {
    if (weight > 1e-4) sample(layer.clip, layer.at, weight);
  }

  function settle(t) {
    for (const b of Object.values(bones)) {
      b.node.quaternion.copy(b.q);
      b.node.position.copy(b.p);
      b.node.scale.set(1, 1, 1);
    }
    if (clips.idle) sample(clips.idle, t % clips.idle.duration, 1);
    if (!reaction) return;
    let w = ease((t - reaction.born) / FADE_IN);
    if (reaction.stopped) w = Math.min(w, ease(1 - (t - reaction.stopped) / FADE_OUT));
    if (reaction.stopped && w <= 0) { reaction = null; return; }
    const { name } = reaction;
    const intro = clips[`${name}_in`];
    const loop = clips[`${name}_loop`];
    const rest = clips[`${name}_rest`];
    const age = t - reaction.start;
    const tIn = intro?.duration ?? 0;
    const tHeld = tIn + LOOPS * loop.duration;
    if (age < tIn) return lay({ clip: intro, at: age }, w);
    // after the loops: the loop goes on while it gives way to the rest
    const r = ease((age - tHeld) / SETTLE);
    const looping = { clip: loop, at: (age - tIn) % loop.duration };
    if (r <= 0) return lay(looping, w);
    // the two layers are laid one after the other, so the first one is weighted to come out right
    const wl = w * (1 - r);
    const wr = rest ? w * r : 0;
    if (r < 1) lay(looping, wr < 1 ? wl / (1 - wr) : 0);
    if (rest) lay({ clip: rest, at: age - tHeld }, wr);
  }

  // turn bone `name` by (x, y, z) radians about the model's axes (x right, y up, z toward the viewer),
  // on top of what it does now (the clip, or its rest)
  function aim(name, x = 0, y = 0, z = 0) {
    const b = bones[name];
    D.setFromEuler(E.set(x, y, z, 'XYZ'));
    b.node.quaternion.premultiply(b.wp).premultiply(D).premultiply(b.wpInv);
  }
  function shift(name, x = 0, y = 0, z = 0) {
    const b = bones[name];
    b.node.position.add(V.set(x, y, z).applyQuaternion(b.wpInv));
  }
  // scale bone `name` along one of the model's axes, whatever its own axes are
  function stretch(name, axis, s) {
    const b = bones[name];
    V.copy(A[axis]).applyQuaternion(b.q.clone().premultiply(b.wp).invert());
    const i = Math.abs(V.x) > Math.abs(V.y) ? (Math.abs(V.x) > Math.abs(V.z) ? 'x' : 'z') : Math.abs(V.y) > Math.abs(V.z) ? 'y' : 'z';
    b.node.scale[i] *= s;
  }

  // the part that is shown, and the box around it (in the model's own space)
  const bounds = new T.Box3();
  if (part !== 'full') {
    root.traverse((o) => { if (o.isMesh && (o.userData.group === 'head') !== (part === 'head')) o.visible = false; });
  }
  root.traverse((o) => { if (o.isMesh && o.visible) bounds.expandByObject(o); });

  // ---- poses and idle ----
  const pose = {
    blink: 0, lookX: 0, lookY: 0, brow: 0, browTilt: 0, nod: 0, turn: 0, tilt: 0,
    wave: 0, elbowL: 0, elbowR: 0, shrug: 0, step: 0, open: 0, read: 0,
  };
  function apply() {
    const p = pose;
    settle(clock);
    // head: the neck takes a third of the turn, the head the rest
    aim('neck', p.nod * 0.06, p.turn * 0.2, p.tilt * 0.06);
    aim('head', p.nod * 0.12, p.turn * 0.4, p.tilt * 0.12);
    // eyes: they turn in their sockets, the lids squash
    for (const side of ['L', 'R']) {
      aim(`eye_${side}`, -p.lookY * 0.18, p.lookX * 0.18);
      stretch(`lid_${side}`, 'y', Math.max(0.08, 1 - p.blink));
      const m = side === 'L' ? 1 : -1;
      shift(`brow_${side}`, 0, p.brow * 0.05, 0);
      aim(`brow_${side}`, 0, 0, m * p.browTilt * 0.3);
    }
    // arms: the right hand (+x) waves, the left holds the book
    aim('upper_arm_L', 0, 0, p.wave * 2.2);
    aim('forearm_L', -p.elbowL * 1.2 - p.wave * 0.5);
    aim('forearm_R', -p.elbowR * 1.2);
    aim('clavicle_L', 0, 0, p.shrug * 0.2);
    aim('clavicle_R', 0, 0, -p.shrug * 0.2);
    // legs: the toga follows the thighs
    for (const [side, dir] of [['L', 1], ['R', -1]]) {
      const s = p.step * dir;
      aim(`thigh_${side}`, -s * 0.5);
      aim(`shin_${side}`, Math.max(0, -s) * 0.9);
    }
    // the book: the spine is on top and the covers face outward; the front cover opens outward and
    // up (open), then a leaf turns (read)
    aim('cover', 0, 0, -p.open * Math.PI * 0.9);
    aim('page', 0, 0, -p.read * Math.PI * 0.8);
  }
  // blinks are the page's: now and then, and sometimes twice
  const blinks = (t) => {
    const within = (period, from) => ((t % period) - from + period) % period < 0.14;
    return within(5.3, 3.6) || within(13.7, 9) || within(13.7, 9.3);
  };
  function idle(t) {
    clock = t;
    pose.blink = blinks(t) ? 1 : 0;
    root.rotation.y = 0.28;
    apply();
  }
  const reactions = Object.keys(clips).filter((n) => n.endsWith('_loop')).map((n) => n.slice(0, -5));
  return { root, bones, pose, apply, idle, bounds, play, reactions };
}
