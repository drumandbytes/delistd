// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// usage: node capture.mjs <chrome> <repo-root> <seeded-url> <empty-url> <png-out-dir>
// Writes <name>-light.png and <name>-dark.png at 2x for every screen under
// <png-out-dir>/<the path it ends up at in the repo>; doc-images.sh turns them
// into WebP. The homepage hero and the wizard cards are shot once per UI
// language too, as <name>-<lang>-<scheme>.png, for the translated site and docs.
import puppeteer from "puppeteer-core";
import { join } from "node:path";
import { mkdirSync, readdirSync } from "node:fs";

const [chrome, root, seeded, empty, outRoot] = process.argv.slice(2);
const langs = readdirSync(join(root, "internal/i18n/catalogs")).filter((f) => f.endsWith(".json") && f !== "keys.json" && f !== "en.json").map((f) => f.slice(0, -5)).sort();
for (const d of [".github/images", "docs/images", "site/static/img"]) mkdirSync(join(outRoot, d), { recursive: true });
const browser = await puppeteer.launch({ executablePath: chrome, headless: true, args: ["--no-sandbox"] });
const settle = (ms = 1200) => new Promise((r) => setTimeout(r, ms)); // entrance animations

async function session(scheme, width, height, lang, url) {
  const page = await (await browser.createBrowserContext()).newPage(); // own cookies: the wizard keeps state in a session
  if (lang) await page.setCookie({ name: "delistd_lang", value: lang, url });
  await page.setViewport({ width, height, deviceScaleFactor: 2 });
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: scheme }, { name: "prefers-reduced-motion", value: "reduce" }]);
  await page.evaluateOnNewDocument((s) => { try { localStorage.setItem("delistd-theme", s); } catch {} }, scheme);
  return page;
}

// the seeded home trips the upgrade/what's-new banners; dismiss them so the docs show the plain page
async function dismissBanners(page, url) {
  for (let i = 0; i < 5; i++) {
    await page.goto(url, { waitUntil: "networkidle0" });
    const btn = await page.$('.notice-dismiss, form[action$="/dismiss"] button');
    if (!btn) return;
    await Promise.all([page.waitForNavigation({ waitUntil: "load" }), btn.click()]);
  }
}

const shootHero = async (scheme, lang) => {
  const page = await session(scheme, 1280, 545, lang, seeded);
  await dismissBanners(page, seeded + "/");
  await settle();
  const name = lang ? `dashboard-${lang}-${scheme}` : `dashboard-${scheme}`;
  await page.screenshot({ path: join(outRoot, "site/static/img", name + ".png") });
  if (!lang) await page.screenshot({ path: join(outRoot, ".github/images", name + ".png") }); // README hero, same crop
  await page.close();
};

// setup wizard: fill the profile with fictional data, shoot the card on each step
const shootWizard = async (scheme, lang) => {
  const suffix = lang ? `-${lang}` : "";
  const page = await session(scheme, 560, 900, lang, empty);
  await page.goto(empty + "/setup/profile", { waitUntil: "networkidle0" });
  await page.type("#first_name", "Jane");
  await page.type("#last_name", "Doe");
  await page.type("#email", "jane.doe@gmail.com");
  await settle();
  await (await page.$(".card")).screenshot({ path: join(outRoot, "docs/images", `wizard-profile${suffix}-${scheme}.png`) });
  await Promise.all([page.waitForNavigation({ waitUntil: "load" }), page.click("form button[type=submit]")]);
  await page.select("#mail_provider", "gmail");
  await page.type("#mail_password", "abcdabcdabcdabcd");
  await settle();
  await (await page.$(".card")).screenshot({ path: join(outRoot, "docs/images", `wizard-email${suffix}-${scheme}.png`) });
  await page.close();
};

for (const scheme of ["light", "dark"]) {
  // full-width pages, cropped to the top of the viewport; English only (README and docs)
  await shootHero(scheme);
  for (const [path, name, height] of [
    ["/automation", "automation-approvals", 520],
    ["/brokers", "brokers", 640],
    ["/accounts", "accounts", 640],
  ]) {
    const page = await session(scheme, 1280, height);
    await dismissBanners(page, seeded + path);
    await settle();
    await page.screenshot({ path: join(outRoot, ".github/images", `${name}-${scheme}.png`) });
    await page.close();
  }
  await shootWizard(scheme);
  for (const lang of langs) {
    await shootHero(scheme, lang);
    await shootWizard(scheme, lang);
  }
}
await browser.close();
