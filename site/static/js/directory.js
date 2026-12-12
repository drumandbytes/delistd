// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Rows and labels are server-rendered; this builds the category options and filters rows by toggling `hidden`.
(function () {
  var rows = Array.prototype.slice.call(document.querySelectorAll("#rows tr"));
  var q = document.getElementById("q");
  var region = document.getElementById("region");
  var cat = document.getElementById("cat");
  var curatedOnly = document.getElementById("curatedonly");
  var count = document.getElementById("count");

  var cats = {};
  rows.forEach(function (r) { if (r.dataset.c) cats[r.dataset.c] = r.dataset.cl || r.dataset.c; });
  Object.keys(cats).sort(function (a, b) { return cats[a].localeCompare(cats[b], document.documentElement.lang); }).forEach(function (c) {
    var o = document.createElement("option");
    o.value = c;
    o.textContent = cats[c];
    cat.appendChild(o);
  });

  // ?region=eu+global (set by the links on translated pages) opens the list on that region
  var preset = new URLSearchParams(location.search).get("region");
  if (preset && Array.prototype.some.call(region.options, function (o) { return o.value === preset || o.text === preset; })) region.value = preset;

  var guides = Array.prototype.slice.call(document.querySelectorAll(".guide-links li[data-r]"));

  function inRegion(r, reg) {
    return !reg || (reg === "eu+global" ? r === "eu" || r === "global" : r === reg);
  }

  function filter() {
    var term = q.value.trim().toLowerCase();
    var reg = region.value, ct = cat.value, cur = curatedOnly.checked;
    var shown = 0;
    rows.forEach(function (r) {
      var d = r.dataset;
      var hide = (term && d.n.indexOf(term) === -1) ||
        !inRegion(d.r, reg) ||
        (ct && d.c !== ct) ||
        (cur && !("g" in d));
      r.hidden = !!hide;
      if (!hide) shown++;
    });
    guides.forEach(function (g) { g.hidden = !inRegion(g.dataset.r, reg); });
    count.textContent = count.dataset.template.replace("{shown}", shown).replace("{total}", rows.length);
  }

  [q, region, cat, curatedOnly].forEach(function (el) {
    el.addEventListener("input", filter);
    el.addEventListener("change", filter);
  });
  filter();
})();
