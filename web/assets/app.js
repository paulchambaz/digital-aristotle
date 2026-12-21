// Enter sends, Shift+Enter adds a line.
document.addEventListener("keydown", (e) => {
  // On a touch keyboard Enter is the only way to a new line. With the keys "ctrl" chosen, Enter
  // is a new line and Ctrl+Enter sends.
  const ctrl = document.documentElement.dataset.enter === "ctrl";
  if ((!matchMedia("(pointer: fine)").matches && !e.target.form?.matches("[data-enter-submit]")) || e.key !== "Enter" || e.shiftKey || ctrl !== (e.ctrlKey || e.metaKey) || e.isComposing || e.target.tagName !== "TEXTAREA" || !e.target.form?.matches("[ws-send], [data-enter-submit]")) return;
  e.preventDefault();
  e.target.form.requestSubmit();
});

// The arrows beside the conversation go to the top or the bottom of the page.
document.addEventListener("click", (e) => {
  const b = e.target.closest("[data-scroll]");
  if (!b) return;
  const top = b.dataset.scroll === "top";
  follow = !top;
  scrollTo({ top: top ? 0 : document.body.scrollHeight, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth" });
});

const bottom = () => window.scrollTo({ top: document.body.scrollHeight, behavior: "instant" });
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
// A step of the welcome tour asks for a reaction with [data-react] in what it brings.
document.addEventListener("htmx:afterSettle", (e) => {
  const named = e.target.matches?.("[data-react]") ? e.target : e.target.querySelector?.("[data-react]");
  if (named) react(named.dataset.react);
});
document.addEventListener("htmx:wsAfterMessage", () => follow && bottom());

// Countdown to data-deadline (milliseconds since 1970); negative is overtime.
setInterval(() => {
  for (const el of document.querySelectorAll("[data-deadline]")) {
    const left = Math.round((el.dataset.deadline - Date.now()) / 1000);
    const abs = Math.abs(left);
    el.textContent = (left < 0 ? "+ " : "") + Math.floor(abs / 60) + ":" + String(abs % 60).padStart(2, "0");
    el.classList.toggle("text-destructive", left < 0);
    el.classList.toggle("text-gold-ink", left >= 0 && left <= 300);
    const late = el.parentElement.querySelector("[data-overtime]");
    if (late) late.hidden = left >= 0;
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
// A conversation that shows what Claude does ([data-trace]) takes questions during a turn: they wait
// their turn, and Stop stays at hand.
const sending = (el, busy) => {
  const chat = el.closest("[ws-connect]");
  if (!chat || (busy && chat.matches("[data-trace]"))) return;
  chat.querySelectorAll("form [type=submit]:not([data-stop])").forEach((b) => (b.disabled = busy));
};
document.addEventListener("DOMContentLoaded", () => document.querySelector("[ws-connect] [role=log] > *") && bottom());
document.addEventListener("htmx:wsClose", (e) => {
  e.target.closest("[ws-connect]")?.setAttribute("data-offline", "");
  sending(e.target, false);
});
document.addEventListener("htmx:wsOpen", (e) => e.target.closest("[ws-connect]")?.removeAttribute("data-offline"));
document.addEventListener("htmx:wsAfterSend", (e) => sending(e.target, true));
document.addEventListener("htmx:wsAfterMessage", (e) => {
  if (!e.detail.message.includes("data-done")) return;
  sending(e.target, false);
  document.body.dispatchEvent(new Event("chat-done"));
});

// A conversation that was wiped starts again by itself.
document.addEventListener("htmx:afterRequest", (e) => e.detail.successful && e.target.matches?.("[data-reset]") && location.reload());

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

// Pictures: Ctrl+V, or a drop on the field, sends them to the server; they go with the next message.
const attachLimit = 5;
const attachBytes = 3_750_000; // as the server takes them
const attachTypes = ["image/png", "image/jpeg", "image/gif", "image/webp"];
// shrink makes a picture Claude can take: a known format, under the size limit.
async function shrink(file) {
  if (attachTypes.includes(file.type) && file.size <= attachBytes) return file;
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, 1568 / Math.max(bitmap.width, bitmap.height)); // Claude sees no more
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  canvas.getContext("2d").drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  const blob = (type, quality) => new Promise((done) => canvas.toBlob(done, type, quality));
  const png = await blob("image/png");
  return png.size <= attachBytes ? png : blob("image/jpeg", 0.9);
}
function attachments(form) {
  const strip = form.querySelector("[data-attach]");
  const names = [...strip.children].map((s) => s.dataset.name).filter(Boolean);
  form.querySelector("[data-images]").value = names.join(",");
  form.querySelector("textarea").required = strip.children.length === 0;
  strip.hidden = strip.children.length === 0;
}
const chatBase = (el) => el.closest("[ws-connect]").getAttribute("ws-connect").replace(/\/ws$/, "");
// thumbnail adds a picture above the field, with its cross to take it away.
function thumbnail(form) {
  const item = document.createElement("span");
  const img = document.createElement("img");
  img.alt = "Image jointe";
  const remove = document.createElement("button");
  remove.type = "button";
  remove.textContent = "×";
  remove.setAttribute("aria-label", "Retirer l'image");
  remove.addEventListener("click", () => {
    item.remove();
    attachments(form);
  });
  item.append(img, remove);
  form.querySelector("[data-attach]").append(item);
  return { item, img };
}
async function attach(form, files) {
  const strip = form.querySelector("[data-attach]");
  const base = chatBase(form);
  for (const file of files) {
    if (strip.children.length >= attachLimit) {
      toast(`${attachLimit} images au plus par message.`);
      break;
    }
    const { item, img } = thumbnail(form);
    item.setAttribute("aria-busy", "true");
    attachments(form);
    try {
      const picture = await shrink(file);
      img.src = URL.createObjectURL(picture);
      const body = new FormData();
      body.append("image", picture, "image");
      const res = await fetch(base + "/image", { method: "POST", body });
      if (!res.ok) throw new Error((await res.text()).trim() || "L'image n'a pas pu être envoyée.");
      item.dataset.name = (await res.json()).name;
      item.removeAttribute("aria-busy");
    } catch (err) {
      item.remove();
      toast(err instanceof TypeError ? "L'image n'a pas pu être envoyée." : err.message);
    }
    attachments(form);
  }
}
const attachForm = (target) => {
  const form = target.closest?.("form[ws-send]");
  return form?.querySelector("[data-attach]") ? form : null;
};
const pictures = (list) => [...(list || [])].filter((f) => f.type.startsWith("image/"));
document.addEventListener("paste", (e) => {
  const form = attachForm(e.target);
  const files = pictures(e.clipboardData?.files);
  if (!form || !files.length) return;
  e.preventDefault();
  attach(form, files);
});
document.addEventListener("dragover", (e) => attachForm(e.target) && e.dataTransfer.types.includes("Files") && e.preventDefault());
document.addEventListener("drop", (e) => {
  const form = attachForm(e.target);
  const files = pictures(e.dataTransfer?.files);
  if (!form || !files.length) return;
  e.preventDefault();
  attach(form, files);
});
// Nothing leaves while a picture is still on its way; once sent, the field is empty again.
document.addEventListener("htmx:wsConfigSend", (e) => {
  const strip = e.target.closest?.("form")?.querySelector("[data-attach]");
  if (strip?.querySelector("[aria-busy]")) {
    e.preventDefault();
    toast("Attends que l'image soit envoyée.");
  }
});
document.addEventListener("htmx:wsAfterSend", (e) => {
  const form = e.target.closest("form");
  const strip = form?.querySelector("[data-attach]");
  if (!strip) return;
  strip.replaceChildren();
  attachments(form);
  editing(form, null);
});

// A click on a question already sent puts it back in the field: sending it again forgets it and what
// came after, and asks the new version.
function editing(form, bubble) {
  const log = form.closest("[ws-connect]").querySelector("[role=log]");
  log.querySelectorAll(".rewound, .editing").forEach((el) => el.classList.remove("rewound", "editing"));
  form.querySelector("[data-rewind]").value = bubble?.dataset.id || "";
  form.querySelector("[data-editing]").hidden = !bubble;
  if (!bubble) return;
  bubble.classList.add("editing");
  for (let el = bubble.nextElementSibling; el; el = el.nextElementSibling) el.classList.add("rewound");
}
function edit(bubble) {
  const form = bubble.closest("[ws-connect]")?.querySelector("form.chatform");
  if (!form || form.querySelector("[type=submit][disabled]")) return; // not while an answer comes
  const field = form.querySelector("textarea");
  const strip = form.querySelector("[data-attach]");
  strip.replaceChildren();
  for (const name of (bubble.dataset.images || "").split(",").filter(Boolean)) {
    const { item, img } = thumbnail(form);
    item.dataset.name = name;
    img.src = chatBase(form) + "/image/" + name;
  }
  attachments(form);
  editing(form, bubble);
  field.value = bubble.dataset.text;
  field.focus();
  field.setSelectionRange(field.value.length, field.value.length);
}
const cancelEdit = (form) => {
  form.querySelector("textarea").value = "";
  form.querySelector("[data-attach]").replaceChildren();
  attachments(form);
  editing(form, null);
};
document.addEventListener("click", (e) => {
  const cancel = e.target.closest("[data-edit-cancel]");
  if (cancel) return cancelEdit(cancel.closest("form"));
  const bubble = e.target.closest(".say-me[data-id]");
  // A link (a picture) opens, and a selection is for copying.
  if (!bubble || e.target.closest("a") || getSelection().toString()) return;
  edit(bubble);
});
document.addEventListener("keydown", (e) => {
  const bubble = e.target.closest?.(".say-me[data-id]");
  if (bubble && e.key === "Enter") {
    e.preventDefault();
    return edit(bubble);
  }
  const form = e.target.closest?.("form.chatform");
  if (form && e.key === "Escape" && form.querySelector("[data-rewind]").value) cancelEdit(form);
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
  setTimeout(() => t.remove(), 8000);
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
  const moves = [];
  for (const [name, now] of levels()) {
    const was = before.get(name);
    if (was === undefined || was === now) continue;
    up ||= now > was;
    moves.push([name, was, now]);
    toast(`${name} : ${was} → ${now}`);
  }
  // The toast fades: the same words stay in the conversation, where the student is looking.
  const log = document.querySelector("[role=log]");
  if (moves.length && log) {
    const note = document.createElement("div");
    note.className = "verdict ok skillup";
    note.setAttribute("role", "status");
    const title = document.createElement("p");
    title.textContent = up ? "Tu progresses !" : "Niveaux mis à jour";
    const list = document.createElement("ul");
    list.className = "mt-1 text-base font-bold";
    for (const [name, was, now] of moves) {
      const li = document.createElement("li");
      li.textContent = `${name} : niveau ${was} → ${now}`;
      list.append(li);
    }
    note.append(title, list);
    log.append(note);
    if (follow) bottom();
  }
  if (up) setTimeout(() => react("proud"), 400);
  before = null;
});

// The sheet of the lesson, in a panel over the left of the page: the button next to Send opens it,
// Escape or a click outside closes it. The conversation stays in sight but cannot be used meanwhile.
// The page always opens on the conversation.
document.addEventListener("DOMContentLoaded", () => {
  const page = document.querySelector("[data-tutor]");
  if (!page) return;
  const fiche = page.querySelector("[data-fiche]");
  const toggles = page.querySelectorAll("[data-pane-toggle]");
  const chat = page.querySelector(".tutor-chat");
  const set = (pane, moveFocus = true) => {
    page.dataset.pane = pane;
    if (chat) chat.inert = pane === "fiche"; // seen, not used, while the sheet is read
    for (const b of toggles) b.setAttribute("aria-pressed", String(pane === b.dataset.paneToggle));
    if (pane === "fiche") {
      if (!fiche.dataset.loaded) {
        fiche.dataset.loaded = "1";
        htmx.trigger(fiche, "fiche:open");
      }
      if (moveFocus) page.querySelector("#fiche")?.focus({ preventScroll: true });
    } else if (moveFocus) {
      toggles[0]?.focus({ preventScroll: true });
    }
  };
  page.addEventListener("click", (e) => {
    if (e.target.closest("[data-pane-close]")) return set("chat");
    const toggle = e.target.closest("[data-pane-toggle]");
    if (toggle) return set(page.dataset.pane === toggle.dataset.paneToggle ? "chat" : toggle.dataset.paneToggle);
  });
  addEventListener("keydown", (e) => e.key === "Escape" && page.dataset.pane !== "chat" && set("chat"));
  // A click anywhere but on the sheet closes it. Not the button that opens it, whose click is the one that
  // has just opened it, nor a link (it leaves the page), nor the paragraph of the book shown over the sheet.
  document.addEventListener("click", (e) => {
    if (page.dataset.pane !== "fiche" || e.target.closest(".tutor-fiche, [data-pane-toggle], a, .reftip")) return;
    set("chat");
  });
  set("chat", false);
});

// Copy buttons: data-copy is the text, data-copy-url a path of this site.
document.addEventListener("click", async (e) => {
  const button = e.target.closest("[data-copy], [data-copy-url]");
  if (!button) return;
  const text = button.dataset.copyUrl ? new URL(button.dataset.copyUrl, location.origin).href : button.dataset.copy;
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    // Outside a secure context there is no clipboard API: select and copy by hand.
    const field = Object.assign(document.createElement("textarea"), { value: text });
    field.style.cssText = "position:fixed;opacity:0";
    document.body.append(field);
    field.select();
    document.execCommand("copy");
    field.remove();
  }
  const label = button.dataset.label ?? button.textContent;
  button.dataset.label = label;
  button.textContent = "Copié";
  clearTimeout(button.copied);
  button.copied = setTimeout(() => (button.textContent = label), 1500);
});

// A drop zone takes the files dropped on it, as if they were chosen.
document.addEventListener("dragover", (e) => e.target.closest?.("[data-drop]") && e.preventDefault());
document.addEventListener("drop", (e) => {
  const zone = e.target.closest?.("[data-drop]");
  const input = zone?.querySelector("input[type=file]");
  if (!input || !e.dataTransfer?.files.length) return;
  e.preventDefault();
  input.files = e.dataTransfer.files;
  input.dispatchEvent(new Event("change", { bubbles: true }));
});

// A mail address is never written whole in the page: the click joins its pieces.
document.addEventListener("click", (e) => {
  const a = e.target.closest("a.mail");
  if (!a) return;
  e.preventDefault();
  location.href = "mailto:" + a.dataset.parts.split("|").join("") + "?subject=" + encodeURIComponent("Suppression de mes données");
});

// A phone keyboard opens when a field takes the focus: a card does not ask for it before it is asked.
document.addEventListener("DOMContentLoaded", () => {
  if (matchMedia("(pointer: coarse)").matches) document.querySelector("form[data-enter-submit] [autofocus]")?.blur();
});
