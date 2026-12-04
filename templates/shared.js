const motion = matchMedia("(prefers-reduced-motion: reduce)");
const easing = "cubic-bezier(.2,.7,.2,1)";
function animateNode(node, frames, options) {
  if (!motion.matches) return node.animate(frames, { easing, ...options });
}
motion.addEventListener("change", () => {
  if (motion.matches) document.getAnimations().forEach((a) => a.cancel());
});
function appear(node, delay = 0) {
  return animateNode(
    node,
    [
      { opacity: 0, transform: "translateY(12px)" },
      { opacity: 1, transform: "none" },
    ],
    { duration: 700, delay, fill: "backwards" },
  );
}
function drawBowl(svg) {
  if (!svg || svg.dataset.drawn || motion.matches) return;
  svg.dataset.drawn = "1";
  for (const path of svg.querySelectorAll("path[pathLength]")) {
    animateNode(
      path,
      [
        { strokeDasharray: "1 1", strokeDashoffset: 1 },
        { strokeDasharray: "1 1", strokeDashoffset: 0 },
      ],
      { duration: 1200, fill: "backwards" },
    );
  }
  svg.classList.add("steaming");
}

function installGrain() {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 256;
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  const pixels = ctx.createImageData(256, 256);
  for (let i = 0; i < pixels.data.length; i += 4) {
    const gray = Math.floor(Math.random() * 256);
    pixels.data[i] = pixels.data[i + 1] = pixels.data[i + 2] = gray;
    pixels.data[i + 3] = 255;
  }
  ctx.putImageData(pixels, 0, 0);
  document.querySelector(".grain").style.backgroundImage =
    'url("' + canvas.toDataURL() + '")';
}
installGrain();

function keepAlive() {
  if (location.protocol === "file:") return;
  const ping = () => {
    if (!document.hidden)
      fetch("/heartbeat", { method: "POST" }).catch(() => {});
  };
  setInterval(ping, 60000);
  document.addEventListener("visibilitychange", ping);
}
