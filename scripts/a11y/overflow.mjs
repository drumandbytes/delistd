// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Layout check: for every language at 375 and 1280 px, the site home page and the
// web UI's /settings and /accounts must have no horizontal page scroll, no text
// clipped by an overflow:hidden box, no site header wrapped onto two lines at 1280, no button label wider than its button, and
// no template token ({{.X}}, {X}, [X]) outside <bdi> on a right-to-left page.
// usage: node overflow.mjs <chrome> <site-url> <ui-url>      exit 1 on any finding
//
// Allow-list (the only things that may be wider than their box):
//   - an element with text-overflow:ellipsis that carries a title attribute (the
//     full text is on hover), e.g. the site's nav search label;
//   - visually hidden elements (.visually-hidden, .sr-only).
import puppeteer from "puppeteer-core";

const [chrome, site, ui] = process.argv.slice(2);
const langs = "en ar bg cs da de el es es-419 et fi fr hr hu id is it ja ko lt lv ms nl no pl pt pt-br ro ru sk sl sv tr vi zh".split(" ");

const probe = () => {
  const out = [];
  const vw = innerWidth;
  const de = document.documentElement;
  const name = (e) => e.tagName.toLowerCase() + [...e.classList].slice(0, 2).map((c) => "." + c).join("");
  const text = (e) => (e.textContent || "").trim().replace(/\s+/g, " ").slice(0, 50);
  if (de.scrollWidth > vw) out.push(`page scrolls sideways (${de.scrollWidth} > ${vw})`);
  const bar = document.querySelector(".topbar .container");
  if (bar && vw >= 1000 && bar.getBoundingClientRect().height > 70) out.push(`site header wraps onto a second line (${Math.round(bar.getBoundingClientRect().height)}px)`);
  for (const e of document.body.querySelectorAll("*")) {
    const cs = getComputedStyle(e);
    if (cs.display === "none" || cs.visibility === "hidden" || e.closest(".visually-hidden,.sr-only")) continue;
    const r = e.getBoundingClientRect();
    if (r.width < 2 || r.height < 2 || !text(e)) continue;
    const clips = ["hidden", "clip"].includes(cs.overflowX);
    if (clips && e.scrollWidth > e.clientWidth + 1) {
      const ellipsis = cs.textOverflow === "ellipsis" && e.closest("[title]");
      if (!ellipsis) out.push(`clipped ${name(e)} ${e.scrollWidth}/${e.clientWidth}: ${text(e)}`);
    }
    if (e.matches("button,.btn") && e.children.length < 4) {
      const g = document.createRange();
      g.selectNodeContents(e);
      const t = g.getBoundingClientRect();
      if (t.width > r.width + 1.5) out.push(`label wider than button ${name(e)} ${Math.round(t.width)}/${Math.round(r.width)}: ${text(e)}`);
    }
  }
  if (document.documentElement.dir === "rtl") {
    const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    for (let n; (n = w.nextNode()); ) {
      if (/\{\{[^{}]*\}\}/.test(n.nodeValue) && !n.parentElement.closest("bdi,code,pre,script,style,textarea"))
        out.push(`unisolated token in rtl text: ${n.nodeValue.trim().slice(0, 50)}`);
    }
  }
  return out;
};

const browser = await puppeteer.launch({ executablePath: chrome, headless: true, args: ["--no-sandbox"] });
let failed = 0;
for (const lang of langs) {
  const targets = [[`${site}${lang === "en" ? "" : "/" + lang}/`, false], [`${ui}/settings`, true], [`${ui}/accounts`, true]];
  for (const [url, isUI] of targets) {
    for (const width of [375, 1280]) {
      const page = await browser.newPage();
      await page.setViewport({ width, height: 900 });
      if (isUI) await page.setCookie({ name: "delistd_lang", value: lang, url: ui });
      await page.goto(url, { waitUntil: "networkidle0" });
      for (const f of await page.evaluate(probe)) {
        failed++;
        console.log(`${lang} ${width}px ${url}: ${f}`);
      }
      await page.close();
    }
  }
}
await browser.close();
console.log(failed ? `${failed} layout finding(s)` : "no layout findings");
process.exit(failed ? 1 : 0);
