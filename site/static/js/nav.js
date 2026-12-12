// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Close an open menu on Escape or a click outside it; the menus work without this.
(function () {
  var menus = document.querySelectorAll("details.menu");
  if (!menus.length) return;
  function closeAll(except) {
    menus.forEach(function (m) { if (m !== except) m.removeAttribute("open"); });
  }
  menus.forEach(function (m) {
    m.addEventListener("toggle", function () { if (m.open) closeAll(m); });
  });
  document.addEventListener("click", function (e) {
    var inside = e.target.closest && e.target.closest("details.menu");
    closeAll(inside);
  });
  document.addEventListener("keydown", function (e) {
    if (e.key !== "Escape") return;
    menus.forEach(function (m) {
      if (m.open) {
        m.removeAttribute("open");
        var s = m.querySelector("summary");
        if (s) s.focus();
      }
    });
  });
})();

// The docs version picker: a CSP without inline handlers means no onchange attribute.
(function () {
  var pick = document.getElementById("docs-version");
  if (!pick) return;
  pick.addEventListener("change", function () {
    // the options are our own /docs/... paths: resolve against this page and only follow one on this origin
    var to = new URL(pick.value, location.href);
    if (to.origin === location.origin && to.pathname.indexOf("/docs/") === 0) location.assign(to.pathname);
  });
})();
