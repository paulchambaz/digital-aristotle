// A reference to a paragraph of the book ("§ 13"): hover or tap it to read the paragraph. The
// paragraphs are in a hidden .refs that may arrive after the page, as the sheet beside the tutor does.
{
  const refsOf = () => document.querySelector(".refs");
  const tip = document.createElement("div");
  tip.className = "reftip sheet";
  tip.hidden = true;
  document.body.append(tip);
  let timer;
  let owner = null;

  const hide = () => {
    tip.hidden = true;
    owner = null;
  };
  const later = () => {
    clearTimeout(timer);
    timer = setTimeout(hide, 180);
  };
  const show = (el) => {
    clearTimeout(timer);
    const src = refsOf()?.querySelector(`[data-ref="${el.dataset.ref}"]`);
    if (!src) return;
    owner = el;
    tip.innerHTML = src.innerHTML;
    tip.hidden = false;
    const at = el.getBoundingClientRect();
    const w = tip.offsetWidth;
    const h = tip.offsetHeight;
    const left = Math.max(8, Math.min(at.left, innerWidth - w - 8));
    const below = at.bottom + 8;
    tip.style.left = `${left}px`;
    tip.style.top = `${below + h > innerHeight && at.top - h - 8 > 0 ? at.top - h - 8 : below}px`;
  };

  document.addEventListener("mouseover", (e) => {
    const el = e.target.closest?.(".sect[data-ref]");
    if (el) show(el);
    else if (e.target.closest?.(".reftip")) clearTimeout(timer);
    else if (owner) later();
  });
  document.addEventListener("focusin", (e) => {
    const el = e.target.closest?.(".sect[data-ref]");
    if (el) show(el);
  });
  document.addEventListener("focusout", later);
  document.addEventListener("click", (e) => {
    const el = e.target.closest?.(".sect[data-ref]");
    if (el) owner === el && !tip.hidden ? hide() : show(el);
    else if (!e.target.closest?.(".reftip")) hide();
  });
  addEventListener("keydown", (e) => e.key === "Escape" && hide());
  addEventListener("scroll", hide, { passive: true });

  // In the conversation the tutor writes "§ 13": once the paragraphs are known, it becomes a reference too.
  const mark = /§\s*(\d+)/g;
  const linkify = (root) => {
    const refs = refsOf();
    if (!refs) return;
    const found = [];
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode: (n) => (/§\s*\d/.test(n.nodeValue) && !n.parentElement.closest(".sect, a, code, pre, math") ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_REJECT),
    });
    for (let n = walker.nextNode(); n; n = walker.nextNode()) found.push(n);
    for (const node of found) {
      const out = document.createDocumentFragment();
      let last = 0;
      for (const m of node.nodeValue.matchAll(mark)) {
        if (!refs.querySelector(`[data-ref="${m[1]}"]`)) continue;
        out.append(node.nodeValue.slice(last, m.index));
        const span = document.createElement("span");
        span.className = "sect";
        span.dataset.ref = m[1];
        span.tabIndex = 0;
        span.textContent = m[0];
        out.append(span);
        last = m.index + m[0].length;
      }
      if (last === 0) continue;
      out.append(node.nodeValue.slice(last));
      node.replaceWith(out);
    }
  };
  let pending;
  const scan = () => {
    clearTimeout(pending);
    pending = setTimeout(() => document.querySelectorAll(".say.md").forEach(linkify), 150);
  };
  document.addEventListener("DOMContentLoaded", () => {
    for (const log of document.querySelectorAll("[role=log]")) new MutationObserver(scan).observe(log, { childList: true, subtree: true });
    scan();
  });
  document.addEventListener("htmx:afterSwap", (e) => e.target.matches?.("[data-fiche]") && scan());
}
