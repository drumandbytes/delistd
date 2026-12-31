// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"regexp"
	"testing"
)

type i18nCase struct {
	lang, subject, body string
	want                ResponseType
}

// One realistic reply per language and verdict. They are written to read like
// what a broker's privacy desk or ticket system sends, not to echo the phrase
// lists, so a pattern that only matches its own test string fails here.
var i18nCases = []i18nCase{
	// German
	{"de", "Ihre Anfrage", "Sehr geehrter Herr Popens,\n\nIhre Daten wurden vollständig gelöscht.\n\nMit freundlichen Grüßen\nDatenschutz", ResponseSuccess},
	{"de", "Auskunft", "Sehr geehrte Damen und Herren,\n\nzu Ihrer Person haben wir keine personenbezogenen Daten gespeichert.", ResponseNoData},
	{"de", "Ihre Anfrage", "Datenschutzanfragen können wir per E-Mail nicht bearbeiten. Bitte stellen Sie Ihre Anfrage über unser Datenschutzportal.", ResponseFormRequired},
	{"de", "Ihre Anfrage", "Bitte bestätigen Sie Ihre Identität, indem Sie auf den Bestätigungslink klicken, bevor wir fortfahren.", ResponseConfirmationRequired},
	{"de", "Ihr Antrag", "Wir können Ihren Antrag leider nicht bearbeiten, da wir nicht der zuständige Ansprechpartner sind.", ResponseRejected},
	{"de", "Automatische Antwort: Ihre Anfrage", "Vielen Dank für Ihre Nachricht. Wir melden uns schnellstmöglich bei Ihnen.", ResponsePending},
	// French
	{"fr", "Votre demande", "Bonjour,\n\nLa suppression de vos données a été effectuée.\n\nCordialement", ResponseSuccess},
	{"fr", "Votre demande", "Après vérification, nous n'avons aucune donnée vous concernant dans nos fichiers.", ResponseNoData},
	{"fr", "Votre demande", "Nous ne traitons pas les demandes par e-mail. Veuillez utiliser notre formulaire en ligne.", ResponseFormRequired},
	{"fr", "Votre demande", "Afin de poursuivre, veuillez confirmer votre adresse en cliquant sur le lien de confirmation.", ResponseConfirmationRequired},
	{"fr", "Votre demande", "Nous ne pouvons pas donner suite à votre demande car nous ne sommes pas le responsable de traitement.", ResponseRejected},
	{"fr", "Réponse automatique : votre demande", "Merci pour votre message. Votre demande est en cours de traitement.", ResponsePending},
	// Spanish
	{"es", "Su solicitud", "Estimado Sr. Popens:\n\nLe informamos de que sus datos han sido eliminados de nuestros sistemas.\n\nAtentamente", ResponseSuccess},
	{"es", "Su solicitud", "Tras comprobarlo, no disponemos de ningún dato sobre usted en nuestros registros.", ResponseNoData},
	{"es", "Su solicitud", "No tramitamos solicitudes por correo electrónico. Utilice nuestro formulario en la web.", ResponseFormRequired},
	{"es", "Su solicitud", "Para continuar, confirme su identidad enviando copia de su DNI.", ResponseConfirmationRequired},
	{"es", "Su solicitud", "Lamentamos informarle de que no podemos atender su solicitud porque no somos el responsable del tratamiento.", ResponseRejected},
	{"es", "Respuesta automática", "Hemos recibido su solicitud y será tramitada en el plazo legal.", ResponsePending},
	// Italian
	{"it", "La sua richiesta", "Gentile cliente,\n\ni suoi dati sono stati cancellati dai nostri sistemi.\n\nCordiali saluti", ResponseSuccess},
	{"it", "La sua richiesta", "Dai controlli effettuati non risulta alcun dato nei nostri archivi a suo nome.", ResponseNoData},
	{"it", "La sua richiesta", "Non gestiamo richieste via e-mail. La preghiamo di compilare il nostro modulo online.", ResponseFormRequired},
	{"it", "La sua richiesta", "Per procedere confermi la sua identità inviando copia del suo documento di identità.", ResponseConfirmationRequired},
	{"it", "La sua richiesta", "Non possiamo dare seguito alla sua richiesta perché non siamo il titolare del trattamento.", ResponseRejected},
	{"it", "Risposta automatica", "Abbiamo ricevuto la sua richiesta e la prenderemo in carico al più presto.", ResponsePending},
	// Dutch
	{"nl", "Uw verzoek", "Geachte heer Popens,\n\nUw gegevens zijn verwijderd uit onze systemen.\n\nMet vriendelijke groet", ResponseSuccess},
	{"nl", "Uw verzoek", "Wij hebben geen persoonsgegevens van u in onze administratie.", ResponseNoData},
	{"nl", "Uw verzoek", "Verzoeken per e-mail behandelen wij niet. Gebruik hiervoor ons webformulier.", ResponseFormRequired},
	{"nl", "Uw verzoek", "Bevestig uw identiteit door een kopie van uw identiteitsbewijs te sturen.", ResponseConfirmationRequired},
	{"nl", "Uw verzoek", "Wij kunnen uw verzoek helaas niet inwilligen, wij zijn niet de verwerkingsverantwoordelijke.", ResponseRejected},
	{"nl", "Automatisch antwoord", "Bedankt voor uw bericht. Wij hebben uw verzoek ontvangen.", ResponsePending},
	// Polish
	{"pl", "Pana wniosek", "Szanowny Panie,\n\nPana dane zostały usunięte z naszych systemów.\n\nZ poważaniem", ResponseSuccess},
	{"pl", "Pana wniosek", "Nie przetwarzamy żadnych danych dotyczących Pana w naszych bazach.", ResponseNoData},
	{"pl", "Pana wniosek", "Wnioski przyjmujemy wyłącznie za pośrednictwem formularza na naszej stronie.", ResponseFormRequired},
	{"pl", "Pana wniosek", "Aby kontynuować, prosimy potwierdzić tożsamość i przesłać kopię dowodu osobistego.", ResponseConfirmationRequired},
	{"pl", "Pana wniosek", "Nie możemy zrealizować wniosku, ponieważ nie jesteśmy administratorem Pana danych.", ResponseRejected},
	{"pl", "Automatyczna odpowiedź", "Dziękujemy za wiadomość. Otrzymaliśmy Pana wniosek i zajmiemy się nim.", ResponsePending},
	// Swedish
	{"sv", "Din begäran", "Hej,\n\nVi har raderat alla dina personuppgifter ur våra system.\n\nMed vänliga hälsningar", ResponseSuccess},
	{"sv", "Din begäran", "Vi har inga personuppgifter om dig i våra register.", ResponseNoData},
	{"sv", "Din begäran", "Vi tar inte emot begäranden via e-post. Använd vårt formulär på webbplatsen.", ResponseFormRequired},
	{"sv", "Din begäran", "Bekräfta din identitet genom att skicka en kopia av din legitimation.", ResponseConfirmationRequired},
	{"sv", "Din begäran", "Vi kan tyvärr inte tillmötesgå din begäran eftersom vi inte är personuppgiftsansvarig.", ResponseRejected},
	{"sv", "Automatiskt svar", "Tack för ditt meddelande. Vi har tagit emot din begäran.", ResponsePending},
	// Danish
	{"da", "Din anmodning", "Hej,\n\nVi har slettet alle dine personoplysninger fra vores systemer.\n\nVenlig hilsen", ResponseSuccess},
	{"da", "Din anmodning", "Vi har ingen personoplysninger om dig i vores registre.", ResponseNoData},
	{"da", "Din anmodning", "Vi behandler ikke anmodninger via e-mail. Brug venligst vores formular.", ResponseFormRequired},
	{"da", "Din anmodning", "Bekræft din identitet ved at sende en kopi af dit pas.", ResponseConfirmationRequired},
	{"da", "Din anmodning", "Vi kan desværre ikke imødekomme din anmodning, da vi ikke er dataansvarlig.", ResponseRejected},
	{"da", "Automatisk svar", "Tak for din henvendelse. Vi har modtaget din anmodning.", ResponsePending},
	// Norwegian
	{"no", "Din forespørsel", "Hei,\n\nVi har slettet alle dine personopplysninger fra systemene våre.\n\nMed vennlig hilsen", ResponseSuccess},
	{"no", "Din forespørsel", "Vi har ingen personopplysninger om deg i våre registre.", ResponseNoData},
	{"no", "Din forespørsel", "Vi behandler ikke forespørsler via e-post. Bruk vårt skjema på nettsiden.", ResponseFormRequired},
	{"no", "Din forespørsel", "Bekreft identiteten din ved å sende en kopi av ditt pass.", ResponseConfirmationRequired},
	{"no", "Din forespørsel", "Vi kan dessverre ikke imøtekomme din forespørsel fordi vi ikke er behandlingsansvarlig.", ResponseRejected},
	{"no", "Automatisk svar", "Takk for din henvendelse. Vi har mottatt din forespørsel.", ResponsePending},
	// Finnish
	{"fi", "Pyyntösi", "Hei,\n\nOlemme poistaneet kaikki henkilötietosi järjestelmistämme.\n\nYstävällisin terveisin", ResponseSuccess},
	{"fi", "Pyyntösi", "Meillä ei ole sinua koskevia tietoja rekisterissämme.", ResponseNoData},
	{"fi", "Pyyntösi", "Emme käsittele pyyntöjä sähköpostitse. Käytä lomakkeen kautta tehtävää pyyntöä.", ResponseFormRequired},
	{"fi", "Pyyntösi", "Vahvista henkilöllisyytesi lähettämällä kopio passistasi.", ResponseConfirmationRequired},
	{"fi", "Pyyntösi", "Emme valitettavasti voi toteuttaa pyyntöäsi, koska emme ole rekisterinpitäjä.", ResponseRejected},
	{"fi", "Automaattinen vastaus", "Kiitos viestistäsi. Olemme vastaanottaneet pyyntösi.", ResponsePending},
	// Portuguese
	{"pt", "O seu pedido", "Exmo. Senhor,\n\nOs seus dados foram eliminados dos nossos sistemas.\n\nCom os melhores cumprimentos", ResponseSuccess},
	{"pt", "O seu pedido", "Não temos quaisquer dados sobre si nos nossos registos.", ResponseNoData},
	{"pt", "O seu pedido", "Não tratamos pedidos por e-mail. Utilize o nosso formulário no site.", ResponseFormRequired},
	{"pt", "O seu pedido", "Para prosseguir, confirme a sua identidade enviando cópia do seu cartão de cidadão.", ResponseConfirmationRequired},
	{"pt", "O seu pedido", "Não podemos dar seguimento ao seu pedido porque não somos o responsável pelo tratamento.", ResponseRejected},
	{"pt", "Resposta automática", "Obrigado pela sua mensagem. Recebemos o seu pedido.", ResponsePending},
	// Slovak
	{"sk", "Vaša žiadosť", "Dobrý deň,\n\nVaše osobné údaje boli vymazané z našich systémov.\n\nS pozdravom", ResponseSuccess},
	{"sk", "Vaša žiadosť", "O vás nespracúvame žiadne osobné údaje v našich databázach.", ResponseNoData},
	{"sk", "Vaša žiadosť", "Žiadosti nevybavujeme e-mailom, použite prosím náš formulár na webe.", ResponseFormRequired},
	{"sk", "Vaša žiadosť", "Potvrďte svoju totožnosť zaslaním kópie občianskeho preukazu.", ResponseConfirmationRequired},
	{"sk", "Vaša žiadosť", "Vašej žiadosti bohužiaľ nemôžeme vyhovieť, pretože nie sme prevádzkovateľ.", ResponseRejected},
	{"sk", "Automatická odpoveď", "Ďakujeme za správu. Prijali sme vašu žiadosť.", ResponsePending},
	// Estonian
	{"et", "Teie taotlus", "Tere,\n\nTeie isikuandmed on kustutatud meie süsteemidest.\n\nLugupidamisega", ResponseSuccess},
	{"et", "Teie taotlus", "Meil ei ole teie kohta ühtegi andmeid meie andmebaasis.", ResponseNoData},
	{"et", "Teie taotlus", "Me ei menetle taotlusi e-posti teel, kasutage palun meie vormi kaudu esitamist.", ResponseFormRequired},
	{"et", "Teie taotlus", "Kinnitage oma isik, saates koopia passist.", ResponseConfirmationRequired},
	{"et", "Teie taotlus", "Me ei saa kahjuks teie taotlust rahuldada, sest me ei ole vastutav töötleja.", ResponseRejected},
	{"et", "Automaatne vastus", "Täname teid kirja eest. Oleme teie taotluse kätte saanud.", ResponsePending},
}

// Other phrasings of the same outcomes: suppression lists, retention duties,
// "ask the controller", ticket numbers and deadlines.
var i18nMoreCases = []i18nCase{
	{"de", "Ihre Anfrage", "Ihre E-Mail-Adresse wurde in unsere Sperrliste aufgenommen.", ResponseSuccess},
	{"de", "Ihre Anfrage", "Eine Löschung ist leider nicht möglich, da gesetzliche Aufbewahrungsfristen bestehen.", ResponseRejected},
	{"de", "Eingang", "Ihre Anfrage ist bei uns eingegangen. Ihre Vorgangsnummer lautet 48213.", ResponsePending},
	{"fr", "Votre demande", "Votre compte a bien été supprimé et vos coordonnées ajoutées à notre liste d'opposition.", ResponseSuccess},
	{"fr", "Votre demande", "Une obligation légale de conservation nous empêche de supprimer ces informations.", ResponseRejected},
	{"fr", "Votre demande", "Nous accusons réception de votre demande, numéro de dossier 48213.", ResponsePending},
	{"es", "Su solicitud", "Su cuenta ha sido eliminada y su correo incluido en nuestra lista de exclusión.", ResponseSuccess},
	{"es", "Su solicitud", "Existe una obligación legal de conservación que nos impide suprimir sus datos.", ResponseRejected},
	{"es", "Su solicitud", "Acusamos recibo de su solicitud. Número de expediente 48213.", ResponsePending},
	{"it", "La sua richiesta", "Abbiamo provveduto alla cancellazione dei suoi dati e il suo indirizzo è nella lista di esclusione.", ResponseSuccess},
	{"it", "La sua richiesta", "Non è possibile cancellare i dati: sussistono obblighi di legge di conservazione.", ResponseRejected},
	{"it", "La sua richiesta", "Le confermiamo la ricezione della richiesta, numero pratica 48213.", ResponsePending},
	{"nl", "Uw verzoek", "Uw account is verwijderd en uw gegevens zijn geanonimiseerd.", ResponseSuccess},
	{"nl", "Uw verzoek", "Wegens de wettelijke bewaarplicht kunnen wij uw gegevens niet wissen.", ResponseRejected},
	{"nl", "Uw verzoek", "Wij hebben uw verzoek ontvangen, dossiernummer 48213.", ResponsePending},
	{"pl", "Pana wniosek", "Pana konto zostało usunięte, a dane trwale usunięte z naszych systemów.", ResponseSuccess},
	{"pl", "Pana wniosek", "Nie jest możliwe usunięcie danych z uwagi na obowiązek przechowywania.", ResponseRejected},
	{"pl", "Pana wniosek", "Otrzymaliśmy wniosek, numer zgłoszenia 48213.", ResponsePending},
	{"sv", "Din begäran", "Ditt konto har raderats och dina uppgifter har anonymiserats.", ResponseSuccess},
	{"sv", "Din begäran", "Vi har en lagstadgad skyldighet att bevara uppgifterna och kan därför inte radera dem.", ResponseRejected},
	{"sv", "Din begäran", "Vi har tagit emot din begäran. Ärendenummer 48213.", ResponsePending},
	{"da", "Din anmodning", "Din konto er slettet og dine oplysninger er anonymiseret.", ResponseSuccess},
	{"da", "Din anmodning", "På grund af lovpligtig opbevaring kan vi desværre ikke slette oplysningerne.", ResponseRejected},
	{"da", "Din anmodning", "Vi har modtaget din anmodning. Sagsnummer 48213.", ResponsePending},
	{"no", "Din forespørsel", "Din konto er slettet og opplysningene er anonymisert.", ResponseSuccess},
	{"no", "Din forespørsel", "På grunn av lovpålagt oppbevaring kan vi dessverre ikke slette opplysningene.", ResponseRejected},
	{"no", "Din forespørsel", "Vi har mottatt din forespørsel. Saksnummer 48213.", ResponsePending},
	{"fi", "Pyyntösi", "Tilisi on poistettu ja tiedot on anonymisoitu.", ResponseSuccess},
	{"fi", "Pyyntösi", "Lakisääteinen säilytysvelvollisuus estää tietojesi poistamisen.", ResponseRejected},
	{"fi", "Pyyntösi", "Olemme vastaanottaneet pyyntösi. Tapausnumero 48213.", ResponsePending},
	{"pt", "O seu pedido", "A sua conta foi eliminada e os dados foram anonimizados.", ResponseSuccess},
	{"pt", "O seu pedido", "Existe uma obrigação legal de conservação que impede a eliminação dos dados.", ResponseRejected},
	{"pt", "O seu pedido", "Recebemos o seu pedido. Número de processo 48213.", ResponsePending},
	{"sk", "Vaša žiadosť", "Váš účet bol zrušený a údaje boli anonymizované.", ResponseSuccess},
	{"sk", "Vaša žiadosť", "Vymazanie nie je možné pre zákonnú povinnosť uchovávania údajov.", ResponseRejected},
	{"sk", "Vaša žiadosť", "Prijali sme vašu žiadosť. Číslo tiketu 48213.", ResponsePending},
	{"et", "Teie taotlus", "Teie konto on kustutatud ja andmed on anonüümitud.", ResponseSuccess},
	{"et", "Teie taotlus", "Seadusest tulenev säilitamiskohustus ei võimalda andmeid kustutada.", ResponseRejected},
	{"et", "Teie taotlus", "Oleme teie taotluse kätte saanud. Juhtumi number 48213.", ResponsePending},
}

func TestMultilingualReplies(t *testing.T) {
	for _, c := range append(i18nCases, i18nMoreCases...) {
		got := ClassifyResponse(&Email{From: "privacy@broker.example", FromDomain: "broker.example", Subject: c.subject, Body: c.body})
		if got.Type != c.want {
			t.Errorf("%s: want %s, got %s (conf %.2f review %v)\n  %q", c.lang, c.want, got.Type, got.Confidence, got.NeedsReview, c.body)
		}
	}
}

// A promise, a negation or a hedge must not close the request.
func TestMultilingualNotSuccess(t *testing.T) {
	for lang, body := range map[string]string{
		"de": "Ihre Daten werden gelöscht, sobald Sie Ihre Identität bestätigt haben.",
		"fr": "Vos données seront supprimées dès que vous aurez confirmé votre identité.",
		"es": "Sus datos serán eliminados una vez verificada su identidad.",
		"it": "I suoi dati saranno cancellati una volta verificata la sua identità.",
		"nl": "Uw gegevens worden verwijderd zodra u uw identiteit heeft bevestigd.",
		"pl": "Pana dane zostaną usunięte po potwierdzeniu tożsamości.",
		"sv": "Dina personuppgifter kommer att raderas när du har bekräftat din identitet.",
		"da": "Dine personoplysninger vil blive slettet, når du har bekræftet din identitet.",
		"no": "Dine personopplysninger vil bli slettet når du har bekreftet identiteten din.",
		"fi": "Tietosi poistetaan, kun olet vahvistanut henkilöllisyytesi.",
		"pt": "Os seus dados serão eliminados após confirmar a sua identidade.",
		"sk": "Vaše údaje budú vymazané po potvrdení vašej totožnosti.",
		"et": "Teie andmed kustutatakse pärast isiku tuvastamist.",
	} {
		got := ClassifyResponse(&Email{From: "privacy@broker.example", FromDomain: "broker.example", Subject: "Ihre Anfrage", Body: body})
		if got.Type == ResponseSuccess && !got.NeedsReview {
			t.Errorf("%s: future-tense reply taken as a completed removal: %q", lang, body)
		}
	}
	for lang, body := range map[string]string{
		"de": "Ihre Daten wurden nicht gelöscht.",
		"fr": "Vos données n'ont pas été supprimées.",
		"es": "Sus datos no han sido eliminados.",
		"nl": "Uw gegevens zijn niet verwijderd.",
	} {
		got := ClassifyResponse(&Email{From: "privacy@broker.example", FromDomain: "broker.example", Subject: "Anfrage", Body: body})
		if got.Type == ResponseSuccess && !got.NeedsReview {
			t.Errorf("%s: negated reply taken as success: %q", lang, body)
		}
	}
}

func TestMultilingualBounceAndQuotes(t *testing.T) {
	for _, subject := range []string{"Nicht zustellbar: Ihre Anfrage", "Échec de la remise du message", "Mancata consegna", "Bezorging mislukt", "Leverans misslyckades"} {
		got := ClassifyResponse(&Email{From: "mailer-daemon@example.org", Subject: subject, Body: "Diese Nachricht konnte nicht zugestellt werden."})
		if got.Type != ResponseBounced {
			t.Errorf("%q: want bounced, got %s", subject, got.Type)
		}
	}
	// a quoted request must not count as the broker's own words
	body := "Wir melden uns.\n\nAm 3. Dezember 2026 schrieb Max Mustermann:\n> Bitte bestätigen Sie, dass Sie keine personenbezogenen Daten zu mir gespeichert haben."
	if matched, _ := noDataVerdict(newText("Re: Löschantrag"), newText(noDataReplyText(body))); matched {
		t.Error("quoted German original counted as a no-data reply")
	}
}

// Go's \b is ASCII-only: hedge words that start or end in a non-ASCII letter
// ("será", "żadnych") must still match.
func TestHedgeWordsWithNonASCIIEdgesWork(t *testing.T) {
	if !successNegatedBefore.MatchString("su solicitud será ") {
		t.Error(`"será" does not negate a following success phrase`)
	}
	if successNegatedBefore.MatchString("su solicitud seráfico ") {
		t.Error("matched inside a longer word")
	}
	re := regexp.MustCompile(wordAlt([]string{"żadnych", "éventuellement", "ännu inte"}))
	for _, text := range []string{"brak żadnych danych", "éventuellement oui", "det finns ännu inte"} {
		if !re.MatchString(text) {
			t.Errorf("%q: non-ASCII word edge never matches", text)
		}
	}
	if re.MatchString("żadnychx") {
		t.Error("matched a prefix of a longer word")
	}
}

func TestHedgedPairSingleSpace(t *testing.T) {
	re := regexp.MustCompile(hedgedPair([]string{"ако", "εάν", "jeśli"}, []string{"няма", "δεν", "żadnych"}))
	for _, text := range []string{"ако няма", "ако  няма", "ако не знам, няма", "εάν δεν", "Jeśli żadnych", "jeśli, żadnych", "x ако - няма"} {
		if !re.MatchString(text) {
			t.Errorf("%q: should match", text)
		}
	}
	for _, text := range []string{"каконяма", "ако ханяма", "ако xняма", "нако няма", "ако"} {
		if re.MatchString(text) {
			t.Errorf("%q: should not match", text)
		}
	}
	ascii := regexp.MustCompile(hedgedPair([]string{"if"}, []string{"no"}))
	if !ascii.MatchString("if there is no data") || ascii.MatchString("if there is nothing") {
		t.Error("ASCII words broke")
	}
}
