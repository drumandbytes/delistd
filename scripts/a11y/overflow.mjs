// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Layout check: for every language and every width below, the site's main page
// types and the web UI's pages must have no horizontal page scroll, no text
// clipped by an overflow:hidden box, no site header wrapped onto two lines at
// 1000px and up, no button label wider than its button, and no template token
// ({{.X}}) outside <bdi> on a right-to-left page.
// usage: node overflow.mjs <chrome> <site-url> <ui-url> <two-profile-ui-url> <first-run-ui-url>
// exit 1 on any finding. SHARD=1/2 checks every second language, starting with the first.
//
// Allow-list (the only things that may be wider than their box):
//   - an element with text-overflow:ellipsis that carries a title attribute (the
//     full text is on hover), e.g. the site's nav search label;
//   - visually hidden elements (.visually-hidden, .sr-only).
import { readFileSync } from "node:fs";
import puppeteer from "puppeteer-core";

const [chrome, site, ui, uiTwo, uiFresh] = process.argv.slice(2);
const [shard, shards] = (process.env.SHARD || "1/1").split("/").map(Number);
if (!(shard >= 1 && shard <= shards)) throw new Error(`bad SHARD ${process.env.SHARD}`);
const langs = "en ar bg cs da de el es es-419 et fi fr hr hu id is it ja ko lt lv ms nl no pl pt pt-br ro ru sk sl sv tr vi zh".split(" ").filter((_, i) => i % shards === shard - 1);
const widths = [320, 375, 640, 700, 768, 840, 912, 1024, 1280]; // 912 and 1024: where the app's nav unfolds
const sitePages = ["/", "/brokers/", "/brokers/acxiom/", "/guides/", "/guides/sending-a-gdpr-article-17-request/", "/faq/", "/privacy/"];
// Nightly docs exist in English only; the other languages have the latest release's.
const { versions } = JSON.parse(readFileSync(new URL("../../site/data/docs_versions.json", import.meta.url)));
const latest = versions.find((v) => v.latest)?.slug;
if (!latest) throw new Error("no released docs version: run git fetch --tags");
const docsPage = (lang) => `/docs/${lang === "en" ? "next" : latest}/getting-started/`;
const uiPages = ["/", "/brokers", "/brokers/new", "/brokers/spokeo/email", "/pipeline", "/pipeline?view=actions", "/pipeline/responses/1", "/tasks", "/tasks/1", "/history", "/accounts", "/automation", "/settings", "/settings/profiles/new"];

const probe = () => {
  const out = [];
  const de = document.documentElement;
  const vw = de.clientWidth; // innerWidth grows with the overflow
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

// Each page is loaded once per language and resized, so media queries and the
// resize handlers run as they do on rotation or in split view.
const jobs = langs.flatMap((lang) => [
  ...(lang === "en" ? [{ lang, url: site + "/compare/" }] : []), // English only
  ...[...sitePages, docsPage(lang)].map((p) => ({ lang, url: site + (lang === "en" ? "" : "/" + lang) + p })),
  ...uiPages.map((p) => ({ lang, base: ui, url: ui + p })),
  { lang, base: uiTwo, url: uiTwo + "/history" },
  ...["/setup", "/setup/profile"].map((p) => ({ lang, base: uiFresh, url: uiFresh + p })),
]);

const browser = await puppeteer.launch({ executablePath: chrome, headless: true, args: ["--no-sandbox"] });
let failed = 0;
const fail = (msg) => { failed++; console.log(msg); };
const worker = async () => {
  const page = await (await browser.createBrowserContext()).newPage(); // own cookies: the language is one
  for (let job; (job = jobs.shift()); ) {
    const { lang, base, url } = job;
    if (base) await page.setCookie({ name: "delistd_lang", value: lang, url: base });
    await page.setViewport({ width: widths[0], height: 900 });
    const res = await page.goto(url, { waitUntil: "load" });
    if (res.status() !== 200 || page.url() !== url) {
      fail(`${lang} ${url}: got ${res.status()} ${page.url()}`);
      continue;
    }
    await page.evaluate(() => document.fonts.ready);
    for (const width of widths) {
      await page.setViewport({ width, height: 900 });
      for (const f of await page.evaluate(probe)) fail(`${lang} ${width}px ${url}: ${f}`);
    }
  }
};
await Promise.all(Array.from({ length: 4 }, worker));
await browser.close();
console.log(failed ? `${failed} layout finding(s)` : "no layout findings");
process.exit(failed ? 1 : 0);
