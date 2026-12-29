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
