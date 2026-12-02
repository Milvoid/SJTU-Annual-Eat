const get = (id) => document.getElementById(id);
const shell = document.querySelector(".shell"),
  card = document.querySelector(".start-card"),
  surface = document.querySelector(".surface");
const windows = /Windows/i.test(navigator.platform + " " + navigator.userAgent);
if (windows) document.documentElement.classList.add("windows");
const pasteHint = windows ? "paste_hint_win" : "paste_hint_mac";
// Use the actual shortcut supplied by the localized hint for the keycap glyphs.
const chord = copy[pasteHint].match(/(⌘|Ctrl)\+?(V)/);
if (chord) {
  const modifier = document.querySelector(".keys .modifier");
  modifier.textContent = chord[1];
  modifier.classList.toggle("key-ctrl", windows);
  document.querySelector(".keys .letter").textContent = chord[2];
}
let pasteWave;
let state = "welcome",
  busy = false,
  lastFocus = 0;
const message = (key) => copy[key] ?? copy.error_network;
function layout(change) {
  const before = card.getBoundingClientRect();
  change();
  const after = card.getBoundingClientRect();
  animateNode(
    document.querySelector(".artboard"),
    [
      { transform: "translateY(" + (before.top - after.top) + "px)" },
      { transform: "none" },
    ],
    { duration: 400, easing },
  );
  animateNode(
    surface,
    [
      {
        transform:
          "translateY(" +
          (before.top - after.top) +
          "px) scaleY(" +
          before.height / after.height +
          ")",
      },
      { transform: "none" },
    ],
    { duration: 400, easing },
  );
}
function show(next, key) {
  if (next === state && get("message").textContent === message(key)) return;
  const old = state;
  if (old !== next && !motion.matches) {
    const outgoing = get("message").cloneNode(true);
    const rect = get("message").getBoundingClientRect();
    outgoing.removeAttribute("id");
    outgoing.setAttribute("aria-hidden", "true");
    Object.assign(outgoing.style, {
      position: "fixed",
      pointerEvents: "none",
      textAlign: "center",
      left: rect.left + "px",
      top: rect.top + "px",
      width: rect.width + "px",
    });
    document.body.append(outgoing);
    outgoing
      .animate(
        [
          { opacity: 1, transform: "none" },
          { opacity: 0, transform: "translateY(-8px)" },
        ],
        { duration: 160, easing },
      )
      .finished.finally(() => outgoing.remove())
      .catch(() => {});
  }
  layout(() => {
    state = next;
    shell.dataset.state = next;
    document
      .querySelectorAll("[data-panel]")
      .forEach((panel) => (panel.hidden = panel.dataset.panel !== next));
    document
      .querySelectorAll("[data-art]")
      .forEach(
        (panel) =>
          (panel.hidden =
            panel.dataset.art !== (next === "error" ? "welcome" : next)),
      );
    get("message").textContent = message(key);
  });
  if (old !== next) {
    appear(document.querySelector(".content"));
    draw(document.querySelector("[data-art]:not([hidden]) svg"));
  }
}
function toggle(button, id) {
  const panel = get(id);
  layout(() => {
    panel.hidden = !panel.hidden;
    button.setAttribute("aria-expanded", String(!panel.hidden));
    if (id === "range" || id === "import") {
      const other = id === "range" ? "import" : "range";
      get(other).hidden = true;
      get(other + "-toggle").setAttribute("aria-expanded", "false");
    }
  });
  if (!panel.hidden) appear(panel);
}
get("begin").oninput = () => (get("end").min = get("begin").value);
get("end").oninput = () => (get("begin").max = get("end").value);
get("range-toggle").onclick = (e) => toggle(e.currentTarget, "range");
get("import-toggle").onclick = (e) => toggle(e.currentTarget, "import");
get("manual").onclick = (e) => {
  toggle(e.currentTarget, "manual-form");
  if (!get("manual-form").hidden) get("address").focus();
};
function fail(key, status) {
  if (key === "paste_error") {
    show("paste", key);
    animateNode(
      card,
      [0, -6, 6, -3, 0].map((x) => ({ transform: "translateX(" + x + "px)" })),
      { duration: 300 },
    );
  } else if (key === "error_empty") {
    show("welcome", key);
  } else {
    const phase =
      state === "progress" ? get("message").textContent : copy.progress_auth;
    get("detail").textContent = phase + " " + status;
    show("error", key);
  }
}
async function login() {
  if (busy) return;
  if (!get("begin").validity.valid || !get("end").validity.valid) {
    show("welcome", "range_hint");
    if (get("range").hidden) toggle(get("range-toggle"), "range");
    return;
  }
  busy = true;
  const popup = window.open("about:blank", "_blank");
  if (popup) popup.opener = null;
  try {
    const resp = await fetch("/auth", { method: "POST" });
    if (!resp.ok) {
      if (popup) popup.close();
      const error = await resp.json();
      fail(error.error, resp.status);
      return;
    }
    const { url } = await resp.json();
    get("login-fallback")?.remove();
    if (popup) popup.location.replace(url);
    else {
      // The link remains actionable when the browser blocks a new window.
      const link = document.createElement("a");
      link.href = url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.className = "button";
      link.textContent = copy.login_button;
      link.id = "login-fallback";
      document.querySelector("[data-panel=paste]").prepend(link);
    }
    get("address").value = "";
    show("paste", pasteHint);
  } catch {
    if (popup) popup.close();
    fail("error_network", 0);
  } finally {
    busy = false;
  }
}
get("login").onclick = login;
get("retry").onclick = login;
function nudge() {
  if (
    state !== "paste" ||
    document.hidden ||
    performance.now() - lastFocus < 500
  )
    return;
  lastFocus = performance.now();
  animateNode(
    document.querySelector(".key-flash"),
    [{ opacity: 0 }, { opacity: 0.55 }, { opacity: 0 }],
    { duration: 340, easing: smallSpring },
  );
  document
    .querySelectorAll(".keys .key")
    .forEach((key) =>
      animateNode(
        key,
        [
          { transform: "translateY(0)" },
          { transform: "translateY(2px)" },
          { transform: "translateY(0)" },
        ],
        { duration: 340, easing: smallSpring },
      ),
    );
}
window.addEventListener("focus", nudge);
document.addEventListener("visibilitychange", nudge);

async function generate(kind, body) {
  if (busy) return;
  busy = true;
  try {
    if (kind === "import") show("progress", "progress_build");
    const resp = await fetch("/" + kind, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body,
    });
    const reader = resp.body.pipeThrough(new TextDecoderStream()).getReader();
    let buffer = "",
      ready = false,
      failed = false;
    function consume(line) {
      if (!line.trim()) return;
      const event = JSON.parse(line);
      if (event.progress === "progress_auth" && state === "paste") {
        pasteWave = animateNode(
          document.querySelector(".wave-window i"),
          [
            { transform: "scale(.04)", opacity: 0 },
            { opacity: 1, offset: 0.22 },
            { transform: "scale(1.18)", opacity: 0 },
          ],
          { duration: 800, easing: "ease-out" },
        );
      }
      if (event.progress) {
        get("address").value = "";
        show("progress", event.progress);
      }
      if (event.error) {
        failed = true;
        fail(event.error, event.code ?? resp.status);
      }
      if (event.result === "ready") ready = true;
    }
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += value;
      let end;
      while ((end = buffer.indexOf("\n")) >= 0) {
        consume(buffer.slice(0, end));
        buffer = buffer.slice(end + 1);
      }
    }
    consume(buffer);
    if (ready) {
      if (pasteWave) await pasteWave.finished.catch(() => {});
      const glow = getComputedStyle(card, "::before").opacity;
      card.style.setProperty("--exit-glow", glow);
      shell.classList.add("finishing");
      const frames = [
        { opacity: 1, transform: "scale(1)" },
        { opacity: 0, transform: "scale(1.025)" },
      ];
      const options = { duration: 210, easing, fill: "forwards" };
      for (const el of document.querySelectorAll(
        ".content > :not(h1),.artboard",
      ))
        animateNode(el, frames, options);
      const transition = animateNode(surface, frames, options);
      if (transition) await transition.finished.catch(() => {});
      sessionStorage.setItem(
        "annual-title-rect",
        JSON.stringify(
          document.querySelector("h1").getBoundingClientRect().toJSON(),
        ),
      );
      location.assign("/report");
    } else if (!failed) fail("error_network", resp.status);
  } catch {
    fail("error_network", 0);
  } finally {
    busy = false;
  }
}
function submit(text) {
  if (state !== "paste") return;
  generate(
    "fetch",
    JSON.stringify({
      Address: text,
      Start: get("begin").value,
      End: get("end").value,
    }),
  );
}
document.addEventListener("paste", (e) => {
  if (state === "paste") {
    submit(e.clipboardData.getData("text/plain"));
  }
});
get("manual-form").onsubmit = (e) => {
  e.preventDefault();
  submit(get("address").value);
};
get("file").onchange = (e) => {
  const file = e.target.files[0];
  if (file) generate("import", file);
  e.target.value = "";
};
draw(document.querySelector(".plate"));
keepAlive();
