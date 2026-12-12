// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import "regexp"

// Brokers that hold only device IDs answer an erasure request by asking for
// one. The acronyms are matched case-sensitively ("maid" is also a word); the
// spelled-out phrases cover the languages the classifier has rules for, and
// other languages fall back on the acronyms, which brokers keep in English.
// It's a flag, not a response type; a person decides what to do with the reply.
var adIDPattern = regexp.MustCompile(`\b(?:MAIDs?|IDFAs?|AAIDs?|GAIDs?|AdIDs?)\b|(?i:` +
	`\badvertising[ -](?:id|identifier)s?|\bad(?:vertiser)?[ -]id\b|\b(?:mobile|device)[ -]advertising[ -](?:id|identifier)s?|` +
	`werbe-?(?:id|kennung|identifikator|identifier)|identifiant publicitaire|` +
	`identificador (?:de )?publicidad|identificador publicitário|identificador de publicidade|` +
	`identificativo pubblicitario|identificatore pubblicitario|` +
	`advertentie-?(?:id|identifier)|reclame-?id|identyfikator reklamowy|` +
	`reklam-?id|annons-?id|reklame-?id|annonce-?id|annonse-?id|mainostunnus|` +
	`reklamní identifikátor|reklamný identifikátor|oglaševalski identifikator|` +
	`identifikator za oglašavanje|oglašivački identifikator|` +
	`identificator(?:ul)? (?:de )?publicitate|hirdetési azonosító|` +
	`reklaami-?id|reklaamitunnus|reklāmas identifikators|reklamos identifikatori|` +
	`reklam kimliği|рекламн\p{L}+ [иi]дентиф\p{L}+|рекламний ідентифікатор|διαφημιστικ\p{L}+ αναγνωριστικ\p{L}+)`)

// AsksForAdID reports whether the broker's own text, not the request it
// quotes, asks for a mobile advertising ID.
func AsksForAdID(e *Email) bool {
	return adIDPattern.MatchString(e.Subject + "\n" + noDataReplyText(emailBody(e)))
}
