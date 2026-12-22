// The emblem of a course: a .glb of its own (web/model/courses), drawn with the cel pipeline of the
// mascot. The file says everything: the colour, roughness and metalness of its materials, and their
// extras `sub` and `unlit`. An emblem is still, and makes one turn when its card is pointed at.
//
// All the emblems of a page share one WebGL context (a browser only gives a few): each is drawn
// there, then copied to the canvas of its host.
import * as T from '../mascot/three.module.min.js';
import { GLTFLoader } from '../mascot/GLTFLoader.js';
import { CelRenderer, celMaterial } from '../mascot/celpipeline.js';

const RATIO = Math.max(2, Math.min((window.devicePixelRatio || 1) * 2, 3)); // drawn larger than shown: smooth edges
const RADIUS = 2.68; // every emblem is scaled to a ball of this radius, which the camera frames whichever way it turns
const TURN = 1100; // ms

const camera = new T.PerspectiveCamera(14.3, 1, 0.1, 60); // from far: little perspective
camera.position.set(0, 0, 22);
const centre = new T.Vector3();
let cel;

async function load(url) {
  // asked again each time (304 when it is the same): an emblem can be redone
  const res = await fetch(url, { cache: 'no-cache' });
  if (!res.ok) throw new Error(`${url}: ${res.status}`);
  const { scene } = await new GLTFLoader().parseAsync(await res.arrayBuffer(), '');
  const made = new Map();
  scene.traverse((o) => {
    if (!o.isMesh) return;
    const m = o.material;
    if (!made.has(m)) {
      made.set(m, celMaterial({ albedo: m.color, rough: m.roughness, metal: m.metalness, sub: m.userData.sub ?? 0, unlit: !!m.userData.unlit }));
    }
    o.material = made.get(m);
  });
  scene.updateMatrixWorld(true);
  const mid = new T.Box3().setFromObject(scene, true).getCenter(new T.Vector3());
  const v = new T.Vector3();
  let r = 0;
  scene.traverse((o) => {
    const p = o.isMesh && o.geometry.attributes.position;
    for (let i = 0; p && i < p.count; i++) r = Math.max(r, v.fromBufferAttribute(p, i).applyMatrix4(o.matrixWorld).distanceTo(mid));
  });
  scene.position.sub(mid);
  const pivot = new T.Group();
  pivot.add(scene);
  pivot.scale.setScalar(RADIUS / r);
  return pivot;
}

export async function mount(host) {
  const pivot = await load(host.dataset.emblem);
  const world = new T.Scene();
  world.add(pivot);
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d');
  cel ??= new CelRenderer(document.createElement('canvas'), { pixelRatio: RATIO });
  cel.celMat.uniforms.uDepthEdge.value = 1.2; // the line goes around the emblem, not around its parts

  let size = 0;
  const draw = (angle = 0) => {
    if (size < 2) return;
    pivot.rotation.y = angle;
    const from = cel.renderer.domElement;
    if (from.width !== Math.floor(size * RATIO)) cel.setSize(size, size);
    cel.render(world, camera, centre);
    if (canvas.width !== from.width) canvas.width = canvas.height = from.width;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.drawImage(from, 0, 0);
  };
  new ResizeObserver(() => {
    size = Math.round(Math.min(host.clientWidth, host.clientHeight));
    draw();
  }).observe(host);
  host.replaceChildren(canvas);

  if (matchMedia('(prefers-reduced-motion: reduce)').matches || document.documentElement.dataset.motion === 'reduced') return;
  let since = 0;
  const step = (now) => {
    const t = Math.min(1, Math.max(0, (now - since) / TURN));
    draw(2 * Math.PI * t * t * (3 - 2 * t));
    if (t < 1) requestAnimationFrame(step);
    else since = 0;
  };
  const turn = () => {
    if (since) return;
    since = performance.now();
    requestAnimationFrame(step);
  };
  const card = host.closest('a, button') ?? host;
  card.addEventListener('pointerenter', turn);
  card.addEventListener('focus', turn);
}
