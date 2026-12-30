// static/site.js
// System: hns-site
// Small enhancements: the hero's seeker flashlight, picked-state for htmx panels, clips that play in view.
(() => {
  const reduceMotion = matchMedia("(prefers-reduced-motion: reduce)");
  const canHover = matchMedia("(hover: hover) and (pointer: fine)");

  /** Hero: the lit copy of the key art follows the pointer like a flashlight. */
  function flashlight(root) {
    const art = root.querySelector("[data-flashlight]");
    if (!art || art.dataset.bound) return;
    art.dataset.bound = "1";
    let frame = 0;
    art.addEventListener("pointermove", (e) => {
      if (!canHover.matches || reduceMotion.matches) return;
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        const r = art.getBoundingClientRect();
        art.classList.add("is-searching");
        art.style.setProperty("--fx", `${((e.clientX - r.left) / r.width) * 100}%`);
        art.style.setProperty("--fy", `${((e.clientY - r.top) / r.height) * 100}%`);
      });
    });
    art.addEventListener("pointerleave", () => {
      art.classList.remove("is-searching");
      art.style.removeProperty("--fx");
      art.style.removeProperty("--fy");
    });
  }

  /** Short clips play only while on screen, and never when motion is reduced. */
  function clips(root) {
    const videos = root.querySelectorAll("video[data-autoplay]:not([data-bound])");
    if (!videos.length) return;
    const watcher = new IntersectionObserver((entries) => {
      for (const { target, isIntersecting } of entries) {
        if (isIntersecting && !reduceMotion.matches) target.play().catch(() => {});
        else target.pause();
      }
    }, { threshold: 0.4 });
    videos.forEach((v) => {
      v.dataset.bound = "1";
      if (reduceMotion.matches) v.controls = true;
      watcher.observe(v);
    });
  }

  /** Mark the clicked roster or map card as current. */
  document.addEventListener("click", (e) => {
    const pick = e.target.closest("[data-pick]");
    if (!pick) return;
    const list = pick.closest("nav, ul.maps");
    list?.querySelectorAll("[data-pick][aria-current]").forEach((a) => a.removeAttribute("aria-current"));
    pick.setAttribute("aria-current", "true");
  });

  /** After a panel swap, move focus to its heading and bring it into view on small screens. */
  document.addEventListener("htmx:afterSwap", (e) => {
    const panel = e.detail.target;
    if (!panel.matches("#class-panel, #arena-panel")) return;
    const heading = panel.querySelector("[tabindex='-1']");
    heading?.focus({ preventScroll: true });
    const top = panel.getBoundingClientRect().top;
    if (top < 0 || top > innerHeight * 0.6) {
      panel.scrollIntoView({ behavior: reduceMotion.matches ? "auto" : "smooth", block: "start" });
    }
  });

  const init = (root = document) => { flashlight(root); clips(root); };
  document.addEventListener("htmx:load", (e) => init(e.detail.elt));
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", () => init());
  else init();
})();
