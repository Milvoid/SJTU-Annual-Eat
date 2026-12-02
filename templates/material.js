// One stationary screen-space tile coats both the scene and the glass above it.
function installGrain() {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 256;
  const ctx = canvas.getContext("2d");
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

const finePointer = matchMedia("(hover:hover) and (pointer:fine)");
const pointerLight = document.querySelector(".pointer-light");
const controlSelector = ".button,button:not(.month)";
function decoration(parent, name) {
  const layer = document.createElement("i");
  layer.className = name;
  layer.setAttribute("aria-hidden", "true");
  parent.prepend(layer);
}
for (const card of document.querySelectorAll(".card")) {
  decoration(card, "rim");
  decoration(card, "sheen");
}
for (const button of document.querySelectorAll(controlSelector))
  decoration(button, "sheen");

let pointerX = 0,
  pointerY = 0,
  lightX = 0,
  lightY = 0,
  frame = 0,
  target = null,
  touchId = null;
let tracked = [];
let releaseLight;
function clearSurfaces() {
  for (const el of tracked) el.classList.remove("tracking");
  tracked = [];
}
function reflect(el, rect, card) {
  const x = pointerX - rect.left,
    y = pointerY - rect.top;
  el.style.setProperty("--x", x + "px");
  el.style.setProperty("--y", y + "px");
  if (card)
    el.style.setProperty(
      "--angle",
      Math.atan2(y - rect.height / 2, x - rect.width / 2) + "rad",
    );
  el.classList.add("tracking");
}
function renderPointer() {
  frame = 0;
  if (target) {
    const card =
      target.closest(".card") ??
      target.closest(".start-card")?.querySelector(".surface");
    const control = target.closest(controlSelector);
    const cardRect = card?.getBoundingClientRect(),
      controlRect = control?.getBoundingClientRect();
    for (const el of tracked)
      if (el !== card && el !== control) el.classList.remove("tracking");
    tracked = [];
    if (card) {
      reflect(card, cardRect, true);
      tracked.push(card);
    }
    if (control) {
      reflect(control, controlRect, false);
      tracked.push(control);
    }
    target = null;
  }
  const dx = pointerX - lightX,
    dy = pointerY - lightY;
  const settled = Math.max(Math.abs(dx), Math.abs(dy)) < 0.28;
  lightX += dx * (settled ? 1 : 0.12);
  lightY += dy * (settled ? 1 : 0.12);
  pointerLight.style.transform =
    "translate3d(" + (lightX - 320) + "px," + (lightY - 320) + "px,0)";
  if (!settled) frame = requestAnimationFrame(renderPointer);
}
function hideLight() {
  releaseLight?.cancel();
  pointerLight.classList.remove("lit");
  cancelAnimationFrame(frame);
  frame = 0;
  target = null;
  touchId = null;
  clearSurfaces();
}
function aim(event, touch) {
  if (motion.matches) return;
  releaseLight?.cancel();
  pointerX = event.clientX;
  pointerY = event.clientY;
  if (touch || !pointerLight.classList.contains("lit")) {
    lightX = pointerX;
    lightY = pointerY;
  }
  pointerLight.classList.toggle("touch", touch);
  pointerLight.classList.add("lit");
  if (touch) {
    pointerLight.style.transform =
      "translate3d(" + (lightX - 320) + "px," + (lightY - 320) + "px,0)";
    return;
  }
  target = event.target;
  if (!frame) frame = requestAnimationFrame(renderPointer);
}
document.addEventListener(
  "pointermove",
  (event) => {
    if (event.pointerType === "touch") {
      if (touchId === event.pointerId) aim(event, true);
    } else if (finePointer.matches) {
      document.documentElement.classList.remove("touch-input");
      aim(event, false);
    }
  },
  { passive: true },
);
document.addEventListener(
  "pointerdown",
  (event) => {
    if (event.pointerType !== "touch" || !event.isPrimary) return;
    document.documentElement.classList.add("touch-input");
    clearSurfaces();
    touchId = event.pointerId;
    aim(event, true);
  },
  { passive: true },
);
for (const name of ["pointerup", "pointercancel"])
  document.addEventListener(
    name,
    (event) => {
      if (event.pointerId !== touchId) return;
      hideLight();
      // Even a tap shorter than a paint frame gets the full release envelope.
      releaseLight = animateNode(
        pointerLight,
        [
          {
            opacity: getComputedStyle(pointerLight)
              .getPropertyValue("--pointer-alpha")
              .trim(),
          },
          { opacity: 0 },
        ],
        { duration: 1200, easing: "ease-out" },
      );
    },
    { passive: true },
  );
document.addEventListener("pointerout", (event) => {
  if (!event.relatedTarget && event.pointerType !== "touch") hideLight();
});
window.addEventListener("blur", hideLight);
motion.addEventListener("change", hideLight);
finePointer.addEventListener("change", hideLight);
