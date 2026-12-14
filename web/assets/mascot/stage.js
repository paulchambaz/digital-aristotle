// Puts the 3D Aristotle in a host element: a canvas, a camera, the cel pipeline and an idle
// loop, drawn 2 to 3 times larger than shown, which smooths the edges. The host is hidden if
// the model cannot load or the WebGL context is lost.
import * as T from './three.module.min.js';
import { loadAristotle } from './mascot3d.js';
import { CelRenderer } from './celpipeline.js';

const FRAME = 1000 / 30; // the idle loop does not need more

export async function mount(host, { reduced = false } = {}) {
  const part = ['head', 'body'].includes(host.dataset.part) ? host.dataset.part : 'full';
  let aristotle;
  try {
    aristotle = await loadAristotle(undefined, { part });
  } catch {
    host.hidden = true;
    return;
  }
  const canvas = document.createElement('canvas');
  canvas.setAttribute('aria-hidden', 'true');
  host.append(canvas);

  const cel = new CelRenderer(canvas, { pixelRatio: Math.max(2, Math.min((window.devicePixelRatio || 1) * 2, 3)) });
  const scene = new T.Scene();
  const camera = new T.PerspectiveCamera(24, 1, 0.1, 60);
  let focus = new T.Vector3(0, 2.1, 0); // where the light looks too
  camera.position.set(0, 2.7, 13);
  camera.lookAt(0, 2.3, 0);
  scene.add(aristotle.root);
  // a head or a body alone is framed on its own box
  const fit = () => {
    if (part === 'full') return;
    const size = aristotle.bounds.getSize(new T.Vector3());
    focus = aristotle.bounds.getCenter(new T.Vector3());
    const half = Math.max(size.y, size.x / camera.aspect) / 2 * 1.12;
    camera.position.set(0, focus.y + half * 0.12, focus.z + half / Math.tan((camera.fov * Math.PI) / 360) + size.z);
    camera.lookAt(focus);
  };
  // the tutor's Aristotle plays the reaction named by the chat (see app.js), also the one of the last answer
  if ('reacts' in host.dataset && !reduced) {
    document.addEventListener('aristotle:react', (e) => aristotle.play(e.detail));
    aristotle.play(document.querySelector('[data-anim-slot]')?.dataset.anim ?? '', true);
  }
  if (host.dataset.intro && !reduced) aristotle.play(host.dataset.intro);
  const pose = host.dataset.pose;
  if (pose in aristotle.pose) aristotle.pose[pose] = 1;

  let visible = true;
  let last = 0;
  let raf = 0;
  const t0 = performance.now();

  const draw = (now = performance.now()) => {
    if (reduced) aristotle.idle(0);
    else aristotle.idle((now - t0) / 1000);
    cel.render(scene, camera, focus);
  };
  const frame = (now) => {
    raf = 0;
    if (!visible || document.hidden) return;
    if (now - last >= FRAME) {
      last = now;
      draw(now);
    }
    raf = requestAnimationFrame(frame);
  };
  const start = () => {
    if (!raf && !reduced) raf = requestAnimationFrame(frame);
  };

  const resize = () => {
    const { width, height } = host.getBoundingClientRect();
    if (width < 2 || height < 2) return;
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
    fit();
    cel.setSize(Math.round(width), Math.round(height));
    draw();
  };
  new ResizeObserver(resize).observe(host);
  resize();

  new IntersectionObserver(([e]) => {
    visible = e.isIntersecting;
    if (visible) start();
  }).observe(host);
  document.addEventListener('visibilitychange', () => !document.hidden && start());
  start();

  canvas.addEventListener('webglcontextlost', (e) => {
    e.preventDefault();
    cancelAnimationFrame(raf);
    host.hidden = true;
  });
}
