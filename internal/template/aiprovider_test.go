// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package template

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

func TestAIProviderLetter(t *testing.T) {
	e, err := NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Profile{FirstName: "Jane", LastName: "Roe", Email: "jane@example.com", Country: "JP", NameVariants: []string{"J. Roe"}}
	// The broker's language must not select a translation: there is none.
	m, err := e.Render(AIProviderName, p, broker.Broker{Name: "Acme AI", Category: "ai-provider", Language: "de"})
	if err != nil {
		t.Fatal(err)
	}
	if m.Template != "ai-provider" || !strings.HasPrefix(m.Subject, "GDPR Access, Erasure and Objection") {
		t.Errorf("template %q subject %q", m.Template, m.Subject)
	}
	for _, want := range []string{
		"Dear Acme AI privacy team,", "Article 15", "Article 17", "Article 17(3)", "Article 19", "Article 21", "Article 6(1)(f)",
		"Article 12(3)", "within one month", "Article 77", "chat or conversation history", "content I uploaded",
		"train, fine-tune, evaluate or improve", "different email address", "- Name: Jane Roe", "- Also known as: J. Roe", "- Email: jane@example.com", "- Country: Japan",
	} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q\n%s", want, m.Body)
		}
	}
	if strings.Contains(m.Body, "<no value>") || strings.Contains(m.Body, "Phone:") {
		t.Errorf("unfilled or empty optional field:\n%s", m.Body)
	}
	if !IsAIProvider(broker.Broker{Category: "AI-Provider"}) || IsAIProvider(broker.Broker{Category: "marketing"}) {
		t.Error("IsAIProvider")
	}
	if FollowUpName("ai-provider") != "" {
		t.Error("ai-provider has no follow-up letter")
	}
}
