// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

func TestRenderCPAMinimalProfile(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	profile := config.Profile{
		FirstName: "Alex",
		LastName:  "Rivera",
		Email:     "alex.rivera@example.com",
	}
	b := broker.Broker{Name: "Acme Data"}

	email, err := e.Render("cpa", profile, b)
	if err != nil {
		t.Fatalf("render cpa: %v", err)
	}

	if !strings.Contains(email.Subject, "Colorado Privacy Act (CPA)") {
		t.Errorf("unexpected subject: %q", email.Subject)
	}

	for _, want := range []string{
		"Dear Acme Data privacy team,",
		"Colorado Privacy Act (CPA)",
		"C.R.S. § 6-1-1301",
		"C.R.S. § 6-1-1306",
		"45 days",
		"suppression list",
		"Rule 4.08(F)",
		"- Full Name: Alex Rivera",
		"- Email Address: alex.rivera@example.com",
		"- State of Residence: Colorado, United States",
	} {
		if !strings.Contains(email.Body, want) {
			t.Errorf("CPA body missing %q\n---\n%s", want, email.Body)
		}
	}

	// Ensure no unresolved template placeholders or omitted optional field labels appear.
	for _, unwanted := range []string{
		"{{", "}}",
		"- Phone Number:",
		"- Address:",
		"- Previous addresses:",
		"- Also known as:",
		"\n\n\n",
	} {
		if strings.Contains(email.Body, unwanted) {
			t.Errorf("CPA body unexpectedly contained %q\n---\n%s", unwanted, email.Body)
		}
	}
}

func TestRenderCPAFullProfile(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	profile := config.Profile{
		FirstName:         "Alex",
		LastName:          "Rivera",
		Email:             "alex.rivera@example.com",
		AdditionalEmails:  []string{"old.alex@example.com"},
		NameVariants:      []string{"A. Rivera"},
		Phone:             "+1-303-555-0199",
		AdditionalPhones:  []string{"+1-720-555-0100"},
		Address:           "1234 Colfax Ave",
		City:              "Denver",
		State:             "CO",
		ZipCode:           "80202",
		Country:           "US",
		PreviousAddresses: []string{"500 Pearl St, Boulder, CO 80302"},
		DateOfBirth:       "1990-05-15",
	}
	b := broker.Broker{Name: "Acme Data"}

	email, err := e.Render("cpa", profile, b)
	if err != nil {
		t.Fatalf("render cpa: %v", err)
	}

	for _, want := range []string{
		"- Full Name: Alex Rivera",
		"- Also known as: A. Rivera",
		"- Email Address: alex.rivera@example.com",
		"- Other emails I have used: old.alex@example.com",
		"- Phone Number: +1-303-555-0199",
		"- Other phone numbers: +1-720-555-0100",
		"- Address: 1234 Colfax Ave",
		"- City: Denver",
		"- State of Residence: Colorado, United States",
		"- ZIP Code: 80202",
		"- Country: United States",
		"- Previous addresses: 500 Pearl St, Boulder, CO 80302",
		"- Date of birth: 1990-05-15",
		"- State of Residence: Colorado, United States",
	} {
		if !strings.Contains(email.Body, want) {
			t.Errorf("CPA full profile body missing %q\n---\n%s", want, email.Body)
		}
	}

	if strings.Contains(email.Body, "{{") || strings.Contains(email.Body, "}}") {
		t.Errorf("CPA full profile body has unresolved template placeholders:\n%s", email.Body)
	}
}
