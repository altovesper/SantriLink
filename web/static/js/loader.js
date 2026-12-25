/* Page loader: shown as soon as an internal link is followed and for a
   moment on the page that opens, so moving between pages reads as one
   motion instead of a blank flash. */
(function () {
  "use strict";
  var root = document.documentElement, KEY = "pl-nav";
  var el = document.getElementById("pl");
  if (!el) { root.classList.remove("pl-on"); return; }
  var reduce = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var guard = 0;
  function hide() { clearTimeout(guard); el.classList.remove("is-on"); root.classList.remove("pl-on"); }

  // Arriving from a followed link: the head script already showed it.
  if (root.classList.contains("pl-on")) {
    var t0 = Date.now();
    var done = function () { setTimeout(hide, Math.max(0, (reduce ? 0 : 450) - (Date.now() - t0))); };
    if (document.readyState === "complete") done(); else window.addEventListener("load", done, { once: true });
  }
  // Back and forward restore the old page from memory: drop the cover.
  window.addEventListener("pageshow", function (e) { if (e.persisted) hide(); });

  document.addEventListener("click", function (e) {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    var a = e.target.closest && e.target.closest("a[href]");
    if (!a || (a.target && a.target !== "_self") || a.hasAttribute("download") || a.hasAttribute("data-no-loader")) return;
    var u = new URL(a.href, location.href);
    if (u.origin !== location.origin) return;
    if (u.pathname === location.pathname && u.search === location.search) return;
    if (/\.(pdf|zip|png|jpe?g|webp|svg|json|csv|txt|xml)$/i.test(u.pathname)) return;
    try { sessionStorage.setItem(KEY, "1"); } catch (err) { /* private mode */ }
    el.classList.add("is-on");
    // A stopped navigation must not leave the page covered.
    guard = setTimeout(hide, 9000);
  });

  // htmx boosted links swap the body without unloading the page: cover only
  // when the request is slow enough to notice, and uncover once it lands.
  var slow = 0;
  document.addEventListener("htmx:beforeRequest", function (e) {
    if (!e.detail || !e.detail.boosted) return;
    clearTimeout(slow);
    slow = setTimeout(function () { var p = document.getElementById("pl"); if (p) p.classList.add("is-on"); }, 160);
  });
  ["htmx:afterSettle", "htmx:responseError", "htmx:sendError", "htmx:timeout"].forEach(function (name) {
    document.addEventListener(name, function () {
      clearTimeout(slow);
      var p = document.getElementById("pl"); if (p) p.classList.remove("is-on");
    });
  });
})();
