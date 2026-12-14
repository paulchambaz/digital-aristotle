const squash = async (inner, time, swap) => {
  const half = time / 2;
  await inner.animate([{ transform: "scaleY(1)" }, { transform: "scaleY(0.02)" }], { duration: half, easing: "cubic-bezier(.4,0,1,1)", fill: "forwards" }).finished;
  swap();
  await inner.animate([{ transform: "scaleY(0.02)" }, { transform: "scaleY(1)" }], { duration: half, easing: "cubic-bezier(0,0,.2,1)", fill: "forwards" }).finished;
};

// Less movement, asked by the system or chosen in the account.
function calmWanted() {
  return matchMedia("(prefers-reduced-motion: reduce)").matches || document.documentElement.dataset.motion === "reduced";
}

const dealt = document.querySelector("[data-deal]");
if (dealt) dealt.classList.add("live");
if (dealt && !calmWanted()) {
  const inner = dealt.querySelector(".pcard-in");
  const pile = document.querySelector(".pile-top");
  const at = dealt.getBoundingClientRect();
  const from = pile ? pile.getBoundingClientRect() : { left: at.left + at.width / 2, width: at.width * 0.3, top: at.top - 160, height: 0 };
  const dx = from.left + from.width / 2 - (at.left + at.width / 2);
  const dy = from.top + from.height / 2 - (at.top + at.height / 2);
  const small = Math.min(1, from.width / at.width);
  const time = document.referrer.startsWith(location.origin + location.pathname) ? 600 : 1000;
  const path = Array.from({ length: 21 }, (_, i) => {
    const t = i / 20;
    const move = 1 - (1 - t) ** 2;
    const grow = small + (1 - small) * t * t;
    return { transform: `translate(${dx * (1 - move)}px, ${dy * (1 - move)}px) scale(${grow})`, offset: t };
  });
  dealt.animate(path, { duration: time, easing: "linear" });
  dealt.dataset.side = "back";
  setTimeout(() => squash(inner, time * 0.3, () => delete dealt.dataset.side), time * 0.7);
}

const card = document.querySelector("[data-card]");
const next = document.querySelector("[data-next]");
if (card && next) {
  const calm = calmWanted();
  const inner = card.querySelector(".pcard-in");
  const ms = (n) => (calm ? 0 : n);
  let step = 0;
  let busy = false;

  const turn = (time) => squash(inner, ms(time), () => (card.dataset.side = "back"));

  function flight() {
    const d = card.dataset;
    const days = Math.max(0, +d.days || 0);
    const t = Math.min(1, Math.log1p(days) / Math.log1p(365));
    const shake = (Math.random() - 0.5) * 26;
    let angle, far, spin, scale;
    if (d.ok === "false") {
      angle = 180 + shake * 0.5; far = 0.9; spin = 10 + Math.abs(shake) * 0.8; scale = 0.9;
    } else if (d.phase === "learning" || d.session === "true") {
      angle = 6 + shake * 0.5; far = 0.65; spin = -8 - Math.abs(shake) * 0.4; scale = 0.95;
    } else {
      angle = 8 + 40 * t + shake * 0.5; far = 0.7 + 0.5 * t; spin = -10 - 18 * t - Math.abs(shake) * 0.4; scale = 1 - 0.55 * t;
    }
    const a = (angle * Math.PI) / 180;
    return {
      dx: Math.cos(a) * innerWidth * far,
      dy: -Math.sin(a) * innerHeight * far,
      spin, scale, time: 330 + 240 * far,
    };
  }

  async function leave(href) {
    const f = flight();
    document.documentElement.style.overflowX = "clip";
    next.style.visibility = "hidden";
    await card.animate(
      [
        { transform: "none" },
        { transform: `translate(${f.dx * 0.15}px, ${f.dy * 0.15 - 24}px) rotate(${f.spin * 0.2}deg) scale(1.03)`, offset: 0.18 },
        { transform: `translate(${f.dx}px, ${f.dy}px) rotate(${f.spin}deg) scale(${f.scale})` },
      ],
      { duration: ms(f.time), easing: "cubic-bezier(.3,.1,.6,1)", fill: "forwards" },
    ).finished;
    location.href = href;
  }

  card.classList.add("live");
  next.textContent = "Suivant";
  const wait = (n) => new Promise((r) => setTimeout(r, ms(n)));

  (async () => {
    busy = true;
    await wait(650);
    await turn(650);
    step = 1;
    busy = false;
  })();

  next.addEventListener("click", async (e) => {
    e.preventDefault();
    if (busy) return;
    busy = true;
    if (step === 0) {
      await turn(350);
      step = 1;
    } else {
      await leave(next.href);
      return;
    }
    busy = false;
  });
}

const board = document.querySelector("[data-board]");
if (board) {
  const shut = () => { board.hidden = true; document.body.style.overflow = ""; };
  document.querySelector("[data-board-open]")?.addEventListener("click", () => { board.hidden = false; document.body.style.overflow = "hidden"; board.scrollTop = 0; });
  board.querySelector("[data-board-close]").addEventListener("click", shut);
  addEventListener("keydown", (e) => { if (e.key === "Escape" && !board.hidden) shut(); });
  board.addEventListener("click", (e) => {
    const c = e.target.closest(".tcard");
    if (!c) return;
    const on = c.getAttribute("aria-pressed") !== "true";
    squash(c.querySelector(".tcard-in"), 320, () => c.setAttribute("aria-pressed", on));
  });
}
