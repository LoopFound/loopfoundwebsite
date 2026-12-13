// Tiny progressive enhancement: mobile menu + nav shadow on scroll. Pages work without JS.
const toggle = document.querySelector("[data-menu-toggle]");
const menu = document.getElementById("mobile-navigation");
toggle?.addEventListener("click", () => {
  const open = menu.hidden;
  menu.hidden = !open;
  toggle.setAttribute("aria-expanded", String(open));
  toggle.setAttribute("aria-label", open ? "Close navigation menu" : "Open navigation menu");
});
const nav = document.querySelector("[data-nav]");
addEventListener("scroll", () => nav?.classList.toggle("shadow-sm", scrollY > 30), { passive: true });
