// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"strings"

	"github.com/drumandbytes/delistd/internal/config"
)

// Fact is one profile detail a letter carries.
type Fact struct{ Label, Value string }

// LetterFacts lists the profile details a request letter in templateName
// carries, using the profile form's labels so the web UI can translate them.
func LetterFacts(p config.Profile, templateName string, minimal bool) []Fact {
	if minimal {
		p = minimalProfile(p)
	}
	if !strings.HasPrefix(templateName, "kvkk") {
		p.NationalID, p.Nationality = "", ""
	}
	var out []Fact
	for _, f := range []Fact{
		{"First Name", p.FirstName},
		{"Middle Name", p.MiddleName},
		{"Last Name", p.LastName},
		{"Email Address", p.Email},
		{"Street Address", p.Address},
		{"City", p.City},
		{"State", p.State},
		{"ZIP", p.ZipCode},
		{"Country", p.Country},
		{"Phone", p.Phone},
		{"Date of Birth", p.DateOfBirth},
		{"Other Names", strings.Join(p.NameVariants, ", ")},
		{"Other Email Addresses", strings.Join(p.AdditionalEmails, ", ")},
		{"Other Phone Numbers", strings.Join(p.AdditionalPhones, ", ")},
		{"Previous Addresses", strings.Join(p.PreviousAddresses, "; ")},
		{"Turkish ID or passport number", p.NationalID},
		{"Nationality", p.Nationality},
	} {
		if f.Value != "" {
			out = append(out, f)
		}
	}
	return out
}

// LetterFields is the labels of LetterFacts.
func LetterFields(p config.Profile, templateName string, minimal bool) []string {
	var out []string
	for _, f := range LetterFacts(p, templateName, minimal) {
		out = append(out, f.Label)
	}
	return out
}
