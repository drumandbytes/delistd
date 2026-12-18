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
	"gdpr": "GDPR Data Erasure Request - Article 17 Right to Erasure",

	"gdpr-followup":   "Follow-up: GDPR erasure request - no response within the legal deadline",
	"ukgdpr-followup": "Follow-up: UK GDPR erasure request - no response within the legal deadline",
	"ccpa":            "CCPA Data Deletion Request - Right to Delete Personal Information",

	"cpa":     "Colorado Privacy Act (CPA) Request - Deletion & Opt-Out of Sale of Personal Data",
	"lgpd":    "Solicitação de eliminação de dados pessoais - LGPD art. 18",
	"lfpdppp": "Solicitud de cancelación de datos personales (derechos ARCO) - LFPDPPP",
	"lpdp":    "Solicitud de supresión de datos personales - Ley 25.326 art. 16",
	"ukgdpr":  "UK GDPR Data Erasure Request - Article 17 Right to Erasure",
	"popia":   "Request for deletion of personal information - POPIA section 24 and objection under section 11(3)",

	"gdpr.da": "Anmodning om sletning af personoplysninger - artikel 17 GDPR",
	"gdpr.de": "Antrag auf Löschung personenbezogener Daten - Art. 17 DSGVO",
	"gdpr.es": "Solicitud de supresión de datos personales - artículo 17 RGPD",
	"gdpr.et": "Isikuandmete kustutamise taotlus - GDPR artikkel 17",
	"gdpr.fi": "Pyyntö henkilötietojen poistamisesta - GDPR 17 artikla",
	"gdpr.fr": "Demande d'effacement de données personnelles - article 17 du RGPD",
	"gdpr.it": "Richiesta di cancellazione dei dati personali - articolo 17 GDPR",
	"gdpr.nl": "Verzoek tot wissing van persoonsgegevens - artikel 17 AVG",
	"gdpr.no": "Krav om sletting av personopplysninger - artikkel 17 GDPR",
	"gdpr.pl": "Wniosek o usunięcie danych osobowych - art. 17 RODO",
	"gdpr.pt": "Pedido de apagamento de dados pessoais - artigo 17.º do RGPD",
	"gdpr.sk": "Žiadosť o vymazanie osobných údajov - článok 17 GDPR",
	"gdpr.sv": "Begäran om radering av personuppgifter - artikel 17 GDPR",

	"gdpr-followup.da": "Opfølgning: anmodning om sletning efter GDPR - intet svar inden for den lovpligtige frist",
	"gdpr-followup.de": "Nachfrage: Löschantrag nach DSGVO - keine Antwort innerhalb der gesetzlichen Frist",
	"gdpr-followup.es": "Seguimiento: solicitud de supresión conforme al RGPD - sin respuesta dentro del plazo legal",
	"gdpr-followup.et": "Järelpäring: GDPR-i kohane kustutamistaotlus - seadusjärgse tähtaja jooksul vastust ei saadud",
	"gdpr-followup.fi": "Seuranta: GDPR-poistopyyntö - vastausta ei saatu lakisääteisessä määräajassa",
	"gdpr-followup.fr": "Relance : demande d'effacement au titre du RGPD - aucune réponse dans le délai légal",
	"gdpr-followup.it": "Sollecito: richiesta di cancellazione ai sensi del GDPR - nessuna risposta entro il termine di legge",
	"gdpr-followup.nl": "Herinnering: verzoek tot wissing onder de AVG - geen antwoord binnen de wettelijke termijn",
	"gdpr-followup.no": "Oppfølging: krav om sletting etter GDPR - ingen svar innen den lovfestede fristen",
	"gdpr-followup.pl": "Ponaglenie: wniosek o usunięcie danych na podstawie RODO - brak odpowiedzi w ustawowym terminie",
	"gdpr-followup.pt": "Seguimento: pedido de apagamento ao abrigo do RGPD - sem resposta dentro do prazo legal",
	"gdpr-followup.sk": "Urgencia: žiadosť o vymazanie podľa GDPR - bez odpovede v zákonnej lehote",
	"gdpr-followup.sv": "Uppföljning: begäran om radering enligt GDPR - inget svar inom den lagstadgade tiden",
}

// localizable reports whether name has per-language variants, named
// "<name>.<lang>" (gdpr.de). A broker's Language picks one; without a match the
// English original is used.
func localizable(name string) bool { return name == "gdpr" || name == "gdpr"+history.FollowUpSuffix }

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

const defaultSubject = "Personal Data Removal Request"

// EmailData is everything a template can reference. The Other* fields join a
// profile's alternate identities and are empty when there are none.
type EmailData struct {
	// the person
	FirstName   string
	LastName    string
	FullName    string
	DateOfBirth string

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

// subjectJoin joins the local and the English subject.
const subjectJoin = " / "

// NewEngine parses every embedded template.
func NewEngine() (*Engine, error) {
	entries, err := embeddedTemplates.ReadDir("templates")
	if err != nil {
		return nil, fmt.Errorf("read embedded templates: %w", err)
	}
	e := &Engine{byName: make(map[string]*template.Template, len(entries))}
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), path.Ext(entry.Name()))
		src, err := embeddedTemplates.ReadFile(path.Join("templates", entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read embedded template %s: %w", name, err)
		}
		if e.byName[name], err = template.New(name).Parse(string(src)); err != nil {
			return nil, fmt.Errorf("parse template %s: %w", name, err)
		}
	}
	return e, nil
}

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

// render is renderOne plus, for a translated letter whose kind is switched on
// (options.english_copy), the English letter of the same kind after it. The
// four local-law letters have no English counterpart and never get one.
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
	if history.IsFollowUp(base) {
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
	local.Subject += subjectJoin + en.Subject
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
	if history.IsFollowUp(name) && original.IsZero() {
		return nil, fmt.Errorf("template %s needs the date of the original request", name)
	}

	if minimal {
		profile = minimalProfile(profile)
	}
	data := newEmailData(name, profile, b, at)
	if !original.IsZero() {
		data.OriginalDate = original.Format("January 2, 2006")
		if strings.HasPrefix(name, "ukgdpr") {
			data.OriginalDate = original.Format("2 January 2006")
		}
	}
	if localName != name || strings.Contains(localName, ".") {
		// English month names and country names would be wrong in a localized letter
		data.Date = at.Format("2006-01-02")
		if !original.IsZero() {
			data.OriginalDate = original.Format("2006-01-02")
		}
		_, lang, _ := strings.Cut(localName, ".")
		data.Country = country.DisplayIn(profile.Country, lang)
	}
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return nil, fmt.Errorf("failed to render template: %w", err)
	}

	subject, ok := subjects[localName]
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

func newEmailData(name string, p config.Profile, b broker.Broker, now time.Time) EmailData {
	date := now.Format("January 2, 2006")
	if strings.HasPrefix(name, "ukgdpr") {
		date = now.Format("2 January 2006")
	}
	return EmailData{
		FirstName:      p.FirstName,
		LastName:       p.LastName,
		FullName:       p.FullName(),
		DateOfBirth:    p.DateOfBirth,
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
