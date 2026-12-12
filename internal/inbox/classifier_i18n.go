// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// langRules are one language's reply phrases, in the DSL of phrases() (a space
// is any run of whitespace). init() appends them to the package lists. Keep
// success, noData and reject specific: those verdicts close a request, so a
// false hit costs more than a miss, which only sends the reply to a person.
type langRules struct {
	success     []string // removal done, past tense only
	noData      []string // nothing on file for you
	form        []string // use our form or portal, no email requests
	confirm     []string // verify identity, click to confirm
	reject      []string // refusal, wrong controller, manifestly unfounded
	pending     []string // received, ticket, auto-reply, out of office
	subjPending []string
	subjSuccess []string
	bounce      []string
	negation    string // words that negate a success phrase right before it
	conditional string // "if", "may": a no-data claim after it is not a finding
	negative    string // "no", "not", "none"
	quoteHeader string // start of a quoted original ("On ... wrote:")
}

var i18nRules = []langRules{
	{ // German (adds to classifier_eu.go)
		success: []string{
			`daten (wurden|sind) (vollständig|erfolgreich|bereits) (gelöscht|entfernt)`,
			`haben (ihre|die) (personenbezogenen )?daten (vollständig|erfolgreich) (gelöscht|entfernt)`,
			`(löschung|entfernung) .{0,30}(erfolgt|erledigt|umgesetzt)`,
			`ihrem (löschantrag|löschungsersuchen|antrag auf löschung) .{0,20}(entsprochen|stattgegeben)`,
		},
		noData: []string{
			`keine (personenbezogenen )?daten (zu|über|von) ihnen (gespeichert|vor|vorhanden)`,
			`nicht in unserem (datenbestand|system|bestand)`,
			`(kein|keinen) (datensatz|eintrag) (zu|über|von) ihnen`,
			`haben wir keine (personenbezogenen )?daten .{0,40}gespeichert`,
		},
		form: []string{
			`(nur|ausschließlich) (über|per) (unser|das) (online[- ]?)?(formular|portal)`,
			`nicht per e-?mail (bearbeiten|entgegennehmen|bearbeitet)`,
			`(stellen|senden|reichen) sie .{0,40}(über|via) (unser|das) (portal|formular)`,
		},
		confirm: []string{
			`(bestätigen|verifizieren) sie (bitte )?(ihre|die) (e-?mail|anfrage|identität)`,
			`identitätsnachweis`,
			`bestätigungs(link|mail|code)`,
		},
		reject: []string{
			`ihren (antrag|anfrage) (leider )?nicht (bearbeiten|erfüllen|entsprechen)`,
			`(antrag|anfrage|ersuchen) (wird |wurde )?abgelehnt`,
			`offensichtlich (unbegründet|exzessiv)`,
			`(nicht|kein) (der |die |das )?(richtige|zuständige)[nr]? (ansprechpartner|verantwortliche)`,
			`(sind|bin) kein (datenhändler|adresshändler)`,
		},
		pending: []string{
			`abwesenheitsnotiz|automatische antwort|automatisch generiert|außer haus`,
			`(derzeit|momentan) nicht (im büro|erreichbar)`,
			`ihre (anfrage|nachricht) (wird|wurde) (bearbeitet|weitergeleitet|erfasst)`,
			`(vielen|besten) dank für (ihre|ihr) (nachricht|anfrage|e-?mail|schreiben)`,
			`wir (melden|werden) uns`,
		},
		subjPending: []string{`^automatische antwort`, `^abwesenheit`, `ihre anfrage (ist|wurde) eingegangen`, `bestätigung ihrer anfrage`},
		subjSuccess: []string{`löschbestätigung|löschung bestätigt`},
		bounce:      []string{`nicht zustellbar|unzustellbar`, `zustellung fehlgeschlagen`, `adresse nicht gefunden`},
		negation:    `nicht|kein|keine|noch nicht|sobald|werden`,
		conditional: `falls|wenn|sofern|eventuell`,
		negative:    `keine|kein|nicht`,
		quoteHeader: `am .+ schrieb|von:|gesendet:`,
	},
	{ // French
		success: []string{
			`suppression (de vos données )?(a été|est) (effectuée|réalisée)`,
			`nous avons procédé à (la|l['’])(suppression|effacement)`,
			`données personnelles (ont|a) été (supprimées|effacées)|données (personnelles )?ont été anonymisées`,
		},
		noData: []string{
			`nous n['’]avons (aucune|pas de) (donnée|trace|dossier)`,
			`aucun (enregistrement|dossier|compte) (à votre nom|vous concernant|associé)`,
		},
		form: []string{
			`(par le biais|par l['’]intermédiaire) (de notre|de ce|du) (formulaire|portail)`,
			`ne traitons pas les demandes par e-?mail`,
		},
		confirm: []string{
			`lien de (confirmation|vérification)`,
			`confirmer votre (adresse|demande)`,
			`pièce justificative`,
		},
		reject: []string{
			`ne (pouvons|sommes) (pas|en mesure) (donner suite|traiter|répondre favorablement)`,
			`demande (est |a été )?(refusée|rejetée)`,
			`manifestement (infondée|excessive)`,
			`nous ne sommes pas (un |le )?(courtier|responsable de traitement)`,
		},
		pending: []string{
			`réponse automatique|message d['’]absence|hors du bureau|absent[e]? du bureau`,
			`votre demande (est|a été) (en cours de traitement|enregistrée|prise en compte)`,
			`merci (de|pour) (votre|avoir) (message|contacté|écrit)`,
		},
		subjPending: []string{`^réponse automatique`, `^absence`, `votre demande a bien été`},
		subjSuccess: []string{`confirmation de (suppression|l['’]effacement)`},
		bounce:      []string{`échec de (la )?(remise|livraison)`, `message non remis`, `adresse (introuvable|inconnue)`},
		negation:    `ne|pas|sera|seront|dès que|après`,
		conditional: `si|sous réserve|éventuellement`,
		negative:    `aucune|aucun|pas`,
		quoteHeader: `le .+ a écrit|de\s*:|envoyé\s*:`,
	},
	{ // Spanish
		success: []string{
			`(sus datos|sus datos personales) (han sido|fueron) (eliminados|suprimidos|borrados)`,
			`hemos (eliminado|suprimido|borrado) (todos )?(sus|los) datos`,
			`(supresión|eliminación) de sus datos .{0,20}(realizada|efectuada|completada)`,
			`su solicitud (de supresión )?(ha sido|fue) (atendida|tramitada|completada)`,
		},
		noData: []string{
			`no (tenemos|disponemos de|constan|figuran) (ningún|datos|registros?) .{0,30}(sobre usted|suyos|a su nombre)`,
			`no (hemos encontrado|se ha encontrado) (ningún|datos|registros?)`,
			`no (consta|figura) en nuestr[oa]s (base|registros|sistemas)`,
		},
		form: []string{
			`(a través de|mediante|utilice) (nuestro|el) (formulario|portal)`,
			`no (tramitamos|atendemos|gestionamos) (solicitudes )?por (correo|e-?mail)`,
		},
		confirm: []string{
			`(confirme|verifique) (su|el) (identidad|correo|solicitud|dirección)`,
			`enlace de (confirmación|verificación)`,
			`copia (de su|del) (dni|documento de identidad|pasaporte)`,
		},
		reject: []string{
			`no (podemos|es posible) (atender|tramitar|acceder a) su solicitud`,
			`solicitud (ha sido |es |fue )?(denegada|rechazada)`,
			`manifiestamente (infundada|excesiva)`,
			`no somos (el|la) (responsable del tratamiento|empresa)`,
		},
		pending: []string{
			`respuesta automática|mensaje automático|fuera de la oficina|ausente de la oficina`,
			`(hemos|hemos recibido) (recibido )?su (solicitud|mensaje|correo)`,
			`su solicitud (está siendo|ha sido) (tramitada|procesada|registrada)`,
			`(gracias|agradecemos) (por|su) (contactar|escribirnos|mensaje|correo)`,
		},
		subjPending: []string{`^respuesta automática`, `^fuera de (la )?oficina`, `solicitud recibida`, `acuse de recibo`},
		subjSuccess: []string{`(datos )?(eliminados|suprimidos)`, `confirmación de (supresión|eliminación)`},
		bounce:      []string{`no se (pudo|ha podido) entregar`, `error de entrega`, `dirección no (encontrada|existe)`},
		negation:    `no|será|serán|una vez|cuando`,
		conditional: `si|en caso de|quizás|podría`,
		negative:    `no|ningún|ninguna`,
		quoteHeader: `el .+ escribió|de:|enviado:`,
	},
	{ // Italian
		success: []string{
			`(i suoi|i vostri) dati (sono stati|sono) (cancellati|eliminati|rimossi)`,
			`abbiamo (cancellato|eliminato|rimosso) (tutti )?(i suoi|i tuoi) dati`,
			`(cancellazione|eliminazione) .{0,25}(effettuata|eseguita|completata)`,
			`la sua richiesta (di cancellazione )?è stata (evasa|accolta|completata)`,
		},
		noData: []string{
			`non (abbiamo|deteniamo|trattiamo) (alcun|dati|nessun).{0,30}(che la riguard|a suo nome|su di lei)`,
			`non (risulta|risultano) (alcun|nessun).{0,30}(nostri|nei nostri) (archivi|sistemi|database)`,
		},
		form: []string{
			`(tramite|attraverso|compil\w+) (il nostro|il) (modulo|form|portale)`,
			`non (gestiamo|trattiamo|accettiamo) richieste (via|per) e-?mail`,
		},
		confirm: []string{
			`(confermi|verifichi|conferma) (la sua|il suo) (identità|indirizzo|richiesta)`,
			`link di (conferma|verifica)`,
			`copia (del suo|di un) (documento|passaporto|carta d['’]identità)`,
		},
		reject: []string{
			`non (possiamo|siamo in grado di) (dare seguito|evadere|accogliere) (alla sua|la sua) richiesta`,
			`richiesta (è stata |viene )?(respinta|rifiutata|negata)`,
			`manifestamente (infondata|eccessiva)`,
			`non siamo (il )?(titolare del trattamento|un data broker)`,
		},
		pending: []string{
			`risposta automatica|messaggio automatico|fuori ufficio|assente dall['’]ufficio`,
			`abbiamo (ricevuto|preso in carico) la (sua|vostra) (richiesta|e-?mail|segnalazione)`,
			`la sua richiesta è (in corso di|stata) (elaborazione|registrata|presa in carico)`,
			`grazie per (averci|il suo) (contattato|scritto|messaggio)`,
		},
		subjPending: []string{`^risposta automatica`, `^fuori ufficio`, `richiesta ricevuta`, `conferma di ricezione`},
		subjSuccess: []string{`dati (cancellati|eliminati)`, `conferma di cancellazione`},
		bounce:      []string{`mancata consegna`, `impossibile recapitare`, `indirizzo (non trovato|inesistente)`},
		negation:    `non|sarà|saranno|una volta|appena`,
		conditional: `se|qualora|eventualmente|potrebbe`,
		negative:    `non|nessun|nessuno|alcun`,
		quoteHeader: `il giorno .+ ha scritto|da:|inviato:`,
	},
	{ // Dutch
		success: []string{
			`(uw|de) (persoons)?gegevens (zijn|werden) (verwijderd|gewist)`,
			`wij hebben (al )?uw (persoons)?gegevens (verwijderd|gewist)`,
			`(verwijdering|wissing) .{0,25}(uitgevoerd|voltooid|afgerond)`,
			`uw verzoek (tot (verwijdering|wissing) )?is (uitgevoerd|afgehandeld|ingewilligd)`,
		},
		noData: []string{
			`(wij )?(hebben|bewaren|verwerken) geen (persoons)?gegevens (van|over) u`,
			`u (komt|staat) niet (voor )?in (ons|onze) (bestand|systeem|database|administratie)`,
		},
		form: []string{
			`(via|met) (ons|het) (webformulier|formulier|portaal)`,
			`(behandelen|verwerken) (wij )?geen verzoeken (via|per) e-?mail`,
			`verzoeken (via|per) e-?mail (behandelen|verwerken|accepteren) wij niet`,
			`gebruik .{0,20}(ons|het) (web)?formulier`,
		},
		confirm: []string{
			`(bevestig|verifieer) (uw|je) (identiteit|e-?mailadres|verzoek)`,
			`(bevestigings|verificatie)link`,
			`kopie van (uw|een) (identiteitsbewijs|paspoort|id)`,
		},
		reject: []string{
			`(kunnen|kan) (wij )?(uw|het) verzoek (helaas )?niet (behandelen|inwilligen|uitvoeren)`,
			`verzoek (is |wordt )?(afgewezen|geweigerd)`,
			`kennelijk (ongegrond|buitensporig)`,
			`wij zijn (niet de|geen) (verwerkingsverantwoordelijke|databroker)`,
		},
		pending: []string{
			`automatisch(e)? (antwoord|bericht)|afwezigheidsmelding|niet (aanwezig|op kantoor)`,
			`wij hebben uw (verzoek|bericht|e-?mail) (ontvangen|in behandeling genomen)`,
			`uw verzoek (is|wordt) (in behandeling|geregistreerd)`,
			`bedankt voor (uw|het) (bericht|verzoek|contact)`,
		},
		subjPending: []string{`^automatisch antwoord`, `^afwezig`, `ontvangstbevestiging`, `verzoek ontvangen`},
		subjSuccess: []string{`(gegevens )?(verwijderd|gewist)`, `bevestiging van (verwijdering|wissing)`},
		bounce:      []string{`bezorging mislukt`, `niet bezorgd`, `adres (niet gevonden|bestaat niet)`},
		negation:    `niet|geen|zal|zullen|zodra|nog niet`,
		conditional: `als|indien|mogelijk|eventueel`,
		negative:    `geen|niet`,
		quoteHeader: `op .+ schreef|van:|verzonden:`,
	},
	{ // Polish
		success: []string{
			`(pani|pana|twoje|państwa) dane (zostały|został) (usunięte|usunięty)`,
			`usunęliśmy (wszystkie )?(pani|pana|twoje|państwa)? ?dane`,
			`(usunięcie|wykonanie) (danych )?.{0,25}(zostało|zostały) (wykonane|zrealizowane|zakończone)`,
			`(pani|pana|państwa) (wniosek|żądanie) (o usunięcie )?został[oa]? (zrealizowan|rozpatrzon)`,
		},
		noData: []string{
			`nie (posiadamy|przetwarzamy|przechowujemy) (żadnych )?danych .{0,25}(pani|pana|państwa|dotyczących)`,
			`nie (figuruje|figurują) (pani|pan|państwo) w naszych (bazach|rejestrach|systemach)`,
		},
		form: []string{
			`(za pośrednictwem|poprzez|przez) (naszego )?(formularza|portalu)`,
			`nie (przyjmujemy|obsługujemy|realizujemy) (wniosków|żądań) (drogą mailową|e-?mailem|mailowo)`,
		},
		confirm: []string{
			`(potwierdź|potwierdzić|zweryfikować) (pani|pana|swoją|państwa)? ?(tożsamość|adres|wniosek)`,
			`link (potwierdzający|weryfikacyjny)`,
			`kopię (dowodu|paszportu|dokumentu tożsamości)`,
		},
		reject: []string{
			`nie (możemy|jesteśmy w stanie) (zrealizować|rozpatrzyć|uwzględnić) (pani|pana|państwa)? ?(wniosku|żądania)`,
			`(wniosek|żądanie) (zostało |został )?(odrzucon|odmówion)`,
			`oczywiście (nieuzasadnion|nadmiern)`,
			`nie jesteśmy (administratorem|brokerem danych)`,
		},
		pending: []string{
			`automatyczn(a|ą) (odpowiedź|wiadomość)|nieobecn(y|a|ość)|poza biurem`,
			`(otrzymaliśmy|potwierdzamy otrzymanie) (pani|pana|państwa)? ?(wniosek|wiadomość|zgłoszenie)`,
			`(wniosek|zgłoszenie) (jest|został[oa]?) (w trakcie|rozpatrywan|zarejestrowan)`,
			`dziękujemy za (wiadomość|kontakt|zgłoszenie)`,
		},
		subjPending: []string{`^automatyczna odpowiedź`, `^nieobecność`, `potwierdzenie (otrzymania|przyjęcia)`},
		subjSuccess: []string{`dane usunięte`, `potwierdzenie usunięcia`},
		bounce:      []string{`nie dostarczon`, `nie można dostarczyć`, `adres nie istnieje`},
		negation:    `nie|zostanie|zostaną|po`,
		conditional: `jeśli|jeżeli|gdyby|ewentualnie`,
		negative:    `nie|brak|żadnych`,
		quoteHeader: `dnia .+ napisał|od:|wysłano:`,
	},
	{ // Swedish
		success: []string{
			`(dina|era) (personuppgifter|uppgifter) (har|är) (blivit )?(raderade|borttagna)`,
			`vi har (raderat|tagit bort) (alla )?(dina|era) (personuppgifter|uppgifter)`,
			`(radering|borttagning) .{0,25}(genomförd|utförd|slutförd)`,
			`din begäran (om radering )?har (genomförts|hanterats|slutförts)`,
		},
		noData: []string{
			`vi (har|behandlar|lagrar) (inga|inte några) (personuppgifter|uppgifter) (om|rörande) (dig|er)`,
			`du (finns|förekommer) inte i (vårt|våra) (register|system|databas)`,
		},
		form: []string{
			`(via|genom|använd) (vårt|vår) (formulär|webbformulär|portal)`,
			`vi (hanterar|behandlar|tar emot) inte (begäranden|ärenden) (via|per) e-?post`,
		},
		confirm: []string{
			`(bekräfta|verifiera) (din|er) (identitet|e-?postadress|begäran)`,
			`(bekräftelse|verifierings)länk`,
			`kopia (av|på) (din|ditt|er) (id-handling|legitimation|pass)`,
		},
		reject: []string{
			`vi (kan|har möjlighet) (tyvärr )?inte (tillmötesgå|behandla|genomföra) (din|er) begäran`,
			`begäran (har |blivit )?(avslagits|avslagen|nekats)`,
			`uppenbart (ogrundad|orimlig)`,
			`vi är (inte|ingen) (personuppgiftsansvarig|datamäklare)`,
		},
		pending: []string{
			`automatiskt svar|autosvar|frånvaromeddelande|(är )?(för tillfället|just nu) (inte|ej) (på kontoret|tillgänglig)`,
			`vi har (tagit emot|mottagit) (din|er) (begäran|förfrågan|e-?post|ärende)`,
			`(din|ditt) (begäran|ärende) (behandlas|har registrerats)`,
			`tack för (ditt|din) (meddelande|mejl|e-?post|kontakt)`,
		},
		subjPending: []string{`^automatiskt svar`, `^autosvar`, `^frånvaro`, `bekräftelse på (din|er) (begäran|förfrågan)`, `ärende(t)? mottaget`},
		subjSuccess: []string{`(uppgifter )?(raderade|borttagna)`, `bekräftelse på radering`},
		bounce:      []string{`kunde inte levereras`, `leverans misslyckades`, `adressen (finns inte|hittades inte)`},
		negation:    `inte|ännu inte|kommer|när`,
		conditional: `om|eventuellt|ifall`,
		negative:    `inga|inte|ingen|inget`,
		quoteHeader: `den .+ skrev|från:|skickat:`,
	},
	{ // Danish
		success: []string{
			`(dine|jeres) (personoplysninger|oplysninger|data) (er|blev) (blevet )?(slettet|fjernet)`,
			`vi har (slettet|fjernet) (alle )?(dine|jeres) (personoplysninger|oplysninger|data)`,
			`(sletningen|fjernelsen) .{0,25}(er gennemført|er udført|er afsluttet)`,
			`(din|jeres) (anmodning|begæring) (om sletning )?er (gennemført|behandlet|imødekommet)`,
		},
		noData: []string{
			`vi (har|behandler|opbevarer) ingen (personoplysninger|oplysninger|data) (om|vedrørende) (dig|jer)`,
			`du (findes|fremgår) ikke i (vores|vore) (register|systemer|database)`,
		},
		form: []string{
			`(via|gennem|brug) (vores|vor) (formular|webformular|portal)`,
			`vi (behandler|modtager|håndterer) ikke (anmodninger|henvendelser) (via|pr\.?) e-?mail`,
		},
		confirm: []string{
			`(bekræft|verificér|verificer) (din|jeres) (identitet|e-?mailadresse|anmodning)`,
			`(bekræftelses|verifikations)link`,
			`kopi af (dit|jeres) (id|pas|kørekort|legitimation)`,
		},
		reject: []string{
			`vi (kan|har mulighed for) (desværre )?ikke (imødekomme|behandle|gennemføre) (din|jeres) (anmodning|begæring)`,
			`(anmodning|begæring) (er )?(afvist|afslået)`,
			`åbenbart (ugrundet|uberettiget)`,
			`vi er (ikke|ingen) (dataansvarlig|datamægler)`,
		},
		pending: []string{
			`automatisk svar|autosvar|fraværsbesked|(er )?(ikke på kontoret|ude af kontoret)`,
			`vi har (modtaget|registreret) (din|jeres) (anmodning|henvendelse|mail|e-?mail)`,
			`(din|jeres) (anmodning|henvendelse) (behandles|er registreret)`,
			`tak for (din|jeres) (henvendelse|besked|mail|e-?mail)`,
		},
		subjPending: []string{`^automatisk svar`, `^autosvar`, `^fravær`, `bekræftelse på (din|jeres) (anmodning|henvendelse)`},
		subjSuccess: []string{`(oplysninger )?(slettet|fjernet)`, `bekræftelse på sletning`},
		bounce:      []string{`kunne ikke leveres`, `levering mislykkedes`, `adressen (findes ikke|blev ikke fundet)`},
		negation:    `ikke|endnu ikke|vil|når`,
		conditional: `hvis|eventuelt|såfremt`,
		negative:    `ingen|ikke|intet`,
		quoteHeader: `den .+ skrev|fra:|sendt:`,
	},
	{ // Norwegian (bokmål)
		success: []string{
			`(dine|deres) (personopplysninger|opplysninger|data) (er|har blitt) (blitt )?(slettet|fjernet)`,
			`vi har (slettet|fjernet) (alle )?(dine|deres) (personopplysninger|opplysninger|data)`,
			`(slettingen|fjerningen) .{0,25}(er gjennomført|er utført|er fullført)`,
			`(din|deres) (forespørsel|anmodning) (om sletting )?er (gjennomført|behandlet|imøtekommet)`,
		},
		noData: []string{
			`vi (har|behandler|lagrer) ingen (personopplysninger|opplysninger|data) (om|knyttet til) (deg|dere)`,
			`du (finnes|fremgår) ikke i (våre|vårt) (register|systemer|database)`,
		},
		form: []string{
			`(via|gjennom|bruk) (vårt|vår) (skjema|nettskjema|portal)`,
			`vi (behandler|mottar|håndterer) ikke (forespørsler|henvendelser) (via|på) e-?post`,
		},
		confirm: []string{
			`(bekreft|verifiser) (din|deres) (identitet|e-?postadresse|forespørsel)`,
			`(bekreftelses|verifiserings)lenke`,
			`kopi av (ditt|deres) (id|pass|førerkort|legitimasjon)`,
		},
		reject: []string{
			`vi (kan|har mulighet til) (dessverre )?ikke (imøtekomme|behandle|gjennomføre) (din|deres) (forespørsel|anmodning)`,
			`(forespørsel|anmodning) (er )?(avslått|avvist)`,
			`åpenbart (grunnløs|uberettiget)`,
			`vi er (ikke|ingen) (behandlingsansvarlig|datameglere?)`,
		},
		pending: []string{
			`automatisk svar|autosvar|fraværsmelding|(er )?(ikke på kontoret|utenfor kontoret)`,
			`vi har (mottatt|registrert) (din|deres) (forespørsel|henvendelse|e-?post|melding)`,
			`(din|deres) (forespørsel|henvendelse) (behandles|er registrert)`,
			`takk for (din|deres) (henvendelse|melding|e-?post)`,
		},
		subjPending: []string{`^automatisk svar`, `^autosvar`, `^fravær`, `bekreftelse på (din|deres) (forespørsel|henvendelse)`},
		subjSuccess: []string{`(opplysninger )?(slettet|fjernet)`, `bekreftelse på sletting`},
		bounce:      []string{`kunne ikke leveres`, `levering mislyktes`, `adressen (finnes ikke|ble ikke funnet)`},
		negation:    `ikke|ennå ikke|vil|når`,
		conditional: `hvis|eventuelt|dersom`,
		negative:    `ingen|ikke|intet`,
		quoteHeader: `den .+ skrev|fra:|sendt:`,
	},
	{ // Finnish
		success: []string{
			`(tietosi|henkilötietosi) on (poistettu|poistettu kokonaan)`,
			`olemme poistaneet (kaikki )?(tietosi|henkilötietosi)`,
			`poisto on (suoritettu|tehty|toteutettu)`,
			`pyyntösi (tietojen poistamisesta )?on (käsitelty|toteutettu|suoritettu)`,
		},
		noData: []string{
			`(meillä )?ei (ole|löydy) (sinua koskevia|henkilötietojasi|tietoja sinusta)`,
			`et esiinny (rekisterissämme|järjestelmissämme|tietokannassamme)`,
		},
		form: []string{
			`(lomakkeen|portaalin) (kautta|avulla)`,
			`(emme|ei) (käsittele|vastaanota) (pyyntöjä|pyyntöjen) (sähköpostitse|sähköpostilla)`,
		},
		confirm: []string{
			`(vahvista|todenna) (henkilöllisyytesi|sähköpostiosoitteesi|pyyntösi)`,
			`(vahvistus|varmennus)linkki`,
			`kopio (henkilöllisyystodistuksesta|passista|ajokortista)`,
		},
		reject: []string{
			`emme (valitettavasti )?voi (toteuttaa|käsitellä|hyväksyä) pyyntöäsi`,
			`pyyntö (on )?(hylätty|evätty)`,
			`ilmeisen (perusteeton|kohtuuton)`,
			`emme ole (rekisterinpitäjä|tietovälittäjä)`,
		},
		pending: []string{
			`automaattinen vastaus|automaattivastaus|poissaoloilmoitus|poissa (toimistolta|työpaikalta)`,
			`olemme (vastaanottaneet|saaneet) (pyyntösi|viestisi|yhteydenottosi)`,
			`pyyntösi (on|käsitellään) (rekisteröity|käsittelyssä)`,
			`kiitos (viestistäsi|yhteydenotostasi|pyynnöstäsi)`,
		},
		subjPending: []string{`^automaattinen vastaus`, `^automaattivastaus`, `^poissa`, `pyyntö vastaanotettu`, `vahvistus pyynnön vastaanottamisesta`},
		subjSuccess: []string{`tiedot poistettu`, `poistovahvistus`},
		bounce:      []string{`ei voitu toimittaa`, `toimitus epäonnistui`, `osoitetta ei löydy`},
		negation:    `ei|kun|ei vielä`,
		conditional: `jos|mahdollisesti`,
		negative:    `ei|ei ole`,
		quoteHeader: `lähettäjä:|lähetetty:|.+ kirjoitti`,
	},
	{ // Portuguese
		success: []string{
			`(os seus|seus) dados (foram|foi) (eliminados|apagados|removidos|eliminado)`,
			`(eliminámos|apagámos|removemos|eliminamos) (todos )?(os seus|seus) dados`,
			`(eliminação|remoção|apagamento) .{0,25}(efetuad|concluíd|realizad)`,
			`o seu pedido (de (apagamento|eliminação) )?foi (concluído|tratado|satisfeito|atendido)`,
		},
		noData: []string{
			`não (temos|possuímos|detemos|tratamos) (quaisquer |nenhuns? )?dados .{0,30}(sobre si|a seu respeito|que lhe digam respeito)`,
			`não (consta|consta[mn]?|figura) (nos|na) (nossos?|nossa) (registos|sistemas|base)`,
		},
		form: []string{
			`(através d[eo]|mediante|utilize) (nosso|o nosso|o) (formulário|portal)`,
			`não (tratamos|aceitamos|processamos) pedidos por (e-?mail|correio eletrónico)`,
		},
		confirm: []string{
			`(confirme|verifique|comprove) (a sua|o seu) (identidade|endereço|pedido|e-?mail)`,
			`link de (confirmação|verificação)`,
			`cópia (do seu|de) (cartão de cidadão|documento de identificação|passaporte)`,
		},
		reject: []string{
			`não (podemos|é possível) (dar seguimento|atender|satisfazer) ao seu pedido`,
			`pedido (foi |é )?(recusado|rejeitado|indeferido)`,
			`manifestamente (infundado|excessivo)`,
			`não somos (o )?(responsável pelo tratamento|um corretor de dados)`,
		},
		pending: []string{
			`resposta automática|mensagem automática|fora do escritório|ausente do escritório`,
			`(recebemos|rececionámos|acusamos a receção d)[eo]? ?(o seu|seu) (pedido|mensagem|e-?mail)`,
			`o seu pedido (está|encontra-se) (em (análise|tratamento)|registado)`,
			`obrigad[oa] pel[oa] (sua|seu) (mensagem|contacto|contato|e-?mail)`,
		},
		subjPending: []string{`^resposta automática`, `^ausência`, `pedido recebido`, `confirmação de receção`},
		subjSuccess: []string{`dados (eliminados|apagados|removidos)`, `confirmação de (eliminação|apagamento)`},
		bounce:      []string{`falha na entrega`, `não foi possível entregar`, `endereço (não encontrado|inexistente)`},
		negation:    `não|será|serão|após|assim que`,
		conditional: `se|caso|talvez`,
		negative:    `não|nenhum|nenhuns`,
		quoteHeader: `em .+ escreveu|de:|enviada?:`,
	},
	{ // Slovak
		success: []string{
			`(vaše|Vaše) (osobné )?údaje (boli|sú) (vymazané|odstránené)`,
			`(vymazali|odstránili) sme (všetky )?(vaše )?(osobné )?údaje`,
			`(vymazanie|odstránenie) .{0,25}(bolo|je) (vykonané|dokončené|zrealizované)`,
			`vaša žiadosť (o vymazanie )?(bola|je) (vybavená|vykonaná|zrealizovaná)`,
		},
		noData: []string{
			`(nespracúvame|neuchovávame|nemáme) (žiadne )?(osobné )?údaje .{0,25}(o vás|vás sa týkajúce)`,
			`o vás (nespracúvame|neuchovávame|nemáme) (žiadne )?(osobné )?údaje`,
			`(nenachádzate|nie ste) (sa )?v (našej|našich) (databáze|evidencii|systémoch)`,
		},
		form: []string{
			`(prostredníctvom|cez) (nášho )?(formulára|portálu)`,
			`(nespracúvame|nevybavujeme|neprijímame) žiadosti (e-?mailom|emailom|prostredníctvom e-?mailu)`,
			`žiadosti (nespracúvame|nevybavujeme|neprijímame) (e-?mailom|emailom|prostredníctvom e-?mailu)`,
			`použite .{0,15}(náš|nášho) formulár`,
		},
		confirm: []string{
			`(potvrďte|overte) (svoju )?(totožnosť|e-?mailovú adresu|žiadosť)`,
			`(potvrdzovací|overovací) odkaz`,
			`kópiu (občianskeho preukazu|pasu|dokladu totožnosti)`,
		},
		reject: []string{
			`vašej žiadosti (bohužiaľ )?nemôžeme (vyhovieť|vyhoveť)`,
			`žiadosť (bola |je )?(zamietnutá|odmietnutá)`,
			`zjavne (nepodložen|neopodstatnen|neprimeran)`,
			`nie sme (prevádzkovateľ|sprostredkovateľ údajov)`,
		},
		pending: []string{
			`automatická odpoveď|neprítomnosť|mimo kancelárie`,
			`(prijali|obdržali) sme (vašu )?(žiadosť|správu|e-?mail)`,
			`vaša žiadosť (je|sa) (v štádiu|spracúva|zaregistrovala)`,
			`ďakujeme za (vašu )?(správu|kontakt|žiadosť)`,
		},
		subjPending: []string{`^automatická odpoveď`, `^neprítomnosť`, `potvrdenie (prijatia|doručenia)`, `žiadosť prijatá`},
		subjSuccess: []string{`údaje (vymazané|odstránené)`, `potvrdenie o vymazaní`},
		bounce:      []string{`nedoručen`, `nepodarilo sa doručiť`, `adresa neexistuje`},
		negation:    `nie|bude|budú|po`,
		conditional: `ak|ak by|prípadne`,
		negative:    `nie|žiadne|žiadny`,
		quoteHeader: `dňa .+ napísal|od:|odoslané:`,
	},
	{ // Estonian
		success: []string{
			`teie (isiku)?andmed on (kustutatud|eemaldatud)`,
			`oleme (kustutanud|eemaldanud) (kõik )?teie (isiku)?andmed`,
			`kustutamine on (tehtud|lõpetatud|teostatud)`,
			`teie taotlus (andmete kustutamiseks )?on (täidetud|menetletud|rahuldatud)`,
		},
		noData: []string{
			`(meil )?ei ole teie kohta (ühtegi )?(isiku)?andmeid`,
			`te ei (esine|kajastu) meie (andmebaasis|registris|süsteemides)`,
		},
		form: []string{
			`(vormi|portaali) (kaudu|abil)`,
			`ei (menetle|võta vastu) taotlusi (e-?posti teel|e-?kirja teel)`,
		},
		confirm: []string{
			`(kinnitage|tuvastage) (oma )?(isik|e-?posti aadress|taotlus)`,
			`(kinnitus|kinnitamise)link`,
			`koopia (isikut tõendavast dokumendist|passist|ID-kaardist)`,
		},
		reject: []string{
			`me ei saa (kahjuks )?teie taotlust (rahuldada|menetleda|täita)`,
			`taotlus (on )?(tagasi lükatud|tagasi lükatud|rahuldamata)`,
			`ilmselgelt (põhjendamatu|ülemäärane)`,
			`me ei ole (vastutav töötleja|andmevahendaja)`,
		},
		pending: []string{
			`automaatvastus|automaatne vastus|puhkusel|ei ole kontoris`,
			`(oleme|saime) (teie )?(taotluse|kirja|sõnumi) (kätte saanud|kätte)`,
			`teie taotlus on (menetluses|registreeritud)`,
			`täname (teid )?(kirja|pöördumise|taotluse) eest`,
		},
		subjPending: []string{`^automaatvastus`, `^automaatne vastus`, `^puhkusel`, `taotlus kätte saadud`, `kinnitus taotluse kättesaamise kohta`},
		subjSuccess: []string{`andmed kustutatud`, `kustutamise kinnitus`},
		bounce:      []string{`ei õnnestunud kohale toimetada`, `kohaletoimetamine ebaõnnestus`, `aadressi ei leitud`},
		negation:    `ei|pärast|kustutatakse`,
		conditional: `kui|võimalik`,
		negative:    `ei|puuduvad`,
		quoteHeader: `saatja:|saadetud:|.+ kirjutas`,
	},
}

// uniPhrases is phrases() for the language lists. Go's \w is ASCII-only, so
// "zákonn\w+" silently fails on "zákonnú"; here \w means any letter or digit.
func uniPhrases(list []string) []*regexp.Regexp {
	out := make([]string, len(list))
	for i, p := range list {
		out[i] = strings.ReplaceAll(p, `\w`, `[\p{L}\p{N}_]`)
	}
	return phrases(out...)
}

// wordAlt is an alternation of whole words. Go's \b only knows ASCII letters,
// so \bsará\b or \bżadnych\b never match; a word that starts or ends in a
// non-ASCII letter gets an explicit Unicode edge instead.
func wordAlt(words []string) string { return wordAltEdges(words, false, false) }

// wordAltEdges is wordAlt that can leave out the explicit Unicode edge on the
// left or right. A pair of words joined by a gap needs this: the right edge of
// the first consumes the space the left edge of the second needs, so
// "ако няма" with one space never matched.
func wordAltEdges(words []string, noLeft, noRight bool) string {
	const left, right = `(?:^|[^\p{L}\p{N}_])`, `(?:[^\p{L}\p{N}_]|$)`
	alts := make([]string, 0, len(words))
	for _, w := range words {
		if w == "" {
			continue
		}
		l, r := `\b`, `\b`
		if first, _ := utf8.DecodeRuneInString(w); first > unicode.MaxASCII {
			if l = left; noLeft {
				l = ""
			}
		}
		if last, _ := utf8.DecodeLastRuneInString(w); last > unicode.MaxASCII {
			if r = right; noRight {
				r = ""
			}
		}
		alts = append(alts, l+`(?:`+w+`)`+r)
	}
	return strings.Join(alts, "|")
}

// hedgedPair matches a hedge word followed within ~80 characters by a negative
// word, the two sharing one boundary character (see wordAltEdges).
func hedgedPair(conditional, negative []string) string {
	const non = `[^\p{L}\p{N}_]`
	return `(?i)(?:` + wordAltEdges(conditional, false, true) + `)` + non + `(?:.{0,79}` + non + `)?(?:` + wordAltEdges(negative, true, false) + `)`
}

func init() {
	var negation, conditional, negative, quote []string
	for _, r := range append(slices.Clone(i18nRules), i18nMore...) {
		successPatterns = append(successPatterns, uniPhrases(r.success)...)
		noDataPatterns = append(noDataPatterns, uniPhrases(r.noData)...)
		formRequiredPatterns = append(formRequiredPatterns, uniPhrases(r.form)...)
		confirmationPatterns = append(confirmationPatterns, uniPhrases(r.confirm)...)
		rejectionPatterns = append(rejectionPatterns, uniPhrases(r.reject)...)
		pendingPatterns = append(pendingPatterns, uniPhrases(r.pending)...)
		subjectPendingPatterns = append(subjectPendingPatterns, uniPhrases(r.subjPending)...)
		subjectSuccessPatterns = append(subjectSuccessPatterns, uniPhrases(r.subjSuccess)...)
		bouncePatterns = append(bouncePatterns, uniPhrases(r.bounce)...)
		for dst, v := range map[*[]string]string{&negation: r.negation, &conditional: r.conditional, &negative: r.negative, &quote: r.quoteHeader} {
			if v != "" {
				if dst == &quote {
					*dst = append(*dst, v)
				} else {
					*dst = append(*dst, strings.Split(v, "|")...)
				}
			}
		}
	}
	join := func(parts []string) string { return strings.Join(parts, "|") }

	// a success phrase after one of these words is not a completed removal
	successNegatedBefore = regexp.MustCompile(`(?:` + wordAlt(slices.Concat([]string{"not", "never", "unable", "cannot", "can't", "couldn't", "won't", "will", "once", "pending", "until"}, negation)) +
		`)[^.!?;\n]{0,40}$`)
	// "if/may ... no/none" is a hedge, not a finding
	uncertainNoDataPattern = regexp.MustCompile(uncertainNoDataPattern.String() +
		`|` + hedgedPair(conditional, negative))
	quotedReplyPattern = regexp.MustCompile(`(?im)^\s*(on .+ wrote:|from:|sent:|de :|von:|le .+écrit\s*:|` + join(quote) +
		`|-{2,}\s*(original message|forwarded message))`)
}
