// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package replymail

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestRecipient(t *testing.T) {
	b := broker.Broker{Name: "Teads", Email: "privacy@teads.com", Website: "https://www.teads.com"}
	cases := []struct{ name, from, want string }{
		{"own domain", "Teads DPO <dpo@teads.com>", "dpo@teads.com"},
		{"subdomain", "help@eu.teads.com", "help@eu.teads.com"},
		{"ticketing system", "support@teads.zendesk.com", "privacy@teads.com"},
		{"lookalike", "dpo@teads.com.evil.example", "privacy@teads.com"},
		{"no-reply on own domain", "no-reply@teads.com", "privacy@teads.com"},
		{"unparseable", "garbage", "privacy@teads.com"},
	}
	for _, c := range cases {
		if got, err := Recipient(b, c.from); err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
	if _, err := Recipient(broker.Broker{Name: "X", Email: "noreply@x.com"}, "a@other.com"); err == nil {
		t.Error("a no-reply listed address and a foreign sender still produced a recipient")
	}
	// a free-mail broker address must not make every gmail address "its own domain"
	g := broker.Broker{Name: "G", Email: "owner@gmail.com"}
	if got, _ := Recipient(g, "someone@gmail.com"); got != "owner@gmail.com" {
		t.Errorf("free-mail sender accepted: %q", got)
	}
}

func TestSubject(t *testing.T) {
	// subject: line breaks flattened, empty gets a default, long ones are cut
	for in, want := range map[string]string{
		"Re: AW: hello\r\nBcc: x@y": "Re: hello  Bcc: x@y",
		"":                          "Re: Erasure request",
		"RE:":                       "Re: Erasure request",
	} {
		if got := Subject(in); got != want {
			t.Errorf("Subject(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Subject(strings.Repeat("x", 400)); len([]rune(got)) != len("Re: ")+150 {
		t.Errorf("long subject not cut: %d", len([]rune(got)))
	}
}
