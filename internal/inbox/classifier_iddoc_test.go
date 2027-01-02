// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import "testing"

func TestAsksForIDDoc(t *testing.T) {
	cases := []struct {
		name, body string
		want       bool
	}{
		{"copy of ID", "Before we can process your request, please provide a copy of your government-issued ID.", true},
		{"wrapped line", "To verify your identity we require a copy of your\npassport or driver's license.", true},
		{"conditional", "If you do not provide a copy of your passport, we cannot act on your request.", true},
		{"cannot without", "We cannot process this request without a copy of your identity card.", true},
		{"proof of identity", "Please send proof of identity to privacy@acme.example.", true},
		{"photo id", "You must upload a photo ID.", true},

		{"none attached", "No ID was attached, please send a copy of your passport.", true},
		{"none attached, French", "Vous n'avez pas joint votre pièce d'identité, merci de l'envoyer.", true},

		{"no ID needed", "No ID is required; please ignore the earlier request.", false},
		{"no ID needed, French", "Vous n'avez pas besoin de fournir une pièce d'identité.", false},
		{"click a link", "Please verify your identity by clicking the link below.", false},
		{"do not send", "Please do not send us a copy of your passport.", false},
		{"no need", "You do not need to provide an identity document.", false},
		{"not required", "A copy of your ID is not required.", false},
		{"request id", "Your request ID is 4411. Please send any questions to us.", false},
		{"advertising id", "Please send us your advertising ID.", false},
		{"two sentences", "We do not hold passport numbers. Please contact us with questions.", false},
		{"quoted request", "Done.\n\nOn Mon, 1 Dec 2026, Someone wrote:\n> please never ask me to send a copy of my passport", false},
		{"empty", "", false},
	}
	for _, c := range cases {
		if got := asksForIDDoc(noDataReplyText(c.body)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// Every language of the refusal letter: a demand, and the same broker saying
// it wants no document.
func TestAsksForIDDocLanguages(t *testing.T) {
	for lang, c := range map[string][2]string{
		"bg": {"Моля, изпратете копие от документ за самоличност.", "Не изпращайте копие от документ за самоличност."},
		"cs": {"Zašlete nám prosím kopii dokladu totožnosti.", "Kopie dokladu totožnosti není potřeba."},
		"da": {"Send os venligst en kopi af dit pas.", "Send ikke en kopi af dit pas."},
		"de": {"Bitte senden Sie uns eine Kopie Ihres Personalausweises.", "Bitte senden Sie uns keine Kopie Ihres Personalausweises."},
		"el": {"Παρακαλούμε στείλτε μας αντίγραφο εγγράφου ταυτότητας.", "Δεν απαιτείται αντίγραφο εγγράφου ταυτότητας."},
		"es": {"Por favor, envíe una copia de su documento de identidad.", "No es necesario enviar una copia de su documento de identidad."},
		"et": {"Palun saatke meile isikut tõendava dokumendi koopia.", "Isikut tõendava dokumendi koopiat ei ole vaja saata."},
		"fi": {"Lähettäkää meille kopio passistanne tai henkilökortista.", "Älkää lähettäkö kopiota henkilökortista."},
		"fr": {"Merci de nous envoyer une copie de votre pièce d'identité.", "Il n'est pas nécessaire d'envoyer une copie de votre pièce d'identité."},
		"hr": {"Molimo pošaljite presliku osobne iskaznice.", "Nije potrebno slati presliku osobne iskaznice."},
		"hu": {"Kérjük, küldje el személyi igazolványa másolatát.", "Személyi igazolvány másolata nem szükséges."},
		"is": {"Vinsamlegast sendið afrit af vegabréfi.", "Ekki senda afrit af vegabréfi."},
		"it": {"La preghiamo di inviare copia di un documento d'identità.", "Non è necessario inviare copia di un documento d'identità."},
		"lt": {"Prašome atsiųsti asmens tapatybės dokumento kopiją.", "Asmens tapatybės dokumento kopijos siųsti nereikia."},
		"lv": {"Lūdzu, nosūtiet personu apliecinoša dokumenta kopiju.", "Personu apliecinoša dokumenta kopija nav nepieciešama."},
		"nl": {"Stuur ons een kopie van uw identiteitsbewijs.", "Stuur ons geen kopie van uw identiteitsbewijs."},
		"no": {"Send oss en kopi av et identitetsdokument.", "Det er ikke nødvendig å sende et identitetsdokument."},
		"pl": {"Prosimy o przesłanie kopii dokumentu tożsamości.", "Prosimy nie przesyłać. Kopia dokumentu tożsamości nie jest wymagana."},
		"pt": {"Envie-nos uma cópia do seu documento de identificação.", "Não é necessário enviar uma cópia do seu documento de identificação."},
		"ro": {"Vă rugăm să trimiteți o copie a actului de identitate.", "Nu este necesar să trimiteți o copie a actului de identitate."},
		"sk": {"Pošlite nám kópiu dokladu totožnosti.", "Kópia dokladu totožnosti nie je potrebná."},
		"sl": {"Prosimo, pošljite kopijo osebnega dokumenta.", "Kopija osebnega dokumenta ni potrebna."},
		"sv": {"Skicka en kopia av din id-handling.", "Skicka inte någon kopia av din id-handling."},
	} {
		if !asksForIDDoc(c[0]) {
			t.Errorf("%s: a demand was missed: %s", lang, c[0])
		}
		if asksForIDDoc(c[1]) {
			t.Errorf("%s: flagged although no document is wanted: %s", lang, c[1])
		}
	}
}

func TestIDDocLessDirectWording(t *testing.T) {
	for _, s := range []string{
		"Before we can proceed, kindly forward us a government-issued ID.",
		"We are unable to action this without photo identification.",
		"Could you let us have a picture of your ID?",
		"Your request cannot be processed until we receive proof of identity.",
		"Per procedere abbiamo bisogno di un documento di identità.",
	} {
		if !asksForIDDoc(s) {
			t.Errorf("a demand was missed: %s", s)
		}
	}
	done := ClassifyResponse(&Email{Subject: "Re: Personal Data Removal Request",
		Body: "Your data has been deleted from our records. Any identity documents you send us will be deleted too."})
	if done.Type != ResponseSuccess || done.AsksForIDDoc {
		t.Errorf("a finished request asks for nothing: %s %v", done.Type, done.AsksForIDDoc)
	}
}
