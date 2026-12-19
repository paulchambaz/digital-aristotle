// Dictating to the tutor. The microphone is recorded in the page, cut into segments at the silences,
// and each segment is written down by the server (Whisper, on this machine) while the student goes on
// talking; what is left at the end is the last segment only.
//
//   - the button of the field: one click starts, the next one stops; the text is put in the field.
// While the student talks, the text comes into the field: a segment that is not over yet is written down
// again every second or two, and its text is replaced by the final one when the pause comes.
//
//   - the space bar held for half a second in the field: starts; letting go stops, writes down the
//     rest, and sends the message.
{
  const RATE = 16000;
  // ms of space bar that make a dictation, and whether letting go sends: both are chosen in the account.
  const hold = () => Number(document.documentElement.dataset.voiceHold) || 500;
  const sends = () => document.documentElement.dataset.voiceSend !== "no";
  const CUT = 0.7; // s of silence that end a segment
  const LONGEST = 15; // s, a segment is cut there even if the student does not pause
  const SHORTEST = 0.25; // s of speech: less is a click, not a word
  const PREROLL = 0.15; // s kept before the first sound
  const DRAFTS = 0.7; // s of speech before the first draft: on less, Whisper invents words
  const LIVE = 0.6; // s of new speech between two drafts of the segment going on
  const IDLE = 60000; // ms after which the microphone is let go

  const WORKLET = `registerProcessor("tap", class extends AudioWorkletProcessor {
    process(inputs) {
      const ch = inputs[0][0];
      if (ch) this.port.postMessage(ch.slice());
      return true;
    }
  });`;

  let mic = null; // { stream, ctx, node, source }
  let idle;
  let job = null; // the recording going on: { form, mode, chunks, ..., sent: [] }
  let busy = false; // writing down the end of a recording

  const form = () => document.querySelector("form[data-voice]");
  const statusOf = (f) => f.querySelector(".voice-status");

  function say(f, text, kind) {
    const el = statusOf(f);
    if (!el) return;
    el.hidden = !text;
    el.className = "voice-status" + (kind ? " " + kind : "");
    el.textContent = text || "";
    const hint = f.querySelector("[data-hint]");
    if (hint) hint.classList.toggle("!hidden", !!text);
    clearTimeout(el.timer);
    if (kind === "error") el.timer = setTimeout(() => say(f, ""), 6000);
  }

  async function open() {
    clearTimeout(idle);
    if (mic) return mic;
    const stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, channelCount: 1 } });
    const ctx = new AudioContext();
    const url = URL.createObjectURL(new Blob([WORKLET], { type: "text/javascript" }));
    try {
      await ctx.audioWorklet.addModule(url);
    } finally {
      URL.revokeObjectURL(url);
    }
    const source = ctx.createMediaStreamSource(stream);
    const node = new AudioWorkletNode(ctx, "tap");
    node.port.onmessage = (e) => job && hear(e.data, ctx.sampleRate);
    source.connect(node);
    mic = { stream, ctx, node, source };
    return mic;
  }

  // The microphone stays open between two dictations, so that no word is lost at the start; it is let go
  // after a while, which also puts out the light of the browser.
  function release() {
    if (!mic) return;
    mic.stream.getTracks().forEach((t) => t.stop());
    mic.ctx.close();
    mic = null;
  }
  const later = () => {
    clearTimeout(idle);
    idle = setTimeout(() => !job && !busy && release(), IDLE);
  };
  addEventListener("pagehide", release);

  // ---- hearing

  function hear(input, rate) {
    const j = job;
    let sum = 0;
    for (const s of input) sum += s * s;
    const rms = Math.sqrt(sum / input.length);
    const voiced = rms > Math.max(0.012, j.noise * 2.5);
    if (!voiced) j.noise = 0.95 * j.noise + 0.05 * rms;

    // Down to 16 kHz, by the mean of the samples that fall together.
    const ratio = rate / RATE;
    const out = [];
    for (const s of input) {
      j.sum += s;
      j.count++;
      j.phase++;
      if (j.phase >= ratio) {
        out.push(j.sum / j.count);
        j.sum = j.count = 0;
        j.phase -= ratio;
      }
    }
    const chunk = Float32Array.from(out);
    j.chunks.push(chunk);
    j.total += chunk.length;
    if (voiced) {
      j.voiced += chunk.length;
      j.quiet = 0;
    } else {
      j.quiet += chunk.length;
    }
    j.level = Math.min(1, rms * 12);
    j.form.style.setProperty("--level", j.level.toFixed(2));

    if (j.voiced === 0) {
      while (j.chunks.length > 1 && j.total - j.chunks[0].length >= PREROLL * RATE) j.total -= j.chunks.shift().length;
    } else if ((j.voiced >= SHORTEST * RATE && j.quiet >= CUT * RATE) || j.total >= LONGEST * RATE) {
      cut(j, SHORTEST);
    } else if (j.voiced >= DRAFTS * RATE && !j.drafting && !j.results.includes(null) && j.total - j.draftAt >= LIVE * RATE) {
      draft(j);
    }
  }

  // samples is what has been heard of the segment going on.
  function samples(j) {
    const all = new Float32Array(j.total);
    let at = 0;
    for (const c of j.chunks) {
      all.set(c, at);
      at += c.length;
    }
    return all;
  }

  // draft writes down the segment going on, which is not over: its text shows until the final one comes.
  // Whisper does one thing at a time, so a draft is not asked for while a final text is awaited.
  function draft(j) {
    const of = j.draftOf;
    j.drafting = true;
    j.draftAt = j.total;
    write(j.form, wav(samples(j)))
      .then((text) => {
        if (j.draftOf === of && !j.over) {
          j.draft = text;
          paint(j);
        }
      })
      .catch(() => {})
      .finally(() => (j.drafting = false));
  }

  // paint shows in the field what has been written down so far, in the order it was said: the final
  // texts, then the draft of the segment going on if everything before it is final.
  function paint(j) {
    const parts = [];
    for (const r of j.results) {
      if (r === null) break;
      parts.push(r);
    }
    if (parts.length === j.results.length) parts.push(j.draft);
    const text = parts.filter(Boolean).join(" ");
    const lead = j.before && !/\s$/.test(j.before) ? " " : "";
    const tail = j.after && !/^\s/.test(j.after) ? " " : "";
    const head = j.before + (text ? lead + text : "");
    j.field.value = head + (text ? tail : "") + j.after;
    j.field.setSelectionRange(head.length, head.length);
    j.field.dispatchEvent(new Event("input", { bubbles: true }));
  }

  // cut sends the segment heard so far, if it holds speech; its text takes the place of the draft.
  function cut(j, least) {
    if (j.voiced >= least * RATE) {
      const i = j.results.push(null) - 1;
      j.sent.push(
        write(j.form, wav(samples(j)))
          .catch((err) => {
            j.error = err.message;
            return "";
          })
          .then((text) => {
            j.results[i] = text;
            if (!j.over) paint(j);
            return text;
          }),
      );
    }
    j.chunks = [];
    j.total = j.voiced = j.quiet = j.draftAt = 0;
    j.draft = "";
    j.draftOf++;
  }

  function wav(samples) {
    const buf = new ArrayBuffer(44 + samples.length * 2);
    const v = new DataView(buf);
    const text = (at, s) => [...s].forEach((c, i) => v.setUint8(at + i, c.charCodeAt(0)));
    text(0, "RIFF");
    v.setUint32(4, 36 + samples.length * 2, true);
    text(8, "WAVEfmt ");
    v.setUint32(16, 16, true);
    v.setUint16(20, 1, true); // PCM
    v.setUint16(22, 1, true); // mono
    v.setUint32(24, RATE, true);
    v.setUint32(28, RATE * 2, true);
    v.setUint16(32, 2, true);
    v.setUint16(34, 16, true);
    text(36, "data");
    v.setUint32(40, samples.length * 2, true);
    samples.forEach((s, i) => v.setInt16(44 + i * 2, Math.max(-1, Math.min(1, s)) * 0x7fff, true));
    return new Blob([buf], { type: "audio/wav" });
  }

  // write asks the server for the text of a segment.
  async function write(f, blob) {
    let res;
    try {
      const url = new URL(f.dataset.voiceUrl, location.href);
      url.searchParams.set("lang", f.querySelector("[data-voice-lang]")?.value || "fr");
      res = await fetch(url, { method: "POST", headers: { "Content-Type": "audio/wav" }, body: blob });
    } catch {
      throw new Error("Le serveur ne répond pas.");
    }
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || "La transcription a échoué.");
    return data.text || "";
  }

  // ---- recording

  // start returns false when the recording was stopped before the microphone was there.
  async function start(f, mode) {
    if (job || busy) return false;
    const field = f.querySelector("textarea");
    const mine = (job = { form: f, mode, field, before: field.value.slice(0, field.selectionStart), after: field.value.slice(field.selectionEnd),
      chunks: [], total: 0, voiced: 0, quiet: 0, sum: 0, count: 0, phase: 0, noise: 0.004, level: 0, opening: true,
      sent: [], results: [], draft: "", draftOf: 0, drafting: false, draftAt: 0, error: "" });
    try {
      await open();
    } catch (err) {
      job = null;
      say(f, err.name === "NotAllowedError" ? "Le micro est refusé : autorise-le dans le navigateur." : "Pas de micro disponible.", "error");
      return false;
    }
    mine.opening = false;
    field.readOnly = true; // the dictation owns the field until it ends
    f.classList.add("voice-on");
    f.querySelector("[data-voice-toggle]")?.setAttribute("aria-pressed", "true");
    say(f, "J'écoute…", "live");
    if (mine.stop) finish(mine.stop);
    return true;
  }

  // finish ends the recording: what is "send" also sends the message; "keep" only fills the field;
  // "drop" throws it away.
  async function finish(how) {
    const j = job;
    if (!j) return;
    if (j.opening) {
      j.stop = how;
      return;
    }
    job = null;
    busy = true;
    const f = j.form;
    f.classList.remove("voice-on");
    f.style.removeProperty("--level");
    f.querySelector("[data-voice-toggle]")?.setAttribute("aria-pressed", "false");
    const field = j.field;
    if (how === "drop") {
      j.over = true;
      field.value = j.before + j.after;
      field.setSelectionRange(j.before.length, j.before.length);
      field.readOnly = false;
      busy = false;
      say(f, "");
      later();
      return;
    }
    cut(j, SHORTEST * 0.6);
    j.draft = "";
    paint(j);
    say(f, "Transcription…", "wait");
    try {
      const text = (await Promise.all(j.sent)).join(" ").replace(/\s+/g, " ").trim();
      j.over = true;
      paint(j);
      if (!text) {
        say(f, j.error || "Je n'ai rien entendu.", "error");
      } else {
        say(f, j.error, j.error ? "error" : "");
        const sending = [...f.querySelectorAll("[type=submit]")].some((b) => b.disabled);
        if (how === "send" && !sending) f.requestSubmit();
        else if (how === "send") say(f, "Le tuteur répond encore, ton texte est gardé. Envoie-le après.", "error");
      }
    } finally {
      j.over = true;
      field.readOnly = false;
      if (!coarse()) field.focus(); // on a phone it would open the keyboard over what was said
      busy = false;
      later();
    }
  }

  // ---- the language: it is kept from one page to the next

  const langs = () => document.querySelectorAll("[data-voice-lang]");
  const restore = () => langs().forEach((el) => {
    const saved = localStorage.getItem("voice-lang") || document.documentElement.dataset.voiceLang;
    if (saved && [...el.options].some((o) => o.value === saved)) el.value = saved;
  });
  document.addEventListener("DOMContentLoaded", restore);
  document.addEventListener("htmx:load", restore);
  document.addEventListener("change", (e) => e.target.matches?.("[data-voice-lang]") && localStorage.setItem("voice-lang", e.target.value));

  // ---- the button

  const coarse = () => matchMedia("(pointer: coarse)").matches;
  document.addEventListener("click", (e) => {
    const b = e.target.closest("[data-voice-toggle]");
    if (!b) return;
    const f = b.closest("form");
    if (job) finish("keep");
    else start(f, "button");
    if (!coarse()) f.querySelector("textarea")?.focus();
  });

  // ---- the space bar

  let held = null; // { timer, field, active }
  const spaceIn = (e) => e.code === "Space" && !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey && !e.isComposing;
  const target = (e) => (e.target.matches?.("form[data-voice] textarea") ? e.target : null);

  document.addEventListener("keydown", (e) => {
    const field = target(e);
    if (e.key === "Escape" && job) return finish("drop");
    if (!field || !spaceIn(e)) return;
    if (e.repeat) {
      // Holding the key must not write spaces: the first one is enough, and it goes away if this is a dictation.
      if (held?.field === field) e.preventDefault();
      return;
    }
    if (job || busy) return;
    held = { field, active: false };
    held.timer = setTimeout(async () => {
      const h = held;
      if (!h) return;
      h.active = true;
      const at = field.selectionStart;
      if (field.selectionEnd === at && at > 0 && field.value[at - 1] === " ") field.setRangeText("", at - 1, at, "end");
      if (!(await start(field.form, "space"))) held = null;
    }, hold());
  });

  document.addEventListener("keyup", (e) => {
    if (e.code !== "Space" || !held) return;
    const h = held;
    held = null;
    clearTimeout(h.timer);
    if (h.active) {
      e.preventDefault();
      finish(sends() ? "send" : "keep");
    }
  });

  addEventListener("blur", () => {
    if (held) {
      clearTimeout(held.timer);
      if (held.active) finish("keep");
      held = null;
    } else if (job?.mode === "space") finish("keep");
  });
}
