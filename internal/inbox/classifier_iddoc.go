// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import "regexp"

// A broker that won't act without an identity document says so in one
// sentence: a word for the document, and a word that asks for it. Like the
// advertising-ID check it's a flag, not a response type: "verify your identity"
// alone is often only a link to click. Languages are those of the GDPR letter.
//
// Go's \b knows ASCII letters only, so stems are matched without it.
var (
	idDocPattern = newPattern(`(?i)(?:` +
		`identity (?:document|card)|identification (?:document|card)|national id|passport|driv(?:er['’]?s?|ing) licen[sc]e|` +
		`(?:government|state|officially)[- ]issued (?:photo )?id|photo(?:graphic)? id|proof of (?:identity|id\b)|(?:copy|scan|photo|picture) of (?:your |an? |a valid |the )?(?:valid )?id\b|(?:your|valid) id (?:document|card|copy)|` +
		`ausweis(?:kopie|dokument|es\b|e\b|\b)|reisepass|führerschein|identitätsnachweis|` +
		`pièce d['’]identité|carte (?:nationale )?d['’]identité|passeport|justificatif d['’]identité|permis de conduire|` +
		`documento (?:nacional )?de identi|\bdni\b|pasaporte|cartão de cidadão|passaporte|` +
		`documento d['’]identità|documento di (?:identità|riconoscimento)|carta d['’]identità|passaporto|` +
		`identiteits(?:bewijs|document|kaart)|legitimatiebewijs|paspoort|rijbewijs|` +
		`id-handling|legitimation|körkort|kopia av (?:ditt |din )?pass\b|id-dokument|kopi af (?:dit )?pas\b|kørekort|legitimasjon|identitetsdokument|kopi av (?:ditt )?pass\b|førerkort|` +
		`henkilöllisyystodistu|henkilöllisyysasiakirj|henkilökort|passi(?:n|si|sta) kopio|kopio passi|ajokort|` +
		`isikut tõendav|id-kaar|koopia passist|juhilo[ab]|` +
		`personu apliecinoš|pases kopij|personas apliecīb|` +
		`asmens (?:tapatybės )?(?:dokument|kortel)|tapatybės (?:dokument|kortel)|paso kopij|` +
		`dowod(?:u|em) (?:osobist|tożsamoś)|dowód (?:osobist|tożsamoś)|dokument\p{L}* tożsamoś|paszport|` +
		`doklad\p{L}* totožnosti|občansk\p{L}+ průkaz|cestovní(?:ho)? pas|občiansk\p{L}+ preukaz|kópi\p{L}+ pasu|kopi\p{L}+ pasu|` +
		`osebn\p{L}+ (?:dokument|izkaznic)|potn\p{L}+ list|osobn\p{L}+ (?:iskaznic|isprav)|putovnic|` +
		`személyazonosító (?:okmány|igazolvány)|személyi igazolvány|útlevél|` +
		`act(?:ului|ul|e)? de identitate|c[aă]r[tț]\p{L}+ de identitate|pașaport|` +
		`документ\p{L}* за самоличност|лична(?:та)? карта|паспорт|` +
		`(?:έγγραφ|εγγράφ)\p{L}+ ταυτότητας|(?:δελτί|δελτ)\p{L}+ ταυτότητας|ταυτότητάς σας ή διαβατηρ|διαβατ[ηή]ρ|` +
		`skilrík|vegabréf|ökuskírtein)`)

	idAskPattern = newPattern(`(?i)(?:` +
		`copy|scan|provide|send|attach|upload|submit|requir|need|must|please|forward|receive|let us have|without|` +
		`kopie|senden|schicken|übermitt|übersend|benötig|brauchen|vorleg|beifüg|hochlad|bitte|erforder|` +
		`copie|envoy|fourni|transmett|joindre|joign|adress|nécessaire|veuillez|merci de|besoin|` +
		`copia|cópia|env[ií]|adjunt|facilit|remit|necesit|necessit|anex|fornec|solicit|aporte|` +
		`inviar|inviare|allegar|fornir|trasmett|necessari|richied|bisogno|` +
		`stuur|sturen|nodig|vereist|toesturen|bijvoeg|verzoeken|` +
		`kopia|kopi|skicka|bifoga|behöver|krävs|vedhæft|send|behøver|brug for|kræv|legg ved|trenger|krev|` +
		`kopio|lähet|toimit|tarvits|liitt|vaadi|koopia|saatke|saata|esita|vaja|lisage|` +
		`kopij|nosūt|iesnie|nepiecieš|pievien|lūdz|atsiųs|pateik|reikia|reikaling|pridė|prašome|` +
		`kopi\p{L}|przesła|prześl|załącz|wymaga|potrzeb|przedstaw|prosimy|` +
		`zašl|zaslat|přilož|potřebuj|předlož|vyžaduj|prosíme|pošl|prilož|potrebuj|predlož|` +
		`pošlj|prilož|potrebuj|predlož|kopij|dostav|potreb|molimo|prosimo|` +
		`másolat|küld|csatol|szükség|kérjük|mutass|` +
		`trimite|atașa|furniz|necesar|solicităm|avem nevoie|` +
		`копи|изпрат|прилож|предостав|необходим|нужд|моля|` +
		`αντίγραφ|στείλ|αποστείλ|επισυνάψ|προσκομ|χρειαζόμαστε|απαιτ|παρακαλ|` +
		`afrit|send|þurfum|nauðsynleg|framvís|láta fylgja|vinsamleg)`)

	// idDeclinePattern is a broker saying it does not want the document.
	idDeclinePattern = newPattern(`(?i)(?:` +
		`(?:do not|don['’]t|never|need not|no need to|refrain from|not necessary to|not (?:required|obliged) to) (?:\w+ ){0,3}(?:send|sending|provid\w+|attach\w*|includ\w+|upload\w*|submit\w*|need|requir\w+|ask)|` +
		`\bno (?:(?:copy|proof) of )?(?:id|identity|identification|passport)(?: documents?| card)? (?:is|are|will be) (?:required|needed|necessary)|(?:is|are) not (?:required|needed|necessary)|` +
		`kein(?:e|en|erlei)? (?:\p{L}+ ){0,2}(?:kopie|ausweis|personalausweis|reisepass|führerschein|identitätsnachweis)|nicht (?:erforderlich|nötig|notwendig|benötigt)|` +
		`n['’]envoyez pas|n['’]avez pas (?:besoin|à )|ne (?:nous )?(?:envoyez|transmettez|joignez|demandons) pas|pas (?:nécessaire|besoin)|` +
		`no (?:es necesari|necesit|env[ií]|adjunt|requer)|não (?:é necessári|precis|envi|necessit)|non (?:è necessari|inviar|inviate|invii|occorr|serve)|` +
		`geen (?:kopie|identiteits|paspoort|legitimatie)|niet (?:nodig|vereist)|` +
		`(?:skicka|send) (?:inte|ikke|ekki)|(?:behövs|behöver|krävs|kræves|kreves) (?:inte|ikke)|ikke (?:nødvendig|sende)|ekki (?:nauðsynleg|senda)|` +
		`älkää|ei (?:tarvits|vaadi|ole tarpeen)|(?:ärge|ei ole vaja|pole vaja)|` +
		`nesūtiet|nav (?:nepieciešam|vajadzīg)|nesiųskite|nereikia|nebūtina|` +
		`(?:nie|proszę nie) (?:przesył|wysył|załącz|wymaga|jest (?:wymagan|potrzebn|konieczn))|` +
		`neposíl|nezasíl|není (?:potřeb|nutn|třeba)|neposiel|nie je (?:potrebn|nutn)|ne pošilj|ni (?:potrebn|treba)|ne šalj|nije potrebn|nemojte slati|` +
		`ne küld|nem (?:szükség|kell|kér)|nu (?:trimite|este necesar|este nevoie|solicităm)|` +
		`не (?:изпращ|прилаг|е необходим|е нужн|изисквам)|(?:μην|δεν) (?:στ[εέ]|αποστ|απαιτ|χρει|είναι απαρ))`)

	// "if you do not provide a copy of your passport" is a demand.
	idConditionPattern = regexp.MustCompile(`(?i)\b(?:if|unless|until|when|where|should) you (?:do not|don['’]t)\b`)

	paragraphBreak = regexp.MustCompile(`\r?\n[ \t]*\r?\n`)
	lineBreak      = regexp.MustCompile(`\s*\r?\n\s*`)
	sentenceEnd    = regexp.MustCompile(`[.!?;]\s+`)
)

// asksForIDDoc reports whether the broker's own text (see noDataReplyText)
// asks for an identity document.
func asksForIDDoc(reply string) bool {
	if !idDocPattern.match(newText(lineBreak.ReplaceAllString(reply, " "))) {
		return false
	}
	for _, par := range paragraphBreak.Split(reply, -1) {
		for _, s := range sentenceEnd.Split(lineBreak.ReplaceAllString(par, " "), -1) { // mail wraps lines mid-sentence
			t := newText(s)
			if idDocPattern.match(t) && idAskPattern.match(t) && !idDeclinePattern.match(newText(idConditionPattern.ReplaceAllString(s, "if you"))) {
				return true
			}
		}
	}
	return false
}
