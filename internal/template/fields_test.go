// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"slices"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestLetterFields(t *testing.T) {
	p := config.Profile{
		FirstName: "A", MiddleName: "B", LastName: "C", Email: "a@example.com", Address: "Street 1", City: "Riga",
		State: "X", ZipCode: "1000", Country: "LV", Phone: "1", DateOfBirth: "2000-01-01",
		NameVariants: []string{"a"}, AdditionalEmails: []string{"b@example.com"}, AdditionalPhones: []string{"2"},
		PreviousAddresses: []string{"Street 2"}, NationalID: "1", Nationality: "Latvian",
	}
	if got := LetterFields(p, "gdpr", false); len(got) != 15 || slices.Contains(got, "Nationality") {
		t.Errorf("gdpr: %v", got)
	}
	if got := LetterFields(p, "kvkk", false); len(got) != 17 {
		t.Errorf("kvkk: %v", got)
	}
	want := []string{"First Name", "Middle Name", "Last Name", "Email Address", "Country"}
	if got := LetterFields(p, "gdpr", true); !slices.Equal(got, want) {
		t.Errorf("minimal: %v", got)
	}
}
