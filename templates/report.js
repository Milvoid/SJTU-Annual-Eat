// Size the cross-document title snapshot once. Only its transform interpolates.
let fromLauncher = false;
if (location.protocol !== "file:") {
  const old = sessionStorage.getItem("annual-title-rect");
  sessionStorage.removeItem("annual-title-rect");
  if (old) {
    const from = JSON.parse(old),
      to = document.getElementById("cover-title").getBoundingClientRect();
    const style = document.documentElement.style;
    style.setProperty(
      "--title-from",
      "translate(" +
        from.x +
        "px," +
        from.y +
        "px) scale(" +
        from.width / to.width +
        "," +
        from.height / to.height +
        ")",
    );
    style.setProperty("--title-to", "translate(" + to.x + "px," + to.y + "px)");
    fromLauncher = true;
  }
}
const sections = [...document.querySelectorAll(".chapter")];
const marks = [...document.querySelectorAll(".dots a")];
marks.forEach((mark, i) => {
  mark.addEventListener("click", (e) => {
    e.preventDefault();
    sections[i].scrollIntoView();
  });
});
const meshFields = [...document.querySelector(".mesh").children];
const lampFields = [...pointerLight.children];
let lastScene = -1;
let current = -1;
function selectSection(next) {
  if (current === next) return;
  marks.forEach((mark, i) =>
    i === next
      ? mark.setAttribute("aria-current", "location")
      : mark.removeAttribute("aria-current"),
  );
  current = next;
}
// Both mesh stops share the same geometry in every chapter. Compositing the
// incoming opaque mesh over the outgoing one interpolates their pixels linearly.
function paintScene(y, section) {
  let index = section,
    t = 0;
  if (!motion.matches) {
    const height = innerHeight;
    index = 0;
    while (
      index + 1 < sectionTops.length &&
      sectionTops[index + 1] <= y + 0.18 * height
    )
      index++;
    if (index + 1 < sectionTops.length) {
      t = Math.max(
        0,
        Math.min(
          1,
          (y + 0.82 * height - sectionTops[index + 1]) / (0.64 * height),
        ),
      );
    }
  }
  if (lastScene === index + t) return;
  lastScene = index + t;
  for (let k = 0; k < meshFields.length; k++) {
    const value = String(k === index ? 1 : k === index + 1 ? t : 0);
    if (meshFields[k].style.opacity !== value) {
      meshFields[k].style.opacity = value;
      lampFields[k].style.opacity = value;
    }
  }
}
const steps = [...document.querySelectorAll(".step")];
const centers = [...document.querySelectorAll(".ring-value")];
const arcs = [...document.querySelectorAll(".arc.active")];
const bands = steps.map((step) => [
  Number(step.dataset.begin),
  Number(step.dataset.end),
]);
let lastProgress = -1;
let centerWidths = [];
let positions = [],
  sectionTops = [],
  pending = false;
function measure() {
  const mobile = matchMedia("(max-width:680px)").matches;
  positions = steps.map((step) => {
    const rect = step.firstElementChild.getBoundingClientRect();
    return (
      scrollY + rect.top + rect.height / 2 - innerHeight * (mobile ? 0.65 : 0.5)
    );
  });
  centerWidths = centers.map((node) => node.querySelector("b").offsetWidth);
  lastProgress = -1;
  sectionTops = sections.map((el) => el.getBoundingClientRect().top + scrollY);
  update();
}
function update() {
  pending = false;
  const y = scrollY;
  let section = 0;
  while (
    section + 1 < sectionTops.length &&
    sectionTops[section + 1] <= y + innerHeight * 0.38
  )
    section++;
  selectSection(section);
  paintScene(y, section);
  let i = 0;
  while (i + 1 < steps.length && y >= positions[i + 1]) i++;
  const j = Math.min(i + 1, steps.length - 1);
  const fraction =
    j === i ? 0 : (y - positions[i]) / (positions[j] - positions[i]);
  const f = Math.min(1, Math.max(0, (fraction - 0.2) / 0.6));
  const mix = f * f * (3 - 2 * f);
  // Most wheel frames are outside a transition. Leave the SVG untouched there.
  if (lastProgress === i + mix) return;
  lastProgress = i + mix;
  const weights = steps.map(
    (_, k) => (k === i ? 1 - mix : 0) + (k === j ? mix : 0),
  );
  // Align the right edges of both values throughout the handoff, then settle
  // the surviving value exactly in the middle of the ring.
  const phase = motion.matches ? Number(mix >= 0.5) : mix;
  const width = centerWidths[i] * (1 - phase) + centerWidths[j] * phase;
  centers.forEach((node, k) => {
    const weight = (k === i ? 1 - phase : 0) + (k === j ? phase : 0);
    const opacity = Math.max(0, 2 * weight - 1);
    node.style.opacity = opacity;
    if (opacity === 0) return;
    const shift = (k === i ? -1 : 1) * (1 - weight) * 32;
    node.style.transform = "translateY(" + shift + "px)";
    node.querySelector("b").style.transform =
      "translateX(" + (width - centerWidths[k]) / 2 + "px)";
  });
  arcs.forEach((arc, h) => {
    let opacity = 0;
    bands.forEach(([begin, end], k) => {
      if (h >= begin && h < end) opacity += weights[k];
    });
    arc.style.opacity = opacity;
  });
}
window.addEventListener(
  "scroll",
  () => {
    if (!pending) {
      pending = true;
      requestAnimationFrame(update);
    }
  },
  { passive: true },
);
new ResizeObserver(measure).observe(document.body);
window.addEventListener("resize", measure);
motion.addEventListener("change", measure);
measure();

let entryChapter = null;
let nextDrawing = 0;
// Lay out the final slots before the first paint. The starting zero is
// right-aligned in the integer field, and separators never enter a reel.
function prepareNumber(el) {
  const value = el.textContent;
  const units = (value.split(".")[0]).length - 1;
  const run = document.createElement("span");
  run.className = "number-run";
  run.setAttribute("aria-hidden", "true");
  const readable = document.createElement("span");
  readable.className = "sr";
  readable.textContent = value;
  for (const [index, char] of Array.from(value).entries()) {
    const part = document.createElement("span");
    part.style.setProperty("--ink-position", (index * 100 / Math.max(1, value.length - 1)) + "%");
    if (/\d/.test(char)) {
      part.className = "digit-slot";
      const from = index < units ? "" : "0";
      if (from !== char) {
        part.dataset.from = from;
        part.style.setProperty("--delay", Math.min(index, 6) * 22 + "ms");
      }
      const face = document.createElement("span");
      face.className = "digit-face";
      face.textContent = char;
      part.append(face);
    } else {
      part.textContent = char;
    }
    run.append(part);
  }
  el.replaceChildren(readable, run);
}
document.querySelectorAll(".hero-num,.card-num").forEach(prepareNumber);
function rollNumber(el) {
  if (!motion.matches) el.classList.add("rolling");
}
document.querySelector(".poster").classList.add("awaiting-reveal");
const reveal = new IntersectionObserver(
  (entries) => {
    for (const { target, isIntersecting } of entries) {
      if (!isIntersecting) continue;
      reveal.unobserve(target);
      const chapter = target.closest(".chapter");
      if (entryChapter !== chapter) {
        entryChapter
          ?.getAnimations({ subtree: true })
          .forEach((animation) => animation.cancel());
        entryChapter = chapter;
      }
      if (target.matches(".cover-group")) {
        draw(target.querySelector("svg"));
        if (!fromLauncher) appear(target.querySelector("h1"), 940);
        appear(target.querySelector("p"), 1020);
      } else if (target.matches(".heading")) {
        appear(target.firstElementChild);
        draw(target.querySelector("svg"));
      } else if (target.matches(".chart")) {
        target.querySelectorAll(".column").forEach((bar, i) => {
          animateNode(
            bar,
            [{ transform: "scaleY(0)" }, { transform: "scaleY(1)" }],
            { delay: i * 40, duration: 520, easing, fill: "backwards" },
          );
          const label = bar.querySelector("b");
          if (label)
            animateNode(label, [{ opacity: 0 }, { opacity: 1 }], {
              delay: i * 40 + 420,
              duration: 200,
              fill: "backwards",
            });
        });
      } else if (target.matches(".ring")) {
        target.querySelectorAll("svg g").forEach((hour, index) => {
          for (const arc of hour.querySelectorAll(".arc")) {
            arc.style.strokeDasharray = "1 2";
            animateNode(
              arc,
              [{ strokeDashoffset: 1 }, { strokeDashoffset: 0 }],
              {
                duration: 205,
                delay: index * 32,
                fill: "backwards",
                easing,
              },
            );
          }
        });
      } else if (target.matches("[data-count]")) rollNumber(target);
      else if (target.matches(".ranking")) {
        target
          .querySelectorAll(".proportion")
          .forEach((line, i) =>
            animateNode(
              line,
              [{ transform: "scaleX(0)" }, { transform: "scaleX(1)" }],
              { delay: i * 70, duration: 600, easing, fill: "backwards" },
            ),
          );
      } else if (target.matches(".place-metrics")) {
        target.querySelectorAll(".card-num").forEach(rollNumber);
      } else if (target.matches(".moment")) {
        const i = matchMedia("(max-width:680px)").matches
          ? 0
          : [...target.parentNode.children].indexOf(target);
        appear(target, i * 70);
        rollNumber(target.querySelector(".card-num"));
        const now = performance.now();
        const delay = Math.max(0, nextDrawing - now);
        draw(target.querySelector("svg"), delay);
        nextDrawing = now + delay + 1080;
      } else {
        // Grid order differs between desktop and phone. Reveal in reading order.
        target.classList.remove("awaiting-reveal");
        const cards = [...target.children].sort(
          (a, b) => a.offsetTop - b.offsetTop || a.offsetLeft - b.offsetLeft,
        );
        cards.forEach((card, i) =>
          animateNode(card, [{ opacity: 0 }, { opacity: 1 }], {
            delay: 60 * i, duration: 320, easing: "ease-out", fill: "backwards",
          }),
        );
      }
    }
  },
  { threshold: 0.12 },
);
document
  .querySelectorAll(
    ".cover-group,.heading,.chart,.ring,[data-count],.ranking,.place-metrics,.moment,.poster",
  )
  .forEach((el) => reveal.observe(el));
const months = [...document.querySelectorAll(".month")];
months.forEach((button) =>
  button.addEventListener("click", () => {
    const active = button.getAttribute("aria-pressed") !== "true";
    months.forEach((b) =>
      b.setAttribute("aria-pressed", String(active && b === button)),
    );
  }),
);
document.querySelector("#export").addEventListener("click", () => {
  const bytes = Uint8Array.from(
    atob(document.querySelector("#backup").textContent.trim()),
    (c) => c.charCodeAt(0),
  );
  const url = URL.createObjectURL(
    new Blob([bytes], { type: "application/json" }),
  );
  const a = document.createElement("a");
  a.href = url;
  a.download = "eat-data.json";
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
});
if (location.protocol === "file:") {
  document.querySelector("#download").href = location.href.split("#")[0];
  const regen = document.querySelector("#regenerate");
  if (regen.dataset.origin) regen.href = regen.dataset.origin + "/";
  else {
    regen.removeAttribute("href");
    regen.setAttribute("aria-disabled", "true");
  }
} else keepAlive();

// Hit surfaces stay still: only the column inside each button is displaced.
const bars = document.querySelector(".bars");
let magnetFrame = 0,
  magnetX = 0;
function clearBars() {
  cancelAnimationFrame(magnetFrame);
  magnetFrame = 0;
  for (const month of months) {
    month.style.removeProperty("--lift");
    month.style.removeProperty("--boost");
  }
}
bars.addEventListener(
  "pointermove",
  (event) => {
    if (!finePointer.matches || motion.matches || event.pointerType === "touch")
      return;
    magnetX = event.clientX;
    if (magnetFrame) return;
    magnetFrame = requestAnimationFrame(() => {
      magnetFrame = 0;
      const rects = months.map((el) => el.getBoundingClientRect());
      rects.forEach((rect, i) => {
        const distance = Math.abs(magnetX - rect.left - rect.width / 2);
        const weight = Math.max(0, 1 - distance / (rect.width * 1.35));
        months[i].style.setProperty("--lift", -4 * weight + "px");
        months[i].style.setProperty("--boost", String(0.48 * weight));
      });
    });
  },
  { passive: true },
);
bars.addEventListener("pointerleave", clearBars);

const ring = document.querySelector(".ring"),
  probe = ring.querySelector(".ring-probe");
let inspected;
function clearHour() {
  inspected?.classList.remove("inspecting");
  inspected = null;
  probe.hidden = true;
}
ring.addEventListener("pointerover", (event) => {
  const hour = event.target.closest("g[data-visits]");
  if (!hour || event.pointerType === "touch" || !finePointer.matches) {
    clearHour();
    return;
  }
  if (hour === inspected) return;
  clearHour();
  inspected = hour;
  hour.classList.add("inspecting");
  probe.querySelector("b").textContent = hour.dataset.visits;
  probe.querySelector("small").textContent = hour.dataset.time;
  probe.hidden = false;
});
ring.addEventListener("pointerleave", clearHour);

const ranking = document.querySelector(".ranking");
function clearRow() {
  ranking.classList.remove("tracking");
}
ranking.addEventListener("pointerover", (event) => {
  if (event.pointerType === "touch" || !finePointer.matches || motion.matches)
    return;
  const row = event.target.closest(".rank");
  if (!row || row.contains(event.relatedTarget)) return;
  const rect = row.getBoundingClientRect();
  ranking.style.setProperty(
    "--row-y",
    rect.top - ranking.getBoundingClientRect().top + "px",
  );
  ranking.style.setProperty("--row-scale", rect.height / 50);
  ranking.classList.add("tracking");
});
ranking.addEventListener("pointerleave", clearRow);
function resetChartHover() {
  clearBars();
  clearHour();
  clearRow();
}
motion.addEventListener("change", resetChartHover);
finePointer.addEventListener("change", resetChartHover);
window.addEventListener("blur", resetChartHover);
document.addEventListener(
  "pointerdown",
  (event) => {
    if (event.pointerType === "touch") resetChartHover();
  },
  { passive: true },
);
