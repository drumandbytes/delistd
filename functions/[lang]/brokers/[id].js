// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Old translated broker pages, /<lang>/brokers/<id>/. A Function instead of one _redirects line
// per language, which nearly filled Pages' 2,000 rules. Anything else falls through to the static
// site, which skips _redirects for paths a Function serves: redirects for this pattern go here.

// share one section of the advertising guide
const deviceID = new Set([
  "adadapted", "alphonso", "azerion-us", "connatix-native-exchange-inc", "digicenter", "exponential-interactive",
  "hybrid-theory", "irys", "kargo-global", "loopme", "magnite", "matchbook-data",
  "mobilewalla", "mogean", "outlogic", "perion", "pubmatic", "pulsepoint",
  "quadrant-global-pte", "semasio", "stackadapt", "startio", "tapad", "videoamp",
  "vistar-media", "xad",
]);

// no researched facts, so English only; closed list, newer brokers never had translations
const englishOnly = new Set([
  "11880-de", "1819", "1881-no", "birthday-se", "byndle", "callapp",
  "canada-pages", "cognism", "creditreform-de", "crif", "cylex", "dasoertliche",
  "dastelefonbuch", "dun-bradstreet-eu", "editus", "epsilon", "equifax-iberica", "equifax-portugal",
  "experian-denmark", "experian-espana", "experian-icd-de", "experian-italia", "experian-norway", "eyecon",
  "fonecta", "gedmatch", "gelbeseiten", "getcontact", "hiya", "infobel",
  "inforegister-kreedix", "italiaonline", "ja-iceland", "lenso-ai", "lexisnexis", "locatefamily",
  "lursoft", "me-app", "merinfo", "mrkoll", "mtt-media-hu", "opendi",
  "people-trace-uk", "places-telefoonboek", "ratsit", "schufa", "syna", "termene-ro",
  "truecaller", "whoscall", "yasni", "youvia-telefoongids", "zlatestranky-sk",
]);

export function onRequest({ request, params, next }) {
  const { origin } = new URL(request.url);
  const { lang, id } = params;
  if (deviceID.has(id)) {
    return Response.redirect(`${origin}/${lang}/guides/opting-out-of-advertising-data-brokers/#device-ids`, 301);
  }
  if (englishOnly.has(id)) return Response.redirect(`${origin}/brokers/${id}/`, 301);
  return next();
}
