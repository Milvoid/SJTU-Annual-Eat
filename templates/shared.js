const motion = matchMedia("(prefers-reduced-motion: reduce)");
const easing = "cubic-bezier(.2,.8,.2,1)";
function animateNode(node, frames, options) {
  if (!motion.matches) return node.animate(frames, options);
}
motion.addEventListener("change", () => {
  if (motion.matches) document.getAnimations().forEach((a) => a.cancel());
});
function appear(node, delay = 0) {
  animateNode(
    node,
    [
      { opacity: 0, transform: "translateY(16px)" },
      { opacity: 1, transform: "translateY(0)" },
    ],
    { duration: 600, delay, easing, fill: "backwards" },
  );
}
function draw(svg, delay = 0, loop = false) {
  if (motion.matches || !svg || svg.dataset.drawn) return;
  svg.dataset.drawn = "1";
  const paths = [...svg.querySelectorAll("path")];
  paths.forEach((path, index) => {
    const last = index === paths.length - 1;
    const start = delay + (last ? 730 : (index * 170) / paths.length);
    const fill = getComputedStyle(path).fill;
    const stroke = getComputedStyle(path).stroke;
    // Separate the wash from the line so their opacity curves are independent.
    if (fill !== "none") {
      const wash = path.cloneNode(false);
      wash.style.stroke = "none";
      path.before(wash);
      path.style.fill = "none";
      animateNode(
        wash,
        [
          { opacity: 0 },
          { opacity: 0, offset: 0.52 },
          { opacity: 1, offset: 0.8 },
          { opacity: 1 },
        ],
        {
          delay: start,
          duration: loop ? 1800 : last ? 350 : 900,
          iterations: loop ? Infinity : 1,
          fill: "backwards",
        },
      );
    }
    if (stroke !== "none") {
      path.style.strokeDasharray = "1 2";
      animateNode(
        path,
        [
          { strokeDashoffset: 1 },
          { strokeDashoffset: 0, offset: 0.82 },
          { strokeDashoffset: 0 },
        ],
        {
          delay: start,
          duration: loop ? 1800 : last ? 350 : 900,
          easing,
          iterations: loop ? Infinity : 1,
          fill: "backwards",
        },
      );
    }
  });
}
if (matchMedia("(hover:hover) and (pointer:fine)").matches) {
  document.addEventListener(
    "pointermove",
    (event) => {
      const card =
        event.target.closest(".card") ||
        event.target.closest(".start-card")?.querySelector(".surface");
      if (!card) return;
      const rect = card.getBoundingClientRect();
      card.style.setProperty("--x", event.clientX - rect.left + "px");
      card.style.setProperty("--y", event.clientY - rect.top + "px");
    },
    { passive: true },
  );
}
function keepAlive() {
  if (location.protocol === "file:") return;
  const ping = () => {
    if (!document.hidden)
      fetch("/heartbeat", { method: "POST" }).catch(() => {});
  };
  setInterval(ping, 60000);
  document.addEventListener("visibilitychange", ping);
}
