// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

func TestRenderSubjectsAndUnknownTemplate(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Jane", LastName: "Doe", Email: "jane@example.com"}
	b := broker.Broker{Name: "Acme"}
	for name, want := range map[string]string{
		"gdpr":        "GDPR Data Erasure Request - Article 17 Right to Erasure",
		"ukgdpr":      "UK GDPR Data Erasure Request - Article 17 Right to Erasure",
		"ccpa":        "CCPA Data Deletion Request - Right to Delete Personal Information",
		"cpa":         "Colorado Privacy Act (CPA) Request - Deletion & Opt-Out of Sale of Personal Data",
		"generic":     "Personal Data Removal Request",
		"ai-provider": "GDPR Access, Erasure and Objection Request - Personal Data in AI Services",
	} {
		email, err := e.Render(name, p, b)
		if err != nil || email.Subject != want || email.Body == "" {
			t.Errorf("%s: %+v, %v", name, email, err)
		}
	}
	if _, err := e.Render("nope", p, b); err == nil {
		t.Error("unknown template rendered")
	}
}
