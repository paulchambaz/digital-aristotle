const refs = document.querySelector(".refs");
if (refs) {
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
    const src = refs.querySelector(`[data-ref="${el.dataset.ref}"]`);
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
}
