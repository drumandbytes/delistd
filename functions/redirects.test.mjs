// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

import assert from "node:assert";
import { readdirSync, readFileSync } from "node:fs";
import { onRequest } from "./[lang]/brokers/[id].js";

const call = (lang, id) =>
  onRequest({ request: new Request(`https://delistd.dev/${lang}/brokers/${id}/`), params: { lang, id }, next: () => "static" });

assert.equal(call("de", "schufa").headers.get("location"), "https://delistd.dev/brokers/schufa/");
assert.equal(call("lv", "tapad").headers.get("location"), "https://delistd.dev/lv/guides/opting-out-of-advertising-data-brokers/#device-ids");
assert.equal(call("de", "spokeo"), "static");
// without _routes.json the Function runs on every request to the site
const routes = JSON.parse(readFileSync(new URL("../site/static/_routes.json", import.meta.url)));
const langs = readdirSync(new URL("../site/i18n", import.meta.url)).map((f) => f.replace(".toml", "")).filter((l) => l !== "en");
assert.deepEqual(routes.include, langs.sort().map((l) => `/${l}/brokers/*`));
console.log("ok");
