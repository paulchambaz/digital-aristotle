// Enter sends, Shift+Enter adds a line.
document.addEventListener("keydown", (e) => {
  // On a touch keyboard Enter is the only way to a new line.
  if (!matchMedia("(pointer: fine)").matches || e.key !== "Enter" || e.shiftKey || e.isComposing || e.target.tagName !== "TEXTAREA" || !e.target.form?.matches("[ws-send], [data-enter-submit]")) return;
  e.preventDefault();
  e.target.form.requestSubmit();
});

const bottom = () => window.scrollTo(0, document.body.scrollHeight);
let follow = true; // stop following as soon as the reader scrolls up
addEventListener("scroll", () => (follow = innerHeight + scrollY >= document.body.scrollHeight - 40));

document.addEventListener("htmx:wsAfterSend", (e) => {
  e.target.closest("form")?.reset();
  follow = true;
  react("");
});

// Aristotle reacts to what the tutor says: the answer carries a [data-anim-slot] naming the reaction,
// and a new message of the student ends it. mascot3d.js listens.
function react(name) {
  document.dispatchEvent(new CustomEvent("aristotle:react", { detail: name }));
}
document.addEventListener("htmx:oobAfterSwap", (e) => {
  const slot = [e.target, e.detail?.target].find((n) => n?.matches?.("[data-anim-slot]"));
  if (slot) react(slot.dataset.anim || "");
});
document.addEventListener("htmx:wsAfterMessage", () => follow && bottom());

// Countdown to data-deadline (milliseconds since 1970); negative is overtime.
setInterval(() => {
  for (const el of document.querySelectorAll("[data-deadline]")) {
    const left = Math.round((el.dataset.deadline - Date.now()) / 1000);
    const abs = Math.abs(left);
    el.textContent = (left < 0 ? "+ " : "") + Math.floor(abs / 60) + ":" + String(abs % 60).padStart(2, "0");
    el.classList.toggle("text-destructive", left < 0);
  }
}, 250);

// The sky: drag to move, wheel or pinch to zoom, tap a star to see what it needs.
document.addEventListener("DOMContentLoaded", () => {
  for (const sky of document.querySelectorAll("[data-sky]")) {
    const svg = sky.querySelector("[data-svg]");
    const [bx, by, bw, bh] = svg.dataset.box.split(" ").map(Number);
    const panel = sky.querySelector("[data-panel]");
    const view = { x: bx, y: by, w: bw, h: bh };
    const apply = () => {
      svg.setAttribute("viewBox", `${view.x} ${view.y} ${view.w} ${view.h}`);
      sky.classList.toggle("zoomed", bw / view.w > 1.5);
      sky.classList.toggle("zoomed2", bw / view.w > 2.6);
    };
    const aspect = () => sky.clientHeight / sky.clientWidth;
    // Keeps the point under (px, py), in 0..1 of the box, while zooming.
    const zoom = (k, px = 0.5, py = 0.5) => {
      const w = Math.min(bw * 1.4, Math.max(260, view.w / k));
      const h = w * aspect();
      view.x += (view.w - w) * px;
      view.y += (view.h - h) * py;
      view.w = w;
      view.h = h;
      apply();
    };
    const center = (x, y, width) => {
      view.w = width;
      view.h = width * aspect();
      view.x = x - view.w / 2;
      view.y = y - view.h / 2;
      apply();
    };
    const home = () => {
      const [x, y] = (sky.dataset.here || "0 0").split(" ").map(Number);
      center(x, y, Math.min(bw, innerWidth < 700 ? 760 : 1100));
    };
    home();
    sky.querySelector("[data-home]")?.addEventListener("click", home);
    for (const b of sky.querySelectorAll("[data-zoom]")) b.addEventListener("click", () => zoom(Number(b.dataset.zoom)));
    sky.addEventListener("wheel", (e) => {
      e.preventDefault();
      const r = sky.getBoundingClientRect();
      zoom(e.deltaY < 0 ? 1.15 : 1 / 1.15, (e.clientX - r.x) / r.width, (e.clientY - r.y) / r.height);
    }, { passive: false });

    const touches = new Map();
    let moved = 0, pinch = 0;
    sky.addEventListener("pointerdown", (e) => {
      if (e.target.closest(".tools, .panel")) return;
      touches.set(e.pointerId, e);
      moved = 0;
      pinch = 0;
      sky.setPointerCapture(e.pointerId);
    });
    sky.addEventListener("pointermove", (e) => {
      const last = touches.get(e.pointerId);
      if (!last) return;
      const r = sky.getBoundingClientRect();
      if (touches.size === 2) {
        const [a, b] = [...touches.values()].map((t) => (t.pointerId === e.pointerId ? e : t));
        const d = Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY);
        if (pinch) zoom(d / pinch, ((a.clientX + b.clientX) / 2 - r.x) / r.width, ((a.clientY + b.clientY) / 2 - r.y) / r.height);
        pinch = d;
        moved = 99;
      } else {
        const dx = e.clientX - last.clientX, dy = e.clientY - last.clientY;
        moved += Math.abs(dx) + Math.abs(dy);
        if (moved > 6) sky.classList.add("drag");
        view.x -= (dx * view.w) / r.width;
        view.y -= (dy * view.h) / r.height;
        apply();
      }
      touches.set(e.pointerId, e);
    });
    const release = (e) => {
      touches.delete(e.pointerId);
      pinch = 0;
      setTimeout(() => sky.classList.remove("drag"), 0);
    };
    sky.addEventListener("pointerup", release);
    sky.addEventListener("pointercancel", release);

    // A star is picked: what it needs and what needs it are lit.
    const nodes = [...sky.querySelectorAll(".node")];
    const lanes = [...sky.querySelectorAll(".lane")];
    const pick = (node) => {
      for (const n of nodes) n.classList.remove("lit", "picked");
      for (const l of lanes) l.classList.remove("lit");
      sky.classList.toggle("focus", !!node);
      if (!node) return panel.setAttribute("hidden", "");
      const id = node.dataset.id;
      node.classList.add("lit", "picked");
      for (const l of lanes) {
        if (l.dataset.to === id || l.dataset.from === id) {
          l.classList.add("lit");
          for (const n of nodes) if (n.dataset.id === l.dataset.from || n.dataset.id === l.dataset.to) n.classList.add("lit");
        }
      }
      panel.querySelector("[data-panel-status]").textContent = node.dataset.status;
      panel.querySelector("[data-panel-title]").textContent = node.dataset.title;
      panel.querySelector("[data-panel-note]").textContent = node.dataset.note;
      panel.querySelector("[data-panel-link]").href = node.getAttribute("href");
      panel.removeAttribute("hidden");
    };
    sky.addEventListener("click", (e) => {
      if (sky.classList.contains("drag") || moved > 6) return e.preventDefault();
      const node = e.target.closest(".node");
      if (node) {
        e.preventDefault();
        pick(node);
      } else if (!e.target.closest(".tools, .panel")) pick(null);
    });
    sky.querySelector("[data-panel-close]")?.addEventListener("click", () => pick(null));
    addEventListener("resize", () => zoom(1));
  }
});

// A button that goes back.
document.addEventListener("click", (e) => e.target.closest("[data-back]") && history.back());

// Forms that destroy something ask first; none is sent twice.
document.addEventListener("submit", (e) => {
  const form = e.target;
  if (form.matches("[ws-send]")) return;
  if (form.dataset.confirm && !confirm(form.dataset.confirm)) return e.preventDefault();
  if (form.method !== "post") return;
  if (form.dataset.sent) return e.preventDefault();
  form.dataset.sent = "1";
  form.setAttribute("aria-busy", "true");
  for (const b of form.querySelectorAll("[type=submit]")) b.classList.add("wait");
});
addEventListener("pageshow", () => document.querySelectorAll("form[data-sent]").forEach((f) => delete f.dataset.sent));

// A conversation opens on its last message, says when it lost the server, and
// sends one question at a time.
const sending = (el, busy) => el.closest("[ws-connect]")?.querySelectorAll("form [type=submit]").forEach((b) => (b.disabled = busy));
document.addEventListener("DOMContentLoaded", () => document.querySelector("[ws-connect] [role=log] > *") && bottom());
document.addEventListener("htmx:wsClose", (e) => {
  e.target.closest("[ws-connect]")?.setAttribute("data-offline", "");
  sending(e.target, false);
});
document.addEventListener("htmx:wsOpen", (e) => e.target.closest("[ws-connect]")?.removeAttribute("data-offline"));
document.addEventListener("htmx:wsAfterSend", (e) => sending(e.target, true));
document.addEventListener("htmx:wsAfterMessage", (e) => e.detail.message.includes("data-done") && sending(e.target, false));

// A conversation that was wiped starts again by itself.
document.addEventListener("htmx:afterRequest", (e) => e.detail.successful && e.target.matches?.("[data-reset]") && location.reload());

// Compacting takes a moment: the button says when it is done.
document.addEventListener("htmx:beforeRequest", (e) => {
  const b = e.target;
  if (!b.matches?.("[data-compact]")) return;
  b.dataset.label ||= b.textContent;
  b.textContent = "Résumé en cours…";
});
document.addEventListener("htmx:afterRequest", (e) => {
  const b = e.target;
  if (!b.matches?.("[data-compact]")) return;
  b.textContent = e.detail.successful ? "Résumé ✓" : "Échec, réessaie";
  setTimeout(() => (b.textContent = b.dataset.label), 2500);
});

// A menu (the options of a conversation) closes when something in it is chosen, or elsewhere is clicked.
document.addEventListener("click", (e) => {
  for (const menu of document.querySelectorAll("details.menu[open]")) {
    if (!menu.contains(e.target) || e.target.closest(".menu-item")) menu.open = false;
  }
});

// Shortcuts under the field: one click sends a sentence, or starts one to complete.
document.addEventListener("click", (e) => {
  const chip = e.target.closest("[data-say], [data-draft]");
  const form = chip?.closest("form");
  if (!form) return;
  const field = form.querySelector("textarea");
  if (chip.dataset.say) {
    field.value = chip.dataset.say;
    form.requestSubmit();
  } else if (chip.dataset.draft) {
    field.value = chip.dataset.draft;
    field.focus();
    field.setSelectionRange(field.value.length, field.value.length);
  }
});

// A toast says a thing in passing, and goes.
function toast(text) {
  let box = document.querySelector(".toasts");
  if (!box) {
    box = document.createElement("div");
    box.className = "toasts";
    box.setAttribute("role", "status");
    document.body.append(box);
  }
  const t = document.createElement("p");
  t.className = "toast";
  t.textContent = text;
  box.append(t);
  setTimeout(() => t.remove(), 4500);
}

// The levels of the skills move when the tutor saves: the page says which ones, and Aristotle reacts
// when one goes up.
const levels = () => new Map([...document.querySelectorAll("#tutor-skills [data-skill]")].map((li) => [li.dataset.skill, Number(li.dataset.level)]));
let before = null;
document.addEventListener("htmx:oobBeforeSwap", (e) => {
  if ((e.detail?.target ?? e.target)?.id === "tutor-skills") before = levels();
});
document.addEventListener("htmx:oobAfterSwap", (e) => {
  if (!before || (e.detail?.target ?? e.target)?.id !== "tutor-skills") return;
  let up = false;
  for (const [name, now] of levels()) {
    const was = before.get(name);
    if (was === undefined || was === now) continue;
    up ||= now > was;
    toast(`${name} : ${was} → ${now}`);
  }
  if (up) setTimeout(() => react("proud"), 400);
  before = null;
});

// The sheet beside the tutor: a switch between the conversation and the sheet. Side by side where there
// is room, one at a time on a phone. The choice is kept.
document.addEventListener("DOMContentLoaded", () => {
  const page = document.querySelector("[data-tutor]");
  if (!page) return;
  const fiche = page.querySelector("[data-fiche]");
  const set = (pane) => {
    page.dataset.pane = pane;
    for (const b of page.querySelectorAll("[data-pane]")) b.setAttribute("aria-pressed", String(b.dataset.pane === pane));
    if (pane === "fiche" && !fiche.dataset.loaded) {
      fiche.dataset.loaded = "1";
      htmx.trigger(fiche, "fiche:open");
    }
    try {
      localStorage.setItem("tutor-pane", pane);
    } catch {}
  };
  for (const b of page.querySelectorAll("button[data-pane]")) b.addEventListener("click", () => set(b.dataset.pane));
  let saved = "chat";
  try {
    saved = localStorage.getItem("tutor-pane") || "chat";
  } catch {}
  // On a phone the page opens on the conversation, whatever was kept.
  set(saved === "fiche" && matchMedia("(min-width: 64rem)").matches ? "fiche" : "chat");
});
