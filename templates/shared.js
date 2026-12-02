const motion = matchMedia("(prefers-reduced-motion: reduce)");
const springs = getComputedStyle(document.documentElement);
function spring(name) {
  const curve = springs.getPropertyValue(name).trim();
  return CSS.supports("animation-timing-function", curve) ? curve : "ease-out";
}
const easing = spring("--curve"),
  smallSpring = spring("--small-spring");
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
      { opacity: 0, transform: "translateY(20px) scale(.98)" },
      { opacity: 1, transform: "translateY(0) scale(1)" },
    ],
    { duration: 700, delay, easing, fill: "backwards" },
  );
}
// Normalized path lengths keep the pen speed consistent at each icon size.
function draw(svg, delay = 0) {
  if (!svg || motion.matches || svg.dataset.drawn) return;
  svg.dataset.drawn = "1";
  const strokes = [...svg.querySelectorAll("[pathLength]")];
  const lengths = strokes.map((path) => path.getTotalLength());
  const total = lengths.reduce((a, b) => a + b, 0);
  let at = delay;
  strokes.forEach((path, i) => {
    const duration = (900 * lengths[i]) / total;
    path.style.strokeDasharray = "1 2";
    animateNode(path, [{ strokeDashoffset: 1 }, { strokeDashoffset: 0 }], {
      delay: at,
      duration,
      easing: "ease-in-out",
      fill: "backwards",
    });
    at += duration;
  });
  svg.querySelectorAll(".tint,.solid,.key-label").forEach((shape) => {
    animateNode(shape, [{ opacity: 0 }, { opacity: 1 }], {
      delay: at,
      duration: 180,
      fill: "backwards",
    });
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
