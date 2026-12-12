// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package social

import (
	"fmt"
	"slices"
	"strings"
)

// Person is what a deletion email says about its sender. Login is the
// address or username the account was registered under.
type Person struct {
	Name, Login, Phone string
	Country            string // ISO alpha-2; empty when unknown
}

// Draft is an editable deletion email. Missing names the details the service
// asks for that the person hasn't given yet.
type Draft struct {
	To, Subject, Body string
	Missing           []string
}

// gdprCountries are the EU, EEA and the UK: where the draft cites GDPR
// Article 17. Elsewhere it makes the request without claiming a right the
// country may not give.
var gdprCountries = strings.Fields("AT BE BG HR CY CZ DK EE FI FR DE GR HU IE IT LV LT LU MT NL PL PT RO SK SI ES SE IS LI NO GB")

// NewDraft writes the email for an entry that has a verified address.
func NewDraft(p Platform, who Person) (Draft, error) {
	m := p.Email
	if m == nil {
		return Draft{}, fmt.Errorf("%s has no email route", p.Name)
	}
	d := Draft{To: m.Address, Subject: "Account deletion request"}
	var b strings.Builder
	fmt.Fprintf(&b, "Hello,\n\nPlease delete my %s account and the personal data tied to it.\n\n", p.Name)

	needs := m.Needs
	if len(needs) == 0 && who.Login != "" {
		needs = []string{"account_email"}
	}
	for _, n := range needs {
		switch n {
		case "account_email", "username":
			label := "Email address of the account"
			if n == "username" {
				label = "Username"
			}
			line(&b, &d, label, who.Login, n)
		case "phone":
			line(&b, &d, "Phone number", who.Phone, n)
		case "name":
			line(&b, &d, "Name", who.Name, n)
		}
	}
	if len(needs) > 0 {
		b.WriteString("\n")
	}
	if slices.Contains(gdprCountries, strings.ToUpper(who.Country)) {
		b.WriteString("I am making this request under Article 17 of the GDPR (right to erasure).\n\n")
	}
	b.WriteString("Please confirm by reply once it is done, or tell me what else you need from me.\n\nThank you")
	if who.Name != "" {
		b.WriteString(",\n" + who.Name)
	}
	b.WriteString("\n")
	d.Body = b.String()
	return d, nil
}

func line(b *strings.Builder, d *Draft, label, value, need string) {
	if value == "" {
		d.Missing = append(d.Missing, need)
		value = "[" + strings.ToLower(label) + "]"
	}
	fmt.Fprintf(b, "%s: %s\n", label, value)
}
