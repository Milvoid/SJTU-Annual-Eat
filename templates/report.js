const chapters = [...document.querySelectorAll(".chapter")];
const nav = [...document.querySelectorAll(".dots a")];
const steps = [...document.querySelectorAll(".step")];
const centers = [...document.querySelectorAll(".ring-value")];
const arcs = [...document.querySelectorAll(".arc")];
const bands = steps.map((el) => [+el.dataset.begin, +el.dataset.end]);
const root = document.documentElement;
const style = root.style;
const tokens = getComputedStyle(root);
const rgb = (name) => {
  const hex = tokens.getPropertyValue("--" + name).trim();
  return [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
};
function scene(name, x1, y1, x2, y2) {
  const lamp = name === "lamp";
  return {
    lamp,
    position: [x1, y1, x2, y2],
    spread: lamp ? 0.8 : 1,
    intensity: lamp ? [100, 100] : [76, 65],
    colors: [
      rgb(name + "-base"),
      rgb(name + "-one"),
      rgb(name + "-two"),
      rgb(name + "-accent"),
      rgb(lamp ? "lamp-edge" : name + "-base"),
    ],
  };
}
const light = {
  night: scene("lamp", 50, 25, 50, 25),
  morning: scene("morning", 8, 72, 23, 44),
  noon: scene("noon", 57, 13, 85, 39),
  dusk: scene("dusk", 88, 52, 66, 78),
  shade: scene("shade", 10, 30, 86, 82),
};
const dayScenes = [
  light.morning,
  light.noon,
  light.dusk,
  light[document.getElementById("day").dataset.peak],
];
const desktopPoster = scene("lamp", 50, 23, 50, 23);
desktopPoster.intensity = [12, 10];
desktopPoster.colors[0] = desktopPoster.colors[4] = rgb("poster-base");
const phonePoster = {
  ...desktopPoster,
  position: [50, 18, 50, 18],
  spread: 1.4,
};
const chaptersLight = [
  light.night,
  light.noon,
  light.morning,
  light.shade,
  light.dusk,
  desktopPoster,
];
const blend = (a, b, t) => a + (b - a) * t;
const clamp = (n) => Math.max(0, Math.min(1, n));
const smooth = (n) => n * n * (3 - 2 * n);
let lastFrom, lastTo, lastT;
function paint(from, to, t) {
  if (from === to) t = 0;
  if (lastFrom === from && lastTo === to && lastT === t) return;
  lastFrom = from;
  lastTo = to;
  lastT = t;
  ["ground", "one", "two", "accent", "edge"].forEach((key, i) => {
    const channels = from.colors[i].map((v, j) =>
      Math.round(blend(v, to.colors[i][j], t)),
    );
    style.setProperty("--" + key, "rgb(" + channels.join(" ") + ")");
  });
  ["x1", "y1", "x2", "y2"].forEach((key, i) =>
    style.setProperty(
      "--" + key,
      blend(from.position[i], to.position[i], t).toFixed(2) +
        (i % 2 ? "vh" : "vw"),
    ),
  );
  for (let i = 0; i < 2; i++)
    style.setProperty(
      "--intensity" + (i + 1),
      blend(from.intensity[i], to.intensity[i], t) + "%",
    );
  style.setProperty("--lamp-spread", blend(from.spread, to.spread, t));
  style.setProperty("--lamp-weight", blend(Number(from.lamp), Number(to.lamp), t));
}
let tops,
  positions,
  widths,
  activeChapter = -1,
  lastRing = -1,
  frame = 0;
function measure() {
  const phone = matchMedia("(max-width:680px)").matches;
  chaptersLight[chaptersLight.length - 1] = phone ? phonePoster : desktopPoster;
  positions = steps.map((step) => {
    const box = step.firstElementChild.getBoundingClientRect();
    return (
      scrollY + box.top + box.height / 2 - innerHeight * (phone ? 0.65 : 0.5)
    );
  });
  widths = centers.map((el) => el.querySelector("b").offsetWidth);
  tops = chapters.map((el) => scrollY + el.getBoundingClientRect().top);
  lastRing = -1;
  update();
}
function paintRing(i, j, t) {
  if (lastRing === i + t) return;
  lastRing = i + t;
  const weights = steps.map(
    (_, k) => (k === i ? 1 - t : 0) + (k === j ? t : 0),
  );
  const width = blend(widths[i], widths[j], t);
  centers.forEach((el, k) => {
    const weight = weights[k];
    const opacity = Math.max(0, 2 * weight - 1);
    el.style.opacity = opacity;
    if (!opacity) return;
    el.style.transform =
      "translateY(" + (k === i ? -1 : 1) * (1 - weight) * 32 + "px)";
    el.querySelector("b").style.transform =
      "translateX(" + (width - widths[k]) / 2 + "px)";
  });
  arcs.forEach((arc, hour) => {
    let active = 0;
    bands.forEach(([a, b], k) => {
      if (hour >= a && hour < b) active += weights[k];
    });
    const heat = Number(arc.dataset.heat);
    arc.style.opacity = blend(heat, 1, active);
    arc.style.strokeWidth = blend(10, 14, active);
  });
}
function update() {
  frame = 0;
  const y = scrollY,
    vh = innerHeight;
  let section = 0;
  while (section + 1 < tops.length && tops[section + 1] <= y + vh * 0.45)
    section++;
  if (activeChapter !== section) {
    nav.forEach((a, i) => {
      if (i === section) a.setAttribute("aria-current", "location");
      else a.removeAttribute("aria-current");
    });
    activeChapter = section;
    if (section !== 0) root.classList.remove("lighting-cover");
  }
  let i = 0;
  while (i + 1 < positions.length && y >= positions[i + 1]) i++;
  const j = Math.min(i + 1, positions.length - 1);
  let t =
    i === j
      ? 0
      : smooth(
          clamp(
            ((y - positions[i]) / (positions[j] - positions[i]) - 0.18) / 0.64,
          ),
        );
  if (motion.matches) t = Number(t >= 0.5);
  paintRing(i, j, t);
  if (!motion.matches) {
    for (let k = 1; k < tops.length; k++) {
      const progress = (y + vh * 0.79 - tops[k]) / (vh * 0.68);
      if (progress > 0 && progress < 1) {
        paint(
          k === 3 ? dayScenes[3] : chaptersLight[k - 1],
          chaptersLight[k],
          smooth(progress),
        );
        return;
      }
    }
  }
  if (section === 2) paint(dayScenes[i], dayScenes[j], t);
  else paint(chaptersLight[section], chaptersLight[section], 0);
}
window.addEventListener(
  "scroll",
  () => {
    if (!frame) frame = requestAnimationFrame(update);
  },
  { passive: true },
);
window.addEventListener("resize", measure);
new ResizeObserver(measure).observe(document.body);
motion.addEventListener("change", measure);
document.fonts.ready.then(measure);
measure();
nav.forEach((link, i) =>
  link.addEventListener("click", (event) => {
    event.preventDefault();
    chapters[i].scrollIntoView();
  }),
);

// Lay out the final slots before the first paint. The starting zero is
// right-aligned in the integer field, and separators never enter a reel.
function prepareNumber(el) {
  const value = el.textContent;
  el.style.setProperty("--places", value.length);
  const units = value.split(".")[0].length - 1;
  const run = document.createElement("span");
  run.className = "number-run";
  run.setAttribute("aria-hidden", "true");
  const readable = document.createElement("span");
  readable.className = "sr";
  readable.textContent = value;
  for (const [index, char] of Array.from(value).entries()) {
    const part = document.createElement("span");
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
document.querySelectorAll(".number").forEach(prepareNumber);
const fromStart =
  location.protocol !== "file:" &&
  sessionStorage.getItem("annual-title-arrival");
if (fromStart) sessionStorage.removeItem("annual-title-arrival");
const cover = document.querySelector(".cover-group");
const aboutToggle = document.getElementById("about-toggle");
const about = document.getElementById("about");
aboutToggle.addEventListener("click", () => {
  about.inert = !about.inert;
  aboutToggle.setAttribute("aria-expanded", String(!about.inert));
});
if (scrollY < innerHeight) {
  if (!motion.matches) root.classList.add("lighting-cover");
  drawBowl(cover.querySelector(".bowl"));
  if (!fromStart || !document.startViewTransition)
    appear(cover.querySelector("h1"), fromStart ? 0 : 1200);
  appear(cover.querySelector("p"), fromStart ? 80 : 1280);
  appear(aboutToggle, fromStart ? 160 : 1360);
}

// Visible groups share an entry timeline. Jumping to another chapter releases
// the previous timeline immediately, including when navigating backwards.
let groupChapter,
  available = 0;
const reveal = new IntersectionObserver(
  (entries) => {
    for (const { target, isIntersecting } of entries) {
      if (!isIntersecting) continue;
      reveal.unobserve(target);
      if (motion.matches) continue;
      const chapter = target.closest(".chapter");
      if (groupChapter !== chapter) {
        groupChapter
          ?.getAnimations({ subtree: true })
          .forEach((a) => a.cancel());
        groupChapter = chapter;
        available = 0;
      }
      const now = performance.now(),
        delay = Math.max(0, available - now);
      let duration = 700;
      if (target.matches(".slip")) {
        animateNode(
          target,
          [
            { clipPath: "inset(0 -64px 100%)" },
            { clipPath: "inset(-40px -64px -64px)" },
          ],
          { duration: 800, delay, fill: "backwards" },
        );
        duration = 150;
      } else if (target.matches(".chart")) {
        const interval = target.matches(".hourly") ? 25 : 40;
        const columns = target.querySelectorAll(".column");
        columns.forEach((bar, i) =>
          animateNode(
            bar,
            [{ transform: "scaleY(0)" }, { transform: "scaleY(1)" }],
            { duration: 480, delay: delay + i * interval, fill: "backwards" },
          ),
        );
        duration = 480 + (columns.length - 1) * interval;
      } else if (target.matches(".ranking")) {
        target
          .querySelectorAll(".proportion")
          .forEach((line, i) =>
            animateNode(
              line,
              [{ transform: "scaleX(0)" }, { transform: "scaleX(1)" }],
              { duration: 480, delay: delay + i * 80, fill: "backwards" },
            ),
          );
        duration = 880;
      } else if (target.matches(".year-stat,.place-metrics")) {
        // CSS reels reserve their final width; the same delay starts all slots in a group.
        target.style.setProperty("--group-delay", delay + "ms");
        target.classList.add("rolling");
        duration = 900;
      } else {
        [...target.children].forEach((el, i) => appear(el, delay + 80 * i));
        duration += 80 * Math.max(0, target.children.length - 1);
      }
      available = now + delay + duration;
    }
  },
  { threshold: 0.055 },
);
document
  .querySelectorAll(
    ".page > .wrap > header,.step > div,.year-stat,.chart,.ranking,.place-metrics,.slip",
  )
  .forEach((el) => reveal.observe(el));
const bars = document.querySelectorAll(".bar");
bars.forEach((button) =>
  button.addEventListener("click", () => {
    const active = button.getAttribute("aria-pressed") !== "true";
    bars.forEach((b) =>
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
  const regen = document.querySelector("#regenerate");
  if (regen.dataset.origin) regen.href = regen.dataset.origin + "/";
  else {
    regen.removeAttribute("href");
    regen.setAttribute("aria-disabled", "true");
  }
} else keepAlive();

// Keep each metric within its share of the tile, including unusually long amounts.
const board = document.querySelector(".board");
function fitBoardText() {
  for (const name of board.querySelectorAll(".shop .merchant")) {
    name.classList.remove("long-name");
    const caption = name.closest(".caption");
    if (caption) {
      caption.style.fontSize = "";
      const width = caption.clientWidth;
      const overflow = name.scrollWidth - name.clientWidth;
      if (width && overflow > 0) {
        const scale = Math.max(.85, width / (width + overflow + 2));
        caption.style.fontSize = parseFloat(getComputedStyle(caption).fontSize) * scale + "px";
      }
    }
    if (name.scrollWidth > name.clientWidth) name.classList.add("long-name");
  }
  for (const metric of board.querySelectorAll(".metric")) {
    metric.style.fontSize = "";
    const tile = metric.closest(".tile");
    const limit = Math.min(.65 * tile.clientWidth, metric.parentElement.clientWidth);
    if (metric.offsetWidth > limit && limit > 0) {
      metric.style.fontSize = parseFloat(getComputedStyle(metric).fontSize) * limit / metric.offsetWidth + "px";
    }
  }
}
new ResizeObserver(fitBoardText).observe(board);
document.fonts.ready.then(fitBoardText);

new IntersectionObserver(([entry]) => {
  for (const animation of board.getAnimations({ subtree: true })) animation.cancel();
  if (!entry.isIntersecting || motion.matches) return;
  const tiles = Array.from(board.querySelectorAll(".tile"), tile => ({
    tile,
    distance: Math.hypot(tile.offsetLeft + tile.offsetWidth / 2 - board.clientWidth / 2,
                         tile.offsetTop + tile.offsetHeight / 2 - board.clientHeight / 2),
  }));
  tiles.sort((a, b) => a.distance - b.distance).forEach(({tile}, index) => {
    animateNode(tile, [
      { opacity: 0, transform: "scale(.96)" },
      { opacity: 1, transform: "scale(1)" },
    ], {duration: 450, delay: 70 * index, easing: "ease-out", fill: "backwards"});
  });
}).observe(board);
