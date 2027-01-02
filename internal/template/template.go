// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package template renders the removal-request emails.
package template

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/history"
)

//go:embed templates/*.tmpl
var embeddedTemplates embed.FS

// CustomName is the template name backed by Options.CustomTemplate.
const CustomName = "custom"

// subjects maps a built-in template to its subject line; anything else gets defaultSubject.
var subjects = map[string]string{
	"gdpr":        "GDPR Data Erasure Request - Article 17 Right to Erasure",
	"ai-provider": "GDPR Access, Erasure and Objection Request - Personal Data in AI Services",

	"gdpr-followup":      "Follow-up: GDPR erasure request - no response within the legal deadline",
	"ukgdpr-followup":    "Follow-up: UK GDPR erasure request - no response within the legal deadline",
	"privacyau-followup": "Privacy complaint: no response to my requests under the Privacy Act 1988 (Cth)",
	"kvkk-followup":      "Hatırlatma: KVKK kapsamında silme başvurusu - yasal süre içinde cevap alınamadı",
	"ccpa":               "CCPA Data Deletion Request - Right to Delete Personal Information",

	"cpa": "Colorado Privacy Act (CPA) Request - Deletion & Opt-Out of Sale of Personal Data",
}

// langSubjects holds the gdpr.<lang> and gdpr-followup.<lang> subject lines.
var langSubjects = map[string]struct{ Req, Followup string }{
	"bg": {"Искане за изтриване на лични данни - член 17 от GDPR", "Напомняне: искане за изтриване по GDPR - без отговор в законоустановения срок"},
	"cs": {"Žádost o výmaz osobních údajů - čl. 17 GDPR", "Urgence: žádost o výmaz podle GDPR - bez odpovědi ve lhůtě stanovené zákonem"},
	"da": {"Anmodning om sletning af personoplysninger - artikel 17 i GDPR (retten til sletning)", "Opfølgning: anmodning om sletning efter GDPR - intet svar inden for den lovbestemte frist"},
	"de": {"Antrag auf Löschung personenbezogener Daten - Art. 17 DSGVO", "Erinnerung: Antrag auf Löschung nach Art. 17 DSGVO - keine Antwort innerhalb der gesetzlichen Frist"},
	"el": {"Αίτημα διαγραφής δεδομένων προσωπικού χαρακτήρα - άρθρο 17 ΓΚΠΔ", "Υπενθύμιση: αίτημα διαγραφής βάσει ΓΚΠΔ - καμία απάντηση εντός της νόμιμης προθεσμίας"},
	"es": {"Solicitud de supresión de datos personales - artículo 17 del RGPD", "Reiteración: solicitud de supresión conforme al RGPD - sin respuesta en el plazo legal"},
	"et": {"Isikuandmete kustutamise taotlus - GDPR artikkel 17", "Järelpäring: GDPR-i kohane kustutamistaotlus - seadusjärgse tähtaja jooksul vastust ei saadud"},
	"fi": {"Henkilötietojen poistopyyntö - GDPR:n 17 artikla (oikeus tietojen poistamiseen)", "Muistutus: GDPR:n mukainen poistopyyntö - vastausta ei ole saatu säädetyssä määräajassa"},
	"fr": {"Demande d'effacement de données à caractère personnel - article 17 du RGPD", "Relance : demande d'effacement au titre du RGPD - aucune réponse dans le délai légal"},
	"hr": {"Zahtjev za brisanje osobnih podataka - članak 17. GDPR-a", "Podsjetnik: zahtjev za brisanje prema GDPR-u - bez odgovora u zakonskom roku"},
	"hu": {"Személyes adatok törlése iránti kérelem - GDPR 17. cikk", "Emlékeztető: GDPR szerinti törlési kérelem - a törvényi határidőn belül nem érkezett válasz"},
	"is": {"Beiðni um eyðingu persónuupplýsinga - 17. gr. almennu persónuverndarreglugerðarinnar (GDPR)", "Ítrekun: beiðni um eyðingu skv. almennu persónuverndarreglugerðinni (GDPR) - ekkert svar innan lögbundins frests"},
	"it": {"Richiesta di cancellazione dei dati personali - articolo 17 del GDPR", "Sollecito: richiesta di cancellazione ai sensi del GDPR - nessuna risposta entro il termine di legge"},
	"lt": {"Prašymas ištrinti asmens duomenis - GDPR 17 straipsnis", "Priminimas: GDPR prašymas ištrinti duomenis - per teisės aktuose nustatytą terminą atsakymo negauta"},
	"lv": {"Pieprasījums dzēst personas datus - GDPR 17. pants", "Atgādinājums: dzēšanas pieprasījums saskaņā ar GDPR - atbilde likumā noteiktajā termiņā nav saņemta"},
	"nl": {"Verzoek tot wissing van persoonsgegevens - artikel 17 AVG", "Herinnering: verzoek tot wissing op grond van de AVG - geen antwoord binnen de wettelijke termijn"},
	"no": {"Krav om sletting av personopplysninger - artikkel 17 GDPR", "Oppfølging: krav om sletting etter GDPR - ingen svar innen den lovfestede fristen"},
	"pl": {"Żądanie usunięcia danych osobowych - art. 17 RODO", "Ponaglenie: żądanie usunięcia danych na podstawie RODO - brak odpowiedzi w terminie przewidzianym prawem"},
	"pt": {"Pedido de apagamento de dados pessoais - artigo 17.º do RGPD", "Insistência: pedido de apagamento ao abrigo do RGPD - sem resposta no prazo legal"},
	"ro": {"Cerere de ștergere a datelor cu caracter personal - articolul 17 din GDPR", "Reamintire: cerere de ștergere în temeiul GDPR - niciun răspuns în termenul legal"},
	"sk": {"Žiadosť o vymazanie osobných údajov - článok 17 GDPR", "Urgencia: žiadosť o vymazanie podľa GDPR - bez odpovede v zákonnej lehote"},
	"sl": {"Zahteva za izbris osebnih podatkov - člen 17 GDPR", "Opomin: zahteva za izbris po GDPR - brez odgovora v zakonskem roku"},
	"sv": {"Begäran om radering av personuppgifter - artikel 17 i GDPR", "Påminnelse: begäran om radering enligt GDPR - inget svar inom den lagstadgade fristen"},
}

func init() {
	for l, s := range langSubjects {
		subjects["gdpr."+l] = s.Req
		subjects["gdpr"+history.FollowUpSuffix+"."+l] = s.Followup
	}
}

// localizable reports whether name has per-language variants, named
// "<name>.<lang>" (gdpr.de). A broker's Language picks one; without a match the
// English original is used.
func localizable(name string) bool {
	return name == "gdpr" || name == "gdpr"+history.FollowUpSuffix || name == "gdpr"+idRefusalSuffix
}

// idRefusalSuffix marks the letter that declines to send an identity document:
// "gdpr-idrefusal", "gdpr-idrefusal.de".
const idRefusalSuffix = "-idrefusal"

// IDRefusalName is the refusal letter for an original request's template
// ("gdpr.de" and "ai-provider" give "gdpr-idrefusal"); "" when its law has none.
func IDRefusalName(original string) string {
	base, _, _ := strings.Cut(original, ".")
	if base == AIProviderName {
		base = "gdpr"
	}
	name := base + idRefusalSuffix
	if _, err := fs.Stat(embeddedTemplates, "templates/"+name+".tmpl"); err != nil {
		return ""
	}
	return name
}

// RenderIDRefusal fills a refusal letter (IDRefusalName) that refers to the
// request sent at original. options.english_copy counts it as a follow-up.
func (e *Engine) RenderIDRefusal(name string, profile config.Profile, b broker.Broker, original time.Time) (*Email, error) {
	return e.render(name, profile, b, time.Now(), original, e.Minimal())
}

func refersBack(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	return history.IsFollowUp(name) || strings.HasSuffix(base, idRefusalSuffix)
}

// FollowUpName is the follow-up letter for an original request's template
// ("gdpr", "gdpr.de" and "ukgdpr" give "gdpr-followup", "gdpr-followup",
// "ukgdpr-followup"); "" when that template has none.
func FollowUpName(original string) string {
	base, _, _ := strings.Cut(original, ".")
	name := base + history.FollowUpSuffix
	if _, err := fs.Stat(embeddedTemplates, "templates/"+name+".tmpl"); err != nil {
		return ""
	}
	return name
}

// AIProviderName is the English letter sent to brokers of category ai-provider.
const AIProviderName = "ai-provider"

// IsAIProvider reports whether b is an AI provider, which gets AIProviderName.
func IsAIProvider(b broker.Broker) bool { return strings.EqualFold(b.Category, "ai-provider") }

const defaultSubject = "Personal Data Removal Request"

// EmailData is everything a template can reference. The Other* fields join a
// profile's alternate identities and are empty when there are none.
type EmailData struct {
	// the person
	FirstName   string
	LastName    string
	FullName    string
	DateOfBirth string
	NationalID  string // set only for the KVKK letters
	Nationality string // set only for the KVKK letters

	// contact details
	Email          string
	OtherEmails    string // comma-separated
	Phone          string
	OtherPhones    string // comma-separated
	OtherNames     string // comma-separated name variants
	Address        string
	City           string
	State          string
	ZipCode        string
	Country        string
	OtherAddresses string // semicolon-separated previous addresses

	// the broker
	BrokerName    string
	BrokerEmail   string
	BrokerWebsite string
	BrokerOptOut  string

	// when and what
	Date string
	// OriginalDate is when the request a follow-up letter refers to was sent,
	// formatted like Date; empty in every other letter.
	OriginalDate string
	Year         int
	Month        string
	Template     string
}

// Email is a rendered message.
type Email struct {
	Subject  string
	Body     string
	Template string // the template used: name, or name.lang for a localized variant
}

// ResolveName is the template Render uses for b: name.lang (gdpr.de) when name
// is localizable and b's language has a variant, else name. Record this, not
// name, in history, so a later reconstruction shows the language that was sent.
func ResolveName(name string, b broker.Broker) string {
	lang := strings.ToLower(strings.TrimSpace(b.Language))
	if localizable(name) && lang != "" {
		if _, err := fs.Stat(embeddedTemplates, "templates/"+name+"."+lang+".tmpl"); err == nil {
			return name + "." + lang
		}
	}
	return name
}

// Engine renders the built-in templates plus an optional custom one.
type Engine struct {
	mu            sync.RWMutex
	byName        map[string]*template.Template
	customSubject *template.Template // nil = use the default subject
	minimal       bool               // letters carry only name, email and country
	copyRemoval   bool               // translated removal letters carry the English text too
	copyFollowUp  bool               // same for translated follow-up letters
}

// EnglishSeparator divides the local text of a translated letter from the
// English copy after it.
const EnglishSeparator = "----------------------------------------------------------------\nEnglish version\n----------------------------------------------------------------"

// detailsBlock is the identity block the local-law letters share. A letter
// calls it with its own labels, separator included, in this order: name, also
// known as, email, other emails, phone, other phones, address, city, state,
// postal code, country, previous addresses, date of birth.
const detailsBlock = `{{define "details"}}- {{index .L 0}}{{.D.FullName}}
{{- if .D.OtherNames}}
- {{index .L 1}}{{.D.OtherNames}}
{{- end}}
- {{index .L 2}}{{.D.Email}}
{{- if .D.OtherEmails}}
- {{index .L 3}}{{.D.OtherEmails}}
{{- end}}
{{- if .D.Phone}}
- {{index .L 4}}{{.D.Phone}}
{{- end}}
{{- if .D.OtherPhones}}
- {{index .L 5}}{{.D.OtherPhones}}
{{- end}}
{{- if .D.Address}}
- {{index .L 6}}{{.D.Address}}
{{- end}}
{{- if .D.City}}
- {{index .L 7}}{{.D.City}}
{{- end}}
{{- if .D.State}}
- {{index .L 8}}{{.D.State}}
{{- end}}
{{- if .D.ZipCode}}
- {{index .L 9}}{{.D.ZipCode}}
{{- end}}
{{- if .D.Country}}
- {{index .L 10}}{{.D.Country}}
{{- end}}
{{- if .D.OtherAddresses}}
- {{index .L 11}}{{.D.OtherAddresses}}
{{- end}}
{{- if .D.DateOfBirth}}
- {{index .L 12}}{{.D.DateOfBirth}}
{{- end}}{{end}}`

var detailsFuncs = template.FuncMap{"details": func(d EmailData, labels ...string) any {
	return struct {
		D EmailData
		L []string
	}{d, labels}
}}

// NewEngine parses every embedded template.
func NewEngine() (*Engine, error) {
	byName, err := builtins()
	if err != nil {
		return nil, err
	}
	return &Engine{byName: maps.Clone(byName)}, nil // SetCustom changes the map
}

var builtins = sync.OnceValues(func() (map[string]*template.Template, error) {
	entries, err := embeddedTemplates.ReadDir("templates")
	if err != nil {
		return nil, fmt.Errorf("read embedded templates: %w", err)
	}
	byName := make(map[string]*template.Template, len(entries))
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), path.Ext(entry.Name()))
		src, err := embeddedTemplates.ReadFile(path.Join("templates", entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read embedded template %s: %w", name, err)
		}
		t, err := template.New(name).Funcs(detailsFuncs).Parse(string(src))
		if err == nil {
			_, err = t.Parse(detailsBlock)
		}
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", name, err)
		}
		byName[name] = t
	}
	return byName, nil
})

// ParseCustom splits an optional leading "Subject: ..." line off body and
// parses both as templates. subject is nil when there is no subject line.
func ParseCustom(body string) (tmpl, subject *template.Template, err error) {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	if strings.Contains(body, "\r") {
		// a lone CR would end up in the subject header or SMTP body and fail every send
		return nil, nil, fmt.Errorf("template contains a stray carriage return (\\r)")
	}
	if first, rest, _ := strings.Cut(body, "\n"); strings.HasPrefix(strings.ToLower(first), "subject:") {
		if s := strings.TrimSpace(first[len("subject:"):]); s != "" {
			if subject, err = template.New(CustomName + "-subject").Option("missingkey=error").Parse(s); err != nil {
				return nil, nil, fmt.Errorf("invalid subject: %w", err)
			}
		}
		body = strings.TrimLeft(rest, "\n")
	}
	if strings.TrimSpace(body) == "" {
		return nil, nil, fmt.Errorf("template body is empty")
	}
	if tmpl, err = template.New(CustomName).Option("missingkey=error").Parse(body); err != nil {
		return nil, nil, fmt.Errorf("invalid template: %w", err)
	}
	return tmpl, subject, nil
}

// CheckCustom reports whether body parses and renders, so a bad field name
// fails here and not at send time.
func CheckCustom(body string) error {
	tmpl, subject, err := ParseCustom(body)
	if err != nil {
		return err
	}
	if subject != nil {
		if err := subject.Execute(io.Discard, EmailData{}); err != nil {
			return err
		}
	}
	return tmpl.Execute(io.Discard, EmailData{})
}

// SetCustom installs the custom template, or removes it when body is blank.
func (e *Engine) SetCustom(body string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if strings.TrimSpace(body) == "" {
		delete(e.byName, CustomName)
		e.customSubject = nil
		return nil
	}
	tmpl, subject, err := ParseCustom(body)
	if err != nil {
		return err
	}
	e.byName[CustomName], e.customSubject = tmpl, subject
	return nil
}

// SetMinimal makes later renders leave out every profile detail except name,
// email and country (options.minimal_details).
func (e *Engine) SetMinimal(on bool) {
	e.mu.Lock()
	e.minimal = on
	e.mu.Unlock()
}

// SetEnglishCopy chooses which translated letters (gdpr.<lang>,
// gdpr-followup.<lang>) get the English letter appended (options.english_copy).
func (e *Engine) SetEnglishCopy(removal, followUp bool) {
	e.mu.Lock()
	e.copyRemoval, e.copyFollowUp = removal, followUp
	e.mu.Unlock()
}

// UseConfig registers the config's custom template, if it has one.
func (e *Engine) UseConfig(cfg *config.Config) error {
	if cfg == nil {
		return nil
	}
	e.SetMinimal(cfg.Options.MinimalDetails)
	e.SetEnglishCopy(cfg.Options.EnglishCopyFor(config.CopyRemoval), cfg.Options.EnglishCopyFor(config.CopyFollowUp))
	return e.SetCustom(cfg.Options.CustomTemplate)
}

// Render fills the named template with the profile and broker.
func (e *Engine) Render(name string, profile config.Profile, b broker.Broker) (*Email, error) {
	return e.render(name, profile, b, time.Now(), time.Time{}, e.Minimal())
}

// RenderAt is Render with the letter dated at, for rebuilding one that was
// sent earlier. minimal says whether it went out with minimal_details (the
// stored Record.Minimal), regardless of the current option. A name with a "."
// (gdpr.de, as history records it) is already the localized variant and gets
// the localized date and country.
func (e *Engine) RenderAt(name string, profile config.Profile, b broker.Broker, at time.Time, minimal bool) (*Email, error) {
	return e.render(name, profile, b, at, time.Time{}, minimal)
}

// Minimal reports the current minimal_details setting.
func (e *Engine) Minimal() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.minimal
}

// RenderFollowUp fills a follow-up template (FollowUpName) that refers to the
// request sent at original.
func (e *Engine) RenderFollowUp(name string, profile config.Profile, b broker.Broker, original time.Time) (*Email, error) {
	return e.render(name, profile, b, time.Now(), original, e.Minimal())
}

// RenderFollowUpAt is RenderFollowUp dated at, like RenderAt.
func (e *Engine) RenderFollowUpAt(name string, profile config.Profile, b broker.Broker, original, at time.Time, minimal bool) (*Email, error) {
	return e.render(name, profile, b, at, original, minimal)
}

// render adds the English letter after a translated one when
// options.english_copy lists its kind. Local-law letters have no English
// counterpart and are skipped.
func (e *Engine) render(name string, profile config.Profile, b broker.Broker, at, original time.Time, minimal bool) (*Email, error) {
	local, err := e.renderOne(name, profile, b, at, original, minimal)
	if err != nil {
		return nil, err
	}
	base, _, translated := strings.Cut(local.Template, ".")
	if !translated || !localizable(base) {
		return local, nil
	}
	e.mu.RLock()
	want := e.copyRemoval
	if refersBack(base) {
		want = e.copyFollowUp
	}
	e.mu.RUnlock()
	if !want {
		return local, nil
	}
	b.Language = "" // the English original
	en, err := e.renderOne(base, profile, b, at, original, minimal)
	if err != nil {
		return nil, err
	}
	local.Subject += " / " + en.Subject
	local.Body = strings.TrimRight(local.Body, "\n") + "\n\n" + EnglishSeparator + "\n\n" + en.Body
	return local, nil
}

func (e *Engine) renderOne(name string, profile config.Profile, b broker.Broker, at, original time.Time, minimal bool) (*Email, error) {
	e.mu.RLock()
	tmpl, ok := e.byName[name]
	custom := e.customSubject
	localName := ResolveName(name, b)
	if lt, found := e.byName[localName]; found && localName != name {
		tmpl = lt
	}
	e.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown template: %s", name)
	}
	if refersBack(name) && original.IsZero() {
		return nil, fmt.Errorf("template %s needs the date of the original request", name)
	}

	if minimal {
		profile = minimalProfile(profile)
	}
	data := newEmailData(name, profile, b, at)
	if !original.IsZero() {
		data.OriginalDate = original.Format("January 2, 2006")
		if dayFirst(name) {
			data.OriginalDate = original.Format("2 January 2006")
		}
	}
	_, lang, _ := strings.Cut(localName, ".")
	law, isLaw := config.LookupLaw(strings.TrimSuffix(localName, history.FollowUpSuffix))
	if isLaw {
		lang = law.Lang
	}
	if lang != "" {
		// English month names and country names would be wrong in a localized letter
		data.Date = at.Format("2006-01-02")
		if !original.IsZero() {
			data.OriginalDate = original.Format("2006-01-02")
		}
		data.Country = country.DisplayIn(profile.Country, lang)
	}
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return nil, fmt.Errorf("failed to render template: %w", err)
	}

	subject, ok := subjects[localName]
	if isLaw && !history.IsFollowUp(localName) {
		subject, ok = law.Subject, true
	}
	switch {
	case name == CustomName && custom != nil:
		var s bytes.Buffer
		if err := custom.Execute(&s, data); err != nil {
			return nil, fmt.Errorf("failed to render subject: %w", err)
		}
		subject = s.String()
	case !ok:
		subject = defaultSubject
	}
	return &Email{Subject: subject, Body: body.String(), Template: localName}, nil
}

// minimalProfile keeps only what identifies the person to the broker: name,
// email and country.
func minimalProfile(p config.Profile) config.Profile {
	return config.Profile{FirstName: p.FirstName, MiddleName: p.MiddleName, LastName: p.LastName, Email: p.Email, Country: p.Country}
}

// dayFirst reports whether a letter writes dates as "2 January 2006".
func dayFirst(name string) bool {
	return strings.HasPrefix(name, "ukgdpr") || strings.HasPrefix(name, "privacyau")
}

func newEmailData(name string, p config.Profile, b broker.Broker, now time.Time) EmailData {
	date := now.Format("January 2, 2006")
	if dayFirst(name) {
		date = now.Format("2 January 2006")
	}
	return EmailData{
		FirstName:      p.FirstName,
		LastName:       p.LastName,
		FullName:       p.FullName(),
		DateOfBirth:    p.DateOfBirth,
		NationalID:     p.NationalID,
		Nationality:    p.Nationality,
		Email:          p.Email,
		OtherEmails:    strings.Join(p.AdditionalEmails, ", "),
		Phone:          p.Phone,
		OtherPhones:    strings.Join(p.AdditionalPhones, ", "),
		OtherNames:     strings.Join(p.NameVariants, ", "),
		Address:        p.Address,
		City:           p.City,
		State:          p.State,
		ZipCode:        p.ZipCode,
		Country:        country.Display(p.Country),
		OtherAddresses: strings.Join(p.PreviousAddresses, "; "),
		BrokerName:     b.Name,
		BrokerEmail:    b.Email,
		BrokerWebsite:  b.Website,
		BrokerOptOut:   b.OptOutURL,
		Date:           date,
		Year:           now.Year(),
		Month:          now.Format("January"),
		Template:       name,
	}
}
