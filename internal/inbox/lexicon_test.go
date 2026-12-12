// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import "testing"

// Replies worded so that no phrase in rules.go or classifier_i18n*.go matches
// them: the lexicon layer has to read them from their words alone.
func TestLexiconVerdicts(t *testing.T) {
	for _, c := range []i18nCase{
		{"de", "Ihre Anfrage", "Alle zu Ihrer E-Mail-Adresse gespeicherten Informationen sind inzwischen restlos gelöscht.", ResponseSuccess},
		{"de", "Ihre Anfrage", "Ihre Daten wurden geloescht.", ResponseSuccess}, // umlaut written out
		{"de", "Ihre Anfrage", "Es sind keinerlei Daten über Sie in unserer Datenbank vorhanden.", ResponseNoData},
		{"de", "Ihre Anfrage", "Eine Löschung können wir aus rechtlichen Gründen nicht vornehmen.", ResponseRejected},
		{"fr", "Votre demande", "Toutes les informations vous concernant ont été définitivement effacées de nos serveurs.", ResponseSuccess},
		{"fr", "Votre demande", "Il n'existe aucune fiche à votre nom dans nos systèmes.", ResponseNoData},
		{"es", "Su solicitud", "Hemos borrado definitivamente todos los datos asociados a su correo.", ResponseSuccess},
		{"it", "La sua richiesta", "Tutte le informazioni associate al suo indirizzo sono state definitivamente cancellate.", ResponseSuccess},
		{"nl", "Uw verzoek", "Alle informatie over u is definitief gewist uit onze systemen.", ResponseSuccess},
		{"pl", "Pana wniosek", "Wszystkie dane powiązane z Pani adresem e-mail zostały trwale skasowane.", ResponseSuccess},
		{"sv", "Din begäran", "Alla uppgifter som rör dig har tagits bort från våra system.", ResponseSuccess},
		{"da", "Din anmodning", "Alle oplysninger om dig er blevet fjernet fra vores systemer.", ResponseSuccess},
		{"no", "Din forespørsel", "Alle opplysninger om deg er fjernet fra systemene våre.", ResponseSuccess},
		{"fi", "Pyyntösi", "Kaikki sinua koskevat tiedot on poistettu järjestelmistämme.", ResponseSuccess},
		{"pt", "O seu pedido", "Todas as informações associadas ao seu e-mail foram definitivamente apagadas.", ResponseSuccess},
		{"sk", "Vaša žiadosť", "Všetky údaje súvisiace s vaším účtom boli vymazané.", ResponseSuccess},
		{"et", "Teie taotlus", "Kõik teie kohta käivad andmed on meie süsteemidest eemaldatud.", ResponseSuccess},
	} {
		got := ClassifyResponse(&Email{From: "privacy@broker.example", FromDomain: "broker.example", Subject: c.subject, Body: c.body})
		if got.Type != c.want {
			t.Errorf("%s: want %s, got %s\n  %q", c.lang, c.want, got.Type, c.body)
			continue
		}
		if got.Confidence != lexiconConfidence || !got.NeedsReview {
			t.Errorf("%s: a lexicon verdict must be flagged for review (conf %v review %v)", c.lang, got.Confidence, got.NeedsReview)
		}
	}
}

func TestLexiconStaysQuiet(t *testing.T) {
	for _, body := range []string{
		"Ihre Daten werden nach Bestätigung Ihrer Identität gelöscht.",                                        // future
		"Ihre Daten wurden nicht gelöscht.",                                                                   // negated
		"Falls Ihre Daten gelöscht wurden, informieren wir Sie.",                                              // hedge
		"Toutes les informations seront effacées dès votre confirmation.",                                     // future
		"Your data has been wiped from all of our systems.",                                                   // English: not this layer's job
		"Alle Daten wurden gelöscht. Allerdings behalten wir die Rechnungen wegen gesetzlicher Aufbewahrung.", // success and retention disagree
	} {
		got := ClassifyResponse(&Email{From: "privacy@broker.example", FromDomain: "broker.example", Subject: "Ihre Anfrage", Body: body})
		if got.Confidence == lexiconConfidence {
			t.Errorf("lexicon verdict %s for %q", got.Type, body)
		}
	}
}

func TestFoldAndDetect(t *testing.T) {
	for in, want := range map[string]string{"Löschung": "loschung", "Straße": "strasse", "Zażółć": "zazolc", "Søren": "soren", "ÉTÉ": "ete"} {
		if got := fold(in); got != want {
			t.Errorf("fold(%q) = %q, want %q", in, got, want)
		}
	}
	for text, want := range map[string]string{
		"Wir haben Ihre Daten nicht gespeichert und sind nicht zuständig":  "de",
		"Nous ne pouvons pas donner suite à votre demande dans les délais": "fr",
	} {
		if got, ok := detectLanguage(tokens(text)); !ok || got != want {
			t.Errorf("detect(%q) = %q, %v; want %q", text, got, ok, want)
		}
	}
	if lang, ok := detectLanguage(tokens("Thank you, we have received your request and will reply soon")); ok {
		t.Errorf("English detected as %q", lang)
	}
}
