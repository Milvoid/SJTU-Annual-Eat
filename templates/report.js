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
const light = document.querySelector(".light");
const glowOffsets = [
  [0, 0],
  [4, -2],
  [-5, 5],
  [-2, -4],
  [3, 4],
  [0, 0],
];
let current = -1;
function selectSection(next) {
  if (current === next) return;
  marks.forEach((mark, i) =>
    i === next
      ? mark.setAttribute("aria-current", "location")
      : mark.removeAttribute("aria-current"),
  );
  const [x, y] = glowOffsets[next],
    [lastX, lastY] = glowOffsets[Math.max(0, current)];
  if (light.glowShift) light.glowShift.cancel();
  light.glowShift = animateNode(
    light,
    [
      { transform: "translate(" + lastX + "%," + lastY + "%)" },
      { transform: "translate(" + x + "%," + y + "%)" },
    ],
    { duration: 1200, easing, composite: "add", fill: "forwards" },
  );
  light.style.opacity = [1, 0.85, 0.74, 0.95, 0.82, 1][next];
  current = next;
}
const steps = [...document.querySelectorAll(".step")];
const centers = [...document.querySelectorAll(".ring-value")];
const arcs = [...document.querySelectorAll(".arc.active")];
const bands = steps.map((step) => [
  Number(step.dataset.begin),
  Number(step.dataset.end),
]);
let lastProgress = -1;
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
  centers.forEach((node, k) => (node.style.opacity = weights[k]));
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
measure();

let entryChapter = null;
let nextDrawing = 0;
function countUp(el) {
  if (motion.matches) return;
  const exact = el.dataset.count,
    value = Number(exact),
    start = performance.now();
  function frame(now) {
    const t = Math.min(1, (now - start) / 900);
    if (motion.matches || t === 1 || !entryChapter?.contains(el)) {
      el.textContent = exact;
      return;
    }
    el.textContent = (value * (1 - (1 - t) ** 3)).toFixed(2);
    requestAnimationFrame(frame);
  }
  requestAnimationFrame(frame);
}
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
            { delay: i * 55, duration: 520, easing, fill: "backwards" },
          );
          const label = bar.querySelector("b");
          if (label)
            animateNode(label, [{ opacity: 0 }, { opacity: 1 }], {
              delay: i * 55 + 420,
              duration: 200,
              fill: "backwards",
            });
        });
      } else if (target.matches(".ring")) {
        for (const arc of target.querySelectorAll(".arc")) {
          arc.style.strokeDasharray = "1 2";
          animateNode(arc, [{ strokeDashoffset: 1 }, { strokeDashoffset: 0 }], {
            duration: 850,
            easing,
          });
        }
      } else if (target.matches("[data-count]")) countUp(target);
      else if (target.matches(".ranking")) {
        target
          .querySelectorAll(".proportion")
          .forEach((line, i) =>
            animateNode(
              line,
              [{ transform: "scaleX(0)" }, { transform: "scaleX(1)" }],
              { delay: i * 80, duration: 600, easing, fill: "backwards" },
            ),
          );
      } else if (target.matches(".moment")) {
        const i = matchMedia("(max-width:680px)").matches
          ? 0
          : [...target.parentNode.children].indexOf(target);
        appear(target, i * 80);
        const now = performance.now();
        const delay = Math.max(0, nextDrawing - now);
        draw(target.querySelector("svg"), delay);
        nextDrawing = now + delay + 1080;
      } else {
        appear(target);
        target.querySelectorAll(".tile .art").forEach((svg) => draw(svg));
      }
    }
  },
  { threshold: 0.12 },
);
document
  .querySelectorAll(
    ".cover-group,.heading,.chart,.ring,[data-count],.ranking,.moment,.poster",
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
