// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// The phrase lists in rules.go and classifier_i18n*.go match wordings. This
// file matches structure instead, for replies none of those phrases cover: it
// detects the reply's language, folds case and diacritics (so "Löschung" and
// "Loschung" are the same word), splits it into sentences and looks for a data
// word near a "done" word with no negation, future or hedge word in the same
// sentence. It only runs when no phrase scored, and its verdicts carry
// lexiconConfidence, which is below the 0.7 a terminal verdict needs, so a
// person always confirms them.
const lexiconConfidence = 0.55

// lexicon is one language's word stems, folded (lower case, no diacritics) and
// space-separated. A stem matches any token that starts with it; a trailing $
// requires the whole token. Stems of ß/ä/ö/ü spellings appear in both the
// folded ("geloscht") and the transliterated ("geloescht") form.
type lexicon struct {
	stop, data, done, neg, soft, hold, cannot, request, legal, retain string
}

// soft is "future or hedge": a sentence with one of these is not a finding.
var lexicons = map[string]lexicon{
	"en": {stop: "the$ and$ your$ you$ we$ have$ has$ been$ this$ that$ with$ for$ are$ our$ from$ please$ will$ not$"},
	"de": {
		stop:    "und$ der$ die$ das$ nicht$ ist$ wir$ sie$ ihre ihr$ ihnen ihrer$ sind$ wurden$ haben$ bitte$ mit$ fur$ von$ zu$ auf$ geehrte sehr$ freundlichen grussen uns$ ihren$ ihrem$ bei$",
		data:    "daten datensatz angaben information konto profil account eintrag adresse e-mail email",
		done:    "geloscht geloesch entfernt anonymisiert vernichtet ausgetragen gesperrt",
		neg:     "nicht$ nichts$ kein nie$ niemals",
		soft:    "werden$ wird$ werde$ sobald nachdem falls wenn$ sofern ob$ eventuell bitte$ konnte$",
		hold:    "gespeichert vorhanden gefunden finden verarbeit hinterlegt datenbank bestand system registrier vorliegen",
		cannot:  "konnen koennen moglich moeglich kann$ leider",
		request: "antrag anfrage ersuchen loschung loeschung loeschen loschen",
		legal:   "gesetzlich rechtlich steuerrechtlich handelsrechtlich",
		retain:  "aufbewahr archivier speicher vorhalt",
	},
	"fr": {
		stop:    "le$ la$ les$ des$ est$ nous$ vous$ votre vos$ une$ pour$ que$ dans$ pas$ ont$ ete$ avons$ cette demande bonjour cordialement",
		data:    "donnee compte profil information coordonnees dossier fiche adresse",
		done:    "supprime efface anonymise cloture desactive",
		neg:     "pas$ aucun jamais non$",
		soft:    "sera$ seront$ lorsque quand$ si$ apres$",
		hold:    "detenons traitons possedons trouve figur base$ fichier systeme enregistr conserv",
		cannot:  "pouvons possible$ impossible mesure",
		request: "demande suppression effacement requete",
		legal:   "legal reglementaire",
		retain:  "conserv archiv retention",
	},
	"es": {
		stop:    "el$ los$ las$ una$ por$ que$ con$ para$ su$ sus$ nos$ hemos$ sido$ esta$ solicitud estimado atentamente gracias usted",
		data:    "datos dato cuenta perfil informacion registros correo",
		done:    "eliminad borrad suprimid anonimizad bloquead",
		neg:     "no$ ningun nunca tampoco",
		soft:    "sera$ seran$ cuando$ tras$ si$ vez$",
		hold:    "tenemos disponemos constan figuran encontrad localizar encontrar base$ sistemas conservamos tratamos",
		cannot:  "podemos posible$ imposible",
		request: "solicitud peticion supresion eliminacion borrado",
		legal:   "legal normativ ley$",
		retain:  "conserv retencion plazo",
	},
	"it": {
		stop:    "il$ lo$ gli$ una$ per$ che$ con$ non$ suo$ sua$ suoi sue$ nostri nostro siamo$ abbiamo$ sono$ stato$ stati$ richiesta gentile cordiali saluti grazie",
		data:    "dati dato account profilo informazioni registrazione indirizzo email",
		done:    "cancellat eliminat rimoss anonimizzat bloccat disattivat",
		neg:     "non$ nessun mai$",
		soft:    "sara$ saranno$ quando$ dopo$ qualora se$ appena$",
		hold:    "deteniamo trattiamo trovat risulta archivi sistemi database present conserviamo",
		cannot:  "possiamo possibile$ impossibile",
		request: "richiesta cancellazione eliminazione istanza",
		legal:   "legge$ legali normativ obblighi",
		retain:  "conserv archiv ritenzione",
	},
	"nl": {
		stop:    "de$ het$ een$ van$ uw$ wij$ wordt$ zijn$ niet$ voor$ met$ op$ dat$ deze$ geachte vriendelijke groet verzoek bedankt is$ onze$ uit$ over$ u$",
		data:    "gegevens persoonsgegevens account profiel informatie record adres",
		done:    "verwijderd gewist geanonimiseerd geblokkeerd opgeheven",
		neg:     "niet$ geen$ nooit",
		soft:    "zal$ zullen$ zodra nadat wanneer indien als$",
		hold:    "bewaar verwerk gevonden vinden bestand systeem administratie database opgeslagen",
		cannot:  "kunnen$ kan$ mogelijk$",
		request: "verzoek verwijdering wissing aanvraag",
		legal:   "wettelijk",
		retain:  "bewaar archiver",
	},
	"pl": {
		stop:    "nie$ jest$ sa$ sie$ dla$ oraz$ panstwa pana$ pani$ wniosek wniosku dziekujemy szanowny zostaly$ zostalo$ zostal$ naszych",
		data:    "dane$ danych danymi konto profil informacje rekord adres",
		done:    "usunie zanonimizow zablokow skasowan wykasowan",
		neg:     "nie$ nigdy brak$ zadn",
		soft:    "zostanie$ zostana$ bedzie$ beda$ jesli jezeli gdyby ewentualnie",
		hold:    "posiadamy przetwarzamy znalezlismy znaleziono figuruj wystepuj bazie bazach rejestr system przechowujemy",
		cannot:  "mozemy mozliw",
		request: "wniosek wniosku zadanie usuniecie zgloszenie",
		legal:   "prawn ustawow obowiazek",
		retain:  "przechowyw archiwiz retencj",
	},
	"sv": {
		stop:    "och$ att$ det$ som$ inte$ vi$ har$ din$ dina$ er$ era$ ert$ begaran tack hej halsningar vara$ fran$ ett$ nagon",
		data:    "uppgifter personuppgifter konto profil information registrering adress",
		done:    "raderat raderad borttag bort$ anonymiser sparrat avslutat",
		neg:     "inte$ inga$ ingen$ inget$ aldrig",
		soft:    "kommer$ nar$ efter$ om$ eventuellt ifall",
		hold:    "lagrar behandlar hittar hittat register system databas finns$ forekommer",
		cannot:  "kan$ mojligt mojlighet",
		request: "begaran ansokan radering borttagning",
		legal:   "lag$ lagstadgad lagkrav rattslig",
		retain:  "bevar lagring gallring spara",
	},
	"da": {
		stop:    "og$ at$ det$ som$ ikke$ vi$ har$ din$ dine$ jeres anmodning tak hej venlig hilsen vores$ blevet$ blev$ fra$",
		data:    "oplysninger personoplysninger data$ konto profil information registrering adresse",
		done:    "slettet fjernet anonymiser spaerret lukket",
		neg:     "ikke$ ingen$ intet$ aldrig",
		soft:    "vil$ nar$ efter$ hvis$ eventuelt saafremt",
		hold:    "opbevarer behandler finde fundet register systemer database findes forekommer",
		cannot:  "kan$ muligt desvaerre",
		request: "anmodning begaering sletning henvendelse",
		legal:   "lov$ lovpligtig lovmaessig retlig",
		retain:  "opbevar arkiver gem",
	},
	"no": {
		stop:    "og$ at$ det$ som$ ikke$ vi$ har$ din$ dine$ deres foresporsel takk hei vennlig hilsen deg$ vare$ blitt$",
		data:    "opplysninger personopplysninger data$ konto profil informasjon registrering adresse",
		done:    "slettet fjernet anonymiser sperret stengt",
		neg:     "ikke$ ingen$ intet$ aldri",
		soft:    "vil$ nar$ etter$ hvis$ eventuelt dersom",
		hold:    "lagrer behandler finne funnet register systemer database finnes forekommer",
		cannot:  "kan$ mulig dessverre",
		request: "foresporsel anmodning sletting henvendelse",
		legal:   "lov$ lovpalagt lovmessig",
		retain:  "oppbevar arkiver lagring",
	},
	"fi": {
		stop:    "ja$ ei$ on$ ole$ etta$ sinun sinua tietosi pyynto pyyntosi kiitos ystavallisin terveisin olemme$ emme$ meilla",
		data:    "tiedo tieto henkilotiet tili profiili rekisteri osoite",
		done:    "poistettu poistimme poistaneet anonymisoitu estetty suljettu",
		neg:     "ei$ emme$ ettei",
		soft:    "kun$ jos$ jalkeen poistetaan kasitellaan",
		hold:    "loydy loytyneet loytaneet sailytamme kasittelemme rekisteri jarjestelm tietokanta",
		cannot:  "voi$ voida mahdollista",
		request: "pyynto pyynnon poistaminen poisto",
		legal:   "lakisaateinen laki$ lakisaateis",
		retain:  "sailytys arkisto",
	},
	"pt": {
		stop:    "o$ os$ as$ uma$ para$ que$ com$ seu$ sua$ seus$ suas$ nao$ foi$ foram$ pedido obrigado cumprimentos",
		data:    "dados dado$ conta$ perfil informacoes registos registo morada email",
		done:    "eliminad apagad removid anonimizad bloquead encerrad",
		neg:     "nao$ nenhum nunca sem$",
		soft:    "sera$ serao$ apos$ quando$ caso$ se$",
		hold:    "temos possuimos encontr constam figuram sistemas base$ conservamos tratamos",
		cannot:  "podemos possivel impossivel",
		request: "pedido solicitacao eliminacao apagamento",
		legal:   "legal legais lei$",
		retain:  "conserv retencao arquiv",
	},
	"sk": {
		stop:    "je$ sa$ nie$ na$ vas$ vase$ vasa$ vasu$ ziadost dakujeme dobry den$ pozdravom boli$ bola$ bolo$ som$ sme$ vsetky$ vasim vasej vasich",
		data:    "udaje udajov osobne ucet profil informacie zaznam adresa",
		done:    "vymazan odstranen zrusen anonymizovan zablokovan",
		neg:     "nie$ ziadn nemam nespracuv nenasl",
		soft:    "bude$ budu$ po$ ak$ ked kedy",
		hold:    "nespracuv neuchov nemame spracuv uchov nasli evidujeme databaz system",
		cannot:  "mozeme mozne nemozeme",
		request: "ziadost ziadosti vymazanie odstranenie",
		legal:   "zakon pravn",
		retain:  "uchov archiv",
	},
	"et": {
		stop:    "ja$ ei$ on$ teie teid$ oleme$ taotlus taotluse tanan lugupidamisega tere$ meie$ kohta$ ole$",
		data:    "andmed andmeid isikuandmed konto profiil kiri aadress",
		done:    "kustutatud kustutasime eemaldatud eemaldasime anonuumitud blokeeritud suletud",
		neg:     "ei$ pole$ mitte ukski",
		soft:    "kustutatakse parast kui$ siis$",
		hold:    "leidnud leia hoiame tootleme andmebaas register systeem leidu esine",
		cannot:  "saa$ voimalik",
		request: "taotlus kustutamine paring",
		legal:   "seadus oigusakt seadusest",
		retain:  "sailit arhiiv",
	},
}

type stems struct{ prefix, exact []string }

func parseStems(s string) stems {
	var st stems
	for _, f := range strings.Fields(s) {
		if w, ok := strings.CutSuffix(f, "$"); ok {
			st.exact = append(st.exact, w)
		} else {
			st.prefix = append(st.prefix, f)
		}
	}
	return st
}

func (s stems) has(tok string) bool {
	for _, w := range s.exact {
		if tok == w {
			return true
		}
	}
	for _, p := range s.prefix {
		if strings.HasPrefix(tok, p) {
			return true
		}
	}
	return false
}

type compiled struct {
	stop, data, done, neg, soft, hold, cannot, request, legal, retain stems
}

var compiledLexicons = func() map[string]compiled {
	out := make(map[string]compiled, len(lexicons))
	for lang, l := range lexicons {
		out[lang] = compiled{parseStems(l.stop), parseStems(l.data), parseStems(l.done), parseStems(l.neg), parseStems(l.soft),
			parseStems(l.hold), parseStems(l.cannot), parseStems(l.request), parseStems(l.legal), parseStems(l.retain)}
	}
	return out
}()

var foldReplacer = strings.NewReplacer("ß", "ss", "ø", "o", "æ", "ae", "œ", "oe", "ł", "l", "đ", "d", "ð", "d", "þ", "th")

// fold lower-cases s and strips diacritics: "Löschung" -> "loschung".
func fold(s string) string {
	s = foldReplacer.Replace(strings.ToLower(s))
	out, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), s)
	if err != nil {
		return s
	}
	return out
}

func tokens(s string) []string {
	return strings.FieldsFunc(fold(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// detectLanguage names the language of a reply from how many of its words are
// that language's function words. English is in the table so that English
// text, which the phrase lists already handle, is never read with another
// language's rules. ok is false when no language clearly wins.
func detectLanguage(toks []string) (lang string, ok bool) {
	best, second := 0, 0
	for l, c := range compiledLexicons {
		n := 0
		for _, t := range toks {
			if c.stop.has(t) {
				n++
			}
		}
		switch {
		case n > best:
			lang, best, second = l, n, best
		case n > second:
			second = n
		}
	}
	return lang, best >= 2 && best >= 2*second && lang != "en"
}

var sentenceBreak = func(r rune) bool { return r == '.' || r == '!' || r == '?' || r == ';' || r == '\n' || r == ':' }

// lexiconVerdict classifies a reply no phrase scored. It returns a type only
// when the sentences point at exactly one of success, no_data_held or rejected.
func lexiconVerdict(subject, content string) (ResponseType, bool) {
	reply := noDataReplyText(content)
	lang, ok := detectLanguage(tokens(subject + " " + reply))
	if !ok {
		return "", false
	}
	c := compiledLexicons[lang]
	found := map[ResponseType]bool{}
	for _, sentence := range strings.FieldsFunc(subject+"\n"+reply, sentenceBreak) {
		if t, ok := sentenceVerdict(c, tokens(sentence)); ok {
			found[t] = true
		}
	}
	if len(found) != 1 {
		return "", false
	}
	for t := range found {
		return t, true
	}
	return "", false
}

func sentenceVerdict(c compiled, toks []string) (ResponseType, bool) {
	var data, done, neg, soft, hold, cannot, request, legal, retain []int
	for i, t := range toks {
		for _, m := range []struct {
			s   stems
			dst *[]int
		}{{c.data, &data}, {c.done, &done}, {c.neg, &neg}, {c.soft, &soft}, {c.hold, &hold},
			{c.cannot, &cannot}, {c.request, &request}, {c.legal, &legal}, {c.retain, &retain}} {
			if m.s.has(t) {
				*m.dst = append(*m.dst, i)
			}
		}
	}
	switch {
	case len(soft) > 0:
		return "", false
	case len(legal) > 0 && len(retain) > 0:
		return ResponseRejected, true
	case len(neg) > 0 && len(cannot) > 0 && len(request) > 0:
		return ResponseRejected, true
	case len(neg) > 0 && len(data) > 0 && len(hold) > 0:
		return ResponseNoData, true
	case len(neg) == 0 && within(data, done, 8):
		return ResponseSuccess, true
	}
	return "", false
}

// within reports whether some index in a is within d of one in b.
func within(a, b []int, d int) bool {
	for _, i := range a {
		for _, j := range b {
			if i-j <= d && j-i <= d {
				return true
			}
		}
	}
	return false
}
