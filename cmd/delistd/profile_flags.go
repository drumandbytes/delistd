// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/email"
)

// profileFlags are the non-interactive way to add or edit a profile: every
// field the questions and the web form cover. set names the flags given.
type profileFlags struct {
	id, first, middle, last, email, address, city, state, zip, country, phone string
	dob, names, emails, addresses, phones, nationalID, nationality            string

	mailProvider, mailAddress, mailUsername, smtpHost, imapHost string
	smtpPort, imapPort                                          int
	mailPasswordStdin, mailRemove                               bool

	set map[string]bool
}

var profileFieldFlags = []string{"first-name", "middle-name", "last-name", "email", "address", "city", "state", "zip", "country", "phone",
	"date-of-birth", "other-names", "other-emails", "previous-addresses", "other-phones", "national-id", "nationality"}

var profileMailFlags = []string{"mail-provider", "mail-address", "mail-username", "smtp-host", "smtp-port", "imap-host", "imap-port", "mail-password-stdin", "mail-remove"}

// register adds the flags to cmd; withID is for `profile add`.
func (f *profileFlags) register(cmd *cobra.Command, withID bool) {
	fl := cmd.Flags()
	if withID {
		fl.StringVar(&f.id, "id", "", "short unique profile id, e.g. spouse")
	}
	fl.StringVar(&f.first, "first-name", "", "first name")
	fl.StringVar(&f.middle, "middle-name", "", "middle name")
	fl.StringVar(&f.last, "last-name", "", "last name")
	fl.StringVar(&f.email, "email", "", "email address")
	fl.StringVar(&f.address, "address", "", "street address")
	fl.StringVar(&f.city, "city", "", "city")
	fl.StringVar(&f.state, "state", "", "state or province")
	fl.StringVar(&f.zip, "zip", "", "ZIP or postal code")
	fl.StringVar(&f.country, "country", "", "country, English name or ISO code")
	fl.StringVar(&f.phone, "phone", "", "phone number")
	fl.StringVar(&f.dob, "date-of-birth", "", "date of birth, YYYY-MM-DD")
	fl.StringVar(&f.nationalID, "national-id", "", "Turkish ID or passport number, printed only in the Turkish KVKK letter")
	fl.StringVar(&f.nationality, "nationality", "", "nationality, printed only in the Turkish KVKK letter")
	fl.StringVar(&f.names, "other-names", "", "other spellings of the name, comma separated")
	fl.StringVar(&f.emails, "other-emails", "", "other email addresses used, comma separated")
	fl.StringVar(&f.addresses, "previous-addresses", "", "previous addresses, semicolon separated")
	fl.StringVar(&f.phones, "other-phones", "", "other phone numbers used, comma separated")

	fl.StringVar(&f.mailProvider, "mail-provider", "", "own mail account for this profile: provider preset id (gmail, outlook, custom, ...)")
	fl.StringVar(&f.mailAddress, "mail-address", "", "own mail account: the address requests are sent from")
	fl.StringVar(&f.mailUsername, "mail-username", "", "own mail account: login, when it isn't the address (custom and SES)")
	fl.StringVar(&f.smtpHost, "smtp-host", "", "own mail account: SMTP server (custom and SES)")
	fl.IntVar(&f.smtpPort, "smtp-port", 0, "own mail account: SMTP port")
	fl.StringVar(&f.imapHost, "imap-host", "", "own mail account: IMAP server for reply monitoring (custom)")
	fl.IntVar(&f.imapPort, "imap-port", 0, "own mail account: IMAP port")
	fl.BoolVar(&f.mailPasswordStdin, "mail-password-stdin", false, "own mail account: read its password from one line on stdin")
	fl.BoolVar(&f.mailRemove, "mail-remove", false, "go back to the shared mail account")
}

// collect records which flags were given. Call it from RunE.
func (f *profileFlags) collect(cmd *cobra.Command) {
	f.set = map[string]bool{}
	for _, n := range append(append([]string{"id"}, profileFieldFlags...), profileMailFlags...) {
		if fl := cmd.Flags().Lookup(n); fl != nil {
			f.set[n] = fl.Changed
		}
	}
}

func (f profileFlags) any() bool {
	for _, v := range f.set {
		if v {
			return true
		}
	}
	return false
}

func (f profileFlags) anyMail() bool {
	for _, n := range profileMailFlags {
		if f.set[n] {
			return true
		}
	}
	return false
}

// apply writes the flagged fields into p and checks them like the web form does.
func (f profileFlags) apply(p *config.NamedProfile) error {
	text := map[string]*string{
		"first-name": &p.FirstName, "middle-name": &p.MiddleName, "last-name": &p.LastName, "email": &p.Email,
		"address": &p.Address, "city": &p.City, "state": &p.State, "zip": &p.ZipCode, "phone": &p.Phone,
		"date-of-birth": &p.DateOfBirth, "national-id": &p.NationalID, "nationality": &p.Nationality,
	}
	given := map[string]string{
		"first-name": f.first, "middle-name": f.middle, "last-name": f.last, "email": f.email,
		"address": f.address, "city": f.city, "state": f.state, "zip": f.zip, "phone": f.phone, "date-of-birth": f.dob, "national-id": f.nationalID, "nationality": f.nationality,
	}
	for name, dst := range text {
		if f.set[name] {
			*dst = strings.TrimSpace(given[name])
		}
	}
	if f.set["country"] {
		c := strings.TrimSpace(f.country)
		if c != "" {
			code, ok := country.Code(c)
			if !ok {
				return fmt.Errorf("%q isn't a known country - use its English name or two-letter ISO code (e.g. DE, Latvia)", c)
			}
			c = code
		}
		p.Country = c
	}
	if f.set["other-names"] {
		p.NameVariants = splitAndTrim(f.names)
	}
	if f.set["other-emails"] {
		p.AdditionalEmails = splitAndTrim(f.emails)
	}
	if f.set["previous-addresses"] {
		p.PreviousAddresses = splitAndTrimBy(f.addresses, ";")
	}
	if f.set["other-phones"] {
		p.AdditionalPhones = splitAndTrim(f.phones)
	}
	if p.Email != "" && email.ValidateEmail(p.Email) != nil {
		return fmt.Errorf("%q isn't a valid email address", p.Email)
	}
	if msgs := config.ValidateProfileFields(p.Profile, time.Now()); len(msgs) > 0 {
		keys := slices.Sorted(maps.Keys(msgs))
		return fmt.Errorf("%s", msgs[keys[0]])
	}
	for _, e := range p.AdditionalEmails {
		if email.ValidateEmail(e) != nil {
			return fmt.Errorf("%q isn't a valid email address", e)
		}
	}
	return nil
}

// mail builds the profile's own mail account from the mail flags, on top of
// existing (nil when it uses the shared account). It mirrors the questions
// promptMailAccount asks, without asking.
func (f profileFlags) mail(existing *config.MailConfig) (*config.MailConfig, error) {
	if f.mailRemove {
		if f.anyMailExceptRemove() {
			return nil, fmt.Errorf("--mail-remove can't be combined with the other mail flags")
		}
		return nil, nil
	}
	if !f.anyMail() {
		return existing, nil
	}
	var prev config.EmailConfig
	if existing != nil && existing.Email != nil {
		prev = *existing.Email
	}
	id := cmp.Or(f.mailProvider, config.ProviderIDForHosts(prev.SMTP.Host, ""))
	if id == "" {
		return nil, fmt.Errorf("give --mail-provider (one of %s)", providerIDs())
	}
	p, ok := config.ProviderByID(id)
	if !ok {
		return nil, fmt.Errorf("unknown --mail-provider %q (use %s)", id, providerIDs())
	}
	smtpHost, smtpPort, imapHost, imapPort := p.SMTPHost, p.SMTPPort, p.IMAPHost, p.IMAPPort
	if p.ID == config.ProviderIDForHosts(prev.SMTP.Host, "") && prev.SMTP.Host != "" {
		smtpHost, smtpPort = prev.SMTP.Host, prev.SMTP.Port
	}
	if p.ID == "custom" || p.ID == "ses" {
		smtpHost, smtpPort = cmp.Or(f.smtpHost, smtpHost), cmp.Or(f.smtpPort, smtpPort, 465)
		if smtpHost == "" {
			return nil, fmt.Errorf("--smtp-host is needed for the %s provider", p.ID)
		}
	}
	if p.ID == "custom" {
		// keep the stored inbox server unless a flag changes it
		var prevInbox config.InboxConfig
		if existing != nil && existing.Inbox != nil {
			prevInbox = *existing.Inbox
		}
		imapHost = cmp.Or(f.imapHost, prevInbox.Server)
		if imapHost != "" {
			imapPort = cmp.Or(f.imapPort, prevInbox.Port, 993)
		}
	}
	addr := cmp.Or(f.mailAddress, prev.From)
	if addr == "" || email.ValidateEmail(addr) != nil {
		return nil, fmt.Errorf("--mail-address must be a valid email address")
	}
	user := addr
	if p.ID == "custom" || p.ID == "ses" {
		user = cmp.Or(f.mailUsername, prev.SMTP.Username, addr)
	}
	password := prev.SMTP.Password
	if f.mailPasswordStdin {
		line, err := readStdinLine()
		if err != nil {
			return nil, fmt.Errorf("--mail-password-stdin: no password on stdin: %w", err)
		}
		password = line
	}
	if password == "" {
		return nil, fmt.Errorf("the mail account needs a password: add --mail-password-stdin and pipe it in")
	}
	e := config.EmailConfig{From: addr, SMTP: config.SMTPConfig{Host: smtpHost, Port: smtpPort, Username: user, Password: password}}
	if imapHost == "" {
		return &config.MailConfig{Email: &e}, nil
	}
	provider := p.ID
	if provider == "custom" {
		provider = ""
	}
	inbox := &config.InboxConfig{Enabled: true, Provider: provider, Server: imapHost, Port: imapPort, Email: user, Password: password}
	config.ApplyInboxDefaults(inbox)
	return &config.MailConfig{Email: &e, Inbox: inbox}, nil
}

func readStdinLine() (string, error) {
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func (f profileFlags) anyMailExceptRemove() bool {
	for _, n := range profileMailFlags {
		if n != "mail-remove" && f.set[n] {
			return true
		}
	}
	return false
}

func providerIDs() string {
	var ids []string
	for _, p := range config.Providers {
		ids = append(ids, p.ID)
	}
	return strings.Join(ids, ", ")
}
