// Special characters under a field (course.json, "keyboard"): a click on a key writes it where the
// cursor is, Alt + letter does the same with the keyboard. A shift key switches to capitals.
(() => {
  const group = (field) => field.id && document.querySelector(`[data-keys-for="${field.id}"]`);

  const insert = (field, text) => {
    const from = field.selectionStart ?? field.value.length;
    const to = field.selectionEnd ?? from;
    field.setRangeText(text, from, to, "end");
    field.dispatchEvent(new Event("input", { bubbles: true }));
    field.focus();
  };

  const upper = (keys) => keys.querySelector("[data-key-shift]")?.getAttribute("aria-pressed") === "true";
  const base = (c) => c.normalize("NFD")[0].toLowerCase();

  document.addEventListener("click", (e) => {
    const shift = e.target.closest("[data-key-shift]");
    const key = e.target.closest("[data-key]");
    const keys = (shift || key)?.closest("[data-keys-for]");
    if (!keys) return;
    if (shift) {
      const on = shift.getAttribute("aria-pressed") !== "true";
      shift.setAttribute("aria-pressed", String(on));
      keys.querySelectorAll("[data-key]").forEach((k) => {
        k.textContent = on ? k.dataset.key.toUpperCase() : k.dataset.key;
      });
      return;
    }
    const field = document.getElementById(keys.dataset.keysFor);
    if (field) insert(field, upper(keys) || e.shiftKey ? key.dataset.key.toUpperCase() : key.dataset.key);
  });

  // Alt + a letter writes the character of the course that starts with it: Alt+a gives ā.
  document.addEventListener("keydown", (e) => {
    if (!e.altKey || e.ctrlKey || e.metaKey) return;
    const field = e.target;
    const keys = field instanceof HTMLElement && group(field);
    if (!keys) return;
    const letter = e.code.startsWith("Key") ? e.code.slice(3).toLowerCase() : "";
    const key = [...keys.querySelectorAll("[data-key]")].find((k) => base(k.dataset.key) === letter);
    if (!key) return;
    e.preventDefault();
    insert(field, e.shiftKey || upper(keys) ? key.dataset.key.toUpperCase() : key.dataset.key);
  });
})();
