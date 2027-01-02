// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

import assert from "node:assert";
import { onRequest } from "./[lang]/brokers/[id].js";

const call = (lang, id) =>
  onRequest({ request: new Request(`https://delistd.dev/${lang}/brokers/${id}/`), params: { lang, id }, next: () => "static" });

assert.equal(call("de", "schufa").headers.get("location"), "https://delistd.dev/brokers/schufa/");
assert.equal(call("lv", "tapad").headers.get("location"), "https://delistd.dev/lv/guides/opting-out-of-advertising-data-brokers/#device-ids");
assert.equal(call("de", "spokeo"), "static");
console.log("ok");
