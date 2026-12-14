// Loads the 3D mascot only where it is wanted: the element is on screen. Without WebGL 2 the
// elements are hidden.
const hosts = [...document.querySelectorAll('[data-mascot3d]')];
if (hosts.length && !document.createElement('canvas').getContext('webgl2')) {
  for (const h of hosts) h.hidden = true;
} else if (hosts.length) {
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const io = new IntersectionObserver((entries) => {
    for (const e of entries) {
      if (!e.isIntersecting || e.target.offsetWidth < 2) continue;
      io.unobserve(e.target);
      import('./stage.js').then((m) => m.mount(e.target, { reduced })).catch(() => {});
    }
  });
  for (const h of hosts) io.observe(h);
}
