// Draws the emblems of the page. Without WebGL 2, or when a course has none, a book stays in its place.
const hosts = [...document.querySelectorAll('[data-emblem]')];
const missing = (h) => { h.dataset.missing = ''; };
if (hosts.length && !document.createElement('canvas').getContext('webgl2')) hosts.forEach(missing);
else if (hosts.length) {
  import('./emblem.js')
    .then(({ mount }) => { for (const h of hosts) mount(h).catch(() => missing(h)); })
    .catch(() => hosts.forEach(missing));
}
